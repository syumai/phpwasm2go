//go:build !arm64 && !amd64

package p78

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p72"
	"unsafe"
)

func Fn1551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, bc, n, ad, ae, bd, y, be, bf, af, ag, bg, z, ah, bh, A int32
	var B, C, D, ai, bi, d, bj, bk, bl, c, bm, bn, bo, aj, ak, E int32
	var bp, bq, F, br, bs, bt, bu, bv, al, am, G, bw, bx, by, an, ao int32
	var o, bz, bA, bB, ap, p, f, H, I, j, bC, k, q, aq, l, bD int32
	var r, bE, bF, ar, J, bG, bH, bI, bJ, bK, as, at, s, bL, bM, bN int32
	var bO, bP, bQ, K, bR, bS, bT, t, L, N, bU, bV, bW, au, O, bX int32
	var bY, av, aw, ax, bZ, b0, b1, ay, az, P, b2, e, Q, b3, b4, b5 int32
	var aA, b6, aB, b7, aC, aD, u, b8, b9, h, R, ca, cb, cc, aE, cd int32
	var aF, ce, aG, aH, v, cf, cg, i, ch, ci, S, cj, ck, cl, cm, cn int32
	var T, w, U, aI, aJ, aK, co, aL, aM, aN, aO, aP, V, aQ, aR, aS int32
	var aT, cp, aU, W, aV, cq, aW, cr, cs, X, x, Y, aX, aY, aZ, ct int32
	var a0, a1, a2, a3, a4, Z, a5, a6, a7, a8, cu, a9, aa, ba, cv, bb int32
	var cw, cx, ab, cy, cz, g int32
	_ = bn
	ac = 0
	bc = m.G0
	n = bc - 16
	m.G0 = n
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ad-3) <= 4294967293 {
		goto u
	}
	y = l0 + 48
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if be == 6 {
		goto v
	}
	af = 1
	m.StepsLeft = a - 1
	ag = Fn9632(m, y, af)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ag != 0 {
		z = ag
		goto k
	}
	A = 9
	B = af
	C = y
	D = 4
l:
	ai = 0
	m.StepsLeft = a - 1
	Fn9615(m, A, B, ai, D, C)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = ai
b:
	m.G0 = n + 16
	m.StepsLeft = a
	return g
w:
	m.StepsLeft = a - 1
	c = Fn1406(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bn = Fn1414(m, c, z)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn11434(m, d, 8408746, 2)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto x
	}
	E = aj
y:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(E)+8)))
	if bp != 6 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bq == 2 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn1407(m, c, 8842842, 2)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(b, uint32(E)))
	m.StepsLeft = a - 1
	Fn1409(m, c, bu)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
m:
	m.StepsLeft = a - 1
	al = Fn11434(m, d, 8433248, 4)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto A
	}
	G = al
B:
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(G)+8)))
	if bw != 6 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	Fn1409(m, c, bx)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	m.StepsLeft = a - 1
	an = Fn11434(m, d, 8699410, 5)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto C
	}
	o = an
D:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(o)+8)))
	if bz != 6 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bA != 2 {
		goto o
	}
	bB = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	ap = *(*int32)(unsafe.Add(b, uint32(o)))
	p = ap + 16
	f = *(*int32)(unsafe.Add(b, uint32(ap)+12))
	H = 0
	if H < f {
		goto E
	}
	I = H
F:
	j = H
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != I {
		goto H
	}
	k = I
I:
	if f == k {
		goto p
	}
	q = k + 1
	if q < f {
		goto J
	}
	aq = q
K:
	l = q
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l < f {
		goto M
	}
	r = aq
N:
	if base.B2i32(f == r)|base.B2i32(r == q) != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	bE = Fn501(m, p+k+1, r+(k^-1))
	b = m.M
	a = m.StepsLeft
	ar = bE
O:
	if bB == ar&16383 {
		goto o
	}
	J = 0
	m.StepsLeft = a - 1
	Fn9114(m, J, 2, 9051931, J)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn596(m, c)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	g = J
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(n))) = z
	m.StepsLeft = a - 1
	bk = Fn1422(m, l2, l3, l4, 8895549, n)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = bk
	goto b
P:
	d = *(*int32)(unsafe.Add(b, uint32(ah)))
	if d == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if bj != 0 {
		goto w
	}
	goto e
u:
	ae = 1
	m.StepsLeft = a - 1
	Fn9614(m, ae, 2)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		A = ae
		B = ac
		C = ac
		D = 0
		goto l
	}
a:
	m.StepsLeft = a
	return 0
k:
	if ad == 1 {
		goto e
	}
	ah = l0 - -64
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bh == 7 {
		goto P
	}
	A = 9
	B = 2
	C = ah
	D = 6
	goto l
v:
	bf = *(*int32)(unsafe.Add(b, uint32(y)))
	z = bf
	goto k
x:
	m.StepsLeft = a - 1
	ak = Fn11434(m, d, 8842842, 2)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto m
	}
	E = ak
	goto y
z:
	F = 0
	m.StepsLeft = a - 1
	Fn9114(m, F, 2, 8549738, F)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn596(m, c)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	g = F
	goto b
A:
	m.StepsLeft = a - 1
	am = Fn11434(m, d, 8848113, 4)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto n
	}
	G = am
	goto B
d:
	m.StepsLeft = a - 1
	as = Fn11434(m, d, 8461919, 3)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto Q
	}
	s = as
R:
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(s)+8)))
	switch bL - 6 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
f:
	m.StepsLeft = a - 1
	av = Fn11434(m, d, 8836668, 5)
	b = m.M
	a = m.StepsLeft
	if av == 0 {
		goto U
	}
	ax = av
V:
	m.StepsLeft = a - 1
	bZ = Fn11884(m, ax)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn1407(m, c, 8929956, 5)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	ay = Fn11434(m, d, 8455232, 5)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		goto W
	}
	P = ay
X:
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(P)+8)))
	if b2 != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(P)))
	Q = 0
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if b3&4 != 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(b, uint32(e)+16))
	b7 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aC = aB + (b7|Q)<<2
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = *(*int32)(unsafe.Add(b, uint32(aC)))
	if aD == -1 {
		goto g
	}
	u = aD + aB
	b8 = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if Q == b8 {
		goto aa
	}
ab:
	aC = u + 12
	goto Z
C:
	m.StepsLeft = a - 1
	ao = Fn11434(m, d, 8909295, 5)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		goto d
	}
	o = ao
	goto D
o:
	m.StepsLeft = a - 1
	Fn1407(m, c, 8909295, 5)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	Fn1409(m, c, bJ)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
E:
	I = f
	goto F
ac:
	m.StepsLeft = a - 1
	bF = Fn501(m, p, f)
	b = m.M
	a = m.StepsLeft
	ar = bF
	goto O
p:
	goto ac
ad:
	j = j + 1
	goto G
H:
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(p+j))))
	if bC != 123 {
		goto ad
	}
	k = j
	goto I
J:
	aq = f
	goto K
ae:
	l = l + 1
	goto L
M:
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(p+l))))
	if bD != 125 {
		goto ae
	}
	r = l
	goto N
r:
	ab = 0
	m.StepsLeft = a - 1
	Fn9114(m, ab, 2, 8549785, ab)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn596(m, c)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	g = ab
	goto b
Q:
	m.StepsLeft = a - 1
	at = Fn11434(m, d, 8853953, 3)
	b = m.M
	a = m.StepsLeft
	if at == 0 {
		goto f
	}
	s = at
	goto R
af:
	K = *(*int32)(unsafe.Add(b, uint32(s)))
	bR = *(*int32)(unsafe.Add(b, uint32(K)+8))
	bS = *(*int32)(unsafe.Add(b, uint32(K)+16))
	bT = *(*int32)(unsafe.Add(b, uint32(K)+20))
	t = bS
	L = 0
	N = bT
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N != 0 {
		goto ah
	}
	if L&1 != 0 {
		goto f
	}
	O = 0
	m.StepsLeft = a - 1
	Fn9114(m, O, 2, 8768335, O)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn596(m, c)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = O
	goto b
S:
	bN = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bN == 2 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn1407(m, c, 8853953, 3)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	Fn1409(m, c, bP)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto f
T:
	bM = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bM != 2 {
		goto af
	}
	goto r
ah:
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(t+8))))
	if bU == 6 {
		goto ai
	}
	au = L
aj:
	t = t + (bR<<1&8 ^ 24)
	L = au
	N = N - 1
	goto ag
ai:
	m.StepsLeft = a - 1
	Fn1407(m, c, 8853953, 3)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1418(m, c, t)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	au = 1
	goto aj
U:
	m.StepsLeft = a - 1
	aw = Fn11434(m, d, 8929956, 5)
	b = m.M
	a = m.StepsLeft
	if aw == 0 {
		goto q
	}
	ax = aw
	goto V
c:
	g = c
	goto b
W:
	m.StepsLeft = a - 1
	az = Fn11434(m, d, 8852769, 5)
	b = m.M
	a = m.StepsLeft
	if az == 0 {
		goto c
	}
	P = az
	goto X
ak:
	if h == 0 {
		goto c
	}
	R = 1
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if ca&4 != 0 {
		goto al
	}
	aF = *(*int32)(unsafe.Add(b, uint32(e)+16))
	ce = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aG = aF + (ce|R)<<2
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = *(*int32)(unsafe.Add(b, uint32(aG)))
	if aH == -1 {
		goto h
	}
	v = aH + aF
	cf = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if R == cf {
		goto an
	}
ao:
	aG = v + 12
	goto am
i:
	goto ak
g:
	h = 0
	goto i
Y:
	b4 = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if uint32(b4) <= uint32(Q) {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(e)+16))
	aA = b5 + 0
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+8)))
	if b6 != 0 {
		h = aA
		goto i
	}
	goto g
aa:
	b9 = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if b9 == 0 {
		h = u
		goto i
	}
	goto ab
ap:
	if i == 0 {
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	switch ch - 4 {
	case 0, 2:
		goto aq
	default:
	}
ar:
	S = 0
	m.StepsLeft = a - 1
	Fn9114(m, S, 2, 8503594, S)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn596(m, c)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	g = S
	goto b
j:
	goto ap
h:
	i = 0
	goto j
al:
	cb = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if uint32(cb) <= uint32(R) {
		goto h
	}
	cc = *(*int32)(unsafe.Add(b, uint32(e)+16))
	aE = cc + 16
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+8)))
	if cd != 0 {
		i = aE
		goto j
	}
	goto h
an:
	cg = *(*int32)(unsafe.Add(b, uint32(v)+20))
	if cg == 0 {
		i = v
		goto j
	}
	goto ao
as:
	m.StepsLeft = a - 1
	Fn1407(m, c, 8852769, 5)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if cm == 6 {
		goto at
	}
	cq = *(*int32)(unsafe.Add(b, uint32(h)))
	aW = cq
au:
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if cr == 6 {
		goto av
	}
	cv = *(*int32)(unsafe.Add(b, uint32(i)))
	bb = cv
aw:
	m.StepsLeft = a - 1
	Fn1410(m, c, aW)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1410(m, c, bb)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto c
aq:
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	switch ci - 4 {
	case 0, 2:
		goto as
	default:
		goto ar
	}
at:
	cn = *(*int32)(unsafe.Add(b, uint32(h)))
	T = cn + 16
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = T + 1
	U = int32(*(*int8)(unsafe.Add(b, uint32(T))))
	aI = U & 255
	if base.B2i32(aI == 32)|base.B2i32(4294967290 < uint32(U-14)) != 0 {
		T = w
		goto ax
	}
	aJ = 1
	switch aI - 43 {
	case 0:
		aK = aJ
		goto s
	default:
	case 2:
		goto ay
	}
	aL = w - 1
	aM = U
	aN = aJ
az:
	aO = 0
	aP = aM - 48
	if uint32(aP) <= 9 {
		goto aA
	}
	W = aO
aB:
	if aN != 0 {
		goto aC
	}
	aV = W
aD:
	aW = aV
	goto au
s:
	co = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	aL = w
	aM = co
	aN = aK
	goto az
ay:
	aK = 0
	goto s
aA:
	V = aL + 1
	aQ = aP
	aR = aO
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 10
	aT = aR*aS - aQ
	cp = int32(*(*int8)(unsafe.Add(b, uint32(V))))
	aU = cp - 48
	if uint32(aU) < uint32(aS) {
		V = V + 1
		aQ = aU
		aR = aT
		goto aE
	}
	W = aT
	goto aB
aC:
	aV = 0 - W
	goto aD
av:
	cs = *(*int32)(unsafe.Add(b, uint32(i)))
	X = cs + 16
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = X + 1
	Y = int32(*(*int8)(unsafe.Add(b, uint32(X))))
	aX = Y & 255
	if base.B2i32(aX == 32)|base.B2i32(4294967290 < uint32(Y-14)) != 0 {
		X = x
		goto aF
	}
	aY = 1
	switch aX - 43 {
	case 0:
		aZ = aY
		goto t
	default:
	case 2:
		goto aG
	}
	a0 = x - 1
	a1 = Y
	a2 = aY
aH:
	a3 = 0
	a4 = a1 - 48
	if uint32(a4) <= 9 {
		goto aI
	}
	aa = a3
aJ:
	if a2 != 0 {
		goto aK
	}
	ba = aa
aL:
	bb = ba
	goto aw
t:
	ct = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	a0 = x
	a1 = ct
	a2 = aZ
	goto aH
aG:
	aZ = 0
	goto t
aI:
	Z = a0 + 1
	a5 = a4
	a6 = a3
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = 10
	a8 = a6*a7 - a5
	cu = int32(*(*int8)(unsafe.Add(b, uint32(Z))))
	a9 = cu - 48
	if uint32(a9) < uint32(a7) {
		Z = Z + 1
		a5 = a9
		a6 = a8
		goto aM
	}
	aa = a8
	goto aJ
aK:
	ba = 0 - aa
	goto aL
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, R, S, T, g, h, U, t, V, u, i, j int32
	var W, v, X, w, Y, Z, d, x, aa, ab, y, ac, ad, z, ae, af int32
	var A, ag, ah, B, ai, l, aj, ak, p, al, am, q, an, ao, C, ap int32
	var aq, ar, as, D, at, au, av, n, aw, E, ax, e, ay, f, az, F int32
	var aA, G, aB, H, aC, I, aD, J, aE, aF, K, aG, k, aH, aI, aJ int32
	var aK, aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, L, aU, aV, o, aW int32
	var aX, aY, aZ, s int32
	_ = aI
	N = m.G0
	c = N - 128
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if O != 1385 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if P&1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	u = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u
	if l0 != 0 {
		goto l
	}
	w = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	m.StepsLeft = b - 1
	Y = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	d = c + 96
	x = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if x == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9669(m, d, 8395509, 9, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	if y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9669(m, d, 8718320, 10, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+224))
	if z == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn9669(m, d, 8896012, 9, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
s:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+228))
	if A == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn9669(m, d, 8624857, 12, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
u:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if ai&4 == 0 {
		q = B
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn9560(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, l, ak, int32(156))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if al&64 != 0 {
		q = l
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	q = l
g:
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	C = 0
	m.StepsLeft = b - 1
	Fn10210(m, q, an, ao, c+112, 3, c - -64, C, C)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch aq {
	case 0:
		goto v
	case 1:
		goto b
	default:
	case 6:
		goto w
	case 9:
		goto x
	}
	m.StepsLeft = b - 1
	aM = Fn11865(m, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
w:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	aP = Fn12347(m, l2, aO+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = aP
c:
	m.StepsLeft = b - 1
	Fn12037(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+80)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+112)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	s = o
h:
	m.G0 = c + 128
	m.StepsLeft = b
	return s
b:
	if l1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn2134(m, l2, 9101147, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	o = 0
	goto c
f:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = aS
	goto h
i:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		s = S
		goto h
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	g = Fn26287(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn9575(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	t = h + 16
	if g != 0 {
		goto z
	}
A:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	u = 262
	goto k
z:
	base.MemoryCopy(m, t, l1, g)
	goto A
l:
	m.StepsLeft = b - 1
	i = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn9575(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	v = j + 16
	if i != 0 {
		goto B
	}
C:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	w = 262
	goto m
B:
	base.MemoryCopy(m, v, l0, i)
	goto C
n:
	m.StepsLeft = b - 1
	Fn9665(m, d, 8395509, 9)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn9665(m, d, 8718320, 10)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn9665(m, d, 8896012, 9)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn9665(m, d, 8624857, 12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
x:
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	n = Fn11720(m, c+112, 0, au, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
	m.StepsLeft = b - 1
	k = Fn12590(m, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1390
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1389
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	m.StepsLeft = b - 1
	aK = Fn12344(m, k, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = aK
F:
	if r != 0 {
		o = r
		goto c
	}
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	D = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as + D
	m.StepsLeft = b - 1
	Fn2134(m, l2, 8793884, c+D)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
D:
	E = c + 48
	m.StepsLeft = b - 1
	Fn9719(m, 75554212, E)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn9715(m, E, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn10197(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + F
	m.StepsLeft = b - 1
	Fn12114(m, 8627353, c+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	H = aB - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&64 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto e
	}
	if I&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn12037(m, c+48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn26301(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
H:
	m.StepsLeft = b - 1
	Fn26301(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
E:
	m.StepsLeft = b - 1
	aI = Fn2138(m, n)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = 0
	goto F
y:
	L = 0
	m.StepsLeft = b - 1
	Fn2134(m, l2, 9077870, L)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	o = L
	goto c
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ay, bD, c, bE, H, bF, I, az, J, aA, aB, f, bG, bH, aC, bI int32
	var K, bJ, L, aD, N, O, e, aE, q, aF, bK, aG, aH, r, i, P int32
	var aI, s, Q, R, S, T, U, V, W, X, aJ, bL, bM, aK, bN, t int32
	var n, Y, Z, aa, aL, aM, aN, aO, bO, aP, u, ab, aQ, aR, bP, ac int32
	var v, bQ, aS, aT, aU, aV, o, bR, aW, aX, w, j, ad, aY, x, ae int32
	var af, ag, ah, ai, aj, ak, al, aZ, bS, bT, a0, k, y, a1, bU, am int32
	var an, ao, bV, a2, z, A, l, ap, a3, B, bW, p, aq, a4, a5, C int32
	var D, a6, bX, bY, ar, a7, a8, a9, as, ba, bb, bZ, b0, h, b1, bc int32
	var bd, b2, at, be, E, bf, bg, bh, bi, au, F, av, bj, bk, bl, bm int32
	var bn, bo, bp, bq, b3, aw, G, br, bs, b4, b5, bt, b6, b7, d, b8 int32
	var ax, b9, bu, bv, bw, ca, cb, bx, cc, cd, ce, cf, by, bz, cg, bA int32
	var bB, bC, ch, ci, cj, g int32
	_ = b1
	ay = 0
	bD = m.G0
	c = bD - 16
	m.G0 = c
	if l1 == ay {
		goto h
	}
	if l1 < 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	az = I * l1
	if uint32(I) < uint32(l3) {
		goto j
	}
	J = I
k:
	if uint32(az) < uint32(J) {
		goto l
	}
	aA = J
m:
	aB = aA
	f = l1
n:
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	bH = Fn2671(m, l0, bG)
	b = m.M
	a = m.StepsLeft
	if bH != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	aD = base.I32_div_u_s(int32(-1), f)
	if uint32(aD) < uint32(L) {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(aD) < uint32(N) {
		goto q
	}
	O = L * f
	e = N * f
	if uint32(e^-1) < uint32(O) {
		goto r
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = N + L
	aF = aE + q - 1
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if 4 < uint32(q) {
		goto c
	}
	aG = O + e
	if 9 <= uint32(aG) {
		goto c
	}
	aH = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aH
	r = aF
	i = q
	P = aH
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = f
	n = bN
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t&1 != 0 {
		goto v
	}
	t = int32(uint32(t) >> 1)
	n = n * n
	goto u
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
h:
	m.StepsLeft = a - 1
	Fn2647(m, l2)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE == 0 {
		H = *(*int32)(unsafe.Add(b, _consts[8]))
		bF = *(*int32)(unsafe.Add(b, uint32(H)+12))
		*(*int32)(unsafe.Add(b, uint32(H)+12)) = bF + 1
		*(*int32)(unsafe.Add(b, uint32(l2))) = H
		g = ay
		goto a
	}
b:
	m.StepsLeft = a
	return 0
i:
	aB = l3
	f = 0 - l1
	goto n
j:
	J = l3
	goto k
l:
	aA = az
	goto m
o:
	aC = 0
	if l1 < aC {
		goto w
	}
	m.StepsLeft = a - 1
	Fn2647(m, l2)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[9]))
	bJ = *(*int32)(unsafe.Add(b, uint32(K)+12))
	*(*int32)(unsafe.Add(b, uint32(K)+12)) = bJ + 1
	*(*int32)(unsafe.Add(b, uint32(l2))) = K
	g = aC
	goto a
w:
	g = 4
	goto a
p:
	g = 1
	goto a
q:
	g = 2
	goto a
r:
	g = 3
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	b8 = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ax = b8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if b9 != 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(bu) < 2 {
		goto e
	}
	bv = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = bu - bv
	bw = ax + bv
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bw
	ax = bw
	goto x
c:
	ac = aE
	v = q
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bQ == 0 {
		goto z
	}
	aT = v + 3
	aU = int32(uint32(aT) >> 2)
	aV = aU * f
	m.StepsLeft = a - 1
	o = Fn9578(m, aV, 12, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	aW = aV << 2
	aX = o + aW
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aX
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aX + aW
	w = aF
	j = v
	ad = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto B
	}
	k = aU
	y = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y&1 != 0 {
		goto D
	}
	bt = c + 12
	b6 = *(*int32)(unsafe.Add(b, uint32(bt)))
	m.StepsLeft = a - 1
	b7 = Fn2654(m, bt, k, b6, k, c+4)
	b = m.M
	a = m.StepsLeft
	k = b7
	y = int32(uint32(y) >> 1)
	goto C
t:
	aI = 4
	if uint32(aI) <= uint32(i) {
		goto E
	}
	s = i
F:
	if uint32(i) <= 3 {
		goto G
	}
	m.StepsLeft = a - 1
	bM = Fn2635(m, r-3)
	b = m.M
	a = m.StepsLeft
	aK = bM
H:
	*(*int32)(unsafe.Add(b, uint32(c+12+P<<2))) = aK
	r = r - s
	i = i - s
	P = P + 1
	goto s
E:
	s = aI
	goto F
G:
	R = 0
	T = 1
	V = s
	X = r
	Q = R
	S = T
	U = V
	W = X
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U == 0 {
		aK = Q
		goto H
	}
	aJ = 1
	bL = int32(*(*int8)(unsafe.Add(b, uint32(W))))
	R = S*bL + Q
	T = S * 10
	V = U - aJ
	X = W - aJ
	Q = R
	S = T
	U = V
	W = X
	goto I
v:
	Y = t
	Z = n
	aa = n
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(uint32(Y) >> 1)
	if aL != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aO = Fn2646(m, O, e)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(b, uint32(aO)+8))
	u = aG + aP - 1
	ab = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(u) < uint32(aP) {
		d = aO
		goto d
	}
	aQ = 10
	aR = base.I32_div_u_s(ab, aQ)
	bP = ab - aR*aQ
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(bP)
	u = u - 1
	ab = aR
	goto L
K:
	aM = aa * aa
	if Y&2 != 0 {
		goto M
	}
	aN = 1
N:
	Y = aL
	Z = aN * Z
	aa = aM
	goto J
M:
	aN = aM
	goto N
z:
	aS = 1
	ac = ac + aS
	v = v - aS
	goto y
B:
	aY = 4
	if uint32(aY) <= uint32(j) {
		goto O
	}
	x = j
P:
	if uint32(j) <= 3 {
		goto Q
	}
	m.StepsLeft = a - 1
	bT = Fn2635(m, w-3)
	b = m.M
	a = m.StepsLeft
	a0 = bT
R:
	*(*int32)(unsafe.Add(b, uint32(o+ad<<2))) = a0
	w = w - x
	j = j - x
	ad = ad + 1
	goto A
O:
	x = aY
	goto P
Q:
	af = 0
	ah = 1
	aj = x
	al = w
	ae = af
	ag = ah
	ai = aj
	ak = al
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ai == 0 {
		a0 = ae
		goto R
	}
	aZ = 1
	bS = int32(*(*int8)(unsafe.Add(b, uint32(ak))))
	af = ag*bS + ae
	ah = ag * 10
	aj = ai - aZ
	al = ak - aZ
	ae = af
	ag = ah
	ai = aj
	ak = al
	goto S
D:
	a1 = 2
	bU = *(*int32)(unsafe.Add(b, uint32(c)+12))
	am = k
	an = o + f*int32(uint32(aT)>>(uint(a1)%32))<<(uint(a1)%32)
	ao = bU
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am != 0 {
		goto U
	}
	z = k
	A = y
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(uint32(A) >> 1)
	if ap != 0 {
		goto V
	}
	h = l << 2
	b1 = base.B2i32(uint32(e) < uint32(h))
	if uint32(e) < uint32(h) {
		goto W
	}
	bc = 1
X:
	m.StepsLeft = a - 1
	bd = Fn2646(m, bc, e)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(bd)+8))
	be = e + 1
	if uint32(e) < uint32(h) {
		goto Y
	}
	E = be - h
Z:
	if E != 0 {
		goto aa
	}
ab:
	if uint32(e) < uint32(h) {
		goto ac
	}
	bf = be
ad:
	bg = 1
	bh = l - bg
	bi = *(*int32)(unsafe.Add(b, uint32(c)+8))
	au = bh
	F = at + bf - bg
	av = bi
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au != 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(bi+bh<<2)))
	aw = b3
	G = F
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(E+at) <= uint32(G) {
		goto ah
	}
	m.StepsLeft = a - 1
	Fn9527(m, o)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	d = bd
	goto d
U:
	bV = *(*int32)(unsafe.Add(b, uint32(ao)))
	*(*int32)(unsafe.Add(b, uint32(an))) = bV
	a2 = 4
	am = am - 1
	an = an + a2
	ao = ao + a2
	goto T
V:
	a3 = c + 12
	B = c + 4
	bW = *(*int32)(unsafe.Add(b, uint32(a3)))
	m.StepsLeft = a - 1
	p = Fn2654(m, a3, z, bW, z, B)
	b = m.M
	a = m.StepsLeft
	if A&2 == 0 {
		z = p
		A = ap
		goto f
	}
	aq = c + 8
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(b, uint32(aq)))
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	D = l + p
	a6 = 1
	if base.B2i32(l != a6)|base.B2i32(p != a6) == 0 {
		goto ai
	}
	m.StepsLeft = a - 1
	Fn2660(m, a5, l, a4, p, C, D)
	b = m.M
	a = m.StepsLeft
g:
	a9 = *(*int32)(unsafe.Add(b, uint32(B)))
	as = a9 + D<<2 - 4
	ba = D + 1
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ba - 1
	bZ = *(*int32)(unsafe.Add(b, uint32(as)))
	if bZ == 0 {
		as = as - 4
		ba = bb
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(aq)))
	*(*int32)(unsafe.Add(b, uint32(aq))) = a9
	*(*int32)(unsafe.Add(b, uint32(B))) = b0
	z = p
	A = ap
	l = bb
	goto f
ai:
	bX = *(*int32)(unsafe.Add(b, uint32(a4)))
	bY = *(*int32)(unsafe.Add(b, uint32(a5)))
	ar = bX * bY
	*(*int32)(unsafe.Add(b, uint32(C))) = ar
	if D != 2 {
		goto g
	}
	a7 = 10000
	a8 = base.I32_div_u_s(ar, a7)
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = a8
	*(*int32)(unsafe.Add(b, uint32(C))) = ar - a8*a7
	goto g
W:
	bc = h - e
	goto X
Y:
	E = 0
	goto Z
aa:
	base.MemoryFill(m, at, int32(0), E)
	goto ab
ac:
	bf = h
	goto ad
af:
	bj = *(*int32)(unsafe.Add(b, uint32(av)))
	bk = 100
	bl = base.I32_div_u_s(bj, bk)
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(bj-bl*bk)+uint32(_consts[10]))))
	bn = 4
	bo = 3855
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(b, uint32(F-3))) = (bm<<(uint(bn)%32)|bm)&bo<<16 | (bp<<(uint(bn)%32)|bp)&bo
	bq = 4
	au = au - 1
	F = F - bq
	av = av + bq
	goto ae
ah:
	br = 10
	bs = base.I32_div_u_s(aw, br)
	b4 = aw - bs*br
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(b4)
	aw = bs
	G = G - 1
	goto ag
ak:
	ca = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	cb = Fn2671(m, d, ca)
	b = m.M
	a = m.StepsLeft
	if cb != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = base.B2i32(bK == 1) & f
am:
	if l1 < 0 {
		goto an
	}
	bz = 0
	m.StepsLeft = a - 1
	Fn2647(m, l2)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	bA = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(l3) < uint32(bA) {
		goto ao
	}
	bB = bA
ap:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bB
	bC = *(*int32)(unsafe.Add(b, uint32(l2)))
	ch = *(*int32)(unsafe.Add(b, uint32(bC)+4))
	m.StepsLeft = a - 1
	ci = Fn2671(m, bC, ch)
	b = m.M
	a = m.StepsLeft
	if ci == 0 {
		g = bz
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(cj)+16)) = 0
	g = bz
	goto a
e:
	goto ak
al:
	bx = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = bx
	goto am
an:
	cc = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	cd = Fn2637(m, cc, d, l2, aB)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2647(m, c+12)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	if cd != 0 {
		goto aq
	}
	by = 4
ar:
	g = by
	goto a
aq:
	by = 0
	goto ar
ao:
	bB = l3
	goto ap
}
func Fn3018(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, e, am, D, E, an, ao, w, F, G, ap, aq, ar, as, H, I int32
	var at, au, av, aw, J, K, ax, ay, az, c, d, f, x, L, N, O int32
	var k, P, aA, aB, aC, Q, R, aD, i, aE, aF, aG, l, aH, n, aI int32
	var aJ, aK, h, S, aL, y, aM, aN, aO, o, aP, aQ, T, aR, U, p int32
	var aS, V, q, aT, W, aU, r, aV, X, s, aW, aX, Y, aY, aZ, a0 int32
	var a1, Z, a2, a3, a4, a5, aa, t, a6, ab, ac, a7, ad, u, a8, a9 int32
	var ba, ae, bb, bc, bd, be, bf, z, A, bg, bh, g, af, bi, j, bj int32
	var bk, bl, bm, B, ag, v, bn, ah, bo, ai, aj, bp, bq, br, bs, bt int32
	var C, bu, ak, bv int32
	_, _ = bb, bp
	al = m.G0
	e = al - 80
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto n
	}
	D = 75561076
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 76
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = e + 72
	m.StepsLeft = b - 1
	an = Fn9652(m, am, 8881378, e+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = w - 16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+76))
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	I = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if I == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+72))
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	K = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if K == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	x = w - 12
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L != 0 {
		goto s
	}
t:
	O = 10868552
u:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if P == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P == aA {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2687(m, 4, k)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 80
	m.StepsLeft = b
	return
n:
	D = 75561124
	goto o
a:
	m.StepsLeft = b
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
q:
	at = *(*int32)(unsafe.Add(a, uint32(H)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, e+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, e+32)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N != 0 {
		O = N
		goto u
	}
	goto t
g:
	if l2 != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if (base.B2i32(14 < uint32(Y))|int32(base.Ui32(int32(10855))>>(uint(Y)%32)))&1 == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aZ = Fn3014(m, c, d, k, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(a1 == Z)^base.B2i32(a2 != Z) == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a4 == c {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2687(m, 8, k)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ba != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ae == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bb = Fn12437(m, d, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn3010(m, d, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf == 11 {
		goto A
	}
	if d == f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if B == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ag != 0 {
		goto C
	}
D:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+44))
	ai = bo
E:
	aj = ai
F:
	m.StepsLeft = b - 1
	bp = Fn12449(m, f, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l2 == 0 {
		goto G
	}
i:
	if aj != f {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bt)+44)) = d
d:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if C == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ak = bu + 1
	if ak == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
j:
	m.StepsLeft = b - 1
	Fn3184(m, f, l1, F)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
H:
	if h != 1 {
		goto c
	}
	if c == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 0 {
		goto k
	}
	t = aa
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a6 == 1 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ab != 0 {
		t = ab
		goto I
	}
k:
	ac = 0
K:
	if ac != f {
		goto L
	}
	ad = f
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if u != 0 {
		goto N
	}
O:
	if base.B2i32(u != 0) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2686(m, 3, 8446872, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 1
	R = base.I32_rotl(aC-Q, int32(31))
	if (base.B2i32(6 < uint32(R))|int32(base.Ui32(int32(14))>>(uint(R)%32)))&Q != 0 {
		goto P
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(d == i) != 0 {
		n = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aE != aF {
		n = i
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == 9 {
		goto l
	}
	l = c
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		n = i
		goto e
	}
	if l == d {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	l = aH
	goto Q
P:
	m.StepsLeft = b - 1
	Fn2687(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
R:
	if n != 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if c != aJ {
		goto T
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if int32(1)<<(uint(h)%32)&18842 != 0 {
		goto U
	}
	S = 0
V:
	if S == 0 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch y - 9 {
	case 0, 4:
		goto X
	default:
	}
Y:
	if h == 14 {
		goto Z
	}
	if y != 13 {
		goto c
	}
aa:
	switch h - 11 {
	case 0:
		goto ab
	case 1, 2:
		goto c
	case 3:
		goto ac
	default:
		goto H
	}
e:
	goto R
l:
	n = -1
	goto e
S:
	m.StepsLeft = b - 1
	Fn2687(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn2687(m, 8, 1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
U:
	S = base.B2i32(uint32(h) <= 14)
	goto V
W:
	m.StepsLeft = b - 1
	Fn2687(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
X:
	if uint32(h-3) <= 1 {
		goto ad
	}
	switch y - 9 {
	case 0, 4:
		goto aa
	default:
		goto Y
	}
ad:
	m.StepsLeft = b - 1
	Fn2686(m, 3, 8447085, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	Fn2686(m, 3, 8446979, 1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == aV {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn2686(m, 3, 8446872, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
ab:
	aO = m.G0
	o = aO - 16
	m.G0 = o
	m.StepsLeft = b - 1
	aP = Fn2960(m, d, o+15)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		r = 0
		goto f
	}
	T = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if aR != T {
		r = T
		goto f
	}
	U = c + 12
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if p != 0 {
		goto ah
	}
	V = f
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if q != 0 {
		goto aj
	}
ak:
	if base.B2i32(q != 0) == 0 {
		r = 1
		goto f
	}
	W = 8446872
al:
	m.StepsLeft = b - 1
	Fn2686(m, 3, W, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	r = 0
f:
	m.G0 = o + 16
	if r != 0 {
		goto c
	}
	goto b
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if base.B2i32(p == f)|base.B2i32(aS != 1) != 0 {
		U = p + 24
		goto ag
	}
	W = 8446925
	goto al
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aT != 14 {
		V = q
		goto ai
	}
	goto ak
ae:
	X = f
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if s != 0 {
		goto an
	}
ao:
	if base.B2i32(s != 0) == 0 {
		goto c
	}
	goto af
an:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aW != 1 {
		X = s
		goto am
	}
	goto ao
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	m.StepsLeft = b - 1
	Fn2687(m, 3, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	ac = t
	goto K
L:
	m.StepsLeft = b - 1
	Fn2686(m, 3, 8446925, 1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a8 != 14 {
		ad = u
		goto M
	}
	goto O
A:
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	Fn12448(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto ap
	}
aq:
	if l2|base.B2i32(g == 0) != 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3235(m, bl, g, bh)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
ap:
	if A == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = g
as:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = z
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = bi
au:
	j = g
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == bj {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bk
	goto av
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	goto au
aw:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto aq
m:
	goto aw
B:
	aj = 0
	goto F
C:
	v = ag
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bn == 14 {
		ai = v
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ah != 0 {
		v = ah
		goto ax
	}
	goto D
G:
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3233(m, br, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, a7, c, a8, g, a9, at, Y, A, au, av, ba, e, v, G, L int32
	var w, H, N, aw, Z, j, k, O, l, bb, ax, bc, bd, B, ay, az int32
	var be, aa, bf, t, ab, bg, aA, bh, aB, P, ac, C, bi, aC, bj, aD int32
	var Q, bk, aE, D, ad, bl, aF, E, F, aG, aH, aI, aJ, aK, ae, R int32
	var af, ag, bm, bn, aL, ah, aM, aN, aO, aP, ai, S, aj, ak, bo, bp int32
	var aQ, aR, aS, aT, aU, aV, al, T, am, an, bq, br, aW, U, h, bs int32
	var aX, aY, bt, bu, ao, bv, f, x, I, V, y, J, W, aZ, ap, n int32
	var o, a0, p, bw, a1, bx, by, K, X, a2, a3, q, r, aq, ar, as int32
	var z, s, a4, bz, bA, u, bB, a5, bC, bD, bE, bF, bG, bH, bI, a6 int32
	var i int32
	d = 0
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = a8
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(g) {
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	at = a9 - 9
	if base.B2i32(23 < uint32(at))|base.B2i32(int32(1)<<(uint(at)%32)&8388627 == 0) != 0 {
		goto k
	}
	g = g + 1
	goto s
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
e:
	if s != 0 {
		goto t
	}
u:
	bA = *(*int32)(unsafe.Add(b, uint32(c)+4))
	u = bA
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(u) {
		goto l
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	a5 = bB - 9
	if base.B2i32(23 < uint32(a5))|base.B2i32(int32(1)<<(uint(a5)%32)&8388627 == 0) != 0 {
		goto l
	}
	u = u + 1
	goto v
i:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ar
	z = 0
	s = as
	goto e
j:
	ar = aq
	as = 0
	goto i
w:
	U = Y
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(U) {
		q = U
		r = d
		goto b
	}
	h = U
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(h) {
		goto m
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aX = bs - 9
	if base.B2i32(23 < uint32(aX))|base.B2i32(int32(1)<<(uint(aX)%32)&8388627 == 0) != 0 {
		goto m
	}
	h = h + 1
	goto y
z:
	aR = c + 4
	aS = 3
	aT = *(*int32)(unsafe.Add(b, uint32(aR)))
	aU = aS + aT
	if uint32(l1) < uint32(aU) {
		goto A
	}
	aV = aU
B:
	*(*int32)(unsafe.Add(b, uint32(aR))) = aV
	al = 8679774
	T = aT
	am = aS
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(am == 0)|base.B2i32(uint32(l1) <= uint32(T)) != 0 {
		aW = 1
		goto D
	}
	an = 1
	bq = int32(*(*int8)(unsafe.Add(b, uint32(al))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bq == br {
		al = al + an
		T = T + an
		am = am - an
		goto C
	}
	aW = 0
D:
	z = 1
	s = aW
	goto e
E:
	ah = 4
	aM = c + ah
	aN = *(*int32)(unsafe.Add(b, uint32(aM)))
	aO = ah + aN
	if uint32(l1) < uint32(aO) {
		goto F
	}
	aP = aO
G:
	*(*int32)(unsafe.Add(b, uint32(aM))) = aP
	ai = 8694172
	S = aN
	aj = ah
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(aj == 0)|base.B2i32(uint32(l1) <= uint32(S)) != 0 {
		aQ = 1
		goto I
	}
	ak = 1
	bo = int32(*(*int8)(unsafe.Add(b, uint32(ai))))
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bo == bp {
		ai = ai + ak
		S = S + ak
		aj = aj - ak
		goto H
	}
	aQ = 0
I:
	z = 1
	s = aQ
	goto e
J:
	aG = c + 4
	aH = 3
	aI = *(*int32)(unsafe.Add(b, uint32(aG)))
	aJ = aH + aI
	if uint32(l1) < uint32(aJ) {
		goto K
	}
	aK = aJ
L:
	*(*int32)(unsafe.Add(b, uint32(aG))) = aK
	ae = 8631126
	R = aI
	af = aH
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(af == 0)|base.B2i32(uint32(l1) <= uint32(R)) != 0 {
		aL = 1
		goto N
	}
	ag = 1
	bm = int32(*(*int8)(unsafe.Add(b, uint32(ae))))
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bm == bn {
		ae = ae + ag
		R = R + ag
		af = af - ag
		goto M
	}
	aL = 0
N:
	z = 1
	s = aL
	goto e
O:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = g + base.B2i32(bf == 45)
	ab = d
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(t) {
		goto n
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if uint32((bg-58)&255) < 246 {
		goto n
	}
	aA = 1
	t = t + aA
	ab = aA
	goto P
Q:
	if l1 != g {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	i = d
	goto a
k:
	goto Q
R:
	if 500 < uint32(l3) {
		i = d
		goto a
	}
	Y = g + 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = Y
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == 123 {
		goto w
	}
	if A != 91 {
		goto S
	}
	O = Y
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(O) {
		aq = O
		goto j
	}
	l = O
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(l) {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	ax = bb - 9
	if base.B2i32(23 < uint32(ax))|base.B2i32(int32(1)<<(uint(ax)%32)&8388627 == 0) != 0 {
		goto o
	}
	l = l + 1
	goto U
S:
	if A == 102 {
		goto E
	}
	if A == 110 {
		goto J
	}
	if A == 116 {
		goto z
	}
	if A != 34 {
		goto O
	}
	au = 4
	av = c + au
	ba = *(*int32)(unsafe.Add(b, uint32(av)))
	e = ba
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 0
	if uint32(l1) <= uint32(e) {
		j = e
		k = v
		goto c
	}
	G = e + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if L != 92 {
		goto V
	}
	if l1 == G {
		j = G
		k = v
		goto c
	}
	w = e + 2
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	switch H - 110 {
	case 0, 4, 6:
		e = w
		goto g
	case 1, 2, 3, 5:
		j = w
		k = v
		goto c
	case 7:
		goto W
	default:
	}
	switch H - 98 {
	case 0, 4:
		e = w
		goto g
	case 1, 2, 3:
		j = w
		k = v
		goto c
	default:
	}
	if base.B2i32(H == 34)|base.B2i32(H == 47)|base.B2i32(H == 92) != 0 {
		e = w
		goto g
	}
	j = w
	k = v
c:
	*(*int32)(unsafe.Add(b, uint32(av))) = j
	z = au
	s = k
	goto e
X:
	j = aw + 3
	k = 0
	goto c
Y:
	j = G
	k = 1
	goto c
Z:
	if L != 34 {
		e = G
		goto g
	}
	goto Y
V:
	if L != 0 {
		goto Z
	}
	j = G
	k = L
	goto c
W:
	if l1-w < 4 {
		goto aa
	}
	N = v
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = N + e
	if N == 4 {
		e = e + 6
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aw+2))))
	if base.B2i32(base.B2i32(245 < uint32((Z-58)&255))|base.B2i32(uint32(Z-97) < 6) == 0)&base.B2i32(5 < uint32(Z-65)) != 0 {
		goto X
	}
	N = N + 1
	goto ab
aa:
	j = l1
	k = v
	goto c
ac:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	if l1 == l {
		aq = l
		goto j
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if bc != 93 {
		goto ad
	}
	az = l
ae:
	be = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	aa = 1
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = be + aa
	ar = az + aa
	as = aa
	goto i
o:
	goto ac
af:
	O = B + 1
	goto T
ad:
	m.StepsLeft = a - 1
	bd = Fn3411(m, c+8, l1, l2, l3+2)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(bd == 0)|base.B2i32(B == l1) != 0 {
		aq = B
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ay == 44 {
		goto af
	}
	if ay != 93 {
		ar = B
		as = 0
		goto i
	}
	az = B
	goto ae
ag:
	if l1 == t {
		goto ah
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aB = base.B2i32(bh == 46)
	P = t
	ac = ab
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = P + aB
	if uint32(l1) <= uint32(C) {
		goto p
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if uint32((bi-58)&255) < 246 {
		goto p
	}
	aC = 1
	P = P + aC
	ac = aC
	goto ai
n:
	goto ag
f:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = E
	z = 2
	s = F
	goto e
ah:
	E = t
	F = ab
	goto f
aj:
	if base.B2i32(ac == 0)|base.B2i32(l1 == C) != 0 {
		E = C
		F = ac
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bj|32 != 101 {
		goto ak
	}
	aD = P + aB
	Q = aD + 1
	if l1 == Q {
		goto al
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	switch bk - 43 {
	case 0, 2:
		goto am
	default:
		aE = Q
	}
an:
	D = aE
	ad = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(D) {
		E = D
		F = ad
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if uint32((bl-58)&255) < 246 {
		E = D
		F = ad
		goto f
	}
	aF = 1
	D = D + aF
	ad = aF
	goto ao
p:
	goto aj
ak:
	E = C
	F = 1
	goto f
al:
	E = Q
	F = 0
	goto f
am:
	aE = aD + 2
	goto an
K:
	aK = l1
	goto L
F:
	aP = l1
	goto G
A:
	aV = l1
	goto B
b:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	z = 3
	s = r
	goto e
ap:
	q = K
	r = d
	goto b
aq:
	q = h + 1
	r = d
	goto b
ar:
	q = p + 1
	r = d
	goto b
as:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = K
	q = X
	r = d
	goto b
q:
	q = a3
	r = 1
	goto b
at:
	if a2 != 125 {
		goto as
	}
	a3 = X
	goto q
au:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if l1 == h {
		q = h
		r = d
		goto b
	}
	aY = h + 1
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bt == 125 {
		goto av
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aY
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bu != 34 {
		goto aq
	}
	ao = c + 12
	bv = *(*int32)(unsafe.Add(b, uint32(ao)))
	f = bv
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 0
	if uint32(l1) <= uint32(f) {
		n = f
		o = x
		goto d
	}
	I = f + 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if V != 92 {
		goto aw
	}
	if l1 == I {
		n = I
		o = x
		goto d
	}
	y = f + 2
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	switch J - 110 {
	case 0, 4, 6:
		f = y
		goto h
	case 1, 2, 3, 5:
		n = y
		o = x
		goto d
	case 7:
		goto ax
	default:
	}
	switch J - 98 {
	case 0, 4:
		f = y
		goto h
	case 1, 2, 3:
		n = y
		o = x
		goto d
	default:
	}
	if base.B2i32(J == 34)|base.B2i32(J == 47)|base.B2i32(J == 92) != 0 {
		f = y
		goto h
	}
	n = y
	o = x
d:
	*(*int32)(unsafe.Add(b, uint32(ao))) = n
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o == 0 {
		q = a0
		r = d
		goto b
	}
	p = a0
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(p) {
		goto r
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	a1 = bw - 9
	if base.B2i32(23 < uint32(a1))|base.B2i32(int32(1)<<(uint(a1)%32)&8388627 == 0) != 0 {
		goto r
	}
	p = p + 1
	goto ay
m:
	goto au
av:
	a3 = aY
	goto q
az:
	n = aZ + 3
	o = 0
	goto d
aA:
	n = I
	o = 1
	goto d
aB:
	if V != 34 {
		f = I
		goto h
	}
	goto aA
aw:
	if V != 0 {
		goto aB
	}
	n = I
	o = V
	goto d
ax:
	if l1-y < 4 {
		goto aC
	}
	W = x
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = W + f
	if W == 4 {
		f = f + 6
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(aZ+2))))
	if base.B2i32(base.B2i32(245 < uint32((ap-58)&255))|base.B2i32(uint32(ap-97) < 6) == 0)&base.B2i32(5 < uint32(ap-65)) != 0 {
		goto az
	}
	W = W + 1
	goto aD
aC:
	n = l1
	o = x
	goto d
aE:
	if p == l1 {
		q = p
		r = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p + 1
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if bx != 58 {
		goto ar
	}
	m.StepsLeft = a - 1
	by = Fn3411(m, ao, l1, l2, l3+2)
	b = m.M
	a = m.StepsLeft
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if base.B2i32(by == 0)|base.B2i32(K == l1) != 0 {
		goto ap
	}
	X = K + 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = X
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if a2 == 44 {
		U = X
		goto x
	}
	goto at
r:
	goto aE
t:
	a4 = l2 + z<<2
	bz = *(*int32)(unsafe.Add(b, uint32(a4)))
	*(*int32)(unsafe.Add(b, uint32(a4))) = bz + 1
	goto u
aF:
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	if l3 != 0 {
		goto aG
	}
	if s == 0 {
		i = d
		goto a
	}
	if u == l1 {
		goto aH
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bE != bF {
		i = d
		goto a
	}
	m.StepsLeft = a - 1
	bG = Fn3411(m, c+4, l1, l2, 1)
	b = m.M
	a = m.StepsLeft
	if bG == 0 {
		i = d
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if bH != 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if bI != 0 {
		goto aJ
	}
	a6 = 0
aK:
	i = a6
	goto a
l:
	goto aF
aG:
	i = s
	goto a
aH:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if bC == 0 {
		bD = *(*int32)(unsafe.Add(b, uint32(l2)+12))
		i = base.B2i32(bD != 0)
		goto a
	}
	i = 1
	goto a
aI:
	i = 2
	goto a
aJ:
	a6 = 2
	goto aK
}
func Fn3849(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var d, c, g, r, h, s, C, j, u, Z, D, E, aa, e, k, v int32
	var ab, F, G, ac, i, l, w, ad, H, I, ae, f, n, x, af, J int32
	var K, ag, t, o, y, ah, L, N, ai, p, q, z, aj, O, P, ak int32
	var Q, W, X, Y, R, A, S, B, al, T, U, V, am int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= C {
		goto a
	}
	j = C
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s < j {
		goto a
	}
	u = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u <= g {
		goto o
	}
	j = j + 1
	goto m
b:
	if s <= e {
		goto c
	}
	k = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k < e {
		goto c
	}
	v = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v <= g {
		goto r
	}
	k = k - 1
	goto p
a:
	e = C
	goto b
o:
	Z = *(*int32)(unsafe.Add(b, uint32(h+j<<2)))
	D = c
	E = Z + u<<6 + c<<1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(D <= d) {
		u = u + 1
		goto n
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if aa == 0 {
		D = D + 1
		E = E + 2
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	e = j
	goto b
d:
	if g <= r {
		goto e
	}
	l = r
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < l {
		goto e
	}
	w = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w <= i {
		goto v
	}
	l = l + 1
	goto t
c:
	i = s
	goto d
r:
	ab = *(*int32)(unsafe.Add(b, uint32(h+k<<2)))
	F = c
	G = ab + v<<6 + c<<1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(F <= d) {
		v = v + 1
		goto q
	}
	ac = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if ac == 0 {
		F = F + 1
		G = G + 2
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = k
	i = k
	goto d
f:
	if g <= f {
		goto g
	}
	n = g
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n < f {
		goto g
	}
	x = e
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x <= i {
		goto z
	}
	n = n - 1
	goto x
e:
	f = r
	goto f
v:
	ad = *(*int32)(unsafe.Add(b, uint32(h+w<<2)))
	H = c
	I = ad + l<<6 + c<<1
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(H <= d) {
		w = w + 1
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(I))))
	if ae == 0 {
		H = H + 1
		I = I + 2
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	f = l
	goto f
h:
	if d <= c {
		goto i
	}
	o = c
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < o {
		goto i
	}
	y = e
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y <= i {
		goto D
	}
	o = o + 1
	goto B
g:
	t = g
	goto h
z:
	af = *(*int32)(unsafe.Add(b, uint32(h+x<<2)))
	J = c
	K = af + n<<6 + c<<1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(J <= d) {
		x = x + 1
		goto y
	}
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if ag == 0 {
		J = J + 1
		K = K + 2
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = n
	t = n
	goto h
j:
	if d <= p {
		goto k
	}
	q = d
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q < p {
		goto k
	}
	z = e
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z <= i {
		goto H
	}
	q = q - 1
	goto F
i:
	p = c
	goto j
D:
	ah = *(*int32)(unsafe.Add(b, uint32(h+y<<2)))
	L = f
	N = ah + f<<6 + o<<1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(L <= t) {
		y = y + 1
		goto C
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(N))))
	if ai == 0 {
		L = L + 1
		N = N - -64
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = o
	p = o
	goto j
l:
	W = (t - f) * 12
	X = (i - e) << 4
	Y = (Q - p) << 3
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = W*W + X*X + Y*Y
	R = 0
	A = e
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A <= i {
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = R
	m.StepsLeft = a
	return
k:
	Q = d
	goto l
H:
	aj = *(*int32)(unsafe.Add(b, uint32(h+z<<2)))
	O = f
	P = aj + f<<6 + q<<1
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(O <= t) {
		z = z + 1
		goto G
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
	if ak == 0 {
		O = O + 1
		P = P - -64
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = q
	Q = q
	goto l
M:
	R = S
	A = A + 1
	goto J
K:
	S = R
	B = f
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t < B {
		goto M
	}
	al = *(*int32)(unsafe.Add(b, uint32(h+A<<2)))
	T = al + B<<6 + p<<1
	U = S
	V = p
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(V <= Q) {
		S = U
		B = B + 1
		goto N
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(T))))
	T = T + 2
	U = U + base.B2i32(am != 0)
	V = V + 1
	goto O
}
func Fn4500(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, f, aJ, aK, V, aL, W, aM, X, aN, aO, B, aP, aQ, Y int32
	var Z, aR, aa, aS, ab, ac, ad, aT, C, aU, aV, ae, p, j, c, aW int32
	var k, aX, aY, aZ, a0, a1, a2, af, ag, a3, a4, a5, h, ah, ai, a6 int32
	var q, a7, aj, g, a8, a9, ak, D, E, ba, bb, l, bc, n, r, bd int32
	var al, am, an, ao, ap, s, t, aq, u, be, ar, v, bf, as, F, at int32
	var bg, bh, bi, bj, au, bk, av, aw, G, w, H, I, ax, J, ay, bl int32
	var K, L, N, az, aA, aB, O, aC, P, aD, aE, bm, Q, bn, x, bo int32
	var d, bp, bq, y, br, i, bs, bt, bu, bv, z, bw, bx, by, e, bz int32
	var bA, A, bB, bC, bD, bE, bF, aF, aG, R, S, T, U, bG int32
	var aH, bH, bI, bJ int64
	_, _ = aY, bB
	o = 0
	aI = m.G0
	f = aI - 208
	m.G0 = f
	m.StepsLeft = b - 1
	Fn4267(m, o)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 3 {
		goto o
	}
	W = l0 + 48
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 6 {
		goto p
	}
	X = 1
	m.StepsLeft = b - 1
	aN = Fn9632(m, W, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		aF = W
		aG = X
		goto h
	}
p:
	B = l0 - -64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP == 6 {
		goto q
	}
	Y = 2
	m.StepsLeft = b - 1
	Z = Fn9632(m, B, Y)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if Z == 0 {
		aF = B
		aG = Y
		goto h
	}
	aa = Z
r:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aS - 2 {
	case 0:
		goto s
	case 1:
		C = 1
		goto d
	default:
	}
	ab = 3
	ac = l0 + 80
	m.StepsLeft = b - 1
	ad = Fn9636(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ad != 2 {
		goto t
	}
	R = ac
	S = ab
	T = 2
	U = 9
i:
	m.StepsLeft = b - 1
	Fn9615(m, U, S, 0, T, R)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
j:
	m.G0 = f + 208
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	V = 3
	m.StepsLeft = b - 1
	Fn9614(m, V, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = o
	S = o
	T = o
	U = 1
	goto i
h:
	R = aF
	S = aG
	T = 4
	U = 9
	goto i
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = aQ
	goto r
d:
	m.StepsLeft = b - 1
	Fn22003(m, f, aa+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ae = 0
	p = m.G0
	j = p + -64
	m.G0 = j
	c = f + 204
	m.StepsLeft = b - 1
	Fn22024(m, p+-56, aV, 1, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn23177(m, 0, 8832664, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn23164(m, k, 8832858, k, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	a1 = Fn23164(m, k, a0, 0, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(k == 0)|base.B2i32(af != 2) != 0 {
		goto u
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	m.StepsLeft = b - 1
	a3 = Fn23164(m, k, 8990160, ag, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	h = a3
	ah = a5
v:
	if 0 < ah {
		d = ae
		goto b
	}
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= ai {
		goto w
	}
	aj = ai
x:
	g = aj
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < a8 {
		d = g
		goto b
	}
	if h == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ak = a9
A:
	if ak <= 0 {
		goto e
	}
	D = ae
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn23154(m, h, D, p+-60, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	l = Fn21883(m, bb+1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if l == 0 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if n <= 0 {
		goto k
	}
	if n&1 != 0 {
		goto D
	}
	an = E
	ao = l
	ap = n
E:
	if n == 1 {
		goto k
	}
	s = an
	t = ao
	aq = ap + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(u) <= 127 {
		goto G
	}
H:
	ar = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if uint32(v) <= 127 {
		goto J
	}
K:
	as = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(as)
	F = 2
	at = aq - F
	if F < at {
		s = s + 4
		t = t + F
		aq = at
		goto F
	}
k:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l+bg))) = uint8(bh)
	m.StepsLeft = b - 1
	Fn23651(m, g, l, 1, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bj {
		goto e
	}
	au = D + 1
	if h == 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+108))
	av = bk
N:
	if au < av {
		D = au
		goto B
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if C|base.B2i32(0 < aw) != 0 {
		x = aw
		goto c
	}
	G = 57610336
	w = 17
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	I = Fn26287(m, H)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ax == 0 {
		goto f
	}
	J = ax
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	bl = Fn26287(m, ay)
	a = m.M
	b = m.StepsLeft
	if bl != I {
		goto l
	}
	K = 0
	if I == K {
		P = K
		goto m
	}
	L = H
	N = ay
	az = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aA == aB {
		goto R
	}
	P = aA - aB
m:
	if P != 0 {
		goto l
	}
	aE = 1
S:
	if aE == 0 {
		goto T
	}
	if w == 0 {
		goto U
	}
V:
	G = G + 4
	w = w - 1
	goto O
t:
	C = base.B2i32(ad != 0)
	goto d
s:
	C = 0
	goto d
g:
	m.StepsLeft = b - 1
	bB = Fn21985(m, f)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if A == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4321(m, A, l1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto j
b:
	m.StepsLeft = b - 1
	Fn23139(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23139(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	y = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d == y)|base.B2i32(y < br) != 0 {
		z = y
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn21883(m, 28)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if i == 0 {
		goto X
	}
	if d != 0 {
		goto Y
	}
Z:
	bH = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bH
	bv = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bv
	bI = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	z = i
n:
	m.StepsLeft = b - 1
	Fn21835(m, p+-56)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.G0 = j - -64
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bx {
		goto aa
	}
	m.StepsLeft = b - 1
	e = Fn21883(m, 112)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if e != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	A = 0
	goto g
u:
	h = a1
	ah = af
	goto v
w:
	m.StepsLeft = b - 1
	q = Fn21883(m, 16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if q != 0 {
		aH = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = aH
		*(*int64)(unsafe.Add(a, uint32(q))) = aH
		aj = q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	g = 0
	goto y
z:
	ak = 0
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto e
D:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(r) <= 127 {
		goto ac
	}
ad:
	al = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	am = 1
	an = E + 2
	ao = l + am
	ap = n - am
	goto E
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[15])))
	if int32(uint32(bd)>>(uint(r)%32))&1 != 0 {
		al = r
		goto ae
	}
	goto ad
G:
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[15])))
	if int32(uint32(be)>>(uint(u)%32))&1 != 0 {
		ar = u
		goto I
	}
	goto H
J:
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[15])))
	if int32(uint32(bf)>>(uint(v)%32))&1 != 0 {
		as = v
		goto L
	}
	goto K
M:
	av = 0
	goto N
c:
	if x <= 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn23652(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = 0
	goto b
U:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	x = bn
	goto c
f:
	aE = 0
	goto S
l:
	aD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aD != 0 {
		J = aD
		goto P
	}
	goto f
R:
	O = 1
	aC = az - O
	if aC != 0 {
		L = L + O
		N = N + O
		az = aC
		goto Q
	}
	P = K
	goto m
T:
	m.StepsLeft = b - 1
	Fn23651(m, g, H, 0, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		x = Q
		goto c
	}
	if w != 0 {
		goto V
	}
	x = Q
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	m.StepsLeft = b - 1
	Fn23652(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	z = y
	goto n
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn22770(m, z)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	A = 0
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 32
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = 25697772
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25677816
	A = e
	goto g
W:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+204))
	m.StepsLeft = b - 1
	Fn4273(m, bD, 8757730)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto j
}
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ap, c, aq, ar, as, at, A, N, au, B, t, u, O, av, P int32
	var Q, aw, f, g, C, ax, ay, k, R, az, S, v, T, aA, U, V int32
	var aB, aC, w, aD, aE, h, i, r, D, E, W, X, Y, aF, Z, aa int32
	var l, j, n, o, p, aG, ab, aH, ac, aI, ad, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, ae, x, aR, F, aS, G, e, aT, aU, aV, af, s, aW int32
	var aX, aY, aZ, a0, a1, a2, ag, a3, ah, a4, a5, a6, a7, a8, a9, ai int32
	var ba, bb, bc, bd, be, bf, bg, bh, aj, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, q, br, bs, bt, y, bu, bv, bw, bx, ak, H, I, J, K int32
	var by int32
	var bz, al, bA, bB, am, bC int64
	var z, an, ao, L float64
	_, _, _ = aM, aW, a1
	d = 0
	ap = m.G0
	c = ap - 368
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l2 == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ar) < 3 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8812086, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	if at != 0 {
		goto b
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) <= 6 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn12115(m, 8476290, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = c + 368
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = f
	C = f<<4 + c + 264
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto r
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ax == 1 {
		goto s
	}
	if g == 4 {
		goto t
	}
	if 2 < uint32(g) {
		goto u
	}
	k = g
v:
	if 7 <= uint32(f) {
		goto w
	}
	if f == 0 {
		goto x
	}
	v = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch T - 6 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
	if T != 1 {
		goto k
	}
	h = d
	i = d
e:
	r = 1
	D = 0
	if f == r {
		l = k
		j = D
		n = r
		o = h
		p = i
		goto c
	}
	E = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 6 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z == 0 {
		l = k
		j = D
		n = r
		o = h
		p = i
		goto c
	}
	aa = Z
B:
	l = k
	j = aa + 16
	n = r
	o = h
	p = i
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aG - 8
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aH != 0 {
		goto C
	}
	if n == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ad = Fn4462(m, p, o, 0, 1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ad == 0 {
		goto E
	}
	if j == 0 {
		goto F
	}
	ae = j
G:
	m.StepsLeft = b - 1
	x = Fn21883(m, 648)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if x != 0 {
		goto H
	}
I:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if ag <= 0 {
		ak = x
		goto l
	}
	m.StepsLeft = b - 1
	Fn4273(m, ag, 8726906)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = x
J:
	if l2 == 0 {
		goto K
	}
L:
	if y == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
n:
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	au = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if uint32(au) < uint32(A) {
		goto M
	}
	B = A
	t = c + 272
	u = N + 48
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto O
	}
	Q = 0
P:
	if Q != -1 {
		goto p
	}
	goto o
M:
	Q = -1
	goto P
O:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	O = 8
	av = *(*int32)(unsafe.Add(a, uint32(u+O)))
	*(*int32)(unsafe.Add(a, uint32(t+O))) = av
	*(*int64)(unsafe.Add(a, uint32(t))) = bz
	P = 16
	B = B - 1
	t = t + P
	u = u + P
	goto N
f:
	m.StepsLeft = b - 1
	Fn9615(m, I, J, 0, H, K)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 260
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 256
	w = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w | 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w | 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	aD = Fn9652(m, f, 8631388, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	l = g
	j = 0
	n = d
	o = d
	p = d
	goto c
r:
	k = f >> 31 & f
	goto v
s:
	g = g - 1
	C = C - 16
	goto q
t:
	m.StepsLeft = b - 1
	Fn12115(m, 9008852, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
w:
	R = 0
	m.StepsLeft = b - 1
	Fn9614(m, R, 6)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = 0
	H = S
	I = 1
	J = S
	K = R
	goto f
x:
	l = k
	j = 0
	n = 1
	o = d
	p = d
	goto c
z:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	h = d
	i = aC
	goto e
k:
	U = 1
	m.StepsLeft = b - 1
	V = Fn9632(m, v, U)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if V != 0 {
		h = V
		i = d
		goto e
	}
	H = 35
	I = 9
	J = U
	K = v
	goto f
y:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	h = aA
	i = d
	goto e
A:
	if W == 1 {
		l = k
		j = D
		n = r
		o = h
		p = i
		goto c
	}
	X = 2
	m.StepsLeft = b - 1
	Y = Fn9632(m, E, X)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if Y != 0 {
		aa = Y
		goto B
	}
	H = 5
	I = 9
	J = X
	K = E
	goto f
C:
	ac = 0
	m.StepsLeft = b - 1
	Fn12112(m, ac, 8779324, ac)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ak
	goto b
d:
	br = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	bs = Fn4551(m, q, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		ak = q
		goto l
	}
	y = q
	goto J
g:
	q = 0
	goto d
Q:
	m.StepsLeft = b - 1
	aj = Fn21883(m, 648)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aj == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+240))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+244))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+260))
	m.StepsLeft = b - 1
	bp = Fn23913(m, aj, bj, bk, bl, bm, bn, bo, c+236)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	q = bp
	goto d
R:
	m.StepsLeft = b - 1
	ai = Fn21883(m, 648)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ai == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+240))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+244))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+248))
	be = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+256))
	m.StepsLeft = b - 1
	bg = Fn23912(m, ai, bb, bc, bd, be, bf, c+236)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	q = bg
	goto d
S:
	m.StepsLeft = b - 1
	ah = Fn21883(m, 648)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ah == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	a8 = Fn23911(m, ah, a5, a6, a7, c+236)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = a8
	goto d
D:
	switch l - 3 {
	case 0:
		goto S
	default:
		goto Q
	case 2:
		goto R
	}
E:
	aK = *(*int32)(unsafe.Add(a, _consts[16]))
	if aK == 0 {
		goto T
	}
U:
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12037(m, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
T:
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	aM = Fn10159(m, aL, 8794087, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto U
F:
	m.StepsLeft = b - 1
	aP = Fn4279(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ae = aP
	goto G
H:
	F = c + 32
	m.StepsLeft = b - 1
	Fn22003(m, F, ae)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = c + 236
	m.StepsLeft = b - 1
	e = Fn23437(m, x, ad, F, G)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+644)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(e)+640)) = 1582
	al = -4420782155791597568
	*(*int64)(unsafe.Add(a, uint32(e)+632)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+624)) = 2299161
	*(*int64)(unsafe.Add(a, uint32(e)+616)) = al
	*(*int32)(unsafe.Add(a, uint32(e))) = 57565540
	aV = m.G0
	af = 16
	s = aV - af
	m.G0 = s
	m.StepsLeft = b - 1
	aW = Fn26079(m, s)
	a = m.M
	b = m.StepsLeft
	bA = *(*int64)(unsafe.Add(a, uint32(s)))
	bB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + af
	am = 1000
	bC = base.I64_div_s(bB, am)
	z = base.F64_convert_i64_s(bA*am + bC)
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if aX <= 0 {
		goto V
	}
m:
	m.StepsLeft = b - 1
	a1 = Fn21985(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto I
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto m
V:
	an = float64(1.838821689216e+17)
	if base.F64_gt(z, an) != 0 {
		goto W
	}
	ao = float64(-1.84303902528e+17)
	if base.F64_lt(z, ao) != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	a0 = Fn22163(m, z)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		L = z
		goto i
	}
	goto h
i:
	*(*float64)(unsafe.Add(a, uint32(e)+232)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16777217
	base.MemoryFill(m, e+8, int32(0), int32(216))
	goto m
W:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if aY != 0 {
		L = an
		goto i
	}
	goto h
X:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if aZ != 0 {
		L = ao
		goto i
	}
	goto h
K:
	m.StepsLeft = b - 1
	Fn12037(m, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto L
}
func Fn4714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aV, c, aW, o, E, ae, F, G, H, p, af, I, J, ag, aX int32
	var q, aY, ah, ai, aZ, aj, r, ak, a0, a1, a2, s, a3, al, am, a4 int32
	var an, a5, t, ao, ap, a6, K, aq, u, ar, a7, as, at, a8, au, v int32
	var a9, ba, av, L, w, aw, ax, ay, bb, az, N, bc, aA, bd, f, g int32
	var h, i, be, l, bf, bg, bh, O, aB, aC, x, P, Q, aD, aE, aF int32
	var bi, aG, R, bj, aH, bk, aI, S, T, U, aJ, aK, aL, aM, bl, y int32
	var z, bm, bn, bo, bp, k, V, A, n, j, aN, e, bq, W, aO, X int32
	var Y, Z, B, aP, aa, ab, aQ, C, br, ac, aR, bs, bt, aS, ad, bu int32
	var bv, D, aT, bw, aU, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO int32
	_, _ = bz, bG
	d = 0
	aV = m.G0
	c = aV - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = d
	m.StepsLeft = a - 1
	Fn4267(m, d)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(E == 0)|base.B2i32(E != ae) != 0 {
		I = E
		J = ae
		goto h
	}
	F = l0 + 1
	G = 8756074
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if p == 0 {
		I = p
		J = H
		goto h
	}
	af = 1
	if p == H {
		F = F + af
		G = G + af
		goto q
	}
	I = p
	J = H
h:
	if I-J == 0 {
		goto r
	}
	if o&-2 != 2 {
		goto s
	}
	s = l1 + 48
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if a3 != 6 {
		goto t
	}
	an = *(*int32)(unsafe.Add(b, uint32(s)))
	if an != 0 {
		t = an
		goto i
	}
	a5 = *(*int32)(unsafe.Add(b, 12))
	K = a5
	aq = 0
u:
	u = l1 - -64
	ar = 16
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+72)))
	if a7 != 6 {
		goto v
	}
	au = *(*int32)(unsafe.Add(b, uint32(u)))
	if au != 0 {
		v = au
		goto j
	}
	av = 0
w:
	L = 0
	if o == 2 {
		l = L
		goto d
	}
	w = l1 + 80
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+88)))
	if aw != 6 {
		goto x
	}
	az = *(*int32)(unsafe.Add(b, uint32(w)))
	if az == 0 {
		l = L
		goto d
	}
	N = az
y:
	bc = *(*int32)(unsafe.Add(b, uint32(N)+12))
	aA = N + 16
	m.StepsLeft = a - 1
	bd = Fn26287(m, aA)
	b = m.M
	a = m.StepsLeft
	if bc == bd {
		l = aA
		goto d
	}
	f = w
	g = 17
	h = 3
	i = 9
b:
	m.StepsLeft = a - 1
	Fn9615(m, i, h, 0, g, f)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	j = 512
	aN = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn9576(m, aN, j<<1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aO = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(W == 0)|base.B2i32(W != aO) != 0 {
		aa = W
		ab = aO
		goto k
	}
	X = l0 + 1
	Y = 8756074
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if B == 0 {
		aa = B
		ab = Z
		goto k
	}
	aP = 1
	if B == Z {
		X = X + aP
		Y = Y + aP
		goto A
	}
	aa = B
	ab = Z
k:
	if aa-ab == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	bu = Fn21969(m, V, n, k, e, j, c+28)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	D = bu
C:
	aT = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if 0 < aT {
		goto D
	}
E:
	if j < D {
		j = D
		aN = e
		goto z
	}
	if A != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	aU = Fn4263(m, e, D, c+28)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aU != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	bz = Fn12087(m, c+24, 0, 8954419, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, uint32(c)+28))
	bC = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn4273(m, bB, bC)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn9527(m, bE)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	goto c
e:
	m.StepsLeft = a - 1
	bm = Fn4279(m)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bo = Fn9584(m, bm)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = bo
	V = y
	A = 1
	n = z
	goto f
l:
	m.StepsLeft = a - 1
	Fn9615(m, aJ, aM, 0, aL, aK)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
g:
	aJ = 9
	aK = S
	aL = T
	aM = U
	goto l
m:
	x = aC + 16
	P = 0
	if o == 1 {
		y = P
		z = x
		goto e
	}
	Q = l1 - -64
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+72)))
	if aD != 6 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(b, uint32(Q)))
	if aG == 0 {
		y = P
		z = x
		goto e
	}
	R = aG
J:
	bj = *(*int32)(unsafe.Add(b, uint32(R)+12))
	aH = R + 16
	m.StepsLeft = a - 1
	bk = Fn26287(m, aH)
	b = m.M
	a = m.StepsLeft
	if bj == bk {
		k = aH
		V = 0
		A = d
		n = x
		goto f
	}
	aI = 2
K:
	S = Q
	T = 17
	U = aI
	goto g
r:
	if uint32(o-3) <= 4294967293 {
		goto L
	}
	q = l1 + 48
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if aY != 6 {
		goto M
	}
	aj = *(*int32)(unsafe.Add(b, uint32(q)))
	if aj != 0 {
		r = aj
		goto n
	}
	aC = 0
	goto m
L:
	ag = 1
	m.StepsLeft = a - 1
	Fn9614(m, ag, 2)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aJ = ag
	aK = d
	aL = d
	aM = d
	goto l
n:
	ak = 16
	a0 = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	a1 = Fn26287(m, r+ak)
	b = m.M
	a = m.StepsLeft
	if a0 == a1 {
		aC = r
		goto m
	}
	S = q
	T = ak
	U = 1
	goto g
M:
	ah = 1
	m.StepsLeft = a - 1
	ai = Fn9632(m, q, ah)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ai != 0 {
		r = ai
		goto n
	}
	S = q
	T = 16
	U = ah
	goto g
d:
	if 158 <= uint32(K) {
		goto N
	}
	if K != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	bg = Fn4279(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = bg
P:
	aB = av + 16
	if l != 0 {
		k = l
		V = O
		A = 0
		n = aB
		goto f
	}
	y = O
	z = aB
	goto e
s:
	m.StepsLeft = a - 1
	Fn9614(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = d
	g = d
	h = d
	i = 1
	goto b
i:
	ao = 16
	ap = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	a6 = Fn26287(m, t+ao)
	b = m.M
	a = m.StepsLeft
	if ap == a6 {
		K = ap
		aq = t
		goto u
	}
	f = s
	g = ao
	h = 1
	i = 9
	goto b
t:
	al = 1
	m.StepsLeft = a - 1
	am = Fn9632(m, s, al)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if am != 0 {
		t = am
		goto i
	}
	f = s
	g = 16
	h = al
	i = 9
	goto b
j:
	a9 = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	ba = Fn26287(m, v+16)
	b = m.M
	a = m.StepsLeft
	if a9 == ba {
		av = v
		goto w
	}
	f = u
	g = ar
	h = 2
	i = 9
	goto b
v:
	as = 2
	m.StepsLeft = a - 1
	at = Fn9632(m, u, as)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if at != 0 {
		v = at
		goto j
	}
	f = u
	g = ar
	h = as
	i = 9
	goto b
x:
	if aw == 1 {
		l = L
		goto d
	}
	ax = 3
	m.StepsLeft = a - 1
	ay = Fn9632(m, w, ax)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ay != 0 {
		N = ay
		goto y
	}
	f = w
	g = 17
	h = ax
	i = 9
	goto b
N:
	m.StepsLeft = a - 1
	Fn4273(m, 1, 8657485)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	goto c
O:
	O = aq + 16
	goto P
I:
	if aD == 1 {
		y = P
		z = x
		goto e
	}
	aE = 2
	m.StepsLeft = a - 1
	aF = Fn9632(m, Q, aE)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aF != 0 {
		R = aF
		goto J
	}
	aI = aE
	goto K
H:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l2))) = aU
	goto c
Q:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	m.StepsLeft = a - 1
	bG = Fn12087(m, c+24, 0, 8528047, c+16)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn4273(m, bI, bJ)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn9527(m, bL)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if e != 0 {
		goto R
	}
S:
	if A != 0 {
		goto T
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	goto c
B:
	aQ = 0
	C = c + 28
	if C == aQ {
		ad = aQ
		goto p
	}
	br = *(*int32)(unsafe.Add(b, uint32(C)))
	if br <= 0 {
		goto U
	}
	aS = 0
V:
	ad = aS
p:
	D = ad
	goto C
U:
	ac = 0
	if e|base.B2i32(j == ac) != 0 {
		goto W
	}
	aR = ac
X:
	if aR == 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	bs = Fn21965(m, 8668723, k, 25348391, 0, n, n, e, j, C)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aS = bs
	goto V
W:
	aR = base.B2i32(ac <= j)
	goto X
Y:
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	ad = 0
	goto p
D:
	if aT != 15 {
		goto Q
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	goto E
F:
	m.StepsLeft = a - 1
	Fn9527(m, k)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto G
R:
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = a - 1
	Fn9527(m, k)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, S, h, T, U, b, g, i, v, j, V, W, X, k, Y, w int32
	var Z, aa, x, e, ab, ac, ad, ae, y, af, ag, z, ah, l, ai, aj int32
	var ak, n, al, am, an, ao, o, ap, A, aq, ar, B, as, at, p, au int32
	var C, av, aw, D, d, q, E, ax, r, s, ay, F, az, aA, G, aB int32
	var H, I, aC, J, K, L, aD, N, aE, aF, f, aG, t, O, aH, u int32
	var aI, aJ, aK, aL, P, Q int32
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = R
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		Q = 0
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	b = U
	g = 0
	i = T
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch i {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(d+2) {
		f = d
		goto b
	}
	if b == 8722 {
		goto l
	}
	q = b
m:
	E = q - 65377
	if uint32(E) <= 62 {
		goto n
	}
	r = q
o:
	m.StepsLeft = c - 1
	s = Fn26562(m, r, -127570, 58487872, 65510, 63785, 58446064, 40865, -16416, 58435952, 8207, -334, 58434064, 939, 167, 13261)
	a = m.M
	c = m.StepsLeft
	if s == 65535 {
		goto e
	}
	if i != 2 {
		goto p
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + I
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 94
	K = base.I32_div_u_s(s&65535, J)
	L = 33
	aD = K + L
	*(*uint8)(unsafe.Add(a, uint32(aC+d))) = uint8(aD)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N + I
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = s - K*J + L
	*(*uint8)(unsafe.Add(a, uint32(N+aE))) = uint8(aF)
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aL + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	h = P
	goto g
f:
	m.StepsLeft = c
	return Q
q:
	Q = 15
	goto f
c:
	goto q
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = aG - base.I32_extend8_s(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH) < uint32(u+t) {
		goto c
	}
	if u != 0 {
		goto s
	}
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ + aK
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - base.I32_extend8_s(g)
	goto c
k:
	if uint32(b) <= 127 {
		goto u
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(at) < uint32(p+4) {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = au + p
	if b == 165 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 2118789147
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + 4
	goto a
j:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto w
	}
	x = 0
x:
	if x != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto y
	}
	if b != 8254 {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == al {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = 126
	*(*uint8)(unsafe.Add(a, uint32(am+n))) = uint8(an)
	goto a
i:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto A
	}
	v = 0
B:
	if v != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto C
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(X) < uint32(k+4) {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Y + k
	if b == 165 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 2118789147
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + 4
	goto a
A:
	v = base.B2i32(uint32(b) <= 27)
	goto B
C:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(W+j))) = uint8(b)
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1548363803
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 4
	goto a
w:
	x = base.B2i32(uint32(b) <= 27)
	goto x
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b == 92)|base.B2i32(b == 126) == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ad) < uint32(e+4) {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = ae + e
	af = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ag)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+ah+3))) = uint8(b)
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == ab {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ac+e))) = uint8(b)
	goto a
z:
	if b != 165 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == ai {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 92
	*(*uint8)(unsafe.Add(a, uint32(aj+l))) = uint8(ak)
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ao) < uint32(o+4) {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = ap + o
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ar)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 4
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+as+3))) = uint8(b)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1548363803
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av + 4
	goto a
l:
	q = 65293
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[22])))
	r = ax
	goto o
p:
	if uint32(D) < uint32(d+3) {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = ay + d
	az = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aA)
	G = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + H
	b = r
	g = g + H
	i = G
	goto h
r:
	m.StepsLeft = c
	return 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aI+t, O, u)
	goto t
}
func Fn5712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var U, az, n, V, aA, r, W, aB, E, L, F, c, e, s, o, N int32
	var aC, X, Y, Z, aa, ab, aD, j, ac, aE, aF, b, w, aG, x, ad int32
	var ae, y, af, ag, ah, aH, ai, aI, z, aj, ak, al, q, aJ, am, aK int32
	var aL, aM, aN, k, l, an, O, P, f, g, G, H, h, p, Q, I int32
	var R, t, u, i, A, aO, B, ao, ap, C, aq, ar, as, aP, at, aQ int32
	var D, au, av, aw, v, ax, S, J, K, ay, T int32
	U = 0
	az = m.G0
	n = az - 16
	m.G0 = n
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = V + aA
	W = l2 + l3<<2 - 4
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = l2
	L = base.B2i32(base.B2i32(aB == U) == U)
	F = V
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if L == 0 {
		goto l
	}
	h = E
	p = F
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(r) <= uint32(p))|base.B2i32(uint32(W) <= uint32(h)) != 0 {
		J = h
		K = p
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 15 {
		goto n
	}
	I = (Q - 33) & 255
	R = base.B2i32(89 < uint32(I))
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R|base.B2i32(t != 71) == 0 {
		u = 10528
		goto c
	}
	if R|base.B2i32(t != 69) == 0 {
		u = 10152
		goto c
	}
	if R|base.B2i32(t != 70) == 0 {
		u = 10246
		goto c
	}
	if base.B2i32(t != 79)|base.B2i32(76 < uint32(I)) == 0 {
		u = 10622
		goto c
	}
	if base.B2i32(t != 80)|base.B2i32(75 < uint32(I)) == 0 {
		u = 10904
		goto c
	}
	if base.B2i32(t != 81)|base.B2i32(61 < uint32(I)) != 0 {
		goto o
	}
	u = 10998
c:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	i = u + Q - 33
	A = n + 12
	if uint32(i-10153) <= 184 {
		goto p
	}
	if uint32(i-10529) <= 171 {
		goto q
	}
	if uint32(i-10905) <= 156 {
		goto r
	}
	aw = 0
s:
	v = aw
e:
	if v == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ax != 0 {
		goto u
	}
	S = h
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	h = S + 4
	p = p + 1
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - T
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = n + 16
	m.StepsLeft = d
	return (ay - l2) >> 2
w:
	ay = c
	T = e
	goto j
l:
	c = E
	e = F
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(r) <= uint32(e))|base.B2i32(uint32(W) <= uint32(c)) != 0 {
		goto w
	}
	s = e + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 27 {
		goto y
	}
	ab = base.I32_extend8_s(o)
	if 0 <= ab {
		goto z
	}
	if uint32((ab+95)&255) <= 62 {
		goto A
	}
	if s == r {
		goto B
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	j = e + 2
	ac = 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(ac)%32))+uint32(_consts[25]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(o<<(uint(ac)%32))+uint32(_consts[26]))))
	b = aE + aF
	if uint32(b) <= 137 {
		goto C
	}
	if uint32(b-10153) <= 908 {
		goto D
	}
	if uint32(b-1128) <= 93 {
		goto E
	}
	if 7807 < uint32(b) {
		goto F
	}
G:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[27]))))
	k = c
	l = aL
b:
	if l != 0 {
		goto H
	}
	an = -1
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	G = k
	H = j
g:
	c = G + 4
	e = H
	goto x
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	G = c
	H = f
	goto g
h:
	f = s
	g = P
	goto a
y:
	N = -1
	if s == r {
		P = N
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	X = e + 2
	if base.B2i32(aC == 36)&base.B2i32(X != r) == 0 {
		goto J
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	Z = e + 3
	aa = Y - 69
	if base.B2i32(12 < uint32(aa))|base.B2i32(int32(1)<<(uint(aa)%32)&7175 == 0) != 0 {
		f = Z
		g = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y
	E = c
	L = 1
	F = Z
	goto i
J:
	f = X
	g = N
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	G = c
	H = s
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 65216
	G = c
	H = s
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ay = c + 4
	T = s
	goto j
K:
	O = -1
	if base.B2i32(o == 160)|base.B2i32(uint32(o-253) < 3) != 0 {
		P = O
		goto h
	}
	if o != 128 {
		f = j
		g = O
		goto a
	}
	P = O
	goto h
k:
	k = c
	l = b + 48508
	goto b
F:
	if uint32(b-8272) <= 375 {
		goto L
	}
	if uint32(b-10716) <= 387 {
		goto M
	}
	if 1879 < uint32(b-8836) {
		goto K
	}
	goto k
C:
	switch b - 31 {
	case 0:
		f = j
		g = 65340
		goto a
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	switch b - 80 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if b == 60 {
		goto R
	}
	if b != 137 {
		goto G
	}
	f = j
	g = 65506
	goto a
Q:
	f = j
	g = 65505
	goto a
P:
	f = j
	g = 65504
	goto a
R:
	f = j
	g = 65293
	goto a
O:
	f = j
	g = 8741
	goto a
N:
	f = j
	g = 65374
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	w = n + 8
	if uint32(b-10153) <= 184 {
		goto S
	}
	if uint32(b-10529) <= 171 {
		goto T
	}
	if uint32(b-10905) <= 156 {
		goto U
	}
	al = 0
V:
	q = al
f:
	if q == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if am == 0 {
		k = c
		l = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	k = c + 4
	l = q
	goto b
S:
	if base.B2i32(b != 10263)&base.B2i32(9 < uint32(b-10275)) == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[28]))))
	if 57344 < uint32(x) {
		goto Y
	}
	ad = x
Z:
	if 61440 < uint32(x) {
		goto aa
	}
	ae = ad
ab:
	q = ae
	goto f
X:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[28]))))
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	q = 8419
	goto f
Y:
	ad = x | 983040
	goto Z
aa:
	ae = x | 65536
	goto ab
T:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[29]))))
	if 57344 < uint32(y) {
		goto ac
	}
	af = y
ad:
	if 61440 < uint32(y) {
		goto ae
	}
	ag = af
af:
	q = ag
	goto f
ac:
	af = y | 983040
	goto ad
ae:
	ag = y | 65536
	goto af
U:
	if uint32(b-11010) <= 9 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[30]))))
	if 57344 < uint32(z) {
		goto ah
	}
	aj = z
ai:
	if 61440 < uint32(z) {
		goto aj
	}
	ak = aj
ak:
	al = ak
	goto V
ag:
	ah = b << 1
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ah)+uint32(_consts[31]))))
	ai = 127397
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + ai
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ah)+uint32(_consts[32]))))
	q = aI + ai
	goto f
ah:
	aj = z | 983040
	goto ai
aj:
	ak = z | 65536
	goto ak
W:
	if 387 < uint32(b-10716) {
		goto k
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
	k = c
	l = aJ
	goto b
E:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[34]))))
	k = c
	l = aK
	goto b
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[35]))))
	k = c
	l = aM
	goto b
M:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
	k = c
	l = aN
	goto b
H:
	an = l
	goto I
d:
	E = J
	L = 0
	F = K
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	J = h + 4
	K = p + 1
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	J = h + 4
	K = p + 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	J = h
	K = p + 1
	goto d
p:
	if base.B2i32(i != 10263)&base.B2i32(9 < uint32(i-10275)) == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[28]))))
	if 57344 < uint32(B) {
		goto am
	}
	ao = B
an:
	if 61440 < uint32(B) {
		goto ao
	}
	ap = ao
ap:
	v = ap
	goto e
al:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[28]))))
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	v = 8419
	goto e
am:
	ao = B | 983040
	goto an
ao:
	ap = B | 65536
	goto ap
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[29]))))
	if 57344 < uint32(C) {
		goto aq
	}
	aq = C
ar:
	if 61440 < uint32(C) {
		goto as
	}
	ar = aq
at:
	v = ar
	goto e
aq:
	aq = C | 983040
	goto ar
as:
	ar = C | 65536
	goto at
r:
	if uint32(i-11010) <= 9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[30]))))
	if 57344 < uint32(D) {
		goto av
	}
	au = D
aw:
	if 61440 < uint32(D) {
		goto ax
	}
	av = au
ay:
	aw = av
	goto s
au:
	as = i << 1
	aP = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[31]))))
	at = 127397
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + at
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[32]))))
	v = aQ + at
	goto e
av:
	au = D | 983040
	goto aw
ax:
	av = D | 65536
	goto ay
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	S = h + 4
	goto v
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, as, c, at, Q, h, au, av, aw, k, R, ax, ay, az, S, aA int32
	var aB, aC, aD, j, d, aE, l, aF, aG, aH, aI, aJ, T, U, n, o int32
	var p, q, aK, aL, V, W, r, aM, aN, X, aO, Y, f, aP, s, aQ int32
	var aR, aS, aT, aU, aV, Z, e, g, aW, aX, aa, ab, ac, aY, aZ, a0 int32
	var a1, a2, t, a3, ad, u, v, w, a4, ae, a5, af, a6, x, y, z int32
	var ag, ah, ai, A, aj, B, a7, a8, ak, C, D, E, a9, al, ba, am int32
	var bb, F, G, H, an, ao, ap, I, aq, J, bc, K, L, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, ar, bm, bn, bo, bp, bq, br, bs, N, bt int32
	var bu, bv, bw, bx, O, by, i int32
	_, _ = be, bk
	P = 0
	as = m.G0
	c = as - 128
	m.G0 = c
	m.StepsLeft = b - 1
	at = Fn26287(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = 2
	m.StepsLeft = b - 1
	h = Fn6219(m, l1, at, P, Q, Q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	m.StepsLeft = b - 1
	R = Fn6274(m, h+16, aw, k, k, k)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	S = az - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9527(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if aB != 1 {
		goto h
	}
	if R != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 37, 8797785, c+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	i = 0
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 16, 8427882, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = P
	goto b
e:
	m.StepsLeft = b - 1
	Fn8363(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = O
	goto b
j:
	N = 0
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 27, 8390670, N)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+106)))
	if bu&32 == 0 {
		O = N
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn9527(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	O = N
	goto e
f:
	m.StepsLeft = b - 1
	Fn8363(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	i = 1
	goto b
h:
	j = 0
	m.StepsLeft = b - 1
	d = Fn6244(m, l0, l3, l1, 8418512, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if d == 0 {
		i = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aG != 0 {
		goto s
	}
k:
	m.StepsLeft = b - 1
	Fn8363(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 61, 9046071, c+32)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = j
	goto b
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+236)))
	if aC&128 != 0 {
		goto h
	}
	goto r
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ == 4 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn8363(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 44, 9045892, c+112)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = j
	goto b
v:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = 0
	m.StepsLeft = b - 1
	f = Fn6274(m, X+16, aO, Y, Y, c+124)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Z = 1
	e = aV - Z
	m.StepsLeft = b - 1
	g = Fn6277(m, f, s+17, e, 2, c+124, Z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+106)))
	if t&4 != 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+52))
	u = a3 * 24
	v = ad
	w = ad + 20
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+96))
	C = a8 * 24
	D = ak
	E = ak + 20
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto l
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a9 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(ba) < uint32(e) {
		goto c
	}
	am = al + 16
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = 0
	if e == F {
		J = F
		goto m
	}
	G = am
	H = bb + 17
	an = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao == ap {
		goto C
	}
	J = ao - ap
m:
	if J != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+am))))
	if bc != 47 {
		goto c
	}
	goto j
t:
	T = l + 16
	U = 8564924
	if T == U {
		goto D
	}
	n = T
	o = U
	p = 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto F
	}
	q = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[37]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[37]))))
	if V == W {
		n = n + q
		o = o + q
		p = p - q
		goto E
	}
	r = V - W
n:
	if r == 0 {
		goto v
	}
	goto u
D:
	r = 0
	goto n
F:
	r = 0
	goto n
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s + 17
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 27, 8529987, c+48)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn9527(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = j
	goto e
x:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = aX + 17
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ac != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 16, 8427625, c - -64)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn8363(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 27, 8533606, c+80)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn9527(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
l:
	if t&32 != 0 {
		goto I
	}
	bj = t | 6
	*(*uint16)(unsafe.Add(a, uint32(g)+106)) = uint16(bj)
	m.StepsLeft = b - 1
	bk = Fn6202(m, f, c+124)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ar == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bm
	m.StepsLeft = b - 1
	Fn9415(m, l0, l3, l2, 27, 8533724, c+96)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8363(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn9527(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto i
d:
	L = 24
	u = u - L
	v = v + L
	w = w + L
	goto y
z:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a4 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if uint32(a5) < uint32(e) {
		goto d
	}
	af = ae + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = 0
	if e == x {
		B = x
		goto o
	}
	y = af
	z = a6 + 17
	ag = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ah == ai {
		goto K
	}
	B = ah - ai
o:
	if B != 0 {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+af))))
	if a7 != 47 {
		goto d
	}
	goto j
K:
	A = 1
	aj = ag - A
	if aj != 0 {
		y = y + A
		z = z + A
		ag = aj
		goto J
	}
	B = x
	goto o
c:
	K = 24
	C = C - K
	D = D + K
	E = E + K
	goto A
C:
	I = 1
	aq = an - I
	if aq != 0 {
		G = G + I
		H = H + I
		an = aq
		goto B
	}
	J = F
	goto m
I:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	be = Fn11496(m, f+80, bd+17, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	Fn9527(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, g)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, c, bg, bh, bi, O, f, ao, bj, bk, ap, bl, aq, k, ar, bm int32
	var bn, P, Q, bo, as, R, at, w, x, bp, au, bq, br, av, S, aw int32
	var T, U, V, bs, bt, bu, bv, bw, ax, bx, by, ay, bz, l, az, bA int32
	var bB, W, X, bC, aA, Y, aB, y, z, bD, aC, bE, bF, aD, Z, aE int32
	var aa, aF, bG, bH, ab, aG, A, aH, g, j, B, bI, aI, C, ac, D int32
	var bJ, aJ, E, ad, F, bK, ae, G, af, H, bL, aK, aL, n, o, v int32
	var bM, I, ag, bN, aM, aN, aO, aP, ah, aQ, ai, r, s, J, aR, bO int32
	var aS, aT, t, bP, u, e, bQ, aU, bR, bS, bT, h, bU, bV, bW, bX int32
	var bY, bZ, b0, aV, b1, b2, b3, aW, b4, aX, K, d, b5, aY, aZ, aj int32
	var ak, a0, a1, b6, b7, a2, L, a3, N, a4, a5, al, b8, b9, a6, p int32
	var a7, ca, cb, cc, cd, ce, cf, cg, a8, am, ch, ci, i, cj, a9, ck int32
	var cl, cm, cn, ba, co, bb, an, cp, cq, bc, q, bd, be, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz int32
	_, _, _, _, _, _ = bm, bA, bX, ce, ct, cy
	bf = m.G0
	c = bf - 80
	m.G0 = c
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 76
	m.StepsLeft = b - 1
	bh = Fn9652(m, bg, 8870543, c - -64)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if f == 0 {
		goto s
	}
	aq = f + 88
	k = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ar == 0 {
		goto t
	}
	P = ar
u:
	Q = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(Q+(bo|P)<<2)))
	if as == -1 {
		goto g
	}
	R = as + Q
	at = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if at == k {
		T = R
		goto h
	}
	w = R
	x = at
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bp != P) != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if au != bq {
		goto i
	}
	m.StepsLeft = b - 1
	br = Fn26274(m, x+16, k+16, au)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		T = w
		goto h
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if av == -1 {
		goto g
	}
	S = av + Q
	aw = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aw != k {
		w = S
		x = aw
		goto v
	}
	T = S
h:
	U = T
w:
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if bs&4 != 0 {
		goto x
	}
y:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn6535(m, f, bu, V, l1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
s:
	ao = *(*int32)(unsafe.Add(a, _consts[16]))
	if ao != 0 {
		goto z
	}
A:
	ap = 0
	m.StepsLeft = b - 1
	Fn12112(m, ap, 8466022, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
z:
	bj = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bk = *(*int32)(unsafe.Add(a, _consts[38]))
	if bj == bk {
		goto b
	}
	goto A
j:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(O-24))))
	if bw == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O-32)))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	m.StepsLeft = b - 1
	ay = m.T0[by].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+76))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if az == 0 {
		goto B
	}
	W = az
C:
	X = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(X+(bC|W)<<2)))
	if aA == -1 {
		goto l
	}
	Y = aA + X
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aB == l {
		aa = Y
		goto m
	}
	y = Y
	z = aB
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if base.B2i32(z == 0)|base.B2i32(bD != W) != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aC != bE {
		goto n
	}
	m.StepsLeft = b - 1
	bF = Fn26274(m, z+16, l+16, aC)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		aa = y
		goto m
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aD == -1 {
		goto l
	}
	Z = aD + X
	aE = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aE != l {
		y = Z
		z = aE
		goto D
	}
	aa = Z
m:
	aF = aa
E:
	if aF == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn6535(m, f, bG, 0, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	bm = Fn11997(m, k)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = bn
	goto u
g:
	U = 0
	goto w
x:
	bt = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if bt != f {
		goto j
	}
	goto y
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if uint32(aG) < 2 {
		goto e
	}
	A = ab + 16
	aH = A + aG
	g = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aH-2) < uint32(g) {
		goto e
	}
	j = aH - 1 - g
	B = 0
	if base.B2i32(g&3 == B)|base.B2i32(j == B) == B {
		goto G
	}
	n = g
	o = j
	v = base.B2i32(j != B)
d:
	if v == 0 {
		goto o
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(58 == bM)|base.B2i32(uint32(o) < 4) == 0 {
		goto H
	}
	aQ = n
	ai = o
I:
	if ai == 0 {
		goto o
	}
	r = aQ
	s = ai
c:
	J = r
	aR = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 58 == bO {
		goto K
	}
	aS = 1
	aT = aR - aS
	if aT != 0 {
		J = J + aS
		aR = aT
		goto J
	}
o:
	t = 0
L:
	if t == 0 {
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bP != 58 {
		g = t + 1
		goto F
	}
	u = t - A
	m.StepsLeft = b - 1
	e = Fn9575(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aU = e + 16
	if u != 0 {
		goto M
	}
N:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aU))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	m.StepsLeft = b - 1
	h = Fn10215(m, e)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if h == 0 {
		goto O
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b2&64 != 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
p:
	aX = 2
	K = t + aX
	d = bT - u - aX
	if f == h {
		goto q
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if b5&1 != 0 {
		goto P
	}
	a2 = f
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = base.B2i32(L == h)
	if L == h {
		N = a3
		goto f
	}
	if L != 0 {
		a2 = L
		goto Q
	}
	N = a3
f:
	a4 = N
R:
	if a4 != 0 {
		goto q
	}
	a5 = d & -8
	al = a5 + 24
	if 32769 <= uint32(al) {
		goto S
	}
	a6 = c - (a5+39)&-16
	m.G0 = a6
	p = a6
T:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	a7 = p + 16
	if d != 0 {
		goto U
	}
V:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(d+a7))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cb
	cd = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ce = Fn10180(m, cd, -1, 8860192, c+48)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if uint32(al) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, p)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	bA = Fn11997(m, l)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = bB
	goto C
l:
	aF = 0
	goto E
e:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	cx = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	cy = Fn10180(m, cx, 0, 8428392, c)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
G:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bI == 58 {
		goto W
	}
	aI = 1
	C = j - aI
	ac = 0
	D = g + aI
	if base.B2i32(D&3 == ac)|base.B2i32(C == ac) != 0 {
		n = D
		o = C
		v = base.B2i32(C != ac)
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bJ == 58 {
		r = D
		s = C
		goto c
	}
	aJ = 2
	E = j - aJ
	ad = 0
	F = g + aJ
	if base.B2i32(F&3 == ad)|base.B2i32(E == ad) != 0 {
		n = F
		o = E
		v = base.B2i32(E != ad)
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bK == 58 {
		r = F
		s = E
		goto c
	}
	ae = 3
	G = j - ae
	af = 0
	H = g + ae
	if base.B2i32(H&ae == af)|base.B2i32(G == af) != 0 {
		n = H
		o = G
		v = base.B2i32(G != af)
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bL == 58 {
		r = H
		s = G
		goto c
	}
	aK = 4
	aL = j - aK
	n = g + aK
	o = aL
	v = base.B2i32(aL != 0)
	goto d
W:
	r = g
	s = j
	goto c
H:
	I = n
	ag = o
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	aM = bN ^ 976894522
	aN = -2139062144
	if (16843008-aM|aM)&aN != aN {
		r = I
		s = ag
		goto c
	}
	aO = 4
	aP = I + aO
	ah = ag - aO
	if 3 < uint32(ah) {
		I = aP
		ag = ah
		goto X
	}
	aQ = aP
	ai = ah
	goto I
K:
	t = J
	goto L
M:
	base.MemoryCopy(m, aU, A, u)
	goto N
O:
	bV = *(*int32)(unsafe.Add(a, _consts[16]))
	if bV == 0 {
		goto Y
	}
Z:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bZ&64 != 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bW = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	bX = Fn10180(m, bW, -1, 8428678, c+16)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Z
q:
	m.StepsLeft = b - 1
	a8 = Fn11434(m, h+88, K, d)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(a8)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if ch&4 != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	i = Fn9575(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	a9 = i + 16
	if d != 0 {
		goto ac
	}
ad:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(d+a9))) = uint8(ck)
	m.StepsLeft = b - 1
	Fn6535(m, h, i, am, l1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cm&64 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = cn - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
P:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if aY == 0 {
		goto ae
	}
	aZ = aY + 1
	aj = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aZ - 1
	a0 = 0
	a1 = base.B2i32(ak != a0)
	if ak == a0 {
		N = a1
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+288))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+aj)))
	if b7 != h {
		aZ = ak
		aj = aj + 4
		goto af
	}
	N = a1
	goto f
ae:
	a4 = 0
	goto R
S:
	m.StepsLeft = b - 1
	b8 = Fn9575(m, al)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	p = b8
	goto T
U:
	base.MemoryCopy(m, a7, K, d)
	goto V
r:
	bb = d & -8
	an = bb + 24
	if 32769 <= uint32(an) {
		goto ag
	}
	bc = c - (bb+39)&-16
	m.G0 = bc
	q = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	bd = q + 16
	if d != 0 {
		goto ai
	}
aj:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bd))) = uint8(be)
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	cs = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	ct = Fn10180(m, cs, be, 8428392, c+32)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if uint32(an) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, q)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if ci != h {
		goto r
	}
	goto ab
ac:
	base.MemoryCopy(m, a9, K, d)
	goto ad
ag:
	m.StepsLeft = b - 1
	cp = Fn9575(m, an)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	q = cp
	goto ah
ai:
	base.MemoryCopy(m, bd, K, d)
	goto aj
}
func Fn7665(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aS, c, I, ak, aT, J, K, al, am, an, aU, aV, f, aW, ao int32
	var ap, aq, aX, L, N, O, P, aY, d, o, aZ, a0, ar, a1, a2, Q int32
	var R, a3, as, S, at, A, B, a4, au, a5, a6, av, T, aw, U, V int32
	var a7, a8, a9, W, ba, bb, ax, bc, bd, p, X, be, ay, e, bf, bg int32
	var bh, bi, q, bj, bk, bl, r, bm, bn, bo, bp, s, bq, br, bs, bt int32
	var az, aA, bu, bv, bw, bx, by, aB, t, Y, Z, bz, C, aC, u, bA int32
	var aa, ab, aD, aE, g, D, bB, bC, aF, h, bD, bE, bF, bG, bH, v int32
	var bI, bJ, aG, aH, w, ac, ad, bK, E, aI, x, bL, ae, af, aJ, aK int32
	var i, F, bM, bN, aL, j, bO, bP, bQ, bR, bS, aM, y, ag, ah, bT int32
	var G, aN, z, bU, ai, aj, aO, aP, k, H, bV, bW, aQ, l, bX, bY int32
	var bZ, b0, b1, aR int32
	_, _, _, _, _, _, _, _ = a0, a1, bE, bG, bP, bR, bY, b0
	n = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(I) {
		goto q
	}
	J = 1
	if I == 0 {
		d = n
		o = J
		goto f
	}
	K = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 6 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	f = aV
j:
	if I != 2 {
		d = f
		o = J
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aW - 2 {
	case 0:
		goto s
	case 1:
		d = f
		o = J
		goto f
	default:
	}
	ao = 2
	ap = l0 - -64
	m.StepsLeft = b - 1
	aq = Fn9636(m, ap, ao)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aq != 2 {
		goto t
	}
	L = ao
	N = ap
	O = 2
	P = 9
k:
	m.StepsLeft = b - 1
	Fn9615(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn11607(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	W = n
v:
	m.StepsLeft = b - 1
	ba = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	ax = *(*int32)(unsafe.Add(a, _consts[39]))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	p = bd
	X = bc * 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto l
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if be == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+20)))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != 0 {
		goto x
	}
y:
	if ay != 0 {
		goto z
	}
A:
	if o != 0 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ag <= 47 {
		goto D
	}
E:
	G = y + 16
	aN = c + 8
	z = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = base.B2i32(bU == 45)
	aj = int32(*(*int8)(unsafe.Add(a, uint32(G+ai))))
	if base.B2i32(aj == 48)&base.B2i32(2 <= uint32(ah)) != 0 {
		l = z
		goto c
	}
	aO = ah - ai
	aP = 10
	if base.B2i32(aP < aO)|base.B2i32(aO == aP)&base.B2i32(51 <= aj) != 0 {
		l = z
		goto c
	}
	k = aj - 48
	H = ai + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = k
	if ah == H {
		goto G
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	aQ = (bW - 48) & 255
	if 9 < uint32(aQ) {
		l = z
		goto c
	}
	k = k*10 + aQ
	H = H + 1
	goto F
t:
	d = f
	o = base.B2i32(aq != 0)
	goto f
s:
	d = f
	o = 0
	goto f
q:
	ak = 0
	m.StepsLeft = b - 1
	Fn9614(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		L = ak
		N = n
		O = n
		P = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	am = 1
	if al == am {
		f = n
		goto j
	}
	m.StepsLeft = b - 1
	an = Fn9632(m, K, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if an != 0 {
		f = an
		goto j
	}
	L = 5
	N = K
	O = am
	P = 9
	goto k
u:
	a0 = 75657172
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar == 0 {
		goto H
	}
	Q = ar
I:
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	a3 = *(*int32)(unsafe.Add(a, _consts[41]))
	as = *(*int32)(unsafe.Add(a, uint32(R+(a3|Q)<<2)))
	if as == -1 {
		goto m
	}
	S = as + R
	at = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if at == d {
		U = S
		goto n
	}
	A = S
	B = at
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(a4 != Q) != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != a5 {
		goto o
	}
	m.StepsLeft = b - 1
	a6 = Fn26274(m, B+16, d+16, au)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		U = A
		goto n
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if av == -1 {
		goto m
	}
	T = av + R
	aw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aw != d {
		A = T
		B = aw
		goto J
	}
	U = T
n:
	V = U
K:
	if V == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	W = a9
	goto v
H:
	m.StepsLeft = b - 1
	a1 = Fn11997(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = a2
	goto I
m:
	V = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8759666, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
b:
	aR = 24
	p = p + aR
	X = X - aR
	goto w
x:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bf != W {
		goto b
	}
	goto y
z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bg == 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	bh = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn9665(m, c+8, 8680112, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn9665(m, c+8, 8680100, 11)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aA != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn9665(m, c+8, 8680009, 21)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	m.StepsLeft = b - 1
	Fn9664(m, c+8, 8483831, 6, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y <= 47 {
		goto S
	}
T:
	C = t + 16
	aC = c + 28
	u = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = base.B2i32(bA == 45)
	ab = int32(*(*int8)(unsafe.Add(a, uint32(C+aa))))
	if base.B2i32(ab == 48)&base.B2i32(2 <= uint32(Z)) != 0 {
		h = u
		goto d
	}
	aD = Z - aa
	aE = 10
	if base.B2i32(aE < aD)|base.B2i32(aD == aE)&base.B2i32(51 <= ab) != 0 {
		h = u
		goto d
	}
	g = ab - 48
	D = aa + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g
	if Z == D {
		goto V
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	aF = (bC - 48) & 255
	if 9 < uint32(aF) {
		h = u
		goto d
	}
	g = g*10 + aF
	D = D + 1
	goto U
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&64 == 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn9668(m, c+8, 8680112, 12, q)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto p
W:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk + 1
	goto X
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bm&64 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn9668(m, c+8, 8680112, 12, r)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto p
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
	goto Z
O:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bq&64 == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn9668(m, c+8, 8680100, 11, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto P
aa:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
	goto ab
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(az)+28))
	m.StepsLeft = b - 1
	Fn9670(m, c+8, 8680009, 21, aA, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto R
h:
	m.StepsLeft = b - 1
	bG = Fn11470(m, aB, t, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
S:
	if Y != 45 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bz-58)&255) < 246 {
		goto h
	}
	goto T
ac:
	if h == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bE = Fn11488(m, aB, bD, c+8)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
d:
	goto ac
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB == 45 {
		goto ad
	}
	if g < 0 {
		h = u
		goto d
	}
ae:
	h = 1
	goto d
ad:
	if g-1 < 0 {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0 - g
	goto ae
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bI&64 != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ + 1
	aG = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac <= 47 {
		goto ah
	}
ai:
	E = w + 16
	aI = c + 28
	x = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = base.B2i32(bL == 45)
	af = int32(*(*int8)(unsafe.Add(a, uint32(E+ae))))
	if base.B2i32(af == 48)&base.B2i32(2 <= uint32(ad)) != 0 {
		j = x
		goto e
	}
	aJ = ad - ae
	aK = 10
	if base.B2i32(aK < aJ)|base.B2i32(aJ == aK)&base.B2i32(51 <= af) != 0 {
		j = x
		goto e
	}
	i = af - 48
	F = ae + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	if ad == F {
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aL = (bN - 48) & 255
	if 9 < uint32(aL) {
		j = x
		goto e
	}
	i = i*10 + aL
	F = F + 1
	goto aj
af:
	aG = 6
	goto ag
i:
	m.StepsLeft = b - 1
	bR = Fn11470(m, aH, w, c+8)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ah:
	if ac != 45 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bK-58)&255) < 246 {
		goto i
	}
	goto ai
al:
	if j == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bP = Fn11488(m, aH, bO, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
e:
	goto al
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM == 45 {
		goto am
	}
	if i < 0 {
		j = x
		goto e
	}
an:
	j = 1
	goto e
am:
	if i-1 < 0 {
		j = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0 - i
	goto an
g:
	m.StepsLeft = b - 1
	b0 = Fn11470(m, aM, y, 75657976)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
D:
	if ag != 45 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((bT-58)&255) < 246 {
		goto g
	}
	goto E
ao:
	if l == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bY = Fn11488(m, aM, bX, 75657976)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
c:
	goto ao
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bV == 45 {
		goto ap
	}
	if k < 0 {
		l = z
		goto c
	}
aq:
	l = 1
	goto c
ap:
	if k-1 < 0 {
		l = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0 - k
	goto aq
}
func Fn7729(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a1, q, n, aq, a2, a3, ar, f, a4, j, h, c, d, r, k int32
	var X, as, at, au, av, aw, ax, a5, ay, Y, az, aA, aB, aC, a6, a7 int32
	var w, i, x, aD, aE, y, aF, z, s, g, a8, Z, aa, a9, e, aG int32
	var aH, H, l, I, ba, J, ab, K, bb, L, ac, N, bc, aI, O, ad int32
	var P, bd, aJ, o, p, A, aK, be, Q, ae, bf, aL, aM, aN, aO, af int32
	var aP, ag, t, u, R, aQ, bg, aR, aS, ah, aT, ai, aj, bh, S, bi int32
	var ak, al, bj, aU, bk, bl, bm, aV, bn, bo, bp, bq, B, br, bs, v int32
	var bt, aW, bu, bv, C, aX, aY, aZ, T, bw, bx, by, bz, am, an, bA int32
	var U, bB, V, ao, D, E, F, G, ap, a0 int32
	W = 0
	a1 = m.G0
	q = a1 - 32
	m.G0 = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aq-3) < uint32(n) {
		goto w
	}
	ar = l0 + 16
	m.StepsLeft = b - 1
	f = Fn9578(m, 4, n, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n << 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	h = 0
	c = W
	d = W
	r = W
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(n) {
		goto y
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(bj)
	aU = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aU+1) < uint32(c) {
		goto z
	}
	if uint64(base.I64_extend_i32_u(n)<<2|1-base.I64_extend_i32_u(c)) < 4097 {
		goto A
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bp&64 != 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn9580(m, f, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bs & -513
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	ap = C
m:
	m.G0 = q + 32
	m.StepsLeft = b
	return ap
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	m.StepsLeft = b - 1
	Fn12116(m, 8506719, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[43]))
		ap = a3
		goto m
	}
b:
	m.StepsLeft = b
	return 0
c:
	h = D + 1
	c = E
	d = F
	r = G
	goto x
h:
	*(*uint8)(unsafe.Add(a, uint32(V+j))) = uint8(g)
	D = h
	E = V + 1
	F = ao
	G = z
	goto c
i:
	aZ = 0
	if base.B2i32(d == aZ)|base.B2i32(uint32(z) <= uint32(h)) == aZ {
		goto B
	}
	if d != 0 {
		goto C
	}
	am = 39
D:
	if e == 0 {
		goto E
	}
	an = e + j
	bA = int32(*(*int8)(unsafe.Add(a, uint32(an-1))))
	if 0 <= bA {
		U = e
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(am)
	U = e + 2
n:
	bB = 92
	*(*uint8)(unsafe.Add(a, uint32(U+j))) = uint8(bB)
	V = U + 1
	ao = d
	goto h
o:
	aX = g - 96
	if int32(1)<<(uint(aX)%32)&2013265921 != 0 {
		goto F
	}
	aY = 0
G:
	if base.B2i32(g == 10)|base.B2i32(uint32(g-91) < 4)|aY != 0 {
		goto i
	}
	if g != 255 {
		V = e
		ao = d
		goto h
	}
	goto i
y:
	if uint32(h) < uint32(r) {
		z = r
		goto j
	}
	k = h + ar
	X = n - h
	as = 0
	if k == as {
		i = as
		goto p
	}
	if X == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	au = base.I32_extend8_s(at)
	if 0 <= au {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	if av != 0 {
		goto I
	}
	aw = 75681764
	*(*int32)(unsafe.Add(a, _consts[44])) = aw
	ax = aw
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a5 == 0 {
		w = 1
		goto e
	}
	ay = at - 194
	if 50 < uint32(ay) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[45])))
	az = 6
	if base.B2i32(Y<<(uint(X*az-az)%32) < 0)&base.B2i32(uint32(X) <= 3) != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aB = int32(uint32(aA) >> 3)
	if 7 < uint32(aB-16|(aB+Y>>26)) {
		goto a
	}
	aC = aA - 128 | Y<<6
	if 0 <= aC {
		w = 2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 63 < uint32(a6-128) {
		goto a
	}
	if 0 <= aC<<6 {
		w = 3
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 63 < uint32(a7-128) {
		goto a
	}
	w = 4
e:
	i = w
p:
	if i < 0 {
		goto K
	}
	if uint32(i) < 2 {
		z = r
		goto j
	}
	x = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == x {
		goto q
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	if uint32(aD) < 48 {
		goto q
	}
	if base.B2i32(uint32(i) < 3)|base.B2i32(base.I32_extend8_s(aD) < 58) != 0 {
		x = x + 1
		goto L
	}
q:
	if uint32(x) < uint32(i) {
		goto M
	}
	aE = h + i
	y = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != i {
		goto O
	}
P:
	if uint32(y) < uint32(i) {
		z = aE
		goto j
	}
	if i != 0 {
		goto Q
	}
R:
	D = h + i - 1
	E = c + i
	F = d
	G = aE
	goto c
j:
	s = h + ar
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((g-48)&255) {
		e = c
		goto k
	}
	if d != 0 {
		goto S
	}
	Z = 39
T:
	if c == 0 {
		goto U
	}
	aa = c + j
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(aa-1))))
	if 0 <= a9 {
		e = c
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(Z)
	e = c + 2
k:
	aG = g - 34
	if 29 < uint32(aG) {
		goto o
	}
	aH = int32(1) << (uint(aG) % 32)
	if aH&905970134 != 0 {
		goto i
	}
	if aH&33 == 0 {
		goto o
	}
	if d == 0 {
		goto V
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aT != g {
		ai = aT
		goto r
	}
	ak = e
	al = 0
s:
	V = ak
	ao = al
	goto h
a:
	*(*int32)(unsafe.Add(a, _consts[46])) = 25
	w = -1
	goto e
H:
	i = base.B2i32(au != 0)
	goto p
I:
	ax = av
	goto J
K:
	D = h
	E = c
	F = d
	G = r
	goto c
M:
	D = h
	E = c
	F = d
	G = r
	goto c
O:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
	if base.B2i32(aF < 0)|base.B2i32(uint32((aF-48)&255) < 10) != 0 {
		y = y + 1
		goto N
	}
	goto P
Q:
	base.MemoryCopy(m, c+j, k, i)
	goto R
S:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = a8
	goto T
U:
	e = 0
	goto k
r:
	if e == 0 {
		goto W
	}
	aj = e + j
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aj-1))))
	if 0 <= bh {
		S = e
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(ai)
	S = e + 2
t:
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(S+j))) = uint8(bi)
	ak = S + 1
	al = d
	goto s
X:
	ai = 39
	goto r
V:
	H = s + 1
	l = n + (h ^ -1)
	I = 0
	if base.B2i32(H&3 == I)|base.B2i32(l == I) == I {
		goto Y
	}
	o = H
	p = l
	A = base.B2i32(l != I)
f:
	if A == 0 {
		goto u
	}
	aK = g & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(aK == be)|base.B2i32(uint32(p) < 4) == 0 {
		goto Z
	}
	aP = o
	ag = p
aa:
	if ag == 0 {
		goto u
	}
	t = aP
	u = ag
d:
	R = t
	aQ = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if g&255 == bg {
		goto ac
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		R = R + aR
		aQ = aS
		goto ab
	}
u:
	ah = 0
ad:
	if ah == 0 {
		goto X
	}
	ak = e
	al = ah
	goto s
Y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ba == g&255 {
		goto ae
	}
	J = l - 1
	ab = 0
	K = s + 2
	if base.B2i32(K&3 == ab)|base.B2i32(J == ab) != 0 {
		o = K
		p = J
		A = base.B2i32(J != ab)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb == g&255 {
		t = K
		u = J
		goto d
	}
	L = l - 2
	ac = 0
	a0 = 3
	N = s + a0
	if base.B2i32(N&a0 == ac)|base.B2i32(L == ac) != 0 {
		o = N
		p = L
		A = base.B2i32(L != ac)
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bc == g&255 {
		t = N
		u = L
		goto d
	}
	aI = 3
	O = l - aI
	ad = 0
	P = s + 4
	if base.B2i32(P&aI == ad)|base.B2i32(O == ad) != 0 {
		o = P
		p = O
		A = base.B2i32(O != ad)
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bd == g&255 {
		t = P
		u = O
		goto d
	}
	aJ = l - 4
	o = s + 5
	p = aJ
	A = base.B2i32(aJ != 0)
	goto f
ae:
	t = H
	u = l
	goto d
Z:
	Q = o
	ae = p
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	aL = bf ^ aK*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		t = Q
		u = ae
		goto d
	}
	aN = 4
	aO = Q + aN
	af = ae - aN
	if 3 < uint32(af) {
		Q = aO
		ae = af
		goto af
	}
	aP = aO
	ag = af
	goto aa
ac:
	ah = R
	goto ad
W:
	S = 0
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU
	m.StepsLeft = b - 1
	Fn12116(m, 8506663, q+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bl&64 != 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bm - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
v:
	bo = *(*int32)(unsafe.Add(a, _consts[43]))
	ap = bo
	goto m
A:
	C = f
	goto g
l:
	m.StepsLeft = b - 1
	v = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aW = c + 1
	if aW != 0 {
		goto ag
	}
ah:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bu&64 != 0 {
		C = v
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bv - 1
	C = v
	goto g
ag:
	base.MemoryCopy(m, v+16, j, aW)
	goto ah
F:
	aY = base.B2i32(uint32(aX) <= 30)
	goto G
B:
	T = e + j
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(g)
	bx = 92
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(by)
	D = h
	E = e + 4
	F = d
	G = z
	goto c
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = bz
	goto D
E:
	U = 0
	goto n
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, V, k, g, W, s, t, u, X, Y, Z, p, v int32
	var l, aa, w, x, ab, ac, ad, ae, af, y, ag, ah, z, ai, aj, ak int32
	var q, A, B, al, am, C, an, ao, f, d, ap, r, aq, ar, D, n int32
	var E, as, i, at, F, au, av, aw, ax, ay, G, az, H, aA, aB, aC int32
	var aD, I, J, aE, aF, aG, aH, aI, K, aJ, L, aK, aL, aM, aN, aO int32
	var N, O, aP, aQ, aR, aS, aT, P, aU, aV, Q, R, aW, aX, aY, aZ int32
	var a0, a1, a2, S, a3, a4, T, a5, U, a6, a7, a8, a9, ba, h int32
	if l0 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	c = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	switch j + (e ^ -1) {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = a5
d:
	if h != 0 {
		c = h
		goto p
	}
c:
	m.StepsLeft = b
	return 1
f:
	if l2 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U == a6 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, l3, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = f
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	goto t
u:
	if f != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if a2 != 0 {
		goto w
	}
	S = 0
	if base.B2i32(l2 == S)|base.B2i32(e == j) == S {
		goto x
	}
h:
	T = 8844893
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto y
	}
	if f != 0 {
		goto z
	}
	P = 0
	if base.B2i32(l2 == P)|base.B2i32(e == j) == P {
		goto A
	}
B:
	Q = 8844893
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
C:
	if l2 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, l3, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = f
	goto d
D:
	if d == 0 {
		goto u
	}
	goto e
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if an != 46 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ao != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == 0 {
		goto D
	}
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap-r != 2 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq != 46 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ar != 46 {
		goto e
	}
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 46 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(g == 0)|base.B2i32(c != W) != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == t {
		goto E
	}
F:
	if l1 == 0 {
		goto k
	}
	l = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(l) {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 58 {
		l = l + 1
		goto G
	}
	goto b
H:
	y = 0
	if base.B2i32(l2 == y)|base.B2i32(e == j) == y {
		goto I
	}
J:
	if k == 0 {
		goto K
	}
	C = 8844893
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
M:
	if l2 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == ab {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, l3, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto d
j:
	if g == 0 {
		goto H
	}
	goto k
E:
	if l0 == 0 {
		goto N
	}
	u = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		p = u
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		p = u
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(Z != 0)
m:
	v = p
O:
	if v == 0 {
		goto b
	}
	goto F
N:
	v = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	goto M
a:
	m.StepsLeft = b
	return 0
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
K:
	if l0 == 0 {
		goto P
	}
	z = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		q = z
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		q = z
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(ak != 0)
n:
	A = q
Q:
	if A != 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
P:
	A = 0
	goto Q
R:
	B = 8844893
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	I = 8844893
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
U:
	if l2 != 0 {
		goto V
	}
	L = c
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, l3, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = f
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	goto U
T:
	if l2 != 0 {
		goto Y
	}
	H = c
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, H)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
Y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != au {
		goto ab
	}
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == az {
		goto aa
	}
	H = G
	goto Z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, l3, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto ac
V:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != aE {
		goto ad
	}
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == aJ {
		goto X
	}
	L = K
	goto W
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32))(m, l3, J)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto ae
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = N
	if l2 == N {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l3, O)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
A:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto f
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, j, D, E, F, k, h, G, l, n, H, I, o, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, p, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, r, aQ, s, d, aR, t int32
	var u, aS, v, aT, f, aU, i, aV, aW, aX, aY, aZ, w, a0, a1, x int32
	var a2, e, a3, y, z, a4, A, a5, g, a6, B, a7, a8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, J, L, O, Q, S, U, W, Y, aa, ac, ae, ag, ai, ak, am
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ao, aq, as, au, aw, ay, aA, aC, aE, aG, aI, aK, aV
	C = m.G0
	c = C - 336
	m.G0 = c
	j = c + 4
	base.MemoryFill(m, j, int32(0), int32(332))
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 8553132, 9, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	m.StepsLeft = b - 1
	h = Fn9708(m, j, k, 536879136)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 6205
	l = 75654816
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = l
	base.MemoryCopy(m, l, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[49])) = 6206
	*(*int32)(unsafe.Add(a, _consts[50])) = 6207
	*(*int32)(unsafe.Add(a, _consts[51])) = 280
	*(*int32)(unsafe.Add(a, _consts[52])) = 6208
	*(*int32)(unsafe.Add(a, _consts[53])) = 1189
	n = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = n
	m.StepsLeft = b - 1
	H = Fn10121(m, 8910228, 14, n, 1, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = b - 1
	J = Fn10121(m, 8839814, 19, o, o, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn10121(m, 8844494, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn10121(m, 8862878, 21, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn10121(m, 8886198, 23, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn10121(m, 8886241, 24, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn10121(m, 8878410, 22, 6, 1, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn10121(m, 8900195, 22, 7, 1, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn10121(m, 8907175, 29, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn10121(m, 8850697, 32, 9, 1, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn10121(m, 8904771, 26, 10, 1, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn10121(m, 8839453, 26, 11, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn10121(m, 8904838, 30, 12, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn10121(m, 8839480, 22, 13, 1, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ak = Fn10121(m, 8904869, 22, 14, 1, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	am = Fn10121(m, 8904743, 27, 15, 1, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn10121(m, 8904798, 39, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn10121(m, 8896401, 26, 17, 1, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn10121(m, 8902942, 26, 18, 1, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn10121(m, 8902913, 28, 19, 1, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn10121(m, 8883534, 32, 20, 1, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn10121(m, 8902754, 34, 21, 1, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 1
	m.StepsLeft = b - 1
	aA = Fn10121(m, 8903070, 23, p, p, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn10121(m, 8902886, 26, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn10121(m, 8848850, 24, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn10121(m, 8907540, 21, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn10121(m, 8913419, 21, 5, 1, l1)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn10123(m, 8890173, 12, 8630003, 1, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	aN = Fn11434(m, aM, 8464789, 14)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+336))
	r = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	s = 0
	m.StepsLeft = b - 1
	d = Fn9820(m, q+32, aP, r, base.B2i32(aQ != r), s, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+372))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aS&64 != 0 {
		goto b
	}
	v = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	aT = *(*int32)(unsafe.Add(a, uint32(t)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aT
	m.StepsLeft = b - 1
	f = Fn9525(m, 88)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	base.MemoryCopy(m, f+16, int32(8494761), int32(65))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	aV = 75663128
	aW = *(*int32)(unsafe.Add(a, _consts[56]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	aZ = Fn11434(m, aY, 8732609, 15)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, _consts[56]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+336))
	x = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	e = Fn9820(m, w+32, a1, x, base.B2i32(a2 != x), i, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+376))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a4&64 != 0 {
		goto d
	}
	A = 262
e:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	m.StepsLeft = b - 1
	g = Fn9525(m, 56)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 141733920768
		*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
		base.MemoryCopy(m, g+16, int32(8994967), int32(33))
		B = 0
		*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(B)
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 262
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = g
		*(*int32)(unsafe.Add(a, _consts[57])) = 6209
		*(*int32)(unsafe.Add(a, _consts[58])) = 6210
		*(*int32)(unsafe.Add(a, _consts[59])) = 6211
		a7 = *(*int32)(unsafe.Add(a, _consts[56]))
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)+112))
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = a8
		m.G0 = c + 336
		m.StepsLeft = b
		return B
	}
a:
	m.StepsLeft = b
	return 0
b:
	v = 6
	goto c
d:
	A = 6
	goto e
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, Q, R, d, S, T, U, p, V, W, q, X, Y, r int32
	var e, s, f, Z, t, aa, ab, u, ac, ad, v, ae, af, ag, ah, ai int32
	var w, aj, ak, al, am, x, an, ao, ap, y, aq, i, ar, as, j, at int32
	var au, k, av, aw, l, ax, ay, z, az, A, aA, aB, aC, aD, aE, B int32
	var aF, aG, aH, aI, aJ, C, aK, aL, n, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, g, o, D, h, aV, E, aW, aX, F, aY, aZ, G, a0, a1 int32
	var a2, a3, a4, H, a5, a6, a7, a8, I, a9, ba, bb, bc, bd, be, bf int32
	var J, bg, K, bh, bi, bj, bk, bl, L, bm, bn, bo, N, bp int32
	_, _, _ = af, a1, bd
	O = m.G0
	c = O - 80
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = R + 1
	m.StepsLeft = b - 1
	d = Fn8812(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != 0 {
		goto l
	}
m:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if aD == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	if aE != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if B <= 255 {
		goto n
	}
	if B != 256 {
		goto c
	}
	L = 0
	m.StepsLeft = b - 1
	Fn9114(m, L, 2, 8781542, L)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	N = bo - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 280
	U = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	p = Fn8813(m, d, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if W&64 != 0 {
		goto o
	}
	q = 262
p:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	m.StepsLeft = b - 1
	X = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = X
	r = c - -64
	e = l2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn8812(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	aa = Fn26287(m, t)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	u = Fn8814(m, t, aa, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ad&64 != 0 {
		goto r
	}
	v = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	af = Fn11470(m, ae, f, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	w = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9527(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	if ak == 0 {
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn12037(m, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
o:
	q = 6
	goto p
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if aq&4 == 0 {
		k = y
		goto g
	}
	m.StepsLeft = b - 1
	i = Fn9560(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, i, as, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		k = i
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	k = i
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = 0
	m.StepsLeft = b - 1
	Fn10210(m, k, av, aw, l, 3, c+32, l, l)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if ay == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	A = az - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn9527(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn12037(m, r)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto m
r:
	v = 6
	goto s
t:
	e = e + 8
	goto q
n:
	m.StepsLeft = b - 1
	aF = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	m.StepsLeft = b - 1
	aH = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	C = Fn8813(m, d, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8815(m, l0, C)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = c + 32
	m.StepsLeft = b - 1
	Fn9668(m, n, 8670060, 3, C)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9669(m, n, 8706910, 4, 8615354)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn9664(m, n, 8633936, 5, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 == 0 {
		goto u
	}
v:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(aS+aT<<2-4))) = d
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(aU)
	g = l2
	o = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	h = Fn8812(m, l0, D)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	aW = Fn26287(m, E)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	F = Fn8814(m, E, aW, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aZ&64 != 0 {
		goto x
	}
	G = 262
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	a1 = Fn11470(m, a0, h, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a3&64 != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	H = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9527(m, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a6 == 0 {
		goto z
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7&64 != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	I = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn12037(m, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+16)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR + 1
	goto v
i:
	if o != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	J = Fn8816(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if J != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+32)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
x:
	G = 6
	goto y
z:
	g = g + 8
	o = o - 1
	goto w
A:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	bd = Fn11476(m, bc, 8508434, 10, c+16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto B
C:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	bh = Fn11486(m, K, c+32)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
D:
	bj = *(*int32)(unsafe.Add(a, uint32(K)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = bj - 1
	goto c
}
func Fn9454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ad, u, ae, g, d, af, A, B, f, ag, ah, C, ai, aj, ak int32
	var al, p, am, an, i, ao, J, K, ap, aq, D, L, ar, N, as, at int32
	var v, O, P, q, j, au, w, c, r, x, E, av, s, h, aw, ax int32
	var F, Q, n, ay, az, o, aA, aB, k, aC, R, aD, S, T, aE, aF int32
	var G, U, t, aG, aH, l, aI, V, W, X, aJ, aK, y, aL, H, Y int32
	var Z, aM, aa, I, e int32
	var ab, aN, ac int64
	z = 0
	ad = m.G0
	u = ad - 144
	m.G0 = u
	if l1 == z {
		goto q
	}
	if l1 != -1 {
		goto r
	}
	g = 0
s:
	if uint32(g-1) <= 32766 {
		goto t
	}
	N = 8192
	m.StepsLeft = b - 1
	as = Fn9442(m, l0, u)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		q = N
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if ab <= 0 {
		q = N
		goto c
	}
	aN = int64(*(*int32)(unsafe.Add(a, uint32(l0)+104)))
	ac = ab - aN
	if ac <= 0 {
		goto u
	}
	v = base.I32_wrap_i64(ac) - -8192
v:
	if uint32(g) < uint32(v) {
		goto w
	}
	O = v
x:
	if l1 != -1 {
		goto y
	}
	P = v
z:
	q = P
c:
	m.StepsLeft = b - 1
	j = Fn9587(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 22
	w = j + 16
	c = j
	r = z
	x = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn9435(m, l0, w, x-r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < E {
		goto A
	}
	h = r
B:
	if h == 0 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn9580(m, c, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aH & -513
	y = t
g:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h)+16)) = uint8(aL)
	e = y
b:
	m.G0 = u + 144
	m.StepsLeft = b
	return e
q:
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	e = ae
	goto b
d:
	e = 0
	goto b
r:
	g = l1
	goto s
t:
	m.StepsLeft = b - 1
	d = Fn9587(m, g&32760+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	A = d + 16
	B = A
	f = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn9437(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn9435(m, l0, B, g-f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C <= 0 {
		goto i
	}
	B = B + C
	f = f + C
	goto D
a:
	m.StepsLeft = b
	return 0
E:
	D = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		e = D
		goto b
	}
	if L&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = D
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(aj)
	if uint32(int32(uint32(g)>>1)) <= uint32(f) {
		goto G
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	p = Fn9580(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an & -513
	e = p
	goto b
H:
	if f == 0 {
		goto E
	}
	goto h
i:
	goto H
G:
	e = d
	goto b
j:
	m.StepsLeft = b - 1
	i = Fn9575(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 22
	J = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = f + J
	if K != 0 {
		goto I
	}
J:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		e = i
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	e = i
	goto b
I:
	base.MemoryCopy(m, i+16, A, K)
	goto J
F:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	e = D
	goto b
u:
	v = 8192
	goto v
w:
	O = l1
	goto x
y:
	P = O
	goto z
k:
	w = I + s + 16
	c = I
	r = s
	x = n
	goto e
l:
	I = k
	goto k
m:
	m.StepsLeft = b - 1
	Fn26301(m, c)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto b
n:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Z
	goto b
C:
	H = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		e = H
		goto b
	}
	if Y&128 != 0 {
		aa = H
		goto m
	}
	Z = H
	goto n
f:
	m.StepsLeft = b - 1
	l = Fn9575(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 22
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	W = h + V
	if W != 0 {
		goto K
	}
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		y = l
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK - 1
	y = l
	goto g
M:
	w = w + E
	r = s
	goto e
N:
	F = x - -8192
	if uint32(g) < uint32(F) {
		goto O
	}
	Q = F
P:
	if l1 != -1 {
		goto Q
	}
	n = F
R:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	o = Fn9591(m, c, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aB & -513
	I = o
	goto k
A:
	s = r + E
	if uint32(s+2048) < uint32(x) {
		goto M
	}
	if s != g {
		goto N
	}
	h = g
	goto B
O:
	Q = l1
	goto P
Q:
	n = Q
	goto R
p:
	G = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		e = G
		goto b
	}
	if U&128 == 0 {
		Z = G
		goto n
	}
	aa = G
	goto m
o:
	m.StepsLeft = b - 1
	k = Fn9587(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 22
	R = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = aD + R
	if S != 0 {
		goto S
	}
T:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF - 1
	goto l
S:
	T = 16
	base.MemoryCopy(m, k+T, c+T, S)
	goto T
K:
	X = 16
	base.MemoryCopy(m, l+X, c+X, W)
	goto L
}
func Fn9515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, l, c, t, n, o, ag, ah, ai, p, u, aj, f, v, q int32
	var w, ak, x, al, y, z, A, B, am, C, h, an, ao, i, ap, D int32
	var aq, E, ar, as, at, au, F, av, aw, ax, G, H, I, ay, az, J int32
	var K, L, aA, aB, aC, aD, aE, aF, aG, aH, r, N, aI, O, P, aJ int32
	var aK, aL, aM, Q, aN, aO, j, R, S, T, U, V, W, s, X, Y int32
	var aP, aQ, Z, aR, aS, k, aT, aU, aa, aV, ab, ac, ad, d int32
	var aW, aX, aY, aZ, ae, af, a0, a1, a2, a3 int64
	g = m.G0
	e = g + -64
	m.G0 = e
	l = -2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = l
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto i
	default:
		d = l
	case 3:
		goto j
	case 6:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ax - 2 {
	case 0:
		goto n
	default:
		d = l
		goto a
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	m.StepsLeft = b - 1
	Fn9666(m, l3, 8426319, 9, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn9666(m, l3, 8798846, 7, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = 3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn9666(m, l3, 8671319, F, int32(uint32(av&8)>>(uint(F)%32)))
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto c
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(E)
	d = E
	goto a
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	an = base.B2i32(l2 != h)
	ao = m.G0
	i = ao - 16
	m.G0 = i
	m.StepsLeft = b - 1
	ap = Fn26073(m, C, 3, h)
	a = m.M
	b = m.StepsLeft
	if l2 != h {
		goto t
	}
	D = 4
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap&-5 | D
	m.StepsLeft = b - 1
	aq = Fn26073(m, C, 4, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	if aq == -1 {
		d = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(an)
	d = am
	goto a
m:
	if l2 == -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(l2)
e:
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == n {
		d = n
		goto a
	}
	if l2 != 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if ag&4 != 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah != 1 {
		y = o
		goto w
	}
f:
	ai = 12801
	p = g + -48
	u = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	v = -1
	if p == u {
		q = v
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2147482 < uint64(ae) {
		q = v
		goto g
	}
	af = 1000
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a1 = base.I64_div_s(a0, af)
	q = base.I32_wrap_i64(ae*af + a1)
g:
	m.StepsLeft = b - 1
	w = Fn26074(m, f+8, 1, q)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < w {
		goto x
	}
	x = w
y:
	if x <= 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	y = al
w:
	z = 1
	m.StepsLeft = b - 1
	A = Fn26127(m, y, g+-52, z, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		d = n
		goto a
	}
	if 0 <= A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[46]))
	d = 0 - base.B2i32(B != 6)&base.B2i32(B != 35)
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW != -1 {
		t = c + 8
		aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	aX = int64(*(*int32)(unsafe.Add(a, _consts[61])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	goto e
x:
	x = ak
	goto y
t:
	D = h
	goto u
b:
	m.StepsLeft = b
	return 0
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>1)&12)+uint32(_consts[62])))
	if uint32(aa-4) < 4294967293 {
		ac = 28
		goto h
	}
	m.StepsLeft = b - 1
	aV = m.Wasi_snapshot_preview1.Sock_shutdown(m, aT, aa)
	a = m.M
	b = m.StepsLeft
	ab = aV & 65535
	if ab != 0 {
		ac = ab
		goto h
	}
	ad = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ad
	goto c
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	Q = 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if j&Q != 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aS = Fn26127(m, aR, aO, aN, base.B2i32(aM&Q != 0))
	a = m.M
	b = m.StepsLeft
	k = aS
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = k
	goto c
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aG != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aH = Fn26128(m, aD, aF, aE, aC&1)
	a = m.M
	b = m.StepsLeft
	r = aH
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = r
	N = 0
	if r != -1 {
		d = N
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[46]))
	O = 0
	m.StepsLeft = b - 1
	P = Fn9161(m, aI, O, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	m.StepsLeft = b - 1
	Fn9414(m, l0, 0, 2, 1, 54, 8534218, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, P)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = N
	goto a
p:
	J = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	L = J - K&1
	m.StepsLeft = b - 1
	aA = Fn9160(m, (l3+56)&(K<<30>>31), L&(l3+48), L&(l3+52))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aA
	d = J
	goto a
o:
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	I = G - H&1
	m.StepsLeft = b - 1
	ay = Fn9160(m, (l3+56)&(H<<30>>31), I&(l3+48), I&(l3+52))
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ay
	d = G
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[46])) = 52
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = -1
	d = 0
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[46])) = 52
	r = -1
	goto C
A:
	R = 52
	S = l3 + R
	T = j & 1
	U = 48
	V = l3 + U
	W = l3 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, _consts[46])) = R
	s = -1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto D
	}
	if j&2 != 0 {
		goto E
	}
F:
	if T == 0 {
		k = s
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = Z
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	k = s
	goto d
D:
	Y = 0 - T
	m.StepsLeft = b - 1
	Fn9159(m, g+-48, X, j<<30>>31&W, Y&V, Y&S)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	k = s
	goto d
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	goto F
h:
	*(*int32)(unsafe.Add(a, _consts[46])) = ac
	ad = -1
	goto z
}
func Fn9931(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, n, c, g, u, v, o, p, w, q, d, e, f, x, h, i int32
	var j, k, y, z, r, s, l int32
	t = m.G0
	n = 16
	c = t - n
	m.G0 = c
	g = l0 + n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn26275(m, g, 92, v)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 23994480
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if x == d {
		goto f
	}
g:
	e = e + 8
	goto e
c:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g + w - p
	goto d
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(f != 0)
a:
	goto h
f:
	if q == f {
		goto i
	}
	h = q
	i = f
	j = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	k = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[37]))))
	if r == s {
		h = h + k
		i = i + k
		j = j - k
		goto j
	}
	l = r - s
b:
	if l == 0 {
		goto a
	}
	goto g
i:
	l = 0
	goto b
k:
	l = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
}
func Fn10463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, o, p, O, P, i, g, Q, y, R, t, S, T, U, c, V int32
	var W, X, z, Y, Z, aa, A, ab, ac, ad, ae, af, ag, j, B, ah int32
	var ai, aj, ak, al, am, an, ao, d, ap, aq, C, ar, as, at, D, au int32
	var av, aw, ax, ay, u, v, az, aA, E, aB, F, aC, aD, k, q, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, aN, aO, aP, r, w, l int32
	var aQ, aR, n, aS, aT, h, aU, aV, I, J, aW, aX, s, K, aY, aZ int32
	var x, a0, a1, a2, a3, L, a4, e, f int32
	N = m.G0
	o = N - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != 1 {
		goto f
	}
	c = p
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 4 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + z
	m.StepsLeft = b - 1
	Y = Fn11355(m, l1, z, l4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	if ae == 0 {
		j = Y
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ag
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn9575(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	y = g + 16
	if i != 0 {
		goto n
	}
o:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
	goto k
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, y, p+16, i)
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - 1
	goto q
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0-B {
		goto r
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ak != 6 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = aC
	q = aD
d:
	switch q {
	case 0:
		goto t
	case 1:
		goto h
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8458917, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	if aN == 0 {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aP
	f = 0
	goto c
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = W
	goto g
m:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ad
	f = 1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8815294, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aj
	f = 1
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	d = Fn11866(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		k = u
		q = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		k = u
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = u
	q = v
	goto d
v:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	Fn10274(m, an, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aw
	f = 1
	goto c
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ay
	f = 0
	goto c
h:
	r = j>>31&B + j
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(r) {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0 & -513
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a1+r+16))) = uint8(k)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = l4 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	e = L
	f = 6
	goto c
t:
	G = 0
	m.StepsLeft = b - 1
	Fn12112(m, G, 8458975, G)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aG
	f = 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aM
	f = 1
	goto c
z:
	l = r + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aQ&64 != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn9580(m, c, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT & -513
	s = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	K = r - w
	if K != 0 {
		goto B
	}
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+l+16))) = uint8(aZ)
	goto A
i:
	m.StepsLeft = b - 1
	h = Fn9575(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aV + 1
	if I != 0 {
		goto D
	}
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		s = h
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX - 1
	s = h
	goto j
D:
	J = 16
	base.MemoryCopy(m, h+J, c+J, I)
	goto E
B:
	base.MemoryFill(m, s+w+16, int32(32), K)
	goto C
}
func Fn10470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, C, D, ag, k, n, E, F, G, H, c, I, J int32
	var g, ah, ai, aj, ak, al, q, am, K, an, L, ao, ap, aq, N, ar int32
	var as, at, au, av, r, aw, O, ax, P, ay, az, Q, aA, aB, aC, aD int32
	var s, aE, R, aF, S, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, T int32
	var aP, aQ, d, i, aR, U, aS, aT, aU, aV, t, aW, e, aX, aY, u int32
	var aZ, a0, v, a1, a2, a3, a4, a5, V, a6, w, a7, l, a8, o, a9 int32
	var x, ba, bb, y, W, bc, j, bd, X, be, bf, bg, bh, z, bi, Y int32
	var bj, Z, bk, bl, bm, bn, bo, A, bp, aa, bq, ab, br, bs, bt, B int32
	var bu, ac, bv, ad, bw, bx, by int32
	var bz int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto n
	}
	k = p
	n = C
o:
	E = n & 255
	if E == 7 {
		goto p
	}
	if E == 10 {
		goto q
	}
	c = k
	I = n
r:
	J = I & 255
	switch J - 6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if uint32(J) <= 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn10464(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bj - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn12036(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn12036(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bu == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn12036(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
n:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	n = ag
	goto o
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn11466(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = U
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn10469(m, t, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto w
	}
	w = e
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
j:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	o = l
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if W&65280 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
p:
	d = k
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10463(m, c, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn12036(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10462(m, g, l0+ai, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn12036(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11809(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	if n&255 != 10 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn10271(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12036(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn10256(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11500(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	t = i
	goto i
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto A
	}
	V = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = V
		goto j
	}
	w = V
	goto x
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn10277(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto y
z:
	m.StepsLeft = b - 1
	Fn12036(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f, ag, p, B, C, ah, k, n, D, E, F, G, c, H, I int32
	var g, ai, aj, J, ak, al, K, am, an, ao, q, ap, L, aq, N, ar int32
	var as, at, O, au, av, aw, ax, ay, r, az, P, aA, Q, aB, aC, R int32
	var aD, aE, aF, S, aG, aH, aI, s, aJ, T, aK, U, aL, aM, aN, aO int32
	var h, aP, aQ, aR, aS, aT, V, aU, aV, W, aW, aX, d, i, aY, X int32
	var aZ, a0, a1, a2, t, a3, e, a4, a5, u, a6, a7, v, a8, a9, ba int32
	var bb, bc, Y, bd, w, be, l, bf, o, bg, x, bh, bi, y, Z, bj int32
	var j, bk, aa, bl, bm, bn, bo, z, bp, ab, bq, ac, br, bs, bt, bu int32
	var bv, A, bw, ad, bx, ae, by, bz, bA int32
	var bB int64
	af = m.G0
	f = af - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ag
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10464(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10274(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bp == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn12036(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
f:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+8)) = 1
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bw == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn12036(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ah
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aY) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	X = Fn11466(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 != 0 {
		t = X
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a2
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn10469(m, t, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a6 == 0 {
		l = e
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7 == 10 {
		goto v
	}
	w = e
w:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	l = w
i:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	o = l
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bi
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Z&65280 == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10463(m, c, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aA - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn12036(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 75657976
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn10462(m, g, K, l0+am, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ap == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn12036(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11809(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	K = J
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn10271(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S)+8)))
	if aG == 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn12036(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	h = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aQ != 2 {
		d = c
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
	m.StepsLeft = b - 1
	Fn10256(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn11500(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn10274(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a8 != 0 {
		goto D
	}
	Y = v + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bd == 0 {
		l = Y
		goto i
	}
	w = Y
	goto w
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn10277(m, e, u, 2, int32(uint32(ba)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn12036(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, az, f, aA, q, T, U, aB, aC, c, aD, V, aE, W, e, X int32
	var aF, aG, r, aH, s, aI, aJ, j, aK, x, aL, aM, d, y, aN, aO int32
	var aP, aQ, k, Y, aR, aS, Z, aa, aT, z, A, ab, aU, ac, B, ad int32
	var t, u, aV, ae, aW, aX, af, C, ag, D, E, ah, aY, aZ, a0, ai int32
	var aj, a1, a2, F, ak, a3, l, a4, a5, a6, a7, G, a8, a9, H, al int32
	var ba, I, bb, am, bc, bd, be, an, J, K, bf, bg, bh, g, bi, bj int32
	var L, bk, bl, bm, bn, bo, ao, bp, N, bq, h, br, bs, v, O, bt int32
	var ap, bu, p, bv, P, bw, bx, Q, aq, by, n, bz, bA, bB, bC, ar int32
	var bD, bE, bF, bG, bH, bI, i, bJ, as, at, au, av, bK, R, aw, bL int32
	var w, bM, ax, bN, o, bO, ay, bP, bQ, bR, bS int32
	var bT int64
	_, _ = aP, a5
	S = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aA
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aB == S {
		goto q
	}
	c = U
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aD - 8 {
	case 0:
		W = q
		goto e
	default:
	case 2:
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10492(m, q, bd, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
u:
	i = 75657976
f:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	as = 0
	if base.B2i32(bJ == as)|base.B2i32(i == as) != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at&65280 == 0 {
		w = i
		goto g
	}
	if at&255 == 10 {
		goto v
	}
	R = i
w:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
	w = R
g:
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = l0 + bM
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(ax))) = bT
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bO - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11381(m, o)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
d:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bS + 56
q:
	m.StepsLeft = b - 1
	Fn10274(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = 75657976
		goto r
	}
a:
	m.StepsLeft = b
	return 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 10 {
		goto y
	}
	ar = c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bA, ar, bD+bE)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = bH
	goto f
h:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bi == 0 {
		h = g
		goto i
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj == 10 {
		goto A
	}
	N = g
B:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bq
	h = N
i:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if br == 10 {
		goto C
	}
	v = c
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ap&65280 == 0 {
		p = h
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bu + 1
	p = h
j:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bv == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + bx
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if aq&65280 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = by + 1
	goto b
k:
	K = an + e
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bf == 0 {
		n = e
		goto c
	}
	if J == 0 {
		g = K
		goto h
	}
	m.StepsLeft = b - 1
	bg = Fn10493(m, J, K, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = bg
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aF + aG
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if X != aH {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto E
	}
	if s < 0 {
		goto F
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if bb&33554431 != 0 {
		goto G
	}
	am = 0
H:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	an = bc
	J = am
	goto k
s:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aE != 8 {
		goto t
	}
	W = V + 8
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = s
	J = aI
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aK) {
		goto I
	}
	d = e
	y = X
J:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if aN != 0 {
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aO&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aP = Fn11749(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aY != 0 {
		n = d
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aZ&128 == 0 {
		n = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0 == 10 {
		goto M
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a2 == 0 {
		l = c
		goto m
	}
	F = c
N:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	l = F
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a5 = Fn11472(m, a4, j, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + a9
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if al&65280 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	goto b
I:
	m.StepsLeft = b - 1
	x = Fn11707(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if x == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d = x
	y = aM
	goto J
K:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Y) {
		goto O
	}
	z = k
P:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A+(ab|aU)<<2)))
	if ac == -1 {
		goto n
	}
	B = ac + A
	ad = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ad == j {
		D = B
		goto o
	}
	t = B
	u = ad
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(aV != ab) != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ae != aW {
		goto p
	}
	m.StepsLeft = b - 1
	aX = Fn26274(m, u+16, j+16, ae)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		D = t
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if af == -1 {
		goto n
	}
	C = af + A
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ag != j {
		t = C
		u = ag
		goto Q
	}
	D = C
o:
	E = D
R:
	if E != 0 {
		g = E
		goto h
	}
	goto L
O:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aR&64 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y - 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aS
T:
	m.StepsLeft = b - 1
	aa = Fn11466(m, Z)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	z = aa
	goto P
S:
	Z = k
	goto T
n:
	E = 0
	goto R
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ai + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a1 != 0 {
		F = aj
		goto N
	}
	l = aj
	goto m
G:
	am = I
	goto H
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bk != 0 {
		goto U
	}
	ao = L + 8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bp == 0 {
		h = ao
		goto i
	}
	N = ao
	goto B
U:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	bn = Fn10277(m, g, c, 8, int32(uint32(bm)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
	goto j
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bs + 8
	goto D
y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bC + 8
	goto z
v:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = au + 8
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if bK == 0 {
		w = av
		goto g
	}
	R = av
	goto w
x:
	m.StepsLeft = b - 1
	Fn12036(m, o)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, k, af, l, ag, ah, f, e, p, ai, v, aj, ak, w, al, am int32
	var x, q, an, y, ao, z, A, ap, B, aq, C, h, ar, as, D, at int32
	var E, F, au, G, H, i, av, I, r, aw, J, ax, K, ay, az, L int32
	var aA, n, aB, aC, aD, aE, c, N, aF, aG, aH, o, aI, aJ, d, O int32
	var aK, P, aL, Q, aM, aN, R, S, aO, T, aP, U, aQ, aR, V, W int32
	var j, aS, X, s, aT, Y, aU, aV, aW, Z, aX, aY, aa, aZ, a0, a1 int32
	var ab, t, a2, a3, u, a4, ac, a5, ad, a6, a7, a8, a9, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ag != 6 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = A & ap & 512
	if A&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 1 {
		goto e
	}
	C = p + q
	m.StepsLeft = b - 1
	h = Fn9580(m, e, 1, C, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = as & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = at + 1
	if E != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D | B
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	aD = Fn11870(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 6 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		d = o
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	d = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == 0 {
		goto s
	}
	W = S + O
	m.StepsLeft = b - 1
	j = Fn9575(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	X = j + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto t
	}
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aT + 1
	if Y != 0 {
		goto v
	}
w:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aU&aV&512 | 22
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto c
	}
	t = d
j:
	m.StepsLeft = b - 1
	Fn9527(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a4 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn12036(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
	w = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		g = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = l1
		goto b
	}
	goto f
x:
	w = 6
	goto y
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + an
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao&64 != 0 {
		goto z
	}
	z = 262
A:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	g = l1
	goto b
z:
	z = 6
	goto A
e:
	H = p + q
	m.StepsLeft = b - 1
	i = Fn9575(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	I = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = aw + 1
	if J != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B | 22
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		g = l1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	L = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		goto f
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	F = 16
	base.MemoryCopy(m, p+h+F, f+F, E)
	goto o
B:
	base.MemoryCopy(m, I, e+16, r)
	goto C
D:
	base.MemoryCopy(m, I+r, f+16, J)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		c = n
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
	c = n
	goto g
q:
	if N == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aG = Fn11870(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto h
F:
	m.StepsLeft = b - 1
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto G
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL&64 != 0 {
		goto H
	}
	Q = 262
I:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		t = c
		goto j
	}
	goto c
H:
	Q = 6
	goto I
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aO
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP&64 != 0 {
		goto J
	}
	U = 262
K:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		t = d
		goto j
	}
	goto c
J:
	U = 6
	goto K
t:
	base.MemoryCopy(m, X, c+16, s)
	goto u
v:
	base.MemoryCopy(m, X+s, d+16, Y)
	goto w
}
func Fn10764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, d, y, c, f, Z, aa, q, ab, ac, z, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, A, am, an, ao, ap, aq, r, ar, B, as int32
	var at, s, au, av, aw, ax, C, ay, az, aA, aB, aC, aD, k, g, D int32
	var E, F, aE, G, aF, H, aG, aH, h, aI, aJ, aK, I, aL, aM, i int32
	var aN, J, K, L, aO, t, N, aP, o, aQ, aR, l, O, aS, aT, u int32
	var v, aU, P, aV, aW, Q, aX, aY, n, aZ, a0, R, S, a1, T, w int32
	var a2, a3, a4, a5, U, p, a6, a7 int32
	var j, V, x, W float64
	var a8, a9 int64
	X = m.G0
	e = X - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + Y
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch y - 6 {
	case 0:
		goto o
	case 1:
		n = l0
		goto h
	case 2:
		goto p
	default:
	}
	if y != 0 {
		n = l0
		goto h
	}
	m.StepsLeft = b - 1
	Fn10268(m, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	n = 75657976
h:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aZ == 0 {
		goto q
	}
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if R == 10 {
		goto s
	}
	T = n
	w = R
t:
	switch w {
	case 0:
		U = 8631125
		goto i
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	a5 = Fn9610(m, w)
	a = m.M
	b = m.StepsLeft
	p = a5
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8526588, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn10266(m, f, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10267(m, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 75657976
z:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	m.StepsLeft = b - 1
	i = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, I, 0, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
c:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11809(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Z {
	case 0:
		goto C
	case 1, 2, 3, 5:
		goto D
	case 4:
		goto E
	case 6:
		goto F
	default:
		goto x
	case 10:
		goto G
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
k:
	m.StepsLeft = b - 1
	Fn10266(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = 0
	if g < E {
		goto H
	}
	F = g + 1
I:
	if uint32(D) < uint32(F) {
		goto J
	}
	if g < 0 {
		goto K
	}
	G = g
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+G+16))))
	H = aF<<2 + 75663200
M:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = k
	g = k
	goto l
E:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	k = aD
	goto d
N:
	m.StepsLeft = b - 1
	aB = Fn11857(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = aB
	goto d
G:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aA + 8
	goto B
f:
	if s&64 == 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8787978, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ax - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = at
	goto f
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn10267(m, l3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&64 != 0 {
		s = r
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		s = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
F:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+43)) = uint8(aa)
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < ab {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	z = 0
	m.StepsLeft = b - 1
	ad = Fn11850(m, q+16, ac, e+44, z, 1, z, e+43)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 4 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if af != 1 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 == 0 {
		goto S
	}
T:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	m.StepsLeft = b - 1
	Fn12106(m, 2, 9048910, e+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = an
	goto l
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	goto T
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	goto R
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto P
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 5 {
		goto N
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		k = 0
		goto d
	}
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) == 0 {
		k = base.I32_trunc_sat_f64_s(j)
		goto d
	}
	V = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), V)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto U
	}
	W = x
V:
	k = base.I32_trunc_sat_f64_u(W)
	goto d
U:
	W = base.F64_add(base.F64_ceil(x), V)
	goto V
H:
	F = E - g
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8815319, e+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 75663124
	goto M
K:
	G = g + D
	goto L
y:
	I = l1
	goto z
A:
	if i != d {
		goto W
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aR != 10 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O == 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O - 1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if P&65280 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
	goto c
W:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&65280 == 0 {
		o = i
		goto n
	}
	if J&255 == 10 {
		goto Y
	}
	t = i
Z:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	o = t
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d))) = a8
	goto c
Y:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = K + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aO == 0 {
		o = L
		goto n
	}
	t = L
	goto Z
X:
	a9 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	m.StepsLeft = b - 1
	Fn9571(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn10267(m, l3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto r
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	w = a1
	goto t
i:
	p = U
	goto e
v:
	U = 8679773
	goto i
u:
	p = 8694171
	goto e
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p = a4 + 16
	goto e
}
func Fn10786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, ab, c, Q, k, A, B, ac, ad, ae, af, ag, h, C, ah int32
	var ai, aj, ak, f, al, am, an, ao, R, D, ap, aq, d, ar, as, at int32
	var au, E, F, av, G, aw, ax, v, H, ay, az, aA, w, aB, aC, aD int32
	var r, aE, S, aF, l, aG, aH, aI, aJ, aK, T, aL, aM, aN, aO, i int32
	var s, aP, aQ, aR, aS, aT, n, j, U, aU, aV, o, aW, aX, g, I int32
	var J, aY, x, V, t, aZ, K, L, W, X, p, y, a0, a1, Y, q int32
	var a2, a3, a4, a5, a6, u, a7, a8, a9, N, z, ba, bb, bc, Z, bd int32
	var be, bf, O, P int32
	var bg int64
	_ = ai
	aa = m.G0
	e = aa - 48
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + ab
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch Q - 7 {
	case 0:
		i = l0
		goto i
	default:
		h = l0
		C = Q
	case 3:
		goto s
	}
t:
	switch C - 6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if uint32(C) <= 2 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10464(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto x
	}
	o = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch aW - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	a4 = Fn10270(m, j, o, e+32, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 - 4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aP) < 2 {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn11466(m, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aS&64 != 0 {
		n = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT - 1
	n = i
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 7 {
		i = A
		goto i
	}
	if 2 < uint32(B) {
		h = A
		C = B
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ac == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ad = Fn10271(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
F:
	m.StepsLeft = b - 1
	af = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
		n = A
		goto c
	}
a:
	m.StepsLeft = b
	return
v:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	if l1 == 0 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10267(m, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 75657976
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	m.StepsLeft = b - 1
	d = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, D, 1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 75657976 {
		goto G
	}
	if d == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != 10 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if aB != 1 {
		r = d
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	m.StepsLeft = b - 1
	Fn9571(m, w)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = d
f:
	if r == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
g:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = aE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11809(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
u:
	if l1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	ai = Fn11355(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10250(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
I:
	m.StepsLeft = b - 1
	Fn10473(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
j:
	if l2 != 1 {
		D = l1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao == 1 {
		goto K
	}
	R = 0
L:
	D = l1 + R
	goto k
K:
	R = 16
	goto L
G:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8467500, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
H:
	if E == 0 {
		goto l
	}
	if d == c {
		v = d
		H = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		v = c
		H = G
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = c
	H = ax
m:
	if H&255 == 8 {
		r = v
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8467500, e+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = v
	goto f
w:
	m.StepsLeft = b - 1
	l = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aH != 2 {
		n = h
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	m.StepsLeft = b - 1
	Fn10256(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	T = aK - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		n = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn11500(m, l)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aM != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10267(m, l4)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
x:
	m.StepsLeft = b - 1
	U = Fn11486(m, j, 75657976)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if U != 0 {
		P = U
		goto h
	}
	m.StepsLeft = b - 1
	Fn10264(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
o:
	if O != 0 {
		P = O
		goto h
	}
	goto E
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ba&4 == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bb) <= uint32(z) {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = bc + z<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if bd != 0 {
		P = Z
		goto h
	}
q:
	m.StepsLeft = b - 1
	be = Fn11490(m, j, z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = be
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	z = N
	goto p
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = a9
	goto r
e:
	m.StepsLeft = b - 1
	a7 = Fn11475(m, j, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = a7
	goto o
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	o = a3 + 8
	goto y
A:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < I {
		u = g
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I <= 47 {
		goto M
	}
N:
	x = g + 16
	V = e + 44
	t = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	K = base.B2i32(aZ == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(x+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		q = t
		goto d
	}
	W = J - K
	X = 10
	if base.B2i32(X < W)|base.B2i32(W == X)&base.B2i32(51 <= L) != 0 {
		q = t
		goto d
	}
	p = L - 48
	y = K + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	if J == y {
		goto P
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	Y = (a1 - 48) & 255
	if 9 < uint32(Y) {
		q = t
		goto d
	}
	p = p*10 + Y
	y = y + 1
	goto O
z:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	N = aX
	goto r
M:
	if I != 45 {
		u = g
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aY-58)&255) < 246 {
		u = g
		goto e
	}
	goto N
Q:
	if q == 0 {
		u = g
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = a2
	goto p
d:
	goto Q
P:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a0 == 45 {
		goto R
	}
	if p < 0 {
		q = t
		goto d
	}
S:
	q = 1
	goto d
R:
	if p-1 < 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0 - p
	goto S
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	u = a6
	goto e
}
func Fn12181(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aX, c, u, aY, d, b, H, aZ, a0, a1, v, I, J, K, a2, a3 int32
	var w, L, aj, a4, a5, N, a6, a7, a8, O, P, ak, al, Q, R, a9 int32
	var ba, bb, x, S, bc, bd, y, z, be, bf, bg, bh, bi, bj, T, q int32
	var am, bk, an, bl, bm, ao, bn, bo, ap, aq, bp, bq, br, i, ar, U int32
	var bs, bt, V, W, bu, bv, g, j, X, r, A, B, bw, bx, by, as int32
	var bz, Y, bA, at, bB, bC, au, bD, av, bE, Z, f, bF, aw, ax, ay int32
	var h, l, az, aA, bG, bH, bI, bJ, bK, bL, aB, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, aa, bZ, b0, ab, b1, b2, b3, ac int32
	var ad, ae, b4, b5, b6, C, D, b7, b8, b9, ca, cb, cc, aC, aD, cd int32
	var s, aE, ce, aF, cf, cg, aG, ch, ci, aH, aI, cj, ck, cl, aJ, af int32
	var cm, cn, co, ag, n, cp, aK, cq, cr, aL, cs, ct, aM, aN, cu, cv int32
	var cw, ah, k, p, aO, t, cx, aP, aQ, E, ai, cy, cz, cA, F, G int32
	var cB, aR, cC, cD, aS, cE, aT, cF, cG, aU, cH, cI, aV, aW, cJ, cK int32
	var cL, o int32
	_, _, _ = bZ, cC, cF
	aX = m.G0
	c = aX - 48
	m.G0 = c
	u = -1
	if l0 == 0 {
		o = u
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aY == 0 {
		o = u
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		o = u
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		o = u
		goto c
	}
	H = 0
	if b == H {
		v = H
		goto q
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aZ&3 != 0 {
		v = H
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = a0 - a1
q:
	if l1 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == E {
		F = E
		goto r
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cy&3 != 0 {
		F = E
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = cz + cA
r:
	G = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+24)))
	if cB&2 != 0 {
		goto G
	}
	if G == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	aT = 0
	m.StepsLeft = e - 1
	cF = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, cE, F, c+40, aT, c+44, aT)
	a = m.M
	e = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto g
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cH&7 != 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(cI-aV) < uint32(aU) {
		goto g
	}
	aW = aU + aV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cK+aW))) = uint8(cJ)
g:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = cL
c:
	m.G0 = c + 48
	m.StepsLeft = e
	return o
F:
	I = v
	J = 0
I:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	K = 0
	if d == K {
		w = K
		goto s
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if a2&3 != 0 {
		w = K
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = a3
s:
	if 65536 <= uint32(w) {
		goto J
	}
	L = w
K:
	aj = L << 2
	if uint32(I) <= uint32(aj) {
		goto L
	}
	P = I
M:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	ak = 262144
	if uint32(ak) <= uint32(P) {
		goto N
	}
	al = P
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = 0
	if b == R {
		x = R
		goto t
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a9&3 != 0 {
		x = R
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = ba + bb
t:
	S = 0
	if d == S {
		y = S
		goto u
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bc&3 != 0 {
		y = S
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	y = bd
u:
	z = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if be&2 != 0 {
		goto P
	}
	if z == 0 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	m.StepsLeft = e - 1
	bi = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bh, x, c+40, y, c+44, 0)
	a = m.M
	e = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	T = bi
Q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	am = 0
	if base.B2i32(d == am)|base.B2i32(q == am) != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bk&3 != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(an) < uint32(q) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an - q
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + q
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm - q
h:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bn&7 != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bo-ap) < uint32(ao) {
		goto i
	}
	aq = ao + ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(bq+aq))) = uint8(bp)
i:
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i = br + J
	ar = T >> 31 & T
	switch ar + 3 {
	case 0:
		aJ = i
		goto w
	case 1:
		goto R
	default:
		k = ar
		p = i
	}
e:
	aO = 0
	if base.B2i32(k != aO)&base.B2i32(p <= aO) != 0 {
		t = k
		goto x
	}
	if k != -4 {
		o = p
		goto c
	}
	t = k
x:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cx == 0 {
		goto S
	}
T:
	o = t
	goto c
j:
	k = -1
	p = ah
	goto e
U:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	if base.B2i32(d == n)|1 != 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cp&3 != 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aK) < uint32(n) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK - n
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + n
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cr - n
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto l
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cs&7 != 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ct-aM) < uint32(aL) {
		goto l
	}
	aN = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cv+aN))) = uint8(cu)
l:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = cw + J
	goto j
J:
	L = 65536
	goto K
L:
	m.StepsLeft = e - 1
	a4 = Fn12138(m, b, aj)
	a = m.M
	e = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 < 0 {
		goto V
	}
	N = 0
	if b == N {
		O = N
		goto y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a6&3 != 0 {
		O = N
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = a7 - a8
y:
	P = O
	goto M
b:
	m.StepsLeft = e
	return 0
V:
	t = -4
	goto x
N:
	al = ak
	goto O
v:
	goto U
P:
	if z == 0 {
		goto v
	}
	m.StepsLeft = e - 1
	bf = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, c+40, y, c+44)
	a = m.M
	e = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	T = bf
	goto Q
w:
	af = 0
	if b == af {
		ag = af
		goto z
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cm&3 != 0 {
		ag = af
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = cn - co
z:
	I = ag
	J = aJ
	goto I
R:
	U = 0
	if d == U {
		V = U
		goto A
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bs&3 != 0 {
		V = U
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = bt
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	W = 0
	if d == W {
		g = W
		goto B
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bu&3 != 0 {
		g = W
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	g = bv
B:
	j = c + 12
	X = 0
	if base.B2i32(g == X)|base.B2i32(j == X) == X {
		goto W
	}
	if j == 0 {
		goto X
	}
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
X:
	Z = -1
C:
	f = Z
m:
	if f <= 0 {
		goto Y
	}
	bF = 8998
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bF)
	if uint32(f) < 10 {
		goto Z
	}
	aw = 2
aa:
	if uint32(f) <= 99 {
		h = aw
		goto n
	}
	if uint32(f) < 1000 {
		goto ab
	}
	ax = 4
ac:
	if uint32(f) <= 9999 {
		h = ax
		goto n
	}
	if 999999 < uint32(f) {
		h = 7
		goto n
	}
	if uint32(f) < 100000 {
		goto ad
	}
	ay = 6
ae:
	h = ay
n:
	l = c + 16 | 2 + h
	az = 10
	aA = base.I32_div_u_s(f, az)
	bG = f - aA*az | 48
	*(*uint8)(unsafe.Add(a, uint32(l-1))) = uint8(bG)
	if uint32(h) < 2 {
		goto d
	}
	bH = base.I32_rem_u_s(aA, int32(10))
	bI = bH | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16|h))) = uint8(bI)
	if h == 2 {
		goto d
	}
	bJ = base.I32_div_u_s(f, int32(100))
	bK = base.I32_rem_u_s(bJ, int32(10))
	bL = bK | 48
	*(*uint8)(unsafe.Add(a, uint32(l-3))) = uint8(bL)
	if uint32(h) < 4 {
		goto d
	}
	aB = 4
	bM = base.I32_div_u_s(f, int32(1000))
	bN = base.I32_rem_u_s(bM, int32(10))
	bO = bN | 48
	*(*uint8)(unsafe.Add(a, uint32(l-aB))) = uint8(bO)
	if h == aB {
		goto d
	}
	bP = base.I32_div_u_s(f, int32(10000))
	bQ = base.I32_rem_u_s(bP, int32(10))
	bR = bQ | 48
	*(*uint8)(unsafe.Add(a, uint32(l-5))) = uint8(bR)
	if uint32(h) < 6 {
		goto d
	}
	bS = base.I32_div_u_s(f, int32(100000))
	bT = base.I32_rem_u_s(bS, int32(10))
	bU = bT | 48
	*(*uint8)(unsafe.Add(a, uint32(l-6))) = uint8(bU)
	if h != 7 {
		goto d
	}
	bV = base.I32_div_u_s(f, int32(1000000))
	bW = base.I32_rem_u_s(bV, int32(10))
	bX = bW | 48
	*(*uint8)(unsafe.Add(a, uint32(l-7))) = uint8(bX)
d:
	bY = 59
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bY)
	aa = h + 3
	m.StepsLeft = e - 1
	bZ = Fn12138(m, b, aa<<2)
	a = m.M
	e = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	ab = 0
	if b == ab {
		ac = ab
		goto D
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if b1&3 != 0 {
		ac = ab
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = b2 - b3
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = 0
	if b == ae {
		C = ae
		goto E
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if b4&3 != 0 {
		C = ae
		goto E
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = b5 + b6
E:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if b7&2 != 0 {
		goto af
	}
	if D == 0 {
		ah = i
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	m.StepsLeft = e - 1
	cb = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ca, C, c+40, c+16, c+44, 0)
	a = m.M
	e = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	aC = cb
ag:
	aD = -1
	if aC < 0 {
		k = aD
		p = i
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cd != aa {
		k = aD
		p = i
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = 0
	if base.B2i32(d == aE)|base.B2i32(s == aE) != 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ce&3 != 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aF) < uint32(s) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aF - s
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + s
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cg - s
o:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto p
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ch&7 != 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ci-aH) < uint32(aG) {
		goto p
	}
	aI = aG + aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(ck+aI))) = uint8(cj)
p:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aJ = cl + i
	goto w
W:
	r = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	A = r & 255
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= r {
		goto ah
	}
	if B < 2 {
		goto a
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if -65 < bw {
		goto a
	}
	if uint32(r) <= 4294967263 {
		goto ai
	}
	if B == 2 {
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < by {
		goto a
	}
	if uint32(r) <= 4294967279 {
		goto aj
	}
	if uint32(B) < 4 {
		goto a
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < bB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	au = A<<18&1835008 | bC&63<<12
	if uint32(au-1114112) < 4293918720 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	av = 63
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	f = bD&av | bE&av<<6 | au
	goto m
ah:
	if B <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = A
	goto m
ai:
	if uint32(r) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	f = A<<6&1984 | bx&63
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(j))) = 3
	as = A << 12 & 61440
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Y = as | bz&63<<6
	if uint32(Y) < 2048 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	at = Y | bA&63
	if uint32(Y) < 55296 {
		Z = at
		goto C
	}
	if uint32(as) < 57344 {
		goto a
	}
	Z = at
	goto C
Y:
	k = -2
	p = i
	goto e
Z:
	aw = 1
	goto aa
ab:
	ax = 3
	goto ac
ad:
	ay = 5
	goto ae
af:
	if D == 0 {
		ah = i
		goto j
	}
	m.StepsLeft = e - 1
	b8 = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, c+40, c+16, c+44)
	a = m.M
	e = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aC = b8
	goto ag
S:
	if t == -2 {
		goto ak
	}
	aP = 1
al:
	if t == -4 {
		goto am
	}
	aQ = aP
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ
	goto T
ak:
	aP = 81
	goto al
am:
	aQ = 2
	goto an
G:
	if G == 0 {
		goto ao
	}
	m.StepsLeft = e - 1
	cC = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, c+40, 0, c+44)
	a = m.M
	e = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto f
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aR
	goto f
H:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	goto f
}
func Fn13376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, am, f, F, an, ao, G, H, ap, aq, ar, k, as, s, at, au int32
	var o, av, j, aw, I, J, ax, K, ay, az, L, aA, aB, N, aC, O int32
	var P, Q, aD, t, u, p, n, aE, aF, v, aG, d, c, R, aH, aI int32
	var aJ, aK, S, i, aL, T, aM, U, aN, V, W, w, x, X, aO, Y int32
	var q, y, z, A, aP, aQ, aR, e, g, B, Z, aa, aS, aT, aU, aV int32
	var C, D, aW, aX, E, ab, ac, aY, aZ, a0, ad, a1, r, a2, a3, a4 int32
	var a5, ae, af, a6, ag, a7, ah, ai, aj, ak, al, a8, a9, ba, bb, bc int32
	var bd, be, h int32
	_, _, _ = an, aq, bb
	l = 0
	am = m.G0
	f = am - 16
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch F {
	case 0:
		goto c
	case 1:
		goto i
	default:
	}
	G = 1
	H = F - G
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = H
	if H != G {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13315(m, l0, 8851980)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn13342(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
c:
	k = l2 + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(as) < uint32(k) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if s != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	o = Fn13331(m, l0, k)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	if k != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = o
	j = o
n:
	m.StepsLeft = b - 1
	Fn13335(m, l0, j, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	J = 768
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ax&32 != 0 {
		goto o
	}
	K = base.B2i32(I&2048 == 0)
p:
	if K == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	az = Fn13883(m, ay, j, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = az
e:
	L = 0
	m.StepsLeft = b - 1
	aA = Fn13342(m, l0, L, L)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		h = l
		goto b
	}
	N = l2 + j
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aC)
	m.StepsLeft = b - 1
	O = Fn26287(m, j)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(l2) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn13315(m, l0, 8639376)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = l
	goto b
i:
	m.StepsLeft = b - 1
	an = Fn13342(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		h = l
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn13315(m, l0, 8395765)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = 0
	goto b
d:
	m.StepsLeft = b - 1
	bb = Fn13342(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13323(m, l0, 8395940)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = l
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(k) <= uint32(at) {
		j = s
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn13328(m, l0, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto k
l:
	base.MemoryFill(m, o, int32(0), k)
	goto m
o:
	K = base.B2i32(I&J != J)
	goto p
t:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(t)
	u = l2 - O - 2
	if t == 8 {
		goto u
	}
	p = 10
v:
	n = base.I32_div_u_s(u, p)
	if u != n*p {
		goto w
	}
	if 429496730 <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	m.StepsLeft = b - 1
	v = Fn13333(m, l0, n*10)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	if v == 0 {
		goto s
	}
	if uint32(p) <= uint32(u) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	q = 0
	if base.B2i32(l1 == q)|(base.B2i32(f == q)|base.B2i32(l0 == q)) == q {
		goto A
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn13328(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = 3
	goto b
q:
	P = O + j
	Q = P + 1
	if uint32(Q) <= uint32(N-2) {
		goto t
	}
	goto r
u:
	p = 6
	goto v
w:
	m.StepsLeft = b - 1
	Fn13315(m, l0, 8649022)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	h = 0
	goto b
x:
	m.StepsLeft = b - 1
	Fn13315(m, l0, 8657143)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = 0
	goto b
y:
	d = v
	c = P
	R = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(t != 8) == 0 {
		goto D
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	i = 8
	aL = S<<(uint(i)%32) | int32(uint32(S)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aL)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aM = T<<(uint(i)%32) | int32(uint32(T)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(aM)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aN = U<<(uint(i)%32) | int32(uint32(U)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(aN)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	W = V<<(uint(i)%32) | int32(uint32(V)>>(uint(i)%32))
	w = c + 10
E:
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(W)
	x = 8
	X = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aO = X<<(uint(x)%32) | int32(uint32(X)>>(uint(x)%32))
	*(*uint16)(unsafe.Add(a, uint32(d+x))) = uint16(aO)
	Y = R - 1
	if Y != 0 {
		d = d + 10
		c = w
		R = Y
		goto C
	}
	goto z
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	W = aK
	w = c + 6
	goto E
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	m.StepsLeft = b - 1
	A = Fn13332(m, l0, y, z, 1, 16)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if A == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+212)) = A
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aR | 32
	e = f
	g = A + z<<4
	B = z
	Z = 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn13322(m, l0, 8852013)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ai = e
	aj = g
	ak = B
J:
	al = Z - 1
	if al != 0 {
		e = ai
		g = aj
		B = ak
		Z = al
		goto G
	}
	m.StepsLeft = b - 1
	Fn13328(m, l0, y)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	goto B
F:
	m.StepsLeft = b - 1
	Fn13324(m, l0, 8501533)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
K:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(aU)
	m.StepsLeft = b - 1
	aV = Fn26287(m, aa)
	a = m.M
	b = m.StepsLeft
	C = aV + 1
	m.StepsLeft = b - 1
	D = Fn13331(m, l0, C)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn13328(m, l0, y)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13324(m, l0, 8395880)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
H:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto K
	}
	goto I
N:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	af = ae * 10
	if af != 0 {
		goto O
	}
P:
	ag = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = ag
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7 | 8192
	ah = 16
	ai = e + ah
	aj = g + ah
	ak = ag
	goto J
L:
	if C != 0 {
		goto Q
	}
R:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < E {
		goto S
	}
	m.StepsLeft = b - 1
	Fn13313(m, l0, 8819622)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, D, aX, C)
	goto R
g:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	if r != 0 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn13328(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto M
S:
	if int64(uint64(base.I64_extend_i32_u(E)*10)>>32) == 0 {
		goto T
	}
	ad = 0
U:
	r = ad
	goto g
T:
	ab = E * 10
	if l0 == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ac == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aY = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	r = aY
	goto g
h:
	m.StepsLeft = b - 1
	a0 = Fn26300(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = a0
	goto U
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, r, a6, af)
	goto P
}
func Fn13813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, af, f, ag, ah, g, h, s, l, t, u, ai, i, v, w, x int32
	var y, z, A, n, B, aj, j, C, ak, D, o, E, F, al, G, H int32
	var am, d, e, p, I, J, K, an, k, L, N, O, P, Q, q, R int32
	var ao, r, S, T, U, V, ap, W, X, aq, Y, Z, ar, aa, as, ab int32
	var at, ac, au, ad, av, ae, c int32
	a = l2
	af = m.G0
	f = af - 16
	m.G0 = f
	if uint32(a) <= 127 {
		goto i
	}
	if a == 165 {
		goto j
	}
	if a == 8254 {
		goto k
	}
	if uint32(a-65377) < 63 {
		goto l
	}
g:
	if uint32(a) <= 255 {
		goto m
	}
	if uint32(a-768) < 352 {
		goto n
	}
	if uint32(a+-8192) < 800 {
		goto o
	}
	if uint32(a-9472) < 368 {
		goto p
	}
	if a&-256 == 12288 {
		goto q
	}
	if uint32(a-19968) < 20912 {
		goto r
	}
	if 239 < uint32(a-65280) {
		goto s
	}
	g = -16320
	h = 24215600
c:
	s = h + int32(uint32(a)>>2)&1073741820 + g
	if s != 0 {
		l = s
		goto h
	}
	j = -1
d:
	switch j + 1 {
	case 0:
		goto e
	default:
	case 3:
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return c
i:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	c = 1
	goto a
l:
	ae = a - -64
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(ae)
	*(*uint8)(unsafe.Add(b, uint32(f)+14)) = uint8(ae)
	c = 1
	goto a
j:
	ag = 92
	*(*uint8)(unsafe.Add(b, uint32(f)+14)) = uint8(ag)
	goto g
k:
	ah = 126
	*(*uint8)(unsafe.Add(b, uint32(f)+14)) = uint8(ah)
	goto g
e:
	if uint32(a-8448) < 448 {
		goto u
	}
	if a&-128 == 9216 {
		goto v
	}
	if a&-32 == 12288 {
		goto w
	}
	if uint32(a-12800) < 464 {
		goto x
	}
	if uint32(a-19968) < 1936 {
		goto y
	}
	if uint32(a-22272) < 704 {
		goto z
	}
	if uint32(a-23296) < 736 {
		goto A
	}
	if uint32(a-24320) < 7328 {
		goto B
	}
	if uint32(a-32000) < 688 {
		goto C
	}
	if uint32(a-33536) < 704 {
		goto D
	}
	if uint32(a-34816) < 1744 {
		goto E
	}
	if uint32(a-36864) < 3808 {
		goto F
	}
	if uint32(a-63744) < 304 {
		goto G
	}
	if 239 < uint32(a-65280) {
		goto f
	}
	d = 24354080
	e = -16320
b:
	p = e + (d + int32(uint32(a)>>2)&1073741820)
	if p == 0 {
		goto f
	}
	I = int32(1) << (uint(a&15) % 32)
	J = int32(*(*uint16)(unsafe.Add(b, uint32(p)+2)))
	if I&J == 0 {
		goto f
	}
	K = 2
	if uint32(l3) < uint32(K) {
		goto H
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	k = 1
	L = J & (I - k)
	N = int32(uint32(L)>>(uint(k)%32))&5461 + L&21845
	O = int32(uint32(N)>>2)&4915 + N&13107
	P = 1799
	Q = int32(uint32(O)>>4)&P + O&P
	q = 8
	R = int32(*(*uint16)(unsafe.Add(b, uint32(an<<(uint(k)%32)+(Q&15+int32(uint32(Q)>>(uint(q)%32)))<<(uint(k)%32))+uint32(_consts[65]))))
	ao = R<<(uint(q)%32) | int32(uint32(R)>>(uint(q)%32))
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(ao)
	c = K
	goto a
t:
	if uint32(l3) < 2 {
		goto I
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f)+14)))
	if 83 < uint32((C-33)&255) {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f)+15)))
	D = ak - 33
	if 93 < uint32(D&255) {
		goto e
	}
	o = C - 33
	if uint32(o&510) < 62 {
		goto J
	}
	E = 193
K:
	F = 1
	al = E + int32(uint32(o)>>(uint(F)%32))
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(al)
	G = (0-o&F)&94 + D
	if uint32(G&255) < 63 {
		goto L
	}
	H = 65
M:
	am = H + G
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(am)
	c = 2
	goto a
h:
	t = int32(1) << (uint(a&15) % 32)
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l)+2)))
	if t&u == 0 {
		goto N
	}
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	i = 1
	v = u & (t - i)
	w = int32(uint32(v)>>(uint(i)%32))&5461 + v&21845
	x = 2
	y = int32(uint32(w)>>(uint(x)%32))&4915 + w&13107
	z = 1799
	A = int32(uint32(y)>>4)&z + y&z
	n = 8
	B = int32(*(*uint16)(unsafe.Add(b, uint32(ai<<(uint(i)%32)+(A&15+int32(uint32(A)>>(uint(n)%32)))<<(uint(i)%32))+uint32(_consts[64]))))
	aj = B<<(uint(n)%32) | int32(uint32(B)>>(uint(n)%32))
	*(*uint16)(unsafe.Add(b, uint32(f+14))) = uint16(aj)
	j = x
	goto d
m:
	l = int32(uint32(a)>>2)&1073741820 + 24209840
	goto h
n:
	g = -192
	h = 24209904
	goto c
o:
	g = -2048
	h = 24210000
	goto c
p:
	g = -2368
	h = 24210208
	goto c
q:
	g = -3072
	h = 24210304
	goto c
r:
	g = -4992
	h = 24210368
	goto c
s:
	j = -1
	goto d
N:
	j = -1
	goto d
I:
	c = -2
	goto a
J:
	E = 129
	goto K
L:
	H = 64
	goto M
f:
	r = a - 57344
	if uint32(r) <= 1879 {
		goto O
	}
	Y = -1
	if a <= 65503 {
		goto P
	}
	switch a - 65504 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		c = Y
		goto a
	}
u:
	d = 24349248
	e = -2112
	goto b
v:
	d = 24349360
	e = -2304
	goto b
w:
	d = 24349392
	e = -3072
	goto b
x:
	d = 24349408
	e = -3200
	goto b
y:
	d = 24349536
	e = -4992
	goto b
z:
	d = 24350032
	e = -5568
	goto b
A:
	d = 24350208
	e = -5824
	goto b
B:
	d = 24350400
	e = -6080
	goto b
C:
	d = 24352240
	e = -8000
	goto b
D:
	d = 24352416
	e = -8384
	goto b
E:
	d = 24352592
	e = -8704
	goto b
F:
	d = 24353040
	e = -9216
	goto b
G:
	d = 24354000
	e = -15936
	goto b
H:
	c = -2
	goto a
O:
	S = 2
	if uint32(l3) < uint32(S) {
		goto S
	}
	T = 65535
	U = 188
	V = base.I32_div_u_s(r&T, U)
	ap = V | 240
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(ap)
	W = r - V*U
	if uint32(W&T) < 63 {
		goto T
	}
	X = 65
U:
	aq = X + W
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(aq)
	c = S
	goto a
S:
	c = -2
	goto a
T:
	X = 64
	goto U
P:
	if a != 8741 {
		goto V
	}
	aa = 2
	if uint32(l3) < uint32(aa) {
		goto W
	}
	as = 24961
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(as)
	c = aa
	goto a
X:
	ab = 2
	if uint32(l3) < uint32(ab) {
		goto Y
	}
	at = 31873
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(at)
	c = ab
	goto a
V:
	if a == 65293 {
		goto X
	}
	if a != 65374 {
		c = Y
		goto a
	}
	Z = 2
	if !(uint32(l3) < uint32(Z)) {
		ar = 24705
		*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(ar)
		c = Z
		goto a
	}
	c = -2
	goto a
W:
	c = -2
	goto a
Y:
	c = -2
	goto a
Q:
	ad = 2
	if uint32(l3) < uint32(ad) {
		goto Z
	}
	av = 37249
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(av)
	c = ad
	goto a
R:
	ac = 2
	if !(uint32(l3) < uint32(ac)) {
		au = 37505
		*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(au)
		c = ac
		goto a
	}
	c = -2
	goto a
Z:
	c = -2
	goto a
}
func Fn13822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	k := m.StepsLeft
	a := m.M
	var ai, c, b, e, i, j, aj, ak, I, J, al, x, y, am, z, A int32
	var K, L, B, N, O, f, P, C, Q, q, r, R, S, T, U, D int32
	var E, V, W, u, X, Y, Z, aa, t, ab, o, p, F, ac, ad, G int32
	var ae, s, af, l, v, w, ag, n, ah, g, h, d, H int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = l2
	b = 0
	e = ai
c:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch i - 14 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 13:
		goto p
	}
	f = base.I32_extend8_s(i)
	switch e {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = k
	return b + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 3
	m.StepsLeft = k
	return Q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 4
	m.StepsLeft = k
	return ab
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.StepsLeft = k
	return b<<1 ^ -1
v:
	if F == 161 {
		H = 38733
		goto g
	}
	d = o
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	m.StepsLeft = k
	return (g ^ -1) << 1
b:
	goto w
x:
	ah = 0
	if uint32(b+4) <= uint32(l3) {
		c = c + 3
		b = j
		e = ah
		goto c
	}
	g = j
	h = ah
	goto b
o:
	if e == 2 {
		goto y
	}
	B = e
z:
	N = 1
	O = b + N
	if uint32(b+2) <= uint32(l3) {
		c = c + N
		b = O
		e = B
		goto c
	}
	g = O
	h = B
	goto b
n:
	if e == 1 {
		goto A
	}
	A = e
B:
	K = 1
	L = b + K
	if uint32(b+2) <= uint32(l3) {
		c = c + K
		b = L
		e = A
		goto c
	}
	g = L
	h = A
	goto b
p:
	j = b + 3
	if uint32(l3) < uint32(j) {
		goto C
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aj - 36 {
	case 0:
		goto D
	default:
		d = e
		goto a
	case 4:
		goto E
	}
C:
	g = b
	h = e
	goto b
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch al - 40 {
	case 0:
		goto F
	default:
		d = e
		goto a
	case 24, 26:
		goto G
	}
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ak - 66 {
	case 0:
		goto x
	default:
		d = e
		goto a
	case 7:
		goto H
	case 8:
	}
	J = 1
	if uint32(b+4) <= uint32(l3) {
		c = c + 3
		b = j
		e = J
		goto c
	}
	g = j
	h = J
	goto b
H:
	I = 2
	if uint32(b+4) <= uint32(l3) {
		c = c + 3
		b = j
		e = I
		goto c
	}
	g = j
	h = I
	goto b
F:
	y = b + 4
	if uint32(l3) < uint32(y) {
		goto I
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if am != 68 {
		d = e
		goto a
	}
	z = 4
	if uint32(b+5) <= uint32(l3) {
		c = c + z
		b = y
		e = z
		goto c
	}
	g = y
	h = z
	goto b
G:
	x = 3
	if uint32(b+4) <= uint32(l3) {
		c = c + x
		b = j
		e = x
		goto c
	}
	g = j
	h = x
	goto b
I:
	g = b
	h = e
	goto b
A:
	A = 2
	goto B
y:
	B = 1
	goto z
u:
	ab = b + 2
	if uint32(l3) < uint32(ab) {
		goto J
	}
	o = 4
	if f < 0 {
		d = o
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if p < 0 {
		d = o
		goto a
	}
	if 115 <= uint32(f) {
		goto K
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 62 <= uint32((G-48)&255) {
		goto L
	}
M:
	s = -1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((af-33)&255) {
		n = s
		goto d
	}
	l = G*94 + af
	if uint32(l) <= 3604 {
		goto N
	}
	if uint32(l) <= 3886 {
		goto O
	}
	if uint32(l) <= 4544 {
		goto P
	}
	if 10345 < uint32(l) {
		n = s
		goto d
	}
	v = -9090
	w = 24230544
h:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(w+l<<1+v))))
	if ag == 65533 {
		n = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	n = 2
d:
	switch n + 1 {
	case 0:
		d = o
		goto a
	default:
		goto i
	case 3:
		goto k
	}
t:
	Q = b + 2
	if uint32(l3) < uint32(Q) {
		goto Q
	}
	q = 3
	if f < 0 {
		d = q
		goto a
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if r < 0 {
		d = q
		goto a
	}
	R = r & 255
	if uint32(f) <= 116 {
		goto R
	}
	T = 127
	if base.B2i32(r == T)|base.B2i32(f == T)|base.B2i32(uint32(r) < 33) != 0 {
		d = q
		goto a
	}
	if uint32((f-121)&255) <= 3 {
		goto S
	}
T:
	D = f*94 + r - 19223
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = D & 65535
	goto j
s:
	if 62 < uint32((f-33)&255) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 65344
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	goto f
r:
	if f < 0 {
		goto V
	}
	if i == 92 {
		goto W
	}
	if i != 126 {
		C = i
		goto m
	}
	C = 8254
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	goto f
q:
	P = 0
	if f < P {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto f
V:
	d = 1
	goto a
W:
	C = 165
	goto m
U:
	d = 2
	goto a
Q:
	g = b
	h = 3
	goto b
X:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = 255
	if base.B2i32(uint32((E-33)&V) < 8)|base.B2i32(uint32((E-48)&V) <= 68) == 0 {
		goto Y
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((W-33)&255) {
		goto Z
	}
	u = E*94 + W
	if uint32(u) <= 4544 {
		goto aa
	}
	if 10942 < uint32(u) {
		goto ab
	}
	X = -9090
	Y = 24197040
ac:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+u<<1+X))))
	if Z == 65533 {
		aa = -1
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	aa = 2
ad:
	t = aa
e:
	switch t + 1 {
	case 0:
		d = q
		goto a
	default:
		goto i
	case 3:
		goto j
	}
R:
	if f != 45 {
		goto X
	}
	if 88 < uint32((r-33)&255) {
		d = q
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[66]))))
	if S != 65533 {
		D = S
		goto l
	}
	d = q
	goto a
S:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i*188+R<<1)+uint32(_consts[67]))))
	if U != 65533 {
		D = U
		goto l
	}
	goto T
Y:
	t = -1
	goto e
Z:
	t = -1
	goto e
aa:
	if !(3825 <= uint32(u)) {
		X = -6270
		Y = 24195648
		goto ac
	}
	t = -1
	goto e
ab:
	t = -1
	goto e
J:
	g = b
	h = 4
	goto b
K:
	if uint32(f) <= 116 {
		goto ae
	}
	ad = 127
	if base.B2i32(p == ad)|base.B2i32(f == ad)|base.B2i32(uint32(p) < 33) != 0 {
		d = o
		goto a
	}
	H = i*94 + p&255 + 47253
	goto g
ae:
	if base.B2i32(p == 127)|base.B2i32(uint32(p) < 33) != 0 {
		d = o
		goto a
	}
	F = (f*94 + p - 90) & 255
	if 111 < uint32(F) {
		goto v
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[68]))))
	if ac != 65533 {
		H = ac
		goto g
	}
	d = o
	goto a
L:
	ae = G - 34
	if base.B2i32(9 < uint32(ae))|base.B2i32(int32(1)<<(uint(ae)%32)&945 == 0) != 0 {
		n = -1
		goto d
	}
	goto M
N:
	if 3310 <= uint32(l) {
		n = s
		goto d
	}
	v = -6458
	w = 24229424
	goto h
O:
	if 3793 <= uint32(l) {
		n = s
		goto d
	}
	v = -7210
	w = 24229600
	goto h
P:
	if 4162 <= uint32(l) {
		n = s
		goto d
	}
	v = -7774
	w = 24229984
	goto h
}
func Fn14019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, g, az, c, k, aA, f, E, p, aB, aC, F, aD, d, G, H int32
	var aE, aF, I, aG, J, aH, aI, aJ, K, L, N, O, aK, P, aL, aM int32
	var aN, Q, R, i, S, T, u, v, w, aO, U, x, aP, aQ, V, aR int32
	var y, aS, z, l, aT, q, aU, aV, W, aW, X, Y, Z, aa, aX, ab int32
	var ac, A, ad, ae, aY, af, B, e, ag, ah, aZ, ai, aj, ak, al, a0 int32
	var am, C, an, a1, D, r, a2, ao, ap, s, n, aq, a3, a4, a5, a6 int32
	var a7, a8, ar, a9, ba, bb, bc, as, bd, j, t, at, be, bf, bg, au int32
	var av, bh, bi, bj, bk, bl, o, bm, aw, ax, bn, bo, bp, bq, h int32
	ay = m.G0
	g = ay - 32
	m.G0 = g
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az != 2 {
		h = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aA == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto g
	}
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aD != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 2 <= uint32(d) {
		goto i
	}
	L = 0
j:
	if L != d {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 78393
	*(*int32)(unsafe.Add(a, uint32(g))) = 8583516
	P = 11
	m.StepsLeft = b - 1
	Fn13921(m, P, 8838205, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = P
b:
	m.G0 = g + 32
	m.StepsLeft = b
	return h
c:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bn != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	bp = Fn14016(m, ax, l1, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = bp
	goto b
g:
	p = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aC = aB & 251
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aC)
	F = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if F != 0 {
		p = F
		goto o
	}
	goto h
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	R = 16711935
	i = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	S = *(*int32)(unsafe.Add(a, uint32(k)+276))
	if S != 0 {
		goto q
	}
	z = N
	l = i
r:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = base.I32_div_u_s(aT, int32(5))
	if uint32(d) <= 1 {
		goto s
	}
	W = 2
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = base.I32_div_u_s(z, aW)
	Y = d - W
	Z = 1
	aa = q + Z
	aX = base.I32_rem_u_s(Y, aa)
	ab = Y - aX
	if X == ab+Z {
		goto t
	}
	ac = W
u:
	A = X
	ad = aa
	ae = ac + ab
v:
	aY = base.I32_div_u_s(ae+(q+(l-d)), q)
	af = d - (l + aY)
	B = A + 1
	e = af - base.B2i32(uint32(B) < uint32(d))&base.B2i32(uint32(af) < uint32(B))
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(e) {
		goto x
	}
	ak = 0
y:
	if base.B2i32(ak == e)|base.B2i32(e == B) != 0 {
		e = e - 1
		goto w
	}
	if uint32(d) < uint32(e) {
		goto z
	}
	if uint32(d) <= uint32(e) {
		s = 1
		n = 0
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am != 0 {
		goto A
	}
B:
	D = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	r = Fn14033(m, c, e, D, base.B2i32(l == i))
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ao = base.B2i32(r == 0)
	ap = D - 1
	if uint32(ap) <= uint32(e) {
		s = ao
		n = r
		goto d
	}
	if r == 0 {
		D = ap
		goto C
	}
	s = ao
	n = r
d:
	aq = 0
	if base.B2i32(i == aq)|(s^1)&base.B2i32(n != 101) == aq {
		goto D
	}
	j = n
E:
	if j == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if int32(1)<<(uint(t)%32)&67 != 0 {
		goto F
	}
	at = 0
G:
	if at != 0 {
		h = j
		goto b
	}
	be = base.B2i32(t == 2)
	if be == 0 {
		goto H
	}
I:
	au = 0
	m.StepsLeft = b - 1
	av = Fn14027(m, f, au, au)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if t == 2 {
		o = av
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if bi != 0 {
		o = av
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = 8589
	bj = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 4
	h = j
	goto b
i:
	G = 2
	H = d - G
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = base.I32_div_u_s(aE, int32(5))
	I = 1
	aG = base.I32_rem_u_s(H, aF+I)
	J = H - aG
	aH = *(*int32)(unsafe.Add(a, _consts[69]))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = base.I32_div_u_s(aH, aI)
	if J+I == aJ {
		goto J
	}
	K = G
K:
	L = K + J
	goto j
J:
	K = 3
	goto K
k:
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = base.I32_div_u_s(N, O)
	if d != aK+1 {
		goto p
	}
	goto l
a:
	m.StepsLeft = b
	return 0
q:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u <= 0 {
		goto L
	}
	v = 0
	w = T + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if aO == l0 {
		x = v
		goto f
	}
	U = v + 1
	if u != U {
		v = U
		w = w + 16
		goto M
	}
	x = u
f:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+268))
	aQ = *(*int32)(unsafe.Add(a, uint32(T+x<<4)))
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aP, aQ, d, i, O)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if uint32(V) < uint32(i) {
		goto N
	}
	y = i
O:
	if y == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[69]))
	z = aS
	l = y
	goto r
L:
	x = 0
	goto f
N:
	y = V
	goto O
s:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aV = base.I32_div_u_s(z, aU)
	A = aV
	ad = q + 1
	ae = 0
	goto v
t:
	ac = 3
	goto u
x:
	ag = 2
	ah = e - ag
	aZ = base.I32_rem_u_s(ah, ad)
	ai = ah - aZ
	if ai+1 == A {
		goto P
	}
	aj = ag
Q:
	ak = aj + ai
	goto y
P:
	aj = 3
	goto Q
z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 78420
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8583516
	al = 11
	m.StepsLeft = b - 1
	Fn13921(m, al, 8838205, g+16)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = al
	goto b
A:
	C = 0
	m.StepsLeft = b - 1
	an = Fn14032(m, am, C, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if an != 0 {
		s = C
		n = an
		goto d
	}
	goto B
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	m.StepsLeft = b - 1
	a5 = Fn14023(m, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if l == i {
		goto R
	}
S:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	as = 16711935
	*(*int32)(unsafe.Add(a, uint32(bc)+28)) = base.I32_rotr(e, int32(24))&as | base.I32_rotr(e&as, int32(8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bd)
	j = a5
	goto E
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+32)) = ar
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	*(*int32)(unsafe.Add(a, uint32(ba)+36)) = ar
	goto S
F:
	at = base.B2i32(uint32(t) <= 6)
	goto G
e:
	switch o&255 - 10 {
	case 0, 3:
		goto T
	default:
		h = j
		goto b
	}
U:
	m.StepsLeft = b - 1
	bk = Fn14034(m, f, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = bk
	goto e
H:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		goto U
	}
	goto I
T:
	bm = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = o
	if o != 0 {
		goto V
	}
	aw = 8590
W:
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = aw
	h = j
	goto b
V:
	aw = 8589
	goto W
m:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = bo
	goto n
}
func Fn14635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, a0, a1, j, r, W, X, Y, s, Z, aa, t, ab, a2, a3, ac int32
	var ad, ae, af, ag, ah, ai, k, a4, a5, u, v, w, aj, a6, a7, ak int32
	var al, x, a8, a9, am, g, e, y, an, z, ao, ap, ba, bb, aq, A int32
	var ar, as, B, C, D, E, at, bc, bd, au, av, c, d, aw, F, G int32
	var l, H, ax, ay, I, az, aA, aB, J, aC, be, bf, aD, aE, aF, aG int32
	var aH, aI, aJ, n, bg, bh, K, L, N, aK, bi, bj, aL, aM, O, aN int32
	var f, o, P, aO, aP, Q, aQ, h, bk, bl, bm, aR, bn, R, S, T int32
	var aS, bo, bp, aT, bq, aU, aV, br, bs, aW, p, q, aX, U, V, aY int32
	var aZ int64
	i = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int64)(unsafe.Add(a, uint32(a0)+32))
	if aZ&16384 == 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if a1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto p
	}
	g = am
	e = 1
	y = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if an <= 0 {
		c = e
		d = y
		goto a
	}
	z = g + 36
	ao = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2+ap<<2)))
	if 0 <= ba {
		goto g
	}
	if l3 != 0 {
		goto s
	}
t:
	aq = ao - 1
	if aq != 0 {
		z = z + 8
		ao = aq
		goto r
	}
	c = e
	d = y
a:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aw != 0 {
		g = aw
		e = c
		y = d
		goto q
	}
	F = c
	G = d
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ax != 0 {
		goto v
	}
	J = i
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aC != 0 {
		goto x
	}
	aE = l + 60
	aF = l - -64
y:
	aG = 75670236
	aH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aH == 0 {
		O = aG
		goto c
	}
	aI = aF
	aJ = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if J != bg {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = bh
	L = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == aK {
		goto B
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[70]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[70]))))
	if bi != bj {
		goto h
	}
C:
	aL = 1
	K = K + aL
	L = L + aL
	goto A
i:
	m.StepsLeft = b
	return aY
b:
	aY = 0
	goto i
d:
	if V != 0 {
		aY = U
		goto i
	}
	goto b
o:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 0 {
		goto D
	}
	X = W
	Y = 0
	s = r + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = (Y + X&223) * -1640531535
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa != 0 {
		X = aa
		Y = Z
		s = s + 1
		goto E
	}
	t = Z
F:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ab != 0 {
		goto G
	}
	ad = j + 60
	ae = j - -64
H:
	af = 75670236
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ag == 0 {
		x = af
		goto e
	}
	ah = ae
	ai = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if t != a4 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = a5
	v = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == aj {
		goto K
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[70]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[70]))))
	if a6 != a7 {
		goto j
	}
L:
	ak = 1
	u = u + ak
	v = v + ak
	goto J
D:
	t = 0
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	a3 = base.I32_rem_u_s(t, a2)
	ac = ab + a3<<3
	ad = ac
	ae = ac + 4
	goto H
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a8 != 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	U = 1
	V = base.B2i32(a9 != 0)
	goto d
N:
	x = af
	goto e
j:
	al = ai - 1
	if al != 0 {
		ah = k
		ai = al
		goto I
	}
	goto N
K:
	if w != 0 {
		goto L
	}
	x = k
	goto e
M:
	m.StepsLeft = b
	return 1
p:
	F = 1
	G = i
	goto u
O:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto P
	}
	B = 1
	if A == 0 {
		c = e
		d = B
		goto a
	}
	C = A
	D = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if E == at {
		goto R
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[70]))))
	if bc != bd {
		c = e
		d = B
		goto a
	}
S:
	au = 1
	C = C + au
	D = D + au
	goto Q
g:
	goto O
s:
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if ap == bb {
		goto g
	}
	goto t
k:
	c = 2
	d = av
	goto a
P:
	as = 1
	if A == 0 {
		av = as
		goto k
	}
	c = e
	d = as
	goto a
R:
	if E != 0 {
		goto S
	}
	av = B
	goto k
v:
	ay = ax
	I = H + 1
	az = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aB != 0 {
		ay = aB
		I = I + 1
		az = aA
		goto T
	}
	J = aA
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bf = base.I32_rem_u_s(J, be)
	aD = aC + bf<<3
	aE = aD
	aF = aD + 4
	goto y
c:
	aN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aN == 0 {
		U = F
		V = G
		goto d
	}
	f = aN
	o = F
	P = G
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aO <= 0 {
		p = o
		q = P
		goto l
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	Q = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aP {
		goto W
	}
X:
	aV = Q + 1
	if aV != aO {
		Q = aV
		goto V
	}
	p = o
	q = P
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aX != 0 {
		f = aX
		o = p
		P = q
		goto U
	}
	U = p
	V = q
	goto d
Y:
	O = aG
	goto c
h:
	aM = aJ - 1
	if aM != 0 {
		aI = n
		aJ = aM
		goto z
	}
	goto Y
B:
	if N != 0 {
		goto C
	}
	O = n
	goto c
Z:
	if aZ&34359738368 != 0 {
		goto m
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if br == 0 {
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	goto Z
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+Q<<3)+40))
	h = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if bk < 0 {
		goto ab
	}
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = bm + h*12
	if aQ != 0 {
		goto ad
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+10)))
	if bq&1 != 0 {
		goto n
	}
f:
	aU = h + 1
	if aU != aP {
		h = aU
		goto aa
	}
	goto X
ab:
	if l3 == 0 {
		goto f
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if h != bl {
		goto f
	}
	goto ac
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(aR)))
	R = bn
	S = aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T == aS {
		goto af
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[70]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[70]))))
	if bo != bp {
		goto f
	}
ag:
	aT = 1
	R = R + aT
	S = S + aT
	goto ae
af:
	if T != 0 {
		goto ag
	}
	goto n
m:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs == l1 {
		goto ah
	}
	aW = o
ai:
	p = aW
	q = 1
	goto l
ah:
	aW = 2
	goto ai
}
func Fn14680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ak, l, q, d, I, al, am, r, s, t, J, an, ao, K, ap int32
	var u, aq, c, L, f, ar, as, at, au, N, O, P, i, j, Q, av int32
	var R, aw, ax, ay, v, w, x, y, S, az, T, aA, h, U, aB, z int32
	var V, A, W, X, Y, aC, Z, B, aa, ab, aD, aE, C, D, E, ac int32
	var aF, p, ad, aG, F, G, H, ae, aH, af, aI, aJ, ag, ah, aK, aL int32
	var ai, n, aj, k, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, g int32
	_, _ = a2, a4
	o = 0
	ak = m.G0
	l = ak - 16
	m.G0 = l
	q = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if d == 1 {
		goto i
	}
	if l4 == 0 {
		c = o
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn13946(m, ap, base.I64_extend_i32_u(d<<2))
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	c = u
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 0 {
		goto k
	}
l:
	k = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aM&k == 0 {
		goto m
	}
n:
	if c == 0 {
		g = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(aR) <= uint32(c) {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(aS) <= uint32(c) {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(c) < uint32(aU) {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = c
	g = k
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return g
i:
	I = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if I < 0 {
		c = o
		goto f
	}
	if q == 0 {
		g = o
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+I*12)))
	r = am
	s = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == J {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[70]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))))
	if an != ao {
		c = 0
		goto f
	}
r:
	K = 1
	r = r + K
	s = s + K
	goto p
q:
	if t == 0 {
		g = o
		goto a
	}
	goto r
b:
	m.StepsLeft = b
	return 0
j:
	g = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	g = 0
	goto a
k:
	f = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	if d != ar {
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if as == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if at != 0 {
		goto d
	}
	if q != 0 {
		goto t
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	if au&3 != 2 {
		goto d
	}
	N = 0
	if base.B2i32(c == N)|base.B2i32(d <= N) != 0 {
		goto c
	}
	O = d & 3
	P = 0
	if 4 <= uint32(d) {
		goto u
	}
	w = P
v:
	x = c + w<<2
	y = w<<3 + l2 + 36
	S = O
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	T = S - 1
	if T != 0 {
		x = x + 4
		y = y + 8
		S = T
		goto w
	}
	goto c
d:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj != 0 {
		f = aj
		goto s
	}
	goto l
e:
	if d == n {
		goto c
	}
	goto d
x:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(aA+h<<1))))
	if U < 0 {
		n = h
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = aB + U*12
	V = int32(*(*uint16)(unsafe.Add(a, uint32(z)+10)))
	if V&512 != 0 {
		goto z
	}
	B = 0
A:
	if B != 0 {
		goto B
	}
	aa = 24998640
C:
	ab = h << 2
	aD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(ab+aD)))
	C = aa
	D = aE
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if E == ac {
		goto E
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[70]))))
	if aK != aL {
		n = h
		goto e
	}
F:
	ai = 1
	C = C + ai
	D = D + ai
	goto D
t:
	if base.B2i32(d <= 0) == 0 {
		goto x
	}
	n = 0
	goto e
u:
	i = c
	j = l2
	Q = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	R = 4
	aw = *(*int32)(unsafe.Add(a, uint32(j+44)))
	*(*int32)(unsafe.Add(a, uint32(i+R))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j+52)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(j+60)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ay
	v = Q + R
	if d&2147483644 != v {
		i = i + 16
		j = j + 32
		Q = v
		goto G
	}
	if O == 0 {
		goto c
	}
	w = v
	goto v
z:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	W = Fn26287(m, A)
	a = m.M
	b = m.StepsLeft
	X = W + A
	if V&4 != 0 {
		goto H
	}
	Z = X
I:
	B = Z + 1
	goto A
H:
	Y = 1
	m.StepsLeft = b - 1
	aC = Fn26287(m, X+Y)
	a = m.M
	b = m.StepsLeft
	Z = aC + A + W + Y
	goto I
B:
	aa = B
	goto C
E:
	if E != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	p = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = l2 + 36 + p<<3
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	F = aG
	G = aF
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == ae {
		goto L
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[70]))))
	if aI != aJ {
		goto M
	}
N:
	ag = 1
	F = F + ag
	G = G + ag
	goto K
O:
	n = h
	goto e
M:
	ah = p + 1
	if ah != d {
		p = ah
		goto J
	}
	goto O
L:
	if H != 0 {
		goto N
	}
	if c != 0 {
		goto P
	}
Q:
	if p == d {
		n = h
		goto e
	}
	af = h + 1
	if af != d {
		h = af
		goto y
	}
	goto c
P:
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = aH
	goto Q
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	m.StepsLeft = b - 1
	Fn13985(m, l0, 9040653, l)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto n
g:
	aY = *(*int32)(unsafe.Add(a, _consts[71]))
	if aY != 0 {
		goto R
	}
S:
	a6 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	g = k
	goto a
h:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if aW == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn13926(m, e, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	g = k
	goto a
o:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = c
	g = k
	goto a
R:
	aZ = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = 75669840
	a3 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = a3 - a0
	a4 = 75669876
	a5 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = a5 - 1
	goto S
}
func Fn14735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bQ, j, X, bR, bS, k, aE, bT, aF, bU, bV, bW, c, Y, bX int32
	var aG, z, o, Z, aH, aa, aI, N, bY, aJ, ab, s, e, A, bZ, aK int32
	var aL, aM, ac, O, ad, aN, aO, b0, b1, aP, aQ, ae, aR, aS, aT, aU int32
	var B, C, p, b2, b3, af, aV, ag, ah, l, ai, aj, ak, aW, b4, aX int32
	var al, t, f, D, b5, aY, aZ, a0, am, P, an, a1, a2, b6, b7, a3 int32
	var a4, ao, a5, a6, a7, a8, E, F, q, a9, ba, ap, b8, bb, b9, bc int32
	var aq, ca, G, ar, u, g, H, cb, bd, be, bf, as, Q, at, bg, bh int32
	var cc, cd, bi, bj, au, bk, bl, bm, bn, I, J, r, ce, bo, av, cf int32
	var R, cg, bp, ch, ci, cj, ck, bq, cl, n, aw, cm, h, br, S, K int32
	var bs, bt, bu, cn, v, bv, co, bw, cp, bx, by, cq, cr, cs, w, L int32
	var x, bz, T, bA, ct, cu, cv, cw, cx, cy, ax, cz, bB, cA, cB, bC int32
	var cC, bD, cD, cE, cF, cG, cH, d, bE, bF, U, ay, bG, bH, cI, i int32
	var y, bI, az, bJ, V, cJ, aA, aB, bK, bL, bM, aC, cK, cL, cM, bN int32
	var cN, cO, bO, cP, cQ, cR, bP, cS, cT int32
	var W int64
	aD = l3
	bQ = m.G0
	j = bQ - 48
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	if bR != 0 {
		goto n
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(bS) {
		goto n
	}
	k = l2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if aE != 0 {
		k = aE
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aF
	W = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = W
	bU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bU
	bV = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aF < bV {
		goto A
	}
B:
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+40)) = uint16(cT)
n:
	m.G0 = j + 48
	m.StepsLeft = b
	return
A:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = bW
	Y = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bX | aG&98
	z = Y << 4
	o = *(*int32)(unsafe.Add(a, uint32(bT+8+z)))
	m.StepsLeft = b - 1
	Z = Fn14632(m, o)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(Z)
	aH = 0
	if Z <= 64 {
		goto D
	}
	ag = k
	ah = aH
	l = Z
E:
	ai = 65
	if l == ai {
		n = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if base.B2i32(aj == 0)&base.B2i32(ag == k) != 0 {
		goto o
	}
	if aj != 0 {
		goto F
	}
	ap = ah
G:
	if ap&1&base.B2i32(l == 66) != 0 {
		goto p
	}
	b8 = base.B2i32(uint32(l) < 67)
	if ap&2 != 0 {
		goto H
	}
	bb = 1
I:
	if bb == 0 {
		goto p
	}
	if uint32(l) < 67 {
		goto o
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b9 != 36 {
		n = l
		goto b
	}
	bc = 70
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bc)
	n = bc
b:
	aw = j + 8
	cm = m.G0
	h = cm - 48
	m.G0 = h
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if br != 139 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aw
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	m.StepsLeft = b - 1
	cH = Fn14755(m, h+12, cG)
	a = m.M
	b = m.StepsLeft
	d = cH
a:
	m.G0 = h + 48
	if d != 0 {
		goto K
	}
L:
	switch n&255 - 65 {
	case 0:
		V = 1
		goto g
	case 1:
		goto M
	case 2, 5:
		aB = 8887805
		goto q
	case 3:
		goto N
	case 4:
		goto O
	default:
	}
k:
	m.StepsLeft = b - 1
	bO = Fn14149(m, l0, o)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto l
	}
	if bO != 0 {
		goto P
	}
r:
	bP = Y + 1
	cS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if bP < cS {
		c = c + 12
		Y = bP
		goto C
	}
	goto B
p:
	cl = 65
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cl)
	n = ai
	goto b
Q:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aD)
	n = aD
	goto b
D:
	aa = k
	aI = aH
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if N == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(bY+z)+8))
	ab = 0
	if aJ == ab {
		goto S
	}
	s = aJ
	e = ab
	A = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bZ - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto T
	default:
	case 76:
		goto U
	case 78, 137, 143:
		goto V
	case 82:
		goto W
	case 86:
		B = e
		C = A
		goto h
	case 119:
		goto X
	case 121, 133, 136:
		goto Y
	case 122:
		goto Z
	}
	B = e
	C = 1
h:
	p = B | C
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+z)+8))
	m.StepsLeft = b - 1
	af = Fn14632(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(af)
	aV = p | aI
	if af < 65 {
		aa = N
		aI = aV
		goto R
	}
	ag = N
	ah = aV
	l = af
	goto E
S:
	p = 0
	goto c
Y:
	p = e | 7
	goto c
U:
	p = e | 6
	goto c
X:
	p = e | 4
	goto c
W:
	p = e | 2
	goto c
V:
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aU != 0 {
		s = aU
		goto s
	}
	B = e
	C = A
	goto h
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	O = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 2 <= O {
		goto aa
	}
	ae = A
ab:
	if O&1 == 0 {
		B = e
		C = ae
		goto h
	}
	aR = e | ae
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(ac+O<<4-8)))
	if aT != 0 {
		s = aT
		e = aR
		A = aS
		goto s
	}
	B = aR
	C = aS
	goto h
T:
	m.StepsLeft = b - 1
	aK = Fn14632(m, s)
	a = m.M
	b = m.StepsLeft
	if aK == 66 {
		goto ac
	}
	aL = 7
ad:
	if 66 < aK {
		goto ae
	}
	aM = aL
af:
	p = aM | e
	goto c
ac:
	aL = 6
	goto ad
ae:
	aM = 5
	goto af
aa:
	ad = ac + 24
	aN = A
	aO = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	b1 = Fn14754(m, b0)
	a = m.M
	b = m.StepsLeft
	aP = b1 | aN
	aQ = aO + 2
	if aQ < O {
		ad = ad + 32
		aN = aP
		aO = aQ
		goto ag
	}
	ae = aP
	goto ab
o:
	if l != 66 {
		n = l
		goto b
	}
	aq = k
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	G = *(*int32)(unsafe.Add(a, uint32(ca+z)+8))
	ar = 0
	if G == ar {
		goto ai
	}
	u = G
	g = ar
	H = ar
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch cb - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto aj
	default:
	case 76:
		goto ak
	case 78, 137, 143:
		goto al
	case 82:
		goto am
	case 86:
		I = g
		J = H
		goto i
	case 119:
		goto an
	case 121, 133, 136:
		goto ao
	case 122:
		goto ap
	}
	I = g
	J = 1
i:
	r = I | J
d:
	if r&1 == 0 {
		goto aq
	}
ar:
	ck = aG | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(ck)
as:
	n = 66
	goto b
F:
	ak = aj
	aW = ah
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b4+z)+8))
	al = 0
	if aX == al {
		goto au
	}
	t = aX
	f = al
	D = al
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch b5 - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto av
	default:
	case 76:
		goto aw
	case 78, 137, 143:
		goto ax
	case 82:
		goto ay
	case 86:
		E = f
		F = D
		goto j
	case 119:
		goto az
	case 121, 133, 136:
		goto aA
	case 122:
		goto aB
	}
	E = f
	F = 1
j:
	q = E | F
e:
	a9 = q | aW
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	if ba != 0 {
		ak = ba
		aW = a9
		goto at
	}
	ap = a9
	goto G
au:
	q = 0
	goto e
aA:
	q = f | 7
	goto e
aw:
	q = f | 6
	goto e
az:
	q = f | 4
	goto e
ay:
	q = f | 2
	goto e
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a8 != 0 {
		t = a8
		goto u
	}
	E = f
	F = D
	goto j
aB:
	am = *(*int32)(unsafe.Add(a, uint32(t)+20))
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= P {
		goto aC
	}
	ao = D
aD:
	if P&1 == 0 {
		E = f
		F = ao
		goto j
	}
	a5 = f | ao
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(am+P<<4-8)))
	if a7 != 0 {
		t = a7
		f = a5
		D = a6
		goto u
	}
	E = a5
	F = a6
	goto j
av:
	m.StepsLeft = b - 1
	aY = Fn14632(m, t)
	a = m.M
	b = m.StepsLeft
	if aY == 66 {
		goto aE
	}
	aZ = 7
aF:
	if 66 < aY {
		goto aG
	}
	a0 = aZ
aH:
	q = a0 | f
	goto e
aE:
	aZ = 6
	goto aF
aG:
	a0 = 5
	goto aH
aC:
	an = am + 24
	a1 = D
	a2 = 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	b7 = Fn14754(m, b6)
	a = m.M
	b = m.StepsLeft
	a3 = b7 | a1
	a4 = a2 + 2
	if a4 < P {
		an = an + 32
		a1 = a3
		a2 = a4
		goto aI
	}
	ao = a3
	goto aD
H:
	bb = b8
	goto I
m:
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if bq != 0 {
		aq = bq
		goto ah
	}
	goto as
ai:
	r = 0
	goto d
ao:
	r = g | 7
	goto d
ak:
	r = g | 6
	goto d
an:
	r = g | 4
	goto d
am:
	r = g | 2
	goto d
al:
	bn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bn != 0 {
		u = bn
		goto t
	}
	I = g
	J = H
	goto i
ap:
	as = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(as)))
	if 2 <= Q {
		goto aJ
	}
	au = H
aK:
	if Q&1 == 0 {
		I = g
		J = au
		goto i
	}
	bk = g | au
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(as+Q<<4-8)))
	if bm != 0 {
		u = bm
		g = bk
		H = bl
		goto t
	}
	I = bk
	J = bl
	goto i
aj:
	m.StepsLeft = b - 1
	bd = Fn14632(m, u)
	a = m.M
	b = m.StepsLeft
	if bd == 66 {
		goto aL
	}
	be = 7
aM:
	if 66 < bd {
		goto aN
	}
	bf = be
aO:
	r = bf | g
	goto d
aL:
	be = 6
	goto aM
aN:
	bf = 5
	goto aO
aJ:
	at = as + 24
	bg = H
	bh = 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	cd = Fn14754(m, cc)
	a = m.M
	b = m.StepsLeft
	bi = cd | bg
	bj = bh + 2
	if bj < Q {
		at = at + 32
		bg = bi
		bh = bj
		goto aP
	}
	au = bi
	goto aK
aq:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if ce&32 != 0 {
		goto aQ
	}
	R = G
aR:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cg != 168 {
		goto m
	}
	bp = int32(*(*int16)(unsafe.Add(a, uint32(R)+32)))
	if bp < 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+bp*12)+11)))
	if cj&8 == 0 {
		goto m
	}
	goto ar
aQ:
	bo = G
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if cf&32 != 0 {
		bo = av
		goto aS
	}
	R = av
	goto aR
q:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn26287(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bM = Fn26287(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn14281(m, X, bK, base.I64_extend_i32_u(bL)+base.I64_extend_i32_u(bM)+2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	cM = cL & 65019
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cM)
	if aC == 0 {
		goto k
	}
	bN = bL + 1
	if bN != 0 {
		goto aT
	}
aU:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	cO = cN | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cO)
	goto k
v:
	if aA == 0 {
		goto k
	}
	aB = aA
	goto q
J:
	if br != 168 {
		goto aV
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(o)+32)))
	K = aw
	bs = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 0 < bu {
		goto aX
	}
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = cp
	L = 0
	x = bs
w:
	if L != 0 {
		goto aZ
	}
	bz = w
a0:
	if bz != 0 {
		K = w
		bs = x
		goto aW
	}
	T = 0
	if L == T {
		d = T
		goto a
	}
	if x != 0 {
		goto a1
	}
	if S < 0 {
		goto a2
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ax = cy + S*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+10)))
	if cz&4 != 0 {
		goto a3
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	bC = int32(uint32(cB) >> 4)
	if bC == 0 {
		d = T
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[76])))
	d = cC
	goto a
aV:
	d = 0
	goto a
a4:
	bx = *(*int32)(unsafe.Add(a, uint32(v-36)))
	by = 0
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(v-31))))
	if cq&4 == by {
		w = K
		L = bx
		x = by
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	w = K
	L = bx
	x = cs
	goto w
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(o)+28))
	v = bt + 52
	bv = bu
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(v-28)))
	if co == cn {
		goto a4
	}
	bw = bv - 1
	if bw != 0 {
		v = v + 48
		bv = bw
		goto a5
	}
	goto aY
aZ:
	bz = 0
	goto a0
a1:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ct <= S {
		d = T
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(bA+S<<4+8)))
	m.StepsLeft = b - 1
	cx = Fn14755(m, h+12, cw)
	a = m.M
	b = m.StepsLeft
	d = cx
	goto a
a2:
	d = 8877171
	goto a
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	cA = Fn26287(m, bB)
	a = m.M
	b = m.StepsLeft
	d = cA + bB + 1
	goto a
K:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bE == 0 {
		goto a6
	}
	bF = 0
	U = 67
	ay = d + 1
	bG = bE
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 66
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[70]))))
	i = cI | bF<<8
	if i <= 1668050785 {
		goto a8
	}
	if base.B2i32(i == 1668050786)|base.B2i32(i == 1952807028) != 0 {
		y = bH
		goto f
	}
x:
	if base.B2i32(i != 1919246700)&base.B2i32(i != 1718382433)&base.B2i32(i != 1685026146)|base.B2i32(U&255 != 67) == 0 {
		goto a9
	}
	if i&16777215 != 6909556 {
		y = U
		goto f
	}
	az = 68
y:
	bJ = 255
	if n&bJ == az&bJ {
		aA = d
		goto v
	}
	goto L
a6:
	az = 67
	goto y
ba:
	az = y
	goto y
f:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bI != 0 {
		bF = i
		U = y
		ay = ay + 1
		bG = bI
		goto a7
	}
	goto ba
bb:
	switch U&255 - 67 {
	case 0, 2:
		y = 65
		goto f
	default:
		goto x
	}
a8:
	if i == 1651273570 {
		goto bb
	}
	if i != 1667785074 {
		goto x
	}
	y = bH
	goto f
a9:
	y = 69
	goto f
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[77])))
	aA = cJ
	goto v
M:
	V = 5
	goto g
O:
	V = 4
	goto g
N:
	V = 2
	goto g
l:
	m.StepsLeft = b
	return
aT:
	base.MemoryCopy(m, aC+bM+1, aB, bN)
	goto aU
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.StepsLeft = b - 1
	Fn14563(m, X, c, cQ)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto l
	}
	goto r
	goto r
}
func Fn14817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, C, Y, Z, aa, D, ab, c, r, e, ac, E, ad, s, t int32
	var F, ae, G, af, g, i, ag, ah, H, ai, aj, I, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, J, av, aw, ax, ay, h, az, aA, aB int32
	var aC, aD, aE, aF, K, u, aG, aH, aI, aJ, j, k, v, L, aK, aL int32
	var l, w, N, aM, aN, n, x, O, aO, aP, o, y, P, aQ, aR, p int32
	var Q, aS, R, S, aT, aU, T, aV, aW, d, U, V, W, aX int32
	var aY, aZ, q, z, a0, a1, A, B int64
	_ = aT
	X = m.G0
	f = X - 32
	m.G0 = f
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z <= 1 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D <= 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = 0
	r = D
	e = ab
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if q&(aY|aZ^-1) != 0 {
		d = c
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z&q == 0 {
		d = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if ac&2 != 0 {
		d = c
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if E != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if ag != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(i)+380))
	if H == 0 {
		A = q
		B = z
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai == 9 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+104))
	I = aj + 1
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = I
	ak = *(*int32)(unsafe.Add(a, uint32(i)+388))
	if uint32(I) < uint32(ak) {
		A = q
		B = z
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+384))
	m.StepsLeft = b - 1
	am = m.T0[H].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9
	ao = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ao + 1
e:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = a0
	B = a1
d:
	if A != B {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ap&63 == 0 {
		goto t
	}
u:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = au | 8388608
f:
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if J <= 0 {
		goto v
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	ay = ax - 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(ay)
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if az&130 != 0 {
		goto w
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if aI&1 == 0 {
		d = c
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aJ != 172 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	if v == L {
		goto y
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[70]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[70]))))
	if aK == aL {
		goto g
	}
	l = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+j))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))))
	if w != N {
		goto A
	}
	if w != 0 {
		goto h
	}
	p = 25017432
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if Q == 0 {
		d = c
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(base.B2i32(Q == 65))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 8597
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8677
	if R == S {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn14111(m, f+4, R)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if T <= 0 {
		d = c
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	aW = aV - T<<1
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aW)
	d = c
a:
	U = 1
	if U < r {
		c = d
		r = r - U
		e = e + 48
		goto o
	}
	V = d & 65535
B:
	W = l2 - V
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if aX <= W {
		goto i
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(W)
i:
	m.G0 = f + 32
	m.StepsLeft = b
	return
l:
	aa = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aa == 0 {
		goto i
	}
	goto m
n:
	V = 0
	goto B
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	s = E << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+(ad-4))))
	if t == 0 {
		goto j
	}
	if t == e {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if F < 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae+F*48 == e {
		d = c
		goto a
	}
j:
	G = s - 4
	if G != 0 {
		s = G
		goto C
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9
	ah = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ah + 1
	goto s
b:
	m.StepsLeft = b
	return
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ar+as*48)+20)))
	if at&72 != 0 {
		goto f
	}
	goto u
v:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	aw = av + J
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aw)
	d = c
	goto a
w:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	m.StepsLeft = b - 1
	aD = Fn14630(m, aA, f+4, aC, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aF+1) < 3 {
		goto D
	}
	K = 20
E:
	if aD != 0 {
		goto F
	}
	u = 20
G:
	if uint32(u) <= uint32(c&65535) {
		d = c
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	aH = aG | 8192
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(aH)
	d = u
	goto a
D:
	K = 10
	goto E
F:
	u = K
	goto G
g:
	k = k + 1
	goto x
y:
	if v != 0 {
		goto g
	}
	p = 25017424
	goto c
H:
	n = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))))
	if x != O {
		goto J
	}
	if x == 0 {
		goto K
	}
L:
	n = n + 1
	goto I
h:
	l = l + 1
	goto z
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[70]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[70]))))
	if aM == aN {
		goto h
	}
	goto H
K:
	p = 25017440
	goto c
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[70]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[70]))))
	if aO == aP {
		goto L
	}
	o = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	if y != P {
		goto N
	}
	if y == 0 {
		p = 25017448
		goto c
	}
k:
	o = o + 1
	goto M
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[70]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[70]))))
	if aQ != aR {
		d = c
		goto a
	}
	goto k
	goto k
}
func Fn14923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mw, xd, z, mx, my, mz, eO, o, c, bn, xe, mA, eP, xf, mB, xg int32
	var xh, mC, eQ, xi, xj, xk, mD, cD, mE, xl, mF, xm, xn, xo, xp, xq int32
	var mG, xr, mH, xs, mI, mJ, xt, xu, xv, eR, eS, xw, eT, mK, eU, xx int32
	var mL, mM, eV, xy, eW, cE, mN, xz, xA, mO, xB, xC, eX, mP, xD, xE int32
	var xF, mQ, mR, mS, cF, eY, xG, xH, xI, eZ, e0, xJ, xK, mT, mU, xL int32
	var xM, mV, e1, mW, xN, e2, e3, mX, xO, xP, e4, xQ, xR, cG, bo, bp int32
	var mY, mZ, xS, m0, e5, bq, m1, e6, e7, e8, e9, m2, fa, m3, br, m4 int32
	var m5, m6, xT, fb, fc, bs, xU, fd, xV, xW, fe, ff, cH, fg, p, d int32
	var bt, xX, m7, fh, xY, m8, xZ, x0, m9, fi, x1, x2, x3, na, cI, nb int32
	var x4, nc, x5, x6, x7, x8, x9, nd, ya, ne, yb, nf, ng, yc, yd, ye int32
	var fj, fk, yf, fl, nh, fm, yg, ni, nj, fn, yh, fo, cJ, nk, yi, yj int32
	var nl, yk, yl, fp, nm, ym, yn, yo, nn, no, np, cK, fq, yp, yq, yr int32
	var fr, fs, ys, yt, nq, nr, yu, yv, ns, ft, nt, yw, fu, fv, nu, yx int32
	var yy, fw, yz, yA, cL, bu, bv, nv, nw, yB, nx, fx, bw, ny, fy, fz int32
	var fA, fB, nz, fC, nA, bx, nB, nC, nD, yC, fD, fE, by, yD, fF, yE int32
	var yF, fG, cM, nE, fH, cN, fI, fJ, bz, cO, yG, nF, nG, fK, q, e int32
	var bA, yH, nH, fL, yI, nI, yJ, yK, nJ, fM, yL, yM, yN, nK, cP, nL int32
	var yO, nM, yP, yQ, yR, yS, yT, nN, yU, nO, yV, nP, nQ, yW, yX, yY int32
	var fN, fO, yZ, fP, nR, fQ, y0, nS, nT, fR, y1, fS, cQ, nU, y2, y3 int32
	var nV, y4, y5, fT, nW, y6, y7, y8, nX, nY, nZ, cR, fU, y9, za, zb int32
	var fV, fW, zc, zd, n0, n1, ze, zf, n2, fX, n3, zg, fY, fZ, n4, zh int32
	var zi, f0, zj, zk, cS, bB, bC, n5, n6, zl, n7, f1, bD, n8, f2, f3 int32
	var f4, f5, n9, f6, oa, bE, ob, oc, od, zm, f7, f8, bF, zn, f9, zo int32
	var zp, ga, oe, cT, gb, r, f, bG, zq, of, gc, zr, og, zs, zt, oh int32
	var gd, zu, zv, zw, oi, cU, oj, zx, ok, zy, zz, zA, zB, zC, ol, zD int32
	var om, zE, on, oo, zF, zG, zH, ge, gf, zI, gg, op, gh, zJ, oq, or int32
	var gi, zK, gj, cV, os, zL, zM, ot, zN, zO, gk, ou, zP, zQ, zR, ov int32
	var ow, ox, cW, gl, zS, zT, zU, gm, gn, zV, zW, oy, oz, zX, zY, oA int32
	var gp, oB, zZ, gq, gr, oC, z0, z1, gs, z2, z3, cX, bH, bI, oD, oE int32
	var z4, oF, gt, bJ, oG, gu, gv, gw, gx, oH, gy, oI, bK, oJ, oK, oL int32
	var z5, gz, gA, bL, z6, gB, z7, z8, gC, oM, cY, gD, oN, cZ, oO, s int32
	var g, bM, z9, oP, gE, Aa, oQ, Ab, Ac, oR, gF, Ad, Ae, Af, oS, c0 int32
	var oT, Ag, oU, Ah, Ai, Aj, Ak, Al, oV, Am, oW, An, oX, oY, Ao, Ap int32
	var Aq, gG, gH, Ar, gI, oZ, gJ, As, o0, o1, gK, At, gL, c1, o2, Au int32
	var Av, o3, Aw, Ax, gM, o4, Ay, Az, AA, o5, o6, o7, c2, gN, AB, AC int32
	var AD, gO, gP, AE, AF, o8, o9, AG, AH, pa, gQ, pb, AI, gR, gS, pc int32
	var AJ, AK, gT, AL, AM, c3, bN, bO, pd, pe, AN, pf, gU, bP, pg, gV int32
	var gW, gX, gY, ph, gZ, pi, bQ, pj, pk, pl, AO, g0, g1, bR, AP, g2 int32
	var AQ, AR, AS, g3, g4, AT, pm, g5, t, h, bS, AU, pn, g6, AV, po int32
	var AW, AX, pp, g7, AY, AZ, A0, pq, c4, pr, A1, ps, A2, A3, A4, A5 int32
	var A6, pt, A7, pu, A8, pv, pw, A9, Ba, Bb, g8, g9, Bc, ha, px, hb int32
	var Bd, py, pz, hc, Be, hd, c5, pA, Bf, Bg, pB, Bh, Bi, he, pC, Bj int32
	var Bk, Bl, pD, pE, pF, c6, hf, Bm, Bn, Bo, hg, hh, Bp, Bq, pG, pH int32
	var Br, Bs, pI, hi, pJ, Bt, hj, hk, pK, Bu, Bv, hl, Bw, Bx, c7, bT int32
	var bU, pL, pM, By, pN, hm, bV, pO, hn, ho, hp, hq, pP, hr, pQ, bW int32
	var pR, pS, pT, Bz, hs, ht, bX, BA, hu, BB, BC, hv, pU, c8, hw, u int32
	var i, bY, BD, pV, hx, BE, pW, BF, BG, pX, hy, BH, BI, BJ, pY, c9 int32
	var pZ, BK, p0, BL, BM, BN, BO, BP, p1, BQ, p2, BR, p3, p4, BS, BT int32
	var BU, hz, hA, BV, hB, p5, hC, BW, p6, p7, hD, BX, hE, da, p8, BY int32
	var BZ, p9, B0, B1, hF, qa, B2, B3, B4, qb, qc, qd, db, hG, B5, B6 int32
	var B7, hH, hI, B8, B9, qe, qf, Ca, Cb, qg, hJ, qh, Cc, hK, hL, qi int32
	var Cd, Ce, hM, Cf, Cg, dc, bZ, b0, qj, qk, Ch, ql, hN, b1, qm, hO int32
	var hP, hQ, hR, qn, hS, qo, b2, qp, qq, qr, Ci, hT, hU, b3, Cj, hV int32
	var Ck, Cl, hW, qs, dd, hX, hY, qt, de, qu, hZ, h0, v, j, b4, Cm int32
	var qv, h1, Cn, qw, Co, Cp, qx, h2, Cq, Cr, Cs, qy, df, qz, Ct, qA int32
	var Cu, Cv, Cw, Cx, Cy, qB, Cz, qC, CA, qD, qE, CB, CC, CD, h3, h4 int32
	var CE, h5, qF, h6, CF, qG, qH, h7, CG, h8, dg, qI, CH, CI, qJ, CJ int32
	var CK, h9, qK, CL, CM, CN, qL, qM, qN, dh, ia, CO, CP, CQ, ib, ic int32
	var CR, CS, qO, qP, CT, CU, qQ, id, qR, CV, ie, ig, qS, CW, CX, ih int32
	var CY, CZ, di, b5, b6, qT, qU, C0, qV, ii, b7, qW, ij, ik, il, im int32
	var qX, in, qY, b8, qZ, q0, q1, C1, io, ip, b9, C2, iq, C3, C4, ir int32
	var is, dj, it, w, k, ca, C5, q2, iu, C6, q3, C7, C8, q4, iv, C9 int32
	var Da, Db, q5, dk, q6, Dc, q7, Dd, De, Df, Dg, Dh, q8, Di, q9, Dj int32
	var ra, rb, Dk, Dl, Dm, iw, ix, Dn, iy, rc, iz, Do, rd, re, iA, Dp int32
	var iB, dl, rf, Dq, Dr, rg, Ds, Dt, iC, rh, Du, Dv, Dw, ri, rj, rk int32
	var dm, iD, Dx, Dy, Dz, iE, iF, DA, DB, rl, rm, DC, DD, rn, iG, ro int32
	var DE, iH, iI, rp, DF, DG, iJ, DH, DI, dn, cb, cc, rq, rr, DJ, rs int32
	var iK, cd, rt, iL, iM, iN, iO, ru, iP, rv, ce, rw, rx, ry, DK, iQ int32
	var iR, cf, DL, iS, DM, DN, iT, rz, iU, do, rA, A, iV, rB, rC, rD int32
	var rE, iW, x, l, cg, DO, rF, iX, DP, rG, DQ, DR, rH, iY, DS, DT int32
	var DU, rI, dp, rJ, DV, rK, DW, DX, DY, DZ, D0, rL, D1, rM, D2, rN int32
	var rO, D3, D4, D5, iZ, i0, D6, i1, rP, i2, D7, rQ, rR, i3, D8, i4 int32
	var dq, rS, D9, Ea, rT, Eb, Ec, i5, rU, Ed, Ee, Ef, rV, rW, rX, dr int32
	var i6, Eg, Eh, Ei, i7, i8, Ej, Ek, rY, rZ, El, Em, r0, i9, r1, En int32
	var ja, jb, r2, Eo, Ep, jc, Eq, Er, ds, ch, ci, r3, r4, Es, r5, jd int32
	var cj, r6, je, jf, jg, jh, r7, ji, r8, ck, r9, sa, sb, Et, jj, jk int32
	var cl, Eu, jl, Ev, Ew, sc, jm, jn, dt, y, n, cm, Ex, sd, jo, Ey int32
	var se, Ez, EA, sf, jp, EB, EC, ED, sg, du, sh, EE, si, EF, EG, EH int32
	var EI, EJ, sj, EK, sk, EL, sl, sm, EM, EN, EO, jq, jr, EP, js, sn int32
	var jt, EQ, so, sp, ju, ER, jv, dv, sq, ES, ET, sr, EU, EV, jw, ss int32
	var EW, EX, EY, st, su, sv, dw, jx, EZ, E0, E1, jy, jz, E2, E3, sw int32
	var sx, E4, E5, sy, jA, sz, E6, jB, jC, sA, E7, E8, jD, E9, Fa, dx int32
	var cn, co, sB, sC, Fb, sD, jE, cp, sE, jF, jG, jH, jI, sF, jJ, sG int32
	var cq, sH, sI, sJ, Fc, jK, jL, cr, Fd, jM, Fe, Ff, jN, sK, jO, dy int32
	var sL int32
	var dz, cs, sM, sN, jP, sO, dA, sP, sQ, jQ, dB, sR, jR, jS, jT, sS int64
	var sT, sU, Y, aF, jU, sV, sW, sX, jV, jW, dC, jX, sY, sZ, N, Fg int64
	var Fh, Fi, Fj, s0, s1, s2, dD, s3, jY, s4, s5, Z, s6, s7, dE, jZ int64
	var j0, s8, j1, aG, j2, aa, s9, ta, aH, dF, j3, aI, B, dG, ct, tb int64
	var tc, j4, td, dH, te, tf, j5, dI, tg, j6, j7, j8, th, ti, tj, ab int64
	var aJ, j9, tk, tl, tm, ka, kb, dJ, kc, tn, to, O, Fk, Fl, Fm, Fn int64
	var tp, tq, tr, dK, ts, kd, tt, tu, ac, tv, tw, dL, ke, kf, tx, kg int64
	var aK, kh, ad, ty, tz, aL, dM, ki, aM, C, dN, cu, tA, tB, kj, tC int64
	var dO, tD, tE, kk, dP, tF, kl, km, kn, tG, tH, tI, ae, aN, ko, tJ int64
	var tK, tL, kp, kq, dQ, kr, tM, tN, P, Fo, Fp, Fq, Fr, tO, tP, tQ int64
	var dR, tR, ks, tS, tT, af, tU, tV, dS, kt, ku, tW, kv, aO, kw, ag int64
	var tX, tY, aP, dT, kx, aQ, D, dU, cv, tZ, t0, ky, t1, dV, t2, t3 int64
	var kz, dW, t4, kA, kB, kC, t5, t6, t7, ah, aR, kD, t8, t9, ua, kE int64
	var kF, dX, kG, ub, uc, Q, Fs, Ft, Fu, Fv, ud, ue, uf, dY, ug, kH int64
	var uh, ui, ai, uj, uk, dZ, kI, kJ, ul, kK, aS, kL, aj, um, un, aT int64
	var d0, kM, aU, E, d1, cw, uo, up, kN, uq, d2, ur, us, kO, d3, ut int64
	var kP, kQ, kR, uu, uv, uw, ak, aV, kS, ux, uy, uz, kT, kU, d4, kV int64
	var uA, uB, R, Fw, Fx, Fy, Fz, uC, uD, uE, d5, uF, kW, uG, uH, al int64
	var uI, uJ, d6, kX, kY, uK, kZ, aW, k0, am, uL, uM, aX, d7, k1, aY int64
	var F, d8, cx, uN, uO, k2, uP, d9, uQ, uR, k3, ea, uS, k4, k5, k6 int64
	var uT, uU, uV, an, aZ, k7, uW, uX, uY, k8, k9, eb, la, uZ, u0, S int64
	var FA, FB, FC, FD, u1, u2, u3, ec, u4, lb, u5, u6, ao, u7, u8, ed int64
	var lc, ld, u9, le, a0, lf, ap, va, vb, a1, ee, lg, a2, G, ef, cy int64
	var vc, vd, lh, ve, eg, vf, vg, li, eh, vh, lj, lk, ll, vi, vj, vk int64
	var aq, a3, lm, vl, vm, vn, ln, lo, ei, lp, vo, vp, T, FE, FF, FG int64
	var FH, vq, vr, vs, ej, vt, lq, vu, vv, ar, vw, vx, ek, lr, ls, vy int64
	var lt, a4, lu, as, vz, vA, a5, el, lv, a6, H, em, cz, vB, vC, lw int64
	var vD, en, vE, vF, lx, eo, vG, ly, lz, lA, vH, vI, vJ, at, a7, lB int64
	var vK, vL, vM, lC, lD, ep, lE, vN, vO, U, FI, FJ, FK, FL, vP, vQ int64
	var vR, eq, vS, lF, vT, vU, au, vV, vW, er, lG, lH, vX, lI, a8, lJ int64
	var av, vY, vZ, a9, es, lK, ba, I, et, cA, v0, v1, lL, v2, eu, v3 int64
	var v4, lM, ev, v5, lN, lO, lP, v6, v7, v8, aw, bb, lQ, v9, wa, wb int64
	var lR, lS, ew, lT, wc, wd, V, FM, FN, FO, FP, we, wf, wg, ex, wh int64
	var lU, wi, wj, ax, wk, wl, ey, lV, lW, wm, lX, bc, lY, ay, wn, wo int64
	var bd, ez, lZ, be, J, eA, cB, wp, wq, l2, wr, eB, ws, wt, l3, eC int64
	var wu, l4, l5, l6, wv, ww, wx, az, bf, l7, wy, wz, wA, l8, l9, eD int64
	var ma, wB, wC, W, FQ, FR, FS, FT, wD, wE, wF, eE, wG, mb, wH, wI int64
	var aA, wJ, wK, eF, mc, md, wL, me, bg, mf, aB, wM, wN, bh, eG, mg int64
	var bi, K, eH, cC, wO, wP, mh, wQ, eI, wR, wS, mi, eJ, wT, mj, mk int64
	var ml, wU, wV, wW, aC, bj, mm, wX, wY, wZ, mn, mo, eK, mp, w0, w1 int64
	var X, FU, FV, FW, FX, w2, w3, w4, eL, w5, mq, w6, w7, aD, w8, w9 int64
	var eM, mr, ms, xa, mt, bk, mu, aE, xb, xc, bl, eN, mv, bm, L int64
	_ = yG
	mw = 0
	xd = m.G0
	z = xd - 16
	m.G0 = z
	if l1 == 133 {
		goto c2
	}
	bz = l1
	cO = mw
c3:
	yG = base.B2i32(bz != 126)
	if bz != 126 {
		hY = cO
		goto bm
	}
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = nF
	nG = l0 + cO
	fK = nF
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = fK + nG
	e = z + 12
	dN = 0
	cu = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[82]))))
	switch yH {
	case 0:
		goto c5
	case 1:
		goto c6
	case 2, 27:
		af = cu
		goto I
	case 3:
		goto bn
	case 4, 5:
		goto c7
	case 6:
		goto c8
	case 7:
		goto c9
	case 8:
		goto da
	case 9:
		goto db
	case 10:
		goto dc
	case 11:
		goto dd
	case 12:
		goto de
	case 13:
		goto df
	case 14:
		goto dg
	case 15:
		goto dh
	case 16:
		goto di
	case 17:
		goto dj
	case 18:
		goto dk
	case 19:
		goto dl
	case 20:
		goto dm
	case 21:
		goto dn
	case 22:
		goto do
	case 23:
		goto dp
	case 24:
		goto dq
	case 25:
		goto dr
	case 26:
		goto ds
	default:
	case 29:
		goto dt
	case 30:
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
a:
	aP = 1
ae:
	D = aP
l:
	ga = fK + base.I32_wrap_i64(D)
	oe = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if oe&-2 == 184 {
		fK = ga
		goto c4
	}
	if oe != 22 {
		gD = ga
		goto bo
	}
	cT = 1
	gb = ga
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = gb + nG
	f = z + 12
	dU = 0
	cv = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[82]))))
	switch zq {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2, 27:
		ai = cv
		goto J
	case 3:
		goto bp
	case 4, 5:
		goto dy
	case 6:
		goto dz
	case 7:
		goto dA
	case 8:
		goto dB
	case 9:
		goto dC
	case 10:
		goto dD
	case 11:
		goto dE
	case 12:
		goto dF
	case 13:
		goto dG
	case 14:
		goto dH
	case 15:
		goto dI
	case 16:
		goto dJ
	case 17:
		goto dK
	case 18:
		goto dL
	case 19:
		goto dM
	case 20:
		goto dN
	case 21:
		goto dO
	case 22:
		goto dP
	case 23:
		goto dQ
	case 24:
		goto dR
	case 25:
		goto dS
	case 26:
		goto dT
	default:
	case 29:
		goto dU
	case 30:
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
b:
	aT = 1
af:
	E = aT
m:
	gC = gb + base.I32_wrap_i64(E)
	oM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch oM - 22 {
	case 0:
		goto dW
	case 1:
		goto dX
	default:
	}
	if oM != 186 {
		cY = cT
		goto aW
	}
	gD = gC
bo:
	oN = gD + cO
	cZ = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = oO
	s = cZ + (l0 + oN)
	g = z + 12
	d1 = 0
	cw = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[82]))))
	switch z9 {
	case 0:
		goto dZ
	case 1:
		goto d0
	case 2, 27:
		al = cw
		goto K
	case 3:
		goto bq
	case 4, 5:
		goto d1
	case 6:
		goto d2
	case 7:
		goto d3
	case 8:
		goto d4
	case 9:
		goto d5
	case 10:
		goto d6
	case 11:
		goto d7
	case 12:
		goto d8
	case 13:
		goto d9
	case 14:
		goto ea
	case 15:
		goto eb
	case 16:
		goto ec
	case 17:
		goto ed
	case 18:
		goto ee
	case 19:
		goto ef
	case 20:
		goto eg
	case 21:
		goto eh
	case 22:
		goto ei
	case 23:
		goto ej
	case 24:
		goto ek
	case 25:
		goto el
	case 26:
		goto em
	default:
	case 29:
		goto en
	case 30:
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
c:
	aX = 1
ag:
	F = aX
n:
	AS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 4294967293 < uint32(AS-186) {
		cZ = base.I32_wrap_i64(F) + cZ
		goto dY
	}
	g3 = oN + cZ
	g4 = l0 + g3
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	if AT != 40 {
		hY = g3
		goto bm
	}
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = pm
	g5 = pm
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = g5 + g4
	h = z + 12
	d8 = 0
	cx = 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[82]))))
	switch AU {
	case 0:
		goto eq
	case 1:
		goto er
	case 2, 27:
		ao = cx
		goto L
	case 3:
		goto br
	case 4, 5:
		goto es
	case 6:
		goto et
	case 7:
		goto eu
	case 8:
		goto ev
	case 9:
		goto ew
	case 10:
		goto ex
	case 11:
		goto ey
	case 12:
		goto ez
	case 13:
		goto eA
	case 14:
		goto eB
	case 15:
		goto eC
	case 16:
		goto eD
	case 17:
		goto eE
	case 18:
		goto eF
	case 19:
		goto eG
	case 20:
		goto eH
	case 21:
		goto eI
	case 22:
		goto eJ
	case 23:
		goto eK
	case 24:
		goto eL
	case 25:
		goto eM
	case 26:
		goto eN
	default:
	case 29:
		goto eO
	case 30:
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
d:
	a1 = 1
ah:
	G = a1
o:
	hv = g5 + base.I32_wrap_i64(G)
	pU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if pU&-2 == 184 {
		g5 = hv
		goto ep
	}
	if pU != 22 {
		hX = hv
		goto bs
	}
	c8 = 1
	hw = hv
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = hw + g4
	i = z + 12
	ef = 0
	cy = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[82]))))
	switch BD {
	case 0:
		goto eR
	case 1:
		goto eS
	case 2, 27:
		ar = cy
		goto M
	case 3:
		goto bt
	case 4, 5:
		goto eT
	case 6:
		goto eU
	case 7:
		goto eV
	case 8:
		goto eW
	case 9:
		goto eX
	case 10:
		goto eY
	case 11:
		goto eZ
	case 12:
		goto e0
	case 13:
		goto e1
	case 14:
		goto e2
	case 15:
		goto e3
	case 16:
		goto e4
	case 17:
		goto e5
	case 18:
		goto e6
	case 19:
		goto e7
	case 20:
		goto e8
	case 21:
		goto e9
	case 22:
		goto fa
	case 23:
		goto fb
	case 24:
		goto fc
	case 25:
		goto fd
	case 26:
		goto fe
	default:
	case 29:
		goto ff
	case 30:
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
e:
	a5 = 1
ai:
	H = a5
p:
	hW = hw + base.I32_wrap_i64(H)
	qs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch qs - 22 {
	case 0:
		goto fh
	case 1:
		goto fi
	default:
	}
	if qs != 186 {
		dd = c8
		goto aX
	}
	hX = hW
bs:
	hY = hX + g3
bm:
	qt = 0
	de = hY
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = qu
	hZ = l0 + de
	h0 = qu
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = h0 + hZ
	j = z + 12
	em = 0
	cz = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[82]))))
	switch Cm {
	case 0:
		goto fl
	case 1:
		goto fm
	case 2, 27:
		au = cz
		goto N
	case 3:
		goto bu
	case 4, 5:
		goto fn
	case 6:
		goto fo
	case 7:
		goto fp
	case 8:
		goto fq
	case 9:
		goto fr
	case 10:
		goto fs
	case 11:
		goto ft
	case 12:
		goto fu
	case 13:
		goto fv
	case 14:
		goto fw
	case 15:
		goto fx
	case 16:
		goto fy
	case 17:
		goto fz
	case 18:
		goto fA
	case 19:
		goto fB
	case 20:
		goto fC
	case 21:
		goto fD
	case 22:
		goto fE
	case 23:
		goto fF
	case 24:
		goto fG
	case 25:
		goto fH
	case 26:
		goto fI
	default:
	case 29:
		goto fJ
	case 30:
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
f:
	a9 = 1
aj:
	I = a9
q:
	ir = h0 + base.I32_wrap_i64(I)
	is = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if is&-2 == 184 {
		h0 = ir
		goto fk
	}
	if is == 22 {
		goto fL
	}
	A = is
	iV = ir
fM:
	rB = A - 114
	if int32(1)<<(uint(rB)%32)&7745 != 0 {
		goto fN
	}
	rC = 0
fO:
	if base.B2i32(A == 121)&base.B2i32(qt != 131)|rC != 0 {
		goto w
	}
	if A <= 95 {
		goto fP
	}
	if base.B2i32(A == 96)|base.B2i32(A == 133)|base.B2i32(A == 186) != 0 {
		goto w
	}
fQ:
	if base.B2i32(base.B2i32(bz != 19) == 0)&base.B2i32(A == 132) != 0 {
		goto w
	}
	if A == 19 {
		goto fR
	}
fS:
	qt = A
	de = iV + de
	goto fj
c2:
	mx = 0
	m.StepsLeft = b - 1
	my = Fn14923(m, l0, mx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = mx
	mz = l0 + my
	eO = mw
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = eO + mz
	c = z + 12
	dz = 0
	cs = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[82]))))
	switch xe {
	case 0:
		goto fU
	case 1:
		goto fV
	case 2, 27:
		Z = cs
		goto O
	case 3:
		goto bv
	case 4, 5:
		goto fW
	case 6:
		goto fX
	case 7:
		goto fY
	case 8:
		goto fZ
	case 9:
		goto f0
	case 10:
		goto f1
	case 11:
		goto f2
	case 12:
		goto f3
	case 13:
		goto f4
	case 14:
		goto f5
	case 15:
		goto f6
	case 16:
		goto f7
	case 17:
		goto f8
	case 18:
		goto f9
	case 19:
		goto ga
	case 20:
		goto gb
	case 21:
		goto gc
	case 22:
		goto gd
	case 23:
		goto ge
	case 24:
		goto gf
	case 25:
		goto gg
	case 26:
		goto gh
	default:
	case 29:
		goto gi
	case 30:
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
g:
	aH = 1
ak:
	B = aH
r:
	fe = eO + base.I32_wrap_i64(B)
	ff = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ff&-2 == 184 {
		eO = fe
		goto fT
	}
	if ff != 22 {
		fI = ff
		fJ = fe
		goto bw
	}
	cH = 1
	fg = fe
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = fg + mz
	d = z + 12
	dG = 0
	ct = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[82]))))
	switch xX {
	case 0:
		goto gl
	case 1:
		goto gm
	case 2, 27:
		ac = ct
		goto P
	case 3:
		goto bx
	case 4, 5:
		goto gn
	case 6:
		goto gp
	case 7:
		goto gq
	case 8:
		goto gr
	case 9:
		goto gs
	case 10:
		goto gt
	case 11:
		goto gu
	case 12:
		goto gv
	case 13:
		goto gw
	case 14:
		goto gx
	case 15:
		goto gy
	case 16:
		goto gz
	case 17:
		goto gA
	case 18:
		goto gB
	case 19:
		goto gC
	case 20:
		goto gD
	case 21:
		goto gE
	case 22:
		goto gF
	case 23:
		goto gG
	case 24:
		goto gH
	case 25:
		goto gI
	case 26:
		goto gJ
	default:
	case 29:
		goto gK
	case 30:
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
h:
	aL = 1
al:
	C = aL
s:
	fG = fg + base.I32_wrap_i64(C)
	cM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch cM - 22 {
	case 0:
		goto gM
	case 1:
		goto gN
	default:
	}
	if cM != 186 {
		fH = cM
		cN = cH
		goto aY
	}
	fI = cM
	fJ = fG
bw:
	bz = fI
	cO = fJ + my
	goto c3
x:
	B = 2
	goto r
Q:
	B = aI
	goto r
aZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	aI = j3
	goto Q
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	aI = dF
	goto Q
am:
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[83]))))
	if xU&70 == 0 {
		aH = aa
		goto ak
	}
	fd = base.I32_wrap_i64(aa) + o + 1
	s9 = aa
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ta = s9 + 1
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(xV)+uint32(_consts[83]))))
	if xW&70 != 0 {
		fd = fd + 1
		s9 = ta
		goto gO
	}
	aH = ta
	goto ak
a0:
	cG = 0
	bo = mJ
	bp = mI
	dE = dz
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bo-58)&255) <= 245 {
		goto gQ
	}
	mZ = bp
gR:
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(cG+(o+1)))))
	cG = cG + 1
	bo = xS
	bp = mZ
	dE = dE + 1
	goto gP
O:
	e4 = o + base.I32_wrap_i64(Z)
	s6 = Z - 1
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = s6 + 1
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(xQ)+uint32(_consts[83]))))
	if xR&70 != 0 {
		e4 = e4 + 1
		s6 = s7
		goto gS
	}
	j3 = s7
	goto aZ
by:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto g
gi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	B = 0
	goto r
gj:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xO != 187 {
		Z = cs
		goto O
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if xP != 191 {
		Z = cs
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	B = 3
	goto r
fU:
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xM != 39 {
		Z = cs
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	mV = o + 1
	s2 = 1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = s2 + 1
	e1 = mV + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[83]))))
	if xN&8 != 0 {
		mV = e1
		s2 = dD
		goto gT
	}
	if mW == 39 {
		goto gU
	}
gV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	e2 = e1
	jY = dD
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	mX = 0
	if base.B2i32(e3 == mX)|base.B2i32(e3 == 39) == mX {
		goto gX
	}
	s4 = jY
	s5 = base.I64_extend_i32_u(base.B2i32(e3 != 0))
gY:
	B = s5 + s4
	goto r
fV:
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(xB)+uint32(_consts[82]))))
	if 2 < uint32(xC) {
		Z = cs
		goto O
	}
	eX = o + 2
	sZ = 1
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = sZ + 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[82]))))
	if uint32(xD) < 3 {
		eX = eX + 1
		sZ = N
		goto gZ
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[83]))))
	if xE&70 != 0 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(N)-1))))
	Fg = int64(*(*uint8)(unsafe.Add(a, uint32(xF)+uint32(_consts[70]))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Fh = int64(*(*uint8)(unsafe.Add(a, uint32(mQ)+uint32(_consts[70]))))
	Fi = base.I64_rem_s(Fg*3^Fh<<2^N, int64(127))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fi))+uint32(_consts[84]))))
	if mR != 0 {
		goto g1
	}
bz:
	B = N
	goto r
fW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mL == 0 {
		goto g2
	}
	mM = mL
	Y = 1
	aF = dz
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = mM & 255
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[83]))))
	if xy&70 != 0 {
		goto g4
	}
	if base.B2i32(eV != 40)|base.B2i32(aF <= 0) == 0 {
		goto g5
	}
	if eV != 58 {
		dC = Y
		jX = aF
		goto bA
	}
	sW = Y + 1
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(sW)))))
	if xA != 58 {
		dC = Y
		jX = aF
		goto bA
	}
	sX = sW
	jV = aF
g6:
	jW = sX + 1
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(jW)))))
	if mO != 0 {
		mM = mO
		Y = jW
		aF = jV
		goto g3
	}
	dC = jW
	jX = jV
bA:
	if jX != 0 {
		aH = dC
		goto ak
	}
	sY = dC
g7:
	dF = sY
	goto aA
fX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	eU = o + 1
	sT = dz
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sU = sT + 1
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if 246 <= uint32((xx-58)&255) {
		eU = eU + 1
		sT = sU
		goto g8
	}
	aH = sU
	goto ak
g9:
	eT = o + 1
	jT = 1
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if mK == 0 {
		dF = jT
		goto aA
	}
	sS = jT + 1
	if mK != 93 {
		eT = eT + 1
		jT = sS
		goto ha
	}
	j3 = sS
	goto aZ
bv:
	mI = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = mI
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if mJ != 48 {
		goto a0
	}
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xt|32 != 120 {
		goto a0
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(xu)+uint32(_consts[83]))))
	if xv&8 == 0 {
		goto a0
	}
	eR = o + 3
	jS = 3
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[83]))))
	if xw&8 == 0 {
		goto hc
	}
hd:
	eR = eR + 1
	jS = jS + 1
	goto hb
gh:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if 245 < uint32((xs-58)&255) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto g
he:
	mG = mA
	jQ = 1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mG == bn {
		goto hg
	}
	sR = jQ
hh:
	jR = sR + 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(jR)))))
	if mH != 0 {
		mG = mH
		jQ = jR
		goto hf
	}
	dF = jR
	goto aA
gg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto g
gf:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto g
ge:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto g
f1:
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xq != 124 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto x
f6:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xp != 61 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto x
f4:
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch xo - 61 {
	case 0:
		goto hk
	case 1:
		goto hl
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto g
f3:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch xn - 60 {
	case 0:
		goto hm
	case 1:
		goto hn
	case 2:
		goto ho
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto g
f5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xm == 61 {
		goto hp
	}
	sQ = 1
hq:
	B = sQ
	goto r
gd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto g
f7:
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xk != 42 {
		goto by
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if mD == 0 {
		goto by
	}
	cD = o + 3
	mE = mD
	dA = 3
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mE == 42 {
		goto hs
	}
ht:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if mF == 0 {
		sP = dA
		goto bB
	}
	cD = cD + 1
	mE = mF
	dA = dA + 1
	goto hr
gc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto g
gb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto g
ga:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto g
f9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto g
f8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto g
f2:
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	mC = xh - 45
	if mC != 0 {
		goto hu
	}
	eQ = o + 2
	jP = 2
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	switch xi {
	case 0, 10:
		goto hw
	default:
	}
	eQ = eQ + 1
	jP = jP + 1
	goto hv
fY:
	eP = o + 1
	sM = dz
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sN = sM + 1
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	mB = 1
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(xf)+uint32(_consts[83]))))
	if xg&mB != 0 {
		eP = eP + mB
		sM = sN
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	aI = sN
	goto Q
fZ:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mA != 0 {
		goto he
	}
	dF = 1
	goto aA
f0:
	if bn != 93 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	B = 1
	goto r
hy:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto g
hz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if xj == 62 {
		goto hA
	}
	sO = 2
hB:
	B = sO
	goto r
hu:
	if mC == 17 {
		goto hz
	}
	goto hy
hw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	aI = jP
	goto Q
hA:
	sO = 3
	goto hB
bB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	aI = sP
	goto Q
hC:
	sP = dA + 1
	goto bB
hs:
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if xl == 47 {
		goto hC
	}
	goto ht
hp:
	sQ = 2
	goto hq
hm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto x
ho:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto x
hn:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto x
hl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto x
hk:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto x
hj:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto g
hi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto g
hD:
	if bn == 39 {
		goto hE
	}
	j3 = dB
	goto aZ
hg:
	dB = jQ + 1
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(dB)))))
	if xr != bn {
		goto hD
	}
	sR = dB
	goto hh
hE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	aI = dB
	goto Q
hc:
	if eS != 95 {
		bs = eS
		aa = jS
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto hd
g2:
	sY = 1
	goto g7
g4:
	sX = Y
	jV = aF + 1
	goto g6
g5:
	eW = o + base.I32_wrap_i64(Y) + 1
	jU = Y + 1
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if cE == 0 {
		goto hG
	}
	sV = jU + 1
	if cE != 41 {
		goto hH
	}
hI:
	if cE == 41 {
		aH = sV
		goto ak
	}
hG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	B = jU
	goto r
hH:
	mN = 1
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[83]))))
	if xz&mN == 0 {
		eW = eW + mN
		jU = sV
		goto hF
	}
	goto hI
g0:
	Z = N + 1
	goto O
bC:
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = xL
	goto bz
g1:
	mS = mR
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = mS & 255
	Fj = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[86]))))
	if N != Fj {
		goto aB
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[87]))))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[88]))))
	if mQ&223 != xG {
		goto aB
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[89]))))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if xH != xI&223 {
		goto aB
	}
	if N < 3 {
		goto bC
	}
	eZ = o + 2
	e0 = eY + 24995810
	s0 = N - 2
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if xJ != xK&223 {
		goto aB
	}
	mT = 1
	s1 = s0 - 1
	if base.B2i32(s1 == 0) == 0 {
		eZ = eZ + mT
		e0 = e0 + mT
		s0 = s1
		goto hK
	}
	goto bC
aB:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[90]))))
	if mU != 0 {
		mS = mU
		goto hJ
	}
	goto bz
gU:
	s3 = 1
	if dD&s3 == 0 {
		s4 = dD
		s5 = s3
		goto gY
	}
	goto gV
gX:
	e2 = e2 + 1
	jY = jY + 1
	goto gW
bD:
	if br|32 != 101 {
		bs = br
		aa = aG
		goto am
	}
	m5 = o + m3
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+1))))
	if uint32((m6-58)&255) <= 245 {
		goto hL
	}
hM:
	if m4 == 156 {
		goto hN
	}
hO:
	fb = base.I32_wrap_i64(aG) + o + 2
	j2 = aG + 2
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if uint32((fc-58)&255) <= 245 {
		goto hQ
	}
hR:
	fb = fb + 1
	j2 = j2 + 1
	goto hP
bE:
	bq = m0
	e6 = bp
	e8 = 154
	j0 = dE
	e5 = bq
	m1 = e6
	e7 = e8
	jZ = j0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 == 0 {
		goto hS
	}
	e9 = base.I32_wrap_i64(jZ)
	s8 = jZ
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = e9 + 1
	j1 = s8 + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+(o+1)))))
	if 245 < uint32((fa-58)&255) {
		e9 = m2
		s8 = j1
		goto hT
	}
	if fa != 95 {
		m3 = m2
		br = fa
		m4 = m1
		aG = j1
		goto bD
	}
	bq = 0
	e8 = 183
	j0 = j1
	e5 = bq
	e7 = e8
	jZ = j0
	goto bF
hU:
	m0 = 1
	goto bE
gQ:
	if bo == 95 {
		mY = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = mY
		mZ = mY
		goto gR
	}
	if bo != 46 {
		m3 = cG
		br = bo
		m4 = bp
		aG = dE
		goto bD
	}
	if bp != 156 {
		goto hU
	}
	m0 = 0
	goto bE
hS:
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	bq = 1
	e6 = e7
	e5 = bq
	m1 = e6
	goto bF
hL:
	switch m6 - 43 {
	case 0, 2:
	default:
		bs = br
		aa = aG
		goto am
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(m5+2))))
	if uint32((xT-58)&255) < 246 {
		bs = br
		aa = aG
		goto am
	}
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto hO
hQ:
	if fc == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto hR
	}
	bs = fc
	aa = j2
	goto am
hV:
	fI = fH
	fJ = fG
	goto bw
y:
	C = 2
	goto s
R:
	C = aM
	goto s
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	aM = ki
	goto R
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	aM = dM
	goto R
an:
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[83]))))
	if yD&70 == 0 {
		aL = ad
		goto al
	}
	fF = base.I32_wrap_i64(ad) + p + 1
	ty = ad
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	tz = ty + 1
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yE)+uint32(_consts[83]))))
	if yF&70 != 0 {
		fF = fF + 1
		ty = tz
		goto hW
	}
	aL = tz
	goto al
a2:
	cL = 0
	bu = ng
	bv = nf
	dL = dG
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bu-58)&255) <= 245 {
		goto hY
	}
	nw = bv
hZ:
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(cL+(p+1)))))
	cL = cL + 1
	bu = yB
	bv = nw
	dL = dL + 1
	goto hX
P:
	fw = p + base.I32_wrap_i64(ac)
	tv = ac - 1
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = tv + 1
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(yz)+uint32(_consts[83]))))
	if yA&70 != 0 {
		fw = fw + 1
		tv = tw
		goto h0
	}
	ki = tw
	goto a1
bG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto h
gK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	C = 0
	goto s
gL:
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yx != 187 {
		ac = ct
		goto P
	}
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if yy != 191 {
		ac = ct
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	C = 3
	goto s
gl:
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yv != 39 {
		ac = ct
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	ns = p + 1
	tr = 1
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = tr + 1
	ft = ns + 1
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+uint32(_consts[83]))))
	if yw&8 != 0 {
		ns = ft
		tr = dK
		goto h1
	}
	if nt == 39 {
		goto h2
	}
h3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	fu = ft
	kd = dK
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	nu = 0
	if base.B2i32(fv == nu)|base.B2i32(fv == 39) == nu {
		goto h5
	}
	tt = kd
	tu = base.I64_extend_i32_u(base.B2i32(fv != 0))
h6:
	C = tu + tt
	goto s
gm:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(yk)+uint32(_consts[82]))))
	if 2 < uint32(yl) {
		ac = ct
		goto P
	}
	fp = p + 2
	to = 1
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = to + 1
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[82]))))
	if uint32(ym) < 3 {
		fp = fp + 1
		to = O
		goto h7
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[83]))))
	if yn&70 != 0 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(O)-1))))
	Fk = int64(*(*uint8)(unsafe.Add(a, uint32(yo)+uint32(_consts[70]))))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Fl = int64(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[70]))))
	Fm = base.I64_rem_s(Fk*3^Fl<<2^O, int64(127))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fm))+uint32(_consts[84]))))
	if no != 0 {
		goto h9
	}
bH:
	C = O
	goto s
gn:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ni == 0 {
		goto ia
	}
	nj = ni
	ab = 1
	aJ = dG
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = nj & 255
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[83]))))
	if yh&70 != 0 {
		goto ic
	}
	if base.B2i32(fn != 40)|base.B2i32(aJ <= 0) == 0 {
		goto id
	}
	if fn != 58 {
		dJ = ab
		kc = aJ
		goto bI
	}
	tl = ab + 1
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(tl)))))
	if yj != 58 {
		dJ = ab
		kc = aJ
		goto bI
	}
	tm = tl
	ka = aJ
ie:
	kb = tm + 1
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(kb)))))
	if nl != 0 {
		nj = nl
		ab = kb
		aJ = ka
		goto ib
	}
	dJ = kb
	kc = ka
bI:
	if kc != 0 {
		aL = dJ
		goto al
	}
	tn = dJ
ig:
	dM = tn
	goto aC
gp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	fm = p + 1
	ti = dG
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tj = ti + 1
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if 246 <= uint32((yg-58)&255) {
		fm = fm + 1
		ti = tj
		goto ih
	}
	aL = tj
	goto al
ii:
	fl = p + 1
	j8 = 1
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if nh == 0 {
		dM = j8
		goto aC
	}
	th = j8 + 1
	if nh != 93 {
		fl = fl + 1
		j8 = th
		goto ij
	}
	ki = th
	goto a1
bx:
	nf = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = nf
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ng != 48 {
		goto a2
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yc|32 != 120 {
		goto a2
	}
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(yd)+uint32(_consts[83]))))
	if ye&8 == 0 {
		goto a2
	}
	fj = p + 3
	j7 = 3
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[83]))))
	if yf&8 == 0 {
		goto il
	}
im:
	fj = fj + 1
	j7 = j7 + 1
	goto ik
gJ:
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 245 < uint32((yb-58)&255) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto h
in:
	nd = m7
	j5 = 1
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nd == bt {
		goto ip
	}
	tg = j5
iq:
	j6 = tg + 1
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(j6)))))
	if ne != 0 {
		nd = ne
		j5 = j6
		goto io
	}
	dM = j6
	goto aC
gI:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto h
gH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto h
gG:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto h
gt:
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x9 != 124 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto y
gy:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x8 != 61 {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto y
gw:
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch x7 - 61 {
	case 0:
		goto it
	case 1:
		goto iu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto h
gv:
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch x6 - 60 {
	case 0:
		goto iv
	case 1:
		goto iw
	case 2:
		goto ix
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto h
gx:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x5 == 61 {
		goto iy
	}
	tf = 1
iz:
	C = tf
	goto s
gF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto h
gz:
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if x3 != 42 {
		goto bG
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if na == 0 {
		goto bG
	}
	cI = p + 3
	nb = na
	dH = 3
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nb == 42 {
		goto iB
	}
iC:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if nc == 0 {
		te = dH
		goto bJ
	}
	cI = cI + 1
	nb = nc
	dH = dH + 1
	goto iA
gE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto h
gD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto h
gC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto h
gB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto h
gA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto h
gu:
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	m9 = x0 - 45
	if m9 != 0 {
		goto iD
	}
	fi = p + 2
	j4 = 2
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	switch x1 {
	case 0, 10:
		goto iF
	default:
	}
	fi = fi + 1
	j4 = j4 + 1
	goto iE
gq:
	fh = p + 1
	tb = dG
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = tb + 1
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	m8 = 1
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(xY)+uint32(_consts[83]))))
	if xZ&m8 != 0 {
		fh = fh + m8
		tb = tc
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	aM = tc
	goto R
gr:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if m7 != 0 {
		goto in
	}
	dM = 1
	goto aC
gs:
	if bt != 93 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	C = 1
	goto s
iH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto h
iI:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if x2 == 62 {
		goto iJ
	}
	td = 2
iK:
	C = td
	goto s
iD:
	if m9 == 17 {
		goto iI
	}
	goto iH
iF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	aM = j4
	goto R
iJ:
	td = 3
	goto iK
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	aM = te
	goto R
iL:
	te = dH + 1
	goto bJ
iB:
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if x4 == 47 {
		goto iL
	}
	goto iC
iy:
	tf = 2
	goto iz
iv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto y
ix:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto y
iw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto y
iu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto y
it:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto y
is:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto h
ir:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto h
iM:
	if bt == 39 {
		goto iN
	}
	ki = dI
	goto a1
ip:
	dI = j5 + 1
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(dI)))))
	if ya != bt {
		goto iM
	}
	tg = dI
	goto iq
iN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	aM = dI
	goto R
il:
	if fk != 95 {
		by = fk
		ad = j7
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto im
ia:
	tn = 1
	goto ig
ic:
	tm = ab
	ka = aJ + 1
	goto ie
id:
	fo = p + base.I32_wrap_i64(ab) + 1
	j9 = ab + 1
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if cJ == 0 {
		goto iP
	}
	tk = j9 + 1
	if cJ != 41 {
		goto iQ
	}
iR:
	if cJ == 41 {
		aL = tk
		goto al
	}
iP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	C = j9
	goto s
iQ:
	nk = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[83]))))
	if yi&nk == 0 {
		fo = fo + nk
		j9 = tk
		goto iO
	}
	goto iR
h8:
	ac = O + 1
	goto P
bK:
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = yu
	goto bH
h9:
	np = no
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = np & 255
	Fn = int64(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[86]))))
	if O != Fn {
		goto aD
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[87]))))
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[88]))))
	if nn&223 != yp {
		goto aD
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[89]))))
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if yq != yr&223 {
		goto aD
	}
	if O < 3 {
		goto bK
	}
	fr = p + 2
	fs = fq + 24995810
	tp = O - 2
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if ys != yt&223 {
		goto aD
	}
	nq = 1
	tq = tp - 1
	if base.B2i32(tq == 0) == 0 {
		fr = fr + nq
		fs = fs + nq
		tp = tq
		goto iT
	}
	goto bK
aD:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[90]))))
	if nr != 0 {
		np = nr
		goto iS
	}
	goto bH
h2:
	ts = 1
	if dK&ts == 0 {
		tt = dK
		tu = ts
		goto h6
	}
	goto h3
h5:
	fu = fu + 1
	kd = kd + 1
	goto h4
bL:
	if bx|32 != 101 {
		by = bx
		ad = aK
		goto an
	}
	nC = p + nA
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC+1))))
	if uint32((nD-58)&255) <= 245 {
		goto iU
	}
iV:
	if nB == 156 {
		goto iW
	}
iX:
	fD = base.I32_wrap_i64(aK) + p + 2
	kh = aK + 2
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if uint32((fE-58)&255) <= 245 {
		goto iZ
	}
i0:
	fD = fD + 1
	kh = kh + 1
	goto iY
bM:
	bw = nx
	fy = bv
	fA = 154
	kf = dL
	fx = bw
	ny = fy
	fz = fA
	ke = kf
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fx == 0 {
		goto i1
	}
	fB = base.I32_wrap_i64(ke)
	tx = ke
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = fB + 1
	kg = tx + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+(p+1)))))
	if 245 < uint32((fC-58)&255) {
		fB = nz
		tx = kg
		goto i2
	}
	if fC != 95 {
		nA = nz
		bx = fC
		nB = ny
		aK = kg
		goto bL
	}
	bw = 0
	fA = 183
	kf = kg
	fx = bw
	fz = fA
	ke = kf
	goto bN
i3:
	nx = 1
	goto bM
hY:
	if bu == 95 {
		nv = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = nv
		nw = nv
		goto hZ
	}
	if bu != 46 {
		nA = cL
		bx = bu
		nB = bv
		aK = dL
		goto bL
	}
	if bv != 156 {
		goto i3
	}
	nx = 0
	goto bM
i1:
	*(*int32)(unsafe.Add(a, uint32(d))) = fz
	bw = 1
	fy = fz
	fx = bw
	ny = fy
	goto bN
iU:
	switch nD - 43 {
	case 0, 2:
	default:
		by = bx
		ad = aK
		goto an
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(nC+2))))
	if uint32((yC-58)&255) < 246 {
		by = bx
		ad = aK
		goto an
	}
	goto iV
iW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto iX
iZ:
	if fE == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto i0
	}
	by = fE
	ad = kh
	goto an
aY:
	if 0 < cN {
		cH = cN
		fg = fG
		goto gk
	}
	goto hV
gN:
	nE = 22
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = nE
	fH = nE
	cN = cH - 1
	goto aY
gM:
	fH = 22
	cN = cH + 1
	goto aY
z:
	D = 2
	goto l
S:
	D = aQ
	goto l
a3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	aQ = kx
	goto S
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	aQ = dT
	goto S
ao:
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[83]))))
	if zn&70 == 0 {
		aP = ag
		goto ae
	}
	f9 = base.I32_wrap_i64(ag) + q + 1
	tX = ag
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	tY = tX + 1
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(zo)+uint32(_consts[83]))))
	if zp&70 != 0 {
		f9 = f9 + 1
		tX = tY
		goto i4
	}
	aP = tY
	goto ae
a4:
	cS = 0
	bB = nQ
	bC = nP
	dS = dN
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bB-58)&255) <= 245 {
		goto i6
	}
	n6 = bC
i7:
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(cS+(q+1)))))
	cS = cS + 1
	bB = zl
	bC = n6
	dS = dS + 1
	goto i5
I:
	f0 = q + base.I32_wrap_i64(af)
	tU = af - 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tV = tU + 1
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(zj)+uint32(_consts[83]))))
	if zk&70 != 0 {
		f0 = f0 + 1
		tU = tV
		goto i8
	}
	kx = tV
	goto a3
bO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto a
dt:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	D = 0
	goto l
du:
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if zh != 187 {
		af = cu
		goto I
	}
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if zi != 191 {
		af = cu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	D = 3
	goto l
c5:
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if zf != 39 {
		af = cu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	n2 = q + 1
	tQ = 1
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = tQ + 1
	fX = n2 + 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(n3)+uint32(_consts[83]))))
	if zg&8 != 0 {
		n2 = fX
		tQ = dR
		goto i9
	}
	if n3 == 39 {
		goto ja
	}
jb:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	fY = fX
	ks = dR
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	n4 = 0
	if base.B2i32(fZ == n4)|base.B2i32(fZ == 39) == n4 {
		goto jd
	}
	tS = ks
	tT = base.I64_extend_i32_u(base.B2i32(fZ != 0))
je:
	D = tT + tS
	goto l
c6:
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(y4)+uint32(_consts[82]))))
	if 2 < uint32(y5) {
		af = cu
		goto I
	}
	fT = q + 2
	tN = 1
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = tN + 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[82]))))
	if uint32(y6) < 3 {
		fT = fT + 1
		tN = P
		goto jf
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[83]))))
	if y7&70 != 0 {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(P)-1))))
	Fo = int64(*(*uint8)(unsafe.Add(a, uint32(y8)+uint32(_consts[70]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Fp = int64(*(*uint8)(unsafe.Add(a, uint32(nX)+uint32(_consts[70]))))
	Fq = base.I64_rem_s(Fo*3^Fp<<2^P, int64(127))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fq))+uint32(_consts[84]))))
	if nY != 0 {
		goto jh
	}
bP:
	D = P
	goto l
c7:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if nS == 0 {
		goto ji
	}
	nT = nS
	ae = 1
	aN = dN
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = nT & 255
	y1 = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[83]))))
	if y1&70 != 0 {
		goto jk
	}
	if base.B2i32(fR != 40)|base.B2i32(aN <= 0) == 0 {
		goto jl
	}
	if fR != 58 {
		dQ = ae
		kr = aN
		goto bQ
	}
	tK = ae + 1
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(tK)))))
	if y3 != 58 {
		dQ = ae
		kr = aN
		goto bQ
	}
	tL = tK
	kp = aN
jm:
	kq = tL + 1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(kq)))))
	if nV != 0 {
		nT = nV
		ae = kq
		aN = kp
		goto jj
	}
	dQ = kq
	kr = kp
bQ:
	if kr != 0 {
		aP = dQ
		goto ae
	}
	tM = dQ
jn:
	dT = tM
	goto aE
c8:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	fQ = q + 1
	tH = dN
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = tH + 1
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if 246 <= uint32((y0-58)&255) {
		fQ = fQ + 1
		tH = tI
		goto jo
	}
	aP = tI
	goto ae
jp:
	fP = q + 1
	kn = 1
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	if nR == 0 {
		dT = kn
		goto aE
	}
	tG = kn + 1
	if nR != 93 {
		fP = fP + 1
		kn = tG
		goto jq
	}
	kx = tG
	goto a3
bn:
	nP = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = nP
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if nQ != 48 {
		goto a4
	}
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yW|32 != 120 {
		goto a4
	}
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(yX)+uint32(_consts[83]))))
	if yY&8 == 0 {
		goto a4
	}
	fN = q + 3
	km = 3
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[83]))))
	if yZ&8 == 0 {
		goto js
	}
jt:
	fN = fN + 1
	km = km + 1
	goto jr
ds:
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if 245 < uint32((yV-58)&255) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto a
ju:
	nN = nH
	kk = 1
jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nN == bA {
		goto jw
	}
	tF = kk
jx:
	kl = tF + 1
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(kl)))))
	if nO != 0 {
		nN = nO
		kk = kl
		goto jv
	}
	dT = kl
	goto aE
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto a
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto a
dc:
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yT != 124 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	goto z
dh:
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yS != 61 {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto z
df:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch yR - 61 {
	case 0:
		goto jA
	case 1:
		goto jB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto a
de:
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	switch yQ - 60 {
	case 0:
		goto jC
	case 1:
		goto jD
	case 2:
		goto jE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto a
dg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yP == 61 {
		goto jF
	}
	tE = 1
jG:
	D = tE
	goto l
do:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto a
di:
	yN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if yN != 42 {
		goto bO
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if nK == 0 {
		goto bO
	}
	cP = q + 3
	nL = nK
	dO = 3
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nL == 42 {
		goto jI
	}
jJ:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if nM == 0 {
		tD = dO
		goto bR
	}
	cP = cP + 1
	nL = nM
	dO = dO + 1
	goto jH
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto a
dm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto a
dl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto a
dk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto a
dj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto a
dd:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	nJ = yK - 45
	if nJ != 0 {
		goto jK
	}
	fM = q + 2
	kj = 2
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	switch yL {
	case 0, 10:
		goto jM
	default:
	}
	fM = fM + 1
	kj = kj + 1
	goto jL
c9:
	fL = q + 1
	tA = dN
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tB = tA + 1
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	nI = 1
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(yI)+uint32(_consts[83]))))
	if yJ&nI != 0 {
		fL = fL + nI
		tA = tB
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	aQ = tB
	goto S
da:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if nH != 0 {
		goto ju
	}
	dT = 1
	goto aE
db:
	if bA != 93 {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	D = 1
	goto l
jO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto a
jP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if yM == 62 {
		goto jQ
	}
	tC = 2
jR:
	D = tC
	goto l
jK:
	if nJ == 17 {
		goto jP
	}
	goto jO
jM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	aQ = kj
	goto S
jQ:
	tC = 3
	goto jR
bR:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	aQ = tD
	goto S
jS:
	tD = dO + 1
	goto bR
jI:
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if yO == 47 {
		goto jS
	}
	goto jJ
jF:
	tE = 2
	goto jG
jC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	goto z
jE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	goto z
jD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	goto z
jB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	goto z
jA:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	goto z
jz:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto a
jy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto a
jT:
	if bA == 39 {
		goto jU
	}
	kx = dP
	goto a3
jw:
	dP = kk + 1
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(dP)))))
	if yU != bA {
		goto jT
	}
	tF = dP
	goto jx
jU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	aQ = dP
	goto S
js:
	if fO != 95 {
		bF = fO
		ag = km
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto jt
ji:
	tM = 1
	goto jn
jk:
	tL = ae
	kp = aN + 1
	goto jm
jl:
	fS = q + base.I32_wrap_i64(ae) + 1
	ko = ae + 1
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if cQ == 0 {
		goto jW
	}
	tJ = ko + 1
	if cQ != 41 {
		goto jX
	}
jY:
	if cQ == 41 {
		aP = tJ
		goto ae
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	D = ko
	goto l
jX:
	nU = 1
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[83]))))
	if y2&nU == 0 {
		fS = fS + nU
		ko = tJ
		goto jV
	}
	goto jY
jg:
	af = P + 1
	goto I
bS:
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = ze
	goto bP
jh:
	nZ = nY
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = nZ & 255
	Fr = int64(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[86]))))
	if P != Fr {
		goto aF
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[87]))))
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[88]))))
	if nX&223 != y9 {
		goto aF
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[89]))))
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if za != zb&223 {
		goto aF
	}
	if P < 3 {
		goto bS
	}
	fV = q + 2
	fW = fU + 24995810
	tO = P - 2
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	if zc != zd&223 {
		goto aF
	}
	n0 = 1
	tP = tO - 1
	if base.B2i32(tP == 0) == 0 {
		fV = fV + n0
		fW = fW + n0
		tO = tP
		goto j0
	}
	goto bS
aF:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[90]))))
	if n1 != 0 {
		nZ = n1
		goto jZ
	}
	goto bP
ja:
	tR = 1
	if dR&tR == 0 {
		tS = dR
		tT = tR
		goto je
	}
	goto jb
jd:
	fY = fY + 1
	ks = ks + 1
	goto jc
bT:
	if bE|32 != 101 {
		bF = bE
		ag = aO
		goto ao
	}
	oc = q + oa
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc+1))))
	if uint32((od-58)&255) <= 245 {
		goto j1
	}
j2:
	if ob == 156 {
		goto j3
	}
j4:
	f7 = base.I32_wrap_i64(aO) + q + 2
	kw = aO + 2
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if uint32((f8-58)&255) <= 245 {
		goto j6
	}
j7:
	f7 = f7 + 1
	kw = kw + 1
	goto j5
bU:
	bD = n7
	f2 = bC
	f4 = 154
	ku = dS
	f1 = bD
	n8 = f2
	f3 = f4
	kt = ku
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f1 == 0 {
		goto j8
	}
	f5 = base.I32_wrap_i64(kt)
	tW = kt
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = f5 + 1
	kv = tW + 1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5+(q+1)))))
	if 245 < uint32((f6-58)&255) {
		f5 = n9
		tW = kv
		goto j9
	}
	if f6 != 95 {
		oa = n9
		bE = f6
		ob = n8
		aO = kv
		goto bT
	}
	bD = 0
	f4 = 183
	ku = kv
	f1 = bD
	f3 = f4
	kt = ku
	goto bV
ka:
	n7 = 1
	goto bU
i6:
	if bB == 95 {
		n5 = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = n5
		n6 = n5
		goto i7
	}
	if bB != 46 {
		oa = cS
		bE = bB
		ob = bC
		aO = dS
		goto bT
	}
	if bC != 156 {
		goto ka
	}
	n7 = 0
	goto bU
j8:
	*(*int32)(unsafe.Add(a, uint32(e))) = f3
	bD = 1
	f2 = f3
	f1 = bD
	n8 = f2
	goto bV
j1:
	switch od - 43 {
	case 0, 2:
	default:
		bF = bE
		ag = aO
		goto ao
	}
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(oc+2))))
	if uint32((zm-58)&255) < 246 {
		bF = bE
		ag = aO
		goto ao
	}
	goto j2
j3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto j4
j6:
	if f8 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto j7
	}
	bF = f8
	ag = kw
	goto ao
kb:
	gD = gC
	goto bo
A:
	E = 2
	goto m
T:
	E = aU
	goto m
a5:
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	aU = kM
	goto T
aG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	aU = d0
	goto T
ap:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[83]))))
	if z6&70 == 0 {
		aT = aj
		goto af
	}
	gB = base.I32_wrap_i64(aj) + r + 1
	um = aj
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	un = um + 1
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(z7)+uint32(_consts[83]))))
	if z8&70 != 0 {
		gB = gB + 1
		um = un
		goto kc
	}
	aT = un
	goto af
a6:
	cX = 0
	bH = oo
	bI = on
	dZ = dU
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bH-58)&255) <= 245 {
		goto ke
	}
	oE = bI
kf:
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+(r+1)))))
	cX = cX + 1
	bH = z4
	bI = oE
	dZ = dZ + 1
	goto kd
J:
	gs = r + base.I32_wrap_i64(ai)
	uj = ai - 1
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = uj + 1
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(z2)+uint32(_consts[83]))))
	if z3&70 != 0 {
		gs = gs + 1
		uj = uk
		goto kg
	}
	kM = uk
	goto a5
bW:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto b
dU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	E = 0
	goto m
dV:
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if z0 != 187 {
		ai = cv
		goto J
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if z1 != 191 {
		ai = cv
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	E = 3
	goto m
dw:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zY != 39 {
		ai = cv
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	oA = r + 1
	uf = 1
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = uf + 1
	gp = oA + 1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(oB)+uint32(_consts[83]))))
	if zZ&8 != 0 {
		oA = gp
		uf = dY
		goto kh
	}
	if oB == 39 {
		goto ki
	}
kj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	gq = gp
	kH = dY
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	oC = 0
	if base.B2i32(gr == oC)|base.B2i32(gr == 39) == oC {
		goto kl
	}
	uh = kH
	ui = base.I64_extend_i32_u(base.B2i32(gr != 0))
km:
	E = ui + uh
	goto m
dx:
	zN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(zN)+uint32(_consts[82]))))
	if 2 < uint32(zO) {
		ai = cv
		goto J
	}
	gk = r + 2
	uc = 1
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = uc + 1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+uint32(_consts[82]))))
	if uint32(zP) < 3 {
		gk = gk + 1
		uc = Q
		goto kn
	}
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+uint32(_consts[83]))))
	if zQ&70 != 0 {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(Q)-1))))
	Fs = int64(*(*uint8)(unsafe.Add(a, uint32(zR)+uint32(_consts[70]))))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Ft = int64(*(*uint8)(unsafe.Add(a, uint32(ov)+uint32(_consts[70]))))
	Fu = base.I64_rem_s(Fs*3^Ft<<2^Q, int64(127))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fu))+uint32(_consts[84]))))
	if ow != 0 {
		goto kp
	}
bX:
	E = Q
	goto m
dy:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if oq == 0 {
		goto kq
	}
	or = oq
	ah = 1
	aR = dU
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = or & 255
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+uint32(_consts[83]))))
	if zK&70 != 0 {
		goto ks
	}
	if base.B2i32(gi != 40)|base.B2i32(aR <= 0) == 0 {
		goto kt
	}
	if gi != 58 {
		dX = ah
		kG = aR
		goto bY
	}
	t9 = ah + 1
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(t9)))))
	if zM != 58 {
		dX = ah
		kG = aR
		goto bY
	}
	ua = t9
	kE = aR
ku:
	kF = ua + 1
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(kF)))))
	if ot != 0 {
		or = ot
		ah = kF
		aR = kE
		goto kr
	}
	dX = kF
	kG = kE
bY:
	if kG != 0 {
		aT = dX
		goto af
	}
	ub = dX
kv:
	d0 = ub
	goto aG
dz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	gh = r + 1
	t6 = dU
kw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = t6 + 1
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if 246 <= uint32((zJ-58)&255) {
		gh = gh + 1
		t6 = t7
		goto kw
	}
	aT = t7
	goto af
kx:
	gg = r + 1
	kC = 1
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if op == 0 {
		d0 = kC
		goto aG
	}
	t5 = kC + 1
	if op != 93 {
		gg = gg + 1
		kC = t5
		goto ky
	}
	kM = t5
	goto a5
bp:
	on = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = on
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if oo != 48 {
		goto a6
	}
	zF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zF|32 != 120 {
		goto a6
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	zH = int32(*(*uint8)(unsafe.Add(a, uint32(zG)+uint32(_consts[83]))))
	if zH&8 == 0 {
		goto a6
	}
	ge = r + 3
	kB = 3
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[83]))))
	if zI&8 == 0 {
		goto kA
	}
kB:
	ge = ge + 1
	kB = kB + 1
	goto kz
dT:
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if 245 < uint32((zE-58)&255) {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto b
kC:
	ol = of
	kz = 1
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ol == bG {
		goto kE
	}
	t4 = kz
kF:
	kA = t4 + 1
	om = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(kA)))))
	if om != 0 {
		ol = om
		kz = kA
		goto kD
	}
	d0 = kA
	goto aG
dS:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto b
dR:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto b
dQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto b
dD:
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zC != 124 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	goto A
dI:
	zB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zB != 61 {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto A
dG:
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch zA - 61 {
	case 0:
		goto kI
	case 1:
		goto kJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto b
dF:
	zz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	switch zz - 60 {
	case 0:
		goto kK
	case 1:
		goto kL
	case 2:
		goto kM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto b
dH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zy == 61 {
		goto kN
	}
	t3 = 1
kO:
	E = t3
	goto m
dP:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto b
dJ:
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zw != 42 {
		goto bW
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if oi == 0 {
		goto bW
	}
	cU = r + 3
	oj = oi
	dV = 3
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oj == 42 {
		goto kQ
	}
kR:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if ok == 0 {
		t2 = dV
		goto bZ
	}
	cU = cU + 1
	oj = ok
	dV = dV + 1
	goto kP
dO:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto b
dM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto b
dK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto b
dE:
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	oh = zt - 45
	if oh != 0 {
		goto kS
	}
	gd = r + 2
	ky = 2
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	switch zu {
	case 0, 10:
		goto kU
	default:
	}
	gd = gd + 1
	ky = ky + 1
	goto kT
dA:
	gc = r + 1
	tZ = dU
kV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = tZ + 1
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	og = 1
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(zr)+uint32(_consts[83]))))
	if zs&og != 0 {
		gc = gc + og
		tZ = t0
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	aU = t0
	goto T
dB:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if of != 0 {
		goto kC
	}
	d0 = 1
	goto aG
dC:
	if bG != 93 {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	E = 1
	goto m
kW:
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto b
kX:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if zv == 62 {
		goto kY
	}
	t1 = 2
kZ:
	E = t1
	goto m
kS:
	if oh == 17 {
		goto kX
	}
	goto kW
kU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	aU = ky
	goto T
kY:
	t1 = 3
	goto kZ
bZ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	aU = t2
	goto T
k0:
	t2 = dV + 1
	goto bZ
kQ:
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if zx == 47 {
		goto k0
	}
	goto kR
kN:
	t3 = 2
	goto kO
kK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	goto A
kM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	goto A
kL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	goto A
kJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	goto A
kI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	goto A
kH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto b
kG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto b
k1:
	if bG == 39 {
		goto k2
	}
	kM = dW
	goto a5
kE:
	dW = kz + 1
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(dW)))))
	if zD != bG {
		goto k1
	}
	t4 = dW
	goto kF
k2:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	aU = dW
	goto T
kA:
	if gf != 95 {
		bL = gf
		aj = kB
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto kB
kq:
	ub = 1
	goto kv
ks:
	ua = ah
	kE = aR + 1
	goto ku
kt:
	gj = r + base.I32_wrap_i64(ah) + 1
	kD = ah + 1
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if cV == 0 {
		goto k4
	}
	t8 = kD + 1
	if cV != 41 {
		goto k5
	}
k6:
	if cV == 41 {
		aT = t8
		goto af
	}
k4:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	E = kD
	goto m
k5:
	os = 1
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[83]))))
	if zL&os == 0 {
		gj = gj + os
		kD = t8
		goto k3
	}
	goto k6
ko:
	ai = Q + 1
	goto J
b0:
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = zX
	goto bX
kp:
	ox = ow
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = ox & 255
	Fv = int64(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[86]))))
	if Q != Fv {
		goto aH
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[87]))))
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[88]))))
	if ov&223 != zS {
		goto aH
	}
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[89]))))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if zT != zU&223 {
		goto aH
	}
	if Q < 3 {
		goto b0
	}
	gm = r + 2
	gn = gl + 24995810
	ud = Q - 2
k8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if zV != zW&223 {
		goto aH
	}
	oy = 1
	ue = ud - 1
	if base.B2i32(ue == 0) == 0 {
		gm = gm + oy
		gn = gn + oy
		ud = ue
		goto k8
	}
	goto b0
aH:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[90]))))
	if oz != 0 {
		ox = oz
		goto k7
	}
	goto bX
ki:
	ug = 1
	if dY&ug == 0 {
		uh = dY
		ui = ug
		goto km
	}
	goto kj
kl:
	gq = gq + 1
	kH = kH + 1
	goto kk
b1:
	if bK|32 != 101 {
		bL = bK
		aj = aS
		goto ap
	}
	oK = r + oI
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(oK+1))))
	if uint32((oL-58)&255) <= 245 {
		goto k9
	}
la:
	if oJ == 156 {
		goto lb
	}
lc:
	gz = base.I32_wrap_i64(aS) + r + 2
	kL = aS + 2
ld:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if uint32((gA-58)&255) <= 245 {
		goto le
	}
lf:
	gz = gz + 1
	kL = kL + 1
	goto ld
b2:
	bJ = oF
	gu = bI
	gw = 154
	kJ = dZ
	gt = bJ
	oG = gu
	gv = gw
	kI = kJ
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gt == 0 {
		goto lg
	}
	gx = base.I32_wrap_i64(kI)
	ul = kI
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = gx + 1
	kK = ul + 1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(gx+(r+1)))))
	if 245 < uint32((gy-58)&255) {
		gx = oH
		ul = kK
		goto lh
	}
	if gy != 95 {
		oI = oH
		bK = gy
		oJ = oG
		aS = kK
		goto b1
	}
	bJ = 0
	gw = 183
	kJ = kK
	gt = bJ
	gv = gw
	kI = kJ
	goto b3
li:
	oF = 1
	goto b2
ke:
	if bH == 95 {
		oD = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = oD
		oE = oD
		goto kf
	}
	if bH != 46 {
		oI = cX
		bK = bH
		oJ = bI
		aS = dZ
		goto b1
	}
	if bI != 156 {
		goto li
	}
	oF = 0
	goto b2
lg:
	*(*int32)(unsafe.Add(a, uint32(f))) = gv
	bJ = 1
	gu = gv
	gt = bJ
	oG = gu
	goto b3
k9:
	switch oL - 43 {
	case 0, 2:
	default:
		bL = bK
		aj = aS
		goto ap
	}
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(oK+2))))
	if uint32((z5-58)&255) < 246 {
		bL = bK
		aj = aS
		goto ap
	}
	goto la
lb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto lc
le:
	if gA == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto lf
	}
	bL = gA
	aj = kL
	goto ap
aW:
	if 0 < cY {
		cT = cY
		gb = gC
		goto dv
	}
	goto kb
dX:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 22
	cY = cT - 1
	goto aW
dW:
	cY = cT + 1
	goto aW
B:
	F = 2
	goto n
U:
	F = aY
	goto n
a7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	aY = k1
	goto U
aI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	aY = d7
	goto U
aq:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[83]))))
	if AP&70 == 0 {
		aX = am
		goto ag
	}
	g2 = base.I32_wrap_i64(am) + s + 1
	uL = am
lj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	uM = uL + 1
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(AQ)+uint32(_consts[83]))))
	if AR&70 != 0 {
		g2 = g2 + 1
		uL = uM
		goto lj
	}
	aX = uM
	goto ag
a8:
	c3 = oO
	bN = oY
	bO = oX
	d6 = d1
lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bN-58)&255) <= 245 {
		goto ll
	}
	pe = bO
lm:
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(c3+(s+1)))))
	c3 = c3 + 1
	bN = AN
	bO = pe
	d6 = d6 + 1
	goto lk
K:
	gT = s + base.I32_wrap_i64(al)
	uI = al - 1
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = uI + 1
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(AL)+uint32(_consts[83]))))
	if AM&70 != 0 {
		gT = gT + 1
		uI = uJ
		goto ln
	}
	k1 = uJ
	goto a7
b4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto c
en:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	F = 0
	goto n
eo:
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if AJ != 187 {
		al = cw
		goto K
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if AK != 191 {
		al = cw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	F = 3
	goto n
dZ:
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if AH != 39 {
		al = cw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	pa = s + 1
	uE = 1
lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = uE + 1
	gQ = pa + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[83]))))
	if AI&8 != 0 {
		pa = gQ
		uE = d5
		goto lo
	}
	if pb == 39 {
		goto lp
	}
lq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	gR = gQ
	kW = d5
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	pc = 0
	if base.B2i32(gS == pc)|base.B2i32(gS == 39) == pc {
		goto ls
	}
	uG = kW
	uH = base.I64_extend_i32_u(base.B2i32(gS != 0))
lt:
	F = uH + uG
	goto n
d0:
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(Aw)+uint32(_consts[82]))))
	if 2 < uint32(Ax) {
		al = cw
		goto K
	}
	gM = s + 2
	uB = 1
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = uB + 1
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[82]))))
	if uint32(Ay) < 3 {
		gM = gM + 1
		uB = R
		goto lu
	}
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[83]))))
	if Az&70 != 0 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(R)-1))))
	Fw = int64(*(*uint8)(unsafe.Add(a, uint32(AA)+uint32(_consts[70]))))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Fx = int64(*(*uint8)(unsafe.Add(a, uint32(o5)+uint32(_consts[70]))))
	Fy = base.I64_rem_s(Fw*3^Fx<<2^R, int64(127))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Fy))+uint32(_consts[84]))))
	if o6 != 0 {
		goto lw
	}
b5:
	F = R
	goto n
d1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if o0 == 0 {
		goto lx
	}
	o1 = o0
	ak = 1
	aV = d1
ly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = o1 & 255
	At = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[83]))))
	if At&70 != 0 {
		goto lz
	}
	if base.B2i32(gK != 40)|base.B2i32(aV <= 0) == 0 {
		goto lA
	}
	if gK != 58 {
		d4 = ak
		kV = aV
		goto b6
	}
	uy = ak + 1
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(uy)))))
	if Av != 58 {
		d4 = ak
		kV = aV
		goto b6
	}
	uz = uy
	kT = aV
lB:
	kU = uz + 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(kU)))))
	if o3 != 0 {
		o1 = o3
		ak = kU
		aV = kT
		goto ly
	}
	d4 = kU
	kV = kT
b6:
	if kV != 0 {
		aX = d4
		goto ag
	}
	uA = d4
lC:
	d7 = uA
	goto aI
d2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	gJ = s + 1
	uv = d1
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uw = uv + 1
	As = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if 246 <= uint32((As-58)&255) {
		gJ = gJ + 1
		uv = uw
		goto lD
	}
	aX = uw
	goto ag
lE:
	gI = s + 1
	kR = 1
lF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if oZ == 0 {
		d7 = kR
		goto aI
	}
	uu = kR + 1
	if oZ != 93 {
		gI = gI + 1
		kR = uu
		goto lF
	}
	k1 = uu
	goto a7
bq:
	oX = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = oX
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if oY != 48 {
		goto a8
	}
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Ao|32 != 120 {
		goto a8
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(Ap)+uint32(_consts[83]))))
	if Aq&8 == 0 {
		goto a8
	}
	gG = s + 3
	kQ = 3
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[83]))))
	if Ar&8 == 0 {
		goto lH
	}
lI:
	gG = gG + 1
	kQ = kQ + 1
	goto lG
em:
	An = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if 245 < uint32((An-58)&255) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto c
lJ:
	oV = oP
	kO = 1
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oV == bM {
		goto lL
	}
	ut = kO
lM:
	kP = ut + 1
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(kP)))))
	if oW != 0 {
		oV = oW
		kO = kP
		goto lK
	}
	d7 = kP
	goto aI
el:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto c
ek:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto c
ej:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto c
d6:
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Al != 124 {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	goto B
eb:
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Ak != 61 {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto B
d9:
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch Aj - 61 {
	case 0:
		goto lP
	case 1:
		goto lQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto c
d8:
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch Ai - 60 {
	case 0:
		goto lR
	case 1:
		goto lS
	case 2:
		goto lT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto c
ea:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Ah == 61 {
		goto lU
	}
	us = 1
lV:
	F = us
	goto n
ei:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto c
ec:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if Af != 42 {
		goto b4
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if oS == 0 {
		goto b4
	}
	c0 = s + 3
	oT = oS
	d2 = 3
lW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oT == 42 {
		goto lX
	}
lY:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if oU == 0 {
		ur = d2
		goto b7
	}
	c0 = c0 + 1
	oT = oU
	d2 = d2 + 1
	goto lW
eh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto c
eg:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto c
ef:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto c
ee:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto c
ed:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto c
d7:
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	oR = Ac - 45
	if oR != 0 {
		goto lZ
	}
	gF = s + 2
	kN = 2
l0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	switch Ad {
	case 0, 10:
		goto l1
	default:
	}
	gF = gF + 1
	kN = kN + 1
	goto l0
d3:
	gE = s + 1
	uo = d1
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	up = uo + 1
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	oQ = 1
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(Aa)+uint32(_consts[83]))))
	if Ab&oQ != 0 {
		gE = gE + oQ
		uo = up
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	aY = up
	goto U
d4:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if oP != 0 {
		goto lJ
	}
	d7 = 1
	goto aI
d5:
	if bM != 93 {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	F = 1
	goto n
l3:
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto c
l4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if Ae == 62 {
		goto l5
	}
	uq = 2
l6:
	F = uq
	goto n
lZ:
	if oR == 17 {
		goto l4
	}
	goto l3
l1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	aY = kN
	goto U
l5:
	uq = 3
	goto l6
b7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	aY = ur
	goto U
l7:
	ur = d2 + 1
	goto b7
lX:
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if Ag == 47 {
		goto l7
	}
	goto lY
lU:
	us = 2
	goto lV
lR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	goto B
lT:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	goto B
lS:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	goto B
lQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	goto B
lP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	goto B
lO:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto c
lN:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto c
l8:
	if bM == 39 {
		goto l9
	}
	k1 = d3
	goto a7
lL:
	d3 = kO + 1
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(d3)))))
	if Am != bM {
		goto l8
	}
	ut = d3
	goto lM
l9:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	aY = d3
	goto U
lH:
	if gH != 95 {
		bR = gH
		am = kQ
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto lI
lx:
	uA = 1
	goto lC
lz:
	uz = ak
	kT = aV + 1
	goto lB
lA:
	gL = s + base.I32_wrap_i64(ak) + 1
	kS = ak + 1
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if c1 == 0 {
		goto mb
	}
	ux = kS + 1
	if c1 != 41 {
		goto mc
	}
md:
	if c1 == 41 {
		aX = ux
		goto ag
	}
mb:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	F = kS
	goto n
mc:
	o2 = 1
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[83]))))
	if Au&o2 == 0 {
		gL = gL + o2
		kS = ux
		goto ma
	}
	goto md
lv:
	al = R + 1
	goto K
b8:
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = AG
	goto b5
lw:
	o7 = o6
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = o7 & 255
	Fz = int64(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[86]))))
	if R != Fz {
		goto aJ
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[87]))))
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+uint32(_consts[88]))))
	if o5&223 != AB {
		goto aJ
	}
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+uint32(_consts[89]))))
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if AC != AD&223 {
		goto aJ
	}
	if R < 3 {
		goto b8
	}
	gO = s + 2
	gP = gN + 24995810
	uC = R - 2
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if AE != AF&223 {
		goto aJ
	}
	o8 = 1
	uD = uC - 1
	if base.B2i32(uD == 0) == 0 {
		gO = gO + o8
		gP = gP + o8
		uC = uD
		goto mf
	}
	goto b8
aJ:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[90]))))
	if o9 != 0 {
		o7 = o9
		goto me
	}
	goto b5
lp:
	uF = 1
	if d5&uF == 0 {
		uG = d5
		uH = uF
		goto lt
	}
	goto lq
ls:
	gR = gR + 1
	kW = kW + 1
	goto lr
b9:
	if bQ|32 != 101 {
		bR = bQ
		am = aW
		goto aq
	}
	pk = s + pi
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+1))))
	if uint32((pl-58)&255) <= 245 {
		goto mg
	}
mh:
	if pj == 156 {
		goto mi
	}
mj:
	g0 = base.I32_wrap_i64(aW) + s + 2
	k0 = aW + 2
mk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0))))
	if uint32((g1-58)&255) <= 245 {
		goto ml
	}
mm:
	g0 = g0 + 1
	k0 = k0 + 1
	goto mk
ca:
	bP = pf
	gV = bO
	gX = 154
	kY = d6
	gU = bP
	pg = gV
	gW = gX
	kX = kY
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gU == 0 {
		goto mn
	}
	gY = base.I32_wrap_i64(kX)
	uK = kX
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = gY + 1
	kZ = uK + 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+(s+1)))))
	if 245 < uint32((gZ-58)&255) {
		gY = ph
		uK = kZ
		goto mo
	}
	if gZ != 95 {
		pi = ph
		bQ = gZ
		pj = pg
		aW = kZ
		goto b9
	}
	bP = 0
	gX = 183
	kY = kZ
	gU = bP
	gW = gX
	kX = kY
	goto cb
mp:
	pf = 1
	goto ca
ll:
	if bN == 95 {
		pd = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = pd
		pe = pd
		goto lm
	}
	if bN != 46 {
		pi = c3
		bQ = bN
		pj = bO
		aW = d6
		goto b9
	}
	if bO != 156 {
		goto mp
	}
	pf = 0
	goto ca
mn:
	*(*int32)(unsafe.Add(a, uint32(g))) = gW
	bP = 1
	gV = gW
	gU = bP
	pg = gV
	goto cb
mg:
	switch pl - 43 {
	case 0, 2:
	default:
		bR = bQ
		am = aW
		goto aq
	}
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(pk+2))))
	if uint32((AO-58)&255) < 246 {
		bR = bQ
		am = aW
		goto aq
	}
	goto mh
mi:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto mj
ml:
	if g1 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto mm
	}
	bR = g1
	am = k0
	goto aq
C:
	G = 2
	goto o
V:
	G = a2
	goto o
a9:
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	a2 = lg
	goto V
aK:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	a2 = ee
	goto V
ar:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[83]))))
	if BA&70 == 0 {
		a1 = ap
		goto ah
	}
	hu = base.I32_wrap_i64(ap) + t + 1
	va = ap
mq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	vb = va + 1
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(BB)+uint32(_consts[83]))))
	if BC&70 != 0 {
		hu = hu + 1
		va = vb
		goto mq
	}
	a1 = vb
	goto ah
ba:
	c7 = 0
	bT = pw
	bU = pv
	ed = d8
mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bT-58)&255) <= 245 {
		goto ms
	}
	pM = bU
mt:
	By = int32(*(*uint8)(unsafe.Add(a, uint32(c7+(t+1)))))
	c7 = c7 + 1
	bT = By
	bU = pM
	ed = ed + 1
	goto mr
L:
	hl = t + base.I32_wrap_i64(ao)
	u7 = ao - 1
mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u8 = u7 + 1
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(Bw)+uint32(_consts[83]))))
	if Bx&70 != 0 {
		hl = hl + 1
		u7 = u8
		goto mu
	}
	lg = u8
	goto a9
cc:
	*(*int32)(unsafe.Add(a, uint32(h))) = 110
	goto d
eO:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	G = 0
	goto o
eP:
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Bu != 187 {
		ao = cx
		goto L
	}
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if Bv != 191 {
		ao = cx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	G = 3
	goto o
eq:
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Bs != 39 {
		ao = cx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 155
	pI = t + 1
	u3 = 1
mv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = u3 + 1
	hi = pI + 1
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(pJ)+uint32(_consts[83]))))
	if Bt&8 != 0 {
		pI = hi
		u3 = ec
		goto mv
	}
	if pJ == 39 {
		goto mw
	}
mx:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	hj = hi
	lb = ec
my:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	pK = 0
	if base.B2i32(hk == pK)|base.B2i32(hk == 39) == pK {
		goto mz
	}
	u5 = lb
	u6 = base.I64_extend_i32_u(base.B2i32(hk != 0))
mA:
	G = u6 + u5
	goto o
er:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(Bh)+uint32(_consts[82]))))
	if 2 < uint32(Bi) {
		ao = cx
		goto L
	}
	he = t + 2
	u0 = 1
mB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = u0 + 1
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(pC)+uint32(_consts[82]))))
	if uint32(Bj) < 3 {
		he = he + 1
		u0 = S
		goto mB
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(pC)+uint32(_consts[83]))))
	if Bk&70 != 0 {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(S)-1))))
	FA = int64(*(*uint8)(unsafe.Add(a, uint32(Bl)+uint32(_consts[70]))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	FB = int64(*(*uint8)(unsafe.Add(a, uint32(pD)+uint32(_consts[70]))))
	FC = base.I64_rem_s(FA*3^FB<<2^S, int64(127))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FC))+uint32(_consts[84]))))
	if pE != 0 {
		goto mD
	}
cd:
	G = S
	goto o
es:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	py = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if py == 0 {
		goto mE
	}
	pz = py
	an = 1
	aZ = d8
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = pz & 255
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+uint32(_consts[83]))))
	if Be&70 != 0 {
		goto mG
	}
	if base.B2i32(hc != 40)|base.B2i32(aZ <= 0) == 0 {
		goto mH
	}
	if hc != 58 {
		eb = an
		la = aZ
		goto ce
	}
	uX = an + 1
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(uX)))))
	if Bg != 58 {
		eb = an
		la = aZ
		goto ce
	}
	uY = uX
	k8 = aZ
mI:
	k9 = uY + 1
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(k9)))))
	if pB != 0 {
		pz = pB
		an = k9
		aZ = k8
		goto mF
	}
	eb = k9
	la = k8
ce:
	if la != 0 {
		a1 = eb
		goto ah
	}
	uZ = eb
mJ:
	ee = uZ
	goto aK
et:
	*(*int32)(unsafe.Add(a, uint32(h))) = 157
	hb = t + 1
	uU = d8
mK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uV = uU + 1
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if 246 <= uint32((Bd-58)&255) {
		hb = hb + 1
		uU = uV
		goto mK
	}
	a1 = uV
	goto ah
mL:
	ha = t + 1
	k6 = 1
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if px == 0 {
		ee = k6
		goto aK
	}
	uT = k6 + 1
	if px != 93 {
		ha = ha + 1
		k6 = uT
		goto mM
	}
	lg = uT
	goto a9
br:
	pv = 156
	*(*int32)(unsafe.Add(a, uint32(h))) = pv
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if pw != 48 {
		goto ba
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A9|32 != 120 {
		goto ba
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(Ba)+uint32(_consts[83]))))
	if Bb&8 == 0 {
		goto ba
	}
	g8 = t + 3
	k5 = 3
mN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[83]))))
	if Bc&8 == 0 {
		goto mO
	}
mP:
	g8 = g8 + 1
	k5 = k5 + 1
	goto mN
eN:
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if 245 < uint32((A8-58)&255) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 142
	goto d
mQ:
	pt = pn
	k3 = 1
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pt == bS {
		goto mS
	}
	uS = k3
mT:
	k4 = uS + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(k4)))))
	if pu != 0 {
		pt = pu
		k3 = k4
		goto mR
	}
	ee = k4
	goto aK
eM:
	*(*int32)(unsafe.Add(a, uint32(h))) = 115
	goto d
eL:
	*(*int32)(unsafe.Add(a, uint32(h))) = 103
	goto d
eK:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25
	goto d
ex:
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A6 != 124 {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 112
	goto C
eC:
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A5 != 61 {
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto C
eA:
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch A4 - 61 {
	case 0:
		goto mW
	case 1:
		goto mX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 55
	goto d
ez:
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch A3 - 60 {
	case 0:
		goto mY
	case 1:
		goto mZ
	case 2:
		goto m0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 57
	goto d
eB:
	*(*int32)(unsafe.Add(a, uint32(h))) = 54
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A2 == 61 {
		goto m1
	}
	uR = 1
m2:
	G = uR
	goto o
eJ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 111
	goto d
eD:
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if A0 != 42 {
		goto cc
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if pq == 0 {
		goto cc
	}
	c4 = t + 3
	pr = pq
	d9 = 3
m3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pr == 42 {
		goto m4
	}
m5:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if ps == 0 {
		uQ = d9
		goto cf
	}
	c4 = c4 + 1
	pr = ps
	d9 = d9 + 1
	goto m3
eI:
	*(*int32)(unsafe.Add(a, uint32(h))) = 109
	goto d
eH:
	*(*int32)(unsafe.Add(a, uint32(h))) = 107
	goto d
eG:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto d
eF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 23
	goto d
eE:
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	goto d
ey:
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	pp = AX - 45
	if pp != 0 {
		goto m6
	}
	g7 = t + 2
	k2 = 2
m7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	switch AY {
	case 0, 10:
		goto m8
	default:
	}
	g7 = g7 + 1
	k2 = k2 + 1
	goto m7
eu:
	g6 = t + 1
	uN = d8
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uO = uN + 1
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	po = 1
	AW = int32(*(*uint8)(unsafe.Add(a, uint32(AV)+uint32(_consts[83]))))
	if AW&po != 0 {
		g6 = g6 + po
		uN = uO
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 184
	a2 = uO
	goto V
ev:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if pn != 0 {
		goto mQ
	}
	ee = 1
	goto aK
ew:
	if bS != 93 {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 60
	G = 1
	goto o
na:
	*(*int32)(unsafe.Add(a, uint32(h))) = 108
	goto d
nb:
	*(*int32)(unsafe.Add(a, uint32(h))) = 113
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if AZ == 62 {
		goto nc
	}
	uP = 2
nd:
	G = uP
	goto o
m6:
	if pp == 17 {
		goto nb
	}
	goto na
m8:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	a2 = k2
	goto V
nc:
	uP = 3
	goto nd
cf:
	*(*int32)(unsafe.Add(a, uint32(h))) = 185
	a2 = uQ
	goto V
ne:
	uQ = d9 + 1
	goto cf
m4:
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if A1 == 47 {
		goto ne
	}
	goto m5
m1:
	uR = 2
	goto m2
mY:
	*(*int32)(unsafe.Add(a, uint32(h))) = 105
	goto C
m0:
	*(*int32)(unsafe.Add(a, uint32(h))) = 53
	goto C
mZ:
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
	goto C
mX:
	*(*int32)(unsafe.Add(a, uint32(h))) = 106
	goto C
mW:
	*(*int32)(unsafe.Add(a, uint32(h))) = 58
	goto C
mV:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	goto d
mU:
	*(*int32)(unsafe.Add(a, uint32(h))) = 104
	goto d
nf:
	if bS == 39 {
		goto ng
	}
	lg = ea
	goto a9
mS:
	ea = k3 + 1
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(ea)))))
	if A7 != bS {
		goto nf
	}
	uS = ea
	goto mT
ng:
	*(*int32)(unsafe.Add(a, uint32(h))) = 118
	a2 = ea
	goto V
mO:
	if g9 != 95 {
		bX = g9
		ap = k5
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 183
	goto mP
mE:
	uZ = 1
	goto mJ
mG:
	uY = an
	k8 = aZ + 1
	goto mI
mH:
	hd = t + base.I32_wrap_i64(an) + 1
	k7 = an + 1
nh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	if c5 == 0 {
		goto ni
	}
	uW = k7 + 1
	if c5 != 41 {
		goto nj
	}
nk:
	if c5 == 41 {
		a1 = uW
		goto ah
	}
ni:
	*(*int32)(unsafe.Add(a, uint32(h))) = 186
	G = k7
	goto o
nj:
	pA = 1
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[83]))))
	if Bf&pA == 0 {
		hd = hd + pA
		k7 = uW
		goto nh
	}
	goto nk
mC:
	ao = S + 1
	goto L
cg:
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = Br
	goto cd
mD:
	pF = pE
nl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = pF & 255
	FD = int64(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[86]))))
	if S != FD {
		goto aL
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[87]))))
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[88]))))
	if pD&223 != Bm {
		goto aL
	}
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[89]))))
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if Bn != Bo&223 {
		goto aL
	}
	if S < 3 {
		goto cg
	}
	hg = t + 2
	hh = hf + 24995810
	u1 = S - 2
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	if Bp != Bq&223 {
		goto aL
	}
	pG = 1
	u2 = u1 - 1
	if base.B2i32(u2 == 0) == 0 {
		hg = hg + pG
		hh = hh + pG
		u1 = u2
		goto nm
	}
	goto cg
aL:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[90]))))
	if pH != 0 {
		pF = pH
		goto nl
	}
	goto cd
mw:
	u4 = 1
	if ec&u4 == 0 {
		u5 = ec
		u6 = u4
		goto mA
	}
	goto mx
mz:
	hj = hj + 1
	lb = lb + 1
	goto my
ch:
	if bW|32 != 101 {
		bX = bW
		ap = a0
		goto ar
	}
	pS = t + pQ
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS+1))))
	if uint32((pT-58)&255) <= 245 {
		goto nn
	}
no:
	if pR == 156 {
		goto np
	}
nq:
	hs = base.I32_wrap_i64(a0) + t + 2
	lf = a0 + 2
nr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if uint32((ht-58)&255) <= 245 {
		goto ns
	}
nt:
	hs = hs + 1
	lf = lf + 1
	goto nr
ci:
	bV = pN
	hn = bU
	hp = 154
	ld = ed
	hm = bV
	pO = hn
	ho = hp
	lc = ld
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hm == 0 {
		goto nu
	}
	hq = base.I32_wrap_i64(lc)
	u9 = lc
nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pP = hq + 1
	le = u9 + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq+(t+1)))))
	if 245 < uint32((hr-58)&255) {
		hq = pP
		u9 = le
		goto nv
	}
	if hr != 95 {
		pQ = pP
		bW = hr
		pR = pO
		a0 = le
		goto ch
	}
	bV = 0
	hp = 183
	ld = le
	hm = bV
	ho = hp
	lc = ld
	goto cj
nw:
	pN = 1
	goto ci
ms:
	if bT == 95 {
		pL = 183
		*(*int32)(unsafe.Add(a, uint32(h))) = pL
		pM = pL
		goto mt
	}
	if bT != 46 {
		pQ = c7
		bW = bT
		pR = bU
		a0 = ed
		goto ch
	}
	if bU != 156 {
		goto nw
	}
	pN = 0
	goto ci
nu:
	*(*int32)(unsafe.Add(a, uint32(h))) = ho
	bV = 1
	hn = ho
	hm = bV
	pO = hn
	goto cj
nn:
	switch pT - 43 {
	case 0, 2:
	default:
		bX = bW
		ap = a0
		goto ar
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(pS+2))))
	if uint32((Bz-58)&255) < 246 {
		bX = bW
		ap = a0
		goto ar
	}
	goto no
np:
	*(*int32)(unsafe.Add(a, uint32(h))) = 154
	goto nq
ns:
	if ht == 95 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 183
		goto nt
	}
	bX = ht
	ap = lf
	goto ar
nx:
	hX = hW
	goto bs
D:
	H = 2
	goto p
W:
	H = a6
	goto p
bb:
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	a6 = lv
	goto W
aM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	a6 = el
	goto W
as:
	Cj = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[83]))))
	if Cj&70 == 0 {
		a5 = as
		goto ai
	}
	hV = base.I32_wrap_i64(as) + u + 1
	vz = as
ny:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	vA = vz + 1
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(Ck)+uint32(_consts[83]))))
	if Cl&70 != 0 {
		hV = hV + 1
		vz = vA
		goto ny
	}
	a5 = vA
	goto ai
bc:
	dc = 0
	bZ = p4
	b0 = p3
	ek = ef
nz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bZ-58)&255) <= 245 {
		goto nA
	}
	qk = b0
nB:
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(dc+(u+1)))))
	dc = dc + 1
	bZ = Ch
	b0 = qk
	ek = ek + 1
	goto nz
M:
	hM = u + base.I32_wrap_i64(ar)
	vw = ar - 1
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = vw + 1
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(Cf)+uint32(_consts[83]))))
	if Cg&70 != 0 {
		hM = hM + 1
		vw = vx
		goto nC
	}
	lv = vx
	goto bb
ck:
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	goto e
ff:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	H = 0
	goto p
fg:
	Cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if Cd != 187 {
		ar = cy
		goto M
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if Ce != 191 {
		ar = cy
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	H = 3
	goto p
eR:
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if Cb != 39 {
		ar = cy
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 155
	qg = u + 1
	vs = 1
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = vs + 1
	hJ = qg + 1
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	Cc = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+uint32(_consts[83]))))
	if Cc&8 != 0 {
		qg = hJ
		vs = ej
		goto nD
	}
	if qh == 39 {
		goto nE
	}
nF:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	hK = hJ
	lq = ej
nG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	qi = 0
	if base.B2i32(hL == qi)|base.B2i32(hL == 39) == qi {
		goto nH
	}
	vu = lq
	vv = base.I64_extend_i32_u(base.B2i32(hL != 0))
nI:
	H = vv + vu
	goto p
eS:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(B0)+uint32(_consts[82]))))
	if 2 < uint32(B1) {
		ar = cy
		goto M
	}
	hF = u + 2
	vp = 1
nJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = vp + 1
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+uint32(_consts[82]))))
	if uint32(B2) < 3 {
		hF = hF + 1
		vp = T
		goto nJ
	}
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+uint32(_consts[83]))))
	if B3&70 != 0 {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(T)-1))))
	FE = int64(*(*uint8)(unsafe.Add(a, uint32(B4)+uint32(_consts[70]))))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	FF = int64(*(*uint8)(unsafe.Add(a, uint32(qb)+uint32(_consts[70]))))
	FG = base.I64_rem_s(FE*3^FF<<2^T, int64(127))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FG))+uint32(_consts[84]))))
	if qc != 0 {
		goto nL
	}
cl:
	H = T
	goto p
eT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if p6 == 0 {
		goto nM
	}
	p7 = p6
	aq = 1
	a3 = ef
nN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = p7 & 255
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[83]))))
	if BX&70 != 0 {
		goto nO
	}
	if base.B2i32(hD != 40)|base.B2i32(a3 <= 0) == 0 {
		goto nP
	}
	if hD != 58 {
		ei = aq
		lp = a3
		goto cm
	}
	vm = aq + 1
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(vm)))))
	if BZ != 58 {
		ei = aq
		lp = a3
		goto cm
	}
	vn = vm
	ln = a3
nQ:
	lo = vn + 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(lo)))))
	if p9 != 0 {
		p7 = p9
		aq = lo
		a3 = ln
		goto nN
	}
	ei = lo
	lp = ln
cm:
	if lp != 0 {
		a5 = ei
		goto ai
	}
	vo = ei
nR:
	el = vo
	goto aM
eU:
	*(*int32)(unsafe.Add(a, uint32(i))) = 157
	hC = u + 1
	vj = ef
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = vj + 1
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if 246 <= uint32((BW-58)&255) {
		hC = hC + 1
		vj = vk
		goto nS
	}
	a5 = vk
	goto ai
nT:
	hB = u + 1
	ll = 1
nU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if p5 == 0 {
		el = ll
		goto aM
	}
	vi = ll + 1
	if p5 != 93 {
		hB = hB + 1
		ll = vi
		goto nU
	}
	lv = vi
	goto bb
bt:
	p3 = 156
	*(*int32)(unsafe.Add(a, uint32(i))) = p3
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if p4 != 48 {
		goto bc
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BS|32 != 120 {
		goto bc
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+uint32(_consts[83]))))
	if BU&8 == 0 {
		goto bc
	}
	hz = u + 3
	lk = 3
nV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[83]))))
	if BV&8 == 0 {
		goto nW
	}
nX:
	hz = hz + 1
	lk = lk + 1
	goto nV
fe:
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if 245 < uint32((BR-58)&255) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 142
	goto e
nY:
	p1 = pV
	li = 1
nZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p1 == bY {
		goto n0
	}
	vh = li
n1:
	lj = vh + 1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(lj)))))
	if p2 != 0 {
		p1 = p2
		li = lj
		goto nZ
	}
	el = lj
	goto aM
fd:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	goto e
fc:
	*(*int32)(unsafe.Add(a, uint32(i))) = 103
	goto e
fb:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25
	goto e
eY:
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BP != 124 {
		goto n2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 112
	goto D
e3:
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BO != 61 {
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	goto D
e1:
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch BN - 61 {
	case 0:
		goto n4
	case 1:
		goto n5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 55
	goto e
e0:
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch BM - 60 {
	case 0:
		goto n6
	case 1:
		goto n7
	case 2:
		goto n8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 57
	goto e
e2:
	*(*int32)(unsafe.Add(a, uint32(i))) = 54
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BL == 61 {
		goto n9
	}
	vg = 1
oa:
	H = vg
	goto p
fa:
	*(*int32)(unsafe.Add(a, uint32(i))) = 111
	goto e
e4:
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if BJ != 42 {
		goto ck
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if pY == 0 {
		goto ck
	}
	c9 = u + 3
	pZ = pY
	eg = 3
ob:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pZ == 42 {
		goto oc
	}
od:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if p0 == 0 {
		vf = eg
		goto cn
	}
	c9 = c9 + 1
	pZ = p0
	eg = eg + 1
	goto ob
e9:
	*(*int32)(unsafe.Add(a, uint32(i))) = 109
	goto e
e8:
	*(*int32)(unsafe.Add(a, uint32(i))) = 107
	goto e
e7:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto e
e6:
	*(*int32)(unsafe.Add(a, uint32(i))) = 23
	goto e
e5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 22
	goto e
eZ:
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	pX = BG - 45
	if pX != 0 {
		goto oe
	}
	hy = u + 2
	lh = 2
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	switch BH {
	case 0, 10:
		goto og
	default:
	}
	hy = hy + 1
	lh = lh + 1
	goto of
eV:
	hx = u + 1
	vc = ef
oh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vd = vc + 1
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	pW = 1
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(BE)+uint32(_consts[83]))))
	if BF&pW != 0 {
		hx = hx + pW
		vc = vd
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 184
	a6 = vd
	goto W
eW:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if pV != 0 {
		goto nY
	}
	el = 1
	goto aM
eX:
	if bY != 93 {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 60
	H = 1
	goto p
oi:
	*(*int32)(unsafe.Add(a, uint32(i))) = 108
	goto e
oj:
	*(*int32)(unsafe.Add(a, uint32(i))) = 113
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if BI == 62 {
		goto ok
	}
	ve = 2
ol:
	H = ve
	goto p
oe:
	if pX == 17 {
		goto oj
	}
	goto oi
og:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	a6 = lh
	goto W
ok:
	ve = 3
	goto ol
cn:
	*(*int32)(unsafe.Add(a, uint32(i))) = 185
	a6 = vf
	goto W
om:
	vf = eg + 1
	goto cn
oc:
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if BK == 47 {
		goto om
	}
	goto od
n9:
	vg = 2
	goto oa
n6:
	*(*int32)(unsafe.Add(a, uint32(i))) = 105
	goto D
n8:
	*(*int32)(unsafe.Add(a, uint32(i))) = 53
	goto D
n7:
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
	goto D
n5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 106
	goto D
n4:
	*(*int32)(unsafe.Add(a, uint32(i))) = 58
	goto D
n3:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	goto e
n2:
	*(*int32)(unsafe.Add(a, uint32(i))) = 104
	goto e
on:
	if bY == 39 {
		goto oo
	}
	lv = eh
	goto bb
n0:
	eh = li + 1
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(eh)))))
	if BQ != bY {
		goto on
	}
	vh = eh
	goto n1
oo:
	*(*int32)(unsafe.Add(a, uint32(i))) = 118
	a6 = eh
	goto W
nW:
	if hA != 95 {
		b3 = hA
		as = lk
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 183
	goto nX
nM:
	vo = 1
	goto nR
nO:
	vn = aq
	ln = a3 + 1
	goto nQ
nP:
	hE = u + base.I32_wrap_i64(aq) + 1
	lm = aq + 1
op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if da == 0 {
		goto oq
	}
	vl = lm + 1
	if da != 41 {
		goto or
	}
os:
	if da == 41 {
		a5 = vl
		goto ai
	}
oq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 186
	H = lm
	goto p
or:
	p8 = 1
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[83]))))
	if BY&p8 == 0 {
		hE = hE + p8
		lm = vl
		goto op
	}
	goto os
nK:
	ar = T + 1
	goto M
co:
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = Ca
	goto cl
nL:
	qd = qc
ot:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = qd & 255
	FH = int64(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[86]))))
	if T != FH {
		goto aN
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[87]))))
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[88]))))
	if qb&223 != B5 {
		goto aN
	}
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[89]))))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if B6 != B7&223 {
		goto aN
	}
	if T < 3 {
		goto co
	}
	hH = u + 2
	hI = hG + 24995810
	vq = T - 2
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if B8 != B9&223 {
		goto aN
	}
	qe = 1
	vr = vq - 1
	if base.B2i32(vr == 0) == 0 {
		hH = hH + qe
		hI = hI + qe
		vq = vr
		goto ou
	}
	goto co
aN:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[90]))))
	if qf != 0 {
		qd = qf
		goto ot
	}
	goto cl
nE:
	vt = 1
	if ej&vt == 0 {
		vu = ej
		vv = vt
		goto nI
	}
	goto nF
nH:
	hK = hK + 1
	lq = lq + 1
	goto nG
cp:
	if b2|32 != 101 {
		b3 = b2
		as = a4
		goto as
	}
	qq = u + qo
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(qq+1))))
	if uint32((qr-58)&255) <= 245 {
		goto ov
	}
ow:
	if qp == 156 {
		goto ox
	}
oy:
	hT = base.I32_wrap_i64(a4) + u + 2
	lu = a4 + 2
oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if uint32((hU-58)&255) <= 245 {
		goto oA
	}
oB:
	hT = hT + 1
	lu = lu + 1
	goto oz
cq:
	b1 = ql
	hO = b0
	hQ = 154
	ls = ek
	hN = b1
	qm = hO
	hP = hQ
	lr = ls
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hN == 0 {
		goto oC
	}
	hR = base.I32_wrap_i64(lr)
	vy = lr
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qn = hR + 1
	lt = vy + 1
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR+(u+1)))))
	if 245 < uint32((hS-58)&255) {
		hR = qn
		vy = lt
		goto oD
	}
	if hS != 95 {
		qo = qn
		b2 = hS
		qp = qm
		a4 = lt
		goto cp
	}
	b1 = 0
	hQ = 183
	ls = lt
	hN = b1
	hP = hQ
	lr = ls
	goto cr
oE:
	ql = 1
	goto cq
nA:
	if bZ == 95 {
		qj = 183
		*(*int32)(unsafe.Add(a, uint32(i))) = qj
		qk = qj
		goto nB
	}
	if bZ != 46 {
		qo = dc
		b2 = bZ
		qp = b0
		a4 = ek
		goto cp
	}
	if b0 != 156 {
		goto oE
	}
	ql = 0
	goto cq
oC:
	*(*int32)(unsafe.Add(a, uint32(i))) = hP
	b1 = 1
	hO = hP
	hN = b1
	qm = hO
	goto cr
ov:
	switch qr - 43 {
	case 0, 2:
	default:
		b3 = b2
		as = a4
		goto as
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(qq+2))))
	if uint32((Ci-58)&255) < 246 {
		b3 = b2
		as = a4
		goto as
	}
	goto ow
ox:
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	goto oy
oA:
	if hU == 95 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 183
		goto oB
	}
	b3 = hU
	as = lu
	goto as
aX:
	if 0 < dd {
		c8 = dd
		hw = hW
		goto eQ
	}
	goto nx
fi:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 22
	dd = c8 - 1
	goto aX
fh:
	dd = c8 + 1
	goto aX
oF:
	m.G0 = z + 16
	m.StepsLeft = b
	return de
E:
	I = 2
	goto q
X:
	I = ba
	goto q
bd:
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	ba = lK
	goto X
aO:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	ba = es
	goto X
at:
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[83]))))
	if C2&70 == 0 {
		a9 = av
		goto aj
	}
	iq = base.I32_wrap_i64(av) + v + 1
	vY = av
oG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	vZ = vY + 1
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(C3)+uint32(_consts[83]))))
	if C4&70 != 0 {
		iq = iq + 1
		vY = vZ
		goto oG
	}
	a9 = vZ
	goto aj
be:
	di = 0
	b5 = qE
	b6 = qD
	er = em
oH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((b5-58)&255) <= 245 {
		goto oI
	}
	qU = b6
oJ:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(di+(v+1)))))
	di = di + 1
	b5 = C0
	b6 = qU
	er = er + 1
	goto oH
N:
	ih = v + base.I32_wrap_i64(au)
	vV = au - 1
oK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vW = vV + 1
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(CY)+uint32(_consts[83]))))
	if CZ&70 != 0 {
		ih = ih + 1
		vV = vW
		goto oK
	}
	lK = vW
	goto bd
cs:
	*(*int32)(unsafe.Add(a, uint32(j))) = 110
	goto f
fJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	I = 0
	goto q
fK:
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CW != 187 {
		au = cz
		goto N
	}
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if CX != 191 {
		au = cz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	I = 3
	goto q
fl:
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CU != 39 {
		au = cz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 155
	qQ = v + 1
	vR = 1
oL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = vR + 1
	id = qQ + 1
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+uint32(_consts[83]))))
	if CV&8 != 0 {
		qQ = id
		vR = eq
		goto oL
	}
	if qR == 39 {
		goto oM
	}
oN:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	ie = id
	lF = eq
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	qS = 0
	if base.B2i32(ig == qS)|base.B2i32(ig == 39) == qS {
		goto oP
	}
	vT = lF
	vU = base.I64_extend_i32_u(base.B2i32(ig != 0))
oQ:
	I = vU + vT
	goto q
fm:
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(CJ)+uint32(_consts[82]))))
	if 2 < uint32(CK) {
		au = cz
		goto N
	}
	h9 = v + 2
	vO = 1
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = vO + 1
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[82]))))
	if uint32(CL) < 3 {
		h9 = h9 + 1
		vO = U
		goto oR
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[83]))))
	if CM&70 != 0 {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(U)-1))))
	FI = int64(*(*uint8)(unsafe.Add(a, uint32(CN)+uint32(_consts[70]))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	FJ = int64(*(*uint8)(unsafe.Add(a, uint32(qL)+uint32(_consts[70]))))
	FK = base.I64_rem_s(FI*3^FJ<<2^U, int64(127))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FK))+uint32(_consts[84]))))
	if qM != 0 {
		goto oT
	}
ct:
	I = U
	goto q
fn:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if qG == 0 {
		goto oU
	}
	qH = qG
	at = 1
	a7 = em
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = qH & 255
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+uint32(_consts[83]))))
	if CG&70 != 0 {
		goto oW
	}
	if base.B2i32(h7 != 40)|base.B2i32(a7 <= 0) == 0 {
		goto oX
	}
	if h7 != 58 {
		ep = at
		lE = a7
		goto cu
	}
	vL = at + 1
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(vL)))))
	if CI != 58 {
		ep = at
		lE = a7
		goto cu
	}
	vM = vL
	lC = a7
oY:
	lD = vM + 1
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(lD)))))
	if qJ != 0 {
		qH = qJ
		at = lD
		a7 = lC
		goto oV
	}
	ep = lD
	lE = lC
cu:
	if lE != 0 {
		a9 = ep
		goto aj
	}
	vN = ep
oZ:
	es = vN
	goto aO
fo:
	*(*int32)(unsafe.Add(a, uint32(j))) = 157
	h6 = v + 1
	vI = em
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = vI + 1
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if 246 <= uint32((CF-58)&255) {
		h6 = h6 + 1
		vI = vJ
		goto o0
	}
	a9 = vJ
	goto aj
o1:
	h5 = v + 1
	lA = 1
o2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if qF == 0 {
		es = lA
		goto aO
	}
	vH = lA + 1
	if qF != 93 {
		h5 = h5 + 1
		lA = vH
		goto o2
	}
	lK = vH
	goto bd
bu:
	qD = 156
	*(*int32)(unsafe.Add(a, uint32(j))) = qD
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if qE != 48 {
		goto be
	}
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CB|32 != 120 {
		goto be
	}
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(CC)+uint32(_consts[83]))))
	if CD&8 == 0 {
		goto be
	}
	h3 = v + 3
	lz = 3
o3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	CE = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+uint32(_consts[83]))))
	if CE&8 == 0 {
		goto o4
	}
o5:
	h3 = h3 + 1
	lz = lz + 1
	goto o3
fI:
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if 245 < uint32((CA-58)&255) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 142
	goto f
o6:
	qB = qv
	lx = 1
o7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qB == b4 {
		goto o8
	}
	vG = lx
o9:
	ly = vG + 1
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(ly)))))
	if qC != 0 {
		qB = qC
		lx = ly
		goto o7
	}
	es = ly
	goto aO
fH:
	*(*int32)(unsafe.Add(a, uint32(j))) = 115
	goto f
fG:
	*(*int32)(unsafe.Add(a, uint32(j))) = 103
	goto f
fF:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25
	goto f
fs:
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cy != 124 {
		goto pa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 112
	goto E
fx:
	Cx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cx != 61 {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	goto E
fv:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Cw - 61 {
	case 0:
		goto pc
	case 1:
		goto pd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 55
	goto f
fu:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	switch Cv - 60 {
	case 0:
		goto pe
	case 1:
		goto pf
	case 2:
		goto pg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 57
	goto f
fw:
	*(*int32)(unsafe.Add(a, uint32(j))) = 54
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cu == 61 {
		goto ph
	}
	vF = 1
pi:
	I = vF
	goto q
fE:
	*(*int32)(unsafe.Add(a, uint32(j))) = 111
	goto f
fy:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if Cs != 42 {
		goto cs
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if qy == 0 {
		goto cs
	}
	df = v + 3
	qz = qy
	en = 3
pj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qz == 42 {
		goto pk
	}
pl:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if qA == 0 {
		vE = en
		goto cv
	}
	df = df + 1
	qz = qA
	en = en + 1
	goto pj
fD:
	*(*int32)(unsafe.Add(a, uint32(j))) = 109
	goto f
fC:
	*(*int32)(unsafe.Add(a, uint32(j))) = 107
	goto f
fB:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto f
fA:
	*(*int32)(unsafe.Add(a, uint32(j))) = 23
	goto f
fz:
	*(*int32)(unsafe.Add(a, uint32(j))) = 22
	goto f
ft:
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	qx = Cp - 45
	if qx != 0 {
		goto pm
	}
	h2 = v + 2
	lw = 2
pn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	switch Cq {
	case 0, 10:
		goto po
	default:
	}
	h2 = h2 + 1
	lw = lw + 1
	goto pn
fp:
	h1 = v + 1
	vB = em
pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = vB + 1
	Cn = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	qw = 1
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(Cn)+uint32(_consts[83]))))
	if Co&qw != 0 {
		h1 = h1 + qw
		vB = vC
		goto pp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 184
	ba = vC
	goto X
fq:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if qv != 0 {
		goto o6
	}
	es = 1
	goto aO
fr:
	if b4 != 93 {
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 60
	I = 1
	goto q
pq:
	*(*int32)(unsafe.Add(a, uint32(j))) = 108
	goto f
pr:
	*(*int32)(unsafe.Add(a, uint32(j))) = 113
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if Cr == 62 {
		goto ps
	}
	vD = 2
pt:
	I = vD
	goto q
pm:
	if qx == 17 {
		goto pr
	}
	goto pq
po:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	ba = lw
	goto X
ps:
	vD = 3
	goto pt
cv:
	*(*int32)(unsafe.Add(a, uint32(j))) = 185
	ba = vE
	goto X
pu:
	vE = en + 1
	goto cv
pk:
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if Ct == 47 {
		goto pu
	}
	goto pl
ph:
	vF = 2
	goto pi
pe:
	*(*int32)(unsafe.Add(a, uint32(j))) = 105
	goto E
pg:
	*(*int32)(unsafe.Add(a, uint32(j))) = 53
	goto E
pf:
	*(*int32)(unsafe.Add(a, uint32(j))) = 56
	goto E
pd:
	*(*int32)(unsafe.Add(a, uint32(j))) = 106
	goto E
pc:
	*(*int32)(unsafe.Add(a, uint32(j))) = 58
	goto E
pb:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	goto f
pa:
	*(*int32)(unsafe.Add(a, uint32(j))) = 104
	goto f
pv:
	if b4 == 39 {
		goto pw
	}
	lK = eo
	goto bd
o8:
	eo = lx + 1
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(eo)))))
	if Cz != b4 {
		goto pv
	}
	vG = eo
	goto o9
pw:
	*(*int32)(unsafe.Add(a, uint32(j))) = 118
	ba = eo
	goto X
o4:
	if h4 != 95 {
		b9 = h4
		av = lz
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 183
	goto o5
oU:
	vN = 1
	goto oZ
oW:
	vM = at
	lC = a7 + 1
	goto oY
oX:
	h8 = v + base.I32_wrap_i64(at) + 1
	lB = at + 1
px:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if dg == 0 {
		goto py
	}
	vK = lB + 1
	if dg != 41 {
		goto pz
	}
pA:
	if dg == 41 {
		a9 = vK
		goto aj
	}
py:
	*(*int32)(unsafe.Add(a, uint32(j))) = 186
	I = lB
	goto q
pz:
	qI = 1
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[83]))))
	if CH&qI == 0 {
		h8 = h8 + qI
		lB = vK
		goto px
	}
	goto pA
oS:
	au = U + 1
	goto N
cw:
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = CT
	goto ct
oT:
	qN = qM
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = qN & 255
	FL = int64(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[86]))))
	if U != FL {
		goto aP
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<1)+uint32(_consts[87]))))
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[88]))))
	if qL&223 != CO {
		goto aP
	}
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[89]))))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if CP != CQ&223 {
		goto aP
	}
	if U < 3 {
		goto cw
	}
	ib = v + 2
	ic = ia + 24995810
	vP = U - 2
pC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if CR != CS&223 {
		goto aP
	}
	qO = 1
	vQ = vP - 1
	if base.B2i32(vQ == 0) == 0 {
		ib = ib + qO
		ic = ic + qO
		vP = vQ
		goto pC
	}
	goto cw
aP:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[90]))))
	if qP != 0 {
		qN = qP
		goto pB
	}
	goto ct
oM:
	vS = 1
	if eq&vS == 0 {
		vT = eq
		vU = vS
		goto oQ
	}
	goto oN
oP:
	ie = ie + 1
	lF = lF + 1
	goto oO
cx:
	if b8|32 != 101 {
		b9 = b8
		av = a8
		goto at
	}
	q0 = v + qY
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0+1))))
	if uint32((q1-58)&255) <= 245 {
		goto pD
	}
pE:
	if qZ == 156 {
		goto pF
	}
pG:
	io = base.I32_wrap_i64(a8) + v + 2
	lJ = a8 + 2
pH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	if uint32((ip-58)&255) <= 245 {
		goto pI
	}
pJ:
	io = io + 1
	lJ = lJ + 1
	goto pH
cy:
	b7 = qV
	ij = b6
	il = 154
	lH = er
	ii = b7
	qW = ij
	ik = il
	lG = lH
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ii == 0 {
		goto pK
	}
	im = base.I32_wrap_i64(lG)
	vX = lG
pL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qX = im + 1
	lI = vX + 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(im+(v+1)))))
	if 245 < uint32((in-58)&255) {
		im = qX
		vX = lI
		goto pL
	}
	if in != 95 {
		qY = qX
		b8 = in
		qZ = qW
		a8 = lI
		goto cx
	}
	b7 = 0
	il = 183
	lH = lI
	ii = b7
	ik = il
	lG = lH
	goto cz
pM:
	qV = 1
	goto cy
oI:
	if b5 == 95 {
		qT = 183
		*(*int32)(unsafe.Add(a, uint32(j))) = qT
		qU = qT
		goto oJ
	}
	if b5 != 46 {
		qY = di
		b8 = b5
		qZ = b6
		a8 = er
		goto cx
	}
	if b6 != 156 {
		goto pM
	}
	qV = 0
	goto cy
pK:
	*(*int32)(unsafe.Add(a, uint32(j))) = ik
	b7 = 1
	ij = ik
	ii = b7
	qW = ij
	goto cz
pD:
	switch q1 - 43 {
	case 0, 2:
	default:
		b9 = b8
		av = a8
		goto at
	}
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0+2))))
	if uint32((C1-58)&255) < 246 {
		b9 = b8
		av = a8
		goto at
	}
	goto pE
pF:
	*(*int32)(unsafe.Add(a, uint32(j))) = 154
	goto pG
pI:
	if ip == 95 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 183
		goto pJ
	}
	b9 = ip
	av = lJ
	goto at
w:
	goto oF
fL:
	dj = 1
	it = ir
pN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = it + hZ
	k = z + 12
	et = 0
	cA = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[82]))))
	switch C5 {
	case 0:
		goto pO
	case 1:
		goto pP
	case 2, 27:
		ax = cA
		goto Y
	case 3:
		goto cA
	case 4, 5:
		goto pQ
	case 6:
		goto pR
	case 7:
		goto pS
	case 8:
		goto pT
	case 9:
		goto pU
	case 10:
		goto pV
	case 11:
		goto pW
	case 12:
		goto pX
	case 13:
		goto pY
	case 14:
		goto pZ
	case 15:
		goto p0
	case 16:
		goto p1
	case 17:
		goto p2
	case 18:
		goto p3
	case 19:
		goto p4
	case 20:
		goto p5
	case 21:
		goto p6
	case 22:
		goto p7
	case 23:
		goto p8
	case 24:
		goto p9
	case 25:
		goto qa
	case 26:
		goto qb
	default:
	case 29:
		goto qc
	case 30:
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
i:
	bd = 1
au:
	J = bd
t:
	iT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch iT - 22 {
	case 0:
		goto qe
	case 1:
		goto qf
	default:
	}
	if iT != 186 {
		iU = iT
		do = dj
		goto bf
	}
	goto w
qg:
	A = iU
	iV = rA
	goto fM
F:
	J = 2
	goto t
Z:
	J = be
	goto t
bg:
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	be = lZ
	goto Z
aQ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	be = ez
	goto Z
av:
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[83]))))
	if DL&70 == 0 {
		bd = ay
		goto au
	}
	iS = base.I32_wrap_i64(ay) + w + 1
	wn = ay
qh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	wo = wn + 1
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(DM)+uint32(_consts[83]))))
	if DN&70 != 0 {
		iS = iS + 1
		wn = wo
		goto qh
	}
	bd = wo
	goto au
bh:
	dn = 0
	cb = rb
	cc = ra
	ey = et
qi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cb-58)&255) <= 245 {
		goto qj
	}
	rr = cc
qk:
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(dn+(w+1)))))
	dn = dn + 1
	cb = DJ
	cc = rr
	ey = ey + 1
	goto qi
Y:
	iJ = w + base.I32_wrap_i64(ax)
	wk = ax - 1
ql:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wl = wk + 1
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(DH)+uint32(_consts[83]))))
	if DI&70 != 0 {
		iJ = iJ + 1
		wk = wl
		goto ql
	}
	lZ = wl
	goto bg
cB:
	*(*int32)(unsafe.Add(a, uint32(k))) = 110
	goto i
qc:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	J = 0
	goto t
qd:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if DF != 187 {
		ax = cA
		goto Y
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if DG != 191 {
		ax = cA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	J = 3
	goto t
pO:
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if DD != 39 {
		ax = cA
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 155
	rn = w + 1
	wg = 1
qm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = wg + 1
	iG = rn + 1
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(ro)+uint32(_consts[83]))))
	if DE&8 != 0 {
		rn = iG
		wg = ex
		goto qm
	}
	if ro == 39 {
		goto qn
	}
qo:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	iH = iG
	lU = ex
qp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	rp = 0
	if base.B2i32(iI == rp)|base.B2i32(iI == 39) == rp {
		goto qq
	}
	wi = lU
	wj = base.I64_extend_i32_u(base.B2i32(iI != 0))
qr:
	J = wj + wi
	goto t
pP:
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(Ds)+uint32(_consts[82]))))
	if 2 < uint32(Dt) {
		ax = cA
		goto Y
	}
	iC = w + 2
	wd = 1
qs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = wd + 1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(rh)+uint32(_consts[82]))))
	if uint32(Du) < 3 {
		iC = iC + 1
		wd = V
		goto qs
	}
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(rh)+uint32(_consts[83]))))
	if Dv&70 != 0 {
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(V)-1))))
	FM = int64(*(*uint8)(unsafe.Add(a, uint32(Dw)+uint32(_consts[70]))))
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	FN = int64(*(*uint8)(unsafe.Add(a, uint32(ri)+uint32(_consts[70]))))
	FO = base.I64_rem_s(FM*3^FN<<2^V, int64(127))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FO))+uint32(_consts[84]))))
	if rj != 0 {
		goto qu
	}
cC:
	J = V
	goto t
pQ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if rd == 0 {
		goto qv
	}
	re = rd
	aw = 1
	bb = et
qw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = re & 255
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[83]))))
	if Dp&70 != 0 {
		goto qx
	}
	if base.B2i32(iA != 40)|base.B2i32(bb <= 0) == 0 {
		goto qy
	}
	if iA != 58 {
		ew = aw
		lT = bb
		goto cD
	}
	wa = aw + 1
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(wa)))))
	if Dr != 58 {
		ew = aw
		lT = bb
		goto cD
	}
	wb = wa
	lR = bb
qz:
	lS = wb + 1
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(lS)))))
	if rg != 0 {
		re = rg
		aw = lS
		bb = lR
		goto qw
	}
	ew = lS
	lT = lR
cD:
	if lT != 0 {
		bd = ew
		goto au
	}
	wc = ew
qA:
	ez = wc
	goto aQ
pR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 157
	iz = w + 1
	v7 = et
qB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v8 = v7 + 1
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if 246 <= uint32((Do-58)&255) {
		iz = iz + 1
		v7 = v8
		goto qB
	}
	bd = v8
	goto au
qC:
	iy = w + 1
	lP = 1
qD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if rc == 0 {
		ez = lP
		goto aQ
	}
	v6 = lP + 1
	if rc != 93 {
		iy = iy + 1
		lP = v6
		goto qD
	}
	lZ = v6
	goto bg
cA:
	ra = 156
	*(*int32)(unsafe.Add(a, uint32(k))) = ra
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rb != 48 {
		goto bh
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dk|32 != 120 {
		goto bh
	}
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(Dl)+uint32(_consts[83]))))
	if Dm&8 == 0 {
		goto bh
	}
	iw = w + 3
	lO = 3
qE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[83]))))
	if Dn&8 == 0 {
		goto qF
	}
qG:
	iw = iw + 1
	lO = lO + 1
	goto qE
qb:
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if 245 < uint32((Dj-58)&255) {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 142
	goto i
qH:
	q8 = q2
	lM = 1
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q8 == ca {
		goto qJ
	}
	v5 = lM
qK:
	lN = v5 + 1
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(lN)))))
	if q9 != 0 {
		q8 = q9
		lM = lN
		goto qI
	}
	ez = lN
	goto aQ
qa:
	*(*int32)(unsafe.Add(a, uint32(k))) = 115
	goto i
p9:
	*(*int32)(unsafe.Add(a, uint32(k))) = 103
	goto i
p8:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25
	goto i
pV:
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dh != 124 {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 112
	goto F
p0:
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dg != 61 {
		goto qM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	goto F
pY:
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch Df - 61 {
	case 0:
		goto qN
	case 1:
		goto qO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 55
	goto i
pX:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch De - 60 {
	case 0:
		goto qP
	case 1:
		goto qQ
	case 2:
		goto qR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 57
	goto i
pZ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 54
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dd == 61 {
		goto qS
	}
	v4 = 1
qT:
	J = v4
	goto t
p7:
	*(*int32)(unsafe.Add(a, uint32(k))) = 111
	goto i
p1:
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Db != 42 {
		goto cB
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if q5 == 0 {
		goto cB
	}
	dk = w + 3
	q6 = q5
	eu = 3
qU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q6 == 42 {
		goto qV
	}
qW:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if q7 == 0 {
		v3 = eu
		goto cE
	}
	dk = dk + 1
	q6 = q7
	eu = eu + 1
	goto qU
p6:
	*(*int32)(unsafe.Add(a, uint32(k))) = 109
	goto i
p5:
	*(*int32)(unsafe.Add(a, uint32(k))) = 107
	goto i
p4:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto i
p3:
	*(*int32)(unsafe.Add(a, uint32(k))) = 23
	goto i
p2:
	*(*int32)(unsafe.Add(a, uint32(k))) = 22
	goto i
pW:
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	q4 = C8 - 45
	if q4 != 0 {
		goto qX
	}
	iv = w + 2
	lL = 2
qY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	switch C9 {
	case 0, 10:
		goto qZ
	default:
	}
	iv = iv + 1
	lL = lL + 1
	goto qY
pS:
	iu = w + 1
	v0 = et
q0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = v0 + 1
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	q3 = 1
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(C6)+uint32(_consts[83]))))
	if C7&q3 != 0 {
		iu = iu + q3
		v0 = v1
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 184
	be = v1
	goto Z
pT:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if q2 != 0 {
		goto qH
	}
	ez = 1
	goto aQ
pU:
	if ca != 93 {
		goto qC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 60
	J = 1
	goto t
q1:
	*(*int32)(unsafe.Add(a, uint32(k))) = 108
	goto i
q2:
	*(*int32)(unsafe.Add(a, uint32(k))) = 113
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if Da == 62 {
		goto q3
	}
	v2 = 2
q4:
	J = v2
	goto t
qX:
	if q4 == 17 {
		goto q2
	}
	goto q1
qZ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	be = lL
	goto Z
q3:
	v2 = 3
	goto q4
cE:
	*(*int32)(unsafe.Add(a, uint32(k))) = 185
	be = v3
	goto Z
q5:
	v3 = eu + 1
	goto cE
qV:
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if Dc == 47 {
		goto q5
	}
	goto qW
qS:
	v4 = 2
	goto qT
qP:
	*(*int32)(unsafe.Add(a, uint32(k))) = 105
	goto F
qR:
	*(*int32)(unsafe.Add(a, uint32(k))) = 53
	goto F
qQ:
	*(*int32)(unsafe.Add(a, uint32(k))) = 56
	goto F
qO:
	*(*int32)(unsafe.Add(a, uint32(k))) = 106
	goto F
qN:
	*(*int32)(unsafe.Add(a, uint32(k))) = 58
	goto F
qM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	goto i
qL:
	*(*int32)(unsafe.Add(a, uint32(k))) = 104
	goto i
q6:
	if ca == 39 {
		goto q7
	}
	lZ = ev
	goto bg
qJ:
	ev = lM + 1
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(ev)))))
	if Di != ca {
		goto q6
	}
	v5 = ev
	goto qK
q7:
	*(*int32)(unsafe.Add(a, uint32(k))) = 118
	be = ev
	goto Z
qF:
	if ix != 95 {
		cf = ix
		ay = lO
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 183
	goto qG
qv:
	wc = 1
	goto qA
qx:
	wb = aw
	lR = bb + 1
	goto qz
qy:
	iB = w + base.I32_wrap_i64(aw) + 1
	lQ = aw + 1
q8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	if dl == 0 {
		goto q9
	}
	v9 = lQ + 1
	if dl != 41 {
		goto ra
	}
rb:
	if dl == 41 {
		bd = v9
		goto au
	}
q9:
	*(*int32)(unsafe.Add(a, uint32(k))) = 186
	J = lQ
	goto t
ra:
	rf = 1
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[83]))))
	if Dq&rf == 0 {
		iB = iB + rf
		lQ = v9
		goto q8
	}
	goto rb
qt:
	ax = V + 1
	goto Y
cF:
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = DC
	goto cC
qu:
	rk = rj
rc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = rk & 255
	FP = int64(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[86]))))
	if V != FP {
		goto aR
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(dm<<1)+uint32(_consts[87]))))
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[88]))))
	if ri&223 != Dx {
		goto aR
	}
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[89]))))
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if Dy != Dz&223 {
		goto aR
	}
	if V < 3 {
		goto cF
	}
	iE = w + 2
	iF = iD + 24995810
	we = V - 2
rd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if DA != DB&223 {
		goto aR
	}
	rl = 1
	wf = we - 1
	if base.B2i32(wf == 0) == 0 {
		iE = iE + rl
		iF = iF + rl
		we = wf
		goto rd
	}
	goto cF
aR:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[90]))))
	if rm != 0 {
		rk = rm
		goto rc
	}
	goto cC
qn:
	wh = 1
	if ex&wh == 0 {
		wi = ex
		wj = wh
		goto qr
	}
	goto qo
qq:
	iH = iH + 1
	lU = lU + 1
	goto qp
cG:
	if ce|32 != 101 {
		cf = ce
		ay = bc
		goto av
	}
	rx = w + rv
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(rx+1))))
	if uint32((ry-58)&255) <= 245 {
		goto re
	}
rf:
	if rw == 156 {
		goto rg
	}
rh:
	iQ = base.I32_wrap_i64(bc) + w + 2
	lY = bc + 2
ri:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	if uint32((iR-58)&255) <= 245 {
		goto rj
	}
rk:
	iQ = iQ + 1
	lY = lY + 1
	goto ri
cH:
	cd = rs
	iL = cc
	iN = 154
	lW = ey
	iK = cd
	rt = iL
	iM = iN
	lV = lW
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iK == 0 {
		goto rl
	}
	iO = base.I32_wrap_i64(lV)
	wm = lV
rm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ru = iO + 1
	lX = wm + 1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+(w+1)))))
	if 245 < uint32((iP-58)&255) {
		iO = ru
		wm = lX
		goto rm
	}
	if iP != 95 {
		rv = ru
		ce = iP
		rw = rt
		bc = lX
		goto cG
	}
	cd = 0
	iN = 183
	lW = lX
	iK = cd
	iM = iN
	lV = lW
	goto cI
rn:
	rs = 1
	goto cH
qj:
	if cb == 95 {
		rq = 183
		*(*int32)(unsafe.Add(a, uint32(k))) = rq
		rr = rq
		goto qk
	}
	if cb != 46 {
		rv = dn
		ce = cb
		rw = cc
		bc = ey
		goto cG
	}
	if cc != 156 {
		goto rn
	}
	rs = 0
	goto cH
rl:
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	cd = 1
	iL = iM
	iK = cd
	rt = iL
	goto cI
re:
	switch ry - 43 {
	case 0, 2:
	default:
		cf = ce
		ay = bc
		goto av
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(rx+2))))
	if uint32((DK-58)&255) < 246 {
		cf = ce
		ay = bc
		goto av
	}
	goto rf
rg:
	*(*int32)(unsafe.Add(a, uint32(k))) = 154
	goto rh
rj:
	if iR == 95 {
		*(*int32)(unsafe.Add(a, uint32(k))) = 183
		goto rk
	}
	cf = iR
	ay = lY
	goto av
bf:
	rA = it + base.I32_wrap_i64(J)
	if 0 < do {
		dj = do
		it = rA
		goto pN
	}
	goto qg
qf:
	rz = 22
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = rz
	iU = rz
	do = dj - 1
	goto bf
qe:
	iU = 22
	do = dj + 1
	goto bf
fN:
	rC = base.B2i32(uint32(rB) <= 12)
	goto fO
fP:
	if 3 <= uint32(A-23) {
		goto fQ
	}
	goto w
fR:
	if bz != 126 {
		goto w
	}
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = rD
	rE = iV + hZ
	iW = rD
ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = iW + rE
	l = z + 12
	eA = 0
	cB = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[82]))))
	switch DO {
	case 0:
		goto rp
	case 1:
		goto rq
	case 2, 27:
		aA = cB
		goto aa
	case 3:
		goto cJ
	case 4, 5:
		goto rr
	case 6:
		goto rs
	case 7:
		goto rt
	case 8:
		goto ru
	case 9:
		goto rv
	case 10:
		goto rw
	case 11:
		goto rx
	case 12:
		goto ry
	case 13:
		goto rz
	case 14:
		goto rA
	case 15:
		goto rB
	case 16:
		goto rC
	case 17:
		goto rD
	case 18:
		goto rE
	case 19:
		goto rF
	case 20:
		goto rG
	case 21:
		goto rH
	case 22:
		goto rI
	case 23:
		goto rJ
	case 24:
		goto rK
	case 25:
		goto rL
	case 26:
		goto rM
	default:
	case 29:
		goto rN
	case 30:
		goto rO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
j:
	bh = 1
aw:
	K = bh
u:
	sc = iW + base.I32_wrap_i64(K)
	jm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if jm&-2 == 184 {
		iW = sc
		goto ro
	}
	if jm == 22 {
		goto rP
	}
	sL = jm
rQ:
	if sL != 132 {
		goto w
	}
	goto fS
G:
	K = 2
	goto u
ab:
	K = bi
	goto u
bi:
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	bi = mg
	goto ab
aS:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	bi = eG
	goto ab
ax:
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[83]))))
	if Eu&70 == 0 {
		bh = aB
		goto aw
	}
	jl = base.I32_wrap_i64(aB) + x + 1
	wM = aB
rR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	wN = wM + 1
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(Ev)+uint32(_consts[83]))))
	if Ew&70 != 0 {
		jl = jl + 1
		wM = wN
		goto rR
	}
	bh = wN
	goto aw
bj:
	ds = 0
	ch = rO
	ci = rN
	eF = eA
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ch-58)&255) <= 245 {
		goto rT
	}
	r4 = ci
rU:
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(ds+(x+1)))))
	ds = ds + 1
	ch = Es
	ci = r4
	eF = eF + 1
	goto rS
aa:
	jc = x + base.I32_wrap_i64(aA)
	wJ = aA - 1
rV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = wJ + 1
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(Eq)+uint32(_consts[83]))))
	if Er&70 != 0 {
		jc = jc + 1
		wJ = wK
		goto rV
	}
	mg = wK
	goto bi
cK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 110
	goto j
rN:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	K = 0
	goto u
rO:
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if Eo != 187 {
		aA = cB
		goto aa
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if Ep != 191 {
		aA = cB
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	K = 3
	goto u
rp:
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if Em != 39 {
		aA = cB
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 155
	r0 = x + 1
	wF = 1
rW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = wF + 1
	i9 = r0 + 1
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	En = int32(*(*uint8)(unsafe.Add(a, uint32(r1)+uint32(_consts[83]))))
	if En&8 != 0 {
		r0 = i9
		wF = eE
		goto rW
	}
	if r1 == 39 {
		goto rX
	}
rY:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	ja = i9
	mb = eE
rZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	r2 = 0
	if base.B2i32(jb == r2)|base.B2i32(jb == 39) == r2 {
		goto r0
	}
	wH = mb
	wI = base.I64_extend_i32_u(base.B2i32(jb != 0))
r1:
	K = wI + wH
	goto u
rq:
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(Eb)+uint32(_consts[82]))))
	if 2 < uint32(Ec) {
		aA = cB
		goto aa
	}
	i5 = x + 2
	wC = 1
r2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = wC + 1
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+uint32(_consts[82]))))
	if uint32(Ed) < 3 {
		i5 = i5 + 1
		wC = W
		goto r2
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(rU)+uint32(_consts[83]))))
	if Ee&70 != 0 {
		goto r3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(W)-1))))
	FQ = int64(*(*uint8)(unsafe.Add(a, uint32(Ef)+uint32(_consts[70]))))
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	FR = int64(*(*uint8)(unsafe.Add(a, uint32(rV)+uint32(_consts[70]))))
	FS = base.I64_rem_s(FQ*3^FR<<2^W, int64(127))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FS))+uint32(_consts[84]))))
	if rW != 0 {
		goto r4
	}
cL:
	K = W
	goto u
rr:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if rQ == 0 {
		goto r5
	}
	rR = rQ
	az = 1
	bf = eA
r6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = rR & 255
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[83]))))
	if D8&70 != 0 {
		goto r7
	}
	if base.B2i32(i3 != 40)|base.B2i32(bf <= 0) == 0 {
		goto r8
	}
	if i3 != 58 {
		eD = az
		ma = bf
		goto cM
	}
	wz = az + 1
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(wz)))))
	if Ea != 58 {
		eD = az
		ma = bf
		goto cM
	}
	wA = wz
	l8 = bf
r9:
	l9 = wA + 1
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(l9)))))
	if rT != 0 {
		rR = rT
		az = l9
		bf = l8
		goto r6
	}
	eD = l9
	ma = l8
cM:
	if ma != 0 {
		bh = eD
		goto aw
	}
	wB = eD
sa:
	eG = wB
	goto aS
rs:
	*(*int32)(unsafe.Add(a, uint32(l))) = 157
	i2 = x + 1
	ww = eA
sb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = ww + 1
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	if 246 <= uint32((D7-58)&255) {
		i2 = i2 + 1
		ww = wx
		goto sb
	}
	bh = wx
	goto aw
sc:
	i1 = x + 1
	l6 = 1
sd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	if rP == 0 {
		eG = l6
		goto aS
	}
	wv = l6 + 1
	if rP != 93 {
		i1 = i1 + 1
		l6 = wv
		goto sd
	}
	mg = wv
	goto bi
cJ:
	rN = 156
	*(*int32)(unsafe.Add(a, uint32(l))) = rN
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if rO != 48 {
		goto bj
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if D3|32 != 120 {
		goto bj
	}
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(D4)+uint32(_consts[83]))))
	if D5&8 == 0 {
		goto bj
	}
	iZ = x + 3
	l5 = 3
se:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+uint32(_consts[83]))))
	if D6&8 == 0 {
		goto sf
	}
sg:
	iZ = iZ + 1
	l5 = l5 + 1
	goto se
rM:
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if 245 < uint32((D2-58)&255) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 142
	goto j
sh:
	rL = rF
	l3 = 1
si:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rL == cg {
		goto sj
	}
	wu = l3
sk:
	l4 = wu + 1
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(l4)))))
	if rM != 0 {
		rL = rM
		l3 = l4
		goto si
	}
	eG = l4
	goto aS
rL:
	*(*int32)(unsafe.Add(a, uint32(l))) = 115
	goto j
rK:
	*(*int32)(unsafe.Add(a, uint32(l))) = 103
	goto j
rJ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25
	goto j
rw:
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if D0 != 124 {
		goto sl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 112
	goto G
rB:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if DZ != 61 {
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto G
rz:
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	switch DY - 61 {
	case 0:
		goto sn
	case 1:
		goto so
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 55
	goto j
ry:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	switch DX - 60 {
	case 0:
		goto sp
	case 1:
		goto sq
	case 2:
		goto sr
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 57
	goto j
rA:
	*(*int32)(unsafe.Add(a, uint32(l))) = 54
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if DW == 61 {
		goto ss
	}
	wt = 1
st:
	K = wt
	goto u
rI:
	*(*int32)(unsafe.Add(a, uint32(l))) = 111
	goto j
rC:
	DU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if DU != 42 {
		goto cK
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if rI == 0 {
		goto cK
	}
	dp = x + 3
	rJ = rI
	eB = 3
su:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rJ == 42 {
		goto sv
	}
sw:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if rK == 0 {
		ws = eB
		goto cN
	}
	dp = dp + 1
	rJ = rK
	eB = eB + 1
	goto su
rH:
	*(*int32)(unsafe.Add(a, uint32(l))) = 109
	goto j
rG:
	*(*int32)(unsafe.Add(a, uint32(l))) = 107
	goto j
rF:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto j
rE:
	*(*int32)(unsafe.Add(a, uint32(l))) = 23
	goto j
rD:
	*(*int32)(unsafe.Add(a, uint32(l))) = 22
	goto j
rx:
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	rH = DR - 45
	if rH != 0 {
		goto sx
	}
	iY = x + 2
	l2 = 2
sy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	switch DS {
	case 0, 10:
		goto sz
	default:
	}
	iY = iY + 1
	l2 = l2 + 1
	goto sy
rt:
	iX = x + 1
	wp = eA
sA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wq = wp + 1
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	rG = 1
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(DP)+uint32(_consts[83]))))
	if DQ&rG != 0 {
		iX = iX + rG
		wp = wq
		goto sA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 184
	bi = wq
	goto ab
ru:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if rF != 0 {
		goto sh
	}
	eG = 1
	goto aS
rv:
	if cg != 93 {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	K = 1
	goto u
sB:
	*(*int32)(unsafe.Add(a, uint32(l))) = 108
	goto j
sC:
	*(*int32)(unsafe.Add(a, uint32(l))) = 113
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if DT == 62 {
		goto sD
	}
	wr = 2
sE:
	K = wr
	goto u
sx:
	if rH == 17 {
		goto sC
	}
	goto sB
sz:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	bi = l2
	goto ab
sD:
	wr = 3
	goto sE
cN:
	*(*int32)(unsafe.Add(a, uint32(l))) = 185
	bi = ws
	goto ab
sF:
	ws = eB + 1
	goto cN
sv:
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if DV == 47 {
		goto sF
	}
	goto sw
ss:
	wt = 2
	goto st
sp:
	*(*int32)(unsafe.Add(a, uint32(l))) = 105
	goto G
sr:
	*(*int32)(unsafe.Add(a, uint32(l))) = 53
	goto G
sq:
	*(*int32)(unsafe.Add(a, uint32(l))) = 56
	goto G
so:
	*(*int32)(unsafe.Add(a, uint32(l))) = 106
	goto G
sn:
	*(*int32)(unsafe.Add(a, uint32(l))) = 58
	goto G
sm:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	goto j
sl:
	*(*int32)(unsafe.Add(a, uint32(l))) = 104
	goto j
sG:
	if cg == 39 {
		goto sH
	}
	mg = eC
	goto bi
sj:
	eC = l3 + 1
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(eC)))))
	if D1 != cg {
		goto sG
	}
	wu = eC
	goto sk
sH:
	*(*int32)(unsafe.Add(a, uint32(l))) = 118
	bi = eC
	goto ab
sf:
	if i0 != 95 {
		cl = i0
		aB = l5
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 183
	goto sg
r5:
	wB = 1
	goto sa
r7:
	wA = az
	l8 = bf + 1
	goto r9
r8:
	i4 = x + base.I32_wrap_i64(az) + 1
	l7 = az + 1
sI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	if dq == 0 {
		goto sJ
	}
	wy = l7 + 1
	if dq != 41 {
		goto sK
	}
sL:
	if dq == 41 {
		bh = wy
		goto aw
	}
sJ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 186
	K = l7
	goto u
sK:
	rS = 1
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[83]))))
	if D9&rS == 0 {
		i4 = i4 + rS
		l7 = wy
		goto sI
	}
	goto sL
r3:
	aA = W + 1
	goto aa
cO:
	El = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(l))) = El
	goto cL
r4:
	rX = rW
sM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = rX & 255
	FT = int64(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[86]))))
	if W != FT {
		goto aT
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[87]))))
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[88]))))
	if rV&223 != Eg {
		goto aT
	}
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[89]))))
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if Eh != Ei&223 {
		goto aT
	}
	if W < 3 {
		goto cO
	}
	i7 = x + 2
	i8 = i6 + 24995810
	wD = W - 2
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if Ej != Ek&223 {
		goto aT
	}
	rY = 1
	wE = wD - 1
	if base.B2i32(wE == 0) == 0 {
		i7 = i7 + rY
		i8 = i8 + rY
		wD = wE
		goto sN
	}
	goto cO
aT:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[90]))))
	if rZ != 0 {
		rX = rZ
		goto sM
	}
	goto cL
rX:
	wG = 1
	if eE&wG == 0 {
		wH = eE
		wI = wG
		goto r1
	}
	goto rY
r0:
	ja = ja + 1
	mb = mb + 1
	goto rZ
cP:
	if ck|32 != 101 {
		cl = ck
		aB = bg
		goto ax
	}
	sa = x + r8
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa+1))))
	if uint32((sb-58)&255) <= 245 {
		goto sO
	}
sP:
	if r9 == 156 {
		goto sQ
	}
sR:
	jj = base.I32_wrap_i64(bg) + x + 2
	mf = bg + 2
sS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if uint32((jk-58)&255) <= 245 {
		goto sT
	}
sU:
	jj = jj + 1
	mf = mf + 1
	goto sS
cQ:
	cj = r5
	je = ci
	jg = 154
	md = eF
	jd = cj
	r6 = je
	jf = jg
	mc = md
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jd == 0 {
		goto sV
	}
	jh = base.I32_wrap_i64(mc)
	wL = mc
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = jh + 1
	me = wL + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh+(x+1)))))
	if 245 < uint32((ji-58)&255) {
		jh = r7
		wL = me
		goto sW
	}
	if ji != 95 {
		r8 = r7
		ck = ji
		r9 = r6
		bg = me
		goto cP
	}
	cj = 0
	jg = 183
	md = me
	jd = cj
	jf = jg
	mc = md
	goto cR
sX:
	r5 = 1
	goto cQ
rT:
	if ch == 95 {
		r3 = 183
		*(*int32)(unsafe.Add(a, uint32(l))) = r3
		r4 = r3
		goto rU
	}
	if ch != 46 {
		r8 = ds
		ck = ch
		r9 = ci
		bg = eF
		goto cP
	}
	if ci != 156 {
		goto sX
	}
	r5 = 0
	goto cQ
sV:
	*(*int32)(unsafe.Add(a, uint32(l))) = jf
	cj = 1
	je = jf
	jd = cj
	r6 = je
	goto cR
sO:
	switch sb - 43 {
	case 0, 2:
	default:
		cl = ck
		aB = bg
		goto ax
	}
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(sa+2))))
	if uint32((Et-58)&255) < 246 {
		cl = ck
		aB = bg
		goto ax
	}
	goto sP
sQ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 154
	goto sR
sT:
	if jk == 95 {
		*(*int32)(unsafe.Add(a, uint32(l))) = 183
		goto sU
	}
	cl = jk
	aB = mf
	goto ax
rP:
	jn = sc
	dt = 1
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = jn + rE
	n = z + 12
	eH = 0
	cC = 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[82]))))
	switch Ex {
	case 0:
		goto sZ
	case 1:
		goto s0
	case 2, 27:
		aD = cC
		goto ac
	case 3:
		goto cS
	case 4, 5:
		goto s1
	case 6:
		goto s2
	case 7:
		goto s3
	case 8:
		goto s4
	case 9:
		goto s5
	case 10:
		goto s6
	case 11:
		goto s7
	case 12:
		goto s8
	case 13:
		goto s9
	case 14:
		goto ta
	case 15:
		goto tb
	case 16:
		goto tc
	case 17:
		goto td
	case 18:
		goto te
	case 19:
		goto tf
	case 20:
		goto tg
	case 21:
		goto th
	case 22:
		goto ti
	case 23:
		goto tj
	case 24:
		goto tk
	case 25:
		goto tl
	case 26:
		goto tm
	default:
	case 29:
		goto tn
	case 30:
		goto to
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
k:
	bl = 1
ay:
	L = bl
v:
	jN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch jN - 22 {
	case 0:
		goto tp
	case 1:
		goto tq
	default:
	}
	if jN == 186 {
		goto w
	}
	jO = jN
	dy = dt
cT:
	if 0 < dy {
		jn = jn + base.I32_wrap_i64(L)
		dt = dy
		goto sY
	}
	sL = jO
	goto rQ
H:
	L = 2
	goto v
ad:
	L = bm
	goto v
bk:
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	bm = mv
	goto ad
aU:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	bm = eN
	goto ad
az:
	Fd = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[83]))))
	if Fd&70 == 0 {
		bl = aE
		goto ay
	}
	jM = base.I32_wrap_i64(aE) + y + 1
	xb = aE
tr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	xc = xb + 1
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(Fe)+uint32(_consts[83]))))
	if Ff&70 != 0 {
		jM = jM + 1
		xb = xc
		goto tr
	}
	bl = xc
	goto ay
bl:
	dx = 0
	cn = sm
	co = sl
	eM = eH
ts:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cn-58)&255) <= 245 {
		goto tt
	}
	sC = co
tu:
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(dx+(y+1)))))
	dx = dx + 1
	cn = Fb
	co = sC
	eM = eM + 1
	goto ts
ac:
	jD = y + base.I32_wrap_i64(aD)
	w8 = aD - 1
tv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w9 = w8 + 1
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(E9)+uint32(_consts[83]))))
	if Fa&70 != 0 {
		jD = jD + 1
		w8 = w9
		goto tv
	}
	mv = w9
	goto bk
cU:
	*(*int32)(unsafe.Add(a, uint32(n))) = 110
	goto k
tn:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	L = 0
	goto v
to:
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if E7 != 187 {
		aD = cC
		goto ac
	}
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if E8 != 191 {
		aD = cC
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 184
	L = 3
	goto v
sZ:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if E5 != 39 {
		aD = cC
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 155
	sy = y + 1
	w4 = 1
tw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = w4 + 1
	jA = sy + 1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(sz)+uint32(_consts[83]))))
	if E6&8 != 0 {
		sy = jA
		w4 = eL
		goto tw
	}
	if sz == 39 {
		goto tx
	}
ty:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	jB = jA
	mq = eL
tz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	sA = 0
	if base.B2i32(jC == sA)|base.B2i32(jC == 39) == sA {
		goto tA
	}
	w6 = mq
	w7 = base.I64_extend_i32_u(base.B2i32(jC != 0))
tB:
	L = w7 + w6
	goto v
s0:
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(EU)+uint32(_consts[82]))))
	if 2 < uint32(EV) {
		aD = cC
		goto ac
	}
	jw = y + 2
	w1 = 1
tC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = w1 + 1
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+uint32(_consts[82]))))
	if uint32(EW) < 3 {
		jw = jw + 1
		w1 = X
		goto tC
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+uint32(_consts[83]))))
	if EX&70 != 0 {
		goto tD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(X)-1))))
	FU = int64(*(*uint8)(unsafe.Add(a, uint32(EY)+uint32(_consts[70]))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	FV = int64(*(*uint8)(unsafe.Add(a, uint32(st)+uint32(_consts[70]))))
	FW = base.I64_rem_s(FU*3^FV<<2^X, int64(127))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(FW))+uint32(_consts[84]))))
	if su != 0 {
		goto tE
	}
cV:
	L = X
	goto v
s1:
	*(*int32)(unsafe.Add(a, uint32(n))) = 157
	so = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if so == 0 {
		goto tF
	}
	sp = so
	aC = 1
	bj = eH
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = sp & 255
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[83]))))
	if ER&70 != 0 {
		goto tH
	}
	if base.B2i32(ju != 40)|base.B2i32(bj <= 0) == 0 {
		goto tI
	}
	if ju != 58 {
		eK = aC
		mp = bj
		goto cW
	}
	wY = aC + 1
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(wY)))))
	if ET != 58 {
		eK = aC
		mp = bj
		goto cW
	}
	wZ = wY
	mn = bj
tJ:
	mo = wZ + 1
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(mo)))))
	if sr != 0 {
		sp = sr
		aC = mo
		bj = mn
		goto tG
	}
	eK = mo
	mp = mn
cW:
	if mp != 0 {
		bl = eK
		goto ay
	}
	w0 = eK
tK:
	eN = w0
	goto aU
s2:
	*(*int32)(unsafe.Add(a, uint32(n))) = 157
	jt = y + 1
	wV = eH
tL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wW = wV + 1
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	if 246 <= uint32((EQ-58)&255) {
		jt = jt + 1
		wV = wW
		goto tL
	}
	bl = wW
	goto ay
tM:
	js = y + 1
	ml = 1
tN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if sn == 0 {
		eN = ml
		goto aU
	}
	wU = ml + 1
	if sn != 93 {
		js = js + 1
		ml = wU
		goto tN
	}
	mv = wU
	goto bk
cS:
	sl = 156
	*(*int32)(unsafe.Add(a, uint32(n))) = sl
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if sm != 48 {
		goto bl
	}
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EM|32 != 120 {
		goto bl
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(EN)+uint32(_consts[83]))))
	if EO&8 == 0 {
		goto bl
	}
	jq = y + 3
	mk = 3
tO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+uint32(_consts[83]))))
	if EP&8 == 0 {
		goto tP
	}
tQ:
	jq = jq + 1
	mk = mk + 1
	goto tO
tm:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if 245 < uint32((EL-58)&255) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 142
	goto k
tR:
	sj = sd
	mi = 1
tS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sj == cm {
		goto tT
	}
	wT = mi
tU:
	mj = wT + 1
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(mj)))))
	if sk != 0 {
		sj = sk
		mi = mj
		goto tS
	}
	eN = mj
	goto aU
tl:
	*(*int32)(unsafe.Add(a, uint32(n))) = 115
	goto k
tk:
	*(*int32)(unsafe.Add(a, uint32(n))) = 103
	goto k
tj:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25
	goto k
s6:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EJ != 124 {
		goto tV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 112
	goto H
tb:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EI != 61 {
		goto tW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 53
	goto H
s9:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch EH - 61 {
	case 0:
		goto tX
	case 1:
		goto tY
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 55
	goto k
s8:
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch EG - 60 {
	case 0:
		goto tZ
	case 1:
		goto t0
	case 2:
		goto t1
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 57
	goto k
ta:
	*(*int32)(unsafe.Add(a, uint32(n))) = 54
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if EF == 61 {
		goto t2
	}
	wS = 1
t3:
	L = wS
	goto v
ti:
	*(*int32)(unsafe.Add(a, uint32(n))) = 111
	goto k
tc:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ED != 42 {
		goto cU
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if sg == 0 {
		goto cU
	}
	du = y + 3
	sh = sg
	eI = 3
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sh == 42 {
		goto t5
	}
t6:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if si == 0 {
		wR = eI
		goto cX
	}
	du = du + 1
	sh = si
	eI = eI + 1
	goto t4
th:
	*(*int32)(unsafe.Add(a, uint32(n))) = 109
	goto k
tg:
	*(*int32)(unsafe.Add(a, uint32(n))) = 107
	goto k
tf:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto k
te:
	*(*int32)(unsafe.Add(a, uint32(n))) = 23
	goto k
td:
	*(*int32)(unsafe.Add(a, uint32(n))) = 22
	goto k
s7:
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	sf = EA - 45
	if sf != 0 {
		goto t7
	}
	jp = y + 2
	mh = 2
t8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	switch EB {
	case 0, 10:
		goto t9
	default:
	}
	jp = jp + 1
	mh = mh + 1
	goto t8
s3:
	jo = y + 1
	wO = eH
ua:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wP = wO + 1
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	se = 1
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(Ey)+uint32(_consts[83]))))
	if Ez&se != 0 {
		jo = jo + se
		wO = wP
		goto ua
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 184
	bm = wP
	goto ad
s4:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if sd != 0 {
		goto tR
	}
	eN = 1
	goto aU
s5:
	if cm != 93 {
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	L = 1
	goto v
ub:
	*(*int32)(unsafe.Add(a, uint32(n))) = 108
	goto k
uc:
	*(*int32)(unsafe.Add(a, uint32(n))) = 113
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if EC == 62 {
		goto ud
	}
	wQ = 2
ue:
	L = wQ
	goto v
t7:
	if sf == 17 {
		goto uc
	}
	goto ub
t9:
	*(*int32)(unsafe.Add(a, uint32(n))) = 185
	bm = mh
	goto ad
ud:
	wQ = 3
	goto ue
cX:
	*(*int32)(unsafe.Add(a, uint32(n))) = 185
	bm = wR
	goto ad
uf:
	wR = eI + 1
	goto cX
t5:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if EE == 47 {
		goto uf
	}
	goto t6
t2:
	wS = 2
	goto t3
tZ:
	*(*int32)(unsafe.Add(a, uint32(n))) = 105
	goto H
t1:
	*(*int32)(unsafe.Add(a, uint32(n))) = 53
	goto H
t0:
	*(*int32)(unsafe.Add(a, uint32(n))) = 56
	goto H
tY:
	*(*int32)(unsafe.Add(a, uint32(n))) = 106
	goto H
tX:
	*(*int32)(unsafe.Add(a, uint32(n))) = 58
	goto H
tW:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	goto k
tV:
	*(*int32)(unsafe.Add(a, uint32(n))) = 104
	goto k
ug:
	if cm == 39 {
		goto uh
	}
	mv = eJ
	goto bk
tT:
	eJ = mi + 1
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(eJ)))))
	if EK != cm {
		goto ug
	}
	wT = eJ
	goto tU
uh:
	*(*int32)(unsafe.Add(a, uint32(n))) = 118
	bm = eJ
	goto ad
tP:
	if jr != 95 {
		cr = jr
		aE = mk
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 183
	goto tQ
tF:
	w0 = 1
	goto tK
tH:
	wZ = aC
	mn = bj + 1
	goto tJ
tI:
	jv = y + base.I32_wrap_i64(aC) + 1
	mm = aC + 1
ui:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	if dv == 0 {
		goto uj
	}
	wX = mm + 1
	if dv != 41 {
		goto uk
	}
ul:
	if dv == 41 {
		bl = wX
		goto ay
	}
uj:
	*(*int32)(unsafe.Add(a, uint32(n))) = 186
	L = mm
	goto v
uk:
	sq = 1
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[83]))))
	if ES&sq == 0 {
		jv = jv + sq
		mm = wX
		goto ui
	}
	goto ul
tD:
	aD = X + 1
	goto ac
cY:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[85]))))
	*(*int32)(unsafe.Add(a, uint32(n))) = E4
	goto cV
tE:
	sv = su
um:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = sv & 255
	FX = int64(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[86]))))
	if X != FX {
		goto aV
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1)+uint32(_consts[87]))))
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[88]))))
	if st&223 != EZ {
		goto aV
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[89]))))
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if E0 != E1&223 {
		goto aV
	}
	if X < 3 {
		goto cY
	}
	jy = y + 2
	jz = jx + 24995810
	w2 = X - 2
un:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if E2 != E3&223 {
		goto aV
	}
	sw = 1
	w3 = w2 - 1
	if base.B2i32(w3 == 0) == 0 {
		jy = jy + sw
		jz = jz + sw
		w2 = w3
		goto un
	}
	goto cY
aV:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[90]))))
	if sx != 0 {
		sv = sx
		goto um
	}
	goto cV
tx:
	w5 = 1
	if eL&w5 == 0 {
		w6 = eL
		w7 = w5
		goto tB
	}
	goto ty
tA:
	jB = jB + 1
	mq = mq + 1
	goto tz
cZ:
	if cq|32 != 101 {
		cr = cq
		aE = bk
		goto az
	}
	sI = y + sG
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+1))))
	if uint32((sJ-58)&255) <= 245 {
		goto uo
	}
up:
	if sH == 156 {
		goto uq
	}
ur:
	jK = base.I32_wrap_i64(bk) + y + 2
	mu = bk + 2
us:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if uint32((jL-58)&255) <= 245 {
		goto ut
	}
uu:
	jK = jK + 1
	mu = mu + 1
	goto us
c0:
	cp = sD
	jF = co
	jH = 154
	ms = eM
	jE = cp
	sE = jF
	jG = jH
	mr = ms
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jE == 0 {
		goto uv
	}
	jI = base.I32_wrap_i64(mr)
	xa = mr
uw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = jI + 1
	mt = xa + 1
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI+(y+1)))))
	if 245 < uint32((jJ-58)&255) {
		jI = sF
		xa = mt
		goto uw
	}
	if jJ != 95 {
		sG = sF
		cq = jJ
		sH = sE
		bk = mt
		goto cZ
	}
	cp = 0
	jH = 183
	ms = mt
	jE = cp
	jG = jH
	mr = ms
	goto c1
ux:
	sD = 1
	goto c0
tt:
	if cn == 95 {
		sB = 183
		*(*int32)(unsafe.Add(a, uint32(n))) = sB
		sC = sB
		goto tu
	}
	if cn != 46 {
		sG = dx
		cq = cn
		sH = co
		bk = eM
		goto cZ
	}
	if co != 156 {
		goto ux
	}
	sD = 0
	goto c0
uv:
	*(*int32)(unsafe.Add(a, uint32(n))) = jG
	cp = 1
	jF = jG
	jE = cp
	sE = jF
	goto c1
uo:
	switch sJ - 43 {
	case 0, 2:
	default:
		cr = cq
		aE = bk
		goto az
	}
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(sI+2))))
	if uint32((Fc-58)&255) < 246 {
		cr = cq
		aE = bk
		goto az
	}
	goto up
uq:
	*(*int32)(unsafe.Add(a, uint32(n))) = 154
	goto ur
ut:
	if jL == 95 {
		*(*int32)(unsafe.Add(a, uint32(n))) = 183
		goto uu
	}
	cr = jL
	aE = mu
	goto az
tq:
	sK = 22
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = sK
	jO = sK
	dy = dt - 1
	goto cT
tp:
	jO = 22
	dy = dt + 1
	goto cT
}
func Fn14992(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, u, v, W, X, Y, Z, c, aa, ab, ac, ad, w, ae int32
	var x, af, y, z, A, ag, k, ah, ai, B, aj, C, ak, al, am, g int32
	var D, an, l, i, p, ao, E, ap, F, aq, G, ar, as, n, at, au int32
	var e, av, aw, ax, q, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var H, I, aJ, J, aK, aL, aM, aN, aO, aP, r, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, t, a1, a2, a3 int32
	var a4, K, a5, a6, L, a7, N, a8, f, h, O, P, j, o, Q, a9 int64
	var s, R, S, ba, bb, T int64
	_, _, _, _ = aC, aE, aU, aW
	U = m.G0
	d = U - 128
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(v)+16)))
	if 0 <= W {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = Z
k:
	if c != 0 {
		goto l
	}
	if u&16 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn14059(m, l0, 8389137, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = 74
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	a3 = a2 | 2048
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(a3)
e:
	m.G0 = d + 128
	m.StepsLeft = b
	return
f:
	if u&16 != 0 {
		goto n
	}
	H = base.I32_wrap_i64(R)
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn14059(m, l0, I, H, 1, -1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aN != 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb - 1
b:
	if e == c {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aO != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = aP - 8
	T = *(*int64)(unsafe.Add(a, uint32(r)))
	if 2 <= uint64(T) {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[71]))
	if aQ != 0 {
		goto q
	}
r:
	aY = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 26
	goto d
h:
	an = 123
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	N = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if 2 <= uint64(a8) {
		goto s
	}
	s = N
t:
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(at+base.I32_wrap_i64(s)))) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = s
	e = g
	R = s
	goto f
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7 - 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = d
	D = am
	goto h
j:
	m.StepsLeft = b - 1
	X = Fn14082(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		c = X
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(a4) <= uint64(K+2) {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = 125
	*(*uint16)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(K)))) = uint16(ac)
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 + 2
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ad != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	L = a6 - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af == 123 {
		e = c
		R = L
		goto f
	}
	if l1 != 0 {
		g = c
		D = x
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	y = d + 26
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ag + z
	if uint32(k) <= 99 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn14427(m, d, A, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ai == 0 {
		goto i
	}
	B = 0
	m.StepsLeft = b - 1
	Fn14456(m, d, B, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
u:
	m.StepsLeft = b - 1
	Fn14427(m, c, 8389356, 2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	w = 0
	m.StepsLeft = b - 1
	Fn14456(m, c, w, w)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
x:
	if k != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(k)
	goto i
y:
	base.MemoryCopy(m, y, A, k)
	goto z
m:
	C = 0
	m.StepsLeft = b - 1
	Fn14059(m, l0, 25019264, 1, C, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
s:
	l = 0
	f = N
	h = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(h)))))
	if p != 92 {
		goto B
	}
	E = base.I32_wrap_i64(f)
	ap = 92
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(ap)
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = h + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_wrap_i64(O)))))
	*(*uint8)(unsafe.Add(a, uint32(F+E+1))) = uint8(aq)
	n = l
	j = f + 2
	o = O
c:
	Q = o + 1
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if uint64(Q) < uint64(a9) {
		l = n
		f = j
		h = Q
		goto A
	}
	s = j
	goto t
C:
	if base.B2i32(p != 64)|l == 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(f)))) = uint8(p)
	n = l
	j = f + 1
	o = h
	goto c
B:
	if p != 34 {
		goto C
	}
	ao = 34
	*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(f)))) = uint8(ao)
	n = base.B2i32(l == 0)
	j = f + 1
	o = h
	goto c
D:
	G = 0
	P = h + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(P)))))
	if ar != 44 {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(f)-1))))
		n = G
		j = f - base.I64_extend_i32_u(base.B2i32(as == 44))
		o = h
		goto c
	}
	n = G
	j = f
	o = P
	goto c
n:
	m.StepsLeft = b - 1
	Fn14459(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l1 != 0 {
		goto E
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aI != 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba - 1
	goto b
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = ax - 8
	S = *(*int64)(unsafe.Add(a, uint32(q)))
	if 2 <= uint64(S) {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[71]))
	if ay != 0 {
		goto G
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(q))) = S - 1
	goto b
G:
	az = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 75669840
	aD = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = aD - aA
	aE = 75669876
	aF = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = aF - 1
	goto H
o:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aJ != 0 {
		goto I
	}
	J = 8582
J:
	m.StepsLeft = b - 1
	Fn14059(m, l0, I, H, 1, J)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(aL)
	goto b
I:
	J = -1
	goto J
p:
	*(*int64)(unsafe.Add(a, uint32(r))) = T - 1
	goto g
q:
	aR = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 75669840
	aV = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = aV - aS
	aW = 75669876
	aX = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = aX - 1
	goto r
}
func Fn15539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, Q, c, R, k, S, i, T, U, r, V, s, l, W, X, Y int32
	var t, Z, g, n, aa, ab, ac, o, ad, ae, u, af, ag, ah, ai, aj int32
	var v, ak, al, am, an, ao, w, ap, x, p, aq, ar, y, as, at, z int32
	var au, av, A, aw, B, ax, ay, az, aA, aB, C, aC, aD, aE, D, aF int32
	var E, aG, aH, aI, q, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, F int32
	var f, aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, H, a2, I, j, a3 int32
	var J, K, a4, a5, a6, a7, L, a8, a9, ba, N, bb, O, d, e, bc int32
	var bd, be, bf, bg int32
	var P, bh, bi int64
	h = 0
	Q = m.G0
	c = Q - 224
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+216)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+220)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+204)) = h
	if l5 == h {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(l5)))
	k = R
h:
	S = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	i = *(*int32)(unsafe.Add(b, uint32(S)+72))
	if i == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if s == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(s)+108))
	if x != 0 {
		goto k
	}
l:
	if k == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(b, uint32(k)))
	az = *(*int32)(unsafe.Add(b, uint32(i)))
	if az != 1172 {
		goto n
	}
	C = 1172
o:
	m.StepsLeft = a - 1
	aC = Fn17293(m, c+32, ay, C)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+8)))
	if aI&4 != 0 {
		goto q
	}
	q = -1
r:
	if l1 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	aK = Fn17271(m, aJ)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn15170(m, l1, aK, q, 0)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto e
	}
	d = 0
	e = 0
b:
	bc = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	Fn17013(m, bc, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+204))
	m.StepsLeft = a - 1
	Fn17013(m, d, be, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.G0 = c + 224
	m.StepsLeft = a
	return bg
g:
	k = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 217, r, r)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		d = 0
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	O = 0
	d = O
	e = O
	goto b
d:
	F = 0
	m.StepsLeft = a - 1
	f = Fn15118(m, l4, c+212, l0)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f <= 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	aY = Fn16522(m, l5, 0, c+204, aX, f)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+204))
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = I
	m.StepsLeft = a - 1
	j = Fn17007(m, I, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if j != 0 {
		goto u
	}
	K = 0
v:
	if K == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	a4 = Fn16522(m, l5, j, c+208, J, f)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+208))
	m.StepsLeft = a - 1
	Fn15082(m, l3, j, a9)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = 0
	bb = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	*(*int32)(unsafe.Add(b, uint32(l3)+12)) = N | bb&-16 | 8
	d = N
	e = f
	goto b
j:
	l = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	if l != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 217, t, t)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
A:
	g = c + 160
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = 128
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(b, uint32(g))) = 8769138
	n = c + 12
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = 0
	P = 0
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = P
	*(*int64)(unsafe.Add(b, uint32(n))) = P
	aa = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+196)) = aa
	bh = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+188)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(c)+12))
	*(*int64)(unsafe.Add(b, uint32(c)+180)) = bi
	m.StepsLeft = a - 1
	ab = Fn16723(m, l, g)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+176))
	if o == 0 {
		goto B
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 32
	m.StepsLeft = a - 1
	ag = Fn15167(m, c+220, c+12, o)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 786691, v, v)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
y:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if W&49648 != 0 {
		goto A
	}
	goto z
B:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 198, u, u)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
f:
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 32
	m.StepsLeft = a - 1
	al = Fn15167(m, c+216, c+12, o)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 786691, w, w)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = a - 1
	p = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l5, l0, l4, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if p == 1 {
		goto C
	}
	y = 0
	if p <= y {
		goto D
	}
	if p != 2 {
		goto d
	}
	goto l
C:
	ar = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = ar
	goto c
D:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 524294, z, z)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = 0
	e = y
	goto b
m:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, A, 8411325)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 217, B, B)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = 0
	e = A
	goto b
n:
	aA = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(b, uint32(aA)))
	C = aB
	goto o
p:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, D, 8411325)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 198, E, E)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = 0
	e = D
	goto b
q:
	q = 5
	goto r
e:
	if l2 == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	aP = Fn17271(m, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aR = Fn15170(m, l2, aP, q, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto d
	}
	d = 0
	e = 0
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 786691, G, G)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = F
	e = 0
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 524294, H, H)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = F
	e = f
	goto b
u:
	K = J
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	d = j
	e = f
	goto b
x:
	*(*int32)(unsafe.Add(b, uint32(c)+208)) = 0
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8411325)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 524294, L, L)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = j
	e = f
	goto b
}
func Fn15834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, d, g, A, ec, ed, bG, ee, e, R, S, ef, eg, s, t, k int32
	var aE, aF, bH, bI, B, C, bJ, bK, aG, bL, bM, aH, bN, bO, bP, bQ int32
	var bR, aI, eh, bS, bT, aJ, bU, aK, bV, bW, bX, bY, bZ, T, b0, ei int32
	var U, b1, b2, aL, aM, V, b3, b4, ej, W, b5, b6, ek, X, b7, b8 int32
	var b9, ca, D, cb, el, Y, cc, aN, aO, Z, cd, ce, em, aa, cf, cg int32
	var en, ab, ch, ci, cj, E, aP, eo, ep, eq, aQ, ck, er, f, ac, ad int32
	var es, et, u, v, l, aR, aS, cl, cm, F, G, cn, co, aT, cp, cq int32
	var aU, cr, cs, ct, cu, cv, aV, eu, cw, cx, aW, cy, aX, cz, cA, cB int32
	var cC, cD, ae, cE, ev, af, cF, cG, aY, aZ, ag, cH, cI, ew, ah, cJ int32
	var cK, ex, ai, cL, cM, cN, cO, H, cP, ey, aj, cQ, a0, a1, ak, cR int32
	var cS, ez, al, cT, cU, eA, am, cV, cW, cX, I, an, cY, eB, eC, eD int32
	var eE, h, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, c, cZ int32
	var c0, c1, c2, c3, c4, a2, n, o, p, c5, a3, c6, c7, c8, c9, da int32
	var db, a4, a5, dc, a6, dd, a7, de, a8, df, a9, dg, J, ba, bb, bc int32
	var bd, q, dh, di, dj, dk, dl, dm, be, dn, ao, ap, aq, bf, do, dp int32
	var dq, dr, bg, ds, dt, du, dv, dw, bh, dx, bi, w, x, y, dy, K int32
	var bj, bk, bl, bm, bn, bo, L, N, dz, ar, bp, dA, dB, O, as, at int32
	var au, av, bq, br, dC, dD, dE, bs, bt, dF, eR, eS, i, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, dG, e5, aw, bu, e6, dH, bv int32
	var P, bw int32
	var ax, e7, bx, Q, dI, e8, z, dJ, r, e9, by, j, dK, fa, bz, dL int64
	var dM, dN, ay, fb, dO, az, fc, bA, dP, dQ, aA, fd, dR, aB, fe, dS int64
	var ff, bB, dT, dU, fg, dV, fh, dW, fi, dX, fj, bC, dY, fk, fl, dZ int64
	var fm, fn, aC, d0, fo, fp, d1, fq, fr, d2, bD, d3, fs, ft, d4, bE int64
	var d5, fu, fv, d6, fw, fx, aD, d7, fy, fz, d8, fA, fB, d9, ea, bF int64
	_ = ed
	eb = m.G0
	d = eb - 96
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(ec != 0) == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	eo = Fn15355(m, l0, l1, 58535004, l3)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	P = eo
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return P
p:
	eq = 58535004
	aQ = 0
	if l1 != 0 {
		goto q
	}
	ck = aQ
r:
	if ck == 0 {
		goto s
	}
	er = m.G0
	f = er - 16
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, _consts[91]))
	es = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if es&4 == 0 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(a, _consts[93]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto v
	}
	l = v
w:
	if l <= 0 {
		ae = aQ
		goto x
	}
	aR = ad
	aS = ac
	cl = l
	cm = aQ
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	cn = F ^ G
	co = 31
	aT = (F - G ^ G | cn ^ F) >> (uint(co) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	cp = -1
	cq = aT ^ cp
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cq
	aU = (G ^ (F ^ (G - F) | cn)) >> (uint(co) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aU
	cr = aU ^ cp
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cr
	cs = 1
	ct = cr&(aT|cm&cq) | aU&cs
	cu = 4
	cv = cl - cs
	if cv != 0 {
		aR = aR + cu
		aS = aS + cu
		cl = cv
		cm = ct
		goto y
	}
	ae = ct
x:
	if u <= v {
		H = ae
		goto e
	}
	cE = u - l
	if cE&1 != 0 {
		goto z
	}
	aY = ae
	aZ = l
A:
	if cE == 1 {
		H = aY
		goto e
	}
	ag = ad + aZ<<2
	cH = u - aZ
	cI = aY
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ew != 0 {
		goto C
	}
	ah = -1
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	cJ = -1
	cK = ah ^ cJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cK
	ex = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ex != 0 {
		goto E
	}
	ai = cJ
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	cL = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cL
	cM = 1
	cN = cL&cM | ai&(cK&cM|cI&ah)
	cO = cH - 2
	if cO != 0 {
		ag = ag + 8
		cH = cO
		cI = cN
		goto B
	}
	H = cN
e:
	if v <= u {
		I = H
		goto c
	}
	cP = v - l
	if cP&1 != 0 {
		goto G
	}
	a0 = l
	a1 = H
H:
	if cP == 1 {
		I = a1
		goto c
	}
	ak = ac + a0<<2
	cR = v - a0
	cS = a1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ez != 0 {
		goto J
	}
	al = -1
K:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	cT = -1
	cU = al ^ cT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cU
	eA = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if eA != 0 {
		goto L
	}
	am = cT
M:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	cV = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cV
	cW = cV | am&(cU|cS&al)
	cX = cR - 2
	if cX != 0 {
		ak = ak + 8
		cR = cX
		cS = cW
		goto I
	}
	I = cW
c:
	an = I
f:
	if an == 0 {
		goto N
	}
	if 0 < an {
		goto O
	}
	if l0 != l1 {
		goto P
	}
	c = g
Q:
	if 13 <= A {
		goto R
	}
S:
	c1 = 12
	if A <= c1 {
		goto T
	}
	c2 = A
U:
	c3 = c2 << 2
	c4 = 96 - c3
	if c4 == 0 {
		goto g
	}
	base.MemoryFill(m, c3+d, int32(0), c4)
g:
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(d)+80)))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+48)))
	bx = ax + e7
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(d)+84)))
	dI = bx + Q
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+92)))
	dJ = dI + e8 - z
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(dJ)
	r = int64(*(*uint32)(unsafe.Add(a, uint32(d)+88)))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(d)+52)))
	j = 32
	dK = r + (e9 + (z + by - bx) + dJ>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(dK)
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	dL = z + bz
	dM = by + Q
	dN = fa + (dL - dM) + dK>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(dN)
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(d)+60)))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dO = ay + (fb + (dI - (bz + (r + z)))) + dN>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(dO)
	az = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bA = 1
	dP = z << (uint(bA) % 64)
	dQ = az + (fc + (r + (by + (bx + Q<<(uint(bA)%64) - dP)) - ay)) + dO>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(dQ)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(d)+68)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	dR = aA + (fd + (dL + dM + r<<(uint(bA)%64) - az)) + dQ>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(dR)
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+72)))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	dS = aB + (fe + (ay + (r + bz + dP) - aA)) + dR>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(dS)
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(d)+76)))
	dT = z + bB
	dU = ff + (az + (ay + dT) - aB) + dS>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(dU)
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	dV = fg + (aA + (az + ax) - bB) + dU>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(dV)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	dW = fh + (aB + (aA + Q - ax)) + dV>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(dW)
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	dX = fi + (bB + (r + aB - Q)) + dW>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(dX)
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	bC = fj + (dT + ax - r) + dX>>(uint(j)%64)
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(bC)
	a2 = base.I32_wrap_i64(int64(uint64(bC) >> (uint(j) % 64)))
	if 0 < a2 {
		goto V
	}
	if 0 <= bC {
		bs = 1
		bt = 9224
		goto h
	}
	w = c
	x = c
	y = (a2^-1)*48 + 25055760
	dy = 12
	dY = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	dZ = fk + (dY + fl)
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(dZ)
	K = 4
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(y+K))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(x+K))))
	aC = 32
	d0 = fm + fn + int64(uint64(dZ)>>(uint(aC)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+K))) = uint32(d0)
	bj = 8
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(y+bj))))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(x+bj))))
	d1 = fo + fp + int64(uint64(d0)>>(uint(aC)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bj))) = uint32(d1)
	bk = 12
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(y+bk))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(x+bk))))
	d2 = fq + fr + int64(uint64(d1)>>(uint(aC)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bk))) = uint32(d2)
	bD = int64(uint64(d2) >> (uint(aC) % 64))
	bl = 16
	bm = w + bl
	bn = y + bl
	bo = x + bl
	L = dy - K
	if uint32(K) <= uint32(L) {
		w = bm
		x = bo
		y = bn
		dy = L
		dY = bD
		goto W
	}
	if L == 0 {
		bF = bD
		goto i
	}
	d3 = bD
	N = 0
	dz = L
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bn+N))))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(bo+N))))
	d4 = fs + (d3 + ft)
	*(*uint32)(unsafe.Add(a, uint32(bm+N))) = uint32(d4)
	bE = int64(uint64(d4) >> 32)
	ar = N + 4
	bp = dz - 1
	if bp != 0 {
		d3 = bE
		N = ar
		dz = bp
		goto X
	}
	if uint32(L) < 4 {
		bF = bE
		goto i
	}
	dA = 0
	dB = dA
	d5 = bE
	O = dA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = O + (bm + ar)
	at = O + (bn + ar)
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	au = O + (bo + ar)
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	d6 = fu + (d5 + fv)
	*(*uint32)(unsafe.Add(a, uint32(as))) = uint32(d6)
	av = 4
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(at+av))))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(au+av))))
	aD = 32
	d7 = fw + (fx + int64(uint64(d6)>>(uint(aD)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+av))) = uint32(d7)
	bq = 8
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(at+bq))))
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(au+bq))))
	d8 = fy + (fz + int64(uint64(d7)>>(uint(aD)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+bq))) = uint32(d8)
	br = 12
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(at+br))))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(au+br))))
	d9 = fA + (fB + int64(uint64(d8)>>(uint(aD)%64)))
	*(*uint32)(unsafe.Add(a, uint32(as+br))) = uint32(d9)
	ea = int64(uint64(d9) >> (uint(aD) % 64))
	dC = dB + av
	if bp != dC {
		dB = dC
		d5 = ea
		O = O + 16
		goto Y
	}
	bF = ea
i:
	dD = base.I32_wrap_i64(bF)
	if dD != 0 {
		goto Z
	}
	dE = 9225
aa:
	bs = dD
	bt = dE
h:
	if bs != 0 {
		goto ab
	}
	dF = d
ac:
	m.StepsLeft = b - 1
	eR = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, 25055760, 12)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto ad
	}
	i = d
ae:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e4
	dG = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = dG
	bu = e5 + 48 - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if e6 != 0 {
		bv = aw
		goto ag
	}
	dH = 1
	if dH < aw {
		aw = aw - dH
		bu = bu - 4
		goto af
	}
	bv = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	if bv == 0 {
		goto ah
	}
j:
	P = 1
	goto b
n:
	ed = 58535104
	bG = 0
	if l1 == 0 {
		goto ai
	}
	ee = m.G0
	e = ee - 16
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ef&4 == 0 {
		goto aj
	}
ak:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	if s < t {
		goto al
	}
	k = t
am:
	if k <= 0 {
		T = bG
		goto an
	}
	aE = S
	aF = R
	bH = k
	bI = bG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aE)))
	C = *(*int32)(unsafe.Add(a, uint32(aF)))
	bJ = B ^ C
	bK = 31
	aG = (B - C ^ C | bJ ^ B) >> (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG
	bL = -1
	bM = aG ^ bL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bM
	aH = (C ^ (B ^ (C - B) | bJ)) >> (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	bN = aH ^ bL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN
	bO = 1
	bP = bN&(aG|bI&bM) | aH&bO
	bQ = 4
	bR = bH - bO
	if bR != 0 {
		aE = aE + bQ
		aF = aF + bQ
		bH = bR
		bI = bP
		goto ao
	}
	T = bP
an:
	if s <= t {
		D = T
		goto k
	}
	b0 = s - k
	if b0&1 != 0 {
		goto ap
	}
	aL = T
	aM = k
aq:
	if b0 == 1 {
		D = aL
		goto k
	}
	V = S + aM<<2
	b3 = s - aM
	b4 = aL
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(V)))
	if ej != 0 {
		goto as
	}
	W = -1
at:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	b5 = -1
	b6 = W ^ b5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b6
	ek = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ek != 0 {
		goto au
	}
	X = b5
av:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	b7 = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b7
	b8 = 1
	b9 = b7&b8 | X&(b6&b8|b4&W)
	ca = b3 - 2
	if ca != 0 {
		V = V + 8
		b3 = ca
		b4 = b9
		goto ar
	}
	D = b9
k:
	if t <= s {
		E = D
		goto d
	}
	cb = t - k
	if cb&1 != 0 {
		goto aw
	}
	aN = k
	aO = D
ax:
	if cb == 1 {
		E = aO
		goto d
	}
	Z = R + aN<<2
	cd = t - aN
	ce = aO
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if em != 0 {
		goto az
	}
	aa = -1
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	cf = -1
	cg = aa ^ cf
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	en = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if en != 0 {
		goto aB
	}
	ab = cf
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	ch = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ch
	ci = ch | ab&(cg|ce&aa)
	cj = cd - 2
	if cj != 0 {
		Z = Z + 8
		cd = cj
		ce = ci
		goto ay
	}
	E = ci
d:
	aP = E
l:
	if aP < 0 {
		goto p
	}
	goto o
ai:
	aP = 0 - base.B2i32(l1 == 0)
	goto l
aD:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, _consts[95]))
	bS = aI - eh
	if bS != 0 {
		E = bS
		goto d
	}
	bT = aI<<2 - 4
	aJ = bT + R
	bU = aI + 1
	aK = S + bT
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU - 1
	if bV <= 0 {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	bY = 4
	if bX == bW {
		aJ = aJ - bY
		bU = bV
		aK = aK - bY
		goto aE
	}
	if uint32(bW) < uint32(bX) {
		goto aG
	}
	bZ = -1
aH:
	E = bZ
	goto d
aj:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if eg&4 == 0 {
		goto aD
	}
	goto ak
al:
	k = s
	goto am
aF:
	aP = 0
	goto l
aG:
	bZ = 1
	goto aH
ap:
	ei = *(*int32)(unsafe.Add(a, uint32(S+k<<2)))
	if ei != 0 {
		goto aI
	}
	U = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	b1 = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b1
	b2 = 1
	aL = b1&b2 | U&T
	aM = k + b2
	goto aq
aI:
	U = 0
	goto aJ
as:
	W = 0
	goto at
au:
	X = 0
	goto av
aw:
	el = *(*int32)(unsafe.Add(a, uint32(R+k<<2)))
	if el != 0 {
		goto aK
	}
	Y = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	cc = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cc
	aN = k + 1
	aO = cc | Y&D
	goto ax
aK:
	Y = 0
	goto aL
az:
	aa = 0
	goto aA
aB:
	ab = 0
	goto aC
a:
	m.StepsLeft = b
	return 0
q:
	ck = eq
	goto r
s:
	an = base.B2i32(l1 == 0) - 0
	goto f
aM:
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = aV - eu
	if cw != 0 {
		I = cw
		goto c
	}
	cx = aV<<2 - 4
	aW = cx + ac
	cy = aV + 1
	aX = ad + cx
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = cy - 1
	if cz <= 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = 4
	if cB == cA {
		aW = aW - cC
		cy = cz
		aX = aX - cC
		goto aN
	}
	if uint32(cA) < uint32(cB) {
		goto aP
	}
	cD = -1
aQ:
	I = cD
	goto c
t:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if et&4 == 0 {
		goto aM
	}
	goto u
v:
	l = u
	goto w
aO:
	an = 0
	goto f
aP:
	cD = 1
	goto aQ
z:
	ev = *(*int32)(unsafe.Add(a, uint32(ad+l<<2)))
	if ev != 0 {
		goto aR
	}
	af = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	cF = af ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cF
	cG = 1
	aY = cF&cG | af&ae
	aZ = l + cG
	goto A
aR:
	af = 0
	goto aS
C:
	ah = 0
	goto D
E:
	ai = 0
	goto F
G:
	ey = *(*int32)(unsafe.Add(a, uint32(ac+l<<2)))
	if ey != 0 {
		goto aT
	}
	aj = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	cQ = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cQ
	a0 = l + 1
	a1 = cQ | aj&H
	goto H
aT:
	aj = 0
	goto aU
J:
	al = 0
	goto K
L:
	am = 0
	goto M
N:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY
	goto j
O:
	if l0 == l1 {
		P = 1
		goto b
	}
	m.StepsLeft = b - 1
	eB = Fn15315(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	P = base.B2i32(eB != 0)
	goto b
P:
	m.StepsLeft = b - 1
	eD = Fn15316(m, l0, 12)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		eF = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(h))) = eF
		eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = eG
		eH = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = eH
		eI = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = eI
		eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(g)+20))
		*(*int32)(unsafe.Add(a, uint32(h)+20)) = eK
		eL = *(*int32)(unsafe.Add(a, uint32(g)+24))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = eL
		eM = *(*int32)(unsafe.Add(a, uint32(g)+28))
		*(*int32)(unsafe.Add(a, uint32(h)+28)) = eM
		eN = *(*int32)(unsafe.Add(a, uint32(g)+32))
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = eN
		eO = *(*int32)(unsafe.Add(a, uint32(g)+36))
		*(*int32)(unsafe.Add(a, uint32(h)+36)) = eO
		eP = *(*int32)(unsafe.Add(a, uint32(g)+40))
		*(*int32)(unsafe.Add(a, uint32(h)+40)) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(g)+44))
		*(*int32)(unsafe.Add(a, uint32(h)+44)) = eQ
		c = h
		goto Q
	}
	P = 0
	goto b
R:
	cZ = A<<2 - 48
	if cZ != 0 {
		goto aV
	}
aW:
	if 23 < uint32(A) {
		goto g
	}
	goto S
aV:
	c0 = 48
	base.MemoryCopy(m, d+c0, g+c0, cZ)
	goto aW
T:
	c2 = c1
	goto U
V:
	n = c
	o = c
	p = a2*48 + 25055712
	c5 = 12
	a3 = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = c6 - a3
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c7 - c8
	c9 = 4
	da = *(*int32)(unsafe.Add(a, uint32(o+c9)))
	if uint32(c6) < uint32(a3) {
		goto aY
	}
	db = 0
aZ:
	a4 = da + (db - base.B2i32(uint32(c7) < uint32(c8)))
	a5 = 4
	dc = *(*int32)(unsafe.Add(a, uint32(p+a5)))
	*(*int32)(unsafe.Add(a, uint32(n+c9))) = a4 - dc
	a6 = 8
	dd = *(*int32)(unsafe.Add(a, uint32(o+a6)))
	a7 = dd - base.B2i32(uint32(a4) < uint32(dc)) - base.B2i32(uint32(da) < uint32(a4))
	de = *(*int32)(unsafe.Add(a, uint32(p+a6)))
	*(*int32)(unsafe.Add(a, uint32(n+a6))) = a7 - de
	a8 = 12
	df = *(*int32)(unsafe.Add(a, uint32(o+a8)))
	a9 = df - base.B2i32(uint32(a7) < uint32(de)) - base.B2i32(uint32(dd) < uint32(a7))
	dg = *(*int32)(unsafe.Add(a, uint32(p+a8)))
	*(*int32)(unsafe.Add(a, uint32(n+a8))) = a9 - dg
	J = base.B2i32(uint32(df) < uint32(a9)) + base.B2i32(uint32(a9) < uint32(dg))
	ba = 16
	bb = n + ba
	bc = p + ba
	bd = o + ba
	q = c5 - a5
	if uint32(a5) <= uint32(q) {
		n = bb
		o = bd
		p = bc
		c5 = q
		a3 = J
		goto aX
	}
	if q == 0 {
		bi = J
		goto m
	}
	if q&1 != 0 {
		goto a0
	}
	dk = bb
	dl = bd
	dm = bc
	be = J
	dn = q
a1:
	if q == 1 {
		bi = be
		goto m
	}
	ao = dk
	ap = dl
	aq = dm
	bf = be
	do = dn
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	dq = dp - bf
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq - dr
	bg = 4
	ds = *(*int32)(unsafe.Add(a, uint32(ap+bg)))
	dt = base.B2i32(uint32(dq) < uint32(dr)) + base.B2i32(uint32(dp) < uint32(bf))
	du = ds - dt
	dv = *(*int32)(unsafe.Add(a, uint32(aq+bg)))
	*(*int32)(unsafe.Add(a, uint32(ao+bg))) = du - dv
	dw = base.B2i32(uint32(du) < uint32(dv)) + base.B2i32(uint32(ds) < uint32(dt))
	bh = 8
	dx = do - 2
	if dx != 0 {
		ao = ao + bh
		ap = ap + bh
		aq = aq + bh
		bf = dw
		do = dx
		goto a2
	}
	bi = dw
m:
	bs = bi
	bt = 9224
	goto h
aY:
	db = -1
	goto aZ
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	di = dh - J
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = di - dj
	bw = 20
	dk = n + bw
	dl = o + bw
	dm = p + bw
	be = base.B2i32(uint32(di) < uint32(dj)) + base.B2i32(uint32(dh) < uint32(J))
	dn = q - 1
	goto a1
Z:
	dE = 9224
	goto aa
ab:
	dF = c
	goto ac
ad:
	i = dF
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
}
func Fn16130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aG, f, aH, R, aI, S, aJ, aK, i, aL, aM, T, aN, U, aO int32
	var aP, aQ, V, aR, aS, W, aT, t, u, X, v, g, w, x, aU, aV int32
	var aW, y, Y, aX, aY, z, aZ, Z, aa, a0, A, a1, o, c, p, B int32
	var ab, C, a2, ac, D, ad, ae, j, E, F, a3, a4, a5, q, a6, af int32
	var k, G, a7, a8, a9, e, ag, ba, bb, ah, bc, bd, be, ai, bf, l int32
	var bg, H, I, bh, bi, bj, J, bk, bl, bm, aj, bn, bo, n, bp, bq int32
	var br, r, h, s, bs, ak, bt, bu, bv, bw, bx, d, by, bz, bA, bB int32
	var bC, bD, bE, al, bF, bG, bH, bI, am, bJ, an, bK, bL, bM, bN, ao int32
	var bO, bP, bQ, bR, ap, bS, aq, bT, ar, as, K, bU, bV, bW, at, bX int32
	var au, bY, bZ, av, b0, b1, b2, b3, aw, b4, ax, b5, b6, ay, az, aA int32
	var b7, aB, aC, L, N, aD, b8, aE, O, P int32
	var aF int64
	Q = 0
	aG = m.G0
	f = aG - 80
	m.G0 = f
	if l0 == Q {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aK != 0 {
		goto m
	}
	aE = f
n:
	O = 1
	P = aE
d:
	m.G0 = P + 80
	m.StepsLeft = b
	return O
l:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, R, 8834391)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn16185(m, 60, 786690, S, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		O = R
		P = f
		goto d
	}
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	i = Fn17706(m, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn16144(m, l1, 9371, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if i == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	V = aQ
q:
	if l2 == 0 {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if W == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	t = aT
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = 9372
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if X != v {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	if 0 < t {
		goto x
	}
y:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17721(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if v != aZ {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
B:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == Z {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = a0
D:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	a1 = l0
	o = A
	c = f
	p = i
	B = f + 52
	ab = V
	C = Q
	a2 = f + 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	D = o
	ad = ac
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ae) < uint32(D) {
		goto G
	}
	aB = D
	aC = ad
H:
	L = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if uint32(L) < 2 {
		D = aB
		ad = L
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	if N != aD {
		goto I
	}
e:
	m.StepsLeft = b - 1
	Fn17717(m, p, 9373)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aE = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, T, 8834391)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn16185(m, 60, 524303, U, U)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	O = T
	P = f
	goto d
p:
	V = -1
	goto q
r:
	m.StepsLeft = b - 1
	aR = Fn17403(m, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto B
	}
	goto s
t:
	t = -1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	goto w
x:
	g = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = 0
	if base.B2i32(w == x)|base.B2i32(g < x) != 0 {
		y = x
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU <= g {
		y = 0
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	y = aW
f:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = g
	Y = g + 1
	if t != Y {
		g = Y
		goto J
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	goto A
C:
	A = -1
	goto D
G:
	j = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	F = 0
	if base.B2i32(E == F)|base.B2i32(j < F) != 0 {
		q = F
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 <= j {
		q = 0
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+j<<2)))
	q = a5
g:
	if q != 0 {
		goto L
	}
	af = 0
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	if ab != 0 {
		goto N
	}
O:
	az = j + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(az) < uint32(aA) {
		j = az
		goto K
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = aA
	aC = b7
	goto H
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = a6
	goto M
N:
	k = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 0
	if base.B2i32(p == G)|base.B2i32(k < G) != 0 {
		e = G
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a7 <= k {
		e = 0
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+k<<2)))
	e = a9
h:
	m.StepsLeft = b - 1
	ag = Fn16140(m, e)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ag == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+108))
	ah = bb
R:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bd = Fn16143(m, e, bc, a2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ai) < uint32(bf) {
		goto S
	}
T:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	n = m.T0[bo].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bq == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if r == 0 {
		goto c
	}
	h = c + 32
	s = 0
	if base.B2i32(r == s)|s == s {
		goto U
	}
	ak = s
V:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8696299
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(B))) = aF
	bt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, h)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	ay = k + 1
	if ay != ab {
		k = ay
		goto P
	}
	goto O
Q:
	ah = 0
	goto R
S:
	l = ai
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	I = 0
	if base.B2i32(H == I)|base.B2i32(l < I) != 0 {
		J = I
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if bh <= l {
		J = 0
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+l<<2)))
	J = bj
i:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bk == bm {
		goto b
	}
	aj = l + 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aj) < uint32(bn) {
		l = aj
		goto W
	}
	goto T
c:
	m.StepsLeft = b - 1
	d = Fn16126(m, e, n)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if d == 0 {
		goto X
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch bB {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if as != 0 {
		au = as
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn17706(m, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = K
	if K != 0 {
		au = K
		goto k
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8427417)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn16185(m, 60, 524303, at, at)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto ab
	}
	aw = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn16138(m, aw)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	m.StepsLeft = b - 1
	Fn17011(m, d, 9104388, ax)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
U:
	m.StepsLeft = b - 1
	bs = Fn26287(m, r)
	a = m.M
	b = m.StepsLeft
	ak = bs
	goto V
X:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bM = Fn16143(m, e, bL, d+16)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao != 0 {
		goto ad
	}
	ap = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn16138(m, ap)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	m.StepsLeft = b - 1
	Fn17011(m, d, 9104388, aq)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bD = Fn16143(m, e, bC, d+16)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 0 {
		goto af
	}
	am = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn16138(m, am)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	m.StepsLeft = b - 1
	Fn17011(m, d, 9104388, an)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
af:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(al)+28))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bI
	goto ag
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, bO)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bR
	goto ae
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b6 + 1
	goto b
k:
	m.StepsLeft = b - 1
	bY = Fn17714(m, au, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if 0 < bY {
		goto ah
	}
	goto aa
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+28))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = b3
	goto ac
I:
	if uint32(C) < 10 {
		o = N
		C = C + 1
		goto E
	}
	goto e
	goto e
}
func Fn16437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, V, c, W, X, v, Y, Z, aa, ab, ac, ad, d, ae, af, w int32
	var ag, x, ah, y, ai, z, aj, ak, A, al, B, C, am, an, D, ao int32
	var E, ap, aq, F, ar, as, at, G, au, l, H, n, av, h, aw, e int32
	var ax, I, ay, az, aA, J, aB, aC, aD, aE, aF, i, aG, aH, K, aI int32
	var aJ, aK, j, L, o, aL, f, p, q, r, aM, aN, aO, s, aP, aQ int32
	var N, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, t, O, a1, u, a2 int32
	var a3, P, a4, Q, a5, a6, a7, a8, R, a9, S, ba, bb, T, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, g int32
	var bp, U int64
	_, _, _, _ = aE, bd, bh, bl
	k = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	if l0 == k {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if Z != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if aa != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8402951)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 59, 524550, 8406703, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = k
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return g
j:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8402951)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 786690, v, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		g = k
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	d = Fn17008(m, 52, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if y != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
	z = 0
o:
	if z == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l2
	B = 1
q:
	if B == 0 {
		goto d
	}
	if l3 != 0 {
		goto r
	}
s:
	if d == 0 {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	l = 1
g:
	if l == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if H == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(H)+20))
	if n == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, uint32(n)+40))
	h = av
w:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if aw == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn17008(m, 20, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	I = Fn17706(m, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = I
	if I == 0 {
		goto x
	}
	aC = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+44)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	aE = Fn16482(m, aD, 9519, c+40)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+40))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+44)))
	if aG&1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	K = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	bp = *(*int64)(unsafe.Add(b, uint32(d)+4))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_rotl(bp, int64(32))
	m.StepsLeft = a - 1
	aI = Fn16820(m, h)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if i == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(b, uint32(i)))
	j = aK
A:
	if 0 < j {
		goto B
	}
C:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(aR)
	m.StepsLeft = a - 1
	Fn16428(m, h, c)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	aU = aT | 1
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(aU)
	m.StepsLeft = a - 1
	Fn16428(m, h, c)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn17011(m, aW, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn15248(m, aY)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if a0 == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403011)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 524303, T, T)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	bl = Fn16423(m, d, 0)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn16430(m, d)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = 0
	goto c
k:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, w, 8402951)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 524347, x, x)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = w
	goto c
l:
	ai = *(*int32)(unsafe.Add(b, uint32(y)+20))
	if ai != 0 {
	}
	goto m
n:
	z = d
	goto o
p:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8700846)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 786690, A, A)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	goto q
r:
	if l3 != 0 {
		goto E
	}
	C = 0
F:
	if C == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	E = 1
H:
	if E == 0 {
		goto d
	}
	goto s
E:
	C = d
	goto F
G:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8696224)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 786690, D, D)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	goto H
t:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8590876)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 786690, F, F)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = 0
	goto g
u:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8590876)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 524550, G, G)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	goto g
I:
	bj = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn15248(m, bj)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
e:
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = bg
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = 8487864
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 0
	U = 0
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = U
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = U
	m.StepsLeft = a - 1
	bh = Fn16429(m, d, c)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = d
	goto c
v:
	h = 0
	goto w
x:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8403011)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 524303, J, J)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = a - 1
	Fn15248(m, i)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
z:
	j = -1
	goto A
B:
	L = 0
	m.StepsLeft = a - 1
	o = Fn17007(m, j<<2, 9104388, L)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	if o == 0 {
		goto I
	}
	f = L
	p = o
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+40))
	r = 0
	if base.B2i32(q == r)|base.B2i32(f < r) != 0 {
		s = r
		goto h
	}
	aM = *(*int32)(unsafe.Add(b, uint32(q)))
	if aM <= f {
		s = 0
		goto h
	}
	aN = *(*int32)(unsafe.Add(b, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(b, uint32(aN+f<<2)))
	s = aO
h:
	m.StepsLeft = a - 1
	aP = Fn16819(m, aI, s)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = aP
	N = f + 1
	if j != N {
		f = N
		p = p + 4
		goto J
	}
	goto C
K:
	m.StepsLeft = a - 1
	bd = Fn16423(m, d, 0)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
D:
	t = 0
	if d == t {
		u = t
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if O == 0 {
		u = t
		goto i
	}
	m.StepsLeft = a - 1
	a1 = Fn17718(m, O)
	b = m.M
	a = m.StepsLeft
	u = a1
i:
	if u == 0 {
		goto K
	}
	if d == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 9521
	Q = 1
M:
	if Q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	a5 = Fn16423(m, d, e)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto b
	}
	if d == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 9522
	S = 1
O:
	if S == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(e))) = l0
	goto e
L:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8463316)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 786690, P, P)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = 0
	goto M
N:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8567927)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn16185(m, 59, 786690, R, R)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	S = 0
	goto O
}
func Fn17562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bA, c, bB, bC, d, bD, e, bE, at, t, bF, f, bG, g, bH int32
	var bI, bJ, bK, bL, bM, bN, H, bO, bP, bQ, u, au, bR, bS, bT, A int32
	var bU, av, q, bV, bW, bX, bY, bZ, b0, b1, b2, I, b3, b4, aw, b5 int32
	var b6, J, b7, b8, b9, K, ca, cb, L, cc, cd, ax, ce, cf, ay, cg int32
	var az, ch, ci, cj, ck, cl, cm, cn, aA, v, N, co, cp, cq, O, h int32
	var cr, cs, ct, cu, cv, cw, cx, aB, cy, cz, aC, cA, aD, w, cB, x int32
	var cC, P, j, cD, cE, cF, cG, aE, cH, cI, cJ, cK, cL, cM, aF, cN int32
	var cO, cP, aG, Q, R, S, cQ, cR, cS, T, y, cT, cU, cV, cW, cX int32
	var aH, cY, cZ, aI, c0, aJ, B, c1, aK, c2, c3, c4, U, V, c5, c6 int32
	var c7, W, c8, c9, da, aL, db, dc, dd, aM, r, X, Y, de, df, dg int32
	var Z, C, dh, aa, di, dj, dk, ab, dl, dm, dn, aN, do, dp, aO, aP int32
	var dq, aQ, aR, s, D, ac, aS, E, aT, aU, z, ad, aV, k, l, n int32
	var o, p, aW, aX, aY, aZ, a0, a1, ae, af, ag, ah, ai, aj, ak, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, dr, ds, dt, du, dv, dw int32
	var bt, dx, bu, al, dy, F, am, G, an, bv, ao, bw, dz, dA, ap, aq int32
	var bx, ar, dB, dC, as, dD, dE, by, bz, dF, dG, dH, dI int32
	i = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn15285(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15290(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn17706(m, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn17706(m, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	t = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bI | 4
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bJ | 4
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bK | 4
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	bM = Fn15315(m, f, bL)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto b
	}
	H = 0
	if base.B2i32(l1 == H)|0 != 0 {
		u = H
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bO <= H {
		u = 0
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+0)))
	u = bQ
f:
	au = 0
	if base.B2i32(l1 == au)|0 != 0 {
		A = au
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bR <= 1 {
		A = 0
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	A = bT
g:
	if l1 == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = bU
B:
	if 0 < av {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ch = Fn15354(m, f, u, 58525484)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		E = i
		goto d
	}
	m.StepsLeft = b - 1
	cj = Fn15354(m, g, A, 58525484)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cl = Fn15383(m, t, f, g, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
	if l1 == 0 {
		goto E
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = cn
F:
	if 3 <= aA {
		goto G
	}
H:
	m.StepsLeft = b - 1
	w = Fn17706(m, 9)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn17706(m, 9)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if x == 0 {
		goto I
	}
	j = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	cE = Fn15302(m, j, w, cD, f, c)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto h
	}
	if l2 == 0 {
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = cG
K:
	m.StepsLeft = b - 1
	cH = Fn17708(m, l2, w, aE)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	cK = Fn15302(m, 0, x, cJ, g, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto i
	}
	if l2 == 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = cM
M:
	m.StepsLeft = b - 1
	cN = Fn17708(m, l2, x, aF)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto i
	}
	if l1 == 0 {
		goto N
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = cP
O:
	if aG < 3 {
		goto j
	}
	Q = 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q - 2
	S = 0
	if base.B2i32(e == S)|base.B2i32(R < S) != 0 {
		T = S
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ <= R {
		T = 0
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+R<<2)))
	T = cS
k:
	m.StepsLeft = b - 1
	y = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	cV = Fn15302(m, 0, y, cU, T, c)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto Q
	}
	if l2 == 0 {
		goto R
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = cX
S:
	m.StepsLeft = b - 1
	cY = Fn17708(m, l2, y, aH)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto T
	}
	k = 0
	l = y
	n = j
	o = d
	p = e
c:
	aW = k
	aX = l
	aY = 0
	aZ = n
	a0 = o
	a1 = p
U:
	ae = aW
	af = aX
	ag = aY
	ah = 0
	ai = aZ
	aj = a0
	ak = a1
l:
	a2 = ae
	a3 = af
	a4 = ag
	a5 = 0
	a6 = ah
	a7 = ai
	a8 = aj
	a9 = ak
V:
	ba = a2
	bb = a3
	bc = 0
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
W:
	bj = ba
	bk = 0
	bl = bb
	bm = bc
	bn = bd
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
X:
	m.StepsLeft = b - 1
	Fn15312(m, bj)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15312(m, bl)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15312(m, bq)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15312(m, bm)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17717(m, br, 10063)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17717(m, bs, 10063)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if c != 0 {
		goto Y
	}
m:
	m.StepsLeft = b - 1
	Fn15289(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15310(m, bn)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15310(m, bp)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15310(m, bo)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b
	return bk
e:
	aV = 0
	k = aV
	l = i
	n = i
	o = aV
	p = i
	goto c
a:
	m.StepsLeft = b
	return 0
z:
	at = 0
	k = at
	l = i
	n = i
	o = d
	p = at
	goto c
b:
	ad = 0
	k = ad
	l = ad
	n = ad
	o = d
	p = e
	goto c
n:
	z = 0
	ba = z
	bb = z
	bc = aU
	bd = z
	be = z
	bf = z
	bg = i
	bh = d
	bi = e
	goto W
A:
	av = -1
	goto B
C:
	q = i
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch q {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	J = 0
	if base.B2i32(l1 == J)|base.B2i32(q < J) != 0 {
		K = J
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b7 <= q {
		K = 0
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+q<<2)))
	K = b9
o:
	m.StepsLeft = b - 1
	ca = Fn15383(m, f, f, K, c)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn15314(m, f)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	if d == 0 {
		goto ac
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = cd
ad:
	m.StepsLeft = b - 1
	ce = Fn17708(m, d, L, ax)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		aU = L
		goto n
	}
p:
	ay = q + 1
	if l1 == 0 {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = cg
af:
	if ay < az {
		q = ay
		goto Z
	}
	goto D
ab:
	m.StepsLeft = b - 1
	b1 = Fn15383(m, f, u, A, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn15314(m, f)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	if d == 0 {
		goto ag
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = b4
ah:
	m.StepsLeft = b - 1
	b5 = Fn17708(m, d, I, aw)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto p
	}
	aU = I
	goto n
aa:
	m.StepsLeft = b - 1
	bV = Fn15354(m, g, u, 58525484)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bX | 4
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	bZ = Fn15366(m, f, g, bY, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto b
	}
	goto p
ag:
	aw = -1
	goto ah
ac:
	ax = -1
	goto ad
ae:
	az = -1
	goto af
d:
	aT = 0
	k = aT
	l = aT
	n = E
	o = d
	p = e
	goto c
E:
	aA = -1
	goto F
G:
	v = 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	if base.B2i32(l1 == N)|base.B2i32(v < N) != 0 {
		O = N
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	if co <= v {
		O = 0
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+v<<2)))
	O = cq
q:
	m.StepsLeft = b - 1
	h = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cs | 4
	m.StepsLeft = b - 1
	ct = Fn15354(m, h, O, 58525484)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		E = h
		goto d
	}
	m.StepsLeft = b - 1
	cv = Fn15383(m, t, t, h, c)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		E = h
		goto d
	}
	if e == 0 {
		goto aj
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = cx
ak:
	m.StepsLeft = b - 1
	cy = Fn17708(m, e, h, aB)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		E = h
		goto d
	}
	aC = v + 1
	if l1 == 0 {
		goto al
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = cA
am:
	if aC < aD {
		v = aC
		goto ai
	}
	goto H
aj:
	aB = -1
	goto ak
al:
	aD = -1
	goto am
I:
	P = 0
	aW = P
	aX = P
	aY = w
	aZ = P
	a0 = d
	a1 = e
	goto U
h:
	aS = 0
	ae = aS
	af = aS
	ag = w
	ah = x
	ai = j
	aj = d
	ak = e
	goto l
J:
	aE = -1
	goto K
i:
	ac = 0
	ae = ac
	af = ac
	ag = ac
	ah = x
	ai = j
	aj = d
	ak = e
	goto l
L:
	aF = -1
	goto M
j:
	m.StepsLeft = b - 1
	B = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	aK = 0
	if base.B2i32(l1 == aK)|0 != 0 {
		U = aK
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c2 <= 1 {
		U = 0
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	U = c4
r:
	V = 0
	if base.B2i32(l1 == V)|0 != 0 {
		W = V
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c5 <= V {
		W = 0
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+0)))
	W = c7
s:
	m.StepsLeft = b - 1
	c8 = Fn15366(m, B, U, W, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto t
	}
	if l3 == 0 {
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = da
ao:
	m.StepsLeft = b - 1
	db = Fn17708(m, l3, B, aL)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto t
	}
	if l1 == 0 {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = dd
aq:
	if aM < 3 {
		goto ar
	}
	r = 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = r - 2
	Y = 0
	if base.B2i32(d == Y)|base.B2i32(X < Y) != 0 {
		Z = Y
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if de <= X {
		Z = 0
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df+X<<2)))
	Z = dg
u:
	m.StepsLeft = b - 1
	C = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	aa = 0
	if base.B2i32(l1 == aa)|base.B2i32(r < aa) != 0 {
		ab = aa
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	if di <= r {
		ab = 0
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+r<<2)))
	ab = dk
v:
	m.StepsLeft = b - 1
	dl = Fn15366(m, C, Z, ab, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto w
	}
	if l3 == 0 {
		goto at
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = dn
au:
	m.StepsLeft = b - 1
	do = Fn17708(m, l3, C, aN)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		goto w
	}
	aO = 1
	aP = r + aO
	if l1 == 0 {
		goto av
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = dq
aw:
	if aP < aQ {
		r = aP
		goto as
	}
	aR = aO
ax:
	s = 0
	bj = s
	bk = aR
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = j
	br = d
	bs = e
	goto X
N:
	aG = -1
	goto O
Q:
	k = 0
	l = y
	n = j
	o = d
	p = e
	goto c
R:
	aH = -1
	goto S
T:
	aI = Q + 1
	if l1 == 0 {
		goto ay
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = c0
az:
	if aJ <= aI {
		goto j
	}
	Q = aI
	goto P
ay:
	aJ = -1
	goto az
t:
	D = 0
	a2 = D
	a3 = D
	a4 = D
	a5 = B
	a6 = D
	a7 = j
	a8 = d
	a9 = e
	goto V
an:
	aL = -1
	goto ao
w:
	k = C
	l = 0
	n = j
	o = d
	p = e
	goto c
ap:
	aM = -1
	goto aq
ar:
	aR = 1
	goto ax
at:
	aN = -1
	goto au
av:
	aQ = -1
	goto aw
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bt != 0 {
		goto aA
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = dx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(dy+bu<<2)))
	if uint32(al) <= uint32(F) {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = al - F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am - G
	an = 1
	bv = (am - an) & 15
	if G&an == 0 {
		ap = G
		aq = bv
		goto y
	}
	ao = 1
	bw = G - ao
	if am&15 != ao {
		ap = bw
		aq = bv - ao
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	ap = bw
	aq = 15
y:
	if al == F+an {
		goto x
	}
	bx = ap
	ar = aq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 0 {
		goto aC
	}
	as = ar - 1
aD:
	if as != 0 {
		goto aE
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dE
	by = 15
aF:
	bz = bx - 2
	if bz != 0 {
		bx = bz
		ar = by
		goto aB
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt - 1
	goto m
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dC
	as = 15
	goto aD
aE:
	by = as - 1
	goto aF
}
func Fn17891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, c, ae, af, ag, ah, ai, aj, ak, al, am, an, z, ao, A int32
	var h, o, p, ap, aq, ar, f, q, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, B, aC, aD, C, aE, aF, D, aG, E, i, r, s, aH, aI int32
	var aJ, e, t, aK, aL, aM, aN, aO, aP, aQ, aR, F, aS, aT, G, aU int32
	var aV, aW, aX, aY, H, aZ, I, j, u, v, a0, a1, a2, w, a3, a4 int32
	var a5, a6, J, a7, a8, K, L, a9, N, ba, bb, bc, O, bd, P, Q int32
	var k, x, y, be, bf, bg, l, bh, bi, n, bj, R, bk, bl, S, T int32
	var U, V, bm, bn, W, X, bo, Y, Z, bp, aa, ab, bq, ac, d int32
	_ = bk
	g = 0
	ad = m.G0
	c = ad - 320
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ao
n:
	if A <= 0 {
		d = 1
		goto b
	}
	h = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	if base.B2i32(o == p)|base.B2i32(h < p) != 0 {
		f = p
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if ap <= h {
		f = 0
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+h<<2)))
	f = ar
d:
	q = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	m.StepsLeft = b - 1
	as = Fn15251(m, l2, 9095327, c+144)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as <= 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn17892(m, C, l2, l3+2)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	d = 0
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 9104388
	m.StepsLeft = b - 1
	af = Fn15251(m, l2, 9094431, c+176)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9104388
	m.StepsLeft = b - 1
	ah = Fn15251(m, l2, 9061863, c+160)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		d = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ak = Fn17973(m, l2, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak <= 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn15251(m, l2, 9104337, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		d = g
		goto b
	}
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	A = -1
	goto n
s:
	d = 1
	goto b
p:
	d = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9104388
	m.StepsLeft = b - 1
	av = Fn15251(m, l2, 9094455, c+128)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 9104388
	m.StepsLeft = b - 1
	ax = Fn15251(m, l2, 9061930, c+112)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aA = Fn17973(m, l2, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	aC = Fn15251(m, l2, 9104337, B)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		d = B
		goto b
	}
	goto r
t:
	d = 0
	goto b
u:
	d = 0
	goto b
v:
	d = 0
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aG
x:
	if 0 < E {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ab == 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq
B:
	if q < ac {
		h = q
		goto o
	}
	goto s
w:
	E = -1
	goto x
y:
	i = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	if base.B2i32(r == s)|base.B2i32(i < s) != 0 {
		e = s
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH <= i {
		e = 0
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+i<<2)))
	e = aJ
f:
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	m.StepsLeft = b - 1
	aK = Fn15251(m, l2, 9095342, c+96)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM != 0 {
		goto E
	}
F:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aU = Fn17892(m, G, l2, l3+4)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto g
	}
	d = 0
	goto b
D:
	d = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9104388
	m.StepsLeft = b - 1
	aN = Fn15251(m, l2, 9060111, c+80)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN <= 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aQ = Fn17756(m, l2, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		goto H
	}
	F = 0
	m.StepsLeft = b - 1
	aS = Fn15251(m, l2, 9104337, F)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS <= 0 {
		d = F
		goto b
	}
	goto F
G:
	d = 0
	goto b
H:
	d = 0
	goto b
g:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9104388
	m.StepsLeft = b - 1
	aX = Fn15251(m, l2, 9094973, c - -64)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX <= 0 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H == 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aZ
K:
	if I <= 0 {
		goto c
	}
	j = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = 0
	if base.B2i32(u == v)|base.B2i32(j < v) != 0 {
		w = v
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a0 <= j {
		w = 0
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	w = a2
h:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9104388
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	a3 = Fn15251(m, l2, 9061945, c+48)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		goto M
	}
	m.StepsLeft = b - 1
	a5 = Fn17756(m, l2, w)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < a5 {
		goto N
	}
	d = 0
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ba == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9104388
	m.StepsLeft = b - 1
	bb = Fn15251(m, l2, 9095032, c+32)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb <= 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bd
Q:
	if P <= 0 {
		goto i
	}
	Q = 0
	k = Q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = 0
	if base.B2i32(x == y)|base.B2i32(k < y) != 0 {
		l = y
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if be <= k {
		l = 0
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+k<<2)))
	l = bg
j:
	m.StepsLeft = b - 1
	bh = Fn17281(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn17274(m, bh)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = c + 192
	m.StepsLeft = b - 1
	bk = Fn17280(m, R, 128, l, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	S = 9104388
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if n != 0 {
		goto S
	}
	T = S
T:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = T
	*(*int32)(unsafe.Add(a, uint32(c+16))) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	if n != 0 {
		goto U
	}
	U = 9104388
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if n != 0 {
		goto W
	}
	V = 9104388
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	m.StepsLeft = b - 1
	bm = Fn15251(m, l2, 9070723, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm <= 0 {
		d = Q
		goto b
	}
	W = k + 1
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bo
Z:
	if W < Y {
		k = W
		goto R
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == 0 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bp
ab:
	if t < aa {
		i = t
		goto C
	}
	goto z
I:
	d = 0
	goto b
J:
	I = -1
	goto K
M:
	d = 0
	goto b
N:
	J = 0
	m.StepsLeft = b - 1
	a7 = Fn15251(m, l2, 9104337, J)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 <= 0 {
		d = J
		goto b
	}
	K = j + 1
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L == 0 {
		goto ac
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a9
ad:
	if N <= K {
		goto c
	}
	j = K
	goto L
ac:
	N = -1
	goto ad
O:
	d = 0
	goto b
P:
	P = -1
	goto Q
S:
	T = 9029317
	goto T
U:
	U = 9029469
	goto V
W:
	V = n
	goto X
Y:
	Y = -1
	goto Z
aa:
	aa = -1
	goto ab
A:
	ac = -1
	goto B
}
func Fn19543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ad, i, ae, af, n, ag, ah, ai, aj, E, ak, al, am, F, an int32
	var ao, ap, G, aq, ar, as, at, o, v, au, H, av, aw, ax, ay, az int32
	var aA, aB, w, c, aC, I, aD, aE, J, aF, aG, K, aH, aI, L, q int32
	var k, aJ, N, O, aK, x, P, Q, R, S, T, aL, aM, j, aN, y int32
	var g, aO, aP, aQ, U, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, z, a3, A, r, s, V, l, h, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, B, bj, W, X, d, e, bk, Y int32
	var C, D, t, u, bl, Z, aa, ab, bm, p int32
	var ac, bn, bo, bp int64
	f = 0
	ad = m.G0
	i = ad - 80
	m.G0 = i
	m.StepsLeft = a - 1
	ae = Fn19544(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		p = f
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if ar != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	c = Fn16527(m, n)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if base.B2i32(I == 0)|base.B2i32(c == I) != 0 {
		goto l
	}
	J = 154
m:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678402)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, J, K, K)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = c
	u = f
d:
	m.StepsLeft = a - 1
	Fn17014(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = t
	aa = u
	ab = 0
n:
	m.StepsLeft = a - 1
	Fn17013(m, aa, Z, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = ab
c:
	m.G0 = i + 80
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
h:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if ag != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678402)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 114, E, E)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = f
	goto c
q:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678402)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 150, F, F)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = f
	goto c
o:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ah != 0 {
		goto q
	}
	goto p
i:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8678402)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 105, G, G)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = f
	goto c
e:
	if Y != 0 {
		Z = C
		aa = D
		ab = 1
		goto n
	}
	t = C
	u = D
	goto d
j:
	as = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(i)+76)) = l2
	o = i + 32
	*(*int64)(unsafe.Add(b, uint32(o)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = i + 76
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(o))) = 8674819
	v = i + 12
	*(*int32)(unsafe.Add(b, uint32(v)+16)) = 0
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = ac
	*(*int64)(unsafe.Add(b, uint32(v))) = ac
	au = *(*int32)(unsafe.Add(b, uint32(i)+28))
	*(*int32)(unsafe.Add(b, uint32(i)+68)) = au
	bn = *(*int64)(unsafe.Add(b, uint32(i)+20))
	*(*int64)(unsafe.Add(b, uint32(i)+60)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(i)+12))
	*(*int64)(unsafe.Add(b, uint32(i)+52)) = bo
	H = 0
	m.StepsLeft = a - 1
	av = Fn16532(m, n, o)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		w = H
		goto f
	}
	m.StepsLeft = a - 1
	ax = Fn16529(m, n, at, as)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		w = H
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(i)+76))
	m.StepsLeft = a - 1
	aA = Fn16530(m, n, l1, 0, az)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = base.B2i32(aA != 0)
f:
	Y = w
	C = 0
	D = f
	goto e
k:
	t = 0
	u = f
	goto d
g:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if aI != 0 {
		goto r
	}
	q = f
s:
	m.StepsLeft = a - 1
	k = Fn17008(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if k == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aM = m.G0
	j = aM - 16
	m.G0 = j
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = q
	aN = 0
	*(*uint8)(unsafe.Add(b, uint32(j)+11)) = uint8(aN)
	if x != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = 16777216
	y = base.I32_div_s(aL, int32(8))
	m.StepsLeft = a - 1
	g = Fn16526(m, N)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	if O == 1 {
		goto x
	}
y:
	U = j - y + 8
	m.StepsLeft = a - 1
	aR = Fn16529(m, g, U, y)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		d = g
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	aT = Fn16529(m, g, P, Q)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		d = g
		e = f
		goto b
	}
	if T != 0 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	aX = Fn16529(m, g, R, S)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		d = g
		e = f
		goto b
	}
	if q != 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	a1 = Fn16530(m, g, k, 0, c)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		d = g
		e = f
		goto b
	}
	if uint32(l2) < uint32(c) {
		goto D
	}
	z = c
E:
	if z != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	Fn16456(m, g)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if uint32(l2) <= uint32(c) {
		goto H
	}
	A = c
	r = l2 - c
	s = 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 16711935
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = base.I32_rotr(s, int32(24))&V | base.I32_rotr(s&V, int32(8))
	l = 0
	m.StepsLeft = a - 1
	h = Fn16526(m, N)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if h == 0 {
		goto J
	}
	if base.B2i32(O != 1) == 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	a7 = Fn16529(m, h, U, y)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		d = h
		e = l
		goto b
	}
	m.StepsLeft = a - 1
	a9 = Fn16529(m, h, P, Q)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		d = h
		e = l
		goto b
	}
	if T != 0 {
		goto M
	}
N:
	m.StepsLeft = a - 1
	bd = Fn16529(m, h, R, S)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		d = h
		e = l
		goto b
	}
	if q != 0 {
		goto O
	}
P:
	m.StepsLeft = a - 1
	bh = Fn16530(m, h, k, 0, c)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		d = h
		e = l
		goto b
	}
	if uint32(r) < uint32(c) {
		goto Q
	}
	B = c
R:
	if B != 0 {
		goto S
	}
T:
	m.StepsLeft = a - 1
	Fn16456(m, h)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	W = 1
	X = A + c
	if uint32(X) < uint32(l2) {
		A = X
		r = r - c
		s = s + W
		goto I
	}
	d = 0
	e = W
b:
	m.StepsLeft = a - 1
	Fn16456(m, d)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.G0 = j + 16
	Y = e
	C = c
	D = k
	goto e
l:
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aD != 0 {
		goto g
	}
	aE = base.I32_div_u_s(l2, c)
	bp = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+12)))
	if int64(uint64(base.I64_extend_i32_u(aE))>>(uint(bp)%64)) == 0 {
		goto g
	}
	J = 105
	goto m
r:
	L = l2 << 3
	q = base.I32_rotr(L&16711928, int32(8)) | base.I32_rotr(L, int32(24))&16711935
	goto s
t:
	t = c
	u = 0
	goto d
u:
	base.MemoryCopy(m, k, aK, x)
	goto v
w:
	d = 0
	e = f
	goto b
x:
	m.StepsLeft = a - 1
	aP = Fn16529(m, g, k, x)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = g
		e = f
		goto b
	}
	goto y
z:
	m.StepsLeft = a - 1
	aV = Fn16529(m, g, j+11, 1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		d = g
		e = f
		goto b
	}
	goto A
B:
	m.StepsLeft = a - 1
	aZ = Fn16529(m, g, j+12, 4)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		d = g
		e = f
		goto b
	}
	goto C
D:
	z = l2
	goto E
F:
	base.MemoryCopy(m, l1, k, z)
	goto G
H:
	d = 0
	e = 1
	goto b
J:
	d = 0
	e = l
	goto b
K:
	m.StepsLeft = a - 1
	a5 = Fn16529(m, h, k, c)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		d = h
		e = l
		goto b
	}
	goto L
M:
	m.StepsLeft = a - 1
	bb = Fn16529(m, h, j+11, 1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		d = h
		e = l
		goto b
	}
	goto N
O:
	m.StepsLeft = a - 1
	bf = Fn16529(m, h, j+12, 4)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		d = h
		e = l
		goto b
	}
	goto P
Q:
	B = r
	goto R
S:
	base.MemoryCopy(m, A+l1, k, B)
	goto T
}
func Fn19709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d6, h, d7, x, d8, d9, q, ea, eb, bN, ec, ed, ee, bO, ef int32
	var eg, eh, bP, ei, ej, ek, bQ, el, bR, em, en, y, S, bS, bT, bU int32
	var eo, bV, ep, bW, eq, bX, er, es, et, eu, T, U, V, bY, ev, d int32
	var z, i, ew, A, ex, bZ, ey, ez, eA, eB, W, n, b0, X, Y, Z int32
	var eC, b1, eD, aa, B, b2, b3, b4, ab, b5, b6, ac, ad, b7, b8, ae int32
	var af, b9, ag, ah, ca, ai, aj, cb, cc, cd, ce, cf, cg, ch, ci, eE int32
	var ak, cj, ck, al, cl, am, an, cm, ao, ap, cn, aq, ar, co, cp, as int32
	var at, au, av, eF, cq, eG, aw, C, cr, cs, ct, ax, cu, cv, ay, az int32
	var cw, cx, aA, aB, cy, aC, aD, cz, aE, aF, cA, cB, cC, cD, cE, cF int32
	var cG, cH, eH, aG, cI, cJ, aH, cK, aI, aJ, cL, aK, aL, cM, aM, aN int32
	var cN, cO, aO, aP, aQ, aR, eI, cP, eJ, aS, D, cQ, cR, cS, aT, cT int32
	var cU, aU, aV, cV, cW, aW, aX, cX, aY, aZ, cY, a0, a1, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, eK, a2, c7, c8, a3, c9, a4, a5, da, a6, a7 int32
	var db, a8, a9, dc, dd, ba, bb, bc, bd, eL, de, eM, be, E, df, dg int32
	var dh, bf, di, dj, bg, bh, dk, dl, bi, bj, dm, bk, bl, dn, bm, bn int32
	var do, dp, dq, dr, ds, dt, du, dv, eN, bo, dw, dx, bp, dy, bq, br int32
	var dz, bs, bt, dA, bu, bv, dB, dC, bw, r, dD, dE, bx, F, eO, G int32
	var dF, H, dG, dH, eP, dI, eQ, dJ, dK, I, by, dL, J, bz, eR, eS int32
	var dM, eT, dN, dO, o, eU, dP, K, dQ, l, eV, k, eW, eX, eY, eZ int32
	var e0, e1, dR, e2, c, e3, bA, e4, e, bB, e5, bC, e6, e7, e8, e9 int32
	var fa, dS, bD, fb, fc, fd, f, fe, bE, ff, bF, fg, fh, fi, fj, fk int32
	var dT, bG, fl, fm, fn, fo, fp, fq, s, fr, j, fs, dU, ft, fu, fv int32
	var t, dV, dW, bH, L, fw, N, dX, O, dY, dZ, fx, d0, fy, d1, d2 int32
	var P, bI, d3, Q, R, u, fz, fA, fB, d4, fC, g, fD, bJ, fE, bK int32
	var fF, fG, fH, fI, fJ, d5, bL, fK, fL, fM, fN, fO, bM, fP, v, w int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd int64
	_, _ = fo, fN
	p = 0
	d6 = m.G0
	h = d6 - 16
	m.G0 = h
	if l1&7 == p {
		goto u
	}
	if l1&4 == 0 {
		y = 1
		goto i
	}
	if l2 == 1 {
		goto v
	}
	m.StepsLeft = b - 1
	em = Fn15675(m, l0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	y = base.B2i32(em != 0)
i:
	S = 0
	bS = base.B2i32(l1&2 == S)
	if bS|base.B2i32(y == S) == S {
		goto w
	}
	U = y & bS
x:
	if l1&1 == 0 {
		K = U
		goto j
	}
	if U == 0 {
		w = p
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	bY = h + 8
	if bY != 0 {
		goto y
	}
z:
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 0 {
		K = V
		goto j
	}
	z = h + 12
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	m.StepsLeft = b - 1
	i = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if i != 0 {
		goto A
	}
	dP = p
B:
	K = base.B2i32(dP != 0)
j:
	dQ = 3
	if l1&dQ != dQ {
		goto C
	}
	if K == 0 {
		w = p
		goto c
	}
	l = 0
	eV = m.G0
	k = eV - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eW == l {
		v = l
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eX == 0 {
		v = l
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if eY == 0 {
		v = l
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if eZ == 0 {
		v = l
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn17177(m, e0, k+12, k+8)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	c = Fn17008(m, 100, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if c != 0 {
		goto D
	}
E:
	if c == 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fc == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8900074
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8854029
	*(*int32)(unsafe.Add(a, uint32(c))) = 8436616
	fd = m.G0
	f = fd - 32
	m.G0 = f
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fe != 0 {
		goto F
	}
	dT = 0
G:
	m.StepsLeft = b - 1
	Fn1833(m, f+12)
	a = m.M
	b = m.StepsLeft
	bG = c + dT*20
	fl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bG)+32)) = fl
	f4 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = f5
	m.G0 = f + 32
	fm = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c+16, fm)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
l:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	s = Fn15285(m, fq)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	j = Fn17706(m, 1)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if j == 0 {
		goto H
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	fu = Fn15686(m, s, l0, ft, j)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		Q = s
		R = j
		u = 0
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		goto I
	}
	dV = 0
J:
	if dV == 0 {
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bH != 0 {
		goto L
	}
	L = 1
M:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bH != fw {
		P = L
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dX < N {
		P = L
		goto f
	}
	if dX <= N {
		goto N
	}
O:
	if bH != 0 {
		goto P
	}
	d2 = -1
Q:
	P = d2
f:
	bI = P
m:
	Q = s
	R = j
	u = base.B2i32(bI == 0)
e:
	m.StepsLeft = b - 1
	Fn15312(m, R)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15289(m, Q)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fB == 0 {
		goto n
	}
	if u == 1 {
		goto R
	}
	d4 = 8633482
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	fC = m.G0
	g = fC - 32
	m.G0 = g
	fD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fD != 0 {
		goto T
	}
	d5 = 0
U:
	m.StepsLeft = b - 1
	Fn1833(m, g+12)
	a = m.M
	b = m.StepsLeft
	bL = c + d5*20
	fK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(bL)+32)) = fK
	gc = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = gd
	m.G0 = g + 32
	fL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	fN = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c+16, fL)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bM = 8709958
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
n:
	m.StepsLeft = b - 1
	Fn16327(m, c)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	v = u
d:
	m.G0 = k + 16
	w = base.B2i32(v != 0)
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return w
u:
	w = 1
	goto c
v:
	d7 = m.G0
	x = d7 - 16
	m.G0 = x
	m.StepsLeft = b - 1
	d8 = Fn15674(m, l0, x+12)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		goto V
	}
	bR = 0
W:
	m.G0 = x + 16
	y = base.B2i32(bR != 0)
	goto i
a:
	m.StepsLeft = b
	return 0
V:
	q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if q&1 != 0 {
		goto X
	}
Y:
	if q&8 != 0 {
		goto Z
	}
aa:
	if q&128 != 0 {
		goto ab
	}
ac:
	if q&256 != 0 {
		goto ad
	}
ae:
	bR = base.B2i32(q == 0)
	goto W
X:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414155)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 117, bN, bN)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414155)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 120, bO, bO)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414155)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bP = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 126, bP, bP)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8414155)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bQ = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 103, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto ae
w:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bT
	bU = h + 12
	if bU != 0 {
		goto af
	}
ag:
	bV = 0
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ep == bV {
		T = bV
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l0 != 0 {
		goto ah
	}
	bX = 0
ai:
	if bX != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	et = Fn15676(m, l0, bW)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	T = et
o:
	U = base.B2i32(T != 0)
	goto x
af:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eo
	goto ag
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bX = base.B2i32(3 < eq)
	goto ai
aj:
	m.StepsLeft = b - 1
	er = Fn15677(m, l0, bW, h+8)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	T = er
	goto o
y:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ev
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto ak
	}
	W = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == W {
		o = W
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b0 == 0 {
		goto al
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = bc - 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eL&4 != 0 {
		goto am
	}
	if bc == 0 {
		goto an
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(eN+bd<<2)))
	dw = 0
	dx = 16
	bp = int32(uint32(bo) >> (uint(dx) % 32))
	if bp != 0 {
		goto ao
	}
	dy = dw
ap:
	if bp != 0 {
		goto aq
	}
	bq = bo
ar:
	br = int32(uint32(bq) >> 8)
	if br != 0 {
		goto as
	}
	dz = 0
at:
	if br != 0 {
		goto au
	}
	bs = bq
av:
	bt = int32(uint32(bs) >> 4)
	if bt != 0 {
		goto aw
	}
	dA = 0
ax:
	if bt != 0 {
		goto ay
	}
	bu = bs
az:
	bv = int32(uint32(bu) >> 2)
	if bv != 0 {
		goto aA
	}
	dB = 0
aB:
	if bv != 0 {
		goto aC
	}
	dC = bu
aD:
	bw = bd<<5 | base.B2i32(bo != dw) | dy | dz | dA | dB + base.B2i32(1 < uint32(dC))
p:
	o = base.B2i32(bw == b0)
b:
	m.StepsLeft = b - 1
	Fn15312(m, i)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dP = o
	goto B
g:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if base.B2i32(J == bz)|base.B2i32(d == bz) != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	eR = Fn15329(m, d, 58525484)
	a = m.M
	b = m.StepsLeft
	if eR < 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	eS = Fn15329(m, d, J)
	a = m.M
	b = m.StepsLeft
	if eS < 0 {
		goto aG
	}
	dM = 32
aH:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	dN = dM | eT
aI:
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	dO = 0
aJ:
	o = base.B2i32(dO != 0)
	goto b
aK:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto aL
	}
	dD = 0
aM:
	if dD == 0 {
		goto aN
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bx != 0 {
		goto aO
	}
	F = 1
aP:
	eO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bx != eO {
		I = F
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dF < G {
		I = F
		goto h
	}
	if dF <= G {
		goto aQ
	}
aR:
	if bx != 0 {
		goto aS
	}
	dK = -1
aT:
	I = dK
h:
	by = I
q:
	if by < 0 {
		goto aU
	}
	dL = A
aV:
	J = dL
	goto g
ak:
	if l0 == 0 {
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bZ = ex
aX:
	if bZ == 0 {
		J = A
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ey == 0 {
		J = A
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	eA = Fn15389(m, i, 58525484, ez)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA != 0 {
		goto aK
	}
	o = 0
	goto b
aW:
	bZ = 0
	goto aX
al:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = Y - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if eC&4 != 0 {
		goto aY
	}
	if Y == 0 {
		goto aZ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(eE+Z<<2)))
	cj = 0
	ck = 16
	al = int32(uint32(ak) >> (uint(ck) % 32))
	if al != 0 {
		goto a0
	}
	cl = cj
a1:
	if al != 0 {
		goto a2
	}
	am = ak
a3:
	an = int32(uint32(am) >> 8)
	if an != 0 {
		goto a4
	}
	cm = 0
a5:
	if an != 0 {
		goto a6
	}
	ao = am
a7:
	ap = int32(uint32(ao) >> 4)
	if ap != 0 {
		goto a8
	}
	cn = 0
a9:
	if ap != 0 {
		goto ba
	}
	aq = ao
bb:
	ar = int32(uint32(aq) >> 2)
	if ar != 0 {
		goto bc
	}
	co = 0
bd:
	if ar != 0 {
		goto be
	}
	cp = aq
bf:
	as = Z<<5 | base.B2i32(ak != cj) | cl | cm | cn | co + base.B2i32(1 < uint32(cp))
r:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = au - 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eF&4 != 0 {
		goto bg
	}
	if au == 0 {
		goto bh
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(eH+av<<2)))
	cI = 0
	cJ = 16
	aH = int32(uint32(aG) >> (uint(cJ) % 32))
	if aH != 0 {
		goto bi
	}
	cK = cI
bj:
	if aH != 0 {
		goto bk
	}
	aI = aG
bl:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto bm
	}
	cL = 0
bn:
	if aJ != 0 {
		goto bo
	}
	aK = aI
bp:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto bq
	}
	cM = 0
br:
	if aL != 0 {
		goto bs
	}
	aM = aK
bt:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto bu
	}
	cN = 0
bv:
	if aN != 0 {
		goto bw
	}
	cO = aM
bx:
	aO = av<<5 | base.B2i32(aG != cI) | cK | cL | cM | cN + base.B2i32(1 < uint32(cO))
s:
	if as <= aO {
		o = W
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = aQ - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eI&4 != 0 {
		goto by
	}
	if aQ == 0 {
		goto bz
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(eK+aR<<2)))
	c7 = 0
	c8 = 16
	a3 = int32(uint32(a2) >> (uint(c8) % 32))
	if a3 != 0 {
		goto bA
	}
	c9 = c7
bB:
	if a3 != 0 {
		goto bC
	}
	a4 = a2
bD:
	a5 = int32(uint32(a4) >> 8)
	if a5 != 0 {
		goto bE
	}
	da = 0
bF:
	if a5 != 0 {
		goto bG
	}
	a6 = a4
bH:
	a7 = int32(uint32(a6) >> 4)
	if a7 != 0 {
		goto bI
	}
	db = 0
bJ:
	if a7 != 0 {
		goto bK
	}
	a8 = a6
bL:
	a9 = int32(uint32(a8) >> 2)
	if a9 != 0 {
		goto bM
	}
	dc = 0
bN:
	if a9 != 0 {
		goto bO
	}
	dd = a8
bP:
	ba = aR<<5 | base.B2i32(a2 != c7) | c9 | da | db | dc + base.B2i32(1 < uint32(dd))
t:
	o = base.B2i32(1 < ba)
	goto b
aY:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < b1 {
		goto bQ
	}
	ch = X
bR:
	if Y != 0 {
		goto bS
	}
	ci = 0
bT:
	as = ci
	goto r
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = eD
	B = Z
	b2 = X
	b3 = b1
	b4 = X
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto bV
	}
	ab = -1
bW:
	b5 = 0
	b6 = 16
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = int32(uint32(ac) >> (uint(b6) % 32))
	if ad != 0 {
		goto bX
	}
	b7 = b5
bY:
	b8 = 0
	if ad != 0 {
		goto bZ
	}
	ae = ac
b0:
	af = int32(uint32(ae) >> 8)
	if af != 0 {
		goto b1
	}
	b9 = b8
b2:
	if af != 0 {
		goto b3
	}
	ag = ae
b4:
	ah = int32(uint32(ag) >> 4)
	if ah != 0 {
		goto b5
	}
	ca = 0
b6:
	if ah != 0 {
		goto b7
	}
	ai = ag
b8:
	aj = int32(uint32(ai) >> 2)
	if aj != 0 {
		goto b9
	}
	cb = 0
ca:
	if aj != 0 {
		goto cb
	}
	cc = ai
cc:
	if B != 0 {
		goto cd
	}
	cd = b7 | base.B2i32(ac != b8) | b9 | ca | cb + base.B2i32(1 < uint32(cc))
ce:
	ce = (ab^-1)&32 + b2 + cd
	cf = 1
	cg = b3 - cf
	if cg != 0 {
		aa = aa + 4
		B = B - cf
		b2 = ce
		b3 = cg
		b4 = ab
		goto bU
	}
	ch = ce
	goto bR
bV:
	ab = b4
	goto bW
bX:
	b7 = b6
	goto bY
bZ:
	ae = ad
	goto b0
b1:
	b9 = 8
	goto b2
b3:
	ag = af
	goto b4
b5:
	ca = 4
	goto b6
b7:
	ai = ah
	goto b8
b9:
	cb = 2
	goto ca
cb:
	cc = aj
	goto cc
cd:
	cd = b5
	goto ce
bS:
	ci = ch
	goto bT
aZ:
	as = 0
	goto r
a0:
	cl = ck
	goto a1
a2:
	am = al
	goto a3
a4:
	cm = 8
	goto a5
a6:
	ao = an
	goto a7
a8:
	cn = 4
	goto a9
ba:
	aq = ap
	goto bb
bc:
	co = 2
	goto bd
be:
	cp = ar
	goto bf
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cq {
		goto cf
	}
	cG = at
cg:
	if au != 0 {
		goto ch
	}
	cH = 0
ci:
	aO = cH
	goto s
cf:
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = eG
	C = av
	cr = at
	cs = cq
	ct = at
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto ck
	}
	ax = -1
cl:
	cu = 0
	cv = 16
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = int32(uint32(ay) >> (uint(cv) % 32))
	if az != 0 {
		goto cm
	}
	cw = cu
cn:
	cx = 0
	if az != 0 {
		goto co
	}
	aA = ay
cp:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto cq
	}
	cy = cx
cr:
	if aB != 0 {
		goto cs
	}
	aC = aA
ct:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto cu
	}
	cz = 0
cv:
	if aD != 0 {
		goto cw
	}
	aE = aC
cx:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto cy
	}
	cA = 0
cz:
	if aF != 0 {
		goto cA
	}
	cB = aE
cB:
	if C != 0 {
		goto cC
	}
	cC = cw | base.B2i32(ay != cx) | cy | cz | cA + base.B2i32(1 < uint32(cB))
cD:
	cD = (ax^-1)&32 + cr + cC
	cE = 1
	cF = cs - cE
	if cF != 0 {
		aw = aw + 4
		C = C - cE
		cr = cD
		cs = cF
		ct = ax
		goto cj
	}
	cG = cD
	goto cg
ck:
	ax = ct
	goto cl
cm:
	cw = cv
	goto cn
co:
	aA = az
	goto cp
cq:
	cy = 8
	goto cr
cs:
	aC = aB
	goto ct
cu:
	cz = 4
	goto cv
cw:
	aE = aD
	goto cx
cy:
	cA = 2
	goto cz
cA:
	cB = aF
	goto cB
cC:
	cC = cu
	goto cD
ch:
	cH = cG
	goto ci
bh:
	aO = 0
	goto s
bi:
	cK = cJ
	goto bj
bk:
	aI = aH
	goto bl
bm:
	cL = 8
	goto bn
bo:
	aK = aJ
	goto bp
bq:
	cM = 4
	goto br
bs:
	aM = aL
	goto bt
bu:
	cN = 2
	goto bv
bw:
	cO = aN
	goto bx
by:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cP {
		goto cE
	}
	c5 = aP
cF:
	if aQ != 0 {
		goto cG
	}
	c6 = 0
cH:
	ba = c6
	goto t
cE:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = eJ
	D = aR
	cQ = aP
	cR = cP
	cS = aP
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto cJ
	}
	aT = -1
cK:
	cT = 0
	cU = 16
	aU = *(*int32)(unsafe.Add(a, uint32(aS)))
	aV = int32(uint32(aU) >> (uint(cU) % 32))
	if aV != 0 {
		goto cL
	}
	cV = cT
cM:
	cW = 0
	if aV != 0 {
		goto cN
	}
	aW = aU
cO:
	aX = int32(uint32(aW) >> 8)
	if aX != 0 {
		goto cP
	}
	cX = cW
cQ:
	if aX != 0 {
		goto cR
	}
	aY = aW
cS:
	aZ = int32(uint32(aY) >> 4)
	if aZ != 0 {
		goto cT
	}
	cY = 0
cU:
	if aZ != 0 {
		goto cV
	}
	a0 = aY
cW:
	a1 = int32(uint32(a0) >> 2)
	if a1 != 0 {
		goto cX
	}
	cZ = 0
cY:
	if a1 != 0 {
		goto cZ
	}
	c0 = a0
c0:
	if D != 0 {
		goto c1
	}
	c1 = cV | base.B2i32(aU != cW) | cX | cY | cZ + base.B2i32(1 < uint32(c0))
c2:
	c2 = (aT^-1)&32 + cQ + c1
	c3 = 1
	c4 = cR - c3
	if c4 != 0 {
		aS = aS + 4
		D = D - c3
		cQ = c2
		cR = c4
		cS = aT
		goto cI
	}
	c5 = c2
	goto cF
cJ:
	aT = cS
	goto cK
cL:
	cV = cU
	goto cM
cN:
	aW = aV
	goto cO
cP:
	cX = 8
	goto cQ
cR:
	aY = aX
	goto cS
cT:
	cY = 4
	goto cU
cV:
	a0 = aZ
	goto cW
cX:
	cZ = 2
	goto cY
cZ:
	c0 = a1
	goto c0
c1:
	c1 = cT
	goto c2
cG:
	c6 = c5
	goto cH
bz:
	ba = 0
	goto t
bA:
	c9 = c8
	goto bB
bC:
	a4 = a3
	goto bD
bE:
	da = 8
	goto bF
bG:
	a6 = a5
	goto bH
bI:
	db = 4
	goto bJ
bK:
	a8 = a7
	goto bL
bM:
	dc = 2
	goto bN
bO:
	dd = a9
	goto bP
am:
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < de {
		goto c3
	}
	du = bb
c4:
	if bc != 0 {
		goto c5
	}
	dv = 0
c6:
	bw = dv
	goto p
c3:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eM
	E = bd
	df = bb
	dg = de
	dh = bb
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto c8
	}
	bf = -1
c9:
	di = 0
	dj = 16
	bg = *(*int32)(unsafe.Add(a, uint32(be)))
	bh = int32(uint32(bg) >> (uint(dj) % 32))
	if bh != 0 {
		goto da
	}
	dk = di
db:
	dl = 0
	if bh != 0 {
		goto dc
	}
	bi = bg
dd:
	bj = int32(uint32(bi) >> 8)
	if bj != 0 {
		goto de
	}
	dm = dl
df:
	if bj != 0 {
		goto dg
	}
	bk = bi
dh:
	bl = int32(uint32(bk) >> 4)
	if bl != 0 {
		goto di
	}
	dn = 0
dj:
	if bl != 0 {
		goto dk
	}
	bm = bk
dl:
	bn = int32(uint32(bm) >> 2)
	if bn != 0 {
		goto dm
	}
	do = 0
dn:
	if bn != 0 {
		goto do
	}
	dp = bm
dp:
	if E != 0 {
		goto dq
	}
	dq = dk | base.B2i32(bg != dl) | dm | dn | do + base.B2i32(1 < uint32(dp))
dr:
	dr = (bf^-1)&32 + df + dq
	ds = 1
	dt = dg - ds
	if dt != 0 {
		be = be + 4
		E = E - ds
		df = dr
		dg = dt
		dh = bf
		goto c7
	}
	du = dr
	goto c4
c8:
	bf = dh
	goto c9
da:
	dk = dj
	goto db
dc:
	bi = bh
	goto dd
de:
	dm = 8
	goto df
dg:
	bk = bj
	goto dh
di:
	dn = 4
	goto dj
dk:
	bm = bl
	goto dl
dm:
	do = 2
	goto dn
do:
	dp = bn
	goto dp
dq:
	dq = di
	goto dr
c5:
	dv = du
	goto c6
an:
	bw = 0
	goto p
ao:
	dy = dx
	goto ap
aq:
	bq = bp
	goto ar
as:
	dz = 8
	goto at
au:
	bs = br
	goto av
aw:
	dA = 4
	goto ax
ay:
	bu = bt
	goto az
aA:
	dB = 2
	goto aB
aC:
	dC = bv
	goto aD
aL:
	dD = i
	goto aM
aN:
	if i != 0 {
		goto ds
	}
	dE = base.B2i32(r != 0)
dt:
	by = dE
	goto q
ds:
	dE = -1
	goto dt
aO:
	F = -1
	goto aP
aQ:
	H = G<<2 - 4
	dG = G + 1
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = dG - 1
	if dH <= 0 {
		goto dv
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i)))
	dI = *(*int32)(unsafe.Add(a, uint32(eP+H)))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dJ = *(*int32)(unsafe.Add(a, uint32(eQ+H)))
	if uint32(dJ) < uint32(dI) {
		I = F
		goto h
	}
	if uint32(dJ) <= uint32(dI) {
		H = H - 4
		dG = dH
		goto du
	}
	goto aR
dv:
	by = 0
	goto q
aS:
	dK = 1
	goto aT
aU:
	dL = i
	goto aV
aE:
	dN = 64
	goto aI
aF:
	dM = 16
	goto aH
aG:
	dO = 1
	goto aJ
C:
	w = K
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dR
	bA = 9104388
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	e4 = m.G0
	e = e4 - 32
	m.G0 = e
	if dR != 0 {
		goto dw
	}
	dS = 0
dx:
	m.StepsLeft = b - 1
	Fn1833(m, e+12)
	a = m.M
	b = m.StepsLeft
	bD = c + dS*20
	fb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(bD)+32)) = fb
	fW = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = fX
	m.G0 = e + 32
	goto E
dw:
	bB = e + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = 0
	m.StepsLeft = b - 1
	Fn17094(m, bB, 8694523, e5, bC)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e6
	fQ = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn17094(m, bB, 8701532, e7, bC)
	a = m.M
	b = m.StepsLeft
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e8
	fS = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = fT
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17094(m, bB, 8818959, e9, bC)
	a = m.M
	b = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fa
	fU = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fV
	dS = 3
	goto dx
k:
	d3 = 0
	Q = d3
	R = p
	u = d3
	goto e
F:
	bE = f + 12
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = 0
	m.StepsLeft = b - 1
	Fn17094(m, bE, 8694523, ff, bF)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fg
	fY = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fZ
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn17094(m, bE, 8701532, fh, bF)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fi
	f0 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17094(m, bE, 8818959, fj, bF)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fk
	f2 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f3
	dT = 3
	goto G
H:
	dU = 0
	Q = s
	R = dU
	u = dU
	goto e
I:
	dV = j
	goto J
K:
	if j != 0 {
		goto dy
	}
	dW = base.B2i32(t != 0)
dz:
	bI = dW
	goto m
dy:
	dW = -1
	goto dz
L:
	L = -1
	goto M
N:
	O = N<<2 - 4
	dY = N + 1
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = dY - 1
	if dZ <= 0 {
		goto dB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	d0 = *(*int32)(unsafe.Add(a, uint32(fx+O)))
	fy = *(*int32)(unsafe.Add(a, uint32(t)))
	d1 = *(*int32)(unsafe.Add(a, uint32(fy+O)))
	if uint32(d1) < uint32(d0) {
		P = L
		goto f
	}
	if uint32(d1) <= uint32(d0) {
		O = O - 4
		dY = dZ
		goto dA
	}
	goto O
dB:
	bI = 0
	goto m
P:
	d2 = 1
	goto Q
R:
	d4 = 8486052
	goto S
T:
	bJ = g + 12
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = 0
	m.StepsLeft = b - 1
	Fn17094(m, bJ, 8694523, fE, bK)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fF
	f6 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f7
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn17094(m, bJ, 8701532, fG, bK)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fH
	f8 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f9
	fI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17094(m, bJ, 8818959, fI, bK)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fJ
	ga = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gb
	d5 = 3
	goto U
}
func Fn20065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, as, c, f, at, au, y, av, u, aw, ax, ay, z, az, aA, aB int32
	var aC, A, aD, aE, aF, B, aG, l, n, o, C, D, aH, g, aI, aJ int32
	var aK, E, aL, v, aM, aN, aO, F, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, G, aZ, a0, H, I, J, K, a1, a2, j, L, a3, N, O int32
	var a4, P, Q, R, a5, a6, p, a7, q, a8, a9, ba, bb, bc, bd, be int32
	var bf, S, T, U, bg, V, W, bh, X, Y, Z, aa, bi, bj, ab, h int32
	var bk, bl, bm, bn, ac, bo, r, i, w, s, x, ad, ae, af, ag, t int32
	var bp, bq, br, ah, bs, bt, bu, ai, bv, bw, bx, by, bz, bA, bB, aj int32
	var bC, ak, bD, k, bE, bF, d, al, am, bG, an, ao, ap, aq, bH, bI int32
	var ar, bJ, bK int64
	_ = bE
	e = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(f) < uint32(l1) {
		goto g
	}
	if l3 != 0 {
		goto h
	}
	u = 29
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(aw) < uint32(u) {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aA {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 185, B, B)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = e
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != 0 {
		goto m
	}
n:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.G0 = c + 16
	m.StepsLeft = b
	return base.B2i32(bI == 1)
g:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 181, y, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	u = l4
	goto i
j:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 195, z, z)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = e
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o != 0 {
		goto o
	}
	H = l
	I = f
	J = n
p:
	r = H
	i = e
	w = I
	s = J
d:
	x = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ae = ad + x
	if uint32(ae) <= uint32(x) {
		goto q
	}
	af = ae
r:
	if ad != 0 {
		goto s
	}
	ag = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ag
	m.StepsLeft = b - 1
	t = Fn20069(m, l0, c+8, w, s, r, l2)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if base.B2i32(uint32(s) <= uint32(t))&base.B2i32(uint32(t) <= uint32(r)) == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l3 != 0 {
		goto v
	}
	ai = 25204048
w:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, bt, t, bu, i, ai, u)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn20070(m, l0, by, t)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if bw == 0 {
		goto x
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ak
	bD = m.G0
	k = bD - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	ar = 1000000000
	m.StepsLeft = b - 1
	bE = Fn26091(m, 0, ar, k+8)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bK = base.I64_div_u_s(bJ, ar)
	m.G0 = k + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bK
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bF
	d = i
	goto b
l:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 192, A, A)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = e
	goto b
y:
	K = c + 12
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = a3
A:
	m.StepsLeft = b - 1
	O = Fn16799(m, N, 6)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if O == 0 {
		h = e
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Q == 0 {
		goto c
	}
	R = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, P, R, R, a5, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn17007(m, p, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a9, q, 0, ba, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == p {
		goto B
	}
	m.StepsLeft = b - 1
	Fn17011(m, q, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	S = 4
	T = O + S
	U = j + 8
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	V = bg + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	*(*int32)(unsafe.Add(a, uint32(U|S))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W == 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bh
D:
	Y = *(*int32)(unsafe.Add(a, _consts[97]))
	if Y != 0 {
		aa = Y
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	if Z != 0 {
		aa = Z
		goto f
	}
	ab = 0
E:
	h = ab
e:
	m.G0 = j + 16
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(bk) <= uint32(h) {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 190, ac, ac)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = h
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if D != 0 {
		goto H
	}
	if C == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	H = a0 + l
	I = int32(uint32(f)>>1) + f
	J = n + o
	goto p
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, C, 0, f, o, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if g == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	v = Fn17007(m, g, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if v == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aQ, v, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == g {
		goto K
	}
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 190, G, G)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = g
	goto b
I:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 190, E, E)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = e
	goto b
J:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 190, F, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = g
	goto b
K:
	r = l
	i = g
	w = f
	s = n
	goto d
z:
	N = 0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	h = p
	goto e
C:
	X = 0
	goto D
f:
	m.StepsLeft = b - 1
	bi = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, X, K, o, a1, U, 8)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ab = bi
	goto E
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(h) <= uint32(bl) {
		r = l
		i = h
		w = f
		s = n
		goto d
	}
	goto G
q:
	af = x
	goto r
s:
	ag = af
	goto t
u:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 189, ah, ah)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = i
	goto b
v:
	ai = l3
	goto w
x:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8688342)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 188, aj, aj)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = i
	goto b
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am == 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bG
M:
	ao = *(*int32)(unsafe.Add(a, _consts[99]))
	if ao == 0 {
		goto N
	}
	aq = ao
O:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32, int32))(m, an, al, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
P:
	goto n
L:
	an = 0
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, _consts[100]))
	if ap == 0 {
		goto P
	}
	aq = ap
	goto O
}
func Fn20466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, a5, a6, W, a7, X, a8, w, Y, Z, a9, aa, ab, x, ac int64
	var ad, ae, ba, bb, af, bc, ag, bd, y, ah, ai, be, aj, ak, p, z int64
	var n, bf, bg, bh, c, o, bi, al, e, bj, bk, am, bl, an, bm, d int32
	var i, bn, A, q, bo, bp, bq, br, bs, bt, ao, B, ap, aq, bu, bv int32
	var bw, ar, as, at, au, av, r, aw, j, ax, s, C, ay, k, az, aA int32
	var aB, aC, aD, D, aE, aF, aG, E, aH, aI, aJ, l, aK, aL, aM, aN int32
	var F, aO, aP, aQ, G, t, bx, by, bz, bA, bB, aR, aS, bC, bD, H int32
	var f, aT, I, aU, aV, u, J, bE, bF, aW, aX, aY, K, L, N, O int32
	var bG, bH, bI, bJ, bK, aZ, P, Q, R, a0, a1, a2, S, a3, T, a4 int32
	var bL, bM, g, bN, bO, h, bP, bQ, v int32
	U = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	bh = m.G0
	c = bh - 1168
	m.G0 = c
	m.StepsLeft = a - 1
	o = Fn20460(m, l3, l4, l0+8, bf, bg, c, c+1036)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+1036))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	bj = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if bj == 0 {
		goto g
	}
	d = 0
	if l2 < d {
		h = d
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+144))
	bn = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if l2 != bn {
		h = d
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(l2) < uint32(A) {
		h = d
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+148))
	bo = *(*int32)(unsafe.Add(b, uint32(e)+152))
	bp = *(*int32)(unsafe.Add(b, uint32(i)+32))
	bq = *(*int32)(unsafe.Add(b, uint32(i)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+1132)) = l2 - A
	*(*int32)(unsafe.Add(b, uint32(c)+1128)) = l1 + A
	br = *(*int32)(unsafe.Add(b, uint32(q)+36))
	m.StepsLeft = a - 1
	m.T0[br].(func(*base.Module, int32))(m, c+1136)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(b, uint32(e)+144))
	ao = *(*int32)(unsafe.Add(b, uint32(bt)+12))
	B = e + ao<<1
	ap = e + ao*3
	aq = c + 1072
	bu = *(*int32)(unsafe.Add(b, uint32(bo)))
	m.StepsLeft = a - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, n, l1, B, ap, o, al, aq, 49)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		g = d
		goto b
	}
	ar = bp*bq + 7
	if 399 < uint32(ar) {
		g = d
		goto b
	}
	as = 3
	at = int32(uint32(ar) >> (uint(as) % 32))
	au = 49 - at
	av = *(*int32)(unsafe.Add(b, uint32(i)+16))
	r = *(*int32)(unsafe.Add(b, uint32(i)+24))
	aw = av - r + 7
	j = int32(uint32(aw) >> (uint(as) % 32))
	if uint32(au) < uint32(j) {
		g = d
		goto b
	}
	ax = r + 7
	s = int32(uint32(ax) >> 3)
	if uint32(au-j) < uint32(s) {
		g = d
		goto b
	}
	C = aq + at
	if j != 0 {
		goto h
	}
	x = 0
i:
	E = 0
	if s != 0 {
		goto j
	}
	G = E
k:
	t = c + 1136
	bx = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[bx].(func(*base.Module, int32, int64))(m, t, x)
	b = m.M
	a = m.StepsLeft
	by = *(*int32)(unsafe.Add(b, uint32(q)+8))
	m.StepsLeft = a - 1
	m.T0[by].(func(*base.Module, int32, int32))(m, t, 3)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(b, uint32(q)+12))
	m.StepsLeft = a - 1
	m.T0[bA].(func(*base.Module, int32, int32))(m, t, G)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aR = c + 1128
	aS = c + 1040
	m.StepsLeft = a - 1
	bC = Fn20459(m, n, aR, c+1072, B, t, aS)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		g = E
		goto b
	}
	H = m.G0
	f = H + -64
	m.G0 = f
	aT = *(*int32)(unsafe.Add(b, uint32(n)))
	I = *(*int32)(unsafe.Add(b, uint32(aT)+144))
	aU = *(*int32)(unsafe.Add(b, uint32(I)+20))
	aV = *(*int32)(unsafe.Add(b, uint32(I)+24))
	u = *(*int32)(unsafe.Add(b, uint32(I)+12))
	J = *(*int32)(unsafe.Add(b, uint32(aT)+148))
	bE = *(*int32)(unsafe.Add(b, uint32(J)+36))
	m.StepsLeft = a - 1
	m.T0[bE].(func(*base.Module, int32))(m, H+-32)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if u != 0 {
		goto l
	}
m:
	if aU != 0 {
		goto n
	}
o:
	P = 0
	if u == P {
		T = P
		goto e
	}
	Q = f
	R = ap
	a0 = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if a1 == a2 {
		goto q
	}
	T = a1 - a2
e:
	a4 = base.B2i32(T == 0)
r:
	m.StepsLeft = a - 1
	Fn17014(m, f, 32)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.G0 = f - -64
	if a4 == 0 {
		g = E
		goto b
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+1132))
	g = base.B2i32(bM == 0)
b:
	m.StepsLeft = a - 1
	Fn17014(m, c+1072, 49)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17014(m, c+1040, 32)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = g
c:
	if l3 == o {
		v = h
		goto d
	}
	if c != o {
		goto s
	}
	m.StepsLeft = a - 1
	Fn17014(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	v = h
d:
	m.G0 = c + 1168
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
f:
	v = 0
	goto d
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, am, 8636049)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 128, an, an)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	h = am
	goto c
h:
	ay = j & 3
	if 32 <= uint32(aw) {
		goto t
	}
	aD = C
	Y = U
u:
	D = aD
	aE = ay
	Z = Y
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(D))))
	aa = a9 | Z<<8
	aF = 1
	aG = aE - aF
	if aG != 0 {
		D = D + aF
		aE = aG
		Z = aa
		goto v
	}
	ab = aa
w:
	x = ab & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(r-av - -64))%64))
	goto i
t:
	k = C
	az = j & 536870908
	V = U
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int64(*(*uint8)(unsafe.Add(b, uint32(k+3))))
	a6 = int64(*(*uint8)(unsafe.Add(b, uint32(k+1))))
	W = 16
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(k))))
	X = 8
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(k+2))))
	w = a5 | ((a6|(V<<(uint(W)%64)|a7<<(uint(X)%64)))<<(uint(W)%64) | a8<<(uint(X)%64))
	aA = 4
	aB = k + aA
	aC = az - aA
	if aC != 0 {
		k = aB
		az = aC
		V = w
		goto x
	}
	if ay == 0 {
		ab = w
		goto w
	}
	aD = aB
	Y = w
	goto u
j:
	aH = C + j
	ac = -1
	aI = s & 3
	ad = 0
	if 32 <= uint32(ax) {
		goto y
	}
	aN = aH
	ah = ad
z:
	F = aN
	aO = aI
	ai = ah
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int64(*(*uint8)(unsafe.Add(b, uint32(F))))
	aj = be | ai<<8
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		F = F + aP
		aO = aQ
		ai = aj
		goto A
	}
	ak = aj
B:
	G = base.I32_wrap_i64(ak & (ac<<(uint(base.I64_extend_i32_u(r))%64) ^ ac))
	goto k
y:
	aJ = s & 536870908
	l = aH
	ae = ad
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int64(*(*uint8)(unsafe.Add(b, uint32(l+3))))
	bb = int64(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	af = 16
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(l))))
	ag = 8
	bd = int64(*(*uint8)(unsafe.Add(b, uint32(l+2))))
	y = ba | ((bb|(ae<<(uint(af)%64)|bc<<(uint(ag)%64)))<<(uint(af)%64) | bd<<(uint(ag)%64))
	aK = 4
	aL = l + aK
	aM = aJ - aK
	if aM != 0 {
		aJ = aM
		l = aL
		ae = y
		goto C
	}
	if aI == 0 {
		ak = y
		goto B
	}
	aN = aL
	ah = y
	goto z
l:
	base.MemoryCopy(m, f, aS, u)
	goto m
n:
	aW = -1
	aX = 0
	K = G
	N = aX
	z = x
	aY = K
	L = N
	p = z
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = H + -32
	bG = *(*int32)(unsafe.Add(b, uint32(J)))
	m.StepsLeft = a - 1
	m.T0[bG].(func(*base.Module, int32, int32))(m, O, L)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(J)+4))
	m.StepsLeft = a - 1
	m.T0[bI].(func(*base.Module, int32, int64))(m, O, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bJ = Fn18862(m, n, aY, aR, f, B, O, f)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		a4 = aX
		goto r
	}
	aZ = L + 1
	if aU != aZ {
		K = base.I32_wrap_i64(p) & int32(int64(aW<<(uint(aV)%32))^int64(aW))
		N = aZ
		z = int64(uint64(p) >> (uint(base.I64_extend_i32_u(aV)) % 64))
		aY = K
		L = N
		p = z
		goto D
	}
	goto o
q:
	S = 1
	a3 = a0 - S
	if a3 != 0 {
		Q = Q + S
		R = R + S
		a0 = a3
		goto p
	}
	T = P
	goto e
s:
	m.StepsLeft = a - 1
	Fn17013(m, o, al, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	v = h
	goto d
}
func Fn20788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ax, b, ay, d, e, l, s, az, n, z, A, B, C, t, D int32
	var k, aA, aB, u, E, F, G, H, I, J, aC, aD, K, v, L, h int32
	var aE, N, aF, f, i, O, P, Q, R, aG, aH, aI, S, aJ, aK, T int32
	var aL, U, j, V, o, W, X, aM, Y, aN, Z, aa, w, aO, ab, aP int32
	var ac, aQ, aR, aS, ad, aT, aU, ae, aV, af, aW, aX, aY, aZ, ag, a0 int32
	var ah, ai, aj, ak, al, a1, am, a2, an, p, ao, a3, a4, a5, ap, a6 int32
	var a7, aq, ar, a8, as, a9, q, x, ba, at, bb, au, bc, g int32
	var av, aw, y int64
	_ = a7
	r = 0
	ax = m.G0
	b = ax - 48
	m.G0 = b
	if l0 == r {
		goto c
	}
	if l1 == 0 {
		goto f
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if ay == 0 {
		g = r
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = -1
	s = r
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(az+s<<1))))
	if n <= l {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 1
	B = l + A
	C = 3
	t = z + B<<(uint(C)%32)
	av = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_wrap_i64(av)<<(uint(e)%32) - d
	D = base.I32_wrap_i64(int64(uint64(av)>>32))<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	k = z + n<<(uint(C)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = u + B
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F&A == 0 {
		goto h
	}
	v = t
	L = E
	h = k
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	N = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b+32, l2)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if N != 0 {
		g = N
		goto a
	}
	if uint32(v) < uint32(h) {
		goto j
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	at = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, b+32, l2)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if at != 0 {
		g = at
		goto a
	}
e:
	au = s + 1
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(au) < uint32(bc) {
		l = n
		s = au
		goto g
	}
	g = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return g
c:
	g = 20
	goto a
f:
	g = 6
	goto a
h:
	G = aB<<(uint(e)%32) - d
	H = aA<<(uint(e)%32) - d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u+n))))
	if I&1 != 0 {
		goto l
	}
	if (I^F)&2 != 0 {
		goto c
	}
	J = 2
	aC = base.I32_div_s(G+D, J)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = base.I32_div_s(H+base.I32_wrap_i64(aw), J)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	K = k
m:
	v = t - 8
	L = u + l
	h = K
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	K = k - 8
	goto m
b:
	m.StepsLeft = c
	return 0
j:
	f = v
	i = L
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = f + 8
	P = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if Q&P != 0 {
		goto o
	}
	R = Q & 2
p:
	switch R {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	af = f + 16
	if uint32(h) < uint32(af) {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if aW&3 != 2 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX<<(uint(e)%32) - d
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY<<(uint(e)%32) - d
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = aZ<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ah = a0<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = f + 24
	if uint32(ai) <= uint32(h) {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	as = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+24, b+16, b+32, l2)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if as == 0 {
		goto e
	}
	g = as
	goto a
d:
	if uint32(q) < uint32(h) {
		f = q
		i = x
		goto n
	}
	goto k
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = aK<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = aL<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if uint32(O) < uint32(h) {
		goto t
	}
u:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ae = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, b+40, b+32, l2)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if ae == 0 {
		goto e
	}
	g = ae
	goto a
r:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG<<(uint(e)%32) - d
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH<<(uint(e)%32) - d
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	S = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, b+24, l2)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if S != 0 {
		g = S
		goto a
	}
	q = O
	x = i + 1
	goto d
o:
	R = P
	goto p
t:
	j = f + 16
	V = U
	o = i + 2
	W = T
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = aM<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = aN<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	aa = 1
	if X&aa != 0 {
		goto w
	}
	w = X & 2
x:
	if w != 0 {
		goto y
	}
	ac = 2
	aQ = base.I32_div_s(V+Z, ac)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = base.I32_div_s(W+Y, ac)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ad = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, b+40, b+16, l2)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ad != 0 {
		g = ad
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	if uint32(j) < uint32(h) {
		j = j + 8
		V = base.I32_wrap_i64(int64(uint64(y) >> 32))
		o = o + 1
		W = base.I32_wrap_i64(y)
		goto v
	}
	goto u
w:
	w = aa
	goto x
y:
	if w != 1 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	ab = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, b+40, b+24, l2)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if ab == 0 {
		q = j
		x = o
		goto d
	}
	g = ab
	goto a
s:
	aj = 3
	ak = i + aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = a1<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	an = a2<<(uint(e)%32) - d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	p = al & aj
	if p == 2 {
		goto z
	}
	if al&1 == 0 {
		goto c
	}
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	ap = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+24, b+16, b+8, l2)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if ap != 0 {
		g = ap
		goto a
	}
	a7 = base.B2i32(p == 2)
	if p == 2 {
		goto B
	}
	aq = ai
C:
	if p == 2 {
		goto D
	}
	ar = ak
E:
	q = aq
	x = ar
	goto d
z:
	ao = 2
	a3 = base.I32_div_s(an+ah, ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	a4 = base.I32_div_s(ag+am, ao)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	goto A
B:
	aq = af
	goto C
D:
	ar = i + 2
	goto E
}
func Fn21195(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var U, d, f, aT, l, V, W, n, o, X, Y, p, q, Z, aa, r int32
	var s, ab, ac, t, ad, ae, af, ag, ah, u, v, ai, aj, w, x, ak int32
	var al, y, z, am, an, A, ao, ap, B, aq, ar, C, as, D, at, au int32
	var E, g, F, av, G, e, aw, ax, ay, aU, H, I, az, aA, aV, aW int32
	var aB, J, h, aC, aD, aX, K, L, aE, i, aF, N, aG, O, aH, aI int32
	var P, aJ, aK, j, aL, aY, aZ, aM, aN, aO, aP, Q, R, aQ, k, aR int32
	var S, a0, a1, a2, c, aS, T int32
	_ = aX
	U = 0
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if d != 117 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f != 110 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aT != 105 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((l-71)&255) < 250 {
		goto g
	}
	V = l - 55
h:
	W = l - 48
	if 9 < uint32(W) {
		goto i
	}
	n = W
j:
	if 15 < uint32(n) {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((o-71)&255) < 250 {
		goto k
	}
	X = o - 55
l:
	Y = o - 48
	if 9 < uint32(Y) {
		goto m
	}
	p = Y
n:
	if 15 < uint32(p) {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((q-71)&255) < 250 {
		goto o
	}
	Z = q - 55
p:
	aa = q - 48
	if 9 < uint32(aa) {
		goto q
	}
	r = aa
r:
	if 15 < uint32(r) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((s-71)&255) < 250 {
		goto s
	}
	ab = s - 55
t:
	ac = s - 48
	if 9 < uint32(ac) {
		goto u
	}
	t = ac
v:
	if 15 < uint32(t) {
		goto a
	}
	ad = 4
	ae = t | (r|(n<<8|p<<(uint(ad)%32)))<<(uint(ad)%32)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
	if af == 0 {
		T = ae
		goto d
	}
	if af != 46 {
		goto a
	}
	m.StepsLeft = b
	return ae | -2147483648
w:
	m.StepsLeft = b
	return g | -2147483648
d:
	m.StepsLeft = b
	return T
b:
	G = d
	e = U
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = G & 255
	ax = 0
	if base.B2i32(aw == ax)|base.B2i32(aw == 46) == ax {
		goto y
	}
	if e == 0 {
		goto z
	}
	H = 52
	I = U
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = H + I
	aA = az & -2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[101]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[102]))))
	aB = aV<<8 | aW
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[103]))))
	h = J & 127
	if h == d {
		goto B
	}
	aC = 1
	aD = int32(uint32(az) >> (uint(aC) % 32))
	aX = base.B2i32(h < d)
	if h < d {
		goto C
	}
	K = I
D:
	if h < d {
		goto E
	}
	L = aD
F:
	if K < L {
		H = L
		I = K
		goto A
	}
	c = 0
c:
	if G&255 == 46 {
		goto G
	}
	aS = c
H:
	T = aS
	goto d
a:
	if uint32((f-71)&255) < 250 {
		goto I
	}
	ag = f - 55
J:
	ah = f - 48
	if 9 < uint32(ah) {
		goto K
	}
	u = ah
L:
	if 15 < uint32(u) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((v-71)&255) < 250 {
		goto M
	}
	ai = v - 55
N:
	aj = v - 48
	if 9 < uint32(aj) {
		goto O
	}
	w = aj
P:
	if 15 < uint32(w) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32((x-71)&255) < 250 {
		goto Q
	}
	ak = x - 55
R:
	al = x - 48
	if 9 < uint32(al) {
		goto S
	}
	y = al
T:
	if 15 < uint32(y) {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if uint32((z-71)&255) < 250 {
		goto U
	}
	am = z - 55
V:
	an = z - 48
	if 9 < uint32(an) {
		goto W
	}
	A = an
X:
	if 15 < uint32(A) {
		goto b
	}
	ao = 4
	ap = A | (y|(u<<8|w<<(uint(ao)%32)))<<(uint(ao)%32)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if uint32((B-71)&255) < 250 {
		goto Y
	}
	aq = B - 55
Z:
	ar = B - 48
	if 9 < uint32(ar) {
		goto aa
	}
	C = ar
ab:
	if 15 < uint32(C) {
		g = ap
		F = l0 + 5
		goto e
	}
	as = C | ap<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if uint32((D-71)&255) < 250 {
		goto ac
	}
	at = D - 55
ad:
	au = D - 48
	if 9 < uint32(au) {
		goto ae
	}
	E = au
af:
	if 15 < uint32(E) {
		g = as
		F = l0 + 6
		goto e
	}
	g = E | as<<4
	F = l0 + 7
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if av == 0 {
		T = g
		goto d
	}
	if av == 46 {
		goto w
	}
	goto b
g:
	V = 16
	goto h
i:
	n = V
	goto j
k:
	X = 16
	goto l
m:
	p = X
	goto n
o:
	Z = 16
	goto p
q:
	r = Z
	goto r
s:
	ab = 16
	goto t
u:
	t = ab
	goto v
I:
	ag = 16
	goto J
K:
	u = ag
	goto L
M:
	ai = 16
	goto N
O:
	w = ai
	goto P
Q:
	ak = 16
	goto R
S:
	y = ak
	goto T
U:
	am = 16
	goto V
W:
	A = am
	goto X
Y:
	aq = 16
	goto Z
aa:
	C = aq
	goto ab
ac:
	at = 16
	goto ad
ae:
	E = at
	goto af
y:
	ay = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+ay))))
	G = aU
	e = e + ay
	goto x
z:
	m.StepsLeft = b
	return 0
B:
	aE = aB + 25246016
	if e != 1 {
		goto ag
	}
	k = aE
	aR = J
ah:
	S = 0
	if base.I32_extend8_s(aR) < S {
		c = S
		goto c
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if 0 <= a0 {
		c = S
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	c = a1 | a2<<8
	goto c
C:
	K = aD + aC
	goto D
E:
	L = H
	goto F
ag:
	i = aE
	aF = J
	N = l0 + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	O = aG & 127
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = base.I32_extend8_s(aG)
	if base.I32_extend8_s(aF) < 0 {
		goto aj
	}
	P = 0
	if O == P {
		c = P
		goto c
	}
	aJ = 1
	if 0 <= aI {
		goto ak
	}
	aK = 3
al:
	j = i + aK + 1
	aL = O + aJ
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aM = aY | aZ<<8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[103]))))
	if aN&127 == aH {
		goto an
	}
	aO = 1
	aP = aL - aO
	if aO < aP {
		j = j + 2
		aL = aP
		goto am
	}
	c = P
	goto c
ao:
	k = Q
	aR = R
	goto ah
f:
	aQ = N + 1
	if l0+e != aQ {
		i = Q
		aF = R
		N = aQ
		goto ai
	}
	goto ao
ap:
	c = 0
	goto c
aj:
	if aH != O {
		goto ap
	}
	Q = i + 1
	R = aI
	goto f
ak:
	aK = aJ
	goto al
an:
	Q = aM + 25246016
	R = aN
	goto f
G:
	aS = c | -2147483648
	goto H
}
func Fn21599(m *base.Module, l0 int32, l1 int32) {
	i := m.StepsLeft
	a := m.M
	var aP, A, c, b, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, B int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, C, j, k, l int64
	var n, D, E, F, G, H, I, J, K, L, N, O, bi, bj, bk, bl int64
	var P, e, Q, R, f, S, T, bm, bn, U, V, W, X, Y, g, Z int64
	var aa, h, ab, ac, bo, bp, ad, ae, af, ag, ah, ai, aj, bq, br, ak int64
	var al, am, an, ao, ap, aq, ar, as, o, p, q, at, bs, bt, au, av int64
	var aw, ax, ay, az, aA, r, s, t, aB, bu, bv, aC, aD, aE, aF, aG int64
	var aH, u, v, w, aI, bw, bx, aJ, aK, aL, aM, aN, x, y, z, aO int64
	var by, bz, bA, bB, bC, bD, bE, bF int64
	aP = m.G0
	A = 128
	c = aP - A
	base.MemoryCopy(m, c, l1, A)
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	be = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	b = 0
	C = bh
	j = ba
	k = bb
	l = bc
	n = bd
	D = a6 ^ 6620516959819538809
	E = a8 ^ -7276294671716946913
	F = a9 ^ 5840696475078001361
	G = be
	H = bf
	I = bg
	J = -6534734903238641935
	K = a7 ^ 2270897969802886507
	L = 4354685564936845355
	N = -4942790177534073029
	O = 7640891576956012808
	for {
		i--
		if i < 0 {
			i = base.StepsOut(m, i)
		}
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
		d = 3
		bi = *(*int64)(unsafe.Add(a, uint32(c+aQ<<(uint(d)%32))))
		aR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
		bj = *(*int64)(unsafe.Add(a, uint32(c+aR<<(uint(d)%32))))
		aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
		bk = *(*int64)(unsafe.Add(a, uint32(c+aS<<(uint(d)%32))))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
		bl = *(*int64)(unsafe.Add(a, uint32(c+aT<<(uint(d)%32))))
		P = bl + (j + G)
		e = 32
		Q = base.I64_rotl(D^P, e)
		R = J + Q
		f = 40
		S = base.I64_rotl(j^R, f)
		T = bk + (S + P)
		aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
		bm = *(*int64)(unsafe.Add(a, uint32(c+aU<<(uint(d)%32))))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
		bn = *(*int64)(unsafe.Add(a, uint32(c+aV<<(uint(d)%32))))
		U = bn + (C + n)
		V = base.I64_rotl(F^U, e)
		W = O + V
		X = base.I64_rotl(n^W, f)
		Y = bm + (X + U)
		g = 48
		Z = base.I64_rotl(Y^V, g)
		aa = Z + W
		h = 1
		ab = base.I64_rotl(aa^X, h)
		ac = bj + (T + ab)
		aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
		bo = *(*int64)(unsafe.Add(a, uint32(c+aW<<(uint(d)%32))))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
		bp = *(*int64)(unsafe.Add(a, uint32(c+aX<<(uint(d)%32))))
		ad = bp + (k + H)
		ae = base.I64_rotl(K^ad, e)
		af = L + ae
		ag = base.I64_rotl(k^af, f)
		ah = bo + (ag + ad)
		ai = base.I64_rotl(ah^ae, g)
		aj = base.I64_rotl(ac^ai, e)
		aY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
		bq = *(*int64)(unsafe.Add(a, uint32(c+aY<<(uint(d)%32))))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
		br = *(*int64)(unsafe.Add(a, uint32(c+aZ<<(uint(d)%32))))
		ak = br + (l + I)
		al = base.I64_rotl(E^ak, e)
		am = N + al
		an = base.I64_rotl(l^am, f)
		ao = bq + (an + ak)
		ap = base.I64_rotl(ao^al, g)
		aq = ap + am
		ar = aj + aq
		as = base.I64_rotl(ar^ab, f)
		o = bi + (as + ac)
		p = base.I64_rotl(o^aj, g)
		q = p + ar
		at = base.I64_rotl(q^as, h)
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
		bs = *(*int64)(unsafe.Add(a, uint32(c+a0<<(uint(d)%32))))
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
		bt = *(*int64)(unsafe.Add(a, uint32(c+a1<<(uint(d)%32))))
		au = base.I64_rotl(Q^T, g)
		av = au + R
		aw = base.I64_rotl(av^S, h)
		ax = bt + (ah + aw)
		ay = base.I64_rotl(ap^ax, e)
		az = aa + ay
		aA = base.I64_rotl(az^aw, f)
		r = bs + (aA + ax)
		s = base.I64_rotl(r^ay, g)
		t = s + az
		aB = base.I64_rotl(t^aA, h)
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
		bu = *(*int64)(unsafe.Add(a, uint32(c+a2<<(uint(d)%32))))
		a3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
		bv = *(*int64)(unsafe.Add(a, uint32(c+a3<<(uint(d)%32))))
		aC = af + ai
		aD = base.I64_rotl(aC^ag, h)
		aE = bv + (ao + aD)
		aF = base.I64_rotl(Z^aE, e)
		aG = av + aF
		aH = base.I64_rotl(aG^aD, f)
		u = bu + (aH + aE)
		v = base.I64_rotl(u^aF, g)
		w = v + aG
		aI = base.I64_rotl(w^aH, h)
		a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
		bw = *(*int64)(unsafe.Add(a, uint32(c+a4<<(uint(d)%32))))
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
		bx = *(*int64)(unsafe.Add(a, uint32(c+a5<<(uint(d)%32))))
		aJ = base.I64_rotl(an^aq, h)
		aK = bx + (aJ + Y)
		aL = base.I64_rotl(au^aK, e)
		aM = aC + aL
		aN = base.I64_rotl(aM^aJ, f)
		x = bw + (aN + aK)
		y = base.I64_rotl(x^aL, g)
		z = y + aM
		aO = base.I64_rotl(z^aN, h)
		B = b - -64
		if B != 768 {
			b = B
			C = x
			j = aB
			k = aI
			l = aO
			n = at
			D = y
			E = s
			F = v
			G = o
			H = r
			I = u
			J = w
			K = p
			L = z
			N = q
			O = t
			continue
		}
		break
		break
	}
	by = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x ^ by ^ t
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u ^ bz ^ q
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r ^ bA ^ z
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o ^ bB ^ w
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at ^ bC ^ v
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aO ^ bD ^ s
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aI ^ bE ^ p
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aB ^ bF ^ y
	m.StepsLeft = i
	return
}
func Fn21695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ac, ad, d, ae, q, af, ag, c, e, ah, r, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, f, C, D, ai, aj, ak, E, al, am, b6, an, ao, ap int32
	var F, aq, j, ar, as, b7, b8, b9, ca, at, au, av, aw, o, s, ax int32
	var ay, G, H, az, I, aA, aB, aC, aD, t, aE, aF, J, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, u, aR, aS, cb, aT, K, aU, p int32
	var L, N, g, v, w, x, k, aV, O, aW, aX, l, aY, aZ, a0, cc int32
	var cd, ce, cf, y, P, a1, a2, Q, a3, a4, a5, a6, a7, R, a8, a9 int32
	var ba, bb, cg, bc, bd, be, bf, z, bg, S, bh, bi, bj, bk, T, bl int32
	var bm, bn, ch, bo, bp, bq, U, V, br, bs, n, bt, bu, bv, ci, cj int32
	var ck, cl, bw, W, bx, by, i, h, bz, bA, X, Y, bB, Z, bC, bD int32
	var bE, bF, A, bG, bH, aa, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, B, bU, cm, bV, ab, bW, bX int32
	ac = 0
	ad = l3 * 20
	d = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[120])))
	if uint32(l2) <= uint32(d) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[121])))
	q = d - 1
	af = 3
	ag = q & af
	c = l1
	e = ac
	ah = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(l3 != 10) == 0 {
		goto h
	}
	C = c + 1
	if q == 0 {
		o = r
		s = C
		goto c
	}
	if ag == 0 {
		goto i
	}
	D = C
	ai = r
	aj = q
	ak = ag
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	al = aj - E
	am = D + E
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	an = b6 + l3*ai
	ao = ak - E
	if ao != 0 {
		D = am
		ai = an
		aj = al
		ak = ao
		goto j
	}
	ap = am
	F = an
	aq = al
k:
	if base.B2i32(uint32(d-2) < uint32(af)) == 0 {
		goto l
	}
	aw = F
m:
	o = aw
	s = c + d
c:
	if e == 0 {
		goto n
	}
	ax = int32(uint32(ae) >> 16)
	ay = ae & 65535
	G = l0
	H = l0
	az = e
	I = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(H)))
	aB = 65535
	aC = aA & aB
	aD = aC * ay
	t = 16
	aE = int32(uint32(aA) >> (uint(t) % 32))
	aF = aE * ay
	J = aF + aC*ax + int32(uint32(aD)>>(uint(t)%32))
	aG = aD&aB + I + J<<(uint(t)%32)
	*(*int32)(unsafe.Add(b, uint32(G))) = aG
	aH = aE * ax
	if uint32(J) < uint32(aF) {
		goto p
	}
	aI = aH
q:
	aJ = int32(uint32(J)>>(uint(t)%32)) + aI + base.B2i32(uint32(aG) < uint32(I))
	aK = 4
	aL = az - 1
	if aL != 0 {
		G = G + aK
		H = H + aK
		az = aL
		I = aJ
		goto o
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	aN = o + aM
	*(*int32)(unsafe.Add(b, uint32(l0))) = aN
	aO = 0
	if uint32(aM) <= uint32(aN) {
		K = aO
		goto d
	}
	aP = 1
	if e <= aP {
		goto r
	}
	aQ = e
s:
	u = l0 + 4
	aR = aQ
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = aR - 1
	if aS == 0 {
		goto u
	}
	cb = *(*int32)(unsafe.Add(b, uint32(u)))
	aT = cb + 1
	*(*int32)(unsafe.Add(b, uint32(u))) = aT
	if aT == 0 {
		u = u + 4
		aR = aS
		goto t
	}
	K = aO
d:
	aU = K + aJ
	if aU == 0 {
		p = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0+e<<2))) = aU
	p = e + 1
b:
	L = d + ah
	if uint32(L) < uint32(l2) {
		c = s
		e = p
		ah = L
		goto g
	}
	N = s
	g = p
	v = L
v:
	w = N + 1
	x = 10
	k = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if l3 == x {
		goto w
	}
	bf = l2 + d
	z = bf + (v ^ -1)
	if z <= 0 {
		goto x
	}
	bg = z & 3
	if bg == 0 {
		goto y
	}
	S = w
	bh = l3
	bi = k
	bj = z
	bk = bg
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 1
	bl = bj - T
	bm = l3 * bh
	bn = S + T
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bo = ch + l3*bi
	bp = bk - T
	if bp != 0 {
		S = bn
		bh = bm
		bi = bo
		bj = bl
		bk = bp
		goto z
	}
	bq = bn
	U = bm
	V = bo
	br = bl
A:
	if uint32(bf-v-2) < 3 {
		i = U
		h = V
		goto a
	}
	bs = l3 * l3
	n = bq
	bt = U
	bu = V
	bv = br + 4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(n+3))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(n+1))))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bw = ci + (cj+(ck+(cl+l3*bu)*l3)*l3)*l3
	W = 4
	bx = bs * bs * bt
	by = bv - W
	if W < by {
		n = n + W
		bt = bx
		bu = bw
		bv = by
		goto B
	}
	i = bx
	h = bw
a:
	if g == 0 {
		goto C
	}
	bz = int32(uint32(i) >> 16)
	bA = i & 65535
	X = l0
	Y = l0
	bB = g
	Z = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = *(*int32)(unsafe.Add(b, uint32(Y)))
	bD = 65535
	bE = bC & bD
	bF = bE * bA
	A = 16
	bG = int32(uint32(bC) >> (uint(A) % 32))
	bH = bG * bA
	aa = bH + bE*bz + int32(uint32(bF)>>(uint(A)%32))
	bI = bF&bD + Z + aa<<(uint(A)%32)
	*(*int32)(unsafe.Add(b, uint32(X))) = bI
	bJ = bG * bz
	if uint32(aa) < uint32(bH) {
		goto E
	}
	bK = bJ
F:
	bL = int32(uint32(aa)>>(uint(A)%32)) + bK + base.B2i32(uint32(bI) < uint32(Z))
	bM = 4
	bN = bB - 1
	if bN != 0 {
		X = X + bM
		Y = Y + bM
		bB = bN
		Z = bL
		goto D
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l0)))
	bP = bO + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = bP
	bQ = 0
	if uint32(bO) <= uint32(bP) {
		ab = bQ
		goto e
	}
	bR = 1
	if g <= bR {
		goto G
	}
	bS = g
H:
	bT = bS
	B = l0 + 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = bT - 1
	if bU == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(b, uint32(B)))
	bV = cm + 1
	*(*int32)(unsafe.Add(b, uint32(B))) = bV
	if bV == 0 {
		bT = bU
		B = B + 4
		goto I
	}
	ab = bQ
e:
	bW = bL + ab
	if bW != 0 {
		goto K
	}
	bX = g
L:
	m.StepsLeft = a
	return bX
f:
	N = l1
	g = ac
	v = d
	goto v
h:
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	f = 10
	o = bY + (bZ+(b0+(b1+(b2+(b3+(b4+(b5+r*f)*f)*f)*f)*f)*f)*f)*f
	s = c + 9
	goto c
i:
	ap = C
	F = r
	aq = q
	goto k
l:
	j = ap
	ar = F
	as = aq
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(j+3))))
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(j+2))))
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(j+1))))
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	at = b7 + (b8+(b9+(ca+l3*ar)*l3)*l3)*l3
	au = 4
	av = as - au
	if av != 0 {
		j = j + au
		ar = at
		as = av
		goto M
	}
	aw = at
	goto m
n:
	if o != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = o
		p = 1
		goto b
	}
	p = 0
	goto b
p:
	aI = aH + 65536
	goto q
r:
	aQ = aP
	goto s
u:
	K = 1
	goto d
w:
	aV = l2 - v
	O = aV + 8
	if O <= 0 {
		i = x
		h = k
		goto a
	}
	aW = 3
	aX = O & aW
	if uint32(aW) <= uint32(aV+7) {
		goto N
	}
	a4 = w
	a5 = x
	a6 = k
O:
	a7 = aX
	R = a4
	a8 = a5
	a9 = a6
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = 10
	bb = a8 * ba
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bc = cg + a9*ba
	bd = 1
	be = a7 - bd
	if be != 0 {
		a7 = be
		R = R + bd
		a8 = bb
		a9 = bc
		goto P
	}
	i = bb
	h = bc
	goto a
N:
	l = w
	aY = x
	aZ = k
	a0 = O & 2147483644
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(l+3))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l+2))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	y = 10
	P = cc + (cd+(ce+(cf+aZ*y)*y)*y)*y
	a1 = 4
	a2 = l + a1
	Q = aY * 10000
	a3 = a0 - a1
	if a3 != 0 {
		l = a2
		aY = Q
		aZ = P
		a0 = a3
		goto Q
	}
	if aX == 0 {
		i = Q
		h = P
		goto a
	}
	a4 = a2
	a5 = Q
	a6 = P
	goto O
x:
	i = l3
	h = k
	goto a
y:
	bq = w
	U = l3
	V = k
	br = z
	goto A
C:
	if h != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = h
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
E:
	bK = bJ + 65536
	goto F
G:
	bS = bR
	goto H
J:
	ab = 1
	goto e
K:
	*(*int32)(unsafe.Add(b, uint32(l0+g<<2))) = bW
	bX = g + 1
	goto L
}
func Fn22103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, aP, w, aQ, aR, g, x, h, U, aS, aT, V, aU, o, W int32
	var X, i, aV, aW, y, aX, Y, aY, Z, aa, G, ab, ac, aZ, H, ad int32
	var ae, a0, af, a1, ag, a2, I, a3, d, z, A, B, a4, a5, p, a6 int32
	var a7, a8, a9, ba, q, r, ah, bb, e, C, j, ai, bc, bd, aj, be int32
	var s, ak, al, t, bf, bg, D, bh, am, bi, an, ao, J, ap, aq, bj int32
	var K, ar, as, bk, at, bl, au, bm, av, aw, L, bn, k, N, O, P int32
	var bo, ax, f, bp, bq, br, bs, bt, bu, bv, bw, u, E, bx, ay, Q int32
	var l, by, az, R, aA, bz, aB, bA, bB, aC, aD, bC, bD, bE, bF, bG int32
	var aE, S, bH, F, bI, aF, aG, bJ, bK, bL, bM, bN, n, bO, bP, aH int32
	var aI, aJ, aK, T, aL, aM, aN, aO, bQ, bR int32
	_, _, _, _, _, _ = bD, bF, bJ, bM, bO, bQ
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	aP = m.G0
	w = aP - 80
	m.G0 = w
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if aQ == aR {
		goto q
	}
	if l2 == l1 {
		q = l1
		goto b
	}
	g = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = g + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if h&63488 != 55296 {
		goto r
	}
	V = 0
	if base.B2i32(h&1024 == V)&base.B2i32(l2 != x) == V {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if W&64512 != 56320 {
		I = o
		goto h
	}
	X = g + 4
	i = h<<10 + W - 56613888
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV <= i {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if aX != 0 {
		goto u
	}
	Y = 2040
v:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(y+i>>14<<1+Y))))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(y+int32(uint32(i)>>8)&62+aY<<1))))
	aa = Z & 65535
	G = int32(uint32(i) >> 4)
	ab = G & 31
	if 0 <= Z {
		goto w
	}
	H = 1
	ad = 2
	ae = y + aa&32767<<(uint(H)%32) + G&24<<(uint(H)%32) + int32(uint32(ab)>>(uint(ad)%32))&6
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	af = G & 7 << (uint(H) % 32)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ae+af)+2)))
	ag = a0<<(uint(af+ad)%32)&196608 | a1
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = X
	z = a2
	A = i
	B = ag + i&15
d:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if uint32(A) < uint32(a4) {
		q = g
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(a5+B<<1))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if uint32(p) < uint32(a6) {
		q = g
		goto b
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(a7) <= uint32(p) {
		goto y
	}
z:
	if p&1 != 0 {
		goto A
	}
	if d != l2 {
		g = d
		goto g
	}
	q = d
b:
	r = q
e:
	if r == l1 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	e = bb
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == ah {
		u = e
		goto c
	}
	C = e - 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if j&63488 != 55296 {
		goto C
	}
	if j&1024 != 0 {
		goto D
	}
	aj = 0
E:
	if aj == 0 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ak = e - 4
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if al&64512 != 55296 {
		L = s
		goto j
	}
	t = j + al<<10 - 56613888
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bf <= t {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+22)))
	if bh != 0 {
		goto H
	}
	am = 2040
I:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(D+t>>14<<1+am))))
	an = int32(*(*int16)(unsafe.Add(a, uint32(D+int32(uint32(t)>>8)&62+bi<<1))))
	ao = an & 65535
	J = int32(uint32(t) >> 4)
	ap = J & 31
	if 0 <= an {
		goto J
	}
	K = 1
	ar = 2
	as = D + ao&32767<<(uint(K)%32) + J&24<<(uint(K)%32) + int32(uint32(ap)>>(uint(ar)%32))&6
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	at = J & 7 << (uint(K) % 32)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(as+at)+2)))
	au = bk<<(uint(at+ar)%32)&196608 | bl
K:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = bm
	aw = au + t&15
L:
	k = ak
	N = av
	O = t
	P = aw
k:
	bo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ax = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(bo+P<<(uint(ax)%32)))))
	if f&ax == 0 {
		goto f
	}
	if base.B2i32(v == 0)|base.B2i32(f == 1) != 0 {
		u = e
		goto c
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(f) < uint32(bp) {
		goto l
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bq) <= uint32(f) {
		goto l
	}
	if 3 <= uint32(f&6) {
		goto f
	}
	u = e
c:
	E = u
m:
	bx = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ay = bx - E
	Q = ay >> 1
	m.StepsLeft = b - 1
	l = Fn23010(m, w+16, E, Q)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ay < az-R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+4)))
	if bB&2 != 0 {
		goto N
	}
	aC = bA
O:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aC
	aD = R
P:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = aD
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(bC)
	m.StepsLeft = b - 1
	bD = Fn23028(m, l4, l)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn23003(m, l, l1, 0, (r-l1)>>1)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	S = base.I32_extend16_s(aE)
	if aE&17 != 0 {
		F = 0
		goto n
	}
	if S&2 != 0 {
		F = l + 6
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	F = bH
n:
	bI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if S < 0 {
		goto Q
	}
	aF = S >> 5
R:
	aG = 1
	m.StepsLeft = b - 1
	bJ = Fn22140(m, c, F, F+aF<<(uint(aG)%32), v, aG, l5, l6)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	bM = Fn23022(m, l)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if 0 < bL {
		goto o
	}
	n = r
p:
	if l3 != 0 {
		goto S
	}
	if l2 != 0 {
		goto T
	}
	aH = 0
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aI == aH {
		aM = n
		goto U
	}
	aJ = n
	aK = aI
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto W
	}
	T = aJ + 2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aL != aH {
		aJ = T
		aK = aL
		goto V
	}
	aM = T
U:
	aN = aM
X:
	aO = aN
Y:
	m.StepsLeft = b - 1
	bQ = Fn22121(m, l5, n, aO, l6)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
o:
	m.G0 = w + 80
	m.StepsLeft = b
	return
q:
	n = l1
	goto p
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+int32(uint32(h)>>5)&2046))))
	d = x
	z = U
	A = h
	B = aT + h&63
	goto d
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d = x
	z = I
	A = h
	B = a3 - 1
	goto d
s:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = aU
	goto h
t:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = X
	z = o
	A = i
	B = aW - 2
	goto d
u:
	Y = 128
	goto v
w:
	ac = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(y+ab<<(uint(ac)%32)+aa<<(uint(ac)%32)))))
	ag = aZ
	goto x
y:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(p) < uint32(a8) {
		q = g
		goto b
	}
	goto z
A:
	if v == 0 {
		r = d
		goto e
	}
	if p == 1 {
		r = d
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9+p&65534))))
	if uint32(ba) < 512 {
		r = d
		goto e
	}
	if d != l2 {
		g = d
		goto g
	}
	q = d
	goto b
B:
	n = l1
	goto p
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc+int32(uint32(j)>>5)&2046))))
	k = C
	N = ai
	O = j
	P = bd + j&63
	goto k
j:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = C
	N = L
	O = j
	P = bn - 1
	goto k
D:
	aj = base.B2i32(C != ah)
	goto E
F:
	be = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = be
	goto j
G:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = s
	aw = bg - 2
	goto L
H:
	am = 128
	goto I
J:
	aq = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D+ap<<(uint(aq)%32)+ao<<(uint(aq)%32)))))
	au = bj
	goto K
f:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if uint32(O) < uint32(bt) {
		E = k
		goto m
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if uint32(f) < uint32(bu) {
		E = k
		goto m
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(f) < uint32(bv) {
		e = k
		goto i
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bw) <= uint32(f) {
		e = k
		goto i
	}
	u = k
	goto c
l:
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+f&65534))))
	if uint32(bs) < 512 {
		u = e
		goto c
	}
	goto f
a:
	m.StepsLeft = b
	return
M:
	aA = az - Q<<1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = aA
	bz = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bz + Q
	aD = aA
	goto P
N:
	aC = 29
	goto O
Q:
	aF = bI
	goto R
S:
	m.StepsLeft = b - 1
	bO = Fn22140(m, c, n, l2, v, 1, l5, l6)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto o
T:
	aO = l2
	goto Y
W:
	aN = 0
	goto X
}
func Fn22189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, j, at, f, au, g, av, h, aw, t, y, ax, ay, az, aA int32
	var aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, z, a1, S, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, l, A, T, bb, U, bc, bd, be, bf int32
	var bg, bh, V, B, bi, bj, W, i, bk, n, X, bl, bm, bn, Y, p int32
	var u, bo, Z, aa, bp, bq, br, bs, q, v, ab, bt, bu, C, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, e, bH, D, bI, r, bJ int32
	var bK, bL, bM, bN, c, ac, bO, bP, ad, bQ, ae, af, bR, bS, ag, bT int32
	var bU, bV, ah, w, bW, ai, bX, aj, E, bY, bZ, b0, b1, F, G, b2 int32
	var b3, b4, b5, H, ak, o, s, b6, b7, al, am, an, b8, I, b9, ca int32
	var cb, cc, cd, ce, x, cf, ao, cg, ap, J, ch, ci, cj, ck, K, L int32
	var cl, cm, cn, co, N, aq, cp, cq, cr, cs, ct, cu int32
	var O, P, Q, R, cv, cw, cx, cy, cz, ar int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aG, aL, aN, aS, aU, a3, bd, bw, bz, bC, bE, bK, bM, ca, cd
	_, _, _ = cp, cr, ct
	as = m.G0
	d = as - 256
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25435968
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25433792
	j = l0 + 4
	O = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = O
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(j))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25434468
	f = l0 + 156
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = P
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 208
	g = l0 + 308
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = Q
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 360
	h = l0 + 460
	R = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = R
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 512
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+624)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = t
	y = l0 + 632
	m.StepsLeft = b - 1
	Fn22780(m, y, 14426, 14265, t, d+104)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ay <= 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+620)) = 0
	m.StepsLeft = b - 1
	az = Fn21929(m, l3)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25434496
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 25677816
	cv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cv
	k = d + 104
	m.StepsLeft = b - 1
	Fn23061(m, k, d+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22983(m, f, k, l3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn23022(m, k)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn22951(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25434528
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 25677816
	cw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cw
	m.StepsLeft = b - 1
	Fn23061(m, k, d+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22983(m, g, k, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn23022(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn22951(m, g)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25434598
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+108)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 25677816
	cx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cx
	m.StepsLeft = b - 1
	Fn23061(m, k, d+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22983(m, h, k, l3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn23022(m, k)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn22951(m, h)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 57
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 25434664
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25677816
	cy = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cy
	z = d + 40
	m.StepsLeft = b - 1
	Fn23061(m, z, d+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn22981(m, d+104, z, l3)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn23022(m, z)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+624)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 <= 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ct = Fn22908(m, S)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
b:
	m.G0 = d + 256
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 14264
	goto l
m:
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32))(m, l0, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, l0, S)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = m.G0
	l = ba - 240
	m.G0 = l
	A = 0
	m.StepsLeft = b - 1
	T = Fn21989(m, l+24, 8835961, A, A, A)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn22313(m, l+228, 8535082, T, l3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bd = Fn21985(m, T)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bf <= 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	bE = Fn22314(m, U)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.G0 = l + 240
	bG = m.G0
	e = bG - 272
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 12
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 25434780
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+60)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25677816
	cz = *(*int64)(unsafe.Add(a, uint32(e)+120))
	*(*int64)(unsafe.Add(a, uint32(e))) = cz
	D = e + 56
	m.StepsLeft = b - 1
	Fn23061(m, D, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn22981(m, e+120, D, l3)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn23022(m, D)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn22951(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = e + 8
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 25696648
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	if r == ac {
		goto r
	}
	m.StepsLeft = b - 1
	bO = Fn22917(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bO - 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	if ad != 0 {
		goto s
	}
	ae = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4294967296
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bR < af {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = 0
	m.StepsLeft = b - 1
	bT = Fn22919(m, bS, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bV = Fn22918(m, bU, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV
c:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w <= bW {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ai < bX {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b2 <= G {
		ak = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	m.StepsLeft = b - 1
	b5 = Fn23383(m, b4, G)
	a = m.M
	b = m.StepsLeft
	H = b5
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	ak = 1
w:
	if ak != 0 {
		goto e
	}
x:
	m.StepsLeft = b - 1
	cp = Fn23227(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn22908(m, r)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.G0 = e + 272
	goto o
p:
	m.StepsLeft = b - 1
	Fn22316(m, l+12, U, 8496268, l3)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bh {
		goto f
	}
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = l + 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if B == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)+104))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+108))
	W = base.B2i32(bi < bj-1)
A:
	if W == 0 {
		goto f
	}
	i = l + 24
	bk = m.G0
	n = bk - 16
	m.G0 = n
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	bl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	bm = Fn23149(m, bl, n+12, X, l3)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bm
	Y = 8
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25677816
	u = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	if u == 0 {
		goto B
	}
	Z = -1
	aa = base.B2i32(p == Z)
	if aa&0|base.B2i32(p < Z) != 0 {
		goto g
	}
	if aa|0 != 0 {
		goto C
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(u+p<<1))))
	if bp != 0 {
		goto g
	}
	q = p
	v = 8
h:
	if q <= 1023 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	ab = v | -32
E:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q + 1
i:
	bt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bt
	m.G0 = n + 16
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	C = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if C != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn22792(m, bu, C, 1, l3)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn23022(m, l+24)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bB <= 0 {
		goto y
	}
f:
	m.StepsLeft = b - 1
	bC = Fn22314(m, l+12)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto q
z:
	W = 0
	goto A
B:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bo)
	goto i
C:
	if p != -1 {
		q = p
		v = 8
		goto h
	}
	m.StepsLeft = b - 1
	br = Fn23271(m, u)
	a = m.M
	b = m.StepsLeft
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	q = br
	v = bs
	goto h
g:
	bq = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bq)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto i
D:
	ab = v&31 | q<<5
	goto E
F:
	m.StepsLeft = b - 1
	bw = Fn23016(m, C, i)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto G
r:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	ar = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ar
	goto c
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bQ
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 1
	H = 0
	goto d
v:
	aj = 1
	E = ai + aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bZ = Fn22919(m, bY, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	b1 = Fn22918(m, b0, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F + aj
	H = 0
	goto d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = e + 56
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	if uint32(s) <= 65535 {
		goto H
	}
	if 1114111 < uint32(s) {
		goto I
	}
	b7 = int32(uint32(s)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(b7)
	al = s&1023 | -9216
	am = 8
	an = 66
J:
	*(*uint16)(unsafe.Add(a, uint32(o+am))) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(an)
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	I = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if I != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn22792(m, b8, I, 1, l3)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn23022(m, o)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x <= cf {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ao < cg {
		goto N
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cl <= L {
		aq = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+44))
	m.StepsLeft = b - 1
	co = Fn23383(m, cn, L)
	a = m.M
	b = m.StepsLeft
	N = co
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	aq = 1
O:
	if aq != 0 {
		goto e
	}
	goto x
H:
	al = s
	am = 6
	an = 34
	goto J
K:
	m.StepsLeft = b - 1
	ca = Fn23016(m, I, o)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 1
	N = 0
	goto j
N:
	ap = 1
	J = ao + ap
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ci = Fn22919(m, ch, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ck = Fn22918(m, cj, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ck
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + ap
	N = 0
	goto j
}
func Fn23354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var s, aP, Z, aa, A, ab, aQ, e, ac, B, ad, C, D, ae, af, l int32
	var aR, ag, E, F, G, ah, ai, H, aj, n, t, I, h, c, J, u int32
	var ak, K, al, o, L, v, N, O, i, P, w, aS, p, am, an, Q int32
	var ao, aT, ap, aq, ar, aU, aV, R, x, aW, S, T, as, at, au, U int32
	var av, aX, V, d, aw, q, aY, W, X, ax, g, ay, aZ, az, aA, r int32
	var a0, aB, y, aC, aD, f, j, aE, Y, aF, aG, a1, a2, z, aH, aI int32
	var k, aJ, aK, aL, aM, aN, aO int32
	s = 0
	if l4 == s {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l4)))
	if aP <= 0 {
		goto j
	}
	aO = 0
k:
	m.StepsLeft = a
	return aO
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 12
	goto a
j:
	Z = 0
	if l2|base.B2i32(l3 == Z) != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
	if l1 == -1 {
		goto o
	}
	e = l1
p:
	if 2001 <= e {
		goto q
	}
	if e <= 0 {
		goto r
	}
	ac = e<<1 - 2
	B = e
	ad = l2 + ac
	C = l0 + ac
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 2
	ae = ad - D
	af = C - D
	l = B - 1
	if uint32(B) < uint32(D) {
		goto t
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	if aR != 45 {
		B = l
		ad = ae
		C = af
		goto s
	}
t:
	ag = l + 1
	if ag < 2 {
		n = l
		t = s
		goto f
	}
	E = l
	F = ae
	G = af
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	if 128 <= uint32(ah) {
		goto v
	}
	if E <= l3 {
		goto w
	}
x:
	ai = 2
	H = 1
	aj = E - H
	if uint32(H) < uint32(aj+H) {
		E = aj
		F = F - ai
		G = G - ai
		goto u
	}
	n = l
	t = ag
f:
	if t < e {
		goto y
	}
	k = n
z:
	aJ = 0
	if base.B2i32(l4 == aJ)|base.B2i32(k < aJ) != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < aK {
		goto d
	}
	if k < l3 {
		goto A
	}
	if l3 == k {
		goto B
	}
	aM = 15
C:
	aN = aM
D:
	*(*int32)(unsafe.Add(b, uint32(l4))) = aN
d:
	aO = k
	goto k
l:
	aa = base.B2i32(l0 == Z) | base.B2i32(l1 < -1)
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	goto a
o:
	A = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = A + 2
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(l0+A))))
	if aQ != 0 {
		A = ab
		goto E
	}
	e = (ab - 2) >> 1
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 31
	goto a
r:
	n = e
	t = s
	goto f
v:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 10
	goto a
w:
	*(*uint16)(unsafe.Add(b, uint32(F))) = uint16(ah)
	goto x
y:
	I = 72
	h = n
	c = 1000000000
	J = 128
	u = s
	ak = n
	K = t
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 1
	o = al
	L = u
	v = 36
	N = l0 + K<<(uint(al)%32)
	O = K
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(N))))
	if uint32(i) <= 90 {
		goto H
	}
	if 122 < uint32(i) {
		goto g
	}
	P = i - 97
I:
	if 0 <= P {
		w = P
		goto h
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 10
	goto a
J:
	k = X
	goto z
K:
	aq = 0
	ar = p - u
	aU = base.I32_div_s(ar, int32(2))
	aV = base.I32_div_s(ar, int32(700))
	if u != 0 {
		goto L
	}
	R = aV
M:
	x = ak + 1
	aW = base.I32_div_s(R, x)
	S = R + aW
	if 456 <= S {
		goto N
	}
	U = S
	av = aq
O:
	aX = base.I32_div_s(U*36, U+38)
	V = base.I32_div_s(p, x)
	if J^2147483647 < V {
		goto b
	}
	d = V + J
	if base.B2i32(d <= 1114111)&base.B2i32(d&-2048 != 55296) == 0 {
		goto b
	}
	aw = V * x
	q = p - aw
	aY = base.B2i32(65535 < uint32(d))
	if 65535 < uint32(d) {
		goto P
	}
	W = 1
Q:
	X = W + h
	if base.B2i32(l2 == 0)|base.B2i32(l3 < X) != 0 {
		z = c
		goto e
	}
	if q <= c {
		goto R
	}
	if q-c <= 0 {
		goto S
	}
	g = c
	ay = p - aw - c + 1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto U
	}
	if 0 <= h {
		f = g
		j = c
		goto c
	}
	az = int32(*(*uint16)(unsafe.Add(b, uint32(l2+g<<1))))
	if az == 0 {
		f = g
		j = c
		goto c
	}
	aA = az
V:
	r = g + 1
	if aA&64512 != 55296 {
		y = r
		goto i
	}
	if h == r {
		y = r
		goto i
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(l2+r<<1))))
	if a0&64512 == 56320 {
		goto W
	}
	aB = r
X:
	y = aB
i:
	aC = 1
	aD = ay - aC
	if aC < aD {
		g = y
		ay = aD
		goto T
	}
	f = y
	j = c
c:
	if f < h {
		goto Y
	}
	if aY == 0 {
		goto Z
	}
aa:
	aG = l2 + f<<1
	a1 = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(b, uint32(aG))) = uint16(a1)
	a2 = d&1023 | 56320
	*(*uint16)(unsafe.Add(b, uint32(aG+2))) = uint16(a2)
	z = j
e:
	aH = 1
	aI = O + aH
	if aI < e {
		I = av + aX
		h = X
		c = z
		J = d
		u = q + aH
		ak = x
		K = aI
		goto F
	}
	goto J
h:
	aS = base.I32_div_s(L^2147483647, o)
	if aS < w {
		goto b
	}
	p = o*w + L
	am = v + (0 - I)
	if I+26 <= v {
		goto ab
	}
	an = am
ac:
	if am <= 0 {
		goto ad
	}
	Q = an
ae:
	if w < Q {
		goto K
	}
	ao = 36 - Q
	aT = base.I32_div_u_s(int32(2147483647), ao)
	if aT < o {
		goto b
	}
	ap = O + 1
	if ap < e {
		o = o * ao
		L = p
		v = v + 36
		N = N + 2
		O = ap
		goto G
	}
	goto b
H:
	if !(uint32(i) <= 57) {
		P = i - 65
		goto I
	}
	if uint32(i) < 48 {
		goto g
	}
	w = i - 22
	goto h
ab:
	an = 26
	goto ac
ad:
	Q = 1
	goto ae
L:
	R = aU
	goto M
N:
	T = S
	as = aq
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = as + 36
	au = base.I32_div_u_s(T, int32(35))
	if 15959 < uint32(T) {
		T = au
		as = at
		goto af
	}
	U = au
	av = at
	goto O
P:
	W = 2
	goto Q
R:
	if 65535 < uint32(d) {
		goto ag
	}
	ax = c + 1
ah:
	f = q
	j = ax
	goto c
ag:
	ax = q
	goto ah
S:
	f = c
	j = c
	goto c
U:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(l2+g<<1))))
	aA = aZ
	goto V
W:
	aB = g + 2
	goto X
Z:
	*(*uint16)(unsafe.Add(b, uint32(l2+f<<1))) = uint16(d)
	z = j
	goto e
Y:
	aE = 1
	Y = l2 + f<<(uint(aE)%32)
	aF = (h - f) << (uint(aE) % 32)
	if aF != 0 {
		goto ai
	}
aj:
	if 65535 < uint32(d) {
		goto aa
	}
	*(*uint16)(unsafe.Add(b, uint32(Y))) = uint16(d)
	z = j
	goto e
ai:
	base.MemoryCopy(m, Y+W<<1, Y, aF)
	goto aj
A:
	aL = 0
	*(*uint16)(unsafe.Add(b, uint32(l2+k<<1))) = uint16(aL)
	if aK == -124 {
		aN = aL
		goto D
	}
	goto d
B:
	aM = -124
	goto C
}
func Fn23497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aM, d, aN, Q, R, S, e, i, j, s, t, T, U, V, u int32
	var v, W, w, x, X, f, aO, Y, Z, aa, ab, ac, ad, ae, y, k int32
	var z, aP, af, g, l, A, n, B, ag, ah, ai, C, D, aj, E, F int32
	var ak, h, aQ, al, am, an, ao, ap, aq, ar, G, p, as, at, au, q int32
	var av, H, aw, ax, I, ay, aR, az, aA, J, aB, aS, K, aT, aU, r int32
	var aV, aW, aX, aC, aY, aD, aZ, a0, a1, a2, L, aE, N, O, P, aF int32
	var a3, a4, a5, a6, aG, a7, a8, aH, a9, aI, ba, bb, bc, bd, be, c int32
	var aJ, bf, aK, aL int64
	_, _ = aO, aQ
	o = 0
	aM = m.G0
	d = aM - 16
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < aN {
		c = o
		goto a
	}
	Q = l0 + 128
	R = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	e = o
	i = 24
	j = 5
	s = o
	t = 57552580
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 0
	U = base.B2i32(31 < j) << 2
	V = *(*int32)(unsafe.Add(a, uint32(U|s<<5)+uint32(_consts[122])))
	if V != -1 {
		goto h
	}
	f = T
i:
	aO = base.B2i32(e < f)
	if e < f {
		goto j
	}
	Y = i
k:
	if e < f {
		goto l
	}
	Z = e
m:
	if base.B2i32(j < 32)|base.B2i32(f <= e) != 0 {
		y = Z
		k = Y
		goto d
	}
	if i == 5 {
		goto n
	}
	aa = e
o:
	ab = j & 31
	ac = base.B2i32(ab != 5) | base.B2i32(S < R)
	if ac != 0 {
		goto p
	}
	ad = aa
q:
	if ac != 0 {
		goto r
	}
	ae = i
s:
	y = ad
	k = ae
d:
	z = s + 1
	aP = *(*int32)(unsafe.Add(a, uint32(z<<5)+uint32(_consts[122])))
	if int64(1)<<(uint(base.I64_extend_i32_u(z))%64)&16909312 == 0 {
		e = y
		i = k
		j = aP
		s = z
		t = t + 32
		goto g
	}
	if k == 24 {
		goto t
	}
	au = k
u:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if q < H {
		goto v
	}
	aw = q
w:
	if aw < av {
		goto x
	}
	ax = q
y:
	if ax == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	aB = J + -1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aB
	if 1^base.B2i32(aB < J) == 0 {
		goto c
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
h:
	u = U + t
	v = T
	W = V
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(Q+W<<2)))
	if w == 0 {
		goto C
	}
	if v < w {
		goto D
	}
	x = v
E:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X != -1 {
		u = u + 4
		v = x
		W = X
		goto B
	}
	f = x
	goto i
C:
	y = e
	k = i
	goto d
D:
	x = w
	goto E
j:
	Y = j
	goto k
l:
	Z = f
	goto m
n:
	aa = f
	goto o
p:
	ad = f
	goto q
r:
	ae = ab
	goto s
t:
	af = 0
	g = af
	l = 24
	A = af
	n = 3
	B = 57552964
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	ah = base.B2i32(31 < n) << 2
	ai = *(*int32)(unsafe.Add(a, uint32(ah|A<<5)+uint32(_consts[123])))
	if ai != -1 {
		goto G
	}
	h = ag
H:
	aQ = base.B2i32(g < h)
	if g < h {
		goto I
	}
	al = l
J:
	if g < h {
		goto K
	}
	am = g
L:
	if base.B2i32(n < 32)|base.B2i32(h <= g) != 0 {
		G = am
		p = al
		goto e
	}
	if l == 5 {
		goto M
	}
	an = g
N:
	ao = n & 31
	ap = base.B2i32(ao != 5) | base.B2i32(S < R)
	if ap != 0 {
		goto O
	}
	aq = an
P:
	if ap != 0 {
		goto Q
	}
	ar = l
R:
	G = aq
	p = ar
e:
	as = A + 1
	at = *(*int32)(unsafe.Add(a, uint32(as<<5)+uint32(_consts[123])))
	if at != -1 {
		g = G
		l = p
		A = as
		n = at
		B = B + 32
		goto F
	}
	au = p
	goto u
G:
	C = ah + B
	D = ag
	aj = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(Q+aj<<2)))
	if E == 0 {
		goto T
	}
	if D < E {
		goto U
	}
	F = D
V:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if ak != -1 {
		C = C + 4
		D = F
		aj = ak
		goto S
	}
	h = F
	goto H
T:
	G = g
	p = l
	goto e
U:
	F = E
	goto V
I:
	al = n
	goto J
K:
	am = h
	goto L
M:
	an = h
	goto N
O:
	aq = h
	goto P
Q:
	ar = ao
	goto R
c:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = base.I32_rem_s(aS, int32(7))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		goto W
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	r = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+156))
	m.StepsLeft = b - 1
	aJ = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, r, r, l3)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aC = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aC
	if 0^base.B2i32(aC < l1) != 0 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+156))
	m.StepsLeft = b - 1
	bf = m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, aY, aD, aD, l3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a2 {
		c = r
		goto a
	}
	aK = 32
	aL = base.I64_rem_s((aJ<<(uint(aK)%64)+4294967296)>>(uint(aK)%64)+1, int64(7))
	switch au - 3 {
	case 0:
		goto Y
	default:
		c = l1
		goto a
	case 2:
		goto Z
	}
v:
	aw = H
	goto w
x:
	ax = av
	goto y
z:
	if H <= 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	ay = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	az = ay - aR
	aA = I + az
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aA
	if base.B2i32(az < ay)^base.B2i32(aA < I) != 0 {
		goto A
	}
	goto c
W:
	c = 0
	goto a
b:
	m.StepsLeft = b
	return 0
X:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = r
	goto a
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+136))
	m.StepsLeft = b - 1
	aH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	aI = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI < ba {
		c = aI
		goto a
	}
	if aH != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if l2 < bd {
		goto f
	}
	c = l1 + 1
	goto a
Y:
	if K < 0 {
		goto aa
	}
	L = K
ab:
	if aL < 0 {
		goto ac
	}
	aE = 1
ad:
	N = (base.I32_wrap_i64(aL)+aE)&255 - aU
	if N < 0 {
		goto ae
	}
	O = N
af:
	P = 7 - O
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if l2 == 1 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+80))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if l2 < a5 {
		goto ah
	}
	if aF <= P {
		goto ai
	}
	aG = 1
aj:
	c = l1 + base.B2i32(base.I32_wrap_i64(bf) <= base.I32_wrap_i64(aJ)+(l2*7+L)+P+aG-7)
	goto a
aa:
	L = K + 7
	goto ab
ac:
	aE = 8
	goto ad
ae:
	O = N + 7
	goto af
ag:
	c = l1 - base.B2i32(L < O)&base.B2i32(aF <= P)
	goto a
ah:
	c = l1
	goto a
ai:
	aG = -6
	goto aj
f:
	if l2 == 1 {
		c = l1 - base.B2i32(aH != 0)
		goto a
	}
	c = l1
	goto a
}
func Fn24609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, e, r, L, N, O, P, Q, R, S, y, T, U, V, i, W int32
	var X, l, Y, z, Z, aa, ab, ac, ad, ae, af, ag, ah, n, ai, aj int32
	var s, ak, A, al, am, an, ao, ap, aq, ar, as, o, at, au, t, av int32
	var B, aw, ax, ay, az, aA, aB, aC, aD, C, aE, u, v, aF, aG, aH int32
	var c, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf, bg, bh, E, d, g, bi, h, w, bj, F, x, G int32
	var H, bk, bl, bm, bn, bo, j, bp, bq, I, br, p, k, bs, bt, q int32
	var bu, J, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, f int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ad, al, ao, aw, az, aM, aO, aQ, aS, aU, aW, aY, a0, a2, a4
	_, _, _, _ = a6, a8, bv, bz
	K = m.G0
	e = K - 80
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L <= 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 <= N {
		goto h
	}
	y = r
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, l0, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	switch l1 + 10 {
	case 0, 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(r)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Q = Fn22921(m, O, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = S
	goto i
a:
	m.StepsLeft = b
	return
d:
	m.G0 = e + 80
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	goto d
p:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32))(m, l0, p)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	f = l2
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	q = Fn24661(m, e+4, bt, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	J = q + 4
	m.StepsLeft = b - 1
	bv = Fn23030(m, k+8, J)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 57587132
	bx = *(*int32)(unsafe.Add(a, uint32(q)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+72)))
	*(*uint8)(unsafe.Add(a, uint32(k)+76)) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn23022(m, J)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32, int32))(m, l0, k+4)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f = -1
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+68))
	m.StepsLeft = b - 1
	be = Fn22921(m, bd, l2)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto e
	}
	f = l2
	goto b
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = m.G0
	u = aE - 848
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	c = Fn24596(m, u+8, aF, aG, aH, l3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn24632(m, C+300, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57585704
	m.StepsLeft = b - 1
	Fn21835(m, c+784)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn23022(m, c+720)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn23022(m, c+656)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn23022(m, c+592)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn23022(m, c+528)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn23022(m, c+464)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn23022(m, c+400)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn23022(m, c+336)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn23022(m, c+272)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn23022(m, c+208)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn23022(m, c+144)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn23022(m, c+76)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn23022(m, c+12)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.G0 = u + 848
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = l1
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	t = Fn24669(m, e+4, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	B = t + 4
	m.StepsLeft = b - 1
	aw = Fn23030(m, o+232, B)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 57587132
	ay = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+296)) = ay
	m.StepsLeft = b - 1
	az = Fn23022(m, B)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l0, o+228)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = -5
	goto b
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	s = Fn24666(m, e+4, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = s + 4
	m.StepsLeft = b - 1
	al = Fn23030(m, n+160, A)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 57587132
	an = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = an
	m.StepsLeft = b - 1
	ao = Fn23022(m, A)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, l0, n+156)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = -4
	goto b
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	l = Fn24672(m, e+4, X, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = l + 4
	m.StepsLeft = b - 1
	Z = Fn23030(m, i+84, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 57587132
	ab = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+72)))
	*(*uint8)(unsafe.Add(a, uint32(i)+152)) = uint8(ac)
	m.StepsLeft = b - 1
	ad = Fn23022(m, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, l0, i+80)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = -2
	goto b
e:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bh {
		goto d
	}
	E = 0
	d = bg + 1140
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == bi {
		goto q
	}
r:
	m.StepsLeft = b - 1
	j = Fn21883(m, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if j != 0 {
		goto s
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(br+I<<2))) = j
	p = j
f:
	if p != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
q:
	if g == 8 {
		goto u
	}
	h = g << 1
v:
	if h <= 0 {
		p = E
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn21883(m, h<<2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if w == 0 {
		p = E
		goto f
	}
	if g <= 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g < F {
		goto w
	}
	x = F
x:
	if x < h {
		goto y
	}
	G = h
z:
	H = G << 2
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, w, bk, H)
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bl != 0 {
		goto A
	}
B:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	goto r
u:
	h = 32
	goto v
w:
	x = g
	goto x
y:
	G = x
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn21885(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto B
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = 57586160
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bq
	goto t
}
func Fn25162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, an, j, ao, ap, n, aq, ar, as, at, g, au, av, E, k int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, q, F, aJ int32
	var aK, r, aL, G, aM, s, aN, aO, H, aP, I, J, aQ, aR, aS, K int32
	var L, aT, aU, aV, aW, i, t, N, aX, u, v, aY, w, h, O, l int32
	var P, aZ, Q, a0, a1, a2, f, R, a3, a4, a5, a6, S, a7, a8, a9 int32
	var T, ba, bb, bc, bd, U, be, bf, bg, V, x, bh, bi, W, bj, bk int32
	var bl, X, bm, bn, bo, bp, bq, br, Y, Z, d, bs, y, bt, bu, bv int32
	var bw, e, bx, z, by, bz, bA, bB, o, bC, aa, ab, bD, ac, ad, bE int32
	var ae, af, bF, bG, bH, bI, bJ, bK, bL, bM, A, bN, bO, bP, bQ, bR int32
	var ag, B, bS, bT, bU, bV, C, bW, ah, bX, bY, bZ, ai, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, aj, cc int64
	var p, ak, al, D float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw, aQ, bc, bh, bo, bG, bJ, bN, bQ, bS, b2, b4, b6, b8
	am = m.G0
	c = am - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	an = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 25677816
	j = c + 284
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	m.StepsLeft = b - 1
	n = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, j)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < ar {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	g = m.T0[at].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.G0
	E = 16
	k = av - E
	m.G0 = k
	m.StepsLeft = b - 1
	aw = Fn26079(m, k)
	a = m.M
	b = m.StepsLeft
	ca = *(*int64)(unsafe.Add(a, uint32(k)))
	cb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + E
	aj = 1000
	cc = base.I64_div_s(cb, aj)
	p = base.F64_convert_i64_s(ca*aj + cc)
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 0 {
		goto m
	}
j:
	m.StepsLeft = b - 1
	aB = Fn23455(m, l1, 20, j)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn23455(m, g, 20, j)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if 0 < aI {
		goto c
	}
	q = aB - aD
	if q < -2 {
		goto c
	}
	F = q + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if aJ <= F {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	r = aK + F*12
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if q != aL {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if G == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = c + 220
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aN&1 != 0 {
		goto n
	}
o:
	H = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+228))
	I = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if I < H {
		goto p
	}
	J = I >> 5
q:
	m.StepsLeft = b - 1
	aQ = Fn23019(m, s, H, J, G, 0, aM)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+228))
	K = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if K < 0 {
		goto r
	}
	L = K >> 5
s:
	if L <= 0 {
		goto t
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+344)))
	if uint32(aT) < 32 {
		goto u
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+408)))
	if uint32(aU) < 32 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if aV == 0 {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+688)))
	if aW != 0 {
		goto e
	}
	f = n
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+100))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32, int32, int32))(m, R, f, c+284)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+344)))
	if uint32(a6) <= 31 {
		goto v
	}
	U = l0 + 340
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+408)))
	if 32 <= uint32(be) {
		goto w
	}
x:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+228))
	V = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if V < 0 {
		goto y
	}
	x = V >> 5
z:
	if 0 < x {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32, int32))(m, W, U)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+32))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, X, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	b8 = Fn23022(m, c+220)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 == 0 {
		m.G0 = c + 288
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto j
m:
	ak = float64(1.838821689216e+17)
	if base.F64_gt(p, ak) != 0 {
		goto B
	}
	al = float64(-1.84303902528e+17)
	if base.F64_lt(p, al) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aA = Fn22163(m, p)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		D = p
		goto h
	}
	goto g
h:
	*(*float64)(unsafe.Add(a, uint32(g)+232)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16777217
	base.MemoryFill(m, g+8, int32(0), int32(216))
	goto j
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	if ay != 0 {
		D = ak
		goto h
	}
	goto g
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+240)))
	if az != 0 {
		D = al
		goto h
	}
	goto g
n:
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(aO)
	goto o
p:
	J = aP
	goto q
r:
	L = aS
	goto s
t:
	f = n
	goto b
u:
	f = n
	goto b
e:
	i = 256
	t = c + 220
	N = 0
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if u < N {
		goto D
	}
	v = u >> 5
E:
	if uint32(v) <= uint32(N) {
		l = 65535
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u&2 != 0 {
		goto F
	}
	w = aY
G:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(w+0))))
	if h&63488 != 55296 {
		l = h
		goto d
	}
	if h&1024 == 0 {
		goto H
	}
	l = h
d:
	P = l
I:
	m.StepsLeft = b - 1
	aZ = Fn26474(m, P, 2)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		f = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	if Q == 0 {
		f = i
		goto b
	}
	switch n - 258 {
	case 0:
		goto i
	case 1:
		goto J
	case 2:
		goto K
	default:
		f = i
		goto b
	}
D:
	v = aX
	goto E
F:
	w = c + 226
	goto G
H:
	if 1 == v {
		l = h
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	if O&64512 != 56320 {
		l = h
		goto d
	}
	P = h<<10 + O - 56613888
	goto I
i:
	m.StepsLeft = b - 1
	Fn23219(m, c+220, Q, l0+476, 768)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = i
	goto b
K:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+691)))
	if a1 == 0 {
		f = i
		goto b
	}
	goto i
J:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+690)))
	if a0 != 0 {
		goto i
	}
	f = i
	goto b
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, S, l0+404)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
L:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 25677816
	br = *(*int32)(unsafe.Add(a, uint32(c)+228))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if Y < 0 {
		goto M
	}
	Z = Y >> 5
N:
	if 0 < Z {
		goto O
	}
	ag = U
P:
	B = c + 156
	m.StepsLeft = b - 1
	bS = Fn23004(m, B, ag, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25677816
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	C = c + 92
	m.StepsLeft = b - 1
	Fn23779(m, bV, l0+404, B, C, c+284)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32, int32))(m, ah, C)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ai, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b4 = Fn23022(m, C)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b6 = Fn23022(m, B)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto f
w:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if bf != 0 {
		goto L
	}
	goto x
y:
	x = bg
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn23060(m, l2, c+220, 0, x)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
M:
	Z = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 57602696
	d = c + 92
	bs = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	y = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if y == 0 {
		goto Q
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if bu != 0 {
		goto R
	}
	bw = 40
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 57602700
	e = c + 24
	bx = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z == 0 {
		goto S
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(z+4))))
	if bz != 0 {
		goto T
	}
	bB = 72
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
l:
	o = c + 220
	bC = *(*int32)(unsafe.Add(a, uint32(c)+228))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c)+224)))
	if aa < 0 {
		goto U
	}
	ab = aa >> 5
V:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ac < 0 {
		goto W
	}
	ad = ac >> 5
X:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ae < 0 {
		goto Y
	}
	af = ae >> 5
Z:
	m.StepsLeft = b - 1
	Fn23052(m, o, ab, d, ad, e, af)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bG = Fn23022(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	m.StepsLeft = b - 1
	bJ = Fn23022(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bL
	bM = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(bM)
	A = 0
	m.StepsLeft = b - 1
	bN = Fn23019(m, o, A, A, d, A, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(bP)
	m.StepsLeft = b - 1
	bQ = Fn23003(m, o, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ag = o
	goto P
Q:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bt)
	goto k
R:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto k
S:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(by)
	goto l
T:
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto l
U:
	ab = bC
	goto V
W:
	ad = bD
	goto X
Y:
	af = bE
	goto Z
}
func Fn25770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aX, aY, aj, r, ak, u, aZ, X, a0, E, Y, al, i, f int32
	var am, a1, Z, an, a2, ao, a3, a4, ap, v, aq, L, ar, k, l, c int32
	var a5, a6, as, at, au, N, g, w, a7, a8, a9, ba, bb, bc, bd, O int32
	var F, be, aa, bf, x, bg, bh, av, y, bi, bj, z, bk, bl, bm, bn int32
	var bo, bp, P, bq, n, aw, br, bs, bt, bu, ax, ay, az, aA, aB, bv int32
	var G, ab, bw, o, s, H, ac, aC, aD, t, aE, aF, I, p, d, bx int32
	var by, aG, aH, aI, Q, h, A, bz, bA, bB, bC, bD, bE, bF, R, J int32
	var bG, ad, bH, B, bI, bJ, aJ, C, bK, bL, D, bM, bN, bO, bP, bQ int32
	var bR, S, bS, q, aK, bT, bU, bV, bW, aL, aM, aN, aO, aP, bX, K int32
	var T, bY, ae, bZ, aQ, b0, U, b1, V, b2, aR, aS, aT, aU, b3, af int32
	var b4, W, b5, j, e, b6, aV, aW, ag int32
	ah = 0
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l0)+472)))
	if ai < ah {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if ai != 0 {
		goto w
	}
x:
	if r != aj {
		W = r - 2
		goto y
	}
	if aj == u {
		X = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = u
	X = u
n:
	a0 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = ak
	E = X
	Y = ak
z:
	al = -1
	if E == Y {
		ag = al
		goto o
	}
	i = E - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(f) < 768 {
		j = i
		e = f
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>5))+uint32(_consts[124]))))
	if am == 0 {
		j = i
		e = f
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[125])))
	if int32(uint32(a1)>>(uint(f)%32))&1 == 0 {
		j = i
		e = f
		goto a
	}
	if f&65281 != 3841 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = E
	ao = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao < a3 {
		af = ao
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	v = ap
	aq = a4
	L = ap
	ar = ah
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = v - 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(l) < uint32(a5) {
		goto D
	}
	if l&64512 != 56320 {
		goto E
	}
	if uint32(k) <= uint32(aq) {
		N = k
		g = l
		goto g
	}
	at = v - 4
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if au&64512 != 55296 {
		N = k
		g = l
		goto g
	}
	N = at
	g = l + au<<10 - 56613888
g:
	if g&-1024 != 55296 {
		goto F
	}
	aa = 1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(aa) < uint32(bf) {
		n = aa
		goto e
	}
	x = aa
G:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(bg) <= uint32(x) {
		G = 0
		goto b
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bh) <= uint32(x) {
		n = x
		goto e
	}
	av = x & 6
	if 3 <= uint32(av) {
		goto H
	}
	ab = int32(uint32(av) >> 1)
q:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	o = N
	s = ab
	H = bw
h:
	ac = s & 255
	if ac|base.B2i32(v == H) == 0 {
		goto I
	}
	if ac == 0 {
		goto J
	}
	aC = ar & 255
	if uint32(aC) < uint32(ac) {
		goto K
	}
	aD = 0
L:
	if aD != 0 {
		goto r
	}
	switch s - 33154 {
	case 0, 2:
		goto r
	default:
	}
J:
	aT = int32(uint32(s) >> 8)
	if aT != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = o
s:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(b3)
	af = 1
p:
	if af == 0 {
		ag = al
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	W = b4 - 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = W
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	j = W
	e = b5
a:
	if e&64512 != 56320 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if b6 == j {
		goto P
	}
	aV = j - 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if aW&64512 != 55296 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aV
	ag = e + aW<<10 - 56613888
o:
	m.StepsLeft = b
	return ag
v:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	E = aY
	Y = aX
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = r
	if r == u {
		X = r
		goto n
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(aZ)
	goto x
A:
	if Y == i {
		j = i
		e = f
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(E-4))))
	if uint32(Z) < 192 {
		j = i
		e = f
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>5))+uint32(_consts[126]))))
	if an == 0 {
		j = i
		e = f
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[127])))
	if int32(uint32(a2)>>(uint(Z)%32))&1 == 0 {
		j = i
		e = f
		goto a
	}
	goto B
D:
	o = k
	s = 0
	H = L
	goto h
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(l)>>8)))))
	if as == 0 {
		goto R
	}
	if int32(1)<<(uint(int32(uint32(l)>>5)&7)%32)&as != 0 {
		N = k
		g = l
		goto g
	}
	o = k
	s = 0
	H = L
	goto h
R:
	o = k
	s = 0
	H = L
	goto h
b:
	ab = G
	goto q
e:
	aw = 0
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(n) <= uint32(br) {
		G = aw
		goto b
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if n == bs|1 {
		G = aw
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(n) < uint32(ax) {
		goto S
	}
	ay = bu + (n - ax)
T:
	az = bt + ay&65534
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aB = int32(uint32(aA) >> 8)
	if aA&128 == 0 {
		G = aB
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	G = bv<<8 | aB
	goto b
F:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(g) <= 65535 {
		goto U
	}
	if uint32(g) <= 1114111 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = bd - 1
i:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(a7+O<<1))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(F) < uint32(be) {
		n = F
		goto e
	}
	if uint32(F) < 64512 {
		x = F
		goto G
	}
	ab = int32(uint32(F)>>1) & 255 * 257
	goto q
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>5)&134217726))))
	O = a9 + g&63
	goto i
V:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if !(ba <= g) {
		m.StepsLeft = b - 1
		bc = Fn22741(m, w, g)
		a = m.M
		b = m.StepsLeft
		O = bc
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = bb - 2
	goto i
H:
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	z = g + int32(uint32(x)>>3) - bj
	if uint32(z) <= 65535 {
		goto W
	}
	if uint32(z) <= 1114111 {
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	P = bp - 1
j:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bi+P<<1))))
	n = bq
	goto e
W:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk+int32(uint32(z)>>5)&134217726))))
	P = bl + z&63
	goto j
X:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if !(bm <= z) {
		m.StepsLeft = b - 1
		bo = Fn22741(m, y, z)
		a = m.M
		b = m.StepsLeft
		P = bo
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	P = bn - 2
	goto j
S:
	ay = n
	goto T
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = v
	goto s
r:
	t = o
	aE = s
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE&65535) < 256 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if t == aF {
		goto c
	}
	I = t - 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(p) < uint32(bx) {
		goto c
	}
	if p&64512 != 56320 {
		goto Z
	}
	if uint32(I) <= uint32(aF) {
		Q = I
		h = p
		goto k
	}
	aH = t - 4
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if aI&64512 != 55296 {
		Q = I
		h = p
		goto k
	}
	Q = aH
	h = p + aI<<10 - 56613888
k:
	if h&-1024 != 55296 {
		goto aa
	}
	ad = 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(ad) < uint32(bH) {
		q = ad
		goto f
	}
	B = ad
ab:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(bI) <= uint32(B) {
		K = 0
		goto d
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(bJ) <= uint32(B) {
		q = B
		goto f
	}
	aJ = B & 6
	if 3 <= uint32(aJ) {
		goto ac
	}
	T = int32(uint32(aJ) >> 1)
t:
	if T != 0 {
		t = Q
		aE = T
		goto Y
	}
c:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	m.StepsLeft = b - 1
	Fn22132(m, bY, t, ae, l0+408, (ae-t)>>1, l1)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto ad
	}
	aQ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aQ < b0 {
		af = aQ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = t
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+412)))
	if U&17 != 0 {
		V = 0
		goto u
	}
	if U&2 != 0 {
		V = l0 + 414
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	V = b1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = V
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if U < 0 {
		goto ae
	}
	aR = U >> 5
af:
	aS = V + aR<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aS
	goto s
K:
	aD = aC
	goto L
Z:
	by = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(p)>>8)))))
	if aG == 0 {
		goto c
	}
	if int32(1)<<(uint(int32(uint32(p)>>5)&7)%32)&aG != 0 {
		Q = I
		h = p
		goto k
	}
	goto c
d:
	T = K
	goto t
f:
	aK = 0
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(q) <= uint32(bT) {
		K = aK
		goto d
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if q == bU|1 {
		K = aK
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(q) < uint32(aL) {
		goto ag
	}
	aM = bW + (q - aL)
ah:
	aN = bV + aM&65534
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	aP = int32(uint32(aO) >> 8)
	if aO&128 == 0 {
		K = aP
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aN-1))))
	K = bX<<8 | aP
	goto d
aa:
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(h) <= 65535 {
		goto ai
	}
	if uint32(h) <= 1114111 {
		goto aj
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	R = bF - 1
l:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(bz+R<<1))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(J) < uint32(bG) {
		q = J
		goto f
	}
	if uint32(J) < 64512 {
		B = J
		goto ab
	}
	T = int32(uint32(J)>>1) & 255 * 257
	goto t
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+int32(uint32(h)>>5)&134217726))))
	R = bB + h&63
	goto l
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if !(bC <= h) {
		m.StepsLeft = b - 1
		bE = Fn22741(m, A, h)
		a = m.M
		b = m.StepsLeft
		R = bE
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	R = bD - 2
	goto l
ac:
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	D = h + int32(uint32(B)>>3) - bL
	if uint32(D) <= 65535 {
		goto ak
	}
	if uint32(D) <= 1114111 {
		goto al
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	S = bR - 1
m:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bK+S<<1))))
	q = bS
	goto f
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM+int32(uint32(D)>>5)&134217726))))
	S = bN + D&63
	goto m
al:
	bO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if !(bO <= D) {
		m.StepsLeft = b - 1
		bQ = Fn22741(m, C, D)
		a = m.M
		b = m.StepsLeft
		S = bQ
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	S = bP - 2
	goto m
ag:
	aM = q
	goto ah
ad:
	m.StepsLeft = b
	return 0
ae:
	aR = b2
	goto af
M:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aU != o {
		v = o
		aq = aU
		L = H
		ar = aT
		goto C
	}
	goto N
O:
	m.StepsLeft = b
	return e
P:
	m.StepsLeft = b
	return e
Q:
	m.StepsLeft = b
	return e
}
