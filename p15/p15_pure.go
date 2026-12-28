package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p9"
	"unsafe"
)

func Fn376(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, P, y, Q, R, z, g, au, b, av, aw, ax, ay, S, az, aA int32
	var T, aB, aC, aD, r, s, A, B, aE, aF, aG, U, aH, aI, aJ, V int32
	var W, aK, aL, X, aM, t, C, d, e, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, Y, a1, a2, Z, a3, a4, a5, u, v int32
	var D, a6, E, a7, a8, a9, aa, ba, bb, bc, ab, ac, bd, be, F, bf int32
	var l, ad, n, ae, G, af, ag, H, h, bg, f, bh, bi, o, ah, I int32
	var ai, aj, J, i, bj, K, bk, p, bl, ak, al, bm, bn, bo, bp, bq int32
	var am, br, bs, bt, an, ao, bu, bv, ap, bw, w, L, bx, q, aq, N int32
	var ar, as, O, j, by, x, at int32
	var bz, bA, bB, bC int64
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 336 <= uint32(P-y) {
		goto h
	}
	Q = 352
	R = P - k
	if uint32(R) <= uint32(Q) {
		goto i
	}
	z = R
j:
	m.StepsLeft = c - 1
	g = Fn4873(m, z)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + z
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 352
	b = g + 16
k:
	base.MemoryCopy(m, b, l0, int32(332))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av & -129
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if aw&128 != 0 {
		goto l
	}
	S = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	T = Fn4873(m, aA<<4)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = aC
	s = T
	A = aD << 4
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bA
	B = 16
	r = r + B
	s = s + B
	A = A - B
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 336
	b = y
	goto k
i:
	z = Q
	goto j
a:
	m.StepsLeft = c
	return 0
l:
	m.StepsLeft = c - 1
	ax = Fn4377(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = ax
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 157
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if aE&8 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	U = Fn4873(m, aF*24-aG<<2)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = aJ << 2
	W = aI*24 - V
	if W != 0 {
		goto o
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = U - aL<<2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = X
	C = aM * 24
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	e = Fn380(m, d, b)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	aO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aO == d {
		goto r
	}
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d == aP {
		goto t
	}
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if d == aQ {
		goto v
	}
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if d == aR {
		goto x
	}
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d == aS {
		goto z
	}
A:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d == aT {
		goto B
	}
C:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d == aU {
		goto D
	}
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d == aV {
		goto F
	}
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if d == aW {
		goto H
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if d == aX {
		goto J
	}
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if d == aY {
		goto L
	}
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if d == aZ {
		goto N
	}
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if d == a0 {
		goto P
	}
Q:
	Y = 24
	t = t + Y
	C = C - Y
	goto q
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a1 == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Z = Fn4873(m, a2<<4)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = a4
	v = Z
	D = a5 << 4
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = a6
	*(*int64)(unsafe.Add(a, uint32(v))) = bB
	E = 16
	u = u + E
	v = v + E
	D = D - E
	goto R
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryCopy(m, U, aK+V, W)
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	goto Q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if a7&8 != 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.StepsLeft = c - 1
	aa = Fn4873(m, a8*24-a9<<2)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab = bc << 2
	ac = bb*24 - ab
	if ac != 0 {
		goto S
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = aa - be<<2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = F
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == F+bf*24 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 40 <= uint32(ae-G) {
		goto V
	}
	af = 56
	ag = ae - n
	if uint32(ag) <= uint32(af) {
		goto W
	}
	H = ag
X:
	m.StepsLeft = c - 1
	h = Fn4873(m, H)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + H
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 56
	f = h + 16
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	base.MemoryCopy(m, f, ad, int32(40))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f
	m.StepsLeft = c - 1
	Fn371(m, f+24)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bi == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 8 <= uint32(ah-I) {
		goto Z
	}
	ai = 24
	aj = ah - o
	if uint32(aj) <= uint32(ai) {
		goto aa
	}
	J = aj
ab:
	m.StepsLeft = c - 1
	i = Fn4873(m, J)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + J
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 24
	K = i + 16
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	bC = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bC
	p = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 8 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(bl+p)))
	if ak != 0 {
		goto ae
	}
af:
	p = p + 4
	goto ad
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bo&8 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m.StepsLeft = c - 1
	am = Fn4873(m, bp*24-bq<<2)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = bt << 2
	ao = bs*24 - an
	if ao != 0 {
		goto ag
	}
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ap = am - bv<<2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = ap
	L = bw * 24
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if L == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 40 <= uint32(aq-N) {
		goto aj
	}
	ar = 56
	as = aq - q
	if uint32(as) <= uint32(ar) {
		goto ak
	}
	O = as
al:
	m.StepsLeft = c - 1
	j = Fn4873(m, O)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + O
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 56
	x = j + 16
am:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	base.MemoryCopy(m, x, bx, int32(40))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = b
	at = 24
	w = w + at
	L = L - at
	goto ai
S:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, aa, bd+ab, ac)
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 40
	f = G
	goto Y
W:
	H = af
	goto X
f:
	l = l + 24
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 8
	K = I
	goto ac
aa:
	J = ai
	goto ab
ae:
	m.StepsLeft = c - 1
	al = Fn380(m, ak, b)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(bn+p))) = al
	goto af
g:
	m.StepsLeft = c
	return b
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	base.MemoryCopy(m, am, bu+an, ao)
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 40
	x = N
	goto am
ak:
	O = ar
	goto al
}
func Fn493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, c, d, bh, bi, bj, ae, B, bk, af, bl, ag, bm, bn, C, bo int32
	var bp, k, bq, br, bs, bt, g, ah, D, bu, ai, bv, aj, bw, bx, E int32
	var by, bz, l, bA, bB, bC, bD, h, ak, F, bE, al, bF, am, bG, bH int32
	var G, bI, bJ, bK, bL, bM, H, bN, I, bO, bP, bQ, bR, bS, an, bT int32
	var bU, bV, ao, bW, n, bX, ap, aq, J, K, ar, as, bY, bZ, at, u int32
	var au, v, av, aw, b0, w, b1, b2, ax, o, ay, b3, b4, L, N, az int32
	var b5, b6, b7, aA, b8, b9, aB, O, ca, aC, cb, aD, cc, cd, ce, cf int32
	var i, p, cg, aE, aF, P, Q, aG, aH, ch, ci, aI, x, aJ, y, aK int32
	var q, cj, aL, aM, R, S, aN, aO, ck, cl, aP, z, aQ, A, aR, aS int32
	var T, cm, aT, cn, aU, co, cp, U, cq, cr, r, cs, ct, cu, cv, e int32
	var aV, V, cw, aW, cx, aX, cy, cz, W, cA, cB, cC, cD, cE, X, cF int32
	var cG, cH, cI, aY, cJ, cK, cL, aZ, cM, a0, cN, cO, cP, cQ, a1, Y int32
	var cR, a2, cS, a3, cT, cU, Z, cV, cW, s, cX, cY, cZ, c0, j, a4 int32
	var aa, c1, a5, c2, a6, c3, c4, ab, c5, c6, t, c7, c8, c9, da, f int32
	var a7, ac, db, a8, dc, a9, dd, de, ad, df, dg, dh, di, dj, ba, dk int32
	var bb, bc, dl, dm, dn, bd, do, dp, dq, be, dr, ds, dt, du, bf, dv int32
	var dw, dx int32
	var dy int64
	bg = m.G0
	c = bg - 112
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	m.StepsLeft = b - 1
	Fn4547(m, 11295600)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	if bi != d {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if ae != B {
		goto u
	}
	ag = B
v:
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	m.StepsLeft = b - 1
	C = Fn777(m, ag, l0, bn, 0, c+96)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bp == 6 {
		goto w
	}
	m.StepsLeft = b - 1
	bs = Fn4570(m, C)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = bs
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah != D {
		goto x
	}
	aj = D
y:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	E = Fn777(m, aj, l0, bx, 1, c+96)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bz == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	bC = Fn4570(m, E)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	h = bC
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak != F {
		goto A
	}
	am = F
B:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	G = Fn777(m, am, l0, bH, 1, c+96)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bJ == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	bL = Fn4559(m, G, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = bL
D:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == bN {
		goto E
	}
	I = 32832
F:
	m.StepsLeft = b - 1
	Fn494(m, I, h, H, g)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32, int32, int32, int32))(m, I, h, H, g)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bR&64 != 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	an = bS - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
k:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bU&64 != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = bV - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = du - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf
	if bf == 0 {
		goto G
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dw&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
H:
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n != d {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)+224))
	w = 0
	m.StepsLeft = b - 1
	Fn3107(m, b0, l0, aw, c+80, w, w, w, w)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b2 != 0 {
		goto l
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ax == 10 {
		goto K
	}
	aA = ax
L:
	if aA&255 != 6 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if aB != O {
		goto N
	}
	aD = O
O:
	cc = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+120))
	m.StepsLeft = b - 1
	Fn768(m, aD, l0, cd, c+80)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4547(m, c+80)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == p {
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cg&1 != 0 {
		goto P
	}
	aI = d
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = base.B2i32(x == p)
	if x == p {
		y = aJ
		goto f
	}
	if x != 0 {
		aI = x
		goto Q
	}
	y = aJ
f:
	aK = y
R:
	if aK != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == q {
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if cj&1 != 0 {
		goto S
	}
	aP = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = base.B2i32(z == q)
	if z == q {
		A = aQ
		goto g
	}
	if z != 0 {
		aP = z
		goto T
	}
	A = aQ
g:
	aR = A
U:
	if aR == 0 {
		a0 = 0
		goto m
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if aS != T {
		goto V
	}
	aU = T
W:
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	m.StepsLeft = b - 1
	U = Fn777(m, aU, i, cp, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if cr == 6 {
		goto X
	}
	m.StepsLeft = b - 1
	cu = Fn4570(m, U)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = cu
n:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if aV != V {
		goto Y
	}
	aX = V
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[6]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.StepsLeft = b - 1
	W = Fn777(m, aX, i, cz, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cB == 4 {
		goto aa
	}
	m.StepsLeft = b - 1
	cD = Fn4559(m, W, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	X = cD
ab:
	if e == 0 {
		a0 = X
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	if cF != 0 {
		goto ac
	}
	aY = 0
ad:
	m.StepsLeft = b - 1
	Fn495(m, 2, aY, X, 8572483, c+32)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cK&64 != 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = cL - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	if a1 != Y {
		goto ae
	}
	a3 = Y
af:
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+120))
	m.StepsLeft = b - 1
	Z = Fn777(m, a3, l0, cU, 1, c+96)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if cW == 6 {
		goto ag
	}
	m.StepsLeft = b - 1
	cZ = Fn4570(m, Z)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	j = cZ
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if a4 != aa {
		goto ah
	}
	a6 = aa
ai:
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.StepsLeft = b - 1
	ab = Fn777(m, a6, l0, c4, 1, c+96)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if c6 == 6 {
		goto aj
	}
	m.StepsLeft = b - 1
	c9 = Fn4570(m, ab)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	f = c9
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if a7 != ac {
		goto ak
	}
	a9 = ac
al:
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	m.StepsLeft = b - 1
	ad = Fn777(m, a9, l0, de, 1, c+96)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if dg == 4 {
		goto am
	}
	m.StepsLeft = b - 1
	di = Fn4559(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ba = di
an:
	if f != 0 {
		goto ao
	}
	bc = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn495(m, l1|32768, bc, ba, 8447634, c)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dm&64 != 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = dn - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
q:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dp&64 != 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	be = dq - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
s:
	bj = *(*int32)(unsafe.Add(a, _consts[10]))
	if d != bj {
		goto H
	}
	goto t
u:
	m.StepsLeft = b - 1
	bk = Fn4616(m, ae, B)
	a = m.M
	b = m.StepsLeft
	if bk&1 != 0 {
		goto aq
	}
	af = 11201300
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bl
	goto v
aq:
	af = 11201176
	goto ar
w:
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bq&64 != 0 {
		g = k
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = br + 1
	g = k
	goto i
x:
	m.StepsLeft = b - 1
	bu = Fn4616(m, ah, D)
	a = m.M
	b = m.StepsLeft
	if bu&1 != 0 {
		goto as
	}
	ai = 11201300
at:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bv
	goto y
as:
	ai = 11201176
	goto at
z:
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bA&64 != 0 {
		h = l
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bB + 1
	h = l
	goto j
A:
	m.StepsLeft = b - 1
	bE = Fn4616(m, ak, F)
	a = m.M
	b = m.StepsLeft
	if bE&1 != 0 {
		goto au
	}
	al = 11201300
av:
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bF
	goto B
au:
	al = 11201176
	goto av
C:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bK
	goto D
E:
	I = 32772
	goto F
aw:
	if base.B2i32(d == 11201324)|base.B2i32(d == 11201656) != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ds
	m.StepsLeft = b - 1
	Fn4365(m, l1, 8529201, c - -64)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
I:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bX&1 != 0 {
		goto ax
	}
	at = d
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(u == n)
	if u == n {
		v = au
		goto h
	}
	if u != 0 {
		at = u
		goto ay
	}
	v = au
h:
	av = v
az:
	if av == 0 {
		goto aw
	}
	goto J
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if ap == 0 {
		goto aA
	}
	aq = ap + 1
	J = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = aq - 1
	ar = 0
	as = base.B2i32(K != ar)
	if K == ar {
		v = as
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+J)))
	if bZ != n {
		aq = K
		J = J + 4
		goto aB
	}
	v = as
	goto h
aA:
	av = 0
	goto az
K:
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay == 1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay - 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	az = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = az
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	if az&65280 == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b6 + 1
r:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	aA = b7
	goto L
aC:
	dy = *(*int64)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b3
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dy
	m.StepsLeft = b - 1
	Fn4869(m, o)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto r
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8472044, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto l
N:
	m.StepsLeft = b - 1
	ca = Fn4616(m, aB, O)
	a = m.M
	b = m.StepsLeft
	if ca&1 != 0 {
		goto aD
	}
	aC = 11201300
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cb
	goto O
aD:
	aC = 11201176
	goto aE
m:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	m.StepsLeft = b - 1
	Fn495(m, 2, 0, a0, 8572483, c+16)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
P:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if aE == 0 {
		goto aF
	}
	aF = aE + 1
	P = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aF - 1
	aG = 0
	aH = base.B2i32(Q != aG)
	if Q == aG {
		y = aH
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+288))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+P)))
	if ci != p {
		aF = Q
		P = P + 4
		goto aG
	}
	y = aH
	goto f
aF:
	aK = 0
	goto R
S:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if aL == 0 {
		goto aH
	}
	aM = aL + 1
	R = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = aM - 1
	aN = 0
	aO = base.B2i32(S != aN)
	if S == aN {
		A = aO
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+288))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+R)))
	if cl != q {
		aM = S
		R = R + 4
		goto aI
	}
	A = aO
	goto g
aH:
	aR = 0
	goto U
V:
	m.StepsLeft = b - 1
	cm = Fn4616(m, aS, T)
	a = m.M
	b = m.StepsLeft
	if cm&1 != 0 {
		goto aJ
	}
	aT = 11201300
aK:
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cn
	goto W
aJ:
	aT = 11201176
	goto aK
X:
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cs&64 != 0 {
		e = r
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ct + 1
	e = r
	goto n
Y:
	m.StepsLeft = b - 1
	cw = Fn4616(m, aV, V)
	a = m.M
	b = m.StepsLeft
	if cw&1 != 0 {
		goto aL
	}
	aW = 11201300
aM:
	cx = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cx
	goto Z
aL:
	aW = 11201176
	goto aM
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	X = cC
	goto ab
ac:
	aY = e
	goto ad
ae:
	m.StepsLeft = b - 1
	cR = Fn4616(m, a1, Y)
	a = m.M
	b = m.StepsLeft
	if cR&1 != 0 {
		goto aN
	}
	a2 = 11201300
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cS
	goto af
aN:
	a2 = 11201176
	goto aO
ag:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cX&64 != 0 {
		j = s
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cY + 1
	j = s
	goto o
ah:
	m.StepsLeft = b - 1
	c1 = Fn4616(m, a4, aa)
	a = m.M
	b = m.StepsLeft
	if c1&1 != 0 {
		goto aP
	}
	a5 = 11201300
aQ:
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c2
	goto ai
aP:
	a5 = 11201176
	goto aQ
aj:
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c7&64 != 0 {
		f = t
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c8 + 1
	f = t
	goto p
ak:
	m.StepsLeft = b - 1
	db = Fn4616(m, a7, ac)
	a = m.M
	b = m.StepsLeft
	if db&1 != 0 {
		goto aR
	}
	a8 = 11201300
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dc
	goto al
aR:
	a8 = 11201176
	goto aS
am:
	dh = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = dh
	goto an
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dk != 0 {
		goto aT
	}
	bb = 0
aU:
	bc = bb
	goto ap
aT:
	bb = f
	goto aU
G:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aY, c, aZ, a0, Z, K, d, y, a1, a2, a3, z, f, aa, ab int32
	var a4, a5, a6, a7, a8, r, g, a9, ac, ad, ba, h, bb, bc, A, bd int32
	var B, be, ae, C, bf, L, n, af, ag, ah, ai, N, aj, ak, al, O int32
	var am, an, bg, s, o, j, bh, ao, bi, bj, bk, bl, bm, ap, bn, D int32
	var aq, bo, ar, bp, as, bq, br, t, E, at, bs, F, bt, au, bu, bv int32
	var bw, bx, k, by, bz, av, bA, G, aw, bB, ax, bC, ay, bD, bE, u int32
	var H, az, bF, I, bG, aA, bH, bI, bJ, bK, l, e, P, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, i, bT, aB, bU, bV, bW, bX, J, bY, aC, bZ int32
	var b0, aD, b1, b2, b3, b4, Q, b5, aE, b6, aF, b7, b8, b9, R, ca int32
	var aG, cb, S, aH, cc, cd, ce, cf, aI, cg, ch, ci, cj, ck, aJ, cl int32
	var cm, cn, co, aK, cp, cq, T, p, cr, cs, ct, v, aL, U, cu, aM int32
	var cv, aN, aO, V, aP, cw, cx, cy, cz, w, cA, cB, cC, cD, aQ, cE int32
	var cF, W, q, cG, cH, cI, aR, cJ, cK, cL, x, aS, X, cM, aT, cN int32
	var aU, aV, cO, aW, cP, cQ, cR, cS, cT, aX, cU, cV int32
	var cW int64
	_, _, _, _ = bO, cd, ci, cU
	Y = 0
	aY = m.G0
	c = aY - 128
	m.G0 = c
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = Y
	K = aZ
	d = a0
	y = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a1&4 != 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = a3
	f = a2
	aa = y
	ab = d + 24
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a4 == 0 {
		goto c
	}
	if f != 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aP&8192 != 0 {
		goto A
	}
	if aP&32768 == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	w = Fn4564(m, z)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(cB) {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ != 0 {
		W = aQ
		goto m
	}
	m.StepsLeft = b - 1
	cE = Fn4284(m, l0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	W = cE
m:
	m.StepsLeft = b - 1
	q = Fn4437(m, W, w, d)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cH&64 != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = cI - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
n:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if cK == 0 {
		goto c
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(cL != 10)|base.B2i32(aS != 1) == 0 {
		goto E
	}
	aU = aS
	aV = x
F:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
c:
	Z = f
	K = K - 1
	d = ab
	y = aa
	goto w
f:
	cR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cR & -3
	m.StepsLeft = b - 1
	Fn4547(m, i)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cT
	cW = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(i))) = cW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aX == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	m.StepsLeft = b - 1
	cU = Fn4437(m, aX, f, c+104)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
o:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cO != 10 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	cP = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if cP == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3178(m, aW+24, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto f
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
x:
	z = y
	f = Z
	aa = y + 1
	ab = d + 16
	goto y
z:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a5 == 0 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = 0
	bB = m.G0
	ax = bB - 16
	m.G0 = ax
	bC = *(*int32)(unsafe.Add(a, uint32(G)+112))
	if bC != 0 {
		goto H
	}
I:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bD != 0 {
		l = aw
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bE == 0 {
		l = aw
		goto d
	}
	l = -1
d:
	m.G0 = ax + 16
	e = l
p:
	if 4294967293 < uint32(e-1) {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&16 != 0 {
		goto q
	}
	if P&512 != 0 {
		goto J
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	i = l0 + bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bT&33554431 != 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = R
	if aG&65280 == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cb + 1
	goto f
G:
	m.StepsLeft = b - 1
	a6 = Fn4664(m, f, c+80, c+124, c+100)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		e = -1
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	r = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	g = Fn4873(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ac = g + 16
	if r != 0 {
		goto L
	}
M:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(r+ac))) = uint8(ad)
	ba = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if h == ad {
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bb == 42 {
		goto g
	}
	if h&3 == 0 {
		n = h
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bc == 0 {
		goto N
	}
	A = h + 1
	if A&3 == 0 {
		n = A
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bd == 0 {
		s = A
		goto i
	}
	B = h + 2
	if B&3 == 0 {
		n = B
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be == 0 {
		s = B
		goto i
	}
	ae = 3
	C = h + ae
	if C&ae == 0 {
		n = C
		goto h
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bf == 0 {
		s = C
		goto i
	}
	L = h + 4
	if L&3 != 0 {
		s = L
		goto i
	}
	n = L
h:
	af = n - 5
	ag = n - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	N = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = N
		goto O
	}
	al = ai
	O = N
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bg != 0 {
		al = an
		O = O + am
		goto P
	}
	s = an
i:
	o = s - h
Q:
	m.StepsLeft = b - 1
	j = Fn4873(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ao = j + 16
	if o != 0 {
		goto R
	}
S:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ao))) = uint8(bi)
	m.StepsLeft = b - 1
	bj = Fn3112(m, j)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bl&64 != 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = bm - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = 0
	bo = m.G0
	ar = bo - 16
	m.G0 = ar
	bp = *(*int32)(unsafe.Add(a, uint32(D)+112))
	if bp != 0 {
		goto T
	}
U:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bq != 0 {
		k = aq
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if br == 0 {
		k = aq
		goto e
	}
	k = -1
e:
	m.G0 = ar + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if by&64 != 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	av = bz - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, _consts[11])) = ba
	e = k
	goto p
a:
	m.StepsLeft = b
	return
L:
	base.MemoryCopy(m, ac, a8, r)
	goto M
N:
	o = 0
	goto Q
R:
	base.MemoryCopy(m, ao, h, o)
	goto S
V:
	t = *(*int32)(unsafe.Add(a, uint32(as)))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if E&14 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	if at == 0 {
		goto W
	}
	F = at
X:
	bt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bt == F {
		goto j
	}
	if E&8 != 0 {
		goto Y
	}
Z:
	if E&4 != 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	m.StepsLeft = b - 1
	bx = Fn4293(m, bw, F)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto s
	}
j:
	k = t
	goto e
T:
	m.StepsLeft = b - 1
	as = Fn4404(m, D+88, g)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto V
	}
	goto U
s:
	k = -1
	goto e
W:
	m.StepsLeft = b - 1
	bs = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	F = bs
	goto X
Y:
	m.StepsLeft = b - 1
	au = Fn4292(m, F, D, g)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto ab
	}
	if E&1 != 0 {
		goto j
	}
	goto Z
ab:
	k = au
	goto e
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bu != D {
		k = 0
		goto e
	}
	goto s
ac:
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if H&14 == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	if az == 0 {
		goto ad
	}
	I = az
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bG == I {
		goto k
	}
	if H&8 != 0 {
		goto af
	}
ag:
	if H&4 != 0 {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	m.StepsLeft = b - 1
	bK = Fn4293(m, bJ, I)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto t
	}
k:
	l = u
	goto d
H:
	m.StepsLeft = b - 1
	ay = Fn4404(m, G+88, f)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto ac
	}
	goto I
t:
	l = -1
	goto d
ad:
	m.StepsLeft = b - 1
	bF = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	I = bF
	goto ae
af:
	m.StepsLeft = b - 1
	aA = Fn4292(m, I, G, f)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto ai
	}
	if H&1 != 0 {
		goto k
	}
	goto ag
ai:
	l = aA
	goto d
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bH != G {
		l = 0
		goto d
	}
	goto t
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if aH&8192 != 0 {
		goto aj
	}
	if aH&32768 == 0 {
		goto ak
	}
al:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(cm) {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aK != 0 {
		T = aK
		goto u
	}
	m.StepsLeft = b - 1
	cp = Fn4284(m, l0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	T = cp
u:
	m.StepsLeft = b - 1
	p = Fn4437(m, T, f, d)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if cs == 0 {
		goto v
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(ct != 10)|base.B2i32(aL != 1) == 0 {
		goto an
	}
	aN = aL
	aO = v
ao:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
v:
	goto c
J:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bO = Fn4664(m, bN, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bM
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bQ
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8429810, c+32)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
K:
	aB = P & 128
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bU == 10 {
		goto ap
	}
	if aB == 0 {
		goto l
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b2 == 0 {
		goto l
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if b3&2 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3133(m, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
ap:
	if aB != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	bW = Fn3177(m, e, d, 1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = J
	if aC&65280 != 0 {
		goto ar
	}
	aD = J
as:
	m.StepsLeft = b - 1
	Fn3172(m, aD+24, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto o
aq:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
ar:
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aD = b0
	goto as
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Q
	if aE&65280 != 0 {
		goto at
	}
au:
	aF = c + 80
	m.StepsLeft = b - 1
	b7 = Fn3138(m, e, aF, 1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4547(m, aF)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6 + 1
	goto au
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if e != -1 {
		goto av
	}
	aI = 8593637
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cc
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8429865, c - -64)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
av:
	m.StepsLeft = b - 1
	cd = Fn4664(m, f, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aI = cf
	goto aw
ak:
	ch = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if e != -1 {
		goto ax
	}
	aJ = 8593637
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ch
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504827, c+48)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto al
ax:
	m.StepsLeft = b - 1
	ci = Fn4664(m, f, c+80, c+124, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aJ = ck
	goto ay
am:
	m.StepsLeft = b - 1
	cn = Fn4282(m, l0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	T = cn
	goto u
an:
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if aM&65280 == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = cv
	aO = U
	goto ao
A:
	cw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cw
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8516295, c+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
B:
	cy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8505970, c)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	cC = Fn4282(m, l0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	W = cC
	goto m
E:
	X = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if aT&65280 == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	aU = cN
	aV = X
	goto F
}
func Fn953(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, b, aI, aJ, aK, aL, O, p, B, C, D, P, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, g, q, Q, R, S, aV, r, E, aW, aX, T int32
	var U, V, aY, s, W, aZ, d, a0, a1, X, a2, Y, a3, t, Z, a4 int32
	var l, a5, a6, aa, ab, a7, ac, a8, u, ad, a9, n, ba, bb, ae, e int32
	var af, ag, ah, ai, bc, aj int32
	var bd, be, ak, bf, bg, bh, bi, bj, bk, v, bl, al, w, am, an, bm int64
	var bn, ao, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, F, ap, aq, o, bD, bE, bF, j, bG, f, ar, as, h, at, bH int64
	var bI, bJ, au, bK, G, av, bL, bM, x, aw, ax, H, bN, bO, ay, bP int64
	var I, az, bQ, bR, y, aA, aB, J, bS, bT, z, aC, bU, bV, bW, bX int64
	var k, bY, bZ, b0, K, L, aD, b1, b2, A, N, aE, i, aF, aG int64
	_, _ = a6, bb
	aH = m.G0
	b = aH - 48
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aI == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	switch aJ - 2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aK - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
i:
	m.StepsLeft = c - 1
	Fn951(m, l0)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aL == 0 {
		goto j
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l0)))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	v = Fn941(m, bi, bj, bk, 0)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if O == 2 {
		goto s
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = base.I64_extend_i32_s(D) - v
	am = 0
	P = 0
	if base.B2i32(am <= al&w)&(base.B2i32(al < am)|base.B2i32(base.I64_extend_i32_s(P-O) < w)) == P {
		goto t
	}
	an = w
u:
	if 0 <= D {
		goto v
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ao = bn + (base.I64_extend_i32_s(0-D) - v) - 7
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
j:
	m.StepsLeft = c - 1
	Fn951(m, l0)
	a = m.M
	c = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if aM != 0 {
		goto x
	}
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch aN - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
k:
	m.StepsLeft = c - 1
	Fn951(m, l0)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aO == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aP != 1 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	ap = 5
	aq = base.I64_div_s(F, ap)
	o = F - aq*ap
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	j = Fn941(m, bD, bE, bF, 0)
	a = m.M
	c = m.StepsLeft
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = bG + aq*7
	if 0 < F {
		goto B
	}
	if o == 0 {
		goto C
	}
	if j == 0 {
		goto D
	}
	if j+o <= 0 {
		goto E
	}
	as = f
F:
	h = as
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h + o
l:
	m.StepsLeft = c - 1
	Fn951(m, l0)
	a = m.M
	c = m.StepsLeft
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = at
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	au = bI*60 + bH*3600 + bJ
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = au
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < G {
		goto G
	}
	av = 9
H:
	bL = base.I64_div_s((av+G)*153+2, int64(5))
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	x = bM - base.I64_extend_i32_u(base.B2i32(G < 3))
	if x < 0 {
		goto I
	}
	aw = x
J:
	ax = base.I64_div_s(aw, int64(400))
	H = ax*-400 + x
	bN = base.I64_div_s(H, int64(4))
	bO = base.I64_div_s(H, int64(-100))
	ay = au + (bK+bL+ax*146097+bN+H*365+bO-719469)*43200
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = ay
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < I {
		goto K
	}
	az = 9
L:
	bQ = base.I64_div_s((az+I)*153+2, int64(5))
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	y = bR - base.I64_extend_i32_u(base.B2i32(I < 3))
	if y < 0 {
		goto M
	}
	aA = y
N:
	aB = base.I64_div_s(aA, int64(400))
	J = aB*-400 + y
	bS = base.I64_div_s(J, int64(4))
	bT = base.I64_div_s(J, int64(-100))
	z = (bP+bQ+aB*146097+bS+J*365+bT-719469)*43200 + ay
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch aQ - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
		g = l1
	}
R:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	if g == q {
		goto d
	}
	Q = b + 44
	R = b + 32
	S = b + 28
	aV = m.G0
	r = aV - 16
	m.G0 = r
	if g == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	E = Fn930(m, g, z, r+8)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto e
	}
	if Q != 0 {
		goto S
	}
T:
	if S != 0 {
		goto U
	}
V:
	if R == 0 {
		goto e
	}
	bU = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = bU
e:
	m.G0 = r + 16
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	bW = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	T = b + 24
	U = 16
	V = b + U
	aY = m.G0
	s = aY - U
	m.G0 = s
	if g == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	W = Fn930(m, g, bV-bW, s+8)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto f
	}
	if T != 0 {
		goto W
	}
X:
	if V == 0 {
		goto f
	}
	bX = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = bX
f:
	m.G0 = s + 16
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d != a0 {
		i = k
		e = d
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if a1 == 0 {
		i = k
		e = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(a2 == 0)|X != 0 {
		goto m
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Y = b + 12
	a3 = m.G0
	t = a3 - 16
	m.G0 = t
	if g == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Z = Fn930(m, g, bY-base.I64_extend_i32_u(d)-7200, t+8)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto g
	}
	if Y != 0 {
		goto Y
	}
Z:
	if b == 0 {
		goto g
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
g:
	m.G0 = t + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == a5 {
		i = k
		e = d
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)))
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	a6 = base.B2i32(L-base.I64_extend_i32_s(l) < K)
	if L-base.I64_extend_i32_s(l) < K {
		goto aa
	}
	aD = k
ab:
	if L-base.I64_extend_i32_s(l) < K {
		goto ac
	}
	aa = d
ad:
	i = aD
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if i != int64(-9223372036854775807-1) {
		goto ae
	}
	ai = e
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = aF + base.I64_extend_i32_s(0-ai)
	m.StepsLeft = c - 1
	Fn939(m, l0, g)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto ag
	}
d:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	m.G0 = b + 48
	m.StepsLeft = c
	return
p:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf + bg + ak
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd + be
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh + 1
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto i
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if v == 0 {
		goto ah
	}
	if p != 0 {
		C = p
		goto n
	}
	B = 7
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = B
	C = B
n:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(C) + (bl - v)
	goto j
ah:
	if p != 0 {
		B = p - 7
		goto ai
	}
	C = 0
	goto n
t:
	an = w + 7
	goto u
v:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ao = bm + an
	goto w
x:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bo + bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bq + br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bs + bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bu + bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw + bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by + bz
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA + bB
	goto y
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC + 1
	goto k
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto k
B:
	if o == 0 {
		goto aj
	}
	if j == 6 {
		goto ak
	}
	if 5 < j+o {
		goto al
	}
	ar = f
am:
	h = ar
	goto a
aj:
	if j == 6 {
		h = f - 1
		goto a
	}
	if j != 0 {
		h = f
		goto a
	}
	h = f - 2
	goto a
ak:
	h = f + 1
	goto a
al:
	ar = f + 2
	goto am
C:
	if base.B2i32(j == 0) != 0 {
		h = f + 1
		goto a
	}
	if j != 6 {
		h = f
		goto a
	}
	h = f + 2
	goto a
D:
	h = f - 1
	goto a
E:
	as = f - 2
	goto F
G:
	av = -3
	goto H
I:
	aw = x - 399
	goto J
K:
	az = -3
	goto L
M:
	aA = y - 399
	goto N
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = aU
	goto R
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z + base.I64_extend_i32_s(aS*-3600-aT)
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = z + base.I64_extend_i32_s(0-aR)
	goto d
S:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	goto T
U:
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(S))) = aX
	goto V
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ
	goto X
m:
	ab = 0
	if base.B2i32(X == ab)|base.B2i32(ab < d) != 0 {
		i = k
		e = d
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if a7 != 0 {
		i = k
		e = d
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ac = b + 12
	a8 = m.G0
	u = a8 - 16
	m.G0 = u
	if g == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	ad = Fn930(m, g, b1-base.I64_extend_i32_s(d)+7200, u+8)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		goto h
	}
	if ac != 0 {
		goto an
	}
ao:
	if b == 0 {
		goto h
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
h:
	m.G0 = u + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == ba {
		i = k
		e = d
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	bb = base.B2i32(N-base.I64_extend_i32_s(n) < A)
	if N-base.I64_extend_i32_s(n) < A {
		goto ap
	}
	aE = A
aq:
	if N-base.I64_extend_i32_s(n) < A {
		goto ar
	}
	ae = n
as:
	i = aE
	e = ae
	goto b
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	goto Z
aa:
	aD = b0
	goto ab
ac:
	aa = l
	goto ad
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	goto ao
ap:
	aE = k
	goto aq
ar:
	ae = d
	goto as
ae:
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = aF - base.I64_extend_i32_s(e)
	if i+base.I64_extend_i32_s(af-e) <= aG {
		goto at
	}
	ag = e
au:
	if aG < i {
		goto av
	}
	ah = e
aw:
	ai = ah
	goto af
at:
	ag = af
	goto au
av:
	ah = ag
	goto aw
ag:
	m.StepsLeft = c
	return
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, cp, e, I, cq, H, J, cr, cs, a2, ct, cu, K, a3, a4, a5 int32
	var cv, a6, L, cw, i, g, a7, cx, cy, a8, a9, j, cz, cA, ba, cB int32
	var cC, h, N, cD, d, cE, cF, bb, cG, cH, cI, cJ, cK, c, bc, bd int32
	var O, k, P, l, Q, be, cL, cM, R, bf, bg, bh, S, T, cN, cO int32
	var cP, bi, bj, U, n, V, o, W, bk, cQ, cR, X, bl, bm, bn, Y int32
	var Z, cS, cT, cU, bo, bp, aa, p, ab, q, ac, bq, cV, cW, ad, br int32
	var bs, bt, ae, af, cX, cY, cZ, bu, bv, ag, r, ah, s, ai, bw, c0 int32
	var c1, aj, bx, by, bz, ak, al, c2, c3, c4, bA, bB, am, t, an, u int32
	var ao, bC, c5, c6, ap, bD, bE, bF, aq, ar, c7, c8, c9, bG, bH, as int32
	var v, at, w, au, bI, da, db, av, bJ, bK, bL, aw, ax, dc, dd, de int32
	var bM, bN, ay, x, az, y, aA, bO, df, dg, aB, bP, bQ, bR, aC, aD int32
	var dh, di, dj, bS, bT, aE, z, aF, A, aG, bU, dk, dl, aH, bV, bW int32
	var bX, aI, aJ, dm, dn, do, bY, bZ, aK, B, aL, C, aM, b0, dp, dq int32
	var aN, b1, b2, b3, aO, aP, dr, ds, dt, b4, b5, aQ, D, aR, E, aS int32
	var b6, du, dv, aT, b7, b8, b9, aU, aV, dw, dx, dy, ca, cb, aW, F int32
	var aX, G, aY, cc, dz, dA, aZ, cd, ce, cf, a0, a1, dB, dC, dD, dE int32
	var cg, dF, dG, ch, dH, ci, cj, ck, cl, cm, cn, co, dI int32
	f = 0
	cp = m.G0
	e = cp - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 2047
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(I) {
		goto t
	}
	H = 1
	if I == 0 {
		i = H
		g = f
		goto c
	}
	J = l0 + 48
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cr == 4 {
		goto u
	}
	a2 = 1
	m.StepsLeft = a - 1
	ct = Fn685(m, J, e+8, a2)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if ct != 0 {
		goto e
	}
	ci = 9
	cj = J
	ck = a2
v:
	cl = ci
	cm = cj
	cn = ck
	co = 0
w:
	m.StepsLeft = a - 1
	Fn661(m, cl, cn, 0, co, cm)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
t:
	m.StepsLeft = a - 1
	Fn660(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq == 0 {
		ci = 1
		cj = f
		ck = f
		goto v
	}
b:
	m.StepsLeft = a
	return
c:
	a7 = 0
	cx = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if base.B2i32(i == a7)|base.B2i32(cx != 4096) == a7 {
		goto x
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(b, _consts[12]))
	if a9 == a8 {
		goto y
	}
	j = a9
z:
	cz = *(*int32)(unsafe.Add(b, uint32(j)+4))
	*(*int32)(unsafe.Add(b, uint32(e+12))) = cz
	cA = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	ba = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ba
	m.StepsLeft = a - 1
	Fn4415(m, ba)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	h = cA
	N = a8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if cD <= N {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+8))
	switch d - 4095 {
	case 0:
		goto g
	case 1:
		goto B
	default:
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if d&1 != 0 {
		goto C
	}
D:
	if d&2 != 0 {
		goto E
	}
F:
	if d&4 != 0 {
		goto G
	}
H:
	if d&8 != 0 {
		goto I
	}
J:
	if d&16 != 0 {
		goto K
	}
L:
	if d&32 != 0 {
		goto M
	}
N:
	if d&64 != 0 {
		goto O
	}
P:
	if d&128 != 0 {
		goto Q
	}
R:
	if d&256 != 0 {
		goto S
	}
T:
	if d&512 != 0 {
		goto U
	}
V:
	if d&1024 == 0 {
		goto d
	}
	ca = 8541746
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cb != 0 {
		goto W
	}
	cf = ca
X:
	a0 = cf
	a1 = 0
h:
	m.StepsLeft = a - 1
	dB = Fn6299(m, a1)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	m.StepsLeft = a - 1
	dD = Fn6299(m, dC)
	b = m.M
	a = m.StepsLeft
	if dB-dD != 0 {
		goto d
	}
a:
	dE = *(*int32)(unsafe.Add(b, uint32(j)+12))
	cg = 4
	dF = *(*int32)(unsafe.Add(b, uint32(h+cg)))
	dG = int32(*(*uint8)(unsafe.Add(b, uint32(dE+dF+cg))))
	if dG != 1 {
		goto d
	}
	ch = c
Y:
	m.StepsLeft = a - 1
	Fn723(m, l1, ch)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
d:
	h = h + 8
	N = N + 1
	goto A
e:
	if I != 2 {
		i = H
		g = f
		goto c
	}
	K = l0 - -64
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if a3 != 6 {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(K)))
	if a6 == 0 {
		i = H
		g = f
		goto c
	}
	L = a6
aa:
	cw = *(*int32)(unsafe.Add(b, uint32(L)+12))
	i = base.B2i32(cw != 2)
	g = L + 16
	goto c
u:
	cs = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = cs
	goto e
Z:
	if a3 == 1 {
		i = H
		g = f
		goto c
	}
	a4 = 2
	m.StepsLeft = a - 1
	a5 = Fn678(m, K, a4)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if a5 != 0 {
		L = a5
		goto aa
	}
	cl = 9
	cm = K
	cn = a4
	co = 5
	goto w
x:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8522983, 0)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	goto f
y:
	j = 9024116
	goto z
g:
	cK = *(*int32)(unsafe.Add(b, uint32(h)))
	ch = cK
	goto Y
B:
	cE = *(*int32)(unsafe.Add(b, uint32(j)+12))
	cF = *(*int32)(unsafe.Add(b, uint32(h+4)))
	bb = cE + cF
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(bb+5))))
	cH = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if cG != cH {
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(bb+6))))
	cJ = int32(*(*int8)(unsafe.Add(b, uint32(g)+1)))
	if cI != cJ {
		goto d
	}
	goto g
C:
	bc = 8564925
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bd != 0 {
		goto ab
	}
	bh = bc
ac:
	S = bh
	T = 0
i:
	m.StepsLeft = a - 1
	cN = Fn6299(m, T)
	b = m.M
	a = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	cP = Fn6299(m, cO)
	b = m.M
	a = m.StepsLeft
	if cN-cP == 0 {
		goto a
	}
	goto D
ab:
	O = c + 1
	k = bc
	P = 6
	l = bd
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	be = 0
	if base.B2i32(Q == be)|base.B2i32(P == be) != 0 {
		S = k
		T = l
		goto i
	}
	if l != Q {
		goto ae
	}
af:
	R = 1
	bf = k + R
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bg != 0 {
		O = O + R
		k = bf
		P = P - R
		l = bg
		goto ad
	}
	bh = bf
	goto ac
ae:
	m.StepsLeft = a - 1
	cL = Fn6299(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cM = Fn6299(m, Q)
	b = m.M
	a = m.StepsLeft
	if cL != cM {
		S = k
		T = l
		goto i
	}
	goto af
E:
	bi = 8564933
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bj != 0 {
		goto ag
	}
	bn = bi
ah:
	Y = bn
	Z = 0
j:
	m.StepsLeft = a - 1
	cS = Fn6299(m, Z)
	b = m.M
	a = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	cU = Fn6299(m, cT)
	b = m.M
	a = m.StepsLeft
	if cS-cU == 0 {
		goto a
	}
	goto F
ag:
	U = c + 1
	n = bi
	V = 7
	o = bj
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	bk = 0
	if base.B2i32(W == bk)|base.B2i32(V == bk) != 0 {
		Y = n
		Z = o
		goto j
	}
	if o != W {
		goto aj
	}
ak:
	X = 1
	bl = n + X
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bm != 0 {
		U = U + X
		n = bl
		V = V - X
		o = bm
		goto ai
	}
	bn = bl
	goto ah
aj:
	m.StepsLeft = a - 1
	cQ = Fn6299(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cR = Fn6299(m, W)
	b = m.M
	a = m.StepsLeft
	if cQ != cR {
		Y = n
		Z = o
		goto j
	}
	goto ak
G:
	bo = 8564913
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bp != 0 {
		goto al
	}
	bt = bo
am:
	ae = bt
	af = 0
k:
	m.StepsLeft = a - 1
	cX = Fn6299(m, af)
	b = m.M
	a = m.StepsLeft
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	m.StepsLeft = a - 1
	cZ = Fn6299(m, cY)
	b = m.M
	a = m.StepsLeft
	if cX-cZ == 0 {
		goto a
	}
	goto H
al:
	aa = c + 1
	p = bo
	ab = 10
	q = bp
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	bq = 0
	if base.B2i32(ac == bq)|base.B2i32(ab == bq) != 0 {
		ae = p
		af = q
		goto k
	}
	if q != ac {
		goto ao
	}
ap:
	ad = 1
	br = p + ad
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bs != 0 {
		aa = aa + ad
		p = br
		ab = ab - ad
		q = bs
		goto an
	}
	bt = br
	goto am
ao:
	m.StepsLeft = a - 1
	cV = Fn6299(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cW = Fn6299(m, ac)
	b = m.M
	a = m.StepsLeft
	if cV != cW {
		ae = p
		af = q
		goto k
	}
	goto ap
I:
	bu = 8564879
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bv != 0 {
		goto aq
	}
	bz = bu
ar:
	ak = bz
	al = 0
l:
	m.StepsLeft = a - 1
	c2 = Fn6299(m, al)
	b = m.M
	a = m.StepsLeft
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	m.StepsLeft = a - 1
	c4 = Fn6299(m, c3)
	b = m.M
	a = m.StepsLeft
	if c2-c4 == 0 {
		goto a
	}
	goto J
aq:
	ag = c + 1
	r = bu
	ah = 6
	s = bv
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	bw = 0
	if base.B2i32(ai == bw)|base.B2i32(ah == bw) != 0 {
		ak = r
		al = s
		goto l
	}
	if s != ai {
		goto at
	}
au:
	aj = 1
	bx = r + aj
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if by != 0 {
		ag = ag + aj
		r = bx
		ah = ah - aj
		s = by
		goto as
	}
	bz = bx
	goto ar
at:
	m.StepsLeft = a - 1
	c0 = Fn6299(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c1 = Fn6299(m, ai)
	b = m.M
	a = m.StepsLeft
	if c0 != c1 {
		ak = r
		al = s
		goto l
	}
	goto au
K:
	bA = 8564896
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bB != 0 {
		goto av
	}
	bF = bA
aw:
	aq = bF
	ar = 0
m:
	m.StepsLeft = a - 1
	c7 = Fn6299(m, ar)
	b = m.M
	a = m.StepsLeft
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	m.StepsLeft = a - 1
	c9 = Fn6299(m, c8)
	b = m.M
	a = m.StepsLeft
	if c7-c9 == 0 {
		goto a
	}
	goto L
av:
	am = c + 1
	t = bA
	an = 4
	u = bB
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	bC = 0
	if base.B2i32(ao == bC)|base.B2i32(an == bC) != 0 {
		aq = t
		ar = u
		goto m
	}
	if u != ao {
		goto ay
	}
az:
	ap = 1
	bD = t + ap
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bE != 0 {
		am = am + ap
		t = bD
		an = an - ap
		u = bE
		goto ax
	}
	bF = bD
	goto aw
ay:
	m.StepsLeft = a - 1
	c5 = Fn6299(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c6 = Fn6299(m, ao)
	b = m.M
	a = m.StepsLeft
	if c5 != c6 {
		aq = t
		ar = u
		goto m
	}
	goto az
M:
	bG = 8564869
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bH != 0 {
		goto aA
	}
	bL = bG
aB:
	aw = bL
	ax = 0
n:
	m.StepsLeft = a - 1
	dc = Fn6299(m, ax)
	b = m.M
	a = m.StepsLeft
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	m.StepsLeft = a - 1
	de = Fn6299(m, dd)
	b = m.M
	a = m.StepsLeft
	if dc-de == 0 {
		goto a
	}
	goto N
aA:
	as = c + 1
	v = bG
	at = 8
	w = bH
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	bI = 0
	if base.B2i32(au == bI)|base.B2i32(at == bI) != 0 {
		aw = v
		ax = w
		goto n
	}
	if w != au {
		goto aD
	}
aE:
	av = 1
	bJ = v + av
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bK != 0 {
		as = as + av
		v = bJ
		at = at - av
		w = bK
		goto aC
	}
	bL = bJ
	goto aB
aD:
	m.StepsLeft = a - 1
	da = Fn6299(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	db = Fn6299(m, au)
	b = m.M
	a = m.StepsLeft
	if da != db {
		aw = v
		ax = w
		goto n
	}
	goto aE
O:
	bM = 8564902
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bN != 0 {
		goto aF
	}
	bR = bM
aG:
	aC = bR
	aD = 0
o:
	m.StepsLeft = a - 1
	dh = Fn6299(m, aD)
	b = m.M
	a = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	m.StepsLeft = a - 1
	dj = Fn6299(m, di)
	b = m.M
	a = m.StepsLeft
	if dh-dj == 0 {
		goto a
	}
	goto P
aF:
	ay = c + 1
	x = bM
	az = 9
	y = bN
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bO = 0
	if base.B2i32(aA == bO)|base.B2i32(az == bO) != 0 {
		aC = x
		aD = y
		goto o
	}
	if y != aA {
		goto aI
	}
aJ:
	aB = 1
	bP = x + aB
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bQ != 0 {
		ay = ay + aB
		x = bP
		az = az - aB
		y = bQ
		goto aH
	}
	bR = bP
	goto aG
aI:
	m.StepsLeft = a - 1
	df = Fn6299(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dg = Fn6299(m, aA)
	b = m.M
	a = m.StepsLeft
	if df != dg {
		aC = x
		aD = y
		goto o
	}
	goto aJ
Q:
	bS = 8564857
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bT != 0 {
		goto aK
	}
	bX = bS
aL:
	aI = bX
	aJ = 0
p:
	m.StepsLeft = a - 1
	dm = Fn6299(m, aJ)
	b = m.M
	a = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	m.StepsLeft = a - 1
	do = Fn6299(m, dn)
	b = m.M
	a = m.StepsLeft
	if dm-do == 0 {
		goto a
	}
	goto R
aK:
	aE = c + 1
	z = bS
	aF = 6
	A = bT
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	bU = 0
	if base.B2i32(aG == bU)|base.B2i32(aF == bU) != 0 {
		aI = z
		aJ = A
		goto p
	}
	if A != aG {
		goto aN
	}
aO:
	aH = 1
	bV = z + aH
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bW != 0 {
		aE = aE + aH
		z = bV
		aF = aF - aH
		A = bW
		goto aM
	}
	bX = bV
	goto aL
aN:
	m.StepsLeft = a - 1
	dk = Fn6299(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dl = Fn6299(m, aG)
	b = m.M
	a = m.StepsLeft
	if dk != dl {
		aI = z
		aJ = A
		goto p
	}
	goto aO
S:
	bY = 8564849
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bZ != 0 {
		goto aP
	}
	b3 = bY
aQ:
	aO = b3
	aP = 0
q:
	m.StepsLeft = a - 1
	dr = Fn6299(m, aP)
	b = m.M
	a = m.StepsLeft
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	m.StepsLeft = a - 1
	dt = Fn6299(m, ds)
	b = m.M
	a = m.StepsLeft
	if dr-dt == 0 {
		goto a
	}
	goto T
aP:
	aK = c + 1
	B = bY
	aL = 6
	C = bZ
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	b0 = 0
	if base.B2i32(aM == b0)|base.B2i32(aL == b0) != 0 {
		aO = B
		aP = C
		goto q
	}
	if C != aM {
		goto aS
	}
aT:
	aN = 1
	b1 = B + aN
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b2 != 0 {
		aK = aK + aN
		B = b1
		aL = aL - aN
		C = b2
		goto aR
	}
	b3 = b1
	goto aQ
aS:
	m.StepsLeft = a - 1
	dp = Fn6299(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dq = Fn6299(m, aM)
	b = m.M
	a = m.StepsLeft
	if dp != dq {
		aO = B
		aP = C
		goto q
	}
	goto aT
U:
	b4 = 8564887
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b5 != 0 {
		goto aU
	}
	b9 = b4
aV:
	aU = b9
	aV = 0
r:
	m.StepsLeft = a - 1
	dw = Fn6299(m, aV)
	b = m.M
	a = m.StepsLeft
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	m.StepsLeft = a - 1
	dy = Fn6299(m, dx)
	b = m.M
	a = m.StepsLeft
	if dw-dy == 0 {
		goto a
	}
	goto V
aU:
	aQ = c + 1
	D = b4
	aR = 7
	E = b5
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	b6 = 0
	if base.B2i32(aS == b6)|base.B2i32(aR == b6) != 0 {
		aU = D
		aV = E
		goto r
	}
	if E != aS {
		goto aX
	}
aY:
	aT = 1
	b7 = D + aT
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if b8 != 0 {
		aQ = aQ + aT
		D = b7
		aR = aR - aT
		E = b8
		goto aW
	}
	b9 = b7
	goto aV
aX:
	m.StepsLeft = a - 1
	du = Fn6299(m, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dv = Fn6299(m, aS)
	b = m.M
	a = m.StepsLeft
	if du != dv {
		aU = D
		aV = E
		goto r
	}
	goto aY
W:
	aW = c + 1
	F = ca
	aX = 2
	G = cb
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	cc = 0
	if base.B2i32(aY == cc)|base.B2i32(aX == cc) != 0 {
		a0 = F
		a1 = G
		goto h
	}
	if G != aY {
		goto a0
	}
s:
	aZ = 1
	cd = F + aZ
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if ce != 0 {
		aW = aW + aZ
		F = cd
		aX = aX - aZ
		G = ce
		goto aZ
	}
	cf = cd
	goto X
a0:
	m.StepsLeft = a - 1
	dz = Fn6299(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn6299(m, aY)
	b = m.M
	a = m.StepsLeft
	if dz != dA {
		a0 = F
		a1 = G
		goto h
	}
	goto s
	goto s
}
func Fn1332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, cy, d, cz, cA, a0, af, cB, a1, cC, cD, n, cE, a2, a3, c int32
	var cF, a4, I, cG, a5, a6, cH, cI, cJ, p, cK, a7, a8, cL, i, cM int32
	var a9, q, J, ba, cN, cO, cP, bb, bc, ag, r, ah, s, ai, bd, cQ int32
	var cR, aj, be, bf, bg, ak, al, cS, cT, cU, t, bh, cV, am, K, an int32
	var bi, bj, bk, cW, bl, bm, bn, bo, bp, ao, bq, br, bs, bt, cX, bu int32
	var ap, bv, bw, cY, bx, cZ, by, bz, c0, u, L, bA, bB, aq, v, w int32
	var ar, c1, c2, bC, bD, bE, N, O, c3, c4, c5, bF, j, P, c6, bG int32
	var c7, c8, c9, e, as, x, bH, f, da, bI, bJ, at, Q, au, av, bK int32
	var bL, aw, bM, bN, bO, bP, bQ, bR, db, dc, dd, R, de, S, df, bS int32
	var T, dg, ax, o, bT, bU, bV, bW, ay, bX, bY, bZ, az, b0, b1, dh int32
	var y, l, aA, aB, di, U, dj, dk, dl, dm, k, b2, dn, b3, do, b4 int32
	var dp, dq, dr, ds, dt, du, V, z, dv, b5, b6, W, dw, aC, aD, dx int32
	var dy, b7, dz, dA, b8, aE, b9, aF, A, B, aG, dB, dC, ca, cb, cc int32
	var X, Y, dD, dE, dF, g, dG, dH, dI, dJ, dK, cd, dL, ce, aH, cf int32
	var aI, C, D, aJ, dM, dN, cg, ch, ci, Z, aa, dO, dP, dQ, cj, dR int32
	var dS, E, aK, ck, aL, aM, aN, ab, cl, aO, aP, aQ, cm, aR, aS, aT int32
	var ac, cn, aU, aV, dT, dU, co, aW, cp, aX, F, G, aY, dV, dW, cq int32
	var cr, cs, ad, ae, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, ct int32
	var cu, d8, cv, d9, ea, eb, cw, ec, ed, cx, ee, ef, h int32
	var aZ, eg, eh, ei, ej int64
	_, _, _, _ = cH, cM, dx, ec
	H = 0
	cy = m.G0
	d = cy - 32
	m.G0 = d
	cz = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	if cz != 1 {
		goto n
	}
	cA = int32(*(*uint8)(unsafe.Add(b, _consts[14])))
	if cA&1 != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[15]))
	if a0 != 0 {
		goto C
	}
	af = 0
D:
	cB = *(*int32)(unsafe.Add(b, _consts[16]))
	a1 = *(*int32)(unsafe.Add(b, _consts[17]))
	if af != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	m.T0[a1].(func(*base.Module, int32, int32, int32))(m, 2, 8404341, 0)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	h = -1
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return h
n:
	n = -1
	switch l0 {
	case 0, 1, 2, 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	default:
		h = n
		goto c
	}
C:
	af = a0 + 16
	goto D
E:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cB
	*(*int32)(unsafe.Add(b, uint32(d))) = af
	m.StepsLeft = a - 1
	m.T0[a1].(func(*base.Module, int32, int32, int32))(m, 2, 8570135, d)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC == 0 {
		h = -1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	h = 0
	goto c
i:
	cM = base.B2i32(l0 == 3)
	a9 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l0&-2 != 2 {
		goto I
	}
	if l0 != 2 {
		goto o
	}
	ct = 58
	m.StepsLeft = a - 1
	cu = Fn6385(m, c, ct)
	b = m.M
	a = m.StepsLeft
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(cu))))
	if d8 == ct {
		goto J
	}
	cv = 0
K:
	if cv == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	m.T0[ea].(func(*base.Module, int32, int32, int32))(m, 2, 8565601, 0)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	h = n
	goto c
p:
	i = I
	goto i
L:
	if int32(1)<<(uint(a5)%32)&8388639 == 0 {
		goto p
	}
	p = I
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 1 {
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(p+c-2))))
	a7 = cK - 9
	if base.B2i32(23 < uint32(a7))|base.B2i32(int32(1)<<(uint(a7)%32)&8388639 == 0) != 0 {
		goto q
	}
	p = p - 1
	goto M
G:
	a6 = *(*int32)(unsafe.Add(b, _consts[18]))
	if a6 != 0 {
		goto N
	}
O:
	m.StepsLeft = a - 1
	Fn72(m, 11203368)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
F:
	a2 = *(*int32)(unsafe.Add(b, uint32(l1)))
	if a2 == 0 {
		h = n
		goto c
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if a3 == 0 {
		h = n
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn4882(m, a2, a3)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a4 = 0
	I = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if I == a4 {
		i = a4
		goto i
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(I+c-1))))
	a5 = cG - 9
	if uint32(a5) <= 23 {
		goto L
	}
	goto p
H:
	m.StepsLeft = a - 1
	Fn1333(m, l1)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto d
N:
	m.StepsLeft = a - 1
	cH = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d+24, 4, 11203368)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto O
P:
	a8 = p - 1
	cL = 0
	*(*uint8)(unsafe.Add(b, uint32(a8+c))) = uint8(cL)
	i = a8
	goto i
q:
	goto P
I:
	if l0 == 3 {
		goto Q
	}
	q = a9
R:
	J = 0
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != J {
		goto T
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = i
	if uint32(i) < 5 {
		goto r
	}
	bb = 8564943
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bc != 0 {
		goto U
	}
	bg = bb
V:
	ak = bg
	al = 0
s:
	m.StepsLeft = a - 1
	cS = Fn6299(m, al)
	b = m.M
	a = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	m.StepsLeft = a - 1
	cU = Fn6299(m, cT)
	b = m.M
	a = m.StepsLeft
	if cS-cU != 0 {
		goto r
	}
	t = c + 1
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(t-1))))
	if bh != 32 {
		goto X
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if cV == 32 {
		goto t
	}
	am = t
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = am + 1
	an = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	bi = an & 255
	if base.B2i32(bi == 32)|base.B2i32(4294967290 < uint32(an-14)) != 0 {
		am = K
		goto Y
	}
	bj = 1
	switch bi - 43 {
	case 0:
		bk = bj
		goto u
	default:
	case 2:
		goto Z
	}
	bl = K - 1
	bm = an
	bn = bj
aa:
	bo = 0
	bp = bm - 48
	if uint32(bp) <= 9 {
		goto ab
	}
	ap = bo
ac:
	if bn != 0 {
		goto ad
	}
	bv = ap
ae:
	bw = bv
af:
	m.StepsLeft = a - 1
	Fn1333(m, bw)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(b, _consts[19]))
	if bx != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(b, _consts[19])) = c
	goto d
Q:
	q = 0
	goto R
ai:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	m.T0[d6].(func(*base.Module, int32, int32, int32))(m, 2, 8424480, 0)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	h = n
	goto c
T:
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(J+c))))
	switch ba - 10 {
	case 0, 3:
		goto aj
	case 1, 2:
		goto ak
	default:
	}
	if ba == 0 {
		goto ai
	}
ak:
	J = J + 1
	goto S
aj:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	m.T0[cO].(func(*base.Module, int32, int32, int32))(m, 2, 8503434, 0)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	h = n
	goto c
r:
	by = 58
	m.StepsLeft = a - 1
	bz = Fn6385(m, c, by)
	b = m.M
	a = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	if c0 == by {
		goto al
	}
	u = 0
am:
	if u == 0 {
		goto v
	}
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(L)
	bA = 8484282
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bB == L {
		N = bA
		O = L
		goto j
	}
	aq = c + 1
	v = bA
	w = bB
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ar == 0 {
		goto ao
	}
	if w == ar {
		goto w
	}
	m.StepsLeft = a - 1
	c1 = Fn6299(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c2 = Fn6299(m, ar)
	b = m.M
	a = m.StepsLeft
	if c1 == c2 {
		goto w
	}
	N = v
	O = w
j:
	m.StepsLeft = a - 1
	c3 = Fn6299(m, O)
	b = m.M
	a = m.StepsLeft
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	m.StepsLeft = a - 1
	c5 = Fn6299(m, c4)
	b = m.M
	a = m.StepsLeft
	if c3-c5 == 0 {
		goto ap
	}
	b8 = 8468360
	aE = 0
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b9 == aE {
		X = b8
		Y = aE
		goto k
	}
	aF = c + 1
	A = b8
	B = b9
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aG == 0 {
		goto ar
	}
	if B == aG {
		goto x
	}
	m.StepsLeft = a - 1
	dB = Fn6299(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dC = Fn6299(m, aG)
	b = m.M
	a = m.StepsLeft
	if dB == dC {
		goto x
	}
	X = A
	Y = B
k:
	m.StepsLeft = a - 1
	dD = Fn6299(m, Y)
	b = m.M
	a = m.StepsLeft
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	m.StepsLeft = a - 1
	dF = Fn6299(m, dE)
	b = m.M
	a = m.StepsLeft
	if dD-dF == 0 {
		goto as
	}
	ce = 8452946
	aH = 0
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cf == aH {
		Z = ce
		aa = aH
		goto l
	}
	aI = c + 1
	C = ce
	D = cf
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aJ == 0 {
		goto au
	}
	if D == aJ {
		goto y
	}
	m.StepsLeft = a - 1
	dM = Fn6299(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dN = Fn6299(m, aJ)
	b = m.M
	a = m.StepsLeft
	if dM == dN {
		goto y
	}
	Z = C
	aa = D
l:
	m.StepsLeft = a - 1
	dO = Fn6299(m, aa)
	b = m.M
	a = m.StepsLeft
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	m.StepsLeft = a - 1
	dQ = Fn6299(m, dP)
	b = m.M
	a = m.StepsLeft
	if dO-dQ == 0 {
		goto av
	}
	co = 8480827
	aW = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cp == aW {
		ad = co
		ae = aW
		goto m
	}
	aX = c + 1
	F = co
	G = cp
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aY == 0 {
		goto ax
	}
	if G == aY {
		goto z
	}
	m.StepsLeft = a - 1
	dV = Fn6299(m, G)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dW = Fn6299(m, aY)
	b = m.M
	a = m.StepsLeft
	if dV == dW {
		goto z
	}
	ad = F
	ae = G
m:
	m.StepsLeft = a - 1
	dX = Fn6299(m, ae)
	b = m.M
	a = m.StepsLeft
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	m.StepsLeft = a - 1
	dZ = Fn6299(m, dY)
	b = m.M
	a = m.StepsLeft
	if dX-dZ != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1333(m, 401)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
b:
	d1 = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if d1 != c {
		goto v
	}
	d2 = 58
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(d2)
v:
	if q != 0 {
		goto ay
	}
az:
	m.StepsLeft = a - 1
	Fn1334(m, l0, d+24)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto d
U:
	ag = c + 1
	r = bb
	ah = 4
	s = bc
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	bd = 0
	if base.B2i32(ai == bd)|base.B2i32(ah == bd) != 0 {
		ak = r
		al = s
		goto s
	}
	if s != ai {
		goto aB
	}
aC:
	aj = 1
	be = r + aj
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bf != 0 {
		ag = ag + aj
		r = be
		ah = ah - aj
		s = bf
		goto aA
	}
	bg = be
	goto V
aB:
	m.StepsLeft = a - 1
	cQ = Fn6299(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cR = Fn6299(m, ai)
	b = m.M
	a = m.StepsLeft
	if cQ != cR {
		ak = r
		al = s
		goto s
	}
	goto aC
t:
	t = t + 1
	goto W
aD:
	bw = 200
	goto af
X:
	if bh == 0 {
		goto aD
	}
	goto t
u:
	cW = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	bl = K
	bm = cW
	bn = bk
	goto aa
Z:
	bk = 0
	goto u
ab:
	ao = bl + 1
	bq = bp
	br = bo
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = 10
	bt = br*bs - bq
	cX = int32(*(*int8)(unsafe.Add(b, uint32(ao))))
	bu = cX - 48
	if uint32(bu) < uint32(bs) {
		ao = ao + 1
		bq = bu
		br = bt
		goto aE
	}
	ap = bt
	goto ac
ad:
	bv = 0 - ap
	goto ae
ag:
	m.StepsLeft = a - 1
	Fn4827(m, bx)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ah
al:
	u = bz
	goto am
aF:
	N = bD
	O = L
	goto j
ao:
	N = v
	O = w
	goto j
w:
	bC = 1
	bD = v + bC
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if bE != 0 {
		aq = aq + bC
		v = bD
		w = bE
		goto an
	}
	goto aF
ap:
	bF = u + 1
	j = i + c - bF
	P = bF
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if c6 == 32 {
		goto aH
	}
	m.StepsLeft = a - 1
	c7 = Fn4881(m, P)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = c7
	c9 = m.G0
	e = c9 - 48
	m.G0 = e
	as = d + 20
	x = *(*int32)(unsafe.Add(b, uint32(as)))
	if x == 0 {
		k = H
		goto e
	}
	bH = *(*int32)(unsafe.Add(b, _consts[20]))
	if bH != 0 {
		goto aI
	}
	f = 8559568
aJ:
	da = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if da == 0 {
		k = H
		goto e
	}
	bI = 8564817
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bJ == 0 {
		goto aK
	}
	at = x + 1
	Q = bI
	au = 4
	av = bJ
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = 0
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if base.B2i32(au == bK)|(base.B2i32(av != bL)|base.B2i32(bL == bK)) != 0 {
		bO = Q
		bP = av
		goto aM
	}
	aw = 1
	bM = Q + aw
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if bN != 0 {
		at = at + aw
		Q = bM
		au = au - aw
		av = bN
		goto aL
	}
	bO = bM
	bP = 0
aM:
	bQ = bO
	bR = bP
aN:
	db = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if bR-db != 0 {
		k = H
		goto e
	}
	m.StepsLeft = a - 1
	dc = Fn6401(m, x, 8558115)
	b = m.M
	a = m.StepsLeft
	if dc != 0 {
		k = H
		goto e
	}
	if f&3 == 0 {
		o = f
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if dd == 0 {
		goto aO
	}
	R = f + 1
	if R&3 == 0 {
		o = R
		goto f
	}
	de = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if de == 0 {
		y = R
		goto g
	}
	S = f + 2
	if S&3 == 0 {
		o = S
		goto f
	}
	df = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if df == 0 {
		y = S
		goto g
	}
	bS = 3
	T = f + bS
	if T&bS == 0 {
		o = T
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if dg == 0 {
		y = T
		goto g
	}
	ax = f + 4
	if ax&3 != 0 {
		y = ax
		goto g
	}
	o = ax
f:
	bT = o - 5
	bU = o - 4
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = 4
	bW = bT + bV
	ay = bU + bV
	bX = *(*int32)(unsafe.Add(b, uint32(ay)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = ay
		goto aP
	}
	bZ = bW
	az = ay
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = 1
	b1 = bZ + b0
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if dh != 0 {
		bZ = b1
		az = az + b0
		goto aQ
	}
	y = b1
g:
	l = y - f
aR:
	if 4294967287 <= uint32(j) {
		goto aS
	}
	aA = j + 9
	aZ = base.I64_extend_i32_u(l) + base.I64_extend_i32_u(aA)
	if 4294967296 <= uint64(aZ) {
		goto aT
	}
	if aZ == 4294967295 {
		goto aU
	}
	m.StepsLeft = a - 1
	aB = Fn4873(m, base.I32_wrap_i64(aZ)+1)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if j != 0 {
		goto aV
	}
aW:
	U = j + aB
	dj = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	*(*uint8)(unsafe.Add(b, uint32(U)+8)) = uint8(dj)
	eg = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, uint32(U))) = eg
	if l != 0 {
		goto aX
	}
aY:
	dk = 0
	*(*uint8)(unsafe.Add(b, uint32(U+l+9))) = uint8(dk)
	dl = *(*int32)(unsafe.Add(b, uint32(as)))
	m.StepsLeft = a - 1
	Fn4827(m, dl)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(as))) = aB
	k = aA + l
e:
	m.G0 = e + 48
	dq = *(*int32)(unsafe.Add(b, _consts[23]))
	if dq == 0 {
		goto aZ
	}
a0:
	if k == 0 {
		goto a1
	}
	V = k + 15
	m.StepsLeft = a - 1
	z = Fn4873(m, V)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	b5 = 14
	b6 = k + b5
	if uint32(k) <= 4294967280 {
		goto a2
	}
	W = b6
a3:
	if W != 0 {
		goto a4
	}
a5:
	dw = 0
	*(*uint8)(unsafe.Add(b, uint32(W+z))) = uint8(dw)
	aC = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	aD = Fn6397(m, z, V)
	b = m.M
	a = m.StepsLeft
	if aD == V {
		goto a6
	}
	m.StepsLeft = a - 1
	Fn6392(m, z+aD, aC, V-aD)
	b = m.M
	a = m.StepsLeft
a7:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = b6
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = z
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	b7 = aC
a8:
	m.StepsLeft = a - 1
	Fn4827(m, b7)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = 0
	*(*uint8)(unsafe.Add(b, _consts[24])) = uint8(dA)
	goto b
aH:
	bG = 1
	j = j - bG
	P = P + bG
	goto aG
aU:
	b4 = 1
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = b4
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = -4294967295
	m.StepsLeft = a - 1
	Fn4367(m, b4, 8567614, e+32)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = aA
	b3 = 1
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = b3
	m.StepsLeft = a - 1
	Fn4367(m, b3, 8567614, e+16)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 9
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = j
	b2 = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = b2
	m.StepsLeft = a - 1
	Fn4367(m, b2, 8567614, e)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	f = bH
	goto aJ
aK:
	bQ = bI
	bR = 0
	goto aN
aO:
	l = 0
	goto aR
aV:
	base.MemoryCopy(m, aB, x, j)
	goto aW
aX:
	base.MemoryCopy(m, U+9, f, l)
	goto aY
aZ:
	dr = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	ds = Fn4881(m, dr)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[23])) = ds
	goto a0
a1:
	du = *(*int32)(unsafe.Add(b, uint32(d)+20))
	b7 = du
	goto a8
a2:
	W = b5
	goto a3
a4:
	base.MemoryCopy(m, z, int32(8580641), W)
	goto a5
a6:
	m.StepsLeft = a - 1
	dx = Fn6393(m, aC)
	b = m.M
	a = m.StepsLeft
	goto a7
a9:
	X = cb
	Y = aE
	goto k
ar:
	X = A
	Y = B
	goto k
x:
	ca = 1
	cb = A + ca
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if cc != 0 {
		aF = aF + ca
		A = cb
		B = cc
		goto aq
	}
	goto a9
as:
	m.StepsLeft = a - 1
	g = Fn4852(m)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 98784247808
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	dH = 0
	*(*uint8)(unsafe.Add(b, uint32(g)+39)) = uint8(dH)
	eh = *(*int64)(unsafe.Add(b, _consts[25]))
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = eh
	ei = *(*int64)(unsafe.Add(b, _consts[26]))
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = ei
	ej = *(*int64)(unsafe.Add(b, _consts[27]))
	*(*int64)(unsafe.Add(b, uint32(g)+31)) = ej
	m.StepsLeft = a - 1
	Fn317(m, g, 8564815)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if dJ&64 != 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(b, uint32(g)))
	cd = dK - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = cd
	if cd != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
ba:
	Z = ch
	aa = aH
	goto l
au:
	Z = C
	aa = D
	goto l
y:
	cg = 1
	ch = C + cg
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if ci != 0 {
		aI = aI + cg
		C = ch
		D = ci
		goto at
	}
	goto ba
av:
	cj = *(*int32)(unsafe.Add(b, _consts[28]))
	if base.B2i32(cj == 201)|base.B2i32(4294967195 < uint32(cj-400)) != 0 {
		goto b
	}
	if q != 0 {
		goto bb
	}
	dS = *(*int32)(unsafe.Add(b, _consts[29]))
	if dS < 1001 {
		goto h
	}
	E = *(*int32)(unsafe.Add(b, _consts[30]))
	if E == 0 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	ck = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	if base.B2i32(aK == 0)|base.B2i32(aK != ck) != 0 {
		aO = aK
		aP = ck
		goto A
	}
	aL = E + 1
	aM = 8541699
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if ab == 0 {
		aO = ab
		aP = aN
		goto A
	}
	cl = 1
	if ab == aN {
		aL = aL + cl
		aM = aM + cl
		goto bc
	}
	aO = ab
	aP = aN
A:
	if aO-aP == 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	cm = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	if base.B2i32(aQ == 0)|base.B2i32(aQ != cm) != 0 {
		aU = aQ
		aV = cm
		goto B
	}
	aR = E + 1
	aS = 8525156
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if ac == 0 {
		aU = ac
		aV = aT
		goto B
	}
	cn = 1
	if ac == aT {
		aR = aR + cn
		aS = aS + cn
		goto bd
	}
	aU = ac
	aV = aT
B:
	if aU-aV == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn1333(m, 303)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
bb:
	m.StepsLeft = a - 1
	Fn1333(m, q)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn1333(m, 302)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
be:
	ad = cr
	ae = aW
	goto m
ax:
	ad = F
	ae = G
	goto m
z:
	cq = 1
	cr = F + cq
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if cs != 0 {
		aX = aX + cq
		F = cr
		G = cs
		goto aw
	}
	goto be
ay:
	m.StepsLeft = a - 1
	Fn1333(m, q)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto az
o:
	cw = *(*int32)(unsafe.Add(b, _consts[18]))
	if cw != 0 {
		goto bf
	}
bg:
	if l0 == 3 {
		goto bh
	}
	cx = 0
bi:
	m.StepsLeft = a - 1
	Fn1335(m, c, i, cx)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto d
J:
	cv = cu
	goto K
bf:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	m.StepsLeft = a - 1
	ec = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, d+24, l0, 11203368)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto bg
bh:
	cx = a9
	goto bi
}
func Fn1470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a8, e, x, aj, a9, Q, ba, ak, bb, bc, R, al, am, S, bd int32
	var be, an, bf, bg, T, ao, ap, aq, ar, bh, as, at, U, bi, t, V int32
	var au, W, av, aw, ax, ay, bj, az, aA, X, bk, n, y, aB, aC, aD int32
	var aE, f, k, g, l, Y, bl, bm, bn, aF, bo, bp, aG, bq, aH, aI int32
	var br, bs, aJ, h, bt, c, bu, aK, o, d, bv, bw, Z, bx, aL, by int32
	var z, bz, A, aa, u, aM, ab, bA, ac, B, ad, ae, i, bB, aN, af int32
	var aO, C, aP, D, aQ, aR, aS, v, aT, bC, aU, aV, ag, E, ah, F int32
	var G, aW, p, H, q, w, aX, bD, I, J, bE, K, ai, bF, bG, bH int32
	var aY, bI, r, bJ, aZ, bK, bL, a0, a1, a2, L, N, O, P, bM int32
	var j, a3, a4, a5 float64
	var a6, a7 int64
	_ = bA
	s = 0
	a8 = m.G0
	e = a8 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-5) <= 4294967291 {
		goto r
	}
	Q = l0 + 48
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ba&254 == 4 {
		goto s
	}
	ak = 1
	m.StepsLeft = b - 1
	bb = Fn689(m, Q, e+12, ak)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto i
	}
	L = 9
	N = ak
	O = Q
	P = 22
c:
	m.StepsLeft = b - 1
	Fn661(m, L, N, 0, P, O)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
r:
	aj = 1
	m.StepsLeft = b - 1
	Fn660(m, aj, 4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 == 0 {
		L = aj
		N = s
		O = s
		P = s
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	R = 1
	al = 8566907
	am = 8566883
	if x == R {
		goto t
	}
	S = l0 - -64
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bd == 4 {
		goto u
	}
	an = 2
	m.StepsLeft = b - 1
	bf = Fn685(m, S, e+8, an)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto j
	}
	L = 9
	N = an
	O = S
	P = 0
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	goto i
k:
	L = 9
	N = a1
	O = a2
	P = 5
	goto c
e:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if bl == 4 {
		goto v
	}
	j = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_ge(base.F64_abs(j), float64(4.503599627370496e+15)) == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		h = aH
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn1469(m, base.I32_trunc_sat_f64_s(j), aH, k, g, l, f)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	bs = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bs&64 != 0 {
		goto x
	}
	aJ = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	goto d
t:
	f = 1
	k = am
	g = R
	l = al
	goto e
j:
	if uint32(x) < 3 {
		f = 1
		k = am
		g = R
		l = al
		goto e
	}
	T = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao != 6 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if as != 0 {
		U = as
		goto m
	}
	at = 0
	t = at
	V = at
n:
	if x != 4 {
		goto A
	}
	W = l0 + 96
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if av != 6 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if az != 0 {
		X = az
		goto o
	}
	aA = 0
	n = aA
	y = aA
f:
	if n != 0 {
		goto C
	}
	aB = 1
D:
	if t != 0 {
		goto E
	}
	aC = 1
F:
	if n != 0 {
		goto G
	}
	aD = 8566907
H:
	if t != 0 {
		goto I
	}
	aE = 8566883
J:
	f = aB
	k = aE
	g = aC
	l = aD
	goto e
u:
	be = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be
	goto j
m:
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = U + 16
	V = bi
	goto n
z:
	ap = 0
	if ao == 1 {
		t = ap
		V = ap
		goto n
	}
	aq = 3
	m.StepsLeft = b - 1
	ar = Fn678(m, T, aq)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ar != 0 {
		U = ar
		goto m
	}
	a1 = aq
	a2 = T
	goto k
A:
	au = 0
	n = au
	y = au
	goto f
o:
	bk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	n = X + 16
	y = bk
	goto f
B:
	aw = 0
	if av == 1 {
		n = aw
		y = aw
		goto f
	}
	ax = 4
	m.StepsLeft = b - 1
	ay = Fn678(m, W, ax)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ay == 0 {
		a1 = ax
		a2 = W
		goto k
	}
	X = ay
	goto o
C:
	aB = y
	goto D
E:
	aC = V
	goto F
G:
	aD = n
	goto H
I:
	aE = t
	goto J
v:
	bm = *(*int32)(unsafe.Add(a, uint32(Y)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aF = Fn1469(m, bm, bn, k, g, l, f)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	bp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bp&64 != 0 {
		goto K
	}
	aG = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	goto d
K:
	aG = 6
	goto L
l:
	bt = m.G0
	c = bt - 48
	m.G0 = c
	if base.F64_lt(j, float64(0)) != 0 {
		goto M
	}
	a3 = j
N:
	m.StepsLeft = b - 1
	a4 = Fn1425(m, a3, h, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a4
	aK = 0
	if aK < h {
		goto O
	}
	o = aK
P:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	m.StepsLeft = b - 1
	d = Fn4348(m, 0, 8539009, c+32)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if d == 0 {
		r = 0
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 9 < uint32((bw-48)&255) {
		goto Q
	}
	if h <= 0 {
		goto p
	}
	Z = d + 16
	m.StepsLeft = b - 1
	bx = Fn6388(m, Z, 8566906)
	a = m.M
	b = m.StepsLeft
	aL = bx + Z
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if by != 0 {
		goto R
	}
	z = 0
S:
	if z == 0 {
		goto p
	}
	A = z
	aa = 0
	u = z - Z
T:
	if l != 0 {
		goto U
	}
	ab = u
V:
	bA = base.B2i32(h <= 0)
	if h <= 0 {
		B = ab
		goto q
	}
	ac = o + ab
	if k == 0 {
		B = ac
		goto q
	}
	a7 = base.I64_extend_i32_u(ac) + base.I64_extend_i32_u(g)
	if 4294967296 <= uint64(a7) {
		goto W
	}
	B = base.I32_wrap_i64(a7)
q:
	a5 = float64(0)
	ad = base.F64_ne(a4, a5) & base.F64_lt(j, a5)
	ae = B + ad
	m.StepsLeft = b - 1
	i = Fn4873(m, ae&-8+24)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	af = i + ae
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = aO + 15
	if h <= 0 {
		goto X
	}
	aP = 0
	D = d + C - A
	aQ = o - D
	if uint32(aQ) <= uint32(o) {
		goto Y
	}
	aR = aP
Z:
	if aa != 0 {
		goto aa
	}
	aS = aR
ab:
	v = s
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = v + af
	if v != aP-aS {
		goto ad
	}
	if aa != 0 {
		goto ae
	}
	aU = i + (B + A + ad - aO - d) + v
	if D != 0 {
		goto af
	}
ag:
	ag = aU
	E = C + (D ^ -1)
ah:
	if k == 0 {
		F = ag
		G = E
		goto g
	}
	ah = ag - g
	if g == 0 {
		F = ah
		G = E
		goto g
	}
	base.MemoryCopy(m, ah+1, k, g)
	F = ah
	G = E
g:
	aW = 0
	p = F
	H = aW
	q = G
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = p + w
	if w+q < 16 {
		goto aj
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+q+w))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bD)
	I = w - 1
	if l == 0 {
		w = I
		goto ai
	}
	J = H + 1
	bE = base.I32_rem_u_s(J, int32(3))
	K = I + q
	if bE|base.B2i32(K == 15) != 0 {
		p = p + I
		H = J
		q = K
		goto h
	}
	ai = p + (aW - f) + I
	if f == 0 {
		p = ai
		H = J
		q = K
		goto h
	}
	base.MemoryCopy(m, ai+1, l, f)
	p = ai
	H = J
	q = K
	goto h
w:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = bq
	goto l
x:
	aJ = 6
	goto y
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bL&64 != 0 {
		goto al
	}
	a0 = 262
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	goto d
M:
	a3 = base.F64_neg(j)
	goto N
O:
	o = h
	goto P
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 8470250
	m.StepsLeft = b - 1
	Fn4367(m, aZ, 8567564, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8470250
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8567564, c+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	goto ak
Q:
	r = d
	goto b
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = 0
	aa = 1
	u = bz
	goto T
R:
	z = aL
	goto S
U:
	aM = base.I32_div_u_s(u-1, int32(3))
	a6 = base.I64_extend_i32_u(u) + base.I64_extend_i32_u(aM)*base.I64_extend_i32_u(f)
	if 4294967296 <= uint64(a6) {
		goto an
	}
	ab = base.I32_wrap_i64(a6)
	goto V
X:
	F = af + 15
	G = C
	goto g
Y:
	aR = aQ
	goto Z
aa:
	aS = o
	goto ab
ad:
	bC = 48
	*(*uint8)(unsafe.Add(a, uint32(aT+15))) = uint8(bC)
	v = v - 1
	goto ac
ae:
	ag = aT + 15
	E = C
	goto ah
af:
	aV = 1
	base.MemoryCopy(m, aU+aV, A+aV, D)
	goto ag
aj:
	if ad != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bG&64 != 0 {
		r = i
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = bH - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		r = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	r = i
	goto b
ao:
	bF = 45
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bF)
	goto ap
al:
	a0 = 6
	goto am
}
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aD, f, aE, aF, aG, aH, aI, U, V, aJ, aK, aL, l, c, d int32
	var H, I, w, J, W, X, aM, aN, Y, aO, aP, Z, aQ, aR, k, x int32
	var K, A, aS, B, L, aT, aa, aU, C, N, aV, ab, aW, D, E, ac int32
	var aX, aY, ad, aZ, ae, O, a0, af, h, n, i, j, ag, F, a1, a2 int32
	var y, a3, a4, a5, a6, ah, a7, a8, a9, ba, bb, o, G, bc, bd, P int32
	var be, bf, ai, bg, bh, aj, bi, bj, bk, ak, bl, al, am, an, bm, Q int32
	var R, e, g, bn, bo, ao, bp, bq, br, ap, bs, bt, bu, aq, bv, bw int32
	var bx, by, ar, bz, as, bA, bB, at, bC, bD, bE, bF, au, bG, bH, bI int32
	var bJ, av, p, q, r, s, t, aw, bK, bL, S, bM, bN, bO, ax, ay int32
	var bP, bQ, bR, z, bS, az, bT, T, bU, bV, bW, aA, bX, v, bY, bZ int32
	var aB, b0, b1, b2, b3, aC int32
	u = 0
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aE == u {
		goto t
	}
	if l1 != 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch aw {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if l6 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	z = Fn4626(m, l4, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	az = 16
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	T = Fn1639(m, l4, z+az, l0, l2+az, bT, f+12)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bV&64 != 0 {
		v = T
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = bW - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		v = T
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, z)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	v = T
f:
	if v == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bZ&64 != 0 {
		goto z
	}
	aB = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aB
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = b3
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return aC
t:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	aF = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aF
	aC = u
	goto B
k:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aG&64 == 0 {
		goto C
	}
D:
	if l3 == 0 {
		goto E
	}
	U = u
	V = u
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 0
	c = l4
	d = u
	H = U
	I = V
	w = aK
	J = aL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN&64 != 0 {
		goto I
	}
	Y = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = Y
	if d == 0 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH + 1
	goto D
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	U = l2 + 16
	V = aI
	goto F
c:
	l = p
	c = q
	d = r
	H = s
	I = t
	w = w + (aJ<<1&8 ^ 24)
	J = J - 1
	goto G
l:
	if l3 == 0 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(K) < uint32(l) {
		goto L
	}
	A = K
M:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aS&4 != 0 {
		goto N
	}
	C = l
	N = l * 24
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == A {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ab = aV + N
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	if aW != 0 {
		D = ab
		E = C
		goto n
	}
	C = C + 1
	N = N + 24
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	k = 0
	x = aR
	goto l
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if W == 6 {
		goto P
	}
	if W == 0 {
		p = l
		q = c
		r = d
		s = H
		t = I
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn4570(m, w)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		k = X
		x = X
		goto l
	}
a:
	m.StepsLeft = b
	return 0
I:
	Y = 6
	goto J
e:
	ag = *(*int32)(unsafe.Add(a, uint32(x)+12))
	switch ag {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if l6 != 0 {
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto T
	}
	o = d
U:
	m.StepsLeft = b - 1
	G = Fn1639(m, c, o+16, x, i, j, f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bd == a9 {
		Q = G
		R = o
		goto g
	}
	P = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if be&64 != 0 {
		e = P
		g = G
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = bf - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai == 0 {
		al = P
		am = G
		an = o
		goto o
	}
	e = P
	g = G
d:
	if k == 0 {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bn&64 != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = bo - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
h:
	if h == 0 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bq&64 != 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = br - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
i:
	if g == 0 {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = bz & 64
	if c == g {
		goto W
	}
	if as != 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
p:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bD != 0 {
		goto X
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bE&64 != 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	au = bF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH
	if e == 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bI&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	av = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		goto k
	}
	goto b
K:
	h = 0
	n = l
	i = H
	j = I
	goto e
L:
	A = l
	goto M
m:
	af = 0
	h = af
	n = A
	i = 8593637
	j = af
	goto e
n:
	if uint32(K) <= uint32(E) {
		goto Y
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aX == 6 {
		goto Z
	}
	m.StepsLeft = b - 1
	ad = Fn4570(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = ad
	O = ad
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h = ae
	n = E + 1
	i = O + 16
	j = a0
	goto e
N:
	B = l
	L = l << 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == A {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aa = aT + L
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if aU != 0 {
		D = aa
		E = B
		goto n
	}
	B = B + 1
	L = L + 16
	goto ab
Y:
	ac = 0
	h = ac
	n = E
	i = 8593637
	j = ac
	goto e
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = 0
	O = aY
	goto aa
g:
	e = R
	g = Q
	goto d
o:
	m.StepsLeft = b - 1
	Fn4827(m, an)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = al
	g = am
	goto d
Q:
	if k == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bg&64 != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = bh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
j:
	if h == 0 {
		p = n
		q = c
		r = d
		s = i
		t = j
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bj&64 != 0 {
		p = n
		q = c
		r = d
		s = i
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bk - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		p = n
		q = c
		r = d
		s = i
		t = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = n
	q = c
	r = d
	s = i
	t = j
	goto c
R:
	F = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(x)+16)))
	m.StepsLeft = b - 1
	y = Fn1593(m, c, a2, i, j, l6, f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d == 0 {
		e = F
		g = y
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a4 == a1 {
		Q = y
		R = d
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a5&64 != 0 {
		e = F
		g = y
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		e = F
		g = y
		goto d
	}
	al = F
	am = y
	an = d
	goto o
S:
	m.StepsLeft = b - 1
	a7 = Fn1594(m, c, x+16, ag, i, j, f+12)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Q = a7
	R = d
	goto g
T:
	m.StepsLeft = b - 1
	ba = Fn4626(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ba
	goto U
V:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bt&64 != 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bu - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bw
	if e == 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bx&64 != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = by - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto b
	}
	goto k
s:
	p = n
	q = c
	r = e
	s = i
	t = j
	goto c
W:
	if as != 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA - 1
	goto s
X:
	p = n
	q = g
	r = e
	s = i
	t = j
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if b0&64 != 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 262
	goto b
w:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	S = Fn1593(m, l4, bK, l2+16, bL, l6, f+12)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if S == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = S
	bO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bO&64 != 0 {
		goto ae
	}
	ax = 262
af:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ax
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bN = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bN
	goto b
ae:
	ax = 6
	goto af
x:
	ay = 16
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	bQ = Fn1594(m, l4, l0+ay, aw, l2+ay, bP, f+12)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = bQ
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bY
	goto b
z:
	aB = 6
	goto A
ac:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 6
	goto b
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bH, bI, p, fg, am, fh, an, fi, e, ao, h, N, q, aF, fj, cV int32
	var aG, bJ, aH, fk, cW, aI, bK, aJ, fl, bL, aK, bM, aL, fm, cX, cY int32
	var w, x, ap, cZ, fn, aM, bN, fo, c0, c1, c2, c3, bO, c4, bP, O int32
	var P, aN, c5, fp, c6, c7, c8, c9, da, db, dc, dd, fq, j, Q, r int32
	var aO, fr, de, aP, bQ, aQ, fs, df, aR, bR, aS, ft, bS, aT, bT, aU int32
	var fu, dg, dh, y, z, aq, di, fv, aV, bU, fw, dj, dk, dl, dm, bV int32
	var dn, bW, R, S, aW, do, fx, dp, dq, T, fy, bX, bY, bZ, dr, ds int32
	var dt, b0, du, b1, fz, ar, aX, aY, b2, fA, dv, dw, A, as, fB, fC int32
	var fD, fE, dx, aZ, b3, at, au, fF, dy, fG, b4, fH, dz, fI, fJ, dA int32
	var fK, av, d, fL, dB, n, fM, f, g, U, V, s, a0, fN, dC, a1 int32
	var b5, a2, fO, dD, a3, b6, a4, fP, b7, a5, b8, a6, fQ, dE, dF, B int32
	var C, aw, dG, fR, a7, b9, fS, dH, dI, dJ, dK, ca, dL, cb, W, X int32
	var a8, dM, fT, dN, dO, dP, dQ, dR, dS, dT, dU, fU, k, Y, t, a9 int32
	var fV, dV, ba, cc, bb, fW, dW, bc, cd, bd, fX, ce, be, cf, bf, fY int32
	var dX, dY, D, E, ax, dZ, fZ, bg, cg, f0, d0, d1, d2, d3, ch, d4 int32
	var ci, Z, aa, bh, d5, f1, d6, d7, ab, f2, cj, ck, cl, d8, d9, ea int32
	var cm, eb, cn, f3, ay, bi, bj, co, f4, ec, ed, F, az, f5, f6, f7 int32
	var f8, ee, bk, f9, ef, cp, ga, gb, eg, eh, cq, ei, bl, gc, cr, gd int32
	var ge, ej, gf, ek, cs, gg, el, ac, em, en, gh, G, gi, c, i, ad int32
	var ae, u, bm, gj, eo, bn, ct, bo, gk, ep, bp, cu, bq, gl, cv, br int32
	var cw, bs, gm, eq, er, H, I, aA, es, gn, bt, cx, gp, et, eu, ev int32
	var ew, cy, ex, cz, af, ag, bu, ey, gq, ez, eA, eB, eC, eD, eE, eF int32
	var eG, gr, l, ah, v, bv, gs, eH, bw, cA, bx, gt, eI, by, cB, bz int32
	var gu, cC, bA, cD, bB, gv, eJ, eK, J, K, aB, eL, gw, bC, cE, gx int32
	var eM, eN, eO, eP, cF, eQ, cG, ai, aj, bD, eR, gy, eS, eT, ak, gz int32
	var cH, cI, cJ, eU, eV, eW, cK, eX, cL, gA, aC, bE, bF, cM, gB, eY int32
	var eZ, L, aD, gC, gD, gE, gF, e0, bG, cN, cO, e1, gG, e2, cP, e3 int32
	var gH, gI, gJ, e4, o, gK, gL, e5, e6, cQ, cR, cS, e7, e8, e9, cT int32
	var fa, cU, gM, fb, gN, fc, gO, aE, gP, fd, gQ, gR, al, fe, gS, ff int32
	var gT, gU, gV int32
	bH = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	bI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(bH) < uint32(bI) {
		goto S
	}
	if uint32(bI) < uint32(bH) {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn4626(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(b, uint32(o)+4))
	e5 = gL & 64
	e6 = *(*int32)(unsafe.Add(b, uint32(o)+12))
	cQ = 0
	if e6 == cQ {
		cU = cQ
		goto y
	}
	cR = l1
	cS = o + 16
	e7 = e6
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(cR))))
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	if e8 == e9 {
		goto U
	}
	cU = e8 - e9
y:
	if cU != 0 {
		goto V
	}
	if e5 != 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(b, uint32(o)))
	fc = gN - 1
	*(*int32)(unsafe.Add(b, uint32(o))) = fc
	if fc != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn4827(m, o)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
z:
	m.StepsLeft = a - 1
	aE = Fn4873(m, l4&-8+24)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aE)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(aE)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aE))) = 94489280513
	fd = aE + 16
	if l4 != 0 {
		goto W
	}
X:
	gQ = 0
	*(*uint8)(unsafe.Add(b, uint32(fd+l4))) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = gR + 1
	al = aE
c:
	m.StepsLeft = a
	return al
b:
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if gU&64 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = a
	return l0
A:
	m.StepsLeft = a - 1
	Fn4827(m, ff)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = a
	return fe
S:
	if l4 == bH {
		goto aa
	}
	av = l1 + bI
	m.StepsLeft = a - 1
	d = Fn4626(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dB = d + 17
	n = d + 16
	fM = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = l1
	g = fM
	U = 0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g {
	case 0:
		bk = f
		goto s
	case 1:
		goto ac
	default:
	}
	dQ = av - f
	if uint32(dQ) < uint32(g) {
		goto j
	}
	if base.B2i32(1023 < uint32(dQ))&base.B2i32(9 <= uint32(g)) == 0 {
		goto ad
	}
	f3 = m.G0
	ay = f3 - 1024
	m.G0 = ay
	if uint32(av-f) <= uint32(g-1) {
		goto t
	}
	bi = 0
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi == 1024 {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(bi+ay))) = g + 1
	bi = bi + 4
	goto ae
aa:
	m.StepsLeft = a - 1
	p = Fn4626(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	am = p + 16
	fh = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	an = l1 + fh
	fi = *(*int32)(unsafe.Add(b, uint32(p)+12))
	e = l1
	ao = 0
	h = fi
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h {
	case 0:
		aZ = e
		goto u
	case 1:
		goto ah
	default:
	}
	c9 = an - e
	if uint32(c9) < uint32(h) {
		goto k
	}
	if base.B2i32(8 < uint32(h))&base.B2i32(1024 <= uint32(c9)) == 0 {
		goto ai
	}
	fz = m.G0
	ar = fz - 1024
	m.G0 = ar
	if uint32(an-e) <= uint32(h-1) {
		goto v
	}
	aX = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aX == 1024 {
		goto ak
	}
	*(*int32)(unsafe.Add(b, uint32(aX+ar))) = h + 1
	aX = aX + 4
	goto aj
a:
	m.StepsLeft = a
	return 0
al:
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(p)+4)))
	if fI&64 != 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(p)))
	dA = fJ - 1
	*(*int32)(unsafe.Add(b, uint32(p))) = dA
	if dA != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	Fn4827(m, p)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
C:
	if ao == 0 {
		goto b
	}
	al = ao
	goto c
k:
	goto al
D:
	if ao == 0 {
		goto am
	}
	b4 = ao
an:
	if l4 != 0 {
		goto ao
	}
ap:
	fH = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fH + 1
	dz = *(*int32)(unsafe.Add(b, uint32(p)+12))
	e = b3 + dz
	ao = b4
	h = dz
	goto ag
u:
	if aZ == 0 {
		goto k
	}
	b3 = aZ
	goto D
ah:
	N = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	q = an - e
	aF = 0
	if base.B2i32(e&3 == aF)|base.B2i32(q == aF) == aF {
		goto aq
	}
	w = e
	x = q
	ap = base.B2i32(q != aF)
l:
	if ap == 0 {
		goto E
	}
	cZ = N & 255
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if base.B2i32(cZ == fn)|base.B2i32(uint32(x) < 4) == 0 {
		goto ar
	}
	c4 = w
	bP = x
as:
	if bP == 0 {
		goto E
	}
	O = c4
	P = bP
d:
	aN = O
	c5 = P
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if N&255 == fp {
		goto au
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aN = aN + c6
		c5 = c7
		goto at
	}
E:
	c8 = 0
av:
	aZ = c8
	goto u
aq:
	fj = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fj == N&255 {
		goto aw
	}
	cV = 1
	aG = q - cV
	bJ = 0
	aH = e + cV
	if base.B2i32(aH&3 == bJ)|base.B2i32(aG == bJ) != 0 {
		w = aH
		x = aG
		ap = base.B2i32(aG != bJ)
		goto l
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if fk == N&255 {
		O = aH
		P = aG
		goto d
	}
	cW = 2
	aI = q - cW
	bK = 0
	aJ = e + cW
	if base.B2i32(aJ&3 == bK)|base.B2i32(aI == bK) != 0 {
		w = aJ
		x = aI
		ap = base.B2i32(aI != bK)
		goto l
	}
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if fl == N&255 {
		O = aJ
		P = aI
		goto d
	}
	bL = 3
	aK = q - bL
	bM = 0
	aL = e + bL
	if base.B2i32(aL&bL == bM)|base.B2i32(aK == bM) != 0 {
		w = aL
		x = aK
		ap = base.B2i32(aK != bM)
		goto l
	}
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if fm == N&255 {
		O = aL
		P = aK
		goto d
	}
	cX = 4
	cY = q - cX
	w = e + cX
	x = cY
	ap = base.B2i32(cY != 0)
	goto l
aw:
	O = e
	P = q
	goto d
ar:
	aM = w
	bN = x
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = *(*int32)(unsafe.Add(b, uint32(aM)))
	c0 = fo ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		O = aM
		P = bN
		goto d
	}
	c2 = 4
	c3 = aM + c2
	bO = bN - c2
	if 3 < uint32(bO) {
		aM = c3
		bN = bO
		goto ax
	}
	c4 = c3
	bP = bO
	goto as
au:
	c8 = aN
	goto av
ai:
	da = h - 2
	db = an - h
	dc = 1
	dd = h - dc
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(am+dd))))
	j = e
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(db) < uint32(j) {
		goto k
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	r = db + dc - j
	aO = 0
	if base.B2i32(j&3 == aO)|base.B2i32(r == aO) == aO {
		goto az
	}
	y = j
	z = r
	aq = base.B2i32(r != aO)
m:
	if aq == 0 {
		goto F
	}
	di = Q & 255
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(di == fv)|base.B2i32(uint32(z) < 4) == 0 {
		goto aA
	}
	dn = y
	bW = z
aB:
	if bW == 0 {
		goto F
	}
	R = dn
	S = bW
e:
	aW = R
	do = S
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if Q&255 == fx {
		goto aD
	}
	dp = 1
	dq = do - dp
	if dq != 0 {
		aW = aW + dp
		do = dq
		goto aC
	}
F:
	T = 0
aE:
	if T == 0 {
		goto k
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(T+dd))))
	if fy == fq {
		goto aF
	}
aG:
	j = T + 1
	goto ay
az:
	fr = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if fr == Q&255 {
		goto aH
	}
	de = 1
	aP = r - de
	bQ = 0
	aQ = j + de
	if base.B2i32(aQ&3 == bQ)|base.B2i32(aP == bQ) != 0 {
		y = aQ
		z = aP
		aq = base.B2i32(aP != bQ)
		goto m
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if fs == Q&255 {
		R = aQ
		S = aP
		goto e
	}
	df = 2
	aR = r - df
	bR = 0
	aS = j + df
	if base.B2i32(aS&3 == bR)|base.B2i32(aR == bR) != 0 {
		y = aS
		z = aR
		aq = base.B2i32(aR != bR)
		goto m
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if ft == Q&255 {
		R = aS
		S = aR
		goto e
	}
	bS = 3
	aT = r - bS
	bT = 0
	aU = j + bS
	if base.B2i32(aU&bS == bT)|base.B2i32(aT == bT) != 0 {
		y = aU
		z = aT
		aq = base.B2i32(aT != bT)
		goto m
	}
	fu = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if fu == Q&255 {
		R = aU
		S = aT
		goto e
	}
	dg = 4
	dh = r - dg
	y = j + dg
	z = dh
	aq = base.B2i32(dh != 0)
	goto m
aH:
	R = j
	S = r
	goto e
aA:
	aV = y
	bU = z
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fw = *(*int32)(unsafe.Add(b, uint32(aV)))
	dj = fw ^ di*16843009
	dk = -2139062144
	if (16843008-dj|dj)&dk != dk {
		R = aV
		S = bU
		goto e
	}
	dl = 4
	dm = aV + dl
	bV = bU - dl
	if 3 < uint32(bV) {
		aV = dm
		bU = bV
		goto aI
	}
	dn = dm
	bW = bV
	goto aB
aD:
	T = aW
	goto aE
aF:
	bX = 0
	if da == bX {
		b1 = bX
		goto G
	}
	bY = p + 17
	bZ = T + 1
	dr = da
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if ds == dt {
		goto aK
	}
	b1 = ds - dt
G:
	if b1 == 0 {
		b3 = T
		goto D
	}
	goto aG
aK:
	b0 = 1
	du = dr - b0
	if du != 0 {
		bY = bY + b0
		bZ = bZ + b0
		dr = du
		goto aJ
	}
	b1 = bX
	goto G
aL:
	aZ = dx
	goto u
H:
	m.G0 = ar + 1024
	goto aL
v:
	dx = 0
	goto H
ak:
	aY = h
	b2 = am
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY != 0 {
		goto aN
	}
	dw = an - h
	A = e
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dw) < uint32(A) {
		goto v
	}
	as = 0
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == as {
		dx = A
		goto H
	}
	fB = int32(*(*uint8)(unsafe.Add(b, uint32(am+as))))
	fC = int32(*(*uint8)(unsafe.Add(b, uint32(A+as))))
	if fB == fC {
		as = as + 1
		goto aP
	}
	if A == dw {
		goto v
	}
	fD = int32(*(*uint8)(unsafe.Add(b, uint32(A+h))))
	fE = *(*int32)(unsafe.Add(b, uint32(ar+fD<<2)))
	A = A + fE
	goto aO
aN:
	fA = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	*(*int32)(unsafe.Add(b, uint32(ar+fA<<2))) = aY
	dv = 1
	aY = aY - dv
	b2 = b2 + dv
	goto aM
am:
	at = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	au = Fn4873(m, at&-8+24)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(b, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(au))) = 94489280513
	dy = au + 16
	if at != 0 {
		goto aQ
	}
aR:
	fG = 0
	*(*uint8)(unsafe.Add(b, uint32(at+dy))) = uint8(fG)
	b4 = au
	goto an
aQ:
	base.MemoryCopy(m, dy, l0+16, at)
	goto aR
ao:
	base.MemoryCopy(m, b4+(b3-l1)+16, l3, l4)
	goto ap
aS:
	if U == 0 {
		goto aT
	}
	eh = *(*int32)(unsafe.Add(b, uint32(d)+12))
	cq = l4 - eh
	if uint32(eh) < uint32(l4) {
		goto aU
	}
	gf = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ek = gf + cq*U
	m.StepsLeft = a - 1
	cs = Fn4873(m, ek&-8+24)
	b = m.M
	a = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(cs)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(cs))) = 94489280513
	el = ek
	ac = cs
aV:
	*(*int32)(unsafe.Add(b, uint32(ac)+12)) = el
	em = 16
	en = l0 + em
	gh = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	G = l1 + gh
	gi = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = l1
	i = gi
	ad = ac + em
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch i {
	case 0:
		bG = c
		goto w
	case 1:
		goto aX
	default:
	}
	eC = G - c
	if uint32(eC) < uint32(i) {
		goto n
	}
	if base.B2i32(1023 < uint32(eC))&base.B2i32(9 <= uint32(i)) == 0 {
		goto aY
	}
	gA = m.G0
	aC = gA - 1024
	m.G0 = aC
	if uint32(G-c) <= uint32(i-1) {
		goto x
	}
	bE = 0
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bE == 1024 {
		goto a0
	}
	*(*int32)(unsafe.Add(b, uint32(bE+aC))) = i + 1
	bE = bE + 4
	goto aZ
j:
	goto aS
I:
	f = ef + cp
	g = cp
	U = U + 1
	goto ab
s:
	if bk == 0 {
		goto j
	}
	f9 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ef = bk
	cp = f9
	goto I
ac:
	V = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	s = av - f
	a0 = 0
	if base.B2i32(f&3 == a0)|base.B2i32(s == a0) == a0 {
		goto a1
	}
	B = f
	C = s
	aw = base.B2i32(s != a0)
o:
	if aw == 0 {
		goto J
	}
	dG = V & 255
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if base.B2i32(dG == fR)|base.B2i32(uint32(C) < 4) == 0 {
		goto a2
	}
	dL = B
	cb = C
a3:
	if cb == 0 {
		goto J
	}
	W = dL
	X = cb
f:
	a8 = W
	dM = X
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if V&255 == fT {
		goto a5
	}
	dN = 1
	dO = dM - dN
	if dO != 0 {
		a8 = a8 + dN
		dM = dO
		goto a4
	}
J:
	dP = 0
a6:
	bk = dP
	goto s
a1:
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if fN == V&255 {
		goto a7
	}
	dC = 1
	a1 = s - dC
	b5 = 0
	a2 = f + dC
	if base.B2i32(a2&3 == b5)|base.B2i32(a1 == b5) != 0 {
		B = a2
		C = a1
		aw = base.B2i32(a1 != b5)
		goto o
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if fO == V&255 {
		W = a2
		X = a1
		goto f
	}
	dD = 2
	a3 = s - dD
	b6 = 0
	a4 = f + dD
	if base.B2i32(a4&3 == b6)|base.B2i32(a3 == b6) != 0 {
		B = a4
		C = a3
		aw = base.B2i32(a3 != b6)
		goto o
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if fP == V&255 {
		W = a4
		X = a3
		goto f
	}
	b7 = 3
	a5 = s - b7
	b8 = 0
	a6 = f + b7
	if base.B2i32(a6&b7 == b8)|base.B2i32(a5 == b8) != 0 {
		B = a6
		C = a5
		aw = base.B2i32(a5 != b8)
		goto o
	}
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if fQ == V&255 {
		W = a6
		X = a5
		goto f
	}
	dE = 4
	dF = s - dE
	B = f + dE
	C = dF
	aw = base.B2i32(dF != 0)
	goto o
a7:
	W = f
	X = s
	goto f
a2:
	a7 = B
	b9 = C
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fS = *(*int32)(unsafe.Add(b, uint32(a7)))
	dH = fS ^ dG*16843009
	dI = -2139062144
	if (16843008-dH|dH)&dI != dI {
		W = a7
		X = b9
		goto f
	}
	dJ = 4
	dK = a7 + dJ
	ca = b9 - dJ
	if 3 < uint32(ca) {
		a7 = dK
		b9 = ca
		goto a8
	}
	dL = dK
	cb = ca
	goto a3
a5:
	dP = a8
	goto a6
ad:
	dR = g - 2
	dS = av - g
	dT = 1
	dU = g - dT
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(n+dU))))
	k = f
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dS) < uint32(k) {
		goto j
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	t = dS + dT - k
	a9 = 0
	if base.B2i32(k&3 == a9)|base.B2i32(t == a9) == a9 {
		goto ba
	}
	D = k
	E = t
	ax = base.B2i32(t != a9)
p:
	if ax == 0 {
		goto K
	}
	dZ = Y & 255
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(dZ == fZ)|base.B2i32(uint32(E) < 4) == 0 {
		goto bb
	}
	d4 = D
	ci = E
bc:
	if ci == 0 {
		goto K
	}
	Z = d4
	aa = ci
g:
	bh = Z
	d5 = aa
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	if Y&255 == f1 {
		goto be
	}
	d6 = 1
	d7 = d5 - d6
	if d7 != 0 {
		bh = bh + d6
		d5 = d7
		goto bd
	}
K:
	ab = 0
bf:
	if ab == 0 {
		goto j
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(ab+dU))))
	if f2 == fU {
		goto bg
	}
bh:
	k = ab + 1
	goto a9
ba:
	fV = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if fV == Y&255 {
		goto bi
	}
	dV = 1
	ba = t - dV
	cc = 0
	bb = k + dV
	if base.B2i32(bb&3 == cc)|base.B2i32(ba == cc) != 0 {
		D = bb
		E = ba
		ax = base.B2i32(ba != cc)
		goto p
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if fW == Y&255 {
		Z = bb
		aa = ba
		goto g
	}
	dW = 2
	bc = t - dW
	cd = 0
	bd = k + dW
	if base.B2i32(bd&3 == cd)|base.B2i32(bc == cd) != 0 {
		D = bd
		E = bc
		ax = base.B2i32(bc != cd)
		goto p
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if fX == Y&255 {
		Z = bd
		aa = bc
		goto g
	}
	ce = 3
	be = t - ce
	cf = 0
	bf = k + ce
	if base.B2i32(bf&ce == cf)|base.B2i32(be == cf) != 0 {
		D = bf
		E = be
		ax = base.B2i32(be != cf)
		goto p
	}
	fY = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if fY == Y&255 {
		Z = bf
		aa = be
		goto g
	}
	dX = 4
	dY = t - dX
	D = k + dX
	E = dY
	ax = base.B2i32(dY != 0)
	goto p
bi:
	Z = k
	aa = t
	goto g
bb:
	bg = D
	cg = E
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(bg)))
	d0 = f0 ^ dZ*16843009
	d1 = -2139062144
	if (16843008-d0|d0)&d1 != d1 {
		Z = bg
		aa = cg
		goto g
	}
	d2 = 4
	d3 = bg + d2
	ch = cg - d2
	if 3 < uint32(ch) {
		bg = d3
		cg = ch
		goto bj
	}
	d4 = d3
	ci = ch
	goto bc
be:
	ab = bh
	goto bf
bg:
	cj = 0
	if dR == cj {
		cn = cj
		goto L
	}
	ck = dB
	cl = ab + 1
	d8 = dR
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if d9 == ea {
		goto bl
	}
	cn = d9 - ea
L:
	if cn == 0 {
		ef = ab
		cp = g
		goto I
	}
	goto bh
bl:
	cm = 1
	eb = d8 - cm
	if eb != 0 {
		ck = ck + cm
		cl = cl + cm
		d8 = eb
		goto bk
	}
	cn = cj
	goto L
bm:
	bk = ee
	goto s
M:
	m.G0 = ay + 1024
	goto bm
t:
	ee = 0
	goto M
af:
	bj = g
	co = n
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bj != 0 {
		goto bo
	}
	ed = av - g
	F = f
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ed) < uint32(F) {
		goto t
	}
	az = 0
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == az {
		ee = F
		goto M
	}
	f5 = int32(*(*uint8)(unsafe.Add(b, uint32(n+az))))
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(F+az))))
	if f5 == f6 {
		az = az + 1
		goto bq
	}
	if F == ed {
		goto t
	}
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(F+g))))
	f8 = *(*int32)(unsafe.Add(b, uint32(ay+f7<<2)))
	F = F + f8
	goto bp
bo:
	f4 = int32(*(*uint8)(unsafe.Add(b, uint32(co))))
	*(*int32)(unsafe.Add(b, uint32(ay+f4<<2))) = bj
	ec = 1
	bj = bj - ec
	co = co + ec
	goto bn
aT:
	ga = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if ga&64 != 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(b, uint32(d)))
	eg = gb - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = eg
	if eg != 0 {
		goto b
	}
	ff = d
	goto A
aU:
	ei = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	bl = Fn4886(m, U, cq, ei&-8+24)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if bl != 0 {
		goto br
	}
	cr = 0
	gd = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if gd&64 != 0 {
		al = cr
		goto c
	}
	ge = *(*int32)(unsafe.Add(b, uint32(d)))
	ej = ge - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = ej
	if ej != 0 {
		al = cr
		goto c
	}
	fe = cr
	goto B
br:
	*(*int32)(unsafe.Add(b, uint32(bl)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(bl))) = 94489280513
	el = ei + cq*U
	ac = bl
	goto aV
bs:
	if uint32(c) < uint32(G) {
		goto bt
	}
	e3 = ad
bu:
	gH = 0
	*(*uint8)(unsafe.Add(b, uint32(e3))) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if gI&64 != 0 {
		al = ac
		goto c
	}
	gJ = *(*int32)(unsafe.Add(b, uint32(d)))
	e4 = gJ - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e4
	if e4 == 0 {
		fe = ac
		goto B
	}
	al = ac
	goto c
n:
	goto bs
N:
	cO = cN - c
	if cO != 0 {
		goto bv
	}
bw:
	e1 = cO + ad
	if l4 != 0 {
		goto bx
	}
by:
	gG = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = gG + 1
	e2 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = cN + e2
	i = e2
	ad = e1 + l4
	goto aW
w:
	if bG == 0 {
		goto n
	}
	cN = bG
	goto N
aX:
	ae = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	u = G - c
	bm = 0
	if base.B2i32(c&3 == bm)|base.B2i32(u == bm) == bm {
		goto bz
	}
	H = c
	I = u
	aA = base.B2i32(u != bm)
q:
	if aA == 0 {
		goto O
	}
	es = ae & 255
	gn = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if base.B2i32(es == gn)|base.B2i32(uint32(I) < 4) == 0 {
		goto bA
	}
	ex = H
	cz = I
bB:
	if cz == 0 {
		goto O
	}
	af = ex
	ag = cz
h:
	bu = af
	ey = ag
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if ae&255 == gq {
		goto bD
	}
	ez = 1
	eA = ey - ez
	if eA != 0 {
		bu = bu + ez
		ey = eA
		goto bC
	}
O:
	eB = 0
bE:
	bG = eB
	goto w
bz:
	gj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if gj == ae&255 {
		goto bF
	}
	eo = 1
	bn = u - eo
	ct = 0
	bo = c + eo
	if base.B2i32(bo&3 == ct)|base.B2i32(bn == ct) != 0 {
		H = bo
		I = bn
		aA = base.B2i32(bn != ct)
		goto q
	}
	gk = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if gk == ae&255 {
		af = bo
		ag = bn
		goto h
	}
	ep = 2
	bp = u - ep
	cu = 0
	bq = c + ep
	if base.B2i32(bq&3 == cu)|base.B2i32(bp == cu) != 0 {
		H = bq
		I = bp
		aA = base.B2i32(bp != cu)
		goto q
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if gl == ae&255 {
		af = bq
		ag = bp
		goto h
	}
	cv = 3
	br = u - cv
	cw = 0
	bs = c + cv
	if base.B2i32(bs&cv == cw)|base.B2i32(br == cw) != 0 {
		H = bs
		I = br
		aA = base.B2i32(br != cw)
		goto q
	}
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if gm == ae&255 {
		af = bs
		ag = br
		goto h
	}
	eq = 4
	er = u - eq
	H = c + eq
	I = er
	aA = base.B2i32(er != 0)
	goto q
bF:
	af = c
	ag = u
	goto h
bA:
	bt = H
	cx = I
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gp = *(*int32)(unsafe.Add(b, uint32(bt)))
	et = gp ^ es*16843009
	eu = -2139062144
	if (16843008-et|et)&eu != eu {
		af = bt
		ag = cx
		goto h
	}
	ev = 4
	ew = bt + ev
	cy = cx - ev
	if 3 < uint32(cy) {
		bt = ew
		cx = cy
		goto bG
	}
	ex = ew
	cz = cy
	goto bB
bD:
	eB = bu
	goto bE
aY:
	eD = i - 2
	eE = G - i
	eF = 1
	eG = i - eF
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(n+eG))))
	l = c
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eE) < uint32(l) {
		goto n
	}
	ah = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	v = eE + eF - l
	bv = 0
	if base.B2i32(l&3 == bv)|base.B2i32(v == bv) == bv {
		goto bI
	}
	J = l
	K = v
	aB = base.B2i32(v != bv)
r:
	if aB == 0 {
		goto P
	}
	eL = ah & 255
	gw = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if base.B2i32(eL == gw)|base.B2i32(uint32(K) < 4) == 0 {
		goto bJ
	}
	eQ = J
	cG = K
bK:
	if cG == 0 {
		goto P
	}
	ai = eQ
	aj = cG
i:
	bD = ai
	eR = aj
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gy = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	if ah&255 == gy {
		goto bM
	}
	eS = 1
	eT = eR - eS
	if eT != 0 {
		bD = bD + eS
		eR = eT
		goto bL
	}
P:
	ak = 0
bN:
	if ak == 0 {
		goto n
	}
	gz = int32(*(*uint8)(unsafe.Add(b, uint32(ak+eG))))
	if gz == gr {
		goto bO
	}
bP:
	l = ak + 1
	goto bH
bI:
	gs = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if gs == ah&255 {
		goto bQ
	}
	eH = 1
	bw = v - eH
	cA = 0
	bx = l + eH
	if base.B2i32(bx&3 == cA)|base.B2i32(bw == cA) != 0 {
		J = bx
		K = bw
		aB = base.B2i32(bw != cA)
		goto r
	}
	gt = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if gt == ah&255 {
		ai = bx
		aj = bw
		goto i
	}
	eI = 2
	by = v - eI
	cB = 0
	bz = l + eI
	if base.B2i32(bz&3 == cB)|base.B2i32(by == cB) != 0 {
		J = bz
		K = by
		aB = base.B2i32(by != cB)
		goto r
	}
	gu = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	if gu == ah&255 {
		ai = bz
		aj = by
		goto i
	}
	cC = 3
	bA = v - cC
	cD = 0
	bB = l + cC
	if base.B2i32(bB&cC == cD)|base.B2i32(bA == cD) != 0 {
		J = bB
		K = bA
		aB = base.B2i32(bA != cD)
		goto r
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if gv == ah&255 {
		ai = bB
		aj = bA
		goto i
	}
	eJ = 4
	eK = v - eJ
	J = l + eJ
	K = eK
	aB = base.B2i32(eK != 0)
	goto r
bQ:
	ai = l
	aj = v
	goto i
bJ:
	bC = J
	cE = K
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gx = *(*int32)(unsafe.Add(b, uint32(bC)))
	eM = gx ^ eL*16843009
	eN = -2139062144
	if (16843008-eM|eM)&eN != eN {
		ai = bC
		aj = cE
		goto i
	}
	eO = 4
	eP = bC + eO
	cF = cE - eO
	if 3 < uint32(cF) {
		bC = eP
		cE = cF
		goto bR
	}
	eQ = eP
	cG = cF
	goto bK
bM:
	ak = bD
	goto bN
bO:
	cH = 0
	if eD == cH {
		cL = cH
		goto Q
	}
	cI = dB
	cJ = ak + 1
	eU = eD
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if eV == eW {
		goto bT
	}
	cL = eV - eW
Q:
	if cL == 0 {
		cN = ak
		goto N
	}
	goto bP
bT:
	cK = 1
	eX = eU - cK
	if eX != 0 {
		cI = cI + cK
		cJ = cJ + cK
		eU = eX
		goto bS
	}
	cL = cH
	goto Q
bU:
	bG = e0
	goto w
R:
	m.G0 = aC + 1024
	goto bU
x:
	e0 = 0
	goto R
a0:
	bF = i
	cM = n
bV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bF != 0 {
		goto bW
	}
	eZ = G - i
	L = c
bX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eZ) < uint32(L) {
		goto x
	}
	aD = 0
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == aD {
		e0 = L
		goto R
	}
	gC = int32(*(*uint8)(unsafe.Add(b, uint32(n+aD))))
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(L+aD))))
	if gC == gD {
		aD = aD + 1
		goto bY
	}
	if L == eZ {
		goto x
	}
	gE = int32(*(*uint8)(unsafe.Add(b, uint32(L+i))))
	gF = *(*int32)(unsafe.Add(b, uint32(aC+gE<<2)))
	L = L + gF
	goto bX
bW:
	gB = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	*(*int32)(unsafe.Add(b, uint32(aC+gB<<2))) = bF
	eY = 1
	bF = bF - eY
	cM = cM + eY
	goto bV
bv:
	base.MemoryCopy(m, ad, en+(c-l1), cO)
	goto bw
bx:
	base.MemoryCopy(m, e1, l3, l4)
	goto by
bt:
	cP = G - c
	if cP != 0 {
		goto bZ
	}
b0:
	e3 = cP + ad
	goto bu
bZ:
	base.MemoryCopy(m, ad, en+(c-l1), cP)
	goto b0
U:
	cT = 1
	fa = e7 - cT
	if fa != 0 {
		cR = cR + cT
		cS = cS + cT
		e7 = fa
		goto T
	}
	cU = cQ
	goto y
V:
	if e5 != 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(b, uint32(o)))
	fb = gM - 1
	*(*int32)(unsafe.Add(b, uint32(o))) = fb
	if fb == 0 {
		ff = o
		goto A
	}
	goto b
W:
	base.MemoryCopy(m, fd, l3, l4)
	goto X
Y:
	gV = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = gV + 1
	goto Z
}
func Fn1771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, o, w, aL, F, aM, G, j, C, aN, W, X, aO, Y, H, aP int32
	var aQ, aR, aS, Z, D, aT, aU, aV, e, aa, aW, aX, f, x, aY, aZ int32
	var a0, a1, ab, a2, a3, ac, I, J, K, a4, a5, L, a6, ad, a7, a8 int32
	var a9, ba, bb, bc, ae, bd, g, be, bf, bg, af, bh, ag, bi, N, p int32
	var q, y, ah, ai, bj, r, O, bk, bl, bm, aj, ak, al, am, d, bn int32
	var bo, bp, bq, P, k, an, ao, br, l, h, bs, ap, bt, aq, ar, bu int32
	var z, bv, bw, bx, by, bz, bA, bB, bC, as, bD, at, bE, bF, bG, bH int32
	var bI, bJ, au, av, bK, bL, c, Q, R, S, n, aw, bM, bN, bO, bP int32
	var bQ, bR, ax, bS, ay, bT, s, A, t, T, az, aA, bU, u, U, bV int32
	var bW, bX, aB, aC, aD, aE, bY, bZ, i, V, aF, b0, b1, E, aG, aH int32
	var aI, b2, v, b3, aJ, b4, b5, b6, b7, b8, b9, ca, cb int32
	var B, cc, cd, ce, cf int64
	_, _, _ = bI, b5, b7
	aK = m.G0
	o = aK - 32
	m.G0 = o
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aL&8 != 0 {
		goto p
	}
	if w != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
b:
	m.G0 = o + 32
	m.StepsLeft = b
	return
p:
	F = 0
	m.StepsLeft = b - 1
	Fn661(m, 10, w, F, F, F)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
q:
	G = l0 + 48
	j = G
	C = 0
	B = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != w {
		goto s
	}
	if 33554432 <= uint64(B) {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if w != 2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aW == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aX != 0 {
		goto c
	}
	f = e
	x = G
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aY&4 != 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = a3 * 24
	J = ac
	K = ac + 20
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if ad&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
	goto b
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aN == 7 {
		aU = *(*int32)(unsafe.Add(a, uint32(j)))
		cc = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+24)))
		j = j + 16
		C = C + 1
		B = B + cc
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W == 10 {
		goto z
	}
	Y = j
	H = W
A:
	switch H {
	case 0:
		Z = 8463158
		goto h
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	aS = Fn656(m, H)
	a = m.M
	b = m.StepsLeft
	D = aS
d:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	m.StepsLeft = b - 1
	Fn667(m, C+1, 8455953, o+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
z:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	H = aO
	goto A
h:
	D = Z
	goto d
C:
	Z = 8477279
	goto h
B:
	D = 8481381
	goto d
D:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	D = aR + 16
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = 33554432
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8397851, o)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
c:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a8&4 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	d = Fn4409(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4417(m, d)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = bp * 24
	k = bq
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto G
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if an == 0 {
		goto i
	}
	if an != 10 {
		l = k
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if br != 1 {
		l = k
		goto j
	}
	l = ao + 8
j:
	h = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if bs != 0 {
		goto H
	}
I:
	if h != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bI = Fn4452(m, d, l)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
i:
	au = 24
	P = P - au
	k = k + au
	goto F
u:
	f = aa
	x = l0 - -64
	goto v
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aZ != a0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if ab&65280 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
	goto b
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a4 != 0 {
		goto K
	}
L:
	L = 24
	I = I - L
	J = J + L
	K = K + L
	goto x
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a5 == 0 {
		goto c
	}
	goto L
e:
	R = w - 1
	S = l0 - -64
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto N
	}
	if Q == 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = p
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = av
	bK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	bL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bL + (p - bK)
	c = g
	Q = av
	goto e
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a9 != ba {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if bb == 0 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc&192 != 0 {
		goto f
	}
	ae = 1
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd == ae {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		c = e
		Q = ae
		goto e
	}
f:
	m.StepsLeft = b - 1
	g = Fn4409(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn4415(m, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = 4
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = bg << (uint(af) % 32)
	p = ag
	q = bi
	y = bh + ag<<(uint(af)%32)
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if ah != 10 {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bj != 1 {
		r = q
		goto k
	}
	r = ai + 8
k:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk != 0 {
		goto R
	}
	aj = O
S:
	cd = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	ak = p + 1
	al = y + 16
T:
	am = 16
	N = N - am
	p = ak
	q = q + am
	y = al
	goto P
Q:
	if ah != 0 {
		r = q
		goto k
	}
	ak = p
	al = y
	goto T
R:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bl + 1
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = bm
	goto S
G:
	c = d
	Q = 0
	goto e
H:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt + 1
	goto I
J:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq + 1
	ce = *(*int64)(unsafe.Add(a, uint32(l)))
	ar = aq * 24
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ar + bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(z))) = ce
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bw&64 != 0 {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx & -17
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if by&64 == 0 {
		goto V
	}
W:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bA == 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
		m.StepsLeft = b - 1
		bC = Fn4387(m, h+16, bB)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = bC
	}
U:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = h
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = as
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = (as | bD) << 2
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(at+bE)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bG+at))) = ar
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH + 1
	goto i
V:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
	goto W
N:
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = 0
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bM&4 == aw {
		goto l
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bN&4 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn4425(m, c, bO+bP, 1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = 4
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	s = bT
	A = bS + ay<<(uint(ax)%32)
	t = ay
	T = bR << (uint(ax) % 32)
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto Y
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if az != 0 {
		goto Z
	}
	aC = A
	aD = t
aa:
	aE = 16
	s = s + aE
	A = aC
	t = aD
	T = T - aE
	goto X
m:
	R = R - 1
	S = S + 16
	goto M
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca + (t - b9)
	goto m
l:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = bZ
	V = bY
	aF = aw
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if b0&4 != 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = b1
	aG = i + 24
ad:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aH != 10 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b2 != 1 {
		v = i
		goto n
	}
	v = aI + 8
n:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if b3 != 0 {
		goto af
	}
ag:
	if E != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	b7 = Fn4452(m, c, v)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
g:
	i = aG
	V = V - 1
	aF = E
	goto ab
Z:
	if az != 10 {
		u = s
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bU != 1 {
		u = s
		goto o
	}
	u = aA + 8
o:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bV != 0 {
		goto ai
	}
	aB = U
aj:
	cf = *(*int64)(unsafe.Add(a, uint32(u)+4))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	aC = A + 16
	aD = t + 1
	goto aa
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bW + 1
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = bX
	goto aj
ac:
	E = aF
	aG = i + 16
	goto ad
ae:
	if aH != 0 {
		v = i
		goto n
	}
	goto g
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b4 + 1
	goto ag
ah:
	m.StepsLeft = b - 1
	b5 = Fn4437(m, c, E, v)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1821(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, i, ar, bw, bx, as, L, by, f, bz, at, au, bA, av, N int32
	var bB, bC, bD, bE, aw, w, bF, j, bG, O, P, ax, x, bH, ay, az int32
	var bI, aA, Q, bJ, bK, bL, bM, aB, y, bN, bO, bP, bQ, p, R, S int32
	var T, aC, z, bR, aD, aE, bS, aF, U, bT, bU, bV, bW, aG, A, bX int32
	var aH, bY, aI, bZ, d, B, V, q, r, b0, b1, b2, aJ, b3, aK, aL int32
	var b4, aM, W, b5, b6, b7, b8, aN, C, b9, X, ca, cb, cc, s, Y int32
	var aO, aP, aQ, cd, ce, e, D, Z, cf, aa, ab, ac, aR, aS, aT, ad int32
	var aU, ae, cg, ch, aV, ci, cj, ck, aW, cl, cm, cn, aX, co, af, cp int32
	var aY, cq, aZ, k, E, cr, a0, a1, cs, a2, ag, ct, cu, cv, cw, a3 int32
	var F, cx, cy, cz, a4, cA, cB, a5, cC, G, ah, cD, cE, cF, t, ai int32
	var a6, a7, cG, cH, n, a8, cI, cJ, cK, cL, a9, cM, cN, cO, cP, cQ int32
	var aj, cR, cS, ba, bb, H, g, ak, bc, cT, cU, cV, I, bd, be, bf int32
	var bg, bh, cW, cX, cY, o, h, bi, cZ, c0, al, am, c1, bj, an, bk int32
	var J, K, c2, bl, c3, c4, bm, ao, bn, ap, bo, bp, c5, c6, c7, c8 int32
	var l, c9, da, u, bq, aq, db, br, dc, bs, bt, dd, de, bu, df int32
	var v, dg int64
	_, _ = cI, cZ
	bv = m.G0
	c = bv - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto C
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bx&8 == 0 {
		goto D
	}
	as = 10
E:
	L = 0
	m.StepsLeft = b - 1
	Fn661(m, as, i, L, L, L)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
D:
	f = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz != 7 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	switch bG {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	k = l0 - -64
	E = 1
	v = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != i {
		goto J
	}
	if v == 0 {
		goto K
	}
	if 33554432 <= uint64(v) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	a5 = 0
	m.StepsLeft = b - 1
	Fn4405(m, c+116, base.I32_wrap_i64(v), a5, a5)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != i {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	m.StepsLeft = b - 1
	cP = Fn4409(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cP
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ba = 0
	bb = ba
	H = ba
	g = cS
	ak = cR
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = c + 116
	if ak != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4463(m, c+116)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
C:
	ar = 1
	m.StepsLeft = b - 1
	Fn660(m, ar, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw == 0 {
		as = ar
		goto E
	}
a:
	m.StepsLeft = b
	return
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 10 {
		goto Q
	}
	av = f
	N = at
R:
	switch N {
	case 0:
		aw = 8463158
		goto n
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	bE = Fn656(m, N)
	a = m.M
	b = m.StepsLeft
	w = bE
g:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	m.StepsLeft = b - 1
	Fn667(m, 1, 8455953, c+80)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	N = bA
	goto R
n:
	w = aw
	goto g
T:
	aw = 8477279
	goto n
S:
	w = 8481381
	goto g
U:
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	w = bD + 16
	goto g
H:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = bP
	R = bQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if aH == 6 {
		goto X
	}
	if aH != 0 {
		goto Y
	}
	p = p + (bO<<1&8 ^ 24)
	R = R - 1
	goto V
G:
	O = 1
	P = f
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == i {
		goto aa
	}
	ax = O + 1
	x = P + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P+24))))
	if bH == 7 {
		O = ax
		P = x
		goto Z
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ay == 10 {
		goto ab
	}
	aA = x
	Q = ay
ac:
	switch Q {
	case 0:
		aB = 8463158
		goto o
	default:
	case 2:
		goto ad
	case 3:
		goto ae
	case 8:
		goto af
	}
	m.StepsLeft = b - 1
	bM = Fn656(m, Q)
	a = m.M
	b = m.StepsLeft
	y = bM
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	m.StepsLeft = b - 1
	Fn667(m, ax, 8455953, c+32)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
ab:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = az + 8
	Q = bI
	goto ac
o:
	y = aB
	goto h
ae:
	aB = 8477279
	goto o
ad:
	y = 8481381
	goto h
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	y = bL + 16
	goto h
p:
	V = 0
	q = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != i {
		goto ah
	}
	if d == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cm&64 != 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
i:
	if V != 0 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	if aY&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cq + 1
	goto b
Y:
	m.StepsLeft = b - 1
	aI = Fn4570(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = aI
	B = aI
	goto p
X:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	d = 0
	B = bY
	goto p
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
W:
	S = 1
	T = f
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == i {
		goto aj
	}
	aC = S + 1
	z = T + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T+24))))
	if bR == 7 {
		S = aC
		T = z
		goto ak
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD == 10 {
		goto al
	}
	aF = z
	U = aD
am:
	switch U {
	case 0:
		aG = 8463158
		goto q
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	bW = Fn656(m, U)
	a = m.M
	b = m.StepsLeft
	A = bW
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.StepsLeft = b - 1
	Fn667(m, aC, 8455953, c+48)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
al:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	aF = aE + 8
	U = bS
	goto am
q:
	A = aG
	goto j
ao:
	aG = 8477279
	goto q
an:
	A = 8481381
	goto j
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	A = bV + 16
	goto j
r:
	V = aZ
	q = q + 1
	goto ag
c:
	aZ = 1
	goto r
ah:
	r = f + q<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b0 != 7 {
		goto aq
	}
	if V != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	s = cb
	Y = cc
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if Y == aO {
		aZ = aO
		goto r
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aP != 6 {
		goto as
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	e = 0
	D = ce
at:
	if B != D {
		goto au
	}
av:
	if e == 0 {
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cg&64 != 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
aq:
	if d == 0 {
		goto k
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b1&64 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aK == 10 {
		goto aw
	}
	aM = r
	W = aK
ax:
	switch W {
	case 0:
		aN = 8463158
		goto s
	default:
	case 2:
		goto ay
	case 3:
		goto az
	case 8:
		goto aA
	}
	m.StepsLeft = b - 1
	b8 = Fn656(m, W)
	a = m.M
	b = m.StepsLeft
	C = b8
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	m.StepsLeft = b - 1
	Fn667(m, q+1, 8455953, c - -64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aw:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	aM = aL + 8
	W = b4
	goto ax
s:
	C = aN
	goto l
az:
	aN = 8477279
	goto s
ay:
	C = 8481381
	goto l
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	C = b7 + 16
	goto l
d:
	s = s + (ca<<1&8 ^ 24)
	Y = Y - 1
	goto ar
t:
	if e == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cj&64 != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = ck - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
as:
	if aP == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn4570(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = aQ
	D = aQ
	goto at
au:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if Z != cf {
		goto t
	}
	aa = 0
	if Z == aa {
		ae = aa
		goto u
	}
	ab = B + 16
	ac = D + 16
	aR = Z
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aS == aT {
		goto aC
	}
	ae = aS - aT
u:
	if ae != 0 {
		goto t
	}
	goto av
aC:
	ad = 1
	aU = aR - ad
	if aU != 0 {
		ab = ab + ad
		ac = ac + ad
		aR = aU
		goto aB
	}
	ae = aa
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
J:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if cr == 7 {
		cy = *(*int32)(unsafe.Add(a, uint32(k)))
		dg = int64(*(*uint32)(unsafe.Add(a, uint32(cy)+24)))
		k = k + 16
		E = E + 1
		v = v + dg
		goto I
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 10 {
		goto aD
	}
	a2 = k
	ag = a0
aE:
	switch ag {
	case 0:
		a3 = 8463158
		goto v
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	case 8:
		goto aH
	}
	m.StepsLeft = b - 1
	cw = Fn656(m, ag)
	a = m.M
	b = m.StepsLeft
	F = cw
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	m.StepsLeft = b - 1
	Fn667(m, E+1, 8455953, c+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	ag = cs
	goto aE
v:
	F = a3
	goto m
aG:
	a3 = 8477279
	goto v
aF:
	F = 8481381
	goto m
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	F = cv + 16
	goto m
K:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if a4&65280 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cA + 1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 33554432
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8397851, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
N:
	ah = *(*int32)(unsafe.Add(a, uint32(f+G<<4)))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	t = cE
	ai = cF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aJ
	}
	G = G + 1
	goto M
e:
	t = t + (cD<<1&8 ^ 24)
	ai = ai - 1
	goto aI
w:
	m.StepsLeft = b - 1
	cI = Fn4436(m, c+116, a8, c+96)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cK&64 != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto e
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	n = 0
	a8 = cH
	goto w
aJ:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if a6 == 6 {
		goto aK
	}
	if a6 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn4570(m, t)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	n = a7
	a8 = a7
	goto w
f:
	bb = I
	H = bd
	g = bf
	ak = ak - 1
	goto O
x:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bi == 0 {
		goto aL
	}
	al = bi
aM:
	am = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(am+(c1|al)<<2)))
	if bj == -1 {
		goto y
	}
	an = bj + am
	bk = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bk == h {
		ap = an
		goto z
	}
	J = an
	K = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(c2 != al) != 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bl != c3 {
		goto A
	}
	m.StepsLeft = b - 1
	c4 = Fn6380(m, K+16, h+16, bl)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		ap = J
		goto z
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bm == -1 {
		goto y
	}
	ao = bm + am
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bn != h {
		J = ao
		K = bn
		goto aN
	}
	ap = ao
z:
	bo = ap
aO:
	if bo == 0 {
		goto aP
	}
aQ:
	if o == 0 {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dd&64 != 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	bu = de - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto f
aR:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 0
	h = cY
	goto x
P:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if cT&4 != 0 {
		goto aS
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = cU
	bd = H
	be = cV
	bf = g + 24
aT:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bg == 6 {
		goto aR
	}
	if bg == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	o = bh
	h = bh
	goto x
aS:
	I = bb
	bd = H + 1
	be = H
	bf = g + 16
	goto aT
aL:
	m.StepsLeft = b - 1
	cZ = Fn4386(m, h)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = c0
	goto aM
y:
	bo = 0
	goto aO
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	c7 = Fn4450(m, bp, be, g)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	l = c7
aV:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if c9 == 0 {
		goto B
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(da != 10)|base.B2i32(bq != 1) == 0 {
		goto aW
	}
	bs = bq
	bt = u
aX:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
B:
	goto aQ
aU:
	m.StepsLeft = b - 1
	c5 = Fn4439(m, bp, I, g)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	l = c5
	goto aV
aW:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if br&65280 == 0 {
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	bs = dc
	bt = aq
	goto aX
}
func Fn1828(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, ao, bd, be, ap, K, bf, n, bg, r, bh, x, j, c, L int32
	var d, f, N, aq, ar, bi, s, as, y, bj, bk, bl, bm, bn, g, bo int32
	var at, au, av, aw, ax, ay, az, o, aA, aB, O, P, aC, aD, aE, bp int32
	var bq, br, bs, aF, aG, bt, bu, e, Q, aH, aI, bv, bw, bx, by, bz int32
	var bA, bB, bC, h, bD, aJ, aK, aL, aM, aN, aO, aP, p, bE, bF, k int32
	var bG, aQ, aR, aS, bH, R, S, T, aT, z, bI, A, U, bJ, V, bK int32
	var aU, t, B, W, bL, aV, C, aW, bM, aX, D, E, F, bN, aY, bO int32
	var bP, bQ, G, aZ, a0, u, X, H, bR, bS, bT, Y, a1, bU, bV, v int32
	var i, bW, Z, aa, ab, bX, a2, bY, a3, bZ, a4, I, ac, ad, ae, J int32
	var b0, af, b1, ag, b2, a5, b3, a6, a7, b4, ah, ai, q, b5, a8, b6 int32
	var a9, b7, ba, b8, bb, bc, b9, ca, cb, cc, cd, ce, aj, ak, al, am int32
	var an int32
	var cf, cg, ch, ci, cj, ck, cl, cm int64
	_, _, _ = bo, bD, bE
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == l {
		goto j
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if be&8 == 0 {
		goto k
	}
	ap = 10
l:
	K = 0
	m.StepsLeft = b - 1
	Fn661(m, ap, w, K, K, K)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	n = Fn4880(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn4880(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	x = l0 + 48
	j = l
	c = 4
	L = l
	d = l
	f = l
	N = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != w {
		goto n
	}
	aF = 1
	if uint32(d) <= uint32(aF) {
		goto o
	}
	aG = d
p:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	Q = n + 4
	aH = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = aH - 1
	if aI == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	if bx == e {
		Q = Q + 4
		aH = aI
		goto q
	}
	m.StepsLeft = b - 1
	Fn4375(m, 8404229, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	ao = 1
	m.StepsLeft = b - 1
	Fn660(m, ao, -1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		ap = ao
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	x = x + 16
	j = j + 1
	c = aj
	L = ak
	d = al
	f = am
	N = an
	goto m
r:
	if e == 0 {
		goto s
	}
	h = 4
	bD = base.B2i32(c != h)
	switch f&-9 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 4:
		goto v
	case 5:
		goto w
	}
	if c != h {
		goto x
	}
	aP = 625
y:
	p = aP
b:
	*(*int32)(unsafe.Add(a, uint32(r+d<<2-h))) = p
	bE = 11211200
	bF = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = r
	m.StepsLeft = b - 1
	k = Fn4876(m, e, 4, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aQ = 24
	aR = d*aQ + aQ
	m.StepsLeft = b - 1
	aS = Fn4876(m, e, aR, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	R = e
	S = k
	T = aS
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto A
	}
	aT = 0
	m.StepsLeft = b - 1
	z = Fn4876(m, d, 4, aT)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	A = aT
	U = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto C
	}
	t = l
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(z+t<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bM&4 != 0 {
		goto F
	}
	a0 = 0
	u = aW
	X = a0
	H = a0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(bR) <= uint32(X) {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bS != 0 {
		goto H
	}
	a1 = H
I:
	u = u + 24
	X = X + 1
	H = a1
	goto G
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if aq == 10 {
		goto J
	}
	s = x
	as = aq
K:
	switch as&255 - 4 {
	case 0:
		goto L
	default:
	case 3:
		goto M
	}
	m.StepsLeft = b - 1
	Fn667(m, j+1, 8474040, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
L:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = P & -9
	if uint32(aC) <= 6 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn668(m, j+1, 8474014, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
M:
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bj) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn4433(m, y)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bm&64 != 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bn - 1
h:
	if j != 0 {
		goto O
	}
	aA = c
	aB = f
P:
	*(*int32)(unsafe.Add(a, uint32(n+d<<2))) = s
	O = 1
	aj = aA
	ak = O
	al = d + O
	am = aB
	an = O
	goto e
J:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	s = ar + 8
	as = bi
	goto K
O:
	g = 4
	bo = base.B2i32(c != g)
	switch f&-9 - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	case 4:
		goto S
	case 5:
		goto T
	}
	if c != g {
		goto U
	}
	az = 625
V:
	o = az
c:
	*(*int32)(unsafe.Add(a, uint32(r+d<<2-g))) = o
	aA = 4
	aB = 0
	goto P
S:
	if c != g {
		goto W
	}
	ay = 623
X:
	o = ay
	goto c
T:
	if f&8 != 0 {
		goto Y
	}
	if c != g {
		goto Z
	}
	ax = 621
aa:
	o = ax
	goto c
R:
	if f&8 != 0 {
		goto ab
	}
	if c != g {
		goto ac
	}
	av = 617
ad:
	o = av
	goto c
Q:
	if c != g {
		goto ae
	}
	at = 613
af:
	o = at
	goto c
ae:
	at = 612
	goto af
ab:
	if c != g {
		goto ag
	}
	au = 615
ah:
	o = au
	goto c
ag:
	au = 614
	goto ah
ac:
	av = 616
	goto ad
Y:
	if c != g {
		goto ai
	}
	aw = 619
aj:
	o = aw
	goto c
ai:
	aw = 618
	goto aj
Z:
	ax = 620
	goto aa
W:
	ay = 622
	goto X
U:
	az = 624
	goto V
N:
	if int32(1)<<(uint(aC)%32)&103 == 0 {
		goto ak
	}
	if L == 1 {
		aj = c
		ak = 0
		al = d
		am = P
		an = N
		goto e
	}
	m.StepsLeft = b - 1
	Fn667(m, j+1, 8510599, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
ak:
	if N == 1 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn667(m, j+1, 8510599, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
al:
	aD = 3
	if P == aD {
		goto am
	}
	aE = 4
an:
	aj = aE
	ak = L
	al = d
	am = f
	an = 0
	goto e
am:
	aE = aD
	goto an
o:
	aG = aF
	goto p
s:
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
v:
	if c != h {
		goto ao
	}
	aO = 623
ap:
	p = aO
	goto b
w:
	if f&8 != 0 {
		goto aq
	}
	if c != h {
		goto ar
	}
	aN = 621
as:
	p = aN
	goto b
u:
	if f&8 != 0 {
		goto at
	}
	if c != h {
		goto au
	}
	aL = 617
av:
	p = aL
	goto b
t:
	if c != h {
		goto aw
	}
	aJ = 613
ax:
	p = aJ
	goto b
aw:
	aJ = 612
	goto ax
at:
	if c != h {
		goto ay
	}
	aK = 615
az:
	p = aK
	goto b
ay:
	aK = 614
	goto az
au:
	aL = 616
	goto av
aq:
	if c != h {
		goto aA
	}
	aM = 619
aB:
	p = aM
	goto b
aA:
	aM = 618
	goto aB
ar:
	aN = 620
	goto as
ao:
	aO = 622
	goto ap
x:
	aP = 624
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	R = R - 1
	S = S + 4
	T = T + aR
	goto z
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(A+n)))
	V = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(A+z))) = V
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + aU
	A = A + 4
	U = U - aU
	goto B
aC:
	m.StepsLeft = b - 1
	Fn68(m, k, e, 4, 632, 633)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	if bV == 0 {
		goto aD
	}
aE:
	ah = z
	ai = d
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn4827(m, z)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, aS)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = bF
	m.StepsLeft = b
	return
E:
	B = 0
	W = k
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == e {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = bL + d*24
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	B = B + 1
	W = W + 4
	goto aH
g:
	t = t + 1
	goto D
F:
	aX = 0
	D = aW
	E = aX
	F = aX
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(bN) <= uint32(E) {
		goto g
	}
	aY = D + 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if bO != 0 {
		goto aJ
	}
	aZ = F
aK:
	D = D + 16
	E = E + 1
	F = aZ
	goto aI
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = *(*int64)(unsafe.Add(a, uint32(D)))
	bQ = *(*int32)(unsafe.Add(a, uint32(k+F<<2)))
	G = bQ + t*24
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(G))) = cf
	aZ = F + 1
	goto aK
H:
	bT = *(*int32)(unsafe.Add(a, uint32(k+H<<2)))
	Y = bT + t*24
	cg = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = ci
	a1 = H + 1
	goto I
aD:
	v = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto aE
	}
	i = *(*int32)(unsafe.Add(a, uint32(z+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bW&4 != 0 {
		goto aM
	}
	a4 = 0
	I = a4
	ac = k
	ad = e
	ae = 1
	J = a4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto aO
	}
	if ae != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn4420(m, i)
	a = m.M
	b = m.StepsLeft
i:
	v = v + 1
	goto aL
aM:
	Z = e
	aa = k
	ab = 8
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	a2 = bX + v*24
	cj = *(*int64)(unsafe.Add(a, uint32(a2)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a3 = bY + ab
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bZ
	*(*int64)(unsafe.Add(a, uint32(a3-8))) = cj
	Z = Z - 1
	aa = aa + 4
	ab = ab + 16
	goto aQ
aO:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = b0 + I
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = b1 + v*24
	ck = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(af))) = cm
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = b2 + I
	b3 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	if b3 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a5+16))) = J
	a6 = ae
	a7 = J + 1
aS:
	I = I + 24
	ac = ac + 4
	ad = ad - 1
	ae = a6
	J = a7
	goto aN
aR:
	a6 = 0
	a7 = J
	goto aS
aP:
	m.StepsLeft = b - 1
	Fn4424(m, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto i
aG:
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 == 0 {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a9 == 26 {
		goto aU
	}
	bb = q
	bc = a9
aV:
	if bc&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4530(m, bb)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
f:
	ah = ah + 4
	ai = ai - 1
	goto aF
aT:
	m.StepsLeft = b - 1
	Fn4465(m, q)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
aU:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if b7&2 == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = ba
	bc = b8
	goto aV
}
func Fn1880(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, av, aw, bJ, P, bK, bL, ax, ay, bM, Q, R, az, bN, aA, aB int32
	var aC, aD, aE, aF, aG, bO, bP, r, S, bQ, c, G, p, bR, bS, bT int32
	var bU, T, U, aH, h, e, v, aI, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var l, aJ, s, b3, aK, V, b4, aL, W, b5, aM, X, b6, aN, Y, b7 int32
	var aO, Z, b8, aP, aQ, b9, aa, aR, ca, aS, aT, H, cb, ab, cc, cd int32
	var w, aU, aV, ce, k, aW, aX, aY, cf, aZ, ac, cg, ch, ci, cj, a0 int32
	var I, ck, cl, cm, i, cn, co, cp, cq, a1, a2, cr, cs, ad, ct, cu int32
	var cv, x, ae, af, a3, cw, t, a4, a5, a6, cx, a7, ag, cy, cz, cA int32
	var cB, a8, J, cC, ah, cD, cE, f, y, a9, z, ba, bb, cF, cG, cH int32
	var cI, bc, cJ, A, cK, cL, cM, cN, cO, bd, cP, cQ, cR, be, cS, q int32
	var ai, aj, bf, j, g, B, bg, cT, cU, cV, cW, cX, cY, cZ, c0, n int32
	var bh, u, c1, bi, ak, c2, bj, al, c3, bk, am, c4, bl, an, c5, bm int32
	var ao, c6, bn, bo, c7, ap, bp, c8, bq, br, K, c9, aq, da, db, C int32
	var bs, bt, dc, D, bu, bv, bw, dd, bx, ar, de, df, dg, dh, by, L int32
	var di, bz, dj, o, dk, dl, dm, E, bA, dn, do, dp, dq, dr, ds, dt int32
	var bB, du, dv, dw, as, dx, bC, dy, dz, N, bD, dA, bE, dB, bF, bG int32
	var dC, d, dD, dE, dF, dG, dH, dI, dJ, dK, F, bH, dL, dM, at, au int32
	var dN, bI, dO int32
	var dP int64
	_ = cL
	O = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(av-3) <= 4294967293 {
		goto J
	}
	P = l0 + 48
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bK == 6 {
		goto K
	}
	ax = 1
	m.StepsLeft = b - 1
	ay = Fn678(m, P, ax)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ay != 0 {
		Q = ay
		goto k
	}
	aA = ax
	aB = P
	aC = 4
L:
	aD = 9
	aE = aC
	aF = aA
	aG = aB
M:
	m.StepsLeft = b - 1
	Fn661(m, aD, aF, 0, aE, aG)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	S = 0
	bQ = m.G0
	c = bQ - 112
	m.G0 = c
	G = Q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = G
	m.StepsLeft = b - 1
	p = Fn1847(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if r != 0 {
		goto N
	}
	o = 0
O:
	dk = *(*int32)(unsafe.Add(a, _consts[35]))
	if 2 <= uint32(dk) {
		goto P
	}
	E = l1
Q:
	bA = R + G
	m.StepsLeft = b - 1
	dn = Fn1854(m, E, c+108, bA, c+104)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(bA) <= uint32(bB) {
		goto m
	}
	du = *(*int32)(unsafe.Add(a, _consts[2]))
	if du != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bB - G
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8424206, c+16)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
m:
	dw = *(*int32)(unsafe.Add(a, _consts[35]))
	if 2 <= uint32(dw) {
		goto S
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if dz == 0 {
		d = o
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bD == 26 {
		goto T
	}
	bF = N
	bG = bD
U:
	if bG&-1008 != 0 {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, bF)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	d = o
b:
	if d == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4463(m, d)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4870(m, d)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
n:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = bS
	dG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(dG)+24)) = bT
	dH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(dH)+20)) = bU
	dI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn1848(m, dI)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dK != 10 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if bH == 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bH - 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	if bI&65280 == 0 {
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dO + 1
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
W:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	r = bP
	goto l
J:
	aw = 1
	m.StepsLeft = b - 1
	Fn660(m, aw, 2)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ == 0 {
		aD = aw
		aE = O
		aF = O
		aG = O
		goto M
	}
a:
	m.StepsLeft = b
	return
k:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if av == 1 {
		r = 0
		goto l
	}
	az = l0 - -64
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bN == 7 {
		goto W
	}
	aA = 2
	aB = az
	aC = 6
	goto L
K:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bL
	goto k
N:
	T = 8424763
	U = 15
	aH = 0
	h = 5381
	e = aH
	v = aH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = U + v
	if 8 <= uint32(aI) {
		goto Y
	}
	s = T - v
	switch aI - 1 {
	case 0:
		goto Z
	case 1:
		aO = h
		Z = s
		goto o
	case 2:
		goto aa
	case 3:
		aM = h
		X = s
		goto p
	case 4:
		goto ab
	case 5:
		aK = h
		V = s
		goto q
	case 6:
		goto ac
	default:
		aa = h
	}
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aS = aR + (ca|aa)<<2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == -1 {
		goto af
	}
	H = aT + aR
	cb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cb != aa|-2147483648 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ab == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cc != U {
		goto f
	}
	m.StepsLeft = b - 1
	cd = Fn6380(m, ab+16, T, U)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		w = H
		goto r
	}
f:
	aS = H + 12
	goto ae
e:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	ai = 8468054
	aj = 9
	bf = 0
	j = 5381
	g = bf
	B = bf
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = aj + B
	if 8 <= uint32(bg) {
		goto ah
	}
	u = ai - B
	switch bg - 1 {
	case 0:
		goto ai
	case 1:
		bm = j
		ao = u
		goto s
	case 2:
		goto aj
	case 3:
		bk = j
		am = u
		goto t
	case 4:
		goto ak
	case 5:
		bi = j
		ak = u
		goto u
	case 6:
		goto al
	default:
		ap = j
	}
am:
	bp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = bp + (c8|ap)<<2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == -1 {
		goto ao
	}
	K = br + bp
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if c9 != ap|-2147483648 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aq == 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if da != aj {
		goto g
	}
	m.StepsLeft = b - 1
	db = Fn6380(m, aq+16, ai, aj)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		C = K
		goto v
	}
g:
	bq = K + 12
	goto an
ap:
	if w == 0 {
		q = S
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aU == 10 {
		goto aq
	}
	k = w
	aW = aU
ar:
	switch aW&255 - 2 {
	case 0, 1:
		goto as
	default:
	case 5:
		goto w
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aX == 10 {
		goto at
	}
	aZ = k
	ac = aX
au:
	switch ac {
	case 0:
		a0 = 8463158
		goto x
	default:
	case 2:
		goto av
	case 3:
		goto aw
	case 8:
		goto ax
	}
	m.StepsLeft = b - 1
	cj = Fn656(m, ac)
	a = m.M
	b = m.StepsLeft
	I = cj
h:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8475987
	m.StepsLeft = b - 1
	Fn4373(m, 8456762, c - -64)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto n
Y:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	l = 33
	aJ = 8
	h = bV + (bW+(bX+(bY+(bZ+(b0+(b1+(b2+h*l)*l)*l)*l)*l)*l)*l)*l
	e = e + aJ
	v = v - aJ
	goto X
y:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	aa = b9 + aP*33
	goto ad
o:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aP = b8 + aO*33
	aQ = Z + 1
	goto y
z:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aO = b7 + aN*33
	Z = Y + 1
	goto o
p:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aN = b6 + aM*33
	Y = X + 1
	goto z
A:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aM = b5 + aL*33
	X = W + 1
	goto p
q:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aL = b4 + aK*33
	W = V + 1
	goto A
ac:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	aK = b3 + h*33
	V = T - v + 1
	goto q
Z:
	aP = h
	aQ = s
	goto y
aa:
	aN = h
	Y = s
	goto z
ab:
	aL = h
	W = s
	goto A
r:
	goto ap
af:
	w = 0
	goto r
w:
	m.StepsLeft = b - 1
	i = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if co == 7 {
		goto ay
	}
	a1 = 0
az:
	a2 = 0
	m.StepsLeft = b - 1
	Fn4405(m, i, a1, a2, a2)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if i == 0 {
		q = S
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cs != 7 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	x = cu
	ae = cv
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto B
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if af == 0 {
		goto c
	}
	if af == 10 {
		goto aB
	}
	t = x
	a4 = af
aC:
	switch a4&255 - 6 {
	case 0:
		goto aD
	default:
	case 2:
		goto aE
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if a5 == 10 {
		goto aF
	}
	a7 = t
	ag = a5
aG:
	switch ag {
	case 0:
		a8 = 8463158
		goto C
	default:
	case 2:
		goto aH
	case 3:
		goto aI
	case 8:
		goto aJ
	}
	m.StepsLeft = b - 1
	cB = Fn656(m, ag)
	a = m.M
	b = m.StepsLeft
	J = cB
i:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8475987
	m.StepsLeft = b - 1
	Fn4373(m, 8456540, c+80)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	d = i
	goto b
as:
	m.StepsLeft = b - 1
	cl = Fn4584(m, k)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		q = S
		goto e
	}
	goto w
aq:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	k = aV + 8
	aW = ce
	goto ar
at:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	aZ = aY + 8
	ac = cf
	goto au
x:
	I = a0
	goto h
aw:
	a0 = 8477279
	goto x
av:
	I = 8481381
	goto h
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	I = ci + 16
	goto h
ay:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	a1 = cq
	goto az
B:
	q = i
	goto e
c:
	x = x + (ct<<1&8 ^ 24)
	ae = ae - 1
	goto aA
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != a9 {
		goto aL
	}
aM:
	if base.B2i32(uint32(a9) <= uint32(z)) == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	A = Fn4626(m, y, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn4449(m, i, A)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cN&64 != 0 {
		goto E
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	bd = cO - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4827(m, A)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
E:
	if f == 0 {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cQ&64 != 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	be = cR - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto c
aD:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	f = 0
	y = cE
	goto D
aE:
	m.StepsLeft = b - 1
	ah = Fn4567(m, t)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if ah != 0 {
		f = ah
		y = ah
		goto D
	}
	d = i
	goto b
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	t = a3 + 8
	a4 = cw
	goto aC
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	a7 = a6 + 8
	ag = cx
	goto aG
C:
	J = a8
	goto i
aI:
	a8 = 8477279
	goto C
aH:
	J = 8481381
	goto i
aJ:
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	J = cA + 16
	goto i
aL:
	ba = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z+(y+16)))))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>3)&28)+uint32(_consts[44])))
	if int32(uint32(cF)>>(uint(bb)%32))&ba != 0 {
		z = z + ba
		goto aK
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8475987
	m.StepsLeft = b - 1
	Fn4375(m, 8458470, c+96)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if f == 0 {
		d = i
		goto b
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cH&64 != 0 {
		d = i
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = cI - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d = i
	goto b
aO:
	if C != 0 {
		goto aP
	}
aQ:
	o = q
	goto O
ah:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))))
	cV = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))))
	cW = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))))
	cY = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
	n = 33
	bh = 8
	j = cT + (cU+(cV+(cW+(cX+(cY+(cZ+(c0+j*n)*n)*n)*n)*n)*n)*n)*n
	g = g + bh
	B = B - bh
	goto ag
F:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	ap = c7 + bn*33
	goto am
s:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bn = c6 + bm*33
	bo = ao + 1
	goto F
G:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bm = c5 + bl*33
	ao = an + 1
	goto s
t:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bl = c4 + bk*33
	an = am + 1
	goto G
H:
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bk = c3 + bj*33
	am = al + 1
	goto t
u:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bj = c2 + bi*33
	al = ak + 1
	goto H
al:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
	bi = c1 + j*33
	ak = ai - B + 1
	goto u
ai:
	bn = j
	bo = u
	goto F
aj:
	bl = j
	an = u
	goto G
ak:
	bj = j
	al = u
	goto H
v:
	goto aO
ao:
	C = 0
	goto v
aP:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bs == 10 {
		goto aR
	}
	D = C
	bu = bs
aS:
	if bu&255 != 4 {
		goto aT
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz < 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	goto aQ
aR:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	D = bt + 8
	bu = dc
	goto aS
aT:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bv == 10 {
		goto aV
	}
	bx = D
	ar = bv
aW:
	switch ar {
	case 0:
		by = 8463158
		goto I
	default:
	case 2:
		goto aX
	case 3:
		goto aY
	case 8:
		goto aZ
	}
	m.StepsLeft = b - 1
	dh = Fn656(m, ar)
	a = m.M
	b = m.StepsLeft
	L = dh
j:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8475987
	m.StepsLeft = b - 1
	Fn4373(m, 8456163, c+48)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	d = q
	goto b
aV:
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	bx = bw + 8
	ar = dd
	goto aW
I:
	L = by
	goto j
aY:
	by = 8477279
	goto I
aX:
	L = 8481381
	goto j
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	L = dg + 16
	goto j
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8475987
	m.StepsLeft = b - 1
	Fn4375(m, 8564204, c+32)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	d = q
	goto b
P:
	m.StepsLeft = b - 1
	dl = Fn1853(m, c+104)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	E = dl
	goto Q
R:
	dp = *(*int32)(unsafe.Add(a, _consts[2]))
	if dp == 0 {
		goto a0
	}
a1:
	ds = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(ds) <= 1 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = o
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	dq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = dq - G
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8424174, c)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4547(m, l1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto a3
S:
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	if bC&65280 == 0 {
		d = o
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dy + 1
	d = o
	goto b
T:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if dA&2 == 0 {
		d = o
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = bE
	bG = dB
	goto U
V:
	dP = *(*int64)(unsafe.Add(a, uint32(F)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(l1))) = dP
	m.StepsLeft = b - 1
	Fn4869(m, F)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, bJ, c, bK, bL, aL, aM, bM, o, L, bN, aN, ad, ae, aO int32
	var j, g, x, aP, bO, bP, bQ, bR, bS, bT, bU, bV, l, aQ, s, bW int32
	var aR, af, bX, aS, ag, bY, aT, ah, bZ, aU, ai, b0, aV, aj, b1, aW int32
	var aX, b2, ak, aY, b3, aZ, a0, N, b4, al, b5, b6, y, b7, b8, a1 int32
	var b9, t, z, ca, am, an, a2, a3, a4, ao, a5, a6, ap, aq, a7, a8 int32
	var a9, ar, ba, bb, bc, bd, cb, p, cc, cd, be, ce, q, O, cf, cg int32
	var ch, ci, h, bf, as, bg, at, A, B, au, cj, ck, bh, bi, bj, P int32
	var Q, cl, cm, cn, bk, av, bl, aw, C, D, ax, co, cp, bm, bn, bo int32
	var R, S, cq, cr, cs, bp, ay, bq, az, E, F, aA, ct, cu, br, bs int32
	var bt, T, U, cv, cw, cx, V, bu, bv, aB, G, H, aC, cy, cz, bw int32
	var bx, by, W, X, cA, cB, cC, bz, Y, cD, i, cE, cF, cG, cH, bA int32
	var aD, Z, cI, cJ, aa, I, cK, cL, cM, n, u, cN, cO, cP, cQ, e int32
	var aE, cR, cS, cT, cU, bB, cV, cW, cX, cY, cZ, r, bC, c0, c1, c2 int32
	var c3, ab, bD, c4, c5, c6, c7, c8, c9, da, db, J, aF, dc, dd, de int32
	var aG, df, aH, dg, dh, ac, v, aI, di, dj, dk, dl, d, aJ, dm, dn int32
	var do, dp, bE, dq, bF, dr, ds, aK, dt, du, K, dv, dw, dx, w int32
	var dy, bG, bH, bI int64
	f = l2
	k = 0
	bJ = m.G0
	c = bJ - 32
	m.G0 = c
	if l1 == k {
		goto p
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bK == 7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8439170, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	w = k
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
p:
	aL = 46
	m.StepsLeft = b - 1
	aM = Fn6385(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bM == aL {
		goto F
	}
	o = 0
G:
	if o == 0 {
		w = k
		goto c
	}
	L = c + 12
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	if l1 == 0 {
		q = k
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bN != 7 {
		q = k
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = 8492014
	ae = 15
	aO = 0
	j = 5381
	g = aO
	x = aO
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = ae + x
	if 8 <= uint32(aP) {
		goto I
	}
	s = ad - x
	switch aP - 1 {
	case 0:
		goto J
	case 1:
		aV = j
		aj = s
		goto q
	case 2:
		goto K
	case 3:
		aT = j
		ah = s
		goto r
	case 4:
		goto L
	case 5:
		aR = j
		af = s
		goto s
	case 6:
		goto M
	default:
		ak = j
	}
N:
	aY = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aZ = aY + (b3|ak)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == -1 {
		goto P
	}
	N = a0 + aY
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if b4 != ak|-2147483648 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if al == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if b5 != ae {
		goto f
	}
	m.StepsLeft = b - 1
	b6 = Fn6380(m, al+16, ad, ae)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		y = N
		goto t
	}
f:
	aZ = N + 12
	goto O
a:
	m.StepsLeft = b
	return 0
F:
	o = aM
	goto G
b:
	if q == -1 {
		w = k
		goto c
	}
	O = o + 1
	if f != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ch = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	h = ch
R:
	bf = 8492568
	as = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bg == as {
		P = bf
		Q = as
		goto g
	}
	at = o + 2
	A = bf
	B = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if au == 0 {
		goto T
	}
	if B == au {
		goto u
	}
	m.StepsLeft = b - 1
	cj = Fn6299(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ck = Fn6299(m, au)
	a = m.M
	b = m.StepsLeft
	if cj == ck {
		goto u
	}
	P = A
	Q = B
g:
	m.StepsLeft = b - 1
	cl = Fn6299(m, Q)
	a = m.M
	b = m.StepsLeft
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	m.StepsLeft = b - 1
	cn = Fn6299(m, cm)
	a = m.M
	b = m.StepsLeft
	if cl-cn == 0 {
		Y = 1
		goto h
	}
	bk = 8492828
	av = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bl == av {
		R = bk
		S = av
		goto i
	}
	aw = o + 2
	C = bk
	D = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ax == 0 {
		goto V
	}
	if D == ax {
		goto v
	}
	m.StepsLeft = b - 1
	co = Fn6299(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cp = Fn6299(m, ax)
	a = m.M
	b = m.StepsLeft
	if co == cp {
		goto v
	}
	R = C
	S = D
i:
	m.StepsLeft = b - 1
	cq = Fn6299(m, S)
	a = m.M
	b = m.StepsLeft
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	m.StepsLeft = b - 1
	cs = Fn6299(m, cr)
	a = m.M
	b = m.StepsLeft
	if cq-cs == 0 {
		Y = 2
		goto h
	}
	bp = 8492544
	ay = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bq == ay {
		T = bp
		U = ay
		goto j
	}
	az = o + 2
	E = bp
	F = bq
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aA == 0 {
		goto X
	}
	if F == aA {
		goto w
	}
	m.StepsLeft = b - 1
	ct = Fn6299(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn6299(m, aA)
	a = m.M
	b = m.StepsLeft
	if ct == cu {
		goto w
	}
	T = E
	U = F
j:
	m.StepsLeft = b - 1
	cv = Fn6299(m, U)
	a = m.M
	b = m.StepsLeft
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	m.StepsLeft = b - 1
	cx = Fn6299(m, cw)
	a = m.M
	b = m.StepsLeft
	if cv-cx == 0 {
		Y = 3
		goto h
	}
	V = 0
	bu = 8492804
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bv == V {
		W = bu
		X = V
		goto k
	}
	aB = o + 2
	G = bu
	H = bv
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aC == 0 {
		goto Z
	}
	if H == aC {
		goto x
	}
	m.StepsLeft = b - 1
	cy = Fn6299(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cz = Fn6299(m, aC)
	a = m.M
	b = m.StepsLeft
	if cy == cz {
		goto x
	}
	W = G
	X = H
k:
	m.StepsLeft = b - 1
	cA = Fn6299(m, X)
	a = m.M
	b = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	m.StepsLeft = b - 1
	cC = Fn6299(m, cB)
	a = m.M
	b = m.StepsLeft
	if cA-cC != 0 {
		goto aa
	}
	bz = 4
ab:
	Y = bz
h:
	if l1 != 0 {
		goto ac
	}
	i = 0
ad:
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(f)
	if f != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cG = Fn4881(m, l0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bA = cG
af:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bA
	switch Y - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aK != 0 {
		goto al
	}
	if f == 0 {
		goto y
	}
am:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto c
an:
	if y == 0 {
		q = k
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if b7 == 6 {
		goto ao
	}
	m.StepsLeft = b - 1
	a1 = Fn4570(m, y)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	t = a1
	z = a1
ap:
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch ca - 5 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	case 3:
		goto as
	}
m:
	bd = 0
	m.StepsLeft = b - 1
	Fn6150(m, bd, 2, 8574601, bd)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	p = -1
n:
	if t == 0 {
		q = p
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cc&64 != 0 {
		q = p
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = cd - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		q = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	q = p
	goto b
I:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))))
	l = 33
	aQ = 8
	j = bO + (bP+(bQ+(bR+(bS+(bT+(bU+(bV+j*l)*l)*l)*l)*l)*l)*l)*l
	g = g + aQ
	x = x - aQ
	goto H
z:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	ak = b2 + aW*33
	goto N
q:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	aW = b1 + aV*33
	aX = aj + 1
	goto z
A:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	aV = b0 + aU*33
	aj = ai + 1
	goto q
r:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	aU = bZ + aT*33
	ai = ah + 1
	goto A
B:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	aT = bY + aS*33
	ah = ag + 1
	goto r
s:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	aS = bX + aR*33
	ag = af + 1
	goto B
M:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))))
	aR = bW + j*33
	af = ad - x + 1
	goto s
J:
	aW = j
	aX = s
	goto z
K:
	aU = j
	ai = s
	goto A
L:
	aS = j
	ag = s
	goto B
t:
	goto an
P:
	y = 0
	goto t
ar:
	ap = z + 16
	aq = 8409392
	a7 = 6
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a8 == a9 {
		goto au
	}
	bb = a8 - a9
av:
	if bb != 0 {
		goto m
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bc
	p = bc
	goto n
aq:
	am = z + 16
	an = 8408346
	a2 = 5
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a3 == a4 {
		goto ax
	}
	a6 = a3 - a4
ay:
	if a6 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	p = 0
	goto n
as:
	dy = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if dy != 7311156825135870576 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	p = 0
	goto n
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	t = k
	z = b8
	goto ap
ax:
	ao = 1
	a5 = a2 - ao
	if a5 != 0 {
		am = am + ao
		an = an + ao
		a2 = a5
		goto aw
	}
	a6 = 0
	goto ay
au:
	ar = 1
	ba = a7 - ar
	if ba != 0 {
		ap = ap + ar
		aq = aq + ar
		a7 = ba
		goto at
	}
	bb = 0
	goto av
Q:
	m.StepsLeft = b - 1
	cf = Fn4825(m, 144)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	h = cf
	goto R
az:
	P = bi
	Q = as
	goto g
T:
	P = A
	Q = B
	goto g
u:
	bh = 1
	bi = A + bh
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bj != 0 {
		at = at + bh
		A = bi
		B = bj
		goto S
	}
	goto az
aA:
	R = bn
	S = av
	goto i
V:
	R = C
	S = D
	goto i
v:
	bm = 1
	bn = C + bm
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bo != 0 {
		aw = aw + bm
		C = bn
		D = bo
		goto U
	}
	goto aA
aB:
	T = bs
	U = ay
	goto j
X:
	T = E
	U = F
	goto j
w:
	br = 1
	bs = E + br
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bt != 0 {
		az = az + br
		E = bs
		F = bt
		goto W
	}
	goto aB
aC:
	W = bx
	X = V
	goto k
Z:
	W = G
	X = H
	goto k
x:
	bw = 1
	bx = G + bw
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if by != 0 {
		aB = aB + bw
		G = bx
		H = by
		goto Y
	}
	goto aC
aa:
	bz = V
	goto ab
ac:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = cD
	goto ad
ae:
	m.StepsLeft = b - 1
	cE = Fn4903(m, l0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bA = cE
	goto af
C:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	dw = Fn1347(m, 9219508, h, f, 1, dv)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	w = dw
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	goto C
D:
	if f != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	dk = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d = dk
aE:
	if v != 0 {
		goto aF
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 644
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 645
	*(*int32)(unsafe.Add(a, uint32(d))) = 646
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	K = d
	goto d
o:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ac = bD
	v = aH
	aI = dg | dh<<1&2
	goto D
E:
	aH = 0
	goto o
aG:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 638
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 639
	*(*int32)(unsafe.Add(a, uint32(e))) = 640
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bH
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	K = e
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if i != 0 {
		goto aH
	}
aI:
	if f != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	da = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	J = da
aK:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aF != 0 {
		goto aL
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn1911(m, J, aG, aG, aG, f)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto C
	}
	goto ak
ai:
	if i == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1903(m, i, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1904(m, i, c+28)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1910(m, i, c+19, 8391631, 7)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1910(m, i, c+18, 8399265, 19)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bD) <= 3 {
		goto aO
	}
	if ab != 0 {
		aH = ab
		goto o
	}
	m.StepsLeft = b - 1
	c5 = Fn4881(m, 8593541)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	aH = c5
	goto o
ah:
	if f != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	cY = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	r = cY
aQ:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 641
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 642
	*(*int32)(unsafe.Add(a, uint32(r))) = 643
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = bG
	K = r
	goto d
ag:
	Z = 0
	if i == Z {
		n = Z
		u = aD
		goto e
	}
	m.StepsLeft = b - 1
	Fn1903(m, i, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1904(m, i, c+28)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(I) <= 3 {
		goto aR
	}
	if aa != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	cL = Fn4881(m, 8593541)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	n = cL
	u = I
e:
	if f != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	cP = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = cP
aU:
	if n == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 638
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 639
	*(*int32)(unsafe.Add(a, uint32(e))) = 640
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	cT = Fn4882(m, n, aE)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bB = cT
aW:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bB
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	K = e
	goto d
aR:
	if aa == 0 {
		n = Z
		u = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, aa)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	n = Z
	u = I
	goto e
aS:
	n = aa
	u = I
	goto e
aT:
	m.StepsLeft = b - 1
	cN = Fn4825(m, 40)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e = cN
	goto aU
aV:
	m.StepsLeft = b - 1
	cR = Fn4883(m, n, aE)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bB = cR
	goto aW
aP:
	m.StepsLeft = b - 1
	cW = Fn4825(m, 28)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	r = cW
	goto aQ
aN:
	bC = 0
	ac = bC
	v = aD
	aI = bC
	goto D
aO:
	if ab == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4827(m, ab)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto E
aH:
	m.StepsLeft = b - 1
	Fn1903(m, i, c+28, c+24)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	c8 = Fn4825(m, 44)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	J = c8
	goto aK
aL:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1911(m, J, aF, dc, 1, f)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, aF)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aM
aD:
	m.StepsLeft = b - 1
	di = Fn4825(m, 48)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	d = di
	goto aE
aX:
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	if f != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto l
aF:
	if uint32(ac) < 4 {
		goto aX
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 644
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 645
	*(*int32)(unsafe.Add(a, uint32(d))) = 646
	if f != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	do = Fn4882(m, v, aJ)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bE = do
a0:
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bE
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	K = d
	goto d
aZ:
	m.StepsLeft = b - 1
	dm = Fn4883(m, v, aJ)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bE = dm
	goto a0
aY:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
y:
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	w = 0
	goto c
a1:
	m.StepsLeft = b - 1
	Fn4827(m, aK)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto y
al:
	if f == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn6405(m, aK)
	a = m.M
	b = m.StepsLeft
	goto am
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aZ, c, al, P, am, w, a0, an, Q, ao, x, a1, ap, aq, R int32
	var ar, i, a2, y, as, a3, a4, a5, a6, a7, z, a8, at, S, a9, ba int32
	var bb, T, au, j, bc, A, av, bd, be, bf, bg, bh, B, bi, aw, C int32
	var e, D, bj, bk, bl, k, bm, E, ax, bn, bo, bp, bq, br, F, bs int32
	var U, ay, bt, az, s, aA, bu, bv, bw, bx, aB, p, V, aC, by, aD int32
	var t, aE, bz, bA, bB, G, bC, W, bD, aF, bE, bF, X, Y, f, Z int32
	var bG, aa, g, l, bH, q, bI, ab, ac, aG, bJ, r, bK, H, ad, bL int32
	var aH, bM, bN, aI, bO, aJ, bP, bQ, aK, aL, bR, u, ae, aM, aN, bS int32
	var v, bT, bU, bV, bW, bX, bY, aO, bZ, af, aP, b0, b1, b2, b3, b4 int32
	var ag, aQ, n, b5, I, aR, b6, b7, b8, b9, ca, J, ah, aS, o, cb int32
	var K, aT, cc, cd, ce, cf, cg, L, ch, ai, ci, N, aj, cj, aU, ck int32
	var cl, aV, cm, O, ak, cn, aW, co, cp, aX, cq, aY, cr, cs, ct, cu int32
	var cv, cw, d int32
	var cx int64
	h = 0
	aZ = m.G0
	c = aZ - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if l0 == h {
		goto O
	}
	if l2 == 0 {
		goto P
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(P == al)|base.B2i32(uint32(am) <= uint32(P)) != 0 {
		goto r
	}
	w = P
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(w) {
		goto r
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 25 < uint32((a0-65)&255) {
		w = w + 1
		goto Q
	}
	an = 1
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(Q == 0)|base.B2i32(uint32(ao) <= uint32(Q)) != 0 {
		goto s
	}
	x = Q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) <= uint32(x) {
		goto s
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 25 < uint32((a1-65)&255) {
		x = x + 1
		goto S
	}
	ap = 1
T:
	if an != 0 {
		goto U
	}
	aq = 4
V:
	if ap != 0 {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(R == 0)|base.B2i32(uint32(ar) <= uint32(R)) != 0 {
		goto t
	}
	i = R + 2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ar) <= uint32(i) {
		goto t
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i-2))))
	if a2 == 37 {
		goto Y
	}
Z:
	i = i + 1
	goto X
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
O:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		d = h
		goto b
	}
	d = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn2161(m, l0, p, l3)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = 3
	goto b
v:
	if l1&16 == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if N == 0 {
		goto j
	}
	aj = l0 + 60
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cj != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	ck = Fn2168(m, l0+56, aj, l3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ck == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV | 16
j:
	if l1&32 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if O == 0 {
		goto k
	}
	ak = l0 + 68
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cn != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	co = Fn2168(m, l0 - -64, ak, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if co == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX | 32
k:
	aY = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cr != 0 {
		d = aY
		goto b
	}
	m.StepsLeft = b - 1
	cs = Fn2170(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	d = aY
	goto b
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(ag == 0)|base.B2i32(uint32(aQ) <= uint32(ag)) != 0 {
		goto x
	}
	n = ag + 2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ) <= uint32(n) {
		goto x
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(n-2))))
	if b5 == 37 {
		goto ag
	}
ah:
	n = n + 1
	goto af
y:
	if l2 == 0 {
		goto v
	}
	goto w
ai:
	if l1&1 == 0 {
		p = h
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		p = h
		goto l
	}
	ay = l0 + 4
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bt != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bv = Fn2166(m, l0, ay, l3)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto ak
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	p = aB
l:
	if l1&4 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if V != 0 {
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bC != 0 {
		goto c
	}
	W = l0 + 20
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bD != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	bE = Fn2168(m, l0+16, W, l3)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 4
an:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y) <= uint32(X) {
		goto c
	}
	f = X
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y) <= uint32(f) {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((Z-65)&255) <= 25 {
		goto ap
	}
	if Z != 37 {
		aa = f
		goto z
	}
	if uint32(Y) <= uint32(f+3) {
		goto c
	}
	aa = f + 2
z:
	f = aa + 1
	goto ao
P:
	if l1 != 0 {
		goto ai
	}
	d = h
	goto b
r:
	an = 0
	goto R
s:
	ap = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	aq = 5
	goto V
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(a9-S) < 2 {
		goto m
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ba != 48 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb | 64
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(T == 0)|base.B2i32(uint32(au) <= uint32(T)) != 0 {
		goto B
	}
	j = T + 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= uint32(j) {
		goto B
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	if bc == 37 {
		goto ar
	}
as:
	j = j + 1
	goto aq
W:
	at = aq
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = at
	goto A
au:
	if z == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = a8 | 4
	goto at
e:
	goto au
t:
	z = 0
	goto e
Y:
	y = 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(i-y))))
	if uint32((as-97)&255) < 6 {
		z = y
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((a3-97)&255) < 6 {
		z = y
		goto e
	}
	m.StepsLeft = b - 1
	a4 = Fn2152(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	m.StepsLeft = b - 1
	a6 = Fn2152(m, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2160(m, a4<<4+a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		z = y
		goto e
	}
	goto Z
av:
	if B != 0 {
		goto aw
	}
ax:
	aw = l0 + 48
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(aw)))
	if C == 0 {
		goto y
	}
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(D) <= uint32(e) {
		goto n
	}
	switch e ^ -1 + D {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
o:
	if base.B2i32(e == 0)|base.B2i32(uint32(D) <= uint32(e)) != 0 {
		goto C
	}
	k = e + 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(k) {
		goto C
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k-2))))
	if bm == 37 {
		goto aC
	}
aD:
	k = k + 1
	goto aB
f:
	goto av
B:
	B = 0
	goto f
ar:
	A = 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(j-A))))
	if uint32((av-97)&255) < 6 {
		B = A
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((bd-97)&255) < 6 {
		B = A
		goto f
	}
	m.StepsLeft = b - 1
	be = Fn2152(m, av)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	bg = Fn2152(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn2160(m, be<<4+bg)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		B = A
		goto f
	}
	goto as
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi | 2
	goto ax
n:
	aw = C + 8
	goto ay
p:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs | 8
	goto w
aA:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bk != 46 {
		goto o
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bl == 46 {
		goto p
	}
	goto o
az:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bj != 46 {
		goto o
	}
	goto p
aE:
	if F == 0 {
		goto n
	}
	goto p
g:
	goto aE
C:
	F = 0
	goto g
aC:
	E = 1
	ax = int32(*(*int8)(unsafe.Add(a, uint32(k-E))))
	if uint32((ax-97)&255) < 6 {
		F = E
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((bn-97)&255) < 6 {
		F = E
		goto g
	}
	m.StepsLeft = b - 1
	bo = Fn2152(m, ax)
	a = m.M
	b = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bq = Fn2152(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	br = Fn2160(m, bo<<4+bq)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		F = E
		goto g
	}
	goto aD
aj:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) <= uint32(U) {
		goto D
	}
	s = U
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) <= uint32(s) {
		goto D
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32((aA-65)&255) <= 25 {
		goto aG
	}
aH:
	s = s + 1
	goto aF
aI:
	p = h
	goto l
D:
	goto aI
aG:
	bu = aA | 32
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bu)
	goto aH
a:
	m.StepsLeft = b
	return 0
ak:
	m.StepsLeft = b - 1
	Fn2161(m, l0, 0, l3)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 3
	goto b
c:
	if l1&64 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bH != 0 {
		goto aJ
	}
	if g == l {
		goto d
	}
	r = g
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(r) {
		goto E
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bK != 48 {
		goto E
	}
	r = r + 1
	goto aK
al:
	aC = l0 + 36
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if by != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	bA = Fn2166(m, l0+32, aC, l3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 4
aM:
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	goto c
aL:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(aD) <= uint32(V) {
		goto F
	}
	t = V
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) <= uint32(t) {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((aE-65)&255) <= 25 {
		goto aO
	}
aP:
	t = t + 1
	goto aN
F:
	goto aM
aO:
	bz = aE | 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bz)
	goto aP
am:
	if G == 0 {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn2173(m, G, aF, G, W)
	a = m.M
	b = m.StepsLeft
G:
	goto an
ap:
	bG = Z | 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bG)
	aa = f
	goto z
d:
	if l1&2 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto q
	}
	ad = l0 + 12
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bL != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	bM = Fn2168(m, l0+8, ad, l3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI | 2
q:
	if l1&8 == 0 {
		goto v
	}
	aJ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP == aJ {
		goto aS
	}
	aK = aJ
aT:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bR != 0 {
		goto aU
	}
	v = aL
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	bT = Fn2168(m, v, v+4, l3)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto aX
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2161(m, l0, bW, l3)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 3
	goto b
aJ:
	if g == l {
		goto d
	}
	q = g
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(q) {
		goto H
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bI != 48 {
		goto H
	}
	q = q + 1
	goto aY
aZ:
	if uint32(ab) <= uint32(g) {
		goto d
	}
	ac = l - ab
	if ac != 0 {
		goto a0
	}
a1:
	aG = g + ac
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aG
	goto d
a2:
	ab = q - base.B2i32(q == l)
	goto aZ
H:
	goto a2
a0:
	base.MemoryCopy(m, g, ab, ac)
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r - base.B2i32(r == l)
	goto d
E:
	goto a3
aQ:
	if H == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aH == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn2173(m, H, aH, H, ad)
	a = m.M
	b = m.StepsLeft
I:
	goto q
aR:
	m.StepsLeft = b - 1
	Fn2161(m, l0, aI, l3)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = 3
	goto b
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = base.B2i32(bQ == 0)
	goto aT
J:
	aP = 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	b1 = Fn2149(m, l0, aK, int32(uint32(af&8)>>(uint(aP)%32))|base.B2i32(b0 == 1), l3)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn2159(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto y
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = bZ
	goto J
aU:
	u = aL
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto a5
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = u + 4
	if ae == 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn2173(m, ae, aN, ae, aM)
	a = m.M
	b = m.StepsLeft
K:
	bS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	u = bS
	goto a6
aW:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bY | 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	af = aO
	goto J
aX:
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	v = bV
	goto aV
a4:
	m.StepsLeft = b - 1
	Fn2161(m, l0, af, l3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = aP
	goto b
a7:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if base.B2i32(ah == 0)|base.B2i32(uint32(aS) <= uint32(ah)) != 0 {
		goto L
	}
	o = ah + 2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(o) {
		goto L
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	if cb == 37 {
		goto a9
	}
ba:
	o = o + 1
	goto a8
h:
	goto a7
x:
	J = 0
	goto h
ag:
	I = 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(n-I))))
	if uint32((aR-97)&255) < 6 {
		J = I
		goto h
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((b6-97)&255) < 6 {
		J = I
		goto h
	}
	m.StepsLeft = b - 1
	b7 = Fn2152(m, aR)
	a = m.M
	b = m.StepsLeft
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	b9 = Fn2152(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn2160(m, b7<<4+b9)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		J = I
		goto h
	}
	goto ah
bb:
	if J != 0 {
		goto bc
	}
bd:
	ai = 0
	if L == ai {
		d = ai
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci | 32
	d = ai
	goto b
i:
	goto bb
L:
	L = 0
	goto i
a9:
	K = 1
	aT = int32(*(*int8)(unsafe.Add(a, uint32(o-K))))
	if uint32((aT-97)&255) < 6 {
		L = K
		goto i
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((cc-97)&255) < 6 {
		L = K
		goto i
	}
	m.StepsLeft = b - 1
	cd = Fn2152(m, aT)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = b - 1
	cf = Fn2152(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn2160(m, cd<<4+cf)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		L = K
		goto i
	}
	goto ba
bc:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch | 16
	goto bd
aa:
	if N == 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aU == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn2173(m, N, aU, N, aj)
	a = m.M
	b = m.StepsLeft
M:
	goto j
ab:
	m.StepsLeft = b - 1
	Fn2161(m, l0, aV, l3)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = 3
	goto b
ac:
	if O == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aW == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn2173(m, O, aW, O, ak)
	a = m.M
	b = m.StepsLeft
N:
	goto k
ad:
	m.StepsLeft = b - 1
	Fn2161(m, l0, aX, l3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = 3
	goto b
ae:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2161(m, l0, cu, l3)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d = 3
	goto b
}
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, i, E, aR, F, G, aS, H, I, J, aT, aU, aV, p, K, k int32
	var q, L, N, u, aW, v, O, P, Q, aX, aY, aZ, R, S, a0, a1 int32
	var T, U, V, W, X, Y, Z, aa, r, w, l, x, ab, b, d, g int32
	var e, j, f, a2, ac, ad, ae, a3, a4, a5, af, ag, ah, ai, y, aj int32
	var ak, al, a6, a7, a8, am, z, an, ao, ap, a9, ba, bb, aq, ar, as int32
	var A, at, au, av, bc, bd, be, aw, B, ax, ay, az, bf, bg, bh, aA int32
	var aB, aC, aD, bi, bj, bk, h, s, aE, aF, aG, aH, aI, aJ, bl, bm int32
	var bn, bo, aK, aL, aM, C, bp, aN, aO, aP, n, o, D, aQ, bq int32
	t = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	E = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aR == E {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto p
	}
	R = t
	S = t
q:
	W = i
	X = R
	Y = p
	Z = S
	aa = 0
r:
	r = W
	w = aa
	l = X
	x = Y
	ab = Z
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == 0 {
		goto s
	}
	h = r
	s = x
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		goto u
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -64 <= aF {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aK = aF&63 | bo<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	aL = 1
	aM = h + aL
	C = s - aL
	if C != 0 {
		h = aM
		s = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bp+l<<2))) = aK
	aN = aM
	aO = C
w:
	r = aN
	w = 0
	x = aO
	goto h
e:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bq)
	m.StepsLeft = c
	return 15
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	goto e
a:
	m.StepsLeft = c
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	m.StepsLeft = c
	return 15
g:
	m.StepsLeft = c
	return D
n:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == F {
		D = E
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aS) < uint32(H+I) {
		goto e
	}
	J = H << 2
	if J != 0 {
		goto x
	}
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU + aV
	goto o
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aT+I<<2, G, J)
	goto y
j:
	W = U
	X = k
	Y = V
	Z = q
	aa = 1
	goto r
z:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | a1<<6
	T = 1
	U = i + T
	V = p - T
	goto j
p:
	if uint32(l2) <= uint32(i) {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(k) {
		D = 15
		goto g
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == L {
		U = i
		V = p
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(N) <= uint32(u) {
		goto B
	}
C:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == v {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) < uint32(P+k) {
		aQ = i
		goto i
	}
	Q = P << 2
	if Q != 0 {
		goto D
	}
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY + aZ
	R = k
	S = q
	goto q
A:
	K = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	m.StepsLeft = c
	return K
B:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(u) <= uint32(aW) {
		goto z
	}
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aX+k<<2, O, Q)
	goto E
c:
	r = o
	w = 1
	l = d
	x = n
	ab = g
	goto h
k:
	n = aP
	o = b + 1
	goto c
s:
	b = r
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(b) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		D = 0
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(d) {
		goto f
	}
	e = b + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = j & 255
	if 0 <= j {
		goto F
	}
	if uint32(j) <= 4294967263 {
		goto G
	}
	if uint32(j) <= 4294967279 {
		goto H
	}
	if uint32(j) <= 4294967284 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(aC+d) {
		goto f
	}
	aD = aC << 2
	if aD != 0 {
		goto J
	}
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj + bk
	b = e
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+d<<2))) = f
	b = e
	goto b
G:
	if !(uint32(j) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
		af = 1
		n = af
		o = b + af
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ad+d) {
		goto f
	}
	ae = ad << 2
	if ae != 0 {
		goto L
	}
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4 + a5
	b = e
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a3+d<<2, ac, ae)
	goto M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if l2 == e {
		goto N
	}
	if f != 237 {
		goto O
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -96 <= am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am&31 | 832
	n = 1
	o = b + 2
	goto c
N:
	if f == 224 {
		goto Q
	}
	if f != 237 {
		goto R
	}
	ag = 159
	ah = 128
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ah)
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934606
	m.StepsLeft = c
	return 14
Q:
	ag = 191
	ah = 160
	goto S
O:
	if f != 224 {
		goto T
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((ai - -64)&255) <= 223 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai & 63
	n = 1
	o = b + 2
	goto c
T:
	aP = 2
	goto k
U:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == y {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ak+d) {
		goto d
	}
	al = ak << 2
	if al != 0 {
		goto V
	}
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	b = e
	goto b
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+d<<2, aj, al)
	goto W
P:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == z {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ao+d) {
		goto d
	}
	ap = ao << 2
	if ap != 0 {
		goto X
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + bb
	b = e
	goto b
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a9+d<<2, an, ap)
	goto Y
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if l2 == e {
		goto Z
	}
	switch f - 240 {
	case 0:
		goto aa
	default:
		aP = 3
		goto k
	case 4:
		goto ab
	}
Z:
	switch f - 240 {
	case 0:
		aq = 191
		ar = 144
		goto l
	default:
	case 4:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 12884901902
	m.StepsLeft = c
	return 14
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ar)
	goto ad
ac:
	aq = 143
	ar = 128
	goto l
m:
	aA = 2
	n = aA
	o = b + aA
	goto c
ab:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -112 <= aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw&15 | 256
	goto m
aa:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((as - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as & 63
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == A {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(au+d) {
		goto d
	}
	av = au << 2
	if av != 0 {
		goto af
	}
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	b = e
	goto b
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc+d<<2, at, av)
	goto ag
ae:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == B {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ay+d) {
		goto d
	}
	az = ay << 2
	if az != 0 {
		goto ah
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + bh
	b = e
	goto b
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bf+d<<2, ax, az)
	goto ai
J:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bi+d<<2, aB, aD)
	goto K
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aE = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	m.StepsLeft = c
	return aE
v:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == aG {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ab) < uint32(aI+l) {
		aQ = h
		goto i
	}
	aJ = aI << 2
	if aJ != 0 {
		goto aj
	}
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bm + bn
	aN = h
	aO = s
	goto w
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bl+l<<2, aH, aJ)
	goto ak
}
func Fn2681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, c, aP, O, aQ, y, aR, P, aS, Q, R, aT, S, aU, T int32
	var U, aV, V, W, o, X, Y, aW, aX, Z, aY, aZ, a0, aa, a1, a2 int32
	var ab, a3, d, a4, a5, a6, a7, u, ac, a8, e, a9, ba, h, bb, ad int32
	var ae, bc, z, A, v, B, af, ag, ah, bd, ai, aj, ak, al, am, C int32
	var an, ao, ap, aq, be, ar, D, q, bf, as, bg, E, at, au, bh, bi int32
	var av, bj, bk, bl, F, bm, bn, G, bo, bp, H, bq, br, f, l, aw int32
	var bs, ax, ay, bt, bu, az, bv, bw, bx, r, by, aA, bz, I, bA, bB int32
	var bC, s, bD, bE, bF, bG, bH, bI, J, aB, aC, bJ, aD, bK, aE, aF int32
	var bL, bM, bN, K, n, bO, bP, bQ, bR, w, bS, bT, bU, bV, aG, aH int32
	var bW, aI, bX, bY, x, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var L, N, j, k, ca, aJ, cb, aK, cc, cd, ce, cf, cg, p, aL, ch int32
	var t, aM, ci, aN, cj, i int32
	_, _, _, _ = a6, bT, b6, cd
	g = 0
	aO = m.G0
	c = aO - 688
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	m.StepsLeft = b - 1
	aP = Fn6388(m, l2, 8566917)
	a = m.M
	b = m.StepsLeft
	O = aP + l2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aQ != 0 {
		goto o
	}
	y = g
p:
	m.StepsLeft = b - 1
	aR = Fn6388(m, l2, 8566920)
	a = m.M
	b = m.StepsLeft
	P = aR + l2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != 0 {
		goto q
	}
	Q = 0
r:
	if Q != 0 {
		goto s
	}
	if y != 0 {
		o = 1
		goto g
	}
	S = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 34, 8492137, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	i = S
b:
	m.G0 = c + 688
	m.StepsLeft = b
	return i
o:
	y = O
	goto p
g:
	if l5 == 0 {
		goto h
	}
	X = 8444838
	Y = 8389127
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	aX = Fn6393(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn4402(m, aW, X, aX)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	aZ = Fn6393(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn4402(m, aY, Y, aZ)
	a = m.M
	b = m.StepsLeft
	aa = a0
u:
	if aa == 0 {
		goto h
	}
	if o == 1 {
		goto v
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 36, 8492209, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	i = ab
	goto b
w:
	T = 97
	m.StepsLeft = b - 1
	U = Fn6385(m, l2, T)
	a = m.M
	b = m.StepsLeft
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aV == T {
		goto x
	}
	V = 0
y:
	if V != 0 {
		goto z
	}
	W = 2
A:
	o = W
	goto g
q:
	Q = P
	goto r
s:
	if y == 0 {
		goto w
	}
	R = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 36, 8421125, R)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		i = R
		goto b
	}
a:
	m.StepsLeft = b
	return 0
x:
	V = U
	goto y
z:
	W = 3
	goto A
h:
	m.StepsLeft = b - 1
	d = Fn2682(m, l0, l1, l3, l5, c+128, c+684, c+136, c+132)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if d == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn3033(m, d, 8593493, 8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = c + 160
	m.StepsLeft = b - 1
	ac = Fn2683(m, d, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if uint32(ac-300) < 4294967196 {
		L = e
		N = ac
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = a9
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593420, c+112)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn2683(m, d, u)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if o == 1 {
		goto C
	}
	if o != 2 {
		f = h
		l = g
		goto d
	}
	E = 0
	if l5 == E {
		G = E
		goto j
	}
	at = 8444838
	au = 8479864
	bh = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	bi = Fn6393(m, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	av = Fn4402(m, bh, at, bi)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	bk = Fn6393(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bl = Fn4402(m, bj, au, bk)
	a = m.M
	b = m.StepsLeft
	F = bl
E:
	if F == 0 {
		G = E
		goto j
	}
	m.StepsLeft = b - 1
	bm = Fn4584(m, F)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = bm
j:
	if 99 < uint32(h-200) {
		f = h
		l = g
		goto d
	}
	if G != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 18, 8510495, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 20
	j = e
	k = h
c:
	m.StepsLeft = b - 1
	Fn2581(m, j)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aJ = k
G:
	if d != 0 {
		goto H
	}
I:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if cf != 0 {
		goto J
	}
K:
	p = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aL == p {
		i = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 54, 8531621, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aM&64 != 0 {
		i = p
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = ci - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		i = p
		goto b
	}
	if aM&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = p
	goto b
t:
	aa = 0
	goto u
v:
	m.StepsLeft = b - 1
	a1 = Fn2670(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = a1
	goto b
i:
	if L == 0 {
		aJ = N
		goto G
	}
	j = L
	k = N
	goto c
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+684))
	L = a5
	N = 0
	goto i
d:
	m.StepsLeft = b - 1
	aw = Fn2684(m, d, c+144, c+140)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aw == 0 {
		j = e
		k = f
		goto c
	}
	if o == 1 {
		goto M
	}
	if o == 2 {
		goto N
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bI
	J = f
k:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aB != 0 {
		goto O
	}
	aC = 8565129
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 160
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593219, c+48)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aD == 0 {
		goto Q
	}
	aF = aD
R:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	m.StepsLeft = b - 1
	bL = Fn4346(m, c+120, 8516192, c+32)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	K = 0
	m.StepsLeft = b - 1
	n = Fn798(m, bN, bL, 8, 2, K, K, l5, c+124, K)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn4827(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if n == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	w = Fn2683(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if base.B2i32(w == 125)|base.B2i32(w == 150) == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn3063(m, n, l5)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if l5 == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aG == 0 {
		goto f
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = aH
	bW = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l5)))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bX | 1
	bY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bY == aH {
		goto f
	}
	x = 0
	m.StepsLeft = b - 1
	Fn3028(m, l5, 7, x, x, x, x, l)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	b1 = Fn799(m, n, 57, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if 0 <= b1 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 56, 8492249, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b6 = Fn3023(m, n, 3)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(b8)
	j = e
	k = w
	goto c
C:
	if !(4294967196 <= uint32(h-300)) {
		*(*int32)(unsafe.Add(a, _consts[61])) = 44
		j = e
		k = h
		goto c
	}
	ad = 32
	m.StepsLeft = b - 1
	ae = Fn6385(m, u, ad)
	a = m.M
	b = m.StepsLeft
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bc == ad {
		goto W
	}
	z = 0
X:
	if z == 0 {
		f = h
		l = g
		goto d
	}
	A = z + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = A + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	af = B & 255
	if base.B2i32(af == 32)|base.B2i32(4294967290 < uint32(B-14)) != 0 {
		A = v
		goto Y
	}
	ag = 1
	switch af - 43 {
	case 0:
		ah = ag
		goto m
	default:
	case 2:
		goto Z
	}
	ai = v - 1
	aj = B
	ak = ag
aa:
	al = 0
	am = aj - 48
	if uint32(am) <= 9 {
		goto ab
	}
	D = al
ac:
	if ak != 0 {
		goto ad
	}
	q = D
ae:
	if l5 == 0 {
		f = h
		l = q
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bf == 0 {
		f = h
		l = q
		goto d
	}
	as = 0
	m.StepsLeft = b - 1
	Fn3028(m, l5, 5, as, u, h, as, q)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = h
	l = q
	goto d
W:
	z = ae
	goto X
m:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	ai = v
	aj = bd
	ak = ah
	goto aa
Z:
	ah = 0
	goto m
ab:
	C = ai + 1
	an = am
	ao = al
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 10
	aq = ao*ap - an
	be = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ar = be - 48
	if uint32(ar) < uint32(ap) {
		C = C + 1
		an = ar
		ao = aq
		goto af
	}
	D = aq
	goto ac
ad:
	q = 0 - D
	goto ae
D:
	F = 0
	goto E
F:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bo
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593431, c+96)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn2683(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if uint32(H-300) < 4294967196 {
		j = e
		k = H
		goto c
	}
	f = H
	l = g
	goto d
M:
	if l5 == 0 {
		s = f
		goto e
	}
	ax = 8444838
	ay = 8420538
	bt = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	bu = Fn6393(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	az = Fn4402(m, bt, ax, bu)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	bw = Fn6393(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bx = Fn4402(m, bv, ay, bw)
	a = m.M
	b = m.StepsLeft
	r = bx
ah:
	if r == 0 {
		s = f
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if by != 4 {
		s = f
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if aA <= 0 {
		s = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aA
	m.StepsLeft = b - 1
	Fn3041(m, d, 8593345, c+80)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn2683(m, d, c+160)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 4294967195 < uint32(I-400) {
		s = I
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 57, 8516432, c - -64)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	j = e
	k = I
	goto c
e:
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bE
	J = s
	goto k
ag:
	r = 0
	goto ah
N:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bG
	J = f
	goto k
O:
	aC = aB + 16
	goto P
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = bK + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aE
	aF = aE
	goto R
S:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(bR)
	j = e
	k = J
	goto c
T:
	m.StepsLeft = b - 1
	bT = Fn3023(m, n, 3)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	j = e
	k = w
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = d
	m.StepsLeft = b - 1
	Fn2581(m, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = n
	goto b
U:
	m.StepsLeft = b - 1
	b3 = Fn800(m, n, 1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if 0 <= b3 {
		goto l
	}
	goto V
H:
	if l5 == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cb == 0 {
		goto n
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn3028(m, l5, 9, 2, c+160, aJ, aK, aK)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	cd = Fn3023(m, d, 3)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 160
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 60, 8430038, c+16)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn6405(m, t)
	a = m.M
	b = m.StepsLeft
	i = p
	goto b
}
func Fn2707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, L, f, aL, k, aM, p, aN, N, aO, aP, aQ, aR, z, aS int32
	var aT, O, g, P, aU, Q, R, S, T, q, A, aV, r, aW, aX, aY int32
	var aZ, U, B, a0, V, W, X, a1, a2, a3, C, a4, Y, a5, s, a6 int32
	var a7, D, E, Z, aa, ab, F, ac, ad, ae, a8, l, a9, t, ba, bb int32
	var bc, bd, be, af, G, bf, bg, bh, bi, bj, ag, bk, bl, bm, bn, bo int32
	var bp, ah, bq, br, ai, aj, bs, ak, d, bt, u, bu, v, bv, al, w int32
	var bw, H, h, am, an, ao, ap, I, aq, ar, as, J, at, au, bx, n int32
	var av, aw, i, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, K, bI, bJ int32
	var ax, bK, j, ay, x, o, az, aA, aB, y, aC, aD, aE, aF, e, aG int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, aH, bT, aI, bU int32
	var aJ, bV, bW, bX int64
	_, _, _, _, _, _, _, _ = a1, a9, bg, bi, bC, bG, bN, bP
	aK = m.G0
	c = aK - 240
	m.G0 = c
	m.StepsLeft = b - 1
	L = Fn321(m, 8468416, 13)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto p
	}
	f = 0
q:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	aL = m.G0
	k = aL - 16
	m.G0 = k
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(aM)
	p = k + 15
	aN = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	N = Fn4402(m, aN, 8469780, 8)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto r
	}
	if p != 0 {
		goto s
	}
t:
	z = 0
u:
	aS = *(*int32)(unsafe.Add(a, _consts[33]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	m.G0 = k + 16
	if z != 0 {
		goto v
	}
	O = aS
w:
	if aT != 0 {
		goto x
	}
	g = 0
y:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = P
	if g == P {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aU == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Q = Fn3099(m)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto z
	}
	R = 8522775
A:
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	if S == -1 {
		goto B
	}
	V = S
C:
	W = V
D:
	*(*int32)(unsafe.Add(a, uint32(c+208))) = l1
	if l3 != 0 {
		goto E
	}
	X = 8593637
F:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = R
	m.StepsLeft = b - 1
	a1 = Fn4346(m, c+228, 8431446, c+192)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l3 == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	C = a3
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a4 = Fn6388(m, C, 8593541)
	a = m.M
	b = m.StepsLeft
	Y = a4 + C
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a5 != 0 {
		goto H
	}
	s = 0
I:
	if s == 0 {
		goto k
	}
	a6 = 32
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	C = s
	goto G
p:
	f = L + 16
	goto q
r:
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if p != 0 {
		goto J
	}
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	z = aQ
	goto u
J:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aP)
	goto K
s:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aR)
	goto t
v:
	O = z
	goto w
x:
	g = O
	goto y
g:
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	if bp != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[70]))
	if ah != 0 {
		goto L
	}
M:
	br = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if br != 0 {
		goto N
	}
	ai = 8593541
O:
	aj = ai
P:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if bs != 1 {
		j = l3
		goto h
	}
	m.StepsLeft = b - 1
	ak = Fn3099(m)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto Q
	}
	d = 8522775
R:
	if d&3 == 0 {
		h = d
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bt == 0 {
		goto S
	}
	u = d + 1
	if u&3 == 0 {
		h = u
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bu == 0 {
		n = u
		goto f
	}
	v = d + 2
	if v&3 == 0 {
		h = v
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bv == 0 {
		n = v
		goto f
	}
	al = 3
	w = d + al
	if w&al == 0 {
		h = w
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bw == 0 {
		n = w
		goto f
	}
	H = d + 4
	if H&3 != 0 {
		n = H
		goto f
	}
	h = H
e:
	am = h - 5
	an = h - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 4
	ap = am + ao
	I = an + ao
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = I
		goto T
	}
	as = ap
	J = I
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	au = as + at
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bx != 0 {
		as = au
		J = J + at
		goto U
	}
	n = au
f:
	av = n - d
V:
	aw = 0
	m.StepsLeft = b - 1
	i = Fn1553(m, d, av, aw, aw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if l3 == 0 {
		goto l
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bz == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bA = Fn2698(m)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = i + 16
	m.StepsLeft = b - 1
	bC = Fn4346(m, c+232, 8428882, c+160)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bI&64 != 0 {
		j = K
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		j = K
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	j = K
h:
	if j == 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ay == 0 {
		goto i
	}
	x = base.I32_extend8_s(ay)
	if base.B2i32(x < 33)|base.B2i32(x == 58)|base.B2i32(x&255 == 127) != 0 {
		goto b
	}
	o = j
	az = x
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az & 255
	switch aB - 10 {
	case 0:
		goto Y
	case 1, 2:
		e = aA
		goto c
	case 3:
		goto Z
	default:
	}
	if aB == 0 {
		goto i
	}
	e = aA
c:
	aG = o + e
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	o = aG
	az = bL
	goto X
z:
	R = Q + 16
	goto A
B:
	T = 11295648
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	if q == 0 {
		goto ab
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if A != 0 {
		goto ac
	}
ad:
	T = q + 32
	goto aa
ae:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto af
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	if aX == 0 {
		goto j
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if aY != 149 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aZ != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[73]))
	if U != 0 {
		B = U
		goto m
	}
j:
	B = r
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	V = a0
	goto C
ab:
	W = 0
	goto D
ac:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aV != 1 {
		goto ae
	}
	goto ad
af:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+68))
	B = aW
	goto m
E:
	X = l3
	goto F
a:
	m.StepsLeft = b
	return 0
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a7 == 6 {
		goto ag
	}
ah:
	ae = c + 216
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	aJ = 1000000000
	m.StepsLeft = b - 1
	a9 = Fn6234(m, 0, aJ, l+8)
	a = m.M
	b = m.StepsLeft
	bV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bW = base.I64_div_u_s(bV, aJ)
	if ae != 0 {
		goto ai
	}
aj:
	m.G0 = l + 16
	bX = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	t = Fn1090(m, 8496418, 13, bX, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 8593619
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = t + 16
	bb = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = bb
	m.StepsLeft = b - 1
	bc = Fn4346(m, c+224, 8429014, c+176)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+224))
	af = 0
	m.StepsLeft = b - 1
	G = Fn3062(m, g+16, 8522140, 1032, af, af)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if G != 0 {
		goto ak
	}
al:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ag&64 != 0 {
		goto n
	}
	if ag&128 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
n:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+224))
	m.StepsLeft = b - 1
	Fn4827(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
an:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn4827(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto g
H:
	s = Y
	goto I
ag:
	D = g + 16
	E = 8469755
	Z = 6
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aa == ab {
		goto ap
	}
	ad = aa - ab
aq:
	if ad == 0 {
		goto an
	}
	goto ah
ap:
	F = 1
	ac = Z - F
	if ac != 0 {
		D = D + F
		E = E + F
		Z = ac
		goto ao
	}
	ad = 0
	goto aq
ai:
	*(*int64)(unsafe.Add(a, uint32(ae))) = bW
	goto aj
ak:
	m.StepsLeft = b - 1
	bg = Fn3033(m, G, be, bc)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bi = Fn3023(m, G, 3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn6405(m, t)
	a = m.M
	b = m.StepsLeft
	goto n
d:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if aI != 0 {
		goto ar
	}
o:
	m.G0 = c + 240
	m.StepsLeft = b
	return 0
L:
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bq != 4 {
		aj = 8593619
		goto P
	}
	goto M
N:
	ai = 8593619
	goto O
Q:
	d = ak + 16
	goto R
S:
	av = 0
	goto V
l:
	m.StepsLeft = b - 1
	bE = Fn2698(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = i + 16
	m.StepsLeft = b - 1
	bG = Fn4346(m, c+232, 8429166, c+144)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto W
b:
	aH = 0
	m.StepsLeft = b - 1
	Fn6150(m, aH, 2, 8441492, aH)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
i:
	if f == 0 {
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bM == 0 {
		goto d
	}
	if l4 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = f
at:
	bP = 28076556
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = 52
	if l4 != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8573363, c)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
aw:
	if aC != 0 {
		e = y
		goto c
	}
	goto b
Y:
	aE = 2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch aF - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		e = aE
		goto c
	default:
	}
	if aF == 0 {
		goto b
	}
	e = aE
	goto c
Z:
	y = 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch aC - 10 {
	case 0:
	case 1, 2:
		e = y
		goto c
	case 3:
		goto b
	default:
		goto aw
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	switch aD - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		e = y
		goto c
	default:
	}
	if aD != 0 {
		e = y
		goto c
	}
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l4 + 16
	m.StepsLeft = b - 1
	bN = Fn4346(m, c+236, 8430105, c+128)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto at
au:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	Fn4827(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto av
ar:
	m.StepsLeft = b - 1
	Fn4827(m, aI)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2765(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a9, c, ah, ba, B, bb, bc, ai, aj, bd, C, s, ak, D, be int32
	var al, am, bf, an, h, bg, t, bh, u, bi, v, bj, w, bk, E, j int32
	var ao, ap, aq, ar, F, as, at, au, G, av, aw, bl, l, ax, ay, H int32
	var bm, bn, az, bo, bp, I, J, K, L, N, O, P, bq, Q, br, bs int32
	var bt, R, aA, bu, bv, n, bw, aB, bx, S, by, T, U, aC, bz, V int32
	var aD, aE, bA, bB, x, aF, bC, W, d, bD, aG, aH, bE, aI, aJ, aK int32
	var bF, bG, bH, aL, aM, o, bI, y, X, bJ, aN, e, f, aO, bK, bL int32
	var bM, bN, bO, bP, bQ, aP, bR, bS, Y, Z, aa, ab, bT, z, aQ, bU int32
	var aR, aS, bV, g, bW, bX, bY, bZ, b0, b1, aT, b2, b3, aU, aV, b4 int32
	var b5, aW, b6, p, aX, b7, A, b8, ac, aY, b9, ca, cb, cc, cd, ce int32
	var cf, aZ, cg, ch, ad, ae, a0, ci, cj, ck, a1, cl, cm, a2, cn, co int32
	var a3, cp, cq, cr, a4, cs, af, ct, cu, cv, cw, cx, a5, cy, cz, cA int32
	var cB, cC, cD, cE, a6, cF, a7, q, cG, cH, r, cI, cJ, k, cK, a8 int32
	var cL, cM, ag int32
	var cN, cO, cP, cQ int64
	_, _, _, _, _, _, _, _, _ = bw, bC, bG, bM, bX, bZ, cu, cz, cC
	i = 0
	a9 = m.G0
	c = a9 - 192
	m.G0 = c
	cN = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c)+181)) = cN
	cO = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = i
	base.MemoryFill(m, c+8, i, int32(144))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah&-2 != 2 {
		goto r
	}
	B = l0 + 48
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bb == 6 {
		goto s
	}
	ai = 1
	m.StepsLeft = b - 1
	aj = Fn678(m, B, ai)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if aj != 0 {
		C = aj
		goto i
	}
	I = B
	J = 4
	K = ai
j:
	L = I
	N = J
	O = K
	P = 9
k:
	m.StepsLeft = b - 1
	Fn661(m, P, O, 0, N, L)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
g:
	Q = ay + 16
	m.StepsLeft = b - 1
	br = Fn1387(m, Q)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto t
	}
	if 4294966241 <= uint32(D) {
		goto u
	}
	R = 8519340
	aA = 0
	bu = int32(*(*int8)(unsafe.Add(a, _consts[78])))
	m.StepsLeft = b - 1
	bv = Fn6379(m, 8519534, bu, 4)
	a = m.M
	b = m.StepsLeft
	if bv == aA {
		goto v
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	bw = base.B2i32(n == 114)
	if n == 114 {
		goto w
	}
	aB = 268435456
x:
	m.StepsLeft = b - 1
	bx = Fn6384(m, R, 43)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto y
	}
	S = aB
z:
	m.StepsLeft = b - 1
	by = Fn6384(m, R, 120)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto A
	}
	T = S
B:
	if n == 114 {
		goto C
	}
	U = T | 4096
D:
	if n == 119 {
		goto E
	}
	aC = U
F:
	bz = m.G0
	V = bz - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aD = Fn6245(m, Q, V+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	aE = -1
	if aD == aE {
		goto G
	}
	bA = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	bB = Fn6241(m, aD, bA, aC|base.B2i32(n == 97))
	a = m.M
	b = m.StepsLeft
	x = bB
H:
	m.G0 = V + 16
	if x < 0 {
		W = aA
		goto l
	}
	m.StepsLeft = b - 1
	aF = Fn6336(m, x, R)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		W = aF
		goto l
	}
	m.StepsLeft = b - 1
	bC = Fn6233(m, x)
	a = m.M
	b = m.StepsLeft
	W = 0
l:
	d = W
I:
	if d == 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if 2 <= aG {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aJ < 0 {
		goto L
	}
	aK = aJ
M:
	m.StepsLeft = b - 1
	bF = Fn6224(m, aK, c+8)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto N
	}
	aL = D + 1054
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	o = Fn4876(m, 1, aL, aM&-8+24)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	y = aL + aM
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	X = o + 16
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = X
	if y != 0 {
		goto O
	}
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aN = bJ
	e = y + X
	f = o
	aO = c + 152
Q:
	m.StepsLeft = b - 1
	bK = Fn2766(m, d, aN, aO, e)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 255 {
		goto R
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bQ != 0 {
		goto S
	}
	aP = 0
T:
	m.StepsLeft = b - 1
	bR = Fn2766(m, d, bP, aP, e)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 216 {
		goto c
	}
	Y = 0
	Z = D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa&1 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bT != 0 {
		goto U
	}
	z = 0
V:
	m.StepsLeft = b - 1
	aQ = Fn2766(m, d, ab, z, e)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aQ == -1 {
		goto d
	}
	aR = aQ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR != 255 {
		goto X
	}
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn6347(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if g == 255 {
		goto Z
	}
	if base.B2i32(g == -1)|base.B2i32(g == 217) != 0 {
		goto d
	}
	bZ = base.B2i32(g == 237)
	if g == 237 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if b1 != 0 {
		goto aa
	}
	aT = 0
ab:
	m.StepsLeft = b - 1
	b2 = Fn2767(m, b0, g&255, aT, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 < 0 {
		goto c
	}
	if g != 218 {
		goto ac
	}
	a2 = 0
	cn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	co = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if co != 0 {
		goto ad
	}
	a3 = a2
ae:
	m.StepsLeft = b - 1
	Fn2769(m, d, cn, a3, e)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aa = a2
	goto m
r:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba == 0 {
		L = i
		N = i
		O = i
		P = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
i:
	s = l0 - -64
	ak = 16
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if be != 6 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an != 0 {
		h = an
		goto o
	}
	ay = 0
ag:
	if ah == 2 {
		goto g
	}
	H = l0 + 80
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bm == 4 {
		goto ah
	}
	az = 3
	m.StepsLeft = b - 1
	bo = Fn685(m, H, c+156, az)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto g
	}
	I = H
	J = 0
	K = az
	goto j
s:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	C = bc
	goto i
o:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = h + 16
	if t&3 == 0 {
		j = t
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh == 0 {
		goto ai
	}
	u = h + 17
	if u&3 == 0 {
		j = u
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bi == 0 {
		l = u
		goto f
	}
	v = h + 18
	if v&3 == 0 {
		j = v
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bj == 0 {
		l = v
		goto f
	}
	w = h + 19
	if w&3 == 0 {
		j = w
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bk == 0 {
		l = w
		goto f
	}
	E = h + 20
	if E&3 != 0 {
		l = E
		goto f
	}
	j = E
e:
	ao = j - 5
	ap = j - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 4
	ar = ao + aq
	F = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = F
		goto aj
	}
	au = ar
	G = F
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	aw = au + av
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bl != 0 {
		au = aw
		G = G + av
		goto ak
	}
	l = aw
f:
	ax = l - t
al:
	if bg == ax {
		ay = h
		goto ag
	}
	L = s
	N = ak
	O = 2
	P = 9
	goto k
af:
	al = 2
	m.StepsLeft = b - 1
	am = Fn678(m, s, al)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if am == 0 {
		I = s
		J = ak
		K = al
		goto j
	}
	h = am
	goto o
ai:
	ax = 0
	goto al
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bn
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8490951, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, _consts[61])) = 28
	d = 0
	goto I
w:
	aB = 67108864
	goto x
y:
	S = 335544320
	goto z
A:
	T = S | 16384
	goto B
C:
	U = T
	goto D
E:
	aC = U | 32768
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[61])) = 44
	x = aE
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8430897, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	aH = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bE != 0 {
		goto am
	}
	aI = aH
an:
	aN = aG
	e = aH
	f = i
	aO = aI
	goto Q
am:
	aI = c + 152
	goto an
L:
	*(*int32)(unsafe.Add(a, _consts[61])) = 8
	aK = -1
	goto M
N:
	m.StepsLeft = b - 1
	bG = Fn6345(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	base.MemoryFill(m, X, int32(0), y)
	goto P
R:
	m.StepsLeft = b - 1
	bM = Fn6345(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if f != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ao:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ap
d:
	m.StepsLeft = b - 1
	cC = Fn6345(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if cE <= 1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	m.StepsLeft = b - 1
	cz = Fn6345(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if f != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
S:
	aP = c + 152
	goto T
U:
	z = c + 152
	goto V
X:
	m.StepsLeft = b - 1
	aS = Fn2766(m, d, ab, z, e)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aS != -1 {
		aR = aS
		goto W
	}
	goto d
Z:
	m.StepsLeft = b - 1
	bX = Fn2767(m, ab, 255, z, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Y
n:
	af = 0
	m.StepsLeft = b - 1
	Fn2768(m, d, af, af, e)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn6347(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cx != 0 {
		goto at
	}
	a5 = 0
au:
	m.StepsLeft = b - 1
	Fn2769(m, d, cw, a5, e)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aa = af
	goto m
aa:
	aT = c + 152
	goto ab
av:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cr != 0 {
		goto aw
	}
	a4 = 0
ax:
	m.StepsLeft = b - 1
	Fn2768(m, d, cq, a4, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto h
ac:
	if g == 237 {
		goto n
	}
	if 2 <= uint32(g-224) {
		goto av
	}
	aU = 1
	if Y&aU != 0 {
		Y = aU
		goto h
	}
	aV = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if b5 != 0 {
		goto ay
	}
	aW = aV
az:
	m.StepsLeft = b - 1
	Fn2768(m, d, b4, aW, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	p = Z&1 + Z
	aX = p + 28
	*(*uint8)(unsafe.Add(a, uint32(c)+163)) = uint8(aX)
	b7 = int32(uint32(aX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+162)) = uint8(b7)
	A = aV
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if b8 != 0 {
		goto aB
	}
	ac = 0
aC:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if A == 28 {
		goto aD
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+160+A))))
	m.StepsLeft = b - 1
	ca = Fn2767(m, aY, b9, ac, e)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if 0 <= ca {
		A = A + 1
		goto aA
	}
	goto c
ay:
	aW = c + 152
	goto az
aD:
	m.StepsLeft = b - 1
	cc = Fn2767(m, aY, int32(uint32(p)>>8)&255, ac, e)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc < 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cf != 0 {
		goto aE
	}
	aZ = 0
aF:
	m.StepsLeft = b - 1
	cg = Fn2767(m, ce, p&255, aZ, e)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg < 0 {
		goto c
	}
	ad = p
	ae = C + 16
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto aH
	}
	Y = 1
	Z = p
	goto h
aB:
	ac = c + 152
	goto aC
aE:
	aZ = c + 152
	goto aF
aH:
	a0 = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if ck != 0 {
		goto aI
	}
	a1 = 0
aJ:
	m.StepsLeft = b - 1
	cl = Fn2767(m, cj, ci, a1, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if 0 <= cl {
		ad = ad - a0
		ae = ae + a0
		goto aG
	}
	goto c
aI:
	a1 = c + 152
	goto aJ
ad:
	a3 = c + 152
	goto ae
aw:
	a4 = c + 152
	goto ax
at:
	a5 = c + 152
	goto au
ar:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto as
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cF)
	a7 = f + 16
	q = a6 - a7
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cG&64 != 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if cH != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	r = Fn4877(m, f, 1, q, 24)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cJ & -513
	ag = r
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto b
p:
	m.StepsLeft = b - 1
	k = Fn4873(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	a8 = q + 1
	if a8 != 0 {
		goto aK
	}
aL:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cL&64 != 0 {
		ag = k
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cM - 1
	ag = k
	goto q
aK:
	base.MemoryCopy(m, k+16, a7, a8)
	goto aL
}
func Fn2800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, c, J, aV, Y, K, s, aW, aX, v, Z, d, aa, aY, aZ int32
	var w, ab, e, ac, a0, a1, x, ad, f, L, ae, a2, a3, af, ag, ah int32
	var a4, a5, N, O, ai, a6, a7, aj, ak, al, a8, a9, y, am, an, ao int32
	var ap, t, z, P, ba, bb, bc, bd, aq, ar, be, g, bf, bg, bh, Q int32
	var bi, bj, bk, R, bl, bm, bn, as, bo, bp, A, bq, l, at, br, bs int32
	var B, au, av, bt, bu, aw, bv, bw, bx, by, ax, ay, C, bz, bA, D int32
	var bB, S, bC, bD, az, T, h, E, aA, j, bE, bF, bG, aB, aC, F int32
	var aD, aE, bH, G, bI, bJ, U, bK, bL, bM, bN, bO, bP, bQ, k, bR int32
	var bS, u, aF, V, bT, aG, bU, aH, aI, H, bV, bW, W, aJ, aK, aL int32
	var aM, bX, n, bY, bZ, I, b0, X, aN, aO, aP, aQ, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, aR, aS, o, p, q, r, cc int32
	var aT, cd int64
	i = 0
	aU = m.G0
	c = aU - 12352
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-7) <= 4294967292 {
		goto m
	}
	Y = l0 + 48
	K = 7
	s = 9
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW == 10 {
		goto n
	}
	v = Y
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Z == 7 {
		d = v
		goto p
	}
	if Z != 1 {
		goto q
	}
	d = 0
p:
	aa = l0 - -64
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 10 {
		goto r
	}
	w = aa
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ab == 7 {
		e = w
		goto t
	}
	if ab != 1 {
		goto u
	}
	e = 0
t:
	ac = l0 + 80
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a0 == 10 {
		goto v
	}
	x = ac
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ad == 7 {
		f = x
		goto x
	}
	if ad != 1 {
		goto y
	}
	f = 0
x:
	L = l0 + 96
	ae = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch a2 - ae {
	case 0:
		af = 0
		ag = ae
		goto f
	default:
	case 3:
		goto z
	}
	ah = 4
	m.StepsLeft = b - 1
	a4 = Fn685(m, L, c+28, ah)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		aR = L
		aS = ah
		goto g
	}
	N = 0
A:
	if J == 4 {
		goto B
	}
	O = l0 + 112
	ai = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch a6 - ai {
	case 0:
		aj = 0
		ak = ai
		goto h
	default:
	case 3:
		goto C
	}
	al = 5
	m.StepsLeft = b - 1
	a8 = Fn685(m, O, c+24, al)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		aR = O
		aS = al
		goto g
	}
	y = 0
D:
	am = 6
	an = 0
	if J != am {
		t = an
		z = y
		goto d
	}
	ao = l0 + 128
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ap == 9 {
		goto E
	}
	if ap == 1 {
		t = an
		z = y
		goto d
	}
	o = ao
	p = 15
	q = am
	r = s
c:
	m.StepsLeft = b - 1
	Fn661(m, r, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
b:
	m.G0 = c + 12352
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn660(m, 4, 6)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		o = i
		p = i
		q = i
		r = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
n:
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = aX + 8
	goto o
q:
	o = v
	p = K
	q = 1
	r = s
	goto c
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	w = aZ + 8
	goto s
u:
	o = w
	p = K
	q = 2
	r = s
	goto c
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = a1 + 8
	goto w
y:
	o = x
	p = K
	q = 3
	r = s
	goto c
g:
	o = aR
	p = 1
	q = aS
	r = s
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	N = ag
	goto A
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	af = a3
	ag = 0
	goto f
d:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, _consts[82]))
	if aq != 0 {
		g = aq
		goto i
	}
	m.StepsLeft = b - 1
	ar = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = ar
	g = ar
i:
	if d != 0 {
		goto G
	}
	Q = 0
H:
	if e != 0 {
		goto I
	}
	R = Q
J:
	if f != 0 {
		goto K
	}
	as = R
L:
	if as == 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 1024 <= A {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = 0
	av = 1
	if base.B2i32(B == au)|base.B2i32(N&(z^av) != av) == au {
		goto O
	}
	if N == 0 {
		goto P
	}
	C = i
Q:
	if d != 0 {
		goto R
	}
	W = A
S:
	aJ = W + 1
	aK = c + 8236
	aL = c + 4136
	aM = c + 36
	bX = m.G0
	n = bX - 16
	m.G0 = n
	if C != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bZ = Fn6223(m, aJ, aK, aL, aM, 0)
	a = m.M
	b = m.StepsLeft
	I = bZ
j:
	m.G0 = n + 16
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if I != -1 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = *(*int32)(unsafe.Add(a, _consts[83]))
	if aN == 0 {
		goto V
	}
	aP = aN
W:
	if uint32(X) <= 76 {
		goto X
	}
	aQ = 0
Y:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[84]))))
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m.StepsLeft = b - 1
	b3 = Fn6301(m, b1+10453308, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8570097, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	t = 0
	z = 1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	y = ak
	goto D
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	aj = a7
	ak = 0
	goto h
E:
	t = ao
	z = y
	goto d
F:
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	bc = Fn84(m, t, 8398808, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = bc
	goto i
G:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bg = Fn2801(m, bf, c+8236, c+32)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Q = bg
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bj = Fn2801(m, bi, c+4136, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = bj + Q
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	bm = Fn2801(m, bl, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = bm + R
	goto L
M:
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4375(m, 8506461, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
N:
	bq = m.G0
	l = bq - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	at = 1024
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A&-1024 + at
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8566153, l)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.G0 = l + 16
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn668(m, 5, 8462924, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw < 0 {
		goto Z
	}
	if B < 0 {
		goto aa
	}
	ax = 1000000
	ay = base.I32_div_u_s(B, ax)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = base.I64_extend_i32_u(aw + ay)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = base.I64_extend_i32_u(B - ay*ax)
	C = c + 12336
	goto Q
Z:
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn668(m, 4, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
aa:
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn668(m, 5, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
U:
	if d != 0 {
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
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	Fn2954(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if e != 0 {
		goto ah
	}
ai:
	if f != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
R:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	D = Fn4409(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(S)+16))
	az = 0
	T = bC
	h = bD
	E = az
	aA = az
	j = i
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto am
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if bE&4 != 0 {
		goto an
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = bG
	aC = E
	F = bF
	aD = h + 24
ao:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aE == 0 {
		H = j
		goto e
	}
	if aE == 10 {
		goto ap
	}
	G = h
aq:
	bI = *(*int32)(unsafe.Add(a, _consts[88]))
	bJ = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	U = Fn85(m, G, 8461762, bI, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if U == 0 {
		H = j
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+116))
	if bL <= bM {
		H = j
		goto e
	}
	if F == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bP = Fn4437(m, D, F, G)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	k = bP
as:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bR == 0 {
		goto l
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(bS != 10)|base.B2i32(aF != 1) == 0 {
		goto at
	}
	aH = aF
	aI = u
au:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
l:
	H = j + 1
e:
	T = T - 1
	h = aD
	E = aC
	aA = F
	j = H
	goto al
am:
	if 0 < j {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4465(m, D)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = bW
	goto S
an:
	aB = E
	aC = E + 1
	F = aA
	aD = h + 16
	goto ao
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	G = bH + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	bN = Fn4453(m, D, aB, G)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	k = bN
	goto as
at:
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if aG&65280 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	aH = bU
	aI = V
	goto au
T:
	aT = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if !(1000000 <= uint64(aT)) {
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
		cd = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(n))) = cd
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.I32_wrap_i64(aT) * 1000
		m.StepsLeft = b - 1
		bY = Fn6223(m, aJ, aK, aL, aM, n)
		a = m.M
		b = m.StepsLeft
		I = bY
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 28
	I = -1
	goto j
V:
	aO = 28076628
	*(*int32)(unsafe.Add(a, _consts[83])) = aO
	aP = aO
	goto W
X:
	aQ = X
	goto Y
ah:
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 10215564
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4547(m, f)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(f))) = 10215564
	goto ak
ab:
	m.StepsLeft = b - 1
	Fn2802(m, d, c+8236)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2802(m, e, c+4136)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2802(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2971(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, dl, e, bs, bt, dm, ah, dn, bu, bv, do, bw, r, bx, dp, ai int32
	var dq, aj, dr, ak, ds, al, dt, aW, v, by, bz, bA, bB, aX, bC, bD int32
	var bE, aY, bF, bG, du, I, bH, bI, dv, bJ, bK, bL, dw, am, an, ao int32
	var ap, dx, aq, bM, bN, dy, dz, dA, dB, ar, J, bO, o, c, f, s int32
	var p, k, i, j, aZ, dC, t, d, dD, bP, bQ, bR, dE, dF, dG, dH int32
	var bS, dI, bT, dJ, dK, dL, bU, dM, dN, h, bV, dO, dP, dQ, dR, u int32
	var dS, bW, bX, as, a0, dT, dU, bY, dV, dW, bZ, b0, dX, dY, dZ, d0 int32
	var l, d1, d2, d3, b1, b2, b3, d4, at, a1, d5, b4, b5, b6, b7, a2 int32
	var b8, a3, a4, a5, au, b9, d6, ca, cb, cc, cd, ce, w, d7, cf, d8 int32
	var d9, cg, g, ch, ci, cj, a6, ck, a7, K, L, a8, ea, eb, cl, cm int32
	var cn, av, aw, ec, ed, ee, co, cp, a9, cq, ba, N, O, bb, ef, eg int32
	var cr, cs, ct, ax, ay, eh, ei, ej, cu, ek, P, az, cv, bc, Q, R int32
	var bd, el, em, cw, cx, cy, aA, aB, en, eo, ep, cz, be, cA, bf, S int32
	var T, bg, eq, er, cB, cC, cD, aC, aD, es, et, eu, cE, cF, aE, ev int32
	var aF, ew, aG, ex, cG, aH, ey, bh, x, cH, cI, cJ, cK, bi, cL, cM int32
	var cN, bj, cO, cP, ez, U, cQ, V, eA, eB, eC, aI, eD, aJ, eE, cR int32
	var aK, eF, bk, y, cS, cT, cU, cV, bl, cW, cX, cY, bm, cZ, c0, eG int32
	var W, c1, c2, eH, eI, eJ, q, eK, eL, bn, c3, aL, c4, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, c5, eY, X, c6, Y, eZ, e0 int32
	var e1, e2, c7, c8, c9, e3, aM, bo, e4, da, db, dc, dd, bp, de, bq int32
	var aN, aO, aP, df, e5, dg, dh, di, e6, dj, e7, e8, e9, fa, fb, aQ int32
	var aR, aS, aT, aU, aV, Z, aa, ab, ac, ad, ae, af, ag, z, A, B int32
	var C, D, E, F, G, H, dk, fc int32
	var br int64
	_, _ = eN, eS
	n = 0
	dl = m.G0
	e = dl - 32
	m.G0 = e
	br = 0
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = br
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = br
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = br
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(bs-3) <= 4294967293 {
		goto I
	}
	ah = l0 + 48
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if dn != 6 {
		goto J
	}
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	if bw != 0 {
		r = bw
		goto u
	}
	bI = 0
K:
	if bs == 1 {
		aq = 8
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch dv - 2 {
	case 0:
		goto L
	case 1:
		aq = 9
		goto d
	default:
	}
	bJ = 2
	bK = l0 - -64
	m.StepsLeft = a - 1
	bL = Fn682(m, bK, bJ)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bL != 2 {
		goto M
	}
	am = 9
	an = 2
	ao = bK
	ap = bJ
m:
	m.StepsLeft = a - 1
	Fn661(m, am, ap, 0, an, ao)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
n:
	m.G0 = e + 32
	m.StepsLeft = a
	return
d:
	bM = 0
	m.StepsLeft = a - 1
	bN = Fn3062(m, bI+16, 8519340, aq, bM, bM)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = bN
	if bN == 0 {
		goto N
	}
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dA = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = dA
	ar = 0
	J = ar
	bO = ar
	o = ar
	c = ar
	f = n
	s = n
	p = n
	k = n
	i = n
	j = n
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO != 0 {
		goto v
	}
	aZ = 0
	dC = m.G0
	t = dC - 8208
	m.G0 = t
	base.MemoryFill(m, t, aZ, int32(8193))
	d = e + 4
	dD = *(*int32)(unsafe.Add(b, uint32(d)+4))
	bP = base.B2i32(dD == aZ)
	bQ = aZ
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bP&1 != 0 {
		goto Q
	}
	bT = bQ
R:
	dJ = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	dK = Fn3031(m, dJ)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		goto S
	}
	bU = 1
	dM = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if dM != 0 {
		goto T
	}
	h = bT
U:
	if base.B2i32(h == 13)|base.B2i32(uint32(h-9) < 2) != 0 {
		bP = bU
		bQ = h
		goto P
	}
	switch h - 60 {
	case 0:
		g = bU
		goto b
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	switch h - 32 {
	case 0:
		goto X
	case 1:
		goto w
	case 2:
		goto Y
	default:
	}
	if h == 47 {
		goto Z
	}
	if h != 39 {
		goto w
	}
Y:
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 0
	bV = h
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dO = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	dP = Fn3031(m, dO)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		as = bV
		goto x
	}
	dR = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn3035(m, dR)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	if base.B2i32(u == h)|base.B2i32(u&-3 == 60) != 0 {
		as = u
		goto x
	}
	bW = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*uint8)(unsafe.Add(b, uint32(t+bW))) = uint8(u)
	bX = bW + 1
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = bX
	if bX != 8192 {
		bV = u
		goto aa
	}
	as = u
x:
	if as&-3 != 60 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = as
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
y:
	a0 = 7
	dT = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if dT == 0 {
		g = a0
		goto b
	}
	dU = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	bY = Fn4873(m, dU+1)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = bY
	dW = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bZ = dW + 1
	if bZ == 0 {
		g = a0
		goto b
	}
	base.MemoryCopy(m, bY, t, bZ)
	g = a0
b:
	m.G0 = t + 8208
	if g != 6 {
		goto ab
	}
	if J == 1 {
		goto ac
	}
	co = 0
	if base.B2i32(k == co)|base.B2i32(J != 3) == co {
		goto ad
	}
	cu = 0
	if base.B2i32(o == cu)|base.B2i32(J != 4) == cu {
		goto z
	}
	ek = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if ek == 0 {
		Z = o
		aa = c
		ab = f
		ac = s
		ad = p
		ae = k
		af = i
		ag = j
		goto e
	}
	P = 0
	az = *(*int32)(unsafe.Add(b, uint32(e)+20))
	cv = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	if cv == P {
		aA = az
		aB = P
		goto o
	}
	bc = 8487598
	Q = az
	R = cv
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bd == 0 {
		goto af
	}
	if R == bd {
		goto A
	}
	m.StepsLeft = a - 1
	el = Fn6299(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	em = Fn6299(m, bd)
	b = m.M
	a = m.StepsLeft
	if el == em {
		goto A
	}
	aA = Q
	aB = R
o:
	m.StepsLeft = a - 1
	en = Fn6299(m, aB)
	b = m.M
	a = m.StepsLeft
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	m.StepsLeft = a - 1
	ep = Fn6299(m, eo)
	b = m.M
	a = m.StepsLeft
	if en-ep == 0 {
		goto ag
	}
	be = 0
	cA = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	if cA == be {
		aC = az
		aD = be
		goto p
	}
	bf = 8404259
	S = az
	T = cA
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bg == 0 {
		goto ai
	}
	if T == bg {
		goto B
	}
	m.StepsLeft = a - 1
	eq = Fn6299(m, T)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	er = Fn6299(m, bg)
	b = m.M
	a = m.StepsLeft
	if eq == er {
		goto B
	}
	aC = S
	aD = T
p:
	m.StepsLeft = a - 1
	es = Fn6299(m, aD)
	b = m.M
	a = m.StepsLeft
	et = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	m.StepsLeft = a - 1
	eu = Fn6299(m, et)
	b = m.M
	a = m.StepsLeft
	if es-eu != 0 {
		z = P
		A = o
		B = c
		C = f
		D = s
		E = p
		F = k
		G = i
		H = j
		goto c
	}
	cE = 1
	Z = cE
	aa = c
	ab = f
	ac = 0
	ad = cE
	ae = k
	af = i
	ag = j
e:
	z = 0
	A = Z
	B = aa
	C = ab
	D = ac
	E = ad
	F = ae
	G = af
	H = ag
c:
	dk = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if dk != 0 {
		goto aj
	}
C:
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 0
	J = g
	bO = z
	o = A
	c = B
	f = C
	s = D
	p = E
	k = F
	i = G
	j = H
	goto O
M:
	aq = base.B2i32(bL != 0) | 8
	goto d
L:
	aq = 8
	goto d
I:
	bt = 1
	m.StepsLeft = a - 1
	Fn660(m, bt, 2)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm == 0 {
		am = bt
		an = n
		ao = n
		ap = n
		goto m
	}
a:
	m.StepsLeft = a
	return
u:
	bx = 16
	dp = *(*int32)(unsafe.Add(b, uint32(r)+12))
	ai = r + bx
	if ai&3 == 0 {
		v = ai
		goto f
	}
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if dq == 0 {
		goto ak
	}
	aj = r + 17
	if aj&3 == 0 {
		v = aj
		goto f
	}
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if dr == 0 {
		I = aj
		goto g
	}
	ak = r + 18
	if ak&3 == 0 {
		v = ak
		goto f
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if ds == 0 {
		I = ak
		goto g
	}
	al = r + 19
	if al&3 == 0 {
		v = al
		goto f
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if dt == 0 {
		I = al
		goto g
	}
	aW = r + 20
	if aW&3 != 0 {
		I = aW
		goto g
	}
	v = aW
f:
	by = v - 5
	bz = v - 4
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = 4
	bB = by + bA
	aX = bz + bA
	bC = *(*int32)(unsafe.Add(b, uint32(aX)))
	bD = -2139062144
	if (16843008-bC|bC)&bD == bD {
		by = bB
		bz = aX
		goto al
	}
	bE = bB
	aY = aX
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = 1
	bG = bE + bF
	du = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if du != 0 {
		bE = bG
		aY = aY + bF
		goto am
	}
	I = bG
g:
	bH = I - ai
an:
	if dp == bH {
		bI = r
		goto K
	}
	am = 9
	an = bx
	ao = ah
	ap = 1
	goto m
J:
	bu = 1
	m.StepsLeft = a - 1
	bv = Fn678(m, ah, bu)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if bv != 0 {
		r = bv
		goto u
	}
	am = 9
	an = 16
	ao = ah
	ap = bu
	goto m
ak:
	bH = 0
	goto an
N:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto n
D:
	Z = c6
	aa = c5
	ab = f
	ac = 1
	ad = p
	ae = k
	af = i
	ag = 1
	goto e
h:
	Z = 0
	aa = c
	ab = aQ
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	goto e
z:
	if s != 0 {
		goto ao
	}
	dj = 0
	if p != 0 {
		goto ap
	}
	aQ = f
	aR = dj
	aS = 0
	aT = k
	aU = i
	aV = j
	goto h
v:
	if f != 0 {
		goto aq
	}
ar:
	if c != 0 {
		goto as
	}
at:
	bn = *(*int32)(unsafe.Add(b, uint32(e)+4))
	c3 = *(*int32)(unsafe.Add(b, uint32(bn)+100))
	if c3 == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c3)+16))
	if aL == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(aL)+24))
	eM = *(*int32)(unsafe.Add(b, uint32(c4)))
	*(*int32)(unsafe.Add(b, uint32(c4))) = eM + 1
	m.StepsLeft = a - 1
	eN = Fn3023(m, bn, 3)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2954(m, aL)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(b, uint32(aL)+24))
	m.StepsLeft = a - 1
	Fn77(m, eQ)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto n
Q:
	bR = 0
	dE = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	dF = Fn3031(m, dE)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 0 {
		g = bR
		goto b
	}
	dH = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	bS = Fn3035(m, dH)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bS == 0 {
		g = bR
		goto b
	}
	bT = bS
	goto R
S:
	g = 0
	goto b
T:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	dN = *(*int32)(unsafe.Add(b, uint32(d)+8))
	h = dN
	goto U
X:
	g = 5
	goto b
Z:
	g = 3
	goto b
V:
	g = 4
	goto b
W:
	g = 2
	goto b
w:
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 26) == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 1
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(h)
	b0 = h
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dX = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	dY = Fn3031(m, dX)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 0 {
		w = b0
		goto q
	}
	d0 = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	l = Fn3035(m, d0)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if l == 0 {
		goto aw
	}
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 26) == 0 {
		goto ax
	}
ay:
	cd = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*uint8)(unsafe.Add(b, uint32(t+cd))) = uint8(l)
	ce = cd + 1
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = ce
	if ce != 8192 {
		b0 = l
		goto av
	}
	w = l
q:
	if base.B2i32(w == 45)|base.B2i32(4294967269 < uint32(w|32-123)) == 0 {
		goto az
	}
aA:
	d7 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	cf = Fn4873(m, d7+1)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = cf
	d9 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	cg = d9 + 1
	if cg != 0 {
		goto aB
	}
aC:
	g = 6
	goto b
au:
	g = 8
	goto b
aw:
	w = 0
	goto q
ax:
	d2 = 8558611
	d3 = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	if d3 == l&255 {
		goto aD
	}
	b1 = 4
	b2 = 8558612
	b3 = l & 255
	d4 = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	if base.B2i32(b3 == d4)|0 == 0 {
		goto aE
	}
	b8 = b2
	a3 = b1
aF:
	if a3 == 0 {
		goto aG
	}
	a4 = b8
	a5 = a3
F:
	au = a4
	b9 = a5
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if l&255 == d6 {
		goto aI
	}
	ca = 1
	cb = b9 - ca
	if cb != 0 {
		au = au + ca
		b9 = cb
		goto aH
	}
aG:
	cc = 0
aJ:
	if cc == 0 {
		w = l
		goto q
	}
	goto ay
aD:
	a4 = d2
	a5 = 5
	goto F
aE:
	at = b2
	a1 = b1
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(at)))
	b4 = d5 ^ b3*16843009
	b5 = -2139062144
	if (16843008-b4|b4)&b5 != b5 {
		a4 = at
		a5 = a1
		goto F
	}
	b6 = 4
	b7 = at + b6
	a2 = a1 - b6
	if 3 < uint32(a2) {
		at = b7
		a1 = a2
		goto aK
	}
	b8 = b7
	a3 = a2
	goto aF
aI:
	cc = au
	goto aJ
az:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
	goto aA
aB:
	base.MemoryCopy(m, cf, t, cg)
	goto aC
aL:
	if j != 0 {
		goto aM
	}
	if c == 0 {
		goto aN
	}
aO:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
aN:
	if f != 0 {
		goto aP
	}
aQ:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = q
	z = ci
	A = q
	B = q
	C = q
	D = q
	E = q
	F = q
	G = q
	H = q
	goto c
aR:
	cF = 1
	if o == 0 {
		aQ = f
		aR = s
		aS = p
		aT = cF
		aU = i
		aV = j
		goto h
	}
	aE = 0
	aQ = f
	aR = aE
	aS = aE
	aT = cF
	aU = aE
	aV = aE
	goto h
ab:
	if g == 0 {
		goto v
	}
	if o != 0 {
		goto aS
	}
	ch = 1
aT:
	if ch == 0 {
		goto z
	}
	ci = 0
	switch g - 1 {
	case 0:
		goto aR
	case 1:
		goto aL
	default:
		z = ci
		A = o
		B = c
		C = f
		D = s
		E = p
		F = k
		G = i
		H = j
		goto c
	}
aS:
	ch = base.B2i32(J != 4) | base.B2i32(g != 7)
	goto aT
ac:
	cj = *(*int32)(unsafe.Add(b, uint32(e)+20))
	a6 = 0
	ck = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	if ck == a6 {
		av = cj
		aw = a6
		goto r
	}
	a7 = 8519858
	K = cj
	L = ck
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if a8 == 0 {
		goto aV
	}
	if L == a8 {
		goto G
	}
	m.StepsLeft = a - 1
	ea = Fn6299(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eb = Fn6299(m, a8)
	b = m.M
	a = m.StepsLeft
	if ea == eb {
		goto G
	}
	av = K
	aw = L
r:
	m.StepsLeft = a - 1
	ec = Fn6299(m, aw)
	b = m.M
	a = m.StepsLeft
	ed = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	m.StepsLeft = a - 1
	ee = Fn6299(m, ed)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = base.B2i32(ec-ee == 0)
	Z = o
	aa = c
	ab = f
	ac = s
	ad = p
	ae = k
	af = i
	ag = j
	goto e
aW:
	av = cm
	aw = a6
	goto r
aV:
	av = K
	aw = L
	goto r
G:
	cl = 1
	cm = K + cl
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if cn != 0 {
		a7 = a7 + cl
		K = cm
		L = cn
		goto aU
	}
	goto aW
ad:
	cp = *(*int32)(unsafe.Add(b, uint32(e)+20))
	a9 = 0
	cq = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	if cq == a9 {
		ax = cp
		ay = a9
		goto s
	}
	ba = 8515860
	N = cp
	O = cq
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bb == 0 {
		goto aY
	}
	if O == bb {
		goto H
	}
	m.StepsLeft = a - 1
	ef = Fn6299(m, O)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eg = Fn6299(m, bb)
	b = m.M
	a = m.StepsLeft
	if ef == eg {
		goto H
	}
	ax = N
	ay = O
s:
	m.StepsLeft = a - 1
	eh = Fn6299(m, ay)
	b = m.M
	a = m.StepsLeft
	ei = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	m.StepsLeft = a - 1
	ej = Fn6299(m, ei)
	b = m.M
	a = m.StepsLeft
	z = base.B2i32(eh-ej == 0)
	A = o
	B = c
	C = f
	D = s
	E = p
	F = 1
	G = i
	H = j
	goto c
aZ:
	ax = cs
	ay = a9
	goto s
aY:
	ax = N
	ay = O
	goto s
H:
	cr = 1
	cs = N + cr
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if ct != 0 {
		ba = ba + cr
		N = cs
		O = ct
		goto aX
	}
	goto aZ
a0:
	aA = cx
	aB = P
	goto o
af:
	aA = Q
	aB = R
	goto o
A:
	cw = 1
	cx = Q + cw
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if cy != 0 {
		bc = bc + cw
		Q = cx
		R = cy
		goto ae
	}
	goto a0
ag:
	cz = 1
	z = P
	A = cz
	B = c
	C = f
	D = cz
	E = 0
	F = k
	G = i
	H = j
	goto c
a1:
	aC = cC
	aD = be
	goto p
ai:
	aC = S
	aD = T
	goto p
B:
	cB = 1
	cC = S + cB
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if cD != 0 {
		bf = bf + cB
		S = cC
		T = cD
		goto ah
	}
	goto a1
aM:
	if c&3 == 0 {
		x = c
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ev == 0 {
		goto a2
	}
	aF = c + 1
	if aF&3 == 0 {
		x = aF
		goto i
	}
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if ew == 0 {
		U = aF
		goto j
	}
	aG = c + 2
	if aG&3 == 0 {
		x = aG
		goto i
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if ex == 0 {
		U = aG
		goto j
	}
	cG = 3
	aH = c + cG
	if aH&cG == 0 {
		x = aH
		goto i
	}
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if ey == 0 {
		U = aH
		goto j
	}
	bh = c + 4
	if bh&3 != 0 {
		U = bh
		goto j
	}
	x = bh
i:
	cH = x - 5
	cI = x - 4
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = 4
	cK = cH + cJ
	bi = cI + cJ
	cL = *(*int32)(unsafe.Add(b, uint32(bi)))
	cM = -2139062144
	if (16843008-cL|cL)&cM == cM {
		cH = cK
		cI = bi
		goto a3
	}
	cN = cK
	bj = bi
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cO = 1
	cP = cN + cO
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if ez != 0 {
		cN = cP
		bj = bj + cO
		goto a4
	}
	U = cP
j:
	cQ = U - c
a5:
	V = c
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(V) < uint32(c+cQ) {
		goto a7
	}
	if c&3 == 0 {
		y = c
		goto k
	}
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if eC == 0 {
		goto a8
	}
	aI = c + 1
	if aI&3 == 0 {
		y = aI
		goto k
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if eD == 0 {
		W = aI
		goto l
	}
	aJ = c + 2
	if aJ&3 == 0 {
		y = aJ
		goto k
	}
	eE = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eE == 0 {
		W = aJ
		goto l
	}
	cR = 3
	aK = c + cR
	if aK&cR == 0 {
		y = aK
		goto k
	}
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if eF == 0 {
		W = aK
		goto l
	}
	bk = c + 4
	if bk&3 != 0 {
		W = bk
		goto l
	}
	y = bk
k:
	cS = y - 5
	cT = y - 4
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cU = 4
	cV = cS + cU
	bl = cT + cU
	cW = *(*int32)(unsafe.Add(b, uint32(bl)))
	cX = -2139062144
	if (16843008-cW|cW)&cX == cX {
		cS = cV
		cT = bl
		goto a9
	}
	cY = cV
	bm = bl
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cZ = 1
	c0 = cY + cZ
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if eG != 0 {
		cY = c0
		bm = bm + cZ
		goto ba
	}
	W = c0
l:
	c1 = W - c
bb:
	if i != 0 {
		goto bc
	}
	c2 = 8593637
bd:
	m.StepsLeft = a - 1
	Fn715(m, l1, c, c1, c2)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto aO
a2:
	cQ = 0
	goto a5
a7:
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(eA)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(b, uint32(V))) = uint8(eB)
	V = V + 1
	goto a6
a8:
	c1 = 0
	goto bb
bc:
	c2 = f
	goto bd
aP:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aQ
aq:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto ar
as:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto at
E:
	m.StepsLeft = a - 1
	eS = Fn3023(m, bn, 3)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2954(m, 0)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto n
ao:
	if c != 0 {
		goto be
	}
bf:
	eW = *(*int32)(unsafe.Add(b, uint32(e)+20))
	eX = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	c5 = Fn4882(m, eW, eX)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	X = c5
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c6 = 0
	if X == c6 {
		goto D
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(X))))
	if Y == 0 {
		goto D
	}
	eZ = 8580974
	e0 = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if e0 == Y&255 {
		goto bh
	}
	e1 = 8580975
	e2 = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	if e2 == Y&255 {
		aN = e1
		aO = 12
		goto t
	}
	c7 = 11
	c8 = 8580976
	c9 = Y & 255
	e3 = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	if base.B2i32(c9 == e3)|0 == 0 {
		goto bi
	}
	de = c8
	bq = c7
bj:
	if bq == 0 {
		goto bk
	}
	aN = de
	aO = bq
t:
	aP = aN
	df = aO
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if Y&255 == e5 {
		goto bm
	}
	dg = 1
	dh = df - dg
	if dh != 0 {
		aP = aP + dg
		df = dh
		goto bl
	}
bk:
	di = 0
bn:
	if di != 0 {
		goto bo
	}
bp:
	X = X + 1
	goto bg
be:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto bf
bh:
	aN = eZ
	aO = 13
	goto t
bi:
	aM = c8
	bo = c7
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(aM)))
	da = e4 ^ c9*16843009
	db = -2139062144
	if (16843008-da|da)&db != db {
		aN = aM
		aO = bo
		goto t
	}
	dc = 4
	dd = aM + dc
	bp = bo - dc
	if 3 < uint32(bp) {
		aM = dd
		bo = bp
		goto bq
	}
	de = dd
	bq = bp
	goto bj
bm:
	di = aP
	goto bn
bo:
	e6 = 95
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(e6)
	goto bp
ap:
	if f != 0 {
		goto br
	}
bs:
	e8 = *(*int32)(unsafe.Add(b, uint32(e)+20))
	e9 = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	fa = Fn4882(m, e8, e9)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aQ = fa
	aR = dj
	aS = 1
	aT = k
	aU = 1
	aV = j
	goto h
br:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto bs
aj:
	m.StepsLeft = a - 1
	Fn4827(m, dk)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto C
	goto C
}
func Fn2973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bG, c, bH, bI, ab, bJ, G, bK, aI, aJ, bL, aK, bM, h, aL int32
	var aM, H, bN, I, bO, J, bP, K, bQ, ac, o, aN, aO, aP, aQ, ad int32
	var aR, aS, aT, ae, aU, aV, bR, s, aW, af, ag, ah, ai, bS, bT, aX int32
	var bU, bV, aj, ak, al, aY, aZ, a0, a1, am, an, ao, ap, bW, t, p int32
	var bX, bY, bZ, a2, b0, a3, b1, b2, b3, b4, b5, a4, a5, b6, i, u int32
	var aq, L, a6, e, j, N, b7, a7, O, ar, P, b8, a8, Q, as, R int32
	var b9, at, S, au, T, ca, a9, ba, l, n, v, cb, U, av, cc, bb int32
	var bc, bd, be, aw, bf, ax, q, r, V, bg, cd, bh, bi, w, ce, cf int32
	var bj, bk, ay, x, az, y, aA, bl, cg, ch, aB, bm, bn, bo, aC, aD int32
	var ci, cj, ck, bp, cl, cm, z, bq, g, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, br, cx, cy, cz, cA, k, cB, cC, cD, aE, bs, cE, cF int32
	var bt, bu, W, cG, cH, bv, cI, X, cJ, cK, cL, cM, A, B, aF, bw int32
	var bx, cN, cO, f, Y, aG, cP, cQ, by, C, cR, cS, bz, cT, D, cU int32
	var Z, cV, cW, bA, cX, bB, cY, cZ, c0, bC, c1, aa, c2, c3, bD, c4 int32
	var E, c5, bE, c6, bF, c7, c8, d, c9, da, db, aH int32
	_, _ = cu, cz
	F = 0
	bG = m.G0
	c = bG - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(bI)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-5) <= 4294967292 {
		goto w
	}
	G = l0 + 48
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bK != 6 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if aK != 0 {
		h = aK
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, 12))
	af = bM
	ag = 0
y:
	ah = 0
	if ab == 2 {
		t = ah
		goto f
	}
	ai = l0 + 80
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bS == 4 {
		goto z
	}
	aX = 3
	m.StepsLeft = b - 1
	bU = Fn685(m, ai, c+76, aX)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		goto m
	}
	aj = ai
	ak = aX
	al = ah
n:
	am = 9
	an = aj
	ao = ak
	ap = al
o:
	m.StepsLeft = b - 1
	Fn661(m, am, ao, 0, ap, an)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	p = l0 - -64
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bX == 9 {
		goto A
	}
	a3 = ah
B:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if t != 0 {
		goto C
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b5&16 != 0 {
		i = 0
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a4 != 0 {
		i = a4
		goto k
	}
	m.StepsLeft = b - 1
	a5 = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = a5
	i = a5
k:
	u = ag + 16
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aq&8 != 0 {
		z = 97
		goto d
	}
	if aq&2 == 0 {
		goto p
	}
	L = 99
	if uint32(af) < 3 {
		z = L
		goto d
	}
	a6 = af + u
	e = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6-3) < uint32(e) {
		z = L
		goto d
	}
	j = a6 - 2 - e
	N = 0
	if base.B2i32(e&3 == N)|base.B2i32(j == N) == N {
		goto E
	}
	l = e
	n = j
	v = base.B2i32(j != N)
g:
	if v == 0 {
		goto q
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(58 == cb)|base.B2i32(uint32(n) < 4) == 0 {
		goto F
	}
	bf = l
	ax = n
G:
	if ax == 0 {
		goto q
	}
	q = bf
	r = ax
e:
	V = q
	bg = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 58 == cd {
		goto I
	}
	bh = 1
	bi = bg - bh
	if bi != 0 {
		V = V + bh
		bg = bi
		goto H
	}
q:
	w = 0
J:
	if w == 0 {
		z = L
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if ce == 47 {
		goto K
	}
L:
	e = w + 1
	goto D
M:
	t = 0
	goto f
w:
	m.StepsLeft = b - 1
	Fn660(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ == 0 {
		am = 1
		an = F
		ao = F
		ap = F
		goto o
	}
a:
	m.StepsLeft = b
	return
m:
	aY = 4
	if ab != aY {
		t = 0
		goto f
	}
	aZ = 9
	a0 = l0 + 96
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a1 == aZ {
		t = a0
		goto f
	}
	if a1 == 1 {
		goto M
	}
	am = aZ
	an = a0
	ao = aY
	ap = 15
	goto o
l:
	aL = 16
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = h + aL
	if H&3 == 0 {
		o = H
		goto h
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bN == 0 {
		goto N
	}
	I = h + 17
	if I&3 == 0 {
		o = I
		goto h
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bO == 0 {
		s = I
		goto i
	}
	J = h + 18
	if J&3 == 0 {
		o = J
		goto h
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bP == 0 {
		s = J
		goto i
	}
	K = h + 19
	if K&3 == 0 {
		o = K
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bQ == 0 {
		s = K
		goto i
	}
	ac = h + 20
	if ac&3 != 0 {
		s = ac
		goto i
	}
	o = ac
h:
	aN = o - 5
	aO = o - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	ad = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = ad
		goto O
	}
	aT = aQ
	ae = ad
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bR != 0 {
		aT = aV
		ae = ae + aU
		goto P
	}
	s = aV
i:
	aW = s - H
Q:
	if aM == aW {
		af = aM
		ag = h
		goto y
	}
	aj = G
	ak = 1
	al = aL
	goto n
x:
	aI = 1
	m.StepsLeft = b - 1
	aJ = Fn678(m, G, aI)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aJ != 0 {
		h = aJ
		goto l
	}
	aj = G
	ak = aI
	al = 16
	goto n
N:
	aW = 0
	goto Q
z:
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bT
	goto m
A:
	bY = *(*int32)(unsafe.Add(a, _consts[88]))
	bZ = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	a2 = Fn85(m, p, 8461762, bY, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if a2 == 0 {
		goto c
	}
	a3 = a2
	goto B
C:
	b2 = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	b3 = Fn84(m, t, 8398808, b2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = b3
	goto k
p:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(bq)
	m.StepsLeft = b - 1
	g = Fn3062(m, u, c+72, aq&1|8, bq, i)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if g == 0 {
		goto R
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if cp&2 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	cq = Fn3032(m, g, 6, 0, 1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	cu = Fn3023(m, g, 3)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, i)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	br = 0
	m.StepsLeft = b - 1
	Fn6150(m, br, 2, 8461297, br)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(z)
	goto p
U:
	bj = 8565104
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bk != 0 {
		goto V
	}
	bo = bj
W:
	aC = bo
	aD = 0
s:
	m.StepsLeft = b - 1
	ci = Fn6299(m, aD)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	ck = Fn6299(m, cj)
	a = m.M
	b = m.StepsLeft
	if ci-ck == 0 {
		z = L
		goto d
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn6150(m, bp, 2, 8425822, bp)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, i)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
E:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b7 == 58 {
		goto X
	}
	a7 = 1
	O = j - a7
	ar = 0
	P = e + a7
	if base.B2i32(P&3 == ar)|base.B2i32(O == ar) != 0 {
		l = P
		n = O
		v = base.B2i32(O != ar)
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if b8 == 58 {
		q = P
		r = O
		goto e
	}
	a8 = 2
	Q = j - a8
	as = 0
	R = e + a8
	if base.B2i32(R&3 == as)|base.B2i32(Q == as) != 0 {
		l = R
		n = Q
		v = base.B2i32(Q != as)
		goto g
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if b9 == 58 {
		q = R
		r = Q
		goto e
	}
	at = 3
	S = j - at
	au = 0
	T = e + at
	if base.B2i32(T&at == au)|base.B2i32(S == au) != 0 {
		l = T
		n = S
		v = base.B2i32(S != au)
		goto g
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ca == 58 {
		q = T
		r = S
		goto e
	}
	a9 = 4
	ba = j - a9
	l = e + a9
	n = ba
	v = base.B2i32(ba != 0)
	goto g
X:
	q = e
	r = j
	goto e
F:
	U = l
	av = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	bb = cc ^ 976894522
	bc = -2139062144
	if (16843008-bb|bb)&bc != bc {
		q = U
		r = av
		goto e
	}
	bd = 4
	be = U + bd
	aw = av - bd
	if 3 < uint32(aw) {
		U = be
		av = aw
		goto Y
	}
	bf = be
	ax = aw
	goto G
I:
	w = V
	goto J
K:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if cf == 47 {
		goto U
	}
	goto L
V:
	ay = ag + 17
	x = bj
	az = 6
	y = bk
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bl = 0
	if base.B2i32(aA == bl)|base.B2i32(az == bl) != 0 {
		aC = x
		aD = y
		goto s
	}
	if y != aA {
		goto aa
	}
ab:
	aB = 1
	bm = x + aB
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bn != 0 {
		ay = ay + aB
		x = bm
		az = az - aB
		y = bn
		goto Z
	}
	bo = bm
	goto W
aa:
	m.StepsLeft = b - 1
	cg = Fn6299(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ch = Fn6299(m, aA)
	a = m.M
	b = m.StepsLeft
	if cg != ch {
		aC = x
		aD = y
		goto s
	}
	goto ab
R:
	m.StepsLeft = b - 1
	Fn2954(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if cy == 99 {
		goto ac
	}
ad:
	k = -1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cB - 1 {
	case 0, 1, 2, 3, 4:
		goto ae
	case 5:
		goto t
	case 6:
		goto af
	case 7:
		goto ag
	case 8:
		goto ah
	default:
		d = k
	}
b:
	m.StepsLeft = b - 1
	c9 = Fn3023(m, g, 3)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2954(m, i)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aH = 0
	if base.B2i32(c9 == aH)&base.B2i32(aH <= d) == aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
S:
	m.StepsLeft = b - 1
	cs = Fn3032(m, g, 6, 2, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto r
	}
	goto T
ac:
	m.StepsLeft = b - 1
	cz = Fn3046(m, g, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto ad
u:
	d = 0
	goto b
ag:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	cY = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if cY == 0 {
		d = k
		goto b
	}
	m.StepsLeft = b - 1
	cZ = Fn4315(m, bB, c+56, 6)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		d = k
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	m.StepsLeft = b - 1
	aa = Fn3033(m, g, bC+16, c1)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if aa == -1 {
		E = k
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if bD == aa {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8495798, c+48)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	E = k
v:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if c5 == 0 {
		d = E
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		d = E
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4827(m, c7)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = E
	goto b
af:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if cJ == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	A = cL
	B = 0
	aF = cM
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		d = B
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if bw != 6 {
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 0
	Y = cO
am:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aG != 0 {
		goto an
	}
	C = B
ao:
	if f == 0 {
		D = C
		goto j
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cR&64 != 0 {
		D = C
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = cS - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		D = C
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	D = C
j:
	A = A + (cK<<1&8 ^ 24)
	B = D
	aF = aF - 1
	goto ak
t:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn3033(m, g, bt+16, bu)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if W == -1 {
		d = k
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	if bv == W {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8495798, c+16)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d = k
	goto b
ae:
	m.StepsLeft = b - 1
	Fn4563(m, p)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto t
ah:
	m.StepsLeft = b - 1
	cC = Fn3049(m, a3, g, -1, c+56)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		d = k
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 0 <= aE {
		goto aq
	}
	bs = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8424323, c)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = bs
	goto b
aq:
	d = aE
	goto b
ap:
	d = W
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8430349, c+32)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Z = -1
	if f == 0 {
		d = Z
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cV&64 != 0 {
		d = Z
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = cW - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		d = Z
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	d = Z
	goto b
al:
	if bw == 0 {
		D = B
		goto j
	}
	m.StepsLeft = b - 1
	bx = Fn4570(m, A)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f = bx
	Y = bx
	goto am
an:
	m.StepsLeft = b - 1
	cP = Fn3033(m, g, Y+16, aG)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cP != by {
		goto ar
	}
	C = B + aG
	goto ao
aj:
	E = aa
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, i, c, d, aO, z, aP, A, aQ, aR, L, N, O, aS, aT, B int32
	var aU, P, q, aV, Q, aW, aX, aY, R, aZ, a0, S, a1, a2, a3, T int32
	var U, V, j, a4, C, r, k, a5, a6, W, a7, a8, X, D, Y, a9 int32
	var Z, l, aa, ab, ac, ad, ae, af, ag, ah, ai, ba, aj, E, ak, al int32
	var F, bb, bc, am, s, bd, G, be, t, bf, bg, an, bh, ao, bi, ap int32
	var bj, bk, H, bl, u, bm, bn, aq, bo, ar, bp, as, bq, br, bs, v int32
	var at, bt, bu, bv, bw, bx, n, I, by, w, bz, bA, au, bB, av, bC int32
	var aw, bD, bE, ax, bF, ay, bG, bH, bI, az, bJ, bK, bL, x, aA, o int32
	var aB, bM, aC, bN, aD, bO, bP, aE, bQ, bR, bS, bT, bU, g, bV, aF int32
	var bW, aG, bX, aH, bY, aI, aJ, bZ, e, h, b0, p, b1, aK, b2, b3 int32
	var b4, b5, b6, f, J, b7, b8, b9, aL, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, K, cn, aM, y int32
	var co int64
	_, _, _, _, _ = b6, cb, cd, ch, cj
	aN = m.G0
	i = aN - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP != 0 {
		goto p
	}
	A = 536870912
q:
	if z&(A|2048) == 0 {
		goto k
	}
	if z&2048 != 0 {
		goto r
	}
	L = z
s:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = 0
	if N|base.B2i32(L&A == O) == O {
		goto t
	}
	B = N
u:
	if B == 0 {
		goto k
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aU&64 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = P - 48
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q == 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P-44)))
	if aX&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, q)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto w
	}
	S = R
x:
	if S&255 != 0 {
		x = B
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = i
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA != 0 {
		goto y
	}
z:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if bQ&8 != 0 {
		goto A
	}
B:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bT != 0 {
		e = l0
		h = l1
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bU == 0 {
		e = l0
		h = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = bV - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF == 0 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG == 26 {
		goto D
	}
	aI = g
	aJ = aG
E:
	if aJ&-1008 != 0 {
		e = l0
		h = l1
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, aI)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = l0
	h = l1
b:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if b0&32 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b3&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, p)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if b5&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = c
e:
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	if cm != 0 {
		goto H
	}
	y = h + 28
f:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 2 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bw != 0 {
		goto J
	}
	n = i
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if by&260 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if w == 0 {
		goto g
	}
	if w&1 != 0 {
		goto L
	}
	au = w
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bB == 1 {
		goto N
	}
	av = 11200352
O:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = au + bC<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bD == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn140(m, c, aw)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	if ax != 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ay = bF
Q:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[105]))
	if bH == c {
		goto R
	}
S:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if bK == 1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[103])) = l0
	x = n
	goto l
p:
	A = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn3148(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
		L = aR
		goto s
	}
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3150(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	B = aT
	goto u
v:
	m.StepsLeft = b - 1
	Fn4270(m, q)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	S = a0
	goto x
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 != 0 {
		goto V
	}
	T = 0
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	U = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(a4) < uint32(j) {
		goto X
	}
	if V&256 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + j*28
h:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(j) < uint32(aj) {
		goto Y
	}
Z:
	F = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if F&1 != 0 {
		goto aa
	}
	am = F
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	if s == 1718 {
		goto ac
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if bl&260 != 0 {
		v = s
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if u == 0 {
		v = s
		goto i
	}
	if u&1 != 0 {
		goto ad
	}
	aq = u
ae:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bo == 1 {
		goto af
	}
	ar = 11200352
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = aq + bp<<2
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if bq == 3 {
		v = s
		goto i
	}
	m.StepsLeft = b - 1
	Fn140(m, c, as)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[107]))
	v = bs
i:
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu | 131072
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = at
	h = bt
	goto b
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + a3
	goto W
X:
	if V&262144 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if a5&1 == 0 {
		goto ah
	}
ai:
	W = C << 4
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	X = a7 + a8
	if k == X {
		goto aj
	}
	l = c + W
	aa = 0
	ab = k - C
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l + (X-k)<<4
	ad = 40
	ae = l + ad
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ac+ad))) = af
	ag = 32
	co = *(*int64)(unsafe.Add(a, uint32(l+ag)))
	*(*int64)(unsafe.Add(a, uint32(ac+ag))) = co
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	ah = aa | af
	ai = ab + 1
	if ai != 0 {
		l = l - 16
		aa = ah
		ab = ai
		goto ak
	}
	if ah&65280 == 0 {
		goto m
	}
al:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba | 524288
m:
	goto h
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + k*28
	goto ai
aj:
	D = c + W + 41
	Y = k - C
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 != 0 {
		goto al
	}
	Z = Y + 1
	if Z != 0 {
		D = D - 16
		Y = Z
		goto am
	}
	goto m
Y:
	E = j<<4 + c + 56
	ak = j - aj
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	al = ak + 1
	if al != 0 {
		E = E + 16
		ak = al
		goto an
	}
	goto Z
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[108]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	am = bc
	goto ab
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if be&260 != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if t == 0 {
		goto j
	}
	if t&1 != 0 {
		goto ao
	}
	an = t
ap:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bh == 1 {
		goto aq
	}
	ao = 11200352
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = an + bi<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bj == 3 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn140(m, c, ap)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
j:
	y = bd | 1
	goto f
ao:
	bf = *(*int32)(unsafe.Add(a, _consts[108]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+t)))
	an = bg
	goto ap
aq:
	ao = 11200356
	goto ar
ad:
	bm = *(*int32)(unsafe.Add(a, _consts[108]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+u)))
	aq = bn
	goto ae
af:
	ar = 11200356
	goto ag
J:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + bx
	goto K
L:
	bz = *(*int32)(unsafe.Add(a, _consts[108]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+w)))
	au = bA
	goto M
N:
	av = 11200356
	goto O
P:
	ay = ax
	goto Q
R:
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	if bI != 0 {
		goto as
	}
	az = n
at:
	m.StepsLeft = b - 1
	Fn144(m, c, az)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto S
as:
	az = 0
	goto at
T:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto U
y:
	o = c + 48
	aB = aA
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if bM == 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
n:
	aE = aB - 1
	if aE != 0 {
		o = o + 16
		aB = aE
		goto au
	}
	goto z
A:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4546(m, g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = l0
	h = l1
	goto b
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bX&2 == 0 {
		e = l0
		h = l1
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = aH
	aJ = bY
	goto E
F:
	m.StepsLeft = b - 1
	Fn4270(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto d
G:
	b6 = 11295640
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, _consts[102])) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, _consts[110])) = b8
	*(*int32)(unsafe.Add(a, _consts[109])) = J
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = b9 - f
	if aL == 16384 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, _consts[111]))
	if 31 < uint32(cf) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, _consts[112]))
	if aL == cg {
		ch = 11296748
		ci = *(*int32)(unsafe.Add(a, _consts[113]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = ci
		*(*int32)(unsafe.Add(a, _consts[113])) = f
		cj = 11296752
		ck = *(*int32)(unsafe.Add(a, _consts[111]))
		*(*int32)(unsafe.Add(a, _consts[111])) = ck + 1
		goto e
	}
o:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto e
av:
	ca = *(*int32)(unsafe.Add(a, _consts[114]))
	if 31 < uint32(ca) {
		goto o
	}
	cb = 11296756
	cc = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cc
	*(*int32)(unsafe.Add(a, _consts[115])) = f
	cd = 11296760
	ce = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ce + 1
	goto e
H:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if cn == 149 {
		y = K
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = K
	aM = 11296016
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	y = aM
	goto f
}
func Fn3622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, x, Y, Z, f, aa, c, ab, ac, ad, ae, k, af, y, ag int32
	var z, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, l, as, at, au int32
	var av, n, o, aw, ax, p, A, ay, az, aA, aB, aC, aD, B, aE, aF int32
	var aG, C, aH, D, aI, aJ, aK, E, q, aL, r, aM, aN, d, F, aO int32
	var aP, aQ, aR, G, aS, aT, aU, H, aV, I, aW, J, aX, h, aY, aZ int32
	var K, s, a0, i, a1, a2, L, a3, N, a4, O, a5, a6, P, a7, a8 int32
	var t, a9, Q, ba, R, bb, bc, bd, be, bf, bg, bh, bi, e, u, bj int32
	var bk, bl, S, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, T, bC, bD, bE, v, bF, U, bG, V, bH, bI, bJ, bK int32
	var bL, bM, w, bN, W, bO, X, bP, bQ, bR, bS, bT int32
	_, _, _, _, _ = bi, bn, bp, bt, bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j&6 != 0 {
		goto n
	}
	if j != 8 {
		goto o
	}
	x = l0 + g
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Y != 0 {
		f = x
		goto c
	}
	m.StepsLeft = b - 1
	Fn3623(m, g, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = 11295328
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3621(m, f, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac != 0 {
		goto p
	}
	switch c + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ar != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+68))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if as != 62 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	if at != 1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[107]))
	if au != 1718 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ax
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if A&65280 == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
l:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bL&6 == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bN == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bO - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
f:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bR&1 != 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bS + 28
n:
	f = l0 + g
	goto c
o:
	if j != 1 {
		f = 0
		goto c
	}
	f = g
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bT
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ad&6 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if af == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	if uint32(c-1) <= 4294967293 {
		goto t
	}
u:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al&6 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+am)+8)) = 0
	goto e
t:
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto u
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = 2
	goto b
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 3
	goto b
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC != 0 {
		goto v
	}
	B = 0
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = aG + 3
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = aH & 776
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ != 1 {
		goto x
	}
	E = C
y:
	q = E << 4
	aL = *(*int32)(unsafe.Add(a, _consts[110]))
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(aL-r) < uint32(q) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = r + q
	d = r
	F = D | 1114112
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aO&16 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aQ = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	G = aQ
C:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aT != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if H == 0 {
		goto F
	}
	h = H
G:
	if h&1 != 0 {
		goto H
	}
	K = h
I:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, _consts[103])) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if a0&260 != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if i == 0 {
		goto h
	}
	if i&1 != 0 {
		goto J
	}
	L = i
K:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a3 == 1 {
		goto L
	}
	N = 11200352
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = L + a4<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a5 == 3 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn140(m, d, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	if P == 1718 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bf | 131072
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if bh&4 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = d
i:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	if bB == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if bC != 149 {
		goto P
	}
Q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bD&6 == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bF == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bG - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
j:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bJ&6 == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+8)) = 0
	goto e
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + aD
	goto w
x:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = aK + C
	goto y
z:
	m.StepsLeft = b - 1
	aM = Fn3126(m, q)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	F = D | 1376256
	goto A
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = aP
	goto C
D:
	m.StepsLeft = b - 1
	Fn3123(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	I = Fn4873(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if J != 0 {
		goto R
	}
S:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = aX
	goto G
R:
	base.MemoryFill(m, I, int32(0), J)
	goto S
H:
	aY = *(*int32)(unsafe.Add(a, _consts[108]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+h)))
	K = aZ
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[108]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+i)))
	L = a2
	goto K
L:
	N = 11200356
	goto M
N:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if a7&6 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a9 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ba - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
k:
	bd = *(*int32)(unsafe.Add(a, _consts[103]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b
	return be | 1
O:
	bi = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[109]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[102])) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, _consts[110])) = bk
	*(*int32)(unsafe.Add(a, _consts[109])) = u
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = bl - e
	if S == 16384 {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, _consts[111]))
	if 31 < uint32(br) {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, _consts[112]))
	if S == bs {
		bt = 11296748
		bu = *(*int32)(unsafe.Add(a, _consts[113]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
		*(*int32)(unsafe.Add(a, _consts[113])) = e
		bv = 11296752
		bw = *(*int32)(unsafe.Add(a, _consts[111]))
		*(*int32)(unsafe.Add(a, _consts[111])) = bw + 1
		goto i
	}
m:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto i
T:
	bm = *(*int32)(unsafe.Add(a, _consts[114]))
	if 31 < uint32(bm) {
		goto m
	}
	bn = 11296756
	bo = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	bp = 11296760
	bq = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = bq + 1
	goto i
P:
	*(*int32)(unsafe.Add(a, _consts[73])) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11296016
	goto Q
s:
	m.StepsLeft = b
	return l1 + 28
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, a0, d, af, ag, ah, ai, v, I, c, g, a1, a2, J, a3 int32
	var a4, aj, a5, a6, a7, a8, a9, ba, bb, bc, bd, ak, be, bf, bg, bh int32
	var bi, K, bj, al, bk, bl, L, bm, bn, bo, bp, am, bq, br, bs, bt int32
	var bu, bv, q, h, an, ao, ap, bw, aq, bx, ar, by, bz, l, bA, bB int32
	var bC, z, bD, as, at, bE, bF, n, bG, au, av, aw, bH, N, ax, bI int32
	var A, bJ, bK, w, ay, bL, bM, O, P, bN, az, bO, bP, aA, bQ, bR int32
	var x, bS, bT, aB, aC, bU, aD, Q, bV, bW, bX, bY, aE, B, bZ, b0 int32
	var aF, i, r, b1, b2, j, R, S, b3, C, aG, y, b4, T, U, aH int32
	var aI, s, D, b5, b6, aJ, t, b7, b8, b9, ca, cb, f, aK, cc, cd int32
	var V, W, ce, aL, X, aM, E, F, cf, aN, cg, ch, aO, Y, aP, Z int32
	var aa, ci, u, cj, ck, cl, aQ, cm, aR, cn, aS, aT, G, co, cp, ab int32
	var cq, ac, cr, o, aU, aV, aW, cs, ad, aX, ct, H, cu int32
	var p, aY, ae, aZ float64
	var cv, cw, cx int64
	_ = cc
	k = m.G0
	e = k + -64
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + a0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch af - 7 {
	case 0:
		aF = l0
		goto m
	default:
		v = l0
		I = af
	case 3:
		goto A
	}
B:
	switch I - 6 {
	case 0:
		goto C
	case 1:
		x = v
		goto n
	case 2:
		goto D
	default:
	}
	if I != 0 {
		x = v
		goto n
	}
	m.StepsLeft = b - 1
	Fn3165(m, l4)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	x = 11295328
n:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bS == 0 {
		goto E
	}
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aB == 10 {
		goto G
	}
	aD = x
	Q = aB
H:
	switch Q {
	case 0:
		aE = 8463158
		goto o
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	bY = Fn656(m, Q)
	a = m.M
	b = m.StepsLeft
	B = bY
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430584, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = l1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch b1 - 4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	m.StepsLeft = b - 1
	b8 = Fn3166(m, i, r, k+-16, l4)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	switch b8 - 4 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
p:
	o = 11295328
h:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aU&65280 == 0 {
		H = o
		goto q
	}
	if aU&255 == 10 {
		goto R
	}
	ad = o
S:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ct + 1
	H = ad
q:
	cx = *(*int64)(unsafe.Add(a, uint32(H)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(d))) = cx
	goto b
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = ag + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if ai == 7 {
		aF = ah
		goto m
	}
	v = ah
	I = ai
	goto B
T:
	m.StepsLeft = b - 1
	Fn3163(m, g, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
D:
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bA + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bB == 0 {
		goto U
	}
	z = l1
V:
	if l2 == 1 {
		goto W
	}
	at = z
X:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	m.StepsLeft = b - 1
	n = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, at, 0, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if n != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
d:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = bP - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
C:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	g = l1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch a1 {
	case 0:
		goto aa
	case 1, 2, 3, 5:
		goto ab
	case 4:
		goto ac
	case 6:
		goto ad
	default:
		goto T
	case 10:
		goto ae
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
s:
	m.StepsLeft = b - 1
	Fn3163(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
t:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = 0
	if h < ao {
		goto af
	}
	ap = h + 1
ag:
	if uint32(an) < uint32(ap) {
		goto ah
	}
	if h < 0 {
		goto ai
	}
	aq = h
aj:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+aq+16))))
	ar = bx<<2 + 11293552
ak:
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q
	h = q
	goto t
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	q = bv
	goto e
al:
	m.StepsLeft = b - 1
	bt = Fn4559(m, g, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	q = bt
	goto e
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	g = bs + 8
	goto Z
i:
	if L&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8507241, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bo&64 != 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bp - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
ab:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = bl
	goto i
aa:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bg&64 == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&64 != 0 {
		L = K
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		L = K
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
ad:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(a2)
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(J)+16)))
	if 57 < a3 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aj = 0
	m.StepsLeft = b - 1
	a5 = Fn4553(m, J+16, a4, k+-16, aj, 1, aj, k+-4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 4 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	if a7 != 1 {
		goto j
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 == 0 {
		goto aq
	}
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ba
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8575782, k+-32)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bd - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
j:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+48))
	h = bf
	goto t
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	goto ar
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
	goto ap
am:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	goto an
u:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if br != 5 {
		goto al
	}
	p = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		q = 0
		goto e
	}
	if base.F64_lt(p, float64(-2.147483648e+09))|base.F64_gt(p, float64(2.147483647e+09)) == 0 {
		q = base.I32_trunc_sat_f64_s(p)
		goto e
	}
	aY = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aY)), p)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto as
	}
	aZ = ae
at:
	q = base.I32_trunc_sat_f64_u(aZ)
	goto e
as:
	aZ = base.F64_add(base.F64_ceil(ae), aY)
	goto at
af:
	ap = ao - h
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8516489, k+-48)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = 11293488
	goto ak
ai:
	aq = h + an
	goto aj
U:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	z = 11295328
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bD == 1 {
		goto au
	}
	as = 0
av:
	at = z + as
	goto X
au:
	as = 16
	goto av
Y:
	if n != d {
		goto aw
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bK != 10 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay - 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	az = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if az&65280 == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
	goto d
aw:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if au&65280 == 0 {
		A = n
		goto v
	}
	if au&255 == 10 {
		goto ay
	}
	N = n
az:
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
	A = N
v:
	cv = *(*int64)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = cv
	goto d
ay:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = av + 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bH == 0 {
		A = aw
		goto v
	}
	N = aw
	goto az
ax:
	cw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(d))) = cw
	m.StepsLeft = b - 1
	Fn4869(m, w)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto F
G:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	Q = bU
	goto H
o:
	B = aE
	goto g
J:
	aE = 8477279
	goto o
I:
	B = 8481381
	goto g
K:
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	B = bX + 16
	goto g
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cj&4 != 0 {
		goto aA
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = aR + (cn|u)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == -1 {
		goto aC
	}
	G = aT + aR
	co = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if u == co {
		goto aD
	}
aE:
	aS = G + 12
	goto aB
f:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aK == 0 {
		goto aF
	}
	V = aK
aG:
	W = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(W+(ce|V)<<2)))
	if aL == -1 {
		goto w
	}
	X = aL + W
	aM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aM == f {
		Z = X
		goto x
	}
	E = X
	F = aM
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cf != V) != 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN != cg {
		goto y
	}
	m.StepsLeft = b - 1
	ch = Fn6380(m, F+16, f+16, aN)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		Z = E
		goto x
	}
y:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aO == -1 {
		goto w
	}
	Y = aO + W
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aP != f {
		E = Y
		F = aP
		goto aH
	}
	Z = Y
x:
	aa = Z
aI:
	if aa != 0 {
		o = aa
		goto h
	}
	m.StepsLeft = b - 1
	Fn3157(m, f)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto p
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	r = b7 + 8
	goto L
N:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < R {
		f = j
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R <= 47 {
		goto aJ
	}
aK:
	C = j + 16
	aG = k + -4
	y = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	T = base.B2i32(b4 == 45)
	U = int32(*(*int8)(unsafe.Add(a, uint32(C+T))))
	if base.B2i32(U == 48)&base.B2i32(2 <= uint32(S)) != 0 {
		t = y
		goto c
	}
	aH = S - T
	aI = 10
	if base.B2i32(aI < aH)|base.B2i32(aH == aI)&base.B2i32(51 <= U) != 0 {
		t = y
		goto c
	}
	s = U - 48
	D = T + 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = s
	if S == D {
		goto aM
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	aJ = (b6 - 48) & 255
	if 9 < uint32(aJ) {
		t = y
		goto c
	}
	s = s*10 + aJ
	D = D + 1
	goto aL
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = b2
	goto k
aJ:
	if R != 45 {
		f = j
		goto f
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((b3-58)&255) < 246 {
		f = j
		goto f
	}
	goto aK
aN:
	if t != 0 {
		goto k
	}
	f = j
	goto f
c:
	goto aN
aM:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b5 == 45 {
		goto aO
	}
	if s < 0 {
		t = y
		goto c
	}
aP:
	t = 1
	goto c
aO:
	if s-1 < 0 {
		t = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0 - s
	goto aP
P:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cb
	goto k
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+48))
	f = ca
	goto f
aF:
	m.StepsLeft = b - 1
	cc = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = cd
	goto aG
w:
	aa = 0
	goto aI
l:
	m.StepsLeft = b - 1
	Fn3155(m, ac)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto p
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(ck) <= uint32(u) {
		ac = u
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = cl + u<<4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if cm == 0 {
		ac = u
		goto l
	}
	o = aQ
	goto h
aQ:
	if ab != 0 {
		o = ab
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ac = cq
	goto l
z:
	goto aQ
aC:
	ab = 0
	goto z
aD:
	cp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cp == 0 {
		ab = G
		goto z
	}
	goto aE
R:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = aV + 8
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if cs == 0 {
		H = aW
		goto q
	}
	ad = aW
	goto S
}
func Fn3999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, o, C, D, p, E, c, aV, aW, R, S, aX, T, q, U, r int32
	var V, aY, s, W, X, aZ, a0, t, a1, a2, a3, Y, a4, Z, a5, aa int32
	var d, ab, ac, a6, ad, a7, a8, a9, ae, ba, bb, bc, bd, F, be, bf int32
	var bg, e, bh, G, bi, bj, af, bk, ag, i, bl, H, u, j, bm, bn int32
	var ah, bo, bp, ai, I, aj, bq, ak, k, al, am, an, ao, ap, aq, ar int32
	var as, at, br, bs, au, J, av, aw, K, bt, bu, ax, v, bv, L, bw int32
	var w, bx, by, ay, bz, az, bA, aA, bB, bC, N, bD, x, bE, bF, aB int32
	var bG, aC, bH, aD, bI, bJ, bK, y, bL, bM, g, O, bN, z, bO, bP int32
	var aE, bQ, aF, bR, aG, bS, bT, aH, bU, aI, bV, bW, bX, aJ, bY, bZ int32
	var aK, aL, l, b0, aM, b1, aN, b2, b3, aO, b4, b5, b6, P, A, aP int32
	var b7, n, b8, aQ, b9, ca, cb, cc, cd, f, Q, ce, cf, cg, aR, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, B, ct, cu, aS, aT int32
	var h int32
	var cv, cw int64
	_, _, _, _, _ = cd, ci, ck, co, cq
	aU = m.G0
	o = aU - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto o
	}
	t = 0
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a3&16 != 0 {
		goto q
	}
	Y = 216
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+Y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if t != 0 {
		goto s
	}
	aa = 7
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aa
	if t != 0 {
		goto u
	}
	d = 10215564
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if a5&64 != 0 {
		goto w
	}
	ab = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ab
	ac = C & 134217728
	if ac == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a6 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a9) < 2 {
		goto z
	}
	m.StepsLeft = b - 1
	ae = Fn4433(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ae
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bb&64 != 0 {
		F = ae
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc - 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = bd
i:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4471(m, F, be, 303)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4323(m, p)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bh == 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = l0
	if D != 0 {
		goto B
	}
	g = o
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if bN&260 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if z == 0 {
		goto c
	}
	if z&1 != 0 {
		goto D
	}
	aE = z
E:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bQ == 1 {
		goto F
	}
	aF = 11200352
G:
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aE + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bS == 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn140(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
c:
	aH = *(*int32)(unsafe.Add(a, _consts[104]))
	if aH != 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aI = bU
I:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[105]))
	if bW == l0 {
		goto J
	}
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[103])) = bZ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 0 {
		goto L
	}
M:
	if ac != 0 {
		goto N
	}
O:
	if g != o {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4547(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
j:
	P = 1
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	if A == 0 {
		h = P
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aP == 0 {
		h = P
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if C&131072|base.B2i32(b7 == 1) != 0 {
		h = P
		goto b
	}
	if C&2097152 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ == 0 {
		goto P
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ca&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
d:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cc&4 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = l0
e:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	if ct != 0 {
		goto R
	}
	h = B + 28 | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return h
o:
	m.StepsLeft = b - 1
	c = Fn4409(m, E)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4415(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = l0 + 48
	S = 4
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = R
	U = T
	r = aX + T<<(uint(S)%32)
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int64)(unsafe.Add(a, uint32(q)))
	V = 8
	aY = *(*int32)(unsafe.Add(a, uint32(q+V)))
	*(*int32)(unsafe.Add(a, uint32(r+V))) = aY
	*(*int64)(unsafe.Add(a, uint32(r))) = cv
	s = U + 1
	W = 16
	X = q + W
	if X != R+E<<(uint(S)%32) {
		q = X
		U = s
		r = r + W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0 - aZ + s
	t = c
	goto p
a:
	m.StepsLeft = b
	return 0
q:
	Y = 220
	goto r
s:
	aa = 775
	goto t
u:
	d = t
	goto v
w:
	ab = 6
	goto x
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a8
	goto h
z:
	F = d
	goto i
A:
	G = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if G&1 != 0 {
		goto T
	}
	af = G
U:
	if af == 0 {
		goto V
	}
W:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bl) < uint32(i) {
		goto X
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bs&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + i*28
k:
	au = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(i) < uint32(au) {
		goto Y
	}
Z:
	K = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if K&1 != 0 {
		goto aa
	}
	ax = K
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ax
	*(*int32)(unsafe.Add(a, _consts[103])) = l0
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	if v == 1718 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if bD&260 != 0 {
		y = v
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if x == 0 {
		y = v
		goto f
	}
	if x&1 != 0 {
		goto ad
	}
	aB = x
ae:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bG == 1 {
		goto af
	}
	aC = 11200352
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bH<<2
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bI == 3 {
		y = v
		goto f
	}
	m.StepsLeft = b - 1
	Fn140(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[107]))
	y = bK
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bL | 131072
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto j
T:
	bi = *(*int32)(unsafe.Add(a, _consts[108]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+G)))
	af = bj
	goto U
V:
	m.StepsLeft = b - 1
	Fn3183(m, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto W
X:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if bm&1 == 0 {
		goto ah
	}
ai:
	ah = H << 4
	bo = *(*int32)(unsafe.Add(a, uint32(u)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+60))
	ai = bo + bp
	if j == ai {
		goto aj
	}
	k = l0 + ah
	al = 0
	am = j - H
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = k + (ai-j)<<4
	ao = 40
	ap = k + ao
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = aq
	ar = 32
	cw = *(*int64)(unsafe.Add(a, uint32(k+ar)))
	*(*int64)(unsafe.Add(a, uint32(an+ar))) = cw
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	as = al | aq
	at = am + 1
	if at != 0 {
		k = k - 16
		al = as
		am = at
		goto ak
	}
	if as&65280 == 0 {
		goto l
	}
al:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = br | 524288
l:
	goto k
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + j*28
	goto ai
aj:
	I = l0 + ah + 41
	aj = j - H
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bq != 0 {
		goto al
	}
	ak = aj + 1
	if ak != 0 {
		I = I - 16
		aj = ak
		goto am
	}
	goto l
Y:
	J = i<<4 + l0 + 56
	av = i - au
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	aw = av + 1
	if aw != 0 {
		J = J + 16
		av = aw
		goto an
	}
	goto Z
aa:
	bt = *(*int32)(unsafe.Add(a, _consts[108]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+K)))
	ax = bu
	goto ab
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bw&260 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if w == 0 {
		goto g
	}
	if w&1 != 0 {
		goto ao
	}
	ay = w
ap:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bz == 1 {
		goto aq
	}
	az = 11200352
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bA<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bB == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn140(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
g:
	h = bv | 1
	goto b
ao:
	bx = *(*int32)(unsafe.Add(a, _consts[108]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+w)))
	ay = by
	goto ap
aq:
	az = 11200356
	goto ar
ad:
	bE = *(*int32)(unsafe.Add(a, _consts[108]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+x)))
	aB = bF
	goto ae
af:
	aC = 11200356
	goto ag
B:
	g = D
	goto C
D:
	bO = *(*int32)(unsafe.Add(a, _consts[108]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+z)))
	aE = bP
	goto E
F:
	aF = 11200356
	goto G
H:
	aI = aH
	goto I
J:
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	if bX != 0 {
		goto as
	}
	aJ = g
at:
	m.StepsLeft = b - 1
	Fn144(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto K
as:
	aJ = 0
	goto at
L:
	aL = aK
	l = l0 + 48
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if b0 == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
m:
	aO = aL - 1
	if aO != 0 {
		aL = aO
		l = l + 16
		goto au
	}
	goto M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3188(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4270(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
Q:
	cd = 11295640
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, _consts[102])) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, _consts[110])) = cf
	*(*int32)(unsafe.Add(a, _consts[109])) = Q
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = cg - f
	if aR == 16384 {
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, _consts[111]))
	if 31 < uint32(cm) {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, _consts[112]))
	if aR == cn {
		co = 11296748
		cp = *(*int32)(unsafe.Add(a, _consts[113]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = cp
		*(*int32)(unsafe.Add(a, _consts[113])) = f
		cq = 11296752
		cr = *(*int32)(unsafe.Add(a, _consts[111]))
		*(*int32)(unsafe.Add(a, _consts[111])) = cr + 1
		goto e
	}
n:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto e
av:
	ch = *(*int32)(unsafe.Add(a, _consts[114]))
	if 31 < uint32(ch) {
		goto n
	}
	ci = 11296756
	cj = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cj
	*(*int32)(unsafe.Add(a, _consts[115])) = f
	ck = 11296760
	cl = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = cl + 1
	goto e
R:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if cu != 149 {
		goto aw
	}
	aT = B
ax:
	h = aT | 1
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[73])) = B
	aS = 11296016
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	aT = aS
	goto ax
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, f, a0, a1, R, S, a2, a3, p, a4, a5, T, a6, a7, q, a8 int32
	var U, a9, V, ba, bb, bc, bd, d, h, W, r, be, bf, s, X, bg int32
	var bh, g, Y, bi, bj, Z, bk, bl, t, bm, aa, bn, ab, bo, bp, e int32
	var bq, ac, ad, u, v, w, x, br, bs, ae, af, y, bt, ag, i, bu int32
	var bv, ah, bw, bx, z, by, ai, bz, aj, bA, bB, bC, ak, bD, al, am int32
	var bE, bF, j, an, bG, bH, A, B, bI, ao, C, ap, k, l, bJ, aq int32
	var bK, bL, ar, D, as, E, F, c, bM, at, au, bN, bO, bP, av, aw int32
	var ax, ay, az, bQ, bR, bS, aA, bT, bU, G, bV, aB, bW, aC, bX, bY int32
	var aD, bZ, b0, b1, aE, b2, b3, H, b4, aF, b5, aG, b6, b7, I, aH int32
	var b8, b9, ca, cb, cc, cd, ce, cf, J, cg, ch, ci, cj, ck, aI, cl int32
	var cm, K, cn, aJ, co, aK, cp, cq, cr, aL, cs, ct, L, cu, aM, cv int32
	var aN, cw, cx, cy, cz, cA, cB, cC, aO, cD, cE, N, cF, aP, cG, aQ int32
	var cH, cI, cJ, cK, cL, aR, cM, cN, O, cO, aS, cP, aT, cQ, cR, n int32
	var cS, cT, o, aU, aV, aW, cU, cV, cW, cX, P, cY, aX, cZ, aY, c0 int32
	var c1, c2, Q int32
	_ = bG
	aZ = m.G0
	f = aZ - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(a0+a1)))
	if R == 0 {
		goto q
	}
	d = R
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if W&6 != 0 {
		goto s
	}
	s = l0 + h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if X != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3623(m, h, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	g = 11295328
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y != 6 {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bq != 5 {
		goto g
	}
	ac = e + 16
	ad = 8417823
	if ac == ad {
		goto v
	}
	u = ac
	v = ad
	w = 5
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto x
	}
	x = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[96]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[96]))))
	if ae == af {
		u = u + x
		v = v + x
		w = w - x
		goto w
	}
	y = ae - af
h:
	if y != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + bt
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = i
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bu&64 != 0 {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bv + 1
	ah = 262
z:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bw&6 == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if by == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bz - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
e:
	Q = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return Q
a:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = c2
	goto i
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	p = Fn3121(m, a2, a3, 512)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if p == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bc+bd))) = p
	d = p
	goto r
b:
	m.StepsLeft = b
	return 0
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = T
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a6&6 == T {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if a8 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
s:
	if W == 2 {
		goto B
	}
	r = l0 + h
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if be != 10 {
		g = r
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	g = bf + 8
	goto c
B:
	g = l0 + h
	goto c
t:
	if X != 10 {
		g = s
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	g = bg + 8
	goto c
u:
	m.StepsLeft = b - 1
	Fn3136(m, Y)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = Z
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bk&6 == Z {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if bm == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bn - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	goto a
g:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bC&1 == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if ak == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, _consts[108]))
	al = *(*int32)(unsafe.Add(a, uint32(bD+ak)))
	if al != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bE = Fn700(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	j = bE
k:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an == 0 {
		goto E
	}
	A = an
F:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(B+(bI|A)<<2)))
	if ao == -1 {
		goto l
	}
	C = ao + B
	ap = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ap == e {
		E = C
		goto m
	}
	k = C
	l = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bJ != A) != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq != bK {
		goto n
	}
	m.StepsLeft = b - 1
	bL = Fn6380(m, l+16, e+16, aq)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		E = k
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ar == -1 {
		goto l
	}
	D = ar + B
	as = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if as != e {
		k = D
		l = as
		goto G
	}
	E = D
m:
	F = E
H:
	if F != 0 {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8526032, f)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cL)+8)) = aR
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cM&6 == aR {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cN
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cO == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	cP = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cP - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4546(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	goto a
v:
	y = 0
	goto h
x:
	y = 0
	goto h
y:
	ah = 6
	goto z
j:
	j = d + 132
	goto k
C:
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am != 0 {
		j = am
		goto k
	}
	goto D
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aU&65280 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aV&15 != 8 {
		goto J
	}
	aW = 0
K:
	if aW == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4551(m, o)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
p:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cW&6 == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if cY == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	Fn4546(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
f:
	Q = l1 + 28
	goto i
E:
	m.StepsLeft = b - 1
	bG = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = bH
	goto F
l:
	F = 0
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&1 != 0 {
		goto M
	}
	if au&4 != 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bP = Fn4321(m, bO, at)
	a = m.M
	b = m.StepsLeft
	av = bP
O:
	aw = av
P:
	if aw == 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aD&2 != 0 {
		goto R
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = 0
	if base.B2i32(I&2048 == aH)|I&16 == aH {
		goto S
	}
	J = aD
T:
	if J&268435456 == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(cg == 0)|J&4096 != 0 {
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ch != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	ci = Fn703(m, d)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if ci != -1 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ck)+8)) = aI
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cl&6 == aI {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cn == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = co - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4546(m, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	goto a
M:
	av = 1
	goto O
N:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = base.B2i32(bN == at)
	goto P
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax&4 != 0 {
		goto U
	}
	ay = 8503326
V:
	if ax&1 != 0 {
		goto W
	}
	az = ay
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bQ
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = az
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8525898, f+32)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bS)+8)) = aA
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bT&6 == aA {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bV == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4546(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto a
U:
	ay = 8480352
	goto V
W:
	az = 8518399
	goto X
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bZ
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8391765, f+16)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b1)+8)) = aE
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b2&6 == aE {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if b4 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4546(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	goto a
d:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cy != 11 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cA = Fn702(m, c, e, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if cA == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cC)+8)) = aO
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cD&6 == aO {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cF == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	cG = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cG - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4546(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	goto a
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cr)+8)) = aL
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cs&6 == aL {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cu == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4546(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto a
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if b9 == 2 {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	Fn3151(m, c, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc == 2 {
		goto ab
	}
ac:
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	if ce != 0 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = cf
	goto T
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I | 16
	goto aa
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd & -17
	goto ac
J:
	aW = aV & 128
	goto K
L:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cU + 1
	goto p
}
func Fn4064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aW, f, aX, d, aY, aZ, Q, a0, a1, p, a2, R, a3, S, a4, a5 int32
	var h, T, q, a6, a7, r, U, a8, a9, g, V, ba, bb, W, bc, bd int32
	var s, be, X, bf, Y, bg, bh, e, bi, Z, aa, t, u, v, w, bj int32
	var bk, ab, ac, x, bl, ad, i, bm, bn, ae, bo, bp, y, bq, af, br int32
	var ag, bs, bt, bu, ah, bv, ai, aj, bw, bx, j, ak, by, bz, z, A int32
	var bA, al, B, am, k, l, bB, an, bC, bD, ao, C, ap, D, E, c int32
	var bE, aq, ar, bF, bG, bH, as, at, au, av, aw, bI, bJ, bK, ax, bL int32
	var bM, F, bN, ay, bO, az, bP, bQ, aA, bR, bS, bT, aB, bU, bV, G int32
	var bW, aC, bX, aD, bY, bZ, H, aE, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var I, b8, b9, ca, cb, cc, aF, cd, ce, J, cf, aG, cg, aH, ch, ci int32
	var cj, aI, ck, cl, K, cm, aJ, cn, aK, co, cp, cq, cr, cs, ct, cu int32
	var aL, cv, cw, L, cx, aM, cy, aN, cz, cA, cB, cC, cD, aO, cE, cF int32
	var N, cG, aP, cH, aQ, cI, cJ, n, cK, cL, o, aR, aS, aT, cM, cN int32
	var cO, cP, O, cQ, aU, cR, aV, cS, cT, cU, P int32
	_ = by
	aW = m.G0
	f = aW - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3118(m, 0, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if d == 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 != 0 {
		goto r
	}
	r = l0 + h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if U != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3623(m, h, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	g = 11295328
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if V != 6 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bi != 5 {
		goto g
	}
	Z = e + 16
	aa = 8417823
	if Z == aa {
		goto u
	}
	t = Z
	u = aa
	v = 5
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto w
	}
	w = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[96]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[96]))))
	if ab == ac {
		t = t + w
		u = u + w
		v = v - w
		goto v
	}
	x = ab - ac
h:
	if x != 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + bl
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bm&64 != 0 {
		goto x
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
	ae = 262
y:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ae
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bo&6 == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bq == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = br - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4546(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
e:
	P = l1 + 28
i:
	m.G0 = f + 48
	m.StepsLeft = b
	return P
a:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = cU
	goto i
b:
	m.StepsLeft = b
	return 0
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = Q
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == Q {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if a2 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto a
r:
	if T == 2 {
		goto z
	}
	q = l0 + h
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a6 != 10 {
		g = q
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	g = a7 + 8
	goto c
z:
	g = l0 + h
	goto c
s:
	if U != 10 {
		g = r
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	g = a8 + 8
	goto c
t:
	m.StepsLeft = b - 1
	Fn3136(m, V)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = W
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bc&6 == W {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if be == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto a
g:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bu&1 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if ah == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, _consts[108]))
	ai = *(*int32)(unsafe.Add(a, uint32(bv+ah)))
	if ai != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	bw = Fn700(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	j = bw
k:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak == 0 {
		goto C
	}
	z = ak
D:
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = *(*int32)(unsafe.Add(a, uint32(A+(bA|z)<<2)))
	if al == -1 {
		goto l
	}
	B = al + A
	am = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if am == e {
		D = B
		goto m
	}
	k = B
	l = am
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bB != z) != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if an != bC {
		goto n
	}
	m.StepsLeft = b - 1
	bD = Fn6380(m, l+16, e+16, an)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		D = k
		goto m
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ao == -1 {
		goto l
	}
	C = ao + A
	ap = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ap != e {
		k = C
		l = ap
		goto E
	}
	D = C
m:
	E = D
F:
	if E != 0 {
		goto G
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8526032, f)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cD)+8)) = aO
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cE&6 == aO {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cG == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cH - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4546(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	goto a
u:
	x = 0
	goto h
w:
	x = 0
	goto h
x:
	ae = 6
	goto y
j:
	j = d + 132
	goto k
A:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		j = aj
		goto k
	}
	goto B
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + cL
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if aR&65280 == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aS&15 != 8 {
		goto H
	}
	aT = 0
I:
	if aT == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4551(m, o)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
p:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cO&6 == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cQ == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cR - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4546(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
f:
	P = l1 + 28
	goto i
C:
	m.StepsLeft = b - 1
	by = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = bz
	goto D
l:
	E = 0
	goto F
G:
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&1 != 0 {
		goto K
	}
	if ar&4 != 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn4321(m, bG, aq)
	a = m.M
	b = m.StepsLeft
	as = bH
M:
	at = as
N:
	if at == 0 {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aA&2 != 0 {
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = 0
	if base.B2i32(H&2048 == aE)|H&16 == aE {
		goto Q
	}
	I = aA
R:
	if I&268435456 == 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(b8 == 0)|I&4096 != 0 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b9 != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	ca = Fn703(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca != -1 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cc)+8)) = aF
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cd&6 == aF {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if cf == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cg - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4546(m, ch)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	goto a
K:
	as = 1
	goto M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = base.B2i32(bF == aq)
	goto N
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au&4 != 0 {
		goto S
	}
	av = 8503326
T:
	if au&1 != 0 {
		goto U
	}
	aw = av
V:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aw
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8525898, f+32)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+8)) = ax
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bL&6 == ax {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bN == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bO - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn4546(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto a
S:
	av = 8480352
	goto T
U:
	aw = 8518399
	goto V
P:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bR
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8391765, f+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bT)+8)) = aB
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bU&6 == aB {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bW == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bX - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4546(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto a
d:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cq != 11 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cs = Fn702(m, c, e, cr)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if cs == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cu)+8)) = aL
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cv&6 == aL {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cx == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	cy = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4546(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	goto a
W:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cj)+8)) = aI
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ck&6 == aI {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cm == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn4546(m, co)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto a
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b1 == 2 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn3151(m, c, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if b4 == 2 {
		goto Z
	}
aa:
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b6 != 0 {
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = b7
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H | 16
	goto Y
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5 & -17
	goto aa
H:
	aT = aS & 128
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cM + 1
	goto p
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, c, y, e, i, ah, n, o, p, ai, z, A, B, aj, f int32
	var ak, al, am, an, ao, C, D, E, g, q, F, ap, aq, G, r, j int32
	var k, ar, as, H, I, at, J, K, h, L, au, av, aw, ax, N, s int32
	var ay, O, az, aA, P, aB, aC, aD, aE, aF, aG, aH, aI, aJ, Q, aK int32
	var aL, aM, aN, R, aO, aP, t, aQ, aR, S, aS, aT, T, aU, U, V int32
	var aV, W, aW, X, u, v, Y, Z, aX, aY, w, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var x, aa, bk, ab, bl, bm int32
	var l, bn, bo, ac, bp, ad, ae, af, bq, br, bs int64
	_, _, _, _, _, _ = ai, aQ, aS, aX, aZ, a0
	d = 0
	l = 0
	ag = m.G0
	c = ag - 112
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	if y != 0 {
		goto n
	}
	e = l0 & 30719
	i = l0 & 4437
	if i == 0 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if o != 0 {
		goto p
	}
	if n&1 == 0 {
		j = d
		k = d
		goto e
	}
h:
	m.StepsLeft = b - 1
	f = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if al&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if an&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	E = D + 1
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(g) < uint32(E) {
		goto u
	}
	G = C
	r = D
v:
	*(*int32)(unsafe.Add(a, uint32(G+r<<2))) = f
	*(*int32)(unsafe.Add(a, _consts[118])) = E
	if i == 0 {
		goto c
	}
	j = r
	k = g
e:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ar == 1 {
		goto w
	}
x:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = H
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if I == H {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[122]))
	if at == 2 {
		goto i
	}
	if i == 0 {
		goto b
	}
	J = 11295648
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == K {
		s = K
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L != 0 {
		goto z
	}
A:
	J = h + 32
	goto y
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, _consts[116])) = y + 1
	goto c
o:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ah != 0 {
		goto h
	}
	j = d
	k = d
	goto e
p:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = p
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(p)
	ai = 11295832
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = p
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Fn4361(m, o, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = B
	*(*int32)(unsafe.Add(a, _consts[120])) = A
	*(*int32)(unsafe.Add(a, _consts[118])) = o
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[123])) = z
	if n&1 != 0 {
		goto h
	}
	j = z
	k = A
	goto e
a:
	m.StepsLeft = b
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am + 1
	goto r
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
	goto t
u:
	if g != 0 {
		goto B
	}
	q = 2
C:
	m.StepsLeft = b - 1
	F = Fn4874(m, C, q<<2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = q
	*(*int32)(unsafe.Add(a, _consts[119])) = F
	aq = *(*int32)(unsafe.Add(a, _consts[118]))
	G = F
	r = aq
	goto v
B:
	q = int32(uint32(g)>>1) + g
	goto C
w:
	m.StepsLeft = b - 1
	Fn4547(m, 11295600)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
b:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if aD == 1 {
		goto D
	}
E:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, _consts[123]))
	if aG&e == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, _consts[126]))
	if aH == 0 {
		goto F
	}
k:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	if e != 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[103]))
	if x == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aa == 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bk == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+24)))
	if bl != 73 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bm == 1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[127])) = 255
	goto c
i:
	if i == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if az&1 == 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if aA&1 == 0 {
		goto b
	}
	P = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	m.StepsLeft = b - 1
	Fn483(m, 11295600, P, aB<<1&2, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn493(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	if s == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	goto b
G:
	av = *(*int32)(unsafe.Add(a, _consts[73]))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+24)))
	if ax == 149 {
		goto H
	}
	N = 0
I:
	s = N
	goto j
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if au != 1 {
		goto G
	}
	goto A
H:
	N = av
	goto I
D:
	m.StepsLeft = b - 1
	Fn148(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
F:
	if base.I32_popcnt(e) != 1 {
		goto l
	}
	Q = base.I32_ctz(e)
	if base.B2i32(7 < uint32(Q))|base.B2i32(int32(1)<<(uint(Q)%32)&245 == 0) != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aM&64 == 0 {
		goto J
	}
	R = 6
K:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = R
	if l1 == 0 {
		t = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aO&64 != 0 {
		t = 6
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
	t = 262
m:
	aQ = 11295848
	aR = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aR
	bn = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	S = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if S != 1 {
		goto L
	}
	aS = 11294904
	aT = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != 0 {
		goto M
	}
	U = d
	ac = l
N:
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	if V != 0 {
		goto O
	}
	W = d
	ad = l
P:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(aW)
	X = aT
	u = V
	v = T
	Y = U
	Z = W
	ae = ac
	af = ad
Q:
	aX = 11296580
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(w)
	aZ = 11296584
	bq = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[118])) = 0
	a0 = 11296592
	a1 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	m.StepsLeft = b - 1
	a2 = Fn3104(m, w, c+16, c+32, 4, c+48)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(aY)
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[118])) = br
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[119])) = a4
	if a2 == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a9 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	if S != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn4547(m, c+80)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c - -64)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if bh == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN + 1
	R = 262
	goto K
L:
	X = 0
	u = j
	v = k
	Y = d
	Z = d
	ae = l
	af = l
	goto Q
M:
	bo = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
	*(*int64)(unsafe.Add(a, _consts[133])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[137]))
	U = aU
	ac = bo
	goto N
O:
	bp = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[139])) = 0
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[140]))
	W = aV
	ad = bp
	goto P
R:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	switch a5 {
	case 0:
		goto g
	default:
	case 2:
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto g
V:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto W
S:
	*(*int32)(unsafe.Add(a, _consts[132])) = X
	if v != 0 {
		goto X
	}
Y:
	if u != 0 {
		goto Z
	}
aa:
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(be)
	goto T
X:
	m.StepsLeft = b - 1
	Fn412(m, 11294888)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[135])) = ae
	*(*int32)(unsafe.Add(a, _consts[133])) = v
	*(*int32)(unsafe.Add(a, _consts[137])) = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn412(m, 11295180)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[138])) = af
	*(*int32)(unsafe.Add(a, _consts[134])) = u
	*(*int32)(unsafe.Add(a, _consts[140])) = Z
	goto aa
U:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, _consts[125])) = bi
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[130])) = bs
	goto f
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, V, L, W, aS, X, k, aT, aU, Y, aV, aW, aX, aY, aZ int32
	var Z, a0, a1, E, a2, aa, a3, y, F, g, a4, ab, ac, a5, N, a6 int32
	var v, a7, a8, a9, ba, bb, ad, bc, bd, ae, be, af, bf, bg, ag, bh int32
	var O, c, d, G, e, f, w, bi, bj, p, bk, ah, bl, ai, bm, aj int32
	var bn, ak, al, bo, bp, am, an, bq, z, br, bs, q, bt, ao, bu, ap int32
	var bv, aq, bw, ar, as, bx, by, at, au, bz, P, Q, av, bA, aw, bB int32
	var bC, bD, ax, bE, ay, bF, r, bG, bH, s, bI, az, bJ, aA, bK, aB int32
	var bL, aC, aD, bM, bN, aE, bO, A, bP, bQ, x, bR, bS, aF, aG, bT int32
	var bU, B, aH, bV, bW, aI, bX, i, bY, aJ, bZ, t, b0, aK, b1, aL int32
	var b2, aM, b3, aN, aO, b4, h, j, l, n, b5, aP, b6, H, I, R int32
	var S, J, K, b7, b8, aQ, b9, o, C, T, ca, cb, aR, cc, u int32
	D = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch U - 6 {
	case 0:
		goto z
	default:
		X = U
		k = l1
	case 4:
		goto A
	}
B:
	if X != 8 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if Y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aV = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto f
	}
j:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return u
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(-25-z) < uint32(w) {
		goto E
	}
	r = w + z
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0 == G {
		goto F
	}
	m.StepsLeft = b - 1
	i = Fn4873(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	if w != 0 {
		goto G
	}
H:
	if l0 != l1 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bZ == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL == 26 {
		goto J
	}
	aN = t
	aO = aL
K:
	if aO&-1008 != 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b5 | Q&bG&512
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aP = h + 16
	if z != 0 {
		goto L
	}
M:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+r))) = uint8(b6)
	H = j
	I = l
	R = n
q:
	if R == 0 {
		o = H
		C = I
		goto g
	}
	J = H
	K = I
N:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7&64 != 0 {
		o = J
		C = K
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		o = J
		C = K
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = J
	C = K
g:
	if C == 0 {
		goto j
	}
	T = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ca&64 != 0 {
		u = T
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = cb - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		u = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	u = T
	goto b
m:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch a4 - 6 {
	case 0:
		N = l2
		goto r
	default:
		v = l2
	case 4:
		goto O
	}
P:
	if F != 0 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a9 != 8 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if ad == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bc = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, y, v)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto j
	}
t:
	m.StepsLeft = b - 1
	ae = Fn4567(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		goto Q
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bg - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
u:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
R:
	y = k
	F = aa
	g = E
	goto m
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = l1
	F = D
	g = a3
	goto m
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = V + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if W != 6 {
		X = W
		k = L
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	y = L
	F = D
	g = aS
	goto m
f:
	m.StepsLeft = b - 1
	E = Fn4567(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if E == 0 {
		goto S
	}
	aa = 1
	if base.B2i32(l0 != k)|base.B2i32(l2 != k) != 0 {
		goto R
	}
	O = l2
	c = E
	d = E
	G = l2
	e = D
	f = aa
	goto l
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 8 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	if Z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto j
	}
	goto f
a:
	m.StepsLeft = b
	return 0
S:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	c = a6
	d = g
	G = y
	e = D
	f = F
	goto l
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = ab + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if a5 != 6 {
		v = ac
		goto P
	}
	N = ac
	goto r
Q:
	af = 1
	O = v
	c = ae
	d = g
	G = y
	e = af
	f = af
	goto l
n:
	S = 0
	if f == S {
		u = S
		goto b
	}
	J = c
	K = S
	goto N
C:
	if l0 == O {
		goto T
	}
U:
	if l0 != l1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bj == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bk - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 26 {
		goto W
	}
	ak = p
	al = ai
X:
	if al&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = bp & 64
	if e != 0 {
		goto Y
	}
	if am != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto n
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4546(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if bm&2 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = bn
	goto X
Y:
	if am != 0 {
		goto aa
	}
	an = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	goto n
aa:
	an = 6
	goto ab
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto n
D:
	if l0 == G {
		goto ac
	}
ad:
	if l0 != l1 {
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bs == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = bt - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao == 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ap == 26 {
		goto af
	}
	ar = q
	as = ap
ag:
	if as&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, ar)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = by & 64
	if at != 0 {
		goto ah
	}
	au = 262
ai:
	if f != 0 {
		P = au
		goto v
	}
	if at != 0 {
		P = 6
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
	P = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	o = c
	C = e
	goto g
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4546(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bv&2 == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = aq
	as = bw
	goto ag
ah:
	au = 6
	goto ai
E:
	av = 0
	if f&base.B2i32(Q&64 == av) == av {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	if e == 0 {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bC&64 != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
o:
	ay = 0
	m.StepsLeft = b - 1
	Fn4371(m, ay, 8396508, ay)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
h:
	h = B
	j = B
	l = 0
	n = aH
	goto c
F:
	if f != 0 {
		goto aj
	}
	aE = Q
ak:
	if aE&64 != 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	A = Fn4877(m, d, 1, r, 24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bQ & -513
	B = A
y:
	aH = 0
	if c != d {
		h = B
		j = c
		l = e
		n = aH
		goto c
	}
	if e == 0 {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = b - 1
	x = Fn4873(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = bS + 1
	if aF != 0 {
		goto al
	}
am:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bT&64 != 0 {
		B = x
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU - 1
	B = x
	goto y
aj:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bH == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	az = bI - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az == 0 {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aA == 26 {
		goto ao
	}
	aC = s
	aD = aA
ap:
	if aD&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4530(m, aC)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = bN
	goto ak
an:
	m.StepsLeft = b - 1
	Fn4546(m, s)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if bK&2 == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = aB
	aD = bL
	goto ap
al:
	aG = 16
	base.MemoryCopy(m, x+aG, d+aG, aF)
	goto am
G:
	aJ = 16
	base.MemoryCopy(m, i+aJ, d+aJ, w)
	goto H
I:
	m.StepsLeft = b - 1
	Fn4546(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
	goto c
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if b2&2 == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = aM
	aO = b3
	goto K
L:
	base.MemoryCopy(m, aP+w, j+16, z)
	goto M
}
func Fn4683(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aJ, h, c, d, H, I, J, K, L, N, aK, aL, O, l, aM int32
	var P, aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, Q, e, aX, aY int32
	var aZ, a0, a1, R, a2, a3, S, a4, T, a5, a6, a7, U, a8, a9, i int32
	var ba, bb, V, bc, f, W, X, Y, x, Z, bd, be, bf, n, y, aa int32
	var bg, ab, bh, bi, bj, r, ac, ad, bk, ae, bl, af, s, bm, z, bn int32
	var bo, bp, ag, bq, br, bs, ah, bt, bu, ai, bv, g, aj, ak, al, A int32
	var am, bw, bx, by, o, B, an, bz, ao, bA, bB, bC, t, ap, aq, bD int32
	var ar, bE, as, p, at, bF, au, bG, bH, av, bI, bJ, bK, j, bL, aw int32
	var bM, bN, bO, bP, ax, bQ, bR, bS, bT, bU, ay, bV, az, aA, k, bW int32
	var bX, bY, aB, bZ, aC, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var C, D, E, u, cb, aD, F, cc, aE, aF, cd, ce, v, aG, aH, cf int32
	var cg, ch, ci, cj, ck, cl, w, cm, cn, co, cp, aI, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	G = 0
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == G {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	H = d - 512
	if int32(1)<<(uint(H)%32)&327223 != 0 {
		goto l
	}
	I = 0
m:
	if I != 0 {
		goto e
	}
	J = d - 257
	if int32(1)<<(uint(J)%32)&266271 != 0 {
		goto n
	}
	K = 0
o:
	if int32(1)<<(uint(d)%32)&25 != 0 {
		goto p
	}
	L = 0
q:
	N = 2
	if K|L|(base.B2i32(uint32(d-128) < uint32(N))|base.B2i32(uint32(d-770) < uint32(N))) != 0 {
		goto e
	}
	if d == 64 {
		goto c
	}
	if base.B2i32(d == 69)|base.B2i32(d == 549)|base.B2i32(d == 1028) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8421263, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8453370, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487347, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8453314, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8421263, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8453212, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8518029, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8494064, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8405016, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8398231, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8421626, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8427125, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = h + 32
	m.StepsLeft = b
	return
e:
	switch d - 257 {
	case 0:
		goto C
	case 1, 2, 3:
		goto b
	case 4:
		goto D
	default:
	}
	switch d - 516 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if d == 0 {
		goto G
	}
	if d == 69 {
		goto H
	}
	if d == 128 {
		goto I
	}
	if d == 275 {
		goto J
	}
	if d == 527 {
		goto K
	}
	if d != 770 {
		goto b
	}
E:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aL != 516 {
		goto L
	}
	O = 12
M:
	l = *(*int32)(unsafe.Add(a, uint32(O+c)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aM != 3 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aN == 1 {
		goto N
	}
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[141]))
	q = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aR&64 == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	aT = *(*int32)(unsafe.Add(a, _consts[141]))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	aV = Fn4694(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aV
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if aX != 516 {
		goto S
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aY != 64 {
		goto t
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aZ != 6 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	R = Fn4695(m, a0, a1, h+8)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a3 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4546(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a7&64 != 0 {
		goto T
	}
	U = 262
U:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if a8 != 1 {
		goto b
	}
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(a9)
b:
	m.StepsLeft = b - 1
	Fn594(m, c, 2807, l1)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
l:
	I = base.B2i32(uint32(H) <= 18)
	goto m
n:
	K = base.B2i32(uint32(J) <= 18)
	goto o
p:
	L = base.B2i32(uint32(d) <= 4)
	goto q
a:
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn592(m, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn575(m, 2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	goto b
S:
	m.StepsLeft = b - 1
	Fn4696(m, e)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if cq != 64 {
		goto r
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if cr == 6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487554, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cg&16 == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ch != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	ci = Fn4697(m, h+8, c, 2)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn592(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn566(m, 12)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 66
	cn = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
I:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = c + 12
	D = ca
	E = 0
	u = G
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if F != 4 {
		goto X
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+2)))
	v = base.B2i32(ce == 1)
Y:
	if base.B2i32(v == 0)&u != 0 {
		goto y
	}
	if E&1 != 0 {
		goto Z
	}
	aG = u
	aH = v
aa:
	C = C + 4
	D = D - 1
	E = aH
	u = aG
	goto V
K:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b3 == 0 {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4696(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if b8 != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8453073, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if b0 != 8 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8398184, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(av)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[142])) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	m.StepsLeft = b - 1
	j = Fn4689(m, bI, bK, h+7)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	m.StepsLeft = b - 1
	bM = Fn4690(m, h+8, j, aw)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn592(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ay = 0
	bV = *(*int32)(unsafe.Add(a, _consts[143]))
	if bV != 0 {
		goto ac
	}
	az = ay
ad:
	if aw != 0 {
		goto ae
	}
	aA = az
af:
	m.StepsLeft = b - 1
	k = Fn566(m, 24)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aA)
	bX = 65
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bY&64 != 0 {
		goto ag
	}
	aB = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
	bZ = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bZ
	aC = k
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	goto b
J:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bv != 64 {
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+260))
	A = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aj == A {
		goto aj
	}
	o = aj
	B = ak
ak:
	an = *(*int32)(unsafe.Add(a, uint32(B)+264))
	bz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if bz == o {
		goto al
	}
	t = o
	ap = B
am:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bD != t {
		goto an
	}
	ar = 16
	m.StepsLeft = b - 1
	bE = Fn4594(m, g+ar, t, aq+ar, t)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto ao
	}
	as = 3
ap:
	p = as
f:
	if p != 3 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8449125, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ba != 64 {
		goto B
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bb != 6 {
		goto ar
	}
as:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+260))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if W == x {
		goto at
	}
	n = W
	y = X
au:
	aa = *(*int32)(unsafe.Add(a, uint32(y)+264))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bg == n {
		goto av
	}
	r = n
	ac = y
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bk != r {
		goto ax
	}
	ae = 16
	m.StepsLeft = b - 1
	bl = Fn4594(m, f+ae, r, ad+ae, r)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto ay
	}
	af = 3
az:
	s = af
g:
	switch s {
	case 0:
		goto aA
	default:
	case 3:
		goto aB
	}
i:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	bu = bt | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bu)
	goto b
L:
	O = 16
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+2)))
	if aP == 1 {
		goto R
	}
	goto O
P:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
	goto Q
T:
	U = 6
	goto U
ar:
	V = 0
	m.StepsLeft = b - 1
	Fn4371(m, V, 8471915, V)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto as
aA:
	m.StepsLeft = b - 1
	z = Fn4691(m, i)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bo&64 != 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = bp - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
j:
	if f == z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	br = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bs)
	if br&64 != 0 {
		goto aC
	}
	ah = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	goto i
aB:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8415796, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Z = 16
	m.StepsLeft = b - 1
	bd = Fn4594(m, f+Z, x, Y+Z, x)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, _consts[6]))
		bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
		n = bf
		y = be
		goto au
	}
	s = 1
	goto g
av:
	ab = 16
	m.StepsLeft = b - 1
	bh = Fn4594(m, f+ab, n, aa+ab, n)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[6]))
		bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
		r = bj
		ac = bi
		goto aw
	}
	s = 2
	goto g
ax:
	s = 0
	goto g
ay:
	af = 0
	goto az
aC:
	ah = 6
	goto aD
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
aE:
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto d
aj:
	am = 16
	m.StepsLeft = b - 1
	bw = Fn4594(m, g+am, A, al+am, A)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[6]))
		by = *(*int32)(unsafe.Add(a, uint32(g)+12))
		o = by
		B = bx
		goto ak
	}
	p = 1
	goto f
al:
	ao = 16
	m.StepsLeft = b - 1
	bA = Fn4594(m, g+ao, o, an+ao, o)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[6]))
		bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
		t = bC
		ap = bB
		goto am
	}
	p = 2
	goto f
an:
	p = 0
	goto f
ao:
	as = 0
	goto ap
aq:
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if at&64 != 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	au = bF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto d
	}
	if at&128 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
ab:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bO&64 != 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn592(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bS = Fn568(m, h+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aC = bS
	goto ai
ac:
	az = 2048
	goto ad
ae:
	aA = ay
	goto af
ag:
	aB = 6
	goto ah
Z:
	if v != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8401713, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if u == 0 {
		goto b
	}
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cb)
	goto b
X:
	if F != 549 {
		goto aF
	}
	aE = 1
	aF = 0
	if E&aE == aF {
		aG = aE
		aH = aF
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8401713, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if F != 258 {
		v = 0
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8502143, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ae, c, af, A, e, B, p, q, ag, ah, ai, aj, ak, d, f int32
	var al, C, D, am, E, l, F, j, G, H, I, an, ao, J, ap, K int32
	var L, aq, ar, N, as, O, r, g, at, P, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, Q, aL, aM, n, aN int32
	var aO, aP, h, R, aQ, s, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, o, S, a2, a3, a4, T, U, a5, a6, t, u, a7, a8, a9, v int32
	var ba, V, k, W, w, X, Y, x, i, bb, y, bc, Z, aa, bd, be int32
	var bf, bg, bh, ab, bi, ac, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK int32
	var ad int64
	z = 0
	ae = m.G0
	c = ae - 160
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&128 == z {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8391915, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8575840, c+16)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bH
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8477804, c+96)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bD
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8518459, c+112)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bz
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8494314, c+128)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8418693, c+144)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bu
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8401246, c+48)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8574534, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8393291, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8480171, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8393251, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8480263, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8389334, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8389586, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	B = A
	p = l3 + 12
	q = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(q) {
		goto v
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[142])) = al
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 4
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am&7 == D {
		goto w
	}
	E = 1
x:
	l = C | E
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F&16 != 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = C & 32
	H = l & 4
	if H != 0 {
		goto y
	}
	I = 0
z:
	if I != 0 {
		goto r
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if an&1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l | 64
	if j != 0 {
		goto q
	}
B:
	if H != 0 {
		goto p
	}
	if G == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8465298, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if ah == 0 {
		goto C
	}
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj == 0 {
		goto E
	}
F:
	m.G0 = c + 160
	m.StepsLeft = b
	return
C:
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 26
	goto D
E:
	m.StepsLeft = b - 1
	Fn339(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return
w:
	E = D
	goto x
y:
	I = G
	goto z
c:
	J = -1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ap != 3 {
		r = J
		goto d
	}
	K = f + 16
	L = 3
	m.StepsLeft = b - 1
	aq = Fn4594(m, K, L, 8409139, L)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != 3 {
		r = J
		goto d
	}
	N = 3
	m.StepsLeft = b - 1
	as = Fn4594(m, K, N, 8408550, N)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto H
	}
	O = 1
I:
	r = O
d:
	g = r
J:
	if g == -1 {
		goto n
	}
	if j == 0 {
		goto e
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if at != 287 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	m.StepsLeft = b - 1
	ay = Fn569(m, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn572(m, 256, ay)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aD = Fn4772(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn569(m, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn573(m, 513, aA, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn573(m, 518, aH, P)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = aJ
L:
	m.StepsLeft = b - 1
	aL = Fn581(m, 132, Q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto M
	}
	if n != 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	m.StepsLeft = b - 1
	aZ = Fn569(m, aY)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c+80))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	a1 = m.G0
	o = a1 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c - -64
	m.StepsLeft = b - 1
	S = Fn578(m, 0, o+12)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.G0 = o + 16
	m.StepsLeft = b - 1
	a3 = Fn581(m, 136, S)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a3
	T = S + 8
O:
	m.StepsLeft = b - 1
	U = Fn575(m, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 14
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	t = T
	u = 0
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	a7 = Fn4348(m, 0, 8525848, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	v = Fn4701(m, 0, d, 1, a9, g)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = l0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V != 0 {
		goto Q
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 8 <= uint32(W-w) {
		goto R
	}
	X = 24
	Y = W - k
	if uint32(Y) <= uint32(X) {
		goto S
	}
	x = Y
T:
	m.StepsLeft = b - 1
	i = Fn4873(m, x)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + x
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 24
	y = i + 16
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = bc
V:
	aa = Z + g<<2
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bd != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = v
	if g != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	be = Fn342(m, l0, v)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be + 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab&64 != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bi - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto b
	}
	if ab&128 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	if u != 0 {
		goto Z
	}
aa:
	if t != 0 {
		goto ab
	}
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = bk
	p = p + 4
	q = q + 1
	goto u
ad:
	if j == 0 {
		goto o
	}
	goto c
A:
	if base.B2i32(F&64 == 0)|j != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l | 64
	goto B
G:
	g = 0
	goto J
H:
	O = -1
	goto I
K:
	m.StepsLeft = b - 1
	au = Fn572(m, 278, P)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = au
	goto L
M:
	if n != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aN = Fn580(m, 136)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	t = 0
	u = d + 36
	goto P
N:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aP != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if R&8 != 0 {
		goto k
	}
	if R&16 != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aQ != 0 {
		goto i
	}
	s = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(aR == s)^base.B2i32(l2 != s) != 0 {
		T = s
		goto O
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn340(m, aT, aU, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Z = V
	goto V
R:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 8
	y = w
	goto U
S:
	x = X
	goto T
W:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+284))
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = bh + 1
	goto f
X:
	m.StepsLeft = b - 1
	Fn341(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto ac
}
func Fn4828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aK, X, aL, aM, l, f, n, aN, g, r, Y, aO, E, F, G int32
	var Z, aP, aa, ab, ac, ad, ae, af, s, aQ, aR, ag, aS, ah, ai, aT int32
	var t, k, d, aj, aU, aV, ak, al, H, aW, am, h, aX, aY, an, aZ int32
	var ao, ap, a0, aq, a1, ar, u, as, a2, a3, at, a4, au, av, a5, c int32
	var aw, ax, a6, e, i, j, ay, I, az, v, w, aA, J, x, K, L int32
	var a7, o, a8, aB, N, O, P, Q, R, aC, a9, S, y, aD, ba, z int32
	var A, B, bb, bc, C, bd, aE, be, bf, bg, bh, p, aF, aG, bi, T int32
	var aH, bj, bk, q, bl, aI, bm, bn, bo, bp, U, aJ, V, bq, br, bs int32
	var bt, bu, bv, D, bw, bx int32
	var by float64
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == W {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if X == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aL = m.T0[X].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	m.StepsLeft = b
	return aL
m:
	l = W
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 30 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	c = a5
	aw = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = c + 368
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = 1
	i = a6
	j = aw
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(i) {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bb != 511 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if c == bc {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bd != c {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if be != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aE
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	p = bh - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	by = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(base.F64_convert_i32_s(aF+p), base.F64_add(by, float64(0.1))) == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aF + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	aH = 16711935
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(T, int32(24))&aH | base.I32_rotr(T&aH, int32(8)) ^ (bj ^ (c + 12))
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	D = C
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if D != bw {
		c = D
		aw = j
		goto q
	}
	m.StepsLeft = b
	return j << 12
n:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto w
g:
	l = l + 1
	goto o
p:
	f = l << 2
	n = f + (l0 + 20)
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	g = aN
	r = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto x
	}
	Y = g & -2097152
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aO != l0 {
		goto a
	}
	E = Y + 432
	F = int32(uint32(g)>>12) & 511
	G = *(*int32)(unsafe.Add(a, uint32(E+F<<2)))
	if G&1073741824 != 0 {
		goto y
	}
	aa = F
	ab = G
z:
	ac = int32(uint32(ab)>>16) & 1023
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	if uint32(ad) <= uint32(ac) {
		goto a
	}
	ae = ac + 1
	*(*int32)(unsafe.Add(a, uint32(E+aa<<2))) = ae<<16 | (l | -2147483648)
	af = base.B2i32(ae == ad) | r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		g = s
		r = af
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	ag = g + aR - 4
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aQ ^ aS ^ ag
	ai = 16711935
	if s == base.I32_rotr(ah&ai, int32(8))|base.I32_rotr(ah, int32(24))&ai {
		g = s
		r = af
		goto h
	}
	goto a
x:
	if r&1 == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	t = aT
	k = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto g
	}
	aj = d & -2097152
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aU != l0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	ak = aj + 432
	al = int32(uint32(d)>>12) & 511
	H = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if H&1073741824 != 0 {
		goto A
	}
	am = H
B:
	if aV == int32(uint32(am)>>16)&1023 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == n {
		t = u
		k = d
		goto c
	}
	as = 0
	if u == as {
		t = as
		k = d
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	at = d + a3 - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = a2 ^ a4 ^ at
	av = 16711935
	if u == base.I32_rotr(au&av, int32(8))|base.I32_rotr(au, int32(24))&av {
		t = u
		k = d
		goto c
	}
	goto a
y:
	Z = F - int32(uint32(G)>>16)&511
	aP = *(*int32)(unsafe.Add(a, uint32(E+Z<<2)))
	aa = Z
	ab = aP
	goto z
A:
	aW = *(*int32)(unsafe.Add(a, uint32(ak+(al-int32(uint32(H)>>16)&511)<<2)))
	am = aW
	goto B
C:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if k == n {
		d = h
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	aq = k + a0 - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 16711935
	*(*int32)(unsafe.Add(a, uint32(aq))) = aq ^ (a1 ^ (base.I32_rotr(h, int32(24))&ar | base.I32_rotr(h&ar, int32(8))))
	d = h
	goto i
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	an = d + aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aX ^ aZ ^ an
	ap = 16711935
	if h != base.I32_rotr(ao&ap, int32(8))|base.I32_rotr(ao, int32(24))&ap {
		goto a
	}
	goto E
s:
	ay = 1
	I = int32(uint32(e) >> 5)
	az = I << 2
	v = ax + az
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = ay << (uint(e) % 32)
	if w&aA == 0 {
		z = ay
		A = i
		B = j
		goto d
	}
	J = c + 432 + e<<2
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	if x < 0 {
		goto F
	}
	z = x & 1023
	A = i
	B = j
d:
	e = e + z
	i = A
	j = B
	goto r
F:
	K = x & 31
	L = K << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	if a7 != int32(uint32(x)>>16)&1023 {
		*(*int32)(unsafe.Add(a, uint32(J))) = K | -2147483648
		ba = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
		z = ba
		A = i
		B = j
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o + a8
	if int32(1)<<(uint(K)%32)&851967 != 0 {
		goto G
	}
	aB = e & 31
	N = e + o - 1
	O = int32(uint32(N) >> 5)
	if O != I {
		goto H
	}
	y = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w & (y<<(uint(aB)%32)&int32(uint32(y)>>(uint(N^y)%32)) ^ y)
j:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	if e+o == i {
		goto I
	}
	aD = i
J:
	z = o
	A = aD
	B = o + j
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w & int32(int64(aA)^int64(int32(-1)))
	goto j
H:
	P = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w & int32(int64(P<<(uint(aB)%32))^int64(P))
	Q = I ^ P + O
	R = az + (c + 372)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		aC = ax + O<<2
		a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
		S = -1
		*(*int32)(unsafe.Add(a, uint32(aC))) = a9 & (int32(uint32(S)>>(uint(N^S)%32)) ^ S)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	Q = Q - 1
	R = R + 4
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	aD = e
	goto J
k:
	m.StepsLeft = b - 1
	Fn4829(m, l0, c, 2097152)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	D = C
	goto f
e:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = bu
	goto f
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bk - 2097152
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(bn) < uint32(bm) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = bo ^ (bp ^ (q + 12))
	aJ = 16711935
	V = base.I32_rotr(U&aJ, int32(8)) | base.I32_rotr(U, int32(24))&aJ
	if V&2097151 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bq != V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br ^ (c + 12) ^ U
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn4829(m, l0, bs, 2097152)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto v
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if p != aG {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if bi < 4 {
		goto l
	}
	goto u
L:
	if aG != p {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aI = bl + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = aI
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = p
	aI = 0
	goto N
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var aa, bp, v, ab, w, O, c, o, ac, ad, x, ae, af, g, P, p int32
	var y, h, ag, i, j, ah, k, z, Q, d, q, ai, aj, A, ak, al int32
	var R, am, an, ao, e, l, B, S, bq, br, ap, aq, ar, as, at, bs int64
	var au, av, aw, ax, ay, r, s, t, u, az, aA, C, T, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, U, aM, D, V, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, E, aX, F, W, aY, aZ, a0, a1, a2, a3 int64
	var a4, bt, a5, a6, G, X, H, Y, a7, a8, a9, ba, bb, bc, bd, be int64
	var I, J, K, L, f, n, N, Z, bu, bv, bf, bg, bh, bi, bj, bw int64
	var bk, bl, bm, bn, bo int64
	aa = 0
	bp = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = bp + l2
	v = l0 + 16
	R = *(*int64)(unsafe.Add(b, uint32(v)+8))
	ab = base.I32_wrap_i64(R) & 15
	am = *(*int64)(unsafe.Add(b, uint32(v)))
	an = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ao = *(*int64)(unsafe.Add(b, uint32(l0)))
	w = (aa - l1) & 7
	if base.B2i32(w == aa)|base.B2i32(l2 < w) != 0 {
		g = l1
		P = l2
		r = am
		s = R
		t = an
		u = ao
		p = ab
		goto b
	}
	O = w
	c = l1
	e = am
	l = R
	B = an
	S = ao
	o = ab
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = 0 - O
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 1
	x = ac + ad
	if x == ad {
		goto i
	}
	switch o {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto j
	case 8, 9, 10, 11, 12, 13, 14:
		goto k
	case 15:
		goto l
	default:
		ac = x
		goto h
	}
b:
	y = g + P&-16
	switch p {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7:
		goto n
	case 8:
		goto o
	default:
	}
	ah = p << 3
	a5 = base.I64_extend_i32_u(ah + -64)
	a6 = base.I64_extend_i32_u(128 - ah)
	k = g
	G = r
	X = s
	H = t
	Y = u
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(k) {
		z = k
		I = G
		J = X
		K = H
		L = Y
		goto a
	}
	a7 = -8663945395140668459
	a8 = 5545529020109919103
	a9 = 5
	ba = (base.I64_rotl((G*-8601547726154366976|int64(uint64(G*a7)>>33))*a8^Y, int64(27))+H)*a9 + 1390208809
	bb = *(*int64)(unsafe.Add(b, uint32(k)))
	bc = bb<<(uint(a5)%64) | int64(uint64(X)>>(uint(a6)%64))
	bd = 31
	be = *(*int64)(unsafe.Add(b, uint32(k+8)))
	k = k + 16
	G = be<<(uint(a5)%64) | int64(uint64(bb)>>(uint(a6)%64))
	X = be
	H = (ba+base.I64_rotl(H^(int64(uint64(bc*a8)>>(uint(bd)%64))|bc*5659660229084708864)*a7, bd))*a9 + 944331445
	Y = ba
	goto p
d:
	af = 1
	O = 0 - x
	c = c + af
	e = ax
	l = ay
	o = o + af
	goto c
i:
	g = c
	P = l2 - w
	r = e
	s = l
	t = B
	u = S
	p = o
	goto b
l:
	ap = -8663945395140668459
	aq = 5545529020109919103
	ar = (e*-8601547726154366976 | int64(uint64(e*ap)>>33)) * aq
	as = 5
	at = (base.I64_rotl(ar^S, int64(27))+B)*as + 1390208809
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	au = bs<<56 | int64(uint64(l)>>8)
	av = 31
	aw = (int64(uint64(au*aq)>>(uint(av)%64)) | au*5659660229084708864) * ap
	ae = 0
	O = ae - x
	c = c + 1
	e = ar
	l = aw
	B = (at+base.I64_rotl(B^aw, av))*as + 944331445
	S = at
	o = ae
	goto c
k:
	br = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ax = e
	ay = br<<56 | int64(uint64(l)>>8)
	goto d
j:
	bq = int64(*(*uint8)(unsafe.Add(b, uint32(c))))
	ax = bq<<56 | int64(uint64(e)>>8)
	ay = l
	goto d
a:
	Q = P & 15
	d = z
	f = I
	n = J
	N = K
	Z = L
	q = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 0 - Q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	A = ai + aj
	if A == aj {
		goto r
	}
	switch q {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14:
		goto s
	case 15:
		goto t
	default:
		ai = A
		goto q
	}
o:
	j = g
	E = r
	aX = s
	F = t
	W = u
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(j) {
		z = j
		I = E
		J = aX
		K = F
		L = W
		goto a
	}
	aY = -8663945395140668459
	aZ = 5545529020109919103
	a0 = 5
	a1 = (base.I64_rotl((E*-8601547726154366976|int64(uint64(E*aY)>>33))*aZ^W, int64(27))+F)*a0 + 1390208809
	a2 = *(*int64)(unsafe.Add(b, uint32(j)))
	a3 = 31
	a4 = (int64(uint64(a2*aZ)>>(uint(a3)%64)) | a2*5659660229084708864) * aY
	bt = *(*int64)(unsafe.Add(b, uint32(j+8)))
	j = j + 16
	E = bt
	aX = a4
	F = (a1+base.I64_rotl(a4^F, a3))*a0 + 944331445
	W = a1
	goto u
n:
	ag = p << 3
	aK = base.I64_extend_i32_u(ag)
	aL = base.I64_extend_i32_u(64 - ag)
	i = g
	U = r
	aM = s
	D = t
	V = u
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(i) {
		z = i
		I = U
		J = aM
		K = D
		L = V
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(i)))
	aO = aN<<(uint(aK)%64) | int64(uint64(U)>>(uint(aL)%64))
	aP = -8663945395140668459
	aQ = 5545529020109919103
	aR = 5
	aS = (base.I64_rotl((int64(uint64(aO*aP)>>33)|aO*-8601547726154366976)*aQ^V, int64(27))+D)*aR + 1390208809
	aT = *(*int64)(unsafe.Add(b, uint32(i+8)))
	aU = aT<<(uint(aK)%64) | int64(uint64(aN)>>(uint(aL)%64))
	aV = 31
	aW = (int64(uint64(aU*aQ)>>(uint(aV)%64)) | aU*5659660229084708864) * aP
	i = i + 16
	U = aT
	aM = aW
	D = (aS+base.I64_rotl(D^aW, aV))*aR + 944331445
	V = aS
	goto v
m:
	h = g
	az = r
	aA = s
	C = t
	T = u
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= uint32(h) {
		z = h
		I = az
		J = aA
		K = C
		L = T
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(h)))
	aC = -8663945395140668459
	aD = 5545529020109919103
	aE = (int64(uint64(aB*aC)>>33) | aB*-8601547726154366976) * aD
	aF = 5
	aG = (base.I64_rotl(aE^T, int64(27))+C)*aF + 1390208809
	aH = *(*int64)(unsafe.Add(b, uint32(h+8)))
	aI = 31
	aJ = (int64(uint64(aH*aD)>>(uint(aI)%64)) | aH*5659660229084708864) * aC
	h = h + 16
	az = aE
	aA = aJ
	C = (aG+base.I64_rotl(C^aJ, aI))*aF + 944331445
	T = aG
	goto w
x:
	m.StepsLeft = a
	return
g:
	al = 1
	Q = 0 - A
	d = d + al
	f = bn
	n = bo
	q = q + al
	goto e
r:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(b, uint32(l0))) = Z
	*(*int64)(unsafe.Add(b, uint32(v))) = f
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = base.I64_extend_i32_s(q) | n&-256
	goto x
t:
	bf = -8663945395140668459
	bg = 5545529020109919103
	bh = (f*-8601547726154366976 | int64(uint64(f*bf)>>33)) * bg
	bi = 5
	bj = (base.I64_rotl(bh^Z, int64(27))+N)*bi + 1390208809
	bw = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	bk = bw<<56 | int64(uint64(n)>>8)
	bl = 31
	bm = (int64(uint64(bk*bg)>>(uint(bl)%64)) | bk*5659660229084708864) * bf
	ak = 0
	Q = ak - A
	d = d + 1
	f = bh
	n = bm
	N = (bj+base.I64_rotl(N^bm, bl))*bi + 944331445
	Z = bj
	q = ak
	goto e
s:
	bv = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	bn = f
	bo = bv<<56 | int64(uint64(n)>>8)
	goto g
f:
	bu = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	bn = bu<<56 | int64(uint64(f)>>8)
	bo = n
	goto g
	goto f
}
func Fn5170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bF, b, K, L, N, O, bG, bH, P, bI, bJ, bK, x, bL, bM, Q int32
	var R, S, T, y, f, o, U, g, z, V, W, p, X, Y, h, q int32
	var Z, A, aa, i, ab, j, ac, B, ad, C, ae, af, k, ag, D, E int32
	var ah, bN, bO, bP, r, ai, l, aj, ak, F, al, am, an, ao, ap, bQ int64
	var bR, bS, aq, s, d, ar, as, at, au, av, aw, ax, t, ay, n, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bT, aM, aN, bU int64
	var bV, e, bW, bX, u, aO, v, aP, aQ, w, aR, aS, aT, aU, aV, bY int64
	var aW, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, bZ, b0, b1, b2, a6 int64
	var a7, a8, a9, ba, bb, H, bc, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, bd, ce, cf, be, bf, bg, bh, bi, bj, bk, bl, bm, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, bn, cr, cs, bo, bp, bq, br int64
	var bs, bt, bu, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bv, cE int64
	var cF, cG, cH, bw, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, bx, I, J int64
	var by, bz, bA, bB, bC, bD, bE int64
	bF = m.G0
	b = bF - 144
	m.G0 = b
	if uint32(l2) <= 16 {
		if 9 <= uint32(l2) {
			K = b + 16
			ah = *(*int64)(unsafe.Add(a, uint32(l1+l2-8)))
			bN = *(*int64)(unsafe.Add(a, uint32(l1)))
			bO = *(*int64)(unsafe.Add(a, uint32(l4)+40))
			bP = *(*int64)(unsafe.Add(a, uint32(l4)+32))
			r = ah ^ (bN ^ (bO ^ bP - l3))
			ai = 0
			l = 32
			aj = 2654435761
			ak = int64(uint64(r) >> (uint(l) % 64))
			F = 4294967295
			al = 2246822535
			am = r & F
			an = al * am
			ao = int64(uint64(an)>>(uint(l)%64)) + al*ak
			ap = am*aj + ao&F
			*(*int64)(unsafe.Add(a, uint32(K)+8)) = r*ai + ai + aj*ak + int64(uint64(ao)>>(uint(l)%64)) + int64(uint64(ap)>>(uint(l)%64))
			*(*int64)(unsafe.Add(a, uint32(K))) = an&F | ap<<(uint(l)%64)
			bQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
			bR = *(*int64)(unsafe.Add(a, uint32(l4)+56))
			bS = *(*int64)(unsafe.Add(a, uint32(l4)+48))
			aq = ah ^ (bR ^ bS + l3)
			s = 4294967295
			d = bQ + (aq&s*2246822519 + aq&-4294967296)
			ar = 56
			as = 65280
			at = 40
			au = 16711680
			av = 24
			aw = 4278190080
			ax = 8
			t = r*-7046029288634856825 + base.I64_extend_i32_u(l2-1)<<54 ^ (d<<(uint(ar)%64) | d&as<<(uint(at)%64) | (d&au<<(uint(av)%64) | d&aw<<(uint(ax)%64)) | (int64(uint64(d)>>(uint(ax)%64))&aw | int64(uint64(d)>>(uint(av)%64))&au | (int64(uint64(d)>>(uint(at)%64))&as | int64(uint64(d)>>(uint(ar)%64)))))
			ay = 0
			n = 32
			az = 3266489917
			aA = int64(uint64(t) >> (uint(n) % 64))
			aB = 668265295
			aC = t & s
			aD = aB * aC
			aE = int64(uint64(aD)>>(uint(n)%64)) + aB*aA
			aF = aC*az + aE&s
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = t*ay + ay + az*aA + int64(uint64(aE)>>(uint(n)%64)) + int64(uint64(aF)>>(uint(n)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = aD&s | aF<<(uint(n)%64)
			aG = -4417276706812531889
			aH = t * aG
			aI = 37
			aJ = 1609587791953885689
			aK = (int64(uint64(aH)>>(uint(aI)%64)) ^ aH) * aJ
			aL = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(aK)>>(uint(aL)%64)) ^ aK
			bT = *(*int64)(unsafe.Add(a, uint32(b)+8))
			aM = bT + d*aG
			aN = (int64(uint64(aM)>>(uint(aI)%64)) ^ aM) * aJ
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(aN)>>(uint(aL)%64)) ^ aN
		} else {
			if 4 <= uint32(l2) {
				L = b + 32
				bU = *(*int64)(unsafe.Add(a, uint32(l4)+24))
				bV = *(*int64)(unsafe.Add(a, uint32(l4)+16))
				N = base.I32_wrap_i64(l3)
				O = 16711935
				e = 32
				bW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
				bX = int64(*(*uint32)(unsafe.Add(a, uint32(l1+l2-4))))
				u = bU ^ bV + (base.I64_extend_i32_u(base.I32_rotr(N&O, int32(8))|base.I32_rotr(N, int32(24))&O)<<(uint(e)%64) ^ l3) ^ (bW | bX<<(uint(e)%64))
				aO = 0
				v = base.I64_extend_i32_u(l2<<2) - 7046029288634856825
				aP = int64(uint64(v) >> (uint(e) % 64))
				aQ = int64(uint64(u) >> (uint(e) % 64))
				w = 4294967295
				aR = v & w
				aS = u & w
				aT = aR * aS
				aU = int64(uint64(aT)>>(uint(e)%64)) + aR*aQ
				aV = aS*aP + aU&w
				*(*int64)(unsafe.Add(a, uint32(L)+8)) = u*aO + aO*v + aP*aQ + int64(uint64(aU)>>(uint(e)%64)) + int64(uint64(aV)>>(uint(e)%64))
				*(*int64)(unsafe.Add(a, uint32(L))) = aT&w | aV<<(uint(e)%64)
				bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
				aW = u * v
				G = bY + aW<<1
				aX = (int64(uint64(G)>>37) ^ G) * 1609587791953885689
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(aX)>>32) ^ aX
				aY = int64(uint64(G)>>3) ^ aW
				aZ = (int64(uint64(aY)>>35) ^ aY) * -6939452855193903323
				*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(aZ)>>28) ^ aZ
			} else {
				if l2 != 0 {
					bG = *(*int32)(unsafe.Add(a, uint32(l4)+12))
					bH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
					P = 1
					bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-P))))
					bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l2)>>(uint(P)%32))))))
					bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
					x = bI | (bJ<<24 | bK<<16) | l2<<8
					bL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					bM = *(*int32)(unsafe.Add(a, uint32(l4)))
					a0 = base.I64_extend_i32_u(x) ^ (l3 + base.I64_extend_i32_u(bL^bM))
					a1 = (int64(uint64(a0)>>33) ^ a0) * -4417276706812531889
					a2 = (int64(uint64(a1)>>29) ^ a1) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a2)>>32) ^ a2
					Q = 16711935
					a3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_rotr(x, int32(24))&Q|base.I32_rotr(x&Q, int32(8)), int32(13))) ^ (base.I64_extend_i32_u(bG^bH) - l3)
					a4 = (int64(uint64(a3)>>33) ^ a3) * -4417276706812531889
					a5 = (int64(uint64(a4)>>29) ^ a4) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(a5)>>32) ^ a5
				} else {
					bZ = *(*int64)(unsafe.Add(a, uint32(l4)+88))
					b0 = *(*int64)(unsafe.Add(a, uint32(l4)+80))
					b1 = *(*int64)(unsafe.Add(a, uint32(l4)+64))
					b2 = *(*int64)(unsafe.Add(a, uint32(l4)+72))
					a6 = b1 ^ b2 ^ l3
					a7 = (int64(uint64(a6)>>33) ^ a6) * -4417276706812531889
					a8 = (int64(uint64(a7)>>29) ^ a7) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(a8)>>32) ^ a8
					a9 = b0 ^ bZ ^ l3
					ba = (int64(uint64(a9)>>33) ^ a9) * -4417276706812531889
					bb = (int64(uint64(ba)>>29) ^ ba) * 1609587929392839161
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(bb)>>32) ^ bb
				}
			}
		}
	} else {
		H = base.I64_extend_i32_u(l2)
		bc = H * -7046029288634856825
		if uint32(l2) <= 128 {
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
			R = 1
			S = l2 - R
			T = int32(uint32(S)>>(uint(R)%32)) & 2147483632
			y = T ^ -16
			f = l1 + T
			o = l4 + S&-32
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				b3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
				b4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
				*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
				U = b + 112
				g = b + 48
				z = y + (l1 + l2)
				b5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
				b6 = *(*int64)(unsafe.Add(a, uint32(z)))
				b7 = *(*int64)(unsafe.Add(a, uint32(g)))
				m.StepsLeft = c - 1
				b8 = Fn5173(m, f, o, l3)
				a = m.M
				c = m.StepsLeft
				*(*int64)(unsafe.Add(a, uint32(g))) = b5 + b6 ^ (b7 + b8)
				m.StepsLeft = c - 1
				b9 = Fn5173(m, z, o+16, l3)
				a = m.M
				c = m.StepsLeft
				ca = *(*int64)(unsafe.Add(a, uint32(g)))
				*(*int64)(unsafe.Add(a, uint32(U))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(f)+8))
				cc = *(*int64)(unsafe.Add(a, uint32(f)))
				cd = *(*int64)(unsafe.Add(a, uint32(g)+8))
				bd = cb + cc ^ (b9 + cd)
				*(*int64)(unsafe.Add(a, uint32(g)+8)) = bd
				*(*int64)(unsafe.Add(a, uint32(U)+8)) = bd
				ce = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
				cf = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
				V = 16
				W = y + V
				if W != 0 {
					y = W
					f = f - V
					o = o - 32
					continue
				}
				break
				break
			}
			be = *(*int64)(unsafe.Add(a, uint32(b)+136))
			bf = *(*int64)(unsafe.Add(a, uint32(b)+128))
			bg = be + bf
			bh = 37
			bi = 1609587791953885689
			bj = (int64(uint64(bg)>>(uint(bh)%64)) ^ bg) * bi
			bk = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bj)>>(uint(bk)%64)) ^ bj
			bl = bf*-7046029288634856825 + (H-l3)*-4417276706812531889 + be*-8796714831421723037
			bm = (int64(uint64(bl)>>(uint(bh)%64)) ^ bl) * bi
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bm)>>(uint(bk)%64)) ^ bm)
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
			p = 0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				X = p + 32
				if uint32(X) <= 159 {
					cg = *(*int64)(unsafe.Add(a, uint32(b)+128))
					*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
					ch = *(*int64)(unsafe.Add(a, uint32(b)+136))
					*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
					Y = b + 112
					h = b - -64
					q = l1 + p
					Z = 16
					A = q + Z
					aa = l4 + p
					ci = *(*int64)(unsafe.Add(a, uint32(A)+8))
					cj = *(*int64)(unsafe.Add(a, uint32(A)))
					ck = *(*int64)(unsafe.Add(a, uint32(h)))
					m.StepsLeft = c - 1
					cl = Fn5173(m, q, aa, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(h))) = ci + cj ^ (ck + cl)
					m.StepsLeft = c - 1
					cm = Fn5173(m, A, aa+Z, l3)
					a = m.M
					c = m.StepsLeft
					cn = *(*int64)(unsafe.Add(a, uint32(h)))
					*(*int64)(unsafe.Add(a, uint32(Y))) = cn
					co = *(*int64)(unsafe.Add(a, uint32(q)+8))
					cp = *(*int64)(unsafe.Add(a, uint32(q)))
					cq = *(*int64)(unsafe.Add(a, uint32(h)+8))
					bn = co + cp ^ (cm + cq)
					*(*int64)(unsafe.Add(a, uint32(h)+8)) = bn
					*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bn
					cr = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(b)+136)) = cr
					cs = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
					p = X
					continue
				}
				break
				break
			}
			bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
			bp = 37
			bq = 1609587791953885689
			br = (int64(uint64(bo)>>(uint(bp)%64)) ^ bo) * bq
			bs = 32
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = int64(uint64(br)>>(uint(bs)%64)) ^ br
			bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
			bu = (int64(uint64(bt)>>(uint(bp)%64)) ^ bt) * bq
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(bu)>>(uint(bs)%64)) ^ bu
			i = 160
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				if uint32(i) <= uint32(l2) {
					ct = *(*int64)(unsafe.Add(a, uint32(b)+128))
					*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
					cu = *(*int64)(unsafe.Add(a, uint32(b)+136))
					*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
					ab = b + 112
					j = b + 96
					ac = l1 + i
					B = ac - 32
					ad = 16
					C = ac - ad
					ae = l4 + i - 157
					cv = *(*int64)(unsafe.Add(a, uint32(C)+8))
					cw = *(*int64)(unsafe.Add(a, uint32(C)))
					cx = *(*int64)(unsafe.Add(a, uint32(j)))
					m.StepsLeft = c - 1
					cy = Fn5173(m, B, ae, l3)
					a = m.M
					c = m.StepsLeft
					*(*int64)(unsafe.Add(a, uint32(j))) = cv + cw ^ (cx + cy)
					m.StepsLeft = c - 1
					cz = Fn5173(m, C, ae+ad, l3)
					a = m.M
					c = m.StepsLeft
					cA = *(*int64)(unsafe.Add(a, uint32(j)))
					*(*int64)(unsafe.Add(a, uint32(ab))) = cA
					cB = *(*int64)(unsafe.Add(a, uint32(B)+8))
					cC = *(*int64)(unsafe.Add(a, uint32(B)))
					cD = *(*int64)(unsafe.Add(a, uint32(j)+8))
					bv = cB + cC ^ (cz + cD)
					*(*int64)(unsafe.Add(a, uint32(j)+8)) = bv
					*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bv
					cE = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
					cF = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
					i = i + 32
					continue
				}
				break
				break
			}
			cG = *(*int64)(unsafe.Add(a, uint32(b)+128))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
			cH = *(*int64)(unsafe.Add(a, uint32(b)+136))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
			af = b + 112
			k = b + 80
			ag = l1 + l2
			D = ag - 16
			E = ag - 32
			bw = 0 - l3
			cI = *(*int64)(unsafe.Add(a, uint32(E)+8))
			cJ = *(*int64)(unsafe.Add(a, uint32(E)))
			cK = *(*int64)(unsafe.Add(a, uint32(k)))
			m.StepsLeft = c - 1
			cL = Fn5173(m, D, l4+103, bw)
			a = m.M
			c = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(k))) = cI + cJ ^ (cK + cL)
			m.StepsLeft = c - 1
			cM = Fn5173(m, E, l4+119, bw)
			a = m.M
			c = m.StepsLeft
			cN = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(af))) = cN
			cO = *(*int64)(unsafe.Add(a, uint32(D)+8))
			cP = *(*int64)(unsafe.Add(a, uint32(D)))
			cQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
			bx = cO + cP ^ (cM + cQ)
			*(*int64)(unsafe.Add(a, uint32(k)+8)) = bx
			*(*int64)(unsafe.Add(a, uint32(af)+8)) = bx
			I = *(*int64)(unsafe.Add(a, uint32(b)+120))
			*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
			J = *(*int64)(unsafe.Add(a, uint32(b)+112))
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
			by = I + J
			bz = 37
			bA = 1609587791953885689
			bB = (int64(uint64(by)>>(uint(bz)%64)) ^ by) * bA
			bC = 32
			*(*int64)(unsafe.Add(a, uint32(l0))) = int64(uint64(bB)>>(uint(bC)%64)) ^ bB
			bD = J*-7046029288634856825 + (H-l3)*-4417276706812531889 + I*-8796714831421723037
			bE = (int64(uint64(bD)>>(uint(bz)%64)) ^ bD) * bA
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0 - (int64(uint64(bE)>>(uint(bC)%64)) ^ bE)
		}
	}
	m.G0 = b + 144
	m.StepsLeft = c
	return
}
func Fn5195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, t, h, z, A, o, n, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, N, aw, ax, ay, O, d, B, C, p, P, i, az int32
	var aA, aB, aC, aD, aE, w, aF, Q, aG, R, aH, S, aI, T, U, aJ int32
	var aK, aL, V, e, D, E, q, j, aM, aN, aO, aP, W, aQ, aR, aS int32
	var F, aT, X, aU, aV, aW, aX, aY, Y, aZ, a0, f, G, H, r, k int32
	var a1, a2, a3, a4, a5, a6, u, a7, Z, a8, x, a9, I, ba, aa, ab int32
	var bb, y, ac, bc, ad, g, J, K, s, l, bd, be, bf, bg, bh, bi int32
	var ae, bj, bk, bl, af, bm, ag, bn, ah, bo, bp, bq, L, v, ai, br int32
	var bs, bt int32
	aj = m.G0
	c = aj - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6482(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	t = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if t == 32 {
			break
		}
		bt = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		*(*int32)(unsafe.Add(a, uint32(c+128+t))) = bt
		t = t + 4
		continue
		break
	}
	h = -64
	z = c
	A = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			o = c + 128
			n = 2
			ak = *(*int32)(unsafe.Add(a, uint32(z)))
			al = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(n)%32)+o)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))))
			ao = *(*int32)(unsafe.Add(a, uint32(an<<(uint(n)%32)+o)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))))
			aq = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(n)%32)+o)))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))))
			as = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(n)%32)+o)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[151]))))
			au = *(*int32)(unsafe.Add(a, uint32(at<<(uint(n)%32)+o)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[152]))))
			N = *(*int32)(unsafe.Add(a, uint32(av<<(uint(n)%32)+o)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[153]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(n)%32)+o)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))))
			O = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(n)%32)+o)))
			*(*int32)(unsafe.Add(a, uint32(o+(A^-1)&7<<(uint(n)%32)))) = ak + base.I32_rotl(am, int32(21)) + base.I32_rotl(ao&aq^(as&au^N&ax)^N&O^O, int32(25))
			h = h + n
			z = z + 4
			A = A + 1
			continue
		}
		break
		break
	}
	d = -64
	B = 0
	C = 10411456
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			p = c + 128
			P = -1
			i = 2
			az = *(*int32)(unsafe.Add(a, uint32(C)))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[155]))))
			aB = *(*int32)(unsafe.Add(a, uint32(c+aA<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(i)%32)+p)))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))))
			w = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32)+p)))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+p)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))))
			R = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+p)))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))))
			S = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(i)%32)+p)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))))
			T = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+p)))
			U = S & T
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[154]))))
			aK = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+p)))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))))
			V = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(i)%32)+p)))
			*(*int32)(unsafe.Add(a, uint32(p+(B^P)&7<<(uint(i)%32)))) = az + (aB + base.I32_rotl(aD, int32(21))) + base.I32_rotl(w&(Q&(R^P))^Q&S^U&w^T&R^aK&w^V&w^U^V, int32(25))
			d = d + i
			B = B + 1
			C = C + 4
			continue
		}
		break
		break
	}
	e = -64
	D = 10411648
	E = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			q = c + 128
			j = 2
			aM = *(*int32)(unsafe.Add(a, uint32(D)))
			aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))))
			aO = *(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(j)%32))))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))))
			W = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(j)%32)+q)))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))))
			aR = *(*int32)(unsafe.Add(a, uint32(aQ<<(uint(j)%32)+q)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))))
			F = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(j)%32)+q)))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))))
			X = *(*int32)(unsafe.Add(a, uint32(aT<<(uint(j)%32)+q)))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[154]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+q)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))))
			aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+q)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))))
			Y = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+q)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))))
			a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(j)%32)+q)))
			*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(j)%32)))) = aM + (aO + (base.I32_rotl(W&aR^F&(W&X)^aV&X^aX&F^F&Y^Y, int32(25)) + base.I32_rotl(a0, int32(21))))
			e = e + j
			D = D + 4
			E = E + 1
			continue
		}
		break
		break
	}
	f = -64
	G = 10411840
	H = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			r = c + 128
			k = 2
			a1 = *(*int32)(unsafe.Add(a, uint32(G)))
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))))
			a3 = *(*int32)(unsafe.Add(a, uint32(c+a2<<(uint(k)%32))))
			a4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
			a5 = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(k)%32)+r)))
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
			u = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(k)%32)+r)))
			a7 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))))
			Z = *(*int32)(unsafe.Add(a, uint32(a7<<(uint(k)%32)+r)))
			a8 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))))
			x = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(k)%32)+r)))
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
			I = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(k)%32)+r)))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))))
			aa = *(*int32)(unsafe.Add(a, uint32(ba<<(uint(k)%32)+r)))
			ab = aa & u
			bb = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))))
			y = *(*int32)(unsafe.Add(a, uint32(bb<<(uint(k)%32)+r)))
			ac = u & x
			bc = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))))
			ad = *(*int32)(unsafe.Add(a, uint32(bc<<(uint(k)%32)+r)))
			*(*int32)(unsafe.Add(a, uint32(r+(H^-1)&7<<(uint(k)%32)))) = a1 + (a3 + base.I32_rotl(a5, int32(21))) + base.I32_rotl(u&Z^x&(I&Z)^ab&I^x&aa^y&ac^y&I^x&y^u&y^ad&u^ab^ac^ad, int32(25))
			f = f + k
			G = G + 4
			H = H + 1
			continue
		}
		break
		break
	}
	g = -64
	J = 10412032
	K = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			s = c + 128
			l = 2
			bd = *(*int32)(unsafe.Add(a, uint32(J)))
			be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
			bf = *(*int32)(unsafe.Add(a, uint32(c+be<<(uint(l)%32))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))))
			bh = *(*int32)(unsafe.Add(a, uint32(bg<<(uint(l)%32)+s)))
			bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))))
			ae = *(*int32)(unsafe.Add(a, uint32(bi<<(uint(l)%32)+s)))
			bj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))))
			bk = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(l)%32)+s)))
			bl = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[151]))))
			af = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(l)%32)+s)))
			bm = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))))
			ag = *(*int32)(unsafe.Add(a, uint32(bm<<(uint(l)%32)+s)))
			bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))))
			ah = *(*int32)(unsafe.Add(a, uint32(bn<<(uint(l)%32)+s)))
			bo = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
			bp = *(*int32)(unsafe.Add(a, uint32(bo<<(uint(l)%32)+s)))
			bq = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[153]))))
			L = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(l)%32)+s)))
			*(*int32)(unsafe.Add(a, uint32(s+(K^-1)&7<<(uint(l)%32)))) = bd + (bf + base.I32_rotl(bh, int32(21))) + base.I32_rotl(ae&bk^(af&ag^ah&bp)^af&L^ag&ah&ae&L^L, int32(25))
			g = g + l
			J = J + 4
			K = K + 1
			continue
		}
		break
		break
	}
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if v != 32 {
			ai = l0 + v
			br = *(*int32)(unsafe.Add(a, uint32(ai)))
			bs = *(*int32)(unsafe.Add(a, uint32(c+128+v)))
			*(*int32)(unsafe.Add(a, uint32(ai))) = br + bs
			v = v + 4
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
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, p, aT, c, A, B, aU, q, S, j, aV, C, D, T, U, f int32
	var r, aW, aX, V, g, d, W, X, aY, Y, aZ, a0, a1, h, a2, a3 int32
	var a4, a5, a6, s, a7, a8, a9, ba, bb, bc, bd, t, be, bf, Z, bg int32
	var bh, aa, bi, ab, ac, u, bj, bk, bl, bm, bn, bo, ad, ae, af, i int32
	var bp, ag, bq, br, bs, ah, ai, bt, bu, k, aj, ak, E, al, am, F int32
	var G, an, ao, ap, bv, bw, l, aq, bx, by, n, bz, bA, bB, ar, bC int32
	var bD, H, as, bE, at, I, au, v, w, bF, J, bG, K, L, N, av int32
	var aw, ax, O, ay, P, az, Q, aA, x, aB, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, aC, aD, bR, aE, aF, y, aG, bS, aH, bT, o, bU int32
	var bV, bW, z, aI, aJ, bX, bY, bZ, b0, aK, b1, b2, aL, b3, aM, b4 int32
	var b5, b6, aN, aO, b7, aP, b8, b9, ca, cb, cc, cd, aQ, ce, cf, R int32
	var cg, ch, aR, ci, e int32
	var cj, ck, cl int64
	_ = cb
	aS = m.G0
	p = aS - 16
	m.G0 = p
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT == 7 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bX == 0 {
		goto l
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if bY != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 9
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bZ&64 != 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	if aK != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, l2)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if b2 == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4546(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
n:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if b6 == 0 {
		goto o
	}
	aN = -1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		e = aN
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = aN
b:
	m.G0 = p + 16
	m.StepsLeft = b
	return e
o:
	e = -1
	goto b
p:
	R = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cg&64 != 0 {
		e = R
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = ch - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR
	if aR != 0 {
		e = R
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, l2)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e = R
	goto b
y:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	if 57 < A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A <= 47 {
		goto z
	}
A:
	q = l2 + 16
	S = p + 12
	j = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = base.B2i32(aV == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(q+C))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(B)) != 0 {
		g = j
		goto c
	}
	T = B - C
	U = 10
	if base.B2i32(U < T)|base.B2i32(T == U)&base.B2i32(51 <= D) != 0 {
		g = j
		goto c
	}
	f = D - 48
	r = C + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	if B == r {
		goto C
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q+r))))
	V = (aX - 48) & 255
	if 9 < uint32(V) {
		g = j
		goto c
	}
	f = f*10 + V
	r = r + 1
	goto B
q:
	aJ = -1
	if aI != aJ {
		goto p
	}
	e = aJ
	goto b
d:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&12 != 0 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H+(as|bE)<<2)))
	if at == -1 {
		goto h
	}
	I = at + H
	au = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if au == l2 {
		x = I
		goto r
	}
	v = I
	w = au
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(bF != as) != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if J != bG {
		goto s
	}
	K = 0
	if J == K {
		P = K
		goto t
	}
	L = w + 16
	N = l2 + 16
	av = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aw == ax {
		goto I
	}
	P = aw - ax
t:
	if P == 0 {
		x = v
		goto r
	}
s:
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az == -1 {
		goto h
	}
	Q = az + H
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aA != l2 {
		v = Q
		w = aA
		goto G
	}
	x = Q
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aB != 0 {
		goto J
	}
K:
	o = x
L:
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bU
	z = o
i:
	aI = z
	goto q
z:
	if A != 45 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if uint32((aU-58)&255) < 246 {
		goto d
	}
	goto A
M:
	if g == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W&4 != 0 {
		goto N
	}
	if W&8 != 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = aa + (bi|d)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != -1 {
		goto Q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bl) < uint32(bm) {
		goto e
	}
	m.StepsLeft = b - 1
	bn = Fn4440(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == -1 {
		k = -1
		goto f
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ad * 24
	i = ae + af
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = (bp | d) << 2
	bq = *(*int32)(unsafe.Add(a, uint32(ae+ag)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(br+ag))) = af
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bs <= d {
		goto R
	}
S:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(i))) = cj
	k = i
f:
	n = k
g:
	aI = n
	goto q
c:
	goto M
C:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 45 {
		goto T
	}
	if f < 0 {
		g = j
		goto c
	}
U:
	g = 1
	goto c
T:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0 - f
	goto U
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aq != 0 {
		goto V
	}
W:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(l))) = cl
	n = l
	goto g
j:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = d << 4
	E = aj + ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) <= uint32(al) {
		goto v
	}
	am = al << 4
	F = ak - am
	G = aj + am
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	an = 16
	F = F - an
	G = G + an
	goto X
N:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(X) {
		goto Y
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(h) {
		goto j
	}
	if uint32(h) <= uint32(int32(uint32(d)>>1)) {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(a2) <= uint32(int32(uint32(h)>>1)) {
		goto w
	}
	m.StepsLeft = b - 1
	a3 = Fn4412(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != -1 {
		goto j
	}
	k = -1
	goto f
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = aY + d<<4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aZ != 0 {
		l = Y
		goto u
	}
	m.StepsLeft = b - 1
	a0 = Fn4419(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != -1 {
		goto e
	}
	k = -1
	goto f
a:
	m.StepsLeft = b
	return 0
w:
	if uint32(h) <= uint32(X) {
		goto Z
	}
aa:
	m.StepsLeft = b - 1
	a5 = Fn4419(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	n = -1
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h << 1
	goto aa
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(d) < uint32(s) {
		goto ab
	}
	m.StepsLeft = b - 1
	bg = Fn4418(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != -1 {
		goto e
	}
	k = -1
	goto f
ab:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a7&128 != 0 {
		goto ac
	}
	if s == 8 {
		goto ad
	}
	m.StepsLeft = b - 1
	bc = Fn4884(m, s<<4|8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = bc
x:
	if t == 0 {
		n = -1
		goto g
	}
	be = 20
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = t - bf<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(Z-8))) = -1
	goto j
ac:
	m.StepsLeft = b - 1
	a8 = Fn4825(m, s<<4|8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = a8
	goto x
ad:
	m.StepsLeft = b - 1
	ba = Fn4884(m, 136)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = ba
	goto x
Q:
	u = ac + aa
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if d == bj {
		goto ae
	}
af:
	ab = u + 12
	goto P
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bk == 0 {
		l = u
		goto u
	}
	goto af
R:
	ah = d + 1
	if ah < d {
		goto ag
	}
	ai = ah
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	goto S
ag:
	ai = 2147483647
	goto ah
v:
	ao = 1
	ap = d + ao
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv + ao
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(E))) = ck
	n = E
	goto g
V:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto W
D:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	bB = Fn4387(m, l2+16, bA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bB
	goto E
k:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bO&64 == 0 {
		goto ai
	}
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC + aD
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR + aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = aC * 24
	y = aE + aF
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l2
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aG
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = aE + (aG|bS)<<2
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(aH))) = aF
	o = y
	goto L
h:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bK) < uint32(bL) {
		goto k
	}
	m.StepsLeft = b - 1
	bM = Fn4440(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == -1 {
		z = -1
		goto i
	}
	goto k
ak:
	m.StepsLeft = b - 1
	bI = Fn4419(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == -1 {
		z = -1
		goto i
	}
	goto h
F:
	if ar&8 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bC = Fn4418(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto k
	}
	z = -1
	goto i
I:
	O = 1
	ay = av - O
	if ay != 0 {
		L = L + O
		N = N + O
		av = ay
		goto H
	}
	P = K
	goto t
J:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto K
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ & -17
	goto aj
l:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cb = Fn4309(m, ca, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if cd != 0 {
		goto al
	}
am:
	cf = *(*int32)(unsafe.Add(a, _consts[122]))
	if cf != 0 {
		goto o
	}
	goto p
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ce - 1
	goto am
}
func Fn5323(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bt, c, bu, aq, bv, A, bw, bx, ar, by, bz, bA, i, p, bB int32
	var as, P, bC, bD, bE, bF, r, Q, bG, bH, bI, at, bJ, au, bK, av int32
	var aw, B, bL, bM, j, s, R, bN, bO, bP, ax, bQ, ay, bR, az, aA int32
	var C, bS, bT, q, bU, bV, bW, bX, bY, bZ, t, b0, b1, aB, b2, e int32
	var u, b3, b4, b5, b6, aC, b7, aD, b8, aE, b9, aF, ca, h, cb, v int32
	var cc, cd, aG, ce, f, d, cf, cg, ch, ci, aH, S, cj, aI, ck, T int32
	var cl, aJ, cm, aK, aL, cn, co, U, V, cp, aM, W, aN, D, E, cq int32
	var aO, cr, cs, aP, X, aQ, Y, Z, ct, w, aR, cu, aS, cv, cw, cx int32
	var cy, aT, cz, aU, cA, aV, cB, aW, cC, cD, F, aX, cE, aY, cF, aZ int32
	var x, cG, a0, a1, cH, a2, cI, l, a3, cJ, cK, aa, ab, cL, a4, ac int32
	var a5, G, H, cM, a6, cN, cO, a7, ad, a8, ae, af, cP, cQ, cR, cS int32
	var cT, cU, a9, ba, cV, bb, ag, cW, cX, cY, cZ, bc, I, c0, c1, g int32
	var n, k, c2, c3, bd, ah, J, be, ai, y, K, aj, c4, ak, al, am int32
	var bf, bg, bh, an, bi, ao, c5, c6, c7, bj, c8, c9, da, db, bk, bl int32
	var dc, bm, z, dd, ap, de, df, dg, dh, di, bn, L, dj, dk, N, dl int32
	var dm, dn, O, do, dp, bo, dq, dr, ds, bp, bq, br, bs, dt int32
	_, _, _, _, _, _, _, _, _ = bE, bV, b5, cn, cx, cJ, cS, c6, da
	o = 0
	bt = m.G0
	c = bt - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bu != 2 {
		goto F
	}
	A = l0 - -64
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch bw - 4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
	ar = 2
	m.StepsLeft = b - 1
	by = Fn692(m, A, c+76, c+72, ar)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto e
	}
	bp = 9
	bq = 28
	br = A
	bs = ar
I:
	m.StepsLeft = b - 1
	Fn661(m, bp, bs, 0, bq, br)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
F:
	aq = 2
	m.StepsLeft = b - 1
	Fn660(m, aq, aq)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		bp = 1
		bq = o
		br = o
		bs = o
		goto I
	}
a:
	m.StepsLeft = b
	return
e:
	i = l0 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bB - 6 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	cU = *(*int32)(unsafe.Add(a, _consts[159]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a9 == 10 {
		goto M
	}
	bb = i
	ag = a9
N:
	switch ag {
	case 0:
		bc = 8463158
		goto m
	default:
	case 2:
		goto O
	case 3:
		goto P
	case 8:
		goto Q
	}
	m.StepsLeft = b - 1
	cZ = Fn656(m, ag)
	a = m.M
	b = m.StepsLeft
	I = cZ
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn671(m, cU, 1, 8456408, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
H:
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bA
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bx
	goto e
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = c2 + int32(uint32(c3)>>14)&1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if J != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bj < 0 {
		goto S
	}
	if uint32(bj) < uint32(bd) {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	da = Fn498(m, c9, 8497633, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
o:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if dn&4 != 0 {
		goto T
	}
p:
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g = P
	n = c1
	k = o
	goto c
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	cG = *(*int32)(unsafe.Add(a, _consts[160]))
	if x == cG {
		goto V
	}
	a2 = x + 44
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(cI)+100))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a3 == 0 {
		goto W
	}
	aa = a3
X:
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+(cL|aa)<<2)))
	if a4 == -1 {
		goto q
	}
	ac = a4 + ab
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if a5 == l {
		ae = ac
		goto r
	}
	G = ac
	H = a5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if base.B2i32(H == 0)|base.B2i32(cM != aa) != 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a6 != cN {
		goto s
	}
	m.StepsLeft = b - 1
	cO = Fn6380(m, H+16, l+16, a6)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		ae = G
		goto r
	}
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a7 == -1 {
		goto q
	}
	ad = a7 + ab
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a8 != l {
		G = ad
		H = a8
		goto Y
	}
	ae = ad
r:
	af = ae
Z:
	if af != 0 {
		goto aa
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8490563
	cR = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	cS = Fn519(m, cR, 0, 8400235, c - -64)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
K:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bG&4 != 0 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = au + (bK|Q)<<2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == -1 {
		goto g
	}
	B = aw + au
	bL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if Q == bL {
		goto ad
	}
ae:
	av = B + 12
	goto ac
J:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	P = Fn3181(m, as)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if P != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	bD = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	bE = Fn519(m, bD, 0, 8400329, c+16)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
af:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch bX - 6 {
	case 0:
		goto ag
	default:
	case 2:
		goto ah
	}
	m.StepsLeft = b - 1
	aB = Fn4567(m, j)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	e = aB
t:
	m.StepsLeft = b - 1
	u = Fn3112(m, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if u == 0 {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE&64 != 0 {
		h = u
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		h = u
		goto d
	}
	if aE&128 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	h = u
d:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cb == 6 {
		goto ak
	}
	m.StepsLeft = b - 1
	aG = Fn4567(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	f = aG
u:
	m.StepsLeft = b - 1
	d = Fn4626(m, f, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cg != 8 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, _consts[160]))
	if h != ch {
		T = 0
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+100))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != cj {
		T = 0
		goto w
	}
	aI = 16
	m.StepsLeft = b - 1
	ck = Fn4594(m, d+aI, S, aH+aI, S)
	a = m.M
	b = m.StepsLeft
	T = base.B2i32(ck == 0)
w:
	if T == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	aJ = Fn180(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aJ != 0 {
		w = aJ
		goto al
	}
v:
	aK = h + 44
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL == 0 {
		goto am
	}
	U = aL
an:
	V = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V+(cp|U)<<2)))
	if aM == -1 {
		goto x
	}
	W = aM + V
	aN = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aN == d {
		Y = W
		goto y
	}
	D = W
	E = aN
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(cq != U) != 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aO != cr {
		goto z
	}
	m.StepsLeft = b - 1
	cs = Fn6380(m, E+16, d+16, aO)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		Y = D
		goto y
	}
z:
	aP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aP == -1 {
		goto x
	}
	X = aP + V
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aQ != d {
		D = X
		E = aQ
		goto ao
	}
	Y = X
y:
	Z = Y
ap:
	if Z == 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = ct
al:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR&64 != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = cu - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	if aR&128 == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
h:
	F = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX&64 != 0 {
		g = w
		n = h
		k = F
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = cE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		g = w
		n = h
		k = F
		goto c
	}
	if aX&128 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	g = w
	n = h
	k = F
	goto c
at:
	if j != 0 {
		goto au
	}
av:
	bU = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	bV = Fn498(m, bU, 8569832, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
i:
	goto at
g:
	j = 0
	goto i
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(bH) <= uint32(Q) {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	at = bI + 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bJ != 0 {
		j = at
		goto i
	}
	goto g
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bM == 0 {
		j = B
		goto i
	}
	goto ae
au:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	R = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bN&4 != 0 {
		goto aw
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	az = ay + (bR|R)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == -1 {
		goto j
	}
	C = aA + ay
	bS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if R == bS {
		goto ay
	}
az:
	az = C + 12
	goto ax
aA:
	if q != 0 {
		goto af
	}
	goto av
k:
	goto aA
j:
	q = 0
	goto k
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(bO) <= uint32(R) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ax = bP + 16
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bQ != 0 {
		q = ax
		goto k
	}
	goto j
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bT == 0 {
		q = C
		goto k
	}
	goto az
ag:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if b0&64 != 0 {
		e = t
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
	e = t
	goto t
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	h = bZ
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	b4 = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	b5 = Fn519(m, b4, 0, 8400389, c+32)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC&64 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto b
	}
	if aC&128 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
aB:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
aj:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	h = u
	goto d
ak:
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cc&64 != 0 {
		f = v
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cd + 1
	f = v
	goto u
ar:
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto h
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	cw = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	cx = Fn519(m, cw, 0, 8400296, c+48)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT&64 != 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = cz - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto l
	}
	if aT&128 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&64 != 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto b
	}
	if aV&128 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	cn = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = co
	goto an
x:
	Z = 0
	goto ap
aC:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
aD:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
as:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	g = w
	n = h
	k = F
	goto c
V:
	a0 = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cH + a0
	g = aZ + 48
	n = x
	k = a0
	goto c
W:
	m.StepsLeft = b - 1
	cJ = Fn4386(m, l)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = cK
	goto X
q:
	af = 0
	goto Z
aa:
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	g = cP
	n = x
	k = o
	goto c
M:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = ba + 8
	ag = cV
	goto N
m:
	I = bc
	goto f
P:
	bc = 8477279
	goto m
O:
	I = 8481381
	goto f
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	I = cY + 16
	goto f
n:
	bk = p - 16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto aE
	}
aF:
	bm = p - 32
	m.StepsLeft = b - 1
	z = Fn4849(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ah + ap*20
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(base.B2i32(uint32(ap) < uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(p-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = z
	*(*int32)(unsafe.Add(a, uint32(p-12))) = n
	m.StepsLeft = b - 1
	Fn4547(m, bm)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if k != 0 {
		goto aG
	}
	bn = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(p-24))) = bn
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4547(m, L+32)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	N = *(*int32)(unsafe.Add(a, uint32(ah+dk*20)))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = N
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dl&64 != 0 {
		goto aI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dm + 1
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = 262
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	be = 0
	ai = ah
	y = be
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == be-bd {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(ai)))
	if K == 0 {
		goto B
	}
	if J == K {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aj != c4 {
		goto B
	}
	ak = 0
	if aj == ak {
		ao = ak
		goto D
	}
	al = J + 16
	am = K + 16
	bf = aj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bg == bh {
		goto aL
	}
	ao = bg - bh
D:
	if ao == 0 {
		goto C
	}
B:
	ai = ai + 20
	y = y - 1
	goto aJ
A:
	c5 = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	c6 = Fn498(m, c5, 8498235, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto o
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0 - y
	if y != 1 {
		goto n
	}
	goto A
C:
	goto aM
aL:
	an = 1
	bi = bf - an
	if bi != 0 {
		al = al + an
		am = am + an
		bf = bi
		goto aK
	}
	ao = ak
	goto D
S:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto o
aE:
	m.StepsLeft = b - 1
	Fn5325(m, bl)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aF
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(p-28))) = di
	*(*int32)(unsafe.Add(a, uint32(bm))) = dh
	bn = dg
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = 6
	goto b
T:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if do&64 != 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = dp - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	Fn4323(m, g)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn5329(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, g, bv, bw, c, bx, w, aw, by, ax, bz, j, x, y, k int32
	var ay, bA, az, aA, bB, aB, l, n, z, o, A, bC, bD, bE, aC, B int32
	var d, C, bF, D, bG, E, bH, bI, bJ, aD, F, bK, bL, aE, G, bM int32
	var bN, p, H, e, I, aF, bO, bP, bQ, q, aG, h, aH, bR, J, aI int32
	var K, bS, L, bT, bU, aJ, bV, aK, aL, aM, bW, bX, N, bY, O, bZ int32
	var P, b0, b1, b2, Q, aN, b3, b4, b5, b6, R, b7, S, b8, T, b9 int32
	var ca, cb, U, aO, cc, cd, aP, r, V, aQ, aR, ce, W, cf, cg, s int32
	var aS, X, aT, aU, ch, Y, t, Z, aV, aa, ci, ab, cj, ck, aW, cl int32
	var aX, aY, aZ, cm, ac, a0, ad, cn, ae, co, cp, a1, cq, a2, a3, a4 int32
	var cr, cs, a5, af, ct, ag, cu, ah, cv, cw, cx, ai, a6, cy, cz, cA int32
	var aj, a7, ak, cB, al, cC, cD, a8, cE, a9, ba, bb, bc, cF, cG, cH int32
	var bd, u, am, be, an, cI, ao, cJ, cK, bf, cL, bg, bh, bi, bj, cM int32
	var ap, cN, aq, cO, ar, cP, cQ, cR, as, bk, cS, cT, bl, f, cU, v int32
	var at, bm, au, cV, av, cW, cX, bn, cY, bo, bp, bq, br, cZ, bs, c0 int32
	var bt, c1 int32
	_, _, _, _, _, _, _, _, _, _, _ = bH, bT, b0, b9, cj, co, cv, cC, cJ, cP, cW
	i = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	m.StepsLeft = b - 1
	bv = Fn4910(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bx - 7 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	bl = 8593637
	m.StepsLeft = b - 1
	f = Fn595(m, bl, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != 0 {
		goto f
	}
	av = v
g:
	m.StepsLeft = b - 1
	cW = Fn4905(m, l0, av, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = av
	bp = bn
	bq = cY
h:
	if v != 0 {
		goto i
	}
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs&64 != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto c
	}
	if bs&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = a7 + 7
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cB) {
		a9 = aj
		ba = ak
		bb = a7
		goto m
	}
	al = ak
n:
	m.StepsLeft = b - 1
	cC = Fn4905(m, l0, al, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = al
	bb = cE
m:
	bc = a9 + bb
	cF = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(bc)+19)) = cF
	cG = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto o
	}
	ao = u
p:
	m.StepsLeft = b - 1
	cJ = Fn4905(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ao
	bh = bf
	bi = cL
q:
	if u != 0 {
		goto r
	}
s:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = cN + 1
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(cO) {
		as = aq
		bk = ap
		goto u
	}
	ar = aq
v:
	m.StepsLeft = b - 1
	cP = Fn4905(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar
	bk = cR
u:
	cS = 41
	*(*uint8)(unsafe.Add(a, uint32(as+bk+15))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = as
	goto c
d:
	w = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aw == 0 {
		d = w
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by&4 != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = bB * 24
	n = aB + 20
	z = aB
	o = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = base.B2i32(l == 0)
	if l == 0 {
		d = A
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bC != 0 {
		goto y
	}
	aC = o
z:
	B = 24
	l = l - B
	n = n + B
	z = z + B
	o = aC
	goto x
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto A
	}
	E = w
B:
	m.StepsLeft = b - 1
	bH = Fn4905(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = bJ
	F = E
C:
	bK = 91
	*(*uint8)(unsafe.Add(a, uint32(aD+F+15))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = F
	aE = g + 31
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	p = 0
	H = 1
	e = bN
	I = bM
	aF = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = ct + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(cu) {
		ai = ag
		a6 = af
		goto G
	}
	ah = ag
H:
	m.StepsLeft = b - 1
	cv = Fn4905(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah
	a6 = cx
G:
	cy = 93
	*(*uint8)(unsafe.Add(a, uint32(ai+a6+15))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ai
	goto c
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aw == ax {
		d = w
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = ax << 4
	x = bz
	y = i
	k = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(j == 0)
	if j == 0 {
		d = ay
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bA != 0 {
		goto J
	}
	az = k
K:
	aA = 16
	j = j - aA
	x = x + aA
	y = y + 1
	k = az
	goto I
J:
	if y != k {
		d = ay
		goto b
	}
	az = k + 1
	goto K
y:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if bD != 0 {
		d = A
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if bE != o {
		d = A
		goto b
	}
	aC = o + 1
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bG) {
		aD = C
		F = D
		goto C
	}
	E = D
	goto B
E:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bO&4 != 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = bQ
	aG = p
	h = bP
	aH = e + 24
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR != 0 {
		goto N
	}
	a5 = H
O:
	p = aG
	H = a5
	e = aH
	I = I - 1
	aF = h
	goto D
L:
	q = p
	aG = p + 1
	h = aF
	aH = e + 16
	goto M
N:
	if H&1 == 0 {
		goto P
	}
Q:
	if d == 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn5329(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a5 = 0
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aI + 2
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bS) {
		aK = J
		aL = K
		aM = aI
		goto U
	}
	L = K
V:
	m.StepsLeft = b - 1
	bT = Fn4905(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = L
	aM = bV
U:
	bW = 8236
	*(*uint16)(unsafe.Add(a, uint32(aK+aM)+16)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aL
	goto Q
T:
	L = 2
	goto V
R:
	if h != 0 {
		goto W
	}
	if q < 0 {
		goto X
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(cg)
	s = q
	aS = aE
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aS - 1
	aT = 10
	aU = base.I32_div_u_s(s, aT)
	ch = s - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ch)
	if 9 < uint32(s) {
		s = aU
		aS = X
		goto Y
	}
	Y = X
Z:
	t = aE - Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto aa
	}
	ab = t
ab:
	m.StepsLeft = b - 1
	cj = Fn4905(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = ab
	aY = aW
	aZ = cl
ac:
	if t != 0 {
		goto ad
	}
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = aX
af:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = a0 + 4
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cn) {
		a2 = ac
		a3 = ad
		a4 = a0
		goto ah
	}
	ae = ad
ai:
	m.StepsLeft = b - 1
	co = Fn4905(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = ae
	a4 = cq
ah:
	*(*int32)(unsafe.Add(a, uint32(a2+a4)+16)) = 540949792
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = a3
	goto S
W:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bZ) {
		Q = O
		aN = N
		goto ak
	}
	P = O
al:
	m.StepsLeft = b - 1
	b0 = Fn4905(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aN = b2
ak:
	b3 = 39
	*(*uint8)(unsafe.Add(a, uint32(Q+aN+15))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn4906(m, l0, h+16, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(b8) {
		U = S
		aO = R
		goto an
	}
	T = S
ao:
	m.StepsLeft = b - 1
	b9 = Fn4905(m, l0, T, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aO = cb
an:
	cc = 39
	*(*uint8)(unsafe.Add(a, uint32(U+aO+15))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = U
	goto af
aj:
	P = 1
	goto al
am:
	T = 1
	goto ao
X:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aP)
	r = aP - q
	V = g + 30
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 10
	aR = base.I32_div_u_s(r, aQ)
	ce = r - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ce)
	W = V - 1
	if 9 < uint32(r) {
		r = aR
		V = W
		goto ap
	}
	cf = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cf)
	Y = W
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aV + t
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ci) {
		aX = aa
		aY = Z
		aZ = aV
		goto ac
	}
	ab = aa
	goto ab
ad:
	base.MemoryCopy(m, aY+aZ+16, Y, t)
	goto ae
ag:
	ae = 4
	goto ai
F:
	ah = 1
	goto H
l:
	al = 7
	goto n
o:
	be = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = be + u
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(cI) {
		bg = an
		bh = am
		bi = be
		goto q
	}
	ao = an
	goto p
r:
	bj = 16
	base.MemoryCopy(m, bh+bi+bj, bd+bj, u)
	goto s
t:
	ar = 1
	goto v
f:
	bm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bm + v
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(cV) {
		bo = au
		bp = at
		bq = bm
		goto h
	}
	av = au
	goto g
i:
	br = 16
	base.MemoryCopy(m, bp+bq+br, f+br, v)
	goto j
k:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn5681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, S, aK, aL, T, u, f, n, aM, aN, aO, aP, aQ, aR int32
	var v, aS, aT, aU, aV, w, aW, U, V, aX, g, x, W, X, d, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8, a9, ba, bb, Z, bc int32
	var bd, o, be, bf, aa, bg, bh, bi, bj, bk, y, bl, bm, ab, z, bn int32
	var bo, bp, bq, A, br, bs, bt, bu, B, bv, bw, bx, by, ac, bz, bA int32
	var bB, ad, ae, bC, bD, bE, bF, bG, bH, bI, af, bJ, bK, h, bL, bM int32
	var bN, ag, bO, bP, C, bQ, bR, bS, bT, D, bU, ah, ai, aj, bV, bW int32
	var i, bX, bY, ak, bZ, b0, al, b1, b2, p, b3, b4, b5, E, b6, b7 int32
	var b8, b9, F, ca, cb, cc, cd, G, ce, cf, cg, ch, ci, cj, e, j int32
	var ck, am, an, H, I, ao, ap, cl, cm, aq, q, ar, r, as, cn, co int32
	var cp, cq, cr, cs, at, ct, au, av, cu, cv, cw, cx, J, cy, cz, cA int32
	var s, aw, cB, cC, cD, cE, cF, cG, cH, ax, K, L, cI, cJ, cK, cL int32
	var ay, cM, az, aA, cN, cO, aB, aC, cP, aD, cQ, aE, cR, cS, k, cT int32
	var cU, cV, N, cW, cX, cY, cZ, O, c0, c1, P, aF, aG, c2, c3, l int32
	var c4, c5, c6, Q, c7, c8, c9, da, R, db, aH, dc, t, dd, de, df int32
	var dg, dh, di, dj int32
	var dk, dl int64
	_, _, _ = bn, b6, cp
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ == 0 {
		goto w
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if aL != 0 {
		goto b
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = T + u*40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	switch aM {
	case 0:
		goto x
	case 1:
		goto g
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		g = n
		x = u
		W = T
		goto h
	default:
		P = n
		aF = u
	}
A:
	if aF <= 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aG == 0 {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = 0
	m.StepsLeft = b - 1
	Fn3107(m, aG, c2, c3, l, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if c5 == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 0
	if c6&16 == Q {
		R = Q
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	c8 = Fn490(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		R = Q
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	da = Fn491(m, c9)
	a = m.M
	b = m.StepsLeft
	R = da ^ 1
j:
	if R == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH <= 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = dc + aH*40
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if dd != P {
		goto d
	}
	dl = *(*int64)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(c))) = dl
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn97(m, P)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh - 1
	goto d
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
w:
	S = 0
	m.StepsLeft = b - 1
	Fn4371(m, S, 8508962, S)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(di+dj*40)+28)) = 0
	goto b
k:
	goto B
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = g
	aF = c1
	goto A
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al != 0 {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = 0
	m.StepsLeft = b - 1
	b6 = Fn112(m, b4, b5, f+36, 8458767, 11, c+16, E, E, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
E:
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b8 != 0 {
		goto F
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ci != 8 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if e == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, _consts[163]))
	if e == j {
		goto m
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ck&1 != 0 {
		goto G
	}
	aq = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(q == j)
	if q == j {
		r = ar
		goto e
	}
	if q != 0 {
		aq = q
		goto H
	}
	r = ar
e:
	as = r
I:
	if as != 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	cp = Fn498(m, co, 8435567, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ai != 0 {
		goto J
	}
	ak = ah
K:
	if ak != 1 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+b0*40)+28)) = 3
	goto b
n:
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	if bp != 0 {
		goto L
	}
M:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if by == 0 {
		goto f
	}
	ac = c + 32
	m.StepsLeft = b - 1
	bz = Fn4584(m, ac)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, ac)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bz == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad != -1 {
		goto N
	}
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch bC {
	case 0, 2:
		goto P
	case 1:
		goto Q
	default:
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if af != 0 {
		goto R
	}
S:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(bM+bN*40)+28)) = ag
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	if bO == ag {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
	if bP&16 == C {
		D = C
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bR = Fn490(m, bQ)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		D = C
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bT = Fn491(m, bS)
	a = m.M
	b = m.StepsLeft
	D = bT ^ 1
o:
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
T:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = bj + bk*40
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ab = 32
	z = 0
	m.StepsLeft = b - 1
	bn = Fn112(m, bl, bm, y+ab, 8458783, 11, c+ab, z, z, z)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto n
U:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = bf - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa == 0 {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = 0
	m.StepsLeft = b - 1
	Fn3107(m, Z, bc, bd, c+32, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto n
h:
	X = x * 40
	d = *(*int32)(unsafe.Add(a, uint32(W+X)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3 != x {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+X)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a8&-1008 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
p:
	if g != a5 {
		goto b
	}
	if a1 == -1 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+bb*40)+28)) = 1
	goto g
x:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aQ != 0 {
		goto X
	}
Y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(U+V*40)))
	g = aX
	x = V
	W = U
	goto h
X:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	if aR&16 == v {
		w = v
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aT = Fn490(m, aS)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		w = v
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aV = Fn491(m, aU)
	a = m.M
	b = m.StepsLeft
	w = aV ^ 1
q:
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto Y
W:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto p
V:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if bq&16 == A {
		B = A
		goto r
	}
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bs = Fn490(m, br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		B = A
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bu = Fn491(m, bt)
	a = m.M
	b = m.StepsLeft
	B = bu ^ 1
r:
	if B == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto M
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+bw*40)+28)) = 0
	goto b
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bH != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI+ae*40)+28)) = 0
	goto c
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad <= ae {
		goto aa
	}
	goto O
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bF+bG*40)+28)) = 2
	goto c
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+bE*40)+28)) = 3
	goto c
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 0
	m.StepsLeft = b - 1
	Fn3107(m, af, bJ, bK, h, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto S
J:
	aj = 1
	if uint32(aj) < uint32(ah-aj) {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = 0
	m.StepsLeft = b - 1
	Fn3107(m, ai, bV, bW, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = bY
	goto K
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = 0
	m.StepsLeft = b - 1
	Fn3107(m, al, b1, b2, c+16, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto E
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
	if b9&16 == F {
		G = F
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cb = Fn490(m, ca)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		G = F
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cd = Fn491(m, cc)
	a = m.M
	b = m.StepsLeft
	G = cd ^ 1
s:
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cg+ch*40)+28)) = 0
	goto c
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ct == at {
		goto ab
	}
	au = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(cr+cs*40)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cv = Fn4874(m, cu, av*40+80)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(e)+256))
	m.StepsLeft = b - 1
	J = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, e, c+16, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 40
	aw = cz + cA*s
	cB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dk
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cC+cD*s))) = J
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cE+cF*s)+24)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cG+cH*s)+28)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K <= 0 {
		goto t
	}
	L = ax + K*40
	cI = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if cI != 0 {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = cK + cL*40
	cM = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	aB = ay
	aC = cM
ad:
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = aC
	cP = *(*int32)(unsafe.Add(a, uint32(J)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	if aD != 0 {
		goto ae
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = 0
	m.StepsLeft = b - 1
	Fn3107(m, aE, cR, cS, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	if cU == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 0
	if cV&16 == N {
		O = N
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cX = Fn490(m, cW)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		O = N
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cZ = Fn491(m, cY)
	a = m.M
	b = m.StepsLeft
	O = cZ ^ 1
v:
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if am == 0 {
		goto af
	}
	an = am + 1
	H = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = an - 1
	ao = 0
	ap = base.B2i32(I != ao)
	if I == ao {
		r = ap
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+288))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+H)))
	if cm != j {
		an = I
		H = H + 4
		goto ag
	}
	r = ap
	goto e
af:
	as = 0
	goto I
ab:
	au = at
	goto ac
t:
	az = 40
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(ax+K*az)+32)) = aA
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = cN + cO*az
	aC = aA
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn6405(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var z, C, D, d, A, c, aJ, i, aK, k, E, aL, aM, s, R, S int32
	var T, U, V, l, t, F, u, W, X, Y, Z, g, aa, ab, aN, aO int32
	var aP, aQ, G, H, f, b, q, aR, aS, aT, ac, aU, ad, ae, aV, aW int32
	var B, v, n, I, aX, aY, w, af, ag, ah, ai, aj, o, x, J, y int32
	var ak, al, h, am, an, aZ, a0, a1, a2, K, L, j, N, ao, ap, aq int32
	var a3, O, ar, as, r, P, at, au, av, a4, Q, p, a5, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, a6, a7, aH, aI int32
	_, _, _, _, _, _, _ = aL, aO, aS, aV, aX, a0, a6
	if l0 == 0 {
		goto b
	}
	z = l0 - 8
	C = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	D = C & -8
	d = z + D
	if C&1 != 0 {
		f = D
		b = z
		goto a
	}
	if C&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aJ = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[166]))
	if aK != c {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[167])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
b:
	m.StepsLeft = e
	return
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto b
	}
	if q&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(f+b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	r = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	P = r << 2
	at = *(*int32)(unsafe.Add(a, _consts[168]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto n
	}
	if r != 31 {
		goto o
	}
	av = 0
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	Q = j << (uint(av) % 32)
	p = a4
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a5&-8 == j {
		goto r
	}
	aw = p + int32(uint32(Q)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		Q = Q << 1
		p = ax
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 24
	az = p
	aA = 8
s:
	aC = aA
	aD = b
	aE = ay
	aF = az
	aG = b
t:
	*(*int32)(unsafe.Add(a, uint32(aE+b))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aC+b))) = aG
	a6 = 28079036
	a7 = *(*int32)(unsafe.Add(a, _consts[170]))
	aH = a7 - 1
	if aH != 0 {
		goto u
	}
	aI = -1
v:
	*(*int32)(unsafe.Add(a, _consts[170])) = aI
	goto b
d:
	if s == 0 {
		f = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[169])))
	if aN == c {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c == aQ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
y:
	if g == 0 {
		f = i
		b = c
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto A
	}
B:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		f = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	f = i
	b = c
	goto a
C:
	g = 0
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	f = i
	b = c
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) <= 255 {
		goto E
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S != 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto C
	}
	U = T
	V = c + 16
H:
	t = U
	u = V
	l = t
	F = u
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if W != 0 {
		t = W
		u = l + 20
		l = t
		F = u
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		t = X
		u = l + 16
		l = t
		F = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = l
	goto d
E:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != E {
		goto D
	}
	aL = 28079004
	aM = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	f = i
	b = c
	goto a
F:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	g = k
	goto d
G:
	U = S
	V = c + 20
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[169]))) = g
	if g != 0 {
		goto z
	}
	aO = 28079008
	aP = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[168])) = aP & base.I32_rotl(int32(-2), aa)
	f = i
	b = c
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(v+b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ae {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169])))
	if aZ == d {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
K:
	if h == 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 0 {
		goto M
	}
N:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto c
O:
	h = 0
	goto e
i:
	aR = *(*int32)(unsafe.Add(a, _consts[172]))
	if aR == d {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, _consts[166]))
	if ae == d {
		goto Q
	}
	v = q&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= 255 {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto O
	}
	ai = ah
	aj = d + 16
U:
	x = ai
	y = aj
	o = x
	J = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ak != 0 {
		x = ak
		y = o + 20
		o = x
		J = y
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 0 {
		x = al
		y = o + 16
		o = x
		J = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	h = o
	goto e
P:
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	aS = 28079016
	aT = *(*int32)(unsafe.Add(a, _consts[173]))
	ac = aT + f
	*(*int32)(unsafe.Add(a, _consts[173])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[166]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = ad
	*(*int32)(unsafe.Add(a, _consts[166])) = ad
	m.StepsLeft = e
	return
Q:
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	aV = 28079012
	aW = *(*int32)(unsafe.Add(a, _consts[167]))
	B = aW + f
	*(*int32)(unsafe.Add(a, _consts[167])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
	*(*int32)(unsafe.Add(a, uint32(B+b))) = B
	m.StepsLeft = e
	return
R:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
		*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
		goto c
	}
	aX = 28079004
	aY = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto c
S:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	h = n
	goto e
T:
	ai = ag
	aj = d + 20
	goto U
I:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169]))) = h
	if h != 0 {
		goto L
	}
	a0 = 28079008
	a1 = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[168])) = a1 & base.I32_rotl(int32(-2), am)
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = h
	goto N
k:
	N = j & 248
	ao = N + 28079044
	ap = *(*int32)(unsafe.Add(a, _consts[171]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	O = a3
W:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	m.StepsLeft = e
	return
V:
	*(*int32)(unsafe.Add(a, _consts[171])) = int32(int64(aq) | int64(ap))
	O = ao
	goto W
l:
	ar = base.I32_clz(int32(uint32(j) >> 8))
	as = 1
	r = int32(uint32(j)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
	goto m
r:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aC = 24
	aD = p
	aE = 8
	aF = aB
	aG = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169]))) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 28079308
	aA = 8
	goto s
o:
	av = 25 - int32(uint32(r)>>1)
	goto p
u:
	aI = aH
	goto v
}
func Fn6408(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var d, O, z, i, c, ax, k, B, ay, az, r, P, Q, R, S, T int32
	var C, s, l, t, U, V, W, X, g, Y, Z, aA, aB, aC, aD, D int32
	var E, b, f, u, aE, aF, aG, aa, aH, ab, ac, aI, aJ, A, v, n int32
	var F, aK, aL, w, ad, ae, af, ag, ah, G, x, o, y, ai, aj, h int32
	var ak, al, aM, aN, aO, aP, H, I, j, J, am, an, ao, aQ, K, ap int32
	var aq, q, L, ar, as, at, aR, p, N, aS, au, av, aw int32
	_, _, _, _, _, _ = ay, aB, aF, aI, aK, aN
	d = l0 + l1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O&1 != 0 {
		b = l0
		f = l1
		goto a
	}
	if O&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + l1
	c = l0 - z
	ax = *(*int32)(unsafe.Add(a, _consts[166]))
	if c != ax {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 3
	if W&X != X {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W & -2
	*(*int32)(unsafe.Add(a, _consts[167])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
	m.StepsLeft = e
	return
c:
	m.StepsLeft = e
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u & -2
	*(*int32)(unsafe.Add(a, uint32(b+f))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 1
	j = f
j:
	if uint32(j) <= 255 {
		goto k
	}
	if uint32(j) <= 16777215 {
		goto l
	}
	q = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	L = q << 2
	ar = *(*int32)(unsafe.Add(a, _consts[168]))
	as = int32(1) << (uint(q) % 32)
	if ar&as == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	at = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[169])))
	p = aR
	N = j << (uint(at) % 32)
q:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS&-8 == j {
		goto r
	}
	au = p + int32(uint32(N)>>29)&4
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av != 0 {
		p = av
		N = N << 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(au+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	m.StepsLeft = e
	return
d:
	if r == 0 {
		b = c
		f = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = Y << 2
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[169])))
	if aA == c {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if c == aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
u:
	if g == 0 {
		b = c
		f = i
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto w
	}
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E == 0 {
		b = c
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = g
	b = c
	f = i
	goto a
y:
	g = 0
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	b = c
	f = i
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= 255 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c != k {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R == 0 {
		goto y
	}
	S = R
	T = c + 16
D:
	s = T
	t = S
	C = s
	l = t
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U != 0 {
		s = l + 20
		t = U
		C = s
		l = t
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V != 0 {
		s = l + 16
		t = V
		C = s
		l = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	g = l
	goto d
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != B {
		goto z
	}
	ay = 28079004
	az = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = az & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	b = c
	f = i
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	g = k
	goto d
C:
	S = Q
	T = c + 20
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[169]))) = g
	if g != 0 {
		goto v
	}
	aB = 28079008
	aC = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[168])) = aC & base.I32_rotl(int32(-2), Y)
	b = c
	f = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = g
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b+v))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ac {
		j = v
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	al = ak << 2
	aM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[169])))
	if aM == d {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
G:
	if h == 0 {
		goto b
	}
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != 0 {
		goto I
	}
J:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = h
	goto b
K:
	h = 0
	goto e
i:
	aE = *(*int32)(unsafe.Add(a, _consts[172]))
	if aE == d {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[166]))
	if ac == d {
		goto M
	}
	v = u&-8 + f
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) <= 255 {
		goto N
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ae != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if af == 0 {
		goto K
	}
	ag = af
	ah = d + 16
Q:
	x = ah
	y = ag
	G = x
	o = y
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ai != 0 {
		x = o + 20
		y = ai
		G = x
		o = y
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aj != 0 {
		x = o + 16
		y = aj
		G = x
		o = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	h = o
	goto e
L:
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	aF = 28079016
	aG = *(*int32)(unsafe.Add(a, _consts[173]))
	aa = aG + f
	*(*int32)(unsafe.Add(a, _consts[173])) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa | 1
	aH = *(*int32)(unsafe.Add(a, _consts[166]))
	if b != aH {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = ab
	*(*int32)(unsafe.Add(a, _consts[166])) = ab
	m.StepsLeft = e
	return
M:
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	aI = 28079012
	aJ = *(*int32)(unsafe.Add(a, _consts[167]))
	A = aJ + f
	*(*int32)(unsafe.Add(a, _consts[167])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
	*(*int32)(unsafe.Add(a, uint32(b+A))) = A
	m.StepsLeft = e
	return
N:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
		goto b
	}
	aK = 28079004
	aL = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = aL & base.I32_rotl(int32(-2), int32(uint32(u)>>3))
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	h = n
	goto e
P:
	ag = ae
	ah = d + 20
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[169]))) = h
	if h != 0 {
		goto H
	}
	aN = 28079008
	aO = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[168])) = aO & base.I32_rotl(int32(-2), ak)
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = h
	goto J
k:
	J = j & 248
	am = J + 28079044
	an = *(*int32)(unsafe.Add(a, _consts[171]))
	ao = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if an&ao == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	K = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = e
	return
R:
	*(*int32)(unsafe.Add(a, _consts[171])) = int32(int64(ao) | int64(an))
	K = am
	goto S
l:
	ap = base.I32_clz(int32(uint32(j) >> 8))
	aq = 1
	q = int32(uint32(j)>>(uint(38-ap)%32))&aq | ap<<(uint(aq)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[169]))) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = int32(int64(ar) | int64(as))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 28079308
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	m.StepsLeft = e
	return
o:
	at = 25 - int32(uint32(q)>>1)
	goto p
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto c
}
