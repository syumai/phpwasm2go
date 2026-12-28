package p66

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p60"
	"unsafe"
)

func Fn1615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ad, f, ae, E, af, q, ag, F, G, ah, ai, aj, r, c, ak int32
	var al, am, an, i, ao, ap, aq, ar, H, as, at, au, av, I, aw, ax int32
	var ay, az, J, aA, aB, aC, aD, aE, aF, K, g, L, aG, N, aH, aI int32
	var h, aJ, aK, aL, aM, e, aN, j, O, aO, P, aP, aQ, aR, aS, Q int32
	var s, aT, aU, aV, k, t, aW, aX, aY, aZ, u, a0, a1, a2, l, v int32
	var a3, w, a4, a5, a6, n, a7, a8, a9, o, x, ba, bb, bc, bd, be int32
	var R, bf, bg, bh, bi, bj, bk, S, T, U, bl, bm, bn, bo, bp, bq int32
	var p, br, bs, V, bt, W, bu, bv, bw, bx, y, by, bz, bA, bB, z int32
	var bC, bD, bE, bF, A, bG, bH, bI, bJ, B, bK, bL, bM, bN, C, X int32
	var bO, Y, Z, aa, ab, bP, d int32
	var bQ, bR, ac, bS, bT, bU float64
	D = 0
	ad = m.G0
	f = ad - 16
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto i
	}
	q = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 4 {
		goto j
	}
	G = 1
	m.StepsLeft = b - 1
	ah = Fn9638(m, q, f+12, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		Y = 9
		Z = q
		aa = G
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = aj
k:
	c = l0 - -64
	switch r - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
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
	case 8:
		goto t
	case 9:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	X = 2
	m.StepsLeft = b - 1
	Fn9113(m, 0, X, 9037727, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	d = X
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	d = 2
	goto a
f:
	ab = 0
	m.StepsLeft = b - 1
	Fn9614(m, Y, aa, ab, ab, Z)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto c
i:
	E = 2
	m.StepsLeft = b - 1
	Fn9613(m, E, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		Y = 1
		Z = D
		aa = D
		goto f
	}
b:
	m.StepsLeft = b
	return
j:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	r = F
	goto k
y:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bK == 4 {
		goto A
	}
	m.StepsLeft = b - 1
	bM = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	C = bM
B:
	if 2147483 < uint32(C) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = C * 1000
	d = 3
	goto a
x:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bG == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	bI = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	B = bI
D:
	if 2147483 < uint32(B) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = B * 1000
	d = 3
	goto a
w:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bC == 4 {
		goto E
	}
	m.StepsLeft = b - 1
	bE = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	A = bE
F:
	if 6 < uint32(A) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = A
	d = 3
	goto a
v:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if by == 4 {
		goto G
	}
	m.StepsLeft = b - 1
	bA = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	z = bA
H:
	if z < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = z
	d = 3
	goto a
p:
	W = 2
	if l3 == 0 {
		d = W
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bu == 4 {
		goto I
	}
	m.StepsLeft = b - 1
	bw = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	y = bw
J:
	if 3 < uint32(y) {
		d = W
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l3)+10)) = uint16(y)
	d = 3
	goto a
o:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bn == 4 {
		goto K
	}
	m.StepsLeft = b - 1
	bp = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	p = bp
L:
	switch p {
	case 0:
		goto M
	default:
	case 3:
		goto N
	}
	V = 2
	if uint32(V) < uint32(p) {
		d = V
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bt | p
	d = 3
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bf != 47 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bg <= 0 {
		goto c
	}
g:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bh == 4 {
		goto O
	}
	m.StepsLeft = b - 1
	bj = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	S = bj
P:
	T = base.B2i32(0 < S)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	U = 3
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+167)))
	if bl == T {
		d = U
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bm == 0 {
		d = U
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	goto c
n:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aQ == 5 {
		goto Q
	}
	m.StepsLeft = b - 1
	bR = Fn11868(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ac = bR
R:
	m.StepsLeft = b - 1
	Fn694(m, l2, ac)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Q = 3
	if l3 == 0 {
		d = Q
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+20))
	k = aU
	t = aV
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto T
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[1])))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	l = a1
	v = a2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto V
	}
	d = Q
	goto a
m:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if g != 0 {
		goto W
	}
X:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	aL = Fn11869(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	e = aL
h:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aN != 0 {
		goto Z
	}
	j = 3
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O&64 != 0 {
		d = j
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aO - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		d = j
		goto a
	}
	if O&128 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	d = j
	goto a
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 4 {
		goto ab
	}
	m.StepsLeft = b - 1
	aE = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	K = aE
ac:
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = K
	d = 3
	goto a
z:
	m.StepsLeft = b - 1
	aA = Fn11883(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+100)) = uint8(aA)
	d = 3
	goto a
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 4 {
		goto ad
	}
	m.StepsLeft = b - 1
	ay = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	J = ay
ae:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = 0
	d = 3
	goto a
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 4 {
		goto af
	}
	m.StepsLeft = b - 1
	au = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	I = au
ag:
	*(*uint8)(unsafe.Add(a, uint32(l2)+166)) = uint8(base.B2i32(I != 0))
	d = 3
	goto a
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto ah
	}
	m.StepsLeft = b - 1
	aq = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	H = aq
ai:
	*(*uint8)(unsafe.Add(a, uint32(l2)+165)) = uint8(base.B2i32(H != 0))
	d = 3
	goto a
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto aj
	}
	m.StepsLeft = b - 1
	am = Fn11856(m, c, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	i = am
ak:
	if base.B2i32(int32(1)<<(uint(i)%32)&19 == 0)|base.B2i32(4 < uint32(i)) != 0 {
		d = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = i
	d = 3
	goto a
aj:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	i = al
	goto ak
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ap
	goto ai
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	I = at
	goto ag
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ax
	goto ae
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aD
	goto ac
W:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	if L&128 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = 0
	goto X
al:
	m.StepsLeft = b - 1
	Fn26300(m, g)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aJ&64 != 0 {
		e = h
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
	e = h
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = e
	d = 3
	goto a
aa:
	m.StepsLeft = b - 1
	Fn26300(m, e)
	a = m.M
	b = m.StepsLeft
	d = j
	goto a
Q:
	bQ = *(*float64)(unsafe.Add(a, uint32(c)))
	ac = bQ
	goto R
T:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if aW != 0 {
		goto am
	}
an:
	k = k + (aT<<1&8 ^ 24)
	t = t - 1
	goto S
am:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	bS = *(*float64)(unsafe.Add(a, uint32(aY)+40))
	m.StepsLeft = b - 1
	Fn694(m, aX, bS)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto an
V:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if a3 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bT = *(*float64)(unsafe.Add(a, uint32(a5)+40))
	m.StepsLeft = b - 1
	Fn694(m, a4, bT)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if n == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = a8
	x = a9
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if ba != 0 {
		goto ap
	}
aq:
	o = o + (a7<<1&8 ^ 24)
	x = x - 1
	goto ao
d:
	l = l + (a0<<1&8 ^ 24)
	v = v - 1
	goto U
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	bU = *(*float64)(unsafe.Add(a, uint32(bd)+40))
	m.StepsLeft = b - 1
	Fn694(m, bc, bU)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto aq
O:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	S = bi
	goto P
N:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bs & -3
	d = 3
	goto a
M:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = br & -2
	d = 3
	goto a
K:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	p = bo
	goto L
I:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	y = bv
	goto J
G:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	z = bz
	goto H
E:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	A = bD
	goto F
C:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bH
	goto D
A:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	C = bL
	goto B
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, bF, o, c, aA, d, g, aB, e, J, aC, K, bG, bH, L, N int32
	var aD, bI, aE, aF, O, j, bJ, bK, bL, aG, bM, bN, bO, aH, aI, P int32
	var k, u, E, aJ, h, aK, bP, Q, aL, aM, p, v, aN, aO, R, q int32
	var w, bQ, bR, aP, aQ, aR, aS, aT, aU, S, T, U, aV, aW, aX, aY int32
	var bS, l, V, n, x, F, aZ, i, a0, bT, W, a1, a2, r, y, a3 int32
	var a4, X, s, z, bU, bV, a5, a6, a7, a8, a9, ba, Y, Z, aa, bb int32
	var bc, bd, be, bf, ab, bW, bX, bY, bZ, b0, b1, b2, ac, bg, A, ad int32
	var ae, G, b3, b4, b5, bh, b6, b7, bi, bj, b8, bk, af, b9, bl, ca int32
	var bm, bn, cb, bo, cc, bp, H, bq, B, ag, ah, br, cd, bs, bt, I int32
	var t, ce, bu, bv, bw, cf, ai, aj, ak, cg, bx, by, al, ch, am, an int32
	var ao, ci, bz, ap, C, cj, D, ck, cl, cm, aq, ar, bA, cn, bB, bC int32
	var as, co, at, au, av, cp, bD, bE, aw, ax, cq, cr, f, cs, ct, ay int32
	az = 0
	bF = m.G0
	o = bF - 16
	m.G0 = o
	c = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if c == az {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8425157
	if l3 != 0 {
		goto z
	}
	d = o + 8
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8579886
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8398506
	if l2 != 0 {
		goto B
	}
	g = o + 12
C:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if uint32(aA) < uint32(aB) {
		goto D
	}
	e = aB
E:
	J = e + 1
	aC = J << 2
	m.StepsLeft = b - 1
	K = Fn9582(m, 1, aC)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	L = c
	N = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto H
	}
	aE = 1
I:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE != 0 {
		goto J
	}
	if uint32(e) < 4 {
		l = j
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bM != 239 {
		l = j
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bN != 187 {
		l = j
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bO != 191 {
		l = j
		goto f
	}
	aH = 3
	aI = e - aH
	P = 0
	if j != 0 {
		goto K
	}
L:
	k = P
	u = P
	E = P
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aI) <= uint32(k) {
		goto l
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c+aH+k))))
	h = aJ & 255
	if 0 <= aJ {
		goto N
	}
	if h&64 == 0 {
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[2]))))
	if aL == 241 {
		goto g
	}
	if h&32 == 0 {
		goto O
	}
	if h&16 == 0 {
		goto P
	}
	if h&8 == 0 {
		goto Q
	}
	aM = 4
	if h&aM == 0 {
		p = aM
		v = 3
		goto i
	}
	if h&2 != 0 {
		goto g
	}
	p = 5
	v = 1
i:
	aN = int32(uint32(aL)>>3) & 30
	aO = p + k
	R = h & v
	q = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != q {
		goto S
	}
	aP = 1
	if j == 0 {
		S = aO
		T = u
		U = aP
		goto m
	}
	aQ = R
	aR = aO
	aS = u
	aT = aP
T:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(j+aU<<2))) = aQ
	S = aR
	T = aS
	U = aT
m:
	k = S + 1
	u = T
	E = U
	goto M
k:
	m.G0 = o + 16
	m.StepsLeft = b
	return ay
y:
	ay = 0
	goto k
z:
	d = l3
	goto A
B:
	g = l2
	goto C
D:
	e = aA
	goto E
c:
	m.StepsLeft = b
	return 0
a:
	if g != o+12 {
		ay = f
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	Fn9526(m, cs)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	ay = f
	goto k
F:
	m.StepsLeft = b - 1
	Fn3424(m, l0, aC)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	f = 1
	goto a
U:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + O
	*(*int32)(unsafe.Add(a, uint32(K+aF<<2))) = aD
	L = L + O
	N = N - O
	goto G
H:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[3]))))
	if bI == 1 {
		goto U
	}
	aE = 0
	goto I
J:
	if uint32(e) < 5 {
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bJ != 43 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bK != 47 {
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bL != 118 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch aG - 43 {
	case 0, 4:
		goto V
	case 1, 2, 3:
		goto d
	default:
	}
	if 2 <= uint32(aG-56) {
		goto d
	}
V:
	if j != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8956482
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8956459
	f = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8896874
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8645241
	f = 1
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto X
b:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	ai = c
	aj = e
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != 0 {
		goto Z
	}
	bx = 1
aa:
	if bx != 0 {
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	am = e
	an = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8896848
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8455732
	f = 1
	goto a
n:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	B = 2
	ag = bq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = B + 1
	if uint32(ah) < uint32(e) {
		goto af
	}
	if H != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8617410
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8754930
	f = 1
	goto a
o:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cc != 254 {
		goto b
	}
	bp = bo
	H = 1
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9018795
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8954242
	f = 1
	goto a
f:
	V = 0
	if l != 0 {
		goto ai
	}
aj:
	n = V
	x = V
	F = V
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(n) {
		goto p
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(c+n))))
	i = aZ & 255
	if 0 <= aZ {
		goto al
	}
	if i&64 == 0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[2]))))
	if a1 == 241 {
		goto h
	}
	if i&32 == 0 {
		goto am
	}
	if i&16 == 0 {
		goto an
	}
	if i&8 == 0 {
		goto ao
	}
	a2 = 4
	if i&a2 == 0 {
		r = a2
		y = 3
		goto j
	}
	if i&2 != 0 {
		goto h
	}
	r = 5
	y = 1
j:
	a3 = int32(uint32(a1)>>3) & 30
	a4 = r + n
	X = i & y
	s = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != s {
		goto aq
	}
	a5 = 1
	if l == 0 {
		Y = a4
		Z = x
		aa = a5
		goto q
	}
	a6 = X
	a7 = a4
	a8 = x
	a9 = a5
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(l+ba<<2))) = a6
	Y = a7
	Z = a8
	aa = a9
q:
	n = Y + 1
	x = Z
	F = aa
	goto ak
r:
	if 0 < aY {
		goto ah
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	l = bS
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto L
g:
	aY = -1
	goto r
s:
	aY = aX
	goto r
as:
	if E != 0 {
		goto at
	}
	aV = 1
au:
	if u != 0 {
		goto av
	}
	aW = aV
aw:
	aX = aW
	goto s
l:
	goto as
N:
	aK = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	if bP != aK {
		goto ax
	}
	Q = u
ay:
	if j != 0 {
		aQ = h
		aR = k
		aS = Q
		aT = E
		goto T
	}
	S = k
	T = Q
	U = E
	goto m
ax:
	Q = aK
	goto ay
O:
	p = 1
	v = 31
	goto i
P:
	p = 2
	v = 15
	goto i
Q:
	p = 3
	v = 7
	goto i
S:
	if uint32(aI) <= uint32(q+(k+1)) {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(q+(k+(c+4))))))
	if q == 0 {
		goto az
	}
aA:
	if w&64|base.B2i32(0 <= base.I32_extend8_s(w)) != 0 {
		aX = -1
		goto s
	}
	R = w&63 | R<<6
	q = q + 1
	goto R
az:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))))
	if uint32(w) < uint32(bQ) {
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[5]))))
	if uint32(bR) < uint32(w) {
		goto g
	}
	goto aA
at:
	aV = 2
	goto au
av:
	aW = 0
	goto aw
t:
	if 2 <= be {
		goto aB
	}
	if 4 <= uint32(e) {
		goto aC
	}
	if uint32(e) < 2 {
		goto b
	}
e:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bm = ca
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bm&255 - 254 {
	case 0:
		goto aE
	case 1:
		bo = bn
		goto o
	default:
		goto b
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto aj
h:
	be = -1
	goto t
u:
	be = bd
	goto t
aF:
	if F != 0 {
		goto aG
	}
	bb = 1
aH:
	if x != 0 {
		goto aI
	}
	bc = bb
aJ:
	bd = bc
	goto u
p:
	goto aF
al:
	a0 = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
	if bT != a0 {
		goto aK
	}
	W = x
aL:
	if l != 0 {
		a6 = i
		a7 = n
		a8 = W
		a9 = F
		goto ar
	}
	Y = n
	Z = W
	aa = F
	goto q
aK:
	W = a0
	goto aL
am:
	r = 1
	y = 31
	goto j
an:
	r = 2
	y = 15
	goto j
ao:
	r = 3
	y = 7
	goto j
aq:
	if uint32(e) <= uint32(s+(n+1)) {
		goto p
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(s+(n+(c+1))))))
	if s == 0 {
		goto aM
	}
aN:
	if z&64|base.B2i32(0 <= base.I32_extend8_s(z)) != 0 {
		bd = -1
		goto u
	}
	X = z&63 | X<<6
	s = s + 1
	goto ap
aM:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	if uint32(z) < uint32(bU) {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[5]))))
	if uint32(bV) < uint32(z) {
		goto h
	}
	goto aN
aG:
	bb = 2
	goto aH
aI:
	bc = 0
	goto aJ
aB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8954801
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8954242
	f = 1
	goto a
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 0 {
		goto aO
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0 != 0 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if b1 != 254 {
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if b2 != 255 {
		goto e
	}
	ac = 0
aP:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	A = bg
	ad = 4
	ae = az
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A+7) < uint32(e) {
		goto aR
	}
	if ac != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8617443
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8754983
	f = 1
	goto a
aO:
	if ab != 255 {
		bm = ab
		goto aD
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW != 254 {
		goto aT
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bY != 0 {
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bZ != 0 {
		goto e
	}
	ac = 1
	goto aP
aT:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = bX
	goto o
aR:
	if ac == 0 {
		goto aU
	}
	bh = A + c
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(bh+4))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+6))))
	bi = b6 | b7<<16
	bj = c + (ad | 3)
aV:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(bf+ae<<2))) = b8<<24 | bi
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(bf+bk<<2-4)))
	if af == 65534 {
		goto e
	}
	if uint32(af) <= 127 {
		goto aW
	}
aX:
	bl = 4
	A = A + bl
	ad = ad + bl
	ae = bk
	goto aQ
aU:
	G = A + c
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	bi = b3<<8 | b4 | b5<<16
	bj = G + 4
	goto aV
aW:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))))
	if b9 != 1 {
		goto e
	}
	goto aX
aS:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8617512
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8727168
	f = 1
	goto a
aE:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cb != 255 {
		goto b
	}
	bp = bn
	H = 0
	goto n
af:
	if H != 0 {
		goto aY
	}
	br = ah
aZ:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+br))))
	if H != 0 {
		goto a0
	}
	bs = B
a1:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+bs))))
	I = cd | bt<<8
	if base.B2i32(65533 < uint32(I))|base.B2i32(uint32(I-64976) < 32) != 0 {
		goto b
	}
	if ag != 0 {
		goto a2
	}
	t = I
a3:
	if uint32(t) <= 127 {
		goto a4
	}
a5:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(bp+bu<<2))) = t
	bv = t & -1024
	if bv == 56320 {
		goto b
	}
	if bv == 55296 {
		goto a6
	}
	bw = 0
a7:
	B = B + 2
	ag = bw
	goto ae
aY:
	br = B
	goto aZ
a0:
	bs = ah
	goto a1
a2:
	if bt&252 != 220 {
		goto b
	}
	t = ag<<10 + I - -8192
	goto a3
a4:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))))
	if ce != 1 {
		goto b
	}
	goto a5
a6:
	bw = t - 55295
	goto a7
ag:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8617476
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8727115
	f = 1
	goto a
v:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = by + al
	*(*int32)(unsafe.Add(a, uint32(cf+by<<2))) = ak
	ai = ai + al
	aj = aj - al
	goto Y
Z:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 159 < uint32(ak) {
		goto v
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[3]))))
	if cg == 1 {
		goto v
	}
	bx = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8949681
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8991219
	f = 1
	goto a
a8:
	m.StepsLeft = b - 1
	C = Fn9574(m, J)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto c
	}
	if C != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn3424(m, l0, J)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
	f = 1
	goto a
ad:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if uint32(ao) <= 159 {
		goto ba
	}
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + ap
	*(*int32)(unsafe.Add(a, uint32(ch+bz<<2))) = ao
	am = am - ap
	an = an + ap
	goto ac
ba:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[3]))))
	if ci&-3 != 1 {
		goto a8
	}
	goto bb
a9:
	D = 0
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != e {
		goto bd
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aq = C
	ar = e
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		goto bf
	}
	bB = 1
bg:
	if bB != 0 {
		goto bh
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	at = C
	au = e
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au != 0 {
		goto bj
	}
	bD = 1
bk:
	if bD != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8398506
	ax = 0
w:
	m.StepsLeft = b - 1
	Fn9526(m, C)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	f = ax
	goto a
bd:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(D+c))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(D+C))) = uint8(cl)
	D = D + 1
	goto bc
bm:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + as
	*(*int32)(unsafe.Add(a, uint32(cm+bC<<2))) = bA
	aq = aq + as
	ar = ar - as
	goto be
bf:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[3]))))
	if cn == 1 {
		goto bm
	}
	bB = 0
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8923010
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8821834
	ax = 1
	goto w
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + aw
	*(*int32)(unsafe.Add(a, uint32(co+bE<<2))) = av
	at = at + aw
	au = au - aw
	goto bi
bj:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if 159 < uint32(av) {
		goto x
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[3]))))
	if cp == 1 {
		goto x
	}
	bD = 0
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8922996
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8821834
	ax = 1
	goto w
}
func Fn4487(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aq, c, ar, as, at, au, I, J, av, aw, ax, t, u, ay, K int32
	var L, N, v, w, x, az, aA, O, P, aB, aC, aD, Q, e, i, aE int32
	var k, l, aF, f, y, aG, d, aH, R, p, aI, z, g, aJ, aK, A int32
	var aL, aM, aN, aO, S, T, aP, aQ, aR, aS, U, V, aT, aU, aV, n int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, B, be, C, bf, W, X, bg, bh, bi, Y, Z, aa, o, bj int32
	var bk, q, bl, bm, bn, D, ab, ac, bo, ad, ae, af, ag, bp, bq, br int32
	var bs, bt, bu, r, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, E, bM, bN, bO, bP, bQ, bR, bS, ah, ai, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, F, b4, b5, j, b6, b7 int32
	var b8, b9, aj, ak, ca, cb, s, cc, G, cd, al, H, ce, cf, cg, ch int32
	var ci, am, cj, ck, an, cl int32
	var cm, cn, ao, co, cp int64
	var ap float64
	_, _, _, _, _, _ = aI, aN, bs, bR, ca, cj
	h = 0
	aq = m.G0
	c = aq - 320
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+319)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = h
	m.StepsLeft = b - 1
	Fn4266(m, h)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c+I))) = c + 308
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 304
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 300
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 319
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 312
	if at == 8 {
		goto k
	}
	J = 0
l:
	m.StepsLeft = b - 1
	av = Fn9652(m, as, J, 9052114, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+300))
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = t - 16
	m.StepsLeft = b - 1
	Fn4266(m, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = t - 8
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		goto m
	}
	an = 0
	m.StepsLeft = b - 1
	Fn12111(m, an, 8709757, an)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	m.G0 = c + 320
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	J = l0 + I
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+312))
	v = 0
	w = h
	x = 21792144
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(w == 0)&base.B2i32(uint32(v) < 8) != 0 {
		goto o
	}
	if w == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if O == 0 {
		goto q
	}
	Q = O
	e = L
	i = N
r:
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 25677816
	k = int32(*(*int8)(unsafe.Add(a, uint32(c)+319)))
	l = c + 32
	m.StepsLeft = b - 1
	Fn22002(m, l, Q)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = c + 236
	y = 0
	aG = m.G0
	d = aG - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = y
	aH = m.G0
	R = 16
	p = aH - R
	m.G0 = p
	m.StepsLeft = b - 1
	aI = Fn26078(m, p)
	a = m.M
	b = m.StepsLeft
	cm = *(*int64)(unsafe.Add(a, uint32(p)))
	cn = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + R
	ao = 1000
	co = base.I64_div_s(cn, ao)
	ap = base.F64_convert_i64_s(cm*ao + co)
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = z
	if base.B2i32(int32(1)<<(uint(i)%32)&280 == z)|base.B2i32(8 < uint32(i)) == z {
		goto s
	}
	if uint32(i-5) <= 1 {
		goto t
	}
	switch i - 1 {
	case 0, 6:
		goto u
	case 1:
		goto v
	default:
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	v = v + 1
	w = base.B2i32(az == N)
	x = x + 4
	goto n
p:
	m.StepsLeft = b - 1
	Fn4273(m, u, 1, 8702103)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	m.StepsLeft = b - 1
	P = Fn4278(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = P
	aC = *(*int32)(unsafe.Add(a, uint32(c)+312))
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	Q = P
	e = aD
	i = aC
	goto r
b:
	m.G0 = d + 96
	m.StepsLeft = b - 1
	ca = Fn21984(m, l)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+240)))
	if s&17 != 0 {
		G = 0
		goto e
	}
	if s&2 != 0 {
		G = c + 242
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+252))
	G = cc
e:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if s < 0 {
		goto x
	}
	al = s >> 5
y:
	H = t - 12
	m.StepsLeft = b - 1
	ce = Fn4262(m, G, al, H)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, _consts[8])) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < ch {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ce
	am = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	m.StepsLeft = b - 1
	cj = Fn23021(m, c+236)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto d
c:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if b9 <= 0 {
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aj&1 != 0 {
		goto B
	}
	ak = aj & 30
C:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ak)
	goto b
f:
	if i == 3 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn25420(m, g, F, f, d+84)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	j = g
	goto c
E:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	m.StepsLeft = b - 1
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+52))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	F = bY + b2
	goto f
g:
	m.StepsLeft = b - 1
	o = Fn25497(m, l, d+84)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if bk <= 0 {
		goto F
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ah&1 != 0 {
		goto G
	}
	ai = ah & 30
H:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ai)
	if o == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
v:
	if k != 0 {
		goto I
	}
	Z = 2
J:
	aa = Z
	goto g
s:
	m.StepsLeft = b - 1
	g = Fn25415(m, l, d+84)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aK <= 0 {
		goto K
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if U&1 != 0 {
		goto L
	}
	V = U & 30
M:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(V)
	if g == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
K:
	switch i - 3 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto w
	case 5:
		A = y
	}
h:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, g, A, e, ap, f, d+80)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if S == 1 {
		goto P
	}
	T = 0
Q:
	if T != 0 {
		goto E
	}
	if k|base.B2i32(S != 2) != 0 {
		j = g
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	F = aR
	goto f
O:
	A = 1
	goto h
N:
	A = 2
	goto h
P:
	T = k
	goto Q
L:
	V = 2
	goto M
t:
	m.StepsLeft = b - 1
	n = Fn25415(m, l, d+84)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aX <= 0 {
		goto R
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if W&1 != 0 {
		goto S
	}
	X = W & 30
T:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(X)
	if n == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
R:
	if k == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+36))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = a4 + a8
U:
	if i == 6 {
		goto V
	}
	C = 0
	m.StepsLeft = b - 1
	Fn25419(m, B, 1, C, C, C, f, d+84)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = n
	goto c
i:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = bc
	goto U
V:
	m.StepsLeft = b - 1
	Fn25420(m, n, B, f, d+84)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = n
	goto c
S:
	X = 2
	goto T
u:
	if k != 0 {
		goto W
	}
	Y = 16
X:
	aa = Y
	goto g
W:
	Y = 32
	goto X
I:
	Z = 4
	goto J
F:
	m.StepsLeft = b - 1
	q = Fn26028(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25677816
	if q != 0 {
		goto Y
	}
	ae = y
	af = h
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ae
	cp = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cp
	ag = d + 16
	m.StepsLeft = b - 1
	Fn23060(m, ag, d+8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, o, ag, aa, ap, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bu) <= 31 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	bR = Fn23021(m, d+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	j = o
	goto c
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bn != 0 {
		goto ac
	}
	ad = h
ad:
	ae = q
	af = ad
	goto Z
ac:
	D = q + 2
	ab = h
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bo != 0 {
		D = D + 2
		ab = ac
		goto ae
	}
	ad = ac
	goto ad
aa:
	m.StepsLeft = b - 1
	r = Fn25415(m, l, d+84)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+36))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+32))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+52))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	E = bC + bG
af:
	if i == 2 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn25421(m, r, E, f, d+84)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ab
j:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	m.StepsLeft = b - 1
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	E = bK
	goto af
ag:
	m.StepsLeft = b - 1
	Fn25420(m, r, E, f, d+84)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ah
G:
	ai = 2
	goto H
D:
	m.StepsLeft = b - 1
	Fn25421(m, g, F, f, d+84)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	j = g
	goto c
B:
	ak = 2
	goto C
x:
	al = cd
	goto y
z:
	m.StepsLeft = b - 1
	Fn4274(m, u, 8962935)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	am = 2
	goto A
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var ah, e, ai, aj, ak, al, j, g, q, F, a, G, am, an, ao, H int32
	var ap, aq, ar, as, I, at, k, r, s, t, u, J, au, av, K, aw int32
	var f, L, v, N, l, O, w, P, x, ax, ay, az, aA, Q, R, S int32
	var T, U, V, W, X, d, y, Y, n, z, Z, A, aB, aC, B, aD int32
	var o, aE, C, aa, aF, aG, aH, h, aI, D, ab, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, ac, i, aT, aU, ad, ae, aV, E, aW, aX, af int32
	var ag, p int32
	ah = m.G0
	e = ah - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = ai
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = aj
	m.StepsLeft = c - 1
	ak = Fn5593(m, l2, e+12, e+8, l1)
	b = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak != 0 {
		goto d
	}
	j = l0
	g = l1
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aA
d:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = p
	j = F
	g = q
	goto h
a:
	if base.B2i32(65407 < uint32(a-128))|d == 0 {
		goto o
	}
	h = a - 65536
	if uint32(h) <= 1048575 {
		goto p
	}
	if d != 0 {
		goto q
	}
r:
	aM = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aM
	aN = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aN
	m.StepsLeft = c - 1
	Fn5880(m, a, 3884, l2)
	b = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = aP
	aQ = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = aQ
	m.StepsLeft = c - 1
	aR = Fn5593(m, l2, e+12, e+8, q)
	b = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	if aR == 0 {
		j = F
		g = q
		goto h
	}
	goto d
f:
	d = 0
	goto a
s:
	if uint32(a) <= 58565 {
		goto t
	}
	S = a + 6970
	T = 65535
	U = 96
	V = base.I32_div_u_s(S&T, U)
	W = (S - V*U) & T
	if 62 < uint32(W) {
		goto u
	}
	X = 64
v:
	d = V<<8 + (X + W) + 41216
	goto a
n:
	q = g - 1
	F = j + 4
	a = *(*int32)(unsafe.Add(b, uint32(j)))
	if a == 0 {
		goto w
	}
	if uint32(a) <= 1105 {
		goto x
	}
	if uint32(a+-8192) <= 1602 {
		goto y
	}
	if uint32(a-12288) <= 981 {
		goto z
	}
	if uint32(a-40884) <= 7 {
		goto A
	}
	if uint32(a-19968) <= 20991 {
		goto B
	}
	if uint32(a-63744) <= 302 {
		goto C
	}
	if uint32(a-65072) <= 31 {
		goto D
	}
	if uint32(a-65104) <= 31 {
		goto E
	}
	if uint32(a-65280) <= 254 {
		goto F
	}
	k = a - 57344
	if uint32(k) <= 2148 {
		goto G
	}
	if uint32(a-65040) <= 9 {
		goto H
	}
	if a != 7743 {
		goto g
	}
	d = 43196
	goto a
w:
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	am = 0
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(am)
	p = G + 1
	goto e
I:
	ay = *(*int32)(unsafe.Add(b, uint32(H<<2)+uint32(_consts[9])))
	d = ay
	goto a
g:
	if 7981 < uint32(a-11905) {
		goto f
	}
	L = 0
	v = 79
	N = L
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = N
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v <= l {
		goto L
	}
	O = l + (v - 1)
	w = int32(uint32(O) >> 1)
	P = int32(*(*uint16)(unsafe.Add(b, uint32(O&-2)+uint32(_consts[10]))))
	if a < P {
		goto M
	}
	if uint32(a) <= uint32(P) {
		x = w
		goto i
	}
	l = w + 1
	goto K
b:
	if f != 0 {
		d = f
		goto a
	}
	goto g
N:
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[11]))))
	f = aw
	goto b
x:
	if a != 505 {
		goto N
	}
	d = 43199
	goto a
y:
	if a != 8364 {
		an = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[12]))))
		f = an
		goto b
	}
	d = 41699
	goto a
z:
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[13]))))
	f = ao
	goto b
A:
	H = (a + 24652) & 65535
	if uint32(H) < 7 {
		goto I
	}
	d = 65184
	goto a
B:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[14]))))
	f = ap
	goto b
C:
	if a == 63788 {
		goto O
	}
	if a != 63985 {
		goto P
	}
	d = 64928
	goto a
O:
	d = 64924
	goto a
Q:
	if 29 < uint32(a-64012) {
		goto f
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[15]))))
	f = aq
	goto b
P:
	if a != 63893 {
		goto R
	}
	d = 64926
	goto a
S:
	d = 64927
	goto a
R:
	if a == 63975 {
		goto S
	}
	if a != 63865 {
		goto Q
	}
	d = 64925
	goto a
D:
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[16]))))
	f = ar
	goto b
E:
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[16]))))
	f = as
	goto b
F:
	I = a & 255
	if I == 4 {
		goto T
	}
	if I == 94 {
		goto U
	}
	if uint32(a-65281) <= 92 {
		goto V
	}
	if 5 < uint32(a-65504) {
		goto f
	}
	at = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[17]))))
	f = at
	goto b
T:
	d = 41447
	goto a
U:
	d = 41387
	goto a
V:
	d = a - 23392
	goto a
G:
	if uint32(a) < 59238 {
		goto s
	}
	r = 23
	s = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(r) <= uint32(s) {
		goto g
	}
	t = int32(uint32(r+s) >> 1)
	u = t * 6
	J = int32(*(*uint16)(unsafe.Add(b, uint32(u)+uint32(_consts[18]))))
	if uint32(a) < uint32(J) {
		goto W
	}
	au = int32(*(*uint16)(unsafe.Add(b, uint32(u)+uint32(_consts[19]))))
	if uint32(au) < uint32(a&65535) {
		goto X
	}
	av = int32(*(*uint16)(unsafe.Add(b, uint32(u)+uint32(_consts[20]))))
	f = av + (a - J)
	goto b
W:
	r = t
	goto j
X:
	s = t + 1
	goto j
H:
	switch a - 65041 {
	case 0:
		d = 42715
		goto a
	case 1:
		goto Y
	default:
	}
	if uint32(a) <= 65046 {
		goto Z
	}
	if 65049 <= uint32(a) {
		goto aa
	}
	K = a - 22315
ab:
	d = K
	goto a
Y:
	d = 42714
	goto a
Z:
	d = a - 22327
	goto a
aa:
	K = 42739
	goto ab
ac:
	if x < 0 {
		d = L
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(x<<1)+uint32(_consts[21]))))
	d = ax
	goto a
i:
	goto ac
L:
	x = -1
	goto i
M:
	v = w
	N = l
	goto J
t:
	Q = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto ad
	}
	R = 242
ae:
	d = (Q+R)<<8 | (k-Q*94+161)&65535
	goto a
ad:
	R = 170
	goto ae
u:
	X = 65
	goto v
k:
	m.StepsLeft = c - 1
	aW = Fn5593(m, l2, e+12, e+8, g+3)
	b = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ag = 16711935
	*(*int32)(unsafe.Add(b, uint32(af))) = base.I32_rotr(E, int32(24))&ag | base.I32_rotr(E&ag, int32(8))
	p = af + 4
	goto e
l:
	if 16777216 <= uint32(i) {
		E = i
		goto k
	}
	m.StepsLeft = c - 1
	aT = Fn5593(m, l2, e+12, e+8, g+1)
	b = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ae = 8
	aV = i<<(uint(ae)%32) | int32(uint32(i&65280)>>(uint(ae)%32))
	*(*uint16)(unsafe.Add(b, uint32(ad))) = uint16(aV)
	p = ad + 2
	goto e
q:
	if 127 < uint32(d) {
		i = d
		goto l
	}
	ac = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*uint8)(unsafe.Add(b, uint32(ac))) = uint8(d)
	p = ac + 1
	goto e
o:
	y = 218
	Y = 0
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = Y
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y <= n {
		goto ah
	}
	z = n + (y - 1)
	Z = 1
	A = z >> (uint(Z) % 32)
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(z&2147483646<<(uint(Z)%32))+uint32(_consts[22]))))
	if uint32(a) < uint32(aB) {
		goto ai
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1|2)+uint32(_consts[22]))))
	if uint32(a&65535) <= uint32(aC) {
		B = A
		goto m
	}
	n = A + 1
	goto ag
aj:
	if B < 0 {
		goto r
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[23]))))
	o = a - aD
	aE = base.I32_div_u_s(o, int32(12600))
	C = 10
	aa = base.I32_div_u_s(o, C)
	aF = base.I32_rem_u_s(aa, int32(126))
	aG = base.I32_div_u_s(o, int32(1260))
	aH = base.I32_rem_u_s(aG, C)
	i = aE<<24 + (aF<<8 + (o - aa*C) + 33024 | aH<<16) - 2127560656
	goto l
m:
	goto aj
ah:
	B = -1
	goto m
ai:
	y = A
	Y = n
	goto af
p:
	aI = base.I32_div_u_s(h, int32(12600))
	D = 10
	ab = base.I32_div_u_s(h, D)
	aJ = base.I32_rem_u_s(ab, int32(126))
	aK = base.I32_div_u_s(h, int32(1260))
	aL = base.I32_rem_u_s(aK&65535, D)
	E = aI<<24 - 1879048192 | (aJ<<8 + (h - ab*D) + 33024 | aL<<16) | 3145776
	goto k
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, B, e, ar, C, i, as, D, at, au, E, f, F, av, G int32
	var H, I, J, l, s, aw, n, ax, ay, az, aA, K, t, aB, L, N int32
	var O, aC, aD, aE, u, aF, P, aG, o, aH, aI, v, w, Q, R, S int32
	var x, T, U, V, aJ, j, aK, p, aL, aM, aN, aO, aP, W, y, aQ int32
	var aR, aS, aT, aU, X, aV, aW, aX, aY, aZ, a0, Y, a1, a2, Z, aa int32
	var a3, ab, z, a4, ac, g, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var A, bf, bg, ad, bh, h, ae, q, k, af, ag, ah, r, ai, aj, ak int32
	var al, d, am, bi, bj, bk, bl, bm, bn, bo, bp, an, bq, ao, br int32
	var ap, bs, bt, bu int64
	_, _, _, _, _, _, _, _ = aC, aK, aR, aT, a9, bd, bk, bm
	aq = m.G0
	c = aq - 240
	m.G0 = c
	m.StepsLeft = b - 1
	B = Fn11618(m, 8649549, 13)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto n
	}
	e = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	ar = m.G0
	C = 16
	i = ar - C
	m.G0 = i
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(as)
	m.StepsLeft = b - 1
	D = Fn11616(m, 8655810, 8, i+15)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, _consts[24]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	m.G0 = i + C
	if D != 0 {
		goto p
	}
	E = at
q:
	if au != 0 {
		goto r
	}
	f = 0
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = F
	if f == F {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn10201(m)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto t
	}
	H = 8838606
u:
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	if I == -1 {
		goto v
	}
	L = I
w:
	N = L
x:
	*(*int32)(unsafe.Add(a, uint32(c+208))) = l1
	if l3 != 0 {
		goto y
	}
	O = 9104394
z:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	m.StepsLeft = b - 1
	aC = Fn12086(m, c+228, 0, 8529175, c+192)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l3 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+228))
	u = aE
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn26281(m, u, 9104265)
	a = m.M
	b = m.StepsLeft
	P = aF + u
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG != 0 {
		goto B
	}
	o = 0
C:
	if o == 0 {
		goto i
	}
	aH = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aH)
	u = o
	goto A
n:
	e = B + 16
	goto o
p:
	E = D
	goto q
r:
	f = E
	goto s
e:
	a0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a0 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	if Y != 0 {
		goto D
	}
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if a2 != 0 {
		goto F
	}
	Z = 9104265
G:
	aa = Z
H:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if a3 != 1 {
		h = l3
		goto f
	}
	m.StepsLeft = b - 1
	ab = Fn10201(m)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto I
	}
	z = 8838606
J:
	m.StepsLeft = b - 1
	a4 = Fn26286(m, z)
	a = m.M
	b = m.StepsLeft
	ac = 0
	m.StepsLeft = b - 1
	g = Fn8234(m, z, a4, ac, ac)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l3 == 0 {
		goto j
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a6 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	a7 = Fn8107(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = g + 16
	m.StepsLeft = b - 1
	a9 = Fn12086(m, c+232, 0, 8521264, c+160)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
K:
	A = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		h = A
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bg - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		h = A
		goto f
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	h = A
f:
	if h == 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 0 {
		goto g
	}
	q = base.I32_extend8_s(ae)
	if base.B2i32(q < 33)|base.B2i32(q == 58)|base.B2i32(q&255 == 127) != 0 {
		goto b
	}
	k = h
	af = q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	ah = af & 255
	switch ah - 10 {
	case 0:
		goto M
	case 1, 2:
		d = ag
		goto c
	case 3:
		goto N
	default:
	}
	if ah == 0 {
		goto g
	}
	d = ag
c:
	am = k + d
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	k = am
	af = bi
	goto L
t:
	H = G + 16
	goto u
v:
	J = 75658296
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	if l == 0 {
		goto P
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if s != 0 {
		goto Q
	}
R:
	J = l + 32
	goto O
S:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, _consts[26]))
	if ay == 0 {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if az != 149 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aA != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[30]))
	if K != 0 {
		t = K
		goto k
	}
h:
	t = n
k:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	L = aB
	goto w
P:
	N = 0
	goto x
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw != 1 {
		goto S
	}
	goto R
T:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+68))
	t = ax
	goto k
y:
	O = l3
	goto z
a:
	m.StepsLeft = b
	return 0
i:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aI == 6 {
		goto U
	}
V:
	V = c + 216
	aJ = m.G0
	j = aJ - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ap = 1000000000
	m.StepsLeft = b - 1
	aK = Fn26090(m, 0, ap, j+8)
	a = m.M
	b = m.StepsLeft
	bs = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bt = base.I64_div_u_s(bs, ap)
	if V != 0 {
		goto W
	}
X:
	m.G0 = j + 16
	bu = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	p = Fn1840(m, 8755153, 13, bu, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 9104343
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = p + 16
	aM = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aM
	m.StepsLeft = b - 1
	aN = Fn12086(m, c+224, 0, 8521641, c+176)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+224))
	W = 0
	m.StepsLeft = b - 1
	y = Fn9468(m, f+16, 8837599, 1032, W, W)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if y != 0 {
		goto Y
	}
Z:
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X&64 != 0 {
		goto l
	}
	if X&128 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn9526(m, p)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+224))
	m.StepsLeft = b - 1
	Fn9526(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn9526(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
B:
	o = P
	goto C
U:
	v = f + 16
	w = 8655553
	Q = 6
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if R == S {
		goto ad
	}
	U = R - S
ae:
	if U == 0 {
		goto ab
	}
	goto V
ad:
	x = 1
	T = Q - x
	if T != 0 {
		v = v + x
		w = w + x
		Q = T
		goto ac
	}
	U = 0
	goto ae
W:
	*(*int64)(unsafe.Add(a, uint32(V))) = bt
	goto X
Y:
	m.StepsLeft = b - 1
	aR = Fn9438(m, y, aP, aN)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn9428(m, y, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn26300(m, p)
	a = m.M
	b = m.StepsLeft
	goto l
d:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if ao != 0 {
		goto af
	}
m:
	m.G0 = c + 240
	m.StepsLeft = b
	return 0
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if a1 != 4 {
		aa = 9104343
		goto H
	}
	goto E
F:
	Z = 9104343
	goto G
I:
	z = ab + 16
	goto J
j:
	m.StepsLeft = b - 1
	bb = Fn8107(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = g + 16
	m.StepsLeft = b - 1
	bd = Fn12086(m, c+232, 0, 8523415, c+144)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
b:
	an = 0
	m.StepsLeft = b - 1
	Fn9113(m, an, 2, 8560488, an)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
g:
	if e == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bj == 0 {
		goto d
	}
	if l4 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = e
ah:
	bm = 75681424
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	if l4 != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 9032592, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
ak:
	if ai != 0 {
		d = r
		goto c
	}
	goto b
M:
	ak = 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch al - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		d = ak
		goto c
	default:
	}
	if al == 0 {
		goto b
	}
	d = ak
	goto c
N:
	r = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch ai - 10 {
	case 0:
	case 1, 2:
		d = r
		goto c
	case 3:
		goto b
	default:
		goto ak
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	switch aj - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		d = r
		goto c
	default:
	}
	if aj != 0 {
		d = r
		goto c
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l4 + 16
	m.StepsLeft = b - 1
	bk = Fn12086(m, c+236, 0, 8525408, c+128)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto ah
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	Fn9526(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aj
af:
	m.StepsLeft = b - 1
	Fn9526(m, ao)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8086(m *base.Module, l0 int32, l1 int32) {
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
	bb = Fn9642(m, Q, e+12, ak)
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
	Fn9614(m, L, N, 0, P, O)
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
	Fn9613(m, aj, 4)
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
	al = 9004823
	am = 9004500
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
	bf = Fn9638(m, S, e+8, an)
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
	aI = Fn8085(m, base.I32_trunc_sat_f64_s(j), aH, k, g, l, f)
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
	aD = 9004823
H:
	if t != 0 {
		goto I
	}
	aE = 9004500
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
	ar = Fn9631(m, T, aq)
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
	ay = Fn9631(m, W, ax)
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
	aF = Fn8085(m, bm, bn, k, g, l, f)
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
	a4 = Fn8041(m, a3, h, 1)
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
	d = Fn12088(m, 0, 8905342, c+32)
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
	bx = Fn26281(m, Z, 9004799)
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
	i = Fn9574(m, ae&-8+24)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8658458
	m.StepsLeft = b - 1
	Fn12107(m, aZ, 9006995, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8658458
	m.StepsLeft = b - 1
	Fn12107(m, 1, 9006995, c+16)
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
	Fn9526(m, d)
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
func Fn8122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, A, aG, B, cz, cA, cB, cC, Z, aH, cD, aa, C, cE, cF, cG int32
	var cH, ab, aI, cI, ac, D, cJ, cK, cL, cM, ad, aJ, cN, q, r, p int32
	var g, cO, n, cP, aK, cQ, cR, aL, ae, aM, aN, cS, aO, aP, af, aQ int32
	var aR, cT, aS, aT, ag, aU, aV, cU, aW, aX, aY, ah, aZ, a0, a1, a2 int32
	var a3, ai, a4, a5, aj, a6, a7, cV, s, a8, h, cW, a9, E, cX, cY int32
	var ba, F, cZ, d, o, bb, c0, c1, bc, c, c2, f, bd, t, c3, c4 int32
	var c5, c6, be, c7, bf, c8, c9, da, db, bg, ak, al, dc, bh, bi, dd int32
	var am, e, de, bj, G, bk, bl, bm, bn, df, an, dg, dh, bo, H, bp int32
	var bq, br, bs, di, ao, dj, dk, bt, I, bu, bv, bw, bx, dl, ap, dm int32
	var dn, by, J, bz, bA, bB, bC, do, aq, dp, dq, bD, K, bE, bF, bG int32
	var bH, dr, bI, ar, as, ds, L, bJ, bK, at, bL, au, bM, av, bN, bO int32
	var bP, bQ, bR, N, aw, bS, i, u, bT, O, bU, bV, bW, dt, P, Q int32
	var bX, bY, j, v, bZ, R, b0, b1, du, ax, dv, w, b2, b3, b4, dw int32
	var b5, b6, b7, dx, S, b8, b9, ay, ca, az, cb, aA, cc, cd, ce, cf int32
	var cg, T, aB, ch, k, x, ci, U, cj, ck, cl, dy, V, W, cm, cn int32
	var l, y, co, X, cp, cq, dz, aC, dA, cr, cs, Y, dB, dC, dD, aD int32
	var aE, dE, dF, ct, dG, dH, dI, cu, dJ, dK, cv, cw, dL, cx, dM, dN int32
	var dO, z int32
	var aF int64
	_, _, _, _ = dg, dj, dm, dp
	cy = m.G0
	A = cy - 16
	m.G0 = A
	aG = 1
	if l1 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	B = Fn11433(m, l1, 8427124, 11)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto z
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if cz == 4 {
		goto A
	}
	m.StepsLeft = b - 1
	cB = Fn11856(m, B, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Z = cB
B:
	if 4292870150 < uint32(Z-2097153) {
		aa = Z
		goto h
	}
	aH = 0
	m.StepsLeft = b - 1
	Fn12115(m, 8728927, aH)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	z = aH
d:
	m.G0 = A + 16
	m.StepsLeft = b
	return z
e:
	m.StepsLeft = b - 1
	g = Fn8115(m, 16, l1)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[31])))
	m.StepsLeft = b - 1
	cR = Fn26286(m, cQ)
	a = m.M
	b = m.StepsLeft
	aL = 1
	if 10 <= uint32(q) {
		goto C
	}
	aO = aL
D:
	aP = 1
	if 10 <= uint32(r) {
		goto E
	}
	aS = aP
F:
	aT = 1
	if 10 <= uint32(p) {
		goto G
	}
	aW = aT
H:
	aX = 3
	aY = base.I32_div_u_s(aK, aX)
	ah = aY << 2
	switch aY*aX ^ -1 + aK {
	case 0:
		aZ = ah
		goto j
	case 1:
		goto I
	default:
		a0 = ah
	}
J:
	a1 = 32
	a2 = 3
	a3 = base.I32_div_u_s(a1, a2)
	ai = a3 << 2
	switch a3*a2 ^ -1 + a1 {
	case 0:
		a4 = ai
		goto k
	case 1:
		goto K
	default:
		a5 = ai
	}
L:
	aj = 19
	a6 = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 + 1
	cV = base.I32_div_u_s(aj, int32(10))
	if 99 < uint32(aj) {
		aj = cV
		a6 = a7
		goto M
	}
	s = cR + aO + aS + aW + a0 + a5 + a7 + 16
	a8 = s - 1
	m.StepsLeft = b - 1
	h = Fn9574(m, a8&-8+24)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a8
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = 16
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = n + E
	F = h + E
	cZ = m.G0
	d = cZ - 80
	m.G0 = d
	m.StepsLeft = b - 1
	o = Fn26299(m, 32)
	a = m.M
	b = m.StepsLeft
	if o == a9 {
		goto N
	}
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cY
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g + E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + E
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 19
	m.StepsLeft = b - 1
	bb = Fn21582(m, d+8, l2)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bb != 0 {
		goto O
	}
	if ba != 0 {
		goto P
	}
Q:
	bc = 0
	if base.B2i32(F == bc)|base.B2i32(s == bc) != 0 {
		goto l
	}
	c = d + 8
	c2 = m.G0
	f = c2 - 96
	m.G0 = f
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		bd = 0
	}
U:
	t = bd
m:
	if c == 0 {
		goto V
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c3 == 0 {
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(c4) < 4 {
		goto X
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c5 != 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c6 == 0 {
		goto n
	}
	e = -18
b:
	if t == 0 {
		goto c
	}
	if e != 0 {
		Y = e
		goto f
	}
	if uint32(s) < 2 {
		goto c
	}
	de = 36
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(de)
	bj = s - 1
	m.StepsLeft = b - 1
	G = Fn26286(m, t)
	a = m.M
	b = m.StepsLeft
	if uint32(bj) <= uint32(G) {
		goto c
	}
	bk = h + 17
	bl = G + 1
	if bl != 0 {
		goto Y
	}
Z:
	bm = bj - G
	if uint32(bm) < 4 {
		goto c
	}
	bn = G + bk
	*(*int32)(unsafe.Add(a, uint32(bn))) = 4027940
	df = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = df
	an = f - -64
	m.StepsLeft = b - 1
	dg = Fn26252(m, an, 8421286, f+48)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bo = bm - 3
	m.StepsLeft = b - 1
	H = Fn26286(m, an)
	a = m.M
	b = m.StepsLeft
	if uint32(bo) <= uint32(H) {
		goto c
	}
	bp = bn + 3
	bq = H + 1
	if bq != 0 {
		goto aa
	}
ab:
	br = bo - H
	if uint32(br) < 4 {
		goto c
	}
	bs = H + bp
	*(*int32)(unsafe.Add(a, uint32(bs))) = 4025636
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = di
	ao = f - -64
	m.StepsLeft = b - 1
	dj = Fn26252(m, ao, 8421286, f+32)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bt = br - 3
	m.StepsLeft = b - 1
	I = Fn26286(m, ao)
	a = m.M
	b = m.StepsLeft
	if uint32(bt) <= uint32(I) {
		goto c
	}
	bu = bs + 3
	bv = I + 1
	if bv != 0 {
		goto ac
	}
ad:
	bw = bt - I
	if uint32(bw) < 4 {
		goto c
	}
	bx = I + bu
	*(*int32)(unsafe.Add(a, uint32(bx))) = 4027436
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dl
	ap = f - -64
	m.StepsLeft = b - 1
	dm = Fn26252(m, ap, 8421286, f+16)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	by = bw - 3
	m.StepsLeft = b - 1
	J = Fn26286(m, ap)
	a = m.M
	b = m.StepsLeft
	if uint32(by) <= uint32(J) {
		goto c
	}
	bz = bx + 3
	bA = J + 1
	if bA != 0 {
		goto ae
	}
af:
	bB = by - J
	if uint32(bB) < 4 {
		goto c
	}
	bC = J + bz
	*(*int32)(unsafe.Add(a, uint32(bC))) = 4026412
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	aq = f - -64
	m.StepsLeft = b - 1
	dp = Fn26252(m, aq, 8421286, f)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bD = bB - 3
	m.StepsLeft = b - 1
	K = Fn26286(m, aq)
	a = m.M
	b = m.StepsLeft
	if uint32(bD) <= uint32(K) {
		goto c
	}
	bE = bC + 3
	bF = K + 1
	if bF != 0 {
		goto ag
	}
ah:
	bG = bD - K
	if uint32(bG) < 2 {
		goto c
	}
	bH = K + bE
	dr = 36
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(dr)
	bI = 1
	ar = bH + bI
	as = bG - bI
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = 3
	bK = base.I32_div_u_s(L, bJ)
	at = bK << 2
	switch bK*bJ ^ -1 + L {
	case 0:
		bL = at
		goto o
	case 1:
		goto ai
	default:
		au = at
	}
aj:
	if uint32(au) < uint32(as) {
		goto ak
	}
	w = -1
al:
	if w == -1 {
		goto c
	}
	b2 = as - w
	if w != -1 {
		goto am
	}
	b3 = as
an:
	if uint32(b3) < 2 {
		Y = -31
		goto f
	}
	b4 = w + ar
	dw = 36
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(dw)
	b5 = 0
	b6 = 1
	b7 = b4 + b6
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = 3
	b9 = base.I32_div_u_s(S, b8)
	ay = b9 << 2
	switch b9*b8 ^ -1 + S {
	case 0:
		ca = ay
		goto p
	case 1:
		goto ao
	default:
		az = ay
	}
ap:
	if uint32(az) < uint32(b2-b6) {
		goto aq
	}
	cr = -1
ar:
	if cr == -1 {
		goto as
	}
	cs = b5
at:
	Y = cs
f:
	m.G0 = f + 96
	if Y == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn21588(m, o, 32)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21588(m, F, s)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aD = -31
q:
	m.StepsLeft = b - 1
	Fn26300(m, o)
	a = m.M
	b = m.StepsLeft
	aE = aD
au:
	m.G0 = d + 80
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dE&64 != 0 {
		goto r
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	ct = dF - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn9526(m, n)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
r:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dH&64 != 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = dI - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
s:
	if aE != 0 {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(F+dN))) = uint8(dO)
	z = h
	goto d
y:
	q = 4
	r = 65536
	p = aG
	goto e
h:
	m.StepsLeft = b - 1
	C = Fn11433(m, l1, 8427234, 9)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto aw
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cE == 4 {
		goto ax
	}
	m.StepsLeft = b - 1
	cG = Fn11856(m, C, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ab = cG
ay:
	if ab != 0 {
		ac = ab
		goto t
	}
	aI = 0
	m.StepsLeft = b - 1
	Fn12115(m, 8729965, aI)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	z = aI
	goto d
z:
	aa = 65536
	goto h
A:
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = cA
	goto B
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	D = Fn11433(m, l1, 8518358, 7)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		q = ac
		r = aa
		p = aG
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cJ == 4 {
		goto az
	}
	m.StepsLeft = b - 1
	cL = Fn11856(m, D, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ad = cL
aA:
	if 4278190080 < uint32(ad-16777216) {
		q = ac
		r = aa
		p = ad
		goto e
	}
	aJ = 0
	m.StepsLeft = b - 1
	Fn12115(m, 8518340, aJ)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	z = aJ
	goto d
aw:
	ac = 4
	goto t
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = cF
	goto ay
az:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = cK
	goto aA
i:
	z = 0
	goto d
C:
	ae = q
	aM = aL
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aM + 1
	cS = base.I32_div_u_s(ae, int32(10))
	if 99 < uint32(ae) {
		ae = cS
		aM = aN
		goto aB
	}
	aO = aN
	goto D
E:
	af = r
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ + 1
	cT = base.I32_div_u_s(af, int32(10))
	if 99 < uint32(af) {
		af = cT
		aQ = aR
		goto aC
	}
	aS = aR
	goto F
G:
	ag = p
	aU = aT
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = aU + 1
	cU = base.I32_div_u_s(ag, int32(10))
	if 99 < uint32(ag) {
		ag = cU
		aU = aV
		goto aD
	}
	aW = aV
	goto H
j:
	a0 = aZ + 2
	goto J
I:
	aZ = ah | 1
	goto j
k:
	a5 = a4 + 2
	goto L
K:
	a4 = ai | 1
	goto k
N:
	aE = -22
	goto au
O:
	m.StepsLeft = b - 1
	Fn21588(m, o, 32)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aD = bb
	goto q
P:
	base.MemoryCopy(m, ba, o, int32(32))
	goto Q
l:
	m.StepsLeft = b - 1
	Fn21588(m, o, 32)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aD = 0
	goto q
T:
	bd = 8769104
	goto U
S:
	t = 8645712
	goto m
R:
	t = 8813521
	goto m
V:
	e = -25
	goto b
W:
	e = -1
	goto b
X:
	e = -2
	goto b
n:
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c7 == 0 {
		goto aE
	}
	if uint32(be) < 8 {
		goto aF
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c8 != 0 {
		goto u
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c9 == 0 {
		goto u
	}
	e = -20
	goto b
aE:
	if be != 0 {
		goto aG
	}
	bf = -6
aH:
	e = bf
	goto b
aG:
	bf = -19
	goto aH
aF:
	e = -6
	goto b
u:
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if da != 0 {
		goto aI
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if db != 0 {
		e = -21
		goto b
	}
aI:
	bg = -14
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ak) < 8 {
		am = bg
		goto g
	}
	if 2097152 < uint32(ak) {
		goto aJ
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(ak) < uint32(al<<3) {
		am = bg
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dc == 0 {
		goto aK
	}
	if al == 0 {
		goto aL
	}
	if 16777215 < uint32(al) {
		goto aM
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bh == 0 {
		goto aN
	}
	if 16777215 < uint32(bh) {
		goto aO
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dd != 0 {
		goto aP
	}
	if bi == 0 {
		goto v
	}
	e = -24
	goto b
g:
	e = am
	goto b
aJ:
	e = -15
	goto b
aK:
	e = -12
	goto b
aL:
	e = -16
	goto b
aM:
	e = -17
	goto b
aN:
	e = -28
	goto b
aO:
	e = -29
	goto b
v:
	am = 0
	goto g
aP:
	if bi != 0 {
		goto v
	}
	e = -23
	goto b
c:
	Y = -31
	goto f
Y:
	base.MemoryCopy(m, bk, t, bl)
	goto Z
aa:
	base.MemoryCopy(m, bp, an, bq)
	goto ab
ac:
	base.MemoryCopy(m, bu, ao, bv)
	goto ad
ae:
	base.MemoryCopy(m, bz, ap, bA)
	goto af
ag:
	base.MemoryCopy(m, bE, aq, bF)
	goto ah
o:
	au = bL + 2
	goto aj
ai:
	bL = at | 1
	goto o
ak:
	if L == 0 {
		ax = ar
		goto w
	}
	bM = ar
	av = ds
	bN = L
	bO = 0
	bP = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bR = bQ | bP<<8
	N = bM
	aw = bO
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = aw + 2
	i = int32(uint32(bR)>>(uint(bS)%32)) & 63
	u = 8
	bT = int32(uint32(i+65510) >> (uint(u) % 32))
	O = -1
	bU = int32(uint32(i+65484) >> (uint(u) % 32))
	bV = 16321
	bW = 1
	dt = (i+71)&(bT^O)&bU | bT&(i+65) | int32(uint32(i+bV^O)>>(uint(u)%32))&47 | (i+252)&int32(uint32(i+65474)>>(uint(u)%32))&(bU^O) | int32(uint32(i^bV+bW^O)>>(uint(u)%32))&43
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dt)
	P = aw - 6
	Q = N + bW
	if 5 < uint32(bS) {
		N = Q
		aw = P
		goto aR
	}
	bX = 1
	bY = bN - bX
	if bY != 0 {
		bM = Q
		av = av + bX
		bN = bY
		bO = P + 8
		bP = bR
		goto aQ
	}
	if P == -8 {
		ax = Q
		goto w
	}
	j = bQ << (uint(-2-P) % 32) & 63
	v = 8
	bZ = int32(uint32(j+65510) >> (uint(v) % 32))
	R = -1
	b0 = int32(uint32(j+65484) >> (uint(v) % 32))
	b1 = 16321
	du = (j+71)&(bZ^R)&b0 | bZ&(j+65) | int32(uint32(j+b1^R)>>(uint(v)%32))&47 | (j+252)&int32(uint32(j+65474)>>(uint(v)%32))&(b0^R) | int32(uint32(j^b1+1^R)>>(uint(v)%32))&43
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(du)
	ax = N + 2
w:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dv)
	w = au
	goto al
am:
	b3 = b2
	goto an
p:
	az = ca + 2
	goto ap
ao:
	ca = ay | 1
	goto p
aq:
	if S == 0 {
		aC = b7
		goto x
	}
	cb = b7
	aA = dx
	cc = S
	cd = 0
	ce = b5
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cg = cf | ce<<8
	T = cb
	aB = cd
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = aB + 2
	k = int32(uint32(cg)>>(uint(ch)%32)) & 63
	x = 8
	ci = int32(uint32(k+65510) >> (uint(x) % 32))
	U = -1
	cj = int32(uint32(k+65484) >> (uint(x) % 32))
	ck = 16321
	cl = 1
	dy = (k+71)&(ci^U)&cj | ci&(k+65) | int32(uint32(k+ck^U)>>(uint(x)%32))&47 | (k+252)&int32(uint32(k+65474)>>(uint(x)%32))&(cj^U) | int32(uint32(k^ck+cl^U)>>(uint(x)%32))&43
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dy)
	V = aB - 6
	W = T + cl
	if 5 < uint32(ch) {
		T = W
		aB = V
		goto aT
	}
	cm = 1
	cn = cc - cm
	if cn != 0 {
		cb = W
		aA = aA + cm
		cc = cn
		cd = V + 8
		ce = cg
		goto aS
	}
	if V == -8 {
		aC = W
		goto x
	}
	l = cf << (uint(-2-V) % 32) & 63
	y = 8
	co = int32(uint32(l+65510) >> (uint(y) % 32))
	X = -1
	cp = int32(uint32(l+65484) >> (uint(y) % 32))
	cq = 16321
	dz = (l+71)&(co^X)&cp | co&(l+65) | int32(uint32(l+cq^X)>>(uint(y)%32))&47 | (l+252)&int32(uint32(l+65474)>>(uint(y)%32))&(cp^X) | int32(uint32(l^cq+1^X)>>(uint(y)%32))&43
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(dz)
	aC = T + 2
x:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(dA)
	cr = az
	goto ar
as:
	cs = -31
	goto at
av:
	m.StepsLeft = b - 1
	Fn9526(m, h)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cv = 35
	cw = aE + cv
	if uint32(cw) <= uint32(cv) {
		goto aU
	}
	cx = 8746978
aV:
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	m.StepsLeft = b - 1
	Fn12115(m, 8534201, A)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto i
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[32])))
	cx = dL
	goto aV
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = Fn11927(m, l2, 0)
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
	Fn9526(m, o)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
z:
	m.StepsLeft = a - 1
	aE = Fn9574(m, l4&-8+24)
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
	Fn9526(m, ff)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = a - 1
	Fn9526(m, d)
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
	d = Fn11927(m, l2, 0)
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
	p = Fn11927(m, l2, 0)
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
	Fn9526(m, p)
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
	au = Fn9574(m, at&-8+24)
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
	cs = Fn9574(m, ek&-8+24)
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
	bl = Fn9587(m, U, cq, ei&-8+24)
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
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, y, W, u, z, i, d, g, v, h, l, A, X, Y, B, n int32
	var Z, o, p, q, C, j, D, aa, ab, e, E, f, F, G, ac, H int32
	var I, ad, ae, J, K, c, L, w, x, N, af, ag, O, P, Q, ah int32
	var ai, R, S, T, aj, ak, al, am, U, an, r, s, k, ao, V int32
	_ = ae
	t = 0
	if l2 != 0 {
		goto g
	}
	y = l1
h:
	if y != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	u = l2
	z = W
	i = l1
	d = l1
	g = t
	v = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = u - 1
	l = z
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if l != A {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if ah&8 != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	if l1 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	if uint32(h) < uint32(R) {
		goto m
	}
	S = R
n:
	T = S
o:
	m.StepsLeft = a - 1
	aj = Fn9432(m, l0, T)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != -1 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+65)))
	if al&2 == 0 {
		goto e
	}
	if l1 != 0 {
		V = 0
		goto f
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	y = t
	goto h
f:
	m.StepsLeft = a
	return V
p:
	if k == 0 {
		goto c
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(ao)
	if l3 != 0 {
		goto q
	}
r:
	V = s
	goto f
a:
	goto p
k:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	n = Y - B
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	o = Z + B
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if p&4 != 0 {
		goto s
	}
	if p&8 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ab = Fn26272(m, o, 10, n)
	b = m.M
	a = m.StepsLeft
	e = ab
b:
	E = l + X
	if e != 0 {
		goto u
	}
	f = A - l
v:
	F = 0
	G = base.B2i32(e != F)
	if l1 == F {
		goto w
	}
	ae = base.B2i32(uint32(f) < uint32(h))
	if uint32(f) < uint32(h) {
		goto x
	}
	J = h
y:
	if uint32(f) < uint32(h) {
		goto z
	}
	K = 1
A:
	c = J
	L = K
	w = i
	x = d
	N = v
B:
	if c != 0 {
		goto C
	}
D:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = af + c
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	O = ag + c
	*(*int32)(unsafe.Add(b, uint32(l0)+116)) = O
	P = c + g
	Q = c + w
	if L == 0 {
		u = u - c
		z = O
		i = Q
		d = x
		g = P
		v = N
		goto i
	}
	r = Q
	s = x
	k = P
	goto a
s:
	m.StepsLeft = a - 1
	q = Fn26272(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	j = Fn26272(m, o, 10, n)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(q == C)|base.B2i32(j == q+1) == C {
		goto E
	}
	if j == 0 {
		e = 0
		goto b
	}
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p & -5
	e = j
	goto b
E:
	if uint32(j) < uint32(q) {
		goto G
	}
	D = 0
H:
	if D != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p&-13 | 8
	e = q
	goto b
G:
	D = j
	goto H
t:
	m.StepsLeft = a - 1
	aa = Fn26272(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	e = aa
	goto b
u:
	f = e - E + 1
	goto v
w:
	ac = *(*int32)(unsafe.Add(b, _consts[33]))
	if ac != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	H = f + v + 1
	m.StepsLeft = a - 1
	I = Fn9575(m, d, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		c = f
		L = G
		w = I + g
		x = I
		N = H
		goto B
	}
d:
	m.StepsLeft = a
	return 0
x:
	J = f
	goto y
z:
	K = G
	goto A
C:
	base.MemoryCopy(m, w, E, c)
	goto D
e:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	an = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if U != an {
		l = U
		goto j
	}
	r = i
	s = d
	k = g
	goto a
l:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	T = ai
	goto o
m:
	S = h
	goto n
q:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	goto r
}
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn12107(m, 64, 8399911, 0)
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
	Fn12107(m, 64, 9049466, c+16)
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
	Fn12107(m, 64, 8680609, c+96)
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
	Fn12107(m, 64, 8821859, c+112)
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
	Fn12107(m, 64, 8749889, c+128)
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
	Fn12107(m, 64, 8488431, c+144)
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
	Fn12107(m, 64, 8430470, c+48)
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
	Fn12107(m, 64, 9040857, c)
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
	Fn12107(m, 64, 8407670, 0)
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
	Fn12107(m, 64, 8686844, 0)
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
	Fn12107(m, 64, 8407630, 0)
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
	Fn12107(m, 64, 8686936, 0)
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
	Fn12107(m, 64, 8390423, 0)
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
	Fn12107(m, 64, 8391171, 0)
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
	e = *(*int32)(unsafe.Add(a, _consts[34]))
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
	*(*int32)(unsafe.Add(a, _consts[35])) = al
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
	Fn12107(m, 64, 8637034, 0)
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
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = 4407
	goto D
E:
	m.StepsLeft = b - 1
	Fn11534(m, e, l0, l1)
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
	aq = Fn11893(m, K, L, 8461913, L)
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
	as = Fn11893(m, K, N, 8460643, N)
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
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	m.StepsLeft = b - 1
	ay = Fn9755(m, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn9758(m, 256, ay)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aD = Fn10068(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn9755(m, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn9759(m, 513, aA, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn9759(m, 518, aH, P)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = aJ
L:
	m.StepsLeft = b - 1
	aL = Fn9767(m, 132, Q)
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
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	m.StepsLeft = b - 1
	aZ = Fn9755(m, aY)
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
	S = Fn9764(m, 0, o+12)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.G0 = o + 16
	m.StepsLeft = b - 1
	a3 = Fn9767(m, 136, S)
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
	U = Fn9761(m, 1)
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
	a7 = Fn12088(m, 0, 8855696, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	v = Fn9997(m, 0, d, 1, a9, g)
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
	k = *(*int32)(unsafe.Add(a, _consts[37]))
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
	i = Fn9574(m, x)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[37])) = i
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
	be = Fn11537(m, l0, v)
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
	Fn9526(m, f)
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
	au = Fn9758(m, 278, P)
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
	aN = Fn9766(m, 136)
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
	Fn11535(m, aT, aU, aV)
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
	Fn11536(m, l0)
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
	Fn26300(m, f)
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
func Fn10659(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn11380(m, q)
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
	Fn11380(m, aI)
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
	Fn11380(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[38])) = c
e:
	cm = *(*int32)(unsafe.Add(a, _consts[26]))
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
	*(*int32)(unsafe.Add(a, _consts[39])) = c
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
	av = 75663112
O:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = au + bC<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bD == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11821(m, c, aw)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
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
	bH = *(*int32)(unsafe.Add(a, _consts[41]))
	if bH == c {
		goto R
	}
S:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bK == 1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[39])) = l0
	x = n
	goto l
p:
	A = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn10250(m, d)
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
	Fn10252(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[26]))
	B = aT
	goto u
v:
	m.StepsLeft = b - 1
	Fn11808(m, q)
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
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if s == 6797 {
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
	ar = 75663112
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = aq + bp<<2
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if bq == 3 {
		v = s
		goto i
	}
	m.StepsLeft = b - 1
	Fn11821(m, c, as)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[43]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ao = 75663112
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = an + bi<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bj == 3 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11821(m, c, ap)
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
	bf = *(*int32)(unsafe.Add(a, _consts[44]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+t)))
	an = bg
	goto ap
aq:
	ao = 75663116
	goto ar
ad:
	bm = *(*int32)(unsafe.Add(a, _consts[44]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+u)))
	aq = bn
	goto ae
af:
	ar = 75663116
	goto ag
J:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + bx
	goto K
L:
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+w)))
	au = bA
	goto M
N:
	av = 75663116
	goto O
P:
	ay = ax
	goto Q
R:
	bI = *(*int32)(unsafe.Add(a, _consts[26]))
	if bI != 0 {
		goto as
	}
	az = n
at:
	m.StepsLeft = b - 1
	Fn11825(m, c, az)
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
	Fn10282(m, c)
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
	Fn12035(m, bO)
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
	Fn10290(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn12035(m, g)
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
	Fn11808(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto d
G:
	b6 = 75658288
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, _consts[38])) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, _consts[46])) = b8
	*(*int32)(unsafe.Add(a, _consts[45])) = J
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = b9 - f
	if aL == 16384 {
		goto av
	}
	cf = *(*int32)(unsafe.Add(a, _consts[47]))
	if 31 < uint32(cf) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, _consts[48]))
	if aL == cg {
		ch = 75659396
		ci = *(*int32)(unsafe.Add(a, _consts[49]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = ci
		*(*int32)(unsafe.Add(a, _consts[49])) = f
		cj = 75659400
		ck = *(*int32)(unsafe.Add(a, _consts[47]))
		*(*int32)(unsafe.Add(a, _consts[47])) = ck + 1
		goto e
	}
o:
	m.StepsLeft = b - 1
	Fn9526(m, f)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto e
av:
	ca = *(*int32)(unsafe.Add(a, _consts[50]))
	if 31 < uint32(ca) {
		goto o
	}
	cb = 75659404
	cc = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cc
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	cd = 75659408
	ce = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ce + 1
	goto e
H:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if cn == 149 {
		y = K
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = K
	aM = 75658664
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	y = aM
	goto f
}
func Fn11166(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn10220(m, 0, aX)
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
	Fn10725(m, h, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	g = 75657976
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
	aa = 8485545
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[52]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[52]))))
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
	Fn12035(m, bs)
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
	Fn12035(m, a4)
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
	Fn10238(m, V)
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
	Fn12035(m, bg)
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
	bv = *(*int32)(unsafe.Add(a, _consts[44]))
	ai = *(*int32)(unsafe.Add(a, uint32(bv+ah)))
	if ai != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	bw = Fn9653(m, d)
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
	bD = Fn26273(m, l+16, e+16, an)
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
	Fn12111(m, 0, 8855880, f)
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
	Fn12035(m, cI)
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
	Fn12040(m, o)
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
	Fn12035(m, cS)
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
	by = Fn11996(m, e)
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
	bH = Fn11785(m, bG, aq)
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
	ca = Fn9656(m, d)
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
	Fn12035(m, ch)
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
	av = 8779564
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
	Fn12111(m, 0, 8855746, f+32)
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
	Fn12035(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto a
S:
	av = 8687025
	goto T
U:
	aw = 8820998
	goto V
P:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bR
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8399353, f+16)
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
	Fn12035(m, bY)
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
	cs = Fn9655(m, c, e, cr)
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
	Fn12035(m, cz)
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
	Fn12035(m, co)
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
	Fn10253(m, c, e)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn12493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bv, c, t, bw, bx, u, j, A, ac, ad, ae, by, bz, af, bA int32
	var bB, ag, d, ah, bC, ai, bD, bE, bF, aj, bG, bH, ak, bI, bJ, al int32
	var B, e, am, an, l, D, ao, ap, aq, v, E, bK, F, ar, as, at int32
	var au, av, aw, n, G, bL, H, ax, ay, az, k, bM, aA, aB, w, I int32
	var bN, J, aC, aD, aE, aF, aG, aH, o, K, bO, L, aI, aJ, aK, aL int32
	var bP, bQ, aM, aN, bR, bS, bT, bU, bV, N, aO, bW, bX, f, aP, bY int32
	var bZ, aQ, b0, aR, O, b1, b2, b3, b4, aS, b5, p, b6, aT, b7, aU int32
	var aV, b8, aW, b9, aX, ca, aY, C, g, aZ, a0, q, P, a1, a2, a3 int32
	var x, Q, cb, R, a4, a5, a6, a7, a8, a9, r, S, cc, T, ba, bb int32
	var bc, y, cd, bd, be, z, U, ce, V, bf, bg, bh, bi, bj, bk, s int32
	var W, cf, X, bl, bm, bn, bo, cg, ch, bp, ci, cj, ck, cl, cm, Y int32
	var bq, cn, co, Z, br, cp, cq, bs, cr, bt, aa, cs, ct, cu, cv, bu int32
	var cw, h, cx, i int32
	ab = 0
	bv = m.G0
	c = bv - 16
	m.G0 = c
	t = -1
	if l1 == ab {
		i = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn12496(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((bx&223-65)&255) {
		goto h
	}
	u = ab
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = l1 + u
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ac = 255
	if base.B2i32(uint32((A-48)&ac) < 10)|base.B2i32(uint32((A&223-65)&ac) < 26) == 0 {
		goto S
	}
T:
	u = u + 1
	goto R
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn12496(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT == 47 {
		goto U
	}
	aY = 0
	if l0 == aY {
		q = aY
		goto e
	}
	C = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aZ = 255
	if base.B2i32(uint32((g-48)&aZ) < 10)|base.B2i32(uint32((g&223-65)&aZ) < 26)|(base.B2i32(g == 95)|base.B2i32(uint32(g-45) < 2))|base.B2i32(g == 126) != 0 {
		q = C
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a0&1 != 0 {
		goto V
	}
	if a0&4 == 0 {
		goto D
	}
	if base.I32_extend8_s(g) < 33 {
		q = C
		goto e
	}
	switch g - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		q = C
		goto e
	default:
	}
D:
	q = 0
e:
	if q != 0 {
		goto i
	}
	P = aT - 33
	if 31 < uint32(P) {
		goto B
	}
	if int32(1)<<(uint(P)%32)&-1778380823 != 0 {
		goto i
	}
	if P != 4 {
		goto B
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((a1-48)&255) < 10 {
		goto E
	}
	switch a1 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto E
	default:
	}
B:
	if l0 == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if br == 63 {
		goto Y
	}
	bt = Z
	aa = br
Z:
	if aa&255 == 35 {
		goto aa
	}
	bu = aa
ab:
	if bu&255 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn12496(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
ad:
	h = 1
c:
	m.StepsLeft = b - 1
	Fn12496(m, l0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	i = h
	goto b
ae:
	if l0 != 0 {
		goto af
	}
	ag = A
ag:
	if ag&255 != 58 {
		goto h
	}
	d = j + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah == 47 {
		goto ah
	}
	al = 0
	if l0 == al {
		l = al
		goto f
	}
	B = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = 255
	if base.B2i32(uint32((e-48)&am) < 10)|base.B2i32(uint32((e&223-65)&am) < 26)|(base.B2i32(e == 95)|base.B2i32(uint32(e-45) < 2))|base.B2i32(e == 126) != 0 {
		l = B
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if an&1 != 0 {
		goto ai
	}
	if an&4 == 0 {
		goto F
	}
	if base.I32_extend8_s(e) < 33 {
		l = B
		goto f
	}
	switch e - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		l = B
		goto f
	default:
	}
F:
	l = 0
f:
	if l != 0 {
		goto k
	}
	D = ah - 33
	if 31 < uint32(D) {
		goto C
	}
	if int32(1)<<(uint(D)%32)&-1778380823 != 0 {
		goto k
	}
	if D != 4 {
		goto C
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if uint32((ao-48)&255) < 10 {
		goto G
	}
	switch ao - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto G
	default:
	}
C:
	if l0 != 0 {
		goto aj
	}
ak:
	f = d
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aP == 63 {
		goto al
	}
	aR = f
	O = aP
am:
	if O&255 == 35 {
		goto an
	}
	aS = O
ao:
	if aS&255 != 0 {
		goto ap
	}
	i = 0
	goto b
S:
	ad = A - 43
	if base.B2i32(3 < uint32(ad))|base.B2i32(ad == 1) != 0 {
		goto ae
	}
	goto T
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	af = Fn12618(m, l1, u+1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if af == 0 {
		i = t
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ag = bB
	goto ag
aq:
	by = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ar
d:
	if p < 0 {
		i = t
		goto b
	}
	goto h
ah:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if bC == 47 {
		goto as
	}
	m.StepsLeft = b - 1
	ak = Fn12499(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ak != 0 {
		p = ak
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = bJ
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 4
	m.StepsLeft = b - 1
	ai = Fn12497(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ai != 0 {
		p = ai
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bE != 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bF != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
H:
	m.StepsLeft = b - 1
	aj = Fn12498(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = bH
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aq = c + 12
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	bK = Fn12500(m, l0, v)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto l
	}
	F = E - 33
	if 31 < uint32(F) {
		goto m
	}
	if int32(1)<<(uint(F)%32)&-1778380823 != 0 {
		goto l
	}
	if F != 4 {
		goto m
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if uint32((ar-48)&255) < 10 {
		goto I
	}
	switch ar - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto I
	default:
	}
m:
	az = 1
at:
	if az != 0 {
		goto au
	}
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bM == 47 {
		goto aw
	}
	if l0 == 0 {
		f = k
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aL != 0 {
		goto ax
	}
ay:
	if k != d {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = k
	goto g
ai:
	switch e - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		l = B
		goto f
	default:
		goto F
	}
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if uint32((ap-48)&255) < 10 {
		goto k
	}
	switch ap - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		goto C
	}
l:
	at = 0
	if E == at {
		goto m
	}
	au = v
	av = E
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 37 {
		goto aB
	}
	aw = 1
aC:
	n = au + aw
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	bL = Fn12500(m, l0, n)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto n
	}
	H = G - 33
	if 31 < uint32(H) {
		goto o
	}
	if int32(1)<<(uint(H)%32)&-1778380823 != 0 {
		goto n
	}
	if H != 4 {
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32((ax-48)&255) < 10 {
		goto J
	}
	switch ax - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto J
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	az = 0
	goto at
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if uint32((as-48)&255) < 10 {
		goto l
	}
	switch as - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
		goto m
	}
aB:
	aw = 3
	goto aC
n:
	if at != G {
		au = n
		av = G
		goto aA
	}
	goto o
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if uint32((ay-48)&255) < 10 {
		goto n
	}
	switch ay - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
		goto o
	}
au:
	p = 1
	goto d
aw:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + aA
	aB = c + 12
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	m.StepsLeft = b - 1
	bN = Fn12500(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto p
	}
	J = I - 33
	if 31 < uint32(J) {
		goto q
	}
	if int32(1)<<(uint(J)%32)&-1778380823 != 0 {
		goto p
	}
	if J != 4 {
		goto q
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if uint32((aC-48)&255) < 10 {
		goto K
	}
	switch aC - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto K
	default:
	}
q:
	aK = 0
aD:
	if aK == 0 {
		goto av
	}
	p = aA
	goto d
p:
	aE = 0
	if I == aE {
		goto q
	}
	aF = w
	aG = I
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 37 {
		goto aF
	}
	aH = 1
aG:
	o = aF + aH
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = b - 1
	bO = Fn12500(m, l0, o)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto r
	}
	L = K - 33
	if 31 < uint32(L) {
		goto s
	}
	if int32(1)<<(uint(L)%32)&-1778380823 != 0 {
		goto r
	}
	if L != 4 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32((aI-48)&255) < 10 {
		goto L
	}
	switch aI - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto L
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(aB))) = o
	aK = 0
	goto aD
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32((aD-48)&255) < 10 {
		goto p
	}
	switch aD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto p
	default:
		goto q
	}
aF:
	aH = 3
	goto aG
r:
	if aE != K {
		aF = o
		aG = K
		goto aE
	}
	goto s
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if uint32((aJ-48)&255) < 10 {
		goto r
	}
	switch aJ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		goto s
	}
ax:
	bP = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, aL)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ay
az:
	aM = 2
	aN = k - l1 - u - aM
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bR&aM != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	bU = Fn12502(m, d, aN)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	N = bU
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	if N != 0 {
		f = k
		goto g
	}
	p = -1
	goto d
aH:
	m.StepsLeft = b - 1
	bS = Fn12618(m, d, aN)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	N = bS
	goto aI
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aO != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto ak
aJ:
	bW = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto aK
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	m.StepsLeft = b - 1
	bY = Fn12503(m, l0, c+4)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		i = t
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = aQ
	O = b0
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR + 1
	m.StepsLeft = b - 1
	b1 = Fn12504(m, l0, c+4)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		i = t
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	aS = b4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn12496(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto h
U:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b7 == 47 {
		goto aL
	}
	m.StepsLeft = b - 1
	aX = Fn12499(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aX == 0 {
		goto j
	}
	h = aX
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 2
	aU = c + 8
	m.StepsLeft = b - 1
	aV = Fn12497(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aV != 0 {
		h = aV
		goto c
	}
	m.StepsLeft = b - 1
	aW = Fn12498(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aW == 0 {
		goto j
	}
	h = aW
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	a3 = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	cb = Fn12500(m, l0, x)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto t
	}
	R = Q - 33
	if 31 < uint32(R) {
		goto u
	}
	if int32(1)<<(uint(R)%32)&-1778380823 != 0 {
		goto t
	}
	if R != 4 {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if uint32((a4-48)&255) < 10 {
		goto M
	}
	switch a4 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto M
	default:
	}
u:
	bc = 1
aM:
	if bc != 0 {
		goto ad
	}
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cd == 47 {
		goto aO
	}
	if l0 == 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo != 0 {
		goto aP
	}
aQ:
	if l1 != y {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	goto j
V:
	switch g - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		q = C
		goto e
	default:
		goto D
	}
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((a2-48)&255) < 10 {
		goto i
	}
	switch a2 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto i
	default:
		goto B
	}
t:
	a6 = 58
	if Q == a6 {
		goto u
	}
	a7 = x
	a8 = Q
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 37 {
		goto aT
	}
	a9 = 1
aU:
	r = a7 + a9
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	cc = Fn12500(m, l0, r)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto v
	}
	T = S - 33
	if 31 < uint32(T) {
		goto w
	}
	if int32(1)<<(uint(T)%32)&-1778380823 != 0 {
		goto v
	}
	if T != 4 {
		goto w
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32((ba-48)&255) < 10 {
		goto O
	}
	switch ba - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto O
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	bc = 0
	goto aM
M:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if uint32((a5-48)&255) < 10 {
		goto t
	}
	switch a5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto t
	default:
		goto u
	}
aT:
	a9 = 3
	goto aU
v:
	if a6 != S {
		a7 = r
		a8 = S
		goto aS
	}
	goto w
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if uint32((bb-48)&255) < 10 {
		goto v
	}
	switch bb - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		goto w
	}
aO:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + bd
	be = c + 12
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	ce = Fn12500(m, l0, z)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto x
	}
	V = U - 33
	if 31 < uint32(V) {
		goto y
	}
	if int32(1)<<(uint(V)%32)&-1778380823 != 0 {
		goto x
	}
	if V != 4 {
		goto y
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if uint32((bf-48)&255) < 10 {
		goto P
	}
	switch bf - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto P
	default:
	}
y:
	bn = 0
aV:
	if bn == 0 {
		goto aN
	}
	h = bd
	goto c
x:
	bh = 0
	if U == bh {
		goto y
	}
	bi = z
	bj = U
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 37 {
		goto aX
	}
	bk = 1
aY:
	s = bi + bk
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	m.StepsLeft = b - 1
	cf = Fn12500(m, l0, s)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto z
	}
	X = W - 33
	if 31 < uint32(X) {
		goto A
	}
	if int32(1)<<(uint(X)%32)&-1778380823 != 0 {
		goto z
	}
	if X != 4 {
		goto A
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32((bl-48)&255) < 10 {
		goto Q
	}
	switch bl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto Q
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(be))) = s
	bn = 0
	goto aV
P:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if uint32((bg-48)&255) < 10 {
		goto x
	}
	switch bg - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto x
	default:
		goto y
	}
aX:
	bk = 3
	goto aY
z:
	if bh != W {
		bi = s
		bj = W
		goto aW
	}
	goto A
Q:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if uint32((bm-48)&255) < 10 {
		goto z
	}
	switch bm - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto z
	default:
		goto A
	}
aP:
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32))(m, bo)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aQ
aR:
	bp = y - l1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ci&2 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	cl = Fn12502(m, l1, bp)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Y = cl
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	if Y != 0 {
		goto N
	}
	h = -1
	goto c
aZ:
	m.StepsLeft = b - 1
	cj = Fn12618(m, l1, bp)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Y = cj
	goto a0
W:
	cn = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + 1
	m.StepsLeft = b - 1
	cp = Fn12503(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cr = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
		bt = bs
		aa = cr
		goto Z
	}
	h = -1
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt + 1
	m.StepsLeft = b - 1
	cs = Fn12504(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
		bu = cv
		goto ab
	}
	h = -1
	goto c
ac:
	i = 0
	goto b
}
func Fn12827(m *base.Module, l0 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, J, k, b, K, L, N, O, P, Q, v, R, w, S, x, T int32
	var y, z, A, i, U, V, o, W, p, s, l, t, B, C, D, E int32
	var X, n, Y, F, G, H, j, Z, aa, q, ab, d, c, u, ac, g int32
	var ad, r, ae, af, ag, ah, ai, I, aj, ak, al, am int32
	var h int64
	e = 0
	J = m.G0
	k = J - 32
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch K - 67 {
	case 0:
		goto e
	default:
	case 6:
		goto f
	case 9:
		goto g
	case 10:
		goto h
	case 11:
		goto i
	case 13:
		goto j
	case 16:
		goto k
	case 23:
		goto l
	}
	F = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 8390359
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	j = 0
	m.StepsLeft = f - 1
	Z = Fn12209(m, j, j, j, j, j, 14, F, 3, j, H, G, j, b-G, 9074883, k)
	a = m.M
	f = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	q = 0
	m.StepsLeft = f - 1
	Fn12199(m, q, q, q, 14, q)
	a = m.M
	f = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	m.G0 = k + 32
	m.StepsLeft = f
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ah != 3 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	m.StepsLeft = f - 1
	aj = Fn12826(m, l0, u, ai, d, I, I, c)
	a = m.M
	f = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = f - 1
	m.T0[al].(func(*base.Module, int32))(m, c)
	a = m.M
	f = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 101
	c = e
	goto a
f:
	x = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if T != 115 {
		goto o
	}
	p = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if base.B2i32(uint32((s&223-65)&255) < 26)|base.B2i32(s == 45) == 0 {
		goto p
	}
q:
	l = b + 3
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = 255
	if base.B2i32(base.B2i32(uint32((t&223-65)&B) < 26)|base.B2i32(t == 45) == 0)&base.B2i32(9 < uint32((t-48)&B)) != 0 {
		C = l
		goto d
	}
	l = l + 1
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch S - 99 {
	case 0:
		goto s
	default:
		d = 131
		c = e
		goto a
	case 3:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	}
k:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + v
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	w = R - 99
	switch (w<<7 | int32(uint32(w&254)>>(uint(v)%32))) & 255 {
	case 0:
		goto w
	default:
		d = 126
		c = e
		goto a
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 108 {
	case 0:
		goto A
	default:
		d = 122
		c = e
		goto a
	case 4:
		goto B
	case 7:
		goto C
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch P - 99 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		d = 114
		c = e
		goto a
	case 6:
		goto H
	case 12:
		goto I
	case 16:
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch O - 100 {
	case 0:
		goto K
	default:
		d = 110
		c = e
		goto a
	case 8:
		goto L
	case 11:
		goto M
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch N - 99 {
	case 0:
		goto N
	default:
		d = 106
		c = e
		goto a
	case 2:
		goto O
	case 11:
		goto P
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch L - 108 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		d = 100
		c = e
		goto a
	case 3:
	case 8:
		goto S
	case 9:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 105
	c = e
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 104
	c = e
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 103
	c = e
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 102
	c = e
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 109
	c = e
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 108
	c = e
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 107
	c = e
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 113
	c = e
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 112
	c = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 111
	c = e
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 121
	c = e
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 120
	c = e
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 119
	c = e
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 118
	c = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 117
	c = e
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 116
	c = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 115
	c = e
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 125
	c = e
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 124
	c = e
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 123
	c = e
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 130
	c = e
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 129
	c = e
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 128
	c = e
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 127
	c = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 135
	c = e
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 134
	c = e
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 133
	c = e
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 132
	c = e
	goto a
o:
	y = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 8780141
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	i = 0
	m.StepsLeft = f - 1
	U = Fn12209(m, i, i, i, i, i, 14, y, 3, i, A, z, i, x-z, 9074883, k+16)
	a = m.M
	f = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if 0 <= U {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	o = 0
	m.StepsLeft = f - 1
	Fn12199(m, o, o, o, 14, o)
	a = m.M
	f = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto c
	}
b:
	m.StepsLeft = f
	return
d:
	D = 136
	m.StepsLeft = f - 1
	E = Fn12618(m, p, C-p)
	a = m.M
	f = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if E != 0 {
		d = D
		c = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	m.StepsLeft = f - 1
	Fn12199(m, n, n, n, 14, n)
	a = m.M
	f = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = D
	c = n
	goto a
p:
	if 9 < uint32((s-48)&255) {
		C = p
		goto d
	}
	goto q
m:
	ac = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = f - 1
	g = m.T0[ac].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	f = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if g != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(g))) = h
		*(*int64)(unsafe.Add(a, uint32(g)+56)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+48)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = h
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	r = 0
	m.StepsLeft = f - 1
	Fn12199(m, r, r, r, 14, r)
	a = m.M
	f = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	af = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = f - 1
	m.T0[af].(func(*base.Module, int32))(m, c)
	a = m.M
	f = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, y, bJ, ay, l, o, az, bK, aA, bL, aB, aa, aC, aD, aE int32
	var bM, aF, g, bN, aG, bO, z, ab, O, A, h, bP, bQ, B, p, aH int32
	var ac, bR, C, aI, bS, bT, bU, bV, bW, bX, D, ad, aJ, aK, q, E int32
	var aL, aM, P, bY, aN, aO, bZ, aP, b0, F, ae, aQ, aR, aS, G, af int32
	var aT, aU, r, H, aV, aW, Q, b1, aX, aY, b2, aZ, b3, I, ag, a0 int32
	var a1, a2, J, ah, ai, R, a3, j, n, aj, S, b4, a4, a5, b5, a6 int32
	var b6, a7, a8, ak, a9, ba, b7, s, bb, bc, t, al, d, b8, bd, b9 int32
	var ca, cb, be, bf, cc, cd, ce, bg, cf, cg, ch, bh, e, ci, cj, u int32
	var ck, cl, cm, cn, bi, T, bj, K, co, bk, U, L, v, cp, cq, N int32
	var bl, cr, bm, cs, ct, cu, bn, bo, cv, cw, cx, bp, cy, cz, cA, bq int32
	var c, cB, cC, cD, br, V, bs, i, am, bt, bu, w, cE, cF, bv, cG int32
	var cH, bw, bx, by, bz, cI, bA, an, ao, cJ, W, x, ap, aq, ar, bB int32
	var bC, bD, as, X, bE, cK, cL, at, cM, cN, cO, Y, au, Z, bF, bG int32
	var cP, bH, av, aw, ax, cQ, f int32
	k = 0
	bI = m.G0
	y = bI - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ == 1 {
		f = k
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if ay == 0 {
		i = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if l&256 != 0 {
		goto B
	}
	if l&64 != 0 {
		K = k
		goto m
	}
	i = k
h:
	am = l2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(am)+68))
	if bt == 0 {
		goto D
	}
	bu = 1
	w = bt
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if cE == 1007 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bw != 0 {
		w = bw
		goto q
	}
	if bu&1 == 0 {
		goto r
	}
D:
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am)+64))
	if ao == an {
		W = an
		x = i
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cJ != 1 {
		am = ao
		goto C
	}
	W = an
	x = i
n:
	ap = 0
	aq = W
	ar = l2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ar)+96))
	if bB == 0 {
		av = ap
		aw = aq
		goto s
	}
	bC = aq
	bD = 0
	as = ap
	X = bB
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cK == 1006 {
		goto H
	}
	Y = bC
	au = bD
	Z = as
I:
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if bF != 0 {
		bC = Y
		bD = au
		as = Z
		X = bF
		goto G
	}
	bG = 0
	if base.B2i32(au == bG)|base.B2i32(Y == 1) == bG {
		goto J
	}
	av = Z
	aw = Y
s:
	ax = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if ax != 0 {
		goto K
	}
t:
	f = x
b:
	m.G0 = y + 16
	m.StepsLeft = b
	return f
m:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if co&64 == 0 {
		i = K
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if bk == 0 {
		i = K
		goto h
	}
	U = bk
	L = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 2 < uint32(cp-1009) {
		V = L
		goto u
	}
	cq = m.G0
	N = cq - 16
	m.G0 = N
	bl = -1
	if v == 0 {
		c = bl
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	switch cr - 1009 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
		c = bl
	}
d:
	m.G0 = N + 16
	if c < 0 {
		goto P
	}
	if c == 0 {
		V = L
		goto u
	}
	if l7 == 0 {
		f = c
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	Fn13076(m, l0, c, l1, l4, l6, l2, cC)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if L != 0 {
		goto Q
	}
	br = c
R:
	V = br
u:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs != 0 {
		U = bs
		L = V
		goto L
	}
	i = V
	goto h
f:
	if l5 != 0 {
		goto S
	}
	z = l3
	ab = ay
T:
	if ab == 0 {
		K = k
		goto m
	}
	O = ab
	A = k
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bP - 1006 {
	case 0, 1, 2:
		T = A
		goto v
	case 3, 4, 5:
		goto V
	default:
	}
	m.StepsLeft = b - 1
	ci = Fn13120(m, h, g, z, l4, l5, g)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	u = ci
W:
	if u < 0 {
		goto X
	}
	if u == 0 {
		T = A
		goto v
	}
	if l7 == 0 {
		f = u
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn13076(m, l0, u, l1, l4, cl, l2, cm)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if A != 0 {
		goto Y
	}
	bi = u
Z:
	T = bi
v:
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if bj != 0 {
		O = bj
		A = T
		goto U
	}
	K = T
	goto m
w:
	if l&128 != 0 {
		goto aa
	}
	if l&16777216 != 0 {
		goto ab
	}
	if l&33554432 != 0 {
		goto ac
	}
	aF = 3
ad:
	g = aF
	goto f
B:
	o = l2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if az == 46 {
		goto af
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	if bK&64 != 0 {
		aB = o
		aa = az
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if aA != 0 {
		o = aA
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, 88))
	aB = 0
	aa = bL
ag:
	if aa == 1 {
		goto ah
	}
	aC = aB
	aD = aa
ai:
	aE = 3
	if l&64|base.B2i32(aD != 46) != 0 {
		g = aE
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bM != 1 {
		g = aE
		goto f
	}
	goto w
ah:
	if l&64 == 0 {
		goto w
	}
	g = 3
	goto f
af:
	aC = o
	aD = 46
	goto ai
aa:
	g = 0
	goto f
ab:
	g = 1
	goto f
ac:
	aF = 2
	goto ad
S:
	if l5 == 0 {
		goto aj
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	aG = bN
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	z = aG
	ab = bO
	goto T
aj:
	aG = 0
	goto ak
V:
	bQ = m.G0
	B = bQ - 16
	m.G0 = B
	p = -1
	aH = 0
	ac = y + 12
	if base.B2i32(h == aH)|base.B2i32(ac == aH) != 0 {
		e = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 < uint32(bR-1009) {
		e = p
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if C == 0 {
		e = p
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(aI != 33)&base.B2i32(aI != 3) != 0 {
		e = p
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bS != 1 {
		e = p
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT+bU)+2)))
	if bV != 48 {
		e = p
		goto c
	}
	if l5 == 0 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch bW - 43 {
	case 0, 1:
		goto am
	default:
	}
al:
	D = 0
	if 29 < uint32(z) {
		d = D
		goto e
	}
	ad = int32(1) << (uint(z) % 32)
	if ad&567738368 == 0 {
		goto an
	}
	if l4 == 0 {
		d = D
		goto e
	}
x:
	ai = 0
	if l4 == ai {
		goto ao
	}
	R = l4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch a3 {
	case 0:
		t = ai
		goto g
	default:
	case 9, 10, 13, 32:
		goto aq
	}
	j = R
	n = a3
	aj = ai
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(n) < 0 {
		goto as
	}
	a7 = n - 9
	a8 = 0
	if base.B2i32(23 < uint32(a7))|base.B2i32(int32(1)<<(uint(a7)%32)&8388627 == a8) == a8 {
		goto at
	}
	s = j + 1
i:
	bb = aj + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bc != 0 {
		j = s
		n = bc
		aj = bb
		goto ar
	}
	t = bb
g:
	al = t
y:
	d = al
e:
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	switch b8 - 1009 {
	case 0:
		goto au
	default:
	case 2:
		goto av
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bg != 0 {
		goto aw
	}
	bh = 0
ax:
	if uint32(d) <= uint32(bh) {
		goto j
	}
	e = 1832
c:
	m.G0 = B + 16
	u = e
	goto W
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	d = bX
	goto e
an:
	if ad&6 == 0 {
		goto ay
	}
	if g == 0 {
		goto az
	}
	if l4 == 0 {
		d = D
		goto e
	}
	if g == 3 {
		goto x
	}
	aT = 0
	if l4 == aT {
		goto aA
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aU == 0 {
		goto aB
	}
	r = l4
	H = aU
	aV = aT
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = r + 1
	if 0 <= base.I32_extend8_s(H) {
		I = aW
		goto o
	}
	Q = -1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if -65 < b1 {
		J = Q
		goto k
	}
	aX = r + 2
	aY = 224
	if H&aY != aY {
		I = aX
		goto o
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if -65 < b2 {
		J = Q
		goto k
	}
	aZ = 240
	if H&aZ == aZ {
		goto aD
	}
	I = r + 3
o:
	ag = aV + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a0 != 0 {
		r = I
		H = a0
		aV = ag
		goto aC
	}
	a1 = 0
	if a1 < ag {
		goto aE
	}
	a2 = a1
aF:
	J = a2
k:
	ah = J
z:
	d = ah
	goto e
ay:
	if ad&270532608 == 0 {
		d = D
		goto e
	}
	e = D
	goto c
az:
	if z != 1 {
		goto x
	}
	aJ = 0
	if l4 == aJ {
		goto aG
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aK == 0 {
		goto aH
	}
	q = l4
	E = aK
	aL = aJ
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = q + 1
	if 0 <= base.I32_extend8_s(E) {
		F = aM
		goto p
	}
	P = -1
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if -65 < bY {
		G = P
		goto l
	}
	aN = q + 2
	aO = 224
	if E&aO != aO {
		F = aN
		goto p
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if -65 < bZ {
		G = P
		goto l
	}
	aP = 240
	if E&aP == aP {
		goto aJ
	}
	F = q + 3
p:
	ae = aL + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		q = F
		E = aQ
		aL = ae
		goto aI
	}
	aR = 0
	if aR < ae {
		goto aK
	}
	aS = aR
aL:
	G = aS
l:
	af = G
A:
	d = af
	goto e
aG:
	af = -1
	goto A
aH:
	af = 0
	goto A
aJ:
	if E&248 != 240 {
		G = P
		goto l
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(q)+3)))
	if -65 < b0 {
		G = P
		goto l
	}
	F = q + 4
	goto p
aK:
	aS = ae
	goto aL
aA:
	ah = -1
	goto z
aB:
	ah = 0
	goto z
aD:
	if H&248 != 240 {
		J = Q
		goto k
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	if -65 < b3 {
		J = Q
		goto k
	}
	I = r + 4
	goto o
aE:
	a2 = ag
	goto aF
ao:
	al = -1
	goto y
aq:
	R = R + 1
	goto ap
aM:
	al = aj
	goto y
as:
	S = -1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if -65 < b4 {
		t = S
		goto g
	}
	a4 = j + 2
	a5 = 224
	if n&a5 != a5 {
		goto aN
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if -65 < b5 {
		t = S
		goto g
	}
	a6 = 240
	if n&a6 == a6 {
		goto aO
	}
	s = j + 3
	goto i
aN:
	s = a4
	goto i
aO:
	if n&248 != 240 {
		t = S
		goto g
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if -65 < b6 {
		t = S
		goto g
	}
	s = j + 4
	goto i
at:
	ak = j
	a9 = n
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch a9 {
	case 0:
		goto aM
	default:
		s = ak
		goto i
	case 9, 10, 13, 32:
	}
	ba = ak + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ak = ba
	a9 = b7
	goto aP
j:
	e = 0
	goto c
av:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bf == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	m.StepsLeft = b - 1
	cd = Fn26269(m, cc+1, B+8, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if uint32(cd) <= uint32(d) {
		goto j
	}
	e = 1831
	goto c
au:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bd != 0 {
		goto aQ
	}
	be = 0
aR:
	if be == d {
		goto j
	}
	e = 1830
	goto c
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	ca = Fn26269(m, b9+1, B+4, 10)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb == 0 {
		be = ca
		goto aR
	}
a:
	m.StepsLeft = b
	return 0
aw:
	cf = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	m.StepsLeft = b - 1
	cg = Fn26269(m, cf+1, B+12, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bh = cg
	goto ax
X:
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8480881, 8462051)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	f = -1
	goto b
Y:
	bi = A
	goto Z
N:
	bp = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if bp != 0 {
		goto aS
	}
	bq = 0
aT:
	if uint32(l6) <= uint32(bq) {
		c = 0
		goto d
	}
	c = 1832
	goto d
O:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if bo == 0 {
		goto aU
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	cw = Fn26269(m, cv+1, N+12, 10)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if uint32(cw) <= uint32(l6) {
		c = 0
		goto d
	}
	c = 1831
	goto d
M:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if bm != 0 {
		goto aV
	}
	bn = 0
aW:
	if bn == l6 {
		c = 0
		goto d
	}
	c = 1830
	goto d
aV:
	cs = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	m.StepsLeft = b - 1
	ct = Fn26269(m, cs+1, N+12, 10)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bn = ct
	goto aW
aU:
	c = 0
	goto d
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	m.StepsLeft = b - 1
	cz = Fn26269(m, cy+1, N+12, 10)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bq = cz
	goto aT
P:
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8480881, 8462014)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = -1
	goto b
Q:
	br = L
	goto R
aX:
	if l7 == 0 {
		goto aY
	}
	by = 1840
	bz = 0
	m.StepsLeft = b - 1
	Fn13076(m, l0, by, l1, l4, bz, l2, bz)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if i != 0 {
		goto aZ
	}
	bA = 1840
a0:
	W = by
	x = bA
	goto n
r:
	goto aX
a1:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bx != 0 {
		bu = 0
		w = bx
		goto q
	}
	goto r
E:
	cF = *(*int32)(unsafe.Add(a, uint32(w)+32))
	m.StepsLeft = b - 1
	bv = Fn13064(m, cF, l5)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bv == 1 {
		W = 1
		x = i
		goto n
	}
	if 0 <= bv {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8480881, 8461974)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	f = -1
	goto b
aY:
	f = 1840
	goto b
aZ:
	bA = i
	goto a0
H:
	cL = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	m.StepsLeft = b - 1
	at = Fn12798(m, cL, l4)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if at == 1 {
		av = as
		aw = 1
		goto s
	}
	if !(at < 0) {
		cO = *(*int32)(unsafe.Add(a, uint32(X)+4))
		Y = at
		au = 1
		Z = cO
		goto I
	}
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8480881, 8461939)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	f = -1
	goto b
J:
	if l7 == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn13076(m, l0, 1839, l1, l4, 0, l2, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if x != 0 {
		goto a3
	}
	bH = 1839
a4:
	f = bH
	goto b
a2:
	f = 1839
	goto b
a3:
	bH = x
	goto a4
K:
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cQ != 1 {
		ap = av
		aq = aw
		ar = ax
		goto F
	}
	goto t
	goto t
}
func Fn13076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aw, c, ax, R, ay, S, az, k, aA, aB, T, aC, U, aD, e, aE int32
	var V, aF, f, aG, g, d, h, W, aH, i, aI, aJ, X, aK, aL, x int32
	var aM, y, Y, aN, aO, aP, z, Z, aa, aQ, aR, ab, aS, aT, aU, aV int32
	var A, aW, ac, aX, B, aY, C, aZ, ad, r, D, s, a0, E, ae, o int32
	var af, j, ag, l, t, ah, a1, a2, a3, a4, a5, a6, a7, u, a8, a9 int32
	var ba, bb, bc, ai, aj, F, bd, be, ak, bf, bg, bh, n, v, al, am int32
	var G, H, bi, p, I, bj, bk, bl, an, bm, J, bn, bo, ao, bp, K int32
	var bq, br, ap, bs, L, bt, bu, aq, bv, N, bw, bx, ar, by, O, bz int32
	var bA, as, bB, P, bC, bD, at, bE, Q, bF, bG, au, bH, w, bI, av int32
	var bJ, q, bK, bL, bM, bN int32
	_, _, _ = aJ, aQ, aS
	aw = m.G0
	c = aw - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = 0
	if l2 != 0 {
		goto i
	}
	R = -1
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ay != 2 {
		k = R
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if S == 0 {
		k = R
		goto e
	}
	az = *(*int32)(unsafe.Add(b, uint32(S)))
	k = az
e:
	m.StepsLeft = a - 1
	Fn12944(m, c+92, l0, l2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l1 == 1840 {
		goto j
	}
	e = *(*int32)(unsafe.Add(b, uint32(l6)))
	aE = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	V = Fn12633(m, aE, 8838920)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = V
	m.StepsLeft = a - 1
	f = Fn12633(m, V, 9040006)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = f
	switch e - 1000 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		g = 8581240
		d = e
		h = f
		goto c
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	default:
	}
	g = 8546006
	d = e
	h = f
c:
	m.StepsLeft = a - 1
	W = Fn12633(m, h, g)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = W
	m.StepsLeft = a - 1
	i = Fn12633(m, W, 9057707)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = i
	if uint32(d-1009) <= 2 {
		goto v
	}
	switch d - 1000 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	}
	if k == 2 {
		goto E
	}
	m.StepsLeft = a - 1
	av = Fn12633(m, i, 9097120)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = av
	q = 0
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, q, av, q, q, q, q)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
b:
	bL = *(*int32)(unsafe.Add(b, uint32(c)+92))
	bM = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	m.T0[bM].(func(*base.Module, int32))(m, bL)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return
i:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	k = ax
	goto e
a:
	m.StepsLeft = a
	return
j:
	aB = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	T = Fn12633(m, aB, 8838920)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = T
	m.StepsLeft = a - 1
	U = Fn12633(m, T, 9040006)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = U
	g = 8596059
	d = 1007
	h = U
	goto c
p:
	g = 8480059
	d = e
	h = f
	goto c
o:
	g = 8480074
	d = e
	h = f
	goto c
u:
	g = 8649177
	d = e
	h = f
	goto c
t:
	g = 8649128
	d = e
	h = f
	goto c
s:
	g = 8649111
	d = e
	h = f
	goto c
q:
	g = 8596059
	d = e
	h = f
	goto c
r:
	g = 8754196
	d = e
	h = f
	goto c
k:
	g = 8678077
	d = e
	h = f
	goto c
l:
	g = 8678051
	d = e
	h = f
	goto c
m:
	g = 8678064
	d = e
	h = f
	goto c
n:
	g = 8678038
	d = e
	h = f
	goto c
v:
	aJ = base.B2i32(k == 2)
	if k == 2 {
		goto F
	}
	X = 9059418
G:
	m.StepsLeft = a - 1
	aK = Fn12633(m, i, X)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = aK
	x = 0
	aM = m.G0
	y = aM - 16
	m.G0 = y
	if l6 == x {
		z = x
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l6)+32))
	if Y == 0 {
		z = x
		goto f
	}
	aN = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	m.StepsLeft = a - 1
	aO = Fn26269(m, aN+1, y+12, 10)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = aO
f:
	Z = 16
	m.G0 = y + Z
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = z
	aa = c - -64
	m.StepsLeft = a - 1
	aQ = Fn26251(m, aa, 24, 8421286, c+Z)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l4
	ab = c + 32
	m.StepsLeft = a - 1
	aS = Fn26251(m, ab, 24, 8421286, c)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)+92))
	aV = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[55])))
	m.StepsLeft = a - 1
	A = Fn12633(m, aU, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = A
	if k == 2 {
		goto H
	}
	B = 0
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, B, A, c+32, c - -64, B, B)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
F:
	X = 9059451
	goto G
H:
	ac = 0
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, ac, A, l3, ab, aa, ac)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = a - 1
	at = Fn12633(m, i, 9097716)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = at
	Q = 0
	bF = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, Q, at, l3, bF, Q, Q)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = a - 1
	as = Fn12633(m, i, 9097784)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = as
	P = 0
	bC = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, P, as, l3, bC, P, P)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = a - 1
	ar = Fn12633(m, i, 9097899)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ar
	O = 0
	bz = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, O, ar, l3, bz, O, O)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = a - 1
	aq = Fn12633(m, i, 9097939)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = aq
	N = 0
	bw = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, N, aq, l3, bw, N, N)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = a - 1
	ap = Fn12633(m, i, 9097587)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ap
	L = 0
	bt = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, L, ap, l3, bt, L, L)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = a - 1
	ao = Fn12633(m, i, 9097653)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ao
	K = 0
	bq = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, K, ao, l3, bq, K, K)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = a - 1
	an = Fn12633(m, i, 9097846)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = an
	J = 0
	bn = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, J, an, l3, bn, J, J)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
D:
	m.StepsLeft = a - 1
	C = Fn12633(m, i, 9095756)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = C
	ad = 0
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = ad
	r = l5
	D = ad
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+64))
	a0 = *(*int32)(unsafe.Add(b, uint32(s)))
	if a0 == 1 {
		goto J
	}
	o = *(*int32)(unsafe.Add(b, uint32(s)+48))
	if o&64 != 0 {
		goto K
	}
	if o&128 != 0 {
		goto L
	}
	if o&256 == 0 {
		goto M
	}
	if o&16777216 != 0 {
		goto N
	}
	if o&33554432 != 0 {
		goto O
	}
	af = 3
P:
	j = af
d:
	ag = *(*int32)(unsafe.Add(b, uint32(r)+68))
	if ag == 0 {
		goto Q
	}
	l = D
	t = ag
	ah = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(t)))
	if a1 != 1007 {
		n = l
		v = ah
		goto g
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(t)+32))
	m.StepsLeft = a - 1
	a3 = Fn13077(m, a2, j, c - -64, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto S
	}
	if l == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	bb = Fn12633(m, l, 9040155)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = bb
U:
	aj = 1
	F = *(*int32)(unsafe.Add(b, uint32(c)+64))
	m.StepsLeft = a - 1
	bd = Fn12633(m, ai, F)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn12633(m, bd, 9040157)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if F == 0 {
		n = ak
		v = aj
		goto g
	}
	bg = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	m.T0[bg].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 0
	n = ak
	v = aj
g:
	al = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if al != 0 {
		l = n
		t = al
		ah = v
		goto R
	}
	if v != 0 {
		p = n
		goto h
	}
	am = *(*int32)(unsafe.Add(b, uint32(r)+64))
	if am == 0 {
		p = n
		goto h
	}
	G = am
	H = n
V:
	bi = *(*int32)(unsafe.Add(b, uint32(G)))
	if bi != 1 {
		r = G
		D = H
		goto I
	}
	p = H
h:
	I = 0
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, I, C, l3, p, I, I)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	m.T0[bk].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
J:
	E = 1
	ae = *(*int32)(unsafe.Add(b, uint32(s)+88))
	switch ae - E {
	case 0:
		j = E
		goto d
	case 1:
		goto W
	default:
	}
	if ae == 46 {
		j = E
		goto d
	}
	j = 3
	goto d
W:
	j = 2
	goto d
K:
	j = 3
	goto d
L:
	j = 0
	goto d
M:
	j = -1
	goto d
N:
	j = 1
	goto d
O:
	af = 2
	goto P
Q:
	G = s
	H = D
	goto V
S:
	m.StepsLeft = a - 1
	Fn12932(m, l0, 8462164, 8593165)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l != 0 {
		goto X
	}
Y:
	u = 0
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, u, C, l3, u, u, u)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
X:
	a6 = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	m.T0[a6].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto Y
T:
	m.StepsLeft = a - 1
	a9 = Fn12619(m, 9040157)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ai = a9
	goto U
E:
	m.StepsLeft = a - 1
	au = Fn12633(m, i, 9097151)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = au
	w = 0
	m.StepsLeft = a - 1
	Fn12935(m, l0, 2, l1, l2, w, au, l3, w, w, w)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13115(m *base.Module, l0 int32, l1 float64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, w, aO, aP, f, aQ, aR, e, aS, aT, aU, c, aV, aW, aX, b int32
	var aY, J, K, aZ, a0, a1, x, L, N, a2, O, k, a3, P, a4, y int32
	var a5, z, l, a6, a7, Q, a8, a9, ba, R, S, bb, T, U, V, bc int32
	var n, bd, W, be, X, Y, Z, aa, ab, q, bf, j, g, o, h, ac int32
	var ad, r, bg, ae, af, bh, ag, ah, ai, A, aj, bi, bj, ak, bk, al int32
	var am, an, ao, B, ap, C, bl, aq, D, E, ar, as, at, au, av, aw int32
	var F, ax, ay, az, bm, aA, bn, G int32
	var s, bo, bp, bq, br, t, u, v, bs, bt, bu, bv int64
	var bw, aB, aC, aD, bx, by, p, H, I, aE, aF, aG, aH, aI, aJ, aK float64
	var aL, aM, aN float64
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(11 < uint32(w))|base.B2i32(int32(1)<<(uint(w)%32)&3088 == i) == i {
		goto j
	}
k:
	aP = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = d - 1
	f = m.T0[aP].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if f == 0 {
		G = i
		goto d
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	m.StepsLeft = d
	return f
d:
	m.StepsLeft = d
	return G
l:
	aR = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = d - 1
	e = m.T0[aR].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if e == 0 {
		G = i
		goto d
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(float64(0), l1)
	*(*int32)(unsafe.Add(a, uint32(e))) = 12
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = d - 1
	c = m.T0[aU].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	aA = i
n:
	m.StepsLeft = d - 1
	Fn13099(m, e)
	a = m.M
	d = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = aA
	goto d
j:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if aO&8190 != 0 {
		goto l
	}
	goto k
a:
	m.StepsLeft = d
	return 0
m:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = d - 1
	b = m.T0[aX].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	d = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K&15 == J {
		goto p
	}
q:
	bw = *(*float64)(unsafe.Add(a, uint32(e)+16))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(bw, base.F64_convert_i32_s(base.I32_extend16_s(aZ<<3)>>4*60))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a1 = a0 & 57345
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(a1)
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x&496 == 0 {
		goto r
	}
	N = x
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = 15
	aB = base.F64_convert_i32_s(a2 + N&O - 1)
	aC = float64(12)
	aD = base.F64_floor(base.F64_div(aB, aC))
	k = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aB, base.F64_mul(aD, aC)), float64(1))) & O
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = k | a3&-16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = a4 + base.I32_trunc_sat_f64_s(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y == 0 {
		goto t
	}
	l = y
u:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	Q = a6&-8191 | a7&8190
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(Q)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a9 = Q&65534 | a8&1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(a9)
	bx = *(*float64)(unsafe.Add(a, uint32(b)+16))
	by = *(*float64)(unsafe.Add(a, uint32(e)+16))
	p = base.F64_add(bx, by)
	H = float64(60)
	if base.F64_ne(p, float64(0)) != 0 {
		goto v
	}
	I = p
w:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = I
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = 14
	aE = base.F64_convert_i32_s(int32(uint32(ba)>>(uint(R)%32))&63 + base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(p)), H))))
	aF = float64(60)
	aG = base.F64_floor(base.F64_div(aE, aF))
	S = base.I32_trunc_sat_f64_u(base.F64_sub(aE, base.F64_mul(aG, aF)))<<(uint(R)%32)&1032192 | P&-1032193
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = 9
	U = 31
	aH = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(aG) + int32(uint32(bb)>>(uint(T)%32))&U)
	aI = float64(24)
	aJ = base.F64_floor(base.F64_div(aH, aI))
	V = base.I32_trunc_sat_f64_u(base.F64_sub(aH, base.F64_mul(aJ, aI)))<<(uint(T)%32)&15872 | S&-15873
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(uint32(bc)>>4) & U
	if 11 < uint32(k-1) {
		goto b
	}
	bd = base.I32_rem_s(l, int32(100))
	if bd != 0 {
		goto x
	}
	W = 1
y:
	if W != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[56])))
	if uint32(n) <= uint32(Y) {
		goto b
	}
	q = Y
e:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = l
	g = bf + (q + base.I32_trunc_sat_f64_s(aJ))
	o = V
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = o & 15
	if g <= 0 {
		goto B
	}
	if 11 < uint32(h-1) {
		goto f
	}
	bj = base.I32_rem_s(j, int32(100))
	if bj != 0 {
		goto C
	}
	ak = 1
D:
	if ak != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[56])))
	if an < g {
		E = an
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g<<4&496 | o&-497
	ao = 11
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == ao {
		goto c
	}
	if o&1048064|base.F64_ne(I, float64(0)) != 0 {
		D = ao
		goto h
	}
	ap = 10
	if B == ap {
		goto c
	}
	C = 1
	bl = base.B2i32(h == C)
	if base.B2i32(bl == 0)&base.B2i32(g&31 != C) != 0 {
		D = ap
		goto h
	}
	if h == C {
		goto c
	}
	aq = 9
	if B == aq {
		goto c
	}
	D = aq
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
c:
	ay = b
	az = c
F:
	m.StepsLeft = d - 1
	Fn13099(m, ay)
	a = m.M
	d = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aA = az
	goto n
o:
	ay = c
	az = i
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K | 1
	goto q
r:
	L = x | 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = L
	goto s
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a5 <= 0 {
		goto G
	}
	z = -1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	l = z
	goto u
G:
	z = 1
	goto H
v:
	I = base.F64_sub(p, base.F64_mul(base.F64_floor(base.F64_div(p, H)), H))
	goto w
b:
	aa = 1
	if uint32(n) <= uint32(aa) {
		goto I
	}
	ab = n
J:
	q = ab
	goto e
K:
	Z = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[57])))
	if uint32(Z) < uint32(n) {
		q = Z
		goto e
	}
	goto b
x:
	W = l & 3
	goto y
z:
	be = base.I32_rem_s(l, int32(400))
	if be != 0 {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[56])))
	if uint32(n) <= uint32(X) {
		goto b
	}
	q = X
	goto e
I:
	ab = aa
	goto J
i:
	at = as + h
	au = 1
	aM = base.F64_convert_i32_s(at - au)
	aN = base.F64_floor(base.F64_div(aM, float64(12)))
	av = base.I32_trunc_sat_f64_s(aN) + j
	if at <= 0 {
		goto L
	}
	aw = au
M:
	if av != 0 {
		goto N
	}
	F = aw
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	ax = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aM, base.F64_mul(aN, float64(12))), float64(1)))&15 | o&-16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	j = F
	g = ar
	o = ax
	goto A
B:
	ac = 24151792
	aK = base.F64_convert_i32_s(h - 2)
	aL = base.F64_floor(base.F64_div(aK, float64(12)))
	ad = j + base.I32_trunc_sat_f64_s(aL)
	if ad != 0 {
		goto P
	}
	r = -1
Q:
	bg = base.I32_rem_s(r, int32(100))
	if bg != 0 {
		goto R
	}
	ae = ac
S:
	if r&3 != 0 {
		goto T
	}
	af = ae
U:
	bh = base.I32_rem_s(r, int32(400))
	if bh != 0 {
		goto V
	}
	ag = 24151744
W:
	ah = 1
	ai = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_sub(aK, base.F64_mul(aL, float64(12))), float64(1)))
	if ai <= ah {
		goto X
	}
	A = ai
Y:
	if 12 <= A {
		goto Z
	}
	aj = A
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(ag+aj<<2-4)))
	ar = g + bi
	as = -1
	goto i
P:
	r = ad
	goto Q
R:
	ae = 24151744
	goto S
T:
	af = ac
	goto U
V:
	ag = af
	goto W
X:
	A = ah
	goto Y
Z:
	aj = 12
	goto aa
g:
	ar = g - E
	as = 1
	goto i
C:
	ak = j & 3
	goto D
E:
	bk = base.I32_rem_s(j, int32(400))
	if bk == 0 {
		goto ab
	}
	am = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[57])))
	if g <= am {
		goto f
	}
	E = am
	goto g
ab:
	al = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[56])))
	if al < g {
		E = al
		goto g
	}
	goto f
L:
	aw = -1
	goto M
N:
	F = av
	goto O
}
func Fn13617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ab, c, aO, ac, ad, ae, af, ag, q, G, H, r, aP, aQ, ah int32
	var aR, I, aS, ai, aT, aU, aj, s, g, t, u, J, ak, al, bP, bQ int32
	var K, L, N, O, l, aV, bR, aW, aX, bS, am, v, n, bT, P, aY int32
	var an, bU, e, w, aZ, bV, bW, a0, bX, bY, a1, bZ, b0, a2, b1, b2 int32
	var a3, b3, b4, a4, b5, b6, a5, b7, b8, a6, b9, ca, a7, cb, cc, a8 int32
	var ao, cd, ce, a9, cf, ba, bb, ap, cg, ch, i, Q, bc, aq, ar, R int32
	var x, as, at, y, z, S, bd, be, au, bf, T, bg, av, bh, bi, aw int32
	var A, B, h, C, U, ax, ay, ci, cj, V, W, X, Y, o, bj, ck int32
	var bk, bl, cl, az, D, p, cm, Z, bm, aA, cn, f, E, bn, co, cp int32
	var bo, cq, cr, bp, cs, ct, bq, cu, cv, br, cw, cx, bs, cy, cz, bt int32
	var cA, cB, bu, cC, cD, bv, cE, cF, bw, aB, cG, cH, bx, cI, by, bz int32
	var aC, cJ, cK, j, aa, bA, aD, cL, aE, bB, cM, bC, d, bD, bE, cN int32
	var bF, bG, bH, bI, bJ, bK, bL, aF, cO, aG, aH, bM, aI, cP, aJ, bN int32
	var bO, aK, cQ, aL, aM, aN int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, F, c5 int64
	var c6 int64
	_ = cM
	k = 0
	ab = m.G0
	c = ab + -64
	m.G0 = c
	aO = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if aO < k {
		goto a
	}
	ac = l0
	ad = aO
	ae = k
	af = k
	ag = 1
	q = k
	G = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = ad
	r = -62
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = c + r
	aQ = aP + 62
	if uint32((H-97)&255) < 26 {
		goto v
	}
	ah = H
w:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ah)
	if ah&255 == 0 {
		aU = aQ
		goto i
	}
	aR = ac + r
	I = int32(*(*int8)(unsafe.Add(a, uint32(aR+63))))
	if I < 0 {
		goto a
	}
	aS = aP + 63
	if uint32((I-97)&255) < 26 {
		goto x
	}
	ai = I
y:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ai)
	if ai&255 == 0 {
		aU = aS
		goto i
	}
	if r == 0 {
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(aR - -64))))
	if 0 <= aT {
		H = aT
		r = r + 2
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
z:
	aN = -1
j:
	m.G0 = c - -64
	m.StepsLeft = b
	return aN
A:
	aj = 0
	s = aj
	g = aU
	t = aj
	u = aj
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = g - c
	if 10 <= J {
		goto B
	}
	if J < 8 {
		goto d
	}
C:
	al = g - 7
	bP = *(*int32)(unsafe.Add(a, uint32(al)))
	bQ = *(*int32)(unsafe.Add(a, uint32(al+3)))
	if bP^1313294639|(bQ^1163022158) == 0 {
		goto D
	}
	if uint32(J) < 23 {
		goto d
	}
	K = g - 22
	cT = *(*int64)(unsafe.Add(a, uint32(K)))
	cU = *(*int64)(unsafe.Add(a, uint32(K+8)))
	cV = *(*int64)(unsafe.Add(a, uint32(K+14)))
	if cT^4991194960717893167|(cU^4926740360552076366)|(cV^4923069100085298271) != 0 {
		goto d
	}
	L = s
	N = t
	O = 1
	l = K
l:
	if uint32(l) <= uint32(c) {
		s = L
		g = l
		t = N
		u = O
		goto k
	}
	aV = l - 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bR == 47 {
		goto E
	}
	aW = l
F:
	s = L
	g = aW
	t = N
	u = O
	goto k
i:
	goto A
v:
	ah = H - 32
	goto w
x:
	ai = I - 32
	goto y
G:
	if uint32(g) <= uint32(c) {
		goto m
	}
	aX = g - 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bS != 47 {
		goto m
	}
	v = aX
	n = q
e:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bT)
	if s != 0 {
		goto H
	}
	P = ae
I:
	if t != 0 {
		goto J
	}
	aY = af
K:
	an = base.B2i32(u != 0) | aY
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bU == 0 {
		goto n
	}
	e = v - c
	w = 0
	aZ = e - 2
	if 43 < uint32(aZ) {
		i = w
		goto b
	}
	switch aZ {
	case 0:
		a8 = e
		goto L
	case 1:
		a7 = e
		goto M
	case 2:
		a6 = e
		goto N
	case 3:
		a5 = e
		goto O
	case 4:
		a4 = e
		goto P
	case 5:
		a3 = e
		goto Q
	case 6:
		a2 = e
		goto R
	case 7:
		a1 = e
		goto S
	case 8:
		a0 = e
		goto T
	default:
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[58]))))
	a0 = e + bW
T:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[58]))))
	a1 = a0 + bY
S:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[58]))))
	a2 = a1 + b0
R:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[58]))))
	a3 = a2 + b2
Q:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[58]))))
	a4 = a3 + b4
P:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<1)+uint32(_consts[58]))))
	a5 = a4 + b6
O:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[58]))))
	a6 = a5 + b8
N:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[58]))))
	a7 = a6 + ca
M:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb<<1)+uint32(_consts[58]))))
	a8 = a7 + cc
L:
	ao = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+e-ao))))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<(uint(ao)%32))+uint32(_consts[58]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<(uint(ao)%32))+uint32(_consts[58]))))
	ba = ce + (a8 + cf)
	if 921 < uint32(ba) {
		i = w
		goto b
	}
	bb = ba << 3
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[59])))
	if ap < 0 {
		i = w
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[60]))))
	if a9 != cg {
		i = w
		goto b
	}
	m.StepsLeft = b - 1
	ch = Fn26279(m, ab+-63, ap+24164609)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		i = w
		goto b
	}
	i = bb + 24157232
b:
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q == 112 {
		goto n
	}
	if Q != 113 {
		goto U
	}
	m.StepsLeft = b - 1
	bM = Fn26172(m, 14)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		goto V
	}
	aI = 9104394
W:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cP != 0 {
		goto X
	}
	aJ = 8896874
Y:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if 0 <= bN {
		ac = aJ
		ad = bN
		ae = P
		af = an
		ag = 0
		q = n
		G = 1
		goto h
	}
	goto a
d:
	goto G
B:
	ak = g - 9
	cR = *(*int64)(unsafe.Add(a, uint32(ak)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if base.B2i32(cR^5281688058567218223|(cS^84) == 0) == 0 {
		goto C
	}
	L = 1
	N = t
	O = u
	l = ak
	goto l
D:
	L = s
	N = 1
	O = u
	l = al
	goto l
E:
	aW = aV
	goto F
m:
	if J < 9 {
		v = g
		n = q
		goto e
	}
	am = g - 9
	cW = *(*int64)(unsafe.Add(a, uint32(am)))
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(am+8))))
	if base.B2i32(cW^5282253280860133935|(cX^88) == 0) == 0 {
		v = g
		n = q
		goto e
	}
	v = am
	n = 1
	goto e
H:
	P = 1
	goto I
J:
	aY = 3
	goto K
n:
	m.StepsLeft = b - 1
	bO = Fn26172(m, 14)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto Z
	}
	aK = 9104394
aa:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cQ != 0 {
		goto ab
	}
	aL = 8896874
ac:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM == 0 {
		goto a
	}
	if 0 <= base.I32_extend8_s(aM) {
		ac = aL
		ad = aM
		ae = P
		af = an
		q = n
		goto h
	}
	goto a
U:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if bc < 0 {
		goto a
	}
	aq = l1
	ar = bc
	R = 0
	x = 1
	as = P
	at = an
	y = k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = -62
	S = ar
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = z + c
	be = bd + 62
	if uint32((S-97)&255) < 26 {
		goto ae
	}
	au = S
af:
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(au)
	if au&255 == 0 {
		bi = be
		goto p
	}
	bf = aq + z
	T = int32(*(*int8)(unsafe.Add(a, uint32(bf+63))))
	if T < 0 {
		goto a
	}
	bg = bd + 63
	if uint32((T-97)&255) < 26 {
		goto ag
	}
	av = T
ah:
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(av)
	if av&255 == 0 {
		bi = bg
		goto p
	}
	if z == 0 {
		goto a
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(bf - -64))))
	if 0 <= bh {
		z = z + 2
		S = bh
		goto ad
	}
	goto a
ai:
	aw = 0
	A = aw
	B = aw
	h = bi
	C = aw
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = h - c
	if 10 <= U {
		goto aj
	}
	if U < 8 {
		goto f
	}
ak:
	ay = h - 7
	ci = *(*int32)(unsafe.Add(a, uint32(ay)))
	cj = *(*int32)(unsafe.Add(a, uint32(ay+3)))
	if ci^1313294639|(cj^1163022158) == 0 {
		goto al
	}
	if uint32(U) < 23 {
		goto f
	}
	V = h - 22
	c0 = *(*int64)(unsafe.Add(a, uint32(V)))
	c1 = *(*int64)(unsafe.Add(a, uint32(V+8)))
	c2 = *(*int64)(unsafe.Add(a, uint32(V+14)))
	if c0^4991194960717893167|(c1^4926740360552076366)|(c2^4923069100085298271) != 0 {
		goto f
	}
	W = A
	X = B
	Y = 1
	o = V
r:
	if uint32(o) <= uint32(c) {
		A = W
		B = X
		h = o
		C = Y
		goto q
	}
	bj = o - 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ck == 47 {
		goto am
	}
	bk = o
an:
	A = W
	B = X
	h = bk
	C = Y
	goto q
p:
	goto ai
ae:
	au = S - 32
	goto af
ag:
	av = T - 32
	goto ah
ao:
	if uint32(h) <= uint32(c) {
		goto s
	}
	bl = h - 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cl != 47 {
		goto s
	}
	D = bl
	p = y
g:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cm)
	if B != 0 {
		goto ap
	}
	Z = as
aq:
	if A != 0 {
		goto ar
	}
	bm = at
as:
	aA = bm | C
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cn == 0 {
		goto t
	}
	f = D - c
	E = 0
	bn = f - 2
	if 43 < uint32(bn) {
		j = E
		goto c
	}
	switch bn {
	case 0:
		bw = f
		goto at
	case 1:
		bv = f
		goto au
	case 2:
		bu = f
		goto av
	case 3:
		bt = f
		goto aw
	case 4:
		bs = f
		goto ax
	case 5:
		br = f
		goto ay
	case 6:
		bq = f
		goto az
	case 7:
		bp = f
		goto aA
	case 8:
		bo = f
		goto aB
	default:
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[58]))))
	bo = f + cp
aB:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cq<<1)+uint32(_consts[58]))))
	bp = bo + cr
aA:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[58]))))
	bq = bp + ct
az:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[58]))))
	br = bq + cv
ay:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[58]))))
	bs = br + cx
ax:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy<<1)+uint32(_consts[58]))))
	bt = bs + cz
aw:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[58]))))
	bu = bt + cB
av:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cC<<1)+uint32(_consts[58]))))
	bv = bu + cD
au:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<1)+uint32(_consts[58]))))
	bw = bv + cF
at:
	aB = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c+f-aB))))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<(uint(aB)%32))+uint32(_consts[58]))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(aB)%32))+uint32(_consts[58]))))
	by = cH + (bw + cI)
	if 921 < uint32(by) {
		j = E
		goto c
	}
	bz = by << 3
	aC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	if aC < 0 {
		j = E
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[60]))))
	if bx != cJ {
		j = E
		goto c
	}
	m.StepsLeft = b - 1
	cK = Fn26279(m, ab+-63, aC+24164609)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		j = E
		goto c
	}
	j = bz + 24157232
c:
	if j == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aa == 112 {
		goto t
	}
	if aa == 113 {
		goto aC
	}
	cM = base.B2i32(R == G)
	if R == G {
		goto aD
	}
	bC = 104
aE:
	m.StepsLeft = b - 1
	d = Fn26299(m, bC)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = F
	bD = 20
	bE = Q * bD
	cN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cN
	c5 = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aa*bD)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = c6
	if x != 0 {
		goto aG
	}
	bF = 8327
aH:
	if x != 0 {
		goto aI
	}
	bG = 8329
aJ:
	if ag != 0 {
		goto aK
	}
	bH = bG
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	if x != 0 {
		goto aM
	}
	bI = 8331
aN:
	if x != 0 {
		goto aO
	}
	bJ = 8333
aP:
	if ag != 0 {
		goto aQ
	}
	bK = bJ
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if R == G {
		aN = d
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 0
	aN = d
	goto j
f:
	goto ao
aj:
	ax = h - 9
	cY = *(*int64)(unsafe.Add(a, uint32(ax)))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(ax+8))))
	if base.B2i32(cY^5281688058567218223|(cZ^84) == 0) == 0 {
		goto ak
	}
	W = A
	X = 1
	Y = C
	o = ax
	goto r
al:
	W = 1
	X = B
	Y = C
	o = ay
	goto r
am:
	bk = bj
	goto an
s:
	if U < 9 {
		D = h
		p = y
		goto g
	}
	az = h - 9
	c3 = *(*int64)(unsafe.Add(a, uint32(az)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(az+8))))
	if base.B2i32(c3^5282253280860133935|(c4^88) == 0) == 0 {
		D = h
		p = y
		goto g
	}
	D = az
	p = 1
	goto g
ap:
	Z = 1
	goto aq
ar:
	bm = 3
	goto as
t:
	m.StepsLeft = b - 1
	bL = Fn26172(m, 14)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto aS
	}
	aF = 9104394
aT:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cO != 0 {
		goto aU
	}
	aG = 8896874
aV:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH == 0 {
		goto a
	}
	if 0 <= base.I32_extend8_s(aH) {
		aq = aG
		ar = aH
		as = Z
		at = aA
		y = p
		goto o
	}
	goto a
aC:
	m.StepsLeft = b - 1
	bA = Fn26172(m, 14)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto aW
	}
	aD = 9104394
aX:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cL != 0 {
		goto aY
	}
	aE = 8896874
aZ:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if 0 <= bB {
		aq = aE
		ar = bB
		R = 1
		x = 0
		as = Z
		at = aA
		y = p
		goto o
	}
	goto a
aW:
	aD = bA
	goto aX
aY:
	aE = aD
	goto aZ
aD:
	bC = 96
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[0])) = 48
	goto z
aG:
	bF = 8326
	goto aH
aI:
	bG = 8328
	goto aJ
aK:
	bH = bF
	goto aL
aM:
	bI = 8330
	goto aN
aO:
	bJ = 8332
	goto aP
aQ:
	bK = bI
	goto aR
aS:
	aF = bL
	goto aT
aU:
	aG = aF
	goto aV
V:
	aI = bM
	goto W
X:
	aJ = aI
	goto Y
Z:
	aK = bO
	goto aa
ab:
	aL = aK
	goto ac
}
func Fn13976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aX, c, aq, ar, J, as, aY, aZ, a0, a1, at, S, a2, au, a3 int32
	var av, K, L, d, B, T, U, C, a4, a5, a6, v, N, a7, V, W int32
	var a8, a9, aw, k, w, X, ax, O, Y, Z, ay, ba, az, bb, aA, aB int32
	var bc, aC, bd, aD, aE, aF, be, bf, bg, aG, D, bh, bi, bj, bk, aH int32
	var bl, aI, bm, aJ, aK, E, bn, aL, aM, aN, P, aa, ab, bo, bp, Q int32
	var bq, br, bs, bt, ac, bu, aO, ad, ae, aP, aQ, F, f, bv, bw, bx int32
	var x, by, bz, aR, aS, n, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, y, o, af, bU, ag, ah int32
	var ai, aj, ak, aT, p, q, l, r, s, t, bV, bW, bX, bY, e, G int32
	var g, H, I, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, i, h, j, u, cg, aU, R, ch, aV, al, ci, cj int32
	var am, an, ck, ao, cl, aW, z, A int32
	_, _, _, _, _, _ = br, bN, bP, bW, ca, cc
	ap = 0
	aX = m.G0
	c = aX - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	if l0 == ap {
		goto q
	}
	aq = 8767860
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch ar - 109 {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8:
		J = aq
		goto f
	case 9:
		goto s
	default:
	}
	if ar != 186 {
		J = aq
		goto f
	}
r:
	J = 8792452
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	as = 21
	m.StepsLeft = b - 1
	Fn13920(m, as, 8550199, c+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 145953
	*(*int32)(unsafe.Add(a, uint32(c))) = 8692014
	m.StepsLeft = b - 1
	Fn13920(m, 21, 8838207, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	z = as
	A = c
b:
	m.G0 = A + 32
	m.StepsLeft = b
	return z
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if a0 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
u:
	if l1 != 0 {
		goto v
	}
	at = 9104394
w:
	S = at
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a2 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	au = Fn13972(m, l0, S, -1, 128, 0, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if au != 0 {
		af = au
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if av != 0 {
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = bT
	o = 0
c:
	if o == 0 {
		S = y
		goto x
	}
	af = o
h:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = l0
	ah = l4
	ai = bU
	aj = c
	ak = af
A:
	aT = 0
	if ai == aT {
		i = ag
		h = ah
		j = aj
		u = ak
		goto d
	}
	p = ag
	q = ah
	l = ai
	r = aT
	s = aj
	t = ak
e:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+151)))
	if bV != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn13923(m, l)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if r == 0 {
		i = p
		h = q
		j = s
		u = t
		goto d
	}
	e = p
	G = q
	g = r
	H = s
	I = t
D:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(bZ) <= uint32(g) {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(b0) <= uint32(g) {
		goto E
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(g) < uint32(b2) {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = g
	i = e
	h = G
	j = H
	u = I
d:
	if u != 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+83)))
	if cg != 0 {
		goto j
	}
	aU = 0
	if h != 0 {
		aW = aU
		goto k
	}
	z = aU
	A = j
	goto b
q:
	J = 8891610
	goto f
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn13992(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto u
v:
	at = l1
	goto w
y:
	af = 0
	goto h
z:
	K = 0
	L = K
	d = av
	B = K
	T = K
	U = K
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	C = Fn13973(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if l2 == 0 {
		aO = L
		ad = d
		ae = B
		aP = T
		aQ = U
		goto l
	}
	if C != 100 {
		goto G
	}
	if L != 0 {
		k = B
		w = T
		goto H
	}
I:
	if d != 0 {
		goto J
	}
	v = 0
K:
	m.StepsLeft = b - 1
	N = Fn13945(m, l0, base.I64_extend_i32_u(v<<3|4))
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if N == 0 {
		ag = l0
		ah = l4
		ai = d
		aj = c
		ak = C
		goto A
	}
	if v != 0 {
		goto L
	}
M:
	if C != 100 {
		P = N
		aa = v
		ab = U
		goto N
	}
	k = N
	w = v
H:
	X = k + w<<2
	if w != 0 {
		goto O
	}
	aN = 0
P:
	*(*int32)(unsafe.Add(a, uint32(X+aN<<2))) = 0
	P = k
	aa = w
	ab = X
N:
	m.StepsLeft = b - 1
	bo = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, aa, ab, P)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bo == 0 {
		aO = 1
		ad = Q
		ae = P
		aP = aa
		aQ = ab
		goto l
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+151)))
	if bq != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn13923(m, Q)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	Fn13992(m, l0, ac)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = l0
	G = l4
	g = P
	H = c
	I = ac
	goto D
S:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(F)+151)))
	if bv != 0 {
		goto T
	}
	x = 0
U:
	m.StepsLeft = b - 1
	Fn13923(m, F)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = bz - 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	n = aR + aS
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[64]))))
	if bB&aS != 0 {
		aR = n
		goto V
	}
	if f == 0 {
		y = n
		o = x
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(bC) <= uint32(f) {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bD) <= uint32(f) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(f) < uint32(bF) {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	y = n
	o = x
	goto c
g:
	goto S
l:
	if C == 100 {
		L = aO
		d = ad
		B = ae
		T = aP
		U = aQ
		goto F
	}
	F = ad
	f = ae
	goto g
G:
	if base.B2i32(C != 101)|L != 0 {
		F = d
		f = B
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a5&1 != 0 {
		goto I
	}
	F = d
	f = B
	goto g
J:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	v = a6
	goto K
L:
	V = 0
	W = N
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a8 = Fn13993(m, d, V)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	aw = V + 1
	if v != aw {
		V = aw
		W = W + 4
		goto X
	}
	goto M
O:
	ax = 0
	O = ax
	Y = X
	Z = ax
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn13994(m, d, O)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay
	if base.B2i32(d == 0)|ay != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if az == 0 {
		goto o
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if uint32(bb) <= uint32(O) {
		goto o
	}
	aC = az + Z
Z:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aE == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	bf = Fn13983(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aG = bf
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG
	if int64(1)<<(uint(base.I64_extend_i32_u(bd&63))%64)&-6148914691236517206 != 0 {
		goto n
	}
	D = 100
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if bh != 0 {
		p = l0
		q = l4
		l = d
		r = k
		s = c
		t = D
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bi != 0 {
		p = l0
		q = l4
		l = d
		r = k
		s = c
		t = D
		goto e
	}
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < bk {
		goto ad
	}
ae:
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(aH)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = bl + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if aI == aH {
		p = l0
		q = l4
		l = d
		r = k
		s = c
		t = D
		goto e
	}
	m.StepsLeft = b - 1
	Fn13984(m, aI, 8395940, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 7
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+164))
	if aK == 0 {
		p = l0
		q = l4
		l = d
		r = k
		s = c
		t = D
		goto e
	}
	E = aK
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 7
	bn = *(*int32)(unsafe.Add(a, uint32(E)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = bn + 1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+164))
	if aL != 0 {
		E = aL
		goto af
	}
	p = l0
	q = l4
	l = d
	r = k
	s = c
	t = D
	goto e
ag:
	aN = w
	goto P
n:
	aM = O + 1
	if w != aM {
		O = aM
		Y = Y + 4
		Z = Z + 40
		goto Y
	}
	goto ag
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = 25
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = aB
	m.StepsLeft = b - 1
	Fn13992(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aC = 24999776
	goto Z
aa:
	aF = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+83)))
	if be == aF {
		aG = aF
		goto ac
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto ae
Q:
	m.StepsLeft = b - 1
	br = Fn13982(m, Q)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto R
T:
	m.StepsLeft = b - 1
	bw = Fn13982(m, F)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = bw
	goto U
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bH != 0 {
		goto ah
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[65]))
	if bJ != 0 {
		goto ai
	}
aj:
	bR = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = n
	o = x
	goto c
W:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = f
	y = n
	o = x
	goto c
ah:
	m.StepsLeft = b - 1
	Fn13925(m, l0, f)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	y = n
	o = x
	goto c
ai:
	bK = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 75669840
	bO = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = bO - bL
	bP = 75669876
	bQ = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = bQ - 1
	goto aj
B:
	m.StepsLeft = b - 1
	bW = Fn13982(m, l)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto C
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if b4 != 0 {
		goto ak
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[65]))
	if b6 != 0 {
		goto al
	}
am:
	ce = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ce].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	i = e
	h = G
	j = H
	u = I
	goto d
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = g
	i = e
	h = G
	j = H
	u = I
	goto d
ak:
	m.StepsLeft = b - 1
	Fn13925(m, e, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	i = e
	h = G
	j = H
	u = I
	goto d
al:
	b7 = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 75669840
	cb = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = cb - b8
	cc = 75669876
	cd = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = cd - 1
	goto am
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	z = aW
	A = j
	goto b
j:
	m.StepsLeft = b - 1
	R = Fn13983(m, i, u)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aV = 0
	if base.B2i32(h == 0)|base.B2i32(R == aV) == aV {
		goto an
	}
	if h == 0 {
		z = R
		A = j
		goto b
	}
	aW = R
	goto k
an:
	m.StepsLeft = b - 1
	al = Fn13995(m, i)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if al == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cj = Fn26286(m, al)
	a = m.M
	b = m.StepsLeft
	am = cj + 1
	m.StepsLeft = b - 1
	an = Fn13931(m, base.I64_extend_i32_u(am))
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if an == 0 {
		goto p
	}
	if am != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	z = R
	A = j
	goto b
p:
	ao = 7
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	Fn13992(m, i, ao)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	z = ao
	A = j
	goto b
ao:
	base.MemoryCopy(m, an, al, am)
	goto ap
}
func Fn14196(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, af, b, s, d, t, A, B, u, ag, ah, C, ai, k, D, aj int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, H, v, I, J int32
	var at, au, av, aw, w, ax, l, ay, az, aA, K, aB, L, aC, aD, aE int32
	var aF, aG, N, O, n, P, g, h, i, j, aH, Q, aI, o, aJ, aK int32
	var aL, R, aM, S, aN, aO, aP, aQ, aR, p, T, q, aS, U, aT, x int32
	var V, aU, y, W, X, aV, r, aW, aX, aY, Y, aZ, Z, a0, a1, a2 int32
	var a3, a4, aa, ab, z, ac, e int32
	var ad, ae int64
	f = l1
	af = m.G0
	b = af - 192
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f <= s {
		e = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if t != s {
		goto n
	}
	if f != 1 {
		goto o
	}
p:
	B = 1
	if uint32((t-B)&255) <= uint32(B) {
		goto q
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	k = C
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(k)
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(D)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aj&3 == 1 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 128
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ap, 13, b+112)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	G = ar
t:
	if G == 0 {
		goto f
	}
u:
	H = 5
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	switch v - 2 {
	case 0, 4, 8, 25, 44:
		e = H
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto v
	default:
	}
	switch v - 63 {
	case 0:
		I = 3
		goto w
	default:
	case 10:
		e = H
		goto a
	}
v:
	I = 3850
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	e = I
a:
	m.G0 = b + 192
	m.StepsLeft = c
	return e
g:
	e = 0
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(f)
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(X)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aV&3 == 1 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	a2 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, a1, 13, b+16)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	aa = a3
y:
	if aa == 0 {
		goto d
	}
z:
	ab = 5
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	switch z - 2 {
	case 0, 4, 8, 25, 44:
		e = ab
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto A
	default:
	}
	switch z - 63 {
	case 0:
		ac = 3
		goto B
	default:
	case 10:
		e = ab
		goto a
	}
A:
	ac = 3850
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	e = ac
	goto a
i:
	W = y
	ae = 510
	X = y + 2
	goto h
C:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aU + V
	goto d
j:
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(aT)
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	if f != 2 {
		y = x
		goto i
	}
	W = x
	ae = 1
	X = x + 1
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	aw = *(*int32)(unsafe.Add(a, _consts[70]))
	ad = base.I64_extend_i32_s(aw + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	w = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if ax&3 == w {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	aE = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, aD, 13, b+80)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	N = aF
E:
	if N != 0 {
		goto l
	}
	O = 0
	h = O
	i = O
	j = w
c:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	aH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(aH)
	Q = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(Q)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aI&3 == 1 {
		goto F
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	aP = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aO, 13, b+48)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	p = aQ
e:
	T = j & base.B2i32(p != 0)
	if T != 0 {
		goto G
	}
	q = h
H:
	switch q {
	case 0:
		goto C
	default:
	case 5:
		e = q
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if T != 0 {
		goto I
	}
	U = i
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U
	e = q
	goto a
K:
	if k != 0 {
		goto j
	}
	goto k
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 1 < at {
		e = 5
		goto a
	}
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(au)
	av = *(*int32)(unsafe.Add(a, _consts[70]))
	y = av
	goto i
o:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	if f != 4 {
		goto j
	}
	if s != 2 {
		goto m
	}
	k = 1
	goto r
n:
	A = 5
	if 1 < uint32(f) {
		e = A
		goto a
	}
	if uint32(t) <= 2 {
		goto p
	}
	e = A
	goto a
q:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag + u
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah + u
	goto g
f:
	if f != 4 {
		goto K
	}
	J = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(J)
	if k == 0 {
		goto k
	}
	goto m
s:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if ak != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(D + 2)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 160
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	E = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, al, 13, b+96)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if E < 0 {
		goto u
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+29)) = uint8(F)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao + F
	G = E
	goto t
b:
	m.StepsLeft = c
	return 0
l:
	n = 0
	P = 5
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	switch g - 2 {
	case 0, 4, 8, 25, 44:
		h = P
		i = g
		j = n
		goto c
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto L
	default:
	}
	switch g - 63 {
	case 0:
		goto M
	default:
	case 10:
		h = P
		i = g
		j = n
		goto c
	}
L:
	h = 3850
	i = g
	j = n
	goto c
D:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+29)))
	if ay != 0 {
		h = 0
		i = 0
		j = w
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 160
	aA = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	K = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, az, 13, b - -64)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if K < 0 {
		goto l
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+29)) = uint8(L)
	aC = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aC + L
	N = K
	goto E
M:
	h = 3
	i = g
	j = n
	goto c
N:
	p = 1
	goto e
F:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+29)))
	if aJ != 0 {
		p = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(Q + 2)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 160
	aL = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	R = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aK, 13, b+32)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if R < 0 {
		goto N
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+29)) = uint8(S)
	aN = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aN + S
	p = R
	goto e
G:
	q = 2058
	goto H
I:
	U = aS
	goto J
x:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+29)))
	if aW != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(W + 2)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 160
	aY = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	Y = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aX, 13, b)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if Y < 0 {
		goto z
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+29)) = uint8(Z)
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = a0 + Z
	aa = Y
	goto y
}
func Fn14431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bx, g, aB, by, bz, bA, bB, bC, E, bD, bE, bF, bG, bH, bI int32
	var bJ, F, bK, bL, bM, aC, bN, bO, bP, h, bQ, c, o, aD, aE, K int32
	var aF, L, p, aG, aH, bR, aI, aJ, N, bS, bT, bU, aK, aL, i, bV int32
	var bW, bX, bY, bZ, b0, b1, O, P, q, b2, Q, b3, R, S, aM, aN int32
	var T, b4, b5, U, V, b6, r, s, aO, aP, b7, W, b8, b9, ca, cb int32
	var X, cc, cd, ce, cf, d, t, l, aQ, aR, Y, aS, Z, u, aT, aU int32
	var cg, aV, aW, aa, ch, ci, cj, aX, aY, j, ck, cl, cm, cn, co, cp int32
	var cq, ab, ac, v, cr, ad, cs, ae, af, aZ, a0, ag, ct, cu, ah, ai int32
	var cv, w, x, a1, a2, cw, a3, cx, cy, cz, cA, cB, e, y, n, a4 int32
	var a5, aj, a6, ak, z, a7, a8, cC, a9, ba, al, cD, cE, cF, bb, bc int32
	var k, cG, cH, cI, cJ, cK, cL, cM, am, an, A, cN, ao, cO, ap, aq int32
	var bd, be, ar, cP, cQ, as, at, cR, B, C, bf, bg, cS, au, cT, cU int32
	var cV, G, cW, cX, cY, bh, cZ, c0, bi, H, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, I, J, da, db, bj, D, av, aw, ax, dc, dd, ay, bk int32
	var de, az, aA, df, dg, dh, di, bl, dj, dk, dl, bm, dm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, dn, do int64
	_ = bO
	f = 0
	bx = m.G0
	g = bx - 16
	m.G0 = g
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	default:
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn14058(m, l1, dg, dh, 1, -1)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return 0
E:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if bl == 0 {
		goto F
	}
	bm = -1
	m.StepsLeft = b - 1
	Fn14058(m, l1, bl, bm, 1, bm)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	goto a
D:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if da != 0 {
		az = I
		aA = J
		goto l
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if base.B2i32(db == 0)|base.B2i32(uint32(J) < 2) != 0 {
		az = I
		aA = J
		goto l
	}
	bj = 1
	D = J - bj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = D + I
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(aw != 91)&base.B2i32(aw != 46) != 0 {
		goto m
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	m.StepsLeft = b - 1
	dc = Fn14425(m, l0+176, ax, I+bj, ax)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if 4294967291 <= uint32(dc) {
		goto m
	}
	bk = D
H:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	az = de
	aA = bk
l:
	m.StepsLeft = b - 1
	Fn14067(m, l1, az, base.I64_extend_i32_u(aA), -1, 1)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	goto a
C:
	dn = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c4 != 0 {
		goto I
	}
J:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if c6 != 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	do = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn14067(m, l1, c8, do, -1, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = dn
	goto a
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bh == 0 {
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if cZ == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bi = 24
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(c0+bh*bi-bi))))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if c1&144 != 0 {
		goto L
	}
	c3 = 4
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(H))) = bw
	goto a
A:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if cW&144 != 0 {
		goto M
	}
	cY = 4
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(cY)
	*(*int64)(unsafe.Add(a, uint32(G))) = bv
	goto a
z:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cB == 12 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = cS
O:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(au+cT))))
	if 10 < uint32(cU&15) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14432(m, l0+176, au, l1, 1)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	goto a
y:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cf == 12 {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = cw
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a3+cx))))
	cz = *(*int32)(unsafe.Add(a, uint32(cy&15<<2)+uint32(_consts[72])))
	m.StepsLeft = b - 1
	Fn14058(m, l1, cz, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	goto a
x:
	h = l0 + 176
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bQ == 12 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = b7
S:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	m.StepsLeft = b - 1
	Fn14432(m, h, W, l1, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+W))))
	if uint32(cb&15) < 11 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = 74
	*(*uint8)(unsafe.Add(a, uint32(X)+19)) = uint8(cc)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	ce = cd | 2048
	*(*uint16)(unsafe.Add(a, uint32(X)+16)) = uint16(ce)
	goto a
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aB == 0 {
		goto T
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch bG - 11 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bO = Fn13988(m, bN, 8883085, -1, aC, -1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto a
T:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if by == 1 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if bz == 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bA == 12 {
		goto W
	}
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if bD&144 != 0 {
		goto X
	}
	bF = 4
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(E))) = bn
	goto a
W:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14432(m, l0+176, bB, l1, 1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
X:
	m.StepsLeft = b - 1
	Fn13987(m, E, bn)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int64)(unsafe.Add(a, uint32(bJ+aB*24-8)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if bK&144 != 0 {
		goto Y
	}
	bM = 4
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(bM)
	*(*int64)(unsafe.Add(a, uint32(F))) = bo
	goto a
V:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14432(m, l0+176, bH, l1, 1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	goto a
Y:
	m.StepsLeft = b - 1
	Fn13987(m, F, bo)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	goto a
R:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(o) <= uint32(c) {
		r = f
		s = f
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+c))))
	K = int32(uint32(aE) >> 4)
	if 192 <= uint32(aE) {
		goto Z
	}
	U = 1
	V = K
aa:
	bq = base.I64_extend_i32_u(U) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(V)&255)
	if uint64(base.I64_extend_i32_u(o)) < uint64(bq) {
		goto ab
	}
ac:
	r = U
	s = V
c:
	aO = c + s + r
	if uint32(aO) < uint32(o) {
		goto ad
	}
	aP = c
ae:
	W = aP
	goto S
Z:
	if K == 12 {
		goto af
	}
	L = g + 4
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch K - 13 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	aK = c + 8
	if uint32(p) <= uint32(aK) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aL + c
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if bV != 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if bW != 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if bX != 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if bY != 0 {
		R = 0
		S = 0
		goto n
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	O = bZ<<16 | b0<<24 | b1<<8
	P = aK + aL
	q = 9
o:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = O | b2
	bp = base.I64_extend_i32_u(q) + (base.I64_extend_i32_u(Q) + base.I64_extend_i32_u(c))
	if uint64(bp) <= uint64(base.I64_extend_i32_u(p)) {
		R = q
		S = Q
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if uint64(base.I64_extend_i32_u(p-b3)) < uint64(bp) {
		goto i
	}
	R = q
	S = Q
n:
	*(*int32)(unsafe.Add(a, uint32(L))) = S
	T = R
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = T
	s = b4
	goto c
ai:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+aD))))
	U = 2
	V = b5
	goto aa
af:
	aF = c + 1
	if uint32(aF) < uint32(o) {
		goto ai
	}
	r = 0
	s = f
	goto c
d:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	T = aN
	goto p
i:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = aM
	T = aM
	goto p
ah:
	aI = c + 4
	if uint32(p) <= uint32(aI) {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aJ + c
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	O = bS<<16 | bT<<24 | bU<<8
	P = aI + aJ
	q = 5
	goto o
ag:
	aG = c + 2
	if uint32(p) <= uint32(aG) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+aH+1))))
	O = bR << 8
	P = aG + aH
	q = 3
	goto o
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(base.I64_extend_i32_u(o-b6)) < uint64(bq) {
		r = 0
		s = f
		goto c
	}
	goto ac
ad:
	aP = aO
	goto ae
P:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(t) <= uint32(d) {
		w = f
		x = f
		goto e
	}
	l = l0 + 176
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+d))))
	Y = int32(uint32(aR) >> 4)
	if 192 <= uint32(aR) {
		goto aj
	}
	ah = 1
	ai = Y
ak:
	bs = base.I64_extend_i32_u(ah) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(ai)&255)
	if uint64(base.I64_extend_i32_u(t)) < uint64(bs) {
		goto al
	}
am:
	w = ah
	x = ai
e:
	a1 = d + x + w
	if uint32(a1) < uint32(t) {
		goto an
	}
	a2 = d
ao:
	a3 = a2
	goto Q
aj:
	if Y == 12 {
		goto ap
	}
	Z = g + 8
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch Y - 13 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	aX = d + 8
	if uint32(u) <= uint32(aX) {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	j = aY + d
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if ck != 0 {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if cl != 0 {
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if cm != 0 {
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if cn != 0 {
		ae = 0
		af = 0
		goto q
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	ab = co<<16 | cp<<24 | cq<<8
	ac = aX + aY
	v = 9
r:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = ab | cr
	br = base.I64_extend_i32_u(v) + (base.I64_extend_i32_u(ad) + base.I64_extend_i32_u(d))
	if uint64(br) <= uint64(base.I64_extend_i32_u(u)) {
		ae = v
		af = ad
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if uint64(base.I64_extend_i32_u(u-cs)) < uint64(br) {
		goto j
	}
	ae = v
	af = ad
q:
	*(*int32)(unsafe.Add(a, uint32(Z))) = af
	ag = ae
s:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = ag
	x = ct
	goto e
as:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aQ))))
	ah = 2
	ai = cu
	goto ak
ap:
	aS = d + 1
	if uint32(aS) < uint32(t) {
		goto as
	}
	w = 0
	x = f
	goto e
f:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0
	ag = a0
	goto s
j:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = aZ
	ag = aZ
	goto s
ar:
	aV = d + 4
	if uint32(u) <= uint32(aV) {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = aW + d
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	ab = ch<<16 | ci<<24 | cj<<8
	ac = aV + aW
	v = 5
	goto r
aq:
	aT = d + 2
	if uint32(u) <= uint32(aT) {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d+aU+1))))
	ab = cg << 8
	ac = aT + aU
	v = 3
	goto r
al:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(base.I64_extend_i32_u(t-cv)) < uint64(bs) {
		w = 0
		x = f
		goto e
	}
	goto am
an:
	a2 = a1
	goto ao
N:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(y) <= uint32(e) {
		B = f
		C = f
		goto g
	}
	n = l0 + 176
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+e))))
	aj = int32(uint32(a5) >> 4)
	if 192 <= uint32(a5) {
		goto at
	}
	as = 1
	at = aj
au:
	bu = base.I64_extend_i32_u(as) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(at)&255)
	if uint64(base.I64_extend_i32_u(y)) < uint64(bu) {
		goto av
	}
aw:
	B = as
	C = at
g:
	bf = e + C + B
	if uint32(bf) < uint32(y) {
		goto ax
	}
	bg = e
ay:
	au = bg
	goto O
at:
	if aj == 12 {
		goto az
	}
	ak = g + 12
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch aj - 13 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	bb = e + 8
	if uint32(z) <= uint32(bb) {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	k = bc + e
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if cG != 0 {
		goto h
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if cH != 0 {
		goto h
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if cI != 0 {
		goto h
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if cJ != 0 {
		ap = 0
		aq = 0
		goto t
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	am = cK<<16 | cL<<24 | cM<<8
	an = bb + bc
	A = 9
u:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am | cN
	bt = base.I64_extend_i32_u(A) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(e))
	if uint64(bt) <= uint64(base.I64_extend_i32_u(z)) {
		ap = A
		aq = ao
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if uint64(base.I64_extend_i32_u(z-cO)) < uint64(bt) {
		goto k
	}
	ap = A
	aq = ao
t:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aq
	ar = ap
v:
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = ar
	C = cP
	goto g
aC:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a4))))
	as = 2
	at = cQ
	goto au
az:
	a6 = e + 1
	if uint32(a6) < uint32(y) {
		goto aC
	}
	B = 0
	C = f
	goto g
h:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = be
	ar = be
	goto v
k:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd
	ar = bd
	goto v
aB:
	a9 = e + 4
	if uint32(z) <= uint32(a9) {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	al = ba + e
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	am = cD<<16 | cE<<24 | cF<<8
	an = a9 + ba
	A = 5
	goto u
aA:
	a7 = e + 2
	if uint32(z) <= uint32(a7) {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e+a8+1))))
	am = cC << 8
	an = a7 + a8
	A = 3
	goto u
av:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(base.I64_extend_i32_u(y-cR)) < uint64(bu) {
		B = 0
		C = f
		goto g
	}
	goto aw
ax:
	bg = bf
	goto ay
M:
	m.StepsLeft = b - 1
	Fn13987(m, G, bv)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto a
L:
	m.StepsLeft = b - 1
	Fn13987(m, H, bw)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	goto a
I:
	m.StepsLeft = b - 1
	Fn14429(m, l0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn14060(m, l1)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	goto a
m:
	ay = 1
	if uint32(ay) < uint32(D) {
		D = D - ay
		goto G
	}
	bk = ay
	goto H
F:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn14058(m, l1, dj, dk, 0, -1)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, at, d, c, l, q, r, s, au, t, av, u, J, K, L, N int32
	var v, w, aw, O, ax, ay, az, aA, P, Q, R, S, aB, aC, aD, x int32
	var aE, aF, aG, aH, aI, T, y, U, V, f, aJ, aK, W, z, X, A int32
	var aL, B, Y, aM, aN, Z, aO, aP, aa, g, ab, h, ac, aQ, ad, ae int32
	var aR, af, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ag, n int32
	var ah, a4, a5, a6, a7, a8, a9, ba, ai, bb, bc, bd, be, aj, bf, C int32
	var bg, bh, bi, bj, bk, bl, ak, i, bm, bn, bo, bp, D, bq, br, bs int32
	var bt, e, o, bu, bv, bw, E, bx, by, al, am, F, bz, an, bA, bB int32
	var bC, p, ao, ap, aq, bD, G, bE, bF, bG, bH, j, ar, H, bI, as int32
	var I, bJ int32
	_, _, _ = br, bA, bF
	k = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	if base.B2i32(l1 == k)|base.B2i32(c == k) != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = 1
	r = l + q ^ q - q
	switch l - 19 {
	case 0:
		goto k
	default:
		al = l3
	case 24, 25:
		goto l
	case 26, 27:
		goto m
	case 30:
		goto n
	case 31:
		goto o
	case 32, 33:
		goto p
	case 34, 35, 36, 37, 38, 39:
		g = l3
		ab = r
		goto f
	case 156:
		goto q
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am&536870913 == 536870912 {
		goto s
	}
	if am&268435457 == 268435456 {
		goto b
	}
	ap = base.B2i32(al != 0)
	m.StepsLeft = b - 1
	aq = Fn14703(m, l0, l1, d+12)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bE <= G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = G + 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = bH + G*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = 17
b:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(H) {
		goto g
	}
	bI = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(l0+H<<2)+132)) = ar
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(I) {
		goto c
	}
	bJ = I + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l0+I<<2)+132)) = as
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
o:
	if l3 != 0 {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = bw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = E
	m.StepsLeft = b - 1
	Fn14708(m, l0, l1, l2, E)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14599(m, c, E)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn14709(m, l0, l1, l2, 8662, l3)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
p:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	C = Fn14703(m, l0, bf, d+12)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bh == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+83)))
	if bj == 0 {
		goto v
	}
	i = 75670256
w:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bm != C {
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bn != 95 {
		goto d
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	bp = bo | 128
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bp)
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bq <= D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = bt + D*20
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(o)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(o)
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 176 {
		goto y
	}
	ad = ac
z:
	ae = ad & 255
	if ae != 177 {
		goto A
	}
	af = h
B:
	aS = *(*int32)(unsafe.Add(a, uint32(af)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1 < aT {
		al = g
		goto r
	}
C:
	if g == 128 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aU&4194304 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aV = Fn14705(m, l0, l1, d+4, d, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = aX
	n = aV
	ah = aY
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn14704(m, l0, a4, a5, ab, ag, ah, l2, g, int32(uint32(a6)>>10)&1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	if g != 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+83)))
	if bd != 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = be + n*20
G:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bb
	goto b
m:
	if l == 45 {
		goto H
	}
	aa = 54
I:
	g = 128
	ab = aa
	goto f
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if U&532480 == 0 {
		A = y
		goto i
	}
	V = U
	f = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V&524288 != 0 {
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aK != 114 {
		A = f
		goto i
	}
	W = f + 12
L:
	z = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X&532480 != 0 {
		V = X
		f = z
		goto J
	}
	A = z
i:
	aL = base.B2i32(T == 46)
	if T == 46 {
		goto M
	}
	B = 16
N:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	Z = 0
	if aL^base.B2i32(aN != Z) == Z {
		goto O
	}
	m.StepsLeft = b - 1
	Fn14677(m, l0, Y, l2, B)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn14677(m, l0, aH, l2, l3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((s-43)&255) {
		v = l1
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = Fn14713(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	u = Fn14713(m, av)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if J&268435457 != 268435456 {
		goto P
	}
Q:
	if s == 44 {
		goto R
	}
	L = u
S:
	w = L
T:
	if l1 != w {
		goto U
	}
	O = l1 + 12
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+6)))
	if ay&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+6)))
	if aA&64 != 0 {
		goto j
	}
	P = O
	Q = l1 + 16
V:
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l == 44 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = aD - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	m.StepsLeft = b - 1
	Fn14677(m, l0, S, x, l3^16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14612(m, l0, R, l2, l3)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14599(m, c, x)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
e:
	w = v
	goto T
X:
	if base.B2i32(J&536870913 != 536870912)&base.B2i32(K&268435457 != 268435456) != 0 {
		v = l1
		goto e
	}
	if s == 44 {
		goto Y
	}
	N = t
Z:
	v = N
	goto e
P:
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if K&536870913 != 536870912 {
		goto X
	}
	goto Q
R:
	L = t
	goto S
Y:
	N = u
	goto Z
U:
	m.StepsLeft = b - 1
	Fn14612(m, l0, w, l2, l3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	P = l1 + 16
	Q = O
	goto V
W:
	m.StepsLeft = b - 1
	Fn14612(m, l0, S, l2, l3)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14612(m, l0, R, l2, l3)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = aJ + 8
	goto L
M:
	B = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn14612(m, l0, Y, l2, B)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
H:
	aa = 53
	goto I
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ad = aQ
	goto z
A:
	if ae != 139 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = aR
	goto B
h:
	m.StepsLeft = b - 1
	aZ = Fn14703(m, l0, h, d+12)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a2 = Fn14703(m, l0, a1, d+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = aZ
	n = 0
	ah = a2
	goto D
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+83)))
	if a9 != 0 {
		goto aa
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = ba + n*20
ab:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = l2
	goto b
aa:
	ai = 75670256
	goto ab
F:
	aj = 75670256
	goto G
v:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ak = 20
	i = bk + bl*ak - ak
	goto w
x:
	m.StepsLeft = b - 1
	br = Fn14124(m, c, r, C, l2, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn14708(m, l0, l1, l2, l2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
s:
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(bz <= F) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = F + 1
		bC = *(*int32)(unsafe.Add(a, uint32(c)+104))
		p = bC + F*20
		ao = 0
		*(*int32)(unsafe.Add(a, uint32(p)+16)) = ao
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(p))) = 9
		goto b
	}
	an = 0
	m.StepsLeft = b - 1
	bA = Fn14124(m, c, 9, an, l2, an)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	bF = Fn14124(m, c, 17, aq, l2, ap)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mN, f, c, e, mO, d0, d, o, O, mP, h, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, mQ, aJ, aK, ae, aL, cf, cg, ch, ci, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, q, eq, er int32
	var r, es, et, eu, ev, ew, ex, ey, s, ez, eA, t, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, cj, ck int32
	var cl, eT, eU, eV, eW, eX, eY, eZ, e0, cm, cn, co, e1, e2, e3, e4 int32
	var e5, e6, e7, cp, cq, cr, e8, e9, fa, fb, fc, fd, cs, ct, cu, fe int32
	var ff, fg, fh, P, fi, af, fj, fk, mR, fl, mS, mT, cv, mU, mV, mW int32
	var cw, aM, mX, mY, mZ, fm, fn, m0, m1, m2, m3, m4, m5, cx, m6, m7 int32
	var cy, m8, fo, ag, fp, fq, fr, m9, fs, na, ft, fu, fv, nb, nc, fw int32
	var cz, aN, fx, nd, ne, fy, fz, ah, fA, fB, fC, fD, fE, nf, ng, fF int32
	var nh, fG, fH, ni, cA, aO, fI, nj, fJ, nk, cB, fK, nl, i, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, nm, aP, aQ, ai, aR, cC, cD int32
	var cE, cF, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var u, ga, gb, v, gc, gd, ge, gf, gg, gh, gi, w, gj, gk, x, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, cG, cH, cI, gE, gF, gG, gH, gI, gJ, gK, gL, cJ, cK, cL, gM int32
	var gN, gO, gP, gQ, gR, gS, cM, cN, cO, gT, gU, gV, gW, gX, gY, cP int32
	var cQ, cR, gZ, g0, g1, g2, Q, g3, aj, g4, g5, nn, g6, no, np, cS int32
	var nq, nr, ns, cT, aS, nt, nu, nv, g7, g8, nw, nx, ny, nz, nA, nB int32
	var cU, nC, nD, aT, ak, aU, g9, ha, al, aV, aW, aX, hb, hc, nE, nF int32
	var j, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, nG, aY, aZ, am int32
	var a0, cV, cW, cX, cY, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, y, hC, hD, z, hE, hF, hG, hH, hI, hJ, hK, A, hL int32
	var hM, B, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, cZ, c0, c1, h5, h6, h7, h8, h9, ia, ib, ic, c2 int32
	var c3, c4, id, ie, ig, ih, ii, ij, ik, c5, c6, c7, il, im, in, io int32
	var ip, iq, c8, c9, da, ir, is, it, iu, R, iv, an, iw, ix, nH, iy int32
	var nI, nJ, db, nK, nL, nM, dc, a1, nN, nO, nP, iz, a2, iA, iB, ao int32
	var a3, a4, a5, iC, iD, a6, iE, iF, ap, a7, a8, a9, iG, iH, nQ, k int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, nR, ba, bb, aq, bc int32
	var dd, de, df, dg, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, i6, C, i7, i8, D, i9, ja, jb, jc, jd, je, jf, E, jg, jh int32
	var F, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, dh, di, dj, jA, jB, jC, jD, jE, jF, jG, jH, dk, dl int32
	var dm, jI, jJ, jK, jL, jM, jN, jO, dn, do, dp, jP, jQ, jR, jS, jT int32
	var jU, dq, dr, ds, jV, jW, jX, jY, S, jZ, ar, j0, j1, nS, j2, nT int32
	var nU, dt, nV, nW, nX, du, bd, nY, nZ, n0, j3, be, T, bf, j4, j5 int32
	var as, bg, bh, bi, j6, j7, K, dv, L, j8, bj, j9, ka, at, bk, bl int32
	var bm, kb, kc, n1, dw, n2, kd, n3, dx, n4, ke, bn, kf, bo, n5, bp int32
	var n6, kg, n7, n8, kh, n9, oa, ki, ob, oc, kj, kk, kl, p, bq, od int32
	var l, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, oe, br, bs, au int32
	var bt, dy, dz, dA, dB, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH int32
	var kI, kJ, kK, G, kL, kM, H, kN, kO, kP, kQ, kR, kS, kT, I, kU int32
	var kV, J, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int32
	var la, lb, lc, ld, dC, dD, dE, le, lf, lg, lh, li, lj, lk, ll, dF int32
	var dG, dH, lm, ln, lo, lp, lq, lr, ls, dI, dJ, dK, lt, lu, lv, lw int32
	var lx, ly, dL, dM, dN, lz, lA, lB, lC, U, lD, av, lE, lF, of, lG int32
	var og, oh, dO, oi, oj, ok, dP, bu, ol, om, on, lH, n, lI, oo, op int32
	var oq, or, os, ot, dQ, ou, ov, lJ, bv, aw, bw, lK, lL, ax, bx, by int32
	var bz, lM, lN, V, bA, lO, lP, ay, bB, bC, bD, lQ, lR, ow, ox, lS int32
	var W, bE, X, bF, lT, lU, az, bG, bH, bI, lV, lW, dR, g, oy, oz int32
	var Y, bJ, lX, lY, aA, bK, bL, bM, lZ, l4, Z, bN, l5, l6, aB, bO int32
	var bP, bQ, l7, l8, oA, bR, l9, bS, dS, oB, oC, ma, aa, bT, ab, bU int32
	var mb, mc, aC, bV, bW, bX, md, me, oD, mf, ac, bY, ad, bZ, mg, mh int32
	var aD, b0, b1, b2, mi, mj, N, b3, aE, b4, mk, ml, aF, b5, b6, b7 int32
	var mm, mn, aG, oE, mo, oF, dT, mp, mq, b8, mr, b9, oG, ca, oH, ms int32
	var oI, oJ, mt, oK, oL, mu, oM, oN, mv, mw, cb, aH, mx, cc, my, cd int32
	var oO, ce, oP, mz, oQ, oR, mA, oS, oT, mB, oU, oV, dU, dV, dW, mC int32
	var dX, dY, mD, mE, oW, oX, mF, dZ, mG, mH, mI, aI int32
	var mJ, oY, oZ, mK, o0, o1, o2, o3, mL, mM, o4, o5, o6, o7 int64
	_, _ = oz, oA
	mN = m.G0
	f = mN - 160
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = *(*int32)(unsafe.Add(a, uint32(c)+200))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if mO != 0 {
		goto d
	}
	if l1 == 0 {
		goto g
	}
	d0 = -1
	if e == d0 {
		goto g
	}
	if l3 != e+16 {
		aI = d0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	d = c + 208
	o = c + 32
	O = f - -64
	if uint32(e) <= 64 {
		goto v
	}
	nl = m.G0
	i = nl + -64
	fL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	nm = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = f
	aQ = 25145056
	ai = 64
	aR = nm
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = fV
	cD = fU
	cE = fT
	cF = fS
	fW = aR
	fX = fR
	fY = fN
	fZ = 1634760805
	f0 = 857760878
	f1 = 2036477234
	f2 = fP
	f3 = fL
	f4 = fO
	f5 = fQ
	f6 = fM
	f7 = 1797285236
	f8 = 22
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = cF + f7
	u = 16
	ga = base.I32_rotl(f3^f9, u)
	gb = f4 + ga
	v = 12
	gc = base.I32_rotl(cF^gb, v)
	gd = gc + f9
	ge = cC + fZ
	gf = base.I32_rotl(fW^ge, u)
	gg = fX + gf
	gh = base.I32_rotl(cC^gg, v)
	gi = gh + ge
	w = 8
	gj = base.I32_rotl(gi^gf, w)
	gk = gj + gg
	x = 7
	gl = base.I32_rotl(gk^gh, x)
	gm = gd + gl
	gn = cE + f1
	gp = base.I32_rotl(f6^gn, u)
	gq = f2 + gp
	gr = base.I32_rotl(cE^gq, v)
	gs = gr + gn
	gt = base.I32_rotl(gs^gp, w)
	gu = base.I32_rotl(gm^gt, u)
	gv = cD + f0
	gw = base.I32_rotl(fY^gv, u)
	gx = f5 + gw
	gy = base.I32_rotl(cD^gx, v)
	gz = gy + gv
	gA = base.I32_rotl(gz^gw, w)
	gB = gA + gx
	gC = gu + gB
	gD = base.I32_rotl(gC^gl, v)
	cG = gD + gm
	cH = base.I32_rotl(cG^gu, w)
	cI = cH + gC
	gE = base.I32_rotl(cI^gD, x)
	gF = base.I32_rotl(ga^gd, w)
	gG = gF + gb
	gH = base.I32_rotl(gG^gc, x)
	gI = gs + gH
	gJ = base.I32_rotl(gA^gI, u)
	gK = gk + gJ
	gL = base.I32_rotl(gK^gH, v)
	cJ = gL + gI
	cK = base.I32_rotl(cJ^gJ, w)
	cL = cK + gK
	gM = base.I32_rotl(cL^gL, x)
	gN = gq + gt
	gO = base.I32_rotl(gN^gr, x)
	gP = gz + gO
	gQ = base.I32_rotl(gj^gP, u)
	gR = gG + gQ
	gS = base.I32_rotl(gR^gO, v)
	cM = gS + gP
	cN = base.I32_rotl(cM^gQ, w)
	cO = cN + gR
	gT = base.I32_rotl(cO^gS, x)
	gU = base.I32_rotl(gy^gB, x)
	gV = gU + gi
	gW = base.I32_rotl(gF^gV, u)
	gX = gN + gW
	gY = base.I32_rotl(gX^gU, v)
	cP = gY + gV
	cQ = base.I32_rotl(cP^gW, w)
	cR = cQ + gX
	gZ = base.I32_rotl(cR^gY, x)
	g0 = 2
	g1 = f8 - g0
	if uint32(g0) < uint32(g1) {
		cC = gE
		cD = gZ
		cE = gT
		cF = gM
		fW = cN
		fX = cL
		fY = cK
		fZ = cP
		f0 = cM
		f1 = cJ
		f2 = cR
		f3 = cQ
		f4 = cO
		f5 = cI
		f6 = cH
		f7 = cG
		f8 = g1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = cQ + fL
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = cH + fM
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cK + fN
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cN + aR
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = cO + fO
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cR + fP
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cI + fQ
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cL + fR
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gM + fS
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = gT + fT
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = gZ + fU
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gE + fV
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cG + 1797285236
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cJ + 2036477234
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cM + 857760878
	*(*int32)(unsafe.Add(a, uint32(i))) = cP + 1634760805
	g2 = 64
	if uint32(g2) <= uint32(ai) {
		goto y
	}
	Q = ai
z:
	g3 = 0
	if ai != 1 {
		goto A
	}
	aS = g3
B:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(aS+i))))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aS))))
	nv = nt ^ nu
	*(*uint8)(unsafe.Add(a, uint32(aP+aS))) = uint8(nv)
C:
	g7 = ai - Q
	if g7 != 0 {
		aP = aP + Q
		aQ = aQ + Q
		ai = g7
		aR = aR + 1
		goto w
	}
	g8 = 0
	nw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mK = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = mK
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = nz
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mK
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g8
	nA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = nA & 268435455
	nB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cU = 268435452
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = nB & cU
	nC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = nC & cU
	nD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = g8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = nD & cU
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	aT = c + 148
	ak = 16
	aU = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if aU != 0 {
		goto D
	}
	aV = aT
	aW = ak
E:
	aX = aW & 15
	if 16 <= uint32(aW) {
		goto F
	}
	hc = aV
G:
	if aX != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
h:
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = base.I64_extend_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 13
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if nE != 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if a6 != 0 {
		goto J
	}
	a7 = l2
	a8 = e
K:
	a9 = a8 & 15
	if 16 <= uint32(a8) {
		goto L
	}
	iH = a7
M:
	if a9 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
i:
	if e != 0 {
		goto O
	}
j:
	be = 25145056
	T = (0 - e) & 15
	bf = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if bf != 0 {
		goto P
	}
	bg = be
	bh = T
Q:
	bi = bh & 15
	if 16 <= uint32(bh) {
		goto R
	}
	j7 = bg
S:
	if bi != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
k:
	K = 16
	dv = O
	L = O
	j8 = 64
U:
	o0 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(dv))) = o1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if bj != 0 {
		goto V
	}
	bk = L
	bl = K
W:
	bm = bl & 15
	if 16 <= uint32(bl) {
		goto X
	}
	kc = bk
Y:
	if bm != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
l:
	m.StepsLeft = b - 1
	Fn17013(m, f, j8)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto e
	}
	dw = c + 132
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n2 != 0 {
		goto aa
	}
	kd = L
ab:
	m.StepsLeft = b - 1
	Fn17395(m, d, kd)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = -1
	dx = l1 + e
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n4 != 0 {
		goto ac
	}
	ke = 0
	bn = ke
	kf = ke
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = L + bn
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	bp = l2 + e + bn
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	kg = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(bo+kg))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+kg))))
	kh = 2
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo+kh))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(bp+kh))))
	ki = 3
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(bo+ki))))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ki))))
	kj = kf | (n5 ^ n6) | (n7 ^ n8) | (n9 ^ oa) | (ob ^ oc)
	kk = bn + 4
	if 16 != kk {
		bn = kk
		kf = kj
		goto ad
	}
	if kj&255 == 0 {
		goto a
	}
	kl = l3 - 16
	if kl != 0 {
		goto ae
	}
af:
	aI = -1
c:
	m.G0 = f + 160
	m.StepsLeft = b
	return aI
f:
	aI = -1
	goto c
a:
	aI = l3
	goto c
d:
	if l2 == 0 {
		goto ag
	}
	if l1 == 0 {
		goto ah
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if ow != 0 {
		goto ai
	}
aj:
	dR = -1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dR
	if e != dR {
		goto ak
	}
	g = l3
al:
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if oy != 0 {
		goto am
	}
	Z = c + 208
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+224))
	if bN != 0 {
		goto an
	}
	bO = l2
	bP = g
ao:
	bQ = bP & 15
	if 16 <= uint32(bP) {
		goto ap
	}
	l8 = bO
aq:
	if bQ != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+224)) = 0
m:
	m.StepsLeft = b - 1
	oA = Fn16950(m, l0, l1, l2, g)
	a = m.M
	b = m.StepsLeft
as:
	o5 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o5 + base.I64_extend_i32_u(g)
	if l3 == g {
		goto a
	}
	bR = l1 + g
	l9 = 0
	bS = g
	dS = g + l2
at:
	oB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if oB != 0 {
		goto au
	}
av:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+176))
	mf = oD & 15
	if mf != 0 {
		goto aw
	}
ax:
	N = c + 208
	b3 = c + 168
	aE = 16
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+224))
	if b4 != 0 {
		goto ay
	}
	b5 = b3
	b6 = aE
az:
	b7 = b6 & 15
	if 16 <= uint32(b6) {
		goto aA
	}
	mn = b5
aB:
	if b7 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = 0
n:
	aG = c + 132
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if oE != 0 {
		goto aD
	}
	mo = f
aE:
	m.StepsLeft = b - 1
	Fn17395(m, N, mo)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto e
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = dT
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if (base.B2i32(dS == dT)|l9)&1 == dT {
		goto aF
	}
	if mp != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+192))
	aH = 0
	if cb == aH {
		goto aG
	}
	mx = cb & 3
	if 4 <= uint32(cb) {
		goto aH
	}
	dW = aH
	mC = aH
aI:
	dX = f + dW
	dY = aG + dW
	mD = mC
	mE = mx
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	mF = oW ^ oX | mD
	dZ = 1
	mG = mE - dZ
	if mG != 0 {
		dX = dX + dZ
		dY = dY + dZ
		mD = mF
		mE = mG
		goto aJ
	}
	mH = mF
aK:
	mI = mH & 255
aL:
	if mI != 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	p = c + 48
	bq = c + 32
	od = m.G0
	l = od + -64
	km = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(c)))
	oe = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = p
	bs = 25145056
	au = 64
	bt = oe
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = kw
	dz = kv
	dA = ku
	dB = kt
	kx = bt
	ky = ks
	kz = ko
	kA = 1634760805
	kB = 857760878
	kC = 2036477234
	kD = kq
	kE = km
	kF = kp
	kG = kr
	kH = kn
	kI = 1797285236
	kJ = 22
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = dB + kI
	G = 16
	kL = base.I32_rotl(kE^kK, G)
	kM = kF + kL
	H = 12
	kN = base.I32_rotl(dB^kM, H)
	kO = kN + kK
	kP = dy + kA
	kQ = base.I32_rotl(kx^kP, G)
	kR = ky + kQ
	kS = base.I32_rotl(dy^kR, H)
	kT = kS + kP
	I = 8
	kU = base.I32_rotl(kT^kQ, I)
	kV = kU + kR
	J = 7
	kW = base.I32_rotl(kV^kS, J)
	kX = kO + kW
	kY = dA + kC
	kZ = base.I32_rotl(kH^kY, G)
	k0 = kD + kZ
	k1 = base.I32_rotl(dA^k0, H)
	k2 = k1 + kY
	k3 = base.I32_rotl(k2^kZ, I)
	k4 = base.I32_rotl(kX^k3, G)
	k5 = dz + kB
	k6 = base.I32_rotl(kz^k5, G)
	k7 = kG + k6
	k8 = base.I32_rotl(dz^k7, H)
	k9 = k8 + k5
	la = base.I32_rotl(k9^k6, I)
	lb = la + k7
	lc = k4 + lb
	ld = base.I32_rotl(lc^kW, H)
	dC = ld + kX
	dD = base.I32_rotl(dC^k4, I)
	dE = dD + lc
	le = base.I32_rotl(dE^ld, J)
	lf = base.I32_rotl(kL^kO, I)
	lg = lf + kM
	lh = base.I32_rotl(lg^kN, J)
	li = k2 + lh
	lj = base.I32_rotl(la^li, G)
	lk = kV + lj
	ll = base.I32_rotl(lk^lh, H)
	dF = ll + li
	dG = base.I32_rotl(dF^lj, I)
	dH = dG + lk
	lm = base.I32_rotl(dH^ll, J)
	ln = k0 + k3
	lo = base.I32_rotl(ln^k1, J)
	lp = k9 + lo
	lq = base.I32_rotl(kU^lp, G)
	lr = lg + lq
	ls = base.I32_rotl(lr^lo, H)
	dI = ls + lp
	dJ = base.I32_rotl(dI^lq, I)
	dK = dJ + lr
	lt = base.I32_rotl(dK^ls, J)
	lu = base.I32_rotl(k8^lb, J)
	lv = lu + kT
	lw = base.I32_rotl(lf^lv, G)
	lx = ln + lw
	ly = base.I32_rotl(lx^lu, H)
	dL = ly + lv
	dM = base.I32_rotl(dL^lw, I)
	dN = dM + lx
	lz = base.I32_rotl(dN^ly, J)
	lA = 2
	lB = kJ - lA
	if uint32(lA) < uint32(lB) {
		dy = le
		dz = lz
		dA = lt
		dB = lm
		kx = dJ
		ky = dH
		kz = dG
		kA = dL
		kB = dI
		kC = dF
		kD = dN
		kE = dM
		kF = dK
		kG = dE
		kH = dD
		kI = dC
		kJ = lB
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = dM + km
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = dD + kn
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = dG + ko
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = dJ + bt
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = dK + kp
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = dN + kq
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = dE + kr
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = dH + ks
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = lm + kt
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = lt + ku
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = lz + kv
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = le + kw
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dC + 1797285236
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dF + 2036477234
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dI + 857760878
	*(*int32)(unsafe.Add(a, uint32(l))) = dL + 1634760805
	lC = 64
	if uint32(lC) <= uint32(au) {
		goto aO
	}
	U = au
aP:
	lD = 0
	if au != 1 {
		goto aQ
	}
	bu = lD
aR:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(bu+l))))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(bs+bu))))
	on = ol ^ om
	*(*uint8)(unsafe.Add(a, uint32(br+bu))) = uint8(on)
aS:
	lH = au - U
	if lH != 0 {
		br = br + U
		bs = bs + U
		au = lH
		bt = bt + 1
		goto aM
	}
	n = c + 208
	lI = 0
	oo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+200)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mL = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = mL
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = or
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = mL
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = lI
	os = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = os & 268435455
	ot = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dQ = 268435452
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ot & dQ
	ou = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ou & dQ
	ov = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = lI
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ov & dQ
	mM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = mM
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	lJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lJ
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = mM
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = lJ
	if e == -1 {
		goto d
	}
	bv = c + 148
	aw = 13
	bw = *(*int32)(unsafe.Add(a, uint32(n)+224))
	if bw != 0 {
		goto aT
	}
	bx = bv
	by = aw
aU:
	bz = by & 15
	if 16 <= uint32(by) {
		goto aV
	}
	lN = bx
aW:
	if bz != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 13
	goto d
v:
	mP = m.G0
	h = mP + -64
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	mQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = f
	aK = 25145056
	ae = 128
	aL = mQ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = eb
	cg = ea
	ch = d9
	ci = d8
	ec = aL
	ed = d7
	ee = d3
	ef = 1634760805
	eg = 857760878
	eh = 2036477234
	ei = d5
	ej = d1
	ek = d4
	el = d6
	em = d2
	en = 1797285236
	eo = 22
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = ci + en
	q = 16
	eq = base.I32_rotl(ej^ep, q)
	er = ek + eq
	r = 12
	es = base.I32_rotl(ci^er, r)
	et = es + ep
	eu = cf + ef
	ev = base.I32_rotl(ec^eu, q)
	ew = ed + ev
	ex = base.I32_rotl(cf^ew, r)
	ey = ex + eu
	s = 8
	ez = base.I32_rotl(ey^ev, s)
	eA = ez + ew
	t = 7
	eB = base.I32_rotl(eA^ex, t)
	eC = et + eB
	eD = ch + eh
	eE = base.I32_rotl(em^eD, q)
	eF = ei + eE
	eG = base.I32_rotl(ch^eF, r)
	eH = eG + eD
	eI = base.I32_rotl(eH^eE, s)
	eJ = base.I32_rotl(eC^eI, q)
	eK = cg + eg
	eL = base.I32_rotl(ee^eK, q)
	eM = el + eL
	eN = base.I32_rotl(cg^eM, r)
	eO = eN + eK
	eP = base.I32_rotl(eO^eL, s)
	eQ = eP + eM
	eR = eJ + eQ
	eS = base.I32_rotl(eR^eB, r)
	cj = eS + eC
	ck = base.I32_rotl(cj^eJ, s)
	cl = ck + eR
	eT = base.I32_rotl(cl^eS, t)
	eU = base.I32_rotl(eq^et, s)
	eV = eU + er
	eW = base.I32_rotl(eV^es, t)
	eX = eH + eW
	eY = base.I32_rotl(eP^eX, q)
	eZ = eA + eY
	e0 = base.I32_rotl(eZ^eW, r)
	cm = e0 + eX
	cn = base.I32_rotl(cm^eY, s)
	co = cn + eZ
	e1 = base.I32_rotl(co^e0, t)
	e2 = eF + eI
	e3 = base.I32_rotl(e2^eG, t)
	e4 = eO + e3
	e5 = base.I32_rotl(ez^e4, q)
	e6 = eV + e5
	e7 = base.I32_rotl(e6^e3, r)
	cp = e7 + e4
	cq = base.I32_rotl(cp^e5, s)
	cr = cq + e6
	e8 = base.I32_rotl(cr^e7, t)
	e9 = base.I32_rotl(eN^eQ, t)
	fa = e9 + ey
	fb = base.I32_rotl(eU^fa, q)
	fc = e2 + fb
	fd = base.I32_rotl(fc^e9, r)
	cs = fd + fa
	ct = base.I32_rotl(cs^fb, s)
	cu = ct + fc
	fe = base.I32_rotl(cu^fd, t)
	ff = 2
	fg = eo - ff
	if uint32(ff) < uint32(fg) {
		cf = eT
		cg = fe
		ch = e8
		ci = e1
		ec = cq
		ed = co
		ee = cn
		ef = cs
		eg = cp
		eh = cm
		ei = cu
		ej = ct
		ek = cr
		el = cl
		em = ck
		en = cj
		eo = fg
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ct + d1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ck + d2
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = cn + d3
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cq + aL
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cr + d4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cu + d5
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = cl + d6
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = co + d7
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = e1 + d8
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e8 + d9
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fe + ea
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eT + eb
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cj + 1797285236
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cm + 2036477234
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cp + 857760878
	*(*int32)(unsafe.Add(a, uint32(h))) = cs + 1634760805
	fh = 64
	if uint32(fh) <= uint32(ae) {
		goto a0
	}
	P = ae
a1:
	fi = 0
	if ae != 1 {
		goto a2
	}
	aM = fi
a3:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+h))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aM))))
	mZ = mX ^ mY
	*(*uint8)(unsafe.Add(a, uint32(aJ+aM))) = uint8(mZ)
a4:
	fm = ae - P
	if fm != 0 {
		aJ = aJ + P
		aK = aK + P
		ae = fm
		aL = aL + 1
		goto aY
	}
	fn = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mJ = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = mJ
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = m3
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fn
	m4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = m4 & 268435455
	m5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cx = 268435452
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = m5 & cx
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = m6 & cx
	m7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = fn
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = m7 & cx
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = base.I64_extend_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 13
	cy = f + 48
	oY = *(*int64)(unsafe.Add(a, uint32(c)+148))
	*(*int64)(unsafe.Add(a, uint32(cy))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = oZ
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if m8 != 0 {
		goto a5
	}
	if e == 0 {
		goto b
	}
	fz = 0
	if e != 1 {
		goto a6
	}
	aO = fz
a7:
	fI = aO + O
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aO))))
	*(*uint8)(unsafe.Add(a, uint32(fI))) = uint8(fJ)
	nk = fJ ^ nj
	*(*uint8)(unsafe.Add(a, uint32(l1+aO))) = uint8(nk)
b:
	cB = (0 - e) & 15
	if cB != 0 {
		goto a8
	}
a9:
	fK = cB + e
	K = fK + 32
	dv = O + fK
	L = cy
	j8 = 128
	goto U
a0:
	P = fh
	goto a1
a2:
	af = fi
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = aJ + af
	fk = af + h
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	fl = aK + af
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	mT = mR ^ mS
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(mT)
	cv = 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(fk+cv))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(fl+cv))))
	mW = mU ^ mV
	*(*uint8)(unsafe.Add(a, uint32(fj+cv))) = uint8(mW)
	cw = af + 2
	if P&126 != cw {
		af = cw
		goto ba
	}
	if P&1 == 0 {
		goto a4
	}
	aM = cw
	goto a3
a5:
	if e == 0 {
		goto b
	}
	fo = 0
	if e != 1 {
		goto bb
	}
	aN = fo
bc:
	fx = aN + O
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aN))))
	fy = nd ^ ne
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(fy)
	*(*uint8)(unsafe.Add(a, uint32(l1+aN))) = uint8(fy)
	goto b
bb:
	ag = fo
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = l1 + ag
	fq = ag + f
	fr = fq - -64
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	fs = l2 + ag
	na = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	ft = m9 ^ na
	*(*uint8)(unsafe.Add(a, uint32(fp))) = uint8(ft)
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(ft)
	fu = 1
	fv = fq + 65
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(fs+fu))))
	fw = nb ^ nc
	*(*uint8)(unsafe.Add(a, uint32(fp+fu))) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(fw)
	cz = ag + 2
	if e&126 != cz {
		ag = cz
		goto bd
	}
	if e&1 == 0 {
		goto b
	}
	aN = cz
	goto bc
a6:
	ah = fz
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = l1 + ah
	fB = l2 + ah
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	fD = ah + f
	fE = fD - -64
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	ng = fC ^ nf
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(ng)
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(fC)
	fF = fD + 65
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	fG = 1
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fB+fG))))
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(fH)
	ni = fH ^ nh
	*(*uint8)(unsafe.Add(a, uint32(fA+fG))) = uint8(ni)
	cA = ah + 2
	if e&126 != cA {
		ah = cA
		goto be
	}
	if e&1 == 0 {
		goto b
	}
	aO = cA
	goto a7
a8:
	base.MemoryFill(m, e+O, int32(0), cB)
	goto a9
y:
	Q = g2
	goto z
A:
	aj = g3
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = aP + aj
	g5 = aj + i
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	g6 = aQ + aj
	no = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	np = nn ^ no
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(np)
	cS = 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(g5+cS))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(g6+cS))))
	ns = nq ^ nr
	*(*uint8)(unsafe.Add(a, uint32(g4+cS))) = uint8(ns)
	cT = aj + 2
	if Q&126 != cT {
		aj = cT
		goto bf
	}
	if Q&1 == 0 {
		goto C
	}
	aS = cT
	goto B
H:
	if aX != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aX
	goto h
bi:
	base.MemoryCopy(m, ha, aT, ak)
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ak + aU
	goto h
D:
	g9 = c + 416
	ha = g9 + aU
	al = 16 - aU
	if uint32(ak) < uint32(al) {
		goto bi
	}
	if al != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn17394(m, d, g9, 16, 1)
	a = m.M
	b = m.StepsLeft
	aV = aT + al
	aW = ak - al
	goto E
bj:
	base.MemoryCopy(m, ha, aT, al)
	goto bk
F:
	hb = aW & -16
	m.StepsLeft = b - 1
	Fn17394(m, d, aV, hb, 1)
	a = m.M
	b = m.StepsLeft
	hc = aV + hb
	goto G
bg:
	base.MemoryCopy(m, c+416, hc, aX)
	goto bh
I:
	if e != 0 {
		goto bl
	}
bm:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if a2 != 0 {
		goto bn
	}
	a3 = l1
	a4 = e
bo:
	a5 = a4 & 15
	if 16 <= uint32(a4) {
		goto bp
	}
	iD = a3
bq:
	if a5 != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
p:
	goto j
bl:
	nF = m.G0
	j = nF + -64
	hd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	he = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	nG = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = l1
	aZ = l2
	am = e
	a0 = nG
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = hn
	cW = hm
	cX = hl
	cY = hk
	ho = a0
	hp = hj
	hq = hf
	hr = 1634760805
	hs = 857760878
	ht = 2036477234
	hu = hh
	hv = hd
	hw = hg
	hx = hi
	hy = he
	hz = 1797285236
	hA = 22
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = cY + hz
	y = 16
	hC = base.I32_rotl(hv^hB, y)
	hD = hw + hC
	z = 12
	hE = base.I32_rotl(cY^hD, z)
	hF = hE + hB
	hG = cV + hr
	hH = base.I32_rotl(ho^hG, y)
	hI = hp + hH
	hJ = base.I32_rotl(cV^hI, z)
	hK = hJ + hG
	A = 8
	hL = base.I32_rotl(hK^hH, A)
	hM = hL + hI
	B = 7
	hN = base.I32_rotl(hM^hJ, B)
	hO = hF + hN
	hP = cX + ht
	hQ = base.I32_rotl(hy^hP, y)
	hR = hu + hQ
	hS = base.I32_rotl(cX^hR, z)
	hT = hS + hP
	hU = base.I32_rotl(hT^hQ, A)
	hV = base.I32_rotl(hO^hU, y)
	hW = cW + hs
	hX = base.I32_rotl(hq^hW, y)
	hY = hx + hX
	hZ = base.I32_rotl(cW^hY, z)
	h0 = hZ + hW
	h1 = base.I32_rotl(h0^hX, A)
	h2 = h1 + hY
	h3 = hV + h2
	h4 = base.I32_rotl(h3^hN, z)
	cZ = h4 + hO
	c0 = base.I32_rotl(cZ^hV, A)
	c1 = c0 + h3
	h5 = base.I32_rotl(c1^h4, B)
	h6 = base.I32_rotl(hC^hF, A)
	h7 = h6 + hD
	h8 = base.I32_rotl(h7^hE, B)
	h9 = hT + h8
	ia = base.I32_rotl(h1^h9, y)
	ib = hM + ia
	ic = base.I32_rotl(ib^h8, z)
	c2 = ic + h9
	c3 = base.I32_rotl(c2^ia, A)
	c4 = c3 + ib
	id = base.I32_rotl(c4^ic, B)
	ie = hR + hU
	ig = base.I32_rotl(ie^hS, B)
	ih = h0 + ig
	ii = base.I32_rotl(hL^ih, y)
	ij = h7 + ii
	ik = base.I32_rotl(ij^ig, z)
	c5 = ik + ih
	c6 = base.I32_rotl(c5^ii, A)
	c7 = c6 + ij
	il = base.I32_rotl(c7^ik, B)
	im = base.I32_rotl(hZ^h2, B)
	in = im + hK
	io = base.I32_rotl(h6^in, y)
	ip = ie + io
	iq = base.I32_rotl(ip^im, z)
	c8 = iq + in
	c9 = base.I32_rotl(c8^io, A)
	da = c9 + ip
	ir = base.I32_rotl(da^iq, B)
	is = 2
	it = hA - is
	if uint32(is) < uint32(it) {
		cV = h5
		cW = ir
		cX = il
		cY = id
		ho = c6
		hp = c4
		hq = c3
		hr = c8
		hs = c5
		ht = c2
		hu = da
		hv = c9
		hw = c7
		hx = c1
		hy = c0
		hz = cZ
		hA = it
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = c9 + hd
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = c0 + he
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = c3 + hf
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = c6 + a0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = c7 + hg
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = da + hh
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = c1 + hi
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c4 + hj
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = id + hk
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = il + hl
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ir + hm
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h5 + hn
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cZ + 1797285236
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c2 + 2036477234
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c5 + 857760878
	*(*int32)(unsafe.Add(a, uint32(j))) = c8 + 1634760805
	iu = 64
	if uint32(iu) <= uint32(am) {
		goto bu
	}
	R = am
bv:
	iv = 0
	if am != 1 {
		goto bw
	}
	a1 = iv
bx:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(a1+j))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+a1))))
	nP = nN ^ nO
	*(*uint8)(unsafe.Add(a, uint32(aY+a1))) = uint8(nP)
by:
	iz = am - R
	if iz != 0 {
		aY = aY + R
		aZ = aZ + R
		am = iz
		a0 = a0 + 1
		goto bs
	}
	goto bm
bu:
	R = iu
	goto bv
bw:
	an = iv
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = aY + an
	ix = an + j
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	iy = aZ + an
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	nJ = nH ^ nI
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(nJ)
	db = 1
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ix+db))))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(iy+db))))
	nM = nK ^ nL
	*(*uint8)(unsafe.Add(a, uint32(iw+db))) = uint8(nM)
	dc = an + 2
	if R&126 != dc {
		an = dc
		goto bz
	}
	if R&1 == 0 {
		goto by
	}
	a1 = dc
	goto bx
br:
	if a5 != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = a5
	goto p
bC:
	if e != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e + a2
	goto p
bn:
	iA = c + 416
	iB = iA + a2
	ao = 16 - a2
	if uint32(e) < uint32(ao) {
		goto bC
	}
	if ao != 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn17394(m, d, iA, 16, 1)
	a = m.M
	b = m.StepsLeft
	a3 = l1 + ao
	a4 = e - ao
	goto bo
bF:
	base.MemoryCopy(m, iB, l1, ao)
	goto bG
bp:
	iC = a4 & -16
	m.StepsLeft = b - 1
	Fn17394(m, d, a3, iC, 1)
	a = m.M
	b = m.StepsLeft
	iD = a3 + iC
	goto bq
bD:
	base.MemoryCopy(m, iB, l1, e)
	goto bE
bA:
	base.MemoryCopy(m, c+416, iD, a5)
	goto bB
N:
	if a9 != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = a9
	goto i
bJ:
	if e != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = e + a6
	goto i
J:
	iE = c + 416
	iF = iE + a6
	ap = 16 - a6
	if uint32(e) < uint32(ap) {
		goto bJ
	}
	if ap != 0 {
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	Fn17394(m, d, iE, 16, 1)
	a = m.M
	b = m.StepsLeft
	a7 = l2 + ap
	a8 = e - ap
	goto K
bM:
	base.MemoryCopy(m, iF, l2, ap)
	goto bN
L:
	iG = a8 & -16
	m.StepsLeft = b - 1
	Fn17394(m, d, a7, iG, 1)
	a = m.M
	b = m.StepsLeft
	iH = a7 + iG
	goto M
bK:
	base.MemoryCopy(m, iF, l2, e)
	goto bL
bH:
	base.MemoryCopy(m, c+416, iH, a9)
	goto bI
O:
	nQ = m.G0
	k = nQ + -64
	iI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	nR = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = l1
	bb = l2
	aq = e
	bc = nR
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = iS
	de = iR
	df = iQ
	dg = iP
	iT = bc
	iU = iO
	iV = iK
	iW = 1634760805
	iX = 857760878
	iY = 2036477234
	iZ = iM
	i0 = iI
	i1 = iL
	i2 = iN
	i3 = iJ
	i4 = 1797285236
	i5 = 22
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = dg + i4
	C = 16
	i7 = base.I32_rotl(i0^i6, C)
	i8 = i1 + i7
	D = 12
	i9 = base.I32_rotl(dg^i8, D)
	ja = i9 + i6
	jb = dd + iW
	jc = base.I32_rotl(iT^jb, C)
	jd = iU + jc
	je = base.I32_rotl(dd^jd, D)
	jf = je + jb
	E = 8
	jg = base.I32_rotl(jf^jc, E)
	jh = jg + jd
	F = 7
	ji = base.I32_rotl(jh^je, F)
	jj = ja + ji
	jk = df + iY
	jl = base.I32_rotl(i3^jk, C)
	jm = iZ + jl
	jn = base.I32_rotl(df^jm, D)
	jo = jn + jk
	jp = base.I32_rotl(jo^jl, E)
	jq = base.I32_rotl(jj^jp, C)
	jr = de + iX
	js = base.I32_rotl(iV^jr, C)
	jt = i2 + js
	ju = base.I32_rotl(de^jt, D)
	jv = ju + jr
	jw = base.I32_rotl(jv^js, E)
	jx = jw + jt
	jy = jq + jx
	jz = base.I32_rotl(jy^ji, D)
	dh = jz + jj
	di = base.I32_rotl(dh^jq, E)
	dj = di + jy
	jA = base.I32_rotl(dj^jz, F)
	jB = base.I32_rotl(i7^ja, E)
	jC = jB + i8
	jD = base.I32_rotl(jC^i9, F)
	jE = jo + jD
	jF = base.I32_rotl(jw^jE, C)
	jG = jh + jF
	jH = base.I32_rotl(jG^jD, D)
	dk = jH + jE
	dl = base.I32_rotl(dk^jF, E)
	dm = dl + jG
	jI = base.I32_rotl(dm^jH, F)
	jJ = jm + jp
	jK = base.I32_rotl(jJ^jn, F)
	jL = jv + jK
	jM = base.I32_rotl(jg^jL, C)
	jN = jC + jM
	jO = base.I32_rotl(jN^jK, D)
	dn = jO + jL
	do = base.I32_rotl(dn^jM, E)
	dp = do + jN
	jP = base.I32_rotl(dp^jO, F)
	jQ = base.I32_rotl(ju^jx, F)
	jR = jQ + jf
	jS = base.I32_rotl(jB^jR, C)
	jT = jJ + jS
	jU = base.I32_rotl(jT^jQ, D)
	dq = jU + jR
	dr = base.I32_rotl(dq^jS, E)
	ds = dr + jT
	jV = base.I32_rotl(ds^jU, F)
	jW = 2
	jX = i5 - jW
	if uint32(jW) < uint32(jX) {
		dd = jA
		de = jV
		df = jP
		dg = jI
		iT = do
		iU = dm
		iV = dl
		iW = dq
		iX = dn
		iY = dk
		iZ = ds
		i0 = dr
		i1 = dp
		i2 = dj
		i3 = di
		i4 = dh
		i5 = jX
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = dr + iI
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = di + iJ
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = dl + iK
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = do + bc
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dp + iL
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ds + iM
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dj + iN
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = dm + iO
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = jI + iP
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = jP + iQ
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = jV + iR
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = jA + iS
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dh + 1797285236
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dk + 2036477234
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dn + 857760878
	*(*int32)(unsafe.Add(a, uint32(k))) = dq + 1634760805
	jY = 64
	if uint32(jY) <= uint32(aq) {
		goto bQ
	}
	S = aq
bR:
	jZ = 0
	if aq != 1 {
		goto bS
	}
	bd = jZ
bT:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(bd+k))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(bb+bd))))
	n0 = nY ^ nZ
	*(*uint8)(unsafe.Add(a, uint32(ba+bd))) = uint8(n0)
bU:
	j3 = aq - S
	if j3 != 0 {
		ba = ba + S
		bb = bb + S
		aq = j3
		bc = bc + 1
		goto bO
	}
	goto j
bQ:
	S = jY
	goto bR
bS:
	ar = jZ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = ba + ar
	j1 = ar + k
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = bb + ar
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	nU = nS ^ nT
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(nU)
	dt = 1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(j1+dt))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(j2+dt))))
	nX = nV ^ nW
	*(*uint8)(unsafe.Add(a, uint32(j0+dt))) = uint8(nX)
	du = ar + 2
	if S&126 != du {
		ar = du
		goto bV
	}
	if S&1 == 0 {
		goto bU
	}
	bd = du
	goto bT
T:
	if bi != 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = bi
	goto k
bY:
	if T != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = T + bf
	goto k
P:
	j4 = c + 416
	j5 = j4 + bf
	as = 16 - bf
	if uint32(T) < uint32(as) {
		goto bY
	}
	if as != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn17394(m, d, j4, 16, 1)
	a = m.M
	b = m.StepsLeft
	bg = be + as
	bh = T - as
	goto Q
b1:
	base.MemoryCopy(m, j5, be, as)
	goto b2
R:
	j6 = bh & -16
	m.StepsLeft = b - 1
	Fn17394(m, d, bg, j6, 1)
	a = m.M
	b = m.StepsLeft
	j7 = bg + j6
	goto S
bZ:
	base.MemoryCopy(m, j5, be, T)
	goto b0
bW:
	base.MemoryCopy(m, c+416, j7, bi)
	goto bX
Z:
	if bm != 0 {
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = bm
	goto l
b5:
	if K != 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = K + bj
	goto l
V:
	j9 = c + 416
	ka = j9 + bj
	at = 16 - bj
	if uint32(K) < uint32(at) {
		goto b5
	}
	if at != 0 {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	Fn17394(m, d, j9, 16, 1)
	a = m.M
	b = m.StepsLeft
	bk = L + at
	bl = K - at
	goto W
b8:
	base.MemoryCopy(m, ka, L, at)
	goto b9
X:
	kb = bl & -16
	m.StepsLeft = b - 1
	Fn17394(m, d, bk, kb, 1)
	a = m.M
	b = m.StepsLeft
	kc = bk + kb
	goto Y
b6:
	base.MemoryCopy(m, ka, L, K)
	goto b7
b3:
	base.MemoryCopy(m, c+416, kc, bm)
	goto b4
e:
	m.StepsLeft = b
	return 0
aa:
	kd = dw
	goto ab
ac:
	o2 = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(dx))) = o3
	goto a
ae:
	base.MemoryFill(m, dx-l3+16, int32(0), kl)
	goto af
aO:
	U = lC
	goto aP
aQ:
	av = lD
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = br + av
	lF = av + l
	of = int32(*(*uint8)(unsafe.Add(a, uint32(lF))))
	lG = bs + av
	og = int32(*(*uint8)(unsafe.Add(a, uint32(lG))))
	oh = of ^ og
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(oh)
	dO = 1
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(lF+dO))))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(lG+dO))))
	ok = oi ^ oj
	*(*uint8)(unsafe.Add(a, uint32(lE+dO))) = uint8(ok)
	dP = av + 2
	if U&126 != dP {
		av = dP
		goto ca
	}
	if U&1 == 0 {
		goto aS
	}
	bu = dP
	goto aR
aX:
	if bz != 0 {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = bz
	goto o
cd:
	base.MemoryCopy(m, lL, bv, aw)
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = aw + bw
	goto o
aT:
	lK = c + 416
	lL = lK + bw
	ax = 16 - bw
	if uint32(aw) < uint32(ax) {
		goto cd
	}
	if ax != 0 {
		goto ce
	}
cf:
	m.StepsLeft = b - 1
	Fn17394(m, n, lK, 16, 1)
	a = m.M
	b = m.StepsLeft
	bx = bv + ax
	by = aw - ax
	goto aU
ce:
	base.MemoryCopy(m, lL, bv, ax)
	goto cf
aV:
	lM = by & -16
	m.StepsLeft = b - 1
	Fn17394(m, n, bx, lM, 1)
	a = m.M
	b = m.StepsLeft
	lN = bx + lM
	goto aW
cb:
	base.MemoryCopy(m, c+416, lN, bz)
	goto cc
ag:
	bR = l1
	l9 = base.B2i32(l3 == e)
	bS = e
	dS = 0
	goto at
ah:
	V = c + 208
	bA = *(*int32)(unsafe.Add(a, uint32(V)+224))
	if bA != 0 {
		goto cg
	}
	bB = l2
	bC = l3
ch:
	bD = bC & 15
	if 16 <= uint32(bC) {
		goto ci
	}
	lR = bB
cj:
	if bD != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(V)+224)) = 0
q:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 1
	o4 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = o4 + base.I64_extend_i32_u(l3)
	goto a
ck:
	if bD != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(V)+224)) = bD
	goto q
cn:
	if l3 != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(V)+224)) = l3 + bA
	goto q
cg:
	lO = c + 416
	lP = lO + bA
	ay = 16 - bA
	if uint32(l3) < uint32(ay) {
		goto cn
	}
	if ay != 0 {
		goto cq
	}
cr:
	m.StepsLeft = b - 1
	Fn17394(m, V, lO, 16, 1)
	a = m.M
	b = m.StepsLeft
	bB = l2 + ay
	bC = l3 - ay
	goto ch
cq:
	base.MemoryCopy(m, lP, l2, ay)
	goto cr
ci:
	lQ = bC & -16
	m.StepsLeft = b - 1
	Fn17394(m, V, bB, lQ, 1)
	a = m.M
	b = m.StepsLeft
	lR = bB + lQ
	goto cj
co:
	base.MemoryCopy(m, lP, l2, l3)
	goto cp
cl:
	base.MemoryCopy(m, c+416, lR, bD)
	goto cm
ai:
	ox = *(*int32)(unsafe.Add(a, uint32(c)+168))
	lS = ox & 15
	if lS != 0 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	goto aj
cs:
	W = c + 208
	bE = 25145056
	X = 16 - lS
	bF = *(*int32)(unsafe.Add(a, uint32(W)+224))
	if bF != 0 {
		goto cu
	}
	bG = bE
	bH = X
cv:
	bI = bH & 15
	if 16 <= uint32(bH) {
		goto cw
	}
	lW = bG
cx:
	if bI != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(W)+224)) = 0
r:
	goto ct
cy:
	if bI != 0 {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(W)+224)) = bI
	goto r
cB:
	if X != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(W)+224)) = X + bF
	goto r
cu:
	lT = c + 416
	lU = lT + bF
	az = 16 - bF
	if uint32(X) < uint32(az) {
		goto cB
	}
	if az != 0 {
		goto cE
	}
cF:
	m.StepsLeft = b - 1
	Fn17394(m, W, lT, 16, 1)
	a = m.M
	b = m.StepsLeft
	bG = bE + az
	bH = X - az
	goto cv
cE:
	base.MemoryCopy(m, lU, bE, az)
	goto cF
cw:
	lV = bH & -16
	m.StepsLeft = b - 1
	Fn17394(m, W, bG, lV, 1)
	a = m.M
	b = m.StepsLeft
	lW = bG + lV
	goto cx
cC:
	base.MemoryCopy(m, lU, bE, X)
	goto cD
cz:
	base.MemoryCopy(m, c+416, lW, bI)
	goto cA
ak:
	if l3 != e+16 {
		aI = dR
		goto c
	}
	g = e
	goto al
am:
	m.StepsLeft = b - 1
	oz = Fn16950(m, l0, l1, l2, g)
	a = m.M
	b = m.StepsLeft
	Y = c + 208
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)+224))
	if bJ != 0 {
		goto cG
	}
	bK = l1
	bL = g
cH:
	bM = bL & 15
	if 16 <= uint32(bL) {
		goto cI
	}
	l4 = bK
cJ:
	if bM != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+224)) = 0
s:
	goto as
cK:
	if bM != 0 {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(Y)+224)) = bM
	goto s
cN:
	if g != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(Y)+224)) = g + bJ
	goto s
cG:
	lX = c + 416
	lY = lX + bJ
	aA = 16 - bJ
	if uint32(g) < uint32(aA) {
		goto cN
	}
	if aA != 0 {
		goto cQ
	}
cR:
	m.StepsLeft = b - 1
	Fn17394(m, Y, lX, 16, 1)
	a = m.M
	b = m.StepsLeft
	bK = l1 + aA
	bL = g - aA
	goto cH
cQ:
	base.MemoryCopy(m, lY, l1, aA)
	goto cR
cI:
	lZ = bL & -16
	m.StepsLeft = b - 1
	Fn17394(m, Y, bK, lZ, 1)
	a = m.M
	b = m.StepsLeft
	l4 = bK + lZ
	goto cJ
cO:
	base.MemoryCopy(m, lY, l1, g)
	goto cP
cL:
	base.MemoryCopy(m, c+416, l4, bM)
	goto cM
ar:
	if bQ != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(Z)+224)) = bQ
	goto m
cU:
	if g != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(Z)+224)) = g + bN
	goto m
an:
	l5 = c + 416
	l6 = l5 + bN
	aB = 16 - bN
	if uint32(g) < uint32(aB) {
		goto cU
	}
	if aB != 0 {
		goto cX
	}
cY:
	m.StepsLeft = b - 1
	Fn17394(m, Z, l5, 16, 1)
	a = m.M
	b = m.StepsLeft
	bO = l2 + aB
	bP = g - aB
	goto ao
cX:
	base.MemoryCopy(m, l6, l2, aB)
	goto cY
ap:
	l7 = bP & -16
	m.StepsLeft = b - 1
	Fn17394(m, Z, bO, l7, 1)
	a = m.M
	b = m.StepsLeft
	l8 = bO + l7
	goto aq
cV:
	base.MemoryCopy(m, l6, l2, g)
	goto cW
cS:
	base.MemoryCopy(m, c+416, l8, bQ)
	goto cT
au:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ma = oC & 15
	if ma != 0 {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	goto av
cZ:
	aa = c + 208
	bT = 25145056
	ab = 16 - ma
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+224))
	if bU != 0 {
		goto c1
	}
	bV = bT
	bW = ab
c2:
	bX = bW & 15
	if 16 <= uint32(bW) {
		goto c3
	}
	me = bV
c4:
	if bX != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+224)) = 0
t:
	goto c0
c5:
	if bX != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(aa)+224)) = bX
	goto t
c8:
	if ab != 0 {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(aa)+224)) = ab + bU
	goto t
c1:
	mb = c + 416
	mc = mb + bU
	aC = 16 - bU
	if uint32(ab) < uint32(aC) {
		goto c8
	}
	if aC != 0 {
		goto db
	}
dc:
	m.StepsLeft = b - 1
	Fn17394(m, aa, mb, 16, 1)
	a = m.M
	b = m.StepsLeft
	bV = bT + aC
	bW = ab - aC
	goto c2
db:
	base.MemoryCopy(m, mc, bT, aC)
	goto dc
c3:
	md = bW & -16
	m.StepsLeft = b - 1
	Fn17394(m, aa, bV, md, 1)
	a = m.M
	b = m.StepsLeft
	me = bV + md
	goto c4
c9:
	base.MemoryCopy(m, mc, bT, ab)
	goto da
c6:
	base.MemoryCopy(m, c+416, me, bX)
	goto c7
aw:
	ac = c + 208
	bY = 25145056
	ad = 16 - mf
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+224))
	if bZ != 0 {
		goto dd
	}
	b0 = bY
	b1 = ad
de:
	b2 = b1 & 15
	if 16 <= uint32(b1) {
		goto df
	}
	mj = b0
dg:
	if b2 != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+224)) = 0
u:
	goto ax
dh:
	if b2 != 0 {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(ac)+224)) = b2
	goto u
dk:
	if ad != 0 {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(ac)+224)) = ad + bZ
	goto u
dd:
	mg = c + 416
	mh = mg + bZ
	aD = 16 - bZ
	if uint32(ad) < uint32(aD) {
		goto dk
	}
	if aD != 0 {
		goto dn
	}
do:
	m.StepsLeft = b - 1
	Fn17394(m, ac, mg, 16, 1)
	a = m.M
	b = m.StepsLeft
	b0 = bY + aD
	b1 = ad - aD
	goto de
dn:
	base.MemoryCopy(m, mh, bY, aD)
	goto do
df:
	mi = b1 & -16
	m.StepsLeft = b - 1
	Fn17394(m, ac, b0, mi, 1)
	a = m.M
	b = m.StepsLeft
	mj = b0 + mi
	goto dg
dl:
	base.MemoryCopy(m, mh, bY, ad)
	goto dm
di:
	base.MemoryCopy(m, c+416, mj, b2)
	goto dj
aC:
	if b7 != 0 {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = b7
	goto n
dr:
	base.MemoryCopy(m, ml, b3, aE)
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = aE + b4
	goto n
ay:
	mk = c + 416
	ml = mk + b4
	aF = 16 - b4
	if uint32(aE) < uint32(aF) {
		goto dr
	}
	if aF != 0 {
		goto ds
	}
dt:
	m.StepsLeft = b - 1
	Fn17394(m, N, mk, 16, 1)
	a = m.M
	b = m.StepsLeft
	b5 = b3 + aF
	b6 = aE - aF
	goto az
ds:
	base.MemoryCopy(m, ml, b3, aF)
	goto dt
aA:
	mm = b6 & -16
	m.StepsLeft = b - 1
	Fn17394(m, N, b5, mm, 1)
	a = m.M
	b = m.StepsLeft
	mn = b5 + mm
	goto aB
dp:
	base.MemoryCopy(m, c+416, mn, b7)
	goto dq
aD:
	mo = aG
	goto aE
aF:
	if mp != 0 {
		goto du
	}
	mq = 0
	b8 = mq
	mr = mq
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = f + b8
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = dS + b8
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	ms = 1
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ms))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ms))))
	mt = 2
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(b9+mt))))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(ca+mt))))
	mu = 3
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(b9+mu))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(ca+mu))))
	mv = mr | (oG ^ oH) | (oI ^ oJ) | (oK ^ oL) | (oM ^ oN)
	mw = b8 + 4
	if 16 != mw {
		b8 = mw
		mr = mv
		goto dv
	}
	if mv&255 == 0 {
		goto a
	}
	if bS == 0 {
		goto f
	}
	base.MemoryFill(m, bR-bS, int32(0), bS)
	goto f
du:
	o6 = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = o7
	goto a
aG:
	mI = 0
	goto aL
aH:
	cc = aH
	my = aH
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = f + cc
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ce = aG + cc
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	mz = 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd+mz))))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ce+mz))))
	mA = 2
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cd+mA))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(ce+mA))))
	mB = 3
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cd+mB))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(ce+mB))))
	dU = my | (oO ^ oP) | (oQ ^ oR) | (oS ^ oT) | (oU ^ oV)
	dV = cc + 4
	if cb&-4 != dV {
		cc = dV
		my = dU
		goto dw
	}
	if mx == 0 {
		mH = dU
		goto aK
	}
	dW = dV
	mC = dU
	goto aI
}
func Fn17546(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, cZ, c0, c1, c2, c3, c4, c5, a2, c6, c7, a3, c8, C, n, ad int32
	var ae, af, c9, a4, da, ag, D, a5, a6, a7, ah, a8, a9, ai, aj, ba int32
	var bb, ak, al, bc, am, an, bd, ao, ap, be, bf, bg, bh, bi, bj, bk int32
	var bl, db, aq, bm, bn, ar, bo, as, at, bp, au, av, bq, aw, ax, br int32
	var bs, o, bt, ay, dc, dd, bu, de, h, c, df, d, dg, p, dh, j int32
	var di, g, dj, q, dk, f, dl, bv, dm, dn, bw, do, az, bx, dp, dq int32
	var dr, ds, aA, dt, du, by, dv, bz, bA, dw, dx, dy, bB, dz, bC, dA int32
	var bD, dB, bE, dC, dD, dE, dF, bF, dG, bG, dH, bH, dI, dJ, dK, dL int32
	var bI, dM, bJ, dN, aB, bK, r, aC, aD, dO, dP, dQ, aE, dR, dS, dT int32
	var dU, bL, dV, bM, dW, aF, bN, bO, dX, dY, dZ, d0, s, aG, aH, d1 int32
	var d2, d3, aI, d4, d5, d6, bP, t, bQ, bR, aJ, E, d7, F, bS, G int32
	var bT, bU, d8, bV, d9, bW, bX, H, aK, ea, bY, eb, bZ, b0, ec, b1 int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, u, aL, aM, ep int32
	var eq, er, aN, es, et, eu, ev, ew, ex, ey, ez, eA, b2, eB, eC, eD int32
	var eE, b3, eF, eG, eH, eI, aO, eJ, b4, eK, b5, eL, v, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, w, b6, b7, aP, I, eV, J, b8, K, b9 int32
	var ca, eW, cb, eX, cc, cd, L, aQ, eY, ce, eZ, cf, e0, cg, e1, e2 int32
	var e3, e4, e5, e6, x, ch, ci, aR, N, e7, O, cj, P, ck, cl, e8 int32
	var cm, e9, cn, co, Q, aS, fa, cp, fb, cq, fc, cr, fd, fe, ff, fg int32
	var y, cs, ct, aT, R, fh, S, cu, T, cv, cw, fi, cx, fj, cy, cz int32
	var U, aU, fk, cA, fl, cB, fm, k, cC, z, aV, aW, fn, fo, fp, i int32
	var fq, fr, fs, ft, fu, fv, A, cD, cE, aX, V, fw, W, cF, X, cG int32
	var cH, fx, cI, fy, cJ, cK, Y, aY, fz, cL, fA, cM, fB, cN, fC, fD int32
	var fE, fF, B, cO, cP, aZ, Z, fG, aa, cQ, ab, cR, cS, fH, cT, fI int32
	var cU, cV, ac, a0, fJ, cW, fK, cX, fL, a1, cY, e, fM, fN, fO, fP int32
	var fQ, fR int32
	l = 0
	cZ = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if cZ == l {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if c0 == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c1 == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c2 == 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c3 != 0 {
		goto B
	}
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8712098)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 147, a2, a2)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
B:
	c7 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c7 != 1 {
		h = l
		goto k
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if a3 == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(b, uint32(a3)))
	C = c8
D:
	if 0 < C {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8712098)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bu = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 167, bu, bu)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	c = Fn17705(m, 1)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn17705(m, 1)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17705(m, 1)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn17705(m, 1)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17705(m, 1)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	q = 0
	dk = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	f = Fn15284(m, dk)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if f != 0 {
		goto G
	}
	bv = 1
H:
	if bv != 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	bx = 0
	dp = *(*int32)(unsafe.Add(b, uint32(az)+4))
	if dp != 1 {
		aA = bx
		goto l
	}
	dq = *(*int32)(unsafe.Add(b, uint32(az)))
	dr = *(*int32)(unsafe.Add(b, uint32(dq)))
	if dr != 1 {
		aA = bx
		goto l
	}
	ds = *(*int32)(unsafe.Add(b, uint32(az)+12))
	aA = base.B2i32(ds == 0)
l:
	if aA == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8712098)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 101, by, by)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bz = l
K:
	bA = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	dw = *(*int32)(unsafe.Add(b, uint32(bA)+4))
	if dw <= 0 {
		goto L
	}
	dx = *(*int32)(unsafe.Add(b, uint32(bA)))
	dy = *(*int32)(unsafe.Add(b, uint32(dx)))
	bB = dy & 1
M:
	if bB == 0 {
		goto N
	}
	bE = bz
O:
	dC = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	dD = Fn15672(m, dC, f, 0)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 1 {
		goto P
	}
	bH = bE
Q:
	dI = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	dJ = Fn15672(m, dI, f, 0)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != 1 {
		goto R
	}
	aB = bH
S:
	if h != 0 {
		goto T
	}
	bO = aB
U:
	dX = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dY = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	dZ = Fn15382(m, c, dX, dY, f)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto V
	}
	if h == 0 {
		goto m
	}
	s = 0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	aH = 0
	if base.B2i32(aG == aH)|base.B2i32(s < aH) != 0 {
		aI = aH
		goto n
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(aG)))
	if d1 <= s {
		aI = 0
		goto n
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(aG)+4))
	d3 = *(*int32)(unsafe.Add(b, uint32(d2+s<<2)))
	aI = d3
n:
	d4 = *(*int32)(unsafe.Add(b, uint32(aI)))
	m.StepsLeft = a - 1
	d5 = Fn15382(m, c, c, d4, f)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto X
	}
	e = -1
b:
	m.StepsLeft = a - 1
	Fn15311(m, c)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15311(m, d)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15311(m, p)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15311(m, j)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15311(m, g)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15288(m, f)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
C:
	C = -1
	goto D
E:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ad = 0
	ae = *(*int32)(unsafe.Add(b, uint32(n)+4))
	af = ae - 1
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	if c9&4 != 0 {
		goto Y
	}
	if ae == 0 {
		goto Z
	}
	db = *(*int32)(unsafe.Add(b, uint32(n)))
	aq = *(*int32)(unsafe.Add(b, uint32(db+af<<2)))
	bm = 0
	bn = 16
	ar = int32(uint32(aq) >> (uint(bn) % 32))
	if ar != 0 {
		goto aa
	}
	bo = bm
ab:
	if ar != 0 {
		goto ac
	}
	as = aq
ad:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto ae
	}
	bp = 0
af:
	if at != 0 {
		goto ag
	}
	au = as
ah:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto ai
	}
	bq = 0
aj:
	if av != 0 {
		goto ak
	}
	aw = au
al:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto am
	}
	br = 0
an:
	if ax != 0 {
		goto ao
	}
	bs = aw
ap:
	o = af<<5 | base.B2i32(aq != bm) | bo | bp | bq | br + base.B2i32(1 < uint32(bs))
o:
	if o < 1024 {
		goto aq
	}
	if uint32(o) < 4096 {
		goto ar
	}
	if uint32(o) < 8192 {
		goto as
	}
	bt = 5
at:
	ay = bt
p:
	if C+2 <= ay {
		h = C
		goto k
	}
	goto F
Y:
	a4 = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if 0 < a4 {
		goto au
	}
	bk = ad
av:
	if ae != 0 {
		goto aw
	}
	bl = 0
ax:
	o = bl
	goto o
au:
	da = *(*int32)(unsafe.Add(b, uint32(n)))
	ag = da
	D = af
	a5 = ad
	a6 = a4
	a7 = ad
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 0 {
		goto az
	}
	ah = -1
aA:
	a8 = 0
	a9 = 16
	ai = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(a9) % 32))
	if aj != 0 {
		goto aB
	}
	ba = a8
aC:
	bb = 0
	if aj != 0 {
		goto aD
	}
	ak = ai
aE:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto aF
	}
	bc = bb
aG:
	if al != 0 {
		goto aH
	}
	am = ak
aI:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto aJ
	}
	bd = 0
aK:
	if an != 0 {
		goto aL
	}
	ao = am
aM:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto aN
	}
	be = 0
aO:
	if ap != 0 {
		goto aP
	}
	bf = ao
aQ:
	if D != 0 {
		goto aR
	}
	bg = ba | base.B2i32(ai != bb) | bc | bd | be + base.B2i32(1 < uint32(bf))
aS:
	bh = (ah^-1)&32 + a5 + bg
	bi = 1
	bj = a6 - bi
	if bj != 0 {
		ag = ag + 4
		D = D - bi
		a5 = bh
		a6 = bj
		a7 = ah
		goto ay
	}
	bk = bh
	goto av
az:
	ah = a7
	goto aA
aB:
	ba = a9
	goto aC
aD:
	ak = aj
	goto aE
aF:
	bc = 8
	goto aG
aH:
	am = al
	goto aI
aJ:
	bd = 4
	goto aK
aL:
	ao = an
	goto aM
aN:
	be = 2
	goto aO
aP:
	bf = ap
	goto aQ
aR:
	bg = a8
	goto aS
aw:
	bl = bk
	goto ax
Z:
	o = 0
	goto o
aa:
	bo = bn
	goto ab
ac:
	as = ar
	goto ad
ae:
	bp = 8
	goto af
ag:
	au = at
	goto ah
ai:
	bq = 4
	goto aj
ak:
	aw = av
	goto al
am:
	br = 2
	goto an
ao:
	bs = ax
	goto ap
aq:
	ay = 2
	goto p
ar:
	ay = 3
	goto p
as:
	bt = 4
	goto at
G:
	bv = base.B2i32(g == q) | (base.B2i32(c == q) | base.B2i32(d == q) | (base.B2i32(p == q) | base.B2i32(j == q)))
	goto H
I:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8712098)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bw = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 524291, bw, bw)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e = -1
	goto b
J:
	bz = 1
	goto K
L:
	bB = 0
	goto M
N:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bC = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, bC, 8712098)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bD = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 101, bD, bD)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bE = bC
	goto O
P:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bF = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, bF, 8712098)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 128, bG, bG)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bH = bF
	goto Q
R:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bI = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, bI, 8712098)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bJ = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 129, bJ, bJ)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aB = bI
	goto S
T:
	bK = aB
	r = l
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	aD = 0
	if base.B2i32(aC == aD)|base.B2i32(r < aD) != 0 {
		aE = aD
		goto q
	}
	dO = *(*int32)(unsafe.Add(b, uint32(aC)))
	if dO <= r {
		aE = 0
		goto q
	}
	dP = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	dQ = *(*int32)(unsafe.Add(b, uint32(dP+r<<2)))
	aE = dQ
q:
	dR = *(*int32)(unsafe.Add(b, uint32(aE)))
	m.StepsLeft = a - 1
	dS = Fn15672(m, dR, f, 0)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 1 {
		goto aU
	}
	aF = bK
aV:
	bN = r + 1
	if h != bN {
		bK = aF
		r = bN
		goto aT
	}
	bO = aF
	goto U
aU:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bL = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, bL, 8712098)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bM = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 170, bM, bM)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aF = bL
	goto aV
V:
	e = -1
	goto b
m:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t != 0 {
		goto aW
	}
	bQ = 0
aX:
	if bQ == 0 {
		goto aY
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aJ != 0 {
		goto aZ
	}
	E = 1
a0:
	d7 = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if aJ != d7 {
		H = E
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if bS < F {
		H = E
		goto e
	}
	if bS <= F {
		goto a1
	}
a2:
	if aJ != 0 {
		goto a3
	}
	bX = -1
a4:
	H = bX
e:
	aK = H
r:
	if aK != 0 {
		goto a5
	}
	b1 = bO
a6:
	ed = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	ee = Fn15353(m, c, ed, 58525484)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		goto a7
	}
	eg = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	eh = Fn15353(m, d, eg, 58525484)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto a8
	}
	m.StepsLeft = a - 1
	ej = Fn15382(m, j, c, d, f)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto a9
	}
	m.StepsLeft = a - 1
	el = Fn15366(m, g, c, d, f)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto ba
	}
	m.StepsLeft = a - 1
	en = Fn15301(m, g, 0, j, g, f)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto bb
	}
	if h == 0 {
		goto s
	}
	u = 0
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	aM = 0
	if base.B2i32(aL == aM)|base.B2i32(u < aM) != 0 {
		aN = aM
		goto t
	}
	ep = *(*int32)(unsafe.Add(b, uint32(aL)))
	if ep <= u {
		aN = 0
		goto t
	}
	eq = *(*int32)(unsafe.Add(b, uint32(aL)+4))
	er = *(*int32)(unsafe.Add(b, uint32(eq+u<<2)))
	aN = er
t:
	es = *(*int32)(unsafe.Add(b, uint32(aN)))
	m.StepsLeft = a - 1
	et = Fn15353(m, p, es, 58525484)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		goto bd
	}
	m.StepsLeft = a - 1
	ev = Fn15382(m, j, g, p, f)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto be
	}
	m.StepsLeft = a - 1
	ex = Fn15366(m, g, g, p, f)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	ez = Fn15301(m, g, 0, j, g, f)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez != 0 {
		goto bg
	}
	e = -1
	goto b
X:
	bP = s + 1
	if bP != h {
		s = bP
		goto W
	}
	goto m
aW:
	bQ = c
	goto aX
aY:
	if c != 0 {
		goto bh
	}
	bR = base.B2i32(t != 0)
bi:
	aK = bR
	goto r
bh:
	bR = -1
	goto bi
aZ:
	E = -1
	goto a0
a1:
	G = F<<2 - 4
	bT = F + 1
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = bT - 1
	if bU <= 0 {
		goto bk
	}
	d8 = *(*int32)(unsafe.Add(b, uint32(c)))
	bV = *(*int32)(unsafe.Add(b, uint32(d8+G)))
	d9 = *(*int32)(unsafe.Add(b, uint32(t)))
	bW = *(*int32)(unsafe.Add(b, uint32(d9+G)))
	if uint32(bW) < uint32(bV) {
		H = E
		goto e
	}
	if uint32(bW) <= uint32(bV) {
		G = G - 4
		bT = bU
		goto bj
	}
	goto a2
bk:
	aK = 0
	goto r
a3:
	bX = 1
	goto a4
a5:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bY = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, bY, 8712098)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if h != 0 {
		goto bl
	}
	bZ = 127
bm:
	b0 = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, bZ, b0, b0)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b1 = bY
	goto a6
bl:
	bZ = 172
	goto bm
a7:
	e = -1
	goto b
a8:
	e = -1
	goto b
a9:
	e = -1
	goto b
ba:
	e = -1
	goto b
bb:
	e = -1
	goto b
s:
	eB = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	eC = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	eD = Fn15360(m, c, eB, eC, g, f)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto bn
	}
	b3 = 0
	eF = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if eF != 1 {
		aO = b3
		goto u
	}
	eG = *(*int32)(unsafe.Add(b, uint32(c)))
	eH = *(*int32)(unsafe.Add(b, uint32(eG)))
	if eH != 1 {
		aO = b3
		goto u
	}
	eI = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aO = base.B2i32(eI == 0)
u:
	if aO == 0 {
		goto bo
	}
	v = b1
bp:
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if eM == 0 {
		k = v
		goto d
	}
	eN = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if eN == 0 {
		k = v
		goto d
	}
	eO = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if eO == 0 {
		k = v
		goto d
	}
	eP = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	eQ = Fn15353(m, c, eP, 58525484)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		goto bq
	}
	eS = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	eT = Fn15301(m, 0, d, eS, c, f)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 0 {
		goto br
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if w != 0 {
		goto bs
	}
	b6 = 0
bt:
	if b6 == 0 {
		goto bu
	}
	aP = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if aP != 0 {
		goto bv
	}
	I = 1
bw:
	eV = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aP != eV {
		L = I
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+4))
	b8 = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if b8 < J {
		L = I
		goto f
	}
	if b8 <= J {
		goto bx
	}
by:
	if aP != 0 {
		goto bz
	}
	cd = -1
bA:
	L = cd
f:
	aQ = L
v:
	if aQ != 0 {
		goto bB
	}
	cg = v
bC:
	e1 = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	e2 = Fn15353(m, c, e1, 58525484)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		goto bD
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	e5 = Fn15301(m, 0, d, e4, c, f)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		goto bE
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if x != 0 {
		goto bF
	}
	ch = 0
bG:
	if ch == 0 {
		goto bH
	}
	aR = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if aR != 0 {
		goto bI
	}
	N = 1
bJ:
	e7 = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if aR != e7 {
		Q = N
		goto g
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if cj < O {
		Q = N
		goto g
	}
	if cj <= O {
		goto bK
	}
bL:
	if aR != 0 {
		goto bM
	}
	co = -1
bN:
	Q = co
g:
	aS = Q
w:
	if aS != 0 {
		goto bO
	}
	cr = cg
bP:
	fd = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	fe = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	ff = Fn15365(m, c, fd, fe, f)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto bQ
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if y != 0 {
		goto bR
	}
	cs = 0
bS:
	if cs == 0 {
		goto bT
	}
	aT = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aT != 0 {
		goto bU
	}
	R = 1
bV:
	fh = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if aT != fh {
		U = R
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(b, uint32(y)+4))
	if cu < S {
		U = R
		goto h
	}
	if cu <= S {
		goto bW
	}
bX:
	if aT != 0 {
		goto bY
	}
	cz = -1
bZ:
	U = cz
h:
	aU = U
x:
	if aU == 0 {
		k = cr
		goto d
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cA = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, cA, 8712098)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cB = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 126, cB, cB)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	k = cA
d:
	if h == 0 {
		e = k
		goto b
	}
	cC = k
	z = l
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	aW = 0
	if base.B2i32(aV == aW)|base.B2i32(z < aW) != 0 {
		i = aW
		goto y
	}
	fn = *(*int32)(unsafe.Add(b, uint32(aV)))
	if fn <= z {
		i = 0
		goto y
	}
	fo = *(*int32)(unsafe.Add(b, uint32(aV)+4))
	fp = *(*int32)(unsafe.Add(b, uint32(fo+z<<2)))
	i = fp
y:
	fq = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	fr = Fn15353(m, c, fq, 58525484)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto b1
	}
	ft = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	fu = Fn15301(m, 0, d, ft, c, f)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		goto b2
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if A != 0 {
		goto b3
	}
	cD = 0
b4:
	if cD == 0 {
		goto b5
	}
	aX = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if aX != 0 {
		goto b6
	}
	V = 1
b7:
	fw = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if aX != fw {
		Y = V
		goto i
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(b, uint32(A)+4))
	if cF < W {
		Y = V
		goto i
	}
	if cF <= W {
		goto b8
	}
b9:
	if aX != 0 {
		goto ca
	}
	cK = -1
cb:
	Y = cK
i:
	aY = Y
z:
	if aY != 0 {
		goto cc
	}
	cN = cC
cd:
	fC = *(*int32)(unsafe.Add(b, uint32(i)+12))
	fD = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	fE = Fn15365(m, c, fC, fD, f)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE == 0 {
		goto ce
	}
	B = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if B != 0 {
		goto cf
	}
	cO = 0
cg:
	if cO == 0 {
		goto ch
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aZ != 0 {
		goto ci
	}
	Z = 1
cj:
	fG = *(*int32)(unsafe.Add(b, uint32(B)+12))
	if aZ != fG {
		ac = Z
		goto j
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(b, uint32(B)+4))
	if cQ < aa {
		ac = Z
		goto j
	}
	if cQ <= aa {
		goto ck
	}
cl:
	if aZ != 0 {
		goto cm
	}
	cV = -1
cn:
	ac = cV
j:
	a0 = ac
A:
	if a0 != 0 {
		goto co
	}
	a1 = cN
cp:
	cY = z + 1
	if h != cY {
		cC = a1
		z = cY
		goto b0
	}
	e = a1
	goto b
bd:
	e = -1
	goto b
be:
	e = -1
	goto b
bf:
	e = -1
	goto b
bg:
	b2 = u + 1
	if h == b2 {
		goto s
	}
	u = b2
	goto bc
bn:
	e = -1
	goto b
bo:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, b4, 8712098)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b5 = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 123, b5, b5)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	v = b4
	goto bp
bq:
	e = -1
	goto b
br:
	e = -1
	goto b
bs:
	b6 = d
	goto bt
bu:
	if d != 0 {
		goto cq
	}
	b7 = base.B2i32(w != 0)
cr:
	aQ = b7
	goto v
cq:
	b7 = -1
	goto cr
bv:
	I = -1
	goto bw
bx:
	K = J<<2 - 4
	b9 = J + 1
cs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = b9 - 1
	if ca <= 0 {
		goto ct
	}
	eW = *(*int32)(unsafe.Add(b, uint32(d)))
	cb = *(*int32)(unsafe.Add(b, uint32(eW+K)))
	eX = *(*int32)(unsafe.Add(b, uint32(w)))
	cc = *(*int32)(unsafe.Add(b, uint32(eX+K)))
	if uint32(cc) < uint32(cb) {
		L = I
		goto f
	}
	if uint32(cc) <= uint32(cb) {
		K = K - 4
		b9 = ca
		goto cs
	}
	goto by
ct:
	aQ = 0
	goto v
bz:
	cd = 1
	goto bA
bB:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ce = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, ce, 8712098)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cf = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 124, cf, cf)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cg = ce
	goto bC
bD:
	e = -1
	goto b
bE:
	e = -1
	goto b
bF:
	ch = d
	goto bG
bH:
	if d != 0 {
		goto cu
	}
	ci = base.B2i32(x != 0)
cv:
	aS = ci
	goto w
cu:
	ci = -1
	goto cv
bI:
	N = -1
	goto bJ
bK:
	P = O<<2 - 4
	ck = O + 1
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = ck - 1
	if cl <= 0 {
		goto cx
	}
	e8 = *(*int32)(unsafe.Add(b, uint32(d)))
	cm = *(*int32)(unsafe.Add(b, uint32(e8+P)))
	e9 = *(*int32)(unsafe.Add(b, uint32(x)))
	cn = *(*int32)(unsafe.Add(b, uint32(e9+P)))
	if uint32(cn) < uint32(cm) {
		Q = N
		goto g
	}
	if uint32(cn) <= uint32(cm) {
		P = P - 4
		ck = cl
		goto cw
	}
	goto bL
cx:
	aS = 0
	goto w
bM:
	co = 1
	goto bN
bO:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cp = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, cp, 8712098)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 125, cq, cq)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cr = cp
	goto bP
bQ:
	e = -1
	goto b
bR:
	cs = c
	goto bS
bT:
	if c != 0 {
		goto cy
	}
	ct = base.B2i32(y != 0)
cz:
	aU = ct
	goto x
cy:
	ct = -1
	goto cz
bU:
	R = -1
	goto bV
bW:
	T = S<<2 - 4
	cv = S + 1
cA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = cv - 1
	if cw <= 0 {
		goto cB
	}
	fi = *(*int32)(unsafe.Add(b, uint32(c)))
	cx = *(*int32)(unsafe.Add(b, uint32(fi+T)))
	fj = *(*int32)(unsafe.Add(b, uint32(y)))
	cy = *(*int32)(unsafe.Add(b, uint32(fj+T)))
	if uint32(cy) < uint32(cx) {
		U = R
		goto h
	}
	if uint32(cy) <= uint32(cx) {
		T = T - 4
		cv = cw
		goto cA
	}
	goto bX
cB:
	aU = 0
	goto x
bY:
	cz = 1
	goto bZ
b1:
	e = -1
	goto b
b2:
	e = -1
	goto b
b3:
	cD = d
	goto b4
b5:
	if d != 0 {
		goto cC
	}
	cE = base.B2i32(A != 0)
cD:
	aY = cE
	goto z
cC:
	cE = -1
	goto cD
b6:
	V = -1
	goto b7
b8:
	X = W<<2 - 4
	cG = W + 1
cE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cH = cG - 1
	if cH <= 0 {
		goto cF
	}
	fx = *(*int32)(unsafe.Add(b, uint32(d)))
	cI = *(*int32)(unsafe.Add(b, uint32(fx+X)))
	fy = *(*int32)(unsafe.Add(b, uint32(A)))
	cJ = *(*int32)(unsafe.Add(b, uint32(fy+X)))
	if uint32(cJ) < uint32(cI) {
		Y = V
		goto i
	}
	if uint32(cJ) <= uint32(cI) {
		X = X - 4
		cG = cH
		goto cE
	}
	goto b9
cF:
	aY = 0
	goto z
ca:
	cK = 1
	goto cb
cc:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cL = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, cL, 8712098)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cM = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 169, cM, cM)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cN = cL
	goto cd
ce:
	e = -1
	goto b
cf:
	cO = c
	goto cg
ch:
	if c != 0 {
		goto cG
	}
	cP = base.B2i32(B != 0)
cH:
	a0 = cP
	goto A
cG:
	cP = -1
	goto cH
ci:
	Z = -1
	goto cj
ck:
	ab = aa<<2 - 4
	cR = aa + 1
cI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = cR - 1
	if cS <= 0 {
		goto cJ
	}
	fH = *(*int32)(unsafe.Add(b, uint32(c)))
	cT = *(*int32)(unsafe.Add(b, uint32(fH+ab)))
	fI = *(*int32)(unsafe.Add(b, uint32(B)))
	cU = *(*int32)(unsafe.Add(b, uint32(fI+ab)))
	if uint32(cU) < uint32(cT) {
		ac = Z
		goto j
	}
	if uint32(cU) <= uint32(cT) {
		ab = ab - 4
		cR = cS
		goto cI
	}
	goto cl
cJ:
	a0 = 0
	goto A
cm:
	cV = 1
	goto cn
co:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cW = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, cW, 8712098)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cX = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 168, cX, cX)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	a1 = cW
	goto cp
}
func Fn17598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bQ, d, aq, q, c, bR, bS, bT, ar, bU, as, e, g, bV, f int32
	var bW, P, at, au, r, av, s, aw, ax, ay, bX, az, Q, aA, aB, R int32
	var bY, aC, aD, aE, aF, aG, S, aH, aI, aJ, bZ, aK, aL, T, aM, t int32
	var aN, b0, b1, aO, aP, u, n, b2, v, aQ, b3, b4, aR, b5, aS, b6 int32
	var b7, aT, b8, aU, b9, ca, aV, cb, aW, cc, cd, U, V, aX, w, W int32
	var ce, cf, cg, X, aY, aZ, ch, ci, a0, a1, a2, x, o, cj, y, a3 int32
	var ck, cl, a4, cm, a5, cn, co, a6, cp, a7, cq, cr, a8, cs, a9, ct int32
	var cu, Y, Z, ba, z, aa, cv, cw, cx, ab, bb, ac, cy, cz, i, bc int32
	var A, bd, B, cA, C, cB, be, cC, cD, bf, cE, cF, bg, cG, cH, ad int32
	var ae, af, bh, ag, ah, bi, bj, cI, cJ, bk, ai, bl, bm, bn, bo, bp int32
	var D, bq, aj, br, E, cK, F, bs, G, bt, bu, cL, bv, bw, bx, H int32
	var by, bz, I, ak, bA, bB, J, bC, cM, bD, bE, bF, p, bG, K, bH int32
	var L, bI, cN, cO, cP, bJ, bK, al, N, am, an, bL, cQ, cR, ao, bM int32
	var cS, O, bN, cT, cU, bO, cV, cW, h, j, k, cX, cY, cZ, bP, ap int32
	_ = cK
	l = 0
	bQ = m.G0
	d = bQ - 144
	m.G0 = d
	aq = -1
	if l7 != 0 {
		goto f
	}
	q = 58548012
g:
	m.StepsLeft = b - 1
	c = Fn16403(m, q)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if base.B2i32(l1 <= l)|base.B2i32(l3 <= l)|base.B2i32(c <= 0) != 0 {
		ap = aq
		goto c
	}
	if base.B2i32(l3 <= l4)&base.B2i32(uint32(c<<1+2) <= uint32(l4)) == 0 {
		goto h
	}
	as = c ^ -1
	e = l4 + as
	m.StepsLeft = b - 1
	g = Fn17006(m, e, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn17006(m, l4, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	if l8 != 0 {
		goto k
	}
	P = q
l:
	at = l2 + l3
	if l4 == 1 {
		goto m
	}
	au = l4 & -2
	r = l3
	av = at
	s = l4 + f - 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
	ax = base.B2i32(r != aw)
	ay = av - ax
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if r != 0 {
		goto o
	}
	az = aw
p:
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(az)
	Q = r - ax
	aA = 0
	aB = base.B2i32(Q != aA)
	R = ay - aB
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if Q != 0 {
		goto q
	}
	aC = aA
r:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aC)
	aD = Q - aB
	aE = 2
	aF = s - aE
	aG = au - aE
	if aG != 0 {
		au = aG
		r = aD
		av = R
		s = aF
		goto n
	}
	if l4&1 == 0 {
		goto s
	}
	S = aD
	aH = R
	aI = aF + 2
t:
	aJ = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aH-base.B2i32(S != aJ)))))
	if S != 0 {
		goto u
	}
	aK = aJ
v:
	*(*uint8)(unsafe.Add(a, uint32(aI-1))) = uint8(aK)
s:
	aL = -1
	T = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aM != 0 {
		goto w
	}
	t = aL
x:
	aN = c + f
	m.StepsLeft = b - 1
	b0 = Fn17597(m, d - -64, c, aN+1, e, P)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		h = t
		j = aL
		k = f
		goto b
	}
	aO = 3
	aP = c & aO
	if uint32(aO) <= uint32(c-1) {
		goto y
	}
	V = T
z:
	aX = aP
	w = d - -64 + V
	W = V + f + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cg = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cg)
	X = 1
	aY = aX - X
	if aY != 0 {
		aX = aY
		w = w + X
		W = W + X
		goto A
	}
B:
	aZ = -1
	m.StepsLeft = b - 1
	ch = Fn17597(m, g, e, d - -64, c, P)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		h = t
		j = aZ
		k = f
		goto b
	}
	if e <= 0 {
		goto d
	}
	a0 = 3
	a1 = e & a0
	a2 = 0
	if uint32(a0) <= uint32(l4-c-2) {
		goto C
	}
	Z = a2
D:
	ba = a1
	z = Z + g
	aa = Z + c + f + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cx = cv ^ cw
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cx)
	ab = 1
	bb = ba - ab
	if bb != 0 {
		ba = bb
		z = z + ab
		aa = aa + ab
		goto E
	}
d:
	ac = 0
	m.StepsLeft = b - 1
	cy = Fn16255(m, l5, l6, d, ac, q)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		h = t
		j = aZ
		k = f
		goto b
	}
	i = 0
	if c == i {
		goto F
	}
	bc = c & 3
	if 4 <= uint32(c) {
		goto G
	}
	af = i
	bh = i
H:
	ag = g + af
	ah = d + af
	bi = bh
	bj = bc
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bk = cI ^ cJ | bi
	ai = 1
	bl = bj - ai
	if bl != 0 {
		ag = ag + ai
		ah = ah + ai
		bi = bk
		bj = bl
		goto I
	}
	bm = bk
J:
	bn = bm & 255
K:
	bo = i - base.B2i32(bn|aM == 0)
	if e <= c {
		goto L
	}
	bp = ac
	D = c
	bq = bo
	aj = 0
	br = c<<1 ^ -1 + l4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+g))))
	cK = base.B2i32(E == 1)
	if E == 1 {
		goto N
	}
	F = 0
O:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = F
	bs = -1
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = F ^ bs
	if E == 1 {
		goto P
	}
	G = aj
Q:
	if E != 0 {
		goto R
	}
	bt = -1
S:
	bu = bt & bq
	cL = *(*int32)(unsafe.Add(a, uint32(d)+140))
	bv = cL&bp | D&F
	bw = 1
	bx = br - bw
	if bx != 0 {
		bp = bv
		D = D + bw
		bq = bu
		aj = G
		br = bx
		goto M
	}
	H = bv
	by = bu
	bz = G
T:
	I = e + as
	ak = (I - l1) & (c - e) >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ak
	bA = -1
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ak ^ bA
	bB = 0
	J = e + (H ^ bA)
	if bB <= l1-J|J {
		goto U
	}
	bC = bB
V:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+140))
	bD = cM&l1 | I&ak
	if 2 <= I {
		goto W
	}
X:
	al = by & bC
	if 0 < bD {
		goto Y
	}
e:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8987269)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = b - 1
	Fn16184(m, 4, 121, bO, bO)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16181(m, al&1)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	h = al
	j = J
	k = f
b:
	m.StepsLeft = b - 1
	Fn17013(m, d - -64, 64)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17012(m, g, e, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17012(m, k, l4, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	bP = h ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bP
	ap = bP | h&j
c:
	m.G0 = d + 144
	m.StepsLeft = b
	return ap
f:
	q = l7
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8987269)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn16184(m, 4, 121, ar, ar)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ap = aq
	goto c
i:
	h = l
	j = -1
	k = l
	goto b
j:
	h = l
	j = -1
	k = 0
	goto b
k:
	P = l8
	goto l
m:
	S = l3
	aH = at
	aI = l4 + f
	goto t
o:
	az = bX
	goto p
q:
	aC = bY
	goto r
u:
	aK = bZ
	goto v
w:
	t = T
	goto x
y:
	u = T
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = d - -64 + u
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = u + f
	aQ = 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aQ))))
	b4 = b2 ^ b3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b4)
	aR = n + aQ
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aS))))
	b7 = b5 ^ b6
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(b7)
	aT = n + aS
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = 3
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aU))))
	ca = b8 ^ b9
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ca)
	aV = n + aU
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	aW = 4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(v+aW))))
	cd = cb ^ cc
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cd)
	U = u + aW
	if c&2147483644 != U {
		u = U
		goto Z
	}
	if aP == 0 {
		goto B
	}
	V = U
	goto z
C:
	x = a2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = x + g
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = x + aN
	a3 = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(y+a3))))
	cl = cj ^ ck
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cl)
	a4 = o + a3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = 2
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(y+a5))))
	co = cm ^ cn
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(co)
	a6 = o + a5
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = 3
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(y+a7))))
	cr = cp ^ cq
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cr)
	a8 = o + a7
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = 4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(y+a9))))
	cu = cs ^ ct
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cu)
	Y = x + a9
	if e&2147483644 != Y {
		x = Y
		goto aa
	}
	if a1 == 0 {
		goto d
	}
	Z = Y
	goto D
F:
	bn = 0
	goto K
G:
	A = i
	bd = i
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = g + A
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = d + A
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	be = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(B+be))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(C+be))))
	bf = 2
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(B+bf))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C+bf))))
	bg = 3
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(B+bg))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(C+bg))))
	ad = bd | (cA ^ cB) | (cC ^ cD) | (cE ^ cF) | (cG ^ cH)
	ae = A + 4
	if c&-4 != ae {
		A = ae
		bd = ad
		goto ab
	}
	if bc == 0 {
		bm = ad
		goto J
	}
	af = ae
	bh = ad
	goto H
L:
	H = ac
	by = bo
	bz = 0
	goto T
N:
	F = aj ^ -1
	goto O
P:
	G = bs
	goto Q
R:
	bt = G
	goto S
U:
	bC = bz
	goto V
W:
	bE = 1
	bF = c + bE
	p = bE
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = e - p
	if bF < bG {
		goto ad
	}
ae:
	bK = p << 1
	if bK < I {
		p = bK
		goto ac
	}
	goto X
ad:
	if (H-c)&p != 0 {
		goto af
	}
	K = 0
ag:
	bH = K ^ -1
	L = bF
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = L + g
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(L+(p+g)))))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bH
	cP = cN&bH | cO&K
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(cP)
	bJ = L + 1
	if bJ < bG {
		L = bJ
		goto ah
	}
	goto ae
af:
	K = 255
	goto ag
Y:
	N = l0
	am = c + g + 1
	an = H + c - l4 + 2
	bL = bD
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ao = (an | J) >> 31 & (al & 255)
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ao
	bM = ao ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bM
	cS = cQ&bM | cR&ao
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cS)
	O = 1
	bN = bL - O
	if bN != 0 {
		N = N + O
		am = am + O
		an = an + O
		bL = bN
		goto ai
	}
	goto e
	goto e
}
func Fn18157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, g, y, z, A, B, C, D, E, F, G, H, I, J, h int32
	var K, L, N, O, P, Q, R, S, T, U, V, i, W, X, Y, Z int32
	var aa, ab, j, ac, ad, ae, af, ag, ah, k, ai, aj, ak, al, am, an int32
	var ao, ap, l, aq, ar, as, at, n, au, av, aw, ax, ay, o, p, az int32
	var aA, aB, aC, q, aD, aE, aF, aG, aH, aI, e, r, aJ, f, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, t, aX, aY, aZ int32
	var a0, u, a1, a2, a3, a4, v, a5, a6, a7, a8, w, a9, ba, bb, bc int32
	var bd, be, d int32
	var bf, bg int64
	_ = aL
	x = m.G0
	b = x - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch g - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3, 20:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6, 24, 26:
		goto j
	default:
	case 8:
		goto k
	case 9:
		goto l
	case 11:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	case 17, 22, 23, 25:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	case 21:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9104394
	m.StepsLeft = c - 1
	bd = Fn15250(m, l0, 8932543, b)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = int32(uint32(bd^-1) >> 31)
b:
	m.G0 = b + 400
	m.StepsLeft = c
	return d
s:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l3
	m.StepsLeft = c - 1
	bb = Fn15250(m, l0, 8520581, b+304)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = int32(uint32(bb^-1) >> 31)
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l3
	m.StepsLeft = c - 1
	a7 = Fn15250(m, l0, 8520581, b+288)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = int32(uint32(a7^-1) >> 31)
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l3
	m.StepsLeft = c - 1
	a3 = Fn15250(m, l0, 8520581, b+272)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = int32(uint32(a3^-1) >> 31)
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l3
	m.StepsLeft = c - 1
	aZ = Fn15250(m, l0, 8520581, b+256)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = int32(uint32(aZ^-1) >> 31)
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = c - 1
	aV = Fn15086(m, l0, aT, aU, l3, 1)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = base.B2i32(0 < aV)
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch l1 - 467 {
	case 0, 4, 7, 18, 33:
		goto t
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto c
	default:
	}
	if 4 <= uint32(l1-875) {
		goto c
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	f = Fn18174(m, b+320, aJ)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	aN = Fn15052(m, l0, f, l3, 131072)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn18176(m, f)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = base.B2i32(0 < aN)
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9104394
	m.StepsLeft = c - 1
	aH = Fn15250(m, l0, 8893787, b+240)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = base.B2i32(3 < aH)
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	m.StepsLeft = c - 1
	aF = Fn15250(m, l0, 8520581, b+224)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = int32(uint32(aF^-1) >> 31)
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	m.StepsLeft = c - 1
	aB = Fn15250(m, l0, 8520581, b+208)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = int32(uint32(aB^-1) >> 31)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9104394
	m.StepsLeft = c - 1
	ao = Fn15250(m, l0, 8520986, b+192)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		d = 0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	aq = Fn17279(m, b+320, 80, l, 1)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto v
	}
	m.StepsLeft = c - 1
	as = Fn17280(m, l)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	n = Fn17273(m, as)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if n != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 320
	m.StepsLeft = c - 1
	ax = Fn15250(m, l0, 8534201, b+160)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = ax
x:
	d = int32(uint32(o^-1) >> 31)
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9104394
	m.StepsLeft = c - 1
	am = Fn15250(m, l0, 8890989, b+144)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = base.B2i32(3 < am)
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9104394
	m.StepsLeft = c - 1
	ag = Fn15250(m, l0, 8520986, b+128)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		d = 0
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	ak = Fn18029(m, l0, ai, aj)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9104394
	m.StepsLeft = c - 1
	aa = Fn15250(m, l0, 8520986, b+112)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		d = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	ae = Fn18029(m, l0, ac, ad)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9104394
	m.StepsLeft = c - 1
	P = Fn15250(m, l0, 8520986, b+96)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		d = 0
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	S = Fn15032(m, b+320, R)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Y = Fn18029(m, l0, W, X)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9104394
	m.StepsLeft = c - 1
	D = Fn15250(m, l0, 8520986, b - -64)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		d = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	G = Fn15024(m, b+320, F)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		goto z
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	N = Fn18029(m, l0, K, L)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto b
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if y != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9104394
	m.StepsLeft = c - 1
	B = Fn15250(m, l0, 8908610, b+16)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(4 < B)
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9104394
	m.StepsLeft = c - 1
	z = Fn15250(m, l0, 8906707, b+32)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		d = base.B2i32(3 < z)
		goto b
	}
a:
	m.StepsLeft = c
	return 0
z:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	m.StepsLeft = c - 1
	I = Fn15250(m, l0, 8763119, b+48)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = base.B2i32(0 < I)
	goto b
y:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	m.StepsLeft = c - 1
	U = Fn15250(m, l0, 8763119, b+80)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(0 < U)
	goto b
v:
	d = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 320
	m.StepsLeft = c - 1
	av = Fn15250(m, l0, 9009682, b+176)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = av
	goto x
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	aR = Fn15086(m, l0, r, aQ, l3, 1)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = base.B2i32(0 < aR)
	goto b
u:
	m.StepsLeft = c - 1
	aL = Fn15235(m, l0, 9099177)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn19503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ba, c, K, bb, L, n, N, bc, O, P, g, bd, Q, be, bf, bg int32
	var bh, bi, R, o, S, bj, T, U, h, bk, V, bl, bm, bn, bo, W int32
	var bp, X, bq, br, bs, bt, Y, p, Z, bu, aa, ab, i, bv, ac, bw int32
	var bx, by, bz, bA, ad, q, ae, bB, af, ag, j, bC, ah, bD, bE, bF int32
	var bG, bH, ai, r, aj, bI, ak, al, s, bJ, bK, am, bL, an, bM, bN int32
	var ao, t, ap, bO, aq, ar, u, bP, bQ, as, bR, at, bS, bT, au, v int32
	var av, bU, aw, ax, w, ay, bV, bW, x, bX, e, bY, az, bZ, b0, b1 int32
	var aA, b2, b3, y, aB, z, aC, b4, aD, aE, A, aF, b5, b6, B, b7 int32
	var f, b8, aG, b9, ca, cb, aH, cc, cd, C, aI, D, aJ, ce, aK, aL int32
	var E, aM, cf, cg, aN, ch, k, ci, aO, cj, ck, aP, aQ, F, aR, cl int32
	var aS, aT, G, cm, cn, co, aU, H, aV, cp, aW, aX, I, aY, cq, cr int32
	var aZ, cs, ct, cu, a0, a1, J, a2, cv, a3, a4, l, a5, cw, a6, a7 int32
	var cx, cy, a8, cz, cA, cB, cC, cD, a9, d int32
	ba = m.G0
	c = ba - 48
	m.G0 = c
	K = 1
	if l1 == 0 {
		d = K
		goto b
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l1)))
	if bb == 0 {
		d = K
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		goto c
	}
	n = l1
	N = L
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bc = Fn26279(m, 8484089, N)
	b = m.M
	a = m.StepsLeft
	if bc == 0 {
		goto t
	}
	O = n + 20
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != 0 {
		n = O
		N = P
		goto s
	}
c:
	g = 0
u:
	if g != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(l1)))
	if R == 0 {
		goto d
	}
	o = l1
	S = R
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bj = Fn26279(m, 8453104, S)
	b = m.M
	a = m.StepsLeft
	if bj == 0 {
		goto y
	}
	T = o + 20
	U = *(*int32)(unsafe.Add(b, uint32(T)))
	if U != 0 {
		o = T
		S = U
		goto x
	}
d:
	h = 0
z:
	if h != 0 {
		goto A
	}
B:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Y == 0 {
		goto e
	}
	p = l1
	Z = Y
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bu = Fn26279(m, 8460735, Z)
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		goto D
	}
	aa = p + 20
	ab = *(*int32)(unsafe.Add(b, uint32(aa)))
	if ab != 0 {
		p = aa
		Z = ab
		goto C
	}
e:
	i = 0
E:
	if i != 0 {
		goto F
	}
G:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ad == 0 {
		goto f
	}
	q = l1
	ae = ad
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bB = Fn26279(m, 8813190, ae)
	b = m.M
	a = m.StepsLeft
	if bB == 0 {
		goto I
	}
	af = q + 20
	ag = *(*int32)(unsafe.Add(b, uint32(af)))
	if ag != 0 {
		q = af
		ae = ag
		goto H
	}
f:
	j = 0
J:
	if j != 0 {
		goto K
	}
L:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ai == 0 {
		goto g
	}
	r = l1
	aj = ai
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bI = Fn26279(m, 8674772, aj)
	b = m.M
	a = m.StepsLeft
	if bI == 0 {
		goto N
	}
	ak = r + 20
	al = *(*int32)(unsafe.Add(b, uint32(ak)))
	if al != 0 {
		r = ak
		aj = al
		goto M
	}
g:
	s = 0
O:
	if s != 0 {
		goto P
	}
Q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ao == 0 {
		goto h
	}
	t = l1
	ap = ao
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bO = Fn26279(m, 8551095, ap)
	b = m.M
	a = m.StepsLeft
	if bO == 0 {
		goto S
	}
	aq = t + 20
	ar = *(*int32)(unsafe.Add(b, uint32(aq)))
	if ar != 0 {
		t = aq
		ap = ar
		goto R
	}
h:
	u = 0
T:
	if u != 0 {
		goto U
	}
V:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(b, uint32(l1)))
	if au == 0 {
		goto i
	}
	v = l1
	av = au
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bU = Fn26279(m, 8518358, av)
	b = m.M
	a = m.StepsLeft
	if bU == 0 {
		goto X
	}
	aw = v + 20
	ax = *(*int32)(unsafe.Add(b, uint32(aw)))
	if ax != 0 {
		v = aw
		av = ax
		goto W
	}
i:
	w = 0
Y:
	if w != 0 {
		goto Z
	}
aa:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aB == 0 {
		goto j
	}
	z = l1
	aC = aB
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b4 = Fn26279(m, 8511629, aC)
	b = m.M
	a = m.StepsLeft
	if b4 == 0 {
		goto ac
	}
	aD = z + 20
	aE = *(*int32)(unsafe.Add(b, uint32(aD)))
	if aE != 0 {
		z = aD
		aC = aE
		goto ab
	}
j:
	A = 0
ad:
	if A != 0 {
		goto ae
	}
af:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aI == 0 {
		goto k
	}
	D = l1
	aJ = aI
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ce = Fn26279(m, 8427116, aJ)
	b = m.M
	a = m.StepsLeft
	if ce == 0 {
		goto ah
	}
	aK = D + 20
	aL = *(*int32)(unsafe.Add(b, uint32(aK)))
	if aL != 0 {
		D = aK
		aJ = aL
		goto ag
	}
k:
	E = 0
ai:
	if E != 0 {
		goto aj
	}
ak:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aQ == 0 {
		goto l
	}
	F = l1
	aR = aQ
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cl = Fn26279(m, 8617805, aR)
	b = m.M
	a = m.StepsLeft
	if cl == 0 {
		goto am
	}
	aS = F + 20
	aT = *(*int32)(unsafe.Add(b, uint32(aS)))
	if aT != 0 {
		F = aS
		aR = aT
		goto al
	}
l:
	G = 0
an:
	if G != 0 {
		goto ao
	}
ap:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aU == 0 {
		goto m
	}
	H = l1
	aV = aU
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cp = Fn26279(m, 8603609, aV)
	b = m.M
	a = m.StepsLeft
	if cp == 0 {
		goto ar
	}
	aW = H + 20
	aX = *(*int32)(unsafe.Add(b, uint32(aW)))
	if aX != 0 {
		H = aW
		aV = aX
		goto aq
	}
m:
	I = 0
as:
	if I != 0 {
		goto at
	}
au:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)))
	if a1 == 0 {
		goto n
	}
	J = l1
	a2 = a1
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cv = Fn26279(m, 8514638, a2)
	b = m.M
	a = m.StepsLeft
	if cv == 0 {
		goto aw
	}
	a3 = J + 20
	a4 = *(*int32)(unsafe.Add(b, uint32(a3)))
	if a4 != 0 {
		J = a3
		a2 = a4
		goto av
	}
n:
	l = 0
ax:
	if l != 0 {
		goto ay
	}
az:
	d = 1
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
t:
	g = n
	goto u
v:
	bd = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if bd != 0 {
		goto aA
	}
aB:
	d = 0
	goto b
aC:
	bi = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = bi
	goto w
aA:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto aD
	}
aE:
	m.StepsLeft = a - 1
	bg = Fn17089(m, g, l0+8, 0, c+44)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto aC
	}
	goto aB
aD:
	be = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn17012(m, Q, be, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 0
		goto aE
	}
a:
	m.StepsLeft = a
	return 0
y:
	h = o
	goto z
A:
	bk = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if bk == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if V != 0 {
		goto aF
	}
aG:
	m.StepsLeft = a - 1
	bn = Fn17089(m, h, l0+16, 0, c+44)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if 7 < uint32(W) {
		goto aH
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, X, 8453048)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8
	m.StepsLeft = a - 1
	Fn16184(m, 57, 112, 8422598, c+32)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn17010(m, bs, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	d = X
	goto b
aH:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = W
	goto B
o:
	d = 0
	goto b
aF:
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17012(m, V, bl, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto aG
D:
	i = p
	goto E
F:
	bv = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if bv != 0 {
		goto aI
	}
aJ:
	d = 0
	goto b
aK:
	bA = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = bA
	goto G
aI:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if ac != 0 {
		goto aL
	}
aM:
	m.StepsLeft = a - 1
	by = Fn17089(m, i, l0+24, 0, c+44)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto aK
	}
	goto aJ
aL:
	bw = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn17012(m, ac, bw, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	goto aM
I:
	j = q
	goto J
K:
	bC = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if bC != 0 {
		goto aN
	}
aO:
	d = 0
	goto b
aP:
	bH = *(*int32)(unsafe.Add(b, uint32(c)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = bH
	goto L
aN:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if ah != 0 {
		goto aQ
	}
aR:
	m.StepsLeft = a - 1
	bF = Fn17089(m, j, l0+32, 0, c+44)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto aP
	}
	goto aO
aQ:
	bD = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn17012(m, ah, bD, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = 0
	goto aR
N:
	s = r
	goto O
P:
	m.StepsLeft = a - 1
	bJ = Fn17075(m, s, c+44)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto aS
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if uint32(am) <= 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = am
	goto Q
aS:
	d = 0
	goto b
aT:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, an, 8647215)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	m.StepsLeft = a - 1
	Fn16184(m, 57, 217, 8422598, c+16)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = an
	goto b
S:
	u = t
	goto T
U:
	m.StepsLeft = a - 1
	bP = Fn17075(m, u, c+44)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto aU
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if as == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = as
	goto V
aU:
	d = 0
	goto b
aV:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, at, 8427153)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	m.StepsLeft = a - 1
	Fn16184(m, 57, 123, 8422598, c)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = at
	goto b
X:
	w = v
	goto Y
Z:
	ay = 0
	m.StepsLeft = a - 1
	bV = Fn17075(m, w, c+44)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		d = ay
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+44))
	bX = m.G0
	e = bX - 32
	m.G0 = e
	if x == 0 {
		goto aW
	}
	if 16777216 <= uint32(x) {
		goto aX
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = x
	y = 1
p:
	m.G0 = e + 32
	if y == 0 {
		d = ay
		goto b
	}
	goto aa
aW:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, az, 8518277)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	m.StepsLeft = a - 1
	Fn16184(m, 57, 234, 8422573, e)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	y = az
	goto p
aX:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, aA, 8518277)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 16777215
	m.StepsLeft = a - 1
	Fn16184(m, 57, 234, 8422557, e+16)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	y = aA
	goto p
ac:
	A = z
	goto ad
ae:
	aF = 0
	m.StepsLeft = a - 1
	b5 = Fn17075(m, A, c+44)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		d = aF
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+44))
	b7 = m.G0
	f = b7 - 32
	m.G0 = f
	if 16777216 <= uint32(B) {
		goto aY
	}
	if B == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = B
	C = 1
q:
	m.G0 = f + 32
	if C == 0 {
		d = aF
		goto b
	}
	goto af
aY:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aG = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, aG, 8511516)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 16777215
	m.StepsLeft = a - 1
	Fn16184(m, 57, 104, 8422529, f)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	C = aG
	goto q
aZ:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aH = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, aH, 8511516)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 1
	m.StepsLeft = a - 1
	Fn16184(m, 57, 104, 8422543, f+16)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	C = aH
	goto q
ah:
	E = D
	goto ai
aj:
	aM = 0
	m.StepsLeft = a - 1
	cf = Fn17075(m, E, c+44)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		d = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(c)+44))
	ch = m.G0
	k = ch - 16
	m.G0 = k
	if uint32(aN) <= 7 {
		goto a0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = aN
	aP = 1
a1:
	m.G0 = k + 16
	if aP == 0 {
		d = aM
		goto b
	}
	goto ak
a0:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, aO, 8427208)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = 8
	m.StepsLeft = a - 1
	Fn16184(m, 57, 235, 8422598, k)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aP = aO
	goto a1
am:
	G = F
	goto an
ao:
	m.StepsLeft = a - 1
	cm = Fn17075(m, G, c+44)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		co = *(*int32)(unsafe.Add(b, uint32(c)+44))
		*(*int32)(unsafe.Add(b, uint32(l0)+60)) = base.B2i32(co != 0)
		goto ap
	}
	d = 0
	goto b
ar:
	I = H
	goto as
at:
	aY = 0
	m.StepsLeft = a - 1
	cq = Fn17075(m, I, c+44)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		d = aY
		goto b
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+44))
	switch aZ - 16 {
	case 0, 3:
		goto a2
	default:
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8602604)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 57, 125, 8603594, 0)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a0 = 0
a3:
	if a0 == 0 {
		d = aY
		goto b
	}
	goto au
a2:
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = aZ
	a0 = 1
	goto a3
aw:
	l = J
	goto ax
ay:
	a5 = 0
	cw = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if cw != 4 {
		d = a5
		goto b
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l)+8))
	a7 = 0
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn17010(m, cx, 9104394, a7)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = 0
	if a6 != 0 {
		goto a4
	}
r:
	cA = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	Fn16235(m, cA)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = 0
	cC = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	Fn16460(m, cC)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = 0
	a9 = 1
a5:
	if a9 == 0 {
		d = a5
		goto b
	}
	goto az
a4:
	m.StepsLeft = a - 1
	a8 = Fn17020(m, a6)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = a8
	if a8 == 0 {
		a9 = a7
		goto a5
	}
	goto r
	goto r
}
func Fn21253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, k, cr, cs, bo, d, ct, e, H, cu, cv, bp, I, f, ak, al int32
	var am, y, an, cw, bq, cx, g, c, ao, cy, cz, l, ap, aq, ar, br int32
	var u, cA, cB, J, bs, bt, n, bu, bv, bw, z, cC, K, as, bx, by int32
	var bz, cD, cE, bA, bB, at, o, L, bC, bD, cF, cG, au, N, O, bE int32
	var cH, cI, bF, bG, bH, cJ, av, cK, bI, bJ, aw, cL, ax, cM, bK, P int32
	var Q, R, S, ay, T, U, bL, V, az, aA, aB, bM, aC, cN, cO, bN int32
	var aD, h, aE, bO, aF, bP, cP, cQ, aG, W, bQ, aH, cR, cS, bR, cT int32
	var cU, aI, bS, cV, cW, aJ, bT, X, Y, Z, aK, aL, aM, aN, aO, aP int32
	var v, aQ, aR, aS, aT, aU, cX, A, cY, aV, cZ, c0, bU, aW, c1, c2 int32
	var bV, B, w, p, aa, aX, aY, aZ, c3, c4, bW, bX, c5, a0, a1, a2 int32
	var c6, bY, bZ, b0, b1, ab, ac, ad, a3, a4, b2, b3, a5, i, C, ae int32
	var q, b4, af, r, a6, c7, ag, j, c8, c9, D, b5, b6, a7, da, b7 int32
	var db, b8, b9, a8, dc, dd, E, ca, a9, cb, de, df, cc, ba, cd, ce int32
	var dg, cf, bb, cg, bc, dh, di, s, ch, ah, F, ci, cj, dj, x, bd int32
	var be, bf, bg, ck, bh, ai, dk, dl, cl, cm, bi, t, cn, dm, dn, bj int32
	var bk, bl, co, cp, do, bm, bn, G, cq int32
	aj = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	bo = cr<<8 | cs
	d = int32(uint32(bo) >> 1)
	if d == aj {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = ct + l2
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+524))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+528))
	bp = cu + cv
	I = k + 14
	f = bo & 65534
	ak = f + 2
	al = aj
	am = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = al + am
	an = I + y&-2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bq = 8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	g = cw<<(uint(bq)%32) | cx
	c = int32(uint32(y) >> 1)
	ao = an + ak
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	l = cy<<(uint(bq)%32) | cz
	if uint32(l) <= uint32(e) {
		goto t
	}
	ap = al
	aq = c
u:
	if uint32(ap) < uint32(aq) {
		al = ap
		am = aq
		goto s
	}
	b2 = c
	b3 = g
v:
	a5 = 0
	if l2 == a5 {
		G = a5
		goto a
	}
	i = a5
	C = b2
	ae = b3
	q = e
c:
	if uint32(q) <= uint32(ae) {
		af = C
		goto g
	}
	b4 = C + 1
	if b4 != d {
		af = b4
		goto g
	}
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return G
w:
	ar = 0
	br = ao + f
	u = br + f
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	J = cA<<8 | cB
	bs = 65535
	bt = base.B2i32(l == bs) & base.B2i32(g == bs) & base.B2i32(uint32(d-1) <= uint32(c)) & base.B2i32(J != ar) & base.B2i32(uint32(bp) < uint32(u+J+2))
	if bt != 0 {
		goto x
	}
	n = J
y:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	bv = 8
	bw = base.I32_extend16_s(bu<<(uint(bv)%32) | int32(uint32(bu)>>(uint(bv)%32)))
	if bt != 0 {
		goto z
	}
	z = bw
A:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cC&2 != 0 {
		goto B
	}
	if n == 65535 {
		ad = ar
		a3 = c
		a4 = g
		goto d
	}
	B = c
	w = g
	p = z
	aa = n
	aX = u
	aY = l
h:
	if aa != 0 {
		goto C
	}
	a1 = e + p
	a2 = a1 & 65535
	if l2 == 0 {
		G = a2
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if uint32(a2) < uint32(c6) {
		ab = a2
		ac = e
		goto e
	}
	bY = w + p
	if 0 <= a1 {
		goto i
	}
	bZ = 0
	if bY < bZ {
		goto i
	}
	ab = bZ
	ac = 0 - p
e:
	i = ab
	C = B
	ae = w
	q = ac
	goto c
t:
	if uint32(e) <= uint32(g) {
		goto w
	}
	ap = c + 1
	aq = am
	goto u
x:
	n = ar
	goto y
z:
	z = 1
	goto A
d:
	if l2 != 0 {
		i = ad
		C = a3
		ae = a4
		q = e
		goto c
	}
	G = ad
	goto a
B:
	K = c + 1
	if c != 0 {
		goto D
	}
	bL = 65535
	if n == bL {
		V = g
		az = l
		aA = z
		aB = bL
		goto f
	}
	aO = aj
	aP = g
	v = 0
	aQ = z
	aR = n
	aS = u
	aT = l
j:
	if aO == v {
		goto E
	}
	aU = I + v<<1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	A = 8
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	aV = aU + ak
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	bU = aV + f
	aW = bU + f
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	B = v
	w = cX<<(uint(A)%32) | cY
	p = base.I32_extend16_s(bV<<(uint(A)%32) | int32(uint32(bV)>>(uint(A)%32)))
	aa = c1<<(uint(A)%32) | c2
	aX = aW
	aY = cZ<<(uint(A)%32) | c0
	goto h
f:
	bM = 0
	if uint32(d) <= uint32(K) {
		goto F
	}
	aC = I + K<<1 + ak
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	bN = cN<<8 | cO
	if uint32(e) < uint32(bN) {
		X = c
		Y = V
		Z = c
		aK = aA
		aL = aB
		aM = aC
		aN = az
		goto k
	}
	aD = bN
	h = k + y&-2
	aE = int32(uint32(y) >> 1)
	bO = c
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = aE + 1
	bP = h + d*6
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bP+18))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+19))))
	aG = cP<<8 | cQ
	if aG == 65535 {
		goto H
	}
	W = aF
I:
	if aE == d-2 {
		goto J
	}
	bQ = h + f
	aH = h + 2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+21))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+20))))
	bR = cR | cS<<8
	if uint32(bR) <= uint32(e) {
		aD = bR
		h = aH
		aE = aF
		bO = W
		goto G
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	cq = 16
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h+cq))))
	aJ = 8
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aH+d<<2+cq))))
	X = aF
	Y = cV | cW<<(uint(aJ)%32)
	Z = W
	aK = base.I32_extend16_s(bT<<(uint(aJ)%32) | int32(uint32(bT)>>(uint(aJ)%32)))
	aL = aG
	aM = aH + f + 18
	aN = aD
k:
	if c == Z {
		ad = bM
		a3 = X
		a4 = Y
		goto d
	}
	aO = X
	aP = Y
	v = Z
	aQ = aK
	aR = aL
	aS = aM
	aT = aN
	goto j
K:
	if c == U {
		V = P
		az = Q
		aA = S
		aB = T
		goto f
	}
	V = g
	az = l
	aA = bw
	aB = J
	goto f
D:
	if n == 65535 {
		goto L
	}
	as = c
M:
	bx = 1
	by = c - bx
	bz = I + by<<(uint(bx)%32)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	bA = cD<<8 | cE
	if uint32(bA) < uint32(e) {
		goto N
	}
	bB = d * 6
	at = bA
	o = k + y&-2
	L = by
	bC = as
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = o + bB
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bD+14))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+15))))
	au = cF<<8 | cG
	if au == 65535 {
		goto P
	}
	N = L
Q:
	if L == 0 {
		goto R
	}
	O = o - 2
	bE = L - 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(o+11))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	bF = cH | cI<<8
	if uint32(e) <= uint32(bF) {
		at = bF
		o = O
		L = bE
		bC = N
		goto O
	}
	bJ = O + f
	aw = 16
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+aw))))
	ax = 8
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+17))))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(O+d<<2+aw))))
	P = at
	Q = cL<<(uint(ax)%32) | cM
	R = N
	S = base.I32_extend16_s(bK<<(uint(ax)%32) | int32(uint32(bK)>>(uint(ax)%32)))
	ay = O + d*6 + aw
	T = au
	U = bE + 1
l:
	if R == K {
		goto K
	}
	aO = U
	aP = P
	v = R
	aQ = S
	aR = T
	aS = ay
	aT = Q
	goto j
L:
	as = K
	goto M
N:
	P = g
	Q = l
	R = as
	S = z
	ay = u
	T = n
	U = c
	goto l
R:
	bG = o + f
	bH = 14
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bG+bH))))
	av = 8
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bG+15))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(o+d<<2+bH))))
	P = at
	Q = cJ<<(uint(av)%32) | cK
	R = N
	S = base.I32_extend16_s(bI<<(uint(av)%32) | int32(uint32(bI)>>(uint(av)%32)))
	ay = k + bB + 16
	T = au
	U = 0
	goto l
P:
	N = bC
	goto Q
F:
	ad = bM
	a3 = c
	a4 = V
	goto d
J:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	aI = 8
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(h+d<<2+18))))
	X = d - 1
	Y = cT | cU<<(uint(aI)%32)
	Z = W
	aK = base.I32_extend16_s(bS<<(uint(aI)%32) | int32(uint32(bS)>>(uint(aI)%32)))
	aL = aG
	aM = k + d<<3 + 14
	aN = aD
	goto k
H:
	W = bO
	goto I
E:
	B = v
	w = aP
	p = aQ
	aa = aR
	aX = aS
	aY = aT
	goto h
C:
	aZ = aa + aX + (e-aY)<<1
	if l2 != 0 {
		goto S
	}
T:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bW = c3 | c4<<8
	if bW == 0 {
		b2 = B
		b3 = w
		goto v
	}
	bX = (bW + p) & 65535
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if uint32(bX) < uint32(c5) {
		goto U
	}
	a0 = 0
V:
	if l2 != 0 {
		i = a0
		C = B
		ae = w
		q = e
		goto c
	}
	G = a0
	goto a
S:
	if uint32(bp) < uint32(aZ) {
		ab = 0
		ac = e
		goto e
	}
	goto T
U:
	a0 = bX
	goto V
i:
	if 65535 < bY {
		goto W
	}
	b0 = e
X:
	if a1 < 65536 {
		goto Y
	}
	b1 = e
Z:
	ab = 0
	ac = b1
	goto e
W:
	b0 = 65536 - p
	goto X
Y:
	b1 = b0
	goto Z
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(af) < uint32(r) {
		goto aa
	}
ab:
	ce = -1
ac:
	if ce != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	if i != 0 {
		goto ae
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cf = dg + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(bb) < uint32(cf) {
		goto af
	}
	cg = bb
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)+524))
	di = *(*int32)(unsafe.Add(a, uint32(bc)+528))
	s = cg
	ch = bb
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(ah) < uint32(s) {
		t = s
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ci == 0 {
		goto ai
	}
	ck = ci + (s-ch)<<1
	if uint32(dh+di) < uint32(ck) {
		t = s
		goto b
	}
	bh = s
	ai = ck
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cl = dk | dl<<8
	if cl != 0 {
		goto ak
	}
al:
	bi = bh + 1
	if uint32(bi) <= uint32(ah) {
		bh = bi
		ai = ai + 2
		goto aj
	}
	t = bi
b:
	cn = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	dn = Fn21381(m, l0, dm+1)
	a = m.M
	b = m.StepsLeft
	if cn <= dn {
		goto am
	}
	bj = -1
	bk = cn
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cp == 0 {
		goto an
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bm = cp
	bn = do
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bn
	G = bm
	goto a
aa:
	a6 = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = af
	j = c7 + af<<(uint(a6)%32)
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+15))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+14))))
	D = 8
	b5 = c8 | c9<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b5
	b6 = j + r<<(uint(a6)%32)
	a7 = 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b6+a7))))
	b7 = 17
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b6+b7))))
	b8 = da<<(uint(D)%32) | db
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b8
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(j+r<<2+a7))))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = base.I32_extend16_s(b9<<(uint(D)%32) | int32(uint32(b9)>>(uint(D)%32)))
	a8 = j + r*6
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a8+a7))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a8+b7))))
	E = dc<<(uint(D)%32) | dd
	ca = 65535
	if base.B2i32(b8 != ca)|base.B2i32(uint32(ag) < uint32(r-a6))|base.B2i32(b5 != ca) != 0 {
		goto o
	}
	a9 = 0
	if E == a9 {
		ba = a9
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(cb)+524))
	df = *(*int32)(unsafe.Add(a, uint32(cb)+528))
	if uint32(E+a8+18) <= uint32(de+df) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ba = a9
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ba
	ce = 0
	goto ac
ap:
	cd = ag + 1
	if r != cd {
		ag = cd
		j = j + 2
		goto ao
	}
	goto ab
o:
	if E == 65535 {
		goto ap
	}
	if E != 0 {
		goto aq
	}
	cc = 0
ar:
	ba = cc
	goto p
aq:
	cc = j + r*6 + E + 16
	goto ar
ad:
	if i != 0 {
		bm = i
		bn = q
		goto n
	}
	m.StepsLeft = b
	return 0
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	bm = i
	bn = q
	goto n
af:
	cg = cf
	goto ag
am:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(bl) < uint32(t) {
		goto as
	}
	co = bl
at:
	s = co
	ch = bl
	goto ah
ai:
	cj = F + ah
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	x = s
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = x + F
	be = bd & 65535
	if uint32(dj) <= uint32(be) {
		goto av
	}
	if be != 0 {
		bj = x
		bk = be
		goto m
	}
	bf = x
q:
	bg = bf + 1
	if uint32(bg) <= uint32(ah) {
		x = bg
		goto au
	}
	t = bg
	goto b
av:
	if bd < 0 {
		goto aw
	}
ax:
	if 65535 < bd {
		t = x
		goto b
	}
	if 65535 < cj {
		bf = 65536 - F
		goto q
	}
	t = x
	goto b
aw:
	if 0 <= cj {
		bf = 0 - F
		goto q
	}
	goto ax
ak:
	cm = (F + cl) & 65535
	if cm != 0 {
		bj = bh
		bk = cm
		goto m
	}
	goto al
as:
	co = t
	goto at
an:
	m.StepsLeft = b
	return 0
}
func Fn21385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aw, i, c, ax, d9, ea, eb, ec, ed, ee, aO, ef, eg, eh, ay int32
	var d, aP, aQ, aR, ei, ej, ek, aS, el, em, az, v, en, aT, eo, ep int32
	var aU, eq, w, af, aV, aW, j, aX, er, aY, aZ, es, a0, et, a1, eu int32
	var a2, ev, a3, ew, a4, ex, a5, ey, a6, a7, a8, z, a9, ez, ba, eA int32
	var bb, eB, aA, g, A, eC, ag, bc, bd, aB, be, eD, bf, bg, B, eE int32
	var bh, bi, eF, bj, eG, eH, eI, eJ, C, eK, aC, eL, bk, eM, eN, bl int32
	var eO, eP, eQ, eR, aD, eS, eT, eU, eV, eW, ah, e, f, bm, aE, bn int32
	var eX, eY, eZ, bo, bp, e0, e1, aF, D, E, ai, bq, br, k, bs, e2 int32
	var bt, bu, e3, bv, e4, bw, e5, bx, e6, by, e7, bz, e8, bA, e9, bB int32
	var bC, bD, F, bE, fa, bF, fb, bG, fc, fd, bH, fe, ff, fg, fh, G int32
	var fi, fj, H, aj, bI, bJ, l, bK, fk, bL, bM, fl, bN, fm, bO, fn int32
	var bP, fo, bQ, fp, bR, fq, bS, fr, bT, bU, bV, I, bW, fs, bX, ft int32
	var bY, fu, fv, bZ, fw, fx, fy, fz, J, fA, fB, K, ak, b0, b1, n int32
	var b2, fC, b3, b4, fD, b5, fE, b6, fF, b7, fG, b8, fH, b9, fI, ca int32
	var fJ, cb, cc, cd, L, ce, fK, cf, fL, cg, fM, fN, fO, fP, aG, aH int32
	var aI, N, O, al, ch, ci, o, cj, fQ, ck, cl, fR, cm, fS, cn, fT int32
	var co, fU, cp, fV, cq, fW, cr, fX, cs, ct, cu, P, cv, fY, cw, fZ int32
	var cx, f0, x, h, am, cy, f1, f2, cz, f3, Q, R, an, cA, cB, p int32
	var cC, f4, cD, cE, f5, cF, f6, cG, f7, cH, f8, cI, f9, cJ, ga, cK int32
	var gb, cL, cM, cN, S, cO, gc, cP, gd, cQ, ge, gf, cR, gg, cS, cT int32
	var gh, gi, T, gj, U, ao, cU, cV, q, cW, gk, cX, cY, gl, cZ, gm int32
	var c0, gn, c1, gp, c2, gq, c3, gr, c4, gs, c5, c6, c7, V, c8, gt int32
	var c9, gu, da, gv, gw, db, gx, gy, dc, dd, de, df, gz, W, gA, X int32
	var ap, dg, dh, r, di, gB, dj, dk, gC, dl, gD, dm, gE, dn, gF, do int32
	var gG, dp, gH, dq, gI, dr, ds, dt, Y, du, gJ, dv, gK, dw, gL, gM int32
	var gN, gO, gP, gQ, gR, aJ, y, aK, dx, Z, aq, dy, dz, s, dA, gS int32
	var dB, dC, gT, dD, gU, dE, gV, dF, gW, dG, gX, dH, gY, dI, gZ, dJ int32
	var dK, dL, aa, dM, g0, dN, g1, dO, g2, dP, g3, g4, ab, dQ, aL, aM int32
	var ar, as, g5, g6, g7, g8, dR, g9, at, au, aN, ac, ad, av, dS, dT int32
	var t, dU, ha, dV, dW, hb, dX, hc, dY, hd, dZ, he, d0, hf, d1, hg int32
	var d2, hh, d3, d4, d5, ae, d6, hi, d7, hj, d8, hk int32
	u = 0
	aw = m.G0
	i = aw + -64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = u
	c = l1 + 108
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d9 != ea {
		ay = 6
		goto m
	}
	if base.B2i32(l2 == 2)|base.B2i32(4 < uint32(l2)) != 0 {
		ay = 19
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+4)))
	if ec&1 != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	eg = Fn20744(m, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto v
	}
	ay = 98
m:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = ay
	ar = u
	as = u
n:
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5)+4)))
	if g6&1 == 0 {
		at = ar
		au = as
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	Fn20723(m, ax, g7)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	g9 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = g9 & -2
	at = ar
	au = as
o:
	if at|au != 0 {
		goto w
	}
x:
	hk = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.G0 = i - -64
	m.StepsLeft = b
	return hk
v:
	d = l1 + 76
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP == 0 {
		aL = u
		aM = u
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aQ == 0 {
		aL = u
		aM = u
		goto p
	}
	aR = 0
	m.StepsLeft = b - 1
	ei = Fn20726(m, ax, aQ, aR, aP, aR, aw+-4)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ei
	ek = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if ek != 0 {
		ar = u
		as = u
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	el = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = el | 1
	em = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	az = 6
	v = 0 - em<<(uint(az)%32)
	en = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aT = en << (uint(az) % 32)
	eo = base.I32_div_s(aT, int32(3))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+94)))
	if ep == az {
		goto y
	}
	aU = aT
z:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	w = aU - eq<<6
	if v|w != 0 {
		goto A
	}
B:
	if uint32(l2) <= 1 {
		goto C
	}
	switch l2 - 3 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dQ = eW
F:
	if dQ != 0 {
		ar = v
		as = w
		goto n
	}
	aL = v
	aM = w
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 1651078259
	at = aL
	au = aM
	goto o
t:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	Fn20723(m, ax, ed)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
		aO = *(*int32)(unsafe.Add(a, uint32(l1)+156))
		ef = *(*int32)(unsafe.Add(a, uint32(aO)+4))
		*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ef & -2
		goto u
	}
a:
	m.StepsLeft = b
	return 0
y:
	aU = eo
	goto z
A:
	if c == 0 {
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if af == 0 {
		goto c
	}
	aV = af & 3
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(af) {
		goto G
	}
	a8 = aW
H:
	z = a8
	a9 = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ez + v
	ba = z + 4
	eA = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = eA + w
	bb = a9 + 1
	if bb&65535 != aV {
		z = z + 8
		a9 = bb
		goto I
	}
c:
	goto B
G:
	j = aW
	aX = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = er + v
	aY = 4
	aZ = j + aY
	es = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = es + w
	a0 = j + 8
	et = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = et + v
	a1 = j + 12
	eu = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eu + w
	a2 = j + 16
	ev = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ev + v
	a3 = j + 20
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ew + w
	a4 = j + 24
	ex = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ex + v
	a5 = j + 28
	ey = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ey + w
	a6 = j + 32
	a7 = aX + aY
	if a7&65535 != af&65532 {
		j = a6
		aX = a7
		goto J
	}
	if aV == 0 {
		goto c
	}
	a8 = a6
	goto H
b:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = ab
	dQ = ab
	goto F
C:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	if eB&64 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, eS, aw+-52)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ab = eU
	goto b
K:
	aA = m.G0
	g = aA + -64
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 0 {
		goto L
	}
	ag = 0
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc&1073733632 != 0 {
		aD = 98
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 14017
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	bd = 2
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bc << (uint(bd) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aB
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = be << (uint(bd) % 32)
	eD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = 0
	if bf <= aB {
		goto N
	}
	bg = bf
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = eD + bg
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = g
	if uint32(A) < uint32(ag) {
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	eQ = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, eO, aA+-48)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aD = eQ
q:
	m.G0 = g - -64
	ab = aD
	goto b
L:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ag = A + eC<<3
	goto M
N:
	bg = aB * (be - 1)
	goto O
P:
	B = A
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = 2
	*(*int32)(unsafe.Add(a, uint32(B))) = eE << (uint(bh) % 32)
	bi = B + 4
	eF = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = eF << (uint(bh) % 32)
	bj = B + 8
	if uint32(bj) < uint32(ag) {
		B = bj
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, eG, aA+-48)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	C = A
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = 4
	eL = base.I32_div_s(eK, aC)
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	bk = C + aC
	eM = *(*int32)(unsafe.Add(a, uint32(bk)))
	eN = base.I32_div_s(eM, aC)
	*(*int32)(unsafe.Add(a, uint32(bk))) = eN
	bl = C + 8
	if uint32(bl) < uint32(ag) {
		C = bl
		goto R
	}
	aD = eI
	goto q
E:
	f0 = m.G0
	x = f0 - 48
	m.G0 = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am * cy
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = base.I32_div_u_s(f1, cy)
	*(*int32)(unsafe.Add(a, uint32(d))) = f2
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	cz = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	Q = cz - f3
	R = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if c == cz {
		goto d
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if an == 0 {
		goto d
	}
	cA = an & 3
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(an) {
		goto S
	}
	cN = cB
T:
	S = cN
	cO = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = gc + Q
	cP = S + 4
	gd = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = gd + R
	cQ = cO + 1
	if cQ&65535 != cA {
		S = S + 8
		cO = cQ
		goto U
	}
d:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	cR = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, ge, x)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)+184))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if cR != 0 {
		aJ = cR
		y = cS
		aK = cT
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gh + am
	gi = *(*int32)(unsafe.Add(a, uint32(h)+192))
	T = cS - gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+188))
	U = gj - cT
	if c == 0 {
		goto e
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if ao == 0 {
		goto e
	}
	cU = ao & 3
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(ao) {
		goto V
	}
	c7 = cV
W:
	V = c7
	c8 = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = gt + T
	c9 = V + 4
	gu = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = gu + U
	da = c8 + 1
	if da&65535 != cU {
		V = V + 8
		c8 = da
		goto X
	}
e:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	db = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, gv, x)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dc = gy - am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(h)+192))
	de = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if db != 0 {
		aJ = db
		y = dd
		aK = de
		goto r
	}
	df = am << 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dc + df
	gz = *(*int32)(unsafe.Add(a, uint32(h)+200))
	W = dd - gz
	gA = *(*int32)(unsafe.Add(a, uint32(h)+196))
	X = gA - de
	if c == 0 {
		goto f
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if ap == 0 {
		goto f
	}
	dg = ap & 3
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(ap) {
		goto Y
	}
	dt = dh
Z:
	Y = dt
	du = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = gJ + W
	dv = Y + 4
	gK = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gK + X
	dw = du + 1
	if dw&65535 != dg {
		Y = Y + 8
		du = dw
		goto aa
	}
f:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	gN = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, gL, x)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gP - df
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+200))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aJ = gN
	y = gQ
	aK = gR
r:
	dx = 0
	Z = dx - aK
	if c == dx {
		goto g
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if aq == 0 {
		goto g
	}
	dy = aq & 3
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(aq) {
		goto ab
	}
	dL = dz
ac:
	aa = dL
	dM = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g0 + y
	dN = aa + 4
	g1 = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = g1 + Z
	dO = dM + 1
	if dO&65535 != dy {
		aa = aa + 8
		dM = dO
		goto ad
	}
g:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dP = 3
	g3 = base.I32_div_s(g2, dP)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g4 * dP
	m.G0 = x + 48
	ab = aJ
	goto b
D:
	ah = m.G0
	e = ah + -64
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 14018
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bm
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE
	bn = 3
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bn
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = base.I32_div_u_s(eX, bn)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = 0
	if bo <= aE {
		goto ae
	}
	bp = bo
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ + bp
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e
	aF = 0
	D = aF - e1
	E = aF - e0
	if c == aF {
		goto h
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if ai == 0 {
		goto h
	}
	bq = ai & 3
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(ai) {
		goto ag
	}
	bD = br
ah:
	F = bD
	bE = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = fa + D
	bF = F + 4
	fb = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = fb + E
	bG = bE + 1
	if bG&65535 != bq {
		F = F + 8
		bE = bG
		goto ai
	}
h:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	bH = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, fc, ah+-48)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if bH != 0 {
		goto aj
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ff + 1
	fg = *(*int32)(unsafe.Add(a, uint32(f)+180))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+188))
	G = fg - fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+184))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+192))
	H = fi - fj
	if c == 0 {
		goto i
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if aj == 0 {
		goto i
	}
	bI = aj & 3
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(aj) {
		goto ak
	}
	bV = bJ
al:
	I = bV
	bW = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = fs + G
	bX = I + 4
	ft = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ft + H
	bY = bW + 1
	if bY&65535 != bI {
		I = I + 8
		bW = bY
		goto am
	}
i:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	bZ = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, fu, ah+-48)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if bZ != 0 {
		goto an
	}
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fx + 1
	fy = *(*int32)(unsafe.Add(a, uint32(f)+188))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+196))
	J = fy - fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+192))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+200))
	K = fA - fB
	if c == 0 {
		goto j
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if ak == 0 {
		goto j
	}
	b0 = ak & 3
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(ak) {
		goto ao
	}
	cd = b1
ap:
	L = cd
	ce = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = fK + J
	cf = L + 4
	fL = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = fL + K
	cg = ce + 1
	if cg&65535 != b0 {
		L = L + 8
		ce = cg
		goto aq
	}
j:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, fM, ah+-48)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aG = f + 196
	aH = f + 200
	aI = fO
s:
	N = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = *(*int32)(unsafe.Add(a, uint32(aH)))
	if c == 0 {
		goto k
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if al == 0 {
		goto k
	}
	ch = al & 3
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(al) {
		goto ar
	}
	cu = ci
as:
	P = cu
	cv = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = fY + N
	cw = P + 4
	fZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = fZ + O
	cx = cv + 1
	if cx&65535 != ch {
		P = P + 8
		cv = cx
		goto at
	}
k:
	m.G0 = e - -64
	ab = aI
	goto b
ae:
	bp = aE * (bm - 1)
	goto af
ag:
	k = br
	bs = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e2 + D
	bt = 4
	bu = k + bt
	e3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = e3 + E
	bv = k + 8
	e4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = e4 + D
	bw = k + 12
	e5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = e5 + E
	bx = k + 16
	e6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = e6 + D
	by = k + 20
	e7 = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = e7 + E
	bz = k + 24
	e8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = e8 + D
	bA = k + 28
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = e9 + E
	bB = k + 32
	bC = bs + bt
	if bC&65535 != ai&65532 {
		k = bB
		bs = bC
		goto au
	}
	if bq == 0 {
		goto h
	}
	bD = bB
	goto ah
aj:
	aG = f + 180
	aH = f + 184
	aI = bH
	goto s
ak:
	l = bJ
	bK = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = fk + G
	bL = 4
	bM = l + bL
	fl = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = fl + H
	bN = l + 8
	fm = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = fm + G
	bO = l + 12
	fn = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = fn + H
	bP = l + 16
	fo = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = fo + G
	bQ = l + 20
	fp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fp + H
	bR = l + 24
	fq = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = fq + G
	bS = l + 28
	fr = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = fr + H
	bT = l + 32
	bU = bK + bL
	if bU&65535 != aj&65532 {
		l = bT
		bK = bU
		goto av
	}
	if bI == 0 {
		goto i
	}
	bV = bT
	goto al
an:
	aG = f + 188
	aH = f + 192
	aI = bZ
	goto s
ao:
	n = b1
	b2 = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = fC + J
	b3 = 4
	b4 = n + b3
	fD = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = fD + K
	b5 = n + 8
	fE = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = fE + J
	b6 = n + 12
	fF = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = fF + K
	b7 = n + 16
	fG = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fG + J
	b8 = n + 20
	fH = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = fH + K
	b9 = n + 24
	fI = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = fI + J
	ca = n + 28
	fJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = fJ + K
	cb = n + 32
	cc = b2 + b3
	if cc&65535 != ak&65532 {
		n = cb
		b2 = cc
		goto aw
	}
	if b0 == 0 {
		goto j
	}
	cd = cb
	goto ap
ar:
	o = ci
	cj = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fQ + N
	ck = 4
	cl = o + ck
	fR = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = fR + O
	cm = o + 8
	fS = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fS + N
	cn = o + 12
	fT = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fT + O
	co = o + 16
	fU = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fU + N
	cp = o + 20
	fV = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = fV + O
	cq = o + 24
	fW = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fW + N
	cr = o + 28
	fX = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = fX + O
	cs = o + 32
	ct = cj + ck
	if ct&65535 != al&65532 {
		o = cs
		cj = ct
		goto ax
	}
	if ch == 0 {
		goto k
	}
	cu = cs
	goto as
S:
	p = cB
	cC = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f4 + Q
	cD = 4
	cE = p + cD
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = f5 + R
	cF = p + 8
	f6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = f6 + Q
	cG = p + 12
	f7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = f7 + R
	cH = p + 16
	f8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = f8 + Q
	cI = p + 20
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = f9 + R
	cJ = p + 24
	ga = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ga + Q
	cK = p + 28
	gb = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = gb + R
	cL = p + 32
	cM = cC + cD
	if cM&65535 != an&65532 {
		p = cL
		cC = cM
		goto ay
	}
	if cA == 0 {
		goto d
	}
	cN = cL
	goto T
V:
	q = cV
	cW = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = gk + T
	cX = 4
	cY = q + cX
	gl = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = gl + U
	cZ = q + 8
	gm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gm + T
	c0 = q + 12
	gn = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gn + U
	c1 = q + 16
	gp = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = gp + T
	c2 = q + 20
	gq = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = gq + U
	c3 = q + 24
	gr = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = gr + T
	c4 = q + 28
	gs = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = gs + U
	c5 = q + 32
	c6 = cW + cX
	if c6&65535 != ao&65532 {
		q = c5
		cW = c6
		goto az
	}
	if cU == 0 {
		goto e
	}
	c7 = c5
	goto W
Y:
	r = dh
	di = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = gB + W
	dj = 4
	dk = r + dj
	gC = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = gC + X
	dl = r + 8
	gD = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = gD + W
	dm = r + 12
	gE = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = gE + X
	dn = r + 16
	gF = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = gF + W
	do = r + 20
	gG = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = gG + X
	dp = r + 24
	gH = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = gH + W
	dq = r + 28
	gI = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gI + X
	dr = r + 32
	ds = di + dj
	if ds&65535 != ap&65532 {
		r = dr
		di = ds
		goto aA
	}
	if dg == 0 {
		goto f
	}
	dt = dr
	goto Z
ab:
	s = dz
	dA = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = gS + y
	dB = 4
	dC = s + dB
	gT = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = gT + Z
	dD = s + 8
	gU = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gU + y
	dE = s + 12
	gV = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = gV + Z
	dF = s + 16
	gW = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = gW + y
	dG = s + 20
	gX = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = gX + Z
	dH = s + 24
	gY = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = gY + y
	dI = s + 28
	gZ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = gZ + Z
	dJ = s + 32
	dK = dA + dB
	if dK&65535 != aq&65532 {
		s = dJ
		dA = dK
		goto aB
	}
	if dy == 0 {
		goto g
	}
	dL = dJ
	goto ac
w:
	aN = 0
	ac = aN - at
	ad = aN - au
	if c == aN {
		goto l
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if av == 0 {
		goto l
	}
	dS = av & 3
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= uint32(av) {
		goto aC
	}
	d5 = dT
aD:
	ae = d5
	d6 = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi + ac
	d7 = ae + 4
	hj = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = hj + ad
	d8 = d6 + 1
	if d8&65535 != dS {
		ae = ae + 8
		d6 = d8
		goto aE
	}
l:
	goto x
aC:
	t = dT
	dU = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ha + ac
	dV = 4
	dW = t + dV
	hb = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = hb + ad
	dX = t + 8
	hc = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = hc + ac
	dY = t + 12
	hd = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = hd + ad
	dZ = t + 16
	he = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = he + ac
	d0 = t + 20
	hf = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = hf + ad
	d1 = t + 24
	hg = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = hg + ac
	d2 = t + 28
	hh = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = hh + ad
	d3 = t + 32
	d4 = dU + dV
	if d4&65535 != av&65532 {
		t = d3
		dU = d4
		goto aF
	}
	if dS == 0 {
		goto l
	}
	d5 = d3
	goto aD
}
func Fn21692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bE, fk, c, ae, C, bF, bG, bH, bI, bJ, af, bK, bL, bM, bN, bO int32
	var ag, bP, bQ, bR, ah, D, bS, bT, bU, E, t, bV, u, fl, ai, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, aj, o, f, F, b5, ak, b6, b7 int32
	var g, al, b8, b9, ca, am, fm, cb, G, H, an, cc, cd, ao, ap, I int32
	var aq, ce, ar, cf, cg, ch, ci, cj, ck, cl, as, cm, cn, at, au, av int32
	var co, aw, fn, cp, cq, ax, ay, cr, cs, ct, cu, J, az, cv, aA, aB int32
	var cw, cx, cy, cz, cA, cB, aC, cC, cD, cE, cF, aD, cG, aE, fo, cH int32
	var cI, aF, cJ, cK, cL, cM, cN, cO, K, aG, cP, aH, cQ, cR, cS, aI int32
	var L, cT, cU, cV, aJ, aK, fp, cW, cX, aL, fq, aM, cY, cZ, e, c0 int32
	var p, c1, fr, c2, c3, fs, c4, c5, n, ft, c6, fu, c7, fv, c8, fw int32
	var c9, fx, da, db, fy, fz, fA, dc, aN, N, aO, q, dd, de, aP, df int32
	var dg, dh, di, dj, aQ, dk, dl, dm, dn, do, aR, dp, dq, dr, aS, O int32
	var ds, fB, j, fC, dt, du, P, v, dv, w, fD, aT, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, r, dF, dG, dH, Q, k, aU, aV, aW, aX, aY int32
	var d, s, fE, dI, dJ, dK, dL, dM, R, aZ, dN, a0, dO, dP, dQ, dR int32
	var dS, dT, a1, dU, dV, a2, a3, dW, a4, fF, dX, dY, a5, a6, dZ, d0 int32
	var d1, d2, d3, d4, d5, a7, fG, d6, S, T, a8, d7, d8, a9, ba, U int32
	var bb, d9, bc, ea, eb, ec, ed, ee, ef, eg, bd, eh, ei, be, bf, bg int32
	var ej, bh, fH, ek, el, bi, bj, em, en, eo, ep, V, bk, eq, bl, bm int32
	var er, es, et, eu, ev, ew, bn, ex, ey, ez, eA, bo, eB, bp, fI, eC int32
	var eD, bq, eE, eF, W, X, eG, eH, Y, br, eI, bs, eJ, eK, eL, bt int32
	var Z, eM, eN, eO, bu, bv, fJ, eP, eQ, eR, fK, fL, bw, bx, aa, eS int32
	var eT, eU, eV, eW, fM, eX, eY, x, eZ, ab, e0, by, e1, fN, y, e2 int32
	var ac, e3, bz, e4, e5, fO, l, e6, z, bA, A, e7, ad, fP, B, bB int32
	var e8, e9, h, i, fa, fQ, fb, fR, fc, fS, fd, fT, fe, fU, ff, fV int32
	var fg, fW, fh, fX, bC, fi, fj, bD int32
	var fY, fZ, f0, f1, f2, f3 int64
	bE = 0
	fk = m.G0
	c = fk - 864
	m.G0 = c
	if l4 == 10 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = l3 - 1
	if N == 0 {
		goto h
	}
	aO = l4 * 20
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[73])))
	if uint32(q) < 256 {
		goto i
	}
	dd = 9
j:
	if uint32(q) < 16777216 {
		goto k
	}
	de = 25
l:
	if uint32(q) < 65536 {
		goto m
	}
	aP = de
n:
	df = c | 4
	dg = N & 7
	if dg != 0 {
		goto o
	}
	dr = l2
	aS = aN
	O = df
	ds = N
p:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(aP)%32)))+uint32(_consts[74]))))
	j = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[75])))
	fC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[76])))
	if 7 <= uint32(l3-2) {
		goto q
	}
	dC = aS
	dD = O
r:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC
	dE = c + 856
	if l3 < 2 {
		goto s
	}
	r = 33 - (fB + aP)
	dF = int32(uint32(l4) >> 16)
	dG = l4 & 65535
	dH = 0 - fC
	Q = c | 4
	k = l3
	aU = dE
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = k << 2
	aW = 4
	aX = c + aV + aW
	aY = aX - aW
	d = q << (uint(r) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(Q+aV-aW)))
	if r == 0 {
		goto u
	}
	if uint32(s) < uint32(q) {
		goto v
	}
	d6 = 0
	S = k
	T = s
	a8 = aY
w:
	d7 = 32 - r
	d8 = int32(uint32(T)>>(uint(d7)%32)) | d6
	if S <= 1 {
		goto x
	}
	a9 = int32(uint32(j) >> 16)
	ba = j & 65535
	U = d8
	bb = S<<2 + Q - 8
	d9 = T
	bc = a8
	ea = S - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = 16
	ec = int32(uint32(U) >> (uint(eb) % 32))
	ed = ec * a9
	ee = ec * ba
	ef = U & 65535
	eg = ef * ba
	bd = ee + ef*a9 + int32(uint32(eg)>>(uint(eb)%32))
	if uint32(bd) < uint32(ee) {
		goto z
	}
	eh = ed
A:
	ei = 16
	be = *(*int32)(unsafe.Add(a, uint32(bb)))
	bf = int32(int64(d9<<(uint(r)%32)) | int64(int32(uint32(be)>>(uint(d7)%32))))
	bg = bf + (eg&65535 | bd<<(uint(ei)%32))
	ej = U + (eh + int32(uint32(bd)>>(uint(ei)%32))) + base.B2i32(uint32(bg) < uint32(bf)) + 1
	bh = bf - d*ej
	fH = base.B2i32(uint32(bg) < uint32(bh))
	ek = ej - fH
	if uint32(bg) < uint32(bh) {
		goto B
	}
	el = 0
C:
	bi = el + bh
	if uint32(d) <= uint32(bi) {
		goto D
	}
	bj = bi
	em = ek
E:
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	en = 4
	eo = bc - en
	ep = ea - 1
	if 0 < ep {
		U = bj
		bb = bb - en
		d9 = be
		bc = eo
		ea = ep
		goto y
	}
	V = bj
	bk = a9
	eq = be
	bl = ba
	bm = eo
F:
	er = 16
	es = int32(uint32(V) >> (uint(er) % 32))
	et = es * bk
	eu = es * bl
	ev = V & 65535
	ew = ev * bl
	bn = eu + ev*bk + int32(uint32(ew)>>(uint(er)%32))
	if uint32(bn) < uint32(eu) {
		goto G
	}
	ex = et
H:
	ey = 16
	ez = ew&65535 | bn<<(uint(ey)%32)
	eA = eq << (uint(r) % 32)
	bo = int32(int64(ez) + int64(eA))
	eB = V + (ex + int32(uint32(bn)>>(uint(ey)%32))) + base.B2i32(uint32(bo) < uint32(ez)) + 1
	bp = eA - eB*d
	fI = base.B2i32(uint32(bo) < uint32(bp))
	eC = eB - fI
	if uint32(bo) < uint32(bp) {
		goto I
	}
	eD = 0
J:
	bq = eD + bp
	if uint32(d) <= uint32(bq) {
		goto K
	}
	eE = bq
	eF = eC
L:
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF
	W = eE
	X = bm - 4
b:
	eG = int32(uint32(j) >> 16)
	eH = j & 65535
	Y = W
	br = X
	eI = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 16
	eJ = int32(uint32(Y) >> (uint(bs) % 32))
	eK = eJ * eH
	eL = Y & 65535
	bt = eH * eL
	Z = eK + eL*eG + int32(uint32(bt)>>(uint(bs)%32))
	eM = eG * eJ
	if uint32(Z) < uint32(eK) {
		goto N
	}
	eN = eM
O:
	eO = Y + int32(uint32(Z)>>(uint(bs)%32)) + eN + 1
	bu = 0
	bv = eO * d
	fJ = base.B2i32(uint32(bt&65535|Z<<16) < uint32(bu-bv))
	*(*int32)(unsafe.Add(a, uint32(br))) = eO - fJ
	if uint32(bt&65535|Z<<16) < uint32(bu-bv) {
		goto P
	}
	eP = bu
Q:
	eQ = eI - 1
	if eQ != 0 {
		Y = eP - bv
		br = br - 4
		eI = eQ
		goto M
	}
	eR = aU + dH
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	fL = *(*int32)(unsafe.Add(a, uint32(c+k<<2)))
	bw = fK + 1
	bx = dH
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 16
	eS = int32(uint32(bw) >> (uint(aa) % 32))
	eT = 65535
	eU = bw & eT
	eV = eU * dG
	eW = eS*dG + eU*dF + int32(uint32(eV)>>(uint(aa)%32))
	fM = int32(uint32(eW)>>(uint(aa)%32)) + eS*dF
	*(*uint8)(unsafe.Add(a, uint32(bx+aU))) = uint8(fM)
	eX = bx + 1
	if eX != 0 {
		bw = eV&eT | eW<<(uint(aa)%32)
		bx = eX
		goto R
	}
	eY = k - base.B2i32(fL == 0)
	if 1 < uint32(eY) {
		k = eY
		aU = eR
		goto t
	}
	x = eR
c:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eZ == 0 {
		l = x
		goto d
	}
	ab = eZ
	e0 = x
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = e0 - 1
	e1 = base.I32_div_u_s(ab, l4)
	fN = ab - e1*l4
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(fN)
	if uint32(l4) <= uint32(ab) {
		ab = e1
		e0 = by
		goto S
	}
	l = by
d:
	e6 = c + 144 - l
	z = e6 + 712
	if uint32(z) < uint32(l1) {
		goto T
	}
	A = l0
U:
	if z == 0 {
		bD = A
		goto e
	}
	e7 = z & 7
	if e7 != 0 {
		goto V
	}
	bB = A
	e8 = l
	e9 = z
W:
	if uint32(e6+711) < 7 {
		bD = bB
		goto e
	}
	h = bB
	i = e8
	fa = e9
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fQ)
	fb = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(i+fb))))
	*(*uint8)(unsafe.Add(a, uint32(h+fb))) = uint8(fR)
	fc = 2
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(i+fc))))
	*(*uint8)(unsafe.Add(a, uint32(h+fc))) = uint8(fS)
	fd = 3
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(i+fd))))
	*(*uint8)(unsafe.Add(a, uint32(h+fd))) = uint8(fT)
	fe = 4
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(i+fe))))
	*(*uint8)(unsafe.Add(a, uint32(h+fe))) = uint8(fU)
	ff = 5
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(i+ff))))
	*(*uint8)(unsafe.Add(a, uint32(h+ff))) = uint8(fV)
	fg = 6
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(i+fg))))
	*(*uint8)(unsafe.Add(a, uint32(h+fg))) = uint8(fW)
	fh = 7
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i+fh))))
	*(*uint8)(unsafe.Add(a, uint32(h+fh))) = uint8(fX)
	bC = 8
	fi = h + bC
	fj = fa - bC
	if fj != 0 {
		h = fi
		i = i + bC
		fa = fj
		goto X
	}
	bD = fi
e:
	m.G0 = c + 864
	m.StepsLeft = b
	return bD
a:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e2 == 0 {
		l = y
		goto d
	}
	ac = e2
	e3 = y
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = e3 - 1
	e4 = 10
	e5 = base.I32_div_u_s(ac, e4)
	fO = e5*246 + ac
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(fO)
	if base.B2i32(uint32(ac) < uint32(e4)) == 0 {
		ac = e5
		e3 = bz
		goto Y
	}
	l = bz
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	x = c + 856
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	y = c + 856
	goto a
f:
	if l3 == 0 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = l3 - 1
	if C == 0 {
		goto Z
	}
	bF = c | 4
	bG = C & 7
	if bG != 0 {
		goto ab
	}
	bR = l2
	ah = ae
	D = bF
	bS = C
ac:
	if 7 <= uint32(l3-2) {
		goto ad
	}
	b2 = ah
	b3 = D
ae:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2
	b4 = c + 856
	if l3 < 2 {
		y = b4
		goto a
	}
	aj = c | 4
	o = l3
	f = b4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 2
	b5 = o << (uint(F) % 32)
	ak = 4
	b6 = c + b5 + ak
	b7 = b6 - ak
	g = -294967296
	al = *(*int32)(unsafe.Add(a, uint32(aj+b5-ak)))
	if uint32(al) < 1000000000 {
		goto ag
	}
	cb = 0
	G = o
	H = al
	an = b7
ah:
	cc = 30
	cd = int32(uint32(H)>>(uint(cc)%32)) | cb
	if G <= 1 {
		goto ai
	}
	ao = 4832
	ap = 48770
	I = cd
	aq = G<<2 + aj - 8
	ce = H
	ar = an
	cf = G - 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 16
	ch = int32(uint32(I) >> (uint(cg) % 32))
	ci = ch * ao
	cj = ch * ap
	ck = I & 65535
	cl = ck * ap
	as = cj + ck*ao + int32(uint32(cl)>>(uint(cg)%32))
	if uint32(as) < uint32(cj) {
		goto ak
	}
	cm = ci
al:
	cn = 16
	at = *(*int32)(unsafe.Add(a, uint32(aq)))
	au = ce<<(uint(F)%32) | int32(uint32(at)>>(uint(cc)%32))
	av = au + (cl&65535 | as<<(uint(cn)%32))
	co = I + (cm + int32(uint32(as)>>(uint(cn)%32))) + base.B2i32(uint32(av) < uint32(au)) + 1
	aw = au - g*co
	fn = base.B2i32(uint32(av) < uint32(aw))
	cp = co - fn
	if uint32(av) < uint32(aw) {
		goto am
	}
	cq = 0
an:
	ax = cq + aw
	if uint32(g) <= uint32(ax) {
		goto ao
	}
	ay = ax
	cr = cp
ap:
	*(*int32)(unsafe.Add(a, uint32(ar))) = cr
	cs = 4
	ct = ar - cs
	cu = cf - 1
	if 0 < cu {
		I = ay
		aq = aq - cs
		ce = at
		ar = ct
		cf = cu
		goto aj
	}
	J = ay
	az = ao
	cv = at
	aA = ap
	aB = ct
aq:
	cw = 16
	cx = int32(uint32(J) >> (uint(cw) % 32))
	cy = cx * az
	cz = cx * aA
	cA = J & 65535
	cB = cA * aA
	aC = cz + cA*az + int32(uint32(cB)>>(uint(cw)%32))
	if uint32(aC) < uint32(cz) {
		goto ar
	}
	cC = cy
as:
	cD = 16
	cE = cB&65535 | aC<<(uint(cD)%32)
	cF = cv << (uint(F) % 32)
	aD = cE + cF
	cG = J + (cC + int32(uint32(aC)>>(uint(cD)%32))) + base.B2i32(uint32(aD) < uint32(cE)) + 1
	aE = cF - cG*g
	fo = base.B2i32(uint32(aD) < uint32(aE))
	cH = cG - fo
	if uint32(aD) < uint32(aE) {
		goto at
	}
	cI = 0
au:
	aF = cI + aE
	if uint32(g) <= uint32(aF) {
		goto av
	}
	cJ = aF
	cK = cH
aw:
	*(*int32)(unsafe.Add(a, uint32(aB))) = cK
	cL = cJ
	cM = aB - 4
ax:
	cN = 4832
	cO = 48770
	K = cL
	aG = cM
	cP = 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 16
	cQ = int32(uint32(K) >> (uint(aH) % 32))
	cR = cQ * cO
	cS = K & 65535
	aI = cO * cS
	L = cR + cS*cN + int32(uint32(aI)>>(uint(aH)%32))
	cT = cN * cQ
	if uint32(L) < uint32(cR) {
		goto az
	}
	cU = cT
aA:
	cV = K + int32(uint32(L)>>(uint(aH)%32)) + cU + 1
	aJ = 0
	aK = cV * g
	fp = base.B2i32(uint32(aI&65535|L<<16) < uint32(aJ-aK))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV - fp
	if uint32(aI&65535|L<<16) < uint32(aJ-aK) {
		goto aB
	}
	cW = aJ
aC:
	cX = cP - 1
	if cX != 0 {
		K = cW - aK
		aG = aG - 4
		cP = cX
		goto ay
	}
	aL = f - 9
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = 1
	cY = fq + aM
	cZ = 65535
	e = 10
	c0 = cY & cZ * e
	p = 16
	c1 = int32(uint32(c0)>>(uint(p)%32)) + int32(uint32(cY)>>(uint(p)%32))*e
	fr = int32(uint32(c1) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(fr)
	c2 = c0 & 65534 * e
	c3 = c1&cZ*e + int32(uint32(c2)>>(uint(p)%32))
	fs = int32(uint32(c3) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-8))) = uint8(fs)
	c4 = 4
	c5 = int32(uint32(c2&65532|c3<<(uint(p)%32)+15)>>(uint(c4)%32)) * e
	n = 28
	ft = int32(uint32(c5) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-7))) = uint8(ft)
	c6 = c5 & 268435454 * e
	fu = int32(uint32(c6) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-6))) = uint8(fu)
	c7 = c6 & 268435452 * e
	fv = int32(uint32(c7) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-5))) = uint8(fv)
	c8 = c7 & 268435448 * e
	fw = int32(uint32(c8) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-c4))) = uint8(fw)
	c9 = c8 & 268435440 * e
	fx = int32(uint32(c9) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-3))) = uint8(fx)
	da = 2
	db = c9 & 268435424 * e
	fy = int32(uint32(db) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-da))) = uint8(fy)
	fz = int32(uint32(db&268435392*e) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f-aM))) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(c+o<<(uint(da)%32))))
	dc = o - base.B2i32(fA == 0)
	if uint32(aM) < uint32(dc) {
		o = dc
		f = aL
		goto af
	}
	y = aL
	goto a
aa:
	y = c + 856
	goto a
ab:
	bH = l2
	bI = bG
	bJ = ae
	af = bF
	bK = C
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ
	bL = 1
	bM = bK - bL
	bN = 4
	bO = af + bN
	ag = bH + bN
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	bQ = bI - bL
	if bQ != 0 {
		bH = ag
		bI = bQ
		bJ = bP
		af = bO
		bK = bM
		goto aD
	}
	bR = ag
	ah = bP
	D = bO
	bS = bM
	goto ac
ad:
	bT = ah
	bU = bS
	E = bE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = D + E
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	bV = 4
	u = bR + E
	fl = *(*int32)(unsafe.Add(a, uint32(u+bV)))
	*(*int32)(unsafe.Add(a, uint32(t+bV))) = fl
	ai = 8
	fY = *(*int64)(unsafe.Add(a, uint32(u+ai)))
	*(*int64)(unsafe.Add(a, uint32(t+ai))) = fY
	bW = 16
	fZ = *(*int64)(unsafe.Add(a, uint32(u+bW)))
	*(*int64)(unsafe.Add(a, uint32(t+bW))) = fZ
	bX = 24
	f0 = *(*int64)(unsafe.Add(a, uint32(u+bX)))
	*(*int64)(unsafe.Add(a, uint32(t+bX))) = f0
	bY = 32
	bZ = E + bY
	b0 = *(*int32)(unsafe.Add(a, uint32(u+bY)))
	b1 = bU - ai
	if b1 != 0 {
		bT = b0
		bU = b1
		E = bZ
		goto aE
	}
	b2 = b0
	b3 = D + bZ
	goto ae
ag:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	b9 = b6 - 8
	ca = al << (uint(F) % 32)
	am = o - 1
	if am == b8 {
		cL = ca
		cM = b9
		goto ax
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aj+am<<2-4)))
	cb = ca
	G = am
	H = fm
	an = b9
	goto ah
ai:
	J = cd
	az = 4832
	cv = H
	aA = 48770
	aB = an
	goto aq
ak:
	cm = ci + 65536
	goto al
am:
	cq = g
	goto an
ao:
	ay = ax - g
	cr = cp + 1
	goto ap
ar:
	cC = cy + 65536
	goto as
at:
	cI = g
	goto au
av:
	cJ = aF - g
	cK = cH + 1
	goto aw
az:
	cU = cT + 65536
	goto aA
aB:
	cW = g
	goto aC
g:
	x = c + 856
	goto c
i:
	dd = 1
	goto j
k:
	de = 17
	goto l
m:
	aP = dd
	goto n
o:
	dh = l2
	di = dg
	dj = aN
	aQ = df
	dk = N
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dj
	dl = 1
	dm = dk - dl
	dn = 4
	do = aQ + dn
	aR = dh + dn
	dp = *(*int32)(unsafe.Add(a, uint32(aR)))
	dq = di - dl
	if dq != 0 {
		dh = aR
		di = dq
		dj = dp
		aQ = do
		dk = dm
		goto aF
	}
	dr = aR
	aS = dp
	O = do
	ds = dm
	goto p
q:
	dt = aS
	du = ds
	P = bE
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = O + P
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	dv = 4
	w = dr + P
	fD = *(*int32)(unsafe.Add(a, uint32(w+dv)))
	*(*int32)(unsafe.Add(a, uint32(v+dv))) = fD
	aT = 8
	f1 = *(*int64)(unsafe.Add(a, uint32(w+aT)))
	*(*int64)(unsafe.Add(a, uint32(v+aT))) = f1
	dw = 16
	f2 = *(*int64)(unsafe.Add(a, uint32(w+dw)))
	*(*int64)(unsafe.Add(a, uint32(v+dw))) = f2
	dx = 24
	f3 = *(*int64)(unsafe.Add(a, uint32(w+dx)))
	*(*int64)(unsafe.Add(a, uint32(v+dx))) = f3
	dy = 32
	dz = P + dy
	dA = *(*int32)(unsafe.Add(a, uint32(w+dy)))
	dB = du - aT
	if dB != 0 {
		dt = dA
		du = dB
		P = dz
		goto aG
	}
	dC = dA
	dD = O + dz
	goto r
s:
	x = dE
	goto c
u:
	fE = base.B2i32(uint32(d) <= uint32(s))
	*(*int32)(unsafe.Add(a, uint32(aY))) = fE
	dI = aX - 8
	if uint32(d) <= uint32(s) {
		goto aH
	}
	dJ = 0
aI:
	dK = s - dJ
	if k < 2 {
		W = dK
		X = dI
		goto b
	}
	dL = int32(uint32(j) >> 16)
	dM = j & 65535
	R = dK
	aZ = Q + aV - 8
	dN = k - 1
	a0 = dI
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 16
	dP = int32(uint32(R) >> (uint(dO) % 32))
	dQ = dP * dL
	dR = dP * dM
	dS = R & 65535
	dT = dS * dM
	a1 = dR + dS*dL + int32(uint32(dT)>>(uint(dO)%32))
	if uint32(a1) < uint32(dR) {
		goto aK
	}
	dU = dQ
aL:
	dV = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a3 = a2 + (dT&65535 | a1<<(uint(dV)%32))
	dW = R + (dU + int32(uint32(a1)>>(uint(dV)%32))) + base.B2i32(uint32(a3) < uint32(a2)) + 1
	a4 = a2 - dW*d
	fF = base.B2i32(uint32(a3) < uint32(a4))
	dX = dW - fF
	if uint32(a3) < uint32(a4) {
		goto aM
	}
	dY = 0
aN:
	a5 = dY + a4
	if uint32(d) <= uint32(a5) {
		goto aO
	}
	a6 = a5
	dZ = dX
aP:
	*(*int32)(unsafe.Add(a, uint32(a0))) = dZ
	d0 = 4
	d1 = a0 - d0
	d2 = dN - 1
	if 0 < d2 {
		R = a6
		aZ = aZ - d0
		dN = d2
		a0 = d1
		goto aJ
	}
	W = a6
	X = d1
	goto b
aH:
	dJ = d
	goto aI
aK:
	dU = dQ + 65536
	goto aL
aM:
	dY = d
	goto aN
aO:
	a6 = a5 - d
	dZ = dX + 1
	goto aP
v:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = d3
	d4 = aX - 8
	d5 = s << (uint(r) % 32)
	a7 = k - 1
	if a7 == d3 {
		W = d5
		X = d4
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Q+a7<<2-4)))
	d6 = d5
	S = a7
	T = fG
	a8 = d4
	goto w
x:
	V = d8
	bk = int32(uint32(j) >> 16)
	eq = T
	bl = j & 65535
	bm = a8
	goto F
z:
	eh = ed + 65536
	goto A
B:
	el = d
	goto C
D:
	bj = bi - d
	em = ek + 1
	goto E
G:
	ex = et + 65536
	goto H
I:
	eD = d
	goto J
K:
	eE = bq - d
	eF = eC + 1
	goto L
N:
	eN = eM + 65536
	goto O
P:
	eP = d
	goto Q
T:
	bA = l1 + l - c - 856
	if bA != 0 {
		goto aQ
	}
aR:
	A = l0 + bA
	goto U
aQ:
	base.MemoryFill(m, l0, int32(0), bA)
	goto aR
V:
	ad = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ad+l))))
	*(*uint8)(unsafe.Add(a, uint32(A+ad))) = uint8(fP)
	B = ad + 1
	if e7 != B {
		ad = B
		goto aS
	}
	bB = A + B
	e8 = B + l
	e9 = z - B
	goto W
}
func Fn21703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, bd, f, eJ, Z, be, w, bf, g, bg, aa, bh, ab, bi, bj, bk int32
	var bl, bm, ac, eK, c, eL, eM, bn, ad, ae, af, bo, ag, bp, bq, br int32
	var bs, F, bt, bu, ah, bv, bw, bx, by, bz, eN, bA, G, H, I, bB int32
	var ai, bC, bD, bE, aj, bF, bG, bH, bI, bJ, ak, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, eO, eP, h, x, eQ, al, J, bS, am, bT, bU, bV, bW int32
	var bX, an, bY, bZ, b0, b1, b2, b3, ao, b4, ap, b5, k, l, b6, b7 int32
	var b8, b9, aq, ca, cb, cc, cd, ce, cf, cg, ch, ar, as, ci, cj, at int32
	var ck, y, cl, cm, eR, au, av, eS, cn, co, cp, eT, eU, cq, aw, ax int32
	var cr, cs, ay, ct, cu, n, az, cv, K, cw, aA, aB, cx, eV, cy, cz int32
	var cA, cB, cC, cD, cE, o, p, cF, eW, L, aC, eX, cG, eY, cH, eZ int32
	var cI, cJ, e0, cK, aD, aE, e1, cL, cM, aF, e2, e3, q, aG, cN, z int32
	var e4, e, cO, r, cP, s, cQ, aH, aI, cR, cS, cT, cU, cV, cW, cX int32
	var cY, A, cZ, aJ, c0, aK, aL, c1, c2, c3, c4, c5, c6, c7, c8, aM int32
	var aN, c9, da, db, dc, dd, de, aO, aP, df, aQ, dg, dh, aR, aS, B int32
	var di, N, O, e5, e6, dj, dk, dl, aT, aU, dm, aV, dn, do, dp, dq int32
	var P, dr, ds, aW, dt, du, dv, dw, dx, dy, d, e7, e8, dz, i, dA int32
	var Q, R, S, dB, aX, dC, dD, dE, aY, dF, dG, dH, dI, aZ, a0, dJ int32
	var dK, dL, dM, dN, dO, dP, a1, dQ, dR, dS, dT, T, a2, a3, dU, U int32
	var e9, dV, dW, dX, dY, dZ, j, fa, V, d0, d1, fb, d2, fc, d3, fd int32
	var d4, W, t, d5, d6, C, X, d7, a4, a5, d8, fe, d9, ea, eb, ec int32
	var ed, ee, ef, u, v, eg, ff, Y, a6, fg, eh, fh, ei, fi, ej, ek int32
	var fj, el, em, en, eo, a7, a8, ep, a9, eq, er, ba, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, fk, eE, D, fl, eF, bb, fm, fn int32
	var bc, eG, eH, eI int32
	if l2 == 2 {
		goto j
	}
	q = 1
	aG = base.I32_div_u_s(l5-q, l2)
	cN = int32(uint32(aG) >> 5)
	z = cN + q
	e4 = m.G0
	e = e4 - 144
	m.G0 = e
	cO = int32(uint32(l2) >> (uint(q) % 32))
	r = cO + q
	*(*int32)(unsafe.Add(b, uint32(e)+140)) = r
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(cO&127)+uint32(_consts[77]))))
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	cQ = (s<<(uint(q)%32)^s<<2)&(r<<3)&8 ^ s
	aH = cQ
	aI = r & 63
	cR = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = aH * aH
	cT = 1
	if aI&cT != 0 {
		goto l
	}
	cU = cT
m:
	cV = cU * cR
	cW = int32(uint32(aI) >> 1)
	if cW != 0 {
		aH = cS
		aI = cW
		cR = cV
		goto k
	}
	cX = 2
	cY = (cX - l2*cP) * cP
	A = cY * (cX - cY*l2)
	cZ = 1
	aJ = r << (uint(cZ) % 32)
	c0 = A * (cQ*aJ - cV*s)
	aK = c0
	aL = r & 16383
	c1 = cZ
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c2 = aK * aK
	c3 = 1
	if aL&c3 != 0 {
		goto o
	}
	c4 = c3
p:
	c5 = c4 * c1
	c6 = int32(uint32(aL) >> 1)
	if c6 != 0 {
		aK = c2
		aL = c6
		c1 = c5
		goto n
	}
	c7 = (c0*aJ - c5*s) * A
	c8 = 1
	aM = c7
	aN = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c9 = aM * aM
	da = 1
	if aN&da != 0 {
		goto r
	}
	db = da
s:
	dc = db * c8
	dd = int32(uint32(aN) >> 1)
	if dd != 0 {
		c8 = dc
		aM = c9
		aN = dd
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = (c7*aJ - dc*s) * A
	de = 0
	switch z - 1 {
	case 0:
		goto t
	case 1:
		aR = de
		goto u
	default:
	}
	aO = z
	aP = e
	df = de
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(aP))) = aO
	aQ = 1
	dg = df + aQ
	dh = (aO + aQ) >> (uint(aQ) % 32)
	if dh != 2 {
		aO = dh
		aP = aP + 4
		df = dg
		goto v
	}
	aR = dg
u:
	aS = 2
	B = l6 + z<<(uint(aS)%32)
	di = 1
	*(*int32)(unsafe.Add(b, uint32(e+aR<<(uint(aS)%32)))) = aS
	N = aR
	O = di
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn21681(m, l6, l0, O)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(b, uint32(e)+140))
	dj = e6 << 1
	dk = int32(uint32(dj) >> 16)
	dl = dj & 65535
	aT = B
	aU = l0
	dm = O
	aV = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dn = *(*int32)(unsafe.Add(b, uint32(aU)))
	do = 65535
	dp = dn & do
	dq = dp * dl
	P = 16
	dr = int32(uint32(dn) >> (uint(P) % 32))
	ds = dr * dl
	aW = ds + dp*dk + int32(uint32(dq)>>(uint(P)%32))
	dt = dq&do + aV + aW<<(uint(P)%32)
	*(*int32)(unsafe.Add(b, uint32(aT))) = dt
	du = dr * dk
	if uint32(aW) < uint32(ds) {
		goto y
	}
	dv = du
z:
	dw = int32(uint32(aW)>>(uint(P)%32)) + dv + base.B2i32(uint32(dt) < uint32(aV))
	dx = 4
	dy = dm - 1
	if dy != 0 {
		aT = aT + dx
		aU = aU + dx
		dm = dy
		aV = dw
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(B+O<<2))) = dw
	d = *(*int32)(unsafe.Add(b, uint32(e+N<<2)))
	m.StepsLeft = a - 1
	Fn21815(m, l0, l6, e+140, 1, d, B+(z<<(uint(di)%32)+6)&-4)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21737(m, l6, l3, l0, d)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dz = 1
	i = (d + 3) >> (uint(dz) % 32)
	dA = 0
	if i != dz {
		goto A
	}
	dN = l6
	dO = B
	dP = l6
	a1 = dA
B:
	dQ = *(*int32)(unsafe.Add(b, uint32(dO)))
	dR = *(*int32)(unsafe.Add(b, uint32(dP)))
	dS = dQ - dR
	*(*int32)(unsafe.Add(b, uint32(dN))) = dS - a1
	dT = base.B2i32(uint32(dQ) < uint32(dR)) | base.B2i32(uint32(dS) < uint32(a1))
C:
	if d <= i {
		goto b
	}
	T = d - i
	a2 = l6 + i<<2
	if dT != 0 {
		goto D
	}
	W = T
	t = a2
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(t)))
	if d5 == 0 {
		goto F
	}
	d6 = 0
	*(*int32)(unsafe.Add(b, uint32(t))) = d6 - d5
	C = W - 1
	if C == d6 {
		goto b
	}
	X = t + 4
	d7 = C & 3
	if d7 != 0 {
		goto G
	}
	ed = X
	ee = X
	ef = C
H:
	if 3 <= uint32(C-1) {
		goto I
	}
b:
	fj = *(*int32)(unsafe.Add(b, uint32(l6)))
	el = A * fj
	*(*int32)(unsafe.Add(b, uint32(l0))) = el
	if 2 <= d {
		goto J
	}
K:
	if 0 < N {
		N = N - 1
		O = d
		goto w
	}
t:
	m.G0 = e + 144
	eC = 31
	if aG&eC != eC {
		goto L
	}
M:
	D = z
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fl = *(*int32)(unsafe.Add(b, uint32(l0+D<<2-4)))
	if fl != 0 {
		bb = D
		goto O
	}
	eF = 1
	if eF < D {
		D = D - eF
		goto N
	}
	bb = 0
O:
	m.StepsLeft = a - 1
	fm = Fn21704(m, l1, l4, l0, bb, l2, l5, l6)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		bc = bb
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a
	return 0
f:
	eH = eG << 2
	if eH == 0 {
		goto e
	}
	eI = 0
	base.MemoryFill(m, l0, eI, eH)
	m.StepsLeft = a
	return eI
d:
	if bc != 0 {
		eG = bc
		goto f
	}
	goto e
j:
	E = 1
	bd = l5 + E
	f = int32(uint32(bd) >> 6)
	eJ = m.G0
	Z = eJ - 144
	m.G0 = Z
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	be = *(*int32)(unsafe.Add(b, uint32(l3)))
	w = int32(uint32(bd) >> (uint(E) % 32))
	if w == E {
		goto P
	}
	if be&7 != 1 {
		at = 0
		goto g
	}
	if w == 2 {
		goto h
	}
	bf = 4
	g = l6 + int32(uint32(w)>>3)&536870908 + bf
	bg = 1
	aa = w
	bh = Z - bf
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = bh + 4
	*(*int32)(unsafe.Add(b, uint32(ab))) = aa
	bi = 1
	bj = bg + bi
	bk = 2
	bl = int32(uint32(aa+bk) >> (uint(bi) % 32))
	if bl != bk {
		bg = bj
		aa = bl
		bh = ab
		goto Q
	}
	bm = bj
	ac = ab
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eK = *(*int32)(unsafe.Add(b, uint32(ac)))
	c = int32(uint32(eK)>>5) + 1
	m.StepsLeft = a - 1
	Fn21809(m, l6, l0, c)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21737(m, g, l0, l6, c)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bn = 3
	ad = 0
	ae = l6
	af = l0
	bo = c
	ag = ad
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = *(*int32)(unsafe.Add(b, uint32(af)))
	bq = 65535
	br = bp & bq
	bs = br * bn
	F = 16
	bt = int32(uint32(bp) >> (uint(F) % 32))
	bu = bt * bn
	ah = bu + br*ad + int32(uint32(bs)>>(uint(F)%32))
	bv = bs&bq + ag + ah<<(uint(F)%32)
	*(*int32)(unsafe.Add(b, uint32(ae))) = bv
	bw = bt * ad
	if uint32(ah) < uint32(bu) {
		goto T
	}
	bx = bw
U:
	by = 4
	bz = bo - 1
	if bz != 0 {
		ae = ae + by
		af = af + by
		bo = bz
		ag = int32(uint32(ah)>>(uint(F)%32)) + bx + base.B2i32(uint32(bv) < uint32(ag))
		goto S
	}
	m.StepsLeft = a - 1
	Fn21737(m, l0, l3, g, c)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bA = 0
	if c != 1 {
		goto V
	}
	bO = g
	bP = l6
	bQ = l0
	bR = bA
W:
	eO = *(*int32)(unsafe.Add(b, uint32(bP)))
	eP = *(*int32)(unsafe.Add(b, uint32(bQ)))
	*(*int32)(unsafe.Add(b, uint32(bO))) = eO - eP - bR
X:
	h = 1
	x = 31
	eQ = *(*int32)(unsafe.Add(b, uint32(g)))
	al = int32(uint32(eQ) >> (uint(h) % 32))
	J = c - h
	if J == 0 {
		ar = l0
		as = al
		goto i
	}
	bS = J & 3
	if bS != 0 {
		goto Y
	}
	ao = l0
	b4 = g
	ap = al
	b5 = J
Z:
	if uint32(c-2) < 3 {
		ar = ao
		as = ap
		goto i
	}
	k = ao
	l = b4 + 16
	b6 = ap
	b7 = b5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = 12
	b9 = *(*int32)(unsafe.Add(b, uint32(l-b8)))
	*(*int32)(unsafe.Add(b, uint32(k))) = b9<<(uint(x)%32) + b6
	aq = 4
	ca = 8
	cb = *(*int32)(unsafe.Add(b, uint32(l-ca)))
	*(*int32)(unsafe.Add(b, uint32(k+aq))) = cb<<(uint(x)%32) | int32(uint32(b9)>>(uint(h)%32))
	cc = *(*int32)(unsafe.Add(b, uint32(l-aq)))
	*(*int32)(unsafe.Add(b, uint32(k+ca))) = cc<<(uint(x)%32) | int32(uint32(cb)>>(uint(h)%32))
	cd = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(k+b8))) = cd<<(uint(x)%32) | int32(uint32(cc)>>(uint(h)%32))
	ce = 16
	cf = k + ce
	cg = int32(uint32(cd) >> (uint(h) % 32))
	ch = b7 - aq
	if ch != 0 {
		k = cf
		l = l + ce
		b6 = cg
		b7 = ch
		goto aa
	}
	ar = cf
	as = cg
i:
	*(*int32)(unsafe.Add(b, uint32(ar))) = as
	ci = 1
	cj = bm - ci
	if ci < cj {
		bm = cj
		ac = ac - 4
		goto R
	}
h:
	at = 1
g:
	m.G0 = Z + 144
	if at == 0 {
		goto ab
	}
	ck = 2
	y = l0 + f<<(uint(ck)%32)
	cl = -1
	cm = int32(int64(cl<<(uint(w)%32)) ^ int64(cl))
	eR = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(y))) = cm & eR
	au = f + ck
	av = y
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eS = *(*int32)(unsafe.Add(b, uint32(av)))
	if eS != 0 {
		goto ad
	}
	cn = 1
	co = au - cn
	if cn < co {
		au = co
		av = av - 4
		goto ac
	}
	cp = 0
ae:
	m.StepsLeft = a - 1
	eT = Fn21704(m, l1, l4, l0, cp, 2, l5, l6)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto af
	}
	cq = *(*int32)(unsafe.Add(b, uint32(l0)))
	if cq == 0 {
		goto ag
	}
	cu = cq
	n = f
	az = l0
ah:
	cv = 0
	*(*int32)(unsafe.Add(b, uint32(az))) = cv - cu
	if n == cv {
		goto c
	}
	K = az + 4
	cw = n & 3
	if cw != 0 {
		goto ai
	}
	cC = K
	cD = K
	cE = n
aj:
	if 3 <= uint32(n-1) {
		goto ak
	}
c:
	e0 = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(y))) = e0 & cm
	cK = 2
	aD = f + cK
	aE = l0 + f<<(uint(cK)%32)
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(aE)))
	if e1 != 0 {
		goto am
	}
	cL = 1
	cM = aD - cL
	if cL < cM {
		aD = cM
		aE = aE - 4
		goto al
	}
	aF = 0
an:
	m.StepsLeft = a - 1
	e2 = Fn21704(m, l1, l4, l0, aF, 2, l5, l6)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		bc = aF
		goto d
	}
	m.StepsLeft = a
	return 1
P:
	if be&3 == 1 {
		goto h
	}
	at = 0
	goto g
a:
	m.StepsLeft = a
	return 0
T:
	bx = bw + 65536
	goto U
V:
	G = g
	H = l6
	I = l0
	bB = c & -2
	ai = bA
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = *(*int32)(unsafe.Add(b, uint32(H)))
	bD = *(*int32)(unsafe.Add(b, uint32(I)))
	bE = bC - bD
	*(*int32)(unsafe.Add(b, uint32(G))) = bE - ai
	aj = 4
	bF = *(*int32)(unsafe.Add(b, uint32(H+aj)))
	bG = *(*int32)(unsafe.Add(b, uint32(I+aj)))
	bH = bF - bG
	bI = base.B2i32(uint32(bC) < uint32(bD)) | base.B2i32(uint32(bE) < uint32(ai))
	*(*int32)(unsafe.Add(b, uint32(G+aj))) = bH - bI
	bJ = base.B2i32(uint32(bF) < uint32(bG)) | base.B2i32(uint32(bH) < uint32(bI))
	ak = 8
	bK = G + ak
	bL = I + ak
	bM = H + ak
	bN = bB - 2
	if bN != 0 {
		G = bK
		H = bM
		I = bL
		bB = bN
		ai = bJ
		goto ao
	}
	if c&1 == 0 {
		goto X
	}
	bO = bK
	bP = bM
	bQ = bL
	bR = bJ
	goto W
Y:
	am = l0
	bT = g
	bU = bS
	bV = al
	bW = J
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = 4
	an = bT + bX
	bY = *(*int32)(unsafe.Add(b, uint32(an)))
	*(*int32)(unsafe.Add(b, uint32(am))) = bV + bY<<(uint(x)%32)
	bZ = 1
	b0 = bW - bZ
	b1 = am + bX
	b2 = int32(uint32(bY) >> (uint(h) % 32))
	b3 = bU - bZ
	if b3 != 0 {
		am = b1
		bT = an
		bU = b3
		bV = b2
		bW = b0
		goto ap
	}
	ao = b1
	b4 = an
	ap = b2
	b5 = b0
	goto Z
ab:
	eG = f + 1
	goto f
ad:
	cp = au - 1
	goto ae
af:
	m.StepsLeft = a
	return 1
ag:
	aw = f
	ax = l0
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = 0
	*(*int32)(unsafe.Add(b, uint32(ax))) = cr
	if aw == cr {
		goto c
	}
	cs = aw - 1
	ay = ax + 4
	ct = *(*int32)(unsafe.Add(b, uint32(ay)))
	if ct == 0 {
		aw = cs
		ax = ay
		goto aq
	}
	cu = ct
	n = cs
	az = ay
	goto ah
ai:
	aA = K
	aB = K
	cx = cw
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = *(*int32)(unsafe.Add(b, uint32(aB)))
	*(*int32)(unsafe.Add(b, uint32(aA))) = eV ^ -1
	cy = 4
	cz = aA + cy
	cA = aB + cy
	cB = cx - 1
	if cB != 0 {
		aA = cz
		aB = cA
		cx = cB
		goto ar
	}
	cC = cz
	cD = cA
	cE = n & -4
	goto aj
ak:
	o = cC
	p = cD
	cF = cE
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eW = *(*int32)(unsafe.Add(b, uint32(p)))
	L = -1
	*(*int32)(unsafe.Add(b, uint32(o))) = eW ^ L
	aC = 4
	eX = *(*int32)(unsafe.Add(b, uint32(p+aC)))
	*(*int32)(unsafe.Add(b, uint32(o+aC))) = eX ^ L
	cG = 8
	eY = *(*int32)(unsafe.Add(b, uint32(p+cG)))
	*(*int32)(unsafe.Add(b, uint32(o+cG))) = eY ^ L
	cH = 12
	eZ = *(*int32)(unsafe.Add(b, uint32(p+cH)))
	*(*int32)(unsafe.Add(b, uint32(o+cH))) = eZ ^ L
	cI = 16
	cJ = cF - aC
	if cJ != 0 {
		o = o + cI
		p = p + cI
		cF = cJ
		goto as
	}
	goto c
am:
	aF = aD - 1
	goto an
l:
	cU = cS
	goto m
o:
	c4 = c2
	goto p
r:
	db = c9
	goto s
y:
	dv = du + 65536
	goto z
A:
	Q = l6
	R = B
	S = l6
	dB = i & -2
	aX = dA
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dC = *(*int32)(unsafe.Add(b, uint32(R)))
	dD = *(*int32)(unsafe.Add(b, uint32(S)))
	dE = dC - dD
	*(*int32)(unsafe.Add(b, uint32(Q))) = dE - aX
	aY = 4
	dF = *(*int32)(unsafe.Add(b, uint32(R+aY)))
	dG = *(*int32)(unsafe.Add(b, uint32(S+aY)))
	dH = dF - dG
	dI = base.B2i32(uint32(dC) < uint32(dD)) | base.B2i32(uint32(dE) < uint32(aX))
	*(*int32)(unsafe.Add(b, uint32(Q+aY))) = dH - dI
	aZ = base.B2i32(uint32(dF) < uint32(dG)) | base.B2i32(uint32(dH) < uint32(dI))
	a0 = 8
	dJ = Q + a0
	dK = S + a0
	dL = R + a0
	dM = dB - 2
	if dM != 0 {
		Q = dJ
		R = dL
		S = dK
		dB = dM
		aX = aZ
		goto at
	}
	if i&1 == 0 {
		dT = aZ
		goto C
	}
	dN = dJ
	dO = dL
	dP = dK
	a1 = aZ
	goto B
D:
	a3 = T & 3
	if a3 != 0 {
		goto au
	}
	dX = T
	dY = a2
av:
	if 4294967292 < uint32(i-d) {
		goto b
	}
	dZ = dX
	j = dY
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = *(*int32)(unsafe.Add(b, uint32(j)))
	V = -1
	*(*int32)(unsafe.Add(b, uint32(j))) = fa ^ V
	d0 = 4
	d1 = j + d0
	fb = *(*int32)(unsafe.Add(b, uint32(d1)))
	*(*int32)(unsafe.Add(b, uint32(d1))) = fb ^ V
	d2 = j + 8
	fc = *(*int32)(unsafe.Add(b, uint32(d2)))
	*(*int32)(unsafe.Add(b, uint32(d2))) = fc ^ V
	d3 = j + 12
	fd = *(*int32)(unsafe.Add(b, uint32(d3)))
	*(*int32)(unsafe.Add(b, uint32(d3))) = fd ^ V
	d4 = dZ - d0
	if d4 != 0 {
		dZ = d4
		j = j + 16
		goto aw
	}
	goto b
au:
	dU = a3
	U = a2
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(U)))
	*(*int32)(unsafe.Add(b, uint32(U))) = e9 ^ -1
	dV = U + 4
	dW = dU - 1
	if dW != 0 {
		dU = dW
		U = dV
		goto ax
	}
	dX = T - a3
	dY = dV
	goto av
F:
	*(*int32)(unsafe.Add(b, uint32(t))) = 0
	if W == 1 {
		goto b
	}
	W = W - 1
	t = t + 4
	goto E
G:
	a4 = X
	a5 = X
	d8 = d7
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fe = *(*int32)(unsafe.Add(b, uint32(a5)))
	*(*int32)(unsafe.Add(b, uint32(a4))) = fe ^ -1
	d9 = 4
	ea = a4 + d9
	eb = a5 + d9
	ec = d8 - 1
	if ec != 0 {
		a4 = ea
		a5 = eb
		d8 = ec
		goto ay
	}
	ed = ea
	ee = eb
	ef = C & -4
	goto H
I:
	u = ed
	v = ee
	eg = ef
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ff = *(*int32)(unsafe.Add(b, uint32(v)))
	Y = -1
	*(*int32)(unsafe.Add(b, uint32(u))) = ff ^ Y
	a6 = 4
	fg = *(*int32)(unsafe.Add(b, uint32(v+a6)))
	*(*int32)(unsafe.Add(b, uint32(u+a6))) = fg ^ Y
	eh = 8
	fh = *(*int32)(unsafe.Add(b, uint32(v+eh)))
	*(*int32)(unsafe.Add(b, uint32(u+eh))) = fh ^ Y
	ei = 12
	fi = *(*int32)(unsafe.Add(b, uint32(v+ei)))
	*(*int32)(unsafe.Add(b, uint32(u+ei))) = fi ^ Y
	ej = 16
	ek = eg - a6
	if ek != 0 {
		u = u + ej
		v = v + ej
		eg = ek
		goto az
	}
	goto b
J:
	em = 4
	en = int32(uint32(l2) >> 16)
	eo = l2 & 65535
	a7 = l0 + em
	a8 = l6 + em
	ep = 0
	a9 = el
	eq = d - 1
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = *(*int32)(unsafe.Add(b, uint32(a8)))
	ba = 16
	es = int32(uint32(a9) >> (uint(ba) % 32))
	et = es * eo
	eu = a9 & 65535
	ev = et + eu*en + int32(uint32(eo*eu)>>(uint(ba)%32))
	ew = en * es
	if uint32(ev) < uint32(et) {
		goto aB
	}
	ex = ew
aC:
	ey = ep + int32(uint32(ev)>>(uint(ba)%32)) + ex
	ez = (er - ey) * A
	*(*int32)(unsafe.Add(b, uint32(a7))) = ez
	eA = 4
	eB = eq - 1
	if eB != 0 {
		a7 = a7 + eA
		a8 = a8 + eA
		ep = base.B2i32(uint32(er) < uint32(ey))
		a9 = ez
		eq = eB
		goto aA
	}
	goto K
aB:
	ex = ew + 65536
	goto aC
L:
	eD = l0 + cN<<2
	fk = *(*int32)(unsafe.Add(b, uint32(eD)))
	eE = -1
	*(*int32)(unsafe.Add(b, uint32(eD))) = fk & int32(int64(eE<<(uint(aG+1)%32))^int64(eE))
	goto M
}
func Fn21821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, aZ, cZ, c, a0, c0, U, V, c1, c2, d, a1, W, D, a2, a3 int32
	var X, a4, a5, a6, a7, a8, a9, ba, Y, bb, bc, bd, E, Z, be, F int32
	var bf, bg, y, bh, z, c3, aa, bi, bj, bk, bl, bm, bn, ab, ac, bo int32
	var bp, bq, e, ad, n, ae, k, af, o, ag, g, ah, f, ai, G, aj int32
	var c4, ak, br, al, bs, c5, am, bt, an, bu, c6, c7, bv, bw, bx, by int32
	var H, bz, ao, ap, bA, bB, aq, bC, ar, p, bD, bE, I, bF, as, at int32
	var bG, c8, bH, bI, bJ, bK, bL, bM, bN, q, r, bO, c9, J, au, da int32
	var bP, db, bQ, dc, bR, bS, bT, bU, dd, av, bV, A, aw, bW, bX, ax int32
	var de, df, B, ay, dg, dh, bY, bZ, b0, b1, b2, b3, C, az, s, aA int32
	var h, aB, b4, aC, aD, aE, K, L, b5, t, aF, b6, di, dj, b7, b8 int32
	var aG, b9, dk, ca, dl, aH, cb, aI, cc, dm, dn, cd, N, ce, aJ, aK int32
	var cf, cg, aL, ch, aM, u, ci, cj, O, ck, aN, aO, cl, do, cm, cn int32
	var co, cp, cq, cr, cs, v, w, ct, dp, P, aP, dq, cu, dr, cv, ds int32
	var cw, cx, dt, cy, x, l, Q, aQ, R, cz, aR, cA, cB, cC, cD, cE int32
	var cF, cG, cH, aS, cI, cJ, S, cK, aT, cL, cM, cN, T, i, cO, j int32
	var du, aU, dv, cP, dw, cQ, dx, cR, dy, cS, dz, cT, dA, cU, cV, cW int32
	var cX, aV, aW, cY, dB, aX int32
	var dC, dD, dE int64
	aY = 0
	aZ = 1
	cZ = m.G0
	c = cZ - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	a0 = l3 + aZ
	aX = 2
	c0 = base.I32_div_s(l3+aX, aX)
	U = c0<<(uint(aX)%32) + a0<<3
	if uint32(U) <= 32512 {
		goto k
	}
	m.StepsLeft = b - 1
	c1 = Fn21605(m, c+12, U)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	d = c1
	a1 = c
l:
	if l3 != 0 {
		goto m
	}
n:
	if l3 <= 0 {
		goto o
	}
	bo = a0 << 2
	bp = d + bo
	bq = bp + bo
	ad = bp
	ae = l4
	af = d
	ag = l3
	ah = 0
	ai = aZ
	aj = a1
	e = ad
	n = ae
	k = af
	o = ag
	g = ah
	f = ai
	G = aj
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k+o<<2))) = 0
	m.StepsLeft = b - 1
	Fn21822(m, e, bq, k, o+1, n, f)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ak = f << 2
	br = l3<<3 + d + 4 + ak
	al = br
	bs = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c5 != 0 {
		goto r
	}
	by = bs - 1
	if by != 0 {
		al = al - 4
		bs = by
		goto q
	}
s:
	H = o - f
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz == 0 {
		goto t
	}
	ar = e
	p = H
	bD = bz
u:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE - bD
	if p == bE {
		goto b
	}
	I = ar + 4
	bF = p & 3
	if bF != 0 {
		goto v
	}
	bL = I
	bM = I
	bN = p
w:
	if 3 <= uint32(p-1) {
		goto x
	}
b:
	bT = 2
	bU = g << (uint(bT) % 32)
	*(*int32)(unsafe.Add(a, uint32(bU+(c+144)))) = n
	dd = *(*int32)(unsafe.Add(a, uint32(e+H<<(uint(bT)%32))))
	*(*int32)(unsafe.Add(a, uint32(c+16+bU))) = f
	av = 1
	bV = g + av
	A = H + base.B2i32(dd != 0)
	aw = f<<(uint(av)%32) - av
	if aw <= A {
		goto y
	}
z:
	bZ = e
	b0 = A
	b1 = k
	b2 = bV
	b3 = int32(int64(int32(-2)<<(uint(g)%32)) ^ int64(int32(-1)))
A:
	az = bZ
	aA = b0
	aB = b1
	aC = b2
	aE = b3
	C = az
	s = aA
	h = aB
	b4 = aC
	aD = aE
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = b4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K - 1
	b5 = L << 2
	t = *(*int32)(unsafe.Add(a, uint32(b5+(c+16))))
	if s < t {
		goto e
	}
	aF = int32(int64(int32(1)<<(uint(L)%32)) + int64(aD))
	if 4294967295 < uint32(aF) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C+s<<2))) = 0
	b6 = c + 144 + b5
	di = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	Fn21822(m, h, bq, C, s+1, di, t)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	b7 = t << 2
	b8 = l3<<3 + d + 4 + b7
	aG = b8
	b9 = t
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dk == 0 {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b6)))
	aH = dl + b7 - 4
	cb = t + 1
	aI = b8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = cb - 1
	if cc <= 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	cd = 4
	if dn == dm {
		aH = aH - cd
		cb = cc
		aI = aI - cd
		goto F
	}
e:
	if 1 < K {
		K = L
		goto C
	}
	x = C
	l = s
	Q = aD
c:
	if l != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cY != 0 {
		goto I
	}
g:
	m.G0 = c + 272
	m.StepsLeft = b
	return Q
k:
	V = c - (U+15)&-16
	m.G0 = V
	d = V
	a1 = V
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = l3 - 1
	if D == 0 {
		goto J
	}
	a2 = D & 7
	if a2 == 0 {
		goto K
	}
	a3 = l2
	X = d
	a4 = a2
	a5 = W
	a6 = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a5
	a7 = 1
	a8 = a6 - a7
	a9 = 4
	ba = X + a9
	Y = a3 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	bc = a4 - a7
	if bc != 0 {
		a3 = Y
		X = ba
		a4 = bc
		a5 = bb
		a6 = a8
		goto L
	}
	bd = Y
	E = ba
	Z = bb
	be = a8
M:
	if uint32(l3-2) < 7 {
		ab = E
		ac = Z
		goto h
	}
	F = 0
	bf = Z
	bg = be
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = E + F
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	bh = 4
	z = bd + F
	c3 = *(*int32)(unsafe.Add(a, uint32(z+bh)))
	*(*int32)(unsafe.Add(a, uint32(y+bh))) = c3
	aa = 8
	dC = *(*int64)(unsafe.Add(a, uint32(z+aa)))
	*(*int64)(unsafe.Add(a, uint32(y+aa))) = dC
	bi = 16
	dD = *(*int64)(unsafe.Add(a, uint32(z+bi)))
	*(*int64)(unsafe.Add(a, uint32(y+bi))) = dD
	bj = 24
	dE = *(*int64)(unsafe.Add(a, uint32(z+bj)))
	*(*int64)(unsafe.Add(a, uint32(y+bj))) = dE
	bk = 32
	bl = F + bk
	bm = *(*int32)(unsafe.Add(a, uint32(z+bk)))
	bn = bg - aa
	if bn != 0 {
		F = bl
		bf = bm
		bg = bn
		goto N
	}
	ab = E + bl
	ac = bm
h:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	goto n
J:
	ab = d
	ac = W
	goto h
K:
	bd = l2
	E = d
	Z = W
	be = D
	goto M
o:
	x = d
	l = l3
	Q = aY
	goto c
r:
	am = n + ak - 4
	bt = f + 1
	an = br
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt - 1
	if bu <= 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	bv = 4
	if c7 == c6 {
		am = am - bv
		bt = bu
		an = an - bv
		goto O
	}
	bw = -1
	bx = int32(int64(bw<<(uint(g)%32)) ^ int64(bw))
	if g != 0 {
		bZ = k
		b0 = o
		b1 = e
		b2 = g
		b3 = bx
		goto A
	}
	x = k
	l = o
	Q = bx
	goto c
t:
	ao = e
	ap = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA
	if ap == bA {
		goto b
	}
	bB = ap - 1
	aq = ao + 4
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bC == 0 {
		ao = aq
		ap = bB
		goto P
	}
	ar = aq
	p = bB
	bD = bC
	goto u
v:
	as = I
	at = I
	bG = bF
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c8 ^ -1
	bH = 4
	bI = as + bH
	bJ = at + bH
	bK = bG - 1
	if bK != 0 {
		as = bI
		at = bJ
		bG = bK
		goto Q
	}
	bL = bI
	bM = bJ
	bN = p & -4
	goto w
x:
	q = bL
	r = bM
	bO = bN
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	J = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9 ^ J
	au = 4
	da = *(*int32)(unsafe.Add(a, uint32(r+au)))
	*(*int32)(unsafe.Add(a, uint32(q+au))) = da ^ J
	bP = 8
	db = *(*int32)(unsafe.Add(a, uint32(r+bP)))
	*(*int32)(unsafe.Add(a, uint32(q+bP))) = db ^ J
	bQ = 12
	dc = *(*int32)(unsafe.Add(a, uint32(r+bQ)))
	*(*int32)(unsafe.Add(a, uint32(q+bQ))) = dc ^ J
	bR = 16
	bS = bO - au
	if bS != 0 {
		q = q + bR
		r = r + bR
		bO = bS
		goto R
	}
	goto b
y:
	if g == 0 {
		goto S
	}
	B = n + ak
	ay = G
i:
	m.StepsLeft = b - 1
	Fn21681(m, B, n, f)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B+aw<<2)))
	bY = aw + base.B2i32(dh != 0)
	if bY <= A {
		ad = k
		ae = B
		af = e
		ag = A
		ah = bV
		ai = bY
		aj = ay
		e = ad
		n = ae
		k = af
		o = ag
		g = ah
		f = ai
		G = aj
		goto p
	}
	goto z
S:
	bW = A << 2
	bX = bW + 128
	if uint32(bX) <= 32512 {
		goto T
	}
	m.StepsLeft = b - 1
	de = Fn21605(m, c+12, bX)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	B = de
	ay = G
	goto i
T:
	ax = G - (bW+143)&-16
	m.G0 = ax
	B = ax
	ay = ax
	goto i
f:
	N = s - t
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce == 0 {
		goto U
	}
	aM = h
	u = N
	ci = ce
V:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = cj - ci
	if u == cj {
		goto d
	}
	O = aM + 4
	ck = u & 3
	if ck != 0 {
		goto W
	}
	cq = O
	cr = O
	cs = u
X:
	if 3 <= uint32(u-1) {
		goto Y
	}
d:
	dt = *(*int32)(unsafe.Add(a, uint32(h+N<<2)))
	cy = N + base.B2i32(dt != 0)
	if K <= 1 {
		x = h
		l = cy
		Q = aF
		goto c
	}
	az = h
	aA = cy
	aB = C
	aC = L
	aE = aF
	C = az
	s = aA
	h = aB
	b4 = aC
	aD = aE
	goto B
E:
	ca = b9 - 1
	if ca != 0 {
		aG = aG - 4
		b9 = ca
		goto D
	}
	goto f
U:
	aJ = h
	aK = N
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cf
	if aK == cf {
		goto d
	}
	cg = aK - 1
	aL = aJ + 4
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ch == 0 {
		aJ = aL
		aK = cg
		goto Z
	}
	aM = aL
	u = cg
	ci = ch
	goto V
W:
	aN = O
	aO = O
	cl = ck
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = do ^ -1
	cm = 4
	cn = aN + cm
	co = aO + cm
	cp = cl - 1
	if cp != 0 {
		aN = cn
		aO = co
		cl = cp
		goto aa
	}
	cq = cn
	cr = co
	cs = u & -4
	goto X
Y:
	v = cq
	w = cr
	ct = cs
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	P = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp ^ P
	aP = 4
	dq = *(*int32)(unsafe.Add(a, uint32(w+aP)))
	*(*int32)(unsafe.Add(a, uint32(v+aP))) = dq ^ P
	cu = 8
	dr = *(*int32)(unsafe.Add(a, uint32(w+cu)))
	*(*int32)(unsafe.Add(a, uint32(v+cu))) = dr ^ P
	cv = 12
	ds = *(*int32)(unsafe.Add(a, uint32(w+cv)))
	*(*int32)(unsafe.Add(a, uint32(v+cv))) = ds ^ P
	cw = 16
	cx = ct - aP
	if cx != 0 {
		v = v + cw
		w = w + cw
		ct = cx
		goto ab
	}
	goto d
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	R = l - 1
	if R == 0 {
		aV = l0
		aW = aQ
		goto j
	}
	cz = R & 7
	if cz != 0 {
		goto ac
	}
	S = l0
	cK = x
	aT = aQ
	cL = R
ad:
	if uint32(l-2) < 7 {
		aV = S
		aW = aT
		goto j
	}
	cM = aT
	cN = cL
	T = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = S + T
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	cO = 4
	j = cK + T
	du = *(*int32)(unsafe.Add(a, uint32(j+cO)))
	*(*int32)(unsafe.Add(a, uint32(i+cO))) = du
	aU = 8
	dv = *(*int32)(unsafe.Add(a, uint32(j+aU)))
	*(*int32)(unsafe.Add(a, uint32(i+aU))) = dv
	cP = 12
	dw = *(*int32)(unsafe.Add(a, uint32(j+cP)))
	*(*int32)(unsafe.Add(a, uint32(i+cP))) = dw
	cQ = 16
	dx = *(*int32)(unsafe.Add(a, uint32(j+cQ)))
	*(*int32)(unsafe.Add(a, uint32(i+cQ))) = dx
	cR = 20
	dy = *(*int32)(unsafe.Add(a, uint32(j+cR)))
	*(*int32)(unsafe.Add(a, uint32(i+cR))) = dy
	cS = 24
	dz = *(*int32)(unsafe.Add(a, uint32(j+cS)))
	*(*int32)(unsafe.Add(a, uint32(i+cS))) = dz
	cT = 28
	dA = *(*int32)(unsafe.Add(a, uint32(j+cT)))
	*(*int32)(unsafe.Add(a, uint32(i+cT))) = dA
	cU = 32
	cV = T + cU
	cW = *(*int32)(unsafe.Add(a, uint32(j+cU)))
	cX = cN - aU
	if cX != 0 {
		cM = cW
		cN = cX
		T = cV
		goto ae
	}
	aV = S + cV
	aW = cW
j:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	goto H
ac:
	aR = l0
	cA = x
	cB = cz
	cC = aQ
	cD = R
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC
	cE = 1
	cF = cD - cE
	cG = 4
	cH = aR + cG
	aS = cA + cG
	cI = *(*int32)(unsafe.Add(a, uint32(aS)))
	cJ = cB - cE
	if cJ != 0 {
		aR = cH
		cA = aS
		cB = cJ
		cC = cI
		cD = cF
		goto af
	}
	S = cH
	cK = aS
	aT = cI
	cL = cF
	goto ad
I:
	m.StepsLeft = b - 1
	Fn21606(m, cY)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn22556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, af, a0, b, a1, ag, ah, ai, q, r, O, aj, a2, v, a3, P int32
	var Q, R, S, k, l, T, w, a4, U, a5, V, W, X, ak, a6, al int32
	var a7, Y, a8, a9, Z, ba, d, bb, am, an, ao, bc, aa, ap, bd, aq int32
	var ar, as, be, bf, at, au, av, aw, ax, ay, az, aA, aB, aC, bg, x int32
	var y, z, A, B, C, D, E, F, bh, bi, bj, bk, bl, bm, s, aD int32
	var aE, f, e, ab, aF, aG, aH, aI, aJ, aK, bn, aL, t, G, aM, aN int32
	var aO, H, aP, aQ, aR, bo, aS, u, I, ac, bp, bq, br, aT, aU, ad int32
	var aV, aW, n, J, g, h, i, K, j, o, bs, bt, aX, bu, bv, L int32
	var aY, bw, bx, p, aZ, by, bz, N, bA, bB, bC, bD, bE int32
	ae = l5
	af = 0
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	if l6 == af {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < a1 {
		goto a
	}
	ag = 0
	if l3 != 0 {
		goto i
	}
	ah = 1
j:
	if ah != 0 {
		goto k
	}
	if 2147483649 <= uint32(l4) {
		goto l
	}
	ai = l4 + 2147483647
m:
	q = l4 - base.B2i32(ai == l4)
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(q) < uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(O) {
		goto d
	}
	aj = q - r
	if base.B2i32(uint32(r) < uint32(q))&base.B2i32(2147483646 < uint32(aj))|aj&1 != 0 {
		goto d
	}
	if base.B2i32(uint32(l2) <= uint32(O))|base.B2i32(0 <= l2-O) != 0 {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
i:
	ah = base.B2i32(l0 == ag) | base.B2i32(l1 == ag)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
n:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+63)))
	if 0 < a2 {
		goto o
	}
p:
	if ae|base.B2i32(q != r) == 0 {
		goto q
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	a8 = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	Z = 0
	ba = m.G0
	d = ba - 48
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if Y != 0 {
		goto s
	}
	ao = 0
t:
	bc = *(*int32)(unsafe.Add(a, uint32(am)+32))
	aa = ao
	ap = bc
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if 0 <= ar {
		goto v
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = ar << 1
	au = 0 - at
	if au != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - at
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aw = aa
	ax = -1
	ay = bf
	az = be
	aA = aq
y:
	aB = l0 + 112
	aC = l0 + 184
	bg = *(*int32)(unsafe.Add(a, uint32(l6)))
	x = aw
	y = ax
	z = Y
	A = bg
	B = aA
	C = aq
	D = ay
	E = az
	F = bd
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < A {
		s = 1
		goto b
	}
	m.StepsLeft = c - 1
	m.T0[ap].(func(*base.Module, int32, int32))(m, b, l6)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bi {
		s = 1
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bj == 0 {
		s = 1
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bk != bl {
		s = 1
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = base.B2i32(bm != 0)
b:
	aD = 0
	aE = x
	f = y
	e = z
	ab = B
	aF = C
	aG = aD
	aH = D
	aI = E
	aJ = F
	aK = aD
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = bn - aJ
	if aL <= 0 {
		goto B
	}
	t = e + aL<<2
	if f < 0 {
		goto C
	}
	G = f - aG
D:
	if G == 0 {
		goto g
	}
	if G <= 0 {
		goto E
	}
	H = e
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 <= aP {
		goto G
	}
H:
	aQ = H + 4
	if uint32(aQ) < uint32(t) {
		H = aQ
		goto F
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	aR = t
I:
	if f < 0 {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = (bo-aF)>>1 + f
K:
	u = aR
	I = aS
L:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if ac < 0 {
		goto M
	}
N:
	n = aE
	J = I
	g = ab
	h = aH
	i = aI
O:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l6)))
	if o <= 0 {
		goto P
	}
	if aK|base.B2i32(uint32(o-13) < 4294967293) != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = bx
	aZ = base.B2i32(o != 10)
R:
	if uint32(p) <= 65535 {
		goto S
	}
	by = p&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0)+114)) = uint16(by)
	bz = int32(uint32(p)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(bz)
	N = 2
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(N)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	m.T0[bB].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, bA, b, aB, N, p, aZ, l6)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto f
	}
	aE = n
	f = J
	e = u
	ab = g
	aF = j
	aG = N
	aH = h
	aI = i
	aJ = K
	aK = 1
	goto z
l:
	ai = -1
	goto m
o:
	v = b + 28
	if v != 0 {
		goto U
	}
	P = 0
V:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(l0)+63)))
	if 0 < R {
		goto W
	}
	X = P
	ak = Q
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(a6)
	if X != 0 {
		goto Y
	}
Z:
	al = 0
aa:
	if al != 0 {
		goto a
	}
	goto p
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	P = a3
	goto V
W:
	S = l0 + 76
	k = P
	l = 0
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = Q + l
	if l2 == T {
		goto ac
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l+S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a5)
	if k != 0 {
		goto ad
	}
	V = 0
ae:
	W = l + 1
	if R != W {
		k = V
		l = W
		goto ab
	}
	X = V
	ak = Q + W
	goto X
ac:
	w = 0
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+(l+S)))))
	*(*uint8)(unsafe.Add(a, uint32(w+S))) = uint8(a4)
	U = w + 1
	if U+l < R {
		w = U
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(U)
	if k != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 15
	al = 1
	goto aa
ag:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto ah
ad:
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	V = k + 4
	goto ae
Y:
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	goto Z
q:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if 0 <= a7 {
		goto a
	}
	goto r
s:
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if an != 0 {
		aa = Z
		ap = an
		goto u
	}
	ao = -1
	goto t
v:
	as = 0
	aw = as
	ax = aa
	ay = Z
	az = Z
	aA = as
	goto y
w:
	base.MemoryCopy(m, d, l0+184, au)
	goto x
ai:
	m.G0 = d + 48
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bE
	goto a
f:
	m.StepsLeft = c
	return
A:
	u = 0
	I = f
	goto L
B:
	aR = e
	goto I
C:
	G = -1
	goto D
E:
	aM = e + 4
	if uint32(aM) < uint32(t) {
		goto aj
	}
	aN = aM
ak:
	aO = (e^-1+aN)&-4 + 4
	if aO == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(255), aO)
	goto g
aj:
	aN = t
	goto ak
G:
	*(*int32)(unsafe.Add(a, uint32(H))) = G + aP
	goto H
J:
	aS = f
	goto K
M:
	if ab != 0 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 5
		goto N
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = ac << 1
	aU = 0 - aT
	if aU != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - aT
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	aV = I + ac
	if aV < ad {
		goto an
	}
	aW = aV
ao:
	n = I
	J = aW
	g = br
	h = bq
	i = bp
	goto O
al:
	base.MemoryCopy(m, d, aC, aU)
	goto am
an:
	aW = -1
	goto ao
c:
	goto ai
P:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(j) < uint32(bs) {
		goto ap
	}
	if g != 0 {
		goto aq
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bt == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aX != 0 {
		goto ar
	}
	if s != 0 {
		x = n
		y = J
		z = u
		A = o
		B = 0
		C = j
		D = h
		E = i
		F = K
		goto e
	}
	m.StepsLeft = c - 1
	Fn22557(m, l0, 2, 0)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto f
	}
	goto c
ap:
	x = n
	y = J
	z = u
	A = o
	B = g
	C = j
	D = h
	E = i
	F = K
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(i)
	x = n
	y = n
	z = u
	A = o
	B = 0
	C = j
	D = h
	E = i
	F = K
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 11
	p = aX
	aZ = 1
	goto R
Q:
	if g == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = (bv - j) >> 1
	if 0 < L {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(i)
	goto c
as:
	if L <= 0 {
		goto h
	}
	aY = L << 1
	if aY == 0 {
		goto h
	}
	base.MemoryCopy(m, aC, j, aY)
h:
	bw = 0 - L
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(bw)
	goto at
S:
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(p)
	N = 1
	goto T
}
func Fn22884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, bS, c, aq, J, bT, ar, bU, bV, bW, j, as, n, at, bX, au int32
	var av, aw, ax, ay, bY, k, bZ, t, u, az, aA, b0, aB, v, aC, K int32
	var aD, w, d, L, aE, aF, aG, aH, aI, b1, aJ, b2, b3, b4, x, b5 int32
	var aK, aL, N, b6, aM, y, aN, O, aO, aP, P, Q, R, z, aQ, S int32
	var T, aR, A, b7, aS, aT, b8, b9, e, f, ca, aU, cb, cc, B, U int32
	var aV, cd, aW, aX, aY, V, aZ, W, a0, a1, a2, a3, a4, C, a5, ce int32
	var cf, cg, D, r, E, o, a6, a7, ch, a8, a9, ba, bb, bc, ci, X int32
	var bd, Y, Z, aa, F, be, ab, ac, bf, bg, bh, bi, ad, bj, ae, G int32
	var cj, ck, bk, bl, bm, bn, cl, bo, cm, af, bp, bq, ag, br, ah, cn int32
	var bs, co, bt, bu, bv, bw, bx, cp, by, bz, ai, aj, bA, bB, bC, ak int32
	var bD, H, al, cq, am, bE, bF, an, bG, ao, bH, ap, bI, bJ, cr, s int32
	var cs, bK, bL, bM, l, bN, bO, ct, cu, bP, bQ, bR, g, h, i, p int32
	var q int32
	_, _, _ = ci, cq, ct
	I = 0
	bS = m.G0
	c = bS - 400
	m.G0 = c
	aq = 120
	base.MemoryFill(m, c+128, I, aq)
	base.MemoryFill(m, c, I, aq)
	J = 65535
	if l2 == I {
		p = c
		q = J
		goto c
	}
	bT = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < bT {
		p = c
		q = J
		goto c
	}
	ar = 1
	if base.B2i32(l1 == 0)|base.B2i32(3 < l0) != 0 {
		g = l2
		h = c
		i = ar
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bU == 0 {
		g = l2
		h = c
		i = ar
		goto a
	}
	m.StepsLeft = a - 1
	bV = Fn22876(m, l2)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto f
	}
	if bV == 0 {
		p = c
		q = J
		goto c
	}
	j = -3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = c + 128 + j
	n = int32(*(*int8)(unsafe.Add(b, uint32(l1+j+3))))
	if n == 0 {
		goto l
	}
	if uint32((n-97)&255) < 26 {
		goto m
	}
	at = n
n:
	bX = base.I32_extend8_s(at)
	*(*uint8)(unsafe.Add(b, uint32(as+3))) = uint8(bX)
	if uint32((n-65)&255) < 26 {
		goto o
	}
	au = n
p:
	*(*uint8)(unsafe.Add(b, uint32(j+c+3))) = uint8(au)
	av = j + 1
	if av != 117 {
		j = av
		goto k
	}
	bQ = l2
	bR = c
q:
	g = bQ
	h = bR
	i = 12
a:
	*(*int32)(unsafe.Add(b, uint32(g))) = i
	p = h
	q = 65535
c:
	m.G0 = p + 400
	m.StepsLeft = a
	return q
f:
	m.StepsLeft = a
	return 0
l:
	aw = j + c
	ax = 3
	ay = 0
	*(*uint8)(unsafe.Add(b, uint32(aw+ax))) = uint8(ay)
	*(*uint8)(unsafe.Add(b, uint32(as+ax))) = uint8(ay)
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bY == 60 {
		goto r
	}
	A = *(*int32)(unsafe.Add(b, _consts[78]))
	b7 = *(*int32)(unsafe.Add(b, uint32(A)+12))
	aS = A + b7
	aT = *(*int32)(unsafe.Add(b, uint32(aS)))
	if aT != 0 {
		goto s
	}
	bL = l0
	bM = l2
	l = c
	bN = A
t:
	*(*int32)(unsafe.Add(b, uint32(l)+336)) = l + 128
	*(*int32)(unsafe.Add(b, uint32(l)+340)) = 65535
	bO = 0
	m.StepsLeft = a - 1
	ct = Fn22885(m, bN, bO, 1114112, bO, l+336, bL)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l)+340))
	if bP != 65535 {
		p = l
		q = bP
		goto c
	}
	bQ = bM
	bR = l
	goto q
m:
	at = n - 32
	goto n
o:
	au = n | 32
	goto p
r:
	k = 12
	if l0 != 2 {
		g = l2
		h = c
		i = k
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(aw+2))))
	if bZ != 62 {
		g = l2
		h = c
		i = k
		goto a
	}
	t = j + 2
	if 3 <= uint32(t) {
		goto u
	}
	if j != 0 {
		g = l2
		h = c
		i = k
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	aB = b0
	v = 2
v:
	if base.B2i32(aB != 45)|base.B2i32(7 < uint32(j-v)) != 0 {
		g = l2
		h = c
		i = k
		goto a
	}
	aC = 0
	*(*uint8)(unsafe.Add(b, uint32(v+c))) = uint8(aC)
	K = v + 1
	if uint32(K) < uint32(t) {
		goto w
	}
	aD = K
x:
	w = K
	d = aC
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(w) < uint32(t) {
		goto z
	}
	if d < 64976 {
		goto g
	}
	aG = 30
	if uint32(d) < 65008 {
		N = aG
		goto h
	}
	if 1114111 < uint32(d) {
		goto g
	}
	aH = 65534
	if d&aH == aH {
		N = aG
		goto h
	}
g:
	if d&-1024 == 55296 {
		goto A
	}
	aI = 32
B:
	if uint32(d) <= 55295 {
		goto C
	}
	if uint32(d) <= 65535 {
		goto D
	}
	if 1114111 < uint32(d) {
		x = 4876
		goto e
	}
	b3 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[79]))))
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>4)&126+b3<<1)+uint32(_consts[80]))))
	x = d&31 + b4<<2
e:
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(x<<1)+uint32(_consts[80]))))
	aK = b5 & 31
	if aK == 18 {
		goto E
	}
	aL = aK
F:
	N = aL
h:
	b6 = 0
	*(*uint8)(unsafe.Add(b, uint32(c+aD))) = uint8(b6)
	aM = c | 1
	y = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = *(*int32)(unsafe.Add(b, uint32(y)+uint32(_consts[81])))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if base.B2i32(O == 0)|base.B2i32(O != aO) != 0 {
		S = O
		T = aO
		goto i
	}
	aP = 1
	P = aM + aP
	Q = aN + aP
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if z == 0 {
		S = z
		T = R
		goto i
	}
	aQ = 1
	if z == R {
		P = P + aQ
		Q = Q + aQ
		goto H
	}
	S = z
	T = R
i:
	if S-T == 0 {
		goto I
	}
	aR = y + 4
	if aR != 132 {
		y = aR
		goto G
	}
	g = l2
	h = c
	i = k
	goto a
u:
	u = j + 1
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = u - 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(u+c))))
	if aA == 45 {
		goto K
	}
	if 2 < uint32(u) {
		u = az
		goto J
	}
K:
	aB = aA
	v = az + 1
	goto v
w:
	aD = t
	goto x
z:
	L = int32(*(*int8)(unsafe.Add(b, uint32(w+c))))
	if 10 <= uint32((L-48)&255) {
		goto L
	}
	aE = -48
M:
	aF = d<<4 + aE + L
	if aF <= 1114111 {
		w = w + 1
		d = aF
		goto y
	}
	g = l2
	h = c
	i = k
	goto a
L:
	if 5 < uint32((L-97)&255) {
		g = l2
		h = c
		i = k
		goto a
	}
	aE = -87
	goto M
A:
	aI = 31
	goto B
C:
	b1 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[80]))))
	x = d&31 + b1<<2
	goto e
D:
	if uint32(d) < 56320 {
		goto N
	}
	aJ = 0
O:
	b2 = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(d)>>4)&268435454+aJ)+uint32(_consts[80]))))
	x = d&31 + b2<<2
	goto e
N:
	aJ = 640
	goto O
E:
	aL = aI
	goto F
I:
	if N&255<<2 != y {
		g = l2
		h = c
		i = k
		goto a
	}
	p = c
	q = d
	goto c
s:
	b8 = l0
	b9 = l2
	e = c
	f = aS + 4
	ca = A
	aU = aT
	cb = l0 & -3
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cb != 0 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	switch cc {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
b:
	cs = int32(*(*uint16)(unsafe.Add(b, uint32(f)+10)))
	bK = aU - 1
	if bK != 0 {
		f = f + cs
		aU = bK
		goto P
	}
	bL = b8
	bM = b9
	l = e
	bN = ca
	goto t
d:
	if s != 65535 {
		p = e
		q = s
		goto c
	}
	goto b
R:
	D = f + 12
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+9)))
	E = D + r<<1
	o = e + 128
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a6 == 0 {
		goto T
	}
	a7 = 1
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if a6 == ch {
		E = E + a7
		o = o + a7
		goto S
	}
	s = 65535
	goto d
Q:
	B = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = e + 128 + B
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(B+f+12))))
	if aV == 0 {
		goto V
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aV == cd {
		B = B + 1
		goto U
	}
	goto b
V:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(f)+9)))
	if aW == 0 {
		goto W
	}
	aX = 1
	aY = 0
	V = U
	aZ = (aW-aX)&65535 + aX
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*int8)(unsafe.Add(b, uint32(V))))
	if 10 <= uint32((W-48)&255) {
		goto Y
	}
	a0 = -48
Z:
	a1 = 1
	a2 = V + a1
	a3 = W + a0 | aY<<4
	a4 = aZ - a1
	if a4 != 0 {
		aY = a3
		V = a2
		aZ = a4
		goto X
	}
	C = a3
	a5 = a2
aa:
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(a5))))
	if ce != 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(C) < uint32(cf) {
		goto b
	}
	cg = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(cg) < uint32(C) {
		goto b
	}
	s = C
	goto d
W:
	C = 0
	a5 = U
	goto aa
Y:
	if 5 < uint32((W-65)&255) {
		goto b
	}
	a0 = -55
	goto Z
T:
	a8 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	a9 = *(*int32)(unsafe.Add(b, uint32(f)))
	ba = 0
	bb = e + 320
	bc = e + 336
	m.StepsLeft = a - 1
	ci = Fn22882(m, D, r, E+1, ba, bb, e+288, e+256, bc, 64)
	b = m.M
	a = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if base.B2i32(X == ba)|base.B2i32(X != bd) != 0 {
		ab = X
		ac = bd
		goto j
	}
	Y = o + 1
	Z = e + 337
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if F == 0 {
		ab = F
		ac = aa
		goto j
	}
	be = 1
	if F == aa {
		Y = Y + be
		Z = Z + be
		goto ab
	}
	ab = F
	ac = aa
j:
	if ab-ac == 0 {
		s = a9
		goto d
	}
	bf = 1
	bg = a9 + bf
	if a8+bf <= bg {
		goto b
	}
	bh = 1
	bi = r - bh
	ad = bi & 65535
	bj = ad << (uint(bh) % 32)
	ae = bb + bj
	G = bg
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(D+bj))))
	ck = int32(*(*uint16)(unsafe.Add(b, uint32(ae))))
	bk = ck + 1
	if uint32(cj) <= uint32(bk&65535) {
		goto ad
	}
	bt = ad
	bu = ae
	bv = bk
ae:
	*(*uint16)(unsafe.Add(b, uint32(bu))) = uint16(bv)
	bw = e + 256 + bt<<2
	bx = *(*int32)(unsafe.Add(b, uint32(bw)))
	m.StepsLeft = a - 1
	cp = Fn26286(m, bx)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(bw))) = cp + bx + 1
	if r != 0 {
		goto af
	}
	bJ = o
ag:
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	if cr == 0 {
		s = G
		goto d
	}
ah:
	if base.B2i32(G == a8) == 0 {
		G = G + 1
		goto ac
	}
	goto b
ad:
	bl = bi
	bm = ad
	bn = ae
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = 0
	*(*uint16)(unsafe.Add(b, uint32(bn))) = uint16(cl)
	bo = bm << 2
	cm = *(*int32)(unsafe.Add(b, uint32(e+288+bo)))
	*(*int32)(unsafe.Add(b, uint32(bo+(e+256)))) = cm
	af = 1
	bp = bl - af
	bq = 65535
	ag = bp & bq
	br = ag << (uint(af) % 32)
	ah = br + (e + 320)
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(ah))))
	bs = cn + af
	co = int32(*(*uint16)(unsafe.Add(b, uint32(D+br))))
	if uint32(co) <= uint32(bs&bq) {
		bl = bp
		bm = ag
		bn = ah
		goto ai
	}
	bt = ag
	bu = ah
	bv = bs
	goto ae
af:
	by = 0
	bz = by
	ai = o
	aj = by
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = *(*int32)(unsafe.Add(b, uint32(e+256+bz<<2)))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	if bB != 0 {
		goto ak
	}
	ao = ai
	bH = aj
al:
	ap = bH + 1
	bI = ap & 65535
	if uint32(bI) < uint32(r) {
		bz = bI
		ai = ao
		aj = ap
		goto aj
	}
	if 98 < uint32(ap&65535) {
		goto ah
	}
	bJ = ao
	goto ag
ak:
	bC = bA
	ak = ai
	bD = aj
	H = bB
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cq = base.B2i32(al == H&255)
	if al == H&255 {
		goto an
	}
	am = 99
ao:
	bE = 1
	bF = ak + bE
	if al == H&255 {
		goto ap
	}
	an = 9104394
aq:
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bG != 0 {
		bC = an
		ak = bF
		bD = am
		H = bG
		goto am
	}
	ao = bF
	bH = am
	goto al
an:
	am = bD
	goto ao
ap:
	an = bC + bE
	goto aq
}
func Fn23495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, br, b, bs, bt, bu, bv, bw, bx, by, bz, bA, g, Z, aa, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, x, ab, ac, bM, bN, bO int32
	var f, bP, ad, bQ, bR, y, bS, bT, ae, bU, bV, z, af, bW, ag, ah int32
	var bX, A, bY, i, bZ, t, ai, B, aj, ak, C, D, b0, al, am, E int32
	var an, b1, ao, F, ap, o, b2, aq, G, h, u, v, ar, as, b3, H int32
	var at, au, av, aw, b4, b5, b6, b7, b8, b9, ca, cb, cc, ax, ay, az int32
	var aA, cd, aB, aC, aD, aE, ce, cf, aF, cg, ch, aG, I, J, aH, aI int32
	var p, j, q, K, L, aJ, aK, N, aL, O, P, Q, aM, k, ci, aN int32
	var aO, aP, aQ, aR, aS, aT, r, R, aU, aV, aW, aX, aY, S, aZ, cj int32
	var ck, cl, cm, T, a0, U, s, cn, co, cp, cq, cr, cs, a1, V, a2 int32
	var a3, ct, a4, cu, cv, cw, a5, cx, a6, W, X, l, n, cy, cz, Y int32
	var a7, a8, cA, a9, ba, bb, w, bc, bd, cB, d int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	_ = ci
	e = 0
	br = m.G0
	b = br - 16
	m.G0 = b
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < bs {
		d = e
		goto a
	}
	if l1 != 3 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if bu < bt {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = bv
m:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(Z)
	if 5368710 <= g {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bB != 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bC != 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bD == 0 {
		goto o
	}
h:
	bE = *(*int32)(unsafe.Add(a, uint32(aa)+136))
	m.StepsLeft = c - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH <= 0 {
		x = bF
		goto i
	}
	d = e
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
g:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+168))
	m.StepsLeft = c - 1
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bA {
		d = e
		goto a
	}
	g = by
	goto m
b:
	m.StepsLeft = c
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
i:
	ab = base.B2i32(l1 == 8) | base.B2i32(l1&-2 == 4)
	if ab != 0 {
		goto p
	}
	ac = 0
q:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+156))
	m.StepsLeft = c - 1
	be = m.T0[bN].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, g, ac, ab, l2)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	f = base.I32_wrap_i64(be)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bP {
		d = e
		goto a
	}
	switch l1 - 5 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	bf = 32
	bg = base.I64_rem_s((be<<(uint(bf)%64)+4294967296)>>(uint(bf)%64)+1, int64(7))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	bY = m.G0
	i = bY - 16
	m.G0 = i
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bZ {
		o = e
		goto d
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if t < B {
		goto t
	}
	aj = t
u:
	if aj < ai {
		goto v
	}
	ak = t
w:
	if ak == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	an = E + -1
	*(*int32)(unsafe.Add(a, uint32(i+12))) = an
	if 1^base.B2i32(an < E) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	o = 0
d:
	m.G0 = i + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b2 {
		d = e
		goto a
	}
	if bg < 0 {
		goto y
	}
	aq = 1
z:
	G = (base.I32_wrap_i64(bg)+aq)&255 - A
	if G < 0 {
		goto A
	}
	h = G
B:
	u = o - h
	v = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if l1 == 8 {
		goto C
	}
	if l1 != 3 {
		l = h
		n = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aE|ce != 0 {
		goto D
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = 0
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+156))
	m.StepsLeft = c - 1
	bj = m.T0[ck].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, g+1, aZ, aZ, l2)
	a = m.M
	c = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cm {
		d = e
		goto a
	}
	T = base.I32_wrap_i64(bj)
	if S == 1 {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+80))
	m.StepsLeft = c - 1
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if S < cq {
		l = h
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if 7-h < cs {
		goto G
	}
	V = v
H:
	bm = base.I64_extend_i32_s(int32(7)) * base.I64_extend_i32_s(S-1)
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(bm)
	if base.B2i32(uint64(bm-2147483648) < 18446744069414584320) == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
o:
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+192))
	m.StepsLeft = c - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l2)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bL {
		d = e
		goto a
	}
	x = bJ
	goto i
p:
	ac = x
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = ag + f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ah
	if base.B2i32(f < 0)^base.B2i32(ah < ag) != 0 {
		goto K
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = bX
	goto a
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ad|bQ != 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+196))
	m.StepsLeft = c - 1
	ae = m.T0[bT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, x, l2)
	a = m.M
	c = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bV {
		d = e
		goto a
	}
	z = ae
M:
	af = z + f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = af
	if base.B2i32(f < 0)^base.B2i32(af < z) != 0 {
		goto N
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = bW
	goto a
L:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad <= 0 {
		goto O
	}
	y = bR
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = y
	goto M
O:
	y = 1
	goto P
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = 7
	F = base.I32_rem_s(b1, ao)
	if F < 0 {
		goto Q
	}
	ap = F
R:
	o = ap
	goto d
t:
	aj = B
	goto u
v:
	ak = ai
	goto w
x:
	if B <= 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	D = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	al = D - b0
	am = C + al
	*(*int32)(unsafe.Add(a, uint32(i+12))) = am
	if base.B2i32(al < D)^base.B2i32(am < C) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	o = D
	goto d
Q:
	ap = F + ao
	goto R
y:
	aq = 8
	goto z
A:
	h = G + 7
	goto B
f:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = w + bc
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bd
	if base.B2i32(bc < 0)^base.B2i32(bd < w) != 0 {
		goto S
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = cB
	goto a
C:
	if 2147483647 <= uint32(u) {
		goto T
	}
	as = v
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 0 < b3 {
		goto V
	}
	at = 1
W:
	bh = base.I64_extend_i32_s(at-1) * base.I64_extend_i32_s(int32(7))
	*(*uint32)(unsafe.Add(a, uint32(b+4))) = uint32(bh)
	if base.B2i32(uint64(bh-2147483648) < 18446744069414584320) == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
T:
	ar = u + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	as = ar
	goto U
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+140))
	m.StepsLeft = c - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, l2)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+160))
	m.StepsLeft = c - 1
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, b6, l2)
	a = m.M
	c = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cc {
		d = e
		goto a
	}
	ax = base.I32_div_s(ca-as, int32(7))
	ay = H + 1
	az = b + 4
	aA = ax + ay
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if base.B2i32(ay < 0)^base.B2i32(aA < ax) != 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = base.I64_extend_i32_s(int32(7)) * base.I64_extend_i32_s(cd)
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(bi)
	if uint64(bi-2147483648) < 18446744069414584320 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = aB + aC
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aD
	if base.B2i32(aC < 0)^base.B2i32(aD < aB) == 0 {
		w = f
		goto f
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
V:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if H < 0 {
		goto Z
	}
	at = H
	goto W
X:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = au + av
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aw
	if base.B2i32(av < 0)^base.B2i32(aw < au) == 0 {
		w = f
		goto f
	}
	goto Y
c:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if 7-l < cy {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8+l1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	a7 = b + 4
	a8 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if 1^base.B2i32(a8 < Y) != 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = base.I64_extend_i32_s(cA) * base.I64_extend_i32_s(int32(7))
	*(*uint32)(unsafe.Add(a, uint32(a7))) = uint32(bq)
	if uint64(bq-2147483648) < 18446744069414584320 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = a9 + ba
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bb
	if base.B2i32(ba < 0)^base.B2i32(bb < a9) == 0 {
		w = n
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
D:
	cf = 57554496
	aF = *(*int32)(unsafe.Add(a, _consts[82]))
	if aF == -1 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aG = aF
	I = 57554500
	J = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = cf + J*384
	aI = 0
	p = 24
	j = aI
	q = aG
	K = I
	L = aI
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = base.B2i32(31 < q) << 2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+(aH+L<<5))))
	if aK == -1 {
		goto af
	}
	N = 0
	aL = aK
	O = aJ + K
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+128+aL<<2)))
	if P == 0 {
		goto ah
	}
	if N < P {
		goto ai
	}
	Q = N
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if aM != -1 {
		N = Q
		aL = aM
		O = O + 4
		goto ag
	}
	k = Q
ak:
	ci = base.B2i32(j < k)
	if j < k {
		goto al
	}
	aN = p
am:
	if j < k {
		goto an
	}
	aO = j
ao:
	if base.B2i32(q < 32)|base.B2i32(k <= j) != 0 {
		r = aN
		R = aO
		goto l
	}
	if p == 5 {
		goto ap
	}
	aP = j
aq:
	aQ = q & 31
	aR = base.B2i32(aQ != 5) | base.B2i32(cg < ch)
	if aR != 0 {
		goto ar
	}
	aS = aP
as:
	if aR != 0 {
		goto at
	}
	aT = p
au:
	r = aT
	R = aS
l:
	aU = L + 1
	aV = *(*int32)(unsafe.Add(a, uint32(aH+aU<<5)))
	if aV != -1 {
		p = r
		j = R
		q = aV
		K = K + 32
		L = aU
		goto ae
	}
	aW = J + 1
	aX = *(*int32)(unsafe.Add(a, uint32(aW*384)+uint32(_consts[82])))
	if aX != -1 {
		goto av
	}
aw:
	aY = r
ax:
	if base.B2i32(aY == 17)|base.B2i32(aE == 1) != 0 {
		l = h
		n = f
		goto c
	}
	goto E
ac:
	aY = 24
	goto ax
af:
	k = 0
	goto ak
ah:
	r = p
	R = j
	goto l
ai:
	Q = P
	goto aj
al:
	aN = q
	goto am
an:
	aO = k
	goto ao
ap:
	aP = k
	goto aq
ar:
	aS = k
	goto as
at:
	aT = aQ
	goto au
av:
	if r == 24 {
		aG = aX
		I = I + 384
		J = aW
		goto ad
	}
	goto aw
F:
	bk = 32
	bl = base.I64_rem_s((bj<<(uint(bk)%64)+4294967296)>>(uint(bk)%64)+1, int64(7))
	if bl < 0 {
		goto ay
	}
	a0 = 1
az:
	U = (base.I32_wrap_i64(bl)+a0)&255 - A
	if U < 0 {
		goto aA
	}
	s = U
aB:
	if s <= 0 {
		l = h
		n = f
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if 7-s < cn {
		l = h
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o - s + 1
	l = s
	n = T
	goto c
ay:
	a0 = 8
	goto az
aA:
	s = U + 7
	goto aB
G:
	a1 = u + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	V = a1
	goto H
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ct+f <= T {
		l = h
		n = f
		goto c
	}
	a4 = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+156))
	m.StepsLeft = c - 1
	bn = m.T0[cv].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, g-1, a4, a4, l2)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	a5 = base.I32_wrap_i64(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cx {
		d = e
		goto a
	}
	bo = 32
	bp = base.I64_rem_s((bn<<(uint(bo)%64)+4294967296)>>(uint(bo)%64)+1, int64(7))
	if bp < 0 {
		goto aD
	}
	a6 = 1
aE:
	W = (a6+base.I32_wrap_i64(bp))&255 - A
	if W < 0 {
		goto aF
	}
	X = W
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o - X + 1
	l = X
	n = a5
	goto c
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = a2 + V
	*(*int32)(unsafe.Add(a, uint32(b+4))) = a3
	if base.B2i32(V < 0)^base.B2i32(a3 < a2) == 0 {
		goto aC
	}
	goto J
aD:
	a6 = 8
	goto aE
aF:
	X = W + 7
	goto aG
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz + 7
	goto ab
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = e
	goto a
}
func Fn24460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aW, c, aX, S, T, aY, k, aZ, g, i, h, E, d, U, a0 int32
	var a1, a2, e, a3, w, F, V, x, a4, W, a5, a6, X, Y, Z, aa int32
	var ab, ac, G, ad, H, ae, a7, af, a8, a9, ba, ag, ah, bb, ai, aj int32
	var ak, al, I, bc, bd, be, am, bf, an, bg, bh, bi, bj, ao, bk, J int32
	var o, bl, bm, bn, p, bo, bp, bq, br, bs, r, bt, ap, aq, ar, y int32
	var K, l, as, at, bu, au, av, aw, z, s, ax, ay, bv, az, aA, aB int32
	var L, t, bw, aC, aD, aE, A, N, n, aF, aG, bx, aH, aI, aJ, B int32
	var u, aK, aL, by, aM, aN, aO, O, bz, bA, bB, bC, P, Q, bD, bE int32
	var C, bF, aP, bG, bH, bI, aQ, bJ, aR, aS, bK, bL, bM, bN, aT, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, q int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var j, f, v, R, aU int64
	var cw, aV float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bD, bK, bM, bP, bR, bV, bZ, b1, b7, b9, ce, cg, cm, co, cq, cs
	_ = cu
	D = 0
	aW = m.G0
	c = aW - 416
	m.G0 = c
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if S < D {
		goto n
	}
	T = S >> 5
o:
	if T == 0 {
		goto p
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 281474976645120
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57581816
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677816
	g = c + 136
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = j
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(g))) = 57577716
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = j
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(k)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 281474976645120
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+280)) = uint8(i)
	h = c + 296
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = f
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(h))) = 57577716
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(h)+56)) = uint16(i)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = v
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(E)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+404)) = v
	d = c + 8
	U = d | 4
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = U
	*(*uint8)(unsafe.Add(a, uint32(c)+412)) = uint8(E)
	m.StepsLeft = b - 1
	Fn24458(m, d, l0, l3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a1 <= 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57581816
	m.StepsLeft = b - 1
	cq = Fn24179(m, h)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cs = Fn24179(m, g)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn23021(m, U)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
s:
	m.G0 = c + 416
	m.StepsLeft = b
	return
n:
	T = aX
	goto o
p:
	m.StepsLeft = b - 1
	Fn24226(m, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
q:
	a2 = m.G0
	e = a2 - 256
	m.G0 = e
	switch l2 {
	case 0:
		w = D
		goto c
	case 1:
		goto t
	default:
	}
	w = 1
c:
	R = *(*int64)(unsafe.Add(a, uint32(d)+72))
	F = base.I32_wrap_i64(int64(uint64(R) >> 16))
	aU = 281470681743360
	if R&aU == aU {
		goto u
	}
	V = base.I32_extend16_s(F)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+728)) = V
	x = 65535
	a4 = base.B2i32(F&x != x)
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(a4)
	if F&x != x {
		goto w
	}
	W = -1
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = W
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if a5 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if a6 <= 0 {
		goto d
	}
	X = 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if Y < X {
		goto y
	}
	Z = Y
z:
	G = Z
	ad = D
A:
	H = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if 0 < H {
		goto B
	}
	af = c + 136
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if base.B2i32(a8 == 0) == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = ai
	aj = w & 1
	if aj != 0 {
		goto D
	}
	ak = bb
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ak
	if aj != 0 {
		goto F
	}
	al = G
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = al
	I = -1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = I
	bc = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+203)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+47)) = uint8(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	am = 0
	bf = be & base.B2i32(bc == am)
	*(*uint8)(unsafe.Add(a, uint32(l1)+45)) = uint8(bf)
	an = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if am < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = ad
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = ao
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bk)
	J = ao
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = J
	o = e + 192
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, o, d, 256)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	p = e + 128
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32, int32, int32))(m, p, d, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if br == 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = -1
	m.StepsLeft = b - 1
	Fn23004(m, l1+372)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bY)
J:
	m.StepsLeft = b - 1
	bZ = Fn23027(m, l1+520, e+192)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b1 = Fn23027(m, l1+648, e+128)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+404)))
	if b3 == 1 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn23004(m, l1+172)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l1+300)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
L:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	if ck == 1 {
		goto M
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	if cl == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
g:
	m.StepsLeft = b - 1
	cm = Fn23021(m, e+128)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	co = Fn23021(m, e+192)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.G0 = e + 256
	goto r
t:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+202)))
	w = a3
	goto c
u:
	V = -1
	goto v
w:
	W = base.I32_extend16_s(base.I32_wrap_i64(R))
	goto x
d:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if aa|ab != 0 {
		goto O
	}
	ac = 1
P:
	G = ab
	ad = ac
	goto A
y:
	Z = X
	goto z
O:
	ac = aa
	goto P
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+712)) = 0
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = H
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	I = a7 + H
	goto e
C:
	if w&1 == 0 {
		goto Q
	}
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ag
	aV = float64(0)
R:
	ah = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = ah
	*(*float64)(unsafe.Add(a, uint32(l1)+712)) = aV
	I = ah
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = a9
	m.StepsLeft = b - 1
	cw = Fn24203(m, af)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aV = cw
	goto R
D:
	ak = ai
	goto E
F:
	al = -1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = an
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if bh != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 1
		J = -1
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+96))
	J = bj
	goto f
I:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+116))
	r = 0
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if ap < r {
		goto S
	}
	aq = ap >> 5
T:
	if aq <= 0 {
		L = r
		goto h
	}
	ar = r
	y = r
	K = r
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	l = Fn23038(m, o, K)
	a = m.M
	b = m.StepsLeft
	switch ar - 1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	as = 39
	z = base.B2i32(l == as)
	s = y + base.B2i32(l != as)
i:
	if uint32(l) < 65536 {
		goto Y
	}
	ax = 2
Z:
	ay = ax + K
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if az < 0 {
		goto aa
	}
	aA = az >> 5
ab:
	if ay < aA {
		ar = z
		y = s
		K = ay
		goto U
	}
	aB = 1
	if uint32(aB) < uint32(z-aB) {
		L = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	L = s
h:
	t = 0
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if aC < t {
		goto ac
	}
	aD = aC >> 5
ad:
	if aD <= 0 {
		O = t
		goto j
	}
	aE = t
	A = t
	N = t
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n = Fn23038(m, p, N)
	a = m.M
	b = m.StepsLeft
	switch aE - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	aF = 39
	B = base.B2i32(n == aF)
	u = A + base.B2i32(n != aF)
k:
	if uint32(n) < 65536 {
		goto ai
	}
	aK = 2
aj:
	aL = aK + N
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if aM < 0 {
		goto ak
	}
	aN = aM >> 5
al:
	if aL < aN {
		aE = B
		A = u
		N = aL
		goto ae
	}
	aO = 1
	if uint32(aO) < uint32(B-aO) {
		O = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	O = u
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = bs + L + O
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32, int32, int32))(m, e - -64, d, 1024)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+72))
	P = int32(*(*int16)(unsafe.Add(a, uint32(e)+68)))
	if P < 0 {
		goto am
	}
	Q = P >> 5
an:
	switch Q - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	m.StepsLeft = b - 1
	aT = Fn23019(m, e, e - -64, 1, Q-2)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bP = Fn23029(m, l1+372, aT)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn23021(m, aT)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
b:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+364)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = bU
	m.StepsLeft = b - 1
	bV = Fn23021(m, e - -64)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto J
S:
	aq = bt
	goto T
l:
	z = aw
	s = y + 1
	goto i
X:
	if l == 39 {
		goto aq
	}
	av = 3
ar:
	aw = av
	goto l
W:
	bu = base.B2i32(l != 39)
	if l != 39 {
		goto as
	}
	au = 3
at:
	z = au
	s = y + bu
	goto i
V:
	if l != 39 {
		goto au
	}
	at = 0
av:
	aw = at
	goto l
au:
	at = 2
	goto av
as:
	au = 2
	goto at
aq:
	av = 2
	goto ar
Y:
	ax = 1
	goto Z
aa:
	aA = bv
	goto ab
ac:
	aD = bw
	goto ad
m:
	B = aJ
	u = A + 1
	goto k
ah:
	if n == 39 {
		goto aw
	}
	aI = 3
ax:
	aJ = aI
	goto m
ag:
	bx = base.B2i32(n != 39)
	if n != 39 {
		goto ay
	}
	aH = 3
az:
	B = aH
	u = A + bx
	goto k
af:
	if n != 39 {
		goto aA
	}
	aG = 0
aB:
	aJ = aG
	goto m
aA:
	aG = 2
	goto aB
ay:
	aH = 2
	goto az
aw:
	aI = 2
	goto ax
ai:
	aK = 1
	goto aj
ak:
	aN = by
	goto al
ap:
	C = l1 + 372
	bF = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if P&2 != 0 {
		goto aC
	}
	aP = bF
aD:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if bG == 39 {
		goto aE
	}
	m.StepsLeft = b - 1
	bM = Fn23027(m, C, e - -64)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
ao:
	m.StepsLeft = b - 1
	bD = Fn23027(m, l1+372, e - -64)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
am:
	Q = bC
	goto an
aC:
	aP = e + 70
	goto aD
aE:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bH&1 != 0 {
		goto aF
	}
aG:
	aQ = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+376)))
	if aR < aQ {
		goto aH
	}
	aS = aR >> 5
aI:
	m.StepsLeft = b - 1
	bK = Fn23018(m, C, aQ, aS, 57581734, 0, -1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
aF:
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(bI)
	goto aG
aH:
	aS = bJ
	goto aI
K:
	q = e - -64
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32, int32, int32))(m, q, d, 768)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b7 = Fn23029(m, l1+172, q)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b9 = Fn23021(m, q)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32, int32, int32))(m, q, d, 512)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn23029(m, l1+300, q)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cg = Fn23021(m, q)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 2
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 3
	goto g
}
func Fn24503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bh, c, bi, j, I, at, bj, J, au, bk, bl, bm, bn, K, t int32
	var bo, av, L, N, bp, aw, f, O, bq, u, br, ax, bs, P, d, bt int32
	var v, bu, ay, az, bv, bw, bx, by, k, w, aA, x, bz, bA, bB, bC int32
	var bD, Q, bE, R, bF, y, bG, S, aB, aC, e, bH, aD, l, bI, z int32
	var bJ, aE, aF, bK, bL, bM, bN, n, A, aG, bO, bP, bQ, bR, bS, T int32
	var U, aH, V, B, aI, aJ, W, X, bT, g, aK, bU, C, bV, Y, Z int32
	var r, aL, aM, s, aa, bW, aN, aO, ab, bX, bY, ac, ad, aP, ae, aQ int32
	var aR, aS, D, aT, aU, aV, af, ag, ah, ai, aW, bZ, b0, o, E, F int32
	var h, b1, aX, aY, aj, aZ, a0, b2, a1, b3, b4, ak, a2, b5, b6, b7 int32
	var b8, a3, i, b9, p, a4, a5, al, a6, ca, a7, a8, cb, am, cc, G int32
	var an, a9, ba, ao, ap, aq, H, bb, ar, as, bc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, bd, dt, du, dv, dw, be, dx int32
	var bf, dy, dz, dA int32
	var bg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bz, bB, bO, bQ, cd, cf, ch, cj, cl, cn, cp, cr, ct, cv, cx
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cz, cB, cD, cF, cH, cJ, cL, cN, cP, cR, cT, cV, cX, cZ, c1, c3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c5, c7, c9, db, dd, df, dh, dj, dl, dn, dp, dr, dt, dv, dz
	q = 0
	bh = m.G0
	c = bh - 688
	m.G0 = c
	bi = m.G0
	j = bi - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if at&17 != 0 {
		J = q
		goto d
	}
	if at&2 != 0 {
		J = I + 6
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	J = bj
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J + au<<1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bl = Fn23011(m, c+624, 0, j+12, bk-au)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bm
	m.G0 = j + 16
	bn = *(*int32)(unsafe.Add(a, uint32(c)+632))
	K = int32(*(*int16)(unsafe.Add(a, uint32(c)+628)))
	if K < 0 {
		goto u
	}
	t = K >> 5
v:
	if t <= 0 {
		f = q
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if K&2 != 0 {
		goto w
	}
	av = bo
x:
	L = av
	N = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bp == 45 {
		f = N
		goto e
	}
	aw = N + 1
	if t != aw {
		L = L + 2
		N = aw
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
A:
	m.StepsLeft = b - 1
	dz = Fn23021(m, c+624)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.G0 = c + 688
	m.StepsLeft = b
	return
B:
	O = c + 568
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(O))) = c + 577
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = u
	br = *(*int32)(unsafe.Add(a, uint32(c)+568))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = u
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+628)))
	if ax&17 != 0 {
		P = u
		goto f
	}
	if ax&2 != 0 {
		P = c + 630
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+640))
	P = bs
f:
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = P
	d = c + 16
	bt = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	v = *(*int32)(unsafe.Add(a, uint32(c+564)))
	if v == 0 {
		goto C
	}
	ay = -1
	az = base.B2i32(f == ay)
	if az&1|base.B2i32(f < ay) != 0 {
		goto g
	}
	if az|1 != 0 {
		goto D
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(v+f<<1))))
	if bv != 0 {
		goto g
	}
	k = f
	w = 8
h:
	if k <= 1023 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	aA = w | -32
F:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 0
i:
	x = c + 508
	m.StepsLeft = b - 1
	bz = Fn21880(m, c+568, d, x)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bB = Fn23021(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+564))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(c)+508))
	if Q == 26 {
		bf = 65811
		goto j
	}
	if 0 < Q {
		bf = Q
		goto j
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 517
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = R
	bF = *(*int32)(unsafe.Add(a, uint32(c)+508))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = R
	y = int32(*(*int16)(unsafe.Add(a, uint32(c)+628)))
	if y&17 != 0 {
		S = q
		goto k
	}
	if y&2 != 0 {
		goto G
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+640))
	S = bG
k:
	aB = 1
	aC = f + aB
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = S + aC<<(uint(aB)%32)
	e = c + 16
	bH = *(*int32)(unsafe.Add(a, uint32(c)+632))
	if y < 0 {
		goto H
	}
	aD = y >> 5
I:
	l = aD - aC
	bI = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	z = *(*int32)(unsafe.Add(a, uint32(c+500)))
	if z == 0 {
		goto J
	}
	aE = -1
	aF = base.B2i32(l == aE)
	if aF&1|base.B2i32(l < aE) != 0 {
		goto l
	}
	if aF|1 != 0 {
		goto K
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(z+l<<1))))
	if bK != 0 {
		goto l
	}
	n = l
	A = 8
m:
	if n <= 1023 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	aG = A | -32
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + 0
n:
	m.StepsLeft = b - 1
	bO = Fn21880(m, c+508, e, c+504)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bQ = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	T = *(*int32)(unsafe.Add(a, uint32(c)+504))
	if T == 26 {
		be = 65811
		goto o
	}
	if 0 < T {
		be = T
		goto o
	}
	U = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 16
	V = c + aH
	B = V + U
	*(*uint8)(unsafe.Add(a, uint32(B)+10)) = uint8(aH)
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(B))) = 57572596
	aJ = U + 12
	if aJ != 480 {
		U = aJ
		goto N
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+568))
	bT = m.G0
	g = bT - 32
	m.G0 = g
	aK = c + 504
	bU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if W < bU {
		i = W
		goto b
	}
	C = g + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	if X == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bV = Fn26286(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bV
P:
	bg = *(*int64)(unsafe.Add(a, uint32(C)))
	Y = 23
	Z = q
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = g + 24
	aL = Y + Z
	aM = 2
	s = base.I32_div_s(aL, aM)
	aa = *(*int32)(unsafe.Add(a, uint32(s<<(uint(aM)%32))+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bW = Fn26286(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bW
S:
	*(*int64)(unsafe.Add(a, uint32(g))) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bg
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aN < ab {
		goto T
	}
	aU = 0
U:
	if aU < aO {
		goto V
	}
	aV = aN
W:
	af = aV
p:
	ag = af
X:
	if ag < 0 {
		goto Y
	}
	if ag == 0 {
		goto Z
	}
	ah = s
	ai = Z
aa:
	if ai < ah {
		Y = ah
		Z = ai
		goto Q
	}
	i = 0
b:
	m.G0 = g + 32
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+504))
	if b9 <= 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
q:
	m.StepsLeft = b - 1
	cf = Fn24089(m, c+484)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ch = Fn24089(m, c+472)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cj = Fn24089(m, c+460)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cl = Fn24089(m, c+448)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cn = Fn24089(m, c+436)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cp = Fn24089(m, c+424)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn24089(m, c+412)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ct = Fn24089(m, c+400)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn24089(m, c+388)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn24089(m, c+376)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cz = Fn24089(m, c+364)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn24089(m, c+352)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cD = Fn24089(m, c+340)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cF = Fn24089(m, c+328)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cH = Fn24089(m, c+316)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cJ = Fn24089(m, c+304)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn24089(m, c+292)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cN = Fn24089(m, c+280)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cP = Fn24089(m, c+268)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cR = Fn24089(m, c+256)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cT = Fn24089(m, c+244)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn24089(m, c+232)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cX = Fn24089(m, c+220)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cZ = Fn24089(m, c+208)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c1 = Fn24089(m, c+196)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c3 = Fn24089(m, c+184)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c5 = Fn24089(m, c+172)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c7 = Fn24089(m, c+160)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c9 = Fn24089(m, c+148)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	db = Fn24089(m, c+136)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dd = Fn24089(m, c+124)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	df = Fn24089(m, c+112)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn24089(m, c+100)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dj = Fn24089(m, c+88)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dl = Fn24089(m, c+76)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dn = Fn24089(m, c - -64)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dp = Fn24089(m, c+52)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dr = Fn24089(m, c+40)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bd = c + 16
	m.StepsLeft = b - 1
	dt = Fn24089(m, bd|12)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dv = Fn24089(m, bd)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
ac:
	m.StepsLeft = b - 1
	Fn21834(m, c+508)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
ad:
	m.StepsLeft = b - 1
	Fn21834(m, c+568)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto A
e:
	if f != t {
		goto B
	}
	goto z
u:
	t = bn
	goto v
w:
	av = c + 630
	goto x
C:
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bu)
	goto i
D:
	if f != -1 {
		k = f
		w = 8
		goto h
	}
	m.StepsLeft = b - 1
	bx = Fn23270(m, v)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = bx
	w = by
	goto h
g:
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto i
E:
	aA = w&31 | k<<5
	goto F
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf
	goto ad
G:
	S = c + 630
	goto k
H:
	aD = bH
	goto I
J:
	bJ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bJ)
	goto n
K:
	if l != -1 {
		n = l
		A = 8
		goto m
	}
	m.StepsLeft = b - 1
	bM = Fn23270(m, z)
	a = m.M
	b = m.StepsLeft
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = bM
	A = bN
	goto m
l:
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bL)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto n
L:
	aG = A&31 | n<<5
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = be
	goto ac
O:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	goto P
Z:
	if uint32(aL+3) < 2 {
		i = 0
		goto b
	}
	aW = s << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[85])))
	o = bZ - b0
	if o <= 40 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 15
	i = o
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto S
T:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = aO
	ad = bX
	aP = ab
	ae = bY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	if ac == 0 {
		af = aQ
		goto p
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if aR < aS {
		goto ag
	}
	if aS < aR {
		af = aQ
		goto p
	}
	D = 1
	aT = aP - D
	if aT != 0 {
		ac = ac - D
		ad = ad + D
		aP = aT
		ae = ae + D
		goto af
	}
	aU = ab
	goto U
ag:
	ag = -1
	goto X
V:
	aV = -1
	goto W
Y:
	ah = Y
	ai = s + 1
	goto aa
ae:
	if o <= 0 {
		i = o
		goto b
	}
	E = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = V + E*12
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(s)
	h = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h != 0 {
		goto ai
	}
aj:
	a3 = E + 1
	if a3 != o {
		E = a3
		goto ah
	}
	i = o
	goto b
ai:
	m.StepsLeft = b - 1
	Fn21834(m, h+52)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < aX {
		goto ak
	}
al:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if b5 != 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn23074(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	goto aj
ak:
	aY = 0
	aj = aY
	aZ = aY
	a0 = aX
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(b2+aj)))
	if a1 != 0 {
		goto ap
	}
	ak = a0
aq:
	a2 = aZ + 1
	if a2 < ak {
		aj = aj + 4
		aZ = a2
		a0 = ak
		goto ao
	}
	goto al
ap:
	m.StepsLeft = b - 1
	Fn23074(m, a1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = b4
	goto aq
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn21884(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto an
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	goto q
ar:
	p = V
	a4 = i
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+508))
	al = int32(*(*int8)(unsafe.Add(a, uint32(p)+10)))
	if al == -1 {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a6 != 0 {
		goto au
	}
	a7 = -1
	if al < 0 {
		am = a7
		goto r
	}
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(p)+8)))
	if a8 < 0 {
		am = a7
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[85])))
	am = cb + a8
r:
	cc = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[86])))
	G = cc
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(an == 0)|base.B2i32(an != a9) != 0 {
		ar = an
		as = a9
		goto t
	}
	ba = 1
	ao = a5 + ba
	ap = G + ba
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if H == 0 {
		ar = H
		as = aq
		goto t
	}
	bb = 1
	if H == aq {
		ao = ao + bb
		ap = ap + bb
		goto av
	}
	ar = H
	as = aq
t:
	if ar-as != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	cd = Fn24081(m, l1+16, p)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto q
ab:
	if i <= 0 {
		goto c
	}
	goto ar
at:
	G = 9104394
	goto s
au:
	ca = *(*int32)(unsafe.Add(a, uint32(a6+52)))
	G = ca
	goto s
aw:
	bc = a4 - 1
	if bc != 0 {
		p = p + 12
		a4 = bc
		goto as
	}
	goto c
	goto c
}
func Fn24520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, d, ac, bj, bk, bl, bm, bn, j, ad, bo, g, bp, c, ae int32
	var y, z, bq, t, br, bs, o, bt, bu, af, ag, p, k, bv, bw, h int32
	var bx, ah, e, by, A, bz, u, ai, aj, bA, ak, al, am, B, bB, C int32
	var n, bC, D, an, E, ao, bD, F, v, G, ap, aq, ar, r, bE, as int32
	var H, bF, at, au, av, aw, bG, I, w, ax, bH, bI, bJ, q, J, bK int32
	var ay, az, bL, aA, bM, bN, bO, bP, aB, bQ, bR, bS, i, f, bT, bU int32
	var aC, aD, bV, bW, bX, bY, bZ, b0, b1, aE, aF, b2, K, aG, aH, b3 int32
	var aI, aJ, b4, L, aK, aL, b5, aM, s, l, aN, N, b6, O, aO, b7 int32
	var b8, b9, aP, aQ, aR, P, ca, aS, cb, cc, Q, aT, cd, ce, cf, aU int32
	var aV, aW, aX, R, cg, S, ch, ci, cj, ck, T, aY, cl, cm, cn, co int32
	var aZ, cp, U, cq, cr, cs, ct, cu, a0, V, a1, a2, cv, a3, cw, cx int32
	var W, a4, cy, cz, cA, a5, cB, cC, a6, a7, X, a8, a9, cD, ba, cE int32
	var cF, Y, bb, cG, cH, cI, bc, bd, Z, be, bf, cJ, aa, cK, cL, cM int32
	var cN, ab, bg, cO, cP, cQ int32
	var bh, cR, cS float64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	_, _, _, _ = bH, bN, bR, cs
	x = 0
	bi = m.G0
	d = bi - 288
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32, int32, int32, int32))(m, ac, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bm {
		goto d
	}
	m.StepsLeft = b - 1
	Fn24221(m, l1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	j = d + 128
	ad = l0 + 4
	m.StepsLeft = b - 1
	bh = Fn24203(m, l1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = l2 + 96
	bp = m.G0
	c = bp - 288
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if ae <= 0 {
		o = x
		goto e
	}
	y = ae - 1
	z = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	t = *(*int32)(unsafe.Add(a, uint32(bq+z)))
	cR = *(*float64)(unsafe.Add(a, uint32(t)+104))
	br = *(*int32)(unsafe.Add(a, uint32(t+4)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	cS = Fn25676(m, bs, base.F64_mul(base.F64_abs(bh), float64(1.0000000000000002)))
	a = m.M
	b = m.StepsLeft
	if base.F64_ge(cS, cR) != 0 {
		o = t
		goto e
	}
	if y != 0 {
		y = y - 1
		z = z + 4
		goto m
	}
	o = t
e:
	if g == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if bt != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+120))
	af = int32(*(*int16)(unsafe.Add(a, uint32(o)+116)))
	if af < 0 {
		goto n
	}
	ag = af >> 5
o:
	if 0 < ag {
		goto p
	}
	i = c + 160
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	f = c + 256
	bT = 2
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if bU == 9 {
		goto q
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aC
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bT)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(i)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bX
r:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bY
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*int64)(unsafe.Add(a, uint32(g))) = c2
b:
	m.StepsLeft = b - 1
	Fn25666(m, c+112, o+4, bh, g, l3)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24086(m, c+4, o+176, l3)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aF
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(b2)
	K = c + 128
	if aE == K {
		goto s
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = K
f:
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = c3
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aJ
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	*(*uint8)(unsafe.Add(a, uint32(j)+68)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	L = c + 24
	if aI == L {
		goto t
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
g:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	s = d + 232
	l = c + 56
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(b6)
	O = c + 65
	if aN == O {
		goto u
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l))) = O
h:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = b8
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = 0
	m.StepsLeft = b - 1
	Fn21834(m, l)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aP {
		goto v
	}
w:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cd != 0 {
		goto x
	}
y:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 0 < aU {
		goto z
	}
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if cl != 0 {
		goto B
	}
C:
	m.G0 = c + 288
	co = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < co {
		goto i
	}
	aZ = d + 8
	m.StepsLeft = b - 1
	Fn24086(m, aZ, d+180, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	U = d + 116
	m.StepsLeft = b - 1
	Fn24276(m, U, aZ, l3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24087(m, l2+336, U)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cs = Fn24089(m, U)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21834(m, d+60)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < a0 {
		goto D
	}
E:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if cy != 0 {
		goto F
	}
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a5 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn24519(m, d+132, l1, l2, a5)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn21834(m, d+232)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if 0 < a6 {
		goto H
	}
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+196)))
	if cG != 0 {
		goto J
	}
K:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if 0 < bc {
		goto L
	}
M:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	if cO == 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+136))
	m.StepsLeft = b - 1
	Fn21884(m, cP)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
d:
	m.G0 = d + 288
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	ag = bu
	goto o
p:
	p = c + 256
	m.StepsLeft = b - 1
	k = Fn23015(m, c+192, o+112)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = m.G0
	h = bw - 80
	m.G0 = h
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bx {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 57611324
	e = h + 16
	by = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	A = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if A == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	u = Fn23270(m, A)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if u <= 1023 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	aj = ai | -32
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + 1
R:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	ak = 1
	al = bA & ak
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if am&ak != 0 {
		goto S
	}
	if al != 0 {
		goto T
	}
	B = 0
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = base.I32_extend16_s(am)
	if C < B {
		goto U
	}
	n = C >> 5
V:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if C&2 != 0 {
		goto W
	}
	D = bC
X:
	an = 0
	if an < n {
		goto Y
	}
	E = an
Z:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if ao&1 != 0 {
		goto aa
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = base.I32_extend16_s(ao)
	if F < 0 {
		goto ab
	}
	v = F >> 5
ac:
	if B < v {
		goto ad
	}
	G = v
ae:
	ap = v - G
	if n < ap {
		goto af
	}
	aq = ap
ag:
	ar = 0
	if ar <= n {
		goto ah
	}
	r = ar
ai:
	if D == 0 {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	as = n & (n >> 31) << 1
	H = D + as
	if E < 0 {
		goto ak
	}
	at = E
al:
	if at != r {
		goto am
	}
	au = 1
	if r == 0 {
		I = au
		goto j
	}
	if F&2 != 0 {
		goto an
	}
	av = bE
ao:
	aw = G<<1 + av
	if aw == H {
		I = au
		goto j
	}
	m.StepsLeft = b - 1
	bG = Fn23281(m, aw, H, r)
	a = m.M
	b = m.StepsLeft
	I = base.B2i32(bG == 0)
j:
	w = I
c:
	ax = base.B2i32(w == 0)
ap:
	m.StepsLeft = b - 1
	bH = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bJ
	if ax != 0 {
		goto k
	}
	q = h + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(J)
	if ay < J {
		goto aq
	}
	az = ay >> 5
ar:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = az
	bL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bL + 20
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	m.StepsLeft = b - 1
	Fn24480(m, q, p, l3)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
l:
	m.G0 = h + 80
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bQ
	cT = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*int64)(unsafe.Add(a, uint32(g))) = cV
	m.StepsLeft = b - 1
	bR = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
N:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	goto l
O:
	bz = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bz)
	goto R
P:
	aj = ai&31 | u<<5
	goto Q
k:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto l
T:
	m.StepsLeft = b - 1
	bN = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bP
	goto k
S:
	ax = base.B2i32(al == 0)
	goto ap
U:
	n = bB
	goto V
W:
	D = h + 22
	goto X
Y:
	E = n
	goto Z
aa:
	w = 0
	goto c
ab:
	v = bD
	goto ac
ad:
	G = B
	goto ae
af:
	aq = n
	goto ag
ah:
	r = aq
	goto ai
aj:
	w = base.B2i32(r == 0)
	goto c
ak:
	m.StepsLeft = b - 1
	bF = Fn23270(m, H+as)
	a = m.M
	b = m.StepsLeft
	at = bF
	goto al
am:
	w = 0
	goto c
an:
	av = k + 6
	goto ao
aq:
	az = bK
	goto ar
q:
	cW = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	goto r
s:
	aG = d + 148
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aG
	aH = aF << 2
	if aH == 0 {
		goto f
	}
	base.MemoryCopy(m, aG, K, aH)
	goto f
t:
	aK = d + 200
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aK
	aL = aJ << 2
	if aL == 0 {
		goto g
	}
	base.MemoryCopy(m, aK, L, aL)
	goto g
u:
	aO = d + 241
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if N == 0 {
		goto h
	}
	base.MemoryCopy(m, aO, O, N)
	goto h
v:
	aQ = 0
	aR = aP
	P = aM
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ca+P)))
	if aS != 0 {
		goto at
	}
	Q = aR
au:
	aT = aQ + 1
	if aT < Q {
		aQ = aT
		aR = Q
		P = P + 4
		goto as
	}
	goto w
at:
	m.StepsLeft = b - 1
	Fn23074(m, aS)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = cc
	goto au
x:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn21884(m, ce)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto y
z:
	aV = 0
	aW = aU
	aX = aV
	R = aV
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	S = *(*int32)(unsafe.Add(a, uint32(cg+R)))
	if S != 0 {
		goto aw
	}
	T = aW
ax:
	aY = aX + 1
	if aY < T {
		aW = T
		aX = aY
		R = R + 4
		goto av
	}
	goto A
aw:
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+112))
	T = ck
	goto ax
B:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	Fn21884(m, cm)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto C
D:
	V = 0
	a1 = a0
	a2 = x
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv+V)))
	if a3 != 0 {
		goto az
	}
	W = a1
aA:
	a4 = a2 + 1
	if a4 < W {
		V = V + 4
		a1 = W
		a2 = a4
		goto ay
	}
	goto E
az:
	m.StepsLeft = b - 1
	Fn23074(m, a3)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = cx
	goto aA
F:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn21884(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto G
H:
	a7 = 0
	X = a7
	a8 = a6
	a9 = a7
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+188))
	ba = *(*int32)(unsafe.Add(a, uint32(cD+X)))
	if ba != 0 {
		goto aC
	}
	Y = a8
aD:
	bb = a9 + 1
	if bb < Y {
		X = X + 4
		a8 = Y
		a9 = bb
		goto aB
	}
	goto I
aC:
	m.StepsLeft = b - 1
	Fn23074(m, ba)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+184))
	Y = cF
	goto aD
J:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.StepsLeft = b - 1
	Fn21884(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto K
L:
	bd = 0
	Z = bd
	be = bc
	bf = bd
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+136))
	aa = *(*int32)(unsafe.Add(a, uint32(cJ+Z)))
	if aa != 0 {
		goto aF
	}
	ab = be
aG:
	bg = bf + 1
	if bg < ab {
		Z = Z + 4
		be = ab
		bf = bg
		goto aE
	}
	goto M
aF:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+132))
	ab = cN
	goto aG
}
func Fn25479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a2, l, a3, j, a4, X, a5, n, a6, H, a7, t, Y, Z, a8 int32
	var a9, ba, bb, bc, c, bd, aa, be, d, bf, I, bg, u, ab, ac, bh int32
	var ad, v, bi, bj, bk, bl, bm, g, ae, af, bn, bo, ag, bp, bq, br int32
	var bs, bt, ah, bu, bv, bw, bx, by, bz, bA, e, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, p, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS, bT int32
	var bU, bV, J, bW, bX, ai, bY, bZ, aj, ak, al, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, am, b8, b9, ca, cb, an, cc, cd, ce, f, ao, ap, cf int32
	var cg, aq, ar, as, ch, ci, cj, ck, cl, cm, cn, k, at, au, co, cp int32
	var av, cq, cr, cs, ct, K, aw, ax, L, cu, w, cv, N, x, cw, s int32
	var ay, az, cx, y, aA, cy, O, z, P, aB, aC, aD, A, B, cz, aE int32
	var aF, Q, R, C, aG, cA, S, D, aH, cB, cC, cD, cE, cF, cG, h int32
	var aI, aJ, cH, cI, aK, cJ, cK, cL, cM, cN, i, aL, aM, cO, cP, aN int32
	var cQ, cR, cS, cT, cU, cV, aO, aP, cW, aQ, cX, aR, T, cY, U, aS int32
	var cZ, aT, c0, E, F, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, r, dg, dh, di, dj, aU, dk, dl, dm, dn, do, dp int32
	var dq, aV, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, aW, dI, o, aX, V, dJ, G, aY, aZ, dK, dL, dM, dN int32
	var a0, a1 int64
	var dO, dP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9, bk, br, bW, bY, cj, cm, cs, cC, cE, cL, cT, dp, dv, dx, dz
	_, _, _, _ = dB, dD, dF, dL
	W = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = m.G0
	j = a3 - 80
	m.G0 = j
	m.StepsLeft = b - 1
	Fn23004(m, l4)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	switch l2 - 1 {
	case 0:
		goto p
	case 1, 3:
		goto q
	default:
	}
b:
	m.G0 = j + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
q:
	bc = m.G0
	c = bc - 880
	m.G0 = c
	m.StepsLeft = b - 1
	Fn23004(m, l4)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn26028(m, l1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if aa != 0 {
		goto r
	}
s:
	m.G0 = c + 880
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(dH) {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn26028(m, l1)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	o = j + 16
	aX = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	V = *(*int32)(unsafe.Add(a, uint32(j+aX)))
	if V == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	G = Fn23270(m, V)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if G <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	aZ = aY | -32
v:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G + 1
w:
	m.StepsLeft = b - 1
	Fn25472(m, l, o, l4)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dL = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dN
	goto b
p:
	m.StepsLeft = b - 1
	X = Fn26028(m, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	n = j + 16
	a6 = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25677816
	H = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if H == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	t = Fn23270(m, H)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if t <= 1023 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	Z = Y | -32
z:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t + 1
A:
	m.StepsLeft = b - 1
	Fn25472(m, l, n, l4)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn23021(m, n)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	goto b
x:
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(a7)
	goto A
y:
	Z = Y&31 | t<<5
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = aa
	d = c + 816
	bf = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	I = *(*int32)(unsafe.Add(a, uint32(c+812)))
	if I == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	u = Fn23270(m, I)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if u <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	ac = ab | -32
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 1
E:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+812))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh
	ad = *(*int32)(unsafe.Add(a, uint32(l)+208))
	if l2 == 2 {
		goto F
	}
	v = 8
G:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+40))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, d, v, l4)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(bm) <= 31 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	dF = Fn23021(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto s
B:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bg)
	goto E
C:
	ac = ab&31 | u<<5
	goto D
F:
	v = 1
	goto G
H:
	g = c + 672
	ae = c + 736
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	if ae == af {
		goto J
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 32
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+208))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32, float64, int32) int32)(m, ag, d, l3, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(bt) < 32 {
		goto c
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = ah
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l1, l3, ah, c+664, c+660, c+668)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+668))
	if 0 < bx {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if by != 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+48))
	m.StepsLeft = b - 1
	e = m.T0[bA].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bC = Fn26044(m, e, 57607492, 57589372, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bE = Fn26044(m, e, 57607492, 57604232, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bG = Fn26044(m, e, 57607492, 57602336, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bI = Fn26044(m, e, 57607492, 57618048, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto k
	}
e:
	p = c + 400
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(p))) = 57610268
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a0
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+60))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, float64, int32, int32) int32)(m, e, l3, 1, p)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto l
	}
	dO = *(*float64)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(base.F64_sub(l3, dO), float64(1.58976e+10)) == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if bP != 0 {
		ai = W
		goto L
	}
l:
	q = c + 80
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(q))) = 57610268
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = a1
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32, float64, int32, int32) int32)(m, e, l3, 0, q)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		J = 1
		goto m
	}
	dP = *(*float64)(unsafe.Add(a, uint32(q)+8))
	if base.F64_lt(base.F64_sub(dP, l3), float64(1.58976e+10)) == 0 {
		J = 1
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	J = base.B2i32(bV == 0)
m:
	m.StepsLeft = b - 1
	bW = Fn25610(m, q)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ai = J
L:
	m.StepsLeft = b - 1
	bY = Fn25610(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	an = ai
M:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if an == 0 {
		goto j
	}
	f = c + 336
	ao = c + 400
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	if ao == ap {
		goto N
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ao
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 128
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+208))
	ar = 2
	if l2 == ar {
		goto P
	}
	as = 16
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+48))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, aq, d, as, l3, f)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 32 <= uint32(cl) {
		goto R
	}
S:
	m.StepsLeft = b - 1
	cE = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
j:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(cG) {
		goto c
	}
	h = c + 80
	aI = c + 400
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677816
	if aI == aJ {
		goto T
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 128
U:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+208))
	cJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+36))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, g, v, h)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if 32 <= uint32(cN) {
		goto V
	}
W:
	m.StepsLeft = b - 1
	dB = Fn23021(m, h)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	dD = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto I
J:
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bn)
	goto K
k:
	aj = c + 664
	ak = c + 660
	al = c + 668
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, base.F64_add(l3, float64(-1.58976e+10)), 0, aj, ak, al)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if b3 == 0 {
		goto X
	}
	am = W
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+668))
	if b8 <= 0 {
		an = am
		goto M
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+24))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, base.F64_add(l3, float64(1.58976e+10)), 0, aj, ak, al)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	am = base.B2i32(b7 == 0)
	goto Y
N:
	cf = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cf)
	goto O
P:
	as = ar
	goto Q
R:
	m.StepsLeft = b - 1
	cm = Fn23003(m, l4, f, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	k = c + 16
	at = c + 80
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677816
	if at == au {
		goto Z
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = at
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 128
aa:
	av = *(*int32)(unsafe.Add(a, uint32(l)+208))
	cq = *(*int32)(unsafe.Add(a, uint32(av)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+36))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, g, v, k)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	K = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	aw = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if ax&aw != 0 {
		aH = (K ^ -1) & aw
		goto ab
	}
	L = 0
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K < L {
		goto ac
	}
	w = K >> 5
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	N = base.I32_extend16_s(ax)
	if N&2 != 0 {
		goto ae
	}
	x = cv
af:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if N < 0 {
		goto ag
	}
	s = N >> 5
ah:
	ay = 0
	if ay < s {
		goto ai
	}
	az = ay
aj:
	cx = m.G0
	y = cx - 16
	m.G0 = y
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aA&1 != 0 {
		D = 255
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = base.I32_extend16_s(aA)
	if O < 0 {
		goto ak
	}
	z = O >> 5
al:
	if L < z {
		goto am
	}
	P = z
an:
	aB = z - P
	if w < aB {
		goto ao
	}
	aC = aB
ap:
	aD = 0
	if aD <= w {
		goto aq
	}
	A = aD
ar:
	if x != 0 {
		goto as
	}
	B = 0
at:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if O&2 != 0 {
		goto au
	}
	aE = cz
av:
	aF = P<<1 + aE
	if x != 0 {
		goto aw
	}
	Q = 0
ax:
	R = x + Q<<1
	if aF != R {
		goto ay
	}
	if B < 0 {
		goto az
	}
	S = B
aA:
	if A == S {
		goto n
	}
	D = int32(uint32(A-S)>>24) | 1
f:
	m.G0 = y + 16
	aH = base.I32_extend8_s(D)
ab:
	if aH == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	cC = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto S
Z:
	co = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(co)
	goto aa
ac:
	w = cu
	goto ad
ae:
	x = c + 22
	goto af
ag:
	s = cw
	goto ah
ai:
	az = s
	goto aj
ak:
	z = cy
	goto al
am:
	P = L
	goto an
ao:
	aC = w
	goto ap
aq:
	A = aC
	goto ar
as:
	B = az
	goto at
n:
	D = 0
	goto f
au:
	aE = c + 342
	goto av
aw:
	Q = s >> 31 & s
	goto ax
ay:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	m.StepsLeft = b - 1
	aG = Fn23250(m, aF, A, R, B, 65536, C, C, y+12)
	a = m.M
	b = m.StepsLeft
	if aG == C {
		goto n
	}
	D = int32(uint32(aG)>>24) | 1
	goto f
az:
	m.StepsLeft = b - 1
	cA = Fn23270(m, R+Q<<1)
	a = m.M
	b = m.StepsLeft
	S = cA
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn23004(m, l4)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aC
T:
	cH = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cH)
	goto U
V:
	i = c + 16
	aL = c + 336
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25677816
	if aL == aM {
		goto aD
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aL
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 32
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+208))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+404))
	cR = *(*int32)(unsafe.Add(a, uint32(aN)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32, int32) int32)(m, aN, g, cQ, i)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if uint32(cV) < 32 {
		goto o
	}
	aO = 0
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if aP&1 != 0 {
		goto aF
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aQ&1 != 0 {
		E = aO
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = base.I32_extend16_s(aP)
	if aR < 0 {
		goto aG
	}
	T = aR >> 5
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = base.I32_extend16_s(aQ)
	if U < 0 {
		goto aI
	}
	aS = U >> 5
aJ:
	if T != aS {
		E = aO
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U&2 != 0 {
		goto aK
	}
	aT = cZ
aL:
	m.StepsLeft = b - 1
	c0 = Fn23033(m, i, aT, T)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(c0 != 0)
g:
	if base.B2i32(E == 0) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	F = Fn25372(m, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+24))
	m.StepsLeft = b - 1
	m.T0[c5].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, F, base.F64_add(base.F64_add(l3, base.F64_convert_i32_s(c2)), base.F64_convert_i32_s(c3)), 1, c+12, c+8, c+668)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	m.StepsLeft = b - 1
	m.T0[c8].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+668))
	if 0 < da {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+664))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if db == dc {
		goto aM
	}
aN:
	df = m.G0
	r = df - 16
	m.G0 = r
	m.StepsLeft = b - 1
	Fn23004(m, l4)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(dh) < 32 {
		goto d
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(di) < 32 {
		goto d
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if uint32(dj) < 32 {
		goto d
	}
	aU = 75680616
	dk = *(*int32)(unsafe.Add(a, _consts[87]))
	if dk != 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, _consts[87]))
	if dl != 0 {
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dm == 0 {
		goto aO
	}
aP:
	do = *(*int32)(unsafe.Add(a, _consts[87]))
	if do != 0 {
		goto i
	}
	dp = 75677140
	dq = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aU
	*(*int32)(unsafe.Add(a, _consts[90])) = dq
	*(*int32)(unsafe.Add(a, _consts[87])) = aU
i:
	m.StepsLeft = b - 1
	aV = Fn25471(m, l, d, g, base.B2i32(l2 == 2), h)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if aV == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aV
	m.StepsLeft = b - 1
	Fn23014(m, l4, 1, r+12, -1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = du
d:
	m.G0 = r + 16
h:
	m.StepsLeft = b - 1
	dz = Fn23021(m, i)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto W
aD:
	cO = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cO)
	goto aE
o:
	m.StepsLeft = b - 1
	dx = Fn23003(m, l4, h, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto h
aF:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = cW & 1
	goto g
aG:
	T = cX
	goto aH
aI:
	aS = cY
	goto aJ
aK:
	aT = c + 822
	goto aL
aR:
	m.StepsLeft = b - 1
	dv = Fn23003(m, l4, h, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto h
aM:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+660))
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dd == de {
		goto aR
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	dn = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(dn)
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn23004(m, l4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto d
t:
	dJ = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(dJ)
	goto w
u:
	aZ = aY&31 | G<<5
	goto v
}
func Fn25723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a1, c, a2, a3, K, a4, a5, v, L, N, a6, ai, w, aj, ak int32
	var a7, al, a8, O, g, am, a9, an, ba, ao, bb, bc, ap, aq, k, ar int32
	var P, o, as, d, x, at, bd, au, be, bf, av, bg, bh, bi, y, bj int32
	var Q, aw, h, ax, R, bk, z, bl, bm, bn, bo, bp, ay, S, T, U int32
	var az, aA, i, f, j, l, V, p, A, bq, aB, aC, aD, W, B, aE int32
	var aF, aG, X, aH, Y, aI, C, D, E, br, aJ, aK, aL, aM, aN, Z int32
	var aO, aa, ab, bs, bt, bu, bv, F, q, aP, ac, ad, bw, ae, aQ, r int32
	var aR, s, t, aS, e, G, aT, bx, aU, by, bz, aV, bA, bB, bC, H int32
	var bD, af, ag, n, ah, aW, I, bE, aX, aY, aZ, bF, bG, a0, bH, J int32
	var bI, bJ, bK int32
	u = 0
	a1 = m.G0
	c = a1 - 32
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a2 <= l1 {
		O = u
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if a3 != 0 {
		goto q
	}
r:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	al = a5
s:
	if al&1 == 0 {
		O = u
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	O = base.B2i32(uint32(a8-5) < 2)
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	am = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(a9+l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(an)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ao = ba + an&1<<2
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bc
	if l1 != 0 {
		h = l3
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ap <= 0 {
		h = l3
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	k = ap
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k <= 0 {
		h = l3
		goto b
	}
	ar = 1
	P = k - ar
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aq+P<<(uint(ar)%32)))))
	if o&64512 != 56320 {
		goto u
	}
	if k == 1 {
		d = o
		x = 0
		goto e
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aq+k<<1-4))))
	if as&64512 != 55296 {
		d = o
		x = P
		goto e
	}
	d = o + as<<10 - 56613888
	x = k - 2
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if at != 0 {
		goto v
	}
w:
	if uint32(d) <= 55295 {
		goto x
	}
	if uint32(d) <= 65535 {
		goto y
	}
	if 1114111 < uint32(d) {
		y = 3796
		goto f
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[91]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+bh<<1)+uint32(_consts[92]))))
	y = d&31 + bi<<2
f:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[92]))))
	Q = bj & 31
z:
	if 22 < Q {
		goto A
	}
	aw = Q
B:
	switch aw & 255 {
	case 0:
		goto C
	case 1, 13:
		goto D
	default:
		k = x
		goto t
	case 7:
		h = l3
		goto b
	}
E:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v <= 0 {
		w = u
		goto l
	}
	L = K
	N = u
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if l1 < a6 {
		w = N
		goto l
	}
	ai = N + 1
	if v != ai {
		L = L + 8
		N = ai
		goto F
	}
	w = v
l:
	aj = v - 1
	if w < aj {
		goto G
	}
	ak = aj
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(K+ak<<3)+4))
	al = a7
	goto s
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 <= l1 {
		goto E
	}
	goto r
G:
	ak = w
	goto H
b:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if ax != 22 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if R < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = R - 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	z = bk + R<<4
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(z)+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	S = bn
	T = bo
I:
	if l2 < l1 {
		ac = T
		ad = S
		goto g
	}
	U = l2 - 1
	if l1 < U {
		goto J
	}
	az = U
K:
	aA = 1
	i = l1
	f = l1
	j = T
	l = -1
	V = S
	p = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 <= f {
		goto M
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	if W == 7 {
		goto N
	}
O:
	if O == 0 {
		goto P
	}
	switch W - 2 {
	case 0:
		goto Q
	default:
	case 11:
		C = 1
		D = l
		E = p
		goto h
	}
P:
	C = W
	D = l
	E = p
h:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[93]))))
	aJ = D
	aK = E
	aL = br
R:
	aM = V << 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+57612208+aL&255))))
	Z = int32(uint32(aN) >> 5)
	if Z != 0 {
		goto S
	}
	aO = 1
T:
	if l2 == f {
		goto U
	}
	aa = Z
V:
	if aa == 0 {
		goto W
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[94]))))
	switch aa - 1 {
	case 0:
		goto X
	case 1:
		F = f
		q = j
		goto d
	case 2:
		goto Y
	case 3:
		goto Z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h = 0
	goto b
D:
	h = 1
	goto b
u:
	d = o
	x = P
	goto e
v:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, bd, d)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if au != 23 {
		Q = au
		goto z
	}
	goto w
a:
	m.StepsLeft = b
	return
x:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[92]))))
	y = d&31 + bf<<2
	goto f
y:
	if uint32(d) < 56320 {
		goto aa
	}
	av = 0
ab:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+av)+uint32(_consts[92]))))
	y = d&31 + bg<<2
	goto f
aa:
	av = 640
	goto ab
A:
	aw = 10
	goto B
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	Fn25727(m, l0, c, h, l1, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ax == 17 {
		goto ac
	}
	ay = 0
ad:
	S = ay & 255
	T = l1
	goto I
ac:
	ay = h + 1
	goto ad
g:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw != l2 {
		goto ae
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ae <= 0 {
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae <= r {
		goto ah
	}
	aR = 1
	s = r + aR
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+r<<(uint(aR)%32)))))
	if t&64512 != 55296 {
		e = t
		G = s
		goto i
	}
	if s == ae {
		e = t
		G = s
		goto i
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+s<<1))))
	if aS&64512 != 56320 {
		e = t
		G = s
		goto i
	}
	e = t<<10 + aS - 56613888
	G = r + 2
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if aT != 0 {
		goto ai
	}
aj:
	if uint32(e) <= 55295 {
		goto ak
	}
	if uint32(e) <= 65535 {
		goto al
	}
	if 1114111 < uint32(e) {
		H = 3796
		goto j
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[91]))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+bB<<1)+uint32(_consts[92]))))
	H = e&31 + bC<<2
j:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[92]))))
	af = bD & 31
am:
	if 22 < af {
		goto an
	}
	ag = af
ao:
	switch ag & 255 {
	case 0, 2:
		goto ap
	case 1, 13:
		goto aq
	default:
		r = G
		goto ag
	case 5:
		n = 3
		goto c
	}
J:
	az = l1
	goto K
ar:
	ac = q
	ad = aP
	goto g
M:
	A = U
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= l1 {
		goto at
	}
	aB = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A+g))))
	if aB<<(uint(aC)%32)&382976 != 0 {
		A = A - aB
		goto as
	}
	aD = aC
au:
	if aD&254 != 20 {
		aJ = l
		aK = p
		aL = l4
		goto R
	}
	ac = j
	ad = V
	goto g
at:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+az))))
	aD = bq
	goto au
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -1
	goto O
Q:
	if l <= f {
		goto av
	}
	aH = l
	Y = p
aw:
	if Y == 13 {
		goto ax
	}
	aI = 2
ay:
	C = aI
	D = aH
	E = Y
	goto h
av:
	B = f
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 1
	if l2 <= B+aE {
		goto aA
	}
	aF = 1
	aG = B + aF
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B+(g+aA)))))
	if base.B2i32(13 < uint32(X))|base.B2i32(aF<<(uint(X)%32)&8195 == 0) != 0 {
		B = aG
		goto az
	}
	aH = aG
	Y = X
	goto aw
aA:
	C = 2
	D = l2
	E = aE
	goto h
ax:
	aI = 5
	goto ay
d:
	aP = aN & 31
	if l2 != f {
		i = F
		f = f + 1
		j = q
		l = aJ
		V = aP
		p = aK
		goto L
	}
	goto ar
S:
	aO = Z
	goto T
U:
	aa = aO
	goto V
W:
	F = i
	q = j
	goto d
n:
	F = i
	q = f
	goto d
Z:
	m.StepsLeft = b - 1
	Fn25727(m, l0, c, ab, j, i)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	F = f
	q = i
	goto d
Y:
	m.StepsLeft = b - 1
	Fn25727(m, l0, c, ab, j, i)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25727(m, l0, c, 4, i, f)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto n
X:
	m.StepsLeft = b - 1
	Fn25727(m, l0, c, ab, j, f)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto n
c:
	ah = l2 - 1
	if l1 < ah {
		goto aB
	}
	aW = ah
aC:
	I = ah
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I <= l1 {
		goto aE
	}
	aX = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I+g))))
	if aX<<(uint(aY)%32)&382976 != 0 {
		I = I - aX
		goto aD
	}
	aZ = aY
aF:
	if aZ&254 != 20 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF <= l2 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	a0 = bG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	J = bH + a0<<4
	*(*uint16)(unsafe.Add(a, uint32(J)+12)) = uint16(ad)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return
ae:
	n = l4
	goto c
af:
	n = l4
	goto c
ap:
	n = ag
	goto c
aq:
	n = 1
	goto c
ah:
	n = l4
	goto c
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, bx, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aU != 23 {
		af = aU
		goto am
	}
	goto aj
ak:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[92]))))
	H = e&31 + bz<<2
	goto j
al:
	if uint32(e) < 56320 {
		goto aG
	}
	aV = 0
aH:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+aV)+uint32(_consts[92]))))
	H = e&31 + bA<<2
	goto j
aG:
	aV = 640
	goto aH
an:
	ag = 10
	goto ao
aB:
	aW = l1
	goto aC
aE:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aW+g))))
	aZ = bE
	goto aF
o:
	m.StepsLeft = b - 1
	Fn25727(m, l0, c, n&255, l2, l2)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn25732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, c2, e, c3, c4, a9, s, ba, bb, ak, c5, c6, al, c7, bc, c8 int32
	var c9, da, bd, be, bf, db, am, an, dc, bg, ao, bh, dd, bi, l, de int32
	var df, dg, dh, di, dj, dk, dl, dm, n, dn, do, ap, dp, dq, bj, dr int32
	var ds, bk, dt, du, bl, dv, dw, dx, dy, dz, dA, dB, dC, dD, bm, dE int32
	var dF, bn, dG, dH, bo, K, aq, S, dI, bp, dJ, ar, X, f, dK, dL int32
	var dM, dN, bq, br, L, dO, as, at, dP, au, bs, t, bt, bu, bv, C int32
	var c, dQ, bw, dR, dS, dT, Y, dU, dV, bx, dW, dX, dY, Z, u, j int32
	var d, v, by, dZ, bz, bA, d0, d1, bB, bC, d2, bD, bE, T, bF, bG int32
	var av, bH, bI, bJ, p, bK, bL, d3, d4, d5, bM, d6, d7, d8, d9, ea int32
	var aw, ax, bN, bO, aa, bP, bQ, eb, ec, bR, bS, ay, bT, ed, bU, ee int32
	var ef, eg, bV, eh, az, ab, bW, ei, bX, bY, D, aA, bZ, ej, aB, aC int32
	var ek, aD, b0, w, b1, b2, b3, E, q, b4, el, b5, aE, k, ac, b6 int32
	var em, en, eo, ep, eq, er, b7, ad, es, b8, b9, aF, aG, ca, aH, et int32
	var aI, aJ, U, cb, ae, eu, ev, cc, N, O, ew, aK, aL, ex, aM, cd int32
	var x, ce, cf, cg, F, P, ch, ey, ez, aN, eA, eB, aO, ci, cj, ck int32
	var eC, cl, cm, cn, co, eD, af, cp, cq, eE, cr, cs, G, eF, aP, aQ int32
	var eG, aR, ct, y, cu, cv, cw, H, aS, cx, eH, eI, eJ, B, cy, eK int32
	var cz, eL, eM, eN, eO, cA, eP, g, eQ, V, Q, aT, aU, eR, aV, aW int32
	var eS, aX, cB, z, cC, cD, cE, I, h, cF, ag, eT, cG, eU, eV, eW int32
	var ah, eX, eY, eZ, e0, e1, e2, e3, R, aY, e4, aZ, a0, e5, a1, cH int32
	var A, cI, cJ, cK, J, i, cL, a2, e6, cM, e7, e8, e9, ai, fa, fb int32
	var fc, fd, fe, ff, fg, cN, a3, cO, W, fh, fi, fj, fk, fl, cP, cQ int32
	var cR, fm, fn, cS int32
	var a4, a5, a6, a7 int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, o, aj, r float64
	_, _, _, _, _, _, _, _, _, _, _, _ = c3, dL, d0, ef, eA, eN, eY, e2, fb, ff, fh, fj
	a8 = 0
	c2 = m.G0
	e = c2 - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a8
	m.StepsLeft = b - 1
	c3 = Fn22936(m, l2+12)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9&16 != 0 {
		goto E
	}
	ar = a9
	X = a8
F:
	if ar&128 != 0 {
		goto G
	}
	az = ar
	ab = X
H:
	if az&256 != 0 {
		goto I
	}
	af = ab
	cp = az
J:
	if cp&64 == 0 {
		B = af
		goto s
	}
	cq = 0
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cr < cq {
		goto K
	}
	cs = cr >> 5
L:
	G = cq
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs <= G {
		B = af
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aP < 0 {
		goto N
	}
	aQ = aP >> 5
O:
	if uint32(aQ) <= uint32(G) {
		H = 65535
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP&2 != 0 {
		goto P
	}
	aR = eG
Q:
	ct = aR + G<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if y&63488 != 55296 {
		H = y
		goto d
	}
	if y&1024 == 0 {
		goto R
	}
	if G <= 0 {
		H = y
		goto d
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(ct-2))))
	if cw&64512 != 55296 {
		H = y
		goto d
	}
	H = y + cw<<10 - 56613888
d:
	aS = H
S:
	if uint32(aS) < 65536 {
		goto T
	}
	cx = 2
U:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	eI = Fn22920(m, eH, aS)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		G = cx + G
		goto M
	}
	B = af | 64
s:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cy&32 != 0 {
		goto V
	}
	cP = cy
	cQ = B
W:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cQ
	if cP&1073741824 == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	if cR == -1 {
		goto t
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cS = fm | cR
X:
	m.G0 = e + 224
	m.StepsLeft = b
	return cS
a:
	m.StepsLeft = b
	return 0
E:
	s = m.G0
	ba = s + -64
	m.G0 = ba
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	ak = base.I32_extend16_s(bb)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bb&17 != 0 {
		al = 0
		goto u
	}
	if ak&2 != 0 {
		al = l1 + 6
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = c6
u:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak < 0 {
		goto Y
	}
	bc = ak >> 5
Z:
	m.StepsLeft = b - 1
	c8 = Fn22924(m, c5, al, bc, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bd < 0 {
		goto aa
	}
	be = bd >> 5
ab:
	if c8 != be {
		goto ac
	}
	bf = 268435456
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if am < 0 {
		goto ad
	}
	an = am >> 5
ae:
	if an <= 0 {
		S = bf
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if am&2 != 0 {
		goto af
	}
	bg = dc
ag:
	ao = bg
	bh = an
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if uint32(dd) < 128 {
		goto ai
	}
	l = s + -28
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l))) = a4
	m.StepsLeft = b - 1
	Fn25744(m, l1, 208, l, l3)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < df {
		goto aj
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if base.B2i32(dg|(dh|(di|(dj|(dk|(dl|dm))))) == 0) == 0 {
		goto ak
	}
	n = s + -56
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(n))) = a5
	m.StepsLeft = b - 1
	Fn25744(m, l1, 25, n, l3)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < do {
		goto al
	}
	ap = 805306368
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dp <= 0 {
		goto am
	}
	bj = 0
an:
	if bj != 0 {
		K = ap
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dr <= 0 {
		goto ao
	}
	bk = 0
ap:
	if bk != 0 {
		K = ap
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dt <= 0 {
		goto aq
	}
	bl = 0
ar:
	if bl != 0 {
		K = ap
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dv|(dw|(dx|(dy|(dz|(dA|dB))))) == 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dC <= 0 {
		goto as
	}
	bm = 0
at:
	if bm != 0 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dE <= 0 {
		goto au
	}
	bn = 0
av:
	if bn != 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dG <= 0 {
		goto aw
	}
	bo = 0
ax:
	if bo != 0 {
		goto k
	}
	K = 1073741824
j:
	aq = K
v:
	S = aq
m:
	m.G0 = ba - -64
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = S
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dI < S {
		goto ay
	}
	bp = 0
az:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = dJ
	X = bp
	goto F
Y:
	bc = c7
	goto Z
aa:
	be = da
	goto ab
ac:
	S = 1610612736
	goto m
ad:
	an = db
	goto ae
af:
	bg = l1 + 6
	goto ag
ai:
	bi = bh - 1
	if bi != 0 {
		ao = ao + 2
		bh = bi
		goto ah
	}
	S = bf
	goto m
aj:
	aq = 1610612736
	goto v
ak:
	aq = 536870912
	goto v
al:
	K = 1610612736
	goto j
am:
	dq = *(*int32)(unsafe.Add(a, uint32(s+-36)))
	bj = int32(uint32(dq)>>12) & 1
	goto an
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(s+-44)))
	bk = int32(uint32(ds)>>9) & 1
	goto ap
aq:
	du = *(*int32)(unsafe.Add(a, uint32(s+-44)))
	bl = int32(uint32(du)>>23) & 1
	goto ar
k:
	K = 1342177280
	goto j
as:
	dD = *(*int32)(unsafe.Add(a, uint32(s+-56)))
	bm = int32(uint32(dD)>>8) & 1
	goto at
au:
	dF = *(*int32)(unsafe.Add(a, uint32(s+-56)))
	bn = int32(uint32(dF)>>14) & 1
	goto av
aw:
	dH = *(*int32)(unsafe.Add(a, uint32(s+-56)))
	bo = int32(uint32(dH)>>6) & 1
	goto ax
ay:
	bp = 16
	goto az
G:
	f = e + 72
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a6
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e + 124
	m.StepsLeft = b - 1
	dL = Fn22936(m, f)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bq < 0 {
		goto aA
	}
	br = bq >> 5
aB:
	if 0 < br {
		goto aC
	}
aD:
	T = 0
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = 2
	av = base.I32_div_s(bF, bG)
	if bF < bG {
		ay = T
		goto w
	}
	bH = 3
	bI = av & bH
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bH) <= uint32(av-1) {
		goto aE
	}
	bN = T
	bO = T
aF:
	aa = bJ + bO<<3
	bP = bN
	bQ = bI
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	bR = eb + bP - ec
	bS = bQ - 1
	if bS != 0 {
		aa = aa + 8
		bP = bR
		bQ = bS
		goto aG
	}
	ay = bR
w:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bT != 0 {
		goto aH
	}
	bU = 0
aI:
	m.StepsLeft = b - 1
	Fn22903(m, l2+12, f)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ef = Fn22907(m, f)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if 1 < bU+ay {
		goto aJ
	}
	bV = X
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = eh
	ab = bV
	goto H
aA:
	br = dN
	goto aB
aC:
	L = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if as < 0 {
		goto aM
	}
	at = as >> 5
aN:
	if uint32(at) <= uint32(L) {
		C = 65535
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if as&2 != 0 {
		goto aO
	}
	au = dP
aP:
	bs = au + L<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if t&63488 != 55296 {
		C = t
		goto e
	}
	if t&1024 == 0 {
		goto aQ
	}
	if L <= 0 {
		C = t
		goto e
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bs-2))))
	if bv&64512 != 55296 {
		C = t
		goto e
	}
	C = t + bv<<10 - 56613888
e:
	c = C
aR:
	if uint32(c) <= 55295 {
		goto aS
	}
	if uint32(c) <= 65535 {
		goto aT
	}
	if 1114111 < uint32(c) {
		Y = 4876
		goto n
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[79]))))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+dS<<1)+uint32(_consts[80]))))
	Y = c&31 + dT<<2
n:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[80]))))
	if dU&31 == 9 {
		goto aU
	}
aV:
	if uint32(c) < 65536 {
		goto aW
	}
	bB = 2
aX:
	bC = bB + L
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bD < 0 {
		goto aY
	}
	bE = bD >> 5
aZ:
	if bC < bE {
		L = bC
		goto aL
	}
	goto aD
aM:
	at = dO
	goto aN
aO:
	au = l1 + 6
	goto aP
aQ:
	bt = L + 1
	if bt == at {
		C = t
		goto e
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(au+bt<<1))))
	if bu&64512 != 56320 {
		C = t
		goto e
	}
	c = t<<10 + bu - 56613888
	goto aR
aS:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[80]))))
	Y = c&31 + dQ<<2
	goto n
aT:
	if uint32(c) < 56320 {
		goto a0
	}
	bw = 0
a1:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bw)+uint32(_consts[80]))))
	Y = c&31 + dR<<2
	goto n
a0:
	bw = 640
	goto a1
aU:
	cT = float64(-1.23456789e+08)
	if uint32(c) <= 55295 {
		goto a2
	}
	if uint32(c) <= 65535 {
		goto a3
	}
	if 1114111 < uint32(c) {
		Z = 4876
		goto o
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[79]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+dX<<1)+uint32(_consts[80]))))
	Z = c&31 + dY<<2
o:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[80]))))
	j = int32(uint32(u) >> 6)
	if j == 0 {
		aj = cT
		goto p
	}
	if uint32(u) <= 703 {
		goto a4
	}
	if uint32(u) <= 1343 {
		goto a5
	}
	if uint32(u) <= 11263 {
		goto a6
	}
	if uint32(u) <= 30719 {
		goto a7
	}
	if uint32(u) <= 49151 {
		goto a8
	}
	if uint32(u) <= 51455 {
		goto a9
	}
	if uint32(u) <= 52991 {
		goto ba
	}
	if 54015 < uint32(u) {
		aj = cT
		goto p
	}
	bA = 1
	aj = base.F64_div(base.F64_convert_i32_u(j<<(uint(bA)%32)&6|bA), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(j-828)>>2))%32)))
p:
	r = aj
b:
	m.StepsLeft = b - 1
	d0 = Fn22900(m, f, c-base.I32_trunc_sat_f64_s(r))
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aV
a2:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[80]))))
	Z = c&31 + dV<<2
	goto o
a3:
	if uint32(c) < 56320 {
		goto bb
	}
	bx = 0
bc:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bx)+uint32(_consts[80]))))
	Z = c&31 + dW<<2
	goto o
bb:
	bx = 640
	goto bc
a4:
	r = base.F64_convert_i32_u(j - 1)
	goto b
a5:
	r = base.F64_convert_i32_u(j - 11)
	goto b
a6:
	r = base.F64_convert_i32_u(j - 21)
	goto b
a7:
	r = base.F64_div(base.F64_convert_i32_s(int32(uint32(j)>>4)-12), base.F64_convert_i32_u(j&15+1))
	goto b
a8:
	cU = base.F64_convert_i32_u(int32(uint32(j)>>5) - 14)
	d = j & 31
	if uint32(d) < 2 {
		goto bd
	}
	cV = base.F64_mul(cU, float64(10000))
	if uint32(d) < 6 {
		o = cV
		v = d - 2
		goto c
	}
	cW = base.F64_mul(cV, float64(10000))
	if uint32(d) < 10 {
		o = cW
		v = d - 6
		goto c
	}
	cX = base.F64_mul(cW, float64(10000))
	if uint32(d) < 14 {
		o = cX
		v = d - 10
		goto c
	}
	cY = base.F64_mul(cX, float64(10000))
	if uint32(d) < 18 {
		o = cY
		v = d - 14
		goto c
	}
	cZ = base.F64_mul(cY, float64(10000))
	if uint32(d) < 22 {
		o = cZ
		v = d - 18
		goto c
	}
	c0 = base.F64_mul(cZ, float64(10000))
	if uint32(d) < 26 {
		o = c0
		v = d - 22
		goto c
	}
	c1 = base.F64_mul(c0, float64(10000))
	if uint32(d) < 30 {
		o = c1
		v = d - 26
		goto c
	}
	o = base.F64_mul(c1, float64(10000))
	v = d - 30
c:
	switch v - 1 {
	case 0:
	case 1:
		goto be
	case 2:
		goto bf
	default:
		aj = o
		goto p
	}
	r = base.F64_mul(o, float64(10))
	goto b
be:
	r = base.F64_mul(o, float64(100))
	goto b
bf:
	r = base.F64_mul(o, float64(1000))
	goto b
bd:
	o = cU
	v = d + 2
	goto c
a9:
	by = 2
	dZ = *(*int32)(unsafe.Add(a, uint32(j&3<<(uint(by)%32))+uint32(_consts[95])))
	r = base.F64_convert_i32_u(dZ * (int32(uint32(j)>>(uint(by)%32)) - 191))
	goto b
ba:
	bz = 1
	r = base.F64_div(base.F64_convert_i32_u(j<<(uint(bz)%32)&6|bz), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(j-804)>>2))%32)))
	goto b
aW:
	bB = 1
	goto aX
aY:
	bE = d2
	goto aZ
aE:
	p = bJ
	bK = T
	bL = T
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	d4 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	d5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bM = 4
	d6 = *(*int32)(unsafe.Add(a, uint32(p+bM)))
	d7 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	d8 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ea = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aw = d3 + (d4 + (d5 + (d6 + bK))) - (d7 + (d8 + (d9 + ea)))
	ax = bL + bM
	if av&1073741820 != ax {
		p = p + 32
		bK = aw
		bL = ax
		goto bg
	}
	if bI == 0 {
		ay = aw
		goto w
	}
	bN = aw
	bO = ax
	goto aF
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = ed
	goto aI
aJ:
	bV = X | 128
	goto aK
I:
	bW = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bX < bW {
		goto bh
	}
	bY = bX >> 5
bi:
	if 0 < bY {
		goto bj
	}
bk:
	cn = -1
bl:
	if cn == -1 {
		goto bm
	}
	co = ab | 256
bn:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = co
	cp = eD
	goto J
bh:
	bY = ei
	goto bi
bj:
	D = 0
	aA = bW
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 0
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aB < bZ {
		goto bp
	}
	aC = aB >> 5
bq:
	if uint32(aC) <= uint32(D) {
		E = 65535
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aB&2 != 0 {
		goto br
	}
	aD = ek
bs:
	b0 = aD + D<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if w&63488 != 55296 {
		E = w
		goto f
	}
	if w&1024 == 0 {
		goto bt
	}
	if D <= 0 {
		E = w
		goto f
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b0-2))))
	if b3&64512 != 55296 {
		E = w
		goto f
	}
	E = w + b3<<10 - 56613888
f:
	q = E
bu:
	if base.B2i32(aA&1 == bZ)|base.B2i32(q != 775) == 0 {
		cn = D
		goto bl
	}
	m.StepsLeft = b - 1
	b4 = Fn22072(m, q)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if b4 != 0 {
		goto bv
	}
	b5 = 0
bw:
	if b5 == 0 {
		goto bx
	}
	ci = aA
by:
	if uint32(q) < 65536 {
		goto bz
	}
	cj = 2
bA:
	ck = cj + D
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cl < 0 {
		goto bB
	}
	cm = cl >> 5
bC:
	if ck < cm {
		D = ck
		aA = ci
		goto bo
	}
	goto bk
bp:
	aC = ej
	goto bq
br:
	aD = l1 + 6
	goto bs
bt:
	b1 = D + 1
	if b1 == aC {
		E = w
		goto f
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aD+b1<<1))))
	if b2&64512 != 56320 {
		E = w
		goto f
	}
	q = w<<10 + b2 - 56613888
	goto bu
bv:
	b5 = base.B2i32(b4 != 230)
	goto bw
bx:
	aE = m.G0
	k = aE + -64
	m.G0 = k
	ac = 1
	b6 = q - 105
	if base.B2i32(uint32(b6) <= 3)&base.B2i32(b6 != 2)|(base.B2i32(q == 305)|base.B2i32(q == 567)) != 0 {
		aO = ac
		goto x
	}
	m.StepsLeft = b - 1
	em = Fn23080(m, q, 27)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		aO = ac
		goto x
	}
	eo = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677816
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn25745(m, ep, q, k)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if b7 < 0 {
		goto bD
	}
	ad = b7 >> 5
bE:
	es = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	b9 = base.I32_extend16_s(b8)
	if b9 < 0 {
		goto bF
	}
	aF = b9 >> 5
bG:
	if ad < aF {
		goto bH
	}
	aG = aF
bI:
	ca = 0
	if ca <= ad {
		goto bJ
	}
	aH = ca
bK:
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b8&2 != 0 {
		goto bL
	}
	aI = et
bM:
	if 0|base.B2i32(aH <= 0) != 0 {
		O = aH
		goto y
	}
	aJ = 1
	U = aG
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = 1
	ae = U - cb
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aI+ae<<(uint(cb)%32)))))
	if eu&64512 != 56320 {
		goto bO
	}
	if uint32(U) < 2 {
		N = ae
		goto z
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(aI+U<<1-4))))
	if ev&64512 == 55296 {
		goto bP
	}
	cc = ae
bQ:
	N = cc
z:
	if aJ < 2 {
		O = N
		goto y
	}
	if 0 < N {
		aJ = aJ - 1
		U = N
		goto bN
	}
	O = N
y:
	ew = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if aK < 0 {
		goto bR
	}
	aL = aK >> 5
bS:
	if uint32(aL) <= uint32(O) {
		F = 65535
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aK&2 != 0 {
		goto bT
	}
	aM = ex
bU:
	cd = aM + O<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if x&63488 != 55296 {
		F = x
		goto g
	}
	if x&1024 == 0 {
		goto bV
	}
	if O <= 0 {
		F = x
		goto g
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cd-2))))
	if cg&64512 != 55296 {
		F = x
		goto g
	}
	F = x + cg<<10 - 56613888
g:
	P = F
bW:
	if q != P {
		goto bX
	}
bY:
	aN = 0
A:
	m.StepsLeft = b - 1
	eA = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aO = aN
x:
	m.G0 = k - -64
	ci = aO
	goto by
bD:
	ad = er
	goto bE
bF:
	aF = es
	goto bG
bH:
	aG = ad
	goto bI
bJ:
	aH = aG
	goto bK
bL:
	aI = aE + -58
	goto bM
bO:
	N = ae
	goto z
bP:
	cc = U - 2
	goto bQ
bR:
	aL = ew
	goto bS
bT:
	aM = aE + -58
	goto bU
bV:
	ce = O + 1
	if ce == aL {
		F = x
		goto g
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aM+ce<<1))))
	if cf&64512 != 56320 {
		F = x
		goto g
	}
	P = x<<10 + cf - 56613888
	goto bW
bX:
	ch = P - 105
	if base.B2i32(uint32(ch) <= 3)&base.B2i32(ch != 2)|(base.B2i32(P == 305)|base.B2i32(P == 567)) != 0 {
		aN = ac
		goto A
	}
	m.StepsLeft = b - 1
	ey = Fn23080(m, P, 27)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 0 {
		aN = ac
		goto A
	}
	goto bY
bz:
	cj = 1
	goto bA
bB:
	cm = eC
	goto bC
bm:
	co = ab
	goto bn
K:
	cs = eE
	goto L
N:
	aQ = eF
	goto O
P:
	aR = l1 + 6
	goto Q
R:
	cu = G + 1
	if cu == aQ {
		H = y
		goto d
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aR+cu<<1))))
	if cv&64512 != 56320 {
		H = y
		goto d
	}
	aS = y<<10 + cv - 56613888
	goto S
T:
	cx = 1
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25677816
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(eK)
	cz = *(*int32)(unsafe.Add(a, _consts[96]))
	eL = *(*int32)(unsafe.Add(a, uint32(cz)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32, int32) int32)(m, cz, l1, e+8, l3)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cA = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = e + 72
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a7
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(eQ)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e + 124
	if cA < 0 {
		goto bZ
	}
	V = cA >> 5
b0:
	if V <= 0 {
		W = B
		goto l
	}
	Q = 0
	aT = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = e + 8
	eR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(aU)+4)))
	if aV < 0 {
		goto b2
	}
	aW = aV >> 5
b3:
	if uint32(aW) <= uint32(Q) {
		I = 65535
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if aV&2 != 0 {
		goto b4
	}
	aX = eS
b5:
	cB = aX + Q<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	if z&63488 != 55296 {
		I = z
		goto h
	}
	if z&1024 == 0 {
		goto b6
	}
	if Q <= 0 {
		I = z
		goto h
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cB-2))))
	if cE&64512 != 55296 {
		I = z
		goto h
	}
	I = z + cE<<10 - 56613888
h:
	h = I
b7:
	if uint32(h) < 65536 {
		goto b8
	}
	cF = 2
b9:
	ag = cF + Q
	if uint32(h) <= 55295 {
		goto ca
	}
	if uint32(h) <= 65535 {
		goto cb
	}
	if 1114111 < uint32(h) {
		ah = 4876
		goto q
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[79]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+eV<<1)+uint32(_consts[80]))))
	ah = h&31 + eW<<2
q:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[80]))))
	if eX&31 != 6 {
		cN = ag
		goto B
	}
	if aT == 0 {
		a3 = ag
		cO = h
		goto C
	}
	m.StepsLeft = b - 1
	eY = Fn22900(m, g, aT)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e0 = Fn22920(m, g, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	e2 = Fn22900(m, g, h)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if V <= ag {
		W = B
		goto l
	}
	R = ag
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = e + 8
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(aY)+4)))
	if aZ < 0 {
		goto cd
	}
	a0 = aZ >> 5
ce:
	if uint32(a0) <= uint32(R) {
		J = 65535
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if aZ&2 != 0 {
		goto cf
	}
	a1 = e5
cg:
	cH = a1 + R<<1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if A&63488 != 55296 {
		J = A
		goto i
	}
	if A&1024 == 0 {
		goto ch
	}
	if R <= 0 {
		J = A
		goto i
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cH-2))))
	if cK&64512 != 55296 {
		J = A
		goto i
	}
	J = A + cK<<10 - 56613888
i:
	i = J
ci:
	if uint32(i) < 65536 {
		goto cj
	}
	cL = 2
ck:
	a2 = cL + R
	if uint32(i) <= 55295 {
		goto cl
	}
	if uint32(i) <= 65535 {
		goto cm
	}
	if 1114111 < uint32(i) {
		ai = 4876
		goto r
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[79]))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+e8<<1)+uint32(_consts[80]))))
	ai = i&31 + e9<<2
r:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[80]))))
	if fa&31 != 6 {
		goto cn
	}
	m.StepsLeft = b - 1
	fd = Fn22920(m, g, i)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ff = Fn22900(m, g, i)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if a2 < V {
		R = a2
		goto cc
	}
	W = B
l:
	m.StepsLeft = b - 1
	fh = Fn22907(m, g)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fj = Fn23021(m, e+8)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = fl
	cQ = W
	goto W
bZ:
	V = eP
	goto b0
co:
	W = B
	goto l
b2:
	aW = eR
	goto b3
b4:
	aX = e + 14
	goto b5
b6:
	cC = Q + 1
	if cC == aW {
		I = z
		goto h
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aX+cC<<1))))
	if cD&64512 != 56320 {
		I = z
		goto h
	}
	h = z<<10 + cD - 56613888
	goto b7
b8:
	cF = 1
	goto b9
C:
	if a3 < V {
		Q = a3
		aT = cO
		goto b1
	}
	goto co
B:
	a3 = cN
	cO = 0
	goto C
ca:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[80]))))
	ah = h&31 + eT<<2
	goto q
cb:
	if uint32(h) < 56320 {
		goto cp
	}
	cG = 0
cq:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+cG)+uint32(_consts[80]))))
	ah = h&31 + eU<<2
	goto q
cp:
	cG = 640
	goto cq
D:
	W = B | 32
	goto l
cd:
	a0 = e4
	goto ce
cf:
	a1 = e + 14
	goto cg
ch:
	cI = R + 1
	if cI == a0 {
		J = A
		goto i
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(a1+cI<<1))))
	if cJ&64512 != 56320 {
		J = A
		goto i
	}
	i = A<<10 + cJ - 56613888
	goto ci
cj:
	cL = 1
	goto ck
cl:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[80]))))
	ai = i&31 + e6<<2
	goto r
cm:
	if uint32(i) < 56320 {
		goto cr
	}
	cM = 0
cs:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+cM)+uint32(_consts[80]))))
	ai = i&31 + e7<<2
	goto r
cr:
	cM = 640
	goto cs
cn:
	m.StepsLeft = b - 1
	fb = Fn22936(m, g)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cN = a2
	goto B
t:
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cS = fn
	goto X
}
func Fn26021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bg, d, bh, e, P, bi, z, bj, ah, ai, bk, bl, bm, bn, p int32
	var A, aj, bo, ak, bp, bq, al, br, am, g, Q, bs, B, bt, an, ao int32
	var bu, bv, bw, bx, q, C, ap, by, bz, c, f, bA, bB, bC, r, bD int32
	var aq, ar, bE, bF, bG, as, bH, v, D, at, bI, bJ, au, R, av, bK int32
	var aw, ax, bL, ay, az, bM, aA, aB, aC, bN, bO, bP, aD, bQ, S, bR int32
	var bS, T, w, bT, bU, bV, U, aE, bW, bX, bY, aF, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, aG, ca, cb, cc, aH, cd, ce, h, E int32
	var cf, cg, aI, ch, ci, cj, aJ, F, G, aK, V, aL, ck, cl, cm, cn int32
	var x, co, aM, aN, W, y, n, s, cp, X, cq, cr, cs, H, ct, k int32
	var cu, cv, cw, cx, cy, aO, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, I, aP, cK, cL, aQ, Y, aR, cM, aS, aT, cN, aU, aV, cO, aW int32
	var aX, aY, aZ, cP, cQ, a0, cR, Z, a1, a2, cS, a3, aa, cT, ab, o int32
	var cU, cV, a4, a5, a6, cW, ac, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var ad, a7, a8, ae, c6, c7, t, c8, i, c9, da, db, dc, J, dd, de int32
	var a9, df, dg, dh, ba, K, L, bb, af, di, dj, dk, dl, dm, dn, ag int32
	var do, dp, dq, dr, ds, u, dt, du, dv, dw, dx, dy, j, dz, dA, dB int32
	var dC, bc, bd, be, bf, dD, dE, N, O int32
	var dF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bR, b2, b4, b6, b8, cf, ch, cY, c0, c2, da, dd, df, dr, dx, dB
	_ = dD
	l = 0
	bg = m.G0
	d = bg - 224
	m.G0 = d
	if l6 == l {
		N = l
		O = d
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bh {
		N = l
		O = d
		goto f
	}
	if l0 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l0
	e = d + 88
	P = int32(uint32(l1) >> 31)
	bi = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	z = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if z == 0 {
		goto q
	}
	ah = -1
	ai = base.B2i32(l1 == ah)
	if ai&base.B2i32(P == 0)|base.B2i32(l1 < ah) != 0 {
		goto h
	}
	if ai|base.B2i32(P == 0) != 0 {
		goto r
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(z+l1<<1))))
	if bk != 0 {
		goto h
	}
	p = l1
	A = 8
i:
	if p <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	aj = A | -32
t:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p + base.B2i32(P != 0)
j:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	if l5 != 0 {
		goto u
	}
	ak = d + 152
v:
	if l3 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	g = d + 20
	Q = int32(uint32(l4) >> 31)
	bs = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	B = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if B == 0 {
		goto x
	}
	an = -1
	ao = base.B2i32(l4 == an)
	if ao&base.B2i32(Q == 0)|base.B2i32(l4 < an) != 0 {
		goto k
	}
	if ao|base.B2i32(Q == 0) != 0 {
		goto y
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(B+l4<<1))))
	if bu != 0 {
		goto k
	}
	q = l4
	C = 8
l:
	if q <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ap = C | -32
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q + base.B2i32(Q != 0)
m:
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	bz = m.G0
	c = bz - 656
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn25899(m, c+276, l6)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25901(m, f, g, l2, ak, l6)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bC {
		j = l
		goto b
	}
	r = f + 28
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch bD {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
n:
	m.StepsLeft = b - 1
	x = Fn23368(m, c+20, l6)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aN < aM {
		goto D
	}
	W = aN
E:
	if W <= 0 {
		goto F
	}
	y = f + 4
	n = 1
	s = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cp <= s {
		goto d
	}
	X = 0
	if s < X {
		H = X
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cq <= s {
		H = X
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+s<<2)))
	H = cs
o:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if uint32(ct) < 32 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn26010(m, H, 0, l6)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cv {
		goto H
	}
	if k == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	cz = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cB = *(*int32)(unsafe.Add(a, _consts[97]))
	if cA != cB {
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cJ != 0 {
		goto J
	}
	ad = n
K:
	a7 = s + 1
	if a7 != W {
		n = ad
		s = a7
		goto G
	}
	a8 = ad - 1
L:
	m.StepsLeft = b - 1
	ae = Fn21882(m, 88)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if ae == 0 {
		goto M
	}
	c7 = m.G0
	t = c7 + -64
	m.G0 = t
	c8 = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(t))) = 25677816
	m.StepsLeft = b - 1
	i = Fn25996(m, ae, t, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	da = Fn23021(m, t)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 57613456
	m.StepsLeft = b - 1
	Fn25804(m, i, x, l6)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	m.G0 = t - -64
	J = i + 4
	m.StepsLeft = b - 1
	dd = Fn23027(m, J, e)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(a9)
	m.StepsLeft = b - 1
	df = Fn23002(m, J, c+212, a9, 1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	K = base.I32_extend16_s(ba)
	if K < 0 {
		goto N
	}
	L = K >> 5
O:
	bb = 1
	af = L - bb
	if af|base.B2i32(ba&bb == 0) != 0 {
		goto P
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if di&1 != 0 {
		goto Q
	}
e:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ag != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = dn
M:
	m.StepsLeft = b - 1
	dr = Fn23372(m, x)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	u = ae
g:
	if u != 0 {
		j = u
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < dt {
		j = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
T:
	j = 0
b:
	m.StepsLeft = b - 1
	Fn25900(m, f)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.G0 = c + 656
	dA = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = b - 1
	dB = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bc = 0
	if dA <= bc {
		goto U
	}
	bd = bc
V:
	be = d
	bf = bd
W:
	m.StepsLeft = b - 1
	dD = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	N = bf
	O = be
f:
	m.G0 = O + 224
	m.StepsLeft = b
	return N
p:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	N = l
	O = d
	goto f
q:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bj)
	goto j
r:
	if l1 != -1 {
		p = l1
		A = 8
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn23270(m, z)
	a = m.M
	b = m.StepsLeft
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = bm
	A = bn
	goto i
h:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto j
s:
	aj = A&31 | p<<5
	goto t
u:
	ak = l5
	goto v
w:
	m.StepsLeft = b - 1
	bp = Fn26010(m, e, l2, l6)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	al = 0
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	if br <= al {
		goto X
	}
	am = al
Y:
	be = d
	bf = am
	goto W
a:
	m.StepsLeft = b
	return 0
X:
	am = bp
	goto Y
x:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bt)
	goto m
y:
	if l4 != -1 {
		q = l4
		C = 8
		goto l
	}
	m.StepsLeft = b - 1
	bw = Fn23270(m, B)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	q = bw
	C = bx
	goto l
k:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto m
z:
	ap = C&31 | q<<5
	goto A
c:
	m.StepsLeft = b - 1
	dx = Fn23372(m, x)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto T
Z:
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	m.StepsLeft = b - 1
	m.T0[dv].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto c
C:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bP != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aD != 0 {
		goto aa
	}
	aG = 0
	ca = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ca <= aG {
		aH = aG
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+0)))
	aH = cc
ab:
	m.StepsLeft = b - 1
	cd = Fn26010(m, aH, 0, l6)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	h = cd
ac:
	if h == 0 {
		goto ad
	}
	E = h + 4
	m.StepsLeft = b - 1
	cf = Fn23027(m, E, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(aI)
	m.StepsLeft = b - 1
	ch = Fn23002(m, E, c+212, aI, 1)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	F = base.I32_extend16_s(aJ)
	if F < 0 {
		goto ae
	}
	G = F >> 5
af:
	aK = 1
	V = G - aK
	aL = 0
	if V|base.B2i32(aJ&aK == aL) == aL {
		goto ag
	}
	if G == 0 {
		j = h
		goto b
	}
	if G <= 1024 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	cn = F | 65504
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(cn)
	j = h
	goto b
B:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aq == 0 {
		goto ai
	}
	if aq != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	as = Fn21882(m, 84)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if as == 0 {
		u = l
		goto g
	}
	v = f + 4
	D = 0
	at = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if D < at {
		goto aj
	}
	aC = D
ak:
	m.StepsLeft = b - 1
	bN = Fn25905(m, as, e, aC, 1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	j = bN
	goto b
ai:
	m.StepsLeft = b - 1
	ar = Fn21882(m, 76)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if ar == 0 {
		u = l
		goto g
	}
	m.StepsLeft = b - 1
	bF = Fn25927(m, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	j = bF
	goto b
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	au = at - 1
	if au != 0 {
		goto al
	}
	aB = au
am:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	aC = bJ
	goto ak
al:
	R = D
	av = D
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aw = bK + R
	ax = 4
	bL = *(*int32)(unsafe.Add(a, uint32(aw+ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL
	ay = 1
	az = av + ay
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aA = bM - ay
	if az < aA {
		R = R + ax
		av = az
		goto an
	}
	aB = aA
	goto am
aa:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+216)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 25677816
	S = c + 212
	m.StepsLeft = b - 1
	bR = Fn22954(m, aD, S, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	T = c + 84
	w = c + 20
	bT = 59
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bT)
	bU = 34
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25677816
	m.StepsLeft = b - 1
	Fn23001(m, T, S, w)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	U = c + 148
	aE = 0
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bW <= aE {
		aF = aE
		goto ao
	}
	bX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+0)))
	aF = bY
ao:
	m.StepsLeft = b - 1
	Fn23001(m, U, T, aF)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn26010(m, U, 0, l6)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b2 = Fn23021(m, U)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b4 = Fn23021(m, T)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b6 = Fn23021(m, w)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b8 = Fn23021(m, S)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	h = b0
	goto ac
ad:
	u = 0
	goto g
ae:
	G = cj
	goto af
ag:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ck&1 != 0 {
		goto ap
	}
aq:
	j = h
	goto b
ap:
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(cl)
	goto aq
ah:
	cm = F&31 | V<<5
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(cm)
	j = h
	goto b
P:
	if L == 0 {
		goto e
	}
	if L <= 1024 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	dm = K | 65504
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(dm)
	goto e
as:
	dk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < dk {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto c
D:
	W = aM
	goto E
F:
	a8 = 0
	goto L
H:
	if k == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	Fn23377(m, x, k, l6)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cD <= 0 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
J:
	I = 0
	aP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if I < aP {
		goto at
	}
	aY = I
au:
	m.StepsLeft = b - 1
	aZ = Fn21882(m, 84)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if aZ == 0 {
		goto as
	}
	cQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25677816
	a0 = 0
	cR = int32(*(*uint16)(unsafe.Add(a, _consts[98])))
	if cR != 0 {
		goto av
	}
	a3 = a0
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 57613434
	dF = *(*int64)(unsafe.Add(a, uint32(c)+212))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dF
	aa = c + 148
	m.StepsLeft = b - 1
	Fn23060(m, aa, c+8)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ab = c + 212
	o = c + 84
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	if uint32(n) <= 65535 {
		goto ax
	}
	if 1114111 < uint32(n) {
		goto ay
	}
	cV = int32(uint32(n)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(cV)
	a4 = n&1023 | -9216
	a5 = 8
	a6 = 66
az:
	*(*uint16)(unsafe.Add(a, uint32(o+a5))) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(a6)
ay:
	m.StepsLeft = b - 1
	Fn23001(m, ab, aa, o)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn25905(m, aZ, ab, aY, 1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cY = Fn23021(m, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c0 = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c2 = Fn23021(m, aa)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23377(m, x, ac, l6)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < c5 {
		goto Z
	}
	ad = n + 1
	goto K
at:
	cK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aQ = aP - 1
	if aQ != 0 {
		goto aA
	}
	aX = aQ
aB:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aX
	aY = cL
	goto au
aA:
	Y = I
	aR = I
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aS = cM + Y
	aT = 4
	cN = *(*int32)(unsafe.Add(a, uint32(aS+aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cN
	aU = 1
	aV = aR + aU
	cO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aW = cO - aU
	if aV < aW {
		Y = Y + aT
		aR = aV
		goto aC
	}
	aX = aW
	goto aB
av:
	Z = 57613436
	a1 = a0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 + 1
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if cS != 0 {
		Z = Z + 2
		a1 = a2
		goto aD
	}
	a3 = a2
	goto aw
ax:
	a4 = n
	a5 = 6
	a6 = 34
	goto az
N:
	L = dh
	goto O
Q:
	dj = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(dj)
	goto e
ar:
	dl = K&31 | af<<5
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(dl)
	goto e
R:
	do = *(*int32)(unsafe.Add(a, uint32(ag)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	m.StepsLeft = b - 1
	m.T0[dp].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto S
U:
	bd = j
	goto V
}
func Fn26300(m *base.Module, l0 int32) {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[100]))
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
	*(*int32)(unsafe.Add(a, _consts[101])) = i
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
	at = *(*int32)(unsafe.Add(a, _consts[102]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto n
	}
	if r != 31 {
		goto o
	}
	av = 0
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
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
	a6 = 75684280
	a7 = *(*int32)(unsafe.Add(a, _consts[104]))
	aH = a7 - 1
	if aH != 0 {
		goto u
	}
	aI = -1
v:
	*(*int32)(unsafe.Add(a, _consts[104])) = aI
	goto b
d:
	if s == 0 {
		f = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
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
	aL = 75684248
	aM = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103]))) = g
	if g != 0 {
		goto z
	}
	aO = 75684252
	aP = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aP & base.I32_rotl(int32(-2), aa)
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
	*(*int32)(unsafe.Add(a, _consts[101])) = v
	m.StepsLeft = e
	return
e:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103])))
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
	aR = *(*int32)(unsafe.Add(a, _consts[106]))
	if aR == d {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, _consts[100]))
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
	*(*int32)(unsafe.Add(a, _consts[106])) = b
	aS = 75684260
	aT = *(*int32)(unsafe.Add(a, _consts[107]))
	ac = aT + f
	*(*int32)(unsafe.Add(a, _consts[107])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[100]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = ad
	*(*int32)(unsafe.Add(a, _consts[100])) = ad
	m.StepsLeft = e
	return
Q:
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	aV = 75684256
	aW = *(*int32)(unsafe.Add(a, _consts[101]))
	B = aW + f
	*(*int32)(unsafe.Add(a, _consts[101])) = B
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
	aX = 75684248
	aY = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[103]))) = h
	if h != 0 {
		goto L
	}
	a0 = 75684252
	a1 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = a1 & base.I32_rotl(int32(-2), am)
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
	ao = N + 75684288
	ap = *(*int32)(unsafe.Add(a, _consts[105]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	O = a3
W:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	m.StepsLeft = e
	return
V:
	*(*int32)(unsafe.Add(a, _consts[105])) = int32(int64(aq) | int64(ap))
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
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103]))) = b
	*(*int32)(unsafe.Add(a, _consts[102])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 75684552
	aA = 8
	goto s
o:
	av = 25 - int32(uint32(r)>>1)
	goto p
u:
	aI = aH
	goto v
}
