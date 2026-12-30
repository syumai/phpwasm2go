package p64

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p58"
	"math"
	"unsafe"
)

func Fn544(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, c, a3, a4, a5, s, a6, Z, D, a7, aa, a8, t, ab, a9, ac int32
	var u, ba, d, E, e, ad, v, o, bb, ae, af, F, G, ag, ah, bc int32
	var bd, ai, w, aj, x, ak, be, al, am, H, bf, an, bg, ao, bh, bi int32
	var bj, I, bk, bl, p, bm, bn, bo, bp, f, bq, ap, J, br, aq, bs int32
	var ar, bt, bu, bv, K, bw, bx, q, by, bz, bA, bB, h, bC, as, L int32
	var bD, at, bE, au, bF, bG, bH, N, bI, bJ, bK, bL, bM, O, bN, bO int32
	var bP, bQ, bR, bS, av, bT, bU, bV, P, bW, bX, bY, aw, bZ, g, b0 int32
	var l, b1, b2, b3, n, b4, b5, b6, i, b7, Q, b8, b9, ax, ca, cb int32
	var cc, cd, ce, y, cf, cg, ay, ch, ci, cj, az, ck, cl, cm, aA, cn int32
	var co, cp, aB, cq, cr, aC, cs, ct, aD, R, cu, aE, cv, aF, cw, cx int32
	var cy, S, cz, aG, aH, cA, z, aI, aJ, aK, aL, cB, cC, r, j, cD int32
	var cE, aM, T, cF, aN, cG, k, aO, A, cH, aP, aQ, U, V, aR, aS int32
	var cI, cJ, aT, B, aU, C, aV, cK, W, aW, cL, aX, X, cM, aY, cN int32
	var aZ, cO, cP, cQ, Y, cR, cS, cT, cU, a0, cV, cW, cX, cY, cZ, a1 int32
	var c0 int64
	_ = bO
	a2 = m.G0
	c = a2 - 192
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a3 != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = l0 + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z != D {
		goto t
	}
	t = D
u:
	m.StepsLeft = b - 1
	ab = Fn4556(m, t+44, 8648830, 16)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto v
	}
	ac = 0
w:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 48
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 176
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = s
	E = base.B2i32(ba == 8)
	e = a5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E&1 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if v != o {
		goto x
	}
	al = ad
y:
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != H {
		goto z
	}
	ao = H
A:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	m.StepsLeft = b - 1
	I = Fn818(m, ao, bh, bj, 0, c+160)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if bl == 6 {
		goto B
	}
	m.StepsLeft = b - 1
	bo = Fn4727(m, I)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = bo
h:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if ap != J {
		goto C
	}
	ar = J
D:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.StepsLeft = b - 1
	K = Fn818(m, ar, bt, bv, 0, c+160)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bx == 6 {
		goto E
	}
	m.StepsLeft = b - 1
	bA = Fn4727(m, K)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = bA
i:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if as != L {
		goto F
	}
	au = L
G:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	N = Fn818(m, au, bF, bH, 0, c+160)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bJ == 4 {
		goto H
	}
	m.StepsLeft = b - 1
	bL = Fn4715(m, N, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	O = bL
I:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bN
	m.StepsLeft = b - 1
	bO = Fn3258(m, c+96, c+76)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if bQ != 6 {
		goto J
	}
K:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	if av != bT {
		goto L
	}
M:
	m.StepsLeft = b - 1
	bV = Fn24564(m, f+16, 9029450)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b - 1
	P = Fn4502(m, 0, 8776194, c - -64)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bX&64 != 0 {
		g = P
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = bY - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		g = P
		goto c
	}
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	g = P
c:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if b0 != 6 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+176))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b1 == 0 {
		goto k
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b2&64 != 0 {
		i = l
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b3 + 1
	i = l
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b7 != 0 {
		goto N
	}
	Q = 9076941
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ca != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	m.StepsLeft = b - 1
	cd = Fn4502(m, 0, 8836258, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	y = cd
Q:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cf&64 != 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = cg - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4986(m, i)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
m:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci&64 != 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	az = cj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cl&64 != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = cm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4986(m, g)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
o:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if co&64 != 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = cp - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4986(m, h)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	Fn4702(m, c+176)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cs | 32
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if aD != R {
		goto R
	}
	aF = R
S:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+104))
	m.StepsLeft = b - 1
	S = Fn818(m, aF, cw, cy, 0, c+160)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aG == 10 {
		goto T
	}
	z = S
	aI = aG
U:
	aJ = aI & 255
	aK = 8
	aL = base.B2i32(aJ == aK)
	if aJ != aK {
		d = z
		E = aL
		e = y
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+4)))
	if cC&32 == 0 {
		d = z
		E = aL
		e = y
		goto f
	}
	r = y
V:
	j = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cD != 8 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM != T {
		goto W
	}
	k = T
X:
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if k != A {
		goto Y
	}
	W = aO
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aW&32 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aW & -33
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if aX != X {
		goto aa
	}
	aZ = X
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+104))
	m.StepsLeft = b - 1
	Y = Fn818(m, aZ, cO, cQ, 0, c+160)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if cS != 10 {
		j = Y
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = cT + 8
	goto q
r:
	m.G0 = c + 192
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	a7 = Fn4773(m, Z, D)
	a = m.M
	b = m.StepsLeft
	if a7&1 != 0 {
		goto ac
	}
	aa = 57529428
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = a8
	goto u
ac:
	aa = 57529304
	goto ad
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a9
	goto w
ae:
	r = e
	goto V
g:
	goto ae
x:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bb&1 != 0 {
		goto af
	}
	ai = v
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(w == o)
	if w == o {
		x = aj
		goto d
	}
	if w != 0 {
		ai = w
		goto ag
	}
	x = aj
d:
	ak = x
ah:
	if ak == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	al = be
	goto y
af:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if ae == 0 {
		goto ai
	}
	af = ae + 1
	F = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = af - 1
	ag = 0
	ah = base.B2i32(G != ag)
	if G == ag {
		x = ah
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+F)))
	if bd != o {
		af = G
		F = F + 4
		goto aj
	}
	x = ah
	goto d
ai:
	ak = 0
	goto ah
z:
	m.StepsLeft = b - 1
	bf = Fn4773(m, am, H)
	a = m.M
	b = m.StepsLeft
	if bf&1 != 0 {
		goto ak
	}
	an = 57529428
al:
	bg = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bg
	goto A
ak:
	an = 57529304
	goto al
B:
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bm&64 != 0 {
		f = p
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bn + 1
	f = p
	goto h
C:
	m.StepsLeft = b - 1
	br = Fn4773(m, ap, J)
	a = m.M
	b = m.StepsLeft
	if br&1 != 0 {
		goto am
	}
	aq = 57529428
an:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bs
	goto D
am:
	aq = 57529304
	goto an
E:
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if by&64 != 0 {
		h = q
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bz + 1
	h = q
	goto i
F:
	m.StepsLeft = b - 1
	bD = Fn4773(m, as, L)
	a = m.M
	b = m.StepsLeft
	if bD&1 != 0 {
		goto ao
	}
	at = 57529428
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bE
	goto G
ao:
	at = 57529304
	goto ap
H:
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bK
	goto I
J:
	m.StepsLeft = b - 1
	Fn4702(m, c+176)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	goto K
j:
	g = f
	goto c
L:
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	if av != bU {
		goto j
	}
	goto M
k:
	m.StepsLeft = b - 1
	n = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+26)) = uint8(b5)
	c0 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c0
	b6 = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(b6)
	i = n
	goto l
N:
	Q = 9028285
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = e
	*(*int32)(unsafe.Add(a, uint32(c+52))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+48))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	m.StepsLeft = b - 1
	cb = Fn4502(m, 0, 8836253, c+32)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	y = cb
	goto Q
R:
	m.StepsLeft = b - 1
	cu = Fn4773(m, aD, R)
	a = m.M
	b = m.StepsLeft
	if cu&1 != 0 {
		goto aq
	}
	aE = 57529428
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cv
	goto S
aq:
	aE = 57529304
	goto ar
T:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	z = aH + 8
	aI = cA
	goto U
as:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = r
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cU&64 != 0 {
		goto at
	}
	a0 = 262
au:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = a0
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	cW = *(*int32)(unsafe.Add(a, _consts[3]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+120))
	m.StepsLeft = b - 1
	Fn809(m, t, cV, cX, c+144)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cZ&64 != 0 {
		goto av
	}
	a1 = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	goto r
b:
	goto as
W:
	m.StepsLeft = b - 1
	cF = Fn4773(m, aM, T)
	a = m.M
	b = m.StepsLeft
	if cF&1 != 0 {
		goto ax
	}
	aN = 57529428
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	k = cG
	goto X
ax:
	aN = 57529304
	goto ay
Y:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if cH&1 != 0 {
		goto az
	}
	aT = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(B == k)
	if B == k {
		C = aU
		goto e
	}
	if B != 0 {
		aT = B
		goto aA
	}
	C = aU
e:
	aV = C
aB:
	if aV == 0 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	W = cK
	goto Z
az:
	aP = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aP == 0 {
		goto aC
	}
	aQ = aP + 1
	U = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = aQ - 1
	aR = 0
	aS = base.B2i32(V != aR)
	if V == aR {
		C = aS
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(A)+288))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+U)))
	if cJ != k {
		aQ = V
		U = U + 4
		goto aD
	}
	C = aS
	goto e
aC:
	aV = 0
	goto aB
aa:
	m.StepsLeft = b - 1
	cM = Fn4773(m, aX, X)
	a = m.M
	b = m.StepsLeft
	if cM&1 != 0 {
		goto aE
	}
	aY = 57529428
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cN
	goto ab
aE:
	aY = 57529304
	goto aF
at:
	a0 = 6
	goto au
av:
	a1 = 6
	goto aw
}
func Fn644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, al, p, a1, q, a2, a3, am, a4, an, ao, ap, a5, a6, r, a7 int32
	var s, a8, t, a9, ba, bb, u, aq, bc, bd, d, be, i, v, bf, w int32
	var bg, x, bh, y, bi, bj, bk, z, ar, bl, bm, bn, A, bo, B, bp int32
	var C, bq, br, bs, D, as, bt, bu, c, at, bv, au, E, av, F, bw int32
	var G, bx, by, aw, bz, ax, ay, az, aA, bA, bB, bC, bD, aB, H, bE int32
	var I, bF, J, bG, bH, bI, K, aC, bJ, bK, aD, j, L, aE, N, bL int32
	var O, bM, bN, aF, bO, aG, aH, aI, aJ, bP, bQ, P, bR, Q, bS, R int32
	var bT, bU, bV, S, aK, bW, bX, bY, bZ, T, b0, U, b1, V, b2, b3 int32
	var b4, W, aL, b5, b6, k, X, aM, b7, Y, b8, e, b9, aN, Z, ca int32
	var aa, cb, cc, aO, cd, aP, aQ, aR, ce, cf, cg, ab, aS, ch, ac, ci int32
	var aT, ad, cj, ae, ck, cl, aU, cm, aV, aW, aX, aY, cn, co, cp, cq int32
	var cr, af, aZ, cs, ag, ct, f, g, cu, cv, cw, h, l, n, cx, cy int32
	var ah, cz, ai, cA, aj, cB, cC, cD, ak, a0, cE, cF, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a9, bi, bq, bx, bG, bM, bT, b2, cb, ck, cu, cB
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = al + 2
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(a1) {
		an = o
		ao = al
		ap = p
		goto f
	}
	q = p
g:
	m.StepsLeft = b - 1
	a2 = Fn5067(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = am
	ao = a4
	ap = q
f:
	a5 = 31520
	*(*uint16)(unsafe.Add(a, uint32(an+ao)+16)) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ap
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(a8) {
		u = s
		aq = r
		goto i
	}
	t = s
j:
	m.StepsLeft = b - 1
	a9 = Fn5067(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t
	aq = bb
i:
	bc = 10
	*(*uint8)(unsafe.Add(a, uint32(u+aq+15))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = u
	d = l2 + 1
	m.StepsLeft = b - 1
	Fn632(m, l0, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = 0
	v = l1 + 12
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bf) <= uint32(i) {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if at != 0 {
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&32 != 0 {
		goto o
	}
	aB = au
p:
	if aB&4096 != 0 {
		goto q
	}
r:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto s
	}
	O = j
t:
	m.StepsLeft = b - 1
	bM = Fn5067(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = aF
	aH = O
	aI = bO
u:
	if j != 0 {
		goto v
	}
w:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aH
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bQ != 0 {
		goto x
	}
y:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b9 == 287 {
		goto A
	}
	if e == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = aT + 3
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cj) {
		aV = aT
		aW = e
		aX = ad
		goto C
	}
	ae = ad
D:
	m.StepsLeft = b - 1
	ck = Fn5067(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = cm
	aW = aU
	aX = ae
C:
	aY = aV + aW
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(aY)+18)) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = aX
	m.StepsLeft = b - 1
	Fn631(m, l0, k, l2+2)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn632(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto E
	}
	aZ = 125
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = cs + 1
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(ct) {
		h = ag
		l = af
		n = aZ
		goto c
	}
	f = ag
	g = aZ
b:
	m.StepsLeft = b - 1
	cu = Fn5067(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = f
	l = cw
	n = g
c:
	*(*uint8)(unsafe.Add(a, uint32(h+l+15))) = uint8(n)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = h
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(cy-1) {
		goto F
	}
G:
	i = i + 1
	v = v + 4
	goto k
e:
	q = 2
	goto g
a:
	m.StepsLeft = b
	return
h:
	t = 1
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bh) {
		z = x
		ar = w
		goto I
	}
	y = x
J:
	m.StepsLeft = b - 1
	bi = Fn5067(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	ar = bk
I:
	bl = 10
	*(*uint8)(unsafe.Add(a, uint32(z+ar+15))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = z
	m.StepsLeft = b - 1
	Fn632(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bo + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bp) {
		D = B
		as = A
		goto L
	}
	C = B
M:
	m.StepsLeft = b - 1
	bq = Fn5067(m, l0, C, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = C
	as = bs
L:
	bt = 125
	*(*uint8)(unsafe.Add(a, uint32(D+as+15))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = D
	m.StepsLeft = b
	return
H:
	y = 1
	goto J
K:
	C = 1
	goto M
m:
	m.StepsLeft = b - 1
	Fn628(m, l0, at, d, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = av + 6
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(bw) {
		ax = av
		ay = E
		az = F
		goto O
	}
	G = F
P:
	m.StepsLeft = b - 1
	bx = Fn5067(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = bz
	ay = aw
	az = G
O:
	aA = ax + ay
	bA = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(aA)+20)) = uint16(bA)
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = az
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bD
	goto p
N:
	G = 6
	goto P
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bE + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(bF) {
		K = I
		aC = H
		goto R
	}
	J = I
S:
	m.StepsLeft = b - 1
	bG = Fn5067(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	aC = bI
R:
	bJ = 38
	*(*uint8)(unsafe.Add(a, uint32(K+aC+15))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = K
	goto r
Q:
	J = 1
	goto S
s:
	aE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = aE + j
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(bL) {
		aG = L
		aH = N
		aI = aE
		goto u
	}
	O = N
	goto t
v:
	aJ = 16
	base.MemoryCopy(m, aG+aI+aJ, aD+aJ, j)
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto T
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bR + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(bS) {
		S = Q
		aK = P
		goto U
	}
	R = Q
V:
	m.StepsLeft = b - 1
	bT = Fn5067(m, l0, R, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = R
	aK = bV
U:
	bW = 40
	*(*uint8)(unsafe.Add(a, uint32(S+aK+15))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = S
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn627(m, l0, bY, 0, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = b0 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(b1) {
		W = U
		aL = T
		goto X
	}
	V = U
Y:
	m.StepsLeft = b - 1
	b2 = Fn5067(m, l0, V, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V
	aL = b4
X:
	b5 = 41
	*(*uint8)(unsafe.Add(a, uint32(W+aL+15))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = W
	goto y
T:
	R = 1
	goto V
W:
	V = 1
	goto Y
d:
	f = 1
	g = 59
	goto b
z:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto d
	}
	aM = 59
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b8) <= uint32(Y) {
		f = Y
		g = aM
		goto b
	}
	h = Y
	l = X
	n = aM
	goto c
A:
	if e == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = aN + 4
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ca) {
		aP = aN
		aQ = e
		aR = Z
		goto aa
	}
	aa = Z
ab:
	m.StepsLeft = b - 1
	cb = Fn5067(m, l0, aa, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cd
	aQ = aO
	aR = aa
aa:
	*(*int32)(unsafe.Add(a, uint32(aP+aQ)+16)) = 540949792
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aR
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn627(m, l0, cf, 0, d)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == 0 {
		goto d
	}
	aS = 59
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ch + 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ci) <= uint32(ac) {
		f = ac
		g = aS
		goto b
	}
	h = ac
	l = ab
	n = aS
	goto c
Z:
	aa = 4
	goto ab
B:
	ae = 3
	goto D
E:
	f = 1
	g = 125
	goto b
F:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 0 {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = cz + 1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(cA) {
		ak = ai
		a0 = ah
		goto ad
	}
	aj = ai
ae:
	m.StepsLeft = b - 1
	cB = Fn5067(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = aj
	a0 = cD
ad:
	cE = 10
	*(*uint8)(unsafe.Add(a, uint32(ak+a0+15))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = ak
	m.StepsLeft = b - 1
	Fn632(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto G
ac:
	aj = 1
	goto ae
}
func Fn738(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aG, c, aH, aI, R, F, d, v, aJ, aK, aL, w, f, S, T int32
	var aM, aN, aO, aP, aQ, o, g, aR, U, V, aS, x, aT, p, i, aU int32
	var W, aV, aW, aX, aY, aZ, X, a0, y, Y, a1, Z, a2, aa, a3, a4 int32
	var q, z, ab, a5, A, a6, ac, a7, a8, a9, ba, j, bb, bc, ad, bd int32
	var B, ae, be, af, bf, ag, bg, bh, r, C, ah, bi, D, bj, ai, bk int32
	var bl, bm, bn, k, e, G, bo, bp, bq, br, bs, bt, bu, bv, h, bw int32
	var aj, bx, by, bz, bA, E, bB, ak, bC, bD, al, bE, bF, bG, bH, H int32
	var bI, am, bJ, an, bK, bL, bM, I, bN, ao, bO, J, ap, bP, bQ, bR int32
	var bS, aq, bT, bU, bV, bW, bX, ar, bY, bZ, b0, b1, as, b2, b3, K int32
	var l, b4, b5, b6, s, at, L, b7, au, b8, av, aw, N, ax, b9, ca int32
	var cb, cc, t, cd, ce, cf, cg, ay, ch, ci, O, n, cj, ck, cl, az int32
	var cm, cn, co, u, aA, P, cp, aB, cq, aC, aD, cr, aE, cs, ct, cu int32
	var cv, cw, aF, cx, cy int32
	var cz int64
	_, _, _, _ = br, bQ, bV, cx
	Q = 0
	aG = m.G0
	c = aG - 128
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = Q
	F = aH
	d = aI
	v = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ&4 != 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = aL
	f = aK
	S = v
	T = d + 24
w:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aM == 0 {
		goto c
	}
	if f != 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ax&8192 != 0 {
		goto y
	}
	if ax&32768 == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	t = Fn4721(m, w)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(ce) {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay != 0 {
		O = ay
		goto k
	}
	m.StepsLeft = b - 1
	ch = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	O = ch
k:
	m.StepsLeft = b - 1
	n = Fn4592(m, O, t, d)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ck&64 != 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	az = cl - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4986(m, t)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
l:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if cn == 0 {
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(co != 10)|base.B2i32(aA != 1) == 0 {
		goto C
	}
	aC = aA
	aD = u
D:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
c:
	R = f
	F = F - 1
	d = T
	v = S
	goto u
f:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cu & -3
	m.StepsLeft = b - 1
	Fn4702(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cw
	cz = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(h))) = cz
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aF == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	m.StepsLeft = b - 1
	cx = Fn4592(m, aF, f, c+104)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
m:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cr != 10 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	cs = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if cs == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3332(m, aE+24, e)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto f
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
v:
	w = v
	f = R
	S = v + 1
	T = d + 16
	goto w
x:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aN == 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 0
	be = m.G0
	af = be - 16
	m.G0 = af
	bf = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if bf != 0 {
		goto F
	}
G:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bg != 0 {
		k = ae
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bh == 0 {
		k = ae
		goto d
	}
	k = -1
d:
	m.G0 = af + 16
	e = k
n:
	if 4294967293 < uint32(e-1) {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&16 != 0 {
		goto o
	}
	if G&512 != 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	h = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bw&33554431 != 0 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	if ao&65280 == 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bO + 1
	goto f
E:
	m.StepsLeft = b - 1
	aO = Fn4823(m, f, c+80, c+124, c+100)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		e = -1
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	o = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	g = Fn5034(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	U = g + 16
	if o != 0 {
		goto J
	}
K:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(o+U))) = uint8(V)
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if x == V {
		goto g
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aT == 42 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn24556(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn5034(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	W = i + 16
	if p != 0 {
		goto L
	}
M:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(p+W))) = uint8(aV)
	m.StepsLeft = b - 1
	aW = Fn3265(m, i)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aW
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aY&64 != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	X = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4986(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = 0
	a1 = m.G0
	Z = a1 - 16
	m.G0 = Z
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+112))
	if a2 != 0 {
		goto N
	}
O:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if a3 != 0 {
		j = Y
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a4 == 0 {
		j = Y
		goto e
	}
	j = -1
e:
	m.G0 = Z + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bb&64 != 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bc - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4986(m, g)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[12])) = aS
	e = j
	goto n
a:
	m.StepsLeft = b
	return
J:
	base.MemoryCopy(m, U, aQ, o)
	goto K
L:
	base.MemoryCopy(m, W, x, p)
	goto M
P:
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if z&14 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	if ab == 0 {
		goto Q
	}
	A = ab
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a6 == A {
		goto h
	}
	if z&8 != 0 {
		goto S
	}
T:
	if z&4 != 0 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	m.StepsLeft = b - 1
	ba = Fn4447(m, a9, A)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto q
	}
h:
	j = q
	goto e
N:
	m.StepsLeft = b - 1
	aa = Fn4558(m, y+88, g)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto P
	}
	goto O
q:
	j = -1
	goto e
Q:
	m.StepsLeft = b - 1
	a5 = Fn3254(m)
	a = m.M
	b = m.StepsLeft
	A = a5
	goto R
S:
	m.StepsLeft = b - 1
	ac = Fn4446(m, A, y, g)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto V
	}
	if z&1 != 0 {
		goto h
	}
	goto T
V:
	j = ac
	goto e
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a7 != y {
		j = 0
		goto e
	}
	goto q
W:
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if C&14 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	if ah == 0 {
		goto X
	}
	D = ah
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bj == D {
		goto i
	}
	if C&8 != 0 {
		goto Z
	}
aa:
	if C&4 != 0 {
		goto ab
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	m.StepsLeft = b - 1
	bn = Fn4447(m, bm, D)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto r
	}
i:
	k = r
	goto d
F:
	m.StepsLeft = b - 1
	ag = Fn4558(m, B+88, f)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto W
	}
	goto G
r:
	k = -1
	goto d
X:
	m.StepsLeft = b - 1
	bi = Fn3254(m)
	a = m.M
	b = m.StepsLeft
	D = bi
	goto Y
Z:
	m.StepsLeft = b - 1
	ai = Fn4446(m, D, B, f)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto ac
	}
	if C&1 != 0 {
		goto i
	}
	goto aa
ac:
	k = ai
	goto d
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bk != B {
		k = 0
		goto d
	}
	goto r
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if ap&8192 != 0 {
		goto ad
	}
	if ap&32768 == 0 {
		goto ae
	}
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(bZ) {
		goto ag
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as != 0 {
		K = as
		goto s
	}
	m.StepsLeft = b - 1
	b2 = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	K = b2
s:
	m.StepsLeft = b - 1
	l = Fn4592(m, K, f, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if b5 == 0 {
		goto t
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(b6 != 10)|base.B2i32(at != 1) == 0 {
		goto ah
	}
	av = at
	aw = s
ai:
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
t:
	goto c
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	br = Fn4823(m, bq, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bp
	bt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8518038, c+32)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
I:
	aj = G & 128
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bx == 10 {
		goto aj
	}
	if aj == 0 {
		goto j
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bF == 0 {
		goto j
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bG&2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3287(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
aj:
	if aj != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bz = Fn3331(m, e, d, 1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = E
	if ak&65280 != 0 {
		goto al
	}
	al = E
am:
	m.StepsLeft = b - 1
	Fn3326(m, al+24, e)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto m
ak:
	m.StepsLeft = b - 1
	Fn3289(m, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
al:
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bC + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = bD
	goto am
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = H
	if am&65280 != 0 {
		goto an
	}
ao:
	an = c + 80
	m.StepsLeft = b - 1
	bK = Fn3292(m, e, an, 1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4702(m, an)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ + 1
	goto ao
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if e != -1 {
		goto ap
	}
	aq = 9076941
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bP
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8518093, c - -64)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
ap:
	m.StepsLeft = b - 1
	bQ = Fn4823(m, f, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aq = bS
	goto aq
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if e != -1 {
		goto ar
	}
	ar = 9076941
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8767333, c+48)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto af
ar:
	m.StepsLeft = b - 1
	bV = Fn4823(m, f, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ar = bX
	goto as
ag:
	m.StepsLeft = b - 1
	b0 = Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	K = b0
	goto s
ah:
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if au&65280 == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	av = b8
	aw = L
	goto ai
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8797694, c+16)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
z:
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8769780, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	cf = Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	O = cf
	goto k
C:
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if aB&65280 == 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = cq
	aD = P
	goto D
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn731(m, g, e, 8861365, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1186(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, e, ac, aL, aM, K, aN, ad, aO, L, aP, ae, aQ, p, i int32
	var aR, N, q, aS, af, ag, O, P, ah, ai, aT, aU, aj, r, ak, s int32
	var al, aV, Q, aW, am, aX, aY, R, aZ, an, a0, t, a1, a2, u, a3 int32
	var a4, a5, v, a6, a7, ao, a8, w, a9, ba, bb, x, bc, bd, ap, aq int32
	var y, z, A, B, C, be int32
	var bf, S, c, bg, T, d, bh, bi, f, U, ar, D, as, at, E, bj float64
	var bk, g, V, au, F, av, aw, n, bl, bm, h, W, ax, G, ay, az float64
	var H, bn, bo, j, X, aA, I, aB, aC, aD, aE, o float64
	var bp, Y, bq, Z, aa, br, bs, ab, k, bt, aF, bu, aG, J, aH, bv int64
	var aI, bw, bx, aJ int64
	l = 0
	aK = m.G0
	e = aK - 32
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac&-2 != 2 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 5 {
		goto m
	}
	ad = 1
	m.StepsLeft = b - 1
	S = Fn720(m, K, ad)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if base.F64_ne(S, S) != 0 {
		ap = K
		aq = ad
		goto h
	}
	c = S
n:
	L = l0 - -64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP == 5 {
		goto o
	}
	ae = 2
	m.StepsLeft = b - 1
	T = Fn720(m, L, ae)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if base.F64_ne(T, T) != 0 {
		ap = L
		aq = ae
		goto h
	}
	d = T
p:
	if ac == 2 {
		goto q
	}
	p = l0 + 80
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aR != 8 {
		R = i
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		Q = N
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if q == i {
		Q = N
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aS&1 != 0 {
		goto r
	}
	aj = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(r == i)
	if r == i {
		s = ak
		goto e
	}
	if r != 0 {
		aj = r
		goto s
	}
	s = ak
e:
	al = s
t:
	if al == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = aV
j:
	aW = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	am = aW
v:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807) < 9218868437227405312 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn700(m, 1, 8673885, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn693(m, C, A, B, y, z)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn692(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		y = 0
		z = l
		A = l
		B = l
		C = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	y = 20
	z = ap
	A = aq
	B = l
	C = 9
	goto c
m:
	bf = *(*float64)(unsafe.Add(a, uint32(K)))
	c = bf
	goto n
o:
	bg = *(*float64)(unsafe.Add(a, uint32(L)))
	d = bg
	goto p
w:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto x
	}
	t = aM - 16
	switch am - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		goto b
	}
i:
	if R == 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	an = 3
	y = 0
	z = p
	A = an
	B = aZ + 16
	C = an
	goto c
u:
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	R = aY
	goto i
q:
	am = 1
	goto v
r:
	af = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if af == 0 {
		goto D
	}
	ag = af + 1
	O = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ag - 1
	ah = 0
	ai = base.B2i32(P != ah)
	if P == ah {
		s = ai
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+O)))
	if aU != i {
		ag = P
		O = O + 4
		goto E
	}
	s = ai
	goto e
D:
	al = 0
	goto t
C:
	y = 18
	z = p
	A = 3
	B = l
	C = 9
	goto c
x:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8673885, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
B:
	if base.F64_ge(c, d) != 0 {
		goto F
	}
	bv = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bv
	bb = m.G0
	x = bb - 16
	m.G0 = x
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bo = Fn24474(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	j = base.F64_sub(d, bo)
H:
	X = base.F64_div(d, j)
	aA = base.F64_div(c, j)
	I = base.F64_sub(X, aA)
	aB = base.F64_ceil(I)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto I
	}
	aC = base.F64_sub(X, base.F64_add(aA, I))
J:
	aI = base.I64_trunc_sat_f64_u(aB) + base.I64_extend_i32_u(base.F64_eq(I, aB)&base.F64_gt(aC, float64(0)))
	if base.B2i32(uint64(aI) < 2)|base.F64_ge(c, d) != 0 {
		o = math.Float64frombits(uint64(0x7ff8000000000000))
		goto k
	}
	bw = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	m.StepsLeft = b - 1
	bx = Fn1716(m, x+8, aI-2)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aJ = bx + 1
	aD = base.F64_mul(j, base.F64_convert_i64_u(aJ&3))
	aE = base.F64_mul(j, base.F64_convert_i64_u(int64(uint64(aJ)>>2)))
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto K
	}
	o = base.F64_add(aD, base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), aE), float64(4)))
k:
	m.G0 = x + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	if base.F64_eq(o, o) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4529(m, 8982470, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
A:
	if base.F64_ge(c, d) != 0 {
		goto L
	}
	bt = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
	ao = 16
	a8 = m.G0
	w = a8 - ao
	m.G0 = w
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bm = Fn24474(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	h = base.F64_sub(d, bm)
N:
	W = base.F64_div(d, h)
	ax = base.F64_div(c, h)
	G = base.F64_sub(W, ax)
	ay = base.F64_ceil(G)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto O
	}
	az = base.F64_sub(W, base.F64_add(ax, G))
P:
	aF = base.I64_trunc_sat_f64_u(ay) + base.I64_extend_i32_u(base.F64_eq(G, ay)&base.F64_gt(az, float64(0)))
	if base.B2i32(aF == 0)|base.F64_ge(c, d) != 0 {
		H = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(e+ao)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bu
	aG = aF - 1
	m.StepsLeft = b - 1
	J = Fn1716(m, w+8, aG)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto Q
	}
	if J == aG {
		H = d
		goto f
	}
	aH = J + 1
	H = base.F64_add(base.F64_mul(h, base.F64_convert_i64_u(aH&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(aH)>>2)))), float64(4)))
f:
	m.G0 = w + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = H
	goto b
z:
	if base.F64_gt(c, d) != 0 {
		goto R
	}
	br = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	a5 = m.G0
	v = a5 - 16
	m.G0 = v
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bk = Fn24474(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	g = base.F64_sub(d, bk)
T:
	if base.F64_gt(c, d) != 0 {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bs
	V = base.F64_div(d, g)
	au = base.F64_div(c, g)
	F = base.F64_sub(V, au)
	av = base.F64_ceil(F)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto U
	}
	aw = base.F64_sub(V, base.F64_add(au, F))
V:
	ab = base.I64_trunc_sat_f64_u(av) + base.I64_extend_i32_u(base.F64_eq(F, av)&base.F64_gt(aw, float64(0)))
	m.StepsLeft = b - 1
	k = Fn1716(m, v+8, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto W
	}
	if k == ab {
		n = d
		goto d
	}
	n = base.F64_add(base.F64_mul(g, base.F64_convert_i64_u(k&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(k)>>2)))), float64(4)))
d:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = n
	goto b
y:
	if base.F64_ge(c, d) != 0 {
		goto X
	}
	bp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bp
	a2 = m.G0
	u = a2 - 16
	m.G0 = u
	if base.F64_gt(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bi = Fn24474(m, d, float64(-1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	f = base.F64_sub(d, bi)
Z:
	U = base.F64_div(d, f)
	ar = base.F64_div(c, f)
	D = base.F64_sub(U, ar)
	as = base.F64_ceil(D)
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto aa
	}
	at = base.F64_sub(U, base.F64_add(ar, D))
ab:
	Y = base.I64_trunc_sat_f64_u(as) + base.I64_extend_i32_u(base.F64_eq(D, as)&base.F64_gt(at, float64(0)))
	if base.B2i32(Y == 0)|base.F64_ge(c, d) != 0 {
		E = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bq
	m.StepsLeft = b - 1
	Z = Fn1716(m, u+8, Y-1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if base.F64_le(base.F64_abs(c), base.F64_abs(d)) != 0 {
		goto ac
	}
	E = base.F64_add(base.F64_mul(f, base.F64_convert_i64_u(Z&3)), base.F64_mul(base.F64_add(base.F64_mul(c, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(Z)>>2)))), float64(4)))
g:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = E
	goto b
X:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8987243, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
Y:
	m.StepsLeft = b - 1
	bh = Fn24474(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	f = base.F64_sub(bh, c)
	goto Z
aa:
	at = base.F64_sub(base.F64_div(base.F64_neg(c), f), base.F64_sub(D, U))
	goto ab
ac:
	aa = Z + 1
	if aa == Y {
		E = c
		goto g
	}
	E = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(aa)>>2)))), float64(4)), base.F64_mul(f, base.F64_convert_i64_u(aa&3)))
	goto g
R:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8987191, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	bj = Fn24474(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	g = base.F64_sub(bj, c)
	goto T
U:
	aw = base.F64_sub(base.F64_div(base.F64_neg(c), g), base.F64_sub(F, V))
	goto V
W:
	if k == ab {
		n = c
		goto d
	}
	n = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(k)>>2)))), float64(4)), base.F64_mul(g, base.F64_convert_i64_u(k&3)))
	goto d
L:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8987243, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	bl = Fn24474(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	h = base.F64_sub(bl, c)
	goto N
O:
	az = base.F64_sub(base.F64_div(base.F64_neg(c), h), base.F64_sub(G, W))
	goto P
Q:
	H = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(J)>>2)))), float64(4)), base.F64_mul(h, base.F64_convert_i64_u(J&3)))
	goto f
F:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8987243, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	bn = Fn24474(m, c, float64(1.7976931348623157e+308))
	a = m.M
	b = m.StepsLeft
	j = base.F64_sub(bn, c)
	goto H
I:
	aC = base.F64_sub(base.F64_div(base.F64_neg(c), j), base.F64_sub(I, X))
	goto J
K:
	o = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(d, float64(0.25)), aE), float64(4)), aD)
	goto k
}
func Fn1812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ad, ae, aZ, af, a0, c, a1, ag, ah, ai, a2, u, aj, ak, a3 int32
	var e, v, C, al, a4, a5, a6, am, l, an, ao, D, ap, a7, aq, ar int32
	var as, a8, a9, ba, bb, p, E, F, bc, at, w, f, au, G, bd, be int32
	var bf, av, j, aw, ax, bg, bh, bi, bj, bk, g, H, ay, x, bl, bm int32
	var bn, az, n, aA, aB, aC, bo, bp, q, r, bq, br, I, bs, aD, J int32
	var K, L, aE, aF, aG, N, aH, O, bt, bu, bv, d, P, aI, y, bw int32
	var bx, by, aJ, o, aK, aL, z, bz, bA, s, t, bB, bC, Q, bD, aM int32
	var R, S, T, aN, aO, aP, U, aQ, V, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, aR, aS, h, A, W, bO, bP, bQ, k, aT, aU, aV, X int32
	var aW, bR, aX, aY, bS, bT, bU, bV, Y, Z, aa, ab, bW, B, bX, ac int32
	var bY, bZ, b0, b1 float64
	i = 0
	ad = 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae&-2 != ad {
		goto u
	}
	af = 9
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a0 != 7 {
		goto v
	}
	c = l0 + 48
	if ae == 2 {
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - 2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
	ag = 3
	ah = l0 + 80
	m.StepsLeft = b - 1
	ai = Fn714(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	switch ai {
	case 0:
		goto i
	default:
	case 2:
		Y = af
		Z = ah
		aa = ai
		ab = ag
		goto j
	}
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 4 {
		goto x
	}
	e = ak
	v = 0
	C = aj
	al = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if a4&4 != 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = a6
	l = a5
	an = v
	ao = e + 24
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 0 {
		goto k
	}
	if D == 10 {
		goto B
	}
	aq = e
	ar = D
C:
	as = ar & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != a8 {
		goto k
	}
	if 4 <= uint32(as) {
		goto D
	}
E:
	if l2 == 0 {
		goto e
	}
	if l != 0 {
		goto F
	}
	ac = am
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
m:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bX + 1
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn693(m, Y, ab, 0, aa, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn692(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		Y = 1
		Z = i
		aa = i
		ab = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
v:
	Y = af
	Z = l0 - -64
	aa = 6
	ab = ad
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
x:
	aR = 0
	aS = aR
	h = ak
	A = aR
	W = aj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bO&4 != 0 {
		goto H
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = bP
	aT = bQ
	aU = A
	aV = h + 24
I:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if X == 0 {
		goto n
	}
	if X == 10 {
		goto J
	}
	aX = h
	aY = X
K:
	if aY&255 != 4 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS != bT {
		goto n
	}
	if l2 == 0 {
		goto e
	}
	if k != 0 {
		goto L
	}
	ac = aT
	goto q
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bc - 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	d = F
	P = E
	aI = i
	y = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bw&4 != 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = by
	o = bx
	aK = y
	aL = d + 24
Q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bz - 4 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
o:
	m.StepsLeft = b - 1
	bG = Fn4758(m, c, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto c
	}
b:
	d = aL
	P = P - 1
	aI = o
	y = aK
	goto O
z:
	am = v
	l = al
	an = v + 1
	ao = e + 16
	goto A
k:
	e = ao
	v = an
	C = C - 1
	al = l
	goto y
B:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	ar = a7
	goto C
D:
	m.StepsLeft = b - 1
	a9 = Fn4764(m, c, aq)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto k
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bb&64 != 0 {
		goto f
	}
	B = l
	goto m
r:
	if l2 == 0 {
		goto e
	}
	if j != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	m.StepsLeft = b
	return
N:
	g = F
	H = E
	ay = i
	x = i
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bl&4 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = bn
	n = bm
	aA = x
	aB = g + 24
X:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aC != 6 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == r {
		goto g
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if bq <= 57 {
		goto Z
	}
aa:
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if I != bs {
		goto h
	}
	aD = 16
	J = 0
	if I == J {
		O = J
		goto s
	}
	K = q + aD
	L = r + aD
	aE = I
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == aG {
		goto ac
	}
	O = aF - aG
s:
	if O == 0 {
		goto g
	}
h:
	g = aB
	H = H - 1
	ay = n
	x = aA
	goto V
M:
	at = 0
	w = at
	f = F
	au = at
	G = E
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bd&4 != 0 {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = bf
	j = be
	aw = w
	ax = f + 24
af:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bg {
	case 0:
		goto p
	default:
	case 4:
		goto ag
	}
	m.StepsLeft = b - 1
	bh = Fn4758(m, c, f)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto p
	}
	goto r
ae:
	av = w
	j = au
	aw = w + 1
	ax = f + 16
	goto af
p:
	w = aw
	f = ax
	au = j
	G = G - 1
	goto ad
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == bk {
		goto r
	}
	goto p
W:
	az = x
	n = ay
	aA = x + 1
	aB = g + 16
	goto X
g:
	if l2 == 0 {
		goto e
	}
	if n != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	m.StepsLeft = b
	return
Y:
	if aC == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn4758(m, c, g)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto h
	}
	goto g
ai:
	m.StepsLeft = b - 1
	bt = Fn4789(m, q, r)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto h
	}
	goto g
Z:
	br = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if br < 58 {
		goto ai
	}
	goto aa
ac:
	N = 1
	aH = aE - N
	if aH != 0 {
		K = K + N
		L = L + N
		aE = aH
		goto ab
	}
	O = J
	goto s
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bv&64 != 0 {
		goto f
	}
	B = n
	goto m
aj:
	if l2 == 0 {
		goto e
	}
	if o != 0 {
		goto ak
	}
	ac = aJ
	goto q
P:
	aJ = y
	o = aI
	aK = y + 1
	aL = d + 16
	goto Q
c:
	goto aj
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ == bK {
		goto c
	}
	goto b
am:
	b1 = *(*float64)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(b1, base.F64_convert_i32_s(bI)) != 0 {
		goto b
	}
	goto c
T:
	if z != 6 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == t {
		goto c
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if bB <= 57 {
		goto an
	}
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Q != bD {
		goto b
	}
	aM = 16
	R = 0
	if Q == R {
		V = R
		goto t
	}
	S = s + aM
	T = t + aM
	aN = Q
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO == aP {
		goto aq
	}
	V = aO - aP
t:
	if V == 0 {
		goto c
	}
	goto b
S:
	switch z - 4 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto o
	}
R:
	switch z - 4 {
	case 0:
		goto al
	case 1:
		goto am
	default:
		goto o
	}
ar:
	b0 = *(*float64)(unsafe.Add(a, uint32(c)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(b0, base.F64_convert_i32_s(bA)) != 0 {
		goto c
	}
	goto b
as:
	bY = *(*float64)(unsafe.Add(a, uint32(c)))
	bZ = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(bY, bZ) != 0 {
		goto c
	}
	goto b
at:
	m.StepsLeft = b - 1
	bE = Fn4789(m, s, t)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto c
	}
	goto b
an:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bC < 58 {
		goto at
	}
	goto ao
aq:
	U = 1
	aQ = aN - U
	if aQ != 0 {
		S = S + U
		T = T + U
		aN = aQ
		goto ap
	}
	V = R
	goto t
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bL&64 != 0 {
		goto f
	}
	B = o
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bM&64 != 0 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bN + 1
	goto l
H:
	k = aS
	aT = A
	aU = A + 1
	aV = h + 16
	goto I
n:
	aS = k
	h = aV
	A = aU
	W = W - 1
	goto G
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	aX = aW + 8
	aY = bR
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bU&64 != 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bV + 1
	goto l
}
func Fn1846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aQ, c, al, aR, am, aS, H, d, aT, an, aU, ao, aV, aW, aX int32
	var I, ap, J, aY, aq, aZ, a0, a1, ar, a2, r, K, as, a3, a4, a5 int32
	var e, a6, at, a7, a8, j, s, Q, t, au, a9, u, ba, av, bb, bc int32
	var aw, ax, bd, be, v, w, R, S, T, bf, L, ay, x, bg, U, V int32
	var az, aA, k, N, bh, bi, aB, l, bj, y, n, aC, bk, bl, bm, f int32
	var bn, aD, bo, bp, z, W, o, g, aE, bq, aF, br, bs, X, bt, bu int32
	var Y, Z, bv, bw, A, B, aa, ab, ac, bx, O, aG, C, by, ad, ae int32
	var aH, aI, p, P, bz, bA, aJ, q, bB, D, E, bC, bD, bE, bF, bG int32
	var F, af, aK, bH, h, bI, aL, bJ, bK, bL, aM, bM, G, bN, bO, ag int32
	var bP, aN, bQ, bR, bS, bT, bU, bV, aO, aP, ah, ai, aj, ak, bW int32
	var bX, bY int64
	_, _ = bQ, bU
	i = 0
	aQ = m.G0
	c = aQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al&-2 != 2 {
		goto n
	}
	am = 9
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS != 7 {
		goto o
	}
	H = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aT - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	ao = 2
	m.StepsLeft = b - 1
	aV = Fn724(m, H, c+60, c+56, ao)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto j
	}
	aO = H
	aP = ao
s:
	ah = aO
	ai = aP
	aj = am
	ak = 29
k:
	m.StepsLeft = b - 1
	Fn693(m, aj, ai, 0, ak, ah)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn692(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		ah = i
		ai = i
		aj = 1
		ak = 0
		goto k
	}
a:
	m.StepsLeft = b
	return
o:
	ah = l0 + 48
	ai = 1
	aj = am
	ak = 6
	goto k
h:
	ap = 1
	if al == 2 {
		r = ap
		goto i
	}
	J = l0 + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aY - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	aq = 3
	m.StepsLeft = b - 1
	aZ = Fn724(m, J, c+52, c+48, aq)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aO = J
		aP = aq
		goto s
	}
w:
	r = 0
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if K == 0 {
		goto x
	}
	if r&I == 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w == 0 {
		goto z
	}
	R = 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < S {
		y = v
		n = R
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if S <= 47 {
		goto A
	}
B:
	L = w + 16
	ay = c + 44
	x = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	U = base.B2i32(bg == 45)
	V = int32(*(*int8)(unsafe.Add(a, uint32(L+U))))
	if base.B2i32(V == 48)&base.B2i32(2 <= uint32(T)) != 0 {
		l = x
		goto b
	}
	az = T - U
	aA = 10
	if base.B2i32(aA < az)|base.B2i32(az == aA)&base.B2i32(51 <= V) != 0 {
		l = x
		goto b
	}
	k = V - 48
	N = U + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	if T == N {
		goto D
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	aB = (bi - 48) & 255
	if 9 < uint32(aB) {
		l = x
		goto b
	}
	k = k*10 + aB
	N = N + 1
	goto C
j:
	I = 0
	goto h
r:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	I = 1
	goto h
q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = an
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aU
	I = an
	goto h
u:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	r = ar
	goto i
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	r = ap
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	goto f
y:
	m.StepsLeft = b - 1
	as = Fn4563(m, K)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	m.StepsLeft = b - 1
	Fn4569(m, as)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = at
	s = a7
	Q = a8
	t = a6 + at<<4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
		bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
		be = *(*int32)(unsafe.Add(a, uint32(e)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = be + (j - bd)
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if au != 0 {
		goto F
	}
	aw = j
	ax = t
G:
	j = aw
	s = s + (a5<<1&8 ^ 24)
	Q = Q - 1
	t = ax
	goto E
F:
	if au == 10 {
		goto H
	}
	u = s
I:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ba != 0 {
		goto J
	}
K:
	bX = *(*int64)(unsafe.Add(a, uint32(u)))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(t))) = bX
	aw = j + 1
	ax = t + 16
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	u = a9 + 8
	goto I
J:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if r != 0 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if B == 0 {
		goto M
	}
	aa = 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(B)+16)))
	if 57 < ab {
		D = A
		E = aa
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ab <= 47 {
		goto N
	}
O:
	O = B + 16
	aG = c + 28
	C = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ad = base.B2i32(by == 45)
	ae = int32(*(*int8)(unsafe.Add(a, uint32(O+ad))))
	if base.B2i32(ae == 48)&base.B2i32(2 <= uint32(ac)) != 0 {
		q = C
		goto c
	}
	aH = ac - ad
	aI = 10
	if base.B2i32(aI < aH)|base.B2i32(aH == aI)&base.B2i32(51 <= ae) != 0 {
		q = C
		goto c
	}
	p = ae - 48
	P = ad + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = p
	if ac == P {
		goto Q
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	aJ = (bA - 48) & 255
	if 9 < uint32(aJ) {
		q = C
		goto c
	}
	p = p*10 + aJ
	P = P + 1
	goto P
z:
	y = v
	n = 0
	goto d
A:
	if S != 45 {
		y = v
		n = R
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bf-58)&255) < 246 {
		y = v
		n = R
		goto d
	}
	goto B
R:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = bj
	n = l ^ 1
	goto d
b:
	goto R
D:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bh == 45 {
		goto S
	}
	if k < 0 {
		l = x
		goto b
	}
T:
	l = 1
	goto b
S:
	if k-1 < 0 {
		l = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - k
	goto T
L:
	m.StepsLeft = b - 1
	aC = Fn4563(m, K)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	m.StepsLeft = b - 1
	Fn4569(m, aC)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = bo
	W = bp
	o = bn + aD<<4
	g = aD
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
		bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
		bw = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = bw + (g - bv)
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if aE == 0 {
		Y = o
		Z = g
		goto l
	}
	if aE == 10 {
		goto V
	}
	aF = z
W:
	br = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	X = Fn1847(m, aF, br, bs, n, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if X == 0 {
		Y = o
		Z = g
		goto l
	}
	bY = *(*int64)(unsafe.Add(a, uint32(X)))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(o))) = bY
	Y = o + 16
	Z = g + 1
l:
	z = z + (bm<<1&8 ^ 24)
	W = W - 1
	o = Y
	g = Z
	goto U
V:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = bq + 8
	goto W
e:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	bC = Fn4563(m, K)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = bF
	af = bG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if aK == 0 {
		goto g
	}
	if aK == 10 {
		goto Y
	}
	h = F
Z:
	if I != 0 {
		goto aa
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	aM = Fn1847(m, h, bK, bL, n, c+32, c - -64)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aM == 0 {
		goto g
	}
	G = aM
m:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	ag = Fn1847(m, h, bN, bO, E, c+16, c)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bU = Fn4606(m, aN, G)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
g:
	F = F + (bE<<1&8 ^ 24)
	af = af - 1
	goto X
M:
	D = A
	E = 0
	goto e
N:
	if ab != 45 {
		D = A
		E = aa
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if uint32((bx-58)&255) < 246 {
		D = A
		E = aa
		goto e
	}
	goto O
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = bB
	E = q ^ 1
	goto e
c:
	goto ac
Q:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bz == 45 {
		goto ad
	}
	if p < 0 {
		q = C
		goto c
	}
ae:
	q = 1
	goto c
ad:
	if p-1 < 0 {
		q = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0 - p
	goto ae
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	h = bH + 8
	goto Z
aa:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bI == 0 {
		G = h
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bJ + 1
	G = h
	goto m
ab:
	m.StepsLeft = b - 1
	bQ = Fn760(m, aN, ag, G)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, G)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, ag)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, a8, d, a9, ba, x, y, ap, T, aq, bb, z, A, ar, U, bc int32
	var V, as, W, X, bd, at, be, au, o, Y, av, bf, aw, p, Z, aa int32
	var ax, bg, q, ay, az, aA, aB, bh, B, r, aC, c, h, s, aD, i int32
	var bi, t, aE, aF, C, aG, aH, bj, bk, bl, aI, bm, u, ab, D, bn int32
	var l, j, ac, E, aJ, F, bo, aK, aL, G, ad, ae, af, ag, aM, bp int32
	var aN, bq, br, bs, H, aO, v, aP, bt, bu, I, J, e, K, f, bv int32
	var aQ, aR, bw, bx, by, aS, ah, ai, aT, aU, aV, aj, bz, bA, bB, bC int32
	var aW, aX, bD, L, ak, bE, al, bF, n, aY, aZ, a0, a1, w, g, bG int32
	var a2, a3, N, am, O, bH, bI, a4, bJ, bK, bL, P, Q, an, bM, bN int32
	var bO, a5, bP, bQ, bR, a6, bS, bT, bU, bV, bW, bX, bY, R, S, k int32
	var a7 int64
	ao = 0
	a8 = m.G0
	d = a8 - 16416
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = ao
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if a9 != 126 {
		B = l0
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ba&8 == 0 {
		B = l0
		goto b
	}
	x = ao
	y = l0 + 2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = x + d
	if x == 8190 {
		goto h
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if base.B2i32(T == 0)|base.B2i32(T == 47) != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(T)
	x = x + 1
	y = y + 2
	goto q
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = B
	c = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aC + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	if s != 42 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bU | 256
	if c != d {
		goto u
	}
i:
	bW = 32810
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bW)
j:
	R = h - 2
	S = c
f:
	aC = R
	c = S + 2
	goto r
v:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bb == aq {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if av == 0 {
		B = l0
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = bf
y:
	p = 0
	Z = aw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = p + d
	if 8190 <= uint32(p) {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ax == 0 {
		goto k
	}
	bg = base.I32_extend8_s(ax)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bg)
	p = p + 2
	Z = Z + 1
	goto z
h:
	goto v
w:
	z = 8888990
	A = 0
	m.StepsLeft = b - 1
	Fn24381(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn24548(m, z, 61)
	a = m.M
	b = m.StepsLeft
	if z == ar {
		goto A
	}
	U = ar - z
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[17]))))
	if bc != 0 {
		o = A
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	if V == 0 {
		o = A
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as == 0 {
		o = A
		goto c
	}
	W = as
	X = V + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bd = Fn24558(m, z, W, U)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto C
	}
D:
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if au != 0 {
		W = au
		X = X + 4
		goto B
	}
	o = A
c:
	Y = o
E:
	if Y != 0 {
		aw = Y
		goto y
	}
	goto x
A:
	Y = 0
	goto E
F:
	o = at + 1
	goto c
C:
	at = W + U
	be = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if be == 61 {
		goto F
	}
	goto D
G:
	q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = aa + q
	if 8189 < uint32(p+q) {
		aB = ay
		goto I
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(q+y))))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(az)
	aA = q + 2
	if az != 0 {
		q = aA
		goto H
	}
	aB = aa + aA
I:
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bh)
	B = d
	goto b
k:
	goto G
a:
	m.G0 = d + 16416
	m.StepsLeft = b
	return k
J:
	k = -3
	goto a
l:
	goto J
K:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bX | 256
	bY = 32831
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
	goto j
t:
	if s != 0 {
		goto L
	}
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bC != 0 {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == ak {
		goto O
	}
	al = 0
	if L&32 != 0 {
		k = al
		goto a
	}
	if L&16384 != 0 {
		goto P
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = 2
	m.StepsLeft = b - 1
	Fn24536(m, bQ+bR<<(uint(a6)%32)+r<<(uint(a6)%32), ak-r, 4, 740)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto g
	}
	k = al
	goto a
Q:
	bT = s & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bT)
	goto j
L:
	if s == 63 {
		goto K
	}
	if s != 91 {
		goto Q
	}
	aD = h - 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if i != 33 {
		goto R
	}
S:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	t = h
	aE = bi
T:
	if aE&65535 != 0 {
		goto U
	}
V:
	bj = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bj)
	if base.B2i32(i == 94)|base.B2i32(i == 33) == 0 {
		goto W
	}
	R = t - 2
	S = c
	goto f
X:
	bk = 32859
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	if base.B2i32(i == 94)|base.B2i32(i == 33) != 0 {
		goto Y
	}
	aI = c + 2
Z:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	u = aF
	ab = bm
	D = aI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab&65535 != 91 {
		e = u
		K = ab
		f = D
		goto d
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bn != 58 {
		I = u
		J = D
		goto e
	}
	l = u
	j = D
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l + 2
	E = ac
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 58 == aJ {
		F = E
		goto ad
	}
	if aJ != 0 {
		E = E + 2
		goto ac
	}
	F = 0
ad:
	if F == 0 {
		I = l
		J = j
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	if bo != 93 {
		I = l
		J = j
		goto e
	}
	aK = F - ac
	aL = aK >> 1
	G = 9722176
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == 0 {
		goto af
	}
	ae = ac
	af = aL
	ag = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ah
	}
ai:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ad))))
	if bq == 0 {
		goto aj
	}
ak:
	G = G + 8
	goto ae
R:
	if i != 94 {
		t = aD
		aE = i
		goto T
	}
	goto S
U:
	aF = t + 2
	C = aF
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 93 == aG {
		aH = C
		goto am
	}
	if aG != 0 {
		C = C + 2
		goto al
	}
	aH = 0
am:
	if aH != 0 {
		goto X
	}
	goto V
W:
	R = t
	S = c
	goto f
Y:
	bl = 32801
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bl)
	aI = c + 4
	goto Z
an:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bz | 256
	bA = 32861
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(bA)
	R = aV
	S = aj
	goto f
m:
	goto an
d:
	bv = K & 255
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bv)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aQ != 45 {
		aS = aQ
		goto n
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if aR == 93 {
		aS = 45
		goto n
	}
	bw = 32813
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bw)
	bx = aR & 255
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ah = by
	ai = f + 6
	aT = e + 4
ao:
	aU = aT + 2
	if ah&65535 != 93 {
		u = aU
		ab = ah
		D = ai
		goto aa
	}
	aV = aU
	aj = ai
	goto m
e:
	e = I
	K = 91
	f = J
	goto d
af:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bu&16 != 0 {
		e = l
		K = 91
		f = j
		goto d
	}
	goto l
ap:
	br = 32826
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(br)
	bs = int32(uint32(G-9722176) >> 3)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bs)
	H = j + 4
	aO = l + aK
	v = aO + 8
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+6))))
	switch aP - 91 {
	case 0:
		goto aq
	default:
		e = v
		K = aP
		f = H
		goto d
	case 2:
		aV = v
		aj = H
		goto m
	}
aj:
	goto ap
ah:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aM != bp {
		goto ak
	}
	aN = 1
	if aM != 0 {
		ae = ae + 2
		af = af - aN
		ag = ag + aN
		goto ag
	}
	goto ai
aq:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bt != 58 {
		I = v
		J = H
		goto e
	}
	l = v
	j = H
	goto ab
n:
	ah = aS
	ai = f + 2
	aT = e
	goto ao
M:
	aW = d + 8224
	m.StepsLeft = b - 1
	aX = Fn2175(m, aW, aW, d+16414, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto g
	}
	if aX != 0 {
		k = aX
		goto a
	}
	goto N
g:
	m.StepsLeft = b
	return 0
O:
	if base.B2i32(L&16 == 0)&base.B2i32(L&768 != 512) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bE = Fn2176(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	k = bE
	goto a
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = ak - r
	aY = 8
	aZ = 0
	if n == aZ {
		w = aZ
		goto o
	}
	a7 = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(aY)
	a0 = base.I32_wrap_i64(a7)
	if uint32(n|aY) < 65536 {
		w = a0
		goto o
	}
	if base.I32_wrap_i64(int64(uint64(a7)>>32)) != 0 {
		goto ar
	}
	a1 = a0
as:
	w = a1
o:
	m.StepsLeft = b - 1
	g = Fn24568(m, w)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto p
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	a2 = 0
	if base.B2i32(bG&3 == a2)|base.B2i32(w == a2) != 0 {
		goto p
	}
	base.MemoryFill(m, g, int32(0), w)
p:
	if g == 0 {
		goto at
	}
	a3 = bF + r
	N = g
	am = n
	O = a3 << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn24536(m, g, n, 8, 739)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto g
	}
	P = g
	Q = a3 << 2
	an = n
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn24569(m, g)
	a = m.M
	b = m.StepsLeft
	k = al
	goto a
ar:
	a1 = -1
	goto as
at:
	k = -1
	goto a
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	a4 = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+O)))
	*(*int32)(unsafe.Add(a, uint32(N+a4))) = bK
	N = N + 8
	am = am - 1
	O = O + a4
	goto au
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(bM+Q))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = 4
	bP = *(*int32)(unsafe.Add(a, uint32(P+a5)))
	*(*int32)(unsafe.Add(a, uint32(bO+Q))) = bP
	P = P + 8
	Q = Q + a5
	an = an - 1
	goto aw
u:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if bV == 32810 {
		h = h + 2
		goto s
	}
	goto i
	goto i
}
func Fn2237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bA, dx, d, bB, bC, ah, l, ai, n, aj, bD, dy, dz, ak, bE, bF int32
	var bG, al, am, dA, dB, dC, bH, c, bI, bJ, an, o, ao, p, ap, bK int32
	var dD, dE, aq, bL, bM, bN, ar, as, dF, dG, dH, bO, bP, at, q, au int32
	var r, av, bQ, dI, dJ, aw, bR, bS, bT, ax, ay, dK, dL, dM, bU, bV int32
	var dN, dO, bW, dP, dQ, bX, dR, dS, bY, az, bZ, aA, s, t, aB, dT int32
	var dU, b0, b1, b2, Q, R, dV, dW, dX, dY, dZ, b3, d0, d1, b4, aC int32
	var b5, aD, u, v, aE, d2, d3, b6, b7, b8, S, T, d4, d5, d6, b9 int32
	var d7, d8, ca, aF, cb, aG, w, x, aH, d9, ea, cc, cd, ce, U, V int32
	var eb, ec, ed, ee, cf, ef, aI, eg, aJ, cg, eh, ei, ej, ch, ek, el int32
	var em, ci, aK, cj, aL, y, z, aM, en, eo, ck, cl, cm, W, X, ep int32
	var eq, er, aN, es, cn, et, co, aO, cp, aP, A, B, aQ, eu, ev, cq int32
	var cr, cs, Y, Z, ew, ex, ey, ct, aR, cu, aS, C, D, aT, ez, eA int32
	var cv, cw, cx, aa, ab, eB, eC, eD, cy, cz, aU, E, aV, F, aW, cA int32
	var eE, eF, aX, cB, cC, cD, aY, aZ, eG, eH, eI, cE, a0, cF, a1, a2 int32
	var a3, ac, cG, a4, a5, eJ, eK, eL, cH, a6, eM, cI, eN, eO, cJ, eP int32
	var a7, cK, cL, cM, cN, eQ, eR, eS, eT, cO, cP, a8, G, a9, H, ba int32
	var cQ, eU, eV, bb, cR, cS, cT, bc, bd, eW, eX, eY, cU, cV, eZ, cW int32
	var cX, cY, e0, cZ, be, c0, c1, e1, c2, c3, c4, e2, c5, c6, c7, e3 int32
	var c8, bf, c9, e4, I, e5, bg, bh, e6, e7, i, e8, e9, fa, da, db int32
	var dc, ad, dd, bi, fb, J, fc, de, fd, bj, fe, ff, ae, f, df, dg int32
	var bk, K, bl, L, bm, dh, fg, fh, bn, di, dj, dk, bo, bp, fi, fj int32
	var fk, fl, fm, dl, dm, bq, N, br, O, bs, dn, fn, fo, bt, do, dp int32
	var dq, bu, bv, fp, fq, fr, fs, ft, fu, fv, bw, dr, af, bx, fw, P int32
	var fx, ds, fy, by, fz, fA, ag, fB, fC, fD, fE, dt, fF, fG, fH, du int32
	var fI, g, dv, fJ, fK, h, fL, fM, j, fN, fO, fP, dw, k, fQ, fR int32
	var fS, e int32
	var bz, fT int64
	_, _, _, _ = eh, fD, fG, fS
	bA = 0
	dx = m.G0
	d = dx - 176
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+172)) = bA
	bB = 8975451
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bC != 0 {
		goto J
	}
	bG = bB
K:
	al = bG
	am = 0
n:
	m.StepsLeft = a - 1
	dA = Fn24442(m, am)
	b = m.M
	a = m.StepsLeft
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a - 1
	dC = Fn24442(m, dB)
	b = m.M
	a = m.StepsLeft
	if dA-dC != 0 {
		goto L
	}
	bH = 6
M:
	c = l1 + bH
	bI = 8561397
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bJ != 0 {
		goto N
	}
	bN = bI
O:
	ar = bN
	as = 0
o:
	m.StepsLeft = a - 1
	dF = Fn24442(m, as)
	b = m.M
	a = m.StepsLeft
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	m.StepsLeft = a - 1
	dH = Fn24442(m, dG)
	b = m.M
	a = m.StepsLeft
	if dF-dH == 0 {
		goto P
	}
	bY = 8395888
	az = 0
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bZ == az {
		Q = bY
		R = az
		goto f
	}
	aA = c + 1
	s = bY
	t = bZ
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aB == 0 {
		goto R
	}
	if t == aB {
		goto p
	}
	m.StepsLeft = a - 1
	dT = Fn24442(m, t)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dU = Fn24442(m, aB)
	b = m.M
	a = m.StepsLeft
	if dT == dU {
		goto p
	}
	Q = s
	R = t
f:
	m.StepsLeft = a - 1
	dV = Fn24442(m, R)
	b = m.M
	a = m.StepsLeft
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	m.StepsLeft = a - 1
	dX = Fn24442(m, dW)
	b = m.M
	a = m.StepsLeft
	if dV-dX == 0 {
		goto S
	}
	b4 = 8423393
	aC = 0
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b5 == aC {
		S = b4
		T = aC
		goto g
	}
	aD = c + 1
	u = b4
	v = b5
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aE == 0 {
		goto U
	}
	if v == aE {
		goto q
	}
	m.StepsLeft = a - 1
	d2 = Fn24442(m, v)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d3 = Fn24442(m, aE)
	b = m.M
	a = m.StepsLeft
	if d2 == d3 {
		goto q
	}
	S = u
	T = v
g:
	m.StepsLeft = a - 1
	d4 = Fn24442(m, T)
	b = m.M
	a = m.StepsLeft
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	d6 = Fn24442(m, d5)
	b = m.M
	a = m.StepsLeft
	if d4-d6 == 0 {
		goto V
	}
	ca = 8423596
	aF = 0
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cb == aF {
		U = ca
		V = aF
		goto h
	}
	aG = c + 1
	w = ca
	x = cb
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aH == 0 {
		goto X
	}
	if x == aH {
		goto r
	}
	m.StepsLeft = a - 1
	d9 = Fn24442(m, x)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ea = Fn24442(m, aH)
	b = m.M
	a = m.StepsLeft
	if d9 == ea {
		goto r
	}
	U = w
	V = x
h:
	m.StepsLeft = a - 1
	eb = Fn24442(m, V)
	b = m.M
	a = m.StepsLeft
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	ed = Fn24442(m, ec)
	b = m.M
	a = m.StepsLeft
	if eb-ed == 0 {
		goto Y
	}
	ci = 8597461
	aK = 0
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cj == aK {
		W = ci
		X = aK
		goto i
	}
	aL = c + 1
	y = ci
	z = cj
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aM == 0 {
		goto aa
	}
	if z == aM {
		goto s
	}
	m.StepsLeft = a - 1
	en = Fn24442(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eo = Fn24442(m, aM)
	b = m.M
	a = m.StepsLeft
	if en == eo {
		goto s
	}
	W = y
	X = z
i:
	m.StepsLeft = a - 1
	ep = Fn24442(m, X)
	b = m.M
	a = m.StepsLeft
	eq = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	m.StepsLeft = a - 1
	er = Fn24442(m, eq)
	b = m.M
	a = m.StepsLeft
	if ep-er == 0 {
		goto ab
	}
	co = 8423838
	aO = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cp == aO {
		Y = co
		Z = aO
		goto j
	}
	aP = c + 1
	A = co
	B = cp
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aQ == 0 {
		goto ad
	}
	if B == aQ {
		goto t
	}
	m.StepsLeft = a - 1
	eu = Fn24442(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ev = Fn24442(m, aQ)
	b = m.M
	a = m.StepsLeft
	if eu == ev {
		goto t
	}
	Y = A
	Z = B
j:
	m.StepsLeft = a - 1
	ew = Fn24442(m, Z)
	b = m.M
	a = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	ey = Fn24442(m, ex)
	b = m.M
	a = m.StepsLeft
	if ew-ey == 0 {
		goto ae
	}
	ct = 8528965
	aR = 0
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cu == aR {
		aa = ct
		ab = aR
		goto k
	}
	aS = c + 1
	C = ct
	D = cu
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aT == 0 {
		goto ag
	}
	if D == aT {
		goto u
	}
	m.StepsLeft = a - 1
	ez = Fn24442(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eA = Fn24442(m, aT)
	b = m.M
	a = m.StepsLeft
	if ez == eA {
		goto u
	}
	aa = C
	ab = D
k:
	m.StepsLeft = a - 1
	eB = Fn24442(m, ab)
	b = m.M
	a = m.StepsLeft
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	m.StepsLeft = a - 1
	eD = Fn24442(m, eC)
	b = m.M
	a = m.StepsLeft
	if eB-eD == 0 {
		goto ah
	}
	cy = 8973976
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cz != 0 {
		goto ai
	}
	cD = cy
aj:
	aY = cD
	aZ = 0
v:
	m.StepsLeft = a - 1
	eG = Fn24442(m, aZ)
	b = m.M
	a = m.StepsLeft
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	m.StepsLeft = a - 1
	eI = Fn24442(m, eH)
	b = m.M
	a = m.StepsLeft
	if eG-eI == 0 {
		goto ak
	}
	cO = 8973875
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cP != 0 {
		goto al
	}
	cT = cO
am:
	bc = cT
	bd = 0
w:
	m.StepsLeft = a - 1
	eW = Fn24442(m, bd)
	b = m.M
	a = m.StepsLeft
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	m.StepsLeft = a - 1
	eY = Fn24442(m, eX)
	b = m.M
	a = m.StepsLeft
	if eW-eY == 0 {
		goto an
	}
	du = 0
	m.StepsLeft = a - 1
	Fn3111(m, l0, l5, l3, 2, 1, 61, 8784886, du)
	b = m.M
	a = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	e = du
b:
	m.G0 = d + 176
	m.StepsLeft = a
	return e
J:
	ah = l1 + 1
	l = bB
	ai = 5
	n = bC
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	bD = 0
	if base.B2i32(aj == bD)|base.B2i32(ai == bD) != 0 {
		al = l
		am = n
		goto n
	}
	if n != aj {
		goto ap
	}
aq:
	ak = 1
	bE = l + ak
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if bF != 0 {
		ah = ah + ak
		l = bE
		ai = ai - ak
		n = bF
		goto ao
	}
	bG = bE
	goto K
ap:
	m.StepsLeft = a - 1
	dy = Fn24442(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dz = Fn24442(m, aj)
	b = m.M
	a = m.StepsLeft
	if dy != dz {
		al = l
		am = n
		goto n
	}
	goto aq
L:
	bH = bA
	goto M
N:
	an = c + 1
	o = bI
	ao = 3
	p = bJ
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	bK = 0
	if base.B2i32(ap == bK)|base.B2i32(ao == bK) != 0 {
		ar = o
		as = p
		goto o
	}
	if p != ap {
		goto as
	}
at:
	aq = 1
	bL = o + aq
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bM != 0 {
		an = an + aq
		o = bL
		ao = ao - aq
		p = bM
		goto ar
	}
	bN = bL
	goto O
as:
	m.StepsLeft = a - 1
	dD = Fn24442(m, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dE = Fn24442(m, ap)
	b = m.M
	a = m.StepsLeft
	if dD != dE {
		ar = o
		as = p
		goto o
	}
	goto at
P:
	bO = 8925917
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if bP != 0 {
		goto au
	}
	bT = bO
av:
	ax = bT
	ay = 0
x:
	m.StepsLeft = a - 1
	dK = Fn24442(m, ay)
	b = m.M
	a = m.StepsLeft
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	dM = Fn24442(m, dL)
	b = m.M
	a = m.StepsLeft
	if dK-dM != 0 {
		bW = 2097152
		goto y
	}
	bU = 0
	m.StepsLeft = a - 1
	bV = Fn24540(m, c+15, bU, 10)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if 0 <= bV {
		bW = bV
		goto y
	}
	m.StepsLeft = a - 1
	Fn700(m, 2, 8972761, 0)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	e = bU
	goto b
y:
	m.StepsLeft = a - 1
	dP = Fn24547(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if dP != 0 {
		goto aw
	}
	m.StepsLeft = a - 1
	dQ = Fn24561(m, l2, 8980953)
	b = m.M
	a = m.StepsLeft
	bX = base.B2i32(dQ == 0)
ax:
	m.StepsLeft = a - 1
	dR = Fn956(m, bX, bW)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = dR
	goto b
au:
	at = c + 5
	q = bO
	au = 10
	r = bP
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	bQ = 0
	if base.B2i32(av == bQ)|base.B2i32(au == bQ) != 0 {
		ax = q
		ay = r
		goto x
	}
	if r != av {
		goto az
	}
aA:
	aw = 1
	bR = q + aw
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bS != 0 {
		at = at + aw
		q = bR
		au = au - aw
		r = bS
		goto ay
	}
	bT = bR
	goto av
az:
	m.StepsLeft = a - 1
	dI = Fn24442(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dJ = Fn24442(m, av)
	b = m.M
	a = m.StepsLeft
	if dI != dJ {
		ax = q
		ay = r
		goto x
	}
	goto aA
a:
	m.StepsLeft = a
	return 0
aw:
	bX = 4
	goto ax
aB:
	Q = b1
	R = az
	goto f
R:
	Q = s
	R = t
	goto f
p:
	b0 = 1
	b1 = s + b0
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if b2 != 0 {
		aA = aA + b0
		s = b1
		t = b2
		goto Q
	}
	goto aB
S:
	m.StepsLeft = a - 1
	dY = Fn24547(m, l2, 97)
	b = m.M
	a = m.StepsLeft
	if dY != 0 {
		goto aC
	}
	m.StepsLeft = a - 1
	dZ = Fn24561(m, l2, 8980953)
	b = m.M
	a = m.StepsLeft
	b3 = base.B2i32(dZ == 0)
aD:
	m.StepsLeft = a - 1
	d0 = Fn945(m, b3)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	e = d0
	goto b
aC:
	b3 = 4
	goto aD
aE:
	S = b7
	T = aC
	goto g
U:
	S = u
	T = v
	goto g
q:
	b6 = 1
	b7 = u + b6
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if b8 != 0 {
		aD = aD + b6
		u = b7
		v = b8
		goto T
	}
	goto aE
V:
	b9 = 0
	m.StepsLeft = a - 1
	d7 = Fn3172(m, 9722632, b9, b9, 8807580)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	e = d7
	goto b
aF:
	U = cd
	V = aF
	goto h
X:
	U = w
	V = x
	goto h
r:
	cc = 1
	cd = w + cc
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if ce != 0 {
		aG = aG + cc
		w = cd
		x = ce
		goto W
	}
	goto aF
Y:
	if l3&128 == 0 {
		goto z
	}
	ee = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if ee&1 != 0 {
		goto z
	}
	cf = 0
	m.StepsLeft = a - 1
	Fn3111(m, l0, l5, l3, 2, 1, 15, 8586295, cf)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e = cf
	goto b
z:
	m.StepsLeft = a - 1
	aI = Fn5042(m, 1, 8)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[20]))
	*(*int32)(unsafe.Add(b, uint32(aI))) = aJ
	if aJ != 0 {
		goto aG
	}
	ej = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	ch = Fn955(m, 0, 16384, ej)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[20])) = ch
	*(*int32)(unsafe.Add(b, uint32(aI))) = ch
aH:
	m.StepsLeft = a - 1
	el = Fn3172(m, 9722668, aI, 0, 8808683)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	e = el
	goto b
aG:
	cg = 0
	m.StepsLeft = a - 1
	eh = Fn3193(m, aJ, cg, cg)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aH
c:
	e = 0
	goto b
d:
	dv = d + 24
	base.MemoryFill(m, dv, int32(0), int32(144))
	if g < 3 {
		goto e
	}
	m.StepsLeft = a - 1
	fJ = Fn24352(m, g, dv)
	b = m.M
	a = m.StepsLeft
	if fJ != 0 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if fK&61440 != 49152 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn5010(m)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = bz
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = bz
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = bz
	fM = 1
	*(*uint8)(unsafe.Add(b, uint32(h)+4)) = uint8(fM)
	fT = int64(*(*int32)(unsafe.Add(b, _consts[22])))
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = fT
	*(*int32)(unsafe.Add(b, uint32(h))) = g
	m.StepsLeft = a - 1
	j = Fn3172(m, 9145116, h, 0, 8980956)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if j == 0 {
		goto aI
	}
	fP = *(*int32)(unsafe.Add(b, uint32(j)+84))
	*(*int32)(unsafe.Add(b, uint32(j)+84)) = fP | 16
aJ:
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 9145152
	e = j
	goto b
aK:
	W = cl
	X = aK
	goto i
aa:
	W = y
	X = z
	goto i
s:
	ck = 1
	cl = y + ck
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if cm != 0 {
		aL = aL + ck
		y = cl
		z = cm
		goto Z
	}
	goto aK
ab:
	aN = 0
	if l3&128 == aN {
		g = aN
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if es&1 != 0 {
		g = aN
		goto d
	}
	cn = 0
	m.StepsLeft = a - 1
	Fn3111(m, l0, l5, l3, 2, 1, 15, 8586295, cn)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	e = cn
	goto b
aL:
	Y = cr
	Z = aO
	goto j
ad:
	Y = A
	Z = B
	goto j
t:
	cq = 1
	cr = A + cq
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if cs != 0 {
		aP = aP + cq
		A = cr
		B = cs
		goto ac
	}
	goto aL
ae:
	g = 1
	goto d
aM:
	aa = cw
	ab = aR
	goto k
ag:
	aa = C
	ab = D
	goto k
u:
	cv = 1
	cw = C + cv
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if cx != 0 {
		aS = aS + cv
		C = cw
		D = cx
		goto af
	}
	goto aM
ah:
	g = 2
	goto d
ai:
	aU = c + 1
	E = cy
	aV = 2
	F = cz
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	cA = 0
	if base.B2i32(aW == cA)|base.B2i32(aV == cA) != 0 {
		aY = E
		aZ = F
		goto v
	}
	if F != aW {
		goto aO
	}
aP:
	aX = 1
	cB = E + aX
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if cC != 0 {
		aU = aU + aX
		E = cB
		aV = aV - aX
		F = cC
		goto aN
	}
	cD = cB
	goto aj
aO:
	m.StepsLeft = a - 1
	eE = Fn24442(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eF = Fn24442(m, aW)
	b = m.M
	a = m.StepsLeft
	if eE != eF {
		aY = E
		aZ = F
		goto v
	}
	goto aP
ak:
	cE = *(*int32)(unsafe.Add(b, _consts[23]))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	cF = int32(*(*uint8)(unsafe.Add(b, _consts[24])))
	if base.B2i32(a0 == 0)|base.B2i32(a0 != cF) != 0 {
		a4 = a0
		a5 = cF
		goto A
	}
	a1 = cE + 1
	a2 = 8633936
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if ac == 0 {
		a4 = ac
		a5 = a3
		goto A
	}
	cG = 1
	if ac == a3 {
		a1 = a1 + cG
		a2 = a2 + cG
		goto aQ
	}
	a4 = ac
	a5 = a3
A:
	if a4-a5 != 0 {
		goto aR
	}
	if l3&128 == 0 {
		goto B
	}
	eK = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if eK&1 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	Fn3111(m, l0, l5, l3, 2, 1, 15, 8586295, 0)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto c
aR:
	m.StepsLeft = a - 1
	Fn3111(m, l0, l5, l3, 2, 1, 15, 8860722, 0)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto c
B:
	cH = c + 3
	m.StepsLeft = a - 1
	a6 = Fn24540(m, cH, d+24, 10)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if cH != cI {
		goto aS
	}
aT:
	m.StepsLeft = a - 1
	Fn3113(m, l0, l5, l3, 61, 8910019, 0)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto c
aU:
	cJ = 0
	if base.B2i32(a6 < 3)&base.B2i32(cJ <= a6) == cJ {
		goto aV
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = 52
	a7 = *(*int32)(unsafe.Add(b, _consts[25]))
	cK = *(*int32)(unsafe.Add(b, _consts[26]))
	if cK == 0 {
		goto aW
	}
	cM = cK
aX:
	if uint32(a7) <= 76 {
		goto aY
	}
	cN = 0
aZ:
	eQ = int32(*(*uint16)(unsafe.Add(b, uint32(cN<<1)+uint32(_consts[27]))))
	eR = *(*int32)(unsafe.Add(b, uint32(cM)+20))
	m.StepsLeft = a - 1
	eS = Fn24444(m, eQ+56375288, eR)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = eS
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(b, uint32(d))) = a6
	m.StepsLeft = a - 1
	Fn3113(m, l0, l5, l3, 23, 8525836, d)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto c
aS:
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	if eN == 0 {
		goto aU
	}
	goto aT
aV:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 3
	m.StepsLeft = a - 1
	Fn3113(m, l0, l5, l3, 64, 8799664, d+16)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto c
aW:
	cL = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = cL
	cM = cL
	goto aX
aY:
	cN = a7
	goto aZ
al:
	a8 = c + 1
	G = cO
	a9 = 6
	H = cP
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	cQ = 0
	if base.B2i32(ba == cQ)|base.B2i32(a9 == cQ) != 0 {
		bc = G
		bd = H
		goto w
	}
	if H != ba {
		goto a1
	}
a2:
	bb = 1
	cR = G + bb
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if cS != 0 {
		a8 = a8 + bb
		G = cR
		a9 = a9 - bb
		H = cS
		goto a0
	}
	cT = cR
	goto am
a1:
	m.StepsLeft = a - 1
	eU = Fn24442(m, H)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eV = Fn24442(m, ba)
	b = m.M
	a = m.StepsLeft
	if eU != eV {
		bc = G
		bd = H
		goto w
	}
	goto a2
an:
	cU = 114
	m.StepsLeft = a - 1
	cV = Fn24548(m, l2, cU)
	b = m.M
	a = m.StepsLeft
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(cV))))
	if eZ == cU {
		goto a3
	}
	cW = 0
a4:
	if cW != 0 {
		goto C
	}
	cX = 43
	m.StepsLeft = a - 1
	cY = Fn24548(m, l2, cX)
	b = m.M
	a = m.StepsLeft
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(cY))))
	if e0 == cX {
		goto a5
	}
	cZ = 0
a6:
	if cZ != 0 {
		goto C
	}
	be = 0
a7:
	c0 = 119
	m.StepsLeft = a - 1
	c1 = Fn24548(m, l2, c0)
	b = m.M
	a = m.StepsLeft
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(c1))))
	if e1 == c0 {
		goto a8
	}
	c2 = 0
a9:
	if c2 != 0 {
		goto D
	}
	c3 = 43
	m.StepsLeft = a - 1
	c4 = Fn24548(m, l2, c3)
	b = m.M
	a = m.StepsLeft
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if e2 == c3 {
		goto ba
	}
	c5 = 0
bb:
	if c5 != 0 {
		goto D
	}
	c6 = 97
	m.StepsLeft = a - 1
	c7 = Fn24548(m, l2, c6)
	b = m.M
	a = m.StepsLeft
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	if e3 == c6 {
		goto bc
	}
	c8 = 0
bd:
	if c8 == 0 {
		bf = be
		goto be
	}
D:
	bf = be | 2
be:
	c9 = c + 6
	m.StepsLeft = a - 1
	e4 = Fn24556(m, c9)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn5044(m, c9, e4)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bg = Fn24564(m, I, 8925476)
	b = m.M
	a = m.StepsLeft
	if bg == 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	i = Fn3214(m, bg+10, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if i == 0 {
		goto bg
	}
	fa = 0
	*(*uint8)(unsafe.Add(b, uint32(bg))) = uint8(fa)
	da = 1
	db = I + da
	dc = 8976546
	ad = d + 172
	if db != 0 {
		bi = db
		goto E
	}
	dd = *(*int32)(unsafe.Add(b, uint32(ad)))
	if dd != 0 {
		bi = dd
		goto E
	}
	ae = 0
l:
	f = ae
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto F
	}
	df = 8925494
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dg != 0 {
		goto bi
	}
	dk = df
bj:
	bo = dk
	bp = 0
G:
	m.StepsLeft = a - 1
	fi = Fn24442(m, bp)
	b = m.M
	a = m.StepsLeft
	fj = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	m.StepsLeft = a - 1
	fk = Fn24442(m, fj)
	b = m.M
	a = m.StepsLeft
	if fi-fk == 0 {
		goto bk
	}
	dl = 8925411
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dm != 0 {
		goto bl
	}
	dq = dl
bm:
	bu = dq
	bv = 0
H:
	m.StepsLeft = a - 1
	fp = Fn24442(m, bv)
	b = m.M
	a = m.StepsLeft
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	m.StepsLeft = a - 1
	fr = Fn24442(m, fq)
	b = m.M
	a = m.StepsLeft
	if fp-fr == 0 {
		goto bn
	}
	m.StepsLeft = a - 1
	fu = Fn2238(m, i, f, bf&da, bf&2, l5)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bw = fu
I:
	if bw == -1 {
		goto F
	}
	dr = 8976546
	af = d + 172
	bx = *(*int32)(unsafe.Add(b, uint32(af)))
	if bx != 0 {
		goto bo
	}
	ag = 0
m:
	f = ag
	goto bh
C:
	be = 1
	goto a7
a3:
	cW = cV
	goto a4
a5:
	cZ = cY
	goto a6
a8:
	c2 = c1
	goto a9
ba:
	c5 = c4
	goto bb
bc:
	c8 = c7
	goto bd
bf:
	bh = 0
	m.StepsLeft = a - 1
	Fn4525(m, bh, 8784662, bh)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, I)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e = bh
	goto b
bg:
	m.StepsLeft = a - 1
	Fn4986(m, I)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto c
E:
	m.StepsLeft = a - 1
	fb = Fn24563(m, bi, dc)
	b = m.M
	a = m.StepsLeft
	J = fb + bi
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if fc == 0 {
		goto bp
	}
	m.StepsLeft = a - 1
	fd = Fn24551(m, J, dc)
	b = m.M
	a = m.StepsLeft
	bj = fd + J
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if fe != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(b, uint32(ad))) = 0
	ae = J
	goto l
bp:
	de = 0
	*(*int32)(unsafe.Add(b, uint32(ad))) = de
	ae = de
	goto l
bq:
	ff = 0
	*(*uint8)(unsafe.Add(b, uint32(bj))) = uint8(ff)
	*(*int32)(unsafe.Add(b, uint32(ad))) = bj + 1
	ae = J
	goto l
br:
	m.StepsLeft = a - 1
	Fn4986(m, I)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, _consts[28]))
	if fC != 0 {
		goto bs
	}
	if f == 0 {
		goto bt
	}
	dt = 0
	m.StepsLeft = a - 1
	Fn3113(m, l0, l5, l3, 20, 8482676, dt)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fG = Fn3174(m, i, 3)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	e = dt
	goto b
F:
	goto br
bi:
	bk = f + 1
	K = df
	bl = 4
	L = dg
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	dh = 0
	if base.B2i32(bm == dh)|base.B2i32(bl == dh) != 0 {
		bo = K
		bp = L
		goto G
	}
	if L != bm {
		goto bv
	}
bw:
	bn = 1
	di = K + bn
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if dj != 0 {
		bk = bk + bn
		K = di
		bl = bl - bn
		L = dj
		goto bu
	}
	dk = di
	goto bj
bv:
	m.StepsLeft = a - 1
	fg = Fn24442(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fh = Fn24442(m, bm)
	b = m.M
	a = m.StepsLeft
	if fg != fh {
		bo = K
		bp = L
		goto G
	}
	goto bw
bk:
	m.StepsLeft = a - 1
	fl = Fn2238(m, i, f+5, 1, 0, l5)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bw = fl
	goto I
bl:
	bq = f + 1
	N = dl
	br = 5
	O = dm
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	dn = 0
	if base.B2i32(bs == dn)|base.B2i32(br == dn) != 0 {
		bu = N
		bv = O
		goto H
	}
	if O != bs {
		goto by
	}
bz:
	bt = 1
	do = N + bt
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if dp != 0 {
		bq = bq + bt
		N = do
		br = br - bt
		O = dp
		goto bx
	}
	dq = do
	goto bm
by:
	m.StepsLeft = a - 1
	fn = Fn24442(m, O)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fo = Fn24442(m, bs)
	b = m.M
	a = m.StepsLeft
	if fn != fo {
		bu = N
		bv = O
		goto H
	}
	goto bz
bn:
	m.StepsLeft = a - 1
	fs = Fn2238(m, i, f+6, 0, 1, l5)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	bw = fs
	goto I
bo:
	m.StepsLeft = a - 1
	fw = Fn24563(m, bx, dr)
	b = m.M
	a = m.StepsLeft
	P = fw + bx
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if fx == 0 {
		goto bA
	}
	m.StepsLeft = a - 1
	fy = Fn24551(m, P, dr)
	b = m.M
	a = m.StepsLeft
	by = fy + P
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if fz != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(b, uint32(af))) = 0
	ag = P
	goto m
bA:
	ds = 0
	*(*int32)(unsafe.Add(b, uint32(af))) = ds
	ag = ds
	goto m
bB:
	fA = 0
	*(*uint8)(unsafe.Add(b, uint32(by))) = uint8(fA)
	*(*int32)(unsafe.Add(b, uint32(af))) = by + 1
	ag = P
	goto m
bs:
	m.StepsLeft = a - 1
	fD = Fn3174(m, i, 3)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto c
bt:
	e = i
	goto b
e:
	dw = 0
	m.StepsLeft = a - 1
	k = Fn3078(m, g, l2, dw, dw)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if uint32(g) <= 2 {
		goto bC
	}
	if k != 0 {
		e = k
		goto b
	}
	m.StepsLeft = a - 1
	fS = Fn24363(m, g)
	b = m.M
	a = m.StepsLeft
	goto c
aI:
	m.StepsLeft = a - 1
	Fn4986(m, h)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto aJ
bC:
	if k == 0 {
		goto c
	}
	fR = *(*int32)(unsafe.Add(b, uint32(k)+84))
	*(*int32)(unsafe.Add(b, uint32(k)+84)) = fR | 32
	e = k
	goto b
}
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, bd, J, be, ah, bf, ai, aj, bg, bh, r, ak, al, bi, am int32
	var bj, an, bk, bl, s, v, A, bm, ao, t, B, C, K, ap, aq, L int32
	var ar, bn, as, bo, at, au, av, aw, bp, bq, D, ax, ay, az, aA, br int32
	var bs, bt, bu, bv, bw, aB, aC, aD, bx, aE, by, bz, aF, bA, bB, bC int32
	var c, aG, bD, N, O, aH, aI, bE, bF, P, aJ, bG, bH, w, aK, aL int32
	var Q, k, R, u, aM, aN, bI, aO, bJ, aP, S, l, T, E, F, G int32
	var bK, aQ, U, V, n, o, g, bL, W, bM, bN, X, aR, aS, aT, Y int32
	var aU, H, bO, x, h, e, p, bP, aV, aW, bQ, aX, aY, aZ, bR, bS int32
	var bT, bU, bV, a0, Z, y, aa, a1, a2, a3, a4, ab, ac, I, a5, a6 int32
	var bW, a7, i, q, bX, d int32
	var ad, a8, a9, ae, ba, af, z, bb, bY, ag, bc, bZ int64
	_ = bG
	f = m.G0
	j = f + -64
	m.G0 = j
	if uint32(l1) <= uint32(l0) {
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd != 91 {
		goto h
	}
	J = l1 - 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if be != 93 {
		goto o
	}
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	m.StepsLeft = b - 1
	bg = Fn2668(m, l0+1, J, l2+aj)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = bg
b:
	m.G0 = j - -64
	m.StepsLeft = b
	return d
h:
	if l4&1 != 0 {
		goto p
	}
	s = l2 + 4
	v = l1 - l0
	m.StepsLeft = b - 1
	A = Fn2651(m, s, l3, v+1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if l4&2 == 0 {
		goto q
	}
	if A != 0 {
		d = A
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l0
	B = l4
	C = ao
	K = ao
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) < uint32(l1) {
		goto s
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K - bq
	aB = B
t:
	if aB&4 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC == 0 {
		goto u
	}
	aF = aC
v:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bC = m.G0
	c = bC - 4112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = c + 4096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c
	m.StepsLeft = b - 1
	aG = Fn2613(m, aF, bA, bB, 831, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aG == 0 {
		goto w
	}
	P = aG
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if c != aJ {
		goto y
	}
z:
	m.G0 = c + 4112
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aK
	*(*uint16)(unsafe.Add(a, uint32(w)+32)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aL
	if P != 0 {
		d = P
		goto b
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	R = k + Q
	u = k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(u) {
		goto B
	}
	aM = u + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if aN < 0 {
		u = aM
		goto j
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[34]))))
	if bI == 255 {
		u = aM
		goto j
	}
	m.StepsLeft = b - 1
	aO = Fn2650(m, u, 2)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aO != 0 {
		goto C
	}
	aP = 12
D:
	d = aP
	goto b
o:
	m.StepsLeft = b - 1
	ah = Fn2650(m, J, 9)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if ah != 0 {
		goto E
	}
	ai = 12
F:
	d = ai
	goto b
a:
	m.StepsLeft = b
	return 0
E:
	ai = ah
	goto F
g:
	d = 0
	goto b
q:
	if A != 0 {
		d = A
		goto b
	}
	if l4 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2628(m, s, l3, l0, v)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto i
H:
	m.StepsLeft = b - 1
	Fn2644(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
p:
	if l0 == l1 {
		goto H
	}
	r = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(r) {
		goto I
	}
	ak = r + 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if al < 0 {
		r = ak
		goto k
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[35]))))
	if bi == 255 {
		r = ak
		goto k
	}
	m.StepsLeft = b - 1
	am = Fn2650(m, r, 3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am != 0 {
		goto J
	}
	an = 12
K:
	d = an
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	bk = Fn2653(m, l0, l1, l2+4, l3, 10649264, 1, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = bk
	goto b
J:
	an = am
	goto K
l:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ay)
	aA = 1
	t = az
	B = ax
	C = C + aA
	K = K + aA
	goto r
d:
	ax = B
	ay = D
	az = ap
	goto l
s:
	ap = t + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aq != 37 {
		D = aq
		goto d
	}
	L = 37
	ar = t + 3
	if uint32(l1) < uint32(ar) {
		D = L
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[36]))))
	if as == 255 {
		D = L
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[36]))))
	if at == 255 {
		D = L
		goto d
	}
	au = 4
	av = base.I32_extend8_s(at | as<<(uint(au)%32))
	if av < 0 {
		goto L
	}
	aw = B
M:
	ax = aw
	ay = av
	az = ar
	goto l
L:
	aw = au
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	if v != 0 {
		goto N
	}
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+bu))) = uint8(bv)
	aB = l4
	goto t
N:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, bs, l0, v)
	goto O
u:
	m.StepsLeft = b - 1
	aD = Fn2376(m, 40)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = aD
	m.StepsLeft = b - 1
	aE = Fn2609(m, aD)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aE != 0 {
		d = aE
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, _consts[29]))
	aF = bz
	goto v
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if uint32(O) < uint32(N) {
		goto P
	}
	aI = N
Q:
	m.StepsLeft = b - 1
	bE = Fn2675(m, O, aI-O, f+-56)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	P = bE
	goto x
P:
	aH = N - 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = aH
	aI = aH
	goto Q
y:
	m.StepsLeft = b - 1
	bG = Fn2379(m, aJ)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto z
A:
	d = 12
	goto b
B:
	S = 1
	l = k + Q - S
	T = S
	E = S
	F = R
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[36]))))
	if bK == 255 {
		goto S
	}
T:
	aQ = T
	U = base.B2i32(uint32((G-48)&255) < 10) & E
	V = F
U:
	if uint32(k) < uint32(l) {
		l = l - 1
		T = aQ
		E = U
		F = V
		goto R
	}
	n = U
	o = V
	g = k
V:
	bL = base.B2i32(g == o)
	if bL|n&1 == 0 {
		goto W
	}
	if g == o {
		goto e
	}
X:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	h = 0
	e = k
	p = k
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(R) {
		goto Z
	}
	if uint32(p) < uint32(e) {
		goto aa
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if bT != 46 {
		y = h
		goto ab
	}
	m.StepsLeft = b - 1
	bU = Fn2650(m, p, 4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a0 = h
	Z = bU
ac:
	if Z != 0 {
		i = Z
		q = n
		goto c
	}
	y = a0
ab:
	aa = 13
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if base.B2i32(a1 != -1)&base.B2i32(y != a1) != 0 {
		i = aa
		q = n
		goto c
	}
	a2 = f + -48
	a3 = 3
	bb = *(*int64)(unsafe.Add(a, uint32(a2+y<<(uint(a3)%32))))
	bY = *(*int64)(unsafe.Add(a, uint32((5-y)<<(uint(a3)%32))+uint32(_consts[37])))
	if uint64(bY) <= uint64(bb) {
		i = aa
		q = n
		goto c
	}
	a4 = 1
	ab = a4
	ac = a2 | 8
	I = 10650344
	ag = bb
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(y-a4) {
		goto ae
	}
	i = 0
	q = base.I32_wrap_i64(ag)
c:
	m.StepsLeft = b - 1
	Fn2624(m, s, l3)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	goto g
C:
	aP = aO
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
af:
	n = E
	o = F
	g = l + 1
	goto V
S:
	if G == 46 {
		goto ag
	}
	if G&223 != 88 {
		goto e
	}
	goto T
ag:
	if l+1 != F {
		goto af
	}
	if T&1 != 0 {
		aQ = 0
		U = E
		V = l
		goto U
	}
	goto e
W:
	ad = 0
	if uint32(o) <= uint32(g) {
		goto ah
	}
	W = g + 1
	if uint32(o) <= uint32(W) {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bM != 48 {
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bN|32 != 120 {
		goto ai
	}
	X = g + 2
	a8 = 16
	aR = 10641248
aj:
	aS = 20
	if uint32(o) <= uint32(X) {
		x = aS
		z = ad
		goto f
	}
	aT = X
	Y = aS
	aU = aR
	a9 = a8
ak:
	H = aT
	ae = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(H) {
		x = Y
		z = ae
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aU+bO))))
	if ba == 255 {
		goto am
	}
	af = a9*ae + ba
	if uint64(af) < 4294967296 {
		H = H + 1
		ae = af
		goto al
	}
	x = Y
	z = af
f:
	*(*int64)(unsafe.Add(a, uint32(f+-48))) = z
	if x != 1 {
		goto X
	}
	goto e
ah:
	x = 1
	z = ad
	goto f
m:
	aT = g
	Y = 0
	aU = 10640992
	a9 = 10
	goto ak
ai:
	X = W
	a8 = 8
	aR = 10650064
	goto aj
am:
	x = 1
	z = 0
	goto f
n:
	m.StepsLeft = b - 1
	a6 = Fn2650(m, p, 5)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if a6 != 0 {
		goto an
	}
	a7 = 12
ao:
	i = a7
	q = n
	goto c
Z:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bP == 46 {
		goto ap
	}
	aX = h
	aY = p
aq:
	h = aX
	e = e + 1
	p = aY
	goto Y
ap:
	if h == 4 {
		goto n
	}
	aV = h + 1
	m.StepsLeft = b - 1
	aW = Fn2677(m, p, e, f+-48, f+-4, aV)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aW != 0 {
		i = aW
		q = n
		goto c
	}
	aX = aV
	aY = e + 1
	goto aq
aa:
	if h == 4 {
		goto n
	}
	aZ = h + 1
	m.StepsLeft = b - 1
	bR = Fn2677(m, p, e, f+-48, f+-4, aZ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a0 = aZ
	Z = bR
	goto ac
ae:
	bc = *(*int64)(unsafe.Add(a, uint32(ac)))
	if 255 < uint64(bc) {
		i = aa
		q = I
		goto c
	}
	a5 = 8
	bZ = *(*int64)(unsafe.Add(a, uint32(I)))
	ab = ab + 1
	ac = ac + a5
	I = I - a5
	ag = bZ*bc + ag
	goto ad
an:
	a7 = a6
	goto ao
}
func Fn4216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, f, aT, e, h, P, p, aU, aV, q, Q, aW, aX, g, R, aY int32
	var aZ, S, a0, a1, r, a2, T, a3, U, a4, a5, d, a6, V, W, s int32
	var t, u, v, a7, a8, X, Y, w, a9, Z, i, ba, bb, aa, bc, bd int32
	var x, be, ab, bf, ac, bg, bh, bi, ad, bj, ae, af, bk, bl, j, ag int32
	var bm, bn, y, z, bo, ah, A, ai, k, l, bp, aj, bq, br, ak, B int32
	var al, C, D, c, bs, am, an, bt, bu, bv, ao, ap, aq, ar, as, bw int32
	var bx, by, at, bz, bA, E, bB, au, bC, av, bD, bE, aw, bF, bG, bH int32
	var ax, bI, bJ, F, bK, ay, bL, az, bM, bN, G, aA, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, H, bW, bX, bY, bZ, b0, aB, b1, b2, I, b3, aC int32
	var b4, aD, b5, b6, b7, aE, b8, b9, J, ca, aF, cb, aG, cc, cd, ce int32
	var cf, cg, ch, ci, aH, cj, ck, K, cl, aI, cm, aJ, cn, co, cp, cq int32
	var cr, aK, cs, ct, L, cu, aL, cv, aM, cw, cx, n, cy, cz, o, aN int32
	var aO, aP, cA, cB, cC, cD, N, cE, aQ, cF, aR, cG, cH, cI, O int32
	_ = bm
	aS = m.G0
	f = aS - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+aT)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if P&6 != 0 {
		goto q
	}
	q = l0 + h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Q != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3777(m, h, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	g = 57623504
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if R != 6 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 != 5 {
		goto g
	}
	V = d + 16
	W = 8480689
	if V == W {
		goto t
	}
	s = V
	t = W
	u = 5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto v
	}
	v = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[38]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[38]))))
	if X == Y {
		s = s + v
		t = t + v
		u = u - v
		goto u
	}
	w = X - Y
h:
	if w != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + a9
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ba&64 != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
	aa = 262
x:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bc&6 == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if be == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4701(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
e:
	O = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return O
q:
	if P == 2 {
		goto y
	}
	p = l0 + h
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aU != 10 {
		g = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	g = aV + 8
	goto c
y:
	g = l0 + h
	goto c
r:
	if Q != 10 {
		g = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	g = aW + 8
	goto c
b:
	m.StepsLeft = b
	return 0
a:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = cI
	goto i
s:
	m.StepsLeft = b - 1
	Fn3290(m, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = S
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == S {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a2 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4701(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto a
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if bi&1 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if ad == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	ae = *(*int32)(unsafe.Add(a, uint32(bj+ad)))
	if ae != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	bk = Fn732(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	j = bk
k:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == 0 {
		goto B
	}
	y = ag
C:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(z+(bo|y)<<2)))
	if ah == -1 {
		goto l
	}
	A = ah + z
	ai = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ai == d {
		C = A
		goto m
	}
	k = A
	l = ai
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bp != y) != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj != bq {
		goto n
	}
	m.StepsLeft = b - 1
	br = Fn24543(m, l+16, d+16, aj)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		C = k
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak == -1 {
		goto l
	}
	B = ak + z
	al = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if al != d {
		k = B
		l = al
		goto D
	}
	C = B
m:
	D = C
E:
	if D != 0 {
		goto F
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8836780, f)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = aK
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cs&6 == aK {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cu == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4701(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto a
t:
	w = 0
	goto h
v:
	w = 0
	goto h
w:
	aa = 6
	goto x
j:
	j = e + 132
	goto k
z:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af != 0 {
		j = af
		goto k
	}
	goto A
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cz
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aN&65280 == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aO&15 != 8 {
		goto G
	}
	aP = 0
H:
	if aP == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4706(m, o)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
p:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cC&6 == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cE == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	cF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cF - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4701(m, cG)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
f:
	O = l1 + 28
	goto i
B:
	m.StepsLeft = b - 1
	bm = Fn4540(m, d)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = bn
	goto C
l:
	D = 0
	goto E
F:
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an&1 != 0 {
		goto J
	}
	if an&4 != 0 {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bv = Fn4475(m, bu, am)
	a = m.M
	b = m.StepsLeft
	ao = bv
L:
	ap = ao
M:
	if ap == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw&2 != 0 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = 0
	if base.B2i32(G&2048 == aA)|G&16 == aA {
		goto P
	}
	H = aw
Q:
	if H&268435456 == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+308))
	if base.B2i32(bW == 0)|H&4096 != 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bX != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	bY = Fn735(m, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if bY != -1 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b0)+8)) = aB
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b1&6 == aB {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b3 == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4701(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	goto a
J:
	ao = 1
	goto L
K:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = base.B2i32(bt == am)
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq&4 != 0 {
		goto R
	}
	ar = 8764289
S:
	if aq&1 != 0 {
		goto T
	}
	as = ar
U:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8836646, f+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0+by)+8)) = at
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bz&6 == at {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bB == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bC - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn4701(m, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
R:
	ar = 8674750
	goto S
T:
	as = 8803844
	goto U
O:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bF
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8398947, f+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bH)+8)) = ax
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bI&6 == ax {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bK == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bL - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4701(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto a
d:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ce != 11 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cg = Fn734(m, c, d, cf)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ci)+8)) = aH
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cj&6 == aH {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + ck
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cl == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4701(m, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	goto a
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b7)+8)) = aE
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b8&6 == aE {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if ca == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cb - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4701(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	goto a
P:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bP == 2 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn3305(m, c, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS == 2 {
		goto Y
	}
Z:
	bU = *(*int32)(unsafe.Add(a, _consts[28]))
	if bU != 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = bV
	goto Q
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G | 16
	goto X
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT & -17
	goto Z
G:
	aP = aO & 128
	goto H
I:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cA + 1
	goto p
}
func Fn5643(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, bX, c, bY, S, bZ, aA, b0, aB, b1, b2, p, aC, aD, aE, T int32
	var aF, aG, b3, aH, aI, U, aJ, b4, V, e, aK, b5, b6, b7, h, aL int32
	var W, aM, b8, aN, aO, b9, X, f, aP, ca, cb, cc, i, aQ, aR, aS int32
	var cd, aT, aU, ce, g, cf, cg, ch, aV, aW, aX, aY, Y, aZ, a0, a1 int32
	var a2, a3, Z, a4, a5, ci, a6, a7, a8, cj, a9, ck, cl, u, cm, cn int32
	var aa, ba, bb, j, q, bc, bd, v, co, be, bf, cp, bg, cq, r, ab int32
	var bh, bi, bj, s, ac, bk, bl, d, ad, ae, af, w, bm, bn, x, ag int32
	var cr, bo, bp, y, bq, ah, br, bs, z, A, B, ai, aj, ak, bt, cs int32
	var al, bu, bv, bw, bx, C, am, by, ct, an, bz, k, D, ao, ap, bA int32
	var bB, E, bC, bD, F, aq, bE, cu, ar, bF, bG, l, t, as, G, H int32
	var bH, bI, at, I, cv, bJ, bK, J, bL, bM, bN, bO, bP, bQ, cw, cx int32
	var bR, bS, bT, K, au, bU, cy, cz, av, bV, n, aw, ax, ay, az, bW int32
	var cA, cB, cC, cD, cE, cF, o, L, N, O, P, cG, cH, cI, cJ, cK int32
	var cL, Q int32
	_ = cw
	R = 0
	bX = m.G0
	c = bX - 48
	m.G0 = c
	if l0 == R {
		Q = c
		goto e
	}
	if l1 != 3 {
		goto u
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if S <= 2 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aA != 0 {
		goto w
	}
x:
	aB = S - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aB
	b1 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	T = b1
	aF = S
	aG = aB
y:
	b3 = *(*int32)(unsafe.Add(b, uint32(T+aF<<2-8)))
	aH = T
	aI = b3
	U = aG
z:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aI
	aJ = aH + U<<2
	b4 = *(*int32)(unsafe.Add(b, uint32(aJ)))
	*(*int32)(unsafe.Add(b, uint32(aJ))) = 0
	V = U
	e = b4
A:
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aK == 0 {
		h = V
		goto i
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(aK)))
	if b5 == 4 {
		h = V
		goto i
	}
	m.StepsLeft = a - 1
	Fn5632(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = b7
i:
	if h <= 0 {
		goto B
	}
	aL = 1
	W = h - aL
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = W
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != aL {
		goto C
	}
	aN = 0
D:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aN
	aO = aM + W<<2
	b9 = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aO))) = 0
	X = W
	f = b9
E:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aP == 0 {
		i = X
		goto j
	}
	ca = *(*int32)(unsafe.Add(b, uint32(aP)))
	if ca == 4 {
		i = X
		goto j
	}
	m.StepsLeft = a - 1
	Fn5632(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = cc
j:
	if i <= 0 {
		goto F
	}
	aQ = 1
	aR = i - aQ
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aR
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != aQ {
		goto G
	}
	aT = 0
H:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aT
	aU = aS + aR<<2
	ce = *(*int32)(unsafe.Add(b, uint32(aU)))
	*(*int32)(unsafe.Add(b, uint32(aU))) = 0
	g = ce
I:
	cf = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if cf != 0 {
		o = l0
		L = c
		N = g
		O = f
		P = e
		goto f
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ch = *(*int32)(unsafe.Add(b, uint32(cg)+204))
	if ch == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if aV == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	aW = Fn24556(m, aV)
	b = m.M
	a = m.StepsLeft
	aX = 0
	if aX < aW {
		goto K
	}
	aY = aX
L:
	Y = aY
M:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if a0 == aZ {
		goto N
	}
	m.StepsLeft = a - 1
	a1 = Fn24556(m, a0)
	b = m.M
	a = m.StepsLeft
	a2 = 0
	if a2 < a1 {
		goto O
	}
	a3 = a2
P:
	Z = a3
Q:
	if base.B2i32(Y == aZ)|base.B2i32(Z == 0) != 0 {
		goto k
	}
	a4 = -1
	a5 = 10
	ci = base.I32_div_u_s(Z, a5)
	a6 = 1
	a7 = ci + a6
	a8 = base.I32_div_u_s(Y, a5)
	cj = base.I32_div_u_s(a4, a7)
	if uint32(cj) <= uint32(a8) {
		goto R
	}
	a9 = a7 * (a8 + a6)
S:
	m.StepsLeft = a - 1
	ck = Fn5644(m, l0, a9)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck < 0 {
		o = l0
		L = c
		N = g
		O = f
		P = e
		goto f
	}
k:
	m.StepsLeft = a - 1
	u = Fn5175(m, 50)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if u == 0 {
		goto T
	}
	aa = *(*int32)(unsafe.Add(b, uint32(e)+24))
	ba = 0
	if aa == ba {
		goto U
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bb == 0 {
		goto V
	}
	j = aa
	q = bb
	bc = ba
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = j + 1
	if 0 <= base.I32_extend8_s(q) {
		r = bd
		goto g
	}
	v = -1
	co = int32(*(*int8)(unsafe.Add(b, uint32(bd))))
	if -65 < co {
		s = v
		goto c
	}
	be = j + 2
	bf = 224
	if q&bf != bf {
		r = be
		goto g
	}
	cp = int32(*(*int8)(unsafe.Add(b, uint32(be))))
	if -65 < cp {
		s = v
		goto c
	}
	bg = 240
	if q&bg == bg {
		goto X
	}
	r = j + 3
g:
	ab = bc + 1
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if bh != 0 {
		j = r
		q = bh
		bc = ab
		goto W
	}
	bi = 0
	if bi < ab {
		goto Y
	}
	bj = bi
Z:
	s = bj
c:
	ac = s
l:
	bk = *(*int32)(unsafe.Add(b, uint32(g)+24))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if bl == 0 {
		n = l0
		aw = c
		ax = g
		ay = f
		az = e
		goto m
	}
	d = bk
	ad = bl
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0
	af = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if base.B2i32(af == ae)|base.B2i32(d == ae) != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if w == 0 {
		y = d
		goto h
	}
	bm = d + 1
	bn = 0
	if base.B2i32(w&64 == bn)|base.B2i32(bn <= base.I32_extend8_s(w)) != 0 {
		y = bm
		goto h
	}
	x = bm
	ag = w
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cr == 0 {
		y = x
		goto h
	}
	bo = 1
	bp = x + bo
	if ag&32 != 0 {
		x = bp
		ag = ag << (uint(bo) % 32)
		goto ab
	}
	y = bp
h:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if bq == 0 {
		goto b
	}
	ah = y - d
	br = 0
	if br < ah {
		goto ac
	}
	bs = br
ad:
	z = af
	A = bq
	B = ae
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(ah <= 0)|base.B2i32(d == z) != 0 {
		goto n
	}
	ai = z
	aj = d
	ak = bs - 1
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bt != cs {
		goto ag
	}
	if ak == 0 {
		goto n
	}
	al = 1
	if bt != 0 {
		ai = ai + al
		aj = aj + al
		ak = ak - al
		goto af
	}
n:
	bu = 0
	if bu < B {
		goto ah
	}
	bv = bu
ai:
	k = bv
aj:
	if 0 <= k {
		goto ak
	}
	t = d
al:
	if t != 0 {
		goto am
	}
	bQ = 0
an:
	m.StepsLeft = a - 1
	cw = Fn5188(m, u, t, bQ)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
o:
	bR = d + 1
	if 0 <= base.I32_extend8_s(ad) {
		av = bR
		goto p
	}
	bS = ad & 255
	bT = 192
	if bS&bT == bT {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8716899
	m.StepsLeft = a - 1
	Fn5573(m, l0, 21, 9048617, c+16)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	n = l0
	aw = c
	ax = g
	ay = f
	az = e
m:
	m.StepsLeft = a - 1
	bW = Fn5177(m, u)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if bW == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	cC = Fn5633(m, n, bW)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5577(m, n, cC)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn5178(m, u)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	o = n
	L = aw
	N = ax
	O = ay
	P = az
f:
	cG = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	Fn5578(m, cG, N)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	Fn5578(m, cI, O)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	Fn5578(m, cK, P)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Q = L
e:
	m.G0 = Q + 48
	m.StepsLeft = a
	return
u:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8472551
	m.StepsLeft = a - 1
	Fn5573(m, l0, 12, 9048617, c+32)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY == 0 {
		Q = c
		goto e
	}
a:
	m.StepsLeft = a
	return
v:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8537833
	m.StepsLeft = a - 1
	Fn5573(m, l0, 23, 9048617, c)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Q = c
	goto e
ar:
	m.StepsLeft = a - 1
	Fn5632(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if p <= 0 {
		goto as
	}
	aC = 1
	aD = p - aC
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = aD
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p == aC {
		aH = aE
		aI = R
		U = 0
		goto z
	}
	T = aE
	aF = p
	aG = aD
	goto y
w:
	b0 = *(*int32)(unsafe.Add(b, uint32(aA)))
	if b0 != 4 {
		goto ar
	}
	goto x
as:
	V = p
	e = R
	goto A
B:
	X = h
	f = 0
	goto E
C:
	b8 = *(*int32)(unsafe.Add(b, uint32(aM+h<<2-8)))
	aN = b8
	goto D
F:
	g = 0
	goto I
G:
	cd = *(*int32)(unsafe.Add(b, uint32(aS+i<<2-8)))
	aT = cd
	goto H
J:
	Y = 0
	goto M
K:
	aY = aW
	goto L
N:
	Z = 0
	goto Q
O:
	a3 = a1
	goto P
R:
	a9 = a4
	goto S
T:
	m.StepsLeft = a - 1
	Fn5571(m, l0)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	o = l0
	L = c
	N = g
	O = f
	P = e
	goto f
U:
	ac = -1
	goto l
V:
	ac = 0
	goto l
X:
	if q&248 != 240 {
		s = v
		goto c
	}
	cq = int32(*(*int8)(unsafe.Add(b, uint32(j)+3)))
	if -65 < cq {
		s = v
		goto c
	}
	r = j + 4
	goto g
Y:
	bj = ab
	goto Z
at:
	n = l0
	aw = c
	ax = g
	ay = f
	az = e
	goto m
b:
	k = -1
	goto aj
ac:
	bs = ah
	goto ad
ag:
	bw = z + 1
	if 0 <= base.I32_extend8_s(A) {
		an = bw
		goto r
	}
	bx = 192
	if A&bx != bx {
		goto b
	}
	C = bw
	am = A
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am&64 == 0 {
		an = C
		goto r
	}
	by = 1
	ct = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	if ct < -64 {
		C = C + by
		am = am << (uint(by) % 32)
		goto au
	}
	goto b
ah:
	bv = B
	goto ai
r:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bz != 0 {
		z = an
		A = bz
		B = B + 1
		goto ae
	}
	goto b
ak:
	if ac <= k {
		goto o
	}
	D = 0
	ao = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if base.B2i32(ao == D)|base.B2i32(k < D) == D {
		goto av
	}
	bG = D
aw:
	l = bG
d:
	if l == 0 {
		goto o
	}
	t = l
	goto al
av:
	if k == 0 {
		l = ao
		goto d
	}
	ap = ao
	bA = k
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = 0
	E = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if E == bB {
		l = bB
		goto d
	}
	bC = ap + 1
	if 0 <= base.I32_extend8_s(E) {
		ar = bC
		goto s
	}
	bD = 192
	if E&bD != bD {
		l = 0
		goto d
	}
	F = bC
	aq = E
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq&64 == 0 {
		ar = F
		goto s
	}
	bE = 1
	cu = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	if cu < -64 {
		F = F + bE
		aq = aq << (uint(bE) % 32)
		goto ay
	}
	l = 0
	goto d
az:
	bG = ar
	goto aw
s:
	bF = bA - 1
	if bF != 0 {
		ap = ar
		bA = bF
		goto ax
	}
	goto az
am:
	as = 1
	G = t
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if H == 0 {
		bM = G
		goto aB
	}
	bH = G + 1
	bI = 0
	if base.B2i32(H&64 == bI)|base.B2i32(bI <= base.I32_extend8_s(H)) != 0 {
		J = bH
		goto t
	}
	at = H
	I = bH
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cv == 0 {
		J = I
		goto t
	}
	bJ = 1
	bK = I + bJ
	if at&32 != 0 {
		at = at << (uint(bJ) % 32)
		I = bK
		goto aC
	}
	J = bK
t:
	bL = 1
	if bL < as {
		as = as - bL
		G = J
		goto aA
	}
	bM = J
aB:
	bN = bM - t
	bO = 0
	if bO < bN {
		goto aD
	}
	bP = bO
aE:
	bQ = bP
	goto an
aD:
	bP = bN
	goto aE
p:
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bV != 0 {
		d = av
		ad = bV
		goto aa
	}
	goto at
ao:
	K = bR
	au = bS
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au&64 == 0 {
		av = K
		goto p
	}
	bU = 1
	cy = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	if cy < -64 {
		K = K + bU
		au = au << (uint(bU) % 32)
		goto aF
	}
	goto ap
aq:
	m.StepsLeft = a - 1
	Fn5571(m, n)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn6060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bD, e, ae, af, F, x, bE, ag, bF, G, H, ah, ai, aj, I int32
	var ak, al, am, an, bG, ao, J, K, ap, aq, ar, L, as, at, au, av int32
	var bH, aw, N, O, ax, ay, az, P, aA, aB, aC, aD, bI, aE, Q, R int32
	var aF, aG, aH, S, aI, aJ, aK, aL, bJ, aM, y, T, U, aN, bK, aO int32
	var n, o, aP, bL, bM, bN, bO, bP, bQ, z, aQ, aR, aS, h, p, aT int32
	var aU, A, bR, aV, aW, bS, aX, bT, q, V, aY, aZ, a0, r, W, a1 int32
	var a2, i, s, a3, a4, B, bU, a5, a6, bV, a7, bW, t, X, a8, a9 int32
	var ba, u, Y, Z, C, bb, f, g, aa, D, bX, bc, bd, bY, be, bZ int32
	var bf, bg, ab, bh, bi, b0, j, bj, bk, k, ac, d, b1, bl, b2, b3 int32
	var b4, bm, bn, b5, b6, b7, bo, b8, b9, ca, bp, v, cb, cc, E, cd int32
	var ce, bq, w, br, cf, bs, cg, ch, ad, bt, bu, ci, cj, bv, bw, bx int32
	var ck, cl, by, cm, cn, co, cp, cq, cr, cs, bz, ct, cu, bA, cv, bB int32
	var bC, c int32
	_ = cp
	l = 0
	bD = m.G0
	e = bD - 16
	m.G0 = e
	if l0 == l {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ae - 1000 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4, 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		c = l
		goto a
	case 9:
		goto C
	case 10, 11:
		goto D
	default:
	}
c:
	c = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
u:
	c = -1
	goto a
E:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(bz)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bA = Fn6054(m, ct, bz, cu, l1, l2, l4, l3, l5)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if bA != 0 {
		goto F
	}
	bB = 0
G:
	if bA == -2 {
		goto H
	}
	bC = bB
I:
	c = bC
	goto a
z:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1 < uint32(cb-33) {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cc != 1 {
		goto L
	}
	if l4 == 0 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(E+cd)+2)))
	if ce != 48 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 13 <= uint32(bq-30) {
		goto O
	}
P:
	if ae == 1004 {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if by != 1 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+cn)+2)))
	if co != 48 {
		goto o
	}
	m.StepsLeft = b - 1
	cp = Fn24539(m, E+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	goto c
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(aP == 33)|base.B2i32(aP == 3) == 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bL != 1 {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bM+bN)+2)))
	if bO != 48 {
		c = -1
		goto a
	}
	if l4 == 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bP - 43 {
	case 0, 1:
		goto V
	default:
	}
U:
	z = 0
	if 29 < uint32(l2) {
		d = z
		goto d
	}
	aQ = int32(1) << (uint(l2) % 32)
	if aQ&567738368 == 0 {
		goto W
	}
	if l3 == 0 {
		d = z
		goto d
	}
q:
	Z = 0
	if l3 == Z {
		goto X
	}
	C = l3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch bb {
	case 0:
		k = Z
		goto e
	default:
	case 9, 10, 13, 32:
		goto Z
	}
	f = C
	g = bb
	aa = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(g) < 0 {
		goto ab
	}
	bf = g - 9
	bg = 0
	if base.B2i32(23 < uint32(bf))|base.B2i32(int32(1)<<(uint(bf)%32)&8388627 == bg) == bg {
		goto ac
	}
	j = f + 1
f:
	bj = aa + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bk != 0 {
		f = j
		g = bk
		aa = bj
		goto aa
	}
	k = bj
e:
	ac = k
r:
	d = ac
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b1 - 1009 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bo != 0 {
		goto af
	}
	bp = 0
ag:
	if uint32(d) <= uint32(bp) {
		goto c
	}
	c = 1832
	goto a
D:
	switch l2 - 21 {
	case 0, 7:
		c = l
		goto a
	default:
		goto p
	}
C:
	switch l2 - 21 {
	case 0, 7:
		c = l
		goto a
	default:
		goto p
	}
B:
	if l5 != 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto ah
	}
ai:
	c = 1840
	goto a
v:
	if l4 == 0 {
		goto aj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == 0 {
		goto ak
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = 2
	if R == aF {
		goto al
	}
	aG = 3
am:
	if R == 1 {
		goto an
	}
	aH = aG
ao:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = 2
	if S == aI {
		goto ap
	}
	aJ = 3
aq:
	if S == 1 {
		goto ar
	}
	aK = aJ
as:
	m.StepsLeft = b - 1
	aL = Fn6054(m, R, l4, 0, aH, S, Q, 0, aK)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if aL == -2 {
		c = -1
		goto a
	}
	if 2 <= uint32(aL) {
		goto at
	}
	aM = 0
au:
	c = aM
	goto a
w:
	if l4 == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = 2
	if O == ax {
		goto av
	}
	ay = 3
aw:
	if O == 1 {
		goto ax
	}
	az = ay
ay:
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = 2
	if P == aA {
		goto az
	}
	aB = 3
aA:
	if P == 1 {
		goto aB
	}
	aC = aB
aC:
	m.StepsLeft = b - 1
	aD = Fn6054(m, O, l4, 0, az, P, N, 0, aC)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if aD == -2 {
		goto j
	}
	if aD != 1 {
		goto aD
	}
	aE = 0
aE:
	c = aE
	goto a
x:
	if l4 == 0 {
		goto aF
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J == 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = 2
	if K == ap {
		goto aH
	}
	aq = 3
aI:
	if K == 1 {
		goto aJ
	}
	ar = aq
aK:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	as = 2
	if L == as {
		goto aL
	}
	at = 3
aM:
	if L == 1 {
		goto aN
	}
	au = at
aO:
	m.StepsLeft = b - 1
	av = Fn6054(m, K, l4, 0, ar, L, J, 0, au)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if av == -2 {
		c = -1
		goto a
	}
	if 2 <= uint32(av+1) {
		goto aP
	}
	aw = 0
aQ:
	c = aw
	goto a
y:
	if l4 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = 2
	if H == ah {
		goto aR
	}
	ai = 3
aS:
	if H == 1 {
		goto aT
	}
	aj = ai
aU:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = 2
	if I == ak {
		goto aV
	}
	al = 3
aW:
	if I == 1 {
		goto aX
	}
	am = al
aY:
	m.StepsLeft = b - 1
	an = Fn6054(m, H, l4, 0, aj, I, G, 0, am)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if an == -2 {
		goto k
	}
	if an != -1 {
		goto aZ
	}
	ao = 0
a0:
	c = ao
	goto a
A:
	if l3 == 0 {
		c = -1
		goto a
	}
	if l4 == 0 {
		x = l3
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af == 0 {
		x = l3
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(2 <= uint32(F-1))&(base.B2i32(F == 21)|base.B2i32(uint32(F-28) < 4294967284)) != 0 {
		x = l3
		goto l
	}
	x = af
l:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	ag = Fn5119(m, bE, x)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	switch ag {
	case 0:
		goto a1
	case 1:
		c = 0
		goto a
	default:
	}
	c = ag
	goto a
a1:
	c = 1839
	goto a
b:
	m.StepsLeft = b
	return 0
k:
	c = -1
	goto a
aR:
	ai = ah
	goto aS
aT:
	aj = 1
	goto aU
aV:
	al = ak
	goto aW
aX:
	am = 1
	goto aY
aZ:
	ao = 1836
	goto a0
aF:
	c = -1
	goto a
aG:
	c = -1
	goto a
aH:
	aq = ap
	goto aI
aJ:
	ar = 1
	goto aK
aL:
	at = as
	goto aM
aN:
	au = 1
	goto aO
aP:
	aw = 1834
	goto aQ
j:
	c = -1
	goto a
av:
	ay = ax
	goto aw
ax:
	az = 1
	goto ay
az:
	aB = aA
	goto aA
aB:
	aC = 1
	goto aC
aD:
	aE = 1835
	goto aE
aj:
	c = -1
	goto a
ak:
	c = -1
	goto a
al:
	aG = aF
	goto am
an:
	aH = 1
	goto ao
ap:
	aJ = aI
	goto aq
ar:
	aK = 1
	goto as
at:
	aM = 1833
	goto au
ah:
	if y == l3 {
		goto a2
	}
	if y == 0 {
		goto a3
	}
	if l3 == 0 {
		goto a4
	}
	T = y
	U = l3
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aN != bK {
		goto a6
	}
	aO = 1
	if aN != 0 {
		T = T + aO
		U = U + aO
		goto a5
	}
	n = 1
g:
	if n != 0 {
		c = l
		goto a
	}
	goto ai
a2:
	n = 1
	goto g
a3:
	n = 0
	goto g
a4:
	n = 0
	goto g
a6:
	n = 0
	goto g
R:
	c = -1
	goto a
S:
	c = -1
	goto a
T:
	c = -1
	goto a
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = bQ
	goto d
W:
	if aQ&6 == 0 {
		d = z
		goto d
	}
	if l5 == 0 {
		goto a7
	}
	if l3 == 0 {
		d = z
		goto d
	}
	if l5 == 3 {
		goto q
	}
	a1 = 0
	if l3 == a1 {
		goto a8
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a2 == 0 {
		goto a9
	}
	i = l3
	s = a2
	a3 = a1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = i + 1
	if 0 <= base.I32_extend8_s(s) {
		t = a4
		goto m
	}
	B = -1
	bU = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if -65 < bU {
		u = B
		goto h
	}
	a5 = i + 2
	a6 = 224
	if s&a6 != a6 {
		t = a5
		goto m
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if -65 < bV {
		u = B
		goto h
	}
	a7 = 240
	if s&a7 == a7 {
		goto bb
	}
	t = i + 3
m:
	X = a3 + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a8 != 0 {
		i = t
		s = a8
		a3 = X
		goto ba
	}
	a9 = 0
	if a9 < X {
		goto bc
	}
	ba = a9
bd:
	u = ba
h:
	Y = u
s:
	d = Y
	goto d
a7:
	if l2 != 1 {
		goto q
	}
	aR = 0
	if l3 == aR {
		goto be
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aS == 0 {
		goto bf
	}
	h = l3
	p = aS
	aT = aR
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = h + 1
	if 0 <= base.I32_extend8_s(p) {
		q = aU
		goto n
	}
	A = -1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if -65 < bR {
		r = A
		goto i
	}
	aV = h + 2
	aW = 224
	if p&aW != aW {
		q = aV
		goto n
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if -65 < bS {
		r = A
		goto i
	}
	aX = 240
	if p&aX == aX {
		goto bh
	}
	q = h + 3
n:
	V = aT + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aY != 0 {
		h = q
		p = aY
		aT = V
		goto bg
	}
	aZ = 0
	if aZ < V {
		goto bi
	}
	a0 = aZ
bj:
	r = a0
i:
	W = r
t:
	d = W
	goto d
be:
	W = -1
	goto t
bf:
	W = 0
	goto t
bh:
	if p&248 != 240 {
		r = A
		goto i
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < bT {
		r = A
		goto i
	}
	q = h + 4
	goto n
bi:
	a0 = V
	goto bj
a8:
	Y = -1
	goto s
a9:
	Y = 0
	goto s
bb:
	if s&248 != 240 {
		u = B
		goto h
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if -65 < bW {
		u = B
		goto h
	}
	t = i + 4
	goto m
bc:
	ba = X
	goto bd
X:
	ac = -1
	goto r
Z:
	C = C + 1
	goto Y
bk:
	ac = aa
	goto r
ab:
	D = -1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < bX {
		k = D
		goto e
	}
	bc = f + 2
	bd = 224
	if g&bd != bd {
		goto bl
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if -65 < bY {
		k = D
		goto e
	}
	be = 240
	if g&be == be {
		goto bm
	}
	j = f + 3
	goto f
bl:
	j = bc
	goto f
bm:
	if g&248 != 240 {
		k = D
		goto e
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < bZ {
		k = D
		goto e
	}
	j = f + 4
	goto f
ac:
	ab = f
	bh = g
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bh {
	case 0:
		goto bk
	default:
		j = ab
		goto f
	case 9, 10, 13, 32:
	}
	bi = ab + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ab = bi
	bh = b0
	goto bn
ae:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bn == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	m.StepsLeft = b - 1
	b6 = Fn24539(m, b5+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if uint32(b6) <= uint32(d) {
		goto c
	}
	c = 1831
	goto a
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bl != 0 {
		goto bo
	}
	bm = 0
bp:
	if bm == d {
		goto c
	}
	c = 1830
	goto a
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	b3 = Fn24539(m, b2+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	bm = b3
	goto bp
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	b9 = Fn24539(m, b8+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	bp = b9
	goto ag
J:
	c = -1
	goto a
K:
	c = -1
	goto a
L:
	c = -1
	goto a
M:
	c = -1
	goto a
N:
	c = -1
	goto a
O:
	if bq != 3 {
		c = -1
		goto a
	}
	goto P
Q:
	w = l4 + 8
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if br != 1 {
		goto bq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bs+cg)+2)))
	ad = bs
	bt = base.B2i32(ch != 48)
br:
	bu = 1
	if ad == bu {
		goto bs
	}
	bv = ad
bt:
	bw = bv + bt
	if uint32(bw) <= 1 {
		goto bu
	}
	bx = bw
bv:
	m.StepsLeft = b - 1
	ck = Fn24539(m, E+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if uint32(bx) <= uint32(ck) {
		goto c
	}
	c = 1837
	goto a
bq:
	cf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ad = cf
	bt = br
	goto br
bs:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	bv = base.B2i32(cj != 48)
	goto bt
bu:
	bx = bu
	goto bv
o:
	m.StepsLeft = b - 1
	cr = Fn24539(m, E+1, e+12, 10)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if uint32(by) <= uint32(cr) {
		goto c
	}
	c = 1838
	goto a
F:
	bB = 1840
	goto G
H:
	bC = -1
	goto I
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cc, nn, C, cd, no, np, nq, fX, nr, ns, nt, nu, t, nv, r, nw int32
	var fY, nx, fZ, ny, nz, nA, aJ, nB, nC, nD, f0, nE, nF, ae, nG, nH int32
	var f1, nI, nJ, nK, nL, f2, nM, ce, f3, f4, nN, j, aK, aL, nO, nP int32
	var O, P, u, cf, cg, f5, f6, af, ag, f7, f8, ch, f9, ga, ci, gb int32
	var gc, gd, ge, gf, cj, nQ, gg, gh, ck, gi, cl, gj, gk, gl, gm, gn int32
	var aM, gp, nR, aN, gq, gr, cm, cn, aO, gs, gt, nS, aP, gu, gv, nT int32
	var aQ, gw, gx, gy, gz, ah, gA, nU, aR, gB, co, cp, aS, gC, gD, nV int32
	var aT, gE, gF, nW, aU, gG, gH, gI, ai, cq, I, nX, nY, nZ, n0, n1 int32
	var aj, cr, cs, ct, J, cu, cv, cw, ak, cx, aV, cy, K, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, gJ, oa, aW, gK, ob, oc, D, aX, gL, od, oe int32
	var of, og, cz, oh, cA, gM, gN, oi, k, aY, aZ, oj, ok, Q, R, v int32
	var cB, cC, gO, gP, al, am, gQ, gR, cD, gS, gT, cE, gU, gV, gW, gX int32
	var gY, cF, ol, gZ, g0, cG, g1, cH, g2, g3, g4, g5, g6, a0, g7, om int32
	var a1, g8, g9, cI, cJ, a2, ha, hb, on, a3, hc, hd, oo, a4, he, hf int32
	var hg, hh, an, hi, op, a5, hj, cK, cL, a6, hk, hl, oq, a7, hm, hn int32
	var or, a8, ho, hp, hq, ao, cM, os, ot, ou, ov, hr, ow, ox, g, oy int32
	var f, oz, w, oA, h, oB, oC, oD, s, oE, E, oF, hs, oG, c, oH int32
	var oI, ht, oJ, oK, oL, oM, hu, oN, cN, hv, hw, oO, l, a9, ba, oP int32
	var oQ, S, T, x, cO, cP, hx, hy, ap, aq, hz, hA, cQ, hB, hC, cR int32
	var hD, hE, hF, hG, hH, cS, oR, hI, hJ, cT, hK, cU, hL, hM, hN, hO int32
	var hP, bb, hQ, oS, bc, hR, hS, cV, cW, bd, hT, hU, oT, be, hV, hW int32
	var oU, bf, hX, hY, hZ, h0, ar, h1, oV, bg, h2, cX, cY, bh, h3, h4 int32
	var oW, bi, h5, h6, oX, bj, h7, h8, h9, as, cZ, oY, oZ, o0, o1, o2 int32
	var ia, c0, c1, c2, o3, ib, o4, c3, bk, ic, id, ie, c4, ig, ih, c5 int32
	var c6, ii, ij, c7, c8, ik, c9, da, il, db, dc, im, in, io, ip, iq int32
	var ir, is, it, o5, dd, iu, iv, de, iw, df, dg, ix, dh, di, iy, dj int32
	var dk, iz, iA, dl, o6, L, dm, iB, o7, o8, o9, dn, pa, pb, pc, iC int32
	var pd, pe, pf, pg, ph, pi, N, do, iD, pj, pk, pl, dp, pm, pn, po int32
	var iE, pp, pq, pr, ps, pt, pu, dq, iF, iG, pv, n, bl, bm, pw, px int32
	var U, V, y, dr, ds, iH, iI, at, au, iJ, iK, dt, iL, iM, du, iN int32
	var iO, iP, iQ, iR, dv, py, iS, iT, dw, iU, dx, iV, iW, iX, iY, iZ int32
	var bn, i0, pz, bo, i1, i2, dy, dz, bp, i3, i4, pA, bq, i5, i6, pB int32
	var br, i7, i8, i9, ja, av, jb, pC, bs, jc, dA, dB, bt, jd, je, pD int32
	var bu, jf, jg, pE, bv, jh, ji, jj, aw, dC, pF, pG, pH, pI, pJ, pK int32
	var pL, pM, jk, pN, pO, G, dD, bw, dE, i, dF, e, dG, H, dH, dI int32
	var dJ, dK, dL, dM, pP, jl, pQ, dN, bx, jm, jn, jo, dO, jp, jq, dP int32
	var dQ, jr, js, dR, dS, jt, dT, dU, ju, dV, dW, jv, jw, jx, jy, jz int32
	var jA, jB, jC, pR, dX, jD, jE, dY, jF, dZ, d0, jG, d1, d2, jH, d3 int32
	var d4, jI, jJ, d5, d6, d7, d8, pS, jK, pT, d9, by, jL, jM, jN, ea int32
	var jO, jP, eb, ec, jQ, jR, ed, ee, jS, ef, eg, jT, eh, ei, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, pU, ej, j2, j3, ek, j4, el, em, j5, en int32
	var eo, j6, ep, eq, j7, j8, er, pV, pW, pX, pY, es, et, eu, pZ, j9 int32
	var p0, ev, bz, ka, kb, kc, ew, kd, ke, ex, ey, kf, kg, ez, eA, kh int32
	var eB, eC, ki, eD, eE, kj, kk, kl, km, kn, ko, kp, kq, p1, eF, kr int32
	var ks, eG, kt, eH, eI, ku, eJ, eK, kv, eL, eM, kw, kx, eN, eO, eP int32
	var eQ, p2, ky, p3, eR, bA, kz, kA, kB, eS, kC, kD, eT, eU, kE, kF int32
	var eV, eW, kG, eX, eY, kH, eZ, e0, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var p4, e1, kQ, kR, e2, kS, e3, e4, kT, e5, e6, kU, e7, e8, kV, kW int32
	var e9, p5, p6, fa, kX, kY, p7, o, bB, bC, p8, p9, W, X, z, fb int32
	var fc, kZ, k0, ax, ay, k1, k2, fd, k3, k4, fe, k5, k6, k7, k8, k9 int32
	var ff, qa, la, lb, fg, lc, fh, ld, le, lf, lg, lh, bD, li, qb, bE int32
	var lj, lk, fi, fj, bF, ll, lm, qc, bG, ln, lo, qd, bH, lp, lq, lr int32
	var ls, az, lt, qe, bI, lu, fk, fl, bJ, lv, lw, qf, bK, lx, ly, qg int32
	var bL, lz, lA, lB, aA, fm, qh, qi, qj, qk, ql, qm, qn, qo, fn, lC int32
	var lD, qp, p, bM, bN, qq, qr, Y, Z, A, fo, fp, lE, lF, aB, aC int32
	var lG, lH, fq, lI, lJ, fr, lK, lL, lM, lN, lO, fs, qs, lP, lQ, ft int32
	var lR, fu, lS, lT, lU, lV, lW, bO, lX, qt, bP, lY, lZ, fv, fw, bQ int32
	var l5, l6, qu, bR, l7, l8, qv, bS, l9, ma, mb, mc, aD, md, qw, bT int32
	var me, fx, fy, bU, mf, mg, qx, bV, mh, mi, qy, bW, mj, mk, ml, aE int32
	var fz, qz, qA, qB, qC, qD, qE, qF, qG, mm, qH, qI, qJ, qK, fA, qL int32
	var qM, mn, mo, qN, qO, qP, mp, qQ, qR, mq, mr, qS, qT, qU, ms, qV int32
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, mt, q8, mu, bX int32
	var q9, ra, bY, F, mv, rb, rc, rd, re, fB, rf, fC, mw, mx, rg, q int32
	var bZ, b0, rh, ri, aa, ab, B, fD, fE, my, mz, aF, aG, mA, mB, fF int32
	var mC, mD, fG, mE, mF, mG, mH, mI, fH, rj, mJ, mK, fI, mL, fJ, mM int32
	var mN, mO, mP, mQ, b1, mR, rk, b2, mS, mT, fK, fL, b3, mU, mV, rl int32
	var b4, mW, mX, rm, b5, mY, mZ, m0, m1, aH, m2, rn, b6, m3, fM, fN int32
	var b7, m4, m5, ro, b8, m6, m7, rp, b9, m8, m9, na, aI, fO, rq, rr int32
	var rs, rt, d, nb, ru, ac, ad, nc, rv, nd, fP, rw, ca, fQ, cb, fR int32
	var ne, fS, nf, rx, ry, fT, fU, ng, fV, rz, rA, fW, rB, rC, nh, ni int32
	var nj, nk int32
	var nl, rD, rE, nm, rF, rG int64
	cc = 0
	nn = m.G0
	C = nn - 32
	m.G0 = C
	cd = 1
	no = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if no == cd {
		goto W
	}
X:
	fX = 0
Y:
	if fX == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	nj = cc
	nk = C
ab:
	m.G0 = nk + 32
	m.StepsLeft = b
	return nj
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ns&4 == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fY = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fZ = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nz = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nC = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if nC != 0 {
		goto af
	}
	hr = cc
ag:
	if l0 != 0 {
		ac = 0
		ad = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn6515(m, hr)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
n:
	ac = 0
	ad = C
d:
	if l3 != 0 {
		goto ah
	}
o:
	nj = ac
	nk = ad
	goto ab
W:
	np = *(*int32)(unsafe.Add(a, uint32(l2)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	if nq == cd {
		fX = cd
		goto Y
	}
	goto X
Z:
	nr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(nr == 0) == 0 {
		goto ac
	}
	goto aa
ai:
	m.StepsLeft = b - 1
	Fn6449(m, l3)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oC = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn6451(m, l3)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	if E == 0 {
		d = cc
		goto b
	}
	if l0 != 0 {
		c = l0
		goto p
	}
	m.StepsLeft = b - 1
	hs = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if hs != 0 {
		c = hs
		goto p
	}
	nb = 0
aj:
	m.StepsLeft = b - 1
	Fn6515(m, nb)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto n
ad:
	nt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if nt&4 == 0 {
		goto ai
	}
	goto ae
a:
	m.StepsLeft = b
	return 0
af:
	if l0 != 0 {
		ae = l0
		goto q
	}
	m.StepsLeft = b - 1
	f0 = Fn6269(m, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if f0 != 0 {
		ae = f0
		goto q
	}
	m.StepsLeft = b - 1
	Fn6515(m, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto n
q:
	m.StepsLeft = b - 1
	nG = Fn6522(m, fY, 1)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if nG == 0 {
		goto c
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = f1
	m.StepsLeft = b - 1
	nI = Fn6518(m, r, l1)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	nK = Fn6518(m, t, l2)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK == 0 {
		goto c
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f2
	nM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if nM == f2 {
		goto ak
	}
al:
	I = C + 12
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	nl = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = nl
	*(*int64)(unsafe.Add(a, uint32(I))) = nl
	rD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(I))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = rE
	nX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = nX&-4 | (nY&1 | 4) | 2
	m.StepsLeft = b - 1
	nZ = Fn6482(m, r, I, t, l3)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if nZ == 0 {
		goto c
	}
am:
	n1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if n1 == 0 {
		goto an
	}
	cr = fY
	ct = aJ
	cu = t
	cw = -1
	cx = r
	cy = nz
	aj = cr
	cs = ct
	J = cu
	cv = cw
	ak = cx
	aV = cy
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = C + 12
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	nm = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = nm
	*(*int64)(unsafe.Add(a, uint32(K))) = nm
	rF = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(K))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = rG
	n2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	n3 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n2&-4 | (n3&1 | 4) | 2
	m.StepsLeft = b - 1
	n4 = Fn6477(m, fZ, aV, K, ak, l3)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if n4 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n6 = Fn6469(m, J, fZ, aj, l3)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if n6 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n8 = Fn6478(m, J, J, cs)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	if n8 == 0 {
		goto c
	}
	gJ = 0
	oa = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if base.B2i32(oa == gJ) == 0 {
		cr = J
		ct = aj
		cu = ak
		cw = gJ - cv
		cx = aV
		cy = cs
		aj = cr
		cs = ct
		J = cu
		cv = cw
		ak = cx
		aV = cy
		goto ao
	}
	if cv <= 0 {
		D = aj
		aX = ak
		goto ap
	}
	aW = aj
	gK = ak
aq:
	m.StepsLeft = b - 1
	ob = Fn6481(m, aW, l2, aW)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	if ob == 0 {
		goto c
	}
	D = aW
	aX = gK
ap:
	gL = 0
	od = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if od != 1 {
		cz = gL
		goto r
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aX)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	if of != 1 {
		cz = gL
		goto r
	}
	og = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cz = base.B2i32(og == 0)
r:
	if cz != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
c:
	hr = ae
	goto ag
ak:
	ce = 0
	if t != 0 {
		goto as
	}
	f3 = ce
at:
	if f3 == 0 {
		goto au
	}
	nN = m.G0
	j = nN - 16
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if nO&4 == 0 {
		goto av
	}
aw:
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if O < P {
		goto ax
	}
	u = P
ay:
	if u <= 0 {
		aM = ce
		goto az
	}
	cf = aL
	cg = aK
	f5 = u
	f6 = ce
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(cf)))
	ag = *(*int32)(unsafe.Add(a, uint32(cg)))
	f7 = af ^ ag
	f8 = 31
	ch = (af - ag ^ ag | f7 ^ af) >> (uint(f8) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ch
	f9 = -1
	ga = ch ^ f9
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ga
	ci = (ag ^ (af ^ (ag - af) | f7)) >> (uint(f8) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ci
	gb = ci ^ f9
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gb
	gc = 1
	gd = gb&(ch|f6&ga) | ci&gc
	ge = 4
	gf = f5 - gc
	if gf != 0 {
		cf = cf + ge
		cg = cg + ge
		f5 = gf
		f6 = gd
		goto aA
	}
	aM = gd
az:
	if O <= P {
		ah = aM
		goto s
	}
	gp = O - u
	if gp&1 != 0 {
		goto aB
	}
	cm = aM
	cn = u
aC:
	if gp == 1 {
		ah = cm
		goto s
	}
	aO = aL + cn<<2
	gs = O - cn
	gt = cm
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if nS != 0 {
		goto aE
	}
	aP = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aP
	gu = -1
	gv = aP ^ gu
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gv
	nT = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if nT != 0 {
		goto aG
	}
	aQ = gu
aH:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aQ
	gw = aQ ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gw
	gx = 1
	gy = gw&gx | aQ&(gv&gx|gt&aP)
	gz = gs - 2
	if gz != 0 {
		aO = aO + 8
		gs = gz
		gt = gy
		goto aD
	}
	ah = gy
s:
	if P <= O {
		ai = ah
		goto e
	}
	gA = P - u
	if gA&1 != 0 {
		goto aI
	}
	co = u
	cp = ah
aJ:
	if gA == 1 {
		ai = cp
		goto e
	}
	aS = aK + co<<2
	gC = P - co
	gD = cp
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if nV != 0 {
		goto aL
	}
	aT = -1
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aT
	gE = -1
	gF = aT ^ gE
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gF
	nW = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if nW != 0 {
		goto aN
	}
	aU = gE
aO:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aU
	gG = aU ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gG
	gH = gG | aU&(gF|gD&aT)
	gI = gC - 2
	if gI != 0 {
		aS = aS + 8
		gC = gI
		gD = gH
		goto aK
	}
	ai = gH
e:
	cq = ai
t:
	if cq < 0 {
		goto am
	}
	goto al
as:
	f3 = r
	goto at
au:
	f4 = 0
	cq = base.B2i32(t == f4) - base.B2i32(r == f4)
	goto t
aP:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gg = cj - nQ
	if gg != 0 {
		ai = gg
		goto e
	}
	gh = cj<<2 - 4
	ck = gh + aK
	gi = cj + 1
	cl = aL + gh
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = gi - 1
	if gj <= 0 {
		goto aR
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ck)))
	gl = *(*int32)(unsafe.Add(a, uint32(cl)))
	gm = 4
	if gl == gk {
		ck = ck - gm
		gi = gj
		cl = cl - gm
		goto aQ
	}
	if uint32(gk) < uint32(gl) {
		goto aS
	}
	gn = -1
aT:
	ai = gn
	goto e
av:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if nP&4 == 0 {
		goto aP
	}
	goto aw
ax:
	u = O
	goto ay
aR:
	cq = 0
	goto t
aS:
	gn = 1
	goto aT
aB:
	nR = *(*int32)(unsafe.Add(a, uint32(aL+u<<2)))
	if nR != 0 {
		goto aU
	}
	aN = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aN
	gq = aN ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gq
	gr = 1
	cm = gq&gr | aN&aM
	cn = u + gr
	goto aC
aU:
	aN = 0
	goto aV
aE:
	aP = 0
	goto aF
aG:
	aQ = 0
	goto aH
aI:
	nU = *(*int32)(unsafe.Add(a, uint32(aK+u<<2)))
	if nU != 0 {
		goto aW
	}
	aR = -1
aX:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aR
	gB = aR ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gB
	co = u + 1
	cp = gB | aR&ah
	goto aJ
aW:
	aR = 0
	goto aX
aL:
	aT = 0
	goto aM
aN:
	aU = 0
	goto aO
an:
	aW = aJ
	gK = t
	goto aq
ar:
	oh = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if oh != 0 {
		goto u
	}
	cA = 0
	if l2 != 0 {
		goto aY
	}
	gM = cA
aZ:
	if gM == 0 {
		goto a0
	}
	oi = m.G0
	k = oi - 16
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if oj&4 == 0 {
		goto a1
	}
a2:
	Q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q < R {
		goto a3
	}
	v = R
a4:
	if v <= 0 {
		a0 = cA
		goto a5
	}
	cB = aZ
	cC = aY
	gO = v
	gP = cA
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(cB)))
	am = *(*int32)(unsafe.Add(a, uint32(cC)))
	gQ = al ^ am
	gR = 31
	cD = (al - am ^ am | gQ ^ al) >> (uint(gR) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cD
	gS = -1
	gT = cD ^ gS
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gT
	cE = (am ^ (al ^ (am - al) | gQ)) >> (uint(gR) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cE
	gU = cE ^ gS
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gU
	gV = 1
	gW = gU&(cD|gP&gT) | cE&gV
	gX = 4
	gY = gO - gV
	if gY != 0 {
		cB = cB + gX
		cC = cC + gX
		gO = gY
		gP = gW
		goto a6
	}
	a0 = gW
a5:
	if Q <= R {
		an = a0
		goto v
	}
	g7 = Q - v
	if g7&1 != 0 {
		goto a7
	}
	cI = a0
	cJ = v
a8:
	if g7 == 1 {
		an = cI
		goto v
	}
	a2 = aZ + cJ<<2
	ha = Q - cJ
	hb = cI
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = *(*int32)(unsafe.Add(a, uint32(a2)))
	if on != 0 {
		goto ba
	}
	a3 = -1
bb:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a3
	hc = -1
	hd = a3 ^ hc
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hd
	oo = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if oo != 0 {
		goto bc
	}
	a4 = hc
bd:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a4
	he = a4 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = he
	hf = 1
	hg = he&hf | a4&(hd&hf|hb&a3)
	hh = ha - 2
	if hh != 0 {
		a2 = a2 + 8
		ha = hh
		hb = hg
		goto a9
	}
	an = hg
v:
	if R <= Q {
		ao = an
		goto f
	}
	hi = R - v
	if hi&1 != 0 {
		goto be
	}
	cK = v
	cL = an
bf:
	if hi == 1 {
		ao = cL
		goto f
	}
	a6 = aY + cK<<2
	hk = R - cK
	hl = cL
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if oq != 0 {
		goto bh
	}
	a7 = -1
bi:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a7
	hm = -1
	hn = a7 ^ hm
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hn
	or = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if or != 0 {
		goto bj
	}
	a8 = hm
bk:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a8
	ho = a8 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ho
	hp = ho | a8&(hn|hl&a7)
	hq = hk - 2
	if hq != 0 {
		a6 = a6 + 8
		hk = hq
		hl = hp
		goto bg
	}
	ao = hp
f:
	cM = ao
w:
	if 0 <= cM {
		goto u
	}
	m.StepsLeft = b - 1
	os = Fn6518(m, ae, D)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os == 0 {
		goto c
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	ac = ae
	ad = C
	goto d
u:
	m.StepsLeft = b - 1
	ou = Fn6482(m, ae, D, l2, l3)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if ou == 0 {
		goto c
	}
	goto bl
aY:
	gM = D
	goto aZ
a0:
	gN = 0
	cM = base.B2i32(l2 == gN) - base.B2i32(D == gN)
	goto w
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gZ = cF - ol
	if gZ != 0 {
		ao = gZ
		goto f
	}
	g0 = cF<<2 - 4
	cG = g0 + aY
	g1 = cF + 1
	cH = aZ + g0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = g1 - 1
	if g2 <= 0 {
		goto bo
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	g4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	g5 = 4
	if g4 == g3 {
		cG = cG - g5
		g1 = g2
		cH = cH - g5
		goto bn
	}
	if uint32(g3) < uint32(g4) {
		goto bp
	}
	g6 = -1
bq:
	ao = g6
	goto f
a1:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ok&4 == 0 {
		goto bm
	}
	goto a2
a3:
	v = Q
	goto a4
bo:
	cM = 0
	goto w
bp:
	g6 = 1
	goto bq
a7:
	om = *(*int32)(unsafe.Add(a, uint32(aZ+v<<2)))
	if om != 0 {
		goto br
	}
	a1 = -1
bs:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a1
	g8 = a1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g8
	g9 = 1
	cI = g8&g9 | a1&a0
	cJ = v + g9
	goto a8
br:
	a1 = 0
	goto bs
ba:
	a3 = 0
	goto bb
bc:
	a4 = 0
	goto bd
be:
	op = *(*int32)(unsafe.Add(a, uint32(aY+v<<2)))
	if op != 0 {
		goto bt
	}
	a5 = -1
bu:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a5
	hj = a5 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hj
	cK = v + 1
	cL = hj | a5&an
	goto bf
bt:
	a5 = 0
	goto bu
bh:
	a7 = 0
	goto bi
bj:
	a8 = 0
	goto bk
b:
	if l0 != 0 {
		ac = 0
		ad = C
		goto d
	}
	nb = d
	goto aj
p:
	m.StepsLeft = b - 1
	oH = Fn6522(m, w, 1)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if oH == 0 {
		d = c
		goto b
	}
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ht
	m.StepsLeft = b - 1
	oJ = Fn6518(m, f, l1)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	oL = Fn6518(m, g, l2)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if oL == 0 {
		d = c
		goto b
	}
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hu
	oN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if oN == hu {
		goto bv
	}
bw:
	m.StepsLeft = b - 1
	oY = Fn6482(m, f, f, g, l3)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if oY == 0 {
		d = c
		goto b
	}
bx:
	o0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o0 <= 0 {
		goto by
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	ia = o2 & 1
bz:
	if ia == 0 {
		goto x
	}
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = c1 - 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if o3&4 != 0 {
		goto bA
	}
	if c1 == 0 {
		goto bB
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = *(*int32)(unsafe.Add(a, uint32(o5+c2<<2)))
	iu = 0
	iv = 16
	de = int32(uint32(dd) >> (uint(iv) % 32))
	if de != 0 {
		goto bC
	}
	iw = iu
bD:
	if de != 0 {
		goto bE
	}
	df = dd
bF:
	dg = int32(uint32(df) >> 8)
	if dg != 0 {
		goto bG
	}
	ix = 0
bH:
	if dg != 0 {
		goto bI
	}
	dh = df
bJ:
	di = int32(uint32(dh) >> 4)
	if di != 0 {
		goto bK
	}
	iy = 0
bL:
	if di != 0 {
		goto bM
	}
	dj = dh
bN:
	dk = int32(uint32(dj) >> 2)
	if dk != 0 {
		goto bO
	}
	iz = 0
bP:
	if dk != 0 {
		goto bQ
	}
	iA = dj
bR:
	dl = c2<<5 | base.B2i32(dd != iu) | iw | ix | iy | iz + base.B2i32(1 < uint32(iA))
y:
	if 2048 < dl {
		goto x
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o6 == 0 {
		goto z
	}
	L = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 0
	if L < dm {
		dn = dm
		goto B
	}
	iB = int32(uint32(L) >> 5)
	o7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o7 <= iB {
		dn = dm
		goto B
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(f)))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8+iB<<2)))
	dn = int32(uint32(o9)>>(uint(L)%32)) & 1
B:
	if dn == 0 {
		goto bS
	}
	if L != 0 {
		goto bT
	}
bU:
	N = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 0
	if N < do {
		dp = do
		goto C
	}
	iD = int32(uint32(N) >> 5)
	pj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if pj <= iD {
		dp = do
		goto C
	}
	pk = *(*int32)(unsafe.Add(a, uint32(g)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk+iD<<2)))
	dp = int32(uint32(pl)>>(uint(N)%32)) & 1
C:
	if dp == 0 {
		goto bW
	}
	if N != 0 {
		goto bX
	}
bY:
	dq = 0
	if g != 0 {
		goto bZ
	}
	iF = dq
b0:
	if iF == 0 {
		goto b1
	}
	pv = m.G0
	n = pv - 16
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if pw&4 == 0 {
		goto b2
	}
b3:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U < V {
		goto b4
	}
	y = V
b5:
	if y <= 0 {
		bn = dq
		goto b6
	}
	dr = bm
	ds = bl
	iH = y
	iI = dq
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(dr)))
	au = *(*int32)(unsafe.Add(a, uint32(ds)))
	iJ = at ^ au
	iK = 31
	dt = (at - au ^ au | iJ ^ at) >> (uint(iK) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dt
	iL = -1
	iM = dt ^ iL
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iM
	du = (au ^ (at ^ (au - at) | iJ)) >> (uint(iK) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = du
	iN = du ^ iL
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iN
	iO = 1
	iP = iN&(dt|iI&iM) | du&iO
	iQ = 4
	iR = iH - iO
	if iR != 0 {
		dr = dr + iQ
		ds = ds + iQ
		iH = iR
		iI = iP
		goto b7
	}
	bn = iP
b6:
	if U <= V {
		av = bn
		goto D
	}
	i0 = U - y
	if i0&1 != 0 {
		goto b8
	}
	dy = bn
	dz = y
b9:
	if i0 == 1 {
		av = dy
		goto D
	}
	bp = bm + dz<<2
	i3 = U - dz
	i4 = dy
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if pA != 0 {
		goto cb
	}
	bq = -1
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bq
	i5 = -1
	i6 = bq ^ i5
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i6
	pB = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if pB != 0 {
		goto cd
	}
	br = i5
ce:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = br
	i7 = br ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i7
	i8 = 1
	i9 = i7&i8 | br&(i6&i8|i4&bq)
	ja = i3 - 2
	if ja != 0 {
		bp = bp + 8
		i3 = ja
		i4 = i9
		goto ca
	}
	av = i9
D:
	if V <= U {
		aw = av
		goto g
	}
	jb = V - y
	if jb&1 != 0 {
		goto cf
	}
	dA = y
	dB = av
cg:
	if jb == 1 {
		aw = dB
		goto g
	}
	bt = bl + dA<<2
	jd = V - dA
	je = dB
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if pD != 0 {
		goto ci
	}
	bu = -1
cj:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bu
	jf = -1
	jg = bu ^ jf
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jg
	pE = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if pE != 0 {
		goto ck
	}
	bv = jf
cl:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bv
	jh = bv ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jh
	ji = jh | bv&(jg|je&bu)
	jj = jd - 2
	if jj != 0 {
		bt = bt + 8
		jd = jj
		je = ji
		goto ch
	}
	aw = ji
g:
	dC = aw
E:
	if 0 <= dC {
		goto cm
	}
	m.StepsLeft = b - 1
	pJ = Fn6480(m, s, s, w)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	if pJ == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	pL = Fn6479(m, g, g, f)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if pL == 0 {
		d = c
		goto b
	}
cn:
	jk = 0
	pN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(pN == jk) == 0 {
		L = jk
		goto A
	}
z:
	mu = g
	bX = s
co:
	m.StepsLeft = b - 1
	q9 = Fn6481(m, bX, l2, bX)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	if q9 == 0 {
		d = c
		goto b
	}
	bY = mu
	F = bX
cp:
	mv = 0
	rb = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if rb != 1 {
		fB = mv
		goto F
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bY)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	if rd != 1 {
		fB = mv
		goto F
	}
	re = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	fB = base.B2i32(re == 0)
F:
	if fB != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = c
	goto b
bv:
	cN = 0
	if g != 0 {
		goto cr
	}
	hv = cN
cs:
	if hv == 0 {
		goto ct
	}
	oO = m.G0
	l = oO - 16
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if oP&4 == 0 {
		goto cu
	}
cv:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S < T {
		goto cw
	}
	x = T
cx:
	if x <= 0 {
		bb = cN
		goto cy
	}
	cO = ba
	cP = a9
	hx = x
	hy = cN
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cO)))
	aq = *(*int32)(unsafe.Add(a, uint32(cP)))
	hz = ap ^ aq
	hA = 31
	cQ = (ap - aq ^ aq | hz ^ ap) >> (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cQ
	hB = -1
	hC = cQ ^ hB
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hC
	cR = (aq ^ (ap ^ (aq - ap) | hz)) >> (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cR
	hD = cR ^ hB
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hD
	hE = 1
	hF = hD&(cQ|hy&hC) | cR&hE
	hG = 4
	hH = hx - hE
	if hH != 0 {
		cO = cO + hG
		cP = cP + hG
		hx = hH
		hy = hF
		goto cz
	}
	bb = hF
cy:
	if S <= T {
		ar = bb
		goto G
	}
	hQ = S - x
	if hQ&1 != 0 {
		goto cA
	}
	cV = bb
	cW = x
cB:
	if hQ == 1 {
		ar = cV
		goto G
	}
	bd = ba + cW<<2
	hT = S - cW
	hU = cV
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if oT != 0 {
		goto cD
	}
	be = -1
cE:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = be
	hV = -1
	hW = be ^ hV
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hW
	oU = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if oU != 0 {
		goto cF
	}
	bf = hV
cG:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bf
	hX = bf ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hX
	hY = 1
	hZ = hX&hY | bf&(hW&hY|hU&be)
	h0 = hT - 2
	if h0 != 0 {
		bd = bd + 8
		hT = h0
		hU = hZ
		goto cC
	}
	ar = hZ
G:
	if T <= S {
		as = ar
		goto h
	}
	h1 = T - x
	if h1&1 != 0 {
		goto cH
	}
	cX = x
	cY = ar
cI:
	if h1 == 1 {
		as = cY
		goto h
	}
	bh = a9 + cX<<2
	h3 = T - cX
	h4 = cY
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if oW != 0 {
		goto cK
	}
	bi = -1
cL:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bi
	h5 = -1
	h6 = bi ^ h5
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h6
	oX = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if oX != 0 {
		goto cM
	}
	bj = h5
cN:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bj
	h7 = bj ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h7
	h8 = h7 | bj&(h6|h4&bi)
	h9 = h3 - 2
	if h9 != 0 {
		bh = bh + 8
		h3 = h9
		h4 = h8
		goto cJ
	}
	as = h8
h:
	cZ = as
H:
	if cZ < 0 {
		goto bx
	}
	goto bw
cr:
	hv = f
	goto cs
ct:
	hw = 0
	cZ = base.B2i32(g == hw) - base.B2i32(f == hw)
	goto H
cO:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hI = cS - oR
	if hI != 0 {
		as = hI
		goto h
	}
	hJ = cS<<2 - 4
	cT = hJ + a9
	hK = cS + 1
	cU = ba + hJ
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = hK - 1
	if hL <= 0 {
		goto cQ
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cT)))
	hN = *(*int32)(unsafe.Add(a, uint32(cU)))
	hO = 4
	if hN == hM {
		cT = cT - hO
		hK = hL
		cU = cU - hO
		goto cP
	}
	if uint32(hM) < uint32(hN) {
		goto cR
	}
	hP = -1
cS:
	as = hP
	goto h
cu:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if oQ&4 == 0 {
		goto cO
	}
	goto cv
cw:
	x = S
	goto cx
cQ:
	cZ = 0
	goto H
cR:
	hP = 1
	goto cS
cA:
	oS = *(*int32)(unsafe.Add(a, uint32(ba+x<<2)))
	if oS != 0 {
		goto cT
	}
	bc = -1
cU:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bc
	hR = bc ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hR
	hS = 1
	cV = hR&hS | bc&bb
	cW = x + hS
	goto cB
cT:
	bc = 0
	goto cU
cD:
	be = 0
	goto cE
cF:
	bf = 0
	goto cG
cH:
	oV = *(*int32)(unsafe.Add(a, uint32(a9+x<<2)))
	if oV != 0 {
		goto cV
	}
	bg = -1
cW:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bg
	h2 = bg ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h2
	cX = x + 1
	cY = h2 | bg&ar
	goto cI
cV:
	bg = 0
	goto cW
cK:
	bi = 0
	goto cL
cM:
	bj = 0
	goto cN
x:
	pO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if pO == 0 {
		goto z
	}
	dD = w
	dE = s
	dF = f
	dG = g
	dH = oC
	dJ = -1
	G = dD
	bw = dE
	i = dF
	e = dG
	H = dH
	dI = dJ
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = dL - 1
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if pP&4 != 0 {
		goto cY
	}
	if dL == 0 {
		goto cZ
	}
	pR = *(*int32)(unsafe.Add(a, uint32(e)))
	dX = *(*int32)(unsafe.Add(a, uint32(pR+dM<<2)))
	jD = 0
	jE = 16
	dY = int32(uint32(dX) >> (uint(jE) % 32))
	if dY != 0 {
		goto c0
	}
	jF = jD
c1:
	if dY != 0 {
		goto c2
	}
	dZ = dX
c3:
	d0 = int32(uint32(dZ) >> 8)
	if d0 != 0 {
		goto c4
	}
	jG = 0
c5:
	if d0 != 0 {
		goto c6
	}
	d1 = dZ
c7:
	d2 = int32(uint32(d1) >> 4)
	if d2 != 0 {
		goto c8
	}
	jH = 0
c9:
	if d2 != 0 {
		goto da
	}
	d3 = d1
db:
	d4 = int32(uint32(d3) >> 2)
	if d4 != 0 {
		goto dc
	}
	jI = 0
dd:
	if d4 != 0 {
		goto de
	}
	jJ = d3
df:
	d5 = dM<<5 | base.B2i32(dX != jD) | jF | jG | jH | jI + base.B2i32(1 < uint32(jJ))
I:
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d8 = d7 - 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if pS&4 != 0 {
		goto dg
	}
	if d7 == 0 {
		goto dh
	}
	pU = *(*int32)(unsafe.Add(a, uint32(i)))
	ej = *(*int32)(unsafe.Add(a, uint32(pU+d8<<2)))
	j2 = 0
	j3 = 16
	ek = int32(uint32(ej) >> (uint(j3) % 32))
	if ek != 0 {
		goto di
	}
	j4 = j2
dj:
	if ek != 0 {
		goto dk
	}
	el = ej
dl:
	em = int32(uint32(el) >> 8)
	if em != 0 {
		goto dm
	}
	j5 = 0
dn:
	if em != 0 {
		goto do
	}
	en = el
dp:
	eo = int32(uint32(en) >> 4)
	if eo != 0 {
		goto dq
	}
	j6 = 0
dr:
	if eo != 0 {
		goto ds
	}
	ep = en
dt:
	eq = int32(uint32(ep) >> 2)
	if eq != 0 {
		goto du
	}
	j7 = 0
dv:
	if eq != 0 {
		goto dw
	}
	j8 = ep
dx:
	er = d8<<5 | base.B2i32(ej != j2) | j4 | j5 | j6 | j7 + base.B2i32(1 < uint32(j8))
J:
	if d5 == er {
		goto dy
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eu = et - 1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if pZ&4 != 0 {
		goto dz
	}
	if et == 0 {
		goto dA
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(p1+eu<<2)))
	kr = 0
	ks = 16
	eG = int32(uint32(eF) >> (uint(ks) % 32))
	if eG != 0 {
		goto dB
	}
	kt = kr
dC:
	if eG != 0 {
		goto dD
	}
	eH = eF
dE:
	eI = int32(uint32(eH) >> 8)
	if eI != 0 {
		goto dF
	}
	ku = 0
dG:
	if eI != 0 {
		goto dH
	}
	eJ = eH
dI:
	eK = int32(uint32(eJ) >> 4)
	if eK != 0 {
		goto dJ
	}
	kv = 0
dK:
	if eK != 0 {
		goto dL
	}
	eL = eJ
dM:
	eM = int32(uint32(eL) >> 2)
	if eM != 0 {
		goto dN
	}
	kw = 0
dO:
	if eM != 0 {
		goto dP
	}
	kx = eL
dQ:
	eN = eu<<5 | base.B2i32(eF != kr) | kt | ku | kv | kw + base.B2i32(1 < uint32(kx))
K:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eQ = eP - 1
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if p2&4 != 0 {
		goto dR
	}
	if eP == 0 {
		goto dS
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(i)))
	e1 = *(*int32)(unsafe.Add(a, uint32(p4+eQ<<2)))
	kQ = 0
	kR = 16
	e2 = int32(uint32(e1) >> (uint(kR) % 32))
	if e2 != 0 {
		goto dT
	}
	kS = kQ
dU:
	if e2 != 0 {
		goto dV
	}
	e3 = e1
dW:
	e4 = int32(uint32(e3) >> 8)
	if e4 != 0 {
		goto dX
	}
	kT = 0
dY:
	if e4 != 0 {
		goto dZ
	}
	e5 = e3
d0:
	e6 = int32(uint32(e5) >> 4)
	if e6 != 0 {
		goto d1
	}
	kU = 0
d2:
	if e6 != 0 {
		goto d3
	}
	e7 = e5
d4:
	e8 = int32(uint32(e7) >> 2)
	if e8 != 0 {
		goto d5
	}
	kV = 0
d6:
	if e8 != 0 {
		goto d7
	}
	kW = e7
d8:
	e9 = eQ<<5 | base.B2i32(e1 != kQ) | kS | kT | kU | kV + base.B2i32(1 < uint32(kW))
L:
	if eN == e9+1 {
		goto d9
	}
	m.StepsLeft = b - 1
	qF = Fn6477(m, h, H, e, i, l3)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	if qF == 0 {
		d = c
		goto b
	}
i:
	mm = 0
	qH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if qH != 1 {
		fA = mm
		goto M
	}
	qI = *(*int32)(unsafe.Add(a, uint32(h)))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	if qJ != 1 {
		fA = mm
		goto M
	}
	qK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fA = base.B2i32(qK == 0)
M:
	if fA != 0 {
		goto ea
	}
	mn = 2
	mo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if mo == 1 {
		goto eb
	}
ec:
	mp = base.B2i32(mn|mo == 0)
ed:
	if mp != 0 {
		goto ee
	}
	mq = 4
	mr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if mr == 1 {
		goto ef
	}
eg:
	ms = base.B2i32(mq|mr == 0)
eh:
	if ms != 0 {
		goto ei
	}
	qX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if qX == 1 {
		goto ej
	}
	m.StepsLeft = b - 1
	q4 = Fn6469(m, e, h, G, l3)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if q4 == 0 {
		d = c
		goto b
	}
m:
	m.StepsLeft = b - 1
	q6 = Fn6478(m, e, e, bw)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if q6 == 0 {
		d = c
		goto b
	}
ek:
	mt = 0
	q8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if base.B2i32(q8 == mt) == 0 {
		dD = e
		dE = G
		dF = H
		dG = i
		dH = bw
		dJ = mt - dI
		G = dD
		bw = dE
		i = dF
		e = dG
		H = dH
		dI = dJ
		goto cX
	}
	if dI <= 0 {
		bY = i
		F = G
		goto cp
	}
	mu = i
	bX = G
	goto co
by:
	ia = 0
	goto bz
bA:
	ib = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < ib {
		goto el
	}
	is = c0
em:
	if c1 != 0 {
		goto en
	}
	it = 0
eo:
	dl = it
	goto y
el:
	o4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c3 = o4
	bk = c2
	ic = c0
	id = ib
	ie = c0
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto eq
	}
	c4 = -1
er:
	ig = 0
	ih = 16
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c6 = int32(uint32(c5) >> (uint(ih) % 32))
	if c6 != 0 {
		goto es
	}
	ii = ig
et:
	ij = 0
	if c6 != 0 {
		goto eu
	}
	c7 = c5
ev:
	c8 = int32(uint32(c7) >> 8)
	if c8 != 0 {
		goto ew
	}
	ik = ij
ex:
	if c8 != 0 {
		goto ey
	}
	c9 = c7
ez:
	da = int32(uint32(c9) >> 4)
	if da != 0 {
		goto eA
	}
	il = 0
eB:
	if da != 0 {
		goto eC
	}
	db = c9
eD:
	dc = int32(uint32(db) >> 2)
	if dc != 0 {
		goto eE
	}
	im = 0
eF:
	if dc != 0 {
		goto eG
	}
	in = db
eH:
	if bk != 0 {
		goto eI
	}
	io = ii | base.B2i32(c5 != ij) | ik | il | im + base.B2i32(1 < uint32(in))
eJ:
	ip = (c4^-1)&32 + ic + io
	iq = 1
	ir = id - iq
	if ir != 0 {
		c3 = c3 + 4
		bk = bk - iq
		ic = ip
		id = ir
		ie = c4
		goto ep
	}
	is = ip
	goto em
eq:
	c4 = ie
	goto er
es:
	ii = ih
	goto et
eu:
	c7 = c6
	goto ev
ew:
	ik = 8
	goto ex
ey:
	c9 = c8
	goto ez
eA:
	il = 4
	goto eB
eC:
	db = da
	goto eD
eE:
	im = 2
	goto eF
eG:
	in = dc
	goto eH
eI:
	io = ig
	goto eJ
en:
	it = is
	goto eo
bB:
	dl = 0
	goto y
bC:
	iw = iv
	goto bD
bE:
	df = de
	goto bF
bG:
	ix = 8
	goto bH
bI:
	dh = dg
	goto bJ
bK:
	iy = 4
	goto bL
bM:
	dj = di
	goto bN
bO:
	iz = 2
	goto bP
bQ:
	iA = dk
	goto bR
bS:
	pa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if pa <= 0 {
		goto eK
	}
	pb = *(*int32)(unsafe.Add(a, uint32(w)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	iC = pc & 1
eL:
	if iC != 0 {
		goto eM
	}
eN:
	m.StepsLeft = b - 1
	pf = Fn6472(m, w, w)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	if pf != 0 {
		L = L + 1
		goto A
	}
	d = c
	goto b
eK:
	iC = 0
	goto eL
eM:
	m.StepsLeft = b - 1
	pd = Fn6480(m, w, w, l2)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if pd == 0 {
		d = c
		goto b
	}
	goto eN
bT:
	m.StepsLeft = b - 1
	ph = Fn6475(m, f, f, L)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	if ph == 0 {
		d = c
		goto b
	}
	goto bU
bW:
	pm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pm <= 0 {
		goto eO
	}
	pn = *(*int32)(unsafe.Add(a, uint32(s)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	iE = po & 1
eP:
	if iE != 0 {
		goto eQ
	}
eR:
	m.StepsLeft = b - 1
	pr = Fn6472(m, s, s)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	if pr != 0 {
		N = N + 1
		goto bV
	}
	d = c
	goto b
eO:
	iE = 0
	goto eP
eQ:
	m.StepsLeft = b - 1
	pp = Fn6480(m, s, s, l2)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if pp == 0 {
		d = c
		goto b
	}
	goto eR
bX:
	m.StepsLeft = b - 1
	pt = Fn6475(m, g, g, N)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	if pt == 0 {
		d = c
		goto b
	}
	goto bY
bZ:
	iF = f
	goto b0
b1:
	iG = 0
	dC = base.B2i32(g == iG) - base.B2i32(f == iG)
	goto E
eS:
	dv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	py = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iS = dv - py
	if iS != 0 {
		aw = iS
		goto g
	}
	iT = dv<<2 - 4
	dw = iT + bl
	iU = dv + 1
	dx = bm + iT
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = iU - 1
	if iV <= 0 {
		goto eU
	}
	iW = *(*int32)(unsafe.Add(a, uint32(dw)))
	iX = *(*int32)(unsafe.Add(a, uint32(dx)))
	iY = 4
	if iX == iW {
		dw = dw - iY
		iU = iV
		dx = dx - iY
		goto eT
	}
	if uint32(iW) < uint32(iX) {
		goto eV
	}
	iZ = -1
eW:
	aw = iZ
	goto g
b2:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if px&4 == 0 {
		goto eS
	}
	goto b3
b4:
	y = U
	goto b5
eU:
	dC = 0
	goto E
eV:
	iZ = 1
	goto eW
b8:
	pz = *(*int32)(unsafe.Add(a, uint32(bm+y<<2)))
	if pz != 0 {
		goto eX
	}
	bo = -1
eY:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bo
	i1 = bo ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i1
	i2 = 1
	dy = i1&i2 | bo&bn
	dz = y + i2
	goto b9
eX:
	bo = 0
	goto eY
cb:
	bq = 0
	goto cc
cd:
	br = 0
	goto ce
cf:
	pC = *(*int32)(unsafe.Add(a, uint32(bl+y<<2)))
	if pC != 0 {
		goto eZ
	}
	bs = -1
e0:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bs
	jc = bs ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jc
	dA = y + 1
	dB = jc | bs&av
	goto cg
eZ:
	bs = 0
	goto e0
ci:
	bu = 0
	goto cj
ck:
	bv = 0
	goto cl
cm:
	m.StepsLeft = b - 1
	pF = Fn6480(m, w, w, s)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if pF == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	pH = Fn6479(m, f, f, g)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if pH != 0 {
		goto cn
	}
	d = c
	goto b
cY:
	jl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < jl {
		goto e1
	}
	jB = dK
e2:
	if dL != 0 {
		goto e3
	}
	jC = 0
e4:
	d5 = jC
	goto I
e1:
	pQ = *(*int32)(unsafe.Add(a, uint32(e)))
	dN = pQ
	bx = dM
	jm = dK
	jn = jl
	jo = dK
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx != 0 {
		goto e6
	}
	dO = -1
e7:
	jp = 0
	jq = 16
	dP = *(*int32)(unsafe.Add(a, uint32(dN)))
	dQ = int32(uint32(dP) >> (uint(jq) % 32))
	if dQ != 0 {
		goto e8
	}
	jr = jp
e9:
	js = 0
	if dQ != 0 {
		goto fa
	}
	dR = dP
fb:
	dS = int32(uint32(dR) >> 8)
	if dS != 0 {
		goto fc
	}
	jt = js
fd:
	if dS != 0 {
		goto fe
	}
	dT = dR
ff:
	dU = int32(uint32(dT) >> 4)
	if dU != 0 {
		goto fg
	}
	ju = 0
fh:
	if dU != 0 {
		goto fi
	}
	dV = dT
fj:
	dW = int32(uint32(dV) >> 2)
	if dW != 0 {
		goto fk
	}
	jv = 0
fl:
	if dW != 0 {
		goto fm
	}
	jw = dV
fn:
	if bx != 0 {
		goto fo
	}
	jx = jr | base.B2i32(dP != js) | jt | ju | jv + base.B2i32(1 < uint32(jw))
fp:
	jy = (dO^-1)&32 + jm + jx
	jz = 1
	jA = jn - jz
	if jA != 0 {
		dN = dN + 4
		bx = bx - jz
		jm = jy
		jn = jA
		jo = dO
		goto e5
	}
	jB = jy
	goto e2
e6:
	dO = jo
	goto e7
e8:
	jr = jq
	goto e9
fa:
	dR = dQ
	goto fb
fc:
	jt = 8
	goto fd
fe:
	dT = dS
	goto ff
fg:
	ju = 4
	goto fh
fi:
	dV = dU
	goto fj
fk:
	jv = 2
	goto fl
fm:
	jw = dW
	goto fn
fo:
	jx = jp
	goto fp
e3:
	jC = jB
	goto e4
cZ:
	d5 = 0
	goto I
c0:
	jF = jE
	goto c1
c2:
	dZ = dY
	goto c3
c4:
	jG = 8
	goto c5
c6:
	d1 = d0
	goto c7
c8:
	jH = 4
	goto c9
da:
	d3 = d2
	goto db
dc:
	jI = 2
	goto dd
de:
	jJ = d4
	goto df
dg:
	jK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < jK {
		goto fq
	}
	j0 = d6
fr:
	if d7 != 0 {
		goto fs
	}
	j1 = 0
ft:
	er = j1
	goto J
fq:
	pT = *(*int32)(unsafe.Add(a, uint32(i)))
	d9 = pT
	by = d8
	jL = d6
	jM = jK
	jN = d6
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by != 0 {
		goto fv
	}
	ea = -1
fw:
	jO = 0
	jP = 16
	eb = *(*int32)(unsafe.Add(a, uint32(d9)))
	ec = int32(uint32(eb) >> (uint(jP) % 32))
	if ec != 0 {
		goto fx
	}
	jQ = jO
fy:
	jR = 0
	if ec != 0 {
		goto fz
	}
	ed = eb
fA:
	ee = int32(uint32(ed) >> 8)
	if ee != 0 {
		goto fB
	}
	jS = jR
fC:
	if ee != 0 {
		goto fD
	}
	ef = ed
fE:
	eg = int32(uint32(ef) >> 4)
	if eg != 0 {
		goto fF
	}
	jT = 0
fG:
	if eg != 0 {
		goto fH
	}
	eh = ef
fI:
	ei = int32(uint32(eh) >> 2)
	if ei != 0 {
		goto fJ
	}
	jU = 0
fK:
	if ei != 0 {
		goto fL
	}
	jV = eh
fM:
	if by != 0 {
		goto fN
	}
	jW = jQ | base.B2i32(eb != jR) | jS | jT | jU + base.B2i32(1 < uint32(jV))
fO:
	jX = (ea^-1)&32 + jL + jW
	jY = 1
	jZ = jM - jY
	if jZ != 0 {
		d9 = d9 + 4
		by = by - jY
		jL = jX
		jM = jZ
		jN = ea
		goto fu
	}
	j0 = jX
	goto fr
fv:
	ea = jN
	goto fw
fx:
	jQ = jP
	goto fy
fz:
	ed = ec
	goto fA
fB:
	jS = 8
	goto fC
fD:
	ef = ee
	goto fE
fF:
	jT = 4
	goto fG
fH:
	eh = eg
	goto fI
fJ:
	jU = 2
	goto fK
fL:
	jV = ei
	goto fM
fN:
	jW = jO
	goto fO
fs:
	j1 = j0
	goto ft
dh:
	er = 0
	goto J
di:
	j4 = j3
	goto dj
dk:
	el = ek
	goto dl
dm:
	j5 = 8
	goto dn
do:
	en = em
	goto dp
dq:
	j6 = 4
	goto dr
ds:
	ep = eo
	goto dt
du:
	j7 = 2
	goto dv
dw:
	j8 = eq
	goto dx
dy:
	m.StepsLeft = b - 1
	pV = Fn6522(m, h, 1)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if pV == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	pX = Fn6481(m, H, e, i)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	if pX != 0 {
		goto i
	}
	d = c
	goto b
dz:
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < j9 {
		goto fP
	}
	kp = es
fQ:
	if et != 0 {
		goto fR
	}
	kq = 0
fS:
	eN = kq
	goto K
fP:
	p0 = *(*int32)(unsafe.Add(a, uint32(e)))
	ev = p0
	bz = eu
	ka = es
	kb = j9
	kc = es
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz != 0 {
		goto fU
	}
	ew = -1
fV:
	kd = 0
	ke = 16
	ex = *(*int32)(unsafe.Add(a, uint32(ev)))
	ey = int32(uint32(ex) >> (uint(ke) % 32))
	if ey != 0 {
		goto fW
	}
	kf = kd
fX:
	kg = 0
	if ey != 0 {
		goto fY
	}
	ez = ex
fZ:
	eA = int32(uint32(ez) >> 8)
	if eA != 0 {
		goto f0
	}
	kh = kg
f1:
	if eA != 0 {
		goto f2
	}
	eB = ez
f3:
	eC = int32(uint32(eB) >> 4)
	if eC != 0 {
		goto f4
	}
	ki = 0
f5:
	if eC != 0 {
		goto f6
	}
	eD = eB
f7:
	eE = int32(uint32(eD) >> 2)
	if eE != 0 {
		goto f8
	}
	kj = 0
f9:
	if eE != 0 {
		goto ga
	}
	kk = eD
gb:
	if bz != 0 {
		goto gc
	}
	kl = kf | base.B2i32(ex != kg) | kh | ki | kj + base.B2i32(1 < uint32(kk))
gd:
	km = (ew^-1)&32 + ka + kl
	kn = 1
	ko = kb - kn
	if ko != 0 {
		ev = ev + 4
		bz = bz - kn
		ka = km
		kb = ko
		kc = ew
		goto fT
	}
	kp = km
	goto fQ
fU:
	ew = kc
	goto fV
fW:
	kf = ke
	goto fX
fY:
	ez = ey
	goto fZ
f0:
	kh = 8
	goto f1
f2:
	eB = eA
	goto f3
f4:
	ki = 4
	goto f5
f6:
	eD = eC
	goto f7
f8:
	kj = 2
	goto f9
ga:
	kk = eE
	goto gb
gc:
	kl = kd
	goto gd
fR:
	kq = kp
	goto fS
dA:
	eN = 0
	goto K
dB:
	kt = ks
	goto dC
dD:
	eH = eG
	goto dE
dF:
	ku = 8
	goto dG
dH:
	eJ = eI
	goto dI
dJ:
	kv = 4
	goto dK
dL:
	eL = eK
	goto dM
dN:
	kw = 2
	goto dO
dP:
	kx = eM
	goto dQ
dR:
	ky = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < ky {
		goto ge
	}
	kO = eO
gf:
	if eP != 0 {
		goto gg
	}
	kP = 0
gh:
	e9 = kP
	goto L
ge:
	p3 = *(*int32)(unsafe.Add(a, uint32(i)))
	eR = p3
	bA = eQ
	kz = eO
	kA = ky
	kB = eO
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA != 0 {
		goto gj
	}
	eS = -1
gk:
	kC = 0
	kD = 16
	eT = *(*int32)(unsafe.Add(a, uint32(eR)))
	eU = int32(uint32(eT) >> (uint(kD) % 32))
	if eU != 0 {
		goto gl
	}
	kE = kC
gm:
	kF = 0
	if eU != 0 {
		goto gn
	}
	eV = eT
gp:
	eW = int32(uint32(eV) >> 8)
	if eW != 0 {
		goto gq
	}
	kG = kF
gr:
	if eW != 0 {
		goto gs
	}
	eX = eV
gt:
	eY = int32(uint32(eX) >> 4)
	if eY != 0 {
		goto gu
	}
	kH = 0
gv:
	if eY != 0 {
		goto gw
	}
	eZ = eX
gx:
	e0 = int32(uint32(eZ) >> 2)
	if e0 != 0 {
		goto gy
	}
	kI = 0
gz:
	if e0 != 0 {
		goto gA
	}
	kJ = eZ
gB:
	if bA != 0 {
		goto gC
	}
	kK = kE | base.B2i32(eT != kF) | kG | kH | kI + base.B2i32(1 < uint32(kJ))
gD:
	kL = (eS^-1)&32 + kz + kK
	kM = 1
	kN = kA - kM
	if kN != 0 {
		eR = eR + 4
		bA = bA - kM
		kz = kL
		kA = kN
		kB = eS
		goto gi
	}
	kO = kL
	goto gf
gj:
	eS = kB
	goto gk
gl:
	kE = kD
	goto gm
gn:
	eV = eU
	goto gp
gq:
	kG = 8
	goto gr
gs:
	eX = eW
	goto gt
gu:
	kH = 4
	goto gv
gw:
	eZ = eY
	goto gx
gy:
	kI = 2
	goto gz
gA:
	kJ = e0
	goto gB
gC:
	kK = kC
	goto gD
gg:
	kP = kO
	goto gh
dS:
	e9 = 0
	goto L
dT:
	kS = kR
	goto dU
dV:
	e3 = e2
	goto dW
dX:
	kT = 8
	goto dY
dZ:
	e5 = e4
	goto d0
d1:
	kU = 4
	goto d2
d3:
	e7 = e6
	goto d4
d5:
	kV = 2
	goto d6
d7:
	kW = e8
	goto d8
d9:
	m.StepsLeft = b - 1
	p5 = Fn6471(m, E, i)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if p5 == 0 {
		d = c
		goto b
	}
	fa = 0
	if E != 0 {
		goto gE
	}
	kX = fa
gF:
	if kX == 0 {
		goto gG
	}
	p7 = m.G0
	o = p7 - 16
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if p8&4 == 0 {
		goto gH
	}
gI:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if W < X {
		goto gJ
	}
	z = X
gK:
	if z <= 0 {
		bD = fa
		goto gL
	}
	fb = bC
	fc = bB
	kZ = z
	k0 = fa
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(fb)))
	ay = *(*int32)(unsafe.Add(a, uint32(fc)))
	k1 = ax ^ ay
	k2 = 31
	fd = (ax - ay ^ ay | k1 ^ ax) >> (uint(k2) % 32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fd
	k3 = -1
	k4 = fd ^ k3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k4
	fe = (ay ^ (ax ^ (ay - ax) | k1)) >> (uint(k2) % 32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fe
	k5 = fe ^ k3
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k5
	k6 = 1
	k7 = k5&(fd|k0&k4) | fe&k6
	k8 = 4
	k9 = kZ - k6
	if k9 != 0 {
		fb = fb + k8
		fc = fc + k8
		kZ = k9
		k0 = k7
		goto gM
	}
	bD = k7
gL:
	if W <= X {
		az = bD
		goto N
	}
	li = W - z
	if li&1 != 0 {
		goto gN
	}
	fi = bD
	fj = z
gO:
	if li == 1 {
		az = fi
		goto N
	}
	bF = bC + fj<<2
	ll = W - fj
	lm = fi
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bF)))
	if qc != 0 {
		goto gQ
	}
	bG = -1
gR:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bG
	ln = -1
	lo = bG ^ ln
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lo
	qd = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if qd != 0 {
		goto gS
	}
	bH = ln
gT:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bH
	lp = bH ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lp
	lq = 1
	lr = lp&lq | bH&(lo&lq|lm&bG)
	ls = ll - 2
	if ls != 0 {
		bF = bF + 8
		ll = ls
		lm = lr
		goto gP
	}
	az = lr
N:
	if X <= W {
		aA = az
		goto j
	}
	lt = X - z
	if lt&1 != 0 {
		goto gU
	}
	fk = z
	fl = az
gV:
	if lt == 1 {
		aA = fl
		goto j
	}
	bJ = bB + fk<<2
	lv = X - fk
	lw = fl
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if qf != 0 {
		goto gX
	}
	bK = -1
gY:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bK
	lx = -1
	ly = bK ^ lx
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ly
	qg = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if qg != 0 {
		goto gZ
	}
	bL = lx
g0:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bL
	lz = bL ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lz
	lA = lz | bL&(ly|lw&bK)
	lB = lv - 2
	if lB != 0 {
		bJ = bJ + 8
		lv = lB
		lw = lA
		goto gW
	}
	aA = lA
j:
	fm = aA
O:
	if fm < 0 {
		goto g1
	}
	m.StepsLeft = b - 1
	ql = Fn6481(m, H, e, E)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	qn = Fn6478(m, h, E, i)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if qn == 0 {
		d = c
		goto b
	}
	fn = 0
	if h != 0 {
		goto g2
	}
	lC = fn
g3:
	if lC == 0 {
		goto g4
	}
	qp = m.G0
	p = qp - 16
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if qq&4 == 0 {
		goto g5
	}
g6:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y < Z {
		goto g7
	}
	A = Z
g8:
	if A <= 0 {
		bO = fn
		goto g9
	}
	fo = bN
	fp = bM
	lE = A
	lF = fn
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(fo)))
	aC = *(*int32)(unsafe.Add(a, uint32(fp)))
	lG = aB ^ aC
	lH = 31
	fq = (aB - aC ^ aC | lG ^ aB) >> (uint(lH) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = fq
	lI = -1
	lJ = fq ^ lI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = lJ
	fr = (aC ^ (aB ^ (aC - aB) | lG)) >> (uint(lH) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = fr
	lK = fr ^ lI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = lK
	lL = 1
	lM = lK&(fq|lF&lJ) | fr&lL
	lN = 4
	lO = lE - lL
	if lO != 0 {
		fo = fo + lN
		fp = fp + lN
		lE = lO
		lF = lM
		goto ha
	}
	bO = lM
g9:
	if Y <= Z {
		aD = bO
		goto P
	}
	lX = Y - A
	if lX&1 != 0 {
		goto hb
	}
	fv = bO
	fw = A
hc:
	if lX == 1 {
		aD = fv
		goto P
	}
	bQ = bN + fw<<2
	l5 = Y - fw
	l6 = fv
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if qu != 0 {
		goto he
	}
	bR = -1
hf:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bR
	l7 = -1
	l8 = bR ^ l7
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l8
	qv = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if qv != 0 {
		goto hg
	}
	bS = l7
hh:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bS
	l9 = bS ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l9
	ma = 1
	mb = l9&ma | bS&(l8&ma|l6&bR)
	mc = l5 - 2
	if mc != 0 {
		bQ = bQ + 8
		l5 = mc
		l6 = mb
		goto hd
	}
	aD = mb
P:
	if Z <= Y {
		aE = aD
		goto k
	}
	md = Z - A
	if md&1 != 0 {
		goto hi
	}
	fx = A
	fy = aD
hj:
	if md == 1 {
		aE = fy
		goto k
	}
	bU = bM + fx<<2
	mf = Z - fx
	mg = fy
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if qx != 0 {
		goto hl
	}
	bV = -1
hm:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bV
	mh = -1
	mi = bV ^ mh
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = mi
	qy = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if qy != 0 {
		goto hn
	}
	bW = mh
ho:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bW
	mj = bW ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = mj
	mk = mj | bW&(mi|mg&bV)
	ml = mf - 2
	if ml != 0 {
		bU = bU + 8
		mf = ml
		mg = mk
		goto hk
	}
	aE = mk
k:
	fz = aE
Q:
	if fz < 0 {
		goto hp
	}
	m.StepsLeft = b - 1
	qB = Fn6522(m, h, 3)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if qB == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	qD = Fn6481(m, H, H, i)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	if qD != 0 {
		goto i
	}
	d = c
	goto b
gE:
	kX = e
	goto gF
gG:
	kY = 0
	fm = base.B2i32(E == kY) - base.B2i32(e == kY)
	goto O
hq:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	la = ff - qa
	if la != 0 {
		aA = la
		goto j
	}
	lb = ff<<2 - 4
	fg = lb + bB
	lc = ff + 1
	fh = bC + lb
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = lc - 1
	if ld <= 0 {
		goto hs
	}
	le = *(*int32)(unsafe.Add(a, uint32(fg)))
	lf = *(*int32)(unsafe.Add(a, uint32(fh)))
	lg = 4
	if lf == le {
		fg = fg - lg
		lc = ld
		fh = fh - lg
		goto hr
	}
	if uint32(le) < uint32(lf) {
		goto ht
	}
	lh = -1
hu:
	aA = lh
	goto j
gH:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if p9&4 == 0 {
		goto hq
	}
	goto gI
gJ:
	z = W
	goto gK
hs:
	fm = 0
	goto O
ht:
	lh = 1
	goto hu
gN:
	qb = *(*int32)(unsafe.Add(a, uint32(bC+z<<2)))
	if qb != 0 {
		goto hv
	}
	bE = -1
hw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bE
	lj = bE ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lj
	lk = 1
	fi = lj&lk | bE&bD
	fj = z + lk
	goto gO
hv:
	bE = 0
	goto hw
gQ:
	bG = 0
	goto gR
gS:
	bH = 0
	goto gT
gU:
	qe = *(*int32)(unsafe.Add(a, uint32(bB+z<<2)))
	if qe != 0 {
		goto hx
	}
	bI = -1
hy:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bI
	lu = bI ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lu
	fk = z + 1
	fl = lu | bI&az
	goto gV
hx:
	bI = 0
	goto hy
gX:
	bK = 0
	goto gY
gZ:
	bL = 0
	goto g0
g1:
	m.StepsLeft = b - 1
	qh = Fn6522(m, h, 1)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	if qh == 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	qj = Fn6481(m, H, e, i)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if qj != 0 {
		goto i
	}
	d = c
	goto b
g2:
	lC = e
	goto g3
g4:
	lD = 0
	fz = base.B2i32(h == lD) - base.B2i32(e == lD)
	goto Q
hz:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lP = fs - qs
	if lP != 0 {
		aE = lP
		goto k
	}
	lQ = fs<<2 - 4
	ft = lQ + bM
	lR = fs + 1
	fu = bN + lQ
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = lR - 1
	if lS <= 0 {
		goto hB
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ft)))
	lU = *(*int32)(unsafe.Add(a, uint32(fu)))
	lV = 4
	if lU == lT {
		ft = ft - lV
		lR = lS
		fu = fu - lV
		goto hA
	}
	if uint32(lT) < uint32(lU) {
		goto hC
	}
	lW = -1
hD:
	aE = lW
	goto k
g5:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if qr&4 == 0 {
		goto hz
	}
	goto g6
g7:
	A = Y
	goto g8
hB:
	fz = 0
	goto Q
hC:
	lW = 1
	goto hD
hb:
	qt = *(*int32)(unsafe.Add(a, uint32(bN+A<<2)))
	if qt != 0 {
		goto hE
	}
	bP = -1
hF:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bP
	lY = bP ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = lY
	lZ = 1
	fv = lY&lZ | bP&bO
	fw = A + lZ
	goto hc
hE:
	bP = 0
	goto hF
he:
	bR = 0
	goto hf
hg:
	bS = 0
	goto hh
hi:
	qw = *(*int32)(unsafe.Add(a, uint32(bM+A<<2)))
	if qw != 0 {
		goto hG
	}
	bT = -1
hH:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bT
	me = bT ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = me
	fx = A + 1
	fy = me | bT&aD
	goto hj
hG:
	bT = 0
	goto hH
hl:
	bV = 0
	goto hm
hn:
	bW = 0
	goto ho
hp:
	m.StepsLeft = b - 1
	qz = Fn6522(m, h, 2)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	if qz != 0 {
		goto i
	}
	d = c
	goto b
ea:
	m.StepsLeft = b - 1
	qL = Fn6478(m, e, G, bw)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	if qL != 0 {
		goto ek
	}
	d = c
	goto b
hI:
	qP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	mp = base.B2i32(qP == 0)
	goto ed
eb:
	qN = *(*int32)(unsafe.Add(a, uint32(h)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	if qO == mn {
		goto hI
	}
	goto ec
ee:
	m.StepsLeft = b - 1
	qQ = Fn6471(m, e, G)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	if qQ != 0 {
		goto m
	}
	d = c
	goto b
hJ:
	qU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ms = base.B2i32(qU == 0)
	goto eh
ef:
	qS = *(*int32)(unsafe.Add(a, uint32(h)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	if qT == mq {
		goto hJ
	}
	goto eg
ei:
	m.StepsLeft = b - 1
	qV = Fn6473(m, e, G, 2)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if qV != 0 {
		goto m
	}
	d = c
	goto b
ej:
	m.StepsLeft = b - 1
	qY = Fn6518(m, e, G)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if qY == 0 {
		d = c
		goto b
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(h)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	m.StepsLeft = b - 1
	q2 = Fn6496(m, e, q1)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if q2 != 0 {
		goto m
	}
	d = c
	goto b
cq:
	rf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if rf != 0 {
		goto R
	}
	fC = 0
	if l2 != 0 {
		goto hK
	}
	mw = fC
hL:
	if mw == 0 {
		goto hM
	}
	rg = m.G0
	q = rg - 16
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if rh&4 == 0 {
		goto hN
	}
hO:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa < ab {
		goto hP
	}
	B = ab
hQ:
	if B <= 0 {
		b1 = fC
		goto hR
	}
	fD = b0
	fE = bZ
	my = B
	mz = fC
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(fD)))
	aG = *(*int32)(unsafe.Add(a, uint32(fE)))
	mA = aF ^ aG
	mB = 31
	fF = (aF - aG ^ aG | mA ^ aF) >> (uint(mB) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fF
	mC = -1
	mD = fF ^ mC
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = mD
	fG = (aG ^ (aF ^ (aG - aF) | mA)) >> (uint(mB) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fG
	mE = fG ^ mC
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = mE
	mF = 1
	mG = mE&(fF|mz&mD) | fG&mF
	mH = 4
	mI = my - mF
	if mI != 0 {
		fD = fD + mH
		fE = fE + mH
		my = mI
		mz = mG
		goto hS
	}
	b1 = mG
hR:
	if aa <= ab {
		aH = b1
		goto S
	}
	mR = aa - B
	if mR&1 != 0 {
		goto hT
	}
	fK = b1
	fL = B
hU:
	if mR == 1 {
		aH = fK
		goto S
	}
	b3 = b0 + fL<<2
	mU = aa - fL
	mV = fK
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if rl != 0 {
		goto hW
	}
	b4 = -1
hX:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b4
	mW = -1
	mX = b4 ^ mW
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = mX
	rm = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	if rm != 0 {
		goto hY
	}
	b5 = mW
hZ:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b5
	mY = b5 ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = mY
	mZ = 1
	m0 = mY&mZ | b5&(mX&mZ|mV&b4)
	m1 = mU - 2
	if m1 != 0 {
		b3 = b3 + 8
		mU = m1
		mV = m0
		goto hV
	}
	aH = m0
S:
	if ab <= aa {
		aI = aH
		goto l
	}
	m2 = ab - B
	if m2&1 != 0 {
		goto h0
	}
	fM = B
	fN = aH
h1:
	if m2 == 1 {
		aI = fN
		goto l
	}
	b7 = bZ + fM<<2
	m4 = ab - fM
	m5 = fN
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = *(*int32)(unsafe.Add(a, uint32(b7)))
	if ro != 0 {
		goto h3
	}
	b8 = -1
h4:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b8
	m6 = -1
	m7 = b8 ^ m6
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = m7
	rp = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	if rp != 0 {
		goto h5
	}
	b9 = m6
h6:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b9
	m8 = b9 ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = m8
	m9 = m8 | b9&(m7|m5&b8)
	na = m4 - 2
	if na != 0 {
		b7 = b7 + 8
		m4 = na
		m5 = m9
		goto h2
	}
	aI = m9
l:
	fO = aI
T:
	if 0 <= fO {
		goto R
	}
	m.StepsLeft = b - 1
	rq = Fn6518(m, c, F)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	if rq == 0 {
		d = c
		goto b
	}
	ac = c
	ad = C
	goto d
R:
	m.StepsLeft = b - 1
	rs = Fn6482(m, c, F, l2, l3)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if rs == 0 {
		d = c
		goto b
	}
	ac = c
	ad = C
	goto d
hK:
	mw = F
	goto hL
hM:
	mx = 0
	fO = base.B2i32(l2 == mx) - base.B2i32(F == mx)
	goto T
h7:
	fH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mJ = fH - rj
	if mJ != 0 {
		aI = mJ
		goto l
	}
	mK = fH<<2 - 4
	fI = mK + bZ
	mL = fH + 1
	fJ = b0 + mK
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = mL - 1
	if mM <= 0 {
		goto h9
	}
	mN = *(*int32)(unsafe.Add(a, uint32(fI)))
	mO = *(*int32)(unsafe.Add(a, uint32(fJ)))
	mP = 4
	if mO == mN {
		fI = fI - mP
		mL = mM
		fJ = fJ - mP
		goto h8
	}
	if uint32(mN) < uint32(mO) {
		goto ia
	}
	mQ = -1
ib:
	aI = mQ
	goto l
hN:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ri&4 == 0 {
		goto h7
	}
	goto hO
hP:
	B = aa
	goto hQ
h9:
	fO = 0
	goto T
ia:
	mQ = 1
	goto ib
hT:
	rk = *(*int32)(unsafe.Add(a, uint32(b0+B<<2)))
	if rk != 0 {
		goto ic
	}
	b2 = -1
id:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b2
	mS = b2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = mS
	mT = 1
	fK = mS&mT | b2&b1
	fL = B + mT
	goto hU
ic:
	b2 = 0
	goto id
hW:
	b4 = 0
	goto hX
hY:
	b5 = 0
	goto hZ
h0:
	rn = *(*int32)(unsafe.Add(a, uint32(bZ+B<<2)))
	if rn != 0 {
		goto ie
	}
	b6 = -1
ig:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b6
	m3 = b6 ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = m3
	fM = B + 1
	fN = m3 | b6&aH
	goto h1
ie:
	b6 = 0
	goto ig
h3:
	b8 = 0
	goto h4
h5:
	b9 = 0
	goto h6
ah:
	nc = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if nc != 0 {
		goto ih
	}
	rv = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	nd = rv - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = nd
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	rw = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(rw+nd<<2)))
	if uint32(fP) <= uint32(ca) {
		goto U
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cb = fP - ca
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = fQ - cb
	fR = 1
	ne = (fQ - fR) & 15
	if cb&fR == 0 {
		fT = cb
		fU = ne
		goto V
	}
	fS = 1
	nf = cb - fS
	if fQ&15 != fS {
		fT = nf
		fU = ne - fS
		goto V
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ry
	fT = nf
	fU = 15
V:
	if fP == ca+fR {
		goto U
	}
	ng = fT
	fV = fU
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fV == 0 {
		goto ij
	}
	fW = fV - 1
ik:
	if fW != 0 {
		goto il
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = rC
	nh = 15
im:
	ni = ng - 2
	if ni != 0 {
		ng = ni
		fV = nh
		goto ii
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = ca
	goto o
ih:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = nc - 1
	goto o
ij:
	rz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = rA
	fW = 15
	goto ik
il:
	nh = fW - 1
	goto im
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aL, c, A, aM, aN, U, aO, V, aP, aQ, W, aR, aS, X, aT int32
	var Y, aU, aV, Z, aW, aX, aY, aZ, a0, e, a1, a2, aa, a3, d, a4 int32
	var q, ab, a5, a6, a7, a8, r, a9, ba, bb, bc, B, bd, be, ac, bf int32
	var C, ad, bg, ae, bh, bi, bj, bk, af, bl, bm, bn, s, t, ag, bo int32
	var bp, bq, D, br, p, ah, ai, aj, E, bs, ak, al, F, G, H, am int32
	var bt, I, bu, an, ao, ap, aq, ar, as, bv, o, bw, u, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, at, au, J, av, K, v, bG, i, aw, g int32
	var bH, w, bI, bJ, bK, bL, bM, bN, L, bO, bP, bQ, bR, N, h, bS int32
	var O, x, ax, ay, y, bT, bU, az, aA, bV, bW, aB, aC, aD, aE, aF int32
	var aG, P, bX, bY, Q, aH, aI, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aJ, R, S, b9, ca, aK, cb, T, z, cc, cd, j, k, l, n int32
	var ce, cf, cg, ch, ci int32
	_ = bo
	f = 0
	aL = m.G0
	c = aL - 1120
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+1116)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+1112)) = f
	if l6 == f {
		Y = f
		goto i
	}
	m.StepsLeft = a - 1
	A = Fn8594(m, l6)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	if l6 == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l6)+12))
	U = aN
p:
	if U == 0 {
		goto e
	}
	if l6 == 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l6)+12))
	V = aO
r:
	if 16 < V {
		goto e
	}
	m.StepsLeft = a - 1
	aP = Fn24556(m, A)
	b = m.M
	a = m.StepsLeft
	if l6 == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l6)+12))
	W = aQ
t:
	if 4294966270 < uint32(aP+W<<1-989) {
		Y = A
		goto i
	}
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8625643)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 113, X, X)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	q = f
f:
	ab = 0
	j = ab
	k = ab
	l = f
	n = q
b:
	m.StepsLeft = a - 1
	Fn6424(m, c+16, 64)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, c, 16)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8553(m, l)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, c+80, 1024)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11765(m, k, n, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.G0 = c + 1120
	m.StepsLeft = a
	return j
u:
	*(*int32)(unsafe.Add(b, uint32(c)+1108)) = d
	if l0 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	a7 = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l5, c+1108, l2)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	r = a7
w:
	*(*int32)(unsafe.Add(b, uint32(c)+1116)) = r
	if l6 != 0 {
		goto x
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+80)) = uint8(au)
	J = r
	av = au
y:
	K = c + 80
	v = 0
	bG = m.G0
	i = bG - 16
	m.G0 = i
	aw = 524294
	m.StepsLeft = a - 1
	g = Fn7160(m)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if g == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(g)+88)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 206158430208
	m.StepsLeft = a - 1
	w = Fn24556(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bI = Fn6342(m, l4, 9031260, 11)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 11 {
		goto c
	}
	m.StepsLeft = a - 1
	bK = Fn6342(m, l4, l3, w)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != w {
		goto c
	}
	m.StepsLeft = a - 1
	bM = Fn6342(m, l4, 9071043, 6)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 6 {
		goto c
	}
	if K == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	L = Fn24556(m, K)
	b = m.M
	a = m.StepsLeft
	if L <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	bO = Fn6342(m, l4, K, L)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != L {
		goto c
	}
	m.StepsLeft = a - 1
	bQ = Fn6342(m, l4, 9076890, 1)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 1 {
		goto c
	}
j:
	N = 0
	m.StepsLeft = a - 1
	h = Fn11759(m, 8192, 9076941, N)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if h == 0 {
		T = N
		z = v
		goto k
	}
	if 0 < J {
		goto A
	}
	aE = v
B:
	aF = i + 12
	aG = *(*int32)(unsafe.Add(b, uint32(g)))
	if aG == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	P = Fn7163(m, g, h, g+8, aG)
	b = m.M
	a = m.StepsLeft
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(g)+92)))
	if bX&1 == 0 {
		goto D
	}
	Q = P
E:
	aH = 0
	*(*uint8)(unsafe.Add(b, uint32(h+Q))) = uint8(aH)
	*(*int32)(unsafe.Add(b, uint32(g))) = aH
	*(*int32)(unsafe.Add(b, uint32(aF))) = Q
F:
	aI = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if 0 < aI {
		goto G
	}
l:
	m.StepsLeft = a - 1
	b2 = Fn6342(m, l4, 9032146, 9)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 9 {
		goto d
	}
	m.StepsLeft = a - 1
	b4 = Fn6342(m, l4, l3, w)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != w {
		goto d
	}
	m.StepsLeft = a - 1
	b6 = Fn6342(m, l4, 9071043, 6)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 6 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	T = h
	z = b8 + aE
k:
	m.StepsLeft = a - 1
	Fn6287(m, g)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11765(m, T, 8192, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.G0 = i + 16
	*(*int32)(unsafe.Add(b, uint32(c)+1116)) = z
	j = base.B2i32(0 < z)
	k = d
	l = av
	n = e
	goto b
i:
	if l0|l1 == 0 {
		goto H
	}
	if l0 != 0 {
		goto I
	}
	m.StepsLeft = a - 1
	aZ = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l5, 0, l2)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = aZ
J:
	if e <= 0 {
		goto K
	}
	m.StepsLeft = a - 1
	d = Fn11759(m, e+32, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	q = e
	goto f
a:
	m.StepsLeft = a
	return 0
o:
	U = 0
	goto p
q:
	V = 0
	goto r
s:
	W = 0
	goto t
H:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8625643)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 109, Z, Z)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = f
	goto f
I:
	m.StepsLeft = a - 1
	aX = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l5, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = aX
	goto J
K:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8625643)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 524301, aa, aa)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = 0
	goto f
v:
	m.StepsLeft = a - 1
	a5 = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l5, c+1108)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = a5
	goto w
x:
	if l7 != 0 {
		C = l7
		ad = l8
		goto m
	}
	if l9 == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	bb = m.T0[l9].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+80, 1024, 1, l10)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	B = bb
M:
	if 0 < B {
		C = c + 80
		ad = B
		goto m
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8625643)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, 111, ac, ac)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = 0
	k = d
	l = f
	n = e
	goto b
m:
	if l6 == 0 {
		goto N
	}
	bg = *(*int32)(unsafe.Add(b, uint32(l6)+12))
	ae = bg
O:
	m.StepsLeft = a - 1
	bh = Fn8546(m, c, ae)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		goto P
	}
	m.StepsLeft = a - 1
	bj = Fn7150(m, l6, c, C, ad, c+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto Q
	}
	af = c + 80
	if af == C {
		goto R
	}
S:
	bm = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+80)) = uint8(bm)
	bn = m.G0
	s = bn - 16
	m.G0 = s
	t = c + 80
	m.StepsLeft = a - 1
	ag = Fn24556(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(s))) = 8897080
	m.StepsLeft = a - 1
	bo = Fn6364(m, t+ag, 1024-ag, 9044109, s)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.G0 = s + 16
	if l6 == 0 {
		goto T
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l6)+12))
	D = bq
U:
	br = m.G0
	p = br - 32
	m.G0 = p
	m.StepsLeft = a - 1
	ah = Fn24556(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(p)+16)) = Y
	ai = t + ah
	aj = 1024 - ah
	m.StepsLeft = a - 1
	E = Fn6364(m, ai, aj, 8980898, p+16)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if E <= 0 {
		goto g
	}
	ak = ai + E
	al = aj - E
	if 0 < D {
		goto V
	}
	ar = ak
	as = al
W:
	if as < 2 {
		goto g
	}
	bv = 10
	*(*uint16)(unsafe.Add(b, uint32(ar))) = uint16(bv)
g:
	m.G0 = p + 32
	m.StepsLeft = a - 1
	o = Fn8552(m)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if o == 0 {
		goto X
	}
	u = 0
	m.StepsLeft = a - 1
	bx = Fn8567(m, o, l6, u, c+16, c)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	bz = Fn8561(m, o, d, c+1112, d, r)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto Z
	}
	bB = *(*int32)(unsafe.Add(b, uint32(c)+1112))
	m.StepsLeft = a - 1
	bC = Fn8565(m, o, d+bB, c+1116)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(b, uint32(c)+1116))
	bF = *(*int32)(unsafe.Add(b, uint32(c)+1112))
	at = bE + bF
	*(*int32)(unsafe.Add(b, uint32(c)+1116)) = at
	J = at
	av = o
	goto y
L:
	m.StepsLeft = a - 1
	a9 = Fn7170(m, c+80, 1024, 1, l10)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = a9
	goto M
N:
	ae = 0
	goto O
P:
	j = 0
	k = d
	l = f
	n = e
	goto b
Q:
	j = 0
	k = d
	l = f
	n = e
	goto b
R:
	m.StepsLeft = a - 1
	Fn6424(m, af, 1024)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto S
T:
	D = 0
	goto U
V:
	F = c
	G = ak
	H = al
	am = D
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	*(*int32)(unsafe.Add(b, uint32(p))) = bt
	m.StepsLeft = a - 1
	I = Fn6364(m, G, H, 8826461, p)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if I <= 0 {
		goto g
	}
	an = 1
	ao = G + I
	ap = H - I
	aq = am - an
	if aq != 0 {
		F = F + an
		G = ao
		H = ap
		am = aq
		goto ab
	}
	ar = ao
	as = ap
	goto W
X:
	j = 0
	k = d
	l = f
	n = e
	goto b
Y:
	j = u
	k = d
	l = o
	n = e
	goto b
Z:
	j = u
	k = d
	l = o
	n = e
	goto b
aa:
	j = u
	k = d
	l = o
	n = e
	goto b
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8566760)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn11757(m, 9, S, aK, aK)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	T = R
	z = v
	goto k
z:
	R = 0
	S = aw
	goto h
n:
	R = aJ
	S = 524320
	goto h
c:
	aJ = 0
	goto n
d:
	aJ = h
	goto n
A:
	O = N
	x = J
	ax = v
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 5120
	if uint32(ay) <= uint32(x) {
		goto ad
	}
	y = x
ae:
	m.StepsLeft = a - 1
	bT = Fn7162(m, g, h, i+12, O+d, y)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if az == 0 {
		goto ag
	}
	m.StepsLeft = a - 1
	aA = Fn6342(m, l4, h, az)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if aA != bW {
		goto d
	}
	aB = aA
ah:
	aC = ax + aB
	aD = x - y
	if 0 < aD {
		O = O + y
		x = aD
		ax = aC
		goto ac
	}
	aE = aC
	goto B
ad:
	y = ay
	goto ae
af:
	R = h
	S = aw
	goto h
ag:
	aB = 0
	goto ah
C:
	*(*int32)(unsafe.Add(b, uint32(aF))) = 0
	goto F
D:
	bY = 10
	*(*uint8)(unsafe.Add(b, uint32(h+P))) = uint8(bY)
	Q = P + 1
	goto E
G:
	m.StepsLeft = a - 1
	bZ = Fn6342(m, l4, h, aI)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if bZ != b1 {
		goto d
	}
	goto l
	goto l
}
func Fn7347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var a3, ep, b, a4, a5, u, ad, ae, C, af, a6, d, a7, a8, D, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, ag int32
	var v, E, bp, bq, br, ah, bs, bt, ai, bu, bv int32
	var F, eq, er, G, es, et, H, eu, ev, I, bw, ew, bx, by, ex, bz int64
	var ey, ez, J, bA, eA, bB, bC, eB, bD, aj, ak, bE, bF, bG, bH, al int64
	var bI, e, bJ, bK, K, bL, bM, bN, bO, bP, am, bQ, f, bR, bS, L int64
	var bT, bU, bV, bW, bX, an, bY, g, bZ, b0, N, b1, b2, b3, b4, b5 int64
	var b6, ao, eC, b7, eD, b8, ap, b9, ca, cb, aq, cc, ar, h, cd, ce int64
	var O, cf, cg, ch, ci, cj, as, ck, i, cl, cm, P, cn, co, cp, cq int64
	var cr, at, cs, au, j, ct, cu, Q, cv, cw, cx, cy, cz, cA, av, eE int64
	var cB, cC, aw, eF, cD, cE, ax, eG, cF, ay, cG, az, k, cH, cI, R int64
	var cJ, cK, cL, cM, cN, aA, cO, l, cP, cQ, S, cR, cS, cT, cU, cV int64
	var aB, cW, aC, n, cX, cY, T, cZ, c0, c1, c2, c3, c4, aD, eH, c5 int64
	var c6, aE, eI, c7, c8, aF, eJ, c9, aG, da, aH, o, db, dc, U, dd int64
	var de, df, dg, dh, aI, di, p, dj, dk, V, dl, dm, dn, do, dp, aJ int64
	var dq, aK, q, dr, ds, W, dt, du, dv, dw, dx, dy, dz, eK, dA, dB int64
	var eL, dC, dD, eM, w, x, y, z, A, B, dE, dF, dG, dH, dI, dJ int64
	var aL, dK, aM, r, dL, dM, X, dN, dO, dP, dQ, dR, aN, dS, aO, s int64
	var dT, dU, Y, dV, dW, dX, dY, dZ, aP, d0, aQ, t, d1, d2, Z, d3 int64
	var d4, d5, d6, d7, d8, aR, eN, d9, ea, aS, eO, eb, ec, aT, eP, ed int64
	var aa, aU, ee, aV, ef, aW, eg, eh, aX, ei, ab, aY, ej, ac, ek, el int64
	var aZ, a0, eQ, a1, em, eR, a2, eS, en, eo, eT int64
	a3 = 0
	F = 0
	ep = m.G0
	b = ep - 336
	m.G0 = b
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = eq + er
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	a4 = l1 + 40
	es = *(*int64)(unsafe.Add(a, uint32(a4)))
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = es + et
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	I = eu + ev
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	bx = bw + ew
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw + bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bz = by + ex
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by + bz
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	J = ey + ez
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bB = bA + eA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA + bB
	a5 = l2 + 56
	bC = *(*int64)(unsafe.Add(a, uint32(a5)))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bD = bC + eB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC + bD
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = 1
	ad = a4
	ae = b + 304 | 8
	C = a3
	af = a3
	bE = F
	bF = F
	bG = F
	bH = F
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		a6 = b + 208
		d = C << 3
		a7 = l2 + d
		al = *(*int64)(unsafe.Add(a, uint32(a7)))
		bI = 0
		e = 32
		bJ = int64(uint64(ak) >> (uint(e) % 64))
		bK = int64(uint64(al) >> (uint(e) % 64))
		K = 4294967295
		bL = ak & K
		bM = al & K
		bN = bL * bM
		bO = int64(uint64(bN)>>(uint(e)%64)) + bL*bK
		bP = bM*bJ + bO&K
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = al*bI + bI*ak + bJ*bK + int64(uint64(bO)>>(uint(e)%64)) + int64(uint64(bP)>>(uint(e)%64))
		*(*int64)(unsafe.Add(a, uint32(a6))) = bN&K | bP<<(uint(e)%64)
		a8 = b + 192
		D = b + 272
		am = *(*int64)(unsafe.Add(a, uint32(D+d)))
		bQ = 0
		f = 32
		bR = int64(uint64(G) >> (uint(f) % 64))
		bS = int64(uint64(am) >> (uint(f) % 64))
		L = 4294967295
		bT = G & L
		bU = am & L
		bV = bT * bU
		bW = int64(uint64(bV)>>(uint(f)%64)) + bT*bS
		bX = bU*bR + bW&L
		*(*int64)(unsafe.Add(a, uint32(a8)+8)) = am*bQ + bQ*G + bR*bS + int64(uint64(bW)>>(uint(f)%64)) + int64(uint64(bX)>>(uint(f)%64))
		*(*int64)(unsafe.Add(a, uint32(a8))) = bV&L | bX<<(uint(f)%64)
		a9 = b + 224
		an = *(*int64)(unsafe.Add(a, uint32(a7)+32))
		bY = 0
		g = 32
		bZ = int64(uint64(aj) >> (uint(g) % 64))
		b0 = int64(uint64(an) >> (uint(g) % 64))
		N = 4294967295
		b1 = aj & N
		b2 = an & N
		b3 = b1 * b2
		b4 = int64(uint64(b3)>>(uint(g)%64)) + b1*b0
		b5 = b2*bZ + b4&N
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = an*bY + bY*aj + bZ*b0 + int64(uint64(b4)>>(uint(g)%64)) + int64(uint64(b5)>>(uint(g)%64))
		*(*int64)(unsafe.Add(a, uint32(a9))) = b3&N | b5<<(uint(g)%64)
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+224))
		ao = b6 + bF
		eC = *(*int64)(unsafe.Add(a, uint32(b)+232))
		b7 = base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(b6))) + (eC + bH)
		eD = *(*int64)(unsafe.Add(a, uint32(b)+200))
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
		ap = bE + b8
		b9 = eD + bG + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(b8)))
		ca = *(*int64)(unsafe.Add(a, uint32(b)+208))
		cb = *(*int64)(unsafe.Add(a, uint32(b)+216))
		if u == 1 {
			w = ca
			x = ao
			y = b7
			z = ap
			A = b9
			B = cb
		} else {
			ba = b + 144
			bb = d - 8
			bc = l2 + bb
			aq = *(*int64)(unsafe.Add(a, uint32(bc)))
			cc = 0
			ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			h = 32
			cd = int64(uint64(ar) >> (uint(h) % 64))
			ce = int64(uint64(aq) >> (uint(h) % 64))
			O = 4294967295
			cf = ar & O
			cg = aq & O
			ch = cf * cg
			ci = int64(uint64(ch)>>(uint(h)%64)) + cf*ce
			cj = cg*cd + ci&O
			*(*int64)(unsafe.Add(a, uint32(ba)+8)) = aq*cc + cc*ar + cd*ce + int64(uint64(ci)>>(uint(h)%64)) + int64(uint64(cj)>>(uint(h)%64))
			*(*int64)(unsafe.Add(a, uint32(ba))) = ch&O | cj<<(uint(h)%64)
			bd = b + 176
			as = *(*int64)(unsafe.Add(a, uint32(bb+D)))
			ck = 0
			i = 32
			cl = int64(uint64(H) >> (uint(i) % 64))
			cm = int64(uint64(as) >> (uint(i) % 64))
			P = 4294967295
			cn = H & P
			co = as & P
			cp = cn * co
			cq = int64(uint64(cp)>>(uint(i)%64)) + cn*cm
			cr = co*cl + cq&P
			*(*int64)(unsafe.Add(a, uint32(bd)+8)) = as*ck + ck*H + cl*cm + int64(uint64(cq)>>(uint(i)%64)) + int64(uint64(cr)>>(uint(i)%64))
			*(*int64)(unsafe.Add(a, uint32(bd))) = cp&P | cr<<(uint(i)%64)
			be = b + 160
			at = *(*int64)(unsafe.Add(a, uint32(bc)+32))
			cs = 0
			au = *(*int64)(unsafe.Add(a, uint32(l1)+40))
			j = 32
			ct = int64(uint64(au) >> (uint(j) % 64))
			cu = int64(uint64(at) >> (uint(j) % 64))
			Q = 4294967295
			cv = au & Q
			cw = at & Q
			cx = cv * cw
			cy = int64(uint64(cx)>>(uint(j)%64)) + cv*cu
			cz = cw*ct + cy&Q
			*(*int64)(unsafe.Add(a, uint32(be)+8)) = at*cs + cs*au + ct*cu + int64(uint64(cy)>>(uint(j)%64)) + int64(uint64(cz)>>(uint(j)%64))
			*(*int64)(unsafe.Add(a, uint32(be))) = cx&Q | cz<<(uint(j)%64)
			cA = *(*int64)(unsafe.Add(a, uint32(b)+160))
			av = cA + ao
			eE = *(*int64)(unsafe.Add(a, uint32(b)+168))
			cB = base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(cA))) + (eE + b7)
			cC = *(*int64)(unsafe.Add(a, uint32(b)+176))
			aw = cC + ap
			eF = *(*int64)(unsafe.Add(a, uint32(b)+184))
			cD = base.I64_extend_i32_u(base.B2i32(uint64(aw) < uint64(cC))) + (eF + b9)
			cE = *(*int64)(unsafe.Add(a, uint32(b)+144))
			ax = cE + ca
			eG = *(*int64)(unsafe.Add(a, uint32(b)+152))
			cF = base.I64_extend_i32_u(base.B2i32(uint64(ax) < uint64(cE))) + (eG + cb)
			if u == 2 {
				w = ax
				x = av
				y = cB
				z = aw
				A = cD
				B = cF
			} else {
				bf = b + 96
				bg = d - 16
				bh = l2 + bg
				ay = *(*int64)(unsafe.Add(a, uint32(bh)))
				cG = 0
				az = *(*int64)(unsafe.Add(a, uint32(l1)+16))
				k = 32
				cH = int64(uint64(az) >> (uint(k) % 64))
				cI = int64(uint64(ay) >> (uint(k) % 64))
				R = 4294967295
				cJ = az & R
				cK = ay & R
				cL = cJ * cK
				cM = int64(uint64(cL)>>(uint(k)%64)) + cJ*cI
				cN = cK*cH + cM&R
				*(*int64)(unsafe.Add(a, uint32(bf)+8)) = ay*cG + cG*az + cH*cI + int64(uint64(cM)>>(uint(k)%64)) + int64(uint64(cN)>>(uint(k)%64))
				*(*int64)(unsafe.Add(a, uint32(bf))) = cL&R | cN<<(uint(k)%64)
				bi = b + 128
				aA = *(*int64)(unsafe.Add(a, uint32(bg+D)))
				cO = 0
				l = 32
				cP = int64(uint64(I) >> (uint(l) % 64))
				cQ = int64(uint64(aA) >> (uint(l) % 64))
				S = 4294967295
				cR = I & S
				cS = aA & S
				cT = cR * cS
				cU = int64(uint64(cT)>>(uint(l)%64)) + cR*cQ
				cV = cS*cP + cU&S
				*(*int64)(unsafe.Add(a, uint32(bi)+8)) = aA*cO + cO*I + cP*cQ + int64(uint64(cU)>>(uint(l)%64)) + int64(uint64(cV)>>(uint(l)%64))
				*(*int64)(unsafe.Add(a, uint32(bi))) = cT&S | cV<<(uint(l)%64)
				bj = b + 112
				aB = *(*int64)(unsafe.Add(a, uint32(bh)+32))
				cW = 0
				aC = *(*int64)(unsafe.Add(a, uint32(l1)+48))
				n = 32
				cX = int64(uint64(aC) >> (uint(n) % 64))
				cY = int64(uint64(aB) >> (uint(n) % 64))
				T = 4294967295
				cZ = aC & T
				c0 = aB & T
				c1 = cZ * c0
				c2 = int64(uint64(c1)>>(uint(n)%64)) + cZ*cY
				c3 = c0*cX + c2&T
				*(*int64)(unsafe.Add(a, uint32(bj)+8)) = aB*cW + cW*aC + cX*cY + int64(uint64(c2)>>(uint(n)%64)) + int64(uint64(c3)>>(uint(n)%64))
				*(*int64)(unsafe.Add(a, uint32(bj))) = c1&T | c3<<(uint(n)%64)
				c4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
				aD = c4 + av
				eH = *(*int64)(unsafe.Add(a, uint32(b)+120))
				c5 = base.I64_extend_i32_u(base.B2i32(uint64(aD) < uint64(c4))) + (eH + cB)
				c6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
				aE = c6 + aw
				eI = *(*int64)(unsafe.Add(a, uint32(b)+136))
				c7 = base.I64_extend_i32_u(base.B2i32(uint64(aE) < uint64(c6))) + (eI + cD)
				c8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
				aF = c8 + ax
				eJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
				c9 = base.I64_extend_i32_u(base.B2i32(uint64(aF) < uint64(c8))) + (eJ + cF)
				if u == 3 {
					w = aF
					x = aD
					y = c5
					z = aE
					A = c7
					B = c9
				} else {
					bk = b + 48
					bl = d - 24
					bm = l2 + bl
					aG = *(*int64)(unsafe.Add(a, uint32(bm)))
					da = 0
					aH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
					o = 32
					db = int64(uint64(aH) >> (uint(o) % 64))
					dc = int64(uint64(aG) >> (uint(o) % 64))
					U = 4294967295
					dd = aH & U
					de = aG & U
					df = dd * de
					dg = int64(uint64(df)>>(uint(o)%64)) + dd*dc
					dh = de*db + dg&U
					*(*int64)(unsafe.Add(a, uint32(bk)+8)) = aG*da + da*aH + db*dc + int64(uint64(dg)>>(uint(o)%64)) + int64(uint64(dh)>>(uint(o)%64))
					*(*int64)(unsafe.Add(a, uint32(bk))) = df&U | dh<<(uint(o)%64)
					bn = b + 80
					aI = *(*int64)(unsafe.Add(a, uint32(bl+D)))
					di = 0
					p = 32
					dj = int64(uint64(J) >> (uint(p) % 64))
					dk = int64(uint64(aI) >> (uint(p) % 64))
					V = 4294967295
					dl = J & V
					dm = aI & V
					dn = dl * dm
					do = int64(uint64(dn)>>(uint(p)%64)) + dl*dk
					dp = dm*dj + do&V
					*(*int64)(unsafe.Add(a, uint32(bn)+8)) = aI*di + di*J + dj*dk + int64(uint64(do)>>(uint(p)%64)) + int64(uint64(dp)>>(uint(p)%64))
					*(*int64)(unsafe.Add(a, uint32(bn))) = dn&V | dp<<(uint(p)%64)
					bo = b - -64
					aJ = *(*int64)(unsafe.Add(a, uint32(bm)+32))
					dq = 0
					aK = *(*int64)(unsafe.Add(a, uint32(l1)+56))
					q = 32
					dr = int64(uint64(aK) >> (uint(q) % 64))
					ds = int64(uint64(aJ) >> (uint(q) % 64))
					W = 4294967295
					dt = aK & W
					du = aJ & W
					dv = dt * du
					dw = int64(uint64(dv)>>(uint(q)%64)) + dt*ds
					dx = du*dr + dw&W
					*(*int64)(unsafe.Add(a, uint32(bo)+8)) = aJ*dq + dq*aK + dr*ds + int64(uint64(dw)>>(uint(q)%64)) + int64(uint64(dx)>>(uint(q)%64))
					*(*int64)(unsafe.Add(a, uint32(bo))) = dv&W | dx<<(uint(q)%64)
					dy = *(*int64)(unsafe.Add(a, uint32(b)+64))
					dz = dy + aD
					eK = *(*int64)(unsafe.Add(a, uint32(b)+72))
					dA = *(*int64)(unsafe.Add(a, uint32(b)+80))
					dB = dA + aE
					eL = *(*int64)(unsafe.Add(a, uint32(b)+88))
					dC = *(*int64)(unsafe.Add(a, uint32(b)+48))
					dD = dC + aF
					eM = *(*int64)(unsafe.Add(a, uint32(b)+56))
					w = dD
					x = dz
					y = base.I64_extend_i32_u(base.B2i32(uint64(dz) < uint64(dy))) + (eK + c5)
					z = dB
					A = base.I64_extend_i32_u(base.B2i32(uint64(dB) < uint64(dA))) + (eL + c7)
					B = base.I64_extend_i32_u(base.B2i32(uint64(dD) < uint64(dC))) + (eM + c9)
				}
			}
		}
		if uint32(C) <= 2 {
			ag = ae
			v = 0
			E = ad
			dE = w
			dF = x
			dG = y
			dH = z
			dI = A
			dJ = B
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				bp = 32
				bq = b + bp
				aL = *(*int64)(unsafe.Add(a, uint32(v+a5)))
				dK = 0
				aM = *(*int64)(unsafe.Add(a, uint32(E-bp)))
				r = 32
				dL = int64(uint64(aM) >> (uint(r) % 64))
				dM = int64(uint64(aL) >> (uint(r) % 64))
				X = 4294967295
				dN = aM & X
				dO = aL & X
				dP = dN * dO
				dQ = int64(uint64(dP)>>(uint(r)%64)) + dN*dM
				dR = dO*dL + dQ&X
				*(*int64)(unsafe.Add(a, uint32(bq)+8)) = aL*dK + dK*aM + dL*dM + int64(uint64(dQ)>>(uint(r)%64)) + int64(uint64(dR)>>(uint(r)%64))
				*(*int64)(unsafe.Add(a, uint32(bq))) = dP&X | dR<<(uint(r)%64)
				br = b + 16
				aN = *(*int64)(unsafe.Add(a, uint32(v+(b+264))))
				dS = 0
				aO = *(*int64)(unsafe.Add(a, uint32(ag)))
				s = 32
				dT = int64(uint64(aO) >> (uint(s) % 64))
				dU = int64(uint64(aN) >> (uint(s) % 64))
				Y = 4294967295
				dV = aO & Y
				dW = aN & Y
				dX = dV * dW
				dY = int64(uint64(dX)>>(uint(s)%64)) + dV*dU
				dZ = dW*dT + dY&Y
				*(*int64)(unsafe.Add(a, uint32(br)+8)) = aN*dS + dS*aO + dT*dU + int64(uint64(dY)>>(uint(s)%64)) + int64(uint64(dZ)>>(uint(s)%64))
				*(*int64)(unsafe.Add(a, uint32(br))) = dX&Y | dZ<<(uint(s)%64)
				aP = *(*int64)(unsafe.Add(a, uint32(v+(b+296))))
				d0 = 0
				aQ = *(*int64)(unsafe.Add(a, uint32(E)))
				t = 32
				d1 = int64(uint64(aQ) >> (uint(t) % 64))
				d2 = int64(uint64(aP) >> (uint(t) % 64))
				Z = 4294967295
				d3 = aQ & Z
				d4 = aP & Z
				d5 = d3 * d4
				d6 = int64(uint64(d5)>>(uint(t)%64)) + d3*d2
				d7 = d4*d1 + d6&Z
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP*d0 + d0*aQ + d1*d2 + int64(uint64(d6)>>(uint(t)%64)) + int64(uint64(d7)>>(uint(t)%64))
				*(*int64)(unsafe.Add(a, uint32(b))) = d5&Z | d7<<(uint(t)%64)
				d8 = *(*int64)(unsafe.Add(a, uint32(b)))
				aR = d8 + dF
				eN = *(*int64)(unsafe.Add(a, uint32(b)+8))
				d9 = base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(d8))) + (eN + dG)
				ea = *(*int64)(unsafe.Add(a, uint32(b)+16))
				aS = ea + dH
				eO = *(*int64)(unsafe.Add(a, uint32(b)+24))
				eb = base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(ea))) + (eO + dI)
				ec = *(*int64)(unsafe.Add(a, uint32(b)+32))
				aT = ec + dE
				eP = *(*int64)(unsafe.Add(a, uint32(b)+40))
				ed = base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(ec))) + (eP + dJ)
				ah = 8
				bs = v - ah
				if af+bs != -24 {
					ag = ag + ah
					v = bs
					E = E + ah
					dE = aT
					dF = aR
					dG = d9
					dH = aS
					dI = eb
					dJ = ed
					continue
				}
				break
				break
			}
			aa = aT
			aU = aR
			ee = d9
			aV = aS
			ef = eb
			aW = ed
		} else {
			aa = w
			aU = x
			ee = y
			aV = z
			ef = A
			aW = B
		}
		bt = l0 + d
		eg = aV - aa
		eh = 72057594037927935
		*(*int64)(unsafe.Add(a, uint32(bt)+32)) = eg & eh
		aX = aa + aU
		*(*int64)(unsafe.Add(a, uint32(bt))) = aX & eh
		ei = ef - aW - base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aa)))
		ab = 56
		aY = int64(uint64(ei) >> (uint(ab) % 64))
		ej = 8
		ac = ei<<(uint(ej)%64) | int64(uint64(eg)>>(uint(ab)%64))
		ek = base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aU))) + (ee + aW)
		el = int64(uint64(ek) >> (uint(ab) % 64))
		aZ = ek<<(uint(ej)%64) | int64(uint64(aX)>>(uint(ab)%64))
		ai = 8
		bu = 1
		bv = C + bu
		if bv != 4 {
			u = u + bu
			ad = ad + ai
			ae = ae + ai
			C = bv
			af = af - ai
			bE = ac
			bF = aZ
			bG = aY
			bH = el
			continue
		}
		break
		break
	}
	a0 = ac + aZ
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a1 = a0 + eQ
	em = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1 & em
	eR = *(*int64)(unsafe.Add(a, uint32(l0)))
	a2 = ac + eR
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2 & em
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	en = 8
	eo = 56
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eS + ((base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(a0)))+(base.I64_extend_i32_u(base.B2i32(uint64(a0) < uint64(aZ)))+(aY+el)))<<(uint(en)%64) | int64(uint64(a1)>>(uint(eo)%64)))
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT + ((aY+base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(ac))))<<(uint(en)%64) | int64(uint64(a2)>>(uint(eo)%64)))
	m.G0 = b + 336
	m.StepsLeft = c
	return
}
func Fn7603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, aj, c, ak, al, v, am, an, ao, ap, n, w, aq, ar, as, x int32
	var at, y, au, z, A, av, aw, ax, B, ay, C, az, o, aA, f, l int32
	var D, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, p, aK, F, aL, aM int32
	var G, aN, H, aO, q, I, aP, aQ, aR, r, aS, aT, aU, aV, J, aW int32
	var aX, K, aY, d, j, aZ, a0, a1, a2, a3, L, g, a4, a5, N, a6 int32
	var O, a7, P, a8, s, a9, ba, Q, bb, R, bc, i, S, bd, be, bf int32
	var bg, T, bh, bi, bj, bk, U, bl, bm, bn, bo, V, bp, bq, br, bs int32
	var W, bt, bu, bv, bw, bx, X, by, Y, bz, k, Z, bA, bB, bC, bD int32
	var bE, aa, bF, ab, bG, ac, bH, ad, bI, bJ, bK, bL, ae, bM, af, bN int32
	var bO, bP, bQ, ag, bR, ah, t, ai, bS, bT, bU, bV, bW, e, bX, bY int32
	var bZ, h int32
	_, _, _, _, _, _ = ao, aq, av, a0, a4, bJ
	u = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = u
	if l0 == u {
		goto k
	}
	m.StepsLeft = a - 1
	Fn8429(m, l0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a - 1
	ao = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if w == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(b, uint32(w)+56))
	A = 0
	if base.B2i32(z == A)|base.B2i32(n == z) == A {
		goto m
	}
	m.StepsLeft = a - 1
	o = Fn6897(m, n, 12)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	f = 0
	l = 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+16))
	E = 1
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = D - E
	if E < D {
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn11763(m, aB, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Fn11514(m, aD)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(b, uint32(c)+76))
	m.StepsLeft = a - 1
	Fn8276(m, aG)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 0
	if l == 1 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(b, uint32(aM)+20))
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	H = Fn8867(m, G, 12, o, aN, 3542, 3543, 3544)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	q = H
	I = G
q:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn8273(m, I, aQ, aR)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = r
	if r == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	J = Fn8242(m, aT, aU, c+76, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if aX != 0 {
		d = q
		j = J
		goto i
	}
	K = J
s:
	m.StepsLeft = a - 1
	Fn8276(m, r)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = q
	j = K
i:
	if uint32(l) <= 1 {
		goto t
	}
u:
	if j != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn7600(m, d)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	a0 = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+76))
	m.StepsLeft = a - 1
	Fn8276(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = L
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == L {
		goto e
	}
	switch l1 - 16 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto x
	case 16:
		goto y
	default:
	}
	if l1 == 64 {
		goto z
	}
x:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, ac, 8451046)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, ad, ad)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = ac
b:
	m.StepsLeft = a - 1
	Fn8429(m, l0)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	bY = *(*int32)(unsafe.Add(b, uint32(c)+76))
	m.StepsLeft = a - 1
	Fn8276(m, bY)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	h = e
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return h
k:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 786690, v, v)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		h = -1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	bT = Fn8444(m, l0)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, uint32(c)+76))
	m.StepsLeft = a - 1
	Fn8276(m, bV)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	h = bT
	goto c
f:
	m.StepsLeft = a - 1
	ai = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if ai <= 0 {
		e = ai
		goto b
	}
	goto j
A:
	ah = *(*int32)(unsafe.Add(b, uint32(g)+52))
	if ah != 0 {
		t = ah
		goto f
	}
	h = 1
	goto c
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 150, ag, ag)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	h = -2
	goto c
z:
	bO = *(*int32)(unsafe.Add(b, uint32(g)+56))
	if bO != 0 {
		goto A
	}
	goto e
n:
	m.StepsLeft = a - 1
	bJ = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, ae, 8451046)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, af, af)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = ae
	goto b
y:
	bF = *(*int32)(unsafe.Add(b, uint32(g)+48))
	if bF == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(g)+44))
	if ab != 0 {
		t = ab
		goto f
	}
	h = 1
	goto c
w:
	bE = *(*int32)(unsafe.Add(b, uint32(g)+40))
	if bE == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if aa != 0 {
		t = aa
		goto f
	}
	h = 1
	goto c
v:
	m.StepsLeft = a - 1
	a4 = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	O = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if O == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(O)+108))
	P = a7
C:
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, P, a8)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = s
	if s == 0 {
		goto D
	}
	if l1&(l1-1) != 0 {
		goto E
	}
	if N != 0 {
		goto F
	}
	i = 9076941
G:
	switch base.I32_ctz(l1) - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	case 10:
		goto K
	case 11:
		goto L
	}
E:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, X, 8451046)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, Y, Y)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = X
	goto b
l:
	m.StepsLeft = a - 1
	aq = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, x, 8451046)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 154, y, y)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = x
	goto b
m:
	m.StepsLeft = a - 1
	av = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, B, 8451046)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 786691, C, C)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = B
	goto b
p:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	p = Fn8865(m, aI, 12, o, aJ, 3542, 3543, 3544)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if p != 0 {
		aL = *(*int32)(unsafe.Add(b, uint32(p)+12))
		q = p
		I = aL
		goto q
	}
	F = 0
	d = F
	j = F
	goto i
r:
	K = 0
	goto s
t:
	if j == 0 {
		f = d
		l = l + 1
		goto o
	}
	goto u
B:
	P = 0
	goto C
D:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, Q, 8451046)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, R, R)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = Q
	goto b
d:
	m.StepsLeft = a - 1
	Z = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, s, j, 0)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 0 < Z {
		goto j
	}
	bB = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	bC = *(*int32)(unsafe.Add(b, uint32(d)+104))
	m.StepsLeft = a - 1
	m.T0[bC].(func(*base.Module, int32))(m, bB)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = 0
	e = Z
	goto b
F:
	i = N
	goto G
J:
	W = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if W != 0 {
		k = W
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = bv
	m.StepsLeft = a - 1
	Fn11757(m, 6, 237, 8516066, c - -64)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = -2
	goto b
L:
	V = *(*int32)(unsafe.Add(b, uint32(d)+52))
	if V != 0 {
		k = V
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = br
	m.StepsLeft = a - 1
	Fn11757(m, 6, 237, 8516139, c+48)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = -2
	goto b
I:
	U = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if U != 0 {
		k = U
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = bn
	m.StepsLeft = a - 1
	Fn11757(m, 6, 237, 8516010, c+32)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = -2
	goto b
K:
	T = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if T != 0 {
		k = T
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bj
	m.StepsLeft = a - 1
	Fn11757(m, 6, 237, 8516214, c+16)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = -2
	goto b
H:
	S = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if S != 0 {
		k = S
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8451046)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = bf
	m.StepsLeft = a - 1
	Fn11757(m, 6, 237, 8516123, c)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = -2
	goto b
}
func Fn7725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aJ, X, n, aK, o, g, D, aL, Y, Z, v, E, aM, aN, aO int32
	var e, w, aP, aQ, aR, aS, aT, aU, aV, q, aa, aW, aX, ab, aY, ac int32
	var aZ, a0, a1, a2, a3, F, G, ad, a4, ae, a5, a6, af, a7, ag, H int32
	var a8, ah, I, a9, ai, aj, i, ak, J, ba, bb, bc, c, K, j, bd int32
	var p, be, bf, bg, bh, bi, bj, bk, r, al, bl, bm, am, bn, an, bo int32
	var bp, bq, h, L, x, br, bs, d, ao, ap, aq, bt, A, bu, bv, bw int32
	var N, O, bx, by, P, B, bz, bA, bB, bC, bD, y, bE, bF, Q, R int32
	var S, bG, s, ar, bH, bI, bJ, bK, bL, as, bM, at, bN, bO, au, bP int32
	var av, bQ, aw, T, bR, bS, k, ax, bT, U, bU, bV, bW, f, z, bX int32
	var bY, bZ, b0, b1, b2, b3, t, ay, b4, b5, az, b6, aA, b7, b8, b9 int32
	var ca, cb, V, aB, W, aC, cc, aD, u, cd, aE, aF, ce, cf, aG, cg int32
	var ch, l, aH, ci, cj, ck, cl, aI int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	C = 0
	aJ = m.G0
	X = 16
	n = aJ - X
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	aK = m.G0
	o = aK - X
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	g = n + 8
	if g != 0 {
		goto s
	}
	I = 1
t:
	if l0 == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = a9
v:
	if ai <= 0 {
		goto w
	}
	aj = 2
	i = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto y
	}
	U = 0
	if base.B2i32(l0 == U)|base.B2i32(i < U) != 0 {
		f = U
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bU <= i {
		f = 0
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+i<<2)))
	f = bW
i:
	z = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bX + 1 {
	case 0:
		t = z
		goto c
	case 1:
		goto z
	default:
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = base.B2i32(b3 != 0)
c:
	ay = t
A:
	if ay == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 == 0 {
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = cb
D:
	if V == -1 {
		goto f
	}
	aB = V
E:
	W = aB + aj + 2
	aC = i + 1
	if l0 == 0 {
		goto F
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = cc
G:
	if aC < aD {
		aj = W
		i = aC
		goto x
	}
	if 65535 < uint32(W) {
		goto f
	}
	u = W
H:
	if g == 0 {
		l = u
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = u - 2
	aF = 8
	ce = aE<<(uint(aF)%32) | int32(uint32(aE&65280)>>(uint(aF)%32))
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(ce)
	if I == 0 {
		l = u
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + u
	l = u
b:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	aH = -1
	if l != aH {
		goto I
	}
	aI = aH
J:
	m.G0 = n + 16
	m.StepsLeft = b
	return aI
s:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D != 0 {
		ah = D
		goto j
	}
	if l0 == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aL
L:
	if Y <= 0 {
		goto M
	}
	Z = 2
	v = C
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 0
	if base.B2i32(l0 == E)|base.B2i32(v < E) != 0 {
		e = E
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM <= v {
		e = 0
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+v<<2)))
	e = aO
k:
	w = 0
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aP + 1 {
	case 0:
		q = w
		goto d
	case 1:
		goto O
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = base.B2i32(aV != 0)
d:
	aa = q
P:
	if aa == 0 {
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a0 == 0 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = a3
S:
	if F == -1 {
		goto l
	}
	G = F + Z + 2
	ad = v + 1
	if l0 == 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = a4
U:
	if ad < ae {
		Z = G
		v = ad
		goto N
	}
	if uint32(G) < 65536 {
		ag = G
		goto m
	}
l:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8829178)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = b - 1
	Fn11757(m, 50, 105, af, af)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = -1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah + 2
	I = base.B2i32(D != 0)
	goto t
m:
	m.StepsLeft = b - 1
	H = Fn11759(m, ag, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		ah = H
		goto j
	}
	l = -1
	goto b
K:
	Y = -1
	goto L
M:
	ag = 2
	goto m
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aQ == 0 {
		q = w
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if aR != 4 {
		q = w
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if aS&253 != 1 {
		q = w
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aT == 0 {
		q = w
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aa = base.B2i32(aU != 0)
	goto P
Q:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8835103)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn11757(m, 50, 106, ab, ab)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn11763(m, ac, 9076941, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return 0
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	F = a1 + a2 + 47
	goto S
T:
	ae = -1
	goto U
f:
	aG = -1
	if I != 0 {
		l = aG
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11763(m, cg, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	l = aG
	goto b
u:
	ai = -1
	goto v
w:
	u = 2
	goto H
y:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ak + 2
	J = 0
	if base.B2i32(l0 == J)|base.B2i32(i < J) != 0 {
		c = J
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba <= i {
		c = 0
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+i<<2)))
	c = bc
n:
	K = o + 12
	j = 0
	bd = m.G0
	p = bd - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be + 1 {
	case 0:
		r = j
		goto e
	case 1:
		goto V
	default:
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = base.B2i32(bk != 0)
e:
	al = r
W:
	if al == 0 {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 0 {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = bq
Z:
	if K == 0 {
		k = h
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	x = Fn11759(m, h, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	if x == 0 {
		T = j
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	ao = x
	ap = bs
	aq = x
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ap != 0 {
		goto ac
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bt)
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+25)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+17)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+9)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = cp
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(d)+33)) = uint8(cq)
	cr = int64(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	*(*uint8)(unsafe.Add(a, uint32(d)+34)) = uint8(cr)
	cs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ct = int64(uint64(cs) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(d)+35)) = uint8(ct)
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cu)
	cv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cw = int64(uint64(cv) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(cw)
	cx = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cy = int64(uint64(cx) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(cy)
	cz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cA = int64(uint64(cz) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(cA)
	cB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(cB)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bv = int32(uint32(bu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+41)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*uint8)(unsafe.Add(a, uint32(d)+42)) = uint8(bw)
	N = d + 43
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if O != 0 {
		goto ad
	}
ae:
	P = p + 12
	B = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz != 0 {
		y = B
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bA != 4 {
		y = B
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if bB&253 != 1 {
		y = B
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bC == 0 {
		y = B
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	y = base.B2i32(bD != 0)
h:
	if y == 0 {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE != 0 {
		goto ag
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = bF + 4
	if P == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if R != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	S = Fn11759(m, Q, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if S == 0 {
		goto q
	}
	s = S
	ar = S
ai:
	*(*int32)(unsafe.Add(a, uint32(P))) = ar
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bK = int32(uint32(bJ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(bL)
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if as == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryCopy(m, s+4, bM, as)
p:
	aw = Q
aj:
	if 0 < aw {
		k = h
		goto g
	}
	T = aq
o:
	m.StepsLeft = b - 1
	Fn11763(m, T, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	k = -1
g:
	m.G0 = p + 16
	if k == -1 {
		goto f
	}
	ax = 8
	bT = k<<(uint(ax)%32) | int32(uint32(k&65280)>>(uint(ax)%32))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(bT)
	aB = k
	goto E
ac:
	if h == 0 {
		k = h
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, d, bS, h)
	k = h
	goto g
V:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bf == 0 {
		r = j
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bg != 4 {
		r = j
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if bh&253 != 1 {
		r = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bi == 0 {
		r = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	al = base.B2i32(bj != 0)
	goto W
X:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8835103)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11757(m, 50, 106, am, am)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	T = j
	goto o
Y:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = bo + bp + 47
	goto Z
aa:
	d = L
	ao = L + h
	ap = an
	aq = 0
	goto ab
ad:
	if O != 0 {
		goto ak
	}
al:
	by = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N + by
	goto ae
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, N, bx, O)
	goto al
q:
	av = 0
	m.StepsLeft = b - 1
	Fn11763(m, av, 9076941, av)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aw = -1
	goto aj
r:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8684070)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11757(m, 50, at, au, au)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto q
af:
	at = 107
	goto r
ag:
	at = 103
	goto r
ah:
	s = R
	ar = R + Q
	goto ai
z:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bY == 0 {
		t = z
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if bZ != 4 {
		t = z
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if b0&253 != 1 {
		t = z
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if b1 == 0 {
		t = z
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ay = base.B2i32(b2 != 0)
	goto A
B:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8835103)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = b - 1
	Fn11757(m, 50, 106, az, az)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn11763(m, aA, 9076941, aA)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto f
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+48))
	V = b9 + ca + 47
	goto D
F:
	aD = -1
	goto G
I:
	m.StepsLeft = b - 1
	ci = Fn6612(m, n, l1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn11763(m, ck, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aI = ci
	goto J
}
func Fn7987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, au, d, av, aw, F, ax, n, ay, az, aA, G, aB, o, aC, aD int32
	var aE, H, aF, aG, aH, aI, aJ, I, J, aK, K, L, aL, aM, N, aN int32
	var O, aO, aP, aQ, P, v, aR, aS, aT, Q, aU, aV, aW, R, p, aX int32
	var aY, S, aZ, w, a0, a1, a2, a3, x, a4, a5, a6, y, a7, a8, i int32
	var a9, ba, bb, bc, bd, be, bf, z, T, U, bg, bh, l, g, bi, V int32
	var q, A, bj, bk, bl, f, bm, j, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, W, bw, X, Y, Z, bx, by, bz, bA, bB, aa, B, bC, bD, bE int32
	var ab, bF, bG, bH, bI, ac, ad, ae, bJ, bK, bL, bM, bN, af, bO, bP int32
	var ag, bQ, bR, bS, bT, C, bU, t, bV, bW, bX, ah, bY, ai, bZ, b0 int32
	var b1, b2, b3, aj, b4, b5, b6, b7, ak, b8, al, b9, ca, am, cb, cc int32
	var r, cd, ce, an, cf, cg, ch, ci, cj, ck, cl, cm, D, cn, co, k int32
	var cp, cq, cr, cs, ct, cu, cv, ao, cw, cx, E, cy, cz, cA, cB, cC int32
	var cD, cE, cF, ap, cG, cH, cI, cJ, cK, cL, cM, h, cN, cO, cP, cQ int32
	var cR, aq, cS, s, cT, cU, cV, cW, ar, cX, cY, cZ, c0, c1, as, c2 int32
	var at, c3, c, c4, u int32
	_ = cX
	e = 0
	au = m.G0
	d = au - 80
	m.G0 = d
	if l0 == e {
		goto n
	}
	if l0 != 0 {
		goto o
	}
	n = 0
p:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if ay == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	o = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if o == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	aH = Fn6585(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	switch aH - 21 {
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
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 112, am, am)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	c = e
b:
	m.StepsLeft = a - 1
	Fn8452(m, o)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	u = c
g:
	m.G0 = d + 80
	m.StepsLeft = a
	return u
n:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 143, F, F)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		u = e
		goto g
	}
a:
	m.StepsLeft = a
	return 0
o:
	n = l0 + 24
	goto p
q:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 122, G, G)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = e
	goto g
r:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 524294, H, H)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = e
	goto g
c:
	cN = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	cO = Fn6585(m, cN)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 22 {
		goto h
	}
	m.StepsLeft = a - 1
	cQ = Fn7991(m, l0, 2, 0)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto h
	}
	c = 1
	goto b
w:
	cc = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(b, uint32(cc)+8))
	if r == 0 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	ch = Fn6585(m, cg)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 21 {
		goto y
	}
	ck = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	cl = Fn6585(m, ck)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if uint32(cl-21) < 6 {
		k = e
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if D == 0 {
		k = e
		goto d
	}
	cn = *(*int32)(unsafe.Add(b, uint32(D)))
	if cn != 4 {
		k = e
		goto d
	}
	co = *(*int32)(unsafe.Add(b, uint32(D)+4))
	k = co
d:
	cp = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	cq = *(*int32)(unsafe.Add(b, uint32(cp)+8))
	cr = *(*int32)(unsafe.Add(b, uint32(cq)+16))
	m.StepsLeft = a - 1
	cs = Fn6585(m, cr)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 21 {
		E = k
		goto i
	}
	cu = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if cu == 0 {
		E = k
		goto i
	}
	m.StepsLeft = a - 1
	Fn6434(m, k)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ao = 0
	cw = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	cx = *(*int32)(unsafe.Add(b, uint32(cw)+8))
	*(*int32)(unsafe.Add(b, uint32(cx)+20)) = ao
	E = ao
i:
	cy = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	cz = *(*int32)(unsafe.Add(b, uint32(cy)+4))
	cA = *(*int32)(unsafe.Add(b, uint32(cz)))
	m.StepsLeft = a - 1
	cB = Fn6585(m, cA)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cD = Fn7988(m, d+8, l1, cB)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ap = d + 16
	m.StepsLeft = a - 1
	cG = Fn8461(m, cF, ap, d+12)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	cJ = *(*int32)(unsafe.Add(b, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	cL = Fn6593(m, cJ, ap, cK)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		h = E
		goto c
	}
j:
	c = e
	goto b
e:
	if g == 0 {
		h = l
		goto c
	}
	if g == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(b, uint32(g)))
	V = bi
A:
	if V <= 0 {
		h = l
		goto c
	}
	q = e
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 0
	if base.B2i32(g == A)|base.B2i32(q < A) != 0 {
		f = A
		goto k
	}
	bj = *(*int32)(unsafe.Add(b, uint32(g)))
	if bj <= q {
		f = 0
		goto k
	}
	bk = *(*int32)(unsafe.Add(b, uint32(g)+4))
	bl = *(*int32)(unsafe.Add(b, uint32(bk+q<<2)))
	f = bl
k:
	bm = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if bm == 0 {
		goto l
	}
	j = 0
	bn = *(*int32)(unsafe.Add(b, uint32(f)+8))
	bo = *(*int32)(unsafe.Add(b, uint32(bn)))
	m.StepsLeft = a - 1
	bp = Fn6585(m, bo)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn7988(m, d+8, l1, bp)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		c = j
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	bu = Fn8466(m, o, bt)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		c = j
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if W == 0 {
		goto C
	}
	bw = *(*int32)(unsafe.Add(b, uint32(W)))
	X = bw
D:
	if 0 < X {
		goto E
	}
	bT = *(*int32)(unsafe.Add(b, uint32(f)+28))
	m.StepsLeft = a - 1
	C = Fn8270(m, bT)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = C
	if C == 0 {
		c = j
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn11759(m, C, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if t == 0 {
		c = j
		goto b
	}
	bW = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if n == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(b, uint32(n)))
	ah = bX
G:
	if n == 0 {
		goto H
	}
	bY = *(*int32)(unsafe.Add(b, uint32(n)+4))
	ai = bY
I:
	m.StepsLeft = a - 1
	bZ = Fn7833(m, o, t, d+16, bW, ah, ai)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto J
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(f)+20))
	b6 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn6435(m, b5, t, b6)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
l:
	ak = q + 1
	if g == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(g)))
	al = b8
L:
	if ak < al {
		q = ak
		goto B
	}
	h = l
	goto c
m:
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	bh = *(*int32)(unsafe.Add(b, uint32(bg)+20))
	*(*int32)(unsafe.Add(b, uint32(bh+T))) = z
	l = z
	g = U
	goto e
t:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(b, uint32(R)+20))
	if p == 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(b, uint32(R)+16))
	a0 = *(*int32)(unsafe.Add(b, uint32(p)+16))
	m.StepsLeft = a - 1
	a1 = Fn6585(m, a0)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 21 {
		goto N
	}
	x = 0
	a4 = *(*int32)(unsafe.Add(b, uint32(p)+16))
	m.StepsLeft = a - 1
	a5 = Fn6585(m, a4)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if uint32(a5-21) < 6 {
		i = x
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)+20))
	if y == 0 {
		i = x
		goto f
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(y)))
	if a7 != 4 {
		i = x
		goto f
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(y)+4))
	i = a8
f:
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(b, uint32(a9)+20))
	bb = *(*int32)(unsafe.Add(b, uint32(ba)+16))
	m.StepsLeft = a - 1
	bc = Fn6585(m, bb)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 21 {
		l = i
		g = w
		goto e
	}
	be = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if be == 0 {
		l = i
		g = w
		goto e
	}
	m.StepsLeft = a - 1
	Fn6434(m, i)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	z = 0
	T = 20
	U = w
	goto m
u:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)+8))
	P = *(*int32)(unsafe.Add(b, uint32(aQ)+8))
	if P != 0 {
		h = P
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn6436(m, 4)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if v == 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aW = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	*(*int32)(unsafe.Add(b, uint32(aW)+8)) = v
	h = v
	goto c
v:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(b, uint32(I)+16))
	aK = *(*int32)(unsafe.Add(b, uint32(I)+20))
	K = *(*int32)(unsafe.Add(b, uint32(aK)+8))
	if K != 0 {
		l = K
		g = J
		goto e
	}
	m.StepsLeft = a - 1
	L = Fn6436(m, 4)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if L != 0 {
		z = L
		T = 8
		U = J
		goto m
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, N, 8626574)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 524301, O, O)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = N
	goto b
s:
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = aJ
	goto c
O:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 524301, Q, Q)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = e
	goto b
M:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 122, S, S)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = e
	goto b
N:
	a3 = *(*int32)(unsafe.Add(b, uint32(p)+20))
	i = a3
	goto f
z:
	V = -1
	goto A
C:
	X = -1
	goto D
E:
	Y = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Z = Fn7452(m, Y, 52, -1)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 <= Z {
		goto P
	}
Q:
	aa = 0
	m.StepsLeft = a - 1
	B = Fn7681(m, aa, aa)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if B == 0 {
		goto R
	}
	m.StepsLeft = a - 1
	bG = Fn7990(m, f, 52, 23, B)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn7105(m, B)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ac = 0
T:
	ad = ac
U:
	if ad == 0 {
		goto V
	}
W:
	ae = d + 16
	m.StepsLeft = a - 1
	bJ = Fn8461(m, o, ae, d+12)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		af = 524294
		goto X
	}
	bL = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	bM = Fn7983(m, f, ae, bL)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto Y
	}
V:
	af = 524321
X:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8809178)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, af, ag, ag)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = j
	goto b
Y:
	m.StepsLeft = a - 1
	bR = Fn7989(m, f)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto l
	}
	c = j
	goto b
P:
	m.StepsLeft = a - 1
	by = Fn7483(m, Y, Z)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn7491(m, by, 0)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto W
	}
	goto Q
R:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8698681)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 524299, ab, ab)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ad = 0
	goto U
S:
	ac = 1
	goto T
F:
	ah = 0
	goto G
H:
	ai = 0
	goto I
J:
	m.StepsLeft = a - 1
	Fn11763(m, t, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 524294, aj, aj)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = j
	goto b
K:
	al = -1
	goto L
x:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8626574)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 122, an, an)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	c = e
	goto b
y:
	cj = *(*int32)(unsafe.Add(b, uint32(r)+20))
	k = cj
	goto d
h:
	if h == 0 {
		goto Z
	}
	aq = 1
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(h)+12)))
	if cS&16 != 0 {
		c = aq
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6354(m, l1, 1025)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if s != 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, as, 8626574)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 107, at, at)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c = as
	goto b
Z:
	c = 0
	goto b
aa:
	m.StepsLeft = a - 1
	cU = Fn6345(m, s, 3, 0, d+16)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(b, uint32(s)+28))
	*(*int32)(unsafe.Add(b, uint32(s)+28)) = cW | 512
	ar = 0
	m.StepsLeft = a - 1
	cX = Fn6345(m, s, 130, ar, ar)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn6435(m, h, cZ, cU)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c = aq
	goto b
}
func Fn10396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bT, c, aP, aQ, bU, bV, bW, aR, x, aS, bX, aT, aU, y, aV int32
	var z, aW, bY, aX, aY, A, bZ, b0, b1, b2, aZ, B, a0, b3, a1, a2 int32
	var i, b4, b5, b6, g, C, a3, D, E, F, l, a4, G, H, I, a5 int32
	var J, K, L, n, a6, N, O, P, a7, Q, R, S, o, a8, T, U int32
	var V, a9, W, X, Y, p, ba, Z, aa, q, bb, b7, bc, b8, ab, b9 int32
	var ca, ac, cb, cc, cd, bd, ad, be, ce, bf, bg, j, cf, cg, ch, ci int32
	var cj, ck, cl, cm, h, ae, bh, af, ag, ah, r, bi, ai, aj, ak, bj int32
	var al, am, an, s, bk, ao, ap, aq, bl, ar, as, at, t, bm, au, av int32
	var aw, bn, ax, ay, az, u, bo, aA, aB, aC, v, aD, bp, bq, br, cn int32
	var bs, bt, bu, bv, bw, aE, bx, by, bz, bA, co, bB, aF, aG, aH, cp int32
	var cq, bC, cr, cs, ct, bD, cu, k, w, aI, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, bE, aJ, bF int32
	var cO, bG, bH, aK, cP, bI, aL, bJ, cQ, bK, bL, aM, cR, cS, cT, cU int32
	var bM, cV, cW, cX, bN, cY, aN, cZ, bO, c0, bP, bQ, bR, c1, c2, c3 int32
	var c4, aO, c5, c6, c7, bS, c8, c9, da, e int32
	var f int64
	d = 0
	bT = m.G0
	c = bT - 704
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+688)) = uint16(d)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = d
	aP = c + 368
	aQ = 256
	base.MemoryFill(m, aP, d, aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+352)) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = d
	base.MemoryFill(m, c+32, d, aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if l0 == d {
		e = d
		goto b
	}
	if l1 == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bU == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = bW
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR == 0 {
		goto j
	}
	x = l1
	aS = aR
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bX = Fn24549(m, 8429822, aS)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto F
	}
	aT = x + 20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		x = aT
		aS = aU
		goto E
	}
j:
	y = 0
G:
	if y == 0 {
		goto k
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV == 0 {
		goto l
	}
	z = l1
	aW = aV
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bY = Fn24549(m, 8508471, aW)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto I
	}
	aX = z + 20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		z = aX
		aW = aY
		goto H
	}
l:
	A = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = c + 640
	m.StepsLeft = b - 1
	bZ = Fn6739(m, y, c+636, 50)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		e = d
		goto b
	}
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = aP
	m.StepsLeft = b - 1
	b1 = Fn6739(m, A, c+364, 256)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		e = d
		goto b
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ == 0 {
		goto m
	}
	B = l1
	a0 = aZ
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b3 = Fn24549(m, 8720694, a0)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto L
	}
	a1 = B + 20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		B = a1
		a0 = a2
		goto K
	}
m:
	i = 0
M:
	if i == 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch b4 - 1 {
	case 0:
		goto N
	default:
		e = d
	case 3:
		goto O
	}
b:
	m.G0 = c + 704
	m.StepsLeft = b
	return e
d:
	e = 1
	goto b
F:
	y = x
	goto G
I:
	A = z
	goto J
a:
	m.StepsLeft = b
	return 0
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bE == 0 {
		goto n
	}
	aJ = l1
	bF = bE
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cO = Fn24549(m, 8429534, bF)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto Q
	}
	bG = aJ + 20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 0 {
		aJ = bG
		bF = bH
		goto P
	}
n:
	aK = 0
R:
	if aK == 0 {
		goto S
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bI == 0 {
		goto o
	}
	aL = l1
	bJ = bI
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cQ = Fn24549(m, 8508099, bJ)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		goto U
	}
	bK = aL + 20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL != 0 {
		aL = bK
		bJ = bL
		goto T
	}
o:
	aM = 0
V:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = c + 304
	m.StepsLeft = b - 1
	cR = Fn6739(m, aK, c+300, 50)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		e = d
		goto b
	}
	if aM != 0 {
		goto W
	}
X:
	bM = 6
	cV = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if cV == bM {
		aN = bM
		goto p
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 167, bN, bN)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e = d
	goto b
q:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aI == -1 {
		goto c
	}
	switch w + 4 {
	case 0, 2:
		goto Y
	default:
	case 3:
		goto Z
	}
	if base.B2i32(w < 0)|base.B2i32(aI <= w) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+696))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cM
	m.StepsLeft = b - 1
	Fn11757(m, 57, 172, 8799115, c)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = k
	w = k
	goto q
aa:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bD = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 165, bD, bD)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e = d
	goto b
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bd == 0 {
		goto r
	}
	ad = l1
	be = bd
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ce = Fn24549(m, 8605974, be)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto ac
	}
	bf = ad + 20
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		ad = bf
		be = bg
		goto ab
	}
r:
	j = 0
ad:
	if j == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if cf != 6 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch cj - 1 {
	case 0:
		goto af
	default:
		e = d
		goto b
	case 3:
		goto ag
	}
L:
	i = B
	goto M
s:
	switch bc - 1 {
	case 0:
		ab = 8844408
		goto g
	default:
		goto aa
	case 2:
		goto ah
	case 3:
		ac = 8646581
		goto h
	case 4:
		goto ai
	case 5:
		goto aj
	}
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+700))
	bc = b7
	goto s
O:
	g = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g == 0 {
		e = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if base.B2i32(C == 0)|base.B2i32(C != a3) != 0 {
		G = C
		H = a3
		goto u
	}
	D = g + 1
	E = 8963565
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if l == 0 {
		G = l
		H = F
		goto u
	}
	a4 = 1
	if l == F {
		D = D + a4
		E = E + a4
		goto ak
	}
	G = l
	H = F
u:
	if G-H == 0 {
		q = 57268416
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if base.B2i32(I == 0)|base.B2i32(I != a5) != 0 {
		N = I
		O = a5
		goto v
	}
	J = g + 1
	K = 8696675
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if n == 0 {
		N = n
		O = L
		goto v
	}
	a6 = 1
	if n == L {
		J = J + a6
		K = K + a6
		goto al
	}
	N = n
	O = L
v:
	if N-O == 0 {
		q = 57268424
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if base.B2i32(P == 0)|base.B2i32(P != a7) != 0 {
		T = P
		U = a7
		goto w
	}
	Q = g + 1
	R = 8966001
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if o == 0 {
		T = o
		U = S
		goto w
	}
	a8 = 1
	if o == S {
		Q = Q + a8
		R = R + a8
		goto am
	}
	T = o
	U = S
w:
	if T-U == 0 {
		q = 57268432
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if base.B2i32(V == 0)|base.B2i32(V != a9) != 0 {
		Z = V
		aa = a9
		goto x
	}
	W = g + 1
	X = 8477162
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if p == 0 {
		Z = p
		aa = Y
		goto x
	}
	ba = 1
	if p == Y {
		W = W + ba
		X = X + ba
		goto an
	}
	Z = p
	aa = Y
x:
	if Z-aa != 0 {
		goto t
	}
	q = 57268440
i:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = bb
	bc = bb
	goto s
N:
	m.StepsLeft = b - 1
	b5 = Fn6721(m, i, c+700)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		e = d
		goto b
	}
	goto t
h:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 165, ac, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = d
	goto b
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+92))
	if ca&61440 == 0 {
		goto f
	}
	ac = ab
	goto h
ai:
	ab = 8844369
	goto g
ah:
	ab = 8844333
	goto g
aj:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if b8&49200 != 0 {
		goto f
	}
	ac = 8490077
	goto h
ac:
	j = ad
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 136, 8424134, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e = d
	goto b
y:
	if -5 < aH {
		w = aH
		goto q
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bC = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 112, bC, bC)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = d
	goto b
ag:
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(ae == 0)|base.B2i32(ae != bh) != 0 {
		ai = ae
		aj = bh
		goto z
	}
	af = h + 1
	ag = 8429823
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if r == 0 {
		ai = r
		aj = ah
		goto z
	}
	bi = 1
	if r == ah {
		af = af + bi
		ag = ag + bi
		goto ao
	}
	ai = r
	aj = ah
z:
	if ai-aj == 0 {
		k = -1
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(ak == 0)|base.B2i32(ak != bj) != 0 {
		ao = ak
		ap = bj
		goto A
	}
	al = h + 1
	am = 8414038
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if s == 0 {
		ao = s
		ap = an
		goto A
	}
	bk = 1
	if s == an {
		al = al + bk
		am = am + bk
		goto ap
	}
	ao = s
	ap = an
A:
	if ao-ap == 0 {
		goto aq
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(aq == 0)|base.B2i32(aq != bl) != 0 {
		au = aq
		av = bl
		goto B
	}
	ar = h + 1
	as = 8564917
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if t == 0 {
		au = t
		av = at
		goto B
	}
	bm = 1
	if t == at {
		ar = ar + bm
		as = as + bm
		goto ar
	}
	au = t
	av = at
B:
	if au-av == 0 {
		goto as
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if base.B2i32(aw == 0)|base.B2i32(aw != bn) != 0 {
		aA = aw
		aB = bn
		goto C
	}
	ax = h + 1
	ay = 8414013
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if u == 0 {
		aA = u
		aB = az
		goto C
	}
	bo = 1
	if u == az {
		ax = ax + bo
		ay = ay + bo
		goto at
	}
	aA = u
	aB = az
C:
	if aA-aB == 0 {
		goto au
	}
	aC = h
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aC + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bp = aD & 255
	if base.B2i32(bp == 32)|base.B2i32(4294967290 < uint32(aD-14)) != 0 {
		aC = v
		goto av
	}
	bq = 1
	switch bp - 43 {
	case 0:
		br = bq
		goto D
	default:
	case 2:
		goto aw
	}
	bs = v - 1
	bt = aD
	bu = bq
ax:
	bv = 0
	bw = bt - 48
	if uint32(bw) <= 9 {
		goto ay
	}
	aF = bv
az:
	if bu != 0 {
		goto aA
	}
	aG = aF
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = aG
	aH = aG
	goto y
af:
	m.StepsLeft = b - 1
	ck = Fn6721(m, j, c+696)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		e = d
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+696))
	aH = cm
	goto y
aq:
	k = -3
	goto e
as:
	k = -2
	goto e
au:
	k = -4
	goto e
D:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	bs = v
	bt = cn
	bu = br
	goto ax
aw:
	br = 0
	goto D
ay:
	aE = bs + 1
	bx = bw
	by = bv
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 10
	bA = by*bz - bx
	co = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bB = co - 48
	if uint32(bB) < uint32(bz) {
		aE = aE + 1
		bx = bB
		by = bA
		goto aC
	}
	aF = bA
	goto az
aA:
	aG = 0 - aF
	goto aB
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	cA = Fn8598(m, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aI <= cA {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	cG = Fn8598(m, cF)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cE
	m.StepsLeft = b - 1
	Fn11757(m, 57, 172, 8991366, c+16)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = d
	goto b
Y:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if cv&32800 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8493284)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 112, 8637036, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e = d
	goto b
p:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+696))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+636))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bO|c0|base.B2i32(aN != 6) == 0 {
		goto aD
	}
	bQ = bO
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if bR != 0 {
		goto aF
	}
	aO = bQ
aG:
	if aO != 0 {
		goto aH
	}
	bS = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	c9 = Fn10420(m, l0, bS, bS, c8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		e = d
		goto b
	}
	goto d
Q:
	aK = aJ
	goto R
S:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+700))
	aN = cP
	goto p
U:
	aM = aL
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 32
	m.StepsLeft = b - 1
	cT = Fn6739(m, aM, c+28, 256)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		e = d
		goto b
	}
	goto X
aD:
	bP = 8965531
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = bP
	bQ = bP
	goto aE
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	c2 = Fn10418(m, l0, bR, c1)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		e = d
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+636))
	aO = c4
	goto aG
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	m.StepsLeft = b - 1
	c6 = Fn10419(m, l0, aO, c5)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto d
	}
	e = d
	goto b
}
func Fn11947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aH, n, l, s, aI, o, aJ, aK, Y, aL, Z, aM, P, aN, aO int32
	var aP, aQ, aa, aR, ab, aS, aT, F, aU, aV, ac, aW, ad, aX, ae, af int32
	var aY, aZ, a0, a1, ag, a2, ah, Q, a3, a4, a5, ai, a6, c, a7, a8 int32
	var aj, a9, ak, ba, G, h, bb, bc, bd, be, bf, bg, bh, bi, bj, al int32
	var bk, R, bl, am, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, an int32
	var bx, ao, by, ap, S, aq, bz, u, ar, bA, H, x, e, bB, I, p int32
	var bC, J, T, as, bD, v, at, bE, w, bF, U, bG, bH, bI, bJ, bK int32
	var au, av, bL, aw, bM, bN, bO, bP, bQ, bR, t, ax, bS, ay, bT, bU int32
	var y, bV, az, aA, g, bW, V, W, aB, bX, q, K, bY, d, bZ, aC int32
	var L, b0, b1, b2, b3, b4, b5, X, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, N, r, cg, z, ch, aD, ci, aE, cj, aF, ck, cl, cm, cn int32
	var i, j, k, aG, A, B, C, D, E, co, cp, cq, cr, O int32
	_, _ = aZ, bd
	f = 0
	aH = m.G0
	n = aH - 80
	m.G0 = n
	if l0 != 0 {
		goto l
	}
	l = f
m:
	m.StepsLeft = a - 1
	s = Fn11951(m, l0)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if aJ == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if P != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, aa, 8434974)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 179, ab, ab)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = aa
g:
	m.G0 = n + 80
	m.StepsLeft = a
	return O
l:
	l = l0 + 8
	goto m
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, Y, 8434974)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 178, Z, Z)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = Y
	goto g
q:
	aT = *(*int32)(unsafe.Add(b, uint32(P)+4))
	m.StepsLeft = a - 1
	F = Fn6673(m, 57184896, aT)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if F == 0 {
		goto r
	}
	ae = 0
	af = n + 16
	aY = *(*int32)(unsafe.Add(b, uint32(F)))
	m.StepsLeft = a - 1
	aZ = Fn6584(m, af, 50, aY, ae)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if l == 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l)))
	ag = a1
t:
	if l == 0 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	ah = a2
v:
	m.StepsLeft = a - 1
	Q = Fn8576(m, ag, af, ah)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if Q == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	c = Fn8552(m)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	G = 0
	h = 1
	m.StepsLeft = a - 1
	bb = Fn8559(m, c, Q, G, G, l2)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		i = G
		j = c
		k = h
		goto b
	}
	m.StepsLeft = a - 1
	bd = Fn8572(m, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, uint32(F)+4))
	m.StepsLeft = a - 1
	bg = Fn8582(m, c, bf)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if R == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(b, uint32(R)))
	bp = *(*int32)(unsafe.Add(b, uint32(o)+16))
	bq = *(*int32)(unsafe.Add(b, uint32(o)+20))
	br = *(*int32)(unsafe.Add(b, uint32(R)+4))
	bs = *(*int32)(unsafe.Add(b, uint32(l)))
	bt = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	bu = Fn8030(m, bo, bp, bq, br, c, l2, bs, bt)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto A
	}
	if l2 != 0 {
		goto B
	}
	ay = 0
	bT = *(*int32)(unsafe.Add(b, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(b, uint32(bT)))
	m.StepsLeft = a - 1
	y = Fn11759(m, bU, 9076941, ay)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if y == 0 {
		i = ay
		j = c
		k = h
		goto b
	}
	az = *(*int32)(unsafe.Add(b, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(b, uint32(az)+8))
	g = *(*int32)(unsafe.Add(b, uint32(az)))
	bW = m.G0
	V = bW - 16
	m.G0 = V
	W = 0
	if c == W {
		q = W
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)))
	if aB == 0 {
		q = W
		goto h
	}
	bX = *(*int32)(unsafe.Add(b, uint32(aB)+4))
	q = bX
h:
	if base.B2i32(q < 4)|base.B2i32(g < 0) != 0 {
		z = f
		goto e
	}
	K = q << 1
	if uint32(g) < uint32(K) {
		z = f
		goto e
	}
	bY = base.I32_rem_u_s(g, q)
	if bY != 0 {
		z = f
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn11759(m, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if d == 0 {
		z = f
		goto e
	}
	aC = d + g
	L = V + 12
	m.StepsLeft = a - 1
	b0 = Fn8562(m, c, aC-K, L, g+aA-K, K)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		r = f
		goto c
	}
	m.StepsLeft = a - 1
	b2 = Fn8562(m, c, d, L, aC-q, q)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		r = f
		goto c
	}
	m.StepsLeft = a - 1
	b4 = Fn8562(m, c, d, L, aA, g-q)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		r = f
		goto c
	}
	X = 0
	m.StepsLeft = a - 1
	b6 = Fn8569(m, c, X, X, X)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		r = f
		goto c
	}
	m.StepsLeft = a - 1
	b8 = Fn8562(m, c, d, L, d, g)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		r = f
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	if (ca^cb)&(cc^cd)&(ce^cf) != 255 {
		r = f
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(g) < uint32(N+4) {
		r = f
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(n+12))) = N
	if N != 0 {
		goto C
	}
D:
	r = 1
c:
	m.StepsLeft = a - 1
	Fn11765(m, d, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	z = r
e:
	m.G0 = V + 16
	if z == 0 {
		goto E
	}
	aF = 0
	ck = *(*int32)(unsafe.Add(b, uint32(s)+16))
	cl = *(*int32)(unsafe.Add(b, uint32(s)+20))
	m.StepsLeft = a - 1
	Fn11765(m, ck, cl, 9076941, aF)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s)+16)) = y
	cn = *(*int32)(unsafe.Add(b, uint32(n)+12))
	*(*int32)(unsafe.Add(b, uint32(s)+20)) = cn
	A = 1
	B = c
	C = y
	D = g
	E = aF
f:
	m.StepsLeft = a - 1
	Fn8551(m, Q)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8553(m, B)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if E != 0 {
		goto F
	}
i:
	m.StepsLeft = a - 1
	Fn8045(m, F)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	O = A
	goto g
o:
	aN = *(*int32)(unsafe.Add(b, uint32(P)))
	m.StepsLeft = a - 1
	aO = Fn6585(m, aN)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 893 {
		goto q
	}
	goto p
r:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, ac, 8434974)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 176, ad, ad)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = ac
	goto g
b:
	aG = 0
	A = i
	B = j
	C = aG
	D = aG
	E = k
	goto f
s:
	ag = 0
	goto t
u:
	ah = 0
	goto v
w:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434974)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 148, ai, ai)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	i = 0
	j = ae
	k = 1
	goto b
x:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, aj, 8434974)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524294, ak, ak)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	i = 0
	j = aj
	k = 1
	goto b
y:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8434974)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 102, al, al)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = G
	j = c
	k = h
	goto b
z:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, am, 8434974)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11757(m, 46, 176, 8614047, 0)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	i = am
	j = c
	k = h
	goto b
A:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, an, 8434974)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524294, ao, ao)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = an
	j = c
	k = h
	goto b
B:
	ap = *(*int32)(unsafe.Add(b, uint32(s)+20))
	S = 0
	if c == S {
		u = S
		goto j
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)))
	if aq == 0 {
		u = S
		goto j
	}
	bz = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	u = bz
j:
	if u == 0 {
		goto G
	}
	ar = u + ap + 3
	bA = base.I32_rem_u_s(ar, u)
	H = 0
	if 255 < uint32(ap) {
		i = H
		j = c
		k = h
		goto b
	}
	x = ar - bA
	if uint32(x) < uint32(u<<1) {
		i = H
		j = c
		k = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = x
	m.StepsLeft = a - 1
	e = Fn11759(m, x, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if e == 0 {
		i = H
		j = c
		k = h
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(s)+16))
	p = *(*int32)(unsafe.Add(b, uint32(s)+20))
	bC = m.G0
	J = bC - 16
	m.G0 = J
	T = 0
	if c == T {
		v = T
		goto k
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	if as == 0 {
		v = T
		goto k
	}
	bD = *(*int32)(unsafe.Add(b, uint32(as)+4))
	v = bD
k:
	if v == 0 {
		goto H
	}
	at = p + v + 3
	bE = base.I32_rem_u_s(at, v)
	if 255 < uint32(p) {
		goto I
	}
	w = at - bE
	if uint32(w) < uint32(v<<1) {
		goto J
	}
	if e != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(b, uint32(n+12))) = w
	t = 1
d:
	m.G0 = J + 16
	if t == 0 {
		A = H
		B = c
		C = e
		D = x
		E = h
		goto f
	}
	ax = *(*int32)(unsafe.Add(b, uint32(o)+12))
	*(*int32)(unsafe.Add(b, uint32(ax)+8)) = e
	bS = *(*int32)(unsafe.Add(b, uint32(n)+12))
	*(*int32)(unsafe.Add(b, uint32(ax))) = bS
	A = 1
	B = c
	C = e
	D = x
	E = 0
	goto f
G:
	i = 0
	j = c
	k = h
	goto b
H:
	t = 0
	goto d
I:
	t = 0
	goto d
J:
	t = 0
	goto d
K:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(p)
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	U = -1
	bG = bF ^ U
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(I)+1)))
	bI = bH ^ U
	*(*uint8)(unsafe.Add(b, uint32(e)+2)) = uint8(bI)
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(I)+2)))
	bK = bJ ^ U
	*(*uint8)(unsafe.Add(b, uint32(e)+3)) = uint8(bK)
	au = e + 4
	if p != 0 {
		goto M
	}
N:
	if uint32(p+4) < uint32(w) {
		goto O
	}
P:
	m.StepsLeft = a - 1
	bO = Fn8561(m, c, e, J+12, e, w)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	bQ = Fn8561(m, c, e, J+12, e, w)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		t = 0
		goto d
	}
	goto L
M:
	base.MemoryCopy(m, au, I, p)
	goto N
O:
	av = 0
	if l == av {
		goto R
	}
	bL = *(*int32)(unsafe.Add(b, uint32(l)))
	aw = bL
S:
	m.StepsLeft = a - 1
	bM = Fn8544(m, aw, p+au, w-p-4, 0)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM <= 0 {
		t = av
		goto d
	}
	goto P
R:
	aw = 0
	goto S
Q:
	t = 0
	goto d
C:
	base.MemoryCopy(m, y, d+4, N)
	goto D
E:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, aD, 8434974)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 180, aE, aE)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	A = aD
	B = c
	C = y
	D = g
	E = h
	goto f
F:
	m.StepsLeft = a - 1
	Fn11765(m, C, D, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn12654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, aM, Y, aN, D, P, Z, Q, aa, aO, aP, aQ, k, aR, t int32
	var E, aS, aT, d, aU, aV, l, aW, F, h, aX, aY, aZ, u, n, o int32
	var v, a0, a1, a2, a3, a4, a5, ab, a6, a7, a8, a9, ba, bb, w, ac int32
	var ad, G, ae, af, ag, ah, bc, ai, bd, aj, i, p, x, be, bf, bg int32
	var bh, bi, bj, ak, bk, bl, bm, bn, bo, bp, y, bq, al, br, e, bs int32
	var bt, am, bu, an, ao, R, bv, ap, bw, aq, bx, H, by, ar, as, I int32
	var bz, at, au, av, bA, bB, aw, bC, bD, ax, J, S, ay, bE, bF, T int32
	var az, bG, aA, bH, bI, aB, bJ, U, bK, V, bL, bM, bN, W, X, aC int32
	var bO, aD, q, bP, aE, bQ, bR, aF, K, aG, aH, bS, bT, f, g, r int32
	var s, bU, z, bV, L, bW, bX, bY, A, aI, B, bZ, N, b0, b1, b2 int32
	var O int32
	var b3, aJ, b4, b5, aK, b6, C, b7, aL, b8 int64
	j = m.G0
	c = j + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	if 2 <= uint32(l2) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81024
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575412
	Y = 11
	m.StepsLeft = b - 1
	Fn12226(m, Y, 8820247, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = Y
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return O
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto s
	}
	Q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+228))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+52))
	aQ = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	k = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aP, l2, Q)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if k == 0 {
		u = Q
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(aa)+228))
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS != 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aT
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if aW == 0 {
		d = l
		goto u
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = b7 + aL
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = b8 + aL
	if l == 0 {
		u = Q
		goto f
	}
	F = l
v:
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l2 == aX {
		u = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = l0
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aZ
	u = h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	n = u
w:
	o = *(*int32)(unsafe.Add(a, uint32(D)+72))
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if a0&4 == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(a1) < uint32(a2) {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if a3 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	a4 = Fn12318(m, o)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	w = a4
h:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	if w != 0 {
		f = n
		g = w
		goto b
	}
y:
	ac = *(*int32)(unsafe.Add(a, uint32(D)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	G = 16711935
	ae = 8
	af = 24
	ag = base.I32_rotr(ad&G, ae) | base.I32_rotr(ad, af)&G
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = base.I32_rotr(ah&G, ae) | base.I32_rotr(ah, af)&G
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bc&4 == 0 {
		e = n
		goto i
	}
	if n == 0 {
		goto z
	}
	i = n
A:
	p = *(*int32)(unsafe.Add(a, uint32(i)+72))
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if be&4 == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(bf) < uint32(bg) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if bh == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bi = Fn12318(m, p)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	y = bi
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	if y != 0 {
		r = i
		s = y
		goto d
	}
C:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+52))
	al = *(*int32)(unsafe.Add(a, uint32(bq)+36))
	if al == 0 {
		e = i
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+56))
	base.MemoryFill(m, br, int32(0), al)
	e = i
i:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if bs != 0 {
		goto D
	}
E:
	if ag == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)+56))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	ao = 16711935
	R = base.I32_rotr(an&ao, int32(8)) | base.I32_rotr(an, int32(24))&ao
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(bv) < uint32(R) {
		goto G
	}
	m.StepsLeft = b - 1
	aq = Fn12536(m, l0, R, j+-4)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aq != 0 {
		f = e
		g = aq
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	by = *(*int32)(unsafe.Add(a, uint32(H)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(by)+4))
	as = 16711935
	I = base.I32_rotr(ar&as, int32(8)) | base.I32_rotr(ar, int32(24))&as
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = 2
	au = int32(uint32(bz) >> (uint(at) % 32))
	if uint32(au-at) < uint32(I) {
		goto H
	}
	if uint32(au-8) <= uint32(I) {
		X = R
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)+72))
	m.StepsLeft = b - 1
	aw = Fn12328(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aw != 0 {
		f = e
		g = aw
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+56))
	ax = I + 1
	J = 16711935
	S = 8
	ay = 24
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = base.I32_rotr(ax&J, S) | base.I32_rotr(ax, ay)&J
	bE = *(*int32)(unsafe.Add(a, uint32(H)+56))
	*(*int32)(unsafe.Add(a, uint32(bE+I<<2+S))) = base.I32_rotr(l2, ay)&J | base.I32_rotr(l2&J, S)
	if e == 0 {
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bF&4 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+72))
	az = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az)+12)))
	if bG != 0 {
		goto c
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(T)+28)))
	if aA&2 == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(az)+104))
	if bH != 0 {
		goto c
	}
	bI = aA&65515 | 16
	*(*uint16)(unsafe.Add(a, uint32(T)+28)) = uint16(bI)
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aB != 0 {
		V = aB
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	U = Fn12486(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = U
	if U != 0 {
		V = U
		goto m
	}
	W = 7
n:
	f = e
	g = W
b:
	if f == 0 {
		A = g
		goto o
	}
	r = f
	s = g
d:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bU)
	z = *(*int32)(unsafe.Add(a, uint32(r)+72))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if bV&32 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn12283(m, z)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	A = s
o:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI == 0 {
		O = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+28)))
	if bZ&32 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn12283(m, B)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	O = A
	goto e
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(l2) <= uint32(aM) {
		goto r
	}
	goto q
a:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b3 = *(*int64)(unsafe.Add(a, uint32(P)+32))
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = b3 + aJ
	Z = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b4 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = b4 + aJ
	n = l1
	goto w
t:
	b5 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = b5 + aK
	b6 = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = b6 + aK
	F = E
	goto v
g:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if ab != 0 {
		f = n
		g = ab
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+156))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+168))
	if uint32(a7) < uint32(a6) {
		goto K
	}
	m.StepsLeft = b - 1
	ba = Fn12320(m, o)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = ba
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto y
K:
	m.StepsLeft = b - 1
	a8 = Fn12319(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = a8
	goto h
z:
	m.StepsLeft = b - 1
	ai = Fn12536(m, l0, l2, j+-8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ai != 0 {
		f = aj
		g = ai
		goto b
	}
	i = aj
	goto A
j:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if ak != 0 {
		r = i
		s = ak
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+156))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+168))
	if uint32(bl) < uint32(bk) {
		goto L
	}
	m.StepsLeft = b - 1
	bo = Fn12320(m, p)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	y = bo
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto C
L:
	m.StepsLeft = b - 1
	bm = Fn12319(m, p)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = bm
	goto k
D:
	m.StepsLeft = b - 1
	Fn12567(m, l0, l2, 2, 0, j+-12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if am != 0 {
		f = e
		g = am
		goto b
	}
	goto E
l:
	if e == 0 {
		goto M
	}
	q = e
N:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	aE = Fn12328(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aE != 0 {
		r = q
		s = aE
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)+56))
	aF = 24
	K = 16711935
	aG = 8
	*(*int32)(unsafe.Add(a, uint32(bR))) = base.I32_rotr(X, aF)&K | base.I32_rotr(X&K, aG)
	aH = 0
	bS = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aH
	bT = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(bT)+32)) = base.I32_rotr(l2, aF)&K | base.I32_rotr(l2&K, aG)
	r = q
	s = aH
	goto d
F:
	X = 0
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81071
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8575412
	ap = 11
	m.StepsLeft = b - 1
	Fn12226(m, ap, 8820247, j+-48)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = e
	g = ap
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81082
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8575412
	av = 11
	m.StepsLeft = b - 1
	Fn12226(m, av, 8820247, j+-32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	f = e
	g = av
	goto b
m:
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(bL) < uint32(l2) {
		W = 0
		goto n
	}
	m.StepsLeft = b - 1
	bM = Fn12487(m, V, l2)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	W = bM
	goto n
M:
	m.StepsLeft = b - 1
	aC = Fn12536(m, l0, l2, j+-8)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aC != 0 {
		f = aD
		g = aC
		goto b
	}
	q = aD
	goto N
I:
	L = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(L)+144))
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(L)+128))
	*(*int32)(unsafe.Add(a, uint32(L)+128)) = bX - 1
	A = s
	goto o
J:
	N = *(*int32)(unsafe.Add(a, uint32(B)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+128))
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = b1 - 1
	O = A
	goto e
}
func Fn12769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aT, h, c, O, P, q, Q, R, S, r, T, aU, aV, U, V int32
	var W, X, Y, Z, aa, i, aW, aX, s, t, u, ab, aY, aZ, ac, ad int32
	var v, ae, af, a0, w, x, a1, a2, a3, y, e, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, d, bq, ag, br, bs, ah, ai, bt, bu, bv, bw, z, bx, by, bz int32
	var bA, bB, aj, ak, A, al, am, an, B, ao, bC, bD, ap, aq, ar, as int32
	var at, au, av, j, bE, bF, C, D, E, aw, bG, bH, ax, ay, F, az int32
	var aA, bI, f, bJ, k, G, aB, aC, H, aD, aE, aF, I, bK, aG, bL int32
	var bM, aH, aI, aJ, aK, aL, aM, aN, l, bN, bO, J, K, L, aO, bP int32
	var bQ, aP, aQ, N, bR, aR, bS, n, bT, aS, bU, o int32
	var g, bV, bW int64
	_, _, _ = bj, bl, br
	p = 0
	aT = m.G0
	h = aT - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == p {
		goto q
	}
	x = l2
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a1 != 0 {
		o = x
		goto b
	}
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if a2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	a3 = Fn24556(m, l3)
	a = m.M
	b = m.StepsLeft
	y = a3 + 1
	m.StepsLeft = b - 1
	e = Fn12251(m, c, base.I64_extend_i32_u(y))
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	if y != 0 {
		goto t
	}
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, a5, c, l1, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(a8) <= uint32(e) {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(a9) <= uint32(e) {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(bb) {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
c:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if bp != 0 {
		goto w
	}
x:
	if l3 == 0 {
		goto j
	}
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aj == 0 {
		goto y
	}
	ak = aj
	A = l3 + 1
	al = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = (al + ak&223) * -1640531535
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an != 0 {
		ak = an
		A = A + 1
		al = am
		goto z
	}
	B = am
A:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if ao != 0 {
		goto B
	}
	aq = c + 444
	ar = c + 448
C:
	as = 57637052
	at = *(*int32)(unsafe.Add(a, uint32(aq)))
	if at == 0 {
		F = as
		goto d
	}
	au = at
	av = ar
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if B != bE {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = bF
	D = l3
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == aw {
		goto F
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[49]))))
	if bG != bH {
		goto l
	}
G:
	ax = 1
	C = C + ax
	D = D + ax
	goto E
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
q:
	if l3 != 0 {
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = a0
I:
	if w == 0 {
		goto i
	}
	x = w
	goto r
H:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if O != 0 {
		goto J
	}
	r = p
K:
	T = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if T != 0 {
		goto L
	}
	V = c + 444
	W = c + 448
M:
	X = 57637052
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	if Y == 0 {
		v = X
		goto e
	}
	Z = Y
	aa = W
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if r != aW {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = aX
	t = l3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == ab {
		goto P
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[49]))))
	if aY != aZ {
		goto m
	}
Q:
	ac = 1
	s = s + ac
	t = t + ac
	goto O
J:
	P = O
	q = l3 + 1
	Q = p
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = (Q + P&223) * -1640531535
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if S != 0 {
		P = S
		q = q + 1
		Q = R
		goto R
	}
	r = R
	goto K
L:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+440))
	aV = base.I32_rem_u_s(r, aU)
	U = T + aV<<3
	V = U
	W = U + 4
	goto M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ae == 0 {
		goto i
	}
	af = 20
	w = ae + l1*af - af
	goto I
S:
	v = X
	goto e
m:
	ad = Z - 1
	if ad != 0 {
		Z = ad
		aa = i
		goto N
	}
	goto S
P:
	if u != 0 {
		goto Q
	}
	v = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8524653, h)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 257
	o = 0
	goto b
n:
	if f == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bJ != 0 {
		o = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = bS
V:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bT == 0 {
		goto W
	}
	bV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bW
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	o = f
	goto b
j:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = bI
	goto n
a:
	m.StepsLeft = b
	return 0
t:
	base.MemoryCopy(m, e, l3, y)
	goto u
k:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if bd != 0 {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	if bf != 0 {
		goto Y
	}
Z:
	bn = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
v:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	goto c
X:
	m.StepsLeft = b - 1
	Fn12231(m, c, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
Y:
	bg = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 57636660
	bk = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bk - bh
	bl = 57636696
	bm = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = bm - 1
	goto Z
w:
	m.StepsLeft = b - 1
	d = Fn12251(m, c, 40)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ag)
	m.StepsLeft = b - 1
	br = Fn12294(m, d, l3, -1, ag, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	ai = 514
	if ah&ai != ai {
		goto o
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bt != 2 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = bu
aa:
	if z == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+292))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+288))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32, int32, int32, int32))(m, bx, c, by, z)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn12349(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto x
o:
	if ah&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bv = Fn12244(m, d, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	z = bv
	goto aa
y:
	B = 0
	goto A
B:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+440))
	bD = base.I32_rem_u_s(B, bC)
	ap = ao + bD<<3
	aq = ap
	ar = ap + 4
	goto C
d:
	az = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if az == 0 {
		goto f
	}
	aA = 20
	f = az + l1*aA - aA
	goto n
ab:
	F = as
	goto d
l:
	ay = au - 1
	if ay != 0 {
		au = ay
		av = j
		goto D
	}
	goto ab
F:
	if E != 0 {
		goto G
	}
	F = j
	goto d
U:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aB == 0 {
		goto ac
	}
	aC = aB
	H = k + 1
	aD = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = (aD + aC&223) * -1640531535
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aF != 0 {
		aC = aF
		H = H + 1
		aD = aE
		goto ad
	}
	I = aE
ae:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[55]))))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if aG != 0 {
		goto af
	}
	aI = c + 448
	aJ = c + 444
ag:
	aK = 57637052
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aL == 0 {
		N = aK
		goto h
	}
	aM = aL
	aN = aI
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if I != bN {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	J = bO
	K = k
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L == aO {
		goto aj
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[49]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[49]))))
	if bP != bQ {
		goto p
	}
ak:
	aP = 1
	J = J + aP
	K = K + aP
	goto ai
ac:
	I = 0
	goto ae
af:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+440))
	bM = base.I32_rem_u_s(I, bL)
	aH = aG + bM<<3
	aI = aH + 4
	aJ = aH
	goto ag
h:
	bR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aR = 20
	n = bR + bK*aR - aR
	goto V
al:
	N = aK
	goto h
p:
	aQ = aM - 1
	if aQ != 0 {
		aM = aQ
		aN = l
		goto ah
	}
	goto al
aj:
	if L != 0 {
		goto ak
	}
	N = l
	goto h
W:
	aS = G + 1
	if aS == 3 {
		goto f
	}
	G = aS
	goto T
}
func Fn13392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var o, p, K, L, N, q, e, r, s, b, t, O, P, f, k, Q int32
	var a0, R, l, a1, S, T, u, U, V, a2, W, a3, a4, X, Y, a5 int32
	var v, Z, c, a6, aa, ab, ac, w, ad, ae, a7, af, a8, a9, ag, ah int32
	var ba, x, ai, n, bb, aj, y, z, ak, al, bc, am, bd, be, an, ao int32
	var g, A, B, ap, aq, ar, bf, as, bg, bh, at, bi, bj, au, av, C int32
	var D, aw, ax, bk, ay, bl, bm, az, aA, h, E, F, aB, aC, aD, bn int32
	var aE, bo, bp, aF, bq, br, aG, G, H, aH, aI, bs, aJ, bt, bu, aK int32
	var aL, i, I, J, aM, aN, aO, bv, aP, bw, bx, aQ, by, bz, j, aR int32
	var bA, aS, aT, aU, aV, aW, aX, aY, aZ int32
	_ = bA
	o = 0
	if o <= l2 {
		p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
		if p != 0 {
			K = 4
		} else {
			K = 3
		}
		if p != 0 {
			L = 7
		} else {
			L = 138
		}
		N = l0 + 2684
		q = K
		e = o
		r = L
		s = -1
		b = p
		t = o
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			O = 1
			P = t + O
			f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+P<<2)+2)))
			k = e + O
			if base.B2i32(b != f)|base.B2i32(r <= k) == 0 {
				aW = q
				aX = k
				aY = r
				aZ = s
			} else {
				if k < q {
					Q = N + b<<2
					a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
					R = k
					l = a0
					for {
						d--
						if d < 0 {
							d = base.StepsOut(m, d)
						}
						a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))))
						S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
						T = int32(int64(a1) | int64(S<<(uint(l)%32)))
						*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(T)
						u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
						if 16-u < l {
							U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							V = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + V
							a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(U+a2))) = uint8(T)
							W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + V
							a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
							*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
							X = 16
							Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
							a5 = int32(uint32(S) >> (uint(X-Y) % 32))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(a5)
							v = u + Y - X
						} else {
							v = u + l
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = v
						Z = R - 1
						if Z != 0 {
							R = Z
							l = v
							continue
						}
						break
						break
					}
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
					if b != 0 {
						if s == b {
							ai = k
							n = c
						} else {
							a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))))
							aa = N + b<<2
							ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
							ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(ac)
							w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
							if 16-w < c {
								ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								ae = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ae
								a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(ad+a7))) = uint8(ac)
								af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + ae
								a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
								*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
								ag = 16
								ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
								ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(ba)
								x = w + ah - ag
							} else {
								x = w + c
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = x
							ai = e
							n = x
						}
						bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))))
						aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
						y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
						z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
						if 16-z < n {
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(y)
							ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							al = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
							bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
							am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
							bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
							*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
							an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
							ao = 16
							g = z + an - ao
							A = int32(uint32(aj) >> (uint(ao-an) % 32))
						} else {
							g = z + n
							A = y
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = g
						B = ai + 65533
						if 15 <= g {
							ap = int32(int64(A) | int64(B<<(uint(g)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(ap)
							aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							ar = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
							bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
							as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
							bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
							*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
							at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
							bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(bi)
							j = at - 14
						} else {
							bj = int32(int64(A) | int64(B<<(uint(g)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(bj)
							j = g + 2
						}
					} else {
						au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))))
						if e <= 9 {
							av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
							C = int32(int64(au) | int64(av<<(uint(c)%32)))
							D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
							if 16-D < c {
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(C)
								aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								ax = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
								bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
								ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
								bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
								*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
								az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
								aA = 16
								h = D + az - aA
								E = int32(uint32(av) >> (uint(aA-az) % 32))
							} else {
								h = D + c
								E = C
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = h
							F = e + 65534
							if 14 <= h {
								aB = int32(int64(E) | int64(F<<(uint(h)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(aB)
								aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aD = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
								bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
								aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
								bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
								*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
								aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
								bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(bq)
								j = aF - 13
							} else {
								br = int32(int64(E) | int64(F<<(uint(h)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(br)
								j = h + 3
							}
						} else {
							aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
							G = int32(int64(au) | int64(aG<<(uint(c)%32)))
							H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
							if 16-H < c {
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(G)
								aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aI = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
								bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
								aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
								bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
								*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
								aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
								aL = 16
								i = H + aK - aL
								I = int32(uint32(aG) >> (uint(aL-aK) % 32))
							} else {
								i = H + c
								I = G
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = i
							J = e + 65526
							if 10 <= i {
								aM = int32(int64(I) | int64(J<<(uint(i)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(aM)
								aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aO = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
								bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
								aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
								bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
								*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
								aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
								by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(by)
								j = aQ - 9
							} else {
								bz = int32(int64(I) | int64(J<<(uint(i)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = uint16(bz)
								j = i + 7
							}
						}
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = j
				}
				aR = 0
				if f == aR {
					aU = 138
					aV = 3
				} else {
					bA = base.B2i32(b == f)
					if b == f {
						aS = 6
					} else {
						aS = 7
					}
					if b == f {
						aT = 3
					} else {
						aT = 4
					}
					aU = aS
					aV = aT
				}
				aW = aV
				aX = aR
				aY = aU
				aZ = b
			}
			if l2 != t {
				q = aW
				e = aX
				r = aY
				s = aZ
				b = f
				t = P
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = d
	return
}
func Fn13456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cH, d, cI, cJ, cK, D, aE, aF, cL, cM, aG, cN, E, aH, cO int32
	var aI, cP, cQ, cR, cS, j, cT, cU, aJ, cV, cW, cX, aK, cY, cZ, c0 int32
	var F, c1, c2, c3, aL, c4, G, c5, c6, c7, c8, c9, da, H, I, aM int32
	var J, h, db, dc, i, dd, de, aN, df, g, dg, dh, c, di, x, K int32
	var dj, aO, k, l, dk, L, N, aP, aQ, aR, O, aS, aT, aU, aV, aW int32
	var P, f, dl, aX, dm, aY, dn, aZ, do, a0, dp, a1, dq, a2, dr, a3 int32
	var ds, a4, dt, a5, du, a6, dv, a7, dw, a8, dx, a9, dy, ba, dz, bb int32
	var dA, Q, bc, bd, be, y, z, bf, R, n, bg, bh, bi, bj, e, bk int32
	var bl, bm, dB, bn, dC, bo, dD, bp, dE, bq, dF, br, dG, bs, dH, bt int32
	var dI, bu, dJ, bv, dK, bw, dL, bx, dM, by, dN, bz, dO, bA, dP, bB int32
	var bC, dQ, A, S, bD, bE, B, T, r, U, V, bF, bG, bH, W, bI int32
	var bJ, bK, X, bL, bM, dR, Y, bN, bO, bP, bQ, Z, aa, bR, o, bS int32
	var bT, dS, bU, dT, bV, dU, bW, dV, ab, bX, bY, bZ, s, ac, b0, dW int32
	var b1, b2, ad, b3, b4, b5, ae, b6, b7, dX, af, b8, b9, ca, cb, ag int32
	var ah, cc, p, cd, ce, dY, cf, dZ, cg, d0, ch, d1, ai, ci, cj, ck int32
	var aj, ak, cl, d2, d3, cm, cn, co, al, d4, d5, d6, d7, d8, am, cp int32
	var d9, C, ea, cq, an, ao, ap, eb, ec, aq, t, cr, ar, as, at, au int32
	var cs, av, u, aw, ed, ax, ct, ee, ay, cu, cv, q, cw, cx, v, cy int32
	var az, ef, aA, cz, eg, cA, eh, aB, cB, ei, cC, cD, cE, cF, aC, aD int32
	var ej, cG, ek int32
	_ = c9
	w = 0
	cH = m.G0
	d = cH - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 15
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = b - 1
	cJ = Fn730(m, cI, 8904096, d)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D == 0 {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aE == 8 {
		goto n
	}
	E = D
	aH = aE
o:
	switch aH - 7 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		j = 0
	}
d:
	m.StepsLeft = b - 1
	cT = Fn13449(m, j, 8623476, 5, d+40)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(aJ-10) <= 4294967284 {
		goto r
	}
	m.StepsLeft = b - 1
	cW = Fn13449(m, j, 8395888, 6, d+36)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(aK-10) <= 4294967286 {
		goto s
	}
	m.StepsLeft = b - 1
	cZ = Fn13449(m, j, 8416080, 6, d+32)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(F-16) <= 4294967287 {
		goto t
	}
	m.StepsLeft = b - 1
	c2 = Fn13449(m, j, 8401298, 8, d+28)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 5 <= uint32(aL) {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(G == -15)|base.B2i32(G == 15)|base.B2i32(G == 31) == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	c6 = Fn13450(m, j, d+24, d+20)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	c9 = Fn739(m, l1, c8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(H-52))) = 8245
	*(*int32)(unsafe.Add(a, uint32(H-56))) = 8246
	I = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aM = 15
	if I < 0 {
		goto w
	}
	J = F + I - aM
x:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J
	h = H - 88
	m.StepsLeft = b - 1
	db = Fn13393(m, h, aJ, 8, J, aK, aL)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if db != 0 {
		goto y
	}
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if dg == 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if dh == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if c == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di != h {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch x - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		goto c
	default:
	}
	if x == 666 {
		goto f
	}
	if x != 42 {
		goto c
	}
f:
	if i == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch K - 1 {
	case 0:
		goto z
	case 1:
		goto c
	default:
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if d4 != 0 {
		goto c
	}
	if K != 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if d5 != d6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(g) < uint32(d7) {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	am = d8<<1 - 2
	cp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d9 = 0
	*(*uint16)(unsafe.Add(a, uint32(am+cp))) = uint16(d9)
	if am != 0 {
		goto B
	}
C:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = C
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = ea
D:
	ao = an
	ap = i + (g - an)
h:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	m.StepsLeft = b - 1
	Fn13396(m, c)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 3 <= uint32(aq) {
		goto E
	}
	aD = aq
F:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ej = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cG = ej + aD
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cG
c:
	m.StepsLeft = b - 1
	Fn4986(m, i)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	j = 10715036
	goto d
n:
	aF = 0
	m.StepsLeft = b - 1
	Fn24281(m, aF, 8192, 8789574, aF)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[28]))
	if cM != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	E = aG
	aH = cN
	goto o
q:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	cP = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+56))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	j = cR
	goto d
p:
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	j = cO
	goto d
r:
	m.StepsLeft = b - 1
	Fn4529(m, 8928241, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4529(m, 8928297, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4529(m, 8943375, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn4529(m, 8822638, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn700(m, 1, 8886578, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
w:
	J = I - F + aM
	goto x
y:
	m.StepsLeft = b - 1
	Fn4986(m, i)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, l1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = b - 1
	Fn24281(m, aN, 2, 8421960, aN)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(cq) <= uint32(g) {
		an = cq
		goto D
	}
	ao = g
	ap = i
	goto h
z:
	if x != 42 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if dj != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+48))
	k = aO & 65535
	l = int32(uint32(aO) >> 16)
	if g == 1 {
		goto G
	}
	if i != 0 {
		goto H
	}
	co = 1
I:
	al = co
i:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = al
	goto g
G:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	L = k + dk
	if 65520 < uint32(L) {
		goto J
	}
	N = L
K:
	aP = N + l
	aQ = aP << 16
	if 65520 < uint32(aP) {
		goto L
	}
	aR = aQ
M:
	al = aR | N
	goto i
J:
	N = L - 65521
	goto K
L:
	aR = aQ + 983040
	goto M
H:
	if 16 <= uint32(g) {
		goto N
	}
	if g == 0 {
		s = k
		ac = l
		goto j
	}
	bG = g & 3
	if bG == 0 {
		goto O
	}
	bH = g
	W = i
	bI = k
	bJ = l
	bK = bG
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	bL = W + X
	bM = bH - X
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = bI + dR
	bN = Y + bJ
	bO = bK - X
	if bO != 0 {
		bH = bM
		W = bL
		bI = Y
		bJ = bN
		bK = bO
		goto P
	}
	bP = bM
	bQ = bL
	Z = Y
	aa = bN
Q:
	if uint32(g) < 4 {
		s = Z
		ac = aa
		goto j
	}
	bR = bP
	o = bQ
	bS = Z
	bT = aa
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bU = bS + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bV = bU + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	bW = bV + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	ab = bW + dV
	bX = ab + (bW + (bV + (bU + bT)))
	bY = 4
	bZ = bR - bY
	if bZ != 0 {
		bR = bZ
		o = o + bY
		bS = ab
		bT = bX
		goto R
	}
	s = ab
	ac = bX
j:
	b0 = 65521
	dW = base.I32_rem_u_s(ac, b0)
	if 65520 < uint32(s) {
		goto S
	}
	b1 = s
T:
	al = dW<<16 | b1
	goto i
k:
	co = cn<<16 | cm
	goto I
e:
	cl = 65521
	d2 = base.I32_rem_u_s(ak, cl)
	d3 = base.I32_rem_u_s(aj, cl)
	cm = d3
	cn = d2
	goto k
l:
	if uint32(r) < 4 {
		aj = ag
		ak = ah
		goto e
	}
	cc = ca
	p = cb
	cd = ag
	ce = ah
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cf = cd + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	cg = cf + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	ch = cg + d0
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	ai = ch + d1
	ci = ai + (ch + (cg + (cf + ce)))
	cj = 4
	ck = cc - cj
	if ck != 0 {
		cc = ck
		p = p + cj
		cd = ai
		ce = ci
		goto U
	}
	aj = ai
	ak = ci
	goto e
V:
	b2 = r
	ad = T
	b3 = U
	b4 = V
	b5 = bF
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	b6 = ad + ae
	b7 = b2 - ae
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = b3 + dX
	b8 = af + b4
	b9 = b5 - ae
	if b9 != 0 {
		b2 = b7
		ad = b6
		b3 = af
		b4 = b8
		b5 = b9
		goto W
	}
	ca = b7
	cb = b6
	ag = af
	ah = b8
	goto l
N:
	if 5552 <= uint32(g) {
		goto X
	}
	bg = i
	bh = g
	bi = k
	bj = l
Y:
	e = bg
	bk = bh
	bl = bi
	bm = bj
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bn = bl + dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bo = bn + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bp = bo + dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bq = bp + dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	br = bq + dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bs = br + dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bt = bs + dH
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bu = bt + dI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bv = bu + dJ
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bw = bv + dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bx = bw + dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	by = bx + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bz = by + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bA = bz + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bB = bA + dP
	bC = 15
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+bC))))
	A = bB + dQ
	S = bn + bm + bo + bp + bq + br + bs + bt + bu + bv + bw + bx + by + bz + bA + bB + A
	bD = 16
	bE = e + bD
	B = bk - bD
	if uint32(bC) < uint32(B) {
		e = bE
		bk = B
		bl = A
		bm = S
		goto Z
	}
	if B == 0 {
		aj = A
		ak = S
		goto e
	}
	T = bE
	r = B
	U = A
	V = S
aa:
	bF = r & 3
	if bF != 0 {
		goto V
	}
	ca = r
	cb = T
	ag = U
	ah = V
	goto l
X:
	O = i
	aS = g
	aT = k
	aU = l
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = aT
	aW = aU
	P = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = O + P
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aX = aV + dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aY = aX + dm
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	aZ = aY + dn
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	a0 = aZ + do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	a1 = a0 + dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	a2 = a1 + dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	a3 = a2 + dr
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	a4 = a3 + ds
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	a5 = a4 + dt
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	a6 = a5 + du
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	a7 = a6 + dv
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	a8 = a7 + dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	a9 = a8 + dx
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	ba = a9 + dy
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	bb = ba + dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f+15))))
	Q = bb + dA
	bc = aX + aW + aY + aZ + a0 + a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + ba + bb + Q
	bd = P + 16
	if bd != 5552 {
		aV = Q
		aW = bc
		P = bd
		goto ac
	}
	be = 65521
	y = base.I32_rem_u_s(bc, be)
	z = base.I32_rem_u_s(Q, be)
	bf = 5552
	R = O + bf
	n = aS - bf
	if 5551 < uint32(n) {
		O = R
		aS = n
		aT = z
		aU = y
		goto ab
	}
	if n == 0 {
		cm = z
		cn = y
		goto k
	}
	if uint32(n) < 16 {
		T = R
		r = n
		U = z
		V = y
		goto aa
	}
	bg = R
	bh = n
	bi = z
	bj = y
	goto Y
O:
	bP = g
	bQ = i
	Z = k
	aa = l
	goto Q
S:
	b1 = s - b0
	goto T
A:
	ao = g
	ap = i
	goto h
B:
	base.MemoryFill(m, cp, int32(0), am)
	goto C
E:
	t = aq
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	as = *(*int32)(unsafe.Add(a, uint32(c)+64))
	at = *(*int32)(unsafe.Add(a, uint32(c)+68))
	au = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = *(*int32)(unsafe.Add(a, uint32(c)+88))
	u = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if t&1 != 0 {
		goto ae
	}
	ay = u
	cu = cr
	cv = t - 2
af:
	if t != 3 {
		goto ag
	}
	cE = ay
ah:
	cF = 2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cE
	m.StepsLeft = b - 1
	Fn13396(m, c)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(cF) < uint32(aC) {
		t = aC
		goto ad
	}
	aD = aC
	goto F
ae:
	aw = 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(u+cs+2))))
	ax = int32(int64(ed)^int64(cr<<(uint(av)%32))) & au
	ct = at + ax<<(uint(aw)%32)
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	*(*uint16)(unsafe.Add(a, uint32(as+u&ar<<(uint(aw)%32)))) = uint16(ee)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ax
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(u)
	ay = u + aw
	cu = ax
	cv = t - 3
	goto af
ag:
	q = ay
	cw = cu
	cx = cv
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 1
	cy = q + cs
	az = 2
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(cy+az))))
	aA = int32(int64(ef)^int64(cw<<(uint(av)%32))) & au
	cz = at + aA<<(uint(v)%32)
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	*(*uint16)(unsafe.Add(a, uint32(as+q&ar<<(uint(v)%32)))) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aA
	*(*uint16)(unsafe.Add(a, uint32(cz))) = uint16(q)
	cA = q + v
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cy+3))))
	aB = int32(int64(eh)^int64(aA<<(uint(av)%32))) & au
	cB = at + aB<<(uint(v)%32)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	*(*uint16)(unsafe.Add(a, uint32(as+ar&cA<<(uint(v)%32)))) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(cA)
	cC = q + az
	cD = cx - az
	if cD != 0 {
		q = cC
		cw = aB
		cx = cD
		goto ai
	}
	cE = cC
	goto ah
}
func Fn13709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var k, bk, bl, V, bm, W, g, bn, bo, r, s, X, Y, Z, t, aa int32
	var ab, u, v, ac, ad, ae, w, af, ag, x, y, ah, ai, aj, z, ak int32
	var al, A, B, am, an, ao, C, ap, aq, D, E, ar, as, at, F, au int32
	var av, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ax, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ay, az, aA int32
	var f, b5, b6, b7, b8, b9, ca, cb, cc, cd, aB, ce, aC, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, aD, cp, aE, aF, aG, aH, G, aI, H int32
	var I, J, l, aJ, K, L, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aK, cA, aL, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aM, aN, cK, aO int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, aP, h, c3, aQ, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, aR, dn, aS, do, aT, N, aU int32
	var O, P, aV, dp, aW, n, dq, Q, aX, aY, dr, R, o, ds, dt, d int32
	var S, p, du, dv, dw, dx, aZ, dy, dz, T, dA, dB, dC, i, dD, dE int32
	var U, dF, dG, dH, dI, dJ, a0, dK, e, a1, a2, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a3 int32
	var q, a4, j, d5, d6, d7 int32
	var d8, d9 int64
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch a5 - 1 {
	case 0:
		goto s
	default:
	case 2, 3:
		goto t
	case 4:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 10:
		goto x
	case 13:
		goto y
	}
d:
	q = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if a4 != 0 {
		c = a4
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if j == l2 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if d5 != 1 {
		q = j
		goto n
	}
	m.StepsLeft = b - 1
	d6 = Fn13712(m, l0, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		q = j
		goto n
	}
z:
	m.StepsLeft = b
	return -1
m:
	m.StepsLeft = b
	return 0
o:
	if a3 != 0 {
		goto z
	}
	goto d
g:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, d0, d1)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	a3 = d3
	goto o
b:
	m.StepsLeft = b
	return -1
A:
	m.StepsLeft = b - 1
	dY = Fn13712(m, l0, c)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto d
	}
	goto b
u:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, dL, 9014220, 1)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, dP, dQ)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, dU, 8925915, 1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		goto b
	}
	goto d
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a2 != 0 {
		c = a2
		goto i
	}
	goto d
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, bZ, 8925605, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b3 = Fn13711(m, l0, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto b
	}
	ay = c + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	if f == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	b5 = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, az, 9035034, 1)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b7 == 0 {
		goto D
	}
	cd = *(*int32)(unsafe.Add(a, _consts[62]))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aB == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ce = Fn13602(m, aB, cd)
	a = m.M
	b = m.StepsLeft
	aC = ce
F:
	if aC != 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, _consts[63]))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aD == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	cp = Fn13602(m, aD, co)
	a = m.M
	b = m.StepsLeft
	aE = cp
I:
	if aE != 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, _consts[64]))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aK == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cA = Fn13602(m, aK, cz)
	a = m.M
	b = m.StepsLeft
	aL = cA
L:
	if aL != 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if aO == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, aO)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, cQ, 8927040, 1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, cU, cV)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX != 0 {
		goto b
	}
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, cZ, 9023701, 2)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		goto b
	}
	aP = f + 12
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h != 0 {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, dh, 9025824, 1)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		ay = f + 24
		goto B
	}
	goto b
w:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, bN, 8980885, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto Q
	}
R:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, bV, 8924959, 3)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto d
	}
	goto b
v:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, bs, 8909068, 2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bB, 9035034, 1)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw != 0 {
		goto S
	}
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, bJ, 8925157, 1)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto d
	}
	goto b
t:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bj == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bk != 1 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, _consts[65]))
	V = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if V == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bm = Fn13602(m, V, bl)
	a = m.M
	b = m.StepsLeft
	W = bm
V:
	if W == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	bn = Fn24556(m, g)
	a = m.M
	b = m.StepsLeft
	switch bn - 3 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	}
e:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	bq = Fn13710(m, l0, bp, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	a3 = bq
	goto o
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, a6, 9031953, 10)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, bf, 8925157, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = b
	return 0
U:
	W = 0
	goto V
X:
	D = g
	E = 8705815
	ar = 6
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if as == at {
		goto ad
	}
	av = as - at
ae:
	if av == 0 {
		goto g
	}
	goto e
ab:
	A = g
	B = 8422399
	am = 10
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == ao {
		goto ag
	}
	aq = an - ao
ah:
	if aq != 0 {
		goto e
	}
	goto g
aa:
	x = g
	y = 8506047
	ah = 9
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ai == aj {
		goto aj
	}
	al = ai - aj
ak:
	if al == 0 {
		goto g
	}
	goto e
Z:
	d8 = *(*int64)(unsafe.Add(a, uint32(g)))
	if d8 == 28258971087630190 {
		goto g
	}
	goto e
Y:
	r = g
	s = 8435564
	X = 7
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Y == Z {
		goto am
	}
	ab = Y - Z
an:
	if ab == 0 {
		goto g
	}
	u = g
	v = 8700483
	ac = 7
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ad == ae {
		goto ap
	}
	ag = ad - ae
aq:
	if ag == 0 {
		goto g
	}
	goto e
W:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo == 7368056 {
		goto g
	}
	goto e
am:
	t = 1
	aa = X - t
	if aa != 0 {
		r = r + t
		s = s + t
		X = aa
		goto al
	}
	ab = 0
	goto an
ap:
	w = 1
	af = ac - w
	if af != 0 {
		u = u + w
		v = v + w
		ac = af
		goto ao
	}
	ag = 0
	goto aq
aj:
	z = 1
	ak = ah - z
	if ak != 0 {
		x = x + z
		y = y + z
		ah = ak
		goto ai
	}
	al = 0
	goto ak
ag:
	C = 1
	ap = am - C
	if ap != 0 {
		A = A + C
		B = B + C
		am = ap
		goto af
	}
	aq = 0
	goto ah
ad:
	F = 1
	au = ar - F
	if au != 0 {
		D = D + F
		E = E + F
		ar = au
		goto ac
	}
	av = 0
	goto ae
S:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, bF, aw)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto b
	}
	goto T
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, bR, ax)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto b
	}
	goto R
C:
	m.StepsLeft = b - 1
	dl = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, az, 8925157, 1)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = *(*int32)(unsafe.Add(a, _consts[65]))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aS == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	do = Fn13602(m, aS, dn)
	a = m.M
	b = m.StepsLeft
	aT = do
as:
	if aT == 0 {
		o = aR
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = 8675834
	if N == aU {
		goto at
	}
	if N == 0 {
		goto au
	}
	O = N
	P = aU
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aV != dp {
		goto aw
	}
	aW = 1
	if aV != 0 {
		O = O + aW
		P = P + aW
		goto av
	}
	n = 1
j:
	if n == 0 {
		o = aR
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 0
	aX = *(*int32)(unsafe.Add(a, uint32(dq)+60))
	if aX == Q {
		R = Q
		goto q
	}
	m.StepsLeft = b - 1
	aY = Fn4630(m, aX, base.I32_rotl(c, int32(29)))
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		R = Q
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = dr
q:
	o = R
p:
	if o == 0 {
		goto A
	}
	ds = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	dt = Fn13603(m, c, ds)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	S = Fn24556(m, d)
	a = m.M
	b = m.StepsLeft
	switch S - 2 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	default:
	}
f:
	e = 0
c:
	a1 = e
aE:
	if a1 == 0 {
		c = o
		goto i
	}
	goto d
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, b8, b9)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto h
	}
	goto b
E:
	aC = 0
	goto F
G:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, cf, 8926415, 4)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, cj, ck)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto h
	}
	goto b
H:
	aE = 0
	goto I
J:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(G == 0)|base.B2i32(G != aI) != 0 {
		K = G
		L = aI
		goto r
	}
	H = aH + 1
	I = 8491488
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l == 0 {
		K = l
		L = J
		goto r
	}
	aJ = 1
	if l == J {
		H = H + aJ
		I = I + aJ
		goto aF
	}
	K = l
	L = J
r:
	if K-L == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cs = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aF, 8926185, 6)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, cu, cv)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto h
	}
	goto b
aG:
	m.StepsLeft = b - 1
	cq = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aF, 8491487, 5)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto h
	}
	goto b
K:
	aL = 0
	goto L
M:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, cB, 8926461, 6)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, cF, cG)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		goto h
	}
	goto b
N:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	cM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, cL)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto h
	}
	goto b
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch c3 - 3 {
	case 0:
		goto aH
	default:
	case 2:
		goto aI
	}
k:
	aP = h + 24
	goto O
aI:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c6, 9014220, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	db = Fn13710(m, l0, da, 1)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, dd, 8925915, 1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df != 0 {
		goto b
	}
	goto k
aH:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aQ == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	c4 = Fn13710(m, l0, aQ, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto k
	}
	goto b
ar:
	aT = 0
	goto as
at:
	n = 1
	goto j
au:
	n = 0
	goto j
aw:
	n = 0
	goto j
l:
	a1 = 1
	goto aE
aJ:
	a0 = 1
	m.StepsLeft = b - 1
	dK = Fn24543(m, d, 8606776, S+a0)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		e = a0
		goto c
	}
	goto f
aC:
	d9 = *(*int64)(unsafe.Add(a, uint32(d)))
	if d9 == 28268948331128674 {
		goto l
	}
	goto f
aD:
	m.StepsLeft = b - 1
	dJ = Fn24543(m, d, 8437186, 9)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto l
	}
	goto f
aB:
	m.StepsLeft = b - 1
	dI = Fn24543(m, d, 8734986, 7)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto aJ
	}
	goto l
aA:
	i = 1
	m.StepsLeft = b - 1
	dD = Fn24543(m, d, 8787945, 6)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	dE = Fn24543(m, d, 8423596, 6)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		e = i
		goto c
	}
	U = S + 1
	m.StepsLeft = b - 1
	dF = Fn24543(m, d, 8631245, U)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	dG = Fn24543(m, d, 8700523, U)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		e = i
		goto c
	}
	m.StepsLeft = b - 1
	dH = Fn24543(m, d, 8616076, U)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		goto f
	}
	e = i
	goto c
ay:
	T = 1
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if dA == 7106403 {
		e = T
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if dB == 6778217 {
		e = T
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if dC != 7496311 {
		goto f
	}
	e = T
	goto c
ax:
	aZ = 1
	m.StepsLeft = b - 1
	dy = Fn24543(m, d, 8556041, 3)
	a = m.M
	b = m.StepsLeft
	if dy == 0 {
		e = aZ
		goto c
	}
	m.StepsLeft = b - 1
	dz = Fn24543(m, d, 8540571, 3)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto f
	}
	e = aZ
	goto c
az:
	p = 1
	m.StepsLeft = b - 1
	du = Fn24543(m, d, 8819044, 5)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	dv = Fn24543(m, d, 8683310, 5)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	dw = Fn24543(m, d, 8629114, 5)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	dx = Fn24543(m, d, 8811263, 5)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		goto f
	}
	e = p
	goto c
}
func Fn16059(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var g, h, a, b, i, c, j, k, t, d, l, n, o, p, q, r int32
	var f, s, u int32
	if uint32(l1) <= 40703 {
		goto d
	}
	if uint32(l1) <= 153087 {
		goto e
	}
	if uint32(l1) < 153248 {
		goto f
	}
	if uint32(l1-154624) < 320 {
		goto g
	}
	if l1&-32 == 158464 {
		goto h
	}
	g = l1 & -128
	if g == 158976 {
		goto i
	}
	if uint32(l1-159488) < 192 {
		goto j
	}
	h = l1 & -16
	if h == 160000 {
		goto k
	}
	if h == 165632 {
		goto l
	}
	if uint32(l1-166144) < 496 {
		goto m
	}
	if uint32(l1-167168) < 192 {
		goto n
	}
	if uint32(l1-170240) < 80 {
		goto o
	}
	if g == 171008 {
		goto p
	}
	if 447 < uint32(l1-172288) {
		goto b
	}
	a = 22936000
	b = -43072
a:
	i = b + (a + int32(uint32(l1)>>2)&1073741820)
	if i != 0 {
		c = i
		goto c
	}
b:
	return -1
c:
	j = int32(1) << (uint(l1&15) % 32)
	k = int32(*(*uint16)(unsafe.Add(e, uint32(c)+2)))
	if j&k == 0 {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(e, uint32(c))))
	d = 1
	l = k & (j - d)
	n = int32(uint32(l)>>(uint(d)%32))&5461 + l&21845
	o = 2
	p = int32(uint32(n)>>(uint(o)%32))&4915 + n&13107
	q = 1799
	r = int32(uint32(p)>>4)&q + p&q
	f = 8
	s = int32(*(*uint16)(unsafe.Add(e, uint32(t<<(uint(d)%32)+(r&15+int32(uint32(r)>>(uint(f)%32)))<<(uint(d)%32))+uint32(_consts[67]))))
	u = s<<(uint(f)%32) | int32(uint32(s)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(e, uint32(l0))) = uint16(u)
	return o
l:
	c = 22935748
	goto c
d:
	if uint32(l1) <= 26879 {
		goto q
	}
	if uint32(l1) < 27248 {
		goto r
	}
	if l1&65024 == 27648 {
		goto s
	}
	if uint32(l1-28672) < 1216 {
		goto t
	}
	if uint32(l1-30208) < 752 {
		goto u
	}
	if uint32(l1-31232) < 1136 {
		goto v
	}
	if l1&65280 == 33280 {
		goto w
	}
	if uint32(l1-34048) < 272 {
		goto x
	}
	if uint32(l1-34816) < 160 {
		goto y
	}
	if uint32(l1-35584) < 144 {
		goto z
	}
	if uint32(l1-36352) < 464 {
		goto A
	}
	if uint32(l1-37120) < 768 {
		goto B
	}
	if 752 <= uint32(l1-38656) {
		goto b
	}
	a = 22934784
	b = -9664
	goto a
q:
	if uint32(l1-13568) < 96 {
		goto C
	}
	if uint32(l1-15360) < 736 {
		goto D
	}
	if l1&32640 == 16384 {
		goto E
	}
	if uint32(l1-16896) < 176 {
		goto F
	}
	if uint32(l1-19200) < 400 {
		goto G
	}
	if uint32(l1-19968) < 944 {
		goto H
	}
	if uint32(l1-21248) < 320 {
		goto I
	}
	if uint32(l1-22272) < 480 {
		goto J
	}
	if uint32(l1-23040) < 1488 {
		goto K
	}
	if uint32(l1-24832) < 48 {
		goto L
	}
	if uint32(l1-25856) < 144 {
		goto M
	}
	if 112 <= uint32(l1-26368) {
		goto b
	}
	a = 22933184
	b = -6592
	goto a
C:
	a = 22931888
	b = -3392
	goto a
D:
	a = 22931920
	b = -3840
	goto a
E:
	a = 22932112
	b = -4096
	goto a
F:
	a = 22932144
	b = -4224
	goto a
G:
	a = 22932192
	b = -4800
	goto a
H:
	a = 22932304
	b = -4992
	goto a
I:
	a = 22932544
	b = -5312
	goto a
J:
	a = 22932624
	b = -5568
	goto a
K:
	a = 22932752
	b = -5760
	goto a
L:
	a = 22933124
	b = -6208
	goto a
M:
	a = 22933136
	b = -6464
	goto a
r:
	a = 22933216
	b = -6720
	goto a
s:
	a = 22933312
	b = -6912
	goto a
t:
	a = 22933440
	b = -7168
	goto a
u:
	a = 22933744
	b = -7552
	goto a
v:
	a = 22933936
	b = -7808
	goto a
w:
	a = 22934224
	b = -8320
	goto a
x:
	a = 22934288
	b = -8512
	goto a
y:
	a = 22934368
	b = -8704
	goto a
z:
	a = 22934416
	b = -8896
	goto a
A:
	a = 22934464
	b = -9088
	goto a
B:
	a = 22934592
	b = -9280
	goto a
e:
	if uint32(l1) < 40880 {
		goto N
	}
	if l1&262080 == 136192 {
		goto O
	}
	if uint32(l1-137472) < 144 {
		goto P
	}
	if uint32(l1-138496) < 192 {
		goto Q
	}
	if l1&262016 == 139264 {
		goto R
	}
	if l1&262112 == 141056 {
		goto S
	}
	if l1&261632 == 143872 {
		goto T
	}
	if uint32(l1-146432) < 112 {
		goto U
	}
	if uint32(l1-147712) < 80 {
		goto V
	}
	if l1&262128 == 148736 {
		goto W
	}
	if uint32(l1-149760) < 288 {
		goto X
	}
	if 208 <= uint32(l1-151808) {
		goto b
	}
	a = 22935456
	b = -37952
	goto a
N:
	a = 22934976
	b = -10176
	goto a
O:
	a = 22935024
	b = -34048
	goto a
P:
	a = 22935040
	b = -34368
	goto a
Q:
	a = 22935088
	b = -34624
	goto a
R:
	a = 22935136
	b = -34816
	goto a
S:
	a = 22935168
	b = -35264
	goto a
T:
	a = 22935184
	b = -35968
	goto a
U:
	a = 22935312
	b = -36608
	goto a
V:
	a = 22935344
	b = -36928
	goto a
W:
	c = 22935364
	goto c
X:
	a = 22935376
	b = -37440
	goto a
f:
	a = 22935520
	b = -38272
	goto a
g:
	a = 22935568
	b = -38656
	goto a
h:
	a = 22935648
	b = -39616
	goto a
i:
	a = 22935664
	b = -39744
	goto a
j:
	a = 22935696
	b = -39872
	goto a
k:
	c = 22935744
	goto c
m:
	a = 22935760
	b = -41536
	goto a
n:
	a = 22935888
	b = -41792
	goto a
o:
	a = 22935936
	b = -42560
	goto a
p:
	a = 22935968
	b = -42752
	goto a
}
func Fn16284(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aw, Z, ax, aa, ay, O, P, Q, R, az, bE, bF, n, o, p float64
	var q, aA, ab, ac, ad, ae, bG, S, af, ag, ah, ai, bH, T, aB, aC float64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ float64
	var bI, j, aR, U, bJ, r, c, d, aj, bK, aS, aT, aU, k, ak, bL int32
	var aV, aW, aX, l, bM, aY, aZ, bN, bO, bP, v, a0, a1, bQ, bR, bS int32
	var w, al, f, g, bT, a2, a3, bU, bV, bW, x, a4, a5, bX, bY, bZ int32
	var y, a6, a7, b0, b1, b2, z, a8, a9, b3, b4, b5, A, ba, bb, b6 int32
	var b7, b8, B, bc, bd, b9, ca, cb, C, be, bf, cc, cd, ce, s, D int32
	var E, F, G, H, V, bg, bh, am, bi, I, W, bj, bk, an, bl, J int32
	var X, bm, bn, ao, bo, K, bp, bq, ap, br, bs, bt, bu, L, aq, ar int32
	var bv, bw, bx, cf, e, t, as, by, bz, cg, ch, ci, h, at, bA, u int32
	var au, bB, bC, cj, ck, cl, i, av, bD, N int32
	Y = float64(0)
	bI = m.G0
	j = bI - 128
	m.G0 = j
	aR = 10175
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	switch U {
	case 0, 3:
		r = aR
		goto m
	case 1, 2:
		goto o
	case 4, 5:
		goto p
	default:
	}
	if U == 22 {
		r = aR
		goto m
	}
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
	r = bJ
m:
	c = base.I32_trunc_sat_f64_s(l2)
	d = base.I32_trunc_sat_f64_s(l1)
	if U != 21 {
		goto q
	}
	al = 1
	f = c - al
	g = d - al
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if bT == al {
		goto r
	}
	if l4 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	b8 = Fn16279(m, l0, d, c, l3)
	a = m.M
	b = m.StepsLeft
	B = b8
a:
	if l4 != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	cb = Fn16279(m, l0, g, c, l3)
	a = m.M
	b = m.StepsLeft
	C = cb
b:
	if l4 != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	ce = Fn16279(m, l0, d, f, l3)
	a = m.M
	b = m.StepsLeft
	s = ce
c:
	D = B
	E = s
	F = C
	G = s
y:
	H = 127
	aw = float64(1)
	Z = base.F64_sub(l1, base.F64_convert_i32_s(d))
	ax = base.F64_sub(aw, Z)
	aa = base.F64_sub(l2, base.F64_convert_i32_s(c))
	ay = base.F64_sub(aw, aa)
	O = base.F64_mul(ax, ay)
	V = 24
	P = base.F64_mul(Z, ay)
	Q = base.F64_mul(Z, aa)
	R = base.F64_mul(ax, aa)
	bg = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(int32(uint32(G)>>(uint(V)%32))&H)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(int32(uint32(E)>>(uint(V)%32))&H)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(int32(uint32(D)>>(uint(V)%32))&H)), base.F64_mul(R, base.F64_convert_i32_u(int32(uint32(F)>>(uint(V)%32))&H))))))
	bh = 0
	if bh < bg {
		goto z
	}
	am = bh
A:
	if 127 <= am {
		goto B
	}
	bi = am
C:
	I = 255
	W = 16
	bj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(int32(uint32(G)>>(uint(W)%32))&I)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(int32(uint32(E)>>(uint(W)%32))&I)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(int32(uint32(D)>>(uint(W)%32))&I)), base.F64_mul(R, base.F64_convert_i32_u(int32(uint32(F)>>(uint(W)%32))&I))))))
	bk = 0
	if bk < bj {
		goto D
	}
	an = bk
E:
	if 255 <= an {
		goto F
	}
	bl = an
G:
	J = 255
	X = 8
	bm = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(int32(uint32(G)>>(uint(X)%32))&J)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(int32(uint32(E)>>(uint(X)%32))&J)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(int32(uint32(D)>>(uint(X)%32))&J)), base.F64_mul(R, base.F64_convert_i32_u(int32(uint32(F)>>(uint(X)%32))&J))))))
	bn = 0
	if bn < bm {
		goto H
	}
	ao = bn
I:
	if 255 <= ao {
		goto J
	}
	bo = ao
K:
	K = 255
	bp = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, base.F64_convert_i32_u(G&K)), base.F64_add(base.F64_mul(P, base.F64_convert_i32_u(E&K)), base.F64_add(base.F64_mul(Q, base.F64_convert_i32_u(D&K)), base.F64_mul(R, base.F64_convert_i32_u(F&K))))))
	bq = 0
	if bq < bp {
		goto L
	}
	ap = bq
M:
	if 255 <= ap {
		goto N
	}
	br = ap
O:
	N = bi<<24 | bl<<16 | bo<<8 | br
d:
	m.G0 = j + 128
	m.StepsLeft = b
	return N
p:
	r = 10176
	goto m
P:
	if r == 0 {
		N = -1
		goto d
	}
	bs = 1
	bt = c - bs
	bu = d - bs
	L = -1
	aq = j
	ar = j + 32
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 3 {
		goto R
	}
	bw = 3
	bx = d + bw
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	n = float64(0)
	e = bt
	o = Y
	p = Y
	q = Y
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < c+bw {
		goto T
	}
	aF = float64(0)
	if base.F64_lt(p, aF) != 0 {
		goto U
	}
	aG = p
V:
	if base.F64_gt(p, float64(255)) != 0 {
		goto W
	}
	aH = base.F64_add(aG, float64(0.5))
X:
	aI = float64(0)
	if base.F64_lt(n, aI) != 0 {
		goto Y
	}
	aJ = n
Z:
	if base.F64_gt(n, float64(255)) != 0 {
		goto aa
	}
	aK = base.F64_add(aJ, float64(0.5))
ab:
	aL = float64(0)
	if base.F64_lt(q, aL) != 0 {
		goto ac
	}
	aM = q
ad:
	if base.F64_gt(q, float64(127)) != 0 {
		goto ae
	}
	aN = base.F64_add(aM, float64(0.5))
af:
	aO = float64(0)
	if base.F64_lt(o, aO) != 0 {
		goto ag
	}
	aP = o
ah:
	if base.F64_gt(o, float64(255)) != 0 {
		goto ai
	}
	aQ = base.F64_add(aP, float64(0.5))
aj:
	N = base.I32_trunc_sat_f64_s(aH) + base.I32_trunc_sat_f64_s(aK)<<8 + base.I32_trunc_sat_f64_s(aN)<<24 + base.I32_trunc_sat_f64_s(aQ)<<16
	goto d
q:
	if U != 16 {
		goto P
	}
	aj = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(l2, float64(0.5))))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = bK - 1
	if aj < aS {
		goto ak
	}
	aT = aS
al:
	aU = 0
	if aU <= aj {
		goto am
	}
	k = aU
an:
	ak = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(l1, float64(0.5))))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = bL - 1
	if ak < aV {
		goto ao
	}
	aW = aV
ap:
	aX = 0
	if aX <= ak {
		goto aq
	}
	l = aX
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if bM == 1 {
		goto as
	}
	if l4 != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	bS = Fn16279(m, l0, l, k, l3)
	a = m.M
	b = m.StepsLeft
	w = bS
e:
	N = w
	goto d
ak:
	aT = aj
	goto al
am:
	k = aT
	goto an
ao:
	aW = ak
	goto ap
aq:
	l = aW
	goto ar
as:
	if l4 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	bP = Fn16277(m, l0, l, k, l3)
	a = m.M
	b = m.StepsLeft
	v = bP
f:
	N = v
	goto d
av:
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < aY {
		v = l3
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if k < aZ {
		v = l3
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bN+aY <= l {
		v = l3
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bO+aZ <= k {
		v = l3
		goto f
	}
	goto aw
at:
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < a0 {
		w = l3
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if k < a1 {
		w = l3
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bQ+a0 <= l {
		w = l3
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bR+a1 <= k {
		w = l3
		goto e
	}
	goto au
r:
	if l4 != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	bW = Fn16277(m, l0, d, c, l3)
	a = m.M
	b = m.StepsLeft
	x = bW
g:
	if l4 != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	bZ = Fn16277(m, l0, g, c, l3)
	a = m.M
	b = m.StepsLeft
	y = bZ
h:
	if l4 != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	b2 = Fn16277(m, l0, d, f, l3)
	a = m.M
	b = m.StepsLeft
	z = b2
i:
	if l4 != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	b5 = Fn16277(m, l0, g, f, l3)
	a = m.M
	b = m.StepsLeft
	A = b5
j:
	D = x
	E = z
	F = y
	G = A
	goto y
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < a2 {
		x = l3
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < a3 {
		x = l3
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bU+a2 <= d {
		x = l3
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bV+a3 <= c {
		x = l3
		goto g
	}
	goto ay
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < a4 {
		y = l3
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < a5 {
		y = l3
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bX+a4 <= g {
		y = l3
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bY+a5 <= c {
		y = l3
		goto h
	}
	goto aA
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < a6 {
		z = l3
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f < a7 {
		z = l3
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b0+a6 <= d {
		z = l3
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b1+a7 <= f {
		z = l3
		goto i
	}
	goto aC
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < a8 {
		A = l3
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f < a9 {
		A = l3
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b3+a8 <= g {
		A = l3
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b4+a9 <= f {
		A = l3
		goto j
	}
	goto aE
s:
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < ba {
		B = l3
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < bb {
		B = l3
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b6+ba <= d {
		B = l3
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if b7+bb <= c {
		B = l3
		goto a
	}
	goto t
u:
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < bc {
		C = l3
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if c < bd {
		C = l3
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b9+bc <= g {
		C = l3
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ca+bd <= c {
		C = l3
		goto b
	}
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < be {
		s = l3
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f < bf {
		s = l3
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cc+be <= d {
		s = l3
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if cd+bf <= f {
		s = l3
		goto c
	}
	goto x
z:
	am = bg
	goto A
B:
	bi = H
	goto C
D:
	an = bj
	goto E
F:
	bl = I
	goto G
H:
	ao = bm
	goto I
J:
	bo = J
	goto K
L:
	ap = bp
	goto M
N:
	br = K
	goto O
R:
	az = float64(1)
	m.StepsLeft = b - 1
	bE = m.T0[r].(func(*base.Module, float64, float64) float64)(m, base.F64_sub(base.F64_convert_i32_s(L+d), l1), az)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(ar))) = bE
	m.StepsLeft = b - 1
	bF = m.T0[r].(func(*base.Module, float64, float64) float64)(m, base.F64_sub(base.F64_convert_i32_s(L+c), l2), az)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(aq))) = bF
	bv = 8
	L = L + 1
	aq = aq + bv
	ar = ar + bv
	goto Q
T:
	aA = *(*float64)(unsafe.Add(a, uint32(j+(e-bt)<<3)))
	if cf != 0 {
		goto aF
	}
	af = n
	u = bu
	au = j + 32
	ag = o
	ah = p
	ai = q
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx <= u {
		aB = af
		aC = ag
		aD = ah
		aE = ai
		goto n
	}
	bH = *(*float64)(unsafe.Add(a, uint32(au)))
	T = base.F64_mul(aA, bH)
	if l4 != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	cl = Fn16279(m, l0, u, e, l3)
	a = m.M
	b = m.StepsLeft
	i = cl
k:
	av = 255
	bD = 8
	af = base.F64_add(af, base.F64_mul(T, base.F64_convert_i32_u(int32(uint32(i)>>(uint(bD)%32))&av)))
	u = u + 1
	au = au + bD
	ag = base.F64_add(ag, base.F64_mul(T, base.F64_convert_i32_u(int32(uint32(i)>>16)&av)))
	ah = base.F64_add(ah, base.F64_mul(T, base.F64_convert_i32_u(i&av)))
	ai = base.F64_add(ai, base.F64_mul(T, base.F64_convert_i32_u(int32(uint32(i)>>24)&127)))
	goto aG
n:
	n = aB
	e = e + 1
	o = aC
	p = aD
	q = aE
	goto S
aF:
	ab = n
	t = bu
	as = j + 32
	ac = o
	ad = p
	ae = q
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx <= t {
		aB = ab
		aC = ac
		aD = ad
		aE = ae
		goto n
	}
	bG = *(*float64)(unsafe.Add(a, uint32(as)))
	S = base.F64_mul(aA, bG)
	if l4 != 0 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	ci = Fn16277(m, l0, t, e, l3)
	a = m.M
	b = m.StepsLeft
	h = ci
l:
	at = 255
	bA = 8
	ab = base.F64_add(ab, base.F64_mul(S, base.F64_convert_i32_u(int32(uint32(h)>>(uint(bA)%32))&at)))
	t = t + 1
	as = as + bA
	ac = base.F64_add(ac, base.F64_mul(S, base.F64_convert_i32_u(int32(uint32(h)>>16)&at)))
	ad = base.F64_add(ad, base.F64_mul(S, base.F64_convert_i32_u(h&at)))
	ae = base.F64_add(ae, base.F64_mul(S, base.F64_convert_i32_u(int32(uint32(h)>>24)&127)))
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t < by {
		h = l3
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if e < bz {
		h = l3
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cg+by <= t {
		h = l3
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ch+bz <= e {
		h = l3
		goto l
	}
	goto aL
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u < bB {
		i = l3
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if e < bC {
		i = l3
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cj+bB <= u {
		i = l3
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ck+bC <= e {
		i = l3
		goto k
	}
	goto aI
U:
	aG = aF
	goto V
W:
	aH = float64(255.5)
	goto X
Y:
	aJ = aI
	goto Z
aa:
	aK = float64(255.5)
	goto ab
ac:
	aM = aL
	goto ad
ae:
	aN = float64(127.5)
	goto af
ag:
	aP = aO
	goto ah
ai:
	aQ = float64(255.5)
	goto aj
}
func Fn16621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, b6, d, e, c, ar, as, l, at, n, au, b7, b8, b9, ca, t int32
	var H, I, u, av, aw, ax, J, ay, az, aA, aB, aC, aD, aE, K, aF int32
	var aG, L, v, aH, aI, aJ, aK, w, f, aL, g, cb, N, cc, aM, cd int32
	var aN, ce, aO, cf, aP, cg, aQ, ch, aR, aS, aT, aU, O, P, ci, cj int32
	var ck, cl, o, aV, aW, Q, cm, cn, x, aX, q, r, R, S, co, cp int32
	var s, aY, T, y, aZ, a0, a1, a2, U, a3, a4, a5, a6, a7, a8, V int32
	var a9, ba, W, z, bb, bc, bd, be, A, h, bf, i, cq, X, cr, bg int32
	var cs, bh, ct, bi, cu, bj, cv, bk, cw, bl, bm, bn, bo, Y, Z, B int32
	var bp, aa, bq, cx, cy, p, ab, C, br, bs, bt, bu, ac, bv, bw, bx int32
	var by, bz, bA, ad, bB, bC, ae, D, bD, bE, bF, E, bG, j, bH, k int32
	var cz, af, cA, bI, cB, bJ, cC, bK, cD, bL, cE, bM, cF, bN, bO, bP int32
	var bQ, ag, ah, F, cG, ai, aj, bR, bS, cH, ak, al, bT, am, cI, bU int32
	var bV, bW, bX, an, bY, cJ, bZ, b0, ao, G, cK, b1, b2, ap, b3, b4 int32
	var b5, cL, cM int32
	aq = 0
	b6 = m.G0
	d = b6 - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn16524(m)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = 31
	as = c >> (uint(ar) % 32)
	l = c ^ as - as
	at = e >> (uint(ar) % 32)
	n = e ^ at - at
	au = l - n
	if au < 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ci < n {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = cl
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aV = au << 2
	aW = aV + 4
	if uint32(aW) <= 32512 {
		goto k
	}
	m.StepsLeft = b - 1
	cm = Fn16532(m, d+12, aW)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	x = d
	aX = cm
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != r {
		goto m
	}
	R = n << 2
	if uint32(R) <= 32512 {
		goto n
	}
	m.StepsLeft = b - 1
	co = Fn16532(m, d+12, R)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	s = co
	aY = x
o:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	y = n - 1
	if y == 0 {
		goto p
	}
	aZ = e >> 31
	a0 = y & 7
	if a0 == 0 {
		goto q
	}
	a1 = a0
	a2 = T
	U = s
	a3 = y
	a4 = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2
	a5 = 1
	a6 = a3 - a5
	a7 = 4
	a8 = U + a7
	V = a4 + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(V)))
	ba = a1 - a5
	if ba != 0 {
		a1 = ba
		a2 = a9
		U = a8
		a3 = a6
		a4 = V
		goto r
	}
	W = a9
	z = a8
	bb = a6
	bc = V
s:
	if uint32(e^aZ-aZ-2) < 7 {
		Y = W
		Z = z
		goto c
	}
	bd = W
	be = bb
	A = aq
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = z + A
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	bf = 4
	i = bc + A
	cq = *(*int32)(unsafe.Add(a, uint32(i+bf)))
	*(*int32)(unsafe.Add(a, uint32(h+bf))) = cq
	X = 8
	cr = *(*int32)(unsafe.Add(a, uint32(i+X)))
	*(*int32)(unsafe.Add(a, uint32(h+X))) = cr
	bg = 12
	cs = *(*int32)(unsafe.Add(a, uint32(i+bg)))
	*(*int32)(unsafe.Add(a, uint32(h+bg))) = cs
	bh = 16
	ct = *(*int32)(unsafe.Add(a, uint32(i+bh)))
	*(*int32)(unsafe.Add(a, uint32(h+bh))) = ct
	bi = 20
	cu = *(*int32)(unsafe.Add(a, uint32(i+bi)))
	*(*int32)(unsafe.Add(a, uint32(h+bi))) = cu
	bj = 24
	cv = *(*int32)(unsafe.Add(a, uint32(i+bj)))
	*(*int32)(unsafe.Add(a, uint32(h+bj))) = cv
	bk = 28
	cw = *(*int32)(unsafe.Add(a, uint32(i+bk)))
	*(*int32)(unsafe.Add(a, uint32(h+bk))) = cw
	bl = 32
	bm = A + bl
	bn = *(*int32)(unsafe.Add(a, uint32(i+bl)))
	bo = be - X
	if bo != 0 {
		bd = bn
		be = bo
		A = bm
		goto t
	}
	Y = bn
	Z = z + bm
c:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	B = s
	bp = aY
u:
	if o != q {
		goto v
	}
	aa = l << 2
	if uint32(aa) <= 32512 {
		goto w
	}
	m.StepsLeft = b - 1
	cx = Fn16532(m, d+12, aa)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	p = cx
x:
	if c == 0 {
		F = p
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	C = l - 1
	if C == 0 {
		goto y
	}
	br = c >> 31
	bs = C & 7
	if bs == 0 {
		goto z
	}
	bt = bs
	bu = ab
	ac = p
	bv = C
	bw = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu
	bx = 1
	by = bv - bx
	bz = 4
	bA = ac + bz
	ad = bw + bz
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	bC = bt - bx
	if bC != 0 {
		bt = bC
		bu = bB
		ac = bA
		bv = by
		bw = ad
		goto A
	}
	ae = bB
	D = bA
	bD = by
	bE = ad
B:
	if uint32(c^br-br-2) < 7 {
		ag = ae
		ah = D
		goto e
	}
	bF = ae
	E = 0
	bG = bD
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = D + E
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	bH = 4
	k = E + bE
	cz = *(*int32)(unsafe.Add(a, uint32(k+bH)))
	*(*int32)(unsafe.Add(a, uint32(j+bH))) = cz
	af = 8
	cA = *(*int32)(unsafe.Add(a, uint32(k+af)))
	*(*int32)(unsafe.Add(a, uint32(j+af))) = cA
	bI = 12
	cB = *(*int32)(unsafe.Add(a, uint32(k+bI)))
	*(*int32)(unsafe.Add(a, uint32(j+bI))) = cB
	bJ = 16
	cC = *(*int32)(unsafe.Add(a, uint32(k+bJ)))
	*(*int32)(unsafe.Add(a, uint32(j+bJ))) = cC
	bK = 20
	cD = *(*int32)(unsafe.Add(a, uint32(k+bK)))
	*(*int32)(unsafe.Add(a, uint32(j+bK))) = cD
	bL = 24
	cE = *(*int32)(unsafe.Add(a, uint32(k+bL)))
	*(*int32)(unsafe.Add(a, uint32(j+bL))) = cE
	bM = 28
	cF = *(*int32)(unsafe.Add(a, uint32(k+bM)))
	*(*int32)(unsafe.Add(a, uint32(j+bM))) = cF
	bN = 32
	bO = E + bN
	bP = *(*int32)(unsafe.Add(a, uint32(k+bN)))
	bQ = bG - af
	if bQ != 0 {
		bF = bP
		E = bO
		bG = bQ
		goto C
	}
	ag = bP
	ah = D + bO
e:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	F = p
d:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if cG != 0 {
		goto D
	}
	ai = F
	aj = o
	bR = B
	bS = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	ak = 4
	al = bS + 1
	bT = ai + ak
	am = bR + ak
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if cI == 0 {
		ai = bT
		aj = aj + ak
		bR = am
		bS = al
		goto E
	}
	bU = 0 - c
	if bU < c {
		goto F
	}
	bV = bU
G:
	bW = bT
	bX = am
	an = al
	bY = bV - al
H:
	m.StepsLeft = b - 1
	Fn16620(m, aX, o+an<<2, bW, bY, bX, n-an)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bZ = 0 - e
	if bZ < e {
		goto I
	}
	b0 = bZ
J:
	ao = b0<<2 + o - 4
	G = n
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cK != 0 {
		goto L
	}
	b1 = 1
	b2 = G - b1
	if b1 < G {
		ao = ao - 4
		G = b2
		goto K
	}
	ap = b2
M:
	b3 = 0
	if c < b3 {
		goto N
	}
	b4 = ap
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b5 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16533(m, b5)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	if l0 == l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 < l {
		goto P
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = ca
Q:
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	u = l - 1
	if u == 0 {
		O = I
		P = t
		goto f
	}
	av = c >> 31
	aw = u & 7
	if aw != 0 {
		goto R
	}
	L = I
	v = t
	aH = u
	aI = H
S:
	if uint32(c^av-av-2) < 7 {
		O = L
		P = v
		goto f
	}
	aJ = L
	aK = aH
	w = aq
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = v + w
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	aL = 4
	g = w + aI
	cb = *(*int32)(unsafe.Add(a, uint32(g+aL)))
	*(*int32)(unsafe.Add(a, uint32(f+aL))) = cb
	N = 8
	cc = *(*int32)(unsafe.Add(a, uint32(g+N)))
	*(*int32)(unsafe.Add(a, uint32(f+N))) = cc
	aM = 12
	cd = *(*int32)(unsafe.Add(a, uint32(g+aM)))
	*(*int32)(unsafe.Add(a, uint32(f+aM))) = cd
	aN = 16
	ce = *(*int32)(unsafe.Add(a, uint32(g+aN)))
	*(*int32)(unsafe.Add(a, uint32(f+aN))) = ce
	aO = 20
	cf = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	*(*int32)(unsafe.Add(a, uint32(f+aO))) = cf
	aP = 24
	cg = *(*int32)(unsafe.Add(a, uint32(g+aP)))
	*(*int32)(unsafe.Add(a, uint32(f+aP))) = cg
	aQ = 28
	ch = *(*int32)(unsafe.Add(a, uint32(g+aQ)))
	*(*int32)(unsafe.Add(a, uint32(f+aQ))) = ch
	aR = 32
	aS = w + aR
	aT = *(*int32)(unsafe.Add(a, uint32(g+aR)))
	aU = aK - N
	if aU != 0 {
		aJ = aT
		aK = aU
		w = aS
		goto T
	}
	O = aT
	P = v + aS
f:
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	goto b
P:
	m.StepsLeft = b - 1
	b8 = Fn16525(m, l0, l)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 == 0 {
		t = b8
		goto Q
	}
a:
	m.StepsLeft = b
	return
R:
	ax = I
	J = t
	ay = u
	az = H
	aA = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	aB = 1
	aC = ay - aB
	aD = 4
	aE = J + aD
	K = az + aD
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	aG = aA - aB
	if aG != 0 {
		ax = aF
		J = aE
		ay = aC
		az = K
		aA = aG
		goto U
	}
	L = aF
	v = aE
	aH = aC
	aI = K
	goto S
i:
	m.StepsLeft = b - 1
	cj = Fn16525(m, l0, n)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	o = cj
	goto j
k:
	Q = d - (aV+19)&-16
	m.G0 = Q
	x = Q
	aX = Q
	goto l
m:
	B = r
	bp = x
	goto u
n:
	S = x - (R+15)&-16
	m.G0 = S
	s = S
	aY = S
	goto o
p:
	Y = T
	Z = s
	goto c
q:
	W = T
	z = s
	bb = y
	bc = r
	goto s
v:
	F = q
	goto d
w:
	bq = bp - (aa+15)&-16
	m.G0 = bq
	p = bq
	goto x
y:
	ag = ab
	ah = p
	goto e
z:
	ae = ab
	D = p
	bD = C
	bE = q
	goto B
D:
	bW = F
	bX = B
	an = 0
	bY = l
	goto H
F:
	bV = c
	goto G
I:
	b0 = e
	goto J
L:
	ap = G
	goto M
N:
	b4 = b3 - ap
	goto O
}
func Fn16803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, by, c, bz, ai, bA, aj, s, bB, bC, bD, ak, al, bE, am, D int32
	var bF, bG, bH, bI, an, v, bJ, E, bK, ao, ap, bL, bM, bN, F, bO int32
	var n, bP, bQ, aq, bR, ar, bS, bT, bU, d, o, q, bV, e, G, h int32
	var H, as, t, at, u, w, I, bW, bX, bY, bZ, J, K, b0, b1, x int32
	var f, b2, b3, b4, b5, L, au, b6, b7, p, g, N, av, O, P, aw int32
	var ax, ay, az, aA, aB, aC, aD, Q, aE, aF, y, R, aG, aH, aI, aJ int32
	var z, i, aK, j, b8, S, b9, aL, ca, aM, cb, aN, cc, aO, cd, aP int32
	var ce, aQ, aR, aS, aT, T, U, cf, cg, r, aU, aV, aW, V, W, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, X, A, a5, Y, a6, a7, a8, a9, ba int32
	var bb, bc, bd, Z, be, bf, B, bg, aa, bh, bi, bj, C, k, bk, l int32
	var ch, ab, ci, bl, cj, bm, ck, bn, cl, bo, cm, bp, cn, bq, br, bs int32
	var bt, ac, ad, bu, bv, bw, co, cp, cq, ae, af, ag, bx, cr int32
	ah = 0
	by = m.G0
	c = by - 80
	m.G0 = c
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bz != 2 {
		goto n
	}
	aj = 1
	s = l0 + 48
	m.StepsLeft = b - 1
	bB = Fn16774(m, s, c+72, aj)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto o
	}
	E = l0 - -64
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bK == 4 {
		goto p
	}
	ap = 2
	m.StepsLeft = b - 1
	bL = Fn717(m, E, c+76, ap)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		ae = ap
		af = E
		ag = 9
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	F = bN
q:
	if F <= 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if F&1 != 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 <= bP {
		goto g
	}
	m.StepsLeft = b - 1
	Fn700(m, 2, 8665439, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
b:
	bx = 0
	m.StepsLeft = b - 1
	Fn693(m, ag, ae, bx, bx, af)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto c
n:
	ai = 2
	m.StepsLeft = b - 1
	Fn692(m, ai, ai)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA == 0 {
		ae = ah
		af = ah
		ag = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	ae = aj
	af = s
	ag = 1
	goto b
o:
	bD = *(*int32)(unsafe.Add(a, _consts[28]))
	if bD != 0 {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ak == 10 {
		goto s
	}
	am = s
	D = ak
t:
	switch D {
	case 0:
		an = 8620815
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
	bI = Fn688(m, D)
	a = m.M
	b = m.StepsLeft
	v = bI
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto h
s:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = al + 8
	D = bE
	goto t
i:
	v = an
	goto d
v:
	an = 8667609
	goto i
u:
	v = 8681756
	goto d
w:
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	v = bH + 16
	goto d
p:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	F = ao
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	m.StepsLeft = b - 1
	Fn700(m, 2, 8418839, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
g:
	aq = c + 48
	m.StepsLeft = b - 1
	Fn16763(m, aq, c+68)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ar = c + 32
	m.StepsLeft = b - 1
	Fn16763(m, ar, c - -64)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bT = Fn4565(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bT
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bV = m.G0
	e = bV - 16
	m.G0 = e
	G = 0
	h = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if base.B2i32(q&1 == G)&base.B2i32(h < G) == G {
		goto x
	}
	m.StepsLeft = b - 1
	Fn16523(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto c
z:
	m.StepsLeft = b - 1
	Fn16524(m)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if q == 0 {
		goto z
	}
	if h == 0 {
		goto A
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	as = h >> 31
	t = h ^ as - as
	at = 1
	u = t - at
	w = base.I32_div_u_s(u, q)
	I = w + at
	if base.B2i32(d == H)|base.B2i32(d == n) == H {
		goto B
	}
	J = I << 2
	if uint32(J) <= 32512 {
		goto C
	}
	m.StepsLeft = b - 1
	b0 = Fn16532(m, e+12, J)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	x = e
	f = b0
e:
	if n != o {
		goto D
	}
	L = t << 2
	if uint32(L) <= 32512 {
		goto E
	}
	m.StepsLeft = b - 1
	b6 = Fn16532(m, e+12, L)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	p = b6
f:
	g = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if q == 1 {
		goto F
	}
	m.StepsLeft = b - 1
	cf = Fn16730(m, f, p, g, t, q)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	r = cf
G:
	if d == 0 {
		goto j
	}
	if 0 <= h {
		goto H
	}
	aU = w ^ -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	if d != n {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(u) < uint32(q) {
		goto J
	}
	aW = aV
	V = g
	W = f + 4
	aX = w
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW
	aY = 4
	aZ = V + aY
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	a1 = aX - 1
	if a1 != 0 {
		aW = a0
		V = aZ
		W = W + aY
		aX = a1
		goto K
	}
	a2 = a0
	a3 = aZ
L:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2
j:
	a4 = 0
	if base.B2i32(r == a4)|base.B2i32(n != o) == a4 {
		goto M
	}
N:
	bu = 0
	if bu <= h {
		goto O
	}
	bv = bu - r
P:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bw == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn16533(m, bw)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
k:
	m.G0 = e + 16
	goto y
A:
	if d != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto R
B:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bW <= w) {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
		x = e
		f = bZ
		goto e
	}
	m.StepsLeft = b - 1
	bX = Fn16525(m, d, I)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	x = e
	f = bX
	goto e
C:
	K = e - (J+15)&-16
	m.G0 = K
	x = K
	f = K
	goto e
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(b2 < t) {
		b5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
		p = b5
		goto f
	}
	m.StepsLeft = b - 1
	b3 = Fn16525(m, o, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	p = b3
	goto f
E:
	au = x - (L+15)&-16
	m.G0 = au
	p = au
	goto f
F:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto S
	}
	av = h >> 31
	O = h ^ av - av
	if O&7 == 1 {
		goto T
	}
	P = f
	aw = (O - 1) & 7
	ax = N
	ay = u
	az = g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	aA = 1
	aB = ay - aA
	aC = 4
	aD = P + aC
	Q = az + aC
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = aw - aA
	if aF != 0 {
		P = aD
		aw = aF
		ax = aE
		ay = aB
		az = Q
		goto U
	}
	y = aD
	R = aE
	aG = aB
	aH = Q
V:
	if uint32(O-2) < 7 {
		T = y
		U = R
		goto l
	}
	aI = R
	aJ = aG
	z = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = y + z
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	aK = 4
	j = aH + z
	b8 = *(*int32)(unsafe.Add(a, uint32(j+aK)))
	*(*int32)(unsafe.Add(a, uint32(i+aK))) = b8
	S = 8
	b9 = *(*int32)(unsafe.Add(a, uint32(j+S)))
	*(*int32)(unsafe.Add(a, uint32(i+S))) = b9
	aL = 12
	ca = *(*int32)(unsafe.Add(a, uint32(j+aL)))
	*(*int32)(unsafe.Add(a, uint32(i+aL))) = ca
	aM = 16
	cb = *(*int32)(unsafe.Add(a, uint32(j+aM)))
	*(*int32)(unsafe.Add(a, uint32(i+aM))) = cb
	aN = 20
	cc = *(*int32)(unsafe.Add(a, uint32(j+aN)))
	*(*int32)(unsafe.Add(a, uint32(i+aN))) = cc
	aO = 24
	cd = *(*int32)(unsafe.Add(a, uint32(j+aO)))
	*(*int32)(unsafe.Add(a, uint32(i+aO))) = cd
	aP = 28
	ce = *(*int32)(unsafe.Add(a, uint32(j+aP)))
	*(*int32)(unsafe.Add(a, uint32(i+aP))) = ce
	aQ = 32
	aR = z + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(j+aQ)))
	aT = aJ - S
	if aT != 0 {
		aI = aS
		aJ = aT
		z = aR
		goto W
	}
	T = y + aR
	U = aS
l:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	r = 0
	goto G
S:
	T = f
	U = N
	goto l
T:
	y = f
	R = N
	aG = u
	aH = g
	goto V
H:
	aU = I
	goto I
J:
	a2 = aV
	a3 = g
	goto L
M:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	A = r - 1
	if A == 0 {
		ac = g
		ad = X
		goto m
	}
	a5 = A & 7
	if a5 != 0 {
		goto X
	}
	B = g
	bg = A
	aa = X
	bh = p
Y:
	if uint32(r-2) < 7 {
		ac = B
		ad = aa
		goto m
	}
	bi = bg
	bj = aa
	C = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = B + C
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 4
	l = C + bh
	ch = *(*int32)(unsafe.Add(a, uint32(l+bk)))
	*(*int32)(unsafe.Add(a, uint32(k+bk))) = ch
	ab = 8
	ci = *(*int32)(unsafe.Add(a, uint32(l+ab)))
	*(*int32)(unsafe.Add(a, uint32(k+ab))) = ci
	bl = 12
	cj = *(*int32)(unsafe.Add(a, uint32(l+bl)))
	*(*int32)(unsafe.Add(a, uint32(k+bl))) = cj
	bm = 16
	ck = *(*int32)(unsafe.Add(a, uint32(l+bm)))
	*(*int32)(unsafe.Add(a, uint32(k+bm))) = ck
	bn = 20
	cl = *(*int32)(unsafe.Add(a, uint32(l+bn)))
	*(*int32)(unsafe.Add(a, uint32(k+bn))) = cl
	bo = 24
	cm = *(*int32)(unsafe.Add(a, uint32(l+bo)))
	*(*int32)(unsafe.Add(a, uint32(k+bo))) = cm
	bp = 28
	cn = *(*int32)(unsafe.Add(a, uint32(l+bp)))
	*(*int32)(unsafe.Add(a, uint32(k+bp))) = cn
	bq = 32
	br = C + bq
	bs = *(*int32)(unsafe.Add(a, uint32(l+bq)))
	bt = bi - ab
	if bt != 0 {
		bi = bt
		bj = bs
		C = br
		goto Z
	}
	ac = B + br
	ad = bs
m:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	goto N
X:
	Y = g
	a6 = A
	a7 = a5
	a8 = X
	a9 = p
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a8
	ba = 1
	bb = a6 - ba
	bc = 4
	bd = Y + bc
	Z = a9 + bc
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	bf = a7 - ba
	if bf != 0 {
		Y = bd
		a6 = bb
		a7 = bf
		a8 = be
		a9 = Z
		goto aa
	}
	B = bd
	bg = bb
	aa = be
	bh = Z
	goto Y
O:
	bv = r
	goto P
}
func Fn16805(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var lR, w, lS, db, lT, dc, x, lU, lV, dd, lW, de, df, lX, dg, bc int32
	var lY, lZ, l2, l3, dh, ax, l4, bd, be, di, l5, dj, s, t, l6, c int32
	var dk, aa, dl, l7, bf, dm, dn, do, bg, dp, dq, k, dr, ds, l8, bh int32
	var ay, l9, dt, y, az, du, dv, u, aA, r, bi, bj, ma, mb, z, dw int32
	var ab, mc, bk, aB, dx, bl, dy, dz, dA, dB, dC, bm, dD, dE, dF, dG int32
	var dH, dI, bn, dJ, bo, dK, A, B, dL, dM, dN, dO, bp, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, bq, br, md, dX, dY, e, f, bs, bt, dZ, bu int32
	var d0, d1, d2, ac, h, me, mf, aC, aD, C, D, bv, d3, bw, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, bx, ec, l, ed, ee, aE, ef, eg, eh, ei int32
	var ej, by, ek, el, em, en, eo, ep, eq, bz, er, es, et, eu, bA, bB int32
	var ev, ew, mg, ex, ey, ez, eA, eB, eC, mh, bC, eD, mi, mj, eE, eF int32
	var bD, eG, eH, eI, eJ, eK, eL, eM, eN, bE, eO, ad, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, bF, eX, eY, eZ, e0, e1, e2, mk, e3, e4, e5, ae int32
	var E, af, aF, aG, e6, ag, e7, aH, e8, e9, fa, fb, fc, fd, fe, ff int32
	var bG, bH, F, fg, G, fh, fi, fj, fk, fl, bI, fm, fn, fo, fp, bJ int32
	var fq, fr, fs, ft, fu, bK, fv, fw, fx, fy, bL, fz, fA, fB, H, fC int32
	var fD, fE, fF, fG, bM, fH, fI, fJ, fK, fL, bN, fM, fN, fO, fP, ah int32
	var I, fQ, ml, fR, fS, fT, fU, fV, fW, bO, bP, fX, fY, bQ, bR, fZ int32
	var f0, f1, aI, f2, f3, bS, bT, aJ, f4, f5, f6, bU, bV, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, bW, gg, gh, gi, gj, gk, gl, bX, gm, gn int32
	var bY, aK, gp, mm, gq, gr, gs, ai, gt, bZ, gu, mn, mo, d, gv, gw int32
	var gx, gy, mp, mq, mr, aL, gz, n, ms, gA, gB, gC, aj, i, mt, mu int32
	var aM, aN, J, K, b0, gD, b1, gE, gF, gG, gH, gI, gJ, gK, gL, b2 int32
	var gM, o, gN, gO, aO, gP, gQ, gR, gS, gT, b3, gU, gV, gW, gX, gY int32
	var gZ, g0, b4, g1, g2, g3, g4, b5, b6, g5, g6, mv, g7, g8, g9, ha int32
	var hb, hc, mw, b7, hd, mx, my, he, hf, b8, hg, hh, hi, hj, hk, hl int32
	var hm, hn, b9, ho, ak, hp, hq, hr, hs, ht, hu, hv, hw, ca, hx, hy int32
	var hz, hA, hB, hC, mz, hD, hE, hF, al, L, am, aP, aQ, hG, an, hH int32
	var aR, hI, hJ, hK, hL, hM, hN, hO, hP, cb, cc, N, hQ, O, hR, hS int32
	var hT, hU, hV, cd, hW, hX, hY, hZ, ce, h0, h1, h2, h3, h4, cf, h5 int32
	var h6, h7, h8, cg, h9, ia, ib, P, ic, id, ie, ig, ih, ch, ii, ij int32
	var ik, il, im, ci, in, io, ip, iq, ao, Q, ir, mA, is, it, iu, iv int32
	var iw, ix, cj, ck, iy, iz, cl, cm, iA, iB, iC, aS, iD, iE, cn, co int32
	var aT, iF, iG, iH, cp, cq, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, cr int32
	var iR, iS, iT, iU, iV, iW, cs, iX, iY, ct, aU, iZ, mB, i0, i1, i2 int32
	var cu, aV, i3, i4, i5, mC, i6, mD, mE, mF, aW, p, mG, i7, i8, i9 int32
	var ap, j, mH, mI, aX, aY, R, S, cv, ja, cw, jb, jc, jd, je, jf int32
	var jg, jh, ji, cx, jj, q, jk, jl, aZ, jm, jn, jo, jp, jq, cy, jr int32
	var js, jt, ju, jv, jw, jx, cz, jy, jz, jA, jB, cA, cB, jC, jD, mJ int32
	var jE, jF, jG, jH, jI, jJ, mK, cC, jK, mL, mM, jL, jM, cD, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, cE, jV, aq, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, cF, j4, j5, j6, j7, j8, j9, mN, ka, kb, kc, ar, T, as, a0 int32
	var a1, kd, at, ke, a2, kf, kg, kh, ki, kj, kk, kl, km, cG, cH, U int32
	var kn, V, ko, kp, kq, kr, ks, cI, kt, ku, kv, kw, cJ, kx, ky, kz int32
	var kA, kB, cK, kC, kD, kE, kF, cL, kG, kH, kI, W, kJ, kK, kL, kM int32
	var kN, cM, kO, kP, kQ, kR, kS, cN, kT, kU, kV, kW, au, X, kX, mO int32
	var kY, kZ, k0, k1, k2, k3, cO, cP, k4, k5, cQ, cR, k6, k7, k8, a3 int32
	var k9, la, cS, cT, a4, lb, lc, ld, cU, cV, le, lf, lg, lh, li, lj int32
	var lk, ll, lm, cW, ln, lo, lp, lq, lr, ls, cX, lt, lu, cY, a5, lv int32
	var mP, lw, lx, ly, cZ, av, v, a6, lz, lA, c0, mQ, a7, lB, a8, c1 int32
	var mR, g, c2, c3, c4, lC, mS, mT, Y, a9, ba, c5, c6, c7, lD, lE int32
	var mU, lF, lG, mV, lH, mW, lI, lJ, lK, c8, c9, mX, mY, mZ, lL, lM int32
	var m0, m1, bb, lN, m2, da, lO, aw, lP, m3, Z, lQ int32
	var m4 float64
	_ = mW
	lR = m.G0
	w = lR - 16
	m.G0 = w
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if lS != 1 {
		goto w
	}
	x = l0 + 48
	m.StepsLeft = b - 1
	lU = Fn16774(m, x, w+12, 1)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if lU != 0 {
		goto x
	}
	dd = 1
	lW = *(*int32)(unsafe.Add(a, _consts[28]))
	if lW != 0 {
		bd = x
		be = dd
		goto n
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if de == 10 {
		goto y
	}
	dg = x
	bc = de
z:
	switch bc {
	case 0:
		dh = 8620815
		goto o
	default:
	case 2:
		goto A
	case 3:
		goto B
	case 8:
		goto C
	}
	m.StepsLeft = b - 1
	l3 = Fn688(m, bc)
	a = m.M
	b = m.StepsLeft
	ax = l3
c:
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, w)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	bd = x
	be = dd
n:
	di = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, be, di, di, bd)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
D:
	m.G0 = w + 16
	m.StepsLeft = b
	return
x:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	s = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	t = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	l6 = m.G0
	c = l6 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if t < 0 {
		goto E
	}
	aa = t
F:
	dl = 1
	switch aa {
	case 0:
		Z = dl
		goto b
	case 1:
		goto G
	default:
	}
H:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	dm = 1
	dn = s + 4
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if do == bf {
		goto I
	}
	k = do
	dr = dn
J:
	ds = 0
	if k&255 == ds {
		goto K
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(k&(0-k))+uint32(_consts[71]))))
	dt = l8 - 2
L:
	y = dt + (dr-s)<<3 - 32
	switch y {
	case 0:
		e = s
		f = aa
		bs = c
		bt = dm
		goto d
	case 1:
		Z = bf
		goto b
	default:
	}
	az = int32(uint32(y) >> 5)
	if az+1 != aa {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(s+az<<2)))
	if du&(du-1) != 0 {
		goto p
	}
	dv = 0
	Z = base.B2i32(y&(y-1) != dv) | base.B2i32(dv <= t)
b:
	m.G0 = c + 32
	if Z != 0 {
		goto M
	}
	lQ = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = lQ
	goto D
w:
	db = 1
	m.StepsLeft = b - 1
	Fn692(m, db, db)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT == 0 {
		dc = 0
		bd = dc
		be = dc
		goto n
	}
a:
	m.StepsLeft = b
	return
y:
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(df)+16)))
	dg = df + 8
	bc = lX
	goto z
o:
	ax = dh
	goto c
B:
	dh = 8667609
	goto o
A:
	ax = 8681756
	goto c
C:
	lY = *(*int32)(unsafe.Add(a, uint32(dg)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+16))
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	ax = l2 + 16
	goto c
E:
	dk = 0 - t
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dk
	aa = dk
	goto F
G:
	l7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if l7 == 1 {
		Z = dl
		goto b
	}
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	dZ = base.B2i32(20 < f) + base.B2i32(100 < f)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(dZ<<1)+uint32(_consts[72]))))
	d0 = c + 16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 462 < uint32(d1) {
		goto e
	}
	d2 = bu
	ac = d1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = ac * 36
	me = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	mf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	aC = me << (uint(mf) % 32)
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	switch f&3 - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	bv = e + f<<2
	d3 = *(*int32)(unsafe.Add(a, uint32(bv-12)))
	bw = 16
	d4 = int32(uint32(d3) >> (uint(bw) % 32))
	d5 = int32(uint32(D) >> (uint(bw) % 32))
	d6 = d4 * d5
	d7 = 65535
	d8 = D & d7
	d9 = d4 * d8
	ea = d3 & d7
	eb = ea * d8
	bx = d9 + ea*d5 + int32(uint32(eb)>>(uint(bw)%32))
	if uint32(bx) < uint32(d9) {
		goto S
	}
	ec = d6
T:
	l = 16
	ed = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	ee = int32(uint32(ed) >> (uint(l) % 32))
	aE = 65535
	ef = C & aE
	eg = ee * ef
	eh = ed & aE
	ei = int32(uint32(C) >> (uint(l) % 32))
	ej = eh * ef
	by = eg + eh*ei + int32(uint32(ej)>>(uint(l)%32))
	ek = *(*int32)(unsafe.Add(a, uint32(bv-4)))
	el = int32(uint32(ek) >> (uint(l) % 32))
	em = aD & aE
	en = el * em
	eo = ek & aE
	ep = int32(uint32(aD) >> (uint(l) % 32))
	eq = eo * em
	bz = en + eo*ep + int32(uint32(eq)>>(uint(l)%32))
	er = ee * ei
	if uint32(by) < uint32(eg) {
		goto U
	}
	es = er
V:
	et = el * ep
	if uint32(bz) < uint32(en) {
		goto W
	}
	eu = et
X:
	bA = 65535
	bB = 16
	ev = eb&bA | bx<<(uint(bB)%32)
	ew = f - 4
	mg = *(*int32)(unsafe.Add(a, uint32(e+ew<<2)))
	ex = ev + mg
	ey = ej&bA | by<<(uint(bB)%32)
	ez = ex + ey
	eA = eq&bA | bz<<(uint(bB)%32)
	eB = eA + ez
	ae = eB
	E = ew
	af = ec + int32(uint32(bx)>>(uint(l)%32)) + int32(uint32(by)>>(uint(l)%32)) + int32(uint32(bz)>>(uint(l)%32)) + es + eu + base.B2i32(uint32(ex) < uint32(ev)) + base.B2i32(uint32(ez) < uint32(ey)) + base.B2i32(uint32(eB) < uint32(eA))
f:
	aF = int32(uint32(D) >> 16)
	aG = D & 65535
	if 4 <= E {
		goto Y
	}
	bQ = af
	bR = ae
Z:
	fZ = 65535
	f0 = bQ & fZ
	f1 = f0 * aG
	aI = 16
	f2 = int32(uint32(bQ) >> (uint(aI) % 32))
	f3 = aG * f2
	bS = f3 + f0*aF + int32(uint32(f1)>>(uint(aI)%32))
	bT = f1&fZ + bR + bS<<(uint(aI)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	f4 = bT << (uint(aJ) % 32)
	f5 = f2 * aF
	if uint32(bS) < uint32(f3) {
		goto aa
	}
	f6 = f5
ab:
	bU = int32(int64((int32(uint32(bS)>>(uint(aI)%32))+f6+base.B2i32(uint32(bT) < uint32(bR)))<<(uint(aJ)%32)) | int64(int32(uint32(bT)>>(uint(32-aJ)%32))))
	bV = 16
	f7 = int32(uint32(bU) >> (uint(bV) % 32))
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	f9 = int32(uint32(f8) >> (uint(bV) % 32))
	ga = f7 * f9
	gb = 65535
	gc = f8 & gb
	gd = f7 * gc
	ge = bU & gb
	gf = ge * gc
	bW = gd + ge*f9 + int32(uint32(gf)>>(uint(bV)%32))
	if uint32(bW) < uint32(gd) {
		goto ac
	}
	gg = ga
ad:
	gh = 16
	gi = gf&65535 | bW<<(uint(gh)%32)
	gj = int32(int64(f4) + int64(gi))
	gk = f4 - (bU+(gg+int32(uint32(bW)>>(uint(gh)%32)))+base.B2i32(uint32(gj) < uint32(gi))+1)*aC
	if uint32(gj) < uint32(gk) {
		goto ae
	}
	gl = 0
af:
	bX = gl + gk
	if uint32(aC) <= uint32(bX) {
		goto ag
	}
	gm = bX
ah:
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	bY = int32(uint32(gn) >> 24)
	if bY == 0 {
		goto q
	}
	aK = gn&16777215<<3 + 23105952
	gp = bY
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	gq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(mm) < uint32(gq*int32(uint32(gm)>>(uint(aJ)%32))) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ac
	ai = gq
ak:
	if ai != 0 {
		goto al
	}
	av = e
am:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(av+v<<2-4)))
	if uint32(a6) < 256 {
		goto an
	}
	lz = 9
ao:
	if uint32(a6) < 16777216 {
		goto ap
	}
	lA = 25
aq:
	if uint32(a6) < 65536 {
		goto ar
	}
	c0 = lA
as:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(c0)%32)))+uint32(_consts[71]))))
	a7 = v<<5 + mQ + c0 - 33
	lB = 3
	m4 = *(*float64)(unsafe.Add(a, uint32(dZ<<(uint(lB)%32))+uint32(_consts[80])))
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(a7), m4), float64(1e-09))) + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mR = m.G0
	g = mR - 544
	m.G0 = g
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c2
	c3 = g + 16
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(c3))) = 512
	*(*uint8)(unsafe.Add(a, uint32(c3)+524)) = uint8(c2)
	c4 = v * 28
	if uint32(c4) <= 32512 {
		goto at
	}
	m.StepsLeft = b - 1
	mS = Fn16532(m, g+12, c4)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	Y = mS
au:
	a9 = v << 2
	ba = Y + a9
	c5 = ba + a9
	c6 = 0
	if base.B2i32(v == c6)|base.B2i32(a9 == c6) == c6 {
		goto av
	}
aw:
	c7 = 1
	lD = int32(uint32(a7+lB) >> (uint(c7) % 32))
	lE = int32(uint32(lD-c7) >> 5)
	m.StepsLeft = b - 1
	Fn16650(m, Y, av, lE+c7, c5)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	lF = lD & 31
	if lF != 0 {
		goto ax
	}
ay:
	if int32(uint32(t)>>31) != 0 {
		goto az
	}
aA:
	if c1 != 0 {
		goto aB
	}
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lM = Fn16735(m, g+16)
	a = m.M
	b = m.StepsLeft
	if uint32(a8) <= uint32(lM) {
		goto aD
	}
	m.StepsLeft = b - 1
	m0 = Fn16736(m, ba, av, lM, Y, v, a7, c5)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if m0 == 0 {
		goto aC
	}
aE:
	bb = 1
g:
	lN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lN != 0 {
		goto aF
	}
aG:
	m.G0 = g + 544
	aw = bb
h:
	lP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if lP == 0 {
		Z = aw
		goto b
	}
	m.StepsLeft = b - 1
	Fn16533(m, lP)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	Z = aw
	goto b
I:
	bg = dn
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = bg + 4
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dq == 0 {
		bg = dp
		goto aH
	}
	k = dq
	dr = dp
	goto J
i:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32((ds-ay)&ay)+uint32(_consts[71]))))
	dt = l9 + bh
	goto L
aI:
	if k&16711680 != 0 {
		goto aJ
	}
	bh = 22
	ay = int32(uint32(k) >> 24)
	goto i
K:
	if k&65280 == 0 {
		goto aI
	}
	bh = 6
	ay = int32(uint32(k) >> 8)
	goto i
aJ:
	bh = 14
	ay = int32(uint32(k) >> 16)
	goto i
p:
	u = aa - az
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	aA = s + az<<2
	r = y & 31
	if r == 0 {
		goto aK
	}
	bi = u << 2
	if uint32(bi) <= 32512 {
		goto aL
	}
	m.StepsLeft = b - 1
	ma = Fn16532(m, c+12, bi)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	z = ma
	dw = c
aM:
	ab = 32 - r
	mc = *(*int32)(unsafe.Add(a, uint32(aA)))
	bk = int32(uint32(mc) >> (uint(r) % 32))
	aB = u - 1
	if aB == 0 {
		bq = z
		br = bk
		goto r
	}
	dx = aB & 3
	if dx != 0 {
		goto aN
	}
	bn = z
	dJ = aA
	bo = bk
	dK = aB
aO:
	if uint32(u-2) < 3 {
		bq = bn
		br = bo
		goto r
	}
	A = bn
	B = dJ + 16
	dL = bo
	dM = dK
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 12
	dO = *(*int32)(unsafe.Add(a, uint32(B-dN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = int32(int64(dO<<(uint(ab)%32)) + int64(dL))
	bp = 4
	dP = 8
	dQ = *(*int32)(unsafe.Add(a, uint32(B-dP)))
	*(*int32)(unsafe.Add(a, uint32(A+bp))) = int32(int64(dQ<<(uint(ab)%32)) | int64(int32(uint32(dO)>>(uint(r)%32))))
	dR = *(*int32)(unsafe.Add(a, uint32(B-bp)))
	*(*int32)(unsafe.Add(a, uint32(A+dP))) = int32(int64(dR<<(uint(ab)%32)) | int64(int32(uint32(dQ)>>(uint(r)%32))))
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A+dN))) = int32(int64(dS<<(uint(ab)%32)) | int64(int32(uint32(dR)>>(uint(r)%32))))
	dT = 16
	dU = A + dT
	dV = int32(uint32(dS) >> (uint(r) % 32))
	dW = dM - bp
	if dW != 0 {
		A = dU
		B = B + dT
		dL = dV
		dM = dW
		goto aP
	}
	bq = dU
	br = dV
r:
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	md = *(*int32)(unsafe.Add(a, uint32(z+u<<2-4)))
	dX = 0
	dY = u - base.B2i32(md == dX)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dY
	e = z
	f = dY
	bs = dw
	bt = dX
	goto d
aK:
	e = aA
	f = u
	bs = c
	bt = dm
	goto d
aL:
	bj = c - (bi+15)&-16
	m.G0 = bj
	z = bj
	dw = bj
	goto aM
aN:
	bl = z
	dy = aA
	dz = dx
	dA = bk
	dB = aB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 4
	bm = dy + dC
	dD = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = int32(int64(dA) + int64(dD<<(uint(ab)%32)))
	dE = 1
	dF = dB - dE
	dG = bl + dC
	dH = int32(uint32(dD) >> (uint(r) % 32))
	dI = dz - dE
	if dI != 0 {
		bl = dG
		dy = bm
		dz = dI
		dA = dH
		dB = dF
		goto aQ
	}
	bn = dG
	dJ = bm
	bo = dH
	dK = dF
	goto aO
s:
	lO = 0
	aw = base.B2i32(da&(da-1) != lO) | base.B2i32(lO <= t)
	goto h
e:
	ai = 0
	goto ak
R:
	eE = e + f<<2
	eF = *(*int32)(unsafe.Add(a, uint32(eE-8)))
	bD = 16
	eG = int32(uint32(eF) >> (uint(bD) % 32))
	eH = int32(uint32(D) >> (uint(bD) % 32))
	eI = eG * eH
	eJ = 65535
	eK = D & eJ
	eL = eG * eK
	eM = eF & eJ
	eN = eM * eK
	bE = eL + eM*eH + int32(uint32(eN)>>(uint(bD)%32))
	if uint32(bE) < uint32(eL) {
		goto aR
	}
	eO = eI
aS:
	ad = 16
	eP = *(*int32)(unsafe.Add(a, uint32(eE-4)))
	eQ = int32(uint32(eP) >> (uint(ad) % 32))
	eR = 65535
	eS = C & eR
	eT = eQ * eS
	eU = eP & eR
	eV = int32(uint32(C) >> (uint(ad) % 32))
	eW = eS * eU
	bF = eT + eU*eV + int32(uint32(eW)>>(uint(ad)%32))
	eX = eQ * eV
	if uint32(bF) < uint32(eT) {
		goto aT
	}
	eY = eX
aU:
	eZ = 65535
	e0 = 16
	e1 = eN&eZ | bE<<(uint(e0)%32)
	e2 = f - 3
	mk = *(*int32)(unsafe.Add(a, uint32(e+e2<<2)))
	e3 = e1 + mk
	e4 = eW&eZ | bF<<(uint(e0)%32)
	e5 = e3 + e4
	ae = e5
	E = e2
	af = eO + int32(uint32(bE)>>(uint(ad)%32)) + int32(uint32(bF)>>(uint(ad)%32)) + eY + base.B2i32(uint32(e3) < uint32(e1)) + base.B2i32(uint32(e5) < uint32(e4))
	goto f
Q:
	bC = 2
	eD = f - bC
	mi = *(*int32)(unsafe.Add(a, uint32(e+eD<<(uint(bC)%32))))
	mj = *(*int32)(unsafe.Add(a, uint32(e+f<<(uint(bC)%32)-4)))
	ae = mi
	E = eD
	af = mj
	goto f
P:
	eC = f - 1
	mh = *(*int32)(unsafe.Add(a, uint32(e+eC<<2)))
	ae = mh
	E = eC
	af = 0
	goto f
S:
	ec = d6 + 65536
	goto T
U:
	es = er + 65536
	goto V
W:
	eu = et + 65536
	goto X
aR:
	eO = eI + 65536
	goto aS
aT:
	eY = eX + 65536
	goto aU
Y:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	ag = 16
	e7 = int32(uint32(e6) >> (uint(ag) % 32))
	aH = 65535
	e8 = e6 & aH
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	fa = int32(uint32(e9) >> (uint(ag) % 32))
	fb = e9 & aH
	fc = int32(uint32(aD) >> (uint(ag) % 32))
	fd = aD & aH
	fe = int32(uint32(C) >> (uint(ag) % 32))
	ff = C & aH
	bG = af
	bH = ae
	F = E<<2 + e - ag
	fg = E + 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 16
	fh = int32(uint32(bG) >> (uint(G) % 32))
	fi = fh * e8
	fj = 65535
	fk = bG & fj
	fl = fk * e8
	bI = fi + fk*e7 + int32(uint32(fl)>>(uint(G)%32))
	fm = int32(uint32(bH) >> (uint(G) % 32))
	fn = fm * fb
	fo = bH & fj
	fp = fo * fb
	bJ = fn + fo*fa + int32(uint32(fp)>>(uint(G)%32))
	fq = fm * fa
	if uint32(bJ) < uint32(fn) {
		goto aW
	}
	fr = fq
aX:
	fs = fh * e7
	if uint32(bI) < uint32(fi) {
		goto aY
	}
	ft = fs
aZ:
	fu = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bK = 16
	fv = int32(uint32(fu) >> (uint(bK) % 32))
	fw = fv * aG
	fx = fu & 65535
	fy = fx * aG
	bL = fw + fx*aF + int32(uint32(fy)>>(uint(bK)%32))
	fz = aF * fv
	if uint32(bL) < uint32(fw) {
		goto a0
	}
	fA = fz
a1:
	fB = *(*int32)(unsafe.Add(a, uint32(F+8)))
	H = 16
	fC = int32(uint32(fB) >> (uint(H) % 32))
	fD = fC * ff
	fE = 65535
	fF = fB & fE
	fG = fF * ff
	bM = fD + fF*fe + int32(uint32(fG)>>(uint(H)%32))
	fH = *(*int32)(unsafe.Add(a, uint32(F+12)))
	fI = int32(uint32(fH) >> (uint(H) % 32))
	fJ = fI * fd
	fK = fH & fE
	fL = fK * fd
	bN = fJ + fK*fc + int32(uint32(fL)>>(uint(H)%32))
	fM = fC * fe
	if uint32(bM) < uint32(fD) {
		goto a2
	}
	fN = fM
a3:
	fO = fc * fI
	if uint32(bN) < uint32(fJ) {
		goto a4
	}
	fP = fO
a5:
	ah = 65535
	I = 16
	fQ = fy&ah | bL<<(uint(I)%32)
	ml = *(*int32)(unsafe.Add(a, uint32(F)))
	fR = fQ + ml
	fS = fG&ah | bM<<(uint(I)%32)
	fT = fS + fR
	fU = fL&ah | bN<<(uint(I)%32)
	fV = fU + fT
	fW = fp&ah | bJ<<(uint(I)%32)
	bO = fW + fV
	bP = bO + (fl&ah | bI<<(uint(I)%32))
	fX = int32(uint32(bI)>>(uint(G)%32)) + int32(uint32(bJ)>>(uint(G)%32)) + fr + ft + int32(uint32(bL)>>(uint(bK)%32)) + fA + int32(uint32(bM)>>(uint(H)%32)) + int32(uint32(bN)>>(uint(H)%32)) + fN + fP + base.B2i32(uint32(fR) < uint32(fQ)) + base.B2i32(uint32(fT) < uint32(fS)) + base.B2i32(uint32(fV) < uint32(fU)) + base.B2i32(uint32(bO) < uint32(fW)) + base.B2i32(uint32(bP) < uint32(bO))
	fY = fg - 4
	if 7 < uint32(fY) {
		bG = fX
		bH = bP
		F = F - I
		fg = fY
		goto aV
	}
	bQ = fX
	bR = bP
	goto Z
aW:
	fr = fq + 65536
	goto aX
aY:
	ft = fs + 65536
	goto aZ
a0:
	fA = fz + 65536
	goto a1
a2:
	fN = fM + 65536
	goto a3
a4:
	fP = fO + 65536
	goto a5
aa:
	f6 = f5 + 65536
	goto ab
ac:
	gg = ga + 65536
	goto ad
ae:
	gl = aC
	goto af
ag:
	gm = bX - aC
	goto ah
q:
	gs = d2 - bY
	if gs <= 0 {
		goto e
	}
	if uint32(ac) < 462 {
		d2 = gs
		ac = ac + 1
		goto O
	}
	goto e
aj:
	gr = gp - 1
	if gr != 0 {
		aK = aK + 8
		gp = gr
		goto ai
	}
	goto q
al:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bt == 0 {
		d = e
		goto t
	}
	bZ = gt << 2
	if uint32(bZ) <= 32512 {
		goto a6
	}
	m.StepsLeft = b - 1
	mn = Fn16532(m, c+12, bZ)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	d = mn
t:
	gv = 2
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>1)&127)+uint32(_consts[83]))))
	gx = (gv - ai*gw) * gw
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gx * (gv - ai*gx)
	m.StepsLeft = b - 1
	gy = Fn16733(m, d, c+28, e, gt, c+20)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if mq != 0 {
		goto a7
	}
	aL = gy
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	gz = 0
	if aL == 1 {
		aw = gz
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == 1 {
		goto a9
	}
ba:
	gA = c + 16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 462 < uint32(gB) {
		goto j
	}
	gC = bu
	aj = gB
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = aj * 36
	mt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	mu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	aM = mt << (uint(mu) % 32)
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	switch n&3 - 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	b0 = d + n<<2
	gD = *(*int32)(unsafe.Add(a, uint32(b0-12)))
	b1 = 16
	gE = int32(uint32(gD) >> (uint(b1) % 32))
	gF = int32(uint32(K) >> (uint(b1) % 32))
	gG = gE * gF
	gH = 65535
	gI = K & gH
	gJ = gE * gI
	gK = gD & gH
	gL = gK * gI
	b2 = gJ + gK*gF + int32(uint32(gL)>>(uint(b1)%32))
	if uint32(b2) < uint32(gJ) {
		goto bf
	}
	gM = gG
bg:
	o = 16
	gN = *(*int32)(unsafe.Add(a, uint32(b0-8)))
	gO = int32(uint32(gN) >> (uint(o) % 32))
	aO = 65535
	gP = J & aO
	gQ = gO * gP
	gR = gN & aO
	gS = int32(uint32(J) >> (uint(o) % 32))
	gT = gR * gP
	b3 = gQ + gR*gS + int32(uint32(gT)>>(uint(o)%32))
	gU = *(*int32)(unsafe.Add(a, uint32(b0-4)))
	gV = int32(uint32(gU) >> (uint(o) % 32))
	gW = aN & aO
	gX = gV * gW
	gY = gU & aO
	gZ = int32(uint32(aN) >> (uint(o) % 32))
	g0 = gY * gW
	b4 = gX + gY*gZ + int32(uint32(g0)>>(uint(o)%32))
	g1 = gO * gS
	if uint32(b3) < uint32(gQ) {
		goto bh
	}
	g2 = g1
bi:
	g3 = gV * gZ
	if uint32(b4) < uint32(gX) {
		goto bj
	}
	g4 = g3
bk:
	b5 = 65535
	b6 = 16
	g5 = gL&b5 | b2<<(uint(b6)%32)
	g6 = n - 4
	mv = *(*int32)(unsafe.Add(a, uint32(d+g6<<2)))
	g7 = g5 + mv
	g8 = gT&b5 | b3<<(uint(b6)%32)
	g9 = g7 + g8
	ha = g0&b5 | b4<<(uint(b6)%32)
	hb = ha + g9
	al = hb
	L = g6
	am = gM + int32(uint32(b2)>>(uint(o)%32)) + int32(uint32(b3)>>(uint(o)%32)) + int32(uint32(b4)>>(uint(o)%32)) + g2 + g4 + base.B2i32(uint32(g7) < uint32(g5)) + base.B2i32(uint32(g9) < uint32(g8)) + base.B2i32(uint32(hb) < uint32(ha))
k:
	aP = int32(uint32(K) >> 16)
	aQ = K & 65535
	if 4 <= L {
		goto bl
	}
	cl = am
	cm = al
bm:
	iA = 65535
	iB = cl & iA
	iC = iB * aQ
	aS = 16
	iD = int32(uint32(cl) >> (uint(aS) % 32))
	iE = aQ * iD
	cn = iE + iB*aP + int32(uint32(iC)>>(uint(aS)%32))
	co = iC&iA + cm + cn<<(uint(aS)%32)
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	iF = co << (uint(aT) % 32)
	iG = iD * aP
	if uint32(cn) < uint32(iE) {
		goto bn
	}
	iH = iG
bo:
	cp = int32(int64((int32(uint32(cn)>>(uint(aS)%32))+iH+base.B2i32(uint32(co) < uint32(cm)))<<(uint(aT)%32)) | int64(int32(uint32(co)>>(uint(32-aT)%32))))
	cq = 16
	iI = int32(uint32(cp) >> (uint(cq) % 32))
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	iK = int32(uint32(iJ) >> (uint(cq) % 32))
	iL = iI * iK
	iM = 65535
	iN = iJ & iM
	iO = iI * iN
	iP = cp & iM
	iQ = iP * iN
	cr = iO + iP*iK + int32(uint32(iQ)>>(uint(cq)%32))
	if uint32(cr) < uint32(iO) {
		goto bp
	}
	iR = iL
bq:
	iS = 16
	iT = iQ&65535 | cr<<(uint(iS)%32)
	iU = int32(int64(iF) + int64(iT))
	iV = iF - (cp+(iR+int32(uint32(cr)>>(uint(iS)%32)))+base.B2i32(uint32(iU) < uint32(iT))+1)*aM
	if uint32(iU) < uint32(iV) {
		goto br
	}
	iW = 0
bs:
	cs = iW + iV
	if uint32(aM) <= uint32(cs) {
		goto bt
	}
	iX = cs
bu:
	iY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	ct = int32(uint32(iY) >> 24)
	if ct == 0 {
		goto u
	}
	aU = iY&16777215<<3 + 23105952
	iZ = ct
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	i0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(mB) < uint32(i0*int32(uint32(iX)>>(uint(aT)%32))) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = aj
	cu = i0
bx:
	if cu != 0 {
		goto by
	}
bz:
	av = d
	goto am
a6:
	gu = bs - (bZ+15)&-16
	m.G0 = gu
	d = gu
	goto t
a7:
	m.StepsLeft = b - 1
	mr = Fn16716(m, c+24, 1, gy)
	a = m.M
	b = m.StepsLeft
	aL = mr
	goto a8
a9:
	ms = *(*int32)(unsafe.Add(a, uint32(d)))
	if ms == 1 {
		da = aL
		goto s
	}
	goto ba
j:
	cu = 0
	goto bx
be:
	he = d + n<<2
	hf = *(*int32)(unsafe.Add(a, uint32(he-8)))
	b8 = 16
	hg = int32(uint32(hf) >> (uint(b8) % 32))
	hh = int32(uint32(K) >> (uint(b8) % 32))
	hi = hg * hh
	hj = 65535
	hk = K & hj
	hl = hg * hk
	hm = hf & hj
	hn = hm * hk
	b9 = hl + hm*hh + int32(uint32(hn)>>(uint(b8)%32))
	if uint32(b9) < uint32(hl) {
		goto bA
	}
	ho = hi
bB:
	ak = 16
	hp = *(*int32)(unsafe.Add(a, uint32(he-4)))
	hq = int32(uint32(hp) >> (uint(ak) % 32))
	hr = 65535
	hs = J & hr
	ht = hq * hs
	hu = hp & hr
	hv = int32(uint32(J) >> (uint(ak) % 32))
	hw = hs * hu
	ca = ht + hu*hv + int32(uint32(hw)>>(uint(ak)%32))
	hx = hq * hv
	if uint32(ca) < uint32(ht) {
		goto bC
	}
	hy = hx
bD:
	hz = 65535
	hA = 16
	hB = hn&hz | b9<<(uint(hA)%32)
	hC = n - 3
	mz = *(*int32)(unsafe.Add(a, uint32(d+hC<<2)))
	hD = hB + mz
	hE = hw&hz | ca<<(uint(hA)%32)
	hF = hD + hE
	al = hF
	L = hC
	am = ho + int32(uint32(b9)>>(uint(ak)%32)) + int32(uint32(ca)>>(uint(ak)%32)) + hy + base.B2i32(uint32(hD) < uint32(hB)) + base.B2i32(uint32(hF) < uint32(hE))
	goto k
bd:
	b7 = 2
	hd = n - b7
	mx = *(*int32)(unsafe.Add(a, uint32(d+hd<<(uint(b7)%32))))
	my = *(*int32)(unsafe.Add(a, uint32(d+n<<(uint(b7)%32)-4)))
	al = mx
	L = hd
	am = my
	goto k
bc:
	hc = n - 1
	mw = *(*int32)(unsafe.Add(a, uint32(d+hc<<2)))
	al = mw
	L = hc
	am = 0
	goto k
bf:
	gM = gG + 65536
	goto bg
bh:
	g2 = g1 + 65536
	goto bi
bj:
	g4 = g3 + 65536
	goto bk
bA:
	ho = hi + 65536
	goto bB
bC:
	hy = hx + 65536
	goto bD
bl:
	hG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	an = 16
	hH = int32(uint32(hG) >> (uint(an) % 32))
	aR = 65535
	hI = hG & aR
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	hK = int32(uint32(hJ) >> (uint(an) % 32))
	hL = hJ & aR
	hM = int32(uint32(aN) >> (uint(an) % 32))
	hN = aN & aR
	hO = int32(uint32(J) >> (uint(an) % 32))
	hP = J & aR
	cb = am
	cc = al
	N = L<<2 + d - an
	hQ = L + 4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 16
	hR = int32(uint32(cb) >> (uint(O) % 32))
	hS = hR * hI
	hT = 65535
	hU = cb & hT
	hV = hU * hI
	cd = hS + hU*hH + int32(uint32(hV)>>(uint(O)%32))
	hW = int32(uint32(cc) >> (uint(O) % 32))
	hX = hW * hL
	hY = cc & hT
	hZ = hY * hL
	ce = hX + hY*hK + int32(uint32(hZ)>>(uint(O)%32))
	h0 = hW * hK
	if uint32(ce) < uint32(hX) {
		goto bF
	}
	h1 = h0
bG:
	h2 = hR * hH
	if uint32(cd) < uint32(hS) {
		goto bH
	}
	h3 = h2
bI:
	h4 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cf = 16
	h5 = int32(uint32(h4) >> (uint(cf) % 32))
	h6 = h5 * aQ
	h7 = h4 & 65535
	h8 = h7 * aQ
	cg = h6 + h7*aP + int32(uint32(h8)>>(uint(cf)%32))
	h9 = aP * h5
	if uint32(cg) < uint32(h6) {
		goto bJ
	}
	ia = h9
bK:
	ib = *(*int32)(unsafe.Add(a, uint32(N+8)))
	P = 16
	ic = int32(uint32(ib) >> (uint(P) % 32))
	id = ic * hP
	ie = 65535
	ig = ib & ie
	ih = ig * hP
	ch = id + ig*hO + int32(uint32(ih)>>(uint(P)%32))
	ii = *(*int32)(unsafe.Add(a, uint32(N+12)))
	ij = int32(uint32(ii) >> (uint(P) % 32))
	ik = ij * hN
	il = ii & ie
	im = il * hN
	ci = ik + il*hM + int32(uint32(im)>>(uint(P)%32))
	in = ic * hO
	if uint32(ch) < uint32(id) {
		goto bL
	}
	io = in
bM:
	ip = hM * ij
	if uint32(ci) < uint32(ik) {
		goto bN
	}
	iq = ip
bO:
	ao = 65535
	Q = 16
	ir = h8&ao | cg<<(uint(Q)%32)
	mA = *(*int32)(unsafe.Add(a, uint32(N)))
	is = ir + mA
	it = ih&ao | ch<<(uint(Q)%32)
	iu = it + is
	iv = im&ao | ci<<(uint(Q)%32)
	iw = iv + iu
	ix = hZ&ao | ce<<(uint(Q)%32)
	cj = ix + iw
	ck = cj + (hV&ao | cd<<(uint(Q)%32))
	iy = int32(uint32(cd)>>(uint(O)%32)) + int32(uint32(ce)>>(uint(O)%32)) + h1 + h3 + int32(uint32(cg)>>(uint(cf)%32)) + ia + int32(uint32(ch)>>(uint(P)%32)) + int32(uint32(ci)>>(uint(P)%32)) + io + iq + base.B2i32(uint32(is) < uint32(ir)) + base.B2i32(uint32(iu) < uint32(it)) + base.B2i32(uint32(iw) < uint32(iv)) + base.B2i32(uint32(cj) < uint32(ix)) + base.B2i32(uint32(ck) < uint32(cj))
	iz = hQ - 4
	if 7 < uint32(iz) {
		cb = iy
		cc = ck
		N = N - Q
		hQ = iz
		goto bE
	}
	cl = iy
	cm = ck
	goto bm
bF:
	h1 = h0 + 65536
	goto bG
bH:
	h3 = h2 + 65536
	goto bI
bJ:
	ia = h9 + 65536
	goto bK
bL:
	io = in + 65536
	goto bM
bN:
	iq = ip + 65536
	goto bO
bn:
	iH = iG + 65536
	goto bo
bp:
	iR = iL + 65536
	goto bq
br:
	iW = aM
	goto bs
bt:
	iX = cs - aM
	goto bu
u:
	i2 = gC - ct
	if i2 <= 0 {
		goto j
	}
	if uint32(aj) < 462 {
		gC = i2
		aj = aj + 1
		goto bb
	}
	goto j
bw:
	i1 = iZ - 1
	if i1 != 0 {
		aU = aU + 8
		iZ = i1
		goto bv
	}
	goto u
by:
	aV = cu
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = 2
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV)>>1)&127)+uint32(_consts[83]))))
	i5 = (i3 - aV*i4) * i4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i5 * (i3 - i5*aV)
	mC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	i6 = Fn16733(m, d, c+28, d, mC, c+20)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if mE != 0 {
		goto bQ
	}
	aW = i6
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW
	if aW == 1 {
		aw = gz
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 1 {
		goto bS
	}
bT:
	i7 = c + 16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 462 < uint32(i8) {
		goto l
	}
	i9 = bu
	ap = i8
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = ap * 36
	mH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	mI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	aX = mH << (uint(mI) % 32)
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	switch p&3 - 1 {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	cv = d + p<<2
	ja = *(*int32)(unsafe.Add(a, uint32(cv-12)))
	cw = 16
	jb = int32(uint32(ja) >> (uint(cw) % 32))
	jc = int32(uint32(S) >> (uint(cw) % 32))
	jd = jb * jc
	je = 65535
	jf = S & je
	jg = jb * jf
	jh = ja & je
	ji = jh * jf
	cx = jg + jh*jc + int32(uint32(ji)>>(uint(cw)%32))
	if uint32(cx) < uint32(jg) {
		goto bY
	}
	jj = jd
bZ:
	q = 16
	jk = *(*int32)(unsafe.Add(a, uint32(cv-8)))
	jl = int32(uint32(jk) >> (uint(q) % 32))
	aZ = 65535
	jm = R & aZ
	jn = jl * jm
	jo = jk & aZ
	jp = int32(uint32(R) >> (uint(q) % 32))
	jq = jo * jm
	cy = jn + jo*jp + int32(uint32(jq)>>(uint(q)%32))
	jr = *(*int32)(unsafe.Add(a, uint32(cv-4)))
	js = int32(uint32(jr) >> (uint(q) % 32))
	jt = aY & aZ
	ju = js * jt
	jv = jr & aZ
	jw = int32(uint32(aY) >> (uint(q) % 32))
	jx = jv * jt
	cz = ju + jv*jw + int32(uint32(jx)>>(uint(q)%32))
	jy = jl * jp
	if uint32(cy) < uint32(jn) {
		goto b0
	}
	jz = jy
b1:
	jA = js * jw
	if uint32(cz) < uint32(ju) {
		goto b2
	}
	jB = jA
b3:
	cA = 65535
	cB = 16
	jC = ji&cA | cx<<(uint(cB)%32)
	jD = p - 4
	mJ = *(*int32)(unsafe.Add(a, uint32(d+jD<<2)))
	jE = jC + mJ
	jF = jq&cA | cy<<(uint(cB)%32)
	jG = jE + jF
	jH = jx&cA | cz<<(uint(cB)%32)
	jI = jH + jG
	ar = jI
	T = jD
	as = jj + int32(uint32(cx)>>(uint(q)%32)) + int32(uint32(cy)>>(uint(q)%32)) + int32(uint32(cz)>>(uint(q)%32)) + jz + jB + base.B2i32(uint32(jE) < uint32(jC)) + base.B2i32(uint32(jG) < uint32(jF)) + base.B2i32(uint32(jI) < uint32(jH))
m:
	a0 = int32(uint32(S) >> 16)
	a1 = S & 65535
	if 4 <= T {
		goto b4
	}
	cQ = as
	cR = ar
b5:
	k6 = 65535
	k7 = cQ & k6
	k8 = k7 * a1
	a3 = 16
	k9 = int32(uint32(cQ) >> (uint(a3) % 32))
	la = a1 * k9
	cS = la + k7*a0 + int32(uint32(k8)>>(uint(a3)%32))
	cT = k8&k6 + cR + cS<<(uint(a3)%32)
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	lb = cT << (uint(a4) % 32)
	lc = k9 * a0
	if uint32(cS) < uint32(la) {
		goto b6
	}
	ld = lc
b7:
	cU = int32(int64((int32(uint32(cS)>>(uint(a3)%32))+ld+base.B2i32(uint32(cT) < uint32(cR)))<<(uint(a4)%32)) | int64(int32(uint32(cT)>>(uint(32-a4)%32))))
	cV = 16
	le = int32(uint32(cU) >> (uint(cV) % 32))
	lf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	lg = int32(uint32(lf) >> (uint(cV) % 32))
	lh = le * lg
	li = 65535
	lj = lf & li
	lk = le * lj
	ll = cU & li
	lm = ll * lj
	cW = lk + ll*lg + int32(uint32(lm)>>(uint(cV)%32))
	if uint32(cW) < uint32(lk) {
		goto b8
	}
	ln = lh
b9:
	lo = 16
	lp = lm&65535 | cW<<(uint(lo)%32)
	lq = int32(int64(lb) + int64(lp))
	lr = lb - (cU+(ln+int32(uint32(cW)>>(uint(lo)%32)))+base.B2i32(uint32(lq) < uint32(lp))+1)*aX
	if uint32(lq) < uint32(lr) {
		goto ca
	}
	ls = 0
cb:
	cX = ls + lr
	if uint32(aX) <= uint32(cX) {
		goto cc
	}
	lt = cX
cd:
	lu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	cY = int32(uint32(lu) >> 24)
	if cY == 0 {
		goto v
	}
	a5 = lu&16777215<<3 + 23105952
	lv = cY
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	lw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(mP) < uint32(lw*int32(uint32(lt)>>(uint(a4)%32))) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = ap
	cZ = lw
cg:
	if cZ != 0 {
		aV = cZ
		goto bP
	}
	goto bz
bQ:
	m.StepsLeft = b - 1
	mF = Fn16716(m, c+24, 1, i6)
	a = m.M
	b = m.StepsLeft
	aW = mF
	goto bR
bS:
	mG = *(*int32)(unsafe.Add(a, uint32(d)))
	if mG == 1 {
		da = aW
		goto s
	}
	goto bT
l:
	cZ = 0
	goto cg
bX:
	jL = d + p<<2
	jM = *(*int32)(unsafe.Add(a, uint32(jL-8)))
	cD = 16
	jN = int32(uint32(jM) >> (uint(cD) % 32))
	jO = int32(uint32(S) >> (uint(cD) % 32))
	jP = jN * jO
	jQ = 65535
	jR = S & jQ
	jS = jN * jR
	jT = jM & jQ
	jU = jT * jR
	cE = jS + jT*jO + int32(uint32(jU)>>(uint(cD)%32))
	if uint32(cE) < uint32(jS) {
		goto ch
	}
	jV = jP
ci:
	aq = 16
	jW = *(*int32)(unsafe.Add(a, uint32(jL-4)))
	jX = int32(uint32(jW) >> (uint(aq) % 32))
	jY = 65535
	jZ = R & jY
	j0 = jX * jZ
	j1 = jW & jY
	j2 = int32(uint32(R) >> (uint(aq) % 32))
	j3 = jZ * j1
	cF = j0 + j1*j2 + int32(uint32(j3)>>(uint(aq)%32))
	j4 = jX * j2
	if uint32(cF) < uint32(j0) {
		goto cj
	}
	j5 = j4
ck:
	j6 = 65535
	j7 = 16
	j8 = jU&j6 | cE<<(uint(j7)%32)
	j9 = p - 3
	mN = *(*int32)(unsafe.Add(a, uint32(d+j9<<2)))
	ka = j8 + mN
	kb = j3&j6 | cF<<(uint(j7)%32)
	kc = ka + kb
	ar = kc
	T = j9
	as = jV + int32(uint32(cE)>>(uint(aq)%32)) + int32(uint32(cF)>>(uint(aq)%32)) + j5 + base.B2i32(uint32(ka) < uint32(j8)) + base.B2i32(uint32(kc) < uint32(kb))
	goto m
bW:
	cC = 2
	jK = p - cC
	mL = *(*int32)(unsafe.Add(a, uint32(d+jK<<(uint(cC)%32))))
	mM = *(*int32)(unsafe.Add(a, uint32(d+p<<(uint(cC)%32)-4)))
	ar = mL
	T = jK
	as = mM
	goto m
bV:
	jJ = p - 1
	mK = *(*int32)(unsafe.Add(a, uint32(d+jJ<<2)))
	ar = mK
	T = jJ
	as = 0
	goto m
bY:
	jj = jd + 65536
	goto bZ
b0:
	jz = jy + 65536
	goto b1
b2:
	jB = jA + 65536
	goto b3
ch:
	jV = jP + 65536
	goto ci
cj:
	j5 = j4 + 65536
	goto ck
b4:
	kd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	at = 16
	ke = int32(uint32(kd) >> (uint(at) % 32))
	a2 = 65535
	kf = kd & a2
	kg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	kh = int32(uint32(kg) >> (uint(at) % 32))
	ki = kg & a2
	kj = int32(uint32(aY) >> (uint(at) % 32))
	kk = aY & a2
	kl = int32(uint32(R) >> (uint(at) % 32))
	km = R & a2
	cG = as
	cH = ar
	U = T<<2 + d - at
	kn = T + 4
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 16
	ko = int32(uint32(cG) >> (uint(V) % 32))
	kp = ko * kf
	kq = 65535
	kr = cG & kq
	ks = kr * kf
	cI = kp + kr*ke + int32(uint32(ks)>>(uint(V)%32))
	kt = int32(uint32(cH) >> (uint(V) % 32))
	ku = kt * ki
	kv = cH & kq
	kw = kv * ki
	cJ = ku + kv*kh + int32(uint32(kw)>>(uint(V)%32))
	kx = kt * kh
	if uint32(cJ) < uint32(ku) {
		goto cm
	}
	ky = kx
cn:
	kz = ko * ke
	if uint32(cI) < uint32(kp) {
		goto co
	}
	kA = kz
cp:
	kB = *(*int32)(unsafe.Add(a, uint32(U+4)))
	cK = 16
	kC = int32(uint32(kB) >> (uint(cK) % 32))
	kD = kC * a1
	kE = kB & 65535
	kF = kE * a1
	cL = kD + kE*a0 + int32(uint32(kF)>>(uint(cK)%32))
	kG = a0 * kC
	if uint32(cL) < uint32(kD) {
		goto cq
	}
	kH = kG
cr:
	kI = *(*int32)(unsafe.Add(a, uint32(U+8)))
	W = 16
	kJ = int32(uint32(kI) >> (uint(W) % 32))
	kK = kJ * km
	kL = 65535
	kM = kI & kL
	kN = kM * km
	cM = kK + kM*kl + int32(uint32(kN)>>(uint(W)%32))
	kO = *(*int32)(unsafe.Add(a, uint32(U+12)))
	kP = int32(uint32(kO) >> (uint(W) % 32))
	kQ = kP * kk
	kR = kO & kL
	kS = kR * kk
	cN = kQ + kR*kj + int32(uint32(kS)>>(uint(W)%32))
	kT = kJ * kl
	if uint32(cM) < uint32(kK) {
		goto cs
	}
	kU = kT
ct:
	kV = kj * kP
	if uint32(cN) < uint32(kQ) {
		goto cu
	}
	kW = kV
cv:
	au = 65535
	X = 16
	kX = kF&au | cL<<(uint(X)%32)
	mO = *(*int32)(unsafe.Add(a, uint32(U)))
	kY = kX + mO
	kZ = kN&au | cM<<(uint(X)%32)
	k0 = kZ + kY
	k1 = kS&au | cN<<(uint(X)%32)
	k2 = k1 + k0
	k3 = kw&au | cJ<<(uint(X)%32)
	cO = k3 + k2
	cP = cO + (ks&au | cI<<(uint(X)%32))
	k4 = int32(uint32(cI)>>(uint(V)%32)) + int32(uint32(cJ)>>(uint(V)%32)) + ky + kA + int32(uint32(cL)>>(uint(cK)%32)) + kH + int32(uint32(cM)>>(uint(W)%32)) + int32(uint32(cN)>>(uint(W)%32)) + kU + kW + base.B2i32(uint32(kY) < uint32(kX)) + base.B2i32(uint32(k0) < uint32(kZ)) + base.B2i32(uint32(k2) < uint32(k1)) + base.B2i32(uint32(cO) < uint32(k3)) + base.B2i32(uint32(cP) < uint32(cO))
	k5 = kn - 4
	if 7 < uint32(k5) {
		cG = k4
		cH = cP
		U = U - X
		kn = k5
		goto cl
	}
	cQ = k4
	cR = cP
	goto b5
cm:
	ky = kx + 65536
	goto cn
co:
	kA = kz + 65536
	goto cp
cq:
	kH = kG + 65536
	goto cr
cs:
	kU = kT + 65536
	goto ct
cu:
	kW = kV + 65536
	goto cv
b6:
	ld = lc + 65536
	goto b7
b8:
	ln = lh + 65536
	goto b9
ca:
	ls = aX
	goto cb
cc:
	lt = cX - aX
	goto cd
v:
	ly = i9 - cY
	if ly <= 0 {
		goto l
	}
	if uint32(ap) < 462 {
		i9 = ly
		ap = ap + 1
		goto bU
	}
	goto l
cf:
	lx = lv - 1
	if lx != 0 {
		a5 = a5 + 8
		lv = lx
		goto ce
	}
	goto v
an:
	lz = 1
	goto ao
ap:
	lA = 17
	goto aq
ar:
	c0 = lz
	goto as
at:
	lC = g - (c4+15)&-16
	m.G0 = lC
	Y = lC
	goto au
av:
	base.MemoryFill(m, ba, int32(0), a9)
	goto aw
ax:
	lG = Y + lE<<2
	mV = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = mV & int32(int64(lH<<(uint(lF)%32))^int64(lH))
	goto ay
az:
	m.StepsLeft = b - 1
	mW = Fn16735(m, g+16)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	lI = 0
	m.StepsLeft = b - 1
	lJ = Fn16735(m, g+16)
	a = m.M
	b = m.StepsLeft
	lK = c1 + 1
	if uint32(a8) < uint32(lK) {
		goto cw
	}
	c8 = lK
cx:
	if uint32(c8) <= uint32(lJ) {
		bb = lI
		goto g
	}
	c9 = lJ
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = base.I32_rem_u_s(c1, c9)
	if mX == 0 {
		goto cz
	}
cA:
	m.StepsLeft = b - 1
	lL = Fn16735(m, g+16)
	a = m.M
	b = m.StepsLeft
	if uint32(lL) < uint32(c8) {
		c9 = lL
		goto cy
	}
	bb = lI
	goto g
cw:
	c8 = a8
	goto cx
cz:
	m.StepsLeft = b - 1
	mY = Fn16736(m, ba, av, c9, Y, v, a7, c5)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 0 {
		goto aE
	}
	goto cA
aD:
	bb = 0
	goto g
aF:
	m.StepsLeft = b - 1
	Fn16533(m, lN)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto aG
M:
	lQ = 3
	goto N
}
func Fn17056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aI, b, ab, G, v, w, H, s, x, I, ac, y, aJ, j, ad int32
	var ae, af, ag, o, ah, ai, aj, ak, J, z, K, L, aK, N, aL, aM int32
	var aN, al, am, O, an, aO, ao, ap, aP, aQ, P, aq, ar, e, f, d int32
	var g, h, k, Q, B, as, p, R, t, C, aR, S, T, at, au, aS int32
	var aT, aU, D, E, F, aV, aW, av, aw, ax, U, V, aX, ay, aY, az int32
	var aA, q, aB, l, W, aC, aZ, a0, X, aD, a1, u, n, r, a2, A int32
	var a3, aE, aF, Y, aG, Z, aH, a4, aa, a5, a6, a7, a8, a9, ba, bb int32
	var bc int32
	var bd int64
	_, _, _, _ = aL, aP, aS, aZ
	i = 0
	aI = m.G0
	b = aI - 240
	m.G0 = b
	ab = -1
	G = i
	v = i
	w = i
	H = i
	s = i
	x = i
	I = i
	ac = i
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ab != 1 {
		goto g
	}
	e = G
	f = v
	d = w
	g = H
	h = x
	k = I
	Q = ac
h:
	if Q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l1
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	as = base.B2i32(l2 != B) & base.B2i32(B < e)
	p = s
	R = B
	t = B
	C = e
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if as&1 == 0 {
		U = p
		V = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	aR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b + 208
	S = 0
	T = base.B2i32(aR != S) & base.B2i32(S < C)
	if T != 0 {
		goto k
	}
	at = S
l:
	if T != 0 {
		goto m
	}
	au = 0
n:
	m.StepsLeft = c - 1
	aS = Fn15824(m, d, at, au, b+196, b+192)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aU == 4 {
		U = p
		V = t
		goto d
	}
	if g <= R {
		goto o
	}
	av = p
	aw = t
	ax = C
p:
	as = T
	p = av
	R = R + 1
	t = aw
	C = ax
	goto j
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 240
	m.StepsLeft = c
	return A
a:
	a3 = int32(m.ExcTag)
	bd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a3 == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	m.StepsLeft = c
	return 0
c:
	goto r
b:
	*(*int32)(unsafe.Add(a, _consts[84])) = h
	if d != 0 {
		goto u
	}
v:
	if r != 0 {
		goto w
	}
x:
	if Q == 0 {
		A = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	m.StepsLeft = c - 1
	Fn4510(m)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto q
e:
	switch aB - 25 {
	case 0:
		goto y
	default:
	case 3:
		u = 5
		n = q
		r = l
		goto b
	}
	if W != 0 {
		goto z
	}
	if l != 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto C
	}
	aD = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+a1)+16)) = uint8(aD)
	u = aD
	n = q
	r = l
	goto b
D:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 28 {
		goto E
	}
	aA = 1
F:
	q = D
	aB = az
	l = 0
	W = aA
	goto e
G:
	ay = 0
	aY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*uint8)(unsafe.Add(a, uint32(O+aY)+16)) = uint8(ay)
	A = ay
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = I
	m.StepsLeft = c - 1
	y = Fn17053(m, b+188, l1, l2, l5)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if y != 0 {
		goto H
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if l3 < 0 {
		goto I
	}
	if uint32(l3) < uint32(j) {
		goto J
	}
	ag = j
K:
	o = ag
L:
	if l4 < 0 {
		goto M
	}
	if uint32(l4) < uint32(j) {
		goto N
	}
	ak = j
O:
	J = ak
P:
	if uint32(j) < uint32(J+o) {
		goto Q
	}
	z = J
R:
	if z == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = y
	m.StepsLeft = c - 1
	an = Fn15811(m, 23196384, l5)
	a = m.M
	c = m.StepsLeft
	if an == -1 {
		goto T
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ap
	aP = 57623760
	aQ = *(*int32)(unsafe.Add(a, _consts[84]))
	P = b + 16
	*(*int32)(unsafe.Add(a, _consts[84])) = P
	aq = b + 12
	ar = 0
	if 0|base.B2i32(aq == ar) == ar {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = y
	goto c
I:
	ad = l3 + j
	ae = 0
	if ae < ad {
		goto V
	}
	af = ae
W:
	o = af
	goto L
V:
	af = ad
	goto W
J:
	ag = l3
	goto K
M:
	ah = l4 - o + j
	ai = 0
	if ai < ah {
		goto X
	}
	aj = ai
Y:
	J = aj
	goto P
X:
	aj = ah
	goto Y
N:
	ak = l4
	goto O
Q:
	z = j - o
	goto R
S:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto Z
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) < uint32(aK) {
		al = K
		am = L
		goto aa
	}
	N = L
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = y
	m.StepsLeft = c - 1
	aL = Fn5067(m, l0, N, 0)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = aN
	am = N
aa:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto G
	}
	A = 0
	goto c
Z:
	N = 0
	goto ab
T:
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	if aO == 28 {
		goto ac
	}
	ao = 1
ad:
	A = ao
	goto c
ac:
	ao = 2
	goto ad
ae:
	e = z
	f = 74432848
	d = an
	g = o
	h = aQ
	k = y
	Q = ap
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aq
	goto ae
i:
	u = 0
	n = s
	r = 0
	goto b
af:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	q = U
	aB = aX
	l = V
	W = 0
	goto e
d:
	goto af
k:
	at = b + 204
	goto l
m:
	au = b + 200
	goto n
o:
	if t == 0 {
		goto ag
	}
	E = p
	F = t
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	m.StepsLeft = c - 1
	aV = Fn17057(m, l0, b+208, 4, F)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		U = E
		V = F
		goto d
	}
	av = E
	aw = F
	ax = C - 1
	goto p
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	m.StepsLeft = c - 1
	D = Fn15811(m, l5, 23196384)
	a = m.M
	c = m.StepsLeft
	if D == -1 {
		goto D
	}
	E = D
	F = D
	goto ah
E:
	aA = 2
	goto F
y:
	u = 4
	n = q
	r = l
	goto b
z:
	u = W
	n = q
	r = l
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	aC = 0
	m.StepsLeft = c - 1
	aZ = Fn17057(m, l0, aC, aC, l)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
C:
	u = 0
	n = q
	r = l
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	m.StepsLeft = c - 1
	Fn24569(m, d)
	a = m.M
	c = m.StepsLeft
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = k
	m.StepsLeft = c - 1
	Fn24569(m, r)
	a = m.M
	c = m.StepsLeft
	goto x
s:
	aE = int32(bd)
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = b + 12
	Z = 0
	aH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if base.B2i32(aH == Z)|base.B2i32(aG == Z) == Z {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if aa != 0 {
		goto ak
	}
	m.StepsLeft = c - 1
	Fn24344(m, Y, aF)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a4 == aG {
		goto al
	}
	aa = 0
am:
	goto aj
al:
	aa = aH
	goto am
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ab = aa
	G = a7
	v = a9
	w = a8
	H = a6
	s = bb
	x = ba
	I = a5
	ac = aF
	goto f
}
func Fn18298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, b8, e, b9, aM, aN, aO, aP, aQ, aR, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var O, a2, af, ag, ah, ai, aj, ak, al, am, o, an, ao, x, y, z int32
	var A, ap, a3, a4, a5, aq, a6, ar, a7, ca, cb, t, f, i, p, r int32
	var B, C, D, as, a8, a9, ba, at, bb, au, bc, cc, cd, u, h, g int32
	var q, s, bd, be, av, bf, P, bg, bh, ce, bi, bj, bk, c, cf, bl int32
	var bm, bn, d, aw, bo, cg, bp, ch, ci, cj, E, F, bq, v, br, l int32
	var bs, bt, ax, bu, bv, ay, bw, bx, ck, by, cl, cm, az, bz, bA, bB int32
	var cn, bC, co, cp, G, bD, j, bE, cq, bF, bG, bH, bI, bJ, bK, aA int32
	var cr, bL, cs, ct, aB, bM, aC, aD, bN, cu, bO, cv, cw, cx, H, I int32
	var bP, w, bQ, n, bR, bS, aE, bT, bU, aF, bV, bW, cy, bX, cz, cA int32
	var aG, bY, bZ, b0, cB, b1, cC, cD, J, b2, k, b3, cE, aH, aI, aJ int32
	var Q, cF, b4, cG, cH, aK, b5, b6, cI, cJ, K, cK, cL, R, S, L int32
	var b7, aL int32
	_ = cf
	N = 0
	b8 = m.G0
	e = b8 - 192
	m.G0 = e
	b9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if N < b9 {
		aL = N
		goto l
	}
	if l5 != 0 {
		goto z
	}
A:
	if l3 != -1 {
		goto B
	}
	aN = 0
C:
	if l1 != -1 {
		goto D
	}
	aO = 0
E:
	aP = l4 & 4096
	aQ = 8
	aR = 0
	T = aR
	U = aR
	V = l2
	W = l0
	X = aN
	Y = aO
	Z = l2
	aa = l0
	ab = l2
	ac = l0
	ad = N
	ae = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = T
	aT = U
	aU = V
	aV = -1
	aW = W
	aX = X
	aY = Y
	aZ = Z
	a0 = aa
	a1 = ab
	O = ad
	a2 = ae
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = aS
	ag = aT
	ah = aU
	ai = aV
	aj = -1
	ak = aW
	al = aX
	am = aY
	o = aZ
	an = a0
	ao = a1
	x = a2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= aj {
		t = af
		f = aj
		i = ak
		p = am
		r = an
		goto o
	}
	y = af
	z = ak
	A = am
	ap = an
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != A {
		goto I
	}
J:
	if y != 0 {
		goto K
	}
	t = 0
	f = -1
	i = z
	p = A
	r = ap
o:
	if 0 <= ai {
		u = ag
		h = ah
		g = ai
		q = al
		s = ao
		goto p
	}
	B = ag
	C = ah
	D = al
	as = ao
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != D {
		goto M
	}
N:
	if B != 0 {
		goto O
	}
	u = 0
	h = C
	g = -1
	q = D
	s = as
p:
	if g == f {
		goto P
	}
	if f < 0 {
		L = -1
		goto e
	}
	if g < 0 {
		L = 1
		goto e
	}
	ce = base.B2i32(f&2147481600 != 55296)
	if f&2147481600 != 55296 {
		c = f
		goto c
	}
	if f&1024 == 0 {
		goto Q
	}
	bj = i - 4
	if uint32(bj) < uint32(r) {
		c = f
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if bk&64512 != 55296 {
		c = f
		goto c
	}
	c = f + bk<<10 - 56613888
c:
	cf = base.B2i32(g&2147481600 != 55296)
	if g&2147481600 != 55296 {
		d = g
		goto d
	}
	if g&1024 == 0 {
		goto R
	}
	bm = h - 4
	if uint32(bm) < uint32(s) {
		d = g
		goto d
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if bn&64512 != 55296 {
		d = g
		goto d
	}
	d = g + bn<<10 - 56613888
d:
	if t != 0 {
		goto q
	}
	aw = e + 188
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo
	if uint32(c) <= 55295 {
		goto S
	}
	if uint32(c) <= 65535 {
		goto T
	}
	if 1114111 < uint32(c) {
		E = 3596
		goto f
	}
	if 919551 < uint32(c) {
		E = 13368
		goto f
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[85]))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ci<<1)+uint32(_consts[86]))))
	E = c&31 + cj<<2
f:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[86]))))
	if F&8 == 0 {
		goto U
	}
	bq = int32(uint32(F)>>3) & 8190
	v = bq + 55325154
	br = int32(*(*int16)(unsafe.Add(a, uint32(bq)+uint32(_consts[87]))))
	l = br & 65535
	if br < 0 {
		goto V
	}
	if l&128 == 0 {
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l&127)+uint32(_consts[88]))))
	bt = 2
	if l&256 != 0 {
		goto W
	}
	ax = v + bs<<1
X:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	bv = int32(uint32(bu)>>4) & 15
	if bv == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + bu&15<<1 + 2
	j = bv
a:
	if j < 0 {
		goto q
	}
	if ce == 0 {
		goto Y
	}
	bF = h
	bG = g
	bH = o
Z:
	bI = bF
	bJ = bG
	bK = bH
	aA = i
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = r
	if uint32(j) <= 31 {
		goto ab
	}
	if uint32(j) <= 65535 {
		goto ac
	}
	cs = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+66)) = uint16(cs)
	ct = int32(uint32(j)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(ct)
	aB = 2
r:
	bM = 1
	aC = e - -64
	aS = bM
	aT = u
	aU = bI
	aV = bJ
	aW = aC
	aX = q
	aY = aC + aB<<(uint(bM)%32)
	aZ = bK
	a0 = aC
	a1 = s
	O = aA
	a2 = x
	goto F
l:
	m.G0 = e + 192
	m.StepsLeft = b
	return aL
z:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = aM
	*(*int32)(unsafe.Add(a, uint32(l6))) = aM
	goto A
B:
	aN = l2 + l3<<1
	goto C
D:
	aO = l0 + l1<<1
	goto E
e:
	if l5 == 0 {
		aL = L
		goto l
	}
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = (ac - l0) >> (uint(b7) % 32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = (o - l2) >> (uint(b7) % 32)
	aL = L
	goto l
ad:
	b6 = 55296
	if base.B2i32(l4&32768 == 0)|base.B2i32(uint32(f) < uint32(b6))|base.B2i32(uint32(g) < uint32(b6)) != 0 {
		R = g
		S = f
		goto m
	}
	if base.B2i32(i == p)|base.B2i32(56319 < uint32(f)) == 0 {
		goto ae
	}
af:
	if base.B2i32(r == i-2)|base.B2i32(f&2147482624 != 56320) == 0 {
		goto ag
	}
ah:
	K = f - 10240
s:
	if base.B2i32(h == q)|base.B2i32(56319 < uint32(g)) == 0 {
		goto ai
	}
aj:
	if base.B2i32(s == h-2)|base.B2i32(g&2147482624 != 56320) == 0 {
		goto ak
	}
t:
	R = g - 10240
	S = K
m:
	L = S - R
	goto e
al:
	t = y
	f = a3
	i = z + 2
	p = A
	r = ap
	goto o
I:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	a4 = 0
	if a3|base.B2i32(aP == a4)&base.B2i32(A != a4) != 0 {
		goto al
	}
	goto J
K:
	a5 = y
	aq = e + 160 | aQ + y*12
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = a5 - 1
	ar = aq - 12
	a7 = *(*int32)(unsafe.Add(a, uint32(aq-20)))
	if a7 == 0 {
		a5 = a6
		aq = ar
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = a6
	z = ca
	A = cb
	ap = a7
	goto H
an:
	u = B
	h = C + 2
	g = a8
	q = D
	s = as
	goto p
M:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	a9 = 0
	if a8|base.B2i32(aP == a9)&base.B2i32(D != a9) != 0 {
		goto an
	}
	goto N
O:
	ba = B
	at = e + 128 | aQ + B*12
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ba - 1
	au = at - 12
	bc = *(*int32)(unsafe.Add(a, uint32(at-20)))
	if bc == 0 {
		ba = bb
		at = au
		goto ao
	}
	cc = *(*int32)(unsafe.Add(a, uint32(au-4)))
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	B = bb
	C = cc
	D = cd
	as = bc
	goto L
P:
	bd = 0
	if f < bd {
		L = bd
		goto e
	}
	if i == p {
		goto ap
	}
	be = 0
aq:
	if t != 0 {
		goto ar
	}
	av = i
as:
	if av == 0 {
		T = t
		U = u
		V = h
		W = i
		X = q
		Y = p
		Z = o
		aa = r
		ab = s
		ad = O
		ae = x
		goto n
	}
	if h == q {
		goto at
	}
	bf = 0
au:
	if u != 0 {
		goto av
	}
	P = h
aw:
	if P != 0 {
		goto ax
	}
	bg = ac
ay:
	if P != 0 {
		goto az
	}
	bh = o
aA:
	T = t
	U = u
	V = h
	W = i
	X = q
	Y = p
	Z = bh
	aa = r
	ab = s
	ac = bg
	ad = O
	ae = x
	goto n
ap:
	be = O
	goto aq
ar:
	av = be
	goto as
at:
	bf = x
	goto au
av:
	P = bf
	goto aw
ax:
	bg = av
	goto ay
az:
	bh = P
	goto aA
Q:
	if i == p {
		c = f
		goto c
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bi&64512 != 56320 {
		c = f
		goto c
	}
	c = f<<10 + bi - 56613888
	goto c
R:
	if h == q {
		d = g
		goto d
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bl&64512 != 56320 {
		d = g
		goto d
	}
	d = g<<10 + bl - 56613888
	goto d
q:
	if u != 0 {
		goto u
	}
	aD = e + 188
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = bN
	if uint32(d) <= 55295 {
		goto aB
	}
	if uint32(d) <= 65535 {
		goto aC
	}
	if 1114111 < uint32(d) {
		H = 3596
		goto h
	}
	if 919551 < uint32(d) {
		H = 13368
		goto h
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[85]))))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+cw<<1)+uint32(_consts[86]))))
	H = d&31 + cx<<2
h:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[86]))))
	if I&8 == 0 {
		goto aD
	}
	bP = int32(uint32(I)>>3) & 8190
	w = bP + 55325154
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(bP)+uint32(_consts[87]))))
	n = bQ & 65535
	if bQ < 0 {
		goto aE
	}
	if n&128 == 0 {
		goto i
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n&127)+uint32(_consts[88]))))
	bS = 2
	if n&256 != 0 {
		goto aF
	}
	aE = w + bR<<1
aG:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	bU = int32(uint32(bT)>>4) & 15
	if bU == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + bT&15<<1 + 2
	k = bU
b:
	if k < 0 {
		goto u
	}
	if g&2147481600 != 55296 {
		aH = f
		aI = i
		aJ = o
		Q = h
		goto v
	}
	if g&1024 == 0 {
		aH = f
		aI = i
		aJ = o
		Q = h + 2
		goto v
	}
	b3 = 2
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(i-4))))
	aH = cE
	aI = i - b3
	aJ = o - b3
	Q = h
v:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = s
	if uint32(k) <= 31 {
		goto aH
	}
	if uint32(k) <= 65535 {
		goto aI
	}
	cG = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(cG)
	cH = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cH)
	aK = 2
w:
	b5 = 1
	af = t
	ag = b5
	ah = e
	ai = -1
	aj = aH
	ak = aI
	al = e + aK<<(uint(b5)%32)
	am = p
	o = aJ
	an = r
	ao = e
	x = Q
	goto G
aJ:
	j = c ^ -1
	goto a
j:
	if c == G {
		goto aK
	}
	bD = bo
aL:
	j = bD ^ G
	goto a
S:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[86]))))
	E = c&31 + cg<<2
	goto f
T:
	if uint32(c) < 56320 {
		goto aM
	}
	bp = 0
aN:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bp)+uint32(_consts[86]))))
	E = c&31 + ch<<2
	goto f
aM:
	bp = 640
	goto aN
U:
	if F&2 == 0 {
		G = c
		goto j
	}
	G = c + base.I32_extend16_s(F)>>7
	goto j
g:
	if l&512 != 0 {
		goto aO
	}
	ay = 0
	if base.B2i32(F&2 == ay)|base.B2i32(l&16 == ay) == ay {
		goto aP
	}
	if l&2 != 0 {
		goto aQ
	}
	if l&1 == 0 {
		goto aJ
	}
	bA = 0
aR:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bA)%32))^int64(int32(-1)))&l)+uint32(_consts[88]))))
	if l&256 == 0 {
		goto aS
	}
	bC = v + bB<<2
	co = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+2)))
	G = co<<16 | cp
	goto j
V:
	if l4&7 == 0 {
		goto aT
	}
	if c == 73 {
		goto aU
	}
	if c != 304 {
		goto g
	}
	j = 105
	goto a
aT:
	if c == 73 {
		goto aV
	}
	if c != 304 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 55323504
	j = 2
	goto a
aV:
	j = 105
	goto a
aU:
	j = 305
	goto a
W:
	ax = v + bs<<(uint(bt)%32) + bt
	goto X
aO:
	j = c ^ -1
	goto a
aP:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[88]))))
	bx = 0
	if l&256 == bx {
		goto aW
	}
	by = v + bw<<2
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(by)+2)))
	az = cl<<16 | cm
aX:
	if l&1024 != 0 {
		goto aY
	}
	bz = az
aZ:
	j = c + bz
	goto a
aW:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(v+bw<<1))))
	az = ck
	goto aX
aY:
	bz = bx - az
	goto aZ
aQ:
	bA = 1
	goto aR
aS:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(v+bB<<1))))
	G = cn
	goto j
aK:
	bD = -1
	goto aL
Y:
	if f&1024 == 0 {
		bI = h
		bJ = g
		bK = o
		aA = i + 2
		goto aa
	}
	bE = 2
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	bF = h - bE
	bG = cq
	bH = o - bE
	goto Z
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if j <= 0 {
		goto x
	}
	bL = j << 1
	if bL == 0 {
		goto x
	}
	base.MemoryCopy(m, e - -64, cr, bL)
x:
	aB = j
	goto r
ac:
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(j)
	aB = 1
	goto r
u:
	goto ad
a0:
	k = d ^ -1
	goto b
k:
	if d == J {
		goto a1
	}
	b2 = bN
a2:
	k = b2 ^ J
	goto b
aB:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[86]))))
	H = d&31 + cu<<2
	goto h
aC:
	if uint32(d) < 56320 {
		goto a3
	}
	bO = 0
a4:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bO)+uint32(_consts[86]))))
	H = d&31 + cv<<2
	goto h
a3:
	bO = 640
	goto a4
aD:
	if I&2 == 0 {
		J = d
		goto k
	}
	J = d + base.I32_extend16_s(I)>>7
	goto k
i:
	if n&512 != 0 {
		goto a5
	}
	aF = 0
	if base.B2i32(I&2 == aF)|base.B2i32(n&16 == aF) == aF {
		goto a6
	}
	if n&2 != 0 {
		goto a7
	}
	if n&1 == 0 {
		goto a0
	}
	bZ = 0
a8:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bZ)%32))^int64(int32(-1)))&n)+uint32(_consts[88]))))
	if n&256 == 0 {
		goto a9
	}
	b1 = w + b0<<2
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+2)))
	J = cC<<16 | cD
	goto k
aE:
	if l4&7 == 0 {
		goto ba
	}
	if d == 73 {
		goto bb
	}
	if d != 304 {
		goto i
	}
	k = 105
	goto b
ba:
	if d == 73 {
		goto bc
	}
	if d != 304 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 55323504
	k = 2
	goto b
bc:
	k = 105
	goto b
bb:
	k = 305
	goto b
aF:
	aE = w + bR<<(uint(bS)%32) + bS
	goto aG
a5:
	k = d ^ -1
	goto b
a6:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[88]))))
	bW = 0
	if n&256 == bW {
		goto bd
	}
	bX = w + bV<<2
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+2)))
	aG = cz<<16 | cA
be:
	if n&1024 != 0 {
		goto bf
	}
	bY = aG
bg:
	k = d + bY
	goto b
bd:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(w+bV<<1))))
	aG = cy
	goto be
bf:
	bY = bW - aG
	goto bg
a7:
	bZ = 1
	goto a8
a9:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(w+b0<<1))))
	J = cB
	goto k
a1:
	b2 = -1
	goto a2
aH:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if k <= 0 {
		goto y
	}
	b4 = k << 1
	if b4 == 0 {
		goto y
	}
	base.MemoryCopy(m, e, cF, b4)
y:
	aK = k
	goto w
aI:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	aK = 1
	goto w
ae:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cI&64512 == 56320 {
		K = f
		goto s
	}
	goto af
ag:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(i-4))))
	if cJ&64512 == 55296 {
		K = f
		goto s
	}
	goto ah
ai:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cK&64512 == 56320 {
		R = g
		S = K
		goto m
	}
	goto aj
ak:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(h-4))))
	if cL&64512 == 55296 {
		R = g
		S = K
		goto m
	}
	goto t
	goto t
}
func Fn18350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, r, J, K, L, e, s, N, O, t, P, Q, R, f int32
	var S, T, u, U, V, W, g, k, X, v, Y, w, Z, aa, ab, h int32
	var l, ac, x, ad, y, ae, af, ag, i, ah, ai, z, aj, ak, al, j int32
	var A, am, B, an, ao, C, D, ap, aq, n, ar, as, o, E, p, at int32
	var au, F, G, av, aw, q, ax, ay, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	switch l2 - 22 {
	case 0:
		goto i
	default:
		c = 0
	case 5:
		goto j
	case 8:
		goto k
	case 12:
		goto l
	case 27:
		goto m
	case 28:
		goto n
	case 29:
		goto o
	case 30:
		goto p
	case 31:
		goto q
	case 33:
		goto r
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return base.I32_extend8_s(c)
r:
	o = 1
	E = 0
	p = d + 12
	m.StepsLeft = b - 1
	at = Fn18282(m, l1, E, E, p, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		c = o
		goto a
	}
	F = 0
	G = 1
	m.StepsLeft = b - 1
	av = Fn18285(m, l1, F, F, p, G, G)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if 0 <= av {
		c = o
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	ax = Fn18285(m, l1, q, q, p, 1, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = int32(uint32(ax^-1) >> 31)
	goto a
q:
	n = 0
	m.StepsLeft = b - 1
	ar = Fn18285(m, l1, n, n, d+12, 1, n)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	c = int32(uint32(ar^-1) >> 31)
	goto a
p:
	C = 0
	D = 1
	m.StepsLeft = b - 1
	ap = Fn18285(m, l1, C, C, d+12, D, D)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = int32(uint32(ap^-1) >> 31)
	goto a
o:
	B = 0
	m.StepsLeft = b - 1
	an = Fn18282(m, l1, B, B, d+12, 1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = int32(uint32(an^-1) >> 31)
	goto a
n:
	if uint32(l1) <= 55295 {
		goto s
	}
	if uint32(l1) <= 65535 {
		goto t
	}
	if 1114111 < uint32(l1) {
		j = 3596
		goto c
	}
	if 919551 < uint32(l1) {
		j = 13368
		goto c
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[85]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+ak<<1)+uint32(_consts[86]))))
	j = l1&31 + al<<2
c:
	A = 1
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(A)%32))+uint32(_consts[86]))))
	c = int32(uint32(am)>>2) & A
	goto a
m:
	if uint32(l1) <= 55295 {
		goto u
	}
	if uint32(l1) <= 65535 {
		goto v
	}
	if 1114111 < uint32(l1) {
		i = 3596
		goto d
	}
	if 919551 < uint32(l1) {
		i = 13368
		goto d
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[85]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+af<<1)+uint32(_consts[86]))))
	i = l1&31 + ag<<2
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[86]))))
	c = base.B2i32(ah&3 != 0)
	goto a
l:
	if uint32(l1) <= 55295 {
		goto w
	}
	if uint32(l1) <= 65535 {
		goto x
	}
	if 1114111 < uint32(l1) {
		h = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		h = 13368
		goto e
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[85]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aa<<1)+uint32(_consts[86]))))
	h = l1&31 + ab<<2
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[86]))))
	if l&8 == 0 {
		goto y
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8190)+uint32(_consts[87]))))
	x = int32(uint32(ac) >> 11)
z:
	c = x & 1
	goto a
j:
	if uint32(l1) <= 55295 {
		goto A
	}
	if uint32(l1) <= 65535 {
		goto B
	}
	if 1114111 < uint32(l1) {
		g = 3596
		goto f
	}
	if 919551 < uint32(l1) {
		g = 13368
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[85]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+V<<1)+uint32(_consts[86]))))
	g = l1&31 + W<<2
f:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[86]))))
	if k&8 == 0 {
		goto C
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8190)+uint32(_consts[87]))))
	v = int32(uint32(X)>>7) & 96
D:
	c = base.B2i32(v == 32)
	goto a
k:
	if uint32(l1) <= 55295 {
		goto E
	}
	if uint32(l1) <= 65535 {
		goto F
	}
	if 1114111 < uint32(l1) {
		f = 3596
		goto g
	}
	if 919551 < uint32(l1) {
		f = 13368
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[85]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+Q<<1)+uint32(_consts[86]))))
	f = l1&31 + R<<2
g:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[86]))))
	c = base.B2i32(S&3 == 2)
	goto a
i:
	if uint32(l1) <= 55295 {
		goto G
	}
	if uint32(l1) <= 65535 {
		goto H
	}
	if 1114111 < uint32(l1) {
		e = 3596
		goto h
	}
	if 919551 < uint32(l1) {
		e = 13368
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[85]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+K<<1)+uint32(_consts[86]))))
	e = l1&31 + L<<2
h:
	s = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(s)%32))+uint32(_consts[86]))))
	c = base.B2i32(N&3 == s)
	goto a
G:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[86]))))
	e = l1&31 + I<<2
	goto h
H:
	if uint32(l1) < 56320 {
		goto I
	}
	r = 0
J:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+r)+uint32(_consts[86]))))
	e = l1&31 + J<<2
	goto h
I:
	r = 640
	goto J
E:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[86]))))
	f = l1&31 + O<<2
	goto g
F:
	if uint32(l1) < 56320 {
		goto K
	}
	t = 0
L:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+t)+uint32(_consts[86]))))
	f = l1&31 + P<<2
	goto g
K:
	t = 640
	goto L
A:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[86]))))
	g = l1&31 + T<<2
	goto f
B:
	if uint32(l1) < 56320 {
		goto M
	}
	u = 0
N:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+u)+uint32(_consts[86]))))
	g = l1&31 + U<<2
	goto f
M:
	u = 640
	goto N
C:
	v = k & 96
	goto D
w:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[86]))))
	h = l1&31 + Y<<2
	goto e
x:
	if uint32(l1) < 56320 {
		goto O
	}
	w = 0
P:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+w)+uint32(_consts[86]))))
	h = l1&31 + Z<<2
	goto e
O:
	w = 640
	goto P
y:
	x = int32(uint32(l&240) >> 4)
	goto z
u:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[86]))))
	i = l1&31 + ad<<2
	goto d
v:
	if uint32(l1) < 56320 {
		goto Q
	}
	y = 0
R:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+y)+uint32(_consts[86]))))
	i = l1&31 + ae<<2
	goto d
Q:
	y = 640
	goto R
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[86]))))
	j = l1&31 + ai<<2
	goto c
t:
	if uint32(l1) < 56320 {
		goto S
	}
	z = 0
T:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+z)+uint32(_consts[86]))))
	j = l1&31 + aj<<2
	goto c
S:
	z = 640
	goto T
b:
	m.StepsLeft = b
	return 0
}
func Fn18727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, bm, ai, aj, ak, al, am, A, bn, an, bo, bp, bq, q, r int32
	var ao, B, br, ap, aq, C, ar, as, D, E, F, bs, at, d, G, h int32
	var e, j, g, i, k, bt, bu, H, au, av, I, J, bv, bw, bx, by int32
	var bz, aw, ax, bA, bB, bC, bD, bE, bF, ay, az, bG, bH, bI, bJ, bK int32
	var aA, bL, aB, aC, aD, aE, bM, bN, bO, bP, aF, aG, bQ, aH, bR, aI int32
	var aJ, c, f, aK, aL, bS, bT, bU, bV, aM, aN, l, bW, bX, K, aO int32
	var bY, n, bZ, aP, b0, b1, b2, b3, aQ, aR, o, b4, b5, L, N, aS int32
	var aT, aU, aV, p, aW, aX, aY, b6, b7, b8, O, s, aZ, P, b9, ca int32
	var t, cb, cc, cd, ce, a0, a1, cf, a2, a3, a4, a5, cg, ch, ci, cj int32
	var a6, a7, ck, a8, Q, a9, R, ba, cl, cm, cn, co, bb, bc, cp, bd int32
	var u, v, w, be, S, T, U, V, W, X, x, Y, Z, aa, ab, ac int32
	var ad, bf, bg, bh, bi, cq, bj, ae, cr, bk, bl int32
	var y, af, cs, ag, ct int64
	z = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ah <= z {
		goto y
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I64_extend_i32_u(ah) <= y {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aj = base.I32_wrap_i64(y)
	ak = *(*int32)(unsafe.Add(a, uint32(ai+aj<<4)+8))
	if y <= 0 {
		q = ak
		r = 0
		goto d
	}
	al = ai
	am = aj
	A = ak
A:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = al + am<<4
	bo = *(*int32)(unsafe.Add(a, uint32(an-16)))
	if bn != bo {
		q = A
		r = 0
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(an-12)))
	q = A
	r = base.B2i32(bp == bq)
d:
	ao = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(l2&255 == ao)|base.B2i32(B != int32(uint32(l2&240)>>4)) == ao {
		goto B
	}
	ap = z
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aq <= C {
		goto D
	}
	bj = B
	ae = C
E:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bj
	m.StepsLeft = b
	return 0
y:
	q = -1
	r = 0
	goto d
z:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	al = bm
	am = base.I32_wrap_i64(y)
	A = -1
	goto A
B:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = base.B2i32(br == l2&15)
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h & 15
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32(h&240) >> 4)
	m.StepsLeft = b
	return 1
D:
	ar = l2 & 15
	as = l0 + 8
	D = l0 + 88
	E = int32(uint32(l2&240) >> 4)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = F + C
	d = aq + F
	G = F
	h = z
	e = -1
	j = r
	g = q
	i = ap
	k = base.B2i32(bs == 0) & base.B2i32(B == 2)
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bu != 0 {
		goto G
	}
	H = D
H:
	if at <= d {
		goto I
	}
	au = H + d
J:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	I = h & 255
	if I != 0 {
		goto K
	}
	if base.B2i32(G < d)&j == 0 {
		aJ = j
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = bK - 1
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+aA<<4)+12))
	aB = d - bL
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(H+aB))))
	if aC != 49 {
		goto L
	}
	aD = 3
	aE = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch bM {
	case 0:
		aF = aE
		goto j
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bj = cq
	ae = bi
	goto E
k:
	goto O
G:
	H = bt
	goto H
I:
	au = 55394548
	goto J
e:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bh = bf + bg
	if x < bh {
		at = bh
		d = x + 1
		G = bg
		h = Y
		e = Z
		j = aa
		g = ab
		i = ac
		k = ad
		goto F
	}
	bi = bf
	goto k
f:
	x = S
	Y = 0
	Z = T
	aa = U
	ab = V
	ac = W
	ad = X
	goto e
K:
	if I == av {
		goto P
	}
	J = d - G
	if base.B2i32(I == 38)|base.B2i32(h&240 == 48) == 0 {
		goto Q
	}
	if e < J {
		bk = J
		bl = e
		goto h
	}
R:
	S = d - 1
	T = -1
	U = j
	V = g
	W = i
	X = k
	goto f
P:
	x = d
	Y = h
	Z = e
	aa = j
	ab = g
	ac = i
	ad = k
	goto e
Q:
	m.StepsLeft = b - 1
	bv = Fn18425(m, 1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bz != 0 {
		goto S
	}
	aw = as
T:
	m.StepsLeft = b - 1
	ax = Fn17717(m, bv, bx<<1+aw, J, 1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto g
	}
	if ax <= e {
		goto R
	}
	m.StepsLeft = b - 1
	bB = Fn18425(m, 1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bF != 0 {
		goto U
	}
	ay = as
V:
	az = 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	bH = Fn17683(m, bB, bD<<1+ay+e<<(uint(az)%32), bG-e, az)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI == 0 {
		bk = ax
		bl = bH + e
		goto h
	}
g:
	m.StepsLeft = b
	return 0
S:
	aw = by
	goto T
U:
	ay = bE
	goto V
l:
	aL = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch bS {
	case 0:
		aM = 1
		goto m
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = d
	f = av
	aK = aJ
	goto l
L:
	c = aB
	f = aC
	aK = 1
	goto l
n:
	if aG == 0 {
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aH = *(*int32)(unsafe.Add(a, uint32(bQ+aA<<4)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aI = d - (aH + bR)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aI + aH
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	m.StepsLeft = b
	return 1
j:
	aG = aF
	goto n
M:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aF = base.B2i32(bP == aD)
	goto j
N:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = base.B2i32(bN == aD) & base.B2i32(bO == aE)
	goto n
Y:
	aJ = 0
	goto i
a:
	if l2&255 == 0 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch b0 {
	case 0:
		aQ = 1
		goto o
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if aN == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i|(base.B2i32(c <= l)|k) != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bX != 0 {
		goto ab
	}
	K = D
ac:
	aO = c - 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K+aO))))
	switch bY - 32 {
	case 0, 6:
		goto ad
	default:
		goto a
	}
m:
	aN = aM
	goto p
W:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = base.B2i32(bV == aL)
	goto m
X:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = base.B2i32(bT == aL) & base.B2i32(bU == 0)
	goto p
ad:
	switch f&255 - 32 {
	case 0, 6:
		goto a
	default:
	}
	n = aO
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+K))))
	switch bZ - 32 {
	case 0, 6:
		goto af
	default:
		aP = n
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c - l
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aP - l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	m.StepsLeft = b
	return 1
ab:
	K = bW
	goto ac
ah:
	aP = l - 1
	goto ag
af:
	if l < n {
		n = n - 1
		goto ae
	}
	goto ah
b:
	if aK != 0 {
		goto q
	}
	aY = f & 255
	if aY != 49 {
		goto ai
	}
aj:
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	cs = int64(*(*int32)(unsafe.Add(a, uint32(l0)+280)))
	if cs <= af {
		goto ak
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	O = b8 + base.I32_wrap_i64(af)<<4
	s = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	ag = af + 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	ct = int64(*(*int32)(unsafe.Add(a, uint32(l0)+280)))
	if ag < ct {
		goto al
	}
	t = g
am:
	if s == 0 {
		goto an
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch cb {
	case 0:
		a0 = 1
		goto r
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if aR == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i|base.B2i32(c <= o) != 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b5 != 0 {
		goto aq
	}
	L = D
ar:
	N = 1
	aS = c - N
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L+aS))))
	aU = 240
	aV = 32
	if base.B2i32(aT != N)&base.B2i32(aT&aU != aV)|(base.B2i32(f&255 == N)|base.B2i32(f&aU == aV)) != 0 {
		goto b
	}
	p = aS
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+L))))
	if base.B2i32(aW != 1)&base.B2i32(aW&240 != 32) != 0 {
		aX = p
		goto at
	}
	if o < p {
		p = p - 1
		goto as
	}
	aX = o - 1
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c - o
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aX - o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = E
	m.StepsLeft = b
	return 1
o:
	aR = aQ
	goto s
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = base.B2i32(b3 == E)
	goto o
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = base.B2i32(b1 == E) & base.B2i32(b2 == ar)
	goto s
aq:
	L = b4
	goto ar
c:
	be = 0
	S = u
	T = e
	U = v
	V = w
	W = be
	X = be
	goto f
an:
	S = c - 1
	T = e
	U = 0
	V = t
	W = i
	X = k
	goto f
q:
	Q = 0
	a9 = 255
	R = f & a9
	if base.B2i32(uint32(R) < 16)|(base.B2i32(R == 32)|base.B2i32(R == a9)) != 0 {
		u = c
		v = Q
		w = g
		goto c
	}
	ba = int32(uint32(f&240) >> 4)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch cl {
	case 0:
		bb = 1
		goto t
	case 1:
		goto au
	case 2:
		goto av
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c-b6 != g {
		goto q
	}
	goto aj
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bi = b7
	goto k
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(ag)<<4)+8))
	t = ca
	goto am
u:
	if a1 != 0 {
		goto aw
	}
	a3 = 0
	if aY != 49 {
		u = c
		v = a3
		w = t
		goto c
	}
	a4 = 3
	a5 = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch cg {
	case 0:
		a6 = a5
		goto v
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = a0
	goto u
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a0 = base.B2i32(ce == P)
	goto r
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = base.B2i32(cc == P) & base.B2i32(cd == aZ)
	goto u
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a2 = c - cf
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a2 + s
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = P
	m.StepsLeft = b
	return 1
w:
	if a7 != 0 {
		goto az
	}
	u = c + s - 1
	v = a3
	w = t
	goto c
v:
	a7 = a6
	goto w
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a6 = base.B2i32(cj == a4)
	goto v
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = base.B2i32(ch == a4) & base.B2i32(ci == a5)
	goto w
az:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a8 = c - ck
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a8 + s
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	m.StepsLeft = b
	return 1
x:
	if bc == 0 {
		u = c
		v = Q
		w = g
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bd = 0
	x = c
	Y = f
	Z = c - cp
	aa = Q
	ab = g
	ac = bd
	ad = bd
	goto e
t:
	bc = bb
	goto x
au:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = base.B2i32(co == ba)
	goto t
av:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = base.B2i32(cm == ba) & base.B2i32(cn == f&15)
	goto x
}
func Fn19057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, af, G, n, H, I, J, ag, K, ah, ai, L, aj, d, ak int32
	var N, al, O, am, t, an, ao, P, u, ap, Q, e, aq, f, ar, R int32
	var o, as, v, w, S, at, au, av, aw, ax, T, i, p, ay, U, az int32
	var aA, x, aB, y, aC, aD, aE, aF, aG, aH, aI, aJ, V, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, c, a1 int32
	var z, a2, a3, A, a4, a5, W, B, a6, X, g, a7, j, a8, Y, q int32
	var r, a9, ba, C, bb, bc, bd, be, bf, k, s, bg, Z, bh, bi, D int32
	var bj, E, bk, bl, bm, bn, bo, bp, bq, br, aa, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB int32
	var ab, ac, ad, ae, h int64
	_, _, _, _, _, _, _, _ = aE, aM, aT, aV, aY, bm, bu, by
	l = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if l < 0 {
		n = l
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if base.B2i32(F < l)|base.B2i32(F <= 0) != 0 {
		n = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	G = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = G
	n = G
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	I = 0
	if base.B2i32(n != H)|base.B2i32(H <= I) == I {
		goto g
	}
	if 0 <= n {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	L = ai
h:
	aj = m.G0
	d = aj - 416
	m.G0 = d
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(ak)
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(N)
	al = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 55400692
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 23198628
	O = d + 36
	m.StepsLeft = b - 1
	Fn17177(m, O)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = -2
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = t
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = t
	ao = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+156)) = uint16(ao)
	P = d + 200
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(P))) = 55398780
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = u
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = 55396452
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(ap)
	Q = 55400552
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = Q
	*(*uint8)(unsafe.Add(a, uint32(d)+216)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = Q
	e = d + 248
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(u)
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e))) = 55393716
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23198628
	f = d + 344
	ar = 16
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(ar)
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = 55391088
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+408)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = o
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = d + 376
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < as {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	if v == 0 {
		goto i
	}
	w = l1 + 288
	S = d + 8
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32, int32, int32))(m, v, w, S, l2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18960(m, d+156, w, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ax {
		goto b
	}
	T = 4
	i = l1 + T
	m.StepsLeft = b - 1
	p = Fn19042(m, S|T, w, i, 0, l2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+196))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	m.StepsLeft = b - 1
	x = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, U, i, 0, p, l2)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+192))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if 0 < aC {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, i, 0, p+x, l2)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+188))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, V, i, 0, x+aI+p, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn18589(m, l1+352, f)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = aP
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 55400692
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if aQ != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	aT = Fn18591(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55393716
	m.StepsLeft = b - 1
	aV = Fn17194(m, d+252)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = 55396452
	m.StepsLeft = b - 1
	Fn18834(m, d+232)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn17194(m, O)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.G0 = d + 416
n:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA <= 0 {
		goto o
	}
f:
	m.StepsLeft = b
	return
e:
	a0 = m.G0
	c = a0 - 464
	m.G0 = c
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(a1)
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(z)
	a2 = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 55400692
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 23198628
	m.StepsLeft = b - 1
	Fn17177(m, c+36)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = -2
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = A
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = A
	a5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(a5)
	W = c + 200
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(W))) = 55398780
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = B
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 55396452
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(a6)
	X = 55400552
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = X
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = X
	g = c + 248
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(g)+68)) = uint16(B)
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(g))) = 55393716
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 23198628
	j = c + 344
	a8 = 16
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(a8)
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(j))) = 55391088
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = h
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = c + 376
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = h
	m.StepsLeft = b - 1
	r = Fn19041(m, c, l0, q, l2)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ba {
		goto c
	}
	if r == 0 {
		goto p
	}
	C = l1 + 288
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, r, C, c+8, l2)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18960(m, c+156, C, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bf {
		goto c
	}
	k = l1 + 4
	m.StepsLeft = b - 1
	s = Fn19042(m, c+12, C, k, 0, l2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	m.StepsLeft = b - 1
	D = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Z, k, 0, s, l2)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < bk {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, E, k, 0, s+D, l2)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	m.StepsLeft = b - 1
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aa, k, 0, D+bq+s, l2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn18589(m, l1+352, j)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = bx
c:
	m.StepsLeft = b - 1
	by = Fn19054(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.G0 = c + 464
	goto n
g:
	m.StepsLeft = b - 1
	J = Fn17080(m, 464)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if J == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	K = Fn19040(m, J, l0, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0)+392)) = K
		L = K
		goto h
	}
a:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto b
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.StepsLeft = b - 1
	aE = Fn18961(m, d+144, y, aD, i, p+x, l2)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+360))
	m.StepsLeft = b - 1
	Fn17082(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto c
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	bm = Fn18961(m, c+144, E, bl, k, s+D, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto r
o:
	m.StepsLeft = b - 1
	Fn18643(m, l1+4, l2)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn19243(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var ai, l, a0, a1, cG, O, cH, aj, a2, cI, ak, a3, a4, a5, a6, a7 int32
	var a8, y, al, P, r, s, z, j, am, A, t, a9, an, B, ba, C int32
	var D, E, F, k, bb, bc, ao, bd, Q, be, bf, bg, bh, bi, G, R int32
	var S, T, U, V, cJ, W, cK, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, o, ap, b, c, g, h, p, i, aq, u, v, w, H, X, bt int32
	var Y, ar, n, Z, as, bu, bv, bw, bx, by, bz, bA, d, q, cL, bB int32
	var bC, bD, bE, bF, bG, bH, at, bI, au, av, bJ, bK, bL, aa, bM, cM int32
	var bN, bO, bP, bQ, bR, aw, cN, bS, ax, bT, bU, ay, cO, bV, cP, az int32
	var cQ, bW, aA, bX, bY, aB, cR, bZ, b0, aC, cS, b1, cT, b2, b3, b4 int32
	var b5, aD, b6, b7, b8, b9, aE, cU, ca, cb, aF, cc, aG, cd, ce, ab int32
	var cV, cf, cg, ch, aH, ci, cj, ck, cl, aI, cW, cm, cn, ac, co, aJ int32
	var cp, cq, aK, aL, ad, ae, cX, cr, af, cY, cs, cZ, ct, f, cu, I int32
	var aM, aN, c0, ag, ah, cv, c1, aO, cw, cx, aP, c2, aQ, c3, cy, aR int32
	var c4, aS, aT, c5, aU, aV, cz, cA, cB, cC, cD, cE, cF, aW, aX, aY int32
	var aZ, J, K, x, L, N int32
	ai = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if a0 != 0 {
		goto q
	}
	a1 = 64
r:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+56))
	a2 = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = cI - ak
	if a2 < a3 {
		goto s
	}
	a4 = a2
t:
	if a4 == 0 {
		goto u
	}
	if aj != 0 {
		goto v
	}
	a5 = 0
w:
	a6 = ai
	a7 = a5
	a8 = 1
x:
	y = a6
	al = a8
	P = ak
	r = cG
	s = aj
	z = a3
	j = cH
	am = a7
	A = ai
	t = a1
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if al == 0 {
		goto y
	}
	if uint32(j) < uint32(O) {
		goto z
	}
	J = P
	K = r
	x = 0 - s
	L = j
	N = t
b:
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = (0 - x) & (x >> 31)
	m.StepsLeft = e
	return
q:
	a1 = a0
	goto r
s:
	a4 = aj
	goto t
u:
	a6 = ak
	a7 = ai
	a8 = 0
	goto x
v:
	a5 = -1
	goto w
g:
	o = bl
	ap = bm
	b = P
	c = bn
	g = bo
	h = bp
	p = bq
	i = am
	aq = br
	u = bs
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if ap == 0 {
		goto A
	}
	d = g - u
	if uint32(g-55204) <= 4294924443 {
		q = g&-128 | 64
		goto c
	}
	if uint32(g) < 12448 {
		q = 12400
		goto c
	}
	if uint32(g-19968) < 20902 {
		q = 30481
		goto c
	}
	if 44031 < uint32(g) {
		q = 49617
		goto c
	}
	q = g&65408 | 64
c:
	if uint32(d - -64) <= 127 {
		goto B
	}
	if base.B2i32(uint32(h) < 2)|base.B2i32(21025 < uint32(d+10513)) == 0 {
		goto C
	}
	if -64 <= d {
		goto D
	}
	if 4294956783 <= uint32(d) {
		goto E
	}
	if 4294779636 <= uint32(d) {
		goto F
	}
	cn = -187660 - d
	ac = 243
	co = base.I32_div_u_s(cn, ac)
	aJ = cn - co*ac
	cp = 0
	cq = co + base.B2i32(aJ != cp)
	aK = base.I32_div_u_s(cq, ac)
	aL = cq - aK*ac
	if aL != 0 {
		goto G
	}
	ad = cp - aK
H:
	if aJ != 0 {
		goto I
	}
	ae = 0
J:
	if 20 <= uint32(ae) {
		goto K
	}
	cX = int32(*(*int8)(unsafe.Add(a, uint32(ae)+uint32(_consts[89]))))
	cr = cX
L:
	if aL != 0 {
		goto M
	}
	af = 0
N:
	if 20 <= uint32(af) {
		goto O
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(af)+uint32(_consts[89]))))
	cs = cY
P:
	if -223 <= ad {
		goto Q
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+uint32(_consts[90]))))
	ct = cZ
R:
	f = cr | cs<<8 | ct<<16 | 553648128
a:
	cu = f >> 24
	if 67108864 <= uint32(f) {
		goto S
	}
	I = cu
T:
	if I <= h {
		goto U
	}
	cx = l + 76
	aP = I - h
	switch aP - 1 {
	case 0:
		cy = cx
		goto i
	case 1:
		aQ = cx
		goto j
	case 2:
		goto V
	default:
	}
W:
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(aP)
	aR = f >> (uint(aP<<3) % 32)
	switch h - 1 {
	case 0:
		aU = b
		aV = c
		goto k
	case 1:
		aS = b
		aT = c
		goto l
	case 2:
		goto X
	default:
		cz = b
		cA = c
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	J = cz
	K = cA
	x = g
	L = p
	N = q
	goto b
y:
	a9 = (O - j) >> 1
	if z < a9 {
		goto Z
	}
	an = a9
aa:
	if an <= 0 {
		G = y
		R = r
		S = s
		T = j
		U = A
		V = t
		goto d
	}
	B = y
	ba = an + 1
	C = r
	D = j
	E = A
	F = t
ab:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if 12287 < uint32(k) {
		G = B
		R = C
		S = k
		T = D
		U = E
		V = F
		goto d
	}
	if uint32(k) <= 32 {
		goto ac
	}
	bc = k - F
	if 127 < uint32(bc - -64) {
		G = B
		R = C
		S = k
		T = D
		U = E
		V = F
		goto d
	}
	ao = k&16256 | 64
	bd = bc - 112
ad:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	Q = 1
	be = B + Q
	bf = C + 4
	bg = E + Q
	bh = D + 2
	bi = ba - Q
	if Q < bi {
		B = be
		ba = bi
		C = bf
		D = bh
		E = bg
		F = ao
		goto ab
	}
	G = be
	R = bf
	S = k
	T = bh
	U = bg
	V = ao
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = G
	bm = 0
	bn = R
	bo = S
	bp = cJ - G
	bq = T
	br = U
	bs = V
	goto g
Z:
	an = z
	goto aa
ac:
	if k != 32 {
		goto ae
	}
	bb = F
af:
	ao = bb
	bd = k
	goto ad
ae:
	bb = 64
	goto af
z:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	cK = base.B2i32(W&64512 == 56320)
	if W&64512 == 56320 {
		goto ag
	}
	bj = s
ah:
	if W&64512 == 56320 {
		goto ai
	}
	bk = 0
aj:
	bl = y
	bm = 1
	bn = r
	bo = bj
	bp = z
	bq = j + bk
	br = cK + A
	bs = t
	goto g
ag:
	bj = W + s<<10 - 56613888
	goto ah
ai:
	bk = 2
	goto aj
ak:
	ap = 1
	b = ar
	c = w
	g = n
	h = bz
	p = by
	i = Y
	aq = bA
	u = X
	goto h
e:
	o = aW
	ap = 0
	b = aX
	c = aY
	h = aZ
	u = q
	goto h
al:
	y = bE
	al = 0
	P = b
	r = bD
	s = g
	z = bC
	j = p
	am = i
	A = aq
	t = q
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	J = cF
	K = cB
	x = cC
	L = cD
	N = cE
	goto b
am:
	cB = bu
	cC = n
	cD = as
	cE = Z
	cF = o + bw
	goto m
A:
	if uint32(O) <= uint32(p) {
		goto an
	}
	if h <= 0 {
		cB = c
		cC = g
		cD = p
		cE = u
		cF = o
		goto m
	}
	v = 0
	w = c
	H = p
	X = u
	bt = 1
ao:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	Y = v + aq
	ar = o + v
	n = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if 32 < uint32(n) {
		goto ap
	}
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	if n != 32 {
		goto aq
	}
	Z = X
ar:
	as = H + 2
	if uint32(as) < uint32(O) {
		goto as
	}
	J = o + v + 1
	K = w + 4
	x = n
	L = H + 2
	N = Z
	goto b
an:
	J = o
	K = c
	x = g
	L = p
	N = u
	goto b
ap:
	by = H + 2
	bz = h - v
	bA = Y + 1
	if n&64512 != 55296 {
		goto ak
	}
	y = o
	al = 1
	P = ar
	r = w
	s = n
	z = bz
	j = by
	am = Y
	A = bA
	t = X
	goto f
aq:
	Z = 64
	goto ar
as:
	bu = w + 4
	bv = 1
	bw = v + bv
	bx = bt - bv
	if h+bx < 2 {
		goto am
	}
	v = bw
	w = bu
	H = as
	X = Z
	bt = bx
	goto ao
B:
	cL = d - 112
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bB = 1
	bC = h - bB
	bD = c + 4
	bE = b + bB
	if g < 12288 {
		goto al
	}
	aW = bE
	aX = b
	aY = bD
	aZ = bC
	goto e
C:
	if 0 <= d {
		goto at
	}
	at = 243
	bI = -64 - d
	au = base.I32_div_u_s(bI, at)
	av = bI - au*at
	if av != 0 {
		goto au
	}
	bJ = 0 - au
av:
	bK = bJ + 80
	if av == 0 {
		goto aw
	}
	bL = bK
	aa = at - av
ax:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bL)
	if aa < 20 {
		bM = aa
		goto n
	}
	bN = aa + 13
ay:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bO = 2
	aW = b + bO
	aX = b
	aY = c + 8
	aZ = h - bO
	goto e
n:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[89]))))
	bN = cM
	goto ay
aw:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bK)
	bM = 0
	goto n
at:
	bF = d + -64
	bG = 243
	bH = base.I32_div_s(base.I32_extend16_s(bF), bG)
	bL = (bH + 208) & 65535
	aa = base.I32_extend16_s(bF - bH*bG)
	goto ax
au:
	bJ = au ^ -1
	goto av
D:
	if d <= 10512 {
		goto az
	}
	if uint32(d) <= 187659 {
		goto aA
	}
	aA = d - 187660
	bX = 243
	bY = base.I32_div_u_s(aA, bX)
	aB = aA - bY*bX
	if 20 <= uint32(aB) {
		goto aB
	}
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aB)+uint32(_consts[89]))))
	bZ = cR
aC:
	b0 = base.I32_div_u_s(aA, int32(59049))
	aC = base.I32_rem_u_s(bY, int32(243))
	if 20 <= uint32(aC) {
		goto aD
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aC)+uint32(_consts[89]))))
	b1 = cS
aE:
	if 1368640 <= uint32(d) {
		goto aF
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(b0)+uint32(_consts[89]))))
	b2 = cT
aG:
	f = bZ | b1<<8 | b2<<16 | -33554432
	goto a
az:
	bP = d + -64
	bQ = 243
	bR = base.I32_div_s(base.I32_extend16_s(bP), bQ)
	aw = base.I32_extend16_s(bP - bR*bQ)
	if 20 <= aw {
		goto aH
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(aw)+uint32(_consts[89]))))
	bS = cN
aI:
	f = bS | (bR&65535<<8 + 53248) | 33554432
	goto a
aH:
	bS = aw + 13
	goto aI
aA:
	ax = d - 10513
	bT = 243
	bU = base.I32_div_u_s(ax, bT)
	ay = ax - bU*bT
	if 20 <= uint32(ay) {
		goto aJ
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(ay)+uint32(_consts[89]))))
	bV = cO
aK:
	cP = base.I32_div_u_s(ax, int32(59049))
	az = base.I32_rem_u_s(bU&65535, int32(243))
	if 20 <= uint32(az) {
		goto aL
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[89]))))
	bW = cQ
aM:
	f = bV | (cP<<16 + 16449536) | bW<<8 | 50331648
	goto a
aJ:
	bV = ay + 13
	goto aK
aL:
	bW = az + 13
	goto aM
aB:
	bZ = aB + 13
	goto aC
aD:
	b1 = aC + 13
	goto aE
aF:
	b2 = b0 + 13
	goto aG
E:
	b3 = -64 - d
	b4 = 65535
	b5 = 243
	aD = base.I32_div_u_s(b3&b4, b5)
	b6 = b3 - aD*b5
	b7 = b6 & b4
	if b7 != 0 {
		goto aN
	}
	b8 = 0 - aD
aO:
	if b7 != 0 {
		goto aP
	}
	b9 = 0
aQ:
	aE = b9 & 65535
	if 20 <= uint32(aE) {
		goto aR
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(aE)+uint32(_consts[89]))))
	ca = cU
aS:
	f = ca | (b8<<8 + 20480) | 33554432
	goto a
aN:
	b8 = aD ^ -1
	goto aO
aP:
	b9 = 243 - b6
	goto aQ
aR:
	ca = aE + 13
	goto aS
F:
	cb = -10513 - d
	aF = 243
	cc = base.I32_div_u_s(cb, aF)
	aG = cb - cc*aF
	cd = 0
	ce = cc + base.B2i32(aG != cd)
	if aG != 0 {
		goto aT
	}
	ab = cd
aU:
	if 20 <= uint32(ab) {
		goto aV
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(ab)+uint32(_consts[89]))))
	cf = cV
aW:
	cg = 65535
	ch = 243
	aH = base.I32_div_u_s(ce&cg, ch)
	ci = ce - aH*ch
	cj = ci & cg
	if cj != 0 {
		goto aX
	}
	ck = 0 - aH
aY:
	if cj != 0 {
		goto aZ
	}
	cl = 0
a0:
	aI = cl & 65535
	if 20 <= uint32(aI) {
		goto a1
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(aI)+uint32(_consts[89]))))
	cm = cW
a2:
	f = cf | (ck<<16 + 2424832) | cm<<8 | 50331648
	goto a
aT:
	ab = aF - aG
	goto aU
aV:
	cf = ab + 13
	goto aW
aX:
	ck = aH ^ -1
	goto aY
aZ:
	cl = 243 - ci
	goto a0
a1:
	cm = aI + 13
	goto a2
G:
	ad = aK ^ -1
	goto H
I:
	ae = 243 - aJ
	goto J
K:
	cr = ae + 13
	goto L
M:
	af = 243 - aL
	goto N
O:
	cs = af + 13
	goto P
Q:
	ct = ad + 256
	goto R
S:
	I = 4
	goto T
U:
	switch I - 2 {
	case 0:
		ag = b
		ah = c
		goto o
	case 1:
		aM = b
		aN = c
		goto p
	case 2:
		goto a3
	default:
		aO = b
		cw = c
	}
a4:
	aW = aO
	aX = aO
	aY = cw
	aZ = h - I
	goto e
o:
	cv = 8
	c1 = int32(uint32(f) >> (uint(cv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(ah))) = i
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = i
	aO = ag + 2
	cw = ah + cv
	goto a4
p:
	c0 = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(aN))) = i
	ag = aM + 1
	ah = aN + 4
	goto o
a3:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aM = b + 1
	aN = c + 4
	goto p
i:
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(f)
	goto W
j:
	c3 = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(c3)
	cy = aQ + 1
	goto i
V:
	c2 = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l)+76)) = uint8(c2)
	aQ = l + 77
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	cz = aU + 1
	cA = aV + 4
	goto Y
l:
	c5 = int32(uint32(aR) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(aT))) = i
	aU = aS + 1
	aV = aT + 4
	goto k
X:
	c4 = int32(uint32(aR) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c4)
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aS = b + 1
	aT = c + 4
	goto l
}
func Fn19797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, aj, d, ak, al, am, an, ao, ap, t, aq, ar, F, g, as, j int32
	var at, c, au, G, av, H, aw, ax, ay, az, aA, I, aB, aC, J, aD int32
	var K, L, aE, N, k, aF, O, aG, aH, aI, aJ, aK, aL, aM, aN, P int32
	var Q, aO, aP, aQ, aR, aS, aT, R, S, aU, aV, aW, aX, T, aY, aZ int32
	var a0, a1, a2, U, a3, a4, h, f, u, a5, a6, V, a7, a8, a9, ba int32
	var bb, bc, bd, be, W, bf, v, X, p, Y, Z, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, aa, ab, ac, w, bu, q, x int32
	var bv, ad, y, ae, bw, bx, by, bz, bA, bB, bC, af, bD, ag, e, bE int32
	var bF, bG, bH, bI, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, r, ah, bY, bZ, b0, b1, b2, b3, b4, b5, l, b6 int32
	var A, s, b7, b8, b9, ca, ai, cb, cc, cd, n, B, ce, cf, o int32
	var C, cg, D, E, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw int64
	_, _, _, _, _, _ = am, bA, bQ, bT, b0, b3
	i = 0
	aj = m.G0
	d = aj - 544
	m.G0 = d
	ak = *(*int32)(unsafe.Add(b, uint32(l6)))
	if i < ak {
		o = i
		goto b
	}
	C = base.I64_extend_i32_s(l2)
	m.StepsLeft = a - 1
	Fn19700(m, l1, C)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn19695(m, l1, 4)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cg = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.I64_extend_i32_s(l3) <= cg {
		o = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn19700(m, l1, C)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(d)+376)) = t
	D = 4294967295
	*(*int64)(unsafe.Add(b, uint32(d)+368)) = D
	E = 0
	*(*int64)(unsafe.Add(b, uint32(d)+360)) = E
	*(*int32)(unsafe.Add(b, uint32(d)+196)) = t
	*(*int64)(unsafe.Add(b, uint32(d)+188)) = D
	*(*int64)(unsafe.Add(b, uint32(d)+180)) = E
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = t
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(d))) = E
	m.StepsLeft = a - 1
	Fn19700(m, l1, C)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < ar {
		n = i
		goto e
	}
	F = l0 + 460
	g = i
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ch = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = base.I32_wrap_i64(ch)
	if l3 <= j {
		n = g
		goto e
	}
	at = base.I32_rem_u_s(g, int32(3))
	c = d + at*180
	au = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	G = Fn19794(m, c, l1, au, l3)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G == 1 {
		goto p
	}
	if G < 2 {
		goto q
	}
	J = g + 1
	m.StepsLeft = a - 1
	ci = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l3 <= base.I32_wrap_i64(ci) {
		goto c
	}
	K = 20
	L = 3
	aE = base.I32_rem_u_s(J, L)
	N = 180
	k = d + aE*N
	aF = base.I32_rem_u_s(g+2, L)
	O = d + aF*N
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	aH = Fn19794(m, k, l1, aG, l3)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aJ
	m.StepsLeft = a - 1
	cj = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if l3 <= base.I32_wrap_i64(cj) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	aM = Fn19794(m, O, l1, aL, l3)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto s
	}
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if P <= 0 {
		goto f
	}
	Q = P - 1
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = Q
	aO = *(*int32)(unsafe.Add(b, uint32(k+K+Q<<2)))
	aP = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(aO+aP))
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	aS = Fn19794(m, O, l1, aR, l3)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto t
	}
s:
	aX = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aX
c:
	T = c + 20
	aY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(b, uint32(T+aY<<2)))
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(aZ+a0))
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	U = a2 << 2
	a3 = *(*int32)(unsafe.Add(b, uint32(T+U)))
	a4 = *(*int32)(unsafe.Add(b, uint32(c+U+100)))
	h = J
	f = a3
	u = a4
g:
	m.StepsLeft = a - 1
	ck = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if base.B2i32(2 < u)|base.B2i32(l3 <= base.I32_wrap_i64(ck)) == 0 {
		goto u
	}
v:
	q = h
	x = f
w:
	m.StepsLeft = a - 1
	cp = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ad = base.I32_wrap_i64(cp)
	if l3 <= ad {
		e = x
		goto h
	}
	y = x
	ae = ad
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bw = Fn19702(m, l1)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	by = Fn17679(m, l0+612, bw)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		e = y
		goto h
	}
	m.StepsLeft = a - 1
	bA = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cq = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	af = base.I32_wrap_i64(cq) + (y - ae)
	m.StepsLeft = a - 1
	cr = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ag = base.I32_wrap_i64(cr)
	if ag < l3 {
		y = af
		ae = ag
		goto x
	}
	e = af
h:
	m.StepsLeft = a - 1
	cs = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if base.B2i32(e <= 0)|base.B2i32(l3 <= base.I32_wrap_i64(cs)) != 0 {
		l = e
		goto d
	}
	bF = base.I32_rem_u_s(q, int32(3))
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	bH = Fn19794(m, d+bF*180, l1, bG, l3)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 < bH {
		goto i
	}
	m.StepsLeft = a - 1
	z = Fn19702(m, l1)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bK = Fn17679(m, F, z)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto i
	}
	if z == 3631 {
		goto y
	}
	r = e
	ah = z
z:
	if ah != 3654 {
		l = r
		goto d
	}
	m.StepsLeft = a - 1
	bY = Fn19697(m, l1)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b0 = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY == 3654 {
		l = r
		goto d
	}
	m.StepsLeft = a - 1
	cv = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b3 = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cw = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	l = base.I32_wrap_i64(cw) + (r - base.I32_wrap_i64(cv))
d:
	if l <= 0 {
		goto j
	}
	A = l
k:
	s = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	if -1 <= s {
		goto A
	}
B:
	m.StepsLeft = a - 1
	b8 = Fn17604(m, l4, s+1, l6)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	ai = ca
C:
	cb = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	*(*int32)(unsafe.Add(b, uint32(cb+ai<<2))) = A + j
	cc = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	*(*int32)(unsafe.Add(b, uint32(l4)+4)) = cc + 1
j:
	cd = *(*int32)(unsafe.Add(b, uint32(l6)))
	if cd <= 0 {
		g = q
		goto o
	}
	n = q
e:
	B = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	if 0 < B {
		goto D
	}
	if 0 < l3 {
		o = n
		goto b
	}
E:
	o = n - 1
b:
	m.G0 = d + 544
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
p:
	H = c + 20
	aw = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(b, uint32(H+aw<<2)))
	ay = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(ax+ay))
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+12))
	I = aA << 2
	aB = *(*int32)(unsafe.Add(b, uint32(H+I)))
	aC = *(*int32)(unsafe.Add(b, uint32(c+I+100)))
	h = g + 1
	f = aB
	u = aC
	goto g
q:
	h = g
	f = 0
	u = 0
	goto g
f:
	R = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if R <= 0 {
		goto c
	}
	S = R - 1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = S
	aU = *(*int32)(unsafe.Add(b, uint32(c+K+S<<2)))
	aV = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(aU+aV))
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
u:
	a6 = base.I32_rem_u_s(h, int32(3))
	V = d + a6*180
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	a8 = Fn19794(m, V, l1, a7, l3)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 < a8 {
		goto l
	}
	if f != 0 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	cl = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bc = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = base.I32_rem_u_s(h+1, int32(3))
	W = f + j
	m.StepsLeft = a - 1
	cm = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = base.I32_wrap_i64(cm) - base.I32_wrap_i64(cl)
	X = l3 - (W + v)
	if X <= 0 {
		w = v
		goto m
	}
	p = v
	Y = X
	Z = bc
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bg = Fn19702(m, l1)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bi = Fn17679(m, l0+156, Z)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	bk = Fn17679(m, l0+308, bg)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	m.StepsLeft = a - 1
	bn = Fn19794(m, d+be*180, l1, bm, l3)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(p+W))
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 < bn {
		w = p
		goto m
	}
n:
	m.StepsLeft = a - 1
	cn = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	co = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aa = base.I32_wrap_i64(co) - base.I32_wrap_i64(cn)
	ab = aa + p
	ac = Y - aa
	if 0 < ac {
		p = ab
		Y = ac
		Z = br
		goto H
	}
	w = ab
m:
	q = h + base.B2i32(f <= 0)
	x = w + f
	goto w
l:
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(f+j))
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto v
F:
	ba = *(*int32)(unsafe.Add(b, uint32(V)+4))
	if 2 < ba {
		goto l
	}
	goto G
i:
	m.StepsLeft = a - 1
	Fn19700(m, l1, base.I64_extend_i32_s(e+j))
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	A = e
	goto k
y:
	m.StepsLeft = a - 1
	bM = Fn19697(m, l1)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bO = Fn17679(m, F, bM)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bQ = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bO != 0 {
		A = e
		goto k
	}
	m.StepsLeft = a - 1
	ct = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bT = Fn19696(m, l1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cu = Fn19699(m, l1)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bW = Fn19702(m, l1)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	r = base.I32_wrap_i64(cu) + (e - base.I32_wrap_i64(ct))
	ah = bW
	goto z
A:
	b7 = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if s < b7 {
		ai = s
		goto C
	}
	goto B
D:
	ce = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	cf = *(*int32)(unsafe.Add(b, uint32(ce+B<<2-4)))
	if cf < l3 {
		o = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4)+4)) = B - 1
	goto E
}
func Fn19962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, D, E, e, ai, o, k, F, aj, ak, p, G, H, I, J, u int32
	var K, L, N, q, g, O, P, v, Q, r, al, am, R, S, w, s int32
	var f, h, an, ao, T, ap, aq, U, t, ar, V, i, W, x, y, l int32
	var as, at, au, c, av, aw, X, ax, Y, Z, z, ay, aa, az, A, aA int32
	var aB, d, n, B, ab, ac, ad, aC, aD, ae, af, C, ag, j int32
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ah {
		goto c
	}
	D = 1114111
	if base.B2i32(l2 < l1)|base.B2i32(uint32(D) < uint32(l1))|base.B2i32(uint32(D) < uint32(l2)) != 0 {
		j = 1
		goto a
	}
	E = 30
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		j = E
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))))
	if ai != 0 {
		j = E
		goto a
	}
	o = l2 + 1
	k = l1 & 31
	if k != 0 {
		goto j
	}
	r = l1
k:
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if al == l3 {
		goto l
	}
	R = -1
m:
	S = o & 4194272
	if r < S {
		goto n
	}
	ab = r
o:
	ac = o & 31
	if ac == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ad = Fn19960(m, e, ab, 1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	if ad < 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	ae = 2
	af = aD + ad<<(uint(ae)%32)
	C = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = l3
	ag = C + 4
	if uint32(ag) < uint32(af+ac<<(uint(ae)%32)) {
		C = ag
		goto p
	}
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	m.StepsLeft = b
	return
e:
	j = 7
	goto a
j:
	m.StepsLeft = b - 1
	F = Fn19960(m, e, l1, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if F < 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	p = ak + F<<2
	G = (l1 + 31) & 4194272
	if uint32(G) <= uint32(o) {
		goto q
	}
	O = 2
	P = o & 31
	if uint32(P) <= uint32(k) {
		goto c
	}
	v = p + k<<(uint(O)%32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = l3
	Q = v + 4
	if uint32(Q) < uint32(p+P<<(uint(O)%32)) {
		v = Q
		goto r
	}
	goto c
d:
	m.StepsLeft = b
	return
g:
	r = G
	goto k
q:
	H = k << 2
	I = (0 - l1) & 7
	if I != 0 {
		goto s
	}
	N = H
t:
	if uint32(k^31) < 7 {
		goto g
	}
	q = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = q + p
	*(*int32)(unsafe.Add(a, uint32(g))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(g+4))) = l3
	if uint32(q) < 96 {
		q = q + 32
		goto u
	}
	goto g
s:
	J = I
	u = H
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u+p))) = l3
	K = u + 4
	L = J - 1
	if L != 0 {
		J = L
		u = K
		goto v
	}
	N = K
	goto t
l:
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	R = am
	goto m
n:
	w = e + 144172
	s = e + 2176
	f = r
	h = R
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	if an == l3 {
		goto x
	}
y:
	if f&-1024 == 55296 {
		x = 2048
		goto f
	}
	U = e + int32(uint32(f)>>9)&8388604
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	if t == ar {
		goto z
	}
	if 0 <= t {
		x = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	m.StepsLeft = b
	return
A:
	ab = B
	goto o
b:
	B = f + 32
	if B < S {
		f = B
		h = n
		goto w
	}
	goto A
x:
	if f&2096128 == 55296 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(f)>>9)&8388604)))
	T = ao + int32(uint32(f)>>5)&63
C:
	ap = *(*int32)(unsafe.Add(a, uint32(s+T<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	if ap == aq {
		n = h
		goto b
	}
	goto y
B:
	T = int32(uint32(f)>>5) + 320
	goto C
f:
	y = s + x<<2 + int32(uint32(f)>>3)&252
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	if l == as {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(w+l>>5<<2)))
	if at != 1 {
		goto h
	}
	if 2175 < l {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	c = au + l<<2
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	n = h
	goto b
z:
	V = 5
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	if 35424 < i {
		j = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))) = i - -64
	W = 2
	base.MemoryCopy(m, s+i<<(uint(W)%32), s+t<<(uint(W)%32), int32(256))
	if i < 0 {
		j = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	x = i
	goto f
i:
	if 0 <= h {
		goto D
	}
	m.StepsLeft = b - 1
	A = Fn19960(m, e, f, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if A < 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	d = aB + A<<2
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	n = A
	goto b
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	aw = *(*int32)(unsafe.Add(a, uint32(av+l<<2)))
	if aw == l3 {
		n = h
		goto b
	}
	goto i
D:
	X = w + int32(uint32(h)>>3)&536870908
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + Y
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = w + Z>>5<<2
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = ay - Y
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	n = h
	goto b
E:
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - az
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = Z
	goto F
}
func Fn20253(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aJ, c, aK, P, Q, d, aL, aM, aN, aO, aP, aQ, aR, o, aS int32
	var q, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, x, a3, r, a4, a5 int32
	var R, y, a6, S, T, a7, U, V, h, a8, a9, ba, bb, W, bc, X int32
	var bd, i, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, Y, bz, bA, bB, bC, z, bD, s, bE int32
	var bF, Z, A, bG, aa, ab, bH, ac, ad, j, bI, bJ, bK, bL, ae, bM int32
	var af, bN, l, bO, ag, bP, bQ, bR, bS, bT, bU, ah, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ai, ck, cl, cm, cn, B, co, t, cp, cq, aj int32
	var C, cr, ak, al, cs, am, an, k, ct, cu, cv, cw, ao, cx, ap, cy int32
	var n, cz, cA, cB, cC, cD, aq, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var D, cN, cO, cP, ar, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, g, f, E, c7, c8, c9, da, db, as, dc int32
	var dd, de, df, dg, dh, di int32
	var at int64
	var p, F, au, u, G, av, H, aw, ax, ay, dj, dk, I, az, v, J float64
	var aA, K, aB, aC, aD, dl, dm, L, aE, w, N, aF, O, aG, aH, aI float64
	var dn float64
	_, _, _, _, _, _, _ = bj, bT, cC, da, dd, df, dh
	e = 0
	aJ = m.G0
	c = aJ - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aK <= e {
		goto k
	}
l:
	m.G0 = c + 192
	m.StepsLeft = b
	return
k:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(P)
	Q = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Q
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	d = c + 32
	at = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(d))) = 55441852
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+60))
	m.StepsLeft = b - 1
	cV = m.T0[cU].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, d)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	m.StepsLeft = b - 1
	m.T0[c4].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, 0, c+188, c+184, l5)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < c6 {
		goto c
	}
	g = e
	f = e
b:
	m.StepsLeft = b - 1
	E = Fn17080(m, 76)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if E != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	as = 0
	if base.B2i32(g == as)|base.B2i32(f == as) != 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if dc != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
c:
	m.StepsLeft = b - 1
	dd = Fn20190(m, d)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	df = Fn17194(m, c+56)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn17194(m, c+120)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn20214(m, aP, c+120)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = o
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = q
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if aU == 0 {
		goto r
	}
s:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aY == 0 {
		g = e
		f = e
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if base.F64_gt(base.F64_add(l1, float64(3.1536e+10)), p) == 0 {
		g = e
		f = e
		goto b
	}
	if a0 != 0 {
		g = e
		f = e
		goto b
	}
t:
	F = base.F64_add(base.F64_add(p, base.F64_convert_i32_s(o)), base.F64_convert_i32_s(q))
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if a1 <= 0 {
		goto u
	}
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a2 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(r-22) <= 6 {
		goto w
	}
	T = 7
	a7 = base.I32_div_s(r+6, T)
	if uint32(r-29) < uint32(T) {
		goto x
	}
	U = a7
y:
	V = U
z:
	m.StepsLeft = b - 1
	h = Fn17080(m, 32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if h != 0 {
		goto A
	}
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = c + 56
	m.StepsLeft = b - 1
	Fn20214(m, bc, X)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn17080(m, 88)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if i != 0 {
		goto C
	}
D:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	if o != bm {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, p, 0, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if bs == 0 {
		goto E
	}
F:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if bw == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if by != 0 {
		goto d
	}
G:
	dj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(dj, base.F64_add(p, float64(3.1536e+10))) == 0 {
		goto d
	}
	dk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	bA = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	I = base.F64_add(base.F64_add(dk, base.F64_convert_i32_s(bz)), base.F64_convert_i32_s(bA))
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bB <= 0 {
		goto H
	}
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bC {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(s-22) <= 6 {
		goto J
	}
	ab = 7
	bH = base.I32_div_s(s+6, ab)
	if uint32(s-29) < uint32(ab) {
		goto K
	}
	ac = bH
L:
	ad = ac
M:
	m.StepsLeft = b - 1
	j = Fn17080(m, 32)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if j != 0 {
		goto N
	}
O:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = c + 56
	m.StepsLeft = b - 1
	Fn20214(m, bM, af)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn17080(m, 88)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if l != 0 {
		goto P
	}
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, l, l1, bV, bW, 1, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto e
	}
	dl = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_gt(dl, l1) != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+68))
	if o != b2 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if q == b4 {
		ar = l
		goto g
	}
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+60))
	m.StepsLeft = b - 1
	ca = m.T0[b9].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, l1, 1, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if cd == 0 {
		goto R
	}
S:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if ch == 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if cj != 0 {
		goto f
	}
T:
	dm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	L = base.F64_add(base.F64_add(dm, base.F64_convert_i32_s(ck)), base.F64_convert_i32_s(cl))
	cm = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cm <= 0 {
		goto U
	}
V:
	cn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cn {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t-22) <= 6 {
		goto W
	}
	al = 7
	cs = base.I32_div_s(t+6, al)
	if uint32(t-29) < uint32(al) {
		goto X
	}
	am = cs
Y:
	an = am
Z:
	m.StepsLeft = b - 1
	k = Fn17080(m, 32)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if k != 0 {
		goto aa
	}
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = c + 56
	m.StepsLeft = b - 1
	Fn20214(m, cx, ap)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn17080(m, 88)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if n != 0 {
		goto ac
	}
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, n, l1, cE, cF, 0, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto ae
	}
af:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
f:
	D = 0
	if i == D {
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	g = D
	f = 0
	goto b
ah:
	if base.F64_gt(base.F64_add(l1, float64(3.1536e+10)), p) == 0 {
		g = e
		f = e
		goto b
	}
	goto t
r:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if aW != 0 {
		goto ah
	}
	goto s
u:
	au = float64(8.64e+07)
	u = base.F64_floor(base.F64_div(F, au))
	G = base.F64_sub(F, base.F64_mul(u, au))
	if base.F64_lt(G, float64(0)) != 0 {
		goto ai
	}
	if base.F64_ge(G, float64(8.64e+07)) == 0 {
		goto aj
	}
	av = float64(1)
ak:
	H = base.F64_add(u, av)
	if base.F64_eq(H, u) != 0 {
		goto al
	}
	aw = base.F64_add(F, base.F64_mul(H, float64(-8.64e+07)))
am:
	ax = H
	ay = aw
an:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = base.I32_trunc_sat_f64_s(ay)
	m.StepsLeft = b - 1
	Fn20208(m, base.I32_trunc_sat_f64_s(ax), c+28, c+24, c+20, c+16, c+12, l5)
	a = m.M
	b = m.StepsLeft
	goto v
ai:
	av = float64(-1)
	goto ak
aj:
	ax = u
	ay = G
	goto an
al:
	aw = float64(0)
	goto am
w:
	if x&3 != 0 {
		y = 0
		goto h
	}
	a4 = base.I32_rem_s(x, int32(100))
	if a4 != 0 {
		y = 12
		goto h
	}
	a5 = base.I32_rem_s(x, int32(400))
	if a5 != 0 {
		goto ao
	}
	R = 12
ap:
	y = R
h:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(y+a3)+uint32(_consts[98]))))
	if a6 < r+7 {
		goto aq
	}
	S = 4
ar:
	V = S
	goto z
ao:
	R = 0
	goto ap
aq:
	S = -1
	goto ar
x:
	U = -1
	goto y
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = 55441916
	goto B
C:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bi = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	bj = Fn20224(m, i, X, o, bg, h, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto D
g:
	m.StepsLeft = b - 1
	Fn20214(m, i, c+120)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = cS
	g = ar
	f = i
	goto b
E:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if bu != 0 {
		goto G
	}
	goto F
H:
	az = float64(8.64e+07)
	v = base.F64_floor(base.F64_div(I, az))
	J = base.F64_sub(I, base.F64_mul(v, az))
	if base.F64_lt(J, float64(0)) != 0 {
		goto as
	}
	if base.F64_ge(J, float64(8.64e+07)) == 0 {
		goto at
	}
	aA = float64(1)
au:
	K = base.F64_add(v, aA)
	if base.F64_eq(K, v) != 0 {
		goto av
	}
	aB = base.F64_add(I, base.F64_mul(K, float64(-8.64e+07)))
aw:
	aC = K
	aD = aB
ax:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = base.I32_trunc_sat_f64_s(aD)
	m.StepsLeft = b - 1
	Fn20208(m, base.I32_trunc_sat_f64_s(aC), c+28, c+24, c+20, c+16, c+12, l5)
	a = m.M
	b = m.StepsLeft
	goto I
as:
	aA = float64(-1)
	goto au
at:
	aC = v
	aD = J
	goto ax
av:
	aB = float64(0)
	goto aw
J:
	if z&3 != 0 {
		A = 0
		goto i
	}
	bE = base.I32_rem_s(z, int32(100))
	if bE != 0 {
		A = 12
		goto i
	}
	bF = base.I32_rem_s(z, int32(400))
	if bF != 0 {
		goto ay
	}
	Z = 12
az:
	A = Z
i:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(A+bD)+uint32(_consts[98]))))
	if bG < s+7 {
		goto aA
	}
	aa = 4
aB:
	ad = aa
	goto M
ay:
	Z = 0
	goto az
aA:
	aa = -1
	goto aB
K:
	ac = -1
	goto L
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(j))) = 55441916
	goto O
P:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	bT = Fn20224(m, l, af, bP, bQ, j, bR-1, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto Q
R:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if cf != 0 {
		goto T
	}
	goto S
U:
	aE = float64(8.64e+07)
	w = base.F64_floor(base.F64_div(L, aE))
	N = base.F64_sub(L, base.F64_mul(w, aE))
	if base.F64_lt(N, float64(0)) != 0 {
		goto aC
	}
	if base.F64_ge(N, float64(8.64e+07)) == 0 {
		goto aD
	}
	aF = float64(1)
aE:
	O = base.F64_add(w, aF)
	if base.F64_eq(O, w) != 0 {
		goto aF
	}
	aG = base.F64_add(L, base.F64_mul(O, float64(-8.64e+07)))
aG:
	aH = O
	aI = aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = base.I32_trunc_sat_f64_s(aI)
	m.StepsLeft = b - 1
	Fn20208(m, base.I32_trunc_sat_f64_s(aH), c+28, c+24, c+20, c+16, c+12, l5)
	a = m.M
	b = m.StepsLeft
	goto V
aC:
	aF = float64(-1)
	goto aE
aD:
	aH = w
	aI = N
	goto aH
aF:
	aG = float64(0)
	goto aG
W:
	if B&3 != 0 {
		C = 0
		goto j
	}
	cp = base.I32_rem_s(B, int32(100))
	if cp != 0 {
		C = 12
		goto j
	}
	cq = base.I32_rem_s(B, int32(400))
	if cq != 0 {
		goto aI
	}
	aj = 12
aJ:
	C = aj
j:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(C+co)+uint32(_consts[98]))))
	if cr < t+7 {
		goto aK
	}
	ak = 4
aL:
	an = ak
	goto Z
aI:
	aj = 0
	goto aJ
aK:
	ak = -1
	goto aL
X:
	am = -1
	goto Y
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(k))) = 55441916
	goto ab
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(i)+80))
	cB = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	cC = Fn20224(m, n, ap, o, q, k, cA-1, cB)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ad
ae:
	dn = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_le(dn, p) == 0 {
		ar = n
		goto g
	}
	goto af
ag:
	g = D
	f = 0
	goto b
n:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	Fn20214(m, cX, c+120)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c2
	g = e
	f = e
	goto b
o:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	da = Fn20217(m, E, c+120, c8, c9)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto c
}
func Fn20790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, s, bz, bA, bB, bC, aj, ak, c, d, z, e, al, A, B, C int32
	var am, D, an, E, ao, ap, aq, ar, t, as, at, au, av, bD, aw, F int32
	var ax, u, ay, az, f, g, G, h, aA, H, I, J, aB, K, aC, L int32
	var aD, aE, aF, aG, v, aH, aI, aJ, aK, bE, aL, N, aM, aN, aO, aP int32
	var i, j, O, k, aQ, P, Q, R, aR, S, aS, T, aT, aU, aV, aW int32
	var w, aX, aY, aZ, a0, bF, a1, U, a2, a3, a4, l, n, V, o, a5 int32
	var W, X, Y, a6, Z, a7, aa, a8, a9, ba, bb, x, bc, bd, be, bf int32
	var bG, bg, ab, bh, bi, bj, p, q, ac, r, bk, ad, ae, af, bl, ag int32
	var bm, ah, bn, bo, bp, bq, y, br, bs, bt, bu, bH, bv, ai, bw, bx int32
	by = m.G0
	s = by - 16
	m.G0 = s
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bz != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aj == 10000 {
		goto c
	}
	F = aj
d:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	u = l0 + 128
	ay = F + ax
	if ay == 10000 {
		goto e
	}
	N = ay
f:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = N
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aN)
	aO = N + aM
	if aO == 10000 {
		goto g
	}
	U = aO
h:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+109)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l4
	a3 = U + a2
	if a3 == 10000 {
		goto i
	}
	ab = a3
j:
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+115)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	bi = ab + bh
	if bi == 10000 {
		goto k
	}
	ai = bi
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ai
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(bw)
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bx)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ai + bw
	m.G0 = s + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32, int32))(m, l0, s+12)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	ak = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = l0 + 136
	z = 10000
	e = 0
	al = -1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d-4)))
	C = *(*int32)(unsafe.Add(a, uint32(d-8)))
	am = base.B2i32(c < C) & base.B2i32(C < z)
	if am != 0 {
		goto o
	}
	D = z
p:
	an = base.B2i32(c < B) & base.B2i32(B < D)
	if an != 0 {
		goto q
	}
	E = D
r:
	ao = base.B2i32(c < A) & base.B2i32(A < E)
	if ao != 0 {
		goto s
	}
	ap = E
t:
	if am != 0 {
		goto u
	}
	aq = al
v:
	if an != 0 {
		goto w
	}
	ar = aq
x:
	if ao != 0 {
		goto y
	}
	t = ar
z:
	as = e + 3
	if as != 24 {
		d = d + 12
		z = ap
		e = as
		al = t
		goto n
	}
	if t < 0 {
		aw = c
		goto A
	}
	at = 1
	au = c + at
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = au
	*(*int32)(unsafe.Add(a, uint32(l0+128+t<<2))) = au
	av = ak + at
	if av != 24 {
		ak = av
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aw = bD
A:
	F = aw + 1
	goto d
o:
	D = C
	goto p
q:
	E = B
	goto r
s:
	ap = A
	goto t
u:
	aq = e
	goto v
w:
	ar = e + 1
	goto x
y:
	t = e + 2
	goto z
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	az = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	g = l0 + 136
	G = 10000
	h = 0
	aA = -1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g-4)))
	J = *(*int32)(unsafe.Add(a, uint32(g-8)))
	aB = base.B2i32(f < J) & base.B2i32(J < G)
	if aB != 0 {
		goto D
	}
	K = G
E:
	aC = base.B2i32(f < I) & base.B2i32(I < K)
	if aC != 0 {
		goto F
	}
	L = K
G:
	aD = base.B2i32(f < H) & base.B2i32(H < L)
	if aD != 0 {
		goto H
	}
	aE = L
I:
	if aB != 0 {
		goto J
	}
	aF = aA
K:
	if aC != 0 {
		goto L
	}
	aG = aF
M:
	if aD != 0 {
		goto N
	}
	v = aG
O:
	aH = h + 3
	if aH != 24 {
		g = g + 12
		G = aE
		h = aH
		aA = v
		goto C
	}
	if v < 0 {
		aL = f
		goto P
	}
	aI = 1
	aJ = f + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u+v<<2))) = aJ
	aK = az + aI
	if aK != 24 {
		az = aK
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aL = bE
P:
	N = aL + 1
	goto f
D:
	K = J
	goto E
F:
	L = I
	goto G
H:
	aE = H
	goto I
J:
	aF = h
	goto K
L:
	aG = h + 1
	goto M
N:
	v = h + 2
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	aP = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	j = 0
	O = 10000
	k = l0 + 136
	aQ = -1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(k-4)))
	R = *(*int32)(unsafe.Add(a, uint32(k-8)))
	aR = base.B2i32(i < R) & base.B2i32(R < O)
	if aR != 0 {
		goto S
	}
	S = O
T:
	aS = base.B2i32(i < Q) & base.B2i32(Q < S)
	if aS != 0 {
		goto U
	}
	T = S
V:
	aT = base.B2i32(P < T) & base.B2i32(i < P)
	if aT != 0 {
		goto W
	}
	aU = T
X:
	if aR != 0 {
		goto Y
	}
	aV = aQ
Z:
	if aS != 0 {
		goto aa
	}
	aW = aV
ab:
	if aT != 0 {
		goto ac
	}
	w = aW
ad:
	aX = j + 3
	if aX != 24 {
		j = aX
		O = aU
		k = k + 12
		aQ = w
		goto R
	}
	if w < 0 {
		a1 = i
		goto ae
	}
	aY = 1
	aZ = i + aY
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aZ
	*(*int32)(unsafe.Add(a, uint32(u+w<<2))) = aZ
	a0 = aP + aY
	if a0 != 24 {
		aP = a0
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	a1 = bF
ae:
	U = a1 + 1
	goto h
S:
	S = R
	goto T
U:
	T = Q
	goto V
W:
	aU = P
	goto X
Y:
	aV = j
	goto Z
aa:
	aW = j + 1
	goto ab
ac:
	w = j + 2
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	a4 = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	n = l0 + 136
	V = 10000
	o = 0
	a5 = -1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(n-8)))
	a6 = base.B2i32(l < Y) & base.B2i32(Y < V)
	if a6 != 0 {
		goto ah
	}
	Z = V
ai:
	a7 = base.B2i32(X < Z) & base.B2i32(l < X)
	if a7 != 0 {
		goto aj
	}
	aa = Z
ak:
	a8 = base.B2i32(W < aa) & base.B2i32(l < W)
	if a8 != 0 {
		goto al
	}
	a9 = aa
am:
	if a6 != 0 {
		goto an
	}
	ba = a5
ao:
	if a7 != 0 {
		goto ap
	}
	bb = ba
aq:
	if a8 != 0 {
		goto ar
	}
	x = bb
as:
	bc = o + 3
	if bc != 24 {
		n = n + 12
		V = a9
		o = bc
		a5 = x
		goto ag
	}
	if x < 0 {
		bg = l
		goto at
	}
	bd = 1
	be = l + bd
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = be
	*(*int32)(unsafe.Add(a, uint32(u+x<<2))) = be
	bf = a4 + bd
	if bf != 24 {
		a4 = bf
		goto af
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bg = bG
at:
	ab = bg + 1
	goto j
ah:
	Z = Y
	goto ai
aj:
	aa = X
	goto ak
al:
	a9 = W
	goto am
an:
	ba = o
	goto ao
ap:
	bb = o + 1
	goto aq
ar:
	x = o + 2
	goto as
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	bj = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	q = l0 + 136
	ac = 10000
	r = 0
	bk = -1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(q-4)))
	af = *(*int32)(unsafe.Add(a, uint32(q-8)))
	bl = base.B2i32(af < ac) & base.B2i32(p < af)
	if bl != 0 {
		goto aw
	}
	ag = ac
ax:
	bm = base.B2i32(ae < ag) & base.B2i32(p < ae)
	if bm != 0 {
		goto ay
	}
	ah = ag
az:
	bn = base.B2i32(ad < ah) & base.B2i32(p < ad)
	if bn != 0 {
		goto aA
	}
	bo = ah
aB:
	if bl != 0 {
		goto aC
	}
	bp = bk
aD:
	if bm != 0 {
		goto aE
	}
	bq = bp
aF:
	if bn != 0 {
		goto aG
	}
	y = bq
aH:
	br = r + 3
	if br != 24 {
		q = q + 12
		ac = bo
		r = br
		bk = y
		goto av
	}
	if y < 0 {
		bv = p
		goto aI
	}
	bs = 1
	bt = p + bs
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bt
	*(*int32)(unsafe.Add(a, uint32(u+y<<2))) = bt
	bu = bj + bs
	if bu != 24 {
		bj = bu
		goto au
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bv = bH
aI:
	ai = bv + 1
	goto l
aw:
	ag = af
	goto ax
ay:
	ah = ae
	goto az
aA:
	bo = ad
	goto aB
aC:
	bp = r
	goto aD
aE:
	bq = r + 1
	goto aF
aG:
	y = r + 2
	goto aH
}
func Fn22065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, e, bu, aB, aC, aD, bv, aE, i, d, c, f, aF, am, W, J int32
	var j, aG, aH, bw, bx, aI, s, X, by, bz, an, aJ, K, k, aK, aL int32
	var bA, bB, aM, t, Y, aN, bC, aO, D, l, aP, aQ, bD, bE, aR, u int32
	var E, bF, aS, Z, aa, aT, ao, A, aU, bG, aV, bH, g, ap, aq, bI int32
	var L, n, aW, aX, bJ, bK, aY, v, ab, bL, bM, ac, aZ, a0, N, o int32
	var a1, a2, bN, bO, a3, w, ad, F, p, a4, a5, bP, bQ, a6, x, G int32
	var bR, bS, a7, a8, a9, ae, af, ba, ar, B, bb, bT, bc, bU, h, as int32
	var at, bV, O, q, bd, be, bW, bX, bf, y, ag, bY, bZ, au, bg, av int32
	var r, bh, bi, b0, b1, bj, z, ah, b2, bk, ai, aj, bl, aw, C, bm int32
	var b3, bn, b4, ak, P, ax, b5, H, Q, R, S, T, I, U, V, ay int32
	var bo, al, az, bp, aA, bq, br, bs int32
	bt = m.G0
	e = bt - 16
	m.G0 = e
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	aD = 1
	bv = int32(uint32(aC) >> (uint(aD) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bv)
	aE = l2 + l3<<2
	i = aB + bu
	d = l2
	c = aB
	f = aC & aD
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(i) <= uint32(c))|base.B2i32(uint32(aE) <= uint32(d)) != 0 {
		goto t
	}
	if f&1 == 0 {
		goto u
	}
	if 17 <= aE-d {
		goto v
	}
	aF = 1
w:
	am = aF & 255
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if c == i {
		goto x
	}
	T = d
	I = c
	U = W
	V = am
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = U<<1 + V
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - I
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = e + 16
	m.StepsLeft = b
	return (T - l2) >> 2
p:
	d = br + 4
	c = bs
	f = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(aA))) = -1
	br = aA
	bs = bq
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(al))) = -1
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bp)
	d = al + 4
	c = az
	f = bp
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = -1
	d = ay + 8
	c = bo
	f = 0
	goto a
s:
	d = d + 4
	c = P
	f = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	T = H + 4
	I = Q
	U = R
	V = S
	goto k
x:
	if W == 0 {
		T = d
		I = c
		U = W
		V = am
		goto k
	}
	H = d
	Q = c
	R = W
	S = am
	goto j
u:
	P = c + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 43 {
		goto y
	}
	if 0 <= base.I32_extend8_s(ax) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	goto s
v:
	J = c + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aG = j - 65
	if uint32(aG&255) < 26 {
		s = aG
		goto b
	}
	if uint32((j-97)&255) <= 25 {
		goto A
	}
	if uint32((j-48)&255) <= 9 {
		goto B
	}
	switch j - 43 {
	case 0:
		s = 62
		goto b
	default:
	case 2:
		goto C
	case 4:
		goto D
	}
	aH = 253
	m.StepsLeft = b - 1
	bw = Fn22070(m, j)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		s = aH
		goto b
	}
	m.StepsLeft = b - 1
	bx = Fn22072(m, j)
	a = m.M
	b = m.StepsLeft
	if bx|base.B2i32(j == 0) != 0 {
		s = aH
		goto b
	}
	if 0 <= base.I32_extend8_s(j) {
		goto E
	}
	aI = -1
F:
	s = aI
b:
	X = s & 255
	if 252 <= uint32(X) {
		goto G
	}
	if J == i {
		al = d
		az = J
		goto l
	}
	K = c + 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aK = k - 65
	if uint32(aK&255) < 26 {
		t = aK
		goto c
	}
	if uint32((k-97)&255) <= 25 {
		goto H
	}
	if uint32((k-48)&255) <= 9 {
		goto I
	}
	switch k - 43 {
	case 0:
		t = 62
		goto c
	default:
	case 2:
		goto J
	case 4:
		goto K
	}
	aL = 253
	m.StepsLeft = b - 1
	bA = Fn22070(m, k)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		t = aL
		goto c
	}
	m.StepsLeft = b - 1
	bB = Fn22072(m, k)
	a = m.M
	b = m.StepsLeft
	if bB|base.B2i32(k == 0) != 0 {
		t = aL
		goto c
	}
	if 0 <= base.I32_extend8_s(k) {
		goto L
	}
	aM = -1
M:
	t = aM
c:
	Y = t & 255
	if uint32(Y) <= 251 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bC)
	if Y == 255 {
		goto O
	}
	if Y == 252 {
		goto P
	}
	aO = J
Q:
	d = d + 4
	c = aO
	f = 0
	goto a
t:
	aF = f
	goto w
A:
	s = j - 71
	goto b
B:
	s = j + 4
	goto b
C:
	s = 252
	goto b
D:
	s = 63
	goto b
E:
	aI = -2
	goto F
G:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if by != 0 {
		goto R
	}
	an = d
S:
	if X == 255 {
		aA = an
		bq = J
		goto q
	}
	if X == 252 {
		goto T
	}
	aJ = c
U:
	d = an
	c = aJ
	f = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bz)
	an = d + 4
	goto S
T:
	aJ = J
	goto U
V:
	D = c + 3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aP = l - 65
	if uint32(aP&255) < 26 {
		u = aP
		goto d
	}
	if uint32((l-97)&255) <= 25 {
		goto W
	}
	if uint32((l-48)&255) <= 9 {
		goto X
	}
	switch l - 43 {
	case 0:
		u = 62
		goto d
	default:
	case 2:
		goto Y
	case 4:
		goto Z
	}
	aQ = 253
	m.StepsLeft = b - 1
	bD = Fn22070(m, l)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		u = aQ
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn22072(m, l)
	a = m.M
	b = m.StepsLeft
	if bE|base.B2i32(l == 0) != 0 {
		u = aQ
		goto d
	}
	if 0 <= base.I32_extend8_s(l) {
		goto aa
	}
	aR = -1
ab:
	u = aR
d:
	E = u & 255
	if 252 <= uint32(E) {
		goto ac
	}
	Z = Y<<4 | X<<10 | int32(uint32(E)>>2)
	aa = e + 14
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ao = Z & 64512
	A = d
	aU = base.B2i32(aT == 0)
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto ae
	}
	if ao != 56320 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	g = A + 4
m:
	if D == i {
		goto ag
	}
	L = c + 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aW = n - 65
	if uint32(aW&255) < 26 {
		v = aW
		goto e
	}
	if uint32((n-97)&255) <= 25 {
		goto ah
	}
	if uint32((n-48)&255) <= 9 {
		goto ai
	}
	switch n - 43 {
	case 0:
		v = 62
		goto e
	default:
	case 2:
		goto aj
	case 4:
		goto ak
	}
	aX = 253
	m.StepsLeft = b - 1
	bJ = Fn22070(m, n)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		v = aX
		goto e
	}
	m.StepsLeft = b - 1
	bK = Fn22072(m, n)
	a = m.M
	b = m.StepsLeft
	if bK|base.B2i32(n == 0) != 0 {
		v = aX
		goto e
	}
	if 0 <= base.I32_extend8_s(n) {
		goto al
	}
	aY = -1
am:
	v = aY
e:
	ab = v & 255
	if 252 <= uint32(ab) {
		goto an
	}
	if L == i {
		goto ao
	}
	N = c + 5
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a1 = o - 65
	if uint32(a1&255) < 26 {
		w = a1
		goto f
	}
	if uint32((o-97)&255) <= 25 {
		goto ap
	}
	if uint32((o-48)&255) <= 9 {
		goto aq
	}
	switch o - 43 {
	case 0:
		w = 62
		goto f
	default:
	case 2:
		goto ar
	case 4:
		goto as
	}
	a2 = 253
	m.StepsLeft = b - 1
	bN = Fn22070(m, o)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		w = a2
		goto f
	}
	m.StepsLeft = b - 1
	bO = Fn22072(m, o)
	a = m.M
	b = m.StepsLeft
	if bO|base.B2i32(o == 0) != 0 {
		w = a2
		goto f
	}
	if 0 <= base.I32_extend8_s(o) {
		goto at
	}
	a3 = -1
au:
	w = a3
f:
	ad = w & 255
	if uint32(ad) <= 251 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bS)
	if ad == 255 {
		ay = g
		bo = N
		goto r
	}
	if ad == 252 {
		goto aw
	}
	a7 = L
ax:
	d = g + 4
	c = a7
	f = 0
	goto a
H:
	t = k - 71
	goto c
I:
	t = k + 4
	goto c
J:
	t = 252
	goto c
K:
	t = 63
	goto c
L:
	aM = -2
	goto M
N:
	if K != i {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(aN)
	d = d + 4
	c = K
	f = aN
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	d = d + 8
	c = K
	f = 0
	goto a
P:
	aO = K
	goto Q
W:
	u = l - 71
	goto d
X:
	u = l + 4
	goto d
Y:
	u = 252
	goto d
Z:
	u = 63
	goto d
aa:
	aR = -2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bF)
	if E == 255 {
		ay = d
		bo = D
		goto r
	}
	if E == 252 {
		goto ay
	}
	aS = K
az:
	d = d + 4
	c = aS
	f = 0
	goto a
ay:
	aS = D
	goto az
ae:
	if ao == 56320 {
		aV = 1023
		*(*int32)(unsafe.Add(a, uint32(d))) = Z&aV | aT&aV<<10 + 65536
		bH = 0
		*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bH)
		g = d + 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	bG = 0
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bG)
	A = A + 4
	aU = 1
	goto ad
aA:
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	g = A + 4
	goto m
af:
	if ao != 55296 {
		goto aA
	}
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(Z)
	g = A
	goto m
ag:
	ap = 0
	aq = 1
	if E&3 != 0 {
		H = g
		Q = D
		R = ap
		S = aq
		goto j
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bI != 0 {
		H = g
		Q = D
		R = ap
		S = aq
		goto j
	}
	T = g
	I = D
	U = ap
	V = aq
	goto k
ah:
	v = n - 71
	goto e
ai:
	v = n + 4
	goto e
aj:
	v = 252
	goto e
ak:
	v = 63
	goto e
al:
	aY = -2
	goto am
an:
	if E&3 == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bM)
	ac = g + 4
aD:
	if ab == 255 {
		goto aE
	}
	if ab == 252 {
		goto aF
	}
	aZ = D
aG:
	d = ac
	c = aZ
	f = 0
	goto a
aB:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bL == 0 {
		ac = g
		goto aD
	}
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	d = ac + 4
	c = L
	f = 0
	goto a
aF:
	aZ = L
	goto aG
ao:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(a0)
	d = g + 4
	c = L
	f = a0
	goto a
aH:
	a9 = 14
	ae = (ab<<8 | E<<(uint(a9)%32) | ad<<2 | int32(uint32(G)>>4)) & 65535
	af = e + a9
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ar = ae & 64512
	B = g
	bb = base.B2i32(ba == 0)
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto aJ
	}
	if ar != 56320 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	h = B + 4
n:
	if F == i {
		goto aL
	}
	O = c + 7
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bd = q - 65
	if uint32(bd&255) < 26 {
		y = bd
		goto g
	}
	if uint32((q-97)&255) <= 25 {
		goto aM
	}
	if uint32((q-48)&255) <= 9 {
		goto aN
	}
	switch q - 43 {
	case 0:
		y = 62
		goto g
	default:
	case 2:
		goto aO
	case 4:
		goto aP
	}
	be = 253
	m.StepsLeft = b - 1
	bW = Fn22070(m, q)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		y = be
		goto g
	}
	m.StepsLeft = b - 1
	bX = Fn22072(m, q)
	a = m.M
	b = m.StepsLeft
	if bX|base.B2i32(q == 0) != 0 {
		y = be
		goto g
	}
	if 0 <= base.I32_extend8_s(q) {
		goto aQ
	}
	bf = -1
aR:
	y = bf
g:
	ag = y & 255
	if 252 <= uint32(ag) {
		goto aS
	}
	if O == i {
		al = h
		az = O
		goto l
	}
	av = c + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bh = r - 65
	if uint32(bh&255) < 26 {
		z = bh
		goto h
	}
	if uint32((r-97)&255) <= 25 {
		goto aT
	}
	if uint32((r-48)&255) <= 9 {
		goto aU
	}
	switch r - 43 {
	case 0:
		z = 62
		goto h
	default:
	case 2:
		goto aV
	case 4:
		goto aW
	}
	bi = 253
	m.StepsLeft = b - 1
	b0 = Fn22070(m, r)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		z = bi
		goto h
	}
	m.StepsLeft = b - 1
	b1 = Fn22072(m, r)
	a = m.M
	b = m.StepsLeft
	if b1|base.B2i32(r == 0) != 0 {
		z = bi
		goto h
	}
	if 0 <= base.I32_extend8_s(r) {
		goto aX
	}
	bj = -1
aY:
	z = bj
h:
	ah = z & 255
	if 252 <= uint32(ah) {
		goto aZ
	}
	ai = (ag<<6 | G<<12 | ah) & 65535
	aj = e + 14
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aw = ai & 64512
	C = h
	bm = base.B2i32(bl == 0)
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 0 {
		goto a1
	}
	if aw != 56320 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	ak = C + 4
o:
	d = ak
	c = av
	f = 1
	goto a
a3:
	if G == 252 {
		goto a4
	}
	a8 = N
a5:
	d = g + 4
	c = a8
	f = 0
	goto a
ap:
	w = o - 71
	goto f
aq:
	w = o + 4
	goto f
ar:
	w = 252
	goto f
as:
	w = 63
	goto f
at:
	a3 = -2
	goto au
av:
	if N == i {
		al = g
		az = N
		goto l
	}
	F = c + 6
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	a4 = p - 65
	if uint32(a4&255) < 26 {
		x = a4
		goto i
	}
	if uint32((p-97)&255) <= 25 {
		goto a6
	}
	if uint32((p-48)&255) <= 9 {
		goto a7
	}
	switch p - 43 {
	case 0:
		x = 62
		goto i
	default:
	case 2:
		goto a8
	case 4:
		goto a9
	}
	a5 = 253
	m.StepsLeft = b - 1
	bP = Fn22070(m, p)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		x = a5
		goto i
	}
	m.StepsLeft = b - 1
	bQ = Fn22072(m, p)
	a = m.M
	b = m.StepsLeft
	if bQ|base.B2i32(p == 0) != 0 {
		x = a5
		goto i
	}
	if 0 <= base.I32_extend8_s(p) {
		goto ba
	}
	a6 = -1
bb:
	x = a6
i:
	G = x & 255
	if uint32(G) < 252 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bR)
	if G != 255 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	d = g + 8
	c = F
	f = 0
	goto a
a6:
	x = p - 71
	goto i
a7:
	x = p + 4
	goto i
a8:
	x = 252
	goto i
a9:
	x = 63
	goto i
ba:
	a6 = -2
	goto bb
aw:
	a7 = N
	goto ax
a4:
	a8 = F
	goto a5
aJ:
	if ar == 56320 {
		bc = 1023
		*(*int32)(unsafe.Add(a, uint32(g))) = ae&bc | ba&bc<<10 + 65536
		bU = 0
		*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bU)
		h = g + 4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(bT)
	B = B + 4
	bb = 1
	goto aI
bc:
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	h = B + 4
	goto n
aK:
	if ar != 55296 {
		goto bc
	}
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(ae)
	h = B
	goto n
aL:
	as = 0
	at = 1
	if G&15 != 0 {
		goto bd
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bV != 0 {
		H = h
		Q = F
		R = as
		S = at
		goto j
	}
	T = h
	I = F
	U = as
	V = at
	goto k
bd:
	H = h
	Q = F
	R = as
	S = at
	goto j
aM:
	y = q - 71
	goto g
aN:
	y = q + 4
	goto g
aO:
	y = 252
	goto g
aP:
	y = 63
	goto g
aQ:
	bf = -2
	goto aR
aS:
	if G&15 == 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(bZ)
	au = h + 4
bg:
	if ag == 255 {
		aA = au
		bq = O
		goto q
	}
	if ag == 252 {
		goto bh
	}
	bg = F
bi:
	d = au
	c = bg
	f = 0
	goto a
be:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if bY == 0 {
		au = h
		goto bg
	}
	goto bf
bh:
	bg = O
	goto bi
aT:
	z = r - 71
	goto h
aU:
	z = r + 4
	goto h
aV:
	z = 252
	goto h
aW:
	z = 63
	goto h
aX:
	bj = -2
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(b2)
	if ah == 255 {
		goto bj
	}
	if ah == 252 {
		goto bk
	}
	bk = O
bl:
	d = h + 4
	c = bk
	f = 0
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1
	d = h + 8
	c = av
	f = 0
	goto a
bk:
	bk = av
	goto bl
a1:
	if aw == 56320 {
		bn = 1023
		*(*int32)(unsafe.Add(a, uint32(h))) = ai&bn | bl&bn<<10 + 65536
		b4 = 0
		*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(b4)
		ak = h + 4
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(b3)
	C = C + 4
	bm = 1
	goto a0
bm:
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	ak = C + 4
	goto o
a2:
	if aw != 55296 {
		goto bm
	}
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(ai)
	ak = C
	goto o
y:
	if uint32(i) <= uint32(P) {
		c = P
		f = 0
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if b5 != 45 {
		c = P
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 43
	br = d
	bs = c + 2
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	goto s
}
func Fn22225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, c, G, a3, a4, H, a5, a6, ai, aj, a7, d, I, a8, a9 int32
	var ak, ba, bb, J, bc, bd, al, be, bf, K, bg, bh, am, an, bi, n int32
	var L, ao, ap, aq, bj, bk, e, o, f, bl, bm, ar, bn, N, as, r int32
	var bo, at, au, av, bp, bq, br, bs, aw, ax, s, bt, bu, bv, bw, ay int32
	var bx, by, O, bz, j, t, P, az, aA, p, aB, Q, u, aC, aD, bA int32
	var v, bB, R, S, w, T, x, U, V, W, aE, bC, bD, X, aF, bE int32
	var bF, bG, Y, aG, bH, aH, aI, bI, aJ, aK, aL, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, aM, Z, g, aa, y, bS, bT, bU, aN, z, ab, A int32
	var ac, ad, ae, af, aO, bV, bW, ag, aP, bX, bY, h, bZ, b0, aQ, b1 int32
	var b2, aR, i, b3, b4, b5, b6, aS, ah, q, aT, aU, aV, aW, B, k int32
	var b7, aX, aY, aZ, a0, a1, C, D, E, F, b8 int32
	var b9 int64
	l = 0
	a2 = m.G0
	c = a2 - 560
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-6) <= 4294967292 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 == 6 {
		goto v
	}
	ai = 1
	m.StepsLeft = b - 1
	aj = Fn710(m, H, ai)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if aj == 0 {
		a0 = ai
		a1 = H
		goto f
	}
	d = aj
w:
	I = l0 - -64
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a8 == 4 {
		goto x
	}
	ak = 2
	m.StepsLeft = b - 1
	ba = Fn717(m, I, c+4, ak)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		aY = ak
		aZ = I
		goto g
	}
y:
	J = l0 + 80
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bc == 4 {
		goto z
	}
	al = 3
	m.StepsLeft = b - 1
	be = Fn717(m, J, c, al)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		aY = al
		aZ = J
		goto g
	}
A:
	if G == 3 {
		e = a4
		o = l
		goto c
	}
	K = l0 + 96
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bg == 6 {
		goto B
	}
	am = 4
	m.StepsLeft = b - 1
	an = Fn710(m, K, am)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if an == 0 {
		a0 = am
		a1 = K
		goto f
	}
	n = an
C:
	if G != 5 {
		e = n
		o = l
		goto c
	}
	L = l0 + 112
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ao != 6 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	e = n
	o = bk
c:
	m.StepsLeft = b - 1
	f = Fn22198(m, o, 5)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bm == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ar = Fn22201(m, d, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N < 0 {
		goto F
	}
	r = N
G:
	if base.B2i32(0 <= r)&base.B2i32(uint32(r) <= uint32(ar)) != 0 {
		at = r
		goto h
	}
	m.StepsLeft = b - 1
	Fn700(m, 2, 8716190, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	m.G0 = c + 560
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn693(m, F, C, 0, E, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn692(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		C = l
		D = l
		E = 0
		F = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	C = a0
	D = a1
	E = 4
	F = 9
	goto d
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	d = a6
	goto w
g:
	C = aY
	D = aZ
	E = 0
	F = 9
	goto d
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	goto y
z:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	goto A
B:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	n = bh
	goto C
D:
	if ao == 1 {
		e = n
		o = l
		goto c
	}
	ap = 5
	m.StepsLeft = b - 1
	aq = Fn710(m, L, ap)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aq != 0 {
		e = n
		o = aq
		goto c
	}
	C = ap
	D = L
	E = 5
	F = 9
	goto d
h:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au < 0 {
		goto H
	}
	j = at
	t = au
I:
	P = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	p = j
	aB = az
	Q = t
	u = aA
	aC = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		goto K
	}
	if u&1 == 0 {
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bN = Fn22220(m, P, bM, j, -1, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	B = bN
i:
	if B == 0 {
		goto b
	}
	k = B
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b7&64 != 0 {
		goto M
	}
	aX = 262
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	goto b
E:
	at = 0
	goto h
F:
	as = ar + N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	r = as
	goto G
j:
	k = d
	goto e
k:
	Z = aM
	g = j
	aa = Y
	y = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto O
	}
	if uint32(g) < uint32(y) {
		goto P
	}
	aV = g - y
	aW = aa
Q:
	Z = 0
	g = aV
	aa = aW
	goto l
R:
	aM = 1
	goto k
S:
	m.StepsLeft = b - 1
	Fn700(m, 3, 8716190, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
H:
	av = 0
	m.StepsLeft = b - 1
	Fn24281(m, av, 8192, 8770031, av)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bq = Fn22223(m, d, f)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = bq + bs
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < ax {
		goto T
	}
	O = aw
U:
	if O < 0 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = bz
	t = O
	goto I
T:
	m.StepsLeft = b - 1
	s = Fn22214(m, d, 0, ax, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn22223(m, s, f)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw - bu
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ay&64 != 0 {
		goto m
	}
	if ay&128 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4986(m, s)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	O = by
	goto U
V:
	m.StepsLeft = b - 1
	Fn24569(m, s)
	a = m.M
	b = m.StepsLeft
	goto m
K:
	aD = c + 48
	bA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	v = m.T0[bA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, aD, 128, c+36)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if uint32(p) < uint32(v) {
		goto W
	}
	aJ = Q
	aK = u
	aL = p - v
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = aL
	aB = bJ
	Q = aJ
	u = aK
	aC = 0
	goto J
W:
	R = p
	S = p<<2 + aD
	w = Q
	T = u
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == v {
		aJ = w
		aK = T
		aL = 0
		goto X
	}
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(x) < 4352 {
		goto n
	}
	U = 126
	V = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(V) {
		goto n
	}
	W = int32(uint32(U+V) >> 1)
	aE = W << 3
	bC = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[100])))
	if uint32(x) < uint32(bC) {
		U = W
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[101])))
	if uint32(x) <= uint32(bD) {
		goto Z
	}
	V = W + 1
	goto o
p:
	if uint32(w) < uint32(X) {
		goto aa
	}
	R = R + 1
	S = S + 4
	w = w - X
	T = T | base.B2i32(x == -1)
	goto Y
n:
	X = 1
	goto p
Z:
	X = 2
	goto p
aa:
	m.StepsLeft = b - 1
	aF = Fn22223(m, e, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if uint32(t) <= uint32(aF) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[102]))
	Y = t - aF
	m.StepsLeft = b - 1
	aG = Fn5034(m, Y+17)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(b9, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	aH = aG + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH + Y
	if aC != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bI
	aM = aI
	goto k
ab:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bF&64 != 0 {
		k = e
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
	k = e
	goto e
ac:
	m.StepsLeft = b - 1
	bP = Fn22214(m, d, j, -1, f)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	B = bP
	goto i
L:
	if j != 0 {
		goto ac
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bK&64 != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	goto j
O:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, c+48, 128, c+36)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Z = 1
	y = bT
	goto l
P:
	aN = y - g
	z = 0
	ab = c + 48 + g<<2
	A = aa
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != aN {
		goto ae
	}
	aP = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32, int32, int32, int32))(m, g<<2+(c+48), aN, c+8, aP)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aV = aP
	aW = A
	goto Q
af:
	h = c + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32, int32, int32, int32))(m, c+48+g<<2, z, h, 1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aQ != 0 {
		goto ag
	}
ah:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aU - q - 16
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aT)
	k = q
	goto e
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ac) < 4352 {
		goto q
	}
	ad = 126
	ae = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(ae) {
		goto q
	}
	af = int32(uint32(ad+ae) >> 1)
	aO = af << 3
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[100])))
	if uint32(ac) < uint32(bV) {
		ad = af
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[101])))
	if uint32(ac) <= uint32(bW) {
		goto ai
	}
	ae = af + 1
	goto r
s:
	if uint32(A) < uint32(ag) {
		goto af
	}
	z = z + 1
	ab = ab + 4
	A = A - ag
	goto ad
q:
	ag = 1
	goto s
ai:
	ag = 2
	goto s
ag:
	m.StepsLeft = b - 1
	b1 = Fn21898(m, h, h, c+12, aQ)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto aj
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + ah
	goto ah
aj:
	aR = 0
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b3 - i - 16
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(aR)
	if f != 56177744 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b5 == 4 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b6 | 512
t:
	B = i
	goto i
ak:
	base.MemoryCopy(m, aS, e+16, ah)
	goto al
M:
	aX = 6
	goto N
}
func Fn23142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, c, X, y, j, Y, Z, aa, p, z, ab, ac, ad, A, ae int32
	var af, ag, ah, d, ai, q, aj, ak, al, am, an, B, C, r, s, t int32
	var u, ao, ap, D, E, v, aq, ar, F, as, G, f, at, H, I, au int32
	var av, aw, ax, ay, az, aA, J, n, aB, aC, aD, aE, aF, aG, aH, aI int32
	var K, L, N, aJ, aK, aL, aM, w, aN, O, aO, aP, aQ, aR, aS, aT int32
	var P, aU, aV, aW, aX, aY, aZ, a0, Q, a1, k, h, a2, x, a3, R int32
	var a4, S, T, a5, U, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, e int32
	var o, bg, bh, V, bi, bj, bk, bl, bm, bn, bo, bp, bq, g int32
	var l, br, bs, bt, bu, bv int64
	_, _ = bg, bk
	i = 0
	W = m.G0
	c = W - 272
	m.G0 = c
	m.StepsLeft = b - 1
	X = Fn24556(m, l1)
	a = m.M
	b = m.StepsLeft
	y = 2
	m.StepsLeft = b - 1
	j = Fn23190(m, l1, X, i, y, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = 0
	m.StepsLeft = b - 1
	z = Fn23001(m, j+16, aa, p, p, p)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4986(m, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if af != 1 {
		goto d
	}
	if z != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 37, 8782072, c+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = i
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 16, 8784426, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = i
	goto b
d:
	m.StepsLeft = b - 1
	d = Fn23147(m, l0, l4, l1, 8416932, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		g = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak != 0 {
		goto l
	}
e:
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 61, 9019991, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = i
	goto b
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+236)))
	if ag&128 != 0 {
		goto d
	}
	goto k
l:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if an == 4 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 44, 9019812, c+160)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = i
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
	m.StepsLeft = b - 1
	f = Fn23001(m, F+16, as, G, G, c+172)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = H + 17
	if f == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = 1
	m.StepsLeft = b - 1
	n = Fn23004(m, f, I, aA-J, 2, c+172, J)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if n != 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = K + 17
	N = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if N != 0 {
		goto r
	}
	w = 0
	aN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	O = 1
	m.StepsLeft = b - 1
	aO = Fn23004(m, f, L, aN-O, w, c+172, O)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if P != 0 {
		goto t
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = l
	base.MemoryFill(m, c+176, int32(0), int32(36))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	k = a1 - 1
	m.StepsLeft = b - 1
	h = Fn5034(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = h + 16
	if k != 0 {
		goto u
	}
v:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+x))) = uint8(a3)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+236)))
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	S = f + 36
	m.StepsLeft = b - 1
	T = Fn4591(m, S, h, c+256)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if T != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 26, 8777602, c - -64)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = 0
	goto b
m:
	B = q + 16
	C = 8557127
	if B == C {
		goto x
	}
	r = B
	s = C
	t = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto z
	}
	u = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[38]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[38]))))
	if D == E {
		r = r + u
		s = s + u
		t = t - u
		goto y
	}
	v = D - E
f:
	if v == 0 {
		goto o
	}
	goto n
x:
	v = 0
	goto f
z:
	v = 0
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = av
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 26, 8523578, c+48)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4986(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = i
	goto b
g:
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = 0
	goto b
q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+106)))
	if aC&32 != 0 {
		goto A
	}
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aG + 17
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 18, 8469164, c+144)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
A:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.StepsLeft = b - 1
	Fn4986(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto B
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = L
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 26, 8527162, c+128)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4986(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aQ + 17
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 18, 8469571, c+112)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = w
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aU + 17
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 26, 8527162, c+96)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4986(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn861(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = w
	goto b
u:
	base.MemoryCopy(m, x, Q+17, k)
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	br = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+240))
	*(*int64)(unsafe.Add(a, uint32(e))) = bs
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2194728288767
	bt = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+232))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = h
	base.MemoryCopy(m, e+52, c+176, int32(36))
	*(*int64)(unsafe.Add(a, uint32(e)+97)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(a7)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = f
	*(*uint8)(unsafe.Add(a, uint32(e)+105)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = o
	*(*uint16)(unsafe.Add(a, uint32(e)+106)) = uint16(a6)
	m.StepsLeft = b - 1
	bg = Fn23173(m, f, c+172)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn23013(m, f, x, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = 1
	goto b
D:
	m.StepsLeft = b - 1
	be = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = be
	goto h
w:
	U = 128
	a6 = a0<<2&U | R&64 | 11
	a7 = R << 25 >> 31 & 53
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if a8&U == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a9 = Fn4984(m, 112)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = a9
	goto h
C:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	m.StepsLeft = b - 1
	Fn3113(m, l0, l4, l3, 26, 8527281, c+80)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn4614(m, S, h)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn4986(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = o
	goto b
}
func Fn23202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, c, Z, aa, d, ab, ac, e, ad, ae, f, af, ag, g int32
	var ah, ai, h, aj, ak, i, al, am, j, an, ao, k, ap, aq, l, ar int32
	var as, n, at, au, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM, x int32
	var aN, aO, y, aP, aQ, z, aR, aS, A, aT, aU, B, aV, aW, C, aX int32
	var aY, D, aZ, a0, E, a1, a2, F, a3, a4, G, a5, a6, H, a7, a8 int32
	var I, a9, ba, J, bb, bc, K, bd, be, L, bf, bg, N, bh, bi, O int32
	var bj, bk, P, bl, bm, Q, bn, bo, R, bp, bq, S, br, bs, T, bt int32
	var bu, U, bv, bw, V, bx, by, bz, bA, bB, bC int32
	m.StepsLeft = b - 1
	Fn3205(m, 8557127)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	if X == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	c = Fn4556(m, Y, 8605207, 5)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = aa
b:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	if ab == d {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	e = Fn4556(m, ac, 8471744, 17)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = ae
c:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = f
	af = *(*int32)(unsafe.Add(a, _consts[107]))
	if af == f {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	g = Fn4556(m, ag, 8706806, 7)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = ai
d:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = h
	aj = *(*int32)(unsafe.Add(a, _consts[108]))
	if aj == h {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	i = Fn4556(m, ak, 8629077, 7)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = am
e:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = j
	an = *(*int32)(unsafe.Add(a, _consts[109]))
	if an == j {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	k = Fn4556(m, ao, 8540160, 6)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = aq
f:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = l
	ar = *(*int32)(unsafe.Add(a, _consts[110]))
	if ar == l {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	n = Fn4556(m, as, 8540025, 7)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(at)+56)) = au
g:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = o
	av = *(*int32)(unsafe.Add(a, _consts[111]))
	if av == o {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	p = Fn4556(m, aw, 8469045, 11)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = ay
h:
	q = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = q
	az = *(*int32)(unsafe.Add(a, _consts[112]))
	if az == q {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	r = Fn4556(m, aA, 8492163, 9)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = aC
i:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = s
	aD = *(*int32)(unsafe.Add(a, _consts[113]))
	if aD == s {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	t = Fn4556(m, aE, 8719704, 9)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = aG
j:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = u
	aH = *(*int32)(unsafe.Add(a, _consts[114]))
	if aH == u {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	v = Fn4556(m, aI, 8662141, 8)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = aK
k:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	aL = *(*int32)(unsafe.Add(a, _consts[115]))
	if aL == w {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	x = Fn4556(m, aM, 8546125, 9)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = aO
l:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = y
	aP = *(*int32)(unsafe.Add(a, _consts[116]))
	if aP == y {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	z = Fn4556(m, aQ, 8559702, 9)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = aS
m:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = A
	aT = *(*int32)(unsafe.Add(a, _consts[117]))
	if aT == A {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	B = Fn4556(m, aU, 8698472, 9)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = aW
n:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = C
	aX = *(*int32)(unsafe.Add(a, _consts[118]))
	if aX == C {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	D = Fn4556(m, aY, 8698308, 9)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = a0
o:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = E
	a1 = *(*int32)(unsafe.Add(a, _consts[119]))
	if a1 == E {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	F = Fn4556(m, a2, 8698462, 9)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(a3)+56)) = a4
p:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = G
	a5 = *(*int32)(unsafe.Add(a, _consts[120]))
	if a5 == G {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	H = Fn4556(m, a6, 8687892, 8)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(a7)+56)) = a8
q:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = I
	a9 = *(*int32)(unsafe.Add(a, _consts[121]))
	if a9 == I {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	J = Fn4556(m, ba, 8710194, 11)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = bc
r:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = K
	bd = *(*int32)(unsafe.Add(a, _consts[122]))
	if bd == K {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	L = Fn4556(m, be, 8713416, 11)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	bg = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(bf)+56)) = bg
s:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = N
	bh = *(*int32)(unsafe.Add(a, _consts[123]))
	if bh == N {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	O = Fn4556(m, bi, 8710067, 13)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	bk = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(bj)+56)) = bk
t:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = P
	bl = *(*int32)(unsafe.Add(a, _consts[124]))
	if bl == P {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Q = Fn4556(m, bm, 8464461, 5)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = bo
u:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = R
	bp = *(*int32)(unsafe.Add(a, _consts[125]))
	if bp == R {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	S = Fn4556(m, bq, 8464505, 4)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(br)+56)) = bs
v:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = T
	bt = *(*int32)(unsafe.Add(a, _consts[126]))
	if bt == T {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	U = Fn4556(m, bu, 8706725, 8)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	bw = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(bv)+56)) = bw
w:
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[126])) = V
	bx = *(*int32)(unsafe.Add(a, _consts[128]))
	if bx == 15004 {
		goto y
	}
z:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if bz == 1 {
		goto A
	}
x:
	m.StepsLeft = b - 1
	Fn335(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
y:
	by = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[128])) = by
	goto z
A:
	m.StepsLeft = b - 1
	Fn4618(m, 57653372)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4618(m, 57653328)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn24428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, bU, az, h, aA, n, aB, I, c, e, o, p, J, K, L, N int32
	var aC, z, O, bV, P, aD, aE, bW, bX, aF, bY, aG, aH, q, g, d int32
	var aI, aJ, aK, bZ, aL, b0, aM, b1, A, Q, aN, aO, aP, R, S, aQ int32
	var aR, T, r, U, s, V, aS, b2, b3, W, aT, aU, aV, X, Y, b4 int32
	var b5, b6, aW, b7, b8, aX, aY, aZ, Z, aa, a0, a1, ab, t, ac, u int32
	var ad, a2, b9, ca, ae, a3, a4, a5, af, ag, cb, cc, cd, a6, ce, a7 int32
	var cf, a8, a9, ba, cg, bb, ch, bc, ci, bd, cj, be, bf, bg, ck, bh int32
	var cl, bi, bj, bk, cm, bl, cn, bm, bn, co, i, j, k, l, cp, bo int32
	var B, ah, bp, cq, bq, br, ai, bs, bt, bu, aj, bv, bw, ak, C, al int32
	var v, bx, cr, w, am, cs, by, D, an, bz, ct, bA, ao, bB, bC, bD int32
	var ap, E, bE, bF, bG, aq, bH, F, bI, bJ, bK, ar, bL, as, bM, bN int32
	var at, x, au, y, av, bO, cu, cv, aw, bP, bQ, bR, ax, ay, cw, cx int32
	var cy, bS, cz, G, cA, bT, f int32
	_ = bV
	H = 0
	bU = m.G0
	az = 16
	h = bU - az
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = H
	aA = l2 + az
	n = l2 + 8
	aB = l2 + 24
	I = l2 + 20
	c = l0
	e = l1
	o = H
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if p != 0 {
		goto n
	}
	if o == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(I))) = G
	if o&2 != 0 {
		goto o
	}
	if 68 < G {
		goto g
	}
	bT = G + 100
p:
	*(*int32)(unsafe.Add(b, uint32(I))) = bT
g:
	f = c
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return f
n:
	if p != 37 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	bV = base.B2i32(O == 43)
	if O == 43 {
		goto r
	}
	P = e + 1
s:
	if O == 43 {
		goto t
	}
	aD = 1
u:
	aE = int32(*(*int8)(unsafe.Add(b, uint32(e+aD))))
	if uint32(aE-48) <= 9 {
		goto v
	}
	aG = P
	aH = aE
	q = -1
w:
	g = aG + 1
	d = 0
	switch aH&255 - 37 {
	case 0:
		goto x
	default:
		f = d
		goto b
	case 28, 60:
		bF = 131072
		bG = aB
		aq = 7
		goto h
	case 29, 61, 67:
		goto y
	case 30:
		goto z
	case 31:
		goto A
	case 35:
		goto B
	case 36:
		goto C
	case 40:
		goto D
	case 45:
		goto E
	case 46:
		i = l2
		j = 61
		k = d
		l = d
		goto c
	case 47:
		goto F
	case 48, 50:
		goto G
	case 51:
		goto H
	case 52:
		goto I
	case 62:
		goto J
	case 63, 64:
		goto K
	case 69:
		goto L
	case 72:
		goto M
	case 73, 79:
		goto N
	case 75:
		goto O
	case 77:
		goto P
	case 82:
		goto Q
	case 83:
		goto R
	case 84:
		goto S
	}
q:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(p != 32)&base.B2i32(uint32(base.I32_extend8_s(p)-14) < 4294967291) == 0 {
		goto T
	}
	if p != J&255 {
		goto U
	}
	z = c + 1
e:
	c = z
	e = e + 1
	goto a
T:
	if J&255 == 0 {
		z = c
		goto e
	}
	K = c
	L = J
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(L&255 != 32)&base.B2i32(uint32(base.I32_extend8_s(L)-14) < 4294967291) != 0 {
		z = K
		goto e
	}
	N = K + 1
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aC != 0 {
		K = N
		L = aC
		goto V
	}
	z = N
	goto e
U:
	f = 0
	goto b
r:
	P = e + 2
	goto s
t:
	aD = 2
	goto u
v:
	m.StepsLeft = a - 1
	bW = Fn24539(m, P, h, 10)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX == 0 {
		aF = *(*int32)(unsafe.Add(b, uint32(h)))
		bY = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
		aG = aF
		aH = bY
		q = bW
		goto w
	}
d:
	m.StepsLeft = a
	return 0
h:
	bH = 1
	F = aq << (uint(bH) % 32)
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F <= 0 {
		f = d
		goto b
	}
	bI = *(*int32)(unsafe.Add(b, _consts[26]))
	if bI != 0 {
		goto X
	}
	bJ = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = bJ
	bK = bJ
Y:
	m.StepsLeft = a - 1
	ar = Fn24445(m, F+(bF-bH), bK)
	b = m.M
	a = m.StepsLeft
	bL = F - 1
	m.StepsLeft = a - 1
	as = Fn24556(m, ar)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto Z
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bM != 0 {
		goto aa
	}
	bR = ar
ab:
	ax = bR
	ay = 0
i:
	m.StepsLeft = a - 1
	cw = Fn24442(m, ay)
	b = m.M
	a = m.StepsLeft
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	cy = Fn24442(m, cx)
	b = m.M
	a = m.StepsLeft
	bS = cw - cy
ac:
	if bS != 0 {
		F = bL
		goto W
	}
	cz = base.I32_rem_u_s(bL, aq)
	*(*int32)(unsafe.Add(b, uint32(bG))) = cz
	c = c + as
	e = g
	goto a
y:
	bF = 131086
	bG = aA
	aq = 12
	goto h
f:
	bx = 1
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch cr - 43 {
	case 0:
		goto ad
	default:
		w = c
		am = bx
	case 2:
		goto ae
	}
j:
	cs = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	if 9 < uint32(cs-48) {
		f = d
		goto b
	}
	by = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = by
	if C <= by {
		goto af
	}
	D = w
	an = 0
	bz = C
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	bA = ct - 48
	if 9 < uint32(bA) {
		ap = D
		E = an
		goto k
	}
	ao = bA + an*10
	*(*int32)(unsafe.Add(b, uint32(v))) = ao
	bB = 1
	bC = D + bB
	bD = bz - bB
	if bD != 0 {
		D = bC
		an = ao
		bz = bD
		goto ag
	}
	ap = bC
	E = ao
k:
	if am != 0 {
		goto ah
	}
	bE = 0 - E
ai:
	*(*int32)(unsafe.Add(b, uint32(v))) = bE + ak
	c = ap
	e = g
	o = al
	goto a
z:
	bv = 0
	if q < bv {
		goto aj
	}
	bw = q
ak:
	ak = bv
	C = bw
	al = o | 2
	v = h + 8
	goto f
c:
	cp = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 9 < uint32(cp-48) {
		f = d
		goto b
	}
	bo = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = bo
	B = c
	ah = bo
	bp = 1
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	bq = cq - 48
	if uint32(bq) <= 9 {
		goto am
	}
	bu = B
	aj = ah
an:
	if uint32(j) <= uint32(aj-k) {
		goto ao
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = aj + l
	c = bu
	e = g
	goto a
K:
	i = l2 + 12
	j = 31
	k = 1
	l = d
	goto c
x:
	co = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if co == 37 {
		c = c + 1
		e = g
		goto a
	}
	f = d
	goto b
I:
	bm = 0
	if q < bm {
		goto ap
	}
	bn = q
aq:
	ak = -1900
	C = bn
	al = bm
	v = I
	goto f
S:
	ak = 0
	C = 2
	al = o | 1
	v = h + 4
	goto f
H:
	bi = *(*int32)(unsafe.Add(b, _consts[26]))
	if bi != 0 {
		goto ar
	}
	bj = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = bj
	bk = bj
as:
	m.StepsLeft = a - 1
	cm = Fn24445(m, 131114, bk)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bl = Fn24428(m, c, cm, l2)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto d
	}
	if bl != 0 {
		c = bl
		e = g
		goto a
	}
	f = d
	goto b
R:
	be = *(*int32)(unsafe.Add(b, _consts[26]))
	if be != 0 {
		goto at
	}
	bf = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = bf
	bg = bf
au:
	m.StepsLeft = a - 1
	ck = Fn24445(m, 131113, bg)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bh = Fn24428(m, c, ck, l2)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto d
	}
	if bh != 0 {
		c = bh
		e = g
		goto a
	}
	f = d
	goto b
Q:
	i = aB
	j = 7
	k = d
	l = d
	goto c
G:
	i = h + 12
	j = 54
	k = d
	l = d
	goto c
F:
	m.StepsLeft = a - 1
	bd = Fn24428(m, c, 8850849, l2)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto d
	}
	if bd != 0 {
		c = bd
		e = g
		goto a
	}
	f = d
	goto b
E:
	m.StepsLeft = a - 1
	bc = Fn24428(m, c, 8869079, l2)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	if bc != 0 {
		c = bc
		e = g
		goto a
	}
	f = d
	goto b
P:
	a8 = *(*int32)(unsafe.Add(b, _consts[26]))
	if a8 != 0 {
		goto av
	}
	a9 = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = a9
	ba = a9
aw:
	m.StepsLeft = a - 1
	cg = Fn24445(m, 131115, ba)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bb = Fn24428(m, c, cg, l2)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
	if bb != 0 {
		c = bb
		e = g
		goto a
	}
	f = d
	goto b
O:
	aN = *(*int32)(unsafe.Add(b, _consts[26]))
	if aN != 0 {
		goto ax
	}
	aO = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = aO
	aP = aO
ay:
	m.StepsLeft = a - 1
	R = Fn24445(m, 131110, aP)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn24556(m, R)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto az
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aQ != 0 {
		goto aA
	}
	aV = R
aB:
	X = aV
	Y = 0
l:
	m.StepsLeft = a - 1
	b4 = Fn24442(m, Y)
	b = m.M
	a = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	m.StepsLeft = a - 1
	b6 = Fn24442(m, b5)
	b = m.M
	a = m.StepsLeft
	aW = b4 - b6
aC:
	if aW == 0 {
		goto aD
	}
	aX = *(*int32)(unsafe.Add(b, _consts[26]))
	if aX != 0 {
		goto aE
	}
	aY = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = aY
	aZ = aY
aF:
	m.StepsLeft = a - 1
	Z = Fn24445(m, 131111, aZ)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aa = Fn24556(m, Z)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		goto aG
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a0 != 0 {
		goto aH
	}
	a5 = Z
aI:
	af = a5
	ag = 0
m:
	m.StepsLeft = a - 1
	cb = Fn24442(m, ag)
	b = m.M
	a = m.StepsLeft
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	cd = Fn24442(m, cc)
	b = m.M
	a = m.StepsLeft
	a6 = cb - cd
aJ:
	if a6 != 0 {
		f = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(b, uint32(n)))
	a7 = 12
	cf = base.I32_rem_s(ce, a7)
	*(*int32)(unsafe.Add(b, uint32(n))) = cf + a7
	c = c + aa
	e = g
	goto a
N:
	A = c
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if base.B2i32(Q == 0)|base.B2i32(Q != 32)&base.B2i32(uint32(base.I32_extend8_s(Q)-14) < 4294967291) != 0 {
		c = A
		e = g
		goto a
	}
	A = A + 1
	goto aK
D:
	i = l2 + 4
	j = 60
	k = d
	l = d
	goto c
M:
	i = aA
	j = 12
	k = 1
	l = -1
	goto c
L:
	i = l2 + 28
	j = 366
	k = 1
	l = -1
	goto c
C:
	i = n
	j = 12
	k = 1
	l = d
	goto c
B:
	i = n
	j = 24
	k = d
	l = d
	goto c
A:
	m.StepsLeft = a - 1
	aM = Fn24428(m, c, 8409910, l2)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	if aM != 0 {
		c = aM
		e = g
		goto a
	}
	f = d
	goto b
J:
	aI = *(*int32)(unsafe.Add(b, _consts[26]))
	if aI != 0 {
		goto aL
	}
	aJ = 74433188
	*(*int32)(unsafe.Add(b, _consts[26])) = aJ
	aK = aJ
aM:
	m.StepsLeft = a - 1
	bZ = Fn24445(m, 131112, aK)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aL = Fn24428(m, c, bZ, l2)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	if aL != 0 {
		c = aL
		e = g
		goto a
	}
	f = d
	goto b
aL:
	aK = aI
	goto aM
ax:
	aP = aN
	goto ay
az:
	aW = 0
	goto aC
aA:
	aR = 1
	T = c + aR
	r = R
	U = S - aR
	s = aQ
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aS = 0
	if base.B2i32(V == aS)|base.B2i32(U == aS) != 0 {
		X = r
		Y = s
		goto l
	}
	if s != V {
		goto aO
	}
aP:
	W = 1
	aT = r + W
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aU != 0 {
		T = T + W
		r = aT
		U = U - W
		s = aU
		goto aN
	}
	aV = aT
	goto aB
aO:
	m.StepsLeft = a - 1
	b2 = Fn24442(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b3 = Fn24442(m, V)
	b = m.M
	a = m.StepsLeft
	if b2 != b3 {
		X = r
		Y = s
		goto l
	}
	goto aP
aD:
	b7 = *(*int32)(unsafe.Add(b, uint32(n)))
	b8 = base.I32_rem_s(b7, int32(12))
	*(*int32)(unsafe.Add(b, uint32(n))) = b8
	c = c + S
	e = g
	goto a
aE:
	aZ = aX
	goto aF
aG:
	a6 = 0
	goto aJ
aH:
	a1 = 1
	ab = c + a1
	t = Z
	ac = aa - a1
	u = a0
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	a2 = 0
	if base.B2i32(ad == a2)|base.B2i32(ac == a2) != 0 {
		af = t
		ag = u
		goto m
	}
	if u != ad {
		goto aR
	}
aS:
	ae = 1
	a3 = t + ae
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if a4 != 0 {
		ab = ab + ae
		t = a3
		ac = ac - ae
		u = a4
		goto aQ
	}
	a5 = a3
	goto aI
aR:
	m.StepsLeft = a - 1
	b9 = Fn24442(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ca = Fn24442(m, ad)
	b = m.M
	a = m.StepsLeft
	if b9 != ca {
		af = t
		ag = u
		goto m
	}
	goto aS
av:
	ba = a8
	goto aw
at:
	bg = be
	goto au
ar:
	bk = bi
	goto as
ap:
	bn = 4
	goto aq
am:
	br = 10
	ai = bq + ah*br
	*(*int32)(unsafe.Add(b, uint32(i))) = ai
	bs = B + 1
	bt = bp * br
	if uint32(bt) <= uint32(j+k) {
		B = bs
		ah = ai
		bp = bt
		goto al
	}
	bu = bs
	aj = ai
	goto an
ao:
	f = 0
	goto b
aj:
	bw = 2
	goto ak
ae:
	w = c + 1
	am = 0
	goto j
ad:
	w = c + 1
	am = bx
	goto j
af:
	ap = w
	E = 0
	goto k
ah:
	bE = E
	goto ai
X:
	bK = bI
	goto Y
Z:
	bS = 0
	goto ac
aa:
	bN = 1
	at = c + bN
	x = ar
	au = as - bN
	y = bM
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bO = 0
	if base.B2i32(av == bO)|base.B2i32(au == bO) != 0 {
		ax = x
		ay = y
		goto i
	}
	if y != av {
		goto aU
	}
aV:
	aw = 1
	bP = x + aw
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bQ != 0 {
		at = at + aw
		x = bP
		au = au - aw
		y = bQ
		goto aT
	}
	bR = bP
	goto ab
aU:
	m.StepsLeft = a - 1
	cu = Fn24442(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cv = Fn24442(m, av)
	b = m.M
	a = m.StepsLeft
	if cu != cv {
		ax = x
		ay = y
		goto i
	}
	goto aV
o:
	cA = *(*int32)(unsafe.Add(b, uint32(h)+8))
	bT = G + cA*100 - 1900
	goto p
}
