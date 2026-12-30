package p73

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p67"
	"unsafe"
)

func Fn1134(m *base.Module, l0 int32, l1 int32) {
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
	I = Fn710(m, s, H)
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
	Fn693(m, R, S, 0, U, T)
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
	c = Fn997(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn1124(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	m.StepsLeft = b - 1
	Fn979(m, c, base.I64_extend_i32_s(X))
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
	bg = Fn973(m, bG, bf)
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
	bL = Fn985(m, f, C, au)
	a = m.M
	b = m.StepsLeft
	av = 1
	m.StepsLeft = b - 1
	aw = Fn982(m, f, av, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn982(m, f, C, au)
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
	Fn1006(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn998(m, c)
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
	aR = Fn24353(m, n)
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
	Fn24281(m, V, 2, 8557176, V)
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
	Fn692(m, G, 2)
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
	aL = Fn717(m, u, g+12, N)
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
	bE = Fn24357(m, 0)
	a = m.M
	b = m.StepsLeft
	at = bE
	goto X
p:
	m.StepsLeft = b - 1
	i = Fn1005(m)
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
	Y = Fn5008(m)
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
	bd = Fn905(m, Y, 9, 8796886, e)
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
	j = Fn1005(m)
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
	a5 = Fn5043(m, a4)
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
	am = 9508176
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
	al = 9508048
aw:
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(al+base.I32_wrap_i64(bV)<<2))))
	d = base.I32_wrap_i64(bW + bZ - 1)
	goto a
Q:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bU = Fn983(m, bR, bS, bT, 0)
	a = m.M
	b = m.StepsLeft
	d = base.I32_wrap_i64(bU)
	goto a
E:
	bN = *(*int64)(unsafe.Add(a, uint32(c)))
	bO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bQ = Fn983(m, bN, bO, bP, 1)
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
		al = 9507984
		goto aw
	}
	goto av
ar:
	b1 = base.I64_rem_s(E, int64(400))
	aB = 0
	b2 = base.I64_rem_s(E, int64(100))
	if base.B2i32(b1 == aB)|base.B2i32(b2 != aB) != 0 {
		am = 9508112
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
	Fn24281(m, as, 2, 8606482, as)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn5048(m, W, X, e&-8+24)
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
	Fn4685(m, l1)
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
	an = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ar = Fn4727(m, l)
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
	aw = Fn5034(m, o)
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
	J = Fn4727(m, h)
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
	Fn4986(m, g)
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
	Fn4986(m, q)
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
	Fn4986(m, y)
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
	Fn4986(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4701(m, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ct, g, S, aZ, a0, cu, l, c, cv, cw, a1, s, e, cx, a2 int32
	var T, a3, ag, U, ah, ai, a4, a5, aj, a6, a7, a8, a9, ba, bb, cy int32
	var bc, t, cz, cA, cB, ak, bd, be, al, am, bf, bg, bh, an, bi, bj int32
	var cC, o, cD, cE, ao, bk, ap, bl, aq, bm, bn, bo, ar, bp, V, cF int32
	var cG, cH, as, u, v, at, bq, au, av, br, bs, bt, bu, aw, bv, n int32
	var cI, cJ, cK, cL, ax, w, ay, bw, az, aA, bx, by, bz, bA, aB, bB int32
	var p, bC, cM, cN, aC, D, E, aD, F, h, W, G, x, H, bD, bE int32
	var bF, aE, bG, aF, bH, i, X, I, y, J, bI, bJ, bK, bL, aG, bM int32
	var bN, bO, bP, aH, bQ, cO, bR, cP, Y, cQ, cR, cS, aI, K, L, aJ int32
	var N, j, Z, O, z, P, bS, bT, bU, aK, bV, aL, bW, k, aa, Q int32
	var A, R, bX, bY, bZ, b0, aM, b1, b2, b3, b4, aN, b5, cT, b6, cU int32
	var aO, cV, b7, cW, cX, cY, cZ, b8, c0, b9, c1, c2, c3, c4, ca, aP int32
	var aQ, c5, cb, cc, c6, aR, f, c7, cd, d, B, c8, ce, cf, c9, ab int32
	var cg, ch, ac, ad, ci, ae, cj, da, af, db, dc, dd, ck, de, df, cl int32
	var dg, dh, aS, aT, aU, cm, aV, cn, aW, co, di, dj, cp, aX, cq, cr int32
	var q, r, dk, dl, cs int32
	var aY int64
	C = 0
	ct = m.G0
	g = ct - 80
	m.G0 = g
	if l0 == C {
		goto n
	}
	m.StepsLeft = b - 1
	S = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = S
	m.StepsLeft = b - 1
	aZ = Fn24568(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aZ
	m.StepsLeft = b - 1
	a0 = Fn24568(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	if aZ == 0 {
		goto o
	}
	if a0 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	cu = m.G0
	l = cu - 16
	m.G0 = l
	c = g + 8
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch l3 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
		a1 = 0
	}
t:
	s = a1
g:
	if s == 0 {
		goto u
	}
	e = -32
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cx != 36 {
		d = e
		goto a
	}
	a2 = l0 + 1
	m.StepsLeft = b - 1
	T = Fn24556(m, s)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto v
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if a3 == 0 {
		goto w
	}
	ag = l0 + 2
	U = s
	ah = T - 1
	ai = a3
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(ah == a4)|(base.B2i32(ai != a5)|base.B2i32(a5 == a4)) != 0 {
		a8 = U
		a9 = ai
		goto y
	}
	aj = 1
	a6 = U + aj
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a7 != 0 {
		ag = ag + aj
		U = a6
		ah = ah - aj
		ai = a7
		goto x
	}
	a8 = a6
	a9 = 0
y:
	ba = a8
	bb = a9
z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bc = bb - cy
A:
	if bc != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16
	t = T + a2
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cz != 36 {
		d = e
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cA != 118 {
		o = t
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if cB != 61 {
		o = t
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if uint32((ak-58)&255) < 246 {
		d = e
		goto a
	}
	bd = l0 + T
	be = ak
	al = 0
	am = C
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496729 < uint32(am) {
		d = e
		goto a
	}
	bf = be&255 - 48
	bg = am * 10
	if uint32(bg^-1) < uint32(bf) {
		d = e
		goto a
	}
	bh = bf + bg
	an = al + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bd+al+5))))
	if 245 < uint32((bi-58)&255) {
		be = bi
		al = an
		am = bh
		goto B
	}
	if base.B2i32(ak == 48)&base.B2i32(an != 1) != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bh
	bj = bd + an + 4
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cC != 36 {
		d = e
		goto a
	}
	o = bj
h:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cD != 109 {
		d = e
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if cE != 61 {
		d = e
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if uint32((ao-58)&255) < 246 {
		d = e
		goto a
	}
	bk = 0
	ap = bk
	bl = ao
	aq = bk
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496729 < uint32(aq) {
		d = e
		goto a
	}
	bm = bl&255 - 48
	bn = aq * 10
	if uint32(bn^-1) < uint32(bm) {
		d = e
		goto a
	}
	bo = bm + bn
	ar = ap + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ap+o+4))))
	if 245 < uint32((bp-58)&255) {
		ap = ar
		bl = bp
		aq = bo
		goto C
	}
	if base.B2i32(ao == 48)&base.B2i32(ar != 1) != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bo
	V = ar + o
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	if cF != 44 {
		d = e
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(V+4))))
	if cG != 116 {
		d = e
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	if cH != 61 {
		d = e
		goto a
	}
	as = V + 6
	u = l + 12
	v = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if uint32((at-58)&255) < 246 {
		n = v
		goto d
	}
	bq = at
	au = v
	av = v
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496729 < uint32(au) {
		n = v
		goto d
	}
	br = bq&255 - 48
	bs = au * 10
	if uint32(bs^-1) < uint32(br) {
		n = v
		goto d
	}
	bt = br + bs
	bu = 1
	aw = av + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as+av+bu))))
	if 245 < uint32((bv-58)&255) {
		bq = bv
		au = bt
		av = aw
		goto D
	}
	if base.B2i32(at == 48)&base.B2i32(aw != 1) != 0 {
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	n = as + aw
d:
	if n == 0 {
		d = e
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cI
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cJ != 44 {
		d = e
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cK != 112 {
		d = e
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if cL != 61 {
		d = e
		goto a
	}
	ax = n + 3
	w = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if uint32((ay-58)&255) < 246 {
		p = w
		goto e
	}
	bw = ay
	az = w
	aA = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 429496729 < uint32(az) {
		p = w
		goto e
	}
	bx = bw&255 - 48
	by = az * 10
	if uint32(by^-1) < uint32(bx) {
		p = w
		goto e
	}
	bz = bx + by
	bA = 1
	aB = aA + bA
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax+aA+bA))))
	if 245 < uint32((bB-58)&255) {
		bw = bB
		az = bz
		aA = aB
		goto E
	}
	if base.B2i32(ay == 48)&base.B2i32(aB != 1) != 0 {
		p = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	p = ax + aB
e:
	if p == 0 {
		d = e
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cM != 36 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cw
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = 0
	D = p + 1
	E = aC
	aD = aC
	F = aC
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	W = 1
	G = -1
	x = 8
	H = 255
	bD = h - 65
	bE = int32(uint32(h^16336+W^G)>>(uint(x)%32))&63 | int32(uint32(h^16340+W^G)>>(uint(x)%32))&62 | (h+185)&int32(uint32((h-123)&(h+65439^G))>>(uint(x)%32))&H | (h+4)&int32(uint32((h-58)&(h+65488^G))>>(uint(x)%32))&H | int32(uint32((h-91)&(bD^G))>>(uint(x)%32))&bD&H
	bF = int32(uint32((bE-W)&(h^65470+W))>>(uint(x)%32))&H | bE
	if bF != H {
		goto G
	}
	bL = D
	aG = E
	bM = aD
H:
	bN = -1
	if bM&int32(int64(bN<<(uint(aG)%32))^int64(bN))|base.B2i32(4 < uint32(aG)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	bO = bL
J:
	Y = bO
K:
	if Y == 0 {
		d = e
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cR != 36 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cv
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = 0
	K = Y + 1
	L = aI
	aJ = aI
	N = aI
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	Z = 1
	O = -1
	z = 8
	P = 255
	bS = j - 65
	bT = int32(uint32(j^16336+Z^O)>>(uint(z)%32))&63 | int32(uint32(j^16340+Z^O)>>(uint(z)%32))&62 | (j+185)&int32(uint32((j-123)&(j+65439^O))>>(uint(z)%32))&P | (j+4)&int32(uint32((j-58)&(j+65488^O))>>(uint(z)%32))&P | int32(uint32((j-91)&(bS^O))>>(uint(z)%32))&bS&P
	bU = int32(uint32((bT-Z)&(j^65470+Z))>>(uint(z)%32))&P | bT
	if bU != P {
		goto M
	}
	b0 = K
	aM = L
	b1 = aJ
N:
	b2 = -1
	if b1&int32(int64(b2<<(uint(aM)%32))^int64(b2))|base.B2i32(4 < uint32(aM)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	b3 = b0
P:
	aO = b3
Q:
	if aO == 0 {
		d = e
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b7
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aY
	if c == b7 {
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if cW == 0 {
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cX) < 4 {
		goto T
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY != 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cZ == 0 {
		goto i
	}
	f = -18
b:
	if f != 0 {
		d = f
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if c7 != 0 {
		goto U
	}
	cd = 0
V:
	d = cd
a:
	m.G0 = l + 16
	if d != 0 {
		q = d
		r = C
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	ce = Fn24568(m, c8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ce
	if ce == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	cf = Fn2105(m, g+8, l3)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto X
	}
	if cf != 0 {
		q = cf
		r = B
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ab != 0 {
		goto Y
	}
Z:
	q = 0
	r = B
c:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	Fn24569(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn24569(m, dl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24569(m, r)
	a = m.M
	b = m.StepsLeft
	cs = q
aa:
	m.G0 = g + 80
	m.StepsLeft = b
	return cs
n:
	cs = -32
	goto aa
o:
	q = -22
	r = C
	goto c
p:
	q = -22
	r = C
	goto c
s:
	a1 = 8754118
	goto t
r:
	s = 8634969
	goto g
q:
	s = 8796799
	goto g
u:
	d = -26
	goto a
v:
	bc = 0
	goto A
w:
	ba = s
	bb = 0
	goto z
ab:
	Y = 0
	goto K
j:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(cO) <= uint32(F) {
		goto ab
	}
	bR = bP - 2
	cP = int32(uint32(aH) >> (uint(bR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cN+F))) = uint8(cP)
	D = bQ
	E = bR
	aD = aH
	F = F + 1
	goto F
ac:
	bP = bH
	aH = bK + aE<<6
	bQ = D + 2
	goto j
G:
	aE = bF + aD<<6
	bG = 1
	aF = D + bG
	if uint32(bG) < uint32(E) {
		bP = E
		aH = aE
		bQ = aF
		goto j
	}
	bH = E + 6
	i = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	X = 1
	I = -1
	y = 8
	J = 255
	bI = i - 65
	bJ = int32(uint32(i^16336+X^I)>>(uint(y)%32))&63 | int32(uint32(i^16340+X^I)>>(uint(y)%32))&62 | (i+185)&int32(uint32((i-123)&(i+65439^I))>>(uint(y)%32))&J | (i+4)&int32(uint32((i-58)&(i+65488^I))>>(uint(y)%32))&J | int32(uint32((i-91)&(bI^I))>>(uint(y)%32))&bI&J
	bK = int32(uint32((bJ-X)&(i^65470+X))>>(uint(y)%32))&J | bJ
	if bK != J {
		goto ac
	}
	bL = aF
	aG = bH
	bM = aE
	goto H
I:
	bO = 0
	goto J
ad:
	aO = 0
	goto Q
k:
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(cT) <= uint32(N) {
		goto ad
	}
	b6 = b4 - 2
	cU = int32(uint32(aN) >> (uint(b6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cS+N))) = uint8(cU)
	K = b5
	L = b6
	aJ = aN
	N = N + 1
	goto L
ae:
	b4 = bW
	aN = bZ + aK<<6
	b5 = K + 2
	goto k
M:
	aK = bU + aJ<<6
	bV = 1
	aL = K + bV
	if uint32(bV) < uint32(L) {
		b4 = L
		aN = aK
		b5 = aL
		goto k
	}
	bW = L + 6
	k = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	aa = 1
	Q = -1
	A = 8
	R = 255
	bX = k - 65
	bY = int32(uint32(k^16336+aa^Q)>>(uint(A)%32))&63 | int32(uint32(k^16340+aa^Q)>>(uint(A)%32))&62 | (k+185)&int32(uint32((k-123)&(k+65439^Q))>>(uint(A)%32))&R | (k+4)&int32(uint32((k-58)&(k+65488^Q))>>(uint(A)%32))&R | int32(uint32((k-91)&(bX^Q))>>(uint(A)%32))&bX&R
	bZ = int32(uint32((bY-aa)&(k^65470+aa))>>(uint(A)%32))&R | bY
	if bZ != R {
		goto ae
	}
	b0 = aL
	aM = bW
	b1 = aK
	goto N
O:
	b3 = 0
	goto P
R:
	f = -25
	goto b
S:
	f = -1
	goto b
T:
	f = -2
	goto b
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c0 == 0 {
		goto af
	}
	if uint32(b8) < 8 {
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c1 != 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c2 == 0 {
		goto l
	}
	f = -20
	goto b
af:
	if b8 != 0 {
		goto ah
	}
	b9 = -6
ai:
	f = b9
	goto b
ah:
	b9 = -19
	goto ai
ag:
	f = -6
	goto b
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c3 != 0 {
		goto aj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c4 != 0 {
		f = -21
		goto b
	}
aj:
	ca = -14
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aP) < 8 {
		aR = ca
		goto f
	}
	if 2097152 < uint32(aP) {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aP) < uint32(aQ<<3) {
		aR = ca
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if c5 == 0 {
		goto al
	}
	if aQ == 0 {
		goto am
	}
	if 16777215 < uint32(aQ) {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cb == 0 {
		goto ao
	}
	if 16777215 < uint32(cb) {
		goto ap
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if c6 != 0 {
		goto aq
	}
	if cc == 0 {
		goto m
	}
	f = -24
	goto b
f:
	f = aR
	goto b
ak:
	f = -15
	goto b
al:
	f = -12
	goto b
am:
	f = -16
	goto b
an:
	f = -17
	goto b
ao:
	f = -28
	goto b
ap:
	f = -29
	goto b
m:
	aR = 0
	goto f
aq:
	if cc != 0 {
		goto m
	}
	f = -23
	goto b
U:
	cd = -32
	goto V
W:
	q = -22
	r = B
	goto c
X:
	m.StepsLeft = b
	return 0
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ch = ab & 3
	ac = 0
	if 4 <= uint32(ab) {
		goto ar
	}
	aU = ac
	cm = ac
as:
	aV = aU + B
	cn = ch
	aW = aU + cg
	co = cm
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cp = di ^ dj | co
	aX = 1
	cq = cn - aX
	if cq != 0 {
		aV = aV + aX
		cn = cq
		aW = aW + aX
		co = cp
		goto at
	}
	cr = cp
au:
	if (cr&255-1)&256 == 0 {
		q = -35
		r = B
		goto c
	}
	goto Z
ar:
	ad = ac
	ci = ac
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad + cg
	cj = 3
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cj))))
	af = ad + B
	db = int32(*(*uint8)(unsafe.Add(a, uint32(af+cj))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ck = 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ck))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(af+ck))))
	cl = 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cl))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+cl))))
	aS = da ^ db | (dc ^ dd | ci | (de ^ df) | (dg ^ dh))
	aT = ad + 4
	if ab&-4 != aT {
		ad = aT
		ci = aS
		goto av
	}
	if ch == 0 {
		cr = aS
		goto au
	}
	aU = aT
	cm = aS
	goto as
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn24784(m, r, -127570, 57115792, 65510, 63785, 57073984, 40865, -16416, 57063872, 8207, -334, 57061984, 939, 167, 13261)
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
	af = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[3])))
	r = ax
	goto o
p:
	if uint32(D) < uint32(d+3) {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = ay + d
	az = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[5])))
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
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[6])))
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
func Fn2939(m *base.Module, l0 int32, l1 int32) {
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
	cD = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn693(m, X, Z, 0, aa, Y)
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
	Fn3104(m)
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
	Fn3112(m, W, gL, 2, 1, 49, 8617109, gL)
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
	Fn3107(m, W)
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
	Fn692(m, 2, 4)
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
	cH = Fn710(m, bs, cG)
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
	gR = *(*int32)(unsafe.Add(a, _consts[8]))
	br = *(*int32)(unsafe.Add(a, uint32(cB)))
	gS = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gR == gS {
		goto x
	}
	gT = *(*int32)(unsafe.Add(a, _consts[9]))
	gU = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gT == gU {
		goto x
	}
	m.StepsLeft = b - 1
	Fn699(m, 1, 8734689, 0)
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
	g2 = Fn717(m, bu, p+76, cJ)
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
	cM = Fn710(m, bv, cL)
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
	Fn3107(m, W)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8478085, p)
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
	F = Fn24540(m, dd, 0, 10)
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
	e = Fn5044(m, bL, dc-bL)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = 5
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
	*(*int32)(unsafe.Add(a, _consts[10])) = 5
	J = -1
e:
	if 0 < J {
		goto aj
	}
	m.StepsLeft = b - 1
	iI = Fn843(m, e, x+12, x+8)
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
	Fn842(m, gG)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto c
	}
	K = gI
f:
	m.StepsLeft = b - 1
	Fn4986(m, e)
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
	Fn24281(m, 0, 2, 8526304, x)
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
	Fn4986(m, U)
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
	iW = Fn3183(m, W, 7, cz, w+gM)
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
func Fn3214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ab, d, ac, A, x, ad, B, ae, af, ag, ah, ai, aj, ak, al int32
	var q, am, C, D, l, i, e, j, an, E, ao, ap, F, aq, G, ar int32
	var H, as, I, n, at, au, av, aw, r, ax, ay, az, c, aA, aB, aC int32
	var aD, aE, J, aF, aG, aH, K, aI, f, y, aJ, aK, aL, aM, aN, L int32
	var aO, aP, aQ, N, o, aR, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, O, a5, a6, u, a7, z, a8, a9, ba, bb, bc, P int32
	var Q, bd, be, bf, bg, R, bh, S, T, bi, U, bj, V, bk, bl, bm int32
	var g, h, W, X, bn, p, k, bo, bp, Y, bq, s, br, bs, Z, bt int32
	var aa, v int32
	_, _, _, _, _ = aG, a0, a2, a5, be
	w = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	if l3 != 0 {
		goto p
	}
	x = w
q:
	if l0 != 0 {
		goto r
	}
s:
	B = 0
	m.StepsLeft = b - 1
	Fn4529(m, 8391199, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = B
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
p:
	if l2&65536 != 0 {
		goto t
	}
	A = w
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	x = A
	goto q
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = ac
	goto u
v:
	if l2&1 != 0 {
		goto w
	}
	l = l0
	i = w
	e = l2
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	m.StepsLeft = b - 1
	j = Fn3209(m, l, d+12, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto y
	}
	if e&256 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ap != 0 {
		goto h
	}
	F = 0
	m.StepsLeft = b - 1
	Fn3111(m, j, l4, e, 2, 1, 44, 8513717, F)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = F
	k = i
c:
	if k == 0 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bo&64 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = bp - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4986(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
e:
	if base.B2i32(l3 == 0)|p != 0 {
		v = p
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto z
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if br&64 != 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = bs - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4986(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
i:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa
	v = aa
	goto d
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad != 0 {
		goto v
	}
	goto s
a:
	m.StepsLeft = b
	return 0
w:
	if x != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ai = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	ak = Fn1449(m, l0, ai, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = ak
B:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	if am != 0 {
		p = 0
		k = q
		goto c
	}
	if q != 0 {
		goto C
	}
	C = l0
D:
	if q != 0 {
		goto E
	}
	D = l2
F:
	l = C
	i = q
	e = D
	goto x
A:
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = ag
	goto B
C:
	C = q + 16
	goto D
E:
	D = l2&-16386 | 16384
	goto F
y:
	E = 0
	m.StepsLeft = b - 1
	Fn3108(m, 8817017, l4, e, 21, 8746297, E)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	p = E
	k = i
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	if ar == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(G)+20))
	n = l2 & 2048
	if n != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	av = Fn5043(m, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = av
I:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	c = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, ax, l1, e&-9, l3, l4)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3117(m, r)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aE&1 != 0 {
		goto j
	}
	J = 0
	m.StepsLeft = b - 1
	Fn3111(m, j, l4, e, 2, 1, 41, 8494938, J)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn3174(m, c, 3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	W = J
	X = i
K:
	m.StepsLeft = b - 1
	Fn24569(m, r)
	a = m.M
	b = m.StepsLeft
	p = W
	k = X
	goto c
G:
	H = 0
	m.StepsLeft = b - 1
	Fn3111(m, j, l4, e, 2, 1, 40, 8605410, H)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = H
	k = i
	goto c
H:
	m.StepsLeft = b - 1
	at = Fn5065(m, I)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto I
L:
	m.StepsLeft = b - 1
	Fn4986(m, r)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	p = g
	k = h
	goto c
b:
	if n == 0 {
		goto L
	}
	W = g
	X = h
	goto K
J:
	if e&8 != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn3117(m, r)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = 0
	h = i
	goto b
M:
	m.StepsLeft = b - 1
	Fn3116(m, r, l4, 8616788)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	K = 0
	if base.B2i32(l3 == K)|base.B2i32(i == K) != 0 {
		f = i
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aI != 0 {
		f = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	f = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if y != 0 {
		goto O
	}
	if n == 0 {
		goto l
	}
P:
	m.StepsLeft = b - 1
	aJ = Fn5065(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = aJ
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = L
	if l4 == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aO|n != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	if l4 == aP {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3215(m, c, l4)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	if e&16 != 0 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if R == 0 {
		g = c
		h = f
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bh&1 != 0 {
		g = c
		h = f
		goto b
	}
	S = 97
	m.StepsLeft = b - 1
	T = Fn24548(m, l1, S)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bi == S {
		goto S
	}
	U = 0
T:
	if U == 0 {
		g = c
		h = f
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bj != 0 {
		g = c
		h = f
		goto b
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	m.StepsLeft = b - 1
	bk = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, V, 1, d+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		g = c
		h = f
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bm
	g = c
	h = f
	goto b
l:
	m.StepsLeft = b - 1
	aM = Fn5043(m, l)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = aM
	goto Q
U:
	m.StepsLeft = b - 1
	Fn4986(m, y)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto l
O:
	if n == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn24569(m, y)
	a = m.M
	b = m.StepsLeft
	goto P
R:
	N = int32(uint32(e)>>5) & 1
	o = d + 8
	if o == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if N&2 != 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if aS == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	u = 0
g:
	switch u {
	case 0:
		g = c
		h = f
		goto b
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn3111(m, j, l4, e, 2, 1, 6, 8526633, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	be = Fn3174(m, c, 3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = 0
	h = f
	goto b
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(a7)+96))
	if z != 0 {
		goto W
	}
	if n == 0 {
		goto o
	}
X:
	m.StepsLeft = b - 1
	a8 = Fn5065(m, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = a8
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+96)) = P
	g = Q
	h = f
	goto b
m:
	u = 2
	goto g
n:
	if N != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	aV = Fn956(m, 0, 2097152)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = aV
aa:
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	if t == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aX = Fn3200(m, c, t, -1, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	a2 = Fn3174(m, c, 3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = 0
	m.StepsLeft = b - 1
	a5 = Fn3193(m, a4, O, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = 1
	goto g
Z:
	m.StepsLeft = b - 1
	aT = Fn3076(m, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = aT
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	a0 = Fn3174(m, aZ, 3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	u = 3
	goto g
o:
	m.StepsLeft = b - 1
	bb = Fn5043(m, l)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = bb
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn4986(m, z)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto o
W:
	if n == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn24569(m, z)
	a = m.M
	b = m.StepsLeft
	goto X
S:
	U = T
	goto T
z:
	v = 0
	goto d
}
func Fn3268(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	x = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(x)
	m.StepsLeft = c - 1
	Fn173(m, d)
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
	Fn5032(m, d)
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
	Fn4510(m)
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
	Fn4986(m, l)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
c:
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn178(m, d)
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
	Fn173(m, d)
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
	Fn5032(m, d)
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
	Fn4702(m, b+184)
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
	f = Fn5034(m, l1&-8+24)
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
	ab = 57623160
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	o = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, 8611035, 2)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ac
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
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(G)
	H = 57623824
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
	ah = 57623760
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	w = b + 16
	*(*int32)(unsafe.Add(a, _consts[14])) = w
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
	Fn3349(m, d, b+184)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = g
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
	Fn24569(m, l)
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
	Fn24344(m, y, W)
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
func Fn3349(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, j, e, F, G, k, H, I, J, g, K, f, l, L, N int32
	var n, O, P, Q, o, t, p, u, R, v, S, T, w, q, U, r int32
	var V, W, c, x, X, Y, Z, y, aa, ab, ac, ad, z, ae, i, af int32
	var A, h, ag, ah, B, ai, aj, ak, al, am, an, d, s, ao, ap, aq int32
	var C, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	_, _, _, _, _ = an, as, au, ay, aA
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	j = 0
	e = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		g = j
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F == 8 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = J
	goto k
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = R + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 1 {
		goto o
	}
	w = v
p:
	q = w << 4
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(U-r) < uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = r + q
	c = r
	x = p
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if X != 0 {
		goto s
	}
	y = 57623672
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != 0 {
		h = z
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn5034(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if A == 0 {
		h = i
		goto e
	}
	base.MemoryFill(m, i, int32(0), A)
	h = i
e:
	if h&1 != 0 {
		goto w
	}
	B = h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	ai = *(*int32)(unsafe.Add(a, _consts[21]))
	if ai != -1 {
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if am&4 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = c
	goto j
B:
	if g != 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	f = K
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if L == 8 {
		goto E
	}
	if l != 0 {
		o = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto F
	}
G:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = Q
	goto D
b:
	goto B
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = G
	goto b
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 1 {
		g = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I != 0 {
		g = j
		goto b
	}
	goto n
C:
	p = 1245960
	u = g
	goto d
g:
	p = 1245184
	u = t
	goto d
f:
	t = 0
	goto g
H:
	t = o
	goto g
c:
	goto H
E:
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = N
	goto c
F:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != 0 {
		o = 0
		goto c
	}
	goto G
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = T + v
	goto p
q:
	m.StepsLeft = b - 1
	V = Fn3280(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		c = V
		x = p | 262144
		goto r
	}
a:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Y = Fn3276(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = Y
	goto t
u:
	m.StepsLeft = b - 1
	Fn3277(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h)))
	B = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto z
A:
	an = 57623816
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[20])) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[19])) = ap
	*(*int32)(unsafe.Add(a, _consts[24])) = s
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = aq - d
	if C == 16384 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, _consts[25]))
	if 31 < uint32(aw) {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[26]))
	if C == ax {
		ay = 57624924
		az = *(*int32)(unsafe.Add(a, _consts[27]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
		*(*int32)(unsafe.Add(a, _consts[27])) = d
		aA = 57624928
		aB = *(*int32)(unsafe.Add(a, _consts[25]))
		*(*int32)(unsafe.Add(a, _consts[25])) = aB + 1
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b
	return
I:
	ar = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(ar) {
		goto h
	}
	as = 57624932
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	au = 57624936
	av = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = av + 1
	m.StepsLeft = b
	return
}
func Fn3564(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3543(m, q, bd, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
u:
	i = 57623504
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
	Fn4685(m, o)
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
	Fn3325(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = 57623504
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
	bg = Fn3544(m, J, K, c, f+12, 0, l0)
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
	aP = Fn4438(m, d)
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
	a5 = Fn4594(m, a4, j, l)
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
	x = Fn4433(m, e)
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
	aX = Fn24543(m, u+16, j+16, ae)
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
	aa = Fn4588(m, Z)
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
	bn = Fn3328(m, g, c, 8, int32(uint32(bm)>>31), f+12)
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
	Fn4701(m, o)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3709(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A|base.B2i32(z&536870912 == 0) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3304(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4685(m, p)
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
	Fn4685(m, ak)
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
	Fn4685(m, o)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = c
e:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if aS == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[18])) = l0
	goto s
l:
	m.StepsLeft = b - 1
	Fn3302(m, d)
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
	Fn4424(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = c
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	if Y == 1727 {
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
	aK = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn3334(m, c)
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
	Fn4701(m, aW)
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
	Fn3342(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4701(m, g)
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
	Fn4424(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
B:
	bd = 57623816
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[20])) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[19])) = bf
	*(*int32)(unsafe.Add(a, _consts[24])) = x
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = bg - e
	if an == 16384 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, _consts[25]))
	if 31 < uint32(bm) {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, _consts[26]))
	if an == bn {
		bo = 57624924
		bp = *(*int32)(unsafe.Add(a, _consts[27]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
		*(*int32)(unsafe.Add(a, _consts[27])) = e
		bq = 57624928
		br = *(*int32)(unsafe.Add(a, _consts[25]))
		*(*int32)(unsafe.Add(a, _consts[25])) = br + 1
		goto e
	}
k:
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
W:
	bh = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(bh) {
		goto k
	}
	bi = 57624932
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int32)(unsafe.Add(a, _consts[29])) = e
	bk = 57624936
	bl = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bl + 1
	goto e
C:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if bu == 149 {
		r = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = y
	ao = 57624192
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	r = ao
	goto f
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3319(m, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	n = 57623504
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
		U = 8620815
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
	a5 = Fn688(m, w)
	a = m.M
	b = m.StepsLeft
	p = a5
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn4519(m, 2, 8520099, e)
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
	Fn3317(m, f, 0)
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
	Fn3318(m, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 57623504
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
	Fn4424(m, h)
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
	Fn3317(m, f, 0)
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
	H = aF<<2 + 57621728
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
	aB = Fn4715(m, f, 0)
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
	Fn4519(m, 2, 8772439, 0)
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
	Fn4986(m, c)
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
	Fn3318(m, l3)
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
	Fn4986(m, c)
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
	ad = Fn4708(m, q+16, ac, e+44, z, 1, z, e+43)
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
	Fn4519(m, 2, 9022830, e+32)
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
	Fn4986(m, c)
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
	Fn4519(m, 2, 8798382, e+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 57621664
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
	Fn5030(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn3318(m, l3)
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
	U = 8667609
	goto i
u:
	p = 8681756
	goto e
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p = a4 + 16
	goto e
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn3515(m)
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
	bn = Fn3321(m, g, p, d+32, l4)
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
	ba = Fn4588(m, u)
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
	aw = Fn3322(m, l)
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
	ay = Fn4560(m)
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
	Fn3318(m, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = 57623504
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
	if e == 57623504 {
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
	Fn5030(m, z)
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
	Fn4424(m, h)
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
	aB = Fn4406(m, l1, 2, l4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3301(m)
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
	Fn3524(m)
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
	Fn4519(m, 8, 8463551, d)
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
	Fn4519(m, 8, 8463551, d+16)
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
	n = Fn4560(m)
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
	Fn3307(m)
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
	Fn4620(m, n)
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
	Fn3318(m, l4)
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
	Fn3319(m, l4)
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
	ae = Fn4606(m, g, 57623504)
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
	Fn3315(m)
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
	bw = Fn24543(m, D+16, f+16, am)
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
	bx = Fn3310(m, g, f)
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
	br = Fn4540(m, f)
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
	bH = Fn3308(m, g, Y)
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
func Fn4911(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	if Z != 0 {
		p = Z
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aa
	t = aa
	u = 57623232
i:
	m.StepsLeft = b - 1
	Fn4559(m, t, 8, 2818, 0)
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
	ad = *(*int32)(unsafe.Add(a, _consts[35]))
	if ad != 0 {
		p = ad
		goto e
	}
	m.StepsLeft = b - 1
	ae = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = ae
	t = ae
	u = 57623240
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, _consts[36]))
	if ab != 0 {
		p = ab
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW == 0 {
		*(*int32)(unsafe.Add(a, _consts[36])) = ac
		t = ac
		u = 57623236
		goto i
	}
a:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8680303, d)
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
	Fn4521(m, 64, 8702846, d+32)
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
	x = Fn24544(m, ai, 92, a4)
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
	Fn4519(m, 2, 8463684, d+48)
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
	al = Fn4785(m, c, 0)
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
	bh = Fn4796(m, c, h+12, h+8)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = 10716304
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
	n = Fn5034(m, l&-8+24)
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
	A = *(*int32)(unsafe.Add(a, _consts[38]))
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
	ay = 8497275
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[39]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[39]))))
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
		r = 8769194
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn4519(m, 8192, r, d+16)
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
	aP = Fn4558(m, 57623244, f)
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
	Fn4936(m, g, e, c, f)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[40]))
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
	bL = Fn4591(m, p, f, d - -64)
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
	Fn4986(m, f)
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
	Fn4986(m, c)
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
	bk = Fn4751(m, bi, y, z, y)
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
	at = 8457276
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[39]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[39]))))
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
	r = 8941039
	goto g
Q:
	R = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == R {
		goto d
	}
	aB = 8941094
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
	i = Fn5034(m, aH&-8+24)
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
	aN = Fn4558(m, 57623244, i)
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
	Fn4986(m, i)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto l
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[39]))))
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
	Fn4936(m, g, e, c, i)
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
func Fn5296(m *base.Module, l0 int32, l1 int32) int32 {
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
	a4 = Fn5180(m, b, aj)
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
	bZ = Fn5180(m, b, aa<<2)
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
func Fn5628(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, d, ak, o, al, F, G, H, am, I, J, e, K, an, ao int32
	var ap, f, aq, p, ar, as, at, y, au, L, N, z, av, aw, q, ax int32
	var r, ay, az, aA, aB, O, aC, c, aD, s, aE, aF, aG, A, aH, t int32
	var aI, aJ, aK, P, Q, R, B, k, S, aL, g, aM, T, aN, U, aO int32
	var aP, V, aQ, aR, aS, aT, aU, h, W, aV, X, aW, aX, aY, aZ, a0 int32
	var a1, Y, Z, a2, u, a3, a4, aa, l, i, ab, a5, a6, a7, ac, a8 int32
	var v, a9, ad, ba, bb, bc, ae, bd, C, be, bf, bg, bh, bi, bj, D int32
	var bk, bl, bm, bn, af, n, j, ag, bo, bp, ah, bq, w, ai, br, bs int32
	var bt, x, bu int32
	E = 0
	aj = m.G0
	d = aj - 48
	m.G0 = d
	if l0 == E {
		goto b
	}
	if l1 != 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		goto l
	}
	F = 1
	G = o - F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != F {
		goto m
	}
	I = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	J = H + G<<2
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if e == K {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ao - 1 {
	case 0, 8:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	C = Fn5581(m, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5578(m, bg, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	D = Fn5629(m, bj, C)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
t:
	bm = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if n == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bp - ag
	x = j
e:
	m.StepsLeft = b - 1
	Fn5577(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8472551
	m.StepsLeft = b - 1
	Fn5573(m, l0, 12, 9048617, d+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8537833
	m.StepsLeft = b - 1
	Fn5573(m, l0, 23, 9048617, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	am = *(*int32)(unsafe.Add(a, uint32(H+o<<2-8)))
	I = am
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8747482
	m.StepsLeft = b - 1
	Fn5573(m, l0, 10, 9048617, d+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	ap = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	f = m.T0[ap].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+132))
	as = *(*int32)(unsafe.Add(a, uint32(p)+128))
	m.StepsLeft = b - 1
	Fn5536(m, ar, 0, as, 12, p+136)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		u = f
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au <= 0 {
		u = f
		goto h
	}
	L = y
	N = f
	z = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(av+z<<2)))
	m.StepsLeft = b - 1
	q = Fn5493(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	ay = *(*int32)(unsafe.Add(a, uint32(r)+132))
	az = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn5536(m, ay, 0, az, 12, r+136)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = aB
x:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	c = Fn5629(m, aC, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+128))
	m.StepsLeft = b - 1
	Fn5536(m, aE, 0, aF, 12, s+136)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	A = Fn5586(m, N, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+132))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	Fn5536(m, aI, 0, aJ, 12, t+136)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	if c != 0 {
		goto y
	}
z:
	if q != 0 {
		goto A
	}
B:
	Y = z + 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y < a2 {
		L = Z
		N = A
		z = Y
		goto v
	}
	u = A
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5578(m, a3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)+200))
	if l == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a6 - ab
	m.StepsLeft = b - 1
	Fn5577(m, l0, i)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
w:
	O = r
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto C
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto z
C:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto E
	}
	X = P
F:
	aW = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto D
E:
	R = 0
	B = R
	k = Q
	S = R
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aL+B)))
	if g == 0 {
		h = k
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != 18 {
		h = k
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 0 {
		h = k
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN == 18 {
		h = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if U != 0 {
		goto H
	}
I:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V != 0 {
		goto J
	}
K:
	aS = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aU
c:
	W = S + 1
	if W < h {
		B = B + 4
		k = h
		S = W
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = aV
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto I
J:
	aQ = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto K
A:
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
f:
	m.StepsLeft = b - 1
	ac = Fn5588(m, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ac == 0 {
		goto L
	}
	ae = ac
M:
	m.StepsLeft = b - 1
	Fn5577(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto N
	}
	ad = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)+132))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+128))
	m.StepsLeft = b - 1
	Fn5536(m, ba, ad, bb, 12, v+136)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = ad
	goto M
N:
	m.StepsLeft = b - 1
	Fn5577(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn5571(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5571(m, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto t
d:
	m.StepsLeft = b - 1
	ah = Fn5588(m, D)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ah != 0 {
		x = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto O
	}
	ai = 0
	br = *(*int32)(unsafe.Add(a, uint32(w)+132))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+128))
	m.StepsLeft = b - 1
	Fn5536(m, br, ai, bs, 12, w+136)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	x = ai
	goto e
O:
	x = 0
	goto e
}
func Fn6605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, e, f, E, k, F, G, l, H, I, n, J, K, L, N int32
	var O, P, o, Q, R, p, S, q, T, r, U, V, W, s, X, Y int32
	var t, Z, aa, u, ab, v, ac, ad, ae, af, ag, w, ah, ai, aj, x int32
	var i, ak, al, y, z, am, an, h, A, ao, ap, aq, ar, B, as, at int32
	var au, av, aw, d, ax, C, ay, D, az, c int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if g != 0 {
		goto i
	}
j:
	e = 0
k:
	f = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch E {
	case 0:
		goto l
	case 1, 6:
		goto m
	case 2:
		goto n
	default:
		c = f
	case 4:
		goto o
	case 5:
		goto p
	}
b:
	m.StepsLeft = a
	return c
i:
	j = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if j != 0 {
		e = j
		goto k
	}
	goto j
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, C, 8416528)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, d, D, D)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = C
	goto b
q:
	m.StepsLeft = a - 1
	Fn6657(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = 524301
	goto c
e:
	m.StepsLeft = a - 1
	Fn6657(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 100
	goto c
m:
	if e == 0 {
		goto r
	}
	t = 0
	m.StepsLeft = a - 1
	Z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, l0, l1, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	switch Z {
	case 0:
		d = 100
		goto c
	default:
	case 2:
		c = f
		goto b
	}
r:
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if w != 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	ai = Fn6652(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto f
	}
	d = 524301
	goto c
n:
	if e == 0 {
		goto v
	}
	o = 0
	m.StepsLeft = a - 1
	Q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	switch Q {
	case 0:
		d = 100
		goto c
	default:
	case 2:
		c = f
		goto b
	}
v:
	if l2 != 0 {
		goto w
	}
	q = 0
	T = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	r = Fn11760(m, T, 9076941, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	if r == 0 {
		c = q
		goto b
	}
g:
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	W = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(V+W))) = -1
	s = 1
	if e == 0 {
		c = s
		goto b
	}
	m.StepsLeft = a - 1
	X = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	c = s
	goto b
p:
	m.StepsLeft = a - 1
	O = Fn6608(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
l:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if n != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	L = Fn6608(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
o:
	if g == 0 {
		goto y
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)+28))
	if k != 0 {
		goto z
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if l == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	H = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
y:
	m.StepsLeft = a
	return 1
z:
	m.StepsLeft = a - 1
	F = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
a:
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a
	return 1
x:
	m.StepsLeft = a - 1
	J = Fn6607(m, l0, n, l3, l4)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		c = f
		goto b
	}
	d = 524301
	goto c
w:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryFill(m, S, int32(0), p)
	goto g
f:
	if l0 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if i == 0 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	if ak&2 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(i)+20))
	y = x + al
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(y))) = 0
d:
	z = 1
	am = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if 0 < am {
		goto B
	}
h:
	if e == 0 {
		c = z
		goto b
	}
	m.StepsLeft = a - 1
	at = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = z
		goto b
	}
	goto e
s:
	u = 0
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	v = Fn11760(m, ab, 9076941, u)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	if v == 0 {
		c = u
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn6652(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto f
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn11763(m, af, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	d = 524301
	goto c
t:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryFill(m, ah, int32(0), w)
	goto u
B:
	an = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = an
	A = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)))
	ap = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	aq = Fn6607(m, ao+ap, h, l3, l4)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto q
	}
	B = A + 1
	as = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if B < as {
		h = h + 20
		A = B
		goto C
	}
	goto h
	goto h
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, y, z, A, f, i, c, h, B, C, d, D, j, k, l int32
	var E, n, o, p, F, q, G, H, r, s, t, I, u, J, K, v int32
	var L, w, N, O, P, g int32
	x = m.G0
	e = x - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = f & 4096
	if i != 0 {
		goto e
	}
	c = l0
f:
	if f&1 != 0 {
		goto g
	}
	if f&768 != 0 {
		goto h
	}
	if f&6 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn6605(m, c, z, i, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = O
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	c = e + 12
	goto f
a:
	g = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
g:
	h = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if B&774 != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	d = m.T0[C].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		h = n
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o != 0 {
		goto m
	}
	q = 1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == q {
		goto n
	}
	r = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	g = q
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
l:
	switch j - 1 {
	case 0, 1, 5:
		goto p
	default:
		goto a
	case 3:
	case 4:
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = H
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
i:
	m.StepsLeft = b - 1
	u = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, v, 8416441)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11757(m, 13, 524303, w, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = v
	goto c
}
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, k, b, z, A, B, l, C, i, D, n, o, p, E, F, G int32
	var H, I, q, e, f, c, g, j, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, r int32
	var s, t, ax, ay, az, aA, aB, aC, u, aD, aE, aF, v, w, aG, aH int32
	var aI, aJ, aK, aL, aM, x, aN, y int32
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = d - 1
	b = Fn11760(m, 100, 9076941, h)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	m.StepsLeft = d - 1
	i = Fn6761(m, l1)
	a = m.M
	d = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	q = 0
	e = q
	f = q
	c = k
	g = h
	j = h
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	switch J {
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
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	default:
	}
b:
	c = c + 8
	goto c
a:
	m.StepsLeft = d
	return 0
g:
	m.StepsLeft = d - 1
	Fn11755(m)
	a = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11756(m, 9076941, 0, 8612690)
	a = m.M
	d = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = d - 1
	Fn11757(m, 6, 524294, l, l)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
d:
	m.StepsLeft = d
	return y
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n - o
	if o < n {
		y = 0
		goto d
	}
	p = 0
	m.StepsLeft = d - 1
	Fn11763(m, p, 9076941, p)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	Fn11514(m, F)
	a = m.M
	d = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11763(m, b, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
i:
	r = 3
	if g&-3|(base.B2i32(f != r)|base.B2i32(e != r)|base.B2i32(1 < uint32(j))) != 0 {
		goto C
	}
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = d - 1
	aE = Fn11517(m, l2)
	a = m.M
	d = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v - w
	if v <= w {
		goto D
	}
f:
	m.StepsLeft = d - 1
	Fn11755(m)
	a = m.M
	d = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11756(m, 9076941, 0, 8612690)
	a = m.M
	d = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = d - 1
	Fn11757(m, 6, 786691, x, x)
	a = m.M
	d = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
B:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto b
A:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	c = c + 8
	goto c
z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	c = c + 8
	goto c
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	c = c + 8
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	e = e + 1
	c = c + 8
	goto c
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	c = c + 8
	goto c
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	c = c + 8
	goto c
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	c = c + 8
	goto c
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	c = c + 8
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	c = c + 8
	g = g + 1
	goto c
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	c = c + 8
	g = g + 1
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	c = c + 8
	j = j + 1
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	c = c + 8
	goto c
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	c = c + 8
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	f = f + 1
	c = c + 8
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	f = f + 1
	c = c + 8
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	f = f + 1
	c = c + 8
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	e = e + 1
	c = c + 8
	goto c
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	e = e + 1
	c = c + 8
	goto c
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s - t
	if s <= t {
		goto E
	}
F:
	m.StepsLeft = d - 1
	Fn11755(m)
	a = m.M
	d = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11756(m, 9076941, 0, 8612690)
	a = m.M
	d = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = d - 1
	Fn11757(m, 6, 193, u, u)
	a = m.M
	d = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = d
	return 0
E:
	m.StepsLeft = d - 1
	Fn11763(m, i, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	Fn11514(m, ay)
	a = m.M
	d = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11763(m, b, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	y = b
	goto d
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = d - 1
	Fn11763(m, aG, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	Fn11514(m, aI)
	a = m.M
	d = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn11763(m, b, 9076941, 0)
	a = m.M
	d = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, w, b, q, x, y, z, A, B, C, D, r, E, F, g, G int32
	var H, I, J, h, K, L, N, O, i, P, Q, R, S, T, U, s int32
	var t, V, W, X, Y, Z, aa, ab, u, j, ac, ad, ae, v, af, ag int32
	var ah, ai, aj, ak, al, am, k, l, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, f, n, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var o, aJ, aK, aL, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, d int32
	e = 0
	w = m.G0
	b = w - 416
	m.G0 = b
	q = b + 256
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	y = Fn6584(m, q, 80, x, 1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	m.StepsLeft = c - 1
	A = Fn6358(m, l2, 9047656, b+240)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9076941
	m.StepsLeft = c - 1
	C = Fn6358(m, l2, 9067428, b+224)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C <= 0 {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9076941
	g = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	m.StepsLeft = c - 1
	G = Fn6358(m, l2, 8514223, b+208)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G <= 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn6346(m, l2, 9076889)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I <= 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9076941
	m.StepsLeft = c - 1
	T = Fn6358(m, l2, 9068149, b+160)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T <= 0 {
		d = e
		goto a
	}
	s = b + 336
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = c - 1
	W = Fn6584(m, s, 80, V, 1)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	m.StepsLeft = c - 1
	Y = Fn6358(m, l2, 9047675, b+144)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y <= 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9076941
	m.StepsLeft = c - 1
	aa = Fn6358(m, l2, 9067440, b+128)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa <= 0 {
		d = e
		goto a
	}
	u = l3 + 8
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	switch ac {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = e
	}
a:
	m.G0 = b + 416
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	m.StepsLeft = c - 1
	N = Fn6358(m, l2, 9043672, b+192)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N <= 0 {
		d = e
		goto a
	}
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9076941
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	m.StepsLeft = c - 1
	R = Fn6358(m, l2, 9043627, b+176)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R <= 0 {
		d = e
		goto a
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9076941
	m.StepsLeft = c - 1
	al = Fn6358(m, l2, 9067998, b+112)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al <= 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9076941
	l = l3 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	m.StepsLeft = c - 1
	an = Fn6358(m, l2, 9067831, b+96)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an <= 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	aq = Fn8520(m, l2, ap, l)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq <= 0 {
		goto j
	}
	m.StepsLeft = c - 1
	as = Fn6346(m, l2, 9076890)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as <= 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if au != 0 {
		goto l
	}
m:
	d = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9076941
	m.StepsLeft = c - 1
	ad = Fn6358(m, l2, 9032668, b+16)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad <= 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	m.StepsLeft = c - 1
	ah = Fn6358(m, l2, 8514539, b)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah <= 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	aj = Fn6346(m, l2, 9076890)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	d = base.B2i32(0 < aj)
	goto a
i:
	d = 0
	goto a
j:
	d = 0
	goto a
k:
	d = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9076941
	m.StepsLeft = c - 1
	av = Fn6358(m, l2, 9068074, b+80)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av <= 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9076941
	n = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	m.StepsLeft = c - 1
	ax = Fn6358(m, l2, 9033295, b - -64)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax <= 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = c - 1
	aB = Fn6562(m, l2, aA)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB <= 0 {
		goto p
	}
	m.StepsLeft = c - 1
	aD = Fn6346(m, l2, 9076890)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD <= 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9076941
	m.StepsLeft = c - 1
	aP = Fn6358(m, l2, 9033615, b+32)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP <= 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = c - 1
	aT = Fn8521(m, l2, aR, aS)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT <= 0 {
		d = 0
		goto a
	}
	goto m
n:
	d = 0
	goto a
o:
	d = 0
	goto a
p:
	d = 0
	goto a
q:
	d = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9076941
	m.StepsLeft = c - 1
	aH = Fn6358(m, l2, 9033054, b+48)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH <= 0 {
		goto v
	}
	o = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = c - 1
	aL = Fn6900(m, l2, o, aK, l3+20)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL <= 0 {
		d = o
		goto a
	}
	m.StepsLeft = c - 1
	aN = Fn6346(m, l2, 9076890)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN <= 0 {
		d = o
		goto a
	}
	goto s
v:
	d = 0
	goto a
t:
	d = 0
	goto a
u:
	d = 0
	goto a
}
func Fn8295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, al, c, am, an, ao, v, ap, aq, w, ar, x, as, y, at, z int32
	var A, B, au, C, av, D, aw, p, ax, l, h, n, E, F, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, q, aH, G, aI, H, aJ, I, aK, aL int32
	var aM, J, aN, aO, f, K, aP, aQ, aR, r, aS, aT, aU, L, aV, s int32
	var aW, aX, aY, N, aZ, O, P, a0, a1, a2, a3, a4, a5, Q, a6, R int32
	var a7, t, a8, S, T, a9, d, g, i, ba, bb, U, bc, V, bd, be int32
	var W, bf, X, j, bg, bh, Y, bi, Z, bj, aa, bk, bl, ab, bm, bn int32
	var bo, bp, ac, bq, ad, br, bs, ae, bt, bu, bv, bw, af, bx, by, ag int32
	var bz, ah, bA, bB, ai, bC, aj, bD, k, bE, bF, ak, e, bG, bH, bI int32
	var u int32
	o = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if l0 != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450752)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, v, v)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	u = o
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
n:
	m.StepsLeft = a - 1
	Fn8429(m, l0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if w == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(b, uint32(w)+56))
	A = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if base.B2i32(z == A)|base.B2i32(z == B) == A {
		goto p
	}
	m.StepsLeft = a - 1
	p = Fn6897(m, B, 14)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, ai, 8450752)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, aj, aj)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	e = ai
b:
	m.StepsLeft = a - 1
	Fn8429(m, l0)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	bH = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8276(m, bH)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	u = e
	goto e
l:
	am = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if am != 0 {
		goto n
	}
	goto m
a:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, x, 8450752)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 154, y, y)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = x
	goto b
p:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, C, 8450752)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 786691, D, D)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = C
	goto b
c:
	bE = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8276(m, bE)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = ak
	if ak < k {
		u = 1
		goto e
	}
	e = k
	goto b
q:
	l = 1
	h = 0
	n = o
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(h)+16))
	F = 1
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = E - F
	if F < E {
		goto f
	}
	ay = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	Fn11763(m, ay, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn11514(m, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, h, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8276(m, aD)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	if l == 1 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(b, uint32(aI)+20))
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	I = Fn8867(m, H, 14, p, aJ, 3890, 3891, 3892)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if I != 0 {
		f = I
		K = H
		goto g
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450752)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 150, J, J)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = -2
	goto b
t:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = d
	be = *(*int32)(unsafe.Add(b, uint32(d)+20))
	W = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if W == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(b, uint32(W)+108))
	X = bf
w:
	m.StepsLeft = a - 1
	j = m.T0[be].(func(*base.Module, int32) int32)(m, X)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = j
	if j == 0 {
		goto x
	}
	if l1 != 8192 {
		goto y
	}
	if i != 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if ae == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	bt = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, j, g, 0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	k = bt
	goto c
d:
	if g == 0 {
		goto A
	}
B:
	goto t
g:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn8273(m, K, aQ, aR)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	if r == 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	L = c + 12
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn8242(m, aT, aU, L, aV)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if base.B2i32(s == 0)|1 != 0 {
		t = n
		goto i
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	N = Fn8242(m, 0, aX, L, aY)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if N != 0 {
		t = N
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	P = 1
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = O - P
	if O <= P {
		goto D
	}
E:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, Q, 8450752)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, R, R)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = Q
	goto b
F:
	aO = *(*int32)(unsafe.Add(b, uint32(q)+12))
	f = q
	K = aO
	goto g
s:
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	q = Fn8865(m, aF, 14, p, aG, 3890, 3891, 3892)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if q != 0 {
		goto F
	}
	G = 0
	d = G
	g = G
	i = n
	goto d
j:
	m.StepsLeft = a - 1
	Fn8276(m, r)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = f
	g = S
	i = T
	goto d
C:
	S = 0
	T = n
	goto j
i:
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if a8 != 0 {
		d = f
		g = s
		i = t
		goto d
	}
	S = s
	T = t
	goto j
D:
	a0 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn11763(m, a0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	Fn11514(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto E
A:
	if uint32(l) < 2 {
		l = l + 1
		h = d
		n = i
		goto r
	}
	goto B
u:
	m.StepsLeft = a - 1
	Fn7600(m, d)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, U, 8450752)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, V, V)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = U
	goto b
v:
	X = 0
	goto w
x:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, Y, 8450752)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, Z, Z)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = Y
	goto b
G:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, ag, 8450752)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 134, ah, ah)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = ag
	goto b
y:
	if l1 != 4096 {
		goto G
	}
	if i != 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if ab == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bm = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, j, g, 0)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	k = bm
	goto c
k:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450752)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 150, ac, ac)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = -2
	goto b
H:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if aa == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bk = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, g, i, 0)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	k = bk
	goto c
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450752)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 150, af, af)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = -2
	goto b
z:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if ad == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	br = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, g, i, 0)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	k = br
	goto c
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, O, c, d, P, Q, R, z, S, k, T, r, U, A, V, s int32
	var B, W, X, Y, Z, aa, ab, ac, ad, ae, af, t, ag, ah, ai, aj int32
	var ak, al, am, l, an, ao, ap, u, aq, ar, as, f, at, au, av, C int32
	var D, v, aw, ax, ay, E, az, F, aA, aB, G, aC, H, aD, aE, aF int32
	var aG, w, x, I, aH, y, aI, aJ, J, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, j, aT, aU, aV, aW, aX, aY, K, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, i, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, n, o, p, q, bm, bn, bo, bp, bq, br, e, bs, bt, bu int32
	var L, N, bv, bw, bx, h int32
	g = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if P == g {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	r = T + 32
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	s = U + V
	if l1 == 0 {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(ac) < uint32(s) {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if l4 == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(aj) < uint32(r) {
		goto m
	}
	l = d + 12
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 32
	an = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = 0
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	f = Fn8428(m, aq, ar, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if f == 0 {
		e = u
		goto b
	}
	m.StepsLeft = b - 1
	au = Fn8295(m, f, 4096)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au <= 0 {
		goto n
	}
	C = l1 + ap*t
	D = l3 + ao*t
	v = 0
	if f == v {
		w = v
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw != 4096 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if F == 0 {
		goto p
	}
	if D != 0 {
		goto q
	}
	H = C
r:
	if H != 0 {
		w = v
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, F, C, c+24, D, c+20)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = aF
e:
	x = w
f:
	if x <= 0 {
		goto s
	}
	I = c + 24
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = d + 8
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if aH != aJ {
		goto t
	}
	J = c + 20
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aK != 32 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn8427(m, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	j = Fn8428(m, aQ, aR, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if j == 0 {
		e = u
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn6905(m, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU <= 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aW = Fn6909(m, j, c+28)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW <= 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = 1 - t
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a0 = Fn8267(m, aY, 8403720, l1+aP*K, aZ, c+24)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if a2 != a4 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn8427(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	i = Fn8428(m, a8, a9, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if i == 0 {
		e = u
		goto b
	}
	m.StepsLeft = b - 1
	bc = Fn8292(m, i)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	bf = Fn8293(m, i, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bh = Fn8294(m, i, l3+K<<5, c+20)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		goto B
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if bj == bl {
		goto C
	}
	n = i
	o = J
	p = l
	q = 8419161
d:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	m.StepsLeft = b - 1
	Fn11757(m, 57, 786691, q, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	e = n
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	Fn6424(m, l3, bt+32)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	L = e
	N = g
D:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn8248(m, bv)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8427(m, L)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	h = N
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
g:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 128, z, z)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		h = g
		goto c
	}
a:
	m.StepsLeft = b
	return 0
h:
	if l2|l4 == 0 {
		h = g
		goto c
	}
	if l2 != 0 {
		goto E
	}
F:
	B = 1
	if l4 == 0 {
		h = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	h = B
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	goto F
i:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 248, 8551251, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = g
	goto c
j:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 247, 8542929, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = g
	goto c
k:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 106, 8621478, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto c
l:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 247, 8542973, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = g
	goto c
m:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675574)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11757(m, 57, 106, 8621530, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = g
	goto c
n:
	e = f
	goto b
o:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675613)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 151, E, E)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = -1
	goto f
p:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8675613)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, 150, G, G)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = -2
	goto f
q:
	H = 0
	goto r
s:
	e = f
	goto b
t:
	n = f
	o = I
	p = y
	q = 8419119
	goto d
u:
	n = f
	o = J
	p = y
	q = 8419161
	goto d
v:
	e = j
	goto b
w:
	e = j
	goto b
x:
	e = j
	goto b
y:
	n = j
	o = I
	p = l
	q = 8419077
	goto d
z:
	e = i
	goto b
A:
	e = i
	goto b
B:
	e = i
	goto b
C:
	L = i
	N = 1
	goto D
}
func Fn11945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ai, c, j, aj, C, ak, L, k, z, al, am, an, N, ao, ap int32
	var aq, ar, as, O, at, au, av, aw, ax, ay, az, aA, w, aB, aC, d int32
	var aD, aE, aF, f, P, aG, n, D, Q, aH, aI, E, aJ, R, aK, aL int32
	var F, aM, aN, aO, A, aP, aQ, aR, aS, aT, aU, aV, S, T, U, aW int32
	var aX, aY, aZ, a0, a1, V, x, B, a2, e, a3, a4, y, a5, W, a6 int32
	var a7, a8, G, a9, ba, X, Y, o, H, I, Z, bb, bc, bd, be, aa int32
	var bf, bg, bh, bi, l, bj, bk, bl, bm, ab, bn, bo, ac, bp, ad, bq int32
	var br, bs, bt, bu, ae, bv, bw, bx, by, bz, bA, bB, g, h, i, p int32
	var q, r, s, bC, bD, af, bE, t, u, v, bF, ag, bG, bH, bI, ah int32
	var bJ, bK, bL, J int32
	_, _, _, _, _ = ap, ar, aE, a0, bK
	K = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == K {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = aj
q:
	if l1 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = ak
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn6330(m, 57181448)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if z == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ap = Fn6345(m, z, 129, 0, c+44)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	av = Fn6585(m, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn6577(m, av)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn8036(m, ax)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = az
g:
	if w != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	a0 = Fn6329(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = 0
	h = 148
	i = K
b:
	p = 0
	q = g
	r = h
	s = i
c:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8566546)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = b - 1
	Fn11757(m, 46, r, af, af)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	t = p
	u = q
	v = s
d:
	m.StepsLeft = b - 1
	Fn8551(m, v)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ag = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11765(m, bG, bH, 9076941, ag)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	m.StepsLeft = b - 1
	Fn11765(m, u, t, 9076941, ah)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn6331(m, z)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	J = ag
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return J
p:
	C = 0
	goto q
r:
	L = 0
	goto s
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8566546)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11757(m, 46, 524320, N, N)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = 0
	goto h
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		w = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	w = O
	goto g
i:
	g = f
	h = 194
	i = d
	goto b
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	e = Fn8593(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if e <= 0 {
		goto w
	}
	if k == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 == 0 {
		goto j
	}
	X = 1
	Y = l0 + 16
x:
	o = 0
	H = X
	I = Y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == Z {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bc = Fn8571(m, bb, Z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if 0 < bc {
		goto z
	}
	if k != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if be != 0 {
		goto l
	}
	aa = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11765(m, bf, bg, 9076941, aa)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	m.StepsLeft = b - 1
	Fn11742(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	l = aa
m:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bl = Fn8559(m, bj, 0, bk, B, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		goto A
	}
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ab = Fn6604(m, 57157460)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	if ab == 0 {
		goto B
	}
	if n == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ac = bo
D:
	if ac&2097152 == 0 {
		goto n
	}
	if x != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	ad = Fn8590(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	if ad != 0 {
		goto n
	}
	t = e
	u = l
	v = d
	goto d
o:
	V = 0
	x = V
	B = V
	goto e
v:
	m.StepsLeft = b - 1
	aB = Fn8594(m, w)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn8576(m, C, aB, L)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn6327(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = 0
	P = 101
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d != 0 {
		goto G
	}
	n = w
H:
	D = 0
	Q = base.B2i32(k != D)
	m.StepsLeft = b - 1
	aH = Fn8559(m, aG, n, D, D, Q)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		g = f
		h = P
		i = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	aT = Fn8583(m, E, aS, c+20)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT <= 0 {
		goto J
	}
	if n == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	S = aV
L:
	if S&2097152 != 0 {
		goto M
	}
	if l2 == 0 {
		goto o
	}
	g = f
	h = 194
	i = d
	goto b
G:
	n = d
	goto H
I:
	if E == 0 {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	R = aJ
O:
	m.StepsLeft = b - 1
	aK = Fn8587(m, R)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn6575(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aN == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	A = Fn8585(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if A < 0 {
		goto P
	}
	if A == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aQ = Fn8544(m, C, c, A, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if 0 < aQ {
		x = A
		B = c
		goto e
	}
	t = 0
	u = f
	v = d
	goto d
N:
	R = 0
	goto O
P:
	g = f
	h = 524294
	i = d
	goto b
J:
	g = f
	h = 102
	i = d
	goto b
K:
	S = 0
	goto L
M:
	if l2 == 0 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T-17) < 4294967283 {
		goto R
	}
	U = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aY = Fn8558(m, aW, 17, T, aX)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 < aY {
		x = U
		B = c + 20
		goto e
	}
	p = U
	q = f
	r = 184
	s = d
	goto c
Q:
	g = f
	h = 200
	i = d
	goto b
R:
	g = f
	h = 184
	i = d
	goto b
w:
	t = 0
	u = f
	v = d
	goto d
j:
	m.StepsLeft = b - 1
	y = Fn11759(m, e, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if y == 0 {
		goto S
	}
	W = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	a7 = Fn8574(m, a6, y)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 <= 0 {
		goto T
	}
	G = l0 + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 != 0 {
		o = y
		H = W
		I = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	if k != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn11742(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	X = W
	Y = G
	goto x
S:
	t = e
	u = f
	v = d
	goto d
T:
	t = e
	u = y
	v = d
	goto d
U:
	o = 0
	H = 0
	I = G
	goto k
l:
	p = e
	q = o
	r = 118
	s = d
	goto c
y:
	l = o
	goto m
z:
	l = o
	goto m
A:
	p = e
	q = l
	r = P
	s = d
	goto c
f:
	m.StepsLeft = b - 1
	Fn8551(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if H != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn11765(m, l, e, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	J = z
	goto h
B:
	p = e
	q = l
	r = 524301
	s = d
	goto c
n:
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bt = Fn8579(m, br, bs, c+20)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bv != -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6629(m, ae)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto f
C:
	ac = 0
	goto D
E:
	base.MemoryCopy(m, c+20, B, x)
	goto F
X:
	p = e
	q = l
	r = 102
	s = d
	goto c
V:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11765(m, by, bz, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto W
}
func Fn12146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, l, A, c, s, B, V, C, d, W, q, X, Y, D, Z int32
	var aa, u, E, ab, F, ac, G, ad, h, ae, af, H, I, J, v, K int32
	var ag, e, t, w, g, ah, r, ai, aj, L, ak, N, al, x, O, am int32
	var P, an, Q, ao, i, ap, aq, ar, as, n, at, au, av, f, R, aw int32
	var o, S, p, ax, T, j, k, U int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y + 1
	if l3 != 125 {
		c = z
		goto e
	}
	l = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		c = l
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(A != 32)&base.B2i32(A != 9) != 0 {
		c = l
		goto e
	}
	l = l + 1
	goto i
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(l1) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - V
	C = 0
	if base.B2i32(l2 == C)|base.B2i32(s == 42) == C {
		goto k
	}
	if s == 42 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((as-48)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return k
j:
	if s != 42 {
		goto l
	}
	B = 160
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = B
	j = c
	k = 0
	goto a
l:
	B = 162
	goto m
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(R+128) < uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f - R
	if s == 42 {
		j = f
		k = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aw == f {
		goto o
	}
	if l3 != 125 {
		p = f
		goto f
	}
	o = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		p = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) != 0 {
		p = o
		goto f
	}
	o = o + 1
	goto p
q:
	f = e + 1
	goto d
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 192 {
		h = d
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = W & 63
	if d&32 == 0 {
		goto r
	}
	if d&16 == 0 {
		goto s
	}
	if d&8 == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = 63
	E = aa & u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = ab & u
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	G = ac & u
	if d&4 == 0 {
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	h = ad&63 | (d<<30&1073741824 | q<<24 | G<<18 | F<<12 | E<<6)
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[43]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+11022992+h&127<<1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[44]))))
	if H != 13 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
r:
	h = d<<6&1984 | q
	goto b
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = X&63 | (d<<12&61440 | q<<6)
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	D = 63
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = Y&D | (d<<18&1835008 | q<<12 | Z&D<<6)
	goto b
u:
	h = d<<24&50331648 | q<<18 | G<<12 | F<<6 | E
	goto b
v:
	I = h
	J = H
	v = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J & 255
	if base.B2i32(K == 13)|base.B2i32(I == 95) == 0 {
		goto x
	}
y:
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 1
	if uint32(l1) <= uint32(t) {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if w < -64 {
		e = t
		goto z
	}
	g = w & 255
	if uint32(w) < 4294967232 {
		i = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	r = ah & 63
	if g&32 == 0 {
		i = r | g<<6&1984
		goto c
	}
	if g&16 == 0 {
		goto A
	}
	if g&8 == 0 {
		goto B
	}
	N = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	x = 63
	O = al & x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	P = am & x
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	Q = an & x
	if g&N == 0 {
		i = O | (g<<24&50331648 | r<<18 | P<<12 | Q<<6)
		goto c
	}
	U = 6
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	i = ao&63 | (g<<30&1073741824 | r<<24 | P<<18 | Q<<12 | O<<(uint(U)%32))
c:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[43]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8+11022992+i&127<<1))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[44]))))
	I = i
	J = ar
	v = t
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[45])))
	if ag != 1 {
		f = v
		goto d
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = ai&63 | (g<<12&61440 | r<<6)
	goto c
B:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	L = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = aj&L | (g<<18&1835008 | r<<12 | ak&L<<6)
	goto c
g:
	n = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(n) {
		f = n
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	if av&16 == 0 {
		f = n
		goto d
	}
	n = n + 1
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	j = f
	k = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 162
	j = f
	k = 0
	goto a
f:
	if uint32(p) < uint32(l1) {
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	j = p
	k = 0
	goto a
E:
	T = 1
	j = p + T
	k = T
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l3 == ax {
		goto E
	}
	goto h
	goto h
}
func Fn12171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[43]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<8+11022992+j&127<<1))))
	ac = aL * 12
	if i == j {
		c = n
		d = l
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	if i == aM+j {
		c = n
		d = l
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[47]))))
	D = aN<<2 + 10985568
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
func Fn12902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, k, aw, l, ax, d, O, ay, az, aA, aB, aC, c, aD, aE, aF int32
	var e, s, aG, aH, aI, aJ, h, P, t, aK, Q, aL, aM, aN, n, R int32
	var u, S, T, U, v, V, W, X, aO, Y, Z, aa, w, ab, ac, x int32
	var aP, ad, ae, y, aQ, aR, aS, z, aT, af, aU, aV, aW, o, ag, A int32
	var aX, aY, B, aZ, a0, a1, a2, i, ah, ai, aj, a3, ak, al, f, C int32
	var a4, D, a5, am, a6, a7, a8, p, an, E, a9, ba, F, bb, bc, bd int32
	var be, j int32
	var g, G, ao, q, H, ap, aq, I, ar, r, J, as, K, at, L, au int64
	var N int64
	_, _, _, _, _, _ = aH, aL, aU, a0, a6, bc
	av = m.G0
	k = av - 16
	m.G0 = k
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto f
	}
	c = O
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	aE = Fn12935(m, aD, k+12, l0, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn12836(m, l0, aR, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aT <= z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = z + 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	o = aW + z*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = 13
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ag != 0 {
		goto k
	}
	A = l0
l:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+27)))
	aY = aX | 2
	*(*uint16)(unsafe.Add(a, uint32(A)+27)) = uint16(aY)
	B = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aZ <= B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	i = a2 + B*20
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ak == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = al + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	C = al + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	m.StepsLeft = b - 1
	Fn12836(m, l0, ak, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 <= D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p = a8 + D*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p))) = 13
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if an != 0 {
		goto p
	}
	E = l0
q:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+27)))
	ba = a9 | 2
	*(*uint16)(unsafe.Add(a, uint32(E)+27)) = uint16(ba)
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bb <= F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+104))
	j = be + F*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j))) = 164
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ay == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	aB = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto g
s:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aA = az | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aA)
	goto t
a:
	m.StepsLeft = b
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(aj)
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a3 | 16384
	goto b
u:
	ai = 0
	if u <= ai {
		goto b
	}
	aj = ai
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aG <= s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = aJ + s*20
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = 72
w:
	if e == 0 {
		goto x
	}
	if e < 0 {
		goto b
	}
	g = base.I64_extend_i32_u(e)
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 8 <= uint32(e) {
		goto y
	}
	if e == 1 {
		goto u
	}
	x = 40
	K = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = K << 1
	if uint64(K) < 4 {
		x = x - 10
		K = at
		goto z
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(at)&6<<1)+uint32(_consts[48]))))
	if u <= base.I32_extend16_s(x+aP-20) {
		goto b
	}
	ad = 40
	L = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = L << 1
	ae = ad - 10
	if uint64(L) < 4 {
		ad = ae
		L = au
		goto A
	}
	y = ae
	N = au
e:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&7<<1)+uint32(_consts[48]))))
	aj = y + aQ - 10
	goto d
v:
	m.StepsLeft = b - 1
	aH = Fn12430(m, c, 72, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(aK <= t) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
		aN = *(*int32)(unsafe.Add(a, uint32(c)+104))
		n = aN + t*20
		R = 0
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(n))) = 9
		goto b
	}
	Q = 0
	m.StepsLeft = b - 1
	aL = Fn12430(m, c, 9, Q, l2, Q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
y:
	S = 40
	if 256 <= uint32(e) {
		goto B
	}
	v = S
	q = g
C:
	if 16 <= uint64(q) {
		goto D
	}
	X = v
	aq = q
E:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq)&7<<1)+uint32(_consts[48]))))
	if u <= base.I32_extend16_s(X+aO-10) {
		goto b
	}
	Y = 40
	if 256 <= uint32(e) {
		goto F
	}
	w = Y
	r = g
G:
	if uint64(r) < 16 {
		y = w
		N = r
		goto e
	}
	ab = w
	J = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int64(uint64(J) >> 1)
	ac = ab + 10
	if 31 < uint64(J) {
		ab = ac
		J = as
		goto H
	}
	y = ac
	N = as
	goto e
B:
	T = S
	G = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int64(uint64(G) >> 4)
	U = T + 40
	if 4095 < uint64(G) {
		T = U
		G = ao
		goto I
	}
	v = U
	q = ao
	goto C
D:
	V = v
	H = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int64(uint64(H) >> 1)
	W = V + 10
	if 31 < uint64(H) {
		V = W
		H = ap
		goto J
	}
	X = W
	aq = ap
	goto E
F:
	Z = Y
	I = g
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int64(uint64(I) >> 4)
	aa = Z + 40
	if 4095 < uint64(I) {
		Z = aa
		I = ar
		goto K
	}
	w = aa
	r = ar
	goto G
i:
	af = 0
	m.StepsLeft = b - 1
	aU = Fn12430(m, c, 13, d, af, af)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto j
k:
	A = ag
	goto l
m:
	m.StepsLeft = b - 1
	a0 = Fn12430(m, c, 17, d, l2, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
n:
	am = 0
	m.StepsLeft = b - 1
	a6 = Fn12430(m, c, 13, f, am, am)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
p:
	E = an
	goto q
r:
	m.StepsLeft = b - 1
	bc = Fn12430(m, c, 164, d, C, f)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn12251(m, ap, base.I64_extend_i32_u(d<<2))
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))))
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
	aa = 11115904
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[49]))))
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
	W = Fn24556(m, A)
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
	aC = Fn24556(m, X+Y)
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
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[49]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[49]))))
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
	Fn12290(m, l0, 9014573, l)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto n
g:
	aY = *(*int32)(unsafe.Add(a, _consts[50]))
	if aY != 0 {
		goto R
	}
S:
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn12231(m, e, c)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = 57636660
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = a3 - a0
	a4 = 57636696
	a5 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = a5 - 1
	goto S
}
func Fn13129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, ab, ac, ad, k, ae, af, l, n, ag, ah, ai, aj, ak, o int32
	var al, am, p, c, q, an, d, r, ao, ap, s, aq, ar, t, u, as int32
	var v, w, h, x, y, z, at, au, av, aw, ax, A, ay, az, B, e int32
	var C, aA, f, D, aB, aC, E, aD, aE, F, G, aF, H, I, J, aG int32
	var aH, aI, aJ, K, L, aK, aL, aM, aN, N, O, aO, aP, aQ, aR, g int32
	var P, Q, aS, aT, aU, aV, R, S, aW, aX, aY, aZ, T, U, V, a0 int32
	var a1, a2, a3, W, X, a4, a5, a6, a7, Y, Z, aa, a8, a9, ba, bb int32
	if l4 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + 5
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = ad + i
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(k))) = af
g:
	if 2 <= uint32(l2) {
		goto n
	}
	if l2 != 0 {
		goto e
	}
	g = 1
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = P + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Q) < uint32(aS) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn12241(m, l0, l5, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = R + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aW) <= uint32(S) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = 63
	*(*uint8)(unsafe.Add(a, uint32(aY+R))) = uint8(aZ)
q:
	if l2 == 1 {
		goto b
	}
	T = l2 - 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = U + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a0) <= uint32(V) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = 44
	*(*uint8)(unsafe.Add(a, uint32(a2+U))) = uint8(a3)
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = W + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a4) <= uint32(X) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = 63
	*(*uint8)(unsafe.Add(a, uint32(a6+W))) = uint8(a7)
v:
	Y = T - 1
	if Y != 0 {
		T = Y
		goto r
	}
	if uint32(l2) < 2 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a8) <= uint32(aa) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = 41
	*(*uint8)(unsafe.Add(a, uint32(ba+Z))) = uint8(bb)
b:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 9032156, 5)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(ak+l3<<1))))
	switch o - 65534 {
	case 0:
		c = 8909393
		goto i
	case 1:
		goto x
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	p = *(*int32)(unsafe.Add(a, uint32(am+base.I32_extend16_s(o)*12)))
	if p == 0 {
		goto y
	}
	c = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	an = Fn24556(m, c)
	a = m.M
	b = m.StepsLeft
	d = an & 1073741823
	r = q + d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ao) <= uint32(r) {
		t = c
		u = d
		goto j
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if d == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ap+q, c, d)
c:
	v = 0
	if l2 == 1 {
		g = v
		goto h
	}
	w = 1
	h = l3<<(uint(w)%32) + 2
	x = l2 - w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = y + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(at) <= uint32(z) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = 44
	*(*uint8)(unsafe.Add(a, uint32(av+y))) = uint8(aw)
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ax+h))))
	switch A - 65534 {
	case 0:
		e = 8909393
		goto k
	case 1:
		goto C
	default:
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	B = *(*int32)(unsafe.Add(a, uint32(az+base.I32_extend16_s(A)*12)))
	if B == 0 {
		goto D
	}
	e = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aA = Fn24556(m, e)
	a = m.M
	b = m.StepsLeft
	f = aA & 1073741823
	D = C + f
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aB) <= uint32(D) {
		F = e
		G = f
		goto l
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	if f == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aC+C, e, f)
d:
	H = x - 1
	if H != 0 {
		h = h + 2
		x = H
		goto z
	}
	if uint32(l2) < 2 {
		g = v
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = I + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aG) <= uint32(J) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = 41
	*(*uint8)(unsafe.Add(a, uint32(aI+I))) = uint8(aJ)
F:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = K + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aK) <= uint32(L) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(aM+K))) = uint8(aN)
H:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = N + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aO) <= uint32(O) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = 40
	*(*uint8)(unsafe.Add(a, uint32(aQ+N))) = uint8(aR)
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = 40
	*(*uint8)(unsafe.Add(a, uint32(ai+l))) = uint8(aj)
	goto e
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(ag) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn12241(m, l0, 9004600, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn12241(m, l0, t, u)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
y:
	s = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aq) < uint32(ar) {
		goto c
	}
	t = s
	u = s
	goto j
x:
	c = 8751602
	goto i
A:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 8980946, 1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto B
l:
	m.StepsLeft = b - 1
	Fn12241(m, l0, F, G)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
D:
	E = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aD) < uint32(aE) {
		goto d
	}
	F = E
	G = E
	goto l
C:
	e = 8751602
	goto k
E:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 9004447, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn12241(m, l0, l5, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 9004600, 1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(aT+P))) = uint8(aU)
	if g == 0 {
		goto f
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 8909304, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto q
s:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 8980946, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 8909304, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn12241(m, l0, 9004447, 1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, ex, g, ey, n, o, aE, ez, eA, ch, H, eB, eC, eD, eE, I int32
	var ci, cj, eF, eG, eH, eI, p, ck, q, aF, eJ, eK, cl, J, eL, eM int32
	var eN, eO, eP, eQ, cm, cn, eR, aa, aG, aH, co, eS, ab, eT, eU, eV int32
	var eW, cp, eX, eY, aI, j, ac, cq, ad, eZ, cr, aJ, cs, e0, ct, aK int32
	var e1, cu, e2, e3, cv, e4, cw, aL, e5, K, e6, aM, cx, aN, e, c int32
	var L, e7, cy, aO, e8, cz, e9, fa, cA, aP, fb, fc, fd, cB, ae, cC int32
	var fe, cD, ff, fg, fh, fi, fj, cE, fk, cF, fl, cG, cH, fm, fn, fo int32
	var aQ, aR, fp, aS, cI, aT, fq, cJ, cK, aU, fr, aV, af, cL, fs, ft int32
	var cM, fu, fv, aW, cN, fw, fx, fy, cO, cP, cQ, ag, aX, fz, fA, fB int32
	var aY, aZ, fC, fD, cR, cS, fE, fF, cT, a0, cU, fG, a1, a2, cV, fH int32
	var fI, a3, fJ, fK, ah, N, O, cW, cX, fL, cY, a4, P, cZ, a5, a6 int32
	var a7, a8, c0, a9, c1, Q, c2, c3, c4, fM, ba, bb, R, fN, bc, fO int32
	var fP, bd, be, bf, ai, f, d, S, fQ, c5, bg, fR, c6, fS, fT, c7 int32
	var bh, fU, fV, fW, c8, aj, c9, fX, da, fY, fZ, f0, f1, f2, db, f3 int32
	var dc, f4, dd, de, f5, f6, f7, bi, bj, f8, bk, df, bl, f9, dg, dh int32
	var bm, ga, bn, ak, di, gb, gc, dj, gd, ge, bo, dk, gf, gg, gh, dl int32
	var dm, dn, al, bp, gi, gj, gk, bq, br, gl, gm, do, dp, gn, gp, dq int32
	var bs, dr, gq, bt, bu, ds, gr, gs, bv, gt, gu, am, T, U, dt, du int32
	var gv, dv, bw, V, dw, bx, by, bz, bA, dx, bB, dy, W, dz, dA, dB int32
	var gw, bC, bD, X, gx, bE, gy, gz, bF, an, dC, ao, bG, bH, bI, gA int32
	var bJ, dD, gB, dE, dF, ap, gC, dG, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO int32
	var dH, gP, gQ, r, gR, dI, gS, s, aq, Y, dJ, dK, bK, dL, ar, dM int64
	var dN, bL, as, dO, bM, bN, bO, dP, dQ, dR, t, z, bP, dS, dT, dU int64
	var bQ, bR, at, bS, dV, dW, k, gT, gU, gV, gW, dX, dY, dZ, au, d0 int64
	var bT, d1, d2, u, d3, d4, av, bU, bV, d5, bW, A, bX, v, d6, d7 int64
	var B, aw, bY, C, h, ax, Z, d8, d9, bZ, ea, ay, eb, ec, b0, az int64
	var ed, b1, b2, b3, ee, ef, eg, w, D, b4, eh, ei, ej, b5, b6, aA int64
	var b7, ek, el, l, gX, gY, gZ, g0, em, en, eo, aB, ep, b8, eq, er int64
	var x, es, et, aC, b9, ca, eu, cb, E, cc, y, ev, ew, F, aD, cd int64
	var G, i int64
	var ce, cf float64
	_, _, _, _ = eE, eO, gI, gK
	cg = 0
	dH = 0
	ex = m.G0
	g = ex - 352
	m.G0 = g
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if aE&36 != 0 {
		goto Y
	}
	if aE&8 != 0 {
		goto Z
	}
	if aE&18 == 0 {
		r = dH
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ez == 0 {
		r = dH
		goto h
	}
	eA = m.G0
	ch = 16
	H = eA - ch
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	m.StepsLeft = b - 1
	eE = Fn12410(m, eB, H+8, eC, eD)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int64)(unsafe.Add(a, uint32(H)+8))
	m.G0 = H + ch
	r = gQ
h:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I == 0 {
		p = cg
		goto v
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	cj = 514
	if ci&cj != cj {
		goto B
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(I)+18)))
	if eF != 1 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	p = eG
v:
	ck = base.I32_wrap_i64(r)
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aF&36 != 0 {
		goto aa
	}
	if aF&8 != 0 {
		goto ab
	}
	dI = 0
	if aF&18 == 0 {
		s = dI
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eJ == 0 {
		s = dI
		goto i
	}
	eK = m.G0
	cl = 16
	J = eK - cl
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	m.StepsLeft = b - 1
	eO = Fn12410(m, eL, J+8, eM, eN)
	a = m.M
	b = m.StepsLeft
	gS = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + cl
	s = gS
i:
	eP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+ck<<4)))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+372))
	*(*int32)(unsafe.Add(a, uint32(n)+372)) = 0
	m.StepsLeft = b - 1
	cn = Fn13211(m, g+40, eQ, n, p, base.B2i32(ck == 1))
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto e
	}
	if cn == 0 {
		goto ac
	}
	ab = cn
ad:
	m.StepsLeft = b - 1
	Fn13218(m, g+40)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+372)) = cm
	eU = *(*int32)(unsafe.Add(a, uint32(l0)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+16)))
	if eV&1 == 0 {
		goto C
	}
	if ab != 2 {
		goto ae
	}
	cp = 8536113
af:
	m.StepsLeft = b - 1
	Fn12364(m, l0, cp, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto e
	}
C:
	m.G0 = g + 352
	m.StepsLeft = b
	return
Y:
	gP = *(*int64)(unsafe.Add(a, uint32(o)))
	r = gP
	goto h
Z:
	ce = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(ce, float64(-9.223372036854775e+18)) != 0 {
		goto ag
	}
	if base.F64_gt(ce, float64(9.223372036854775e+18)) != 0 {
		goto ah
	}
	r = base.I64_trunc_sat_f64_s(ce)
	goto h
ag:
	r = int64(-9223372036854775807 - 1)
	goto h
ah:
	r = 9223372036854775807
	goto h
B:
	if ci&1 != 0 {
		p = cg
		goto v
	}
	m.StepsLeft = b - 1
	eH = Fn12244(m, I, 1)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI == 0 {
		p = eH
		goto v
	}
e:
	m.StepsLeft = b
	return
aa:
	gR = *(*int64)(unsafe.Add(a, uint32(q)))
	s = gR
	goto i
ab:
	cf = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(cf, float64(-9.223372036854775e+18)) != 0 {
		goto ai
	}
	if base.F64_gt(cf, float64(9.223372036854775e+18)) != 0 {
		goto aj
	}
	s = base.I64_trunc_sat_f64_s(cf)
	goto i
ai:
	s = int64(-9223372036854775807 - 1)
	goto i
aj:
	s = 9223372036854775807
	goto i
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aI = eY + aH*12
	j = *(*int32)(unsafe.Add(a, uint32(g)+340))
	if aH < aG-1 {
		goto al
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aI-12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if cv != e4 {
		goto am
	}
	K = j
an:
	e6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aM = e6
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(g)+348)) = cx
	aN = cx
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aN + aM
	c = g + 348
	aq = 0
	Y = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[57]))))
	switch e7 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2, 27:
		u = Y
		goto j
	case 3:
		goto D
	case 4, 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 9:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 13:
		goto aA
	case 14:
		goto aB
	case 15:
		goto aC
	case 16:
		goto aD
	case 17:
		goto aE
	case 18:
		goto aF
	case 19:
		goto aG
	case 20:
		goto aH
	case 21:
		goto aI
	case 22:
		goto aJ
	case 23:
		goto aK
	case 24:
		goto aL
	case 25:
		goto aM
	case 26:
		goto aN
	default:
	case 29:
		goto aO
	case 30:
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
a:
	B = 1
n:
	h = B
c:
	bd = aN + base.I32_wrap_i64(h)
	be = *(*int32)(unsafe.Add(a, uint32(g)+348))
	if be&-2 == 184 {
		aN = bd
		goto ap
	}
	if be != 22 {
		bH = bd
		bI = be
		goto E
	}
	bf = bd
	ai = 1
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = bf + aM
	d = g + 348
	ax = 0
	Z = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[57]))))
	switch fQ {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2, 27:
		x = Z
		goto k
	case 3:
		goto F
	case 4, 5:
		goto aT
	case 6:
		goto aU
	case 7:
		goto aV
	case 8:
		goto aW
	case 9:
		goto aX
	case 10:
		goto aY
	case 11:
		goto aZ
	case 12:
		goto a0
	case 13:
		goto a1
	case 14:
		goto a2
	case 15:
		goto a3
	case 16:
		goto a4
	case 17:
		goto a5
	case 18:
		goto a6
	case 19:
		goto a7
	case 20:
		goto a8
	case 21:
		goto a9
	case 22:
		goto ba
	case 23:
		goto bb
	case 24:
		goto bc
	case 25:
		goto bd
	case 26:
		goto be
	default:
	case 29:
		goto bf
	case 30:
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
b:
	F = 1
o:
	i = F
d:
	bF = bf + base.I32_wrap_i64(i)
	an = *(*int32)(unsafe.Add(a, uint32(g)+348))
	switch an - 22 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	if an != 186 {
		ao = ai
		bG = an
		goto w
	}
	bH = bF
	bI = an
E:
	gA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bJ = gA + bH
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bJ
	if bI != 25 {
		aM = bJ
		goto ao
	}
	dD = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dD
	gB = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	dE = dD
	dF = p + gB
bj:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dF
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dE - p
	m.StepsLeft = b - 1
	ap = Fn12414(m, n, 8514671, g+16)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	dG = -1
	m.StepsLeft = b - 1
	Fn12364(m, l0, ap, dG, 1, dG)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	if ap != 0 {
		goto bk
	}
bl:
	m.StepsLeft = b - 1
	Fn13218(m, g+40)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+372)) = cm
	goto C
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+308))
	if aa == 0 {
		goto G
	}
	aG = int32(*(*int16)(unsafe.Add(a, uint32(aa)+34)))
	if aG == 1 {
		goto G
	}
	aH = base.I32_wrap_i64(s)
	if aH < aG {
		goto ak
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 125559
	*(*int32)(unsafe.Add(a, uint32(g))) = 8575412
	co = 11
	m.StepsLeft = b - 1
	Fn12226(m, co, 8820247, g)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto e
	}
	ab = co
	goto ad
ae:
	eW = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[58])))
	cp = eW
	goto af
al:
	ac = 0
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(cq == ac)|base.B2i32(j == ac) != 0 {
		aJ = ac
		goto H
	}
	ad = j
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cq == eZ {
		goto bn
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if cr != 0 {
		ad = cr
		goto bm
	}
	aJ = ac
H:
	cs = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if cs != e0 {
		goto bo
	}
	cu = j
bp:
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	dE = e2
	dF = e3
	goto bj
bn:
	aJ = ad
	goto H
bo:
	ct = j
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if e1 != cs {
		ct = aK
		goto bq
	}
	cu = aK
	goto bp
am:
	cw = j
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if e5 != cv {
		cw = aL
		goto br
	}
	K = aL
	goto an
f:
	h = 2
	goto c
l:
	h = C
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	C = bY
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	C = aw
	goto l
p:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[59]))))
	if fN&70 == 0 {
		B = v
		goto n
	}
	bc = base.I32_wrap_i64(v) + e + 1
	d6 = v
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	d7 = d6 + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[59]))))
	if fP&70 != 0 {
		bc = bc + 1
		d6 = d7
		goto bs
	}
	B = d7
	goto n
y:
	ah = 0
	N = cH
	O = cG
	av = aq
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((N-58)&255) <= 245 {
		goto bu
	}
	cX = O
bv:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(e+1)))))
	ah = ah + 1
	N = fL
	O = cX
	av = av + 1
	goto bt
j:
	a3 = e + base.I32_wrap_i64(u)
	d3 = u - 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3 + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[59]))))
	if fK&70 != 0 {
		a3 = a3 + 1
		d3 = d4
		goto bw
	}
	bY = d4
	goto x
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = 0
	goto c
aP:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fH != 187 {
		u = Y
		goto j
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fI != 191 {
		u = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	h = 3
	goto c
aq:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fF != 39 {
		u = Y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	cT = e + 1
	dZ = 1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = dZ + 1
	a0 = cT + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[59]))))
	if fG&8 != 0 {
		cT = a0
		dZ = au
		goto bx
	}
	if cU == 39 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	a1 = a0
	bT = au
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cV = 0
	if base.B2i32(a2 == cV)|base.B2i32(a2 == 39) == cV {
		goto bB
	}
	d1 = bT
	d2 = base.I64_extend_i32_u(base.B2i32(a2 != 0))
bC:
	h = d2 + d1
	goto c
ar:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[57]))))
	if 2 < uint32(fv) {
		u = Y
		goto j
	}
	aW = e + 2
	dW = 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = dW + 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[57]))))
	if uint32(fw) < 3 {
		aW = aW + 1
		dW = k
		goto bD
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[59]))))
	if fx&70 != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(k)-1))))
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[49]))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[49]))))
	gV = base.I64_rem_s(gT*3^gU<<2^k, int64(127))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gV))+uint32(_consts[60]))))
	if cP != 0 {
		goto bF
	}
J:
	h = k
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cJ == 0 {
		goto bG
	}
	cK = cJ
	t = 1
	z = aq
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = cK & 255
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[59]))))
	if fr&70 != 0 {
		goto bI
	}
	if base.B2i32(aU != 40)|base.B2i32(z <= 0) == 0 {
		goto bJ
	}
	if aU != 58 {
		at = t
		bS = z
		goto K
	}
	dT = t + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(dT)))))
	if ft != 58 {
		at = t
		bS = z
		goto K
	}
	dU = dT
	bQ = z
bK:
	bR = dU + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bR)))))
	if cM != 0 {
		cK = cM
		t = bR
		z = bQ
		goto bH
	}
	at = bR
	bS = bQ
K:
	if bS != 0 {
		B = at
		goto n
	}
	dV = at
bL:
	aw = dV
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aT = e + 1
	dQ = aq
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if 246 <= uint32((fq-58)&255) {
		aT = aT + 1
		dQ = dR
		goto bM
	}
	B = dR
	goto n
bN:
	aS = e + 1
	bO = 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cI == 0 {
		aw = bO
		goto r
	}
	dP = bO + 1
	if cI != 93 {
		aS = aS + 1
		bO = dP
		goto bO
	}
	bY = dP
	goto x
D:
	cG = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cH != 48 {
		goto y
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fm|32 != 120 {
		goto y
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[59]))))
	if fo&8 == 0 {
		goto y
	}
	aQ = e + 3
	bN = 3
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[59]))))
	if fp&8 == 0 {
		goto bQ
	}
bR:
	aQ = aQ + 1
	bN = bN + 1
	goto bP
aN:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((fl-58)&255) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto a
bS:
	cE = cy
	bL = 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE == L {
		goto bU
	}
	dO = bL
bV:
	bM = dO + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bM)))))
	if cF != 0 {
		cE = cF
		bL = bM
		goto bT
	}
	aw = bM
	goto r
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto a
ax:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fj != 124 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto f
aC:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fi != 61 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto f
aA:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fh - 61 {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto a
az:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fg - 60 {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ff == 61 {
		goto b3
	}
	dN = 1
b4:
	h = dN
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto a
aD:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fd != 42 {
		goto I
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cB == 0 {
		goto I
	}
	ae = e + 3
	cC = cB
	ar = 3
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cC == 42 {
		goto b6
	}
b7:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cD == 0 {
		dM = ar
		goto L
	}
	ae = ae + 1
	cC = cD
	ar = ar + 1
	goto b5
aI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto a
ay:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cA = fa - 45
	if cA != 0 {
		goto b8
	}
	aP = e + 2
	bK = 2
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	switch fb {
	case 0, 10:
		goto ca
	default:
	}
	aP = aP + 1
	bK = bK + 1
	goto b9
au:
	aO = e + 1
	dJ = aq
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = dJ + 1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cz = 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[59]))))
	if e9&cz != 0 {
		aO = aO + cz
		dJ = dK
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	C = dK
	goto l
av:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy != 0 {
		goto bS
	}
	aw = 1
	goto r
aw:
	if L != 93 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	h = 1
	goto c
cc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fc == 62 {
		goto ce
	}
	dL = 2
cf:
	h = dL
	goto c
b8:
	if cA == 17 {
		goto cd
	}
	goto cc
ca:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	C = bK
	goto l
ce:
	dL = 3
	goto cf
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	C = dM
	goto l
cg:
	dM = ar + 1
	goto L
b6:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if fe == 47 {
		goto cg
	}
	goto b7
b3:
	dN = 2
	goto b4
b0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto f
b2:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto f
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto f
bZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto f
bY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto f
bX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto a
ch:
	if L == 39 {
		goto ci
	}
	bY = as
	goto x
bU:
	as = bL + 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(as)))))
	if fk != L {
		goto ch
	}
	dO = as
	goto bV
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	C = as
	goto l
bQ:
	if aR != 95 {
		R = aR
		v = bN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto bR
bG:
	dV = 1
	goto bL
bI:
	dU = t
	bQ = z + 1
	goto bK
bJ:
	aV = e + base.I32_wrap_i64(t) + 1
	bP = t + 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if af == 0 {
		goto ck
	}
	dS = bP + 1
	if af != 41 {
		goto cl
	}
cm:
	if af == 41 {
		B = dS
		goto n
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	h = bP
	goto c
cl:
	cL = 1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[59]))))
	if fs&cL == 0 {
		aV = aV + cL
		bP = dS
		goto cj
	}
	goto cm
bE:
	u = k + 1
	goto j
M:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[61]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	goto J
bF:
	cQ = cP
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cQ & 255
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[62]))))
	if k != gW {
		goto s
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[63]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[64]))))
	if cO&223 != fz {
		goto s
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[65]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fA != fB&223 {
		goto s
	}
	if k < 3 {
		goto M
	}
	aY = e + 2
	aZ = aX + 11113074
	dX = k - 2
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fC != fD&223 {
		goto s
	}
	cR = 1
	dY = dX - 1
	if base.B2i32(dY == 0) == 0 {
		aY = aY + cR
		aZ = aZ + cR
		dX = dY
		goto co
	}
	goto M
s:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[66]))))
	if cS != 0 {
		cQ = cS
		goto cn
	}
	goto J
by:
	d0 = 1
	if au&d0 == 0 {
		d1 = au
		d2 = d0
		goto bC
	}
	goto bz
bB:
	a1 = a1 + 1
	bT = bT + 1
	goto bA
N:
	if Q|32 != 101 {
		R = Q
		v = A
		goto p
	}
	c3 = e + c1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+1))))
	if uint32((c4-58)&255) <= 245 {
		goto cp
	}
cq:
	if c2 == 156 {
		goto cr
	}
cs:
	ba = base.I32_wrap_i64(A) + e + 2
	bX = A + 2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((bb-58)&255) <= 245 {
		goto cu
	}
cv:
	ba = ba + 1
	bX = bX + 1
	goto ct
O:
	P = cY
	a5 = O
	a7 = 154
	bV = av
	a4 = P
	cZ = a5
	a6 = a7
	bU = bV
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto cw
	}
	a8 = base.I32_wrap_i64(bU)
	d5 = bU
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = a8 + 1
	bW = d5 + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+(e+1)))))
	if 245 < uint32((a9-58)&255) {
		a8 = c0
		d5 = bW
		goto cx
	}
	if a9 != 95 {
		c1 = c0
		Q = a9
		c2 = cZ
		A = bW
		goto N
	}
	P = 0
	a7 = 183
	bV = bW
	a4 = P
	a6 = a7
	bU = bV
	goto P
cy:
	cY = 1
	goto O
bu:
	if N == 95 {
		cW = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = cW
		cX = cW
		goto bv
	}
	if N != 46 {
		c1 = ah
		Q = N
		c2 = O
		A = av
		goto N
	}
	if O != 156 {
		goto cy
	}
	cY = 0
	goto O
cw:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	P = 1
	a5 = a6
	a4 = P
	cZ = a5
	goto P
cp:
	switch c4 - 43 {
	case 0, 2:
	default:
		R = Q
		v = A
		goto p
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c3+2))))
	if uint32((fM-58)&255) < 246 {
		R = Q
		v = A
		goto p
	}
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto cs
cu:
	if bb == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto cv
	}
	R = bb
	v = bX
	goto p
cz:
	bH = bF
	bI = bG
	goto E
g:
	i = 2
	goto d
m:
	i = G
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	G = cd
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	G = aD
	goto m
q:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[59]))))
	if gx&70 == 0 {
		F = y
		goto o
	}
	bE = base.I32_wrap_i64(y) + f + 1
	ev = y
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	ew = ev + 1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[59]))))
	if gz&70 != 0 {
		bE = bE + 1
		ev = ew
		goto cA
	}
	F = ew
	goto o
A:
	am = 0
	T = de
	U = dd
	aC = ax
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((T-58)&255) <= 245 {
		goto cC
	}
	du = U
cD:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(am+(f+1)))))
	am = am + 1
	T = gv
	U = du
	aC = aC + 1
	goto cB
k:
	bv = f + base.I32_wrap_i64(x)
	es = x - 1
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = es + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[59]))))
	if gu&70 != 0 {
		bv = bv + 1
		es = et
		goto cE
	}
	cd = et
	goto z
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto b
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	i = 0
	goto d
bg:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gr != 187 {
		x = Z
		goto k
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if gs != 191 {
		x = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	i = 3
	goto d
aR:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gp != 39 {
		x = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	dq = f + 1
	eo = 1
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = eo + 1
	bs = dq + 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[59]))))
	if gq&8 != 0 {
		dq = bs
		eo = aB
		goto cF
	}
	if dr == 39 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	bt = bs
	b8 = aB
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	ds = 0
	if base.B2i32(bu == ds)|base.B2i32(bu == 39) == ds {
		goto cJ
	}
	eq = b8
	er = base.I64_extend_i32_u(base.B2i32(bu != 0))
cK:
	i = er + eq
	goto d
aS:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[57]))))
	if 2 < uint32(ge) {
		x = Z
		goto k
	}
	bo = f + 2
	el = 1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = el + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[57]))))
	if uint32(gf) < 3 {
		bo = bo + 1
		el = l
		goto cL
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[59]))))
	if gg&70 != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(l)-1))))
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[49]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[49]))))
	gZ = base.I64_rem_s(gX*3^gY<<2^l, int64(127))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gZ))+uint32(_consts[60]))))
	if dm != 0 {
		goto cN
	}
R:
	i = l
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dg == 0 {
		goto cO
	}
	dh = dg
	w = 1
	D = ax
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = dh & 255
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[59]))))
	if ga&70 != 0 {
		goto cQ
	}
	if base.B2i32(bm != 40)|base.B2i32(D <= 0) == 0 {
		goto cR
	}
	if bm != 58 {
		aA = w
		b7 = D
		goto S
	}
	ei = w + 1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(ei)))))
	if gc != 58 {
		aA = w
		b7 = D
		goto S
	}
	ej = ei
	b5 = D
cS:
	b6 = ej + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(b6)))))
	if dj != 0 {
		dh = dj
		w = b6
		D = b5
		goto cP
	}
	aA = b6
	b7 = b5
S:
	if b7 != 0 {
		F = aA
		goto o
	}
	ek = aA
cT:
	aD = ek
	goto t
aU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	bl = f + 1
	ef = ax
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = ef + 1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if 246 <= uint32((f9-58)&255) {
		bl = bl + 1
		ef = eg
		goto cU
	}
	F = eg
	goto o
cV:
	bk = f + 1
	b3 = 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if df == 0 {
		aD = b3
		goto t
	}
	ee = b3 + 1
	if df != 93 {
		bk = bk + 1
		b3 = ee
		goto cW
	}
	cd = ee
	goto z
F:
	dd = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if de != 48 {
		goto A
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if f5|32 != 120 {
		goto A
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+uint32(_consts[59]))))
	if f7&8 == 0 {
		goto A
	}
	bi = f + 3
	b2 = 3
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[59]))))
	if f8&8 == 0 {
		goto cY
	}
cZ:
	bi = bi + 1
	b2 = b2 + 1
	goto cX
be:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 245 < uint32((f4-58)&255) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto b
c0:
	db = c5
	b0 = 1
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == S {
		goto c2
	}
	ed = b0
c3:
	b1 = ed + 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(b1)))))
	if dc != 0 {
		db = dc
		b0 = b1
		goto c1
	}
	aD = b1
	goto t
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto b
aY:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if f2 != 124 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	goto g
a3:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if f1 != 61 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto g
a1:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch f0 - 61 {
	case 0:
		goto c6
	case 1:
		goto c7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto b
a0:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch fZ - 60 {
	case 0:
		goto c8
	case 1:
		goto c9
	case 2:
		goto da
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fY == 61 {
		goto db
	}
	ec = 1
dc:
	i = ec
	goto d
ba:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto b
a4:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fW != 42 {
		goto Q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if c8 == 0 {
		goto Q
	}
	aj = f + 3
	c9 = c8
	ay = 3
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c9 == 42 {
		goto de
	}
df:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if da == 0 {
		eb = ay
		goto T
	}
	aj = aj + 1
	c9 = da
	ay = ay + 1
	goto dd
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto b
aZ:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	c7 = fT - 45
	if c7 != 0 {
		goto dg
	}
	bh = f + 2
	bZ = 2
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	switch fU {
	case 0, 10:
		goto di
	default:
	}
	bh = bh + 1
	bZ = bZ + 1
	goto dh
aV:
	bg = f + 1
	d8 = ax
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = d8 + 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	c6 = 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[59]))))
	if fS&c6 != 0 {
		bg = bg + c6
		d8 = d9
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	G = d9
	goto m
aW:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if c5 != 0 {
		goto c0
	}
	aD = 1
	goto t
aX:
	if S != 93 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	i = 1
	goto d
dk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if fV == 62 {
		goto dm
	}
	ea = 2
dn:
	i = ea
	goto d
dg:
	if c7 == 17 {
		goto dl
	}
	goto dk
di:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	G = bZ
	goto m
dm:
	ea = 3
	goto dn
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	G = eb
	goto m
do:
	eb = ay + 1
	goto T
de:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if fX == 47 {
		goto do
	}
	goto df
db:
	ec = 2
	goto dc
c8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	goto g
da:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	goto g
c9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	goto g
c7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	goto g
c6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	goto g
c5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto b
c4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto b
dp:
	if S == 39 {
		goto dq
	}
	cd = az
	goto z
c2:
	az = b0 + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(az)))))
	if f3 != S {
		goto dp
	}
	ed = az
	goto c3
dq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	G = az
	goto m
cY:
	if bj != 95 {
		X = bj
		y = b2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto cZ
cO:
	ek = 1
	goto cT
cQ:
	ej = w
	b5 = D + 1
	goto cS
cR:
	bn = f + base.I32_wrap_i64(w) + 1
	b4 = w + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if ak == 0 {
		goto ds
	}
	eh = b4 + 1
	if ak != 41 {
		goto dt
	}
du:
	if ak == 41 {
		F = eh
		goto o
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	i = b4
	goto d
dt:
	di = 1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[59]))))
	if gb&di == 0 {
		bn = bn + di
		b4 = eh
		goto dr
	}
	goto du
cM:
	x = l + 1
	goto k
U:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[61]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = gn
	goto R
cN:
	dn = dm
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = dn & 255
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[62]))))
	if l != g0 {
		goto u
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[63]))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[64]))))
	if dl&223 != gi {
		goto u
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[65]))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gj != gk&223 {
		goto u
	}
	if l < 3 {
		goto U
	}
	bq = f + 2
	br = bp + 11113074
	em = l - 2
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if gl != gm&223 {
		goto u
	}
	do = 1
	en = em - 1
	if base.B2i32(en == 0) == 0 {
		bq = bq + do
		br = br + do
		em = en
		goto dw
	}
	goto U
u:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[66]))))
	if dp != 0 {
		dn = dp
		goto dv
	}
	goto R
cG:
	ep = 1
	if aB&ep == 0 {
		eq = aB
		er = ep
		goto cK
	}
	goto cH
cJ:
	bt = bt + 1
	b8 = b8 + 1
	goto cI
V:
	if W|32 != 101 {
		X = W
		y = E
		goto q
	}
	dA = f + dy
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+1))))
	if uint32((dB-58)&255) <= 245 {
		goto dx
	}
dy:
	if dz == 156 {
		goto dz
	}
dA:
	bC = base.I32_wrap_i64(E) + f + 2
	cc = E + 2
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if uint32((bD-58)&255) <= 245 {
		goto dC
	}
dD:
	bC = bC + 1
	cc = cc + 1
	goto dB
W:
	V = dv
	bx = U
	bz = 154
	ca = aC
	bw = V
	dw = bx
	by = bz
	b9 = ca
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 0 {
		goto dE
	}
	bA = base.I32_wrap_i64(b9)
	eu = b9
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = bA + 1
	cb = eu + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+(f+1)))))
	if 245 < uint32((bB-58)&255) {
		bA = dx
		eu = cb
		goto dF
	}
	if bB != 95 {
		dy = dx
		W = bB
		dz = dw
		E = cb
		goto V
	}
	V = 0
	bz = 183
	ca = cb
	bw = V
	by = bz
	b9 = ca
	goto X
dG:
	dv = 1
	goto W
cC:
	if T == 95 {
		dt = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = dt
		du = dt
		goto cD
	}
	if T != 46 {
		dy = am
		W = T
		dz = U
		E = aC
		goto V
	}
	if U != 156 {
		goto dG
	}
	dv = 0
	goto W
dE:
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	V = 1
	bx = by
	bw = V
	dw = bx
	goto X
dx:
	switch dB - 43 {
	case 0, 2:
	default:
		X = W
		y = E
		goto q
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(dA+2))))
	if uint32((gw-58)&255) < 246 {
		X = W
		y = E
		goto q
	}
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto dA
dC:
	if bD == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto dD
	}
	X = bD
	y = cc
	goto q
w:
	if 0 < ao {
		bf = bF
		ai = ao
		goto aQ
	}
	goto cz
bi:
	dC = 22
	*(*int32)(unsafe.Add(a, uint32(g)+348)) = dC
	ao = ai - 1
	bG = dC
	goto w
bh:
	ao = ai + 1
	bG = 22
	goto w
bk:
	gE = *(*int32)(unsafe.Add(a, _consts[50]))
	if gE != 0 {
		goto dH
	}
dI:
	gM = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[gM].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto e
	}
	goto bl
dH:
	gF = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto e
	}
	gI = 57636660
	gJ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = gJ - gG
	gK = 57636696
	gL = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = gL - 1
	goto dI
}
func Fn13374(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Z, e, aa, z, ab, ac, ad, ae, f, af, A, ag, ah, ai, s int32
	var x, B, c, C, d, aj, ak, D, al, E, am, an, q, F, ao, G int32
	var ap, aq, t, g, ar, H, as, at, au, av, h, aw, I, ax, ay, az int32
	var aA, aB, J, aC, aD, aE, aF, aG, K, aH, aI, y, aJ, aK, r, L int32
	var aL, N, aM, aN, u, i, aO, O, aP, aQ, aR, aS, j, aT, P, aU int32
	var aV, aW, aX, v, k, aY, Q, aZ, a0, a1, a2, l, a3, R, a4, a5 int32
	var a6, a7, w, n, a8, S, a9, ba, bb, bc, o, bd, T, be, bf, bg int32
	var bh int32
	var U, V, W, X, Y int64
	_, _ = am, aJ
	p = l0 - 56
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z != 0 {
		goto q
	}
r:
	s = l0 - 72
	x = l0 - 68
	B = l0 + -64
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG != 1 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = 0
	m.StepsLeft = b - 1
	aJ = Fn12464(m, K, aH+16, aI, 1, c, y, y, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if L&64 != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	if L&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4986(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 0 {
		goto v
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aX != 0 {
		goto x
	}
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a7 != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto s
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if e == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z == 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4685(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn729(m, p)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if f == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4685(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(p))) = U
	goto r
B:
	m.StepsLeft = b - 1
	Fn4424(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn4424(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
t:
	C = l0 - 60
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if d != 0 {
		goto E
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB != 1 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if J == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn12461(m, J)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aD)
o:
	m.StepsLeft = b - 1
	Fn4415(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
E:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak != 1 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if D == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = 0
	m.StepsLeft = b - 1
	am = Fn12478(m, D, al+16, E, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F&64 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	if G != 0 {
		goto f
	}
	if F&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4986(m, q)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
F:
	m.StepsLeft = b - 1
	Fn24569(m, q)
	a = m.M
	b = m.StepsLeft
	goto f
G:
	t = d + 8
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H == 0 {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if at&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4685(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn729(m, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ay&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4685(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(t))) = V
	goto H
I:
	m.StepsLeft = b - 1
	Fn4424(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
J:
	m.StepsLeft = b - 1
	Fn4424(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
u:
	m.StepsLeft = b - 1
	Fn24569(m, r)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	u = c + 12
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	O = aO - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aQ&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4685(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn729(m, u)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	P = aT - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P == 0 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4685(m, j)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(u))) = W
	goto w
K:
	m.StepsLeft = b - 1
	Fn4424(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto i
L:
	m.StepsLeft = b - 1
	Fn4424(m, j)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto j
x:
	v = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = aY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q == 0 {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0&-1008 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4685(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn729(m, v)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	R = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R == 0 {
		goto N
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a5&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4685(m, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(v))) = X
	goto y
M:
	m.StepsLeft = b - 1
	Fn4424(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto k
N:
	m.StepsLeft = b - 1
	Fn4424(m, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto l
z:
	w = c + 52
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if n == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	S = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ba&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4685(m, n)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn729(m, w)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	T = bd - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4685(m, o)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(w))) = Y
	goto A
O:
	m.StepsLeft = b - 1
	Fn4424(m, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
P:
	m.StepsLeft = b - 1
	Fn4424(m, o)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var D, aG, aH, i, aI, E, j, k, F, l, aJ, G, n, H, I, J int32
	var aK, K, aL, aM, L, N, aN, O, o, P, p, aO, Q, q, r, R int32
	var S, aP, T, aQ, aR, U, V, W, f, b, aS, s, t, X, Y, Z int32
	var aT, aa, aU, aV, ab, ac, ad, ae, af, u, g, ag, v, ah, ai, w int32
	var aj, x, ak, y, al, am, aW, an, aX, aY, ao, ap, aq, z, c, aZ int32
	var A, B, ar, as, at, a0, au, a1, a2, av, aw, a3, a4, e, ax, ay int32
	var a5, h, C, a6, az, aA, aB, aC, a7, aD, a8, a9, aE, aF, ba int32
	D = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	if aG == D {
		goto b
	}
	i = D
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
	E = aI + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if k == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))))
	o = O << 2
	P = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	r = int32(int64(aO) | int64(Q<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	f = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = b
	if 236 <= uint32((O-28)&255) {
		goto g
	}
	g = b
	ag = f
h:
	v = k - 1
	if uint32(k) < 257 {
		goto i
	}
	ah = int32(uint32(v)>>7) + 11140224
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	w = ai << 2
	aj = l2 + w
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	y = int32(int64(ag) | int64(ak<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(y)
	if 16-x < g {
		goto k
	}
	z = y
	c = g + x
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	A = v - aZ
	B = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	if 16-B < c {
		goto n
	}
	a4 = int32(int64(z) | int64(A<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(a4)
	e = c + B
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = e
	ax = e
m:
	ay = i + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	if uint32(ay) < uint32(a5) {
		i = ay
		goto c
	}
	h = ax
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(aA)
	if 16-C < h {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = C + h
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	h = aH
	goto o
d:
	F = l1 + j<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(F)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	H = int32(int64(aJ) | int64(G<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(H)
	if !(16-l < n) {
		e = l + n
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I + J
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(I+aK))) = uint8(H)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + J
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(K+aL))) = uint8(aM)
	L = 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	aN = int32(uint32(G) >> (uint(L-N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(aN)
	e = l + N - L
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R + S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(R+aP))) = uint8(r)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + S
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(T+aQ))) = uint8(aR)
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	W = int32(uint32(Q) >> (uint(U-V) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(W)
	f = W
	b = p + V - U
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	s = j - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	if 16-t < b {
		goto q
	}
	ae = int32(int64(f) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(ae)
	af = ae
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = u
	g = u
	ag = af
	goto h
q:
	X = int32(int64(f) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y + Z
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(Y+aT))) = uint8(X)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa + Z
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+aU))) = uint8(aV)
	ab = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	ad = int32(uint32(s&65535) >> (uint(ab-ac) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(ad)
	af = ad
	u = ac + t - ab
	goto r
i:
	ah = v + 11139968
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(al+aW))) = uint8(y)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + am
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(aq)
	z = aq
	c = ap + x - ao
	goto l
n:
	ar = int32(int64(z) | int64(A<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	a3 = int32(uint32(A&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(a3)
	e = aw + B - av
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+a7))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = aF + C - aE
	m.StepsLeft = d
	return
}
func Fn13952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b5, d, e, b6, n, ay, az, b7, t, aA, aB, aC, u, aD, aE, aF int32
	var b8, o, v, b9, ca, aG, w, aH, aI, cb, aJ, aK, cc, f, x, y int32
	var cd, aL, z, ce, cf, aM, i, A, aN, cg, ch, ci, aO, cj, ck, aP int32
	var cl, cm, aQ, aR, cn, co, aS, B, cp, cq, cr, cs, ct, aT, aU, aV int32
	var C, D, E, aW, cu, cv, aX, F, aY, cw, cx, G, H, aZ, cy, a0 int32
	var cz, cA, cB, a1, a2, a3, I, J, K, a4, cC, cD, a5, L, a6, cE int32
	var cF, N, O, a7, cG, cH, p, a8, a9, P, Q, R, ba, cI, cJ, bb int32
	var S, bc, cK, cL, T, U, bd, cM, cN, be, bf, bg, V, W, X, bh int32
	var cO, cP, bi, Y, bj, cQ, cR, Z, aa, bk, cS, cT, q, bl, bm, ab int32
	var ac, ad, bn, cU, cV, bo, ae, bp, cW, cX, af, ag, bq, cY, cZ, br int32
	var c0, bs, bt, c1, ah, bu, bv, bw, ai, bx, by, bz, c2, r, aj, c3 int32
	var c4, bA, ak, bB, bC, c5, bD, bE, c6, g, al, am, c7, bF, an, c8 int32
	var c9, bG, j, ao, bH, da, db, dc, bI, dd, de, bJ, k, bK, df, dg int32
	var dh, bL, h, di, dj, dk, dl, dm, bM, dn, l, ap, do, dp, bN, aq int32
	var bO, bP, dq, dr, s, bQ, ds, ar, dt, bR, bS, du, as, at, au, dv int32
	var dw, bT, av, dx, aw, dy, dz, bU, ax, bV, bW, dA, dB, dC, bX, bY int32
	var bZ, b0, dD, dE, dF, dG, dH, dI, b1, b2, b3, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, b4, c int32
	_, _, _, _, _, _ = cx, cF, cL, cR, cX, dL
	b5 = m.G0
	d = b5 - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if b6&1 != 0 {
		goto E
	}
	switch e - 173 {
	case 0, 8:
		goto k
	case 1, 2, 3, 4, 9, 10, 14, 15:
		goto f
	case 5:
		goto F
	case 6, 11, 13:
		goto G
	case 7, 12, 16:
		goto H
	default:
	}
	switch e - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto f
	case 3:
		goto K
	case 4:
		goto L
	default:
	}
	switch e - 35 {
	case 0:
		goto M
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto N
	case 6:
		goto O
	default:
	}
	if e == 87 {
		goto P
	}
	if e == 106 {
		goto Q
	}
	if e == 161 {
		goto k
	}
f:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dK)
	m.StepsLeft = b - 1
	dL = Fn13965(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dN != 0 {
		goto R
	}
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dR)
	b4 = 1
S:
	c = b4
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
h:
	b3 = 1
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, b3)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c = b3
	goto b
o:
	b1 = e - 31
	if int32(1)<<(uint(b1)%32)&1553 != 0 {
		goto T
	}
	b2 = 0
U:
	if b2 != 0 {
		goto h
	}
	if e != 101 {
		goto f
	}
	goto h
k:
	m.StepsLeft = b - 1
	dH = Fn13957(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = dH
	goto b
E:
	n = e - 178
	if 11 < uint32(n) {
		goto o
	}
	if int32(1)<<(uint(n)%32)&2502 != 0 {
		goto h
	}
	if n != 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = b7 + az<<2 - 4
	aA = az + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 0
	aC = aA - 1
	if aC == aB {
		o = aB
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(178 == aE)&base.B2i32(aD == 2) != 0 {
		o = u
		goto p
	}
	aF = 0
	m.StepsLeft = b - 1
	b8 = Fn13962(m, aE, aD, 64)
	a = m.M
	b = m.StepsLeft
	if b8 == aF {
		t = t - 4
		aA = aC
		goto W
	}
	o = aF
p:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = v
	w = b9
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = w - 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+aI<<2)))
	if cb != o {
		aG = aH
		w = aI
		goto X
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	x = aK<<2 + cc - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto aa
	}
c:
	c = 1
	goto b
V:
	if n != 3 {
		goto o
	}
	goto k
q:
	f = f - 1
	x = x - 4
	goto Z
aa:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	cd = base.B2i32(f != 1)
	if cd == 0 {
		goto ab
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cf != 2 {
		goto q
	}
	aM = y
ac:
	i = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	switch i - 178 {
	case 0:
		goto ad
	case 1, 6, 8:
		goto ae
	case 2, 7:
		goto af
	case 3:
		goto ag
	case 4, 5, 9, 10:
		goto i
	case 11:
		goto ah
	default:
	}
	switch i - 31 {
	case 0:
		goto ai
	case 1, 2, 3:
		goto i
	case 4:
		goto aj
	default:
	}
	switch i - 97 {
	case 0:
		goto ak
	case 1, 2, 3:
		goto i
	case 4:
		goto al
	default:
	}
	if i == 41 {
		goto am
	}
	if i != 89 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8657
	goto c
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL != 0 {
		goto an
	}
	z = y
ao:
	ce = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ce == 2 {
		aM = z
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto c
an:
	z = aL
	goto ao
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto c
i:
	if f != 1 {
		goto q
	}
	goto l
al:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if ck == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto c
ak:
	if f == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
	goto c
ag:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aN != 0 {
		goto aq
	}
	aO = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aO
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8664
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	goto c
af:
	if f == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8662
	goto c
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(cg+ch*(aN-1))))
	aO = ci
	goto ar
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8677
	goto c
g:
	c = 1
	goto b
e:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dE == 0 {
		goto as
	}
at:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dG)+144)) = 3
	c = 1
	goto b
au:
	bX = s - 18
	if int32(1)<<(uint(bX)%32)&4210721 != 0 {
		goto av
	}
	bY = 0
aw:
	if bY != 0 {
		c = l
		goto b
	}
	bZ = s - 168
	if int32(1)<<(uint(bZ)%32)&272629761 != 0 {
		goto ax
	}
	b0 = 0
ay:
	if base.B2i32(s == 55)|b0 != 0 {
		c = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, 11)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	c = l
	goto b
I:
	m.StepsLeft = b - 1
	dB = Fn13965(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	c = dB
	goto b
P:
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ar = 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dt != 0 {
		c = ar
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bR)))
	as = 1 - bS
	at = du + bS<<2 - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 1 {
		goto aA
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if 181 == dv {
		goto aB
	}
aC:
	as = as + 1
	at = at - 4
	goto az
Q:
	bJ = l1 + 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if k == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bK == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	if df != 35 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if dg != 6 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bL = 6
	h = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != bL {
		goto aF
	}
aG:
	if uint32(bL) <= uint32(h) {
		goto aH
	}
m:
	bJ = k + 28
	goto aD
F:
	br = 0
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, br)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = c1 + bt<<2 - 4
	bu = bt + 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 0
	bw = bu - 1
	if bw == bv {
		r = bv
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if base.B2i32(178 == by)&base.B2i32(bx == 2) != 0 {
		r = ai
		goto r
	}
	bz = 0
	m.StepsLeft = b - 1
	c2 = Fn13962(m, by, bx, 64)
	a = m.M
	b = m.StepsLeft
	if c2 == bz {
		ah = ah - 4
		bu = bw
		goto aI
	}
	r = bz
r:
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bA = aj
	ak = c3
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ak - 1
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+bC<<2)))
	if c5 != r {
		bA = bB
		ak = bC
		goto aJ
	}
aK:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	g = bE
	al = bE<<2 + c6 - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto aM
	}
d:
	c = br
	goto b
H:
	q = 0
	base.MemoryFill(m, d, q, int32(48))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ab = base.B2i32(bm == q)
	ac = bl
	ad = q
	bn = bm
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto aN
	}
	bo = ac
	ae = ad
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	switch bp - 178 {
	case 0, 3:
		goto aP
	case 1, 2:
		goto t
	default:
	}
	if bp != 101 {
		goto t
	}
aP:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cW == 2 {
		goto aQ
	}
t:
	m.StepsLeft = b - 1
	cX = Fn2393(m, bo)
	a = m.M
	b = m.StepsLeft
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bq == af {
		bo = ag
		ae = af
		goto aO
	}
	ab = 0
	ac = ag
	ad = af
	bn = bq
	goto s
G:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	V = base.B2i32(bg == be)
	W = bf
	X = be
	bh = bg
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto aR
	}
	bi = W
	Y = X
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	switch bj - 178 {
	case 0, 3:
		goto aT
	case 1, 2:
		goto v
	default:
	}
	if bj != 101 {
		goto v
	}
aT:
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cQ == 2 {
		goto aU
	}
v:
	m.StepsLeft = b - 1
	cR = Fn2393(m, bi)
	a = m.M
	b = m.StepsLeft
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bk == Z {
		bi = aa
		Y = Z
		goto aS
	}
	V = 0
	W = aa
	X = Z
	bh = bk
	goto u
N:
	p = 0
	base.MemoryFill(m, d, p, int32(48))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	P = base.B2i32(a9 == p)
	Q = a8
	R = p
	ba = a9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto aV
	}
	bb = Q
	S = R
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	switch bc - 178 {
	case 0, 3:
		goto aX
	case 1, 2:
		goto x
	default:
	}
	if bc != 101 {
		goto x
	}
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cK == 2 {
		goto aY
	}
x:
	m.StepsLeft = b - 1
	cL = Fn2393(m, bb)
	a = m.M
	b = m.StepsLeft
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bd == T {
		bb = U
		S = T
		goto aW
	}
	P = 0
	Q = U
	R = T
	ba = bd
	goto w
O:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	I = base.B2i32(a3 == a1)
	J = a2
	K = a1
	a4 = a3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto aZ
	}
	a5 = J
	L = K
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	switch a6 - 178 {
	case 0, 3:
		goto a1
	case 1, 2:
		goto z
	default:
	}
	if a6 != 101 {
		goto z
	}
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cE == 2 {
		goto a2
	}
z:
	m.StepsLeft = b - 1
	cF = Fn2393(m, a5)
	a = m.M
	b = m.StepsLeft
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if a7 == N {
		a5 = O
		L = N
		goto a0
	}
	I = 0
	J = O
	K = N
	a4 = a7
	goto y
M:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	C = base.B2i32(aV == aT)
	D = aU
	E = aT
	aW = aV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto a3
	}
	aX = D
	F = E
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	switch aY - 178 {
	case 0, 3:
		goto a5
	case 1, 2:
		goto B
	default:
	}
	if aY != 101 {
		goto B
	}
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cw == 2 {
		goto a6
	}
B:
	m.StepsLeft = b - 1
	cx = Fn2393(m, aX)
	a = m.M
	b = m.StepsLeft
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aZ == G {
		aX = H
		F = G
		goto a4
	}
	C = 0
	D = H
	E = G
	aW = aZ
	goto A
L:
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, 30)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto g
K:
	m.StepsLeft = b - 1
	cr = Fn13991(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = 2
	aR = *(*int32)(unsafe.Add(a, uint32(cl+cm<<(uint(aQ)%32)-4)))
	cn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if cn != aQ {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = co - 178
	if base.B2i32(11 < uint32(aS))|base.B2i32(int32(1)<<(uint(aS)%32)&2371 == 0) != 0 {
		goto f
	}
	B = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(B)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8663
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cq
	c = B
	goto b
a:
	m.StepsLeft = b
	return 0
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	a0 = Fn2392(m, cy, 57637900)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a0
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cA = Fn13939(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8664
	goto g
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aW<<2-4)))
	C = 1
	E = cv
	goto A
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
a2:
	m.StepsLeft = b - 1
	cG = Fn13939(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	goto g
aZ:
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+a4<<2-4)))
	I = 1
	K = cD
	goto y
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aY:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 41
	m.StepsLeft = b - 1
	cM = Fn13939(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	c = p
	goto b
aV:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+ba<<2-4)))
	P = 1
	R = cJ
	goto w
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aU:
	m.StepsLeft = b - 1
	cS = Fn13939(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	goto g
aR:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+bh<<2-4)))
	V = 1
	X = cP
	goto u
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
aQ:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 179
	m.StepsLeft = b - 1
	cY = Fn13939(m, l0, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	c = q
	goto b
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+bn<<2-4)))
	ab = 1
	ad = cV
	goto s
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
C:
	g = g - 1
	al = al - 4
	goto aL
aM:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	c7 = base.B2i32(g != 1)
	if c7 == 0 {
		goto bc
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if c9 != 2 {
		goto C
	}
	bG = am
bd:
	j = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	switch j - 178 {
	case 0:
		goto be
	case 1, 6, 8:
		goto bf
	case 2, 7:
		goto bg
	case 3:
		goto bh
	case 4, 5, 9, 10:
		goto j
	case 11:
		goto bi
	default:
	}
	switch j - 31 {
	case 0:
		goto bj
	case 1, 2, 3:
		goto j
	case 4:
		goto bk
	default:
	}
	switch j - 97 {
	case 0:
		goto bl
	case 1, 2, 3:
		goto j
	case 4:
		goto bm
	default:
	}
	if j == 41 {
		goto bn
	}
	if j != 89 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8657
	goto d
bc:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF != 0 {
		goto bo
	}
	an = am
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if c8 == 2 {
		bG = an
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto d
bo:
	an = bF
	goto bp
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto d
j:
	if g != 1 {
		goto C
	}
	goto n
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if de == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto d
bl:
	if g == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
	goto d
bh:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bH != 0 {
		goto br
	}
	bI = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bI
	goto d
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8664
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	goto d
bg:
	if g == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8662
	goto d
br:
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	db = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(da+db*(bH-1))))
	bI = dc
	goto bs
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8677
	goto d
aH:
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bM = Fn13939(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bM == 0 {
		goto bt
	}
	l = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	do = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	bN = ap
	aq = do
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aq - 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+bP<<2)))
	if dq != bM {
		bN = bO
		aq = bP
		goto bu
	}
bv:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dr&2 == 0 {
		c = l
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bQ = s - 100
	if base.B2i32(24 < uint32(bQ))|base.B2i32(int32(1)<<(uint(bQ)%32)&16810081 == 0) != 0 {
		goto au
	}
	c = l
	goto b
aF:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+h))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[77]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[77]))))
	if dj == dl {
		h = h + 1
		goto aE
	}
	goto aG
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
bw:
	if bT != 0 {
		c = ar
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn13939(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if av == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	bU = aw
	ax = dy
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ax - 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bW<<2)))
	if dA != av {
		bU = bV
		ax = bW
		goto by
	}
bz:
	c = ar
	goto b
D:
	goto bw
bA:
	bT = au
	goto D
aA:
	bT = 0
	goto D
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if dw == 2 {
		goto bA
	}
	goto aC
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto e
av:
	bY = base.B2i32(uint32(bX) <= 22)
	goto aw
ax:
	b0 = base.B2i32(uint32(bZ) <= 28)
	goto ay
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto at
T:
	b2 = base.B2i32(uint32(b1) <= 10)
	goto U
R:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dO == 0 {
		goto bB
	}
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dQ)+144)) = 3
	b4 = 1
	goto S
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bC
}
func Fn14916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, h, i, d, E, ay, az, aA, k, c, aB, F, G, H, I, e int32
	var p, aC, aD, q, J, K, aE, aF, aG, L, aH, N, O, aI, z, aJ int32
	var P, Q, r, l, R, S, T, s, aK, U, aL, V, W, aM, A, aN int32
	var X, Y, n, j, Z, t, u, aO, aa, aP, B, aQ, ab, ac, ad, C int32
	var aR, ae, aS, aT, aU, v, w, af, ag, ah, D, aV, aW, aX, ai, aj int32
	var aY, ak, al, aZ, am, an, ao, a0, ap, a1, a2, aq, a3, a4, f, g int32
	var ar, a5, a6, as, a7, a8, at, a9, ba, au, bb, bc, av, bd, be, x int32
	var o, bf, y int32
	var aw, bg, bh, bi, bj int64
	ax = m.G0
	h = ax - 16
	m.G0 = h
	i = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	E = Fn14914(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if E != 0 {
		f = E
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+58)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	k = az + (l1 + aA)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = base.B2i32(uint32(k) <= uint32(c))
	if aB == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	ae = Fn14914(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ae != 0 {
		f = ae
		goto b
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	v = aT + (l2 + aU)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(v) {
		goto h
	}
	if uint32(k) <= uint32(c) {
		y = 0
		goto c
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		goto j
	}
	ak = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 0 {
		goto l
	}
	am = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ao != 0 {
		goto n
	}
	ap = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a1 == 0 {
		y = an
		goto c
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aq = a2 << 3
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aq + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a4 + aq
	y = an
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return y
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ar != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if at != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if av != 0 {
		goto x
	}
e:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aw
	o = l0 + 56
	bg = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bj
	bf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bf
	y = f
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	F = 10
	if 65535 < uint32(k) {
		f = F
		goto b
	}
	G = int32(uint32(c)>>1) + c
	if uint32(G) < uint32(k) {
		goto y
	}
	H = G
z:
	I = H + 7
	if 65535 < uint32(I) {
		goto A
	}
	e = I & -8
B:
	if e|c < 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto D
	}
	if 268435455 < e {
		f = F
		goto b
	}
	if c == 0 {
		goto E
	}
	O = 3
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	z = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c<<(uint(O)%32), e<<(uint(O)%32), p)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if z != 0 {
		goto F
	}
	P = 64
G:
	if z != 0 {
		goto H
	}
	Q = p
I:
	r = P
	l = Q
J:
	R = base.B2i32(e <= c)
	if l != 0 {
		goto K
	}
	S = 1
L:
	if S != 0 {
		goto M
	}
	T = (e - c) << 3
	if T != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
P:
	s = l0 + 28
	if c == 0 {
		goto Q
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	A = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, e, W)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if A != 0 {
		goto R
	}
	X = 64
S:
	if A != 0 {
		goto T
	}
	Y = W
U:
	n = X
	j = Y
V:
	if base.B2i32(j == 0)|(n|R) != 0 {
		goto W
	}
	Z = e - c
	if Z == 0 {
		t = j
		u = s
		goto d
	}
	base.MemoryFill(m, c+j, int32(0), Z)
	t = j
	u = s
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
X:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aO != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto g
y:
	H = k
	goto z
A:
	e = 65535
	goto B
C:
	f = 6
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	if n != 0 {
		f = n
		goto b
	}
	goto X
D:
	if p != 0 {
		goto aa
	}
ab:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	J = l0 + 28
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == q {
		t = q
		u = J
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, d, K)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = q
	u = J
	goto d
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, d, p)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto ab
E:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	L = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, e<<3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L != 0 {
		goto ac
	}
	N = 64
ad:
	r = N
	l = L
	goto J
ac:
	N = 0
	goto ad
F:
	P = 0
	goto G
H:
	Q = z
	goto I
K:
	S = R | r
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if r == 0 {
		goto P
	}
	f = r
	goto b
N:
	base.MemoryFill(m, l+c<<3, int32(0), T)
	goto O
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	U = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if U != 0 {
		goto ae
	}
	V = 64
af:
	n = V
	j = U
	goto V
ae:
	V = 0
	goto af
R:
	X = 0
	goto S
T:
	Y = A
	goto U
Y:
	aa = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	B = Fn14915(m, d, 8, c<<(uint(aa)%32), e<<(uint(aa)%32), aP, h+12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab != 0 {
		f = ab
		goto b
	}
	ac = 3
	ad = e << (uint(ac) % 32)
	C = c << (uint(ac) % 32)
	if C != 0 {
		goto ag
	}
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aR + ad
	goto Z
ag:
	base.MemoryCopy(m, ad+B, C+B, C)
	goto ah
h:
	if 65535 < uint32(v) {
		goto ai
	}
	af = int32(uint32(w)>>1) + w
	if uint32(af) < uint32(v) {
		goto aj
	}
	ag = af
ak:
	ah = ag + 3
	if 65535 < uint32(ah) {
		goto al
	}
	D = ah & -4
am:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	aW = Fn14915(m, d, 2, w, D, aV, h+12)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ai != 0 {
		f = ai
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	goto i
ai:
	f = 10
	goto b
aj:
	ag = v
	goto ak
al:
	D = 65535
	goto am
j:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ak = aj + aY<<3
	goto k
l:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	am = al + aZ
	goto m
n:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ap = ao + a0<<1
	goto o
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32, int32))(m, g, ar)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto q
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, g, as)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto s
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, g, at)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto u
v:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, g, au)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto w
x:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32, int32))(m, g, av)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, h, aQ, e, aR, aS, c, i, l, aT, O, aU, P, Q, t, o int32
	var u, v, R, S, w, T, U, V, W, X, Y, aV, Z, aa, x, p int32
	var y, z, ab, ac, A, ad, ae, af, ag, ah, ai, aW, aj, ak, B, q int32
	var C, D, al, am, E, an, ao, ap, aq, ar, as, aX, d, aY, aZ, a0 int32
	var g, at, a1, a2, a3, au, av, a4, aw, ax, a5, a6, ay, az, a7, a8 int32
	var aA, a9, ba, F, bb, aB, aC, j, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, G, aD, H, aE, bo, bp, bq, aF, aG, br, bs, aH int32
	var bt, f, k, aI, I, bu, bv, bw, aJ, bx, by, bz, bA, bB, aK, bC int32
	var bD, bE, n, J, bF, r, bG, bH, aL, bI, aM, bJ, aN, bK, bL, bM int32
	var bN, K, L, bO, bP, aO, s, N int32
	_, _, _, _, _ = bd, bg, bj, bm, bp
	aP = m.G0
	h = aP - 16
	m.G0 = h
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(c) {
		goto o
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(i != 91)&base.B2i32(9 < uint32((i-48)&255)) == 0 {
		goto p
	}
	if uint32(e) <= uint32(c+17) {
		goto f
	}
	P = 8656349
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Q == 0 {
		goto q
	}
	t = c + 1
	o = P
	u = 15
	v = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(u == R)|(base.B2i32(v != S)|base.B2i32(S == R)) != 0 {
		V = o
		W = v
		goto s
	}
	w = 1
	T = o + w
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if U != 0 {
		t = t + w
		o = T
		u = u - w
		v = U
		goto r
	}
	V = T
	W = 0
s:
	X = V
	Y = W
t:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y-aV != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 2
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
g:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(a0) {
		goto b
	}
	g = l1 + 92
	at = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if at == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn14912(m, l, at)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn14912(m, l, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if av == au {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = d
	aw = 0
	ax = h + 12
	m.StepsLeft = b - 1
	a5 = Fn14968(m, l, 2, aw, d, aw, ax)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = a5
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ay != 0 {
		N = ay
		goto d
	}
	az = 0
	m.StepsLeft = b - 1
	a7 = Fn14968(m, l, 4, az, d, az, ax)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a7
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aA != 0 {
		N = aA
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	F = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, g, d, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	if F != 0 {
		N = F
		goto d
	}
	if d <= 0 {
		goto i
	}
	aB = d & 3
	aC = 0
	if 4 <= uint32(d) {
		goto u
	}
	aD = aC
v:
	H = aD
	aE = aB
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, H, 8661310, 8)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		H = H + aF
		aE = aG
		goto w
	}
i:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(aH) {
		s = c
		goto e
	}
	bt = base.B2i32(i == 91)
	f = aH
	k = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aI - 93 {
	case 0:
		goto y
	default:
	case 7:
		goto z
	}
c:
	aJ = 0
	if base.B2i32(bt == aJ)&base.B2i32(9 < uint32((aI-48)&255)) == aJ {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bE != 0 {
		goto b
	}
	K = f
	L = k
j:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aO) < uint32(e) {
		f = aO
		k = L
		goto x
	}
	s = K
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 1
	goto b
p:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 91 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	O = m.T0[aT].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if O < 257 {
		d = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	d = 256
	goto g
f:
	if uint32(e) <= uint32(c+15) {
		goto k
	}
	Z = 8656184
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 0 {
		goto C
	}
	x = c + 1
	p = Z
	y = 13
	z = aa
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(y == ab)|(base.B2i32(z != ac)|base.B2i32(ac == ab)) != 0 {
		af = p
		ag = z
		goto E
	}
	A = 1
	ad = p + A
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ae != 0 {
		x = x + A
		p = ad
		y = y - A
		z = ae
		goto D
	}
	af = ad
	ag = 0
E:
	ah = af
	ai = ag
F:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai-aW != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 4
	goto b
q:
	X = P
	Y = 0
	goto t
k:
	if uint32(e) <= uint32(c+18) {
		goto l
	}
	aj = 8656366
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak == 0 {
		goto G
	}
	B = c + 1
	q = aj
	C = 16
	D = ak
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(C == al)|(base.B2i32(D != am)|base.B2i32(am == al)) != 0 {
		ap = q
		aq = D
		goto I
	}
	E = 1
	an = q + E
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao != 0 {
		B = B + E
		q = an
		C = C - E
		D = ao
		goto H
	}
	ap = an
	aq = 0
I:
	ar = ap
	as = aq
J:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-aX != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 3
	goto b
C:
	ah = Z
	ai = 0
	goto F
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 162
	goto b
G:
	ar = aj
	as = 0
	goto J
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N
	goto b
u:
	j = aC
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 8661310, 8)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j+1, 8661310, 8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j+2, 8661310, 8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j+3, 8661310, 8)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = j + 4
	if G != d&-4 {
		j = G
		goto K
	}
	if aB == 0 {
		goto i
	}
	aD = G
	goto v
y:
	s = f + 1
	goto e
z:
	I = f + 3
	if uint32(e) <= uint32(I) {
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bu != 101 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bv != 102 {
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bw {
	case 0, 9, 10, 12, 13, 32:
		s = I
		goto e
	default:
		goto c
	}
m:
	if uint32(e) <= uint32(n+2) {
		goto n
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(bF != 47)|base.B2i32(d <= k) != 0 {
		goto n
	}
	r = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) <= uint32(aL) {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bI != 0 {
		goto b
	}
	aM = aL - r
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	m.StepsLeft = b - 1
	aN = m.T0[bJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, J, r, aM+1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aN
	if aN != 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+J<<2)))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+aM))) = uint8(bN)
	K = r
	L = k + 1
	goto j
A:
	if i == 91 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != aK {
		n = aK
		J = by
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
L:
	n = f
	J = k
	goto m
n:
	if i != 91 {
		K = n
		L = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 2
	goto b
}
func Fn15526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, G, u, aL, k, H, v, b, aM, aN, aO, I, J, K, L, N int32
	var l, O, aP, P, aQ, aR, aS, Q, n, w, j, x, y, q, R, o int32
	var S, aT, T, aU, aV, aW, U, p, g, V, z, W, X, Y, h, aX int32
	var aY, aZ, Z, aa, a0, a1, r, a2, a3, f, a4, A, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, B, ak, al, am, i, C, an, ao, ap, d, e int32
	var aq, ar, as, D, E, at, au, av, aw, ax, ay, s, az, aA, aB, aC int32
	var aD, a5, aE int32
	var F, aF, aG, aH, aI, aJ, aK int64
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G&8 == t {
		goto g
	}
h:
	m.StepsLeft = c
	return
g:
	u = l1 + l2*204 + 4
	aL = *(*int32)(unsafe.Add(a, uint32(u)+200))
	F = int64(*(*int32)(unsafe.Add(a, uint32(u)+196)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = F * base.I64_extend_i32_s(k)
	aG = 63
	aH = 32768
	aI = 16
	H = aL + base.I32_wrap_i64(int64(uint64(aF+aF>>(uint(aG)%64)+aH)>>(uint(aI)%64)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = base.I64_extend_i32_s(v) * F
	b = base.I32_wrap_i64(int64(uint64(aJ+aJ>>(uint(aG)%64)+aH) >> (uint(aI) % 64)))
	if l2 == 0 {
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+109)))
	if aO != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	aE = G
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aE | 8
	goto h
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = a5
	goto l
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto m
	}
	f = H
n:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+112)))
	if a4 == 0 {
		d = b
		e = f
		goto b
	}
	if b <= 64 {
		goto o
	}
	aj = 48
	B = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if B <= aj {
		goto p
	}
	ak = B
q:
	al = b - B
	am = al >> 31
	if uint32(al^am-am) < 40 {
		goto r
	}
	i = b
s:
	if uint32(i) <= 191 {
		goto t
	}
	d = (i + 32) & 2147483584
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	aq = d + e
	ar = 32
	as = -64
	D = (aq+ar)&as - aq
	E = (e+ar)&as - e
	at = 31
	au = E >> (uint(at) % 32)
	av = D >> (uint(at) % 32)
	if uint32(D^av-av) < uint32(E^au-au) {
		goto u
	}
	aw = E
v:
	ax = aw + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	if Y == 0 {
		goto a
	}
	ay = 64
	if d < ay {
		goto w
	}
	s = (d + 32) & 2147483584
x:
	az = int32(uint32(s) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	aA = az + ax
	aB = -64
	aC = 32
	if s&64 != 0 {
		goto y
	}
	aD = (aA + aC) & aB
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD - az
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2492)))
	J = 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)+412))
	if K == 0 {
		goto e
	}
	L = k + v
	N = *(*int32)(unsafe.Add(a, uint32(l1)+2488))
	l = l1 + 432
	O = K
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l-4)))
	P = L - aP
	if P < 0-N {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if L <= aQ+N {
		goto B
	}
	Q = O - 1
	if Q != 0 {
		l = l + 32
		O = Q
		goto A
	}
e:
	n = t
	w = J
	j = 0
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+111)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+928))
	if y == 0 {
		goto C
	}
	q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l1)+2488))
	o = y<<5 + l1 + 916
	S = y
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o-8)))
	T = aT - k
	if T < q-R {
		p = j
		g = q
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if aU-R <= k {
		goto E
	}
	U = S - 1
	if U != 0 {
		o = o - 32
		S = U
		goto D
	}
	p = j
	g = q
c:
	switch p - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		Y = base.B2i32(x != 0)
		goto d
	}
i:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+108)))
	if aM == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+110)))
	Y = base.B2i32(aN != 0)
	goto d
B:
	if I == 0 {
		goto I
	}
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	n = aS
	w = 3
	j = 1
	goto f
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+2484))
	if aR < P {
		n = t
		w = J
		j = 0
		goto f
	}
	goto J
C:
	p = j
	g = 0
	goto c
E:
	if I == 0 {
		goto K
	}
L:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	p = w
	g = aW
	goto c
K:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+2484))
	if aV <= T {
		p = j
		g = q
		goto c
	}
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if x == 0 {
		goto a
	}
	W = 64
	if b < W {
		goto M
	}
	X = (b + 32) & 2147483584
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n - b
	if x == 0 {
		goto a
	}
	V = 64
	if b < V {
		goto O
	}
	z = (b + 32) & 2147483584
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n - z
	goto a
O:
	z = V
	goto P
M:
	X = W
	goto N
m:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aX&8 != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn15526(m, h, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = aY
	aa = aZ
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = 1
	aK = base.I64_extend_i32_s(aa-(a0+a1>>(uint(r)%32))+Z>>(uint(r)%32)) * F
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = base.I32_wrap_i64(int64(uint64(aK+aK>>63+32768)>>16)) + (a2 - b>>(uint(r)%32) + a3>>(uint(r)%32))
	goto n
Q:
	Z = v
	aa = k
	goto R
o:
	if 32 <= b {
		goto S
	}
	A = (f + 32) & -64
	if b <= 0 {
		goto T
	}
	ab = b + f
	ac = (ab + 32) & -64
	ad = A - f
	ae = 31
	af = ad >> (uint(ae) % 32)
	ag = ac - ab
	ah = ag >> (uint(ae) % 32)
	if uint32(ag^ah-ah) < uint32(ad^af-af) {
		goto U
	}
	ai = A
V:
	d = b
	e = ai
	goto b
S:
	d = 64
	e = (f + int32(uint32(b)>>1)) & -64
	goto b
T:
	d = b
	e = A
	goto b
U:
	ai = ac
	goto V
p:
	ak = aj
	goto q
r:
	i = ak
	goto s
t:
	C = i & 63
	if uint32(C) < 10 {
		d = i
		e = f
		goto b
	}
	an = i & 192
	if uint32(C) <= 31 {
		goto W
	}
	ao = 54
	if uint32(C) < uint32(ao) {
		goto X
	}
	ap = i
Y:
	d = ap
	e = f
	goto b
W:
	d = an | 10
	e = f
	goto b
X:
	ap = an | ao
	goto Y
u:
	aw = D
	goto v
w:
	s = ay
	goto x
y:
	aD = aA&aB | aC
	goto z
}
func Fn16006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = 22315328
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
	d = 22453808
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
	R = int32(*(*uint16)(unsafe.Add(b, uint32(an<<(uint(k)%32)+(Q&15+int32(uint32(Q)>>(uint(q)%32)))<<(uint(k)%32))+uint32(_consts[80]))))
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
	B = int32(*(*uint16)(unsafe.Add(b, uint32(ai<<(uint(i)%32)+(A&15+int32(uint32(A)>>(uint(n)%32)))<<(uint(i)%32))+uint32(_consts[79]))))
	aj = B<<(uint(n)%32) | int32(uint32(B)>>(uint(n)%32))
	*(*uint16)(unsafe.Add(b, uint32(f+14))) = uint16(aj)
	j = x
	goto d
m:
	l = int32(uint32(a)>>2)&1073741820 + 22309568
	goto h
n:
	g = -192
	h = 22309632
	goto c
o:
	g = -2048
	h = 22309728
	goto c
p:
	g = -2368
	h = 22309936
	goto c
q:
	g = -3072
	h = 22310032
	goto c
r:
	g = -4992
	h = 22310096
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
	d = 22448976
	e = -2112
	goto b
v:
	d = 22449088
	e = -2304
	goto b
w:
	d = 22449120
	e = -3072
	goto b
x:
	d = 22449136
	e = -3200
	goto b
y:
	d = 22449264
	e = -4992
	goto b
z:
	d = 22449760
	e = -5568
	goto b
A:
	d = 22449936
	e = -5824
	goto b
B:
	d = 22450128
	e = -6080
	goto b
C:
	d = 22451968
	e = -8000
	goto b
D:
	d = 22452144
	e = -8384
	goto b
E:
	d = 22452320
	e = -8704
	goto b
F:
	d = 22452768
	e = -9216
	goto b
G:
	d = 22453728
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
func Fn16015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = 22330272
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
	Y = 22296768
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
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[81]))))
	if S != 65533 {
		D = S
		goto l
	}
	d = q
	goto a
S:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i*188+R<<1)+uint32(_consts[82]))))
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
		Y = 22295376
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
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[83]))))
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
	w = 22329152
	goto h
O:
	if 3793 <= uint32(l) {
		n = s
		goto d
	}
	v = -7210
	w = 22329328
	goto h
P:
	if 4162 <= uint32(l) {
		n = s
		goto d
	}
	v = -7774
	w = 22329712
	goto h
}
func Fn16208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, ai, s, aj, ak, l, al, e, am, H, I, an, J, ao, ap, K int32
	var aq, ar, t, as, L, at, c, N, O, au, av, aw, ax, ay, az, P int32
	var Q, R, aA, aB, aC, aD, aE, aF, S, j, u, d, T, U, aG, aH int32
	var n, aI, g, aJ, V, v, w, o, aK, W, aL, aM, X, h, aN, aO int32
	var aP, x, Y, p, Z, k, aQ, f, aR, aa, aS, aT, y, ab, aU, z int32
	var A, aV, aW, aX, aY, B, C, aZ, a0, D, q, a1, a2, ac, ad, ae int32
	var r, E, a3, a4, F, G, a5, a6, a7, af, ag, a8, a9, ah, ba, bb int32
	var bc, bd int32
	_ = ba
	i = l2 + 1
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(ai) < uint32(i) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if s != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	l = Fn16120(m, l0, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = l
	e = l
l:
	m.StepsLeft = a - 1
	Fn16171(m, l0, e, l2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	I = 768
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if an&32 != 0 {
		goto m
	}
	J = base.B2i32(H&2048 == 0)
n:
	if J == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	ap = Fn2142(m, ao, e, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = ap
d:
	K = 0
	m.StepsLeft = a - 1
	aq = Fn16178(m, l0, K, K)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	t = l2 + e
	as = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(as)
	m.StepsLeft = a - 1
	L = Fn24556(m, e)
	b = m.M
	a = m.StepsLeft
	if l2-L <= 12 {
		goto p
	}
	c = L + e
	N = int32(*(*int8)(unsafe.Add(b, uint32(c)+1)))
	O = N & 255
	if N < 0 {
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	P = ax | (ay<<16 | O<<24 | az<<8)
r:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(c)+5)))
	R = Q & 255
	if Q < 0 {
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	S = aD | (aE<<16 | R<<24 | aF<<8)
t:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	u = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	T = 3
	U = 1
	if base.B2i32(base.B2i32(j == u)&base.B2i32(d != 2)|base.B2i32(d != T)&base.B2i32(uint32((j-U)&255) <= uint32(U)) == u)&(base.B2i32(d == 4)|base.B2i32(j != T)) == u {
		goto u
	}
	if 4 <= uint32(j) {
		goto v
	}
w:
	n = c + 11
	m.StepsLeft = a - 1
	aI = Fn24556(m, n)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn16122(m, l0, d<<2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	if d != 0 {
		goto y
	}
z:
	h = 0
	if base.B2i32(g == h)&base.B2i32(d != h)|(base.B2i32(l0 == h)|base.B2i32(l1 == h)|(base.B2i32(e == h)|base.B2i32(n == h))) == h {
		goto A
	}
B:
	m.StepsLeft = a - 1
	Fn16117(m, l0, g)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ah = 3
C:
	m.StepsLeft = a
	return ah
x:
	m.StepsLeft = a - 1
	Fn16133(m, l0, 8395762)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	ba = Fn16178(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16133(m, l0, 8395762)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(i) <= uint32(aj) {
		e = s
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn16117(m, l0, s)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, l, int32(0), i)
	goto k
m:
	J = base.B2i32(H&I != I)
	goto n
o:
	ah = 0
	goto C
p:
	m.StepsLeft = a - 1
	Fn16133(m, l0, 8753008)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
q:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	P = 0 - (au*2147418112-(av|(aw<<8|O<<24)))&2147483647
	goto r
s:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	S = 0 - (aA*2147418112-(aB|(aC<<8|R<<24)))&2147483647
	goto t
u:
	m.StepsLeft = a - 1
	Fn16133(m, l0, 8436902)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	Fn16133(m, l0, 8691292)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto w
y:
	V = aI + c + 11
	v = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = V + 1
	*(*int32)(unsafe.Add(b, uint32(g+v<<2))) = w
	if uint32(w) <= uint32(t) {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn16117(m, l0, g)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16133(m, l0, 8813681)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
G:
	X = v + 1
	if X != d {
		V = o
		v = X
		goto D
	}
	goto z
E:
	o = w
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aK == 0 {
		goto G
	}
	W = o + 1
	if uint32(W) <= uint32(t) {
		o = W
		goto H
	}
	goto F
A:
	m.StepsLeft = a - 1
	aN = Fn24556(m, e)
	b = m.M
	a = m.StepsLeft
	if 4 <= uint32(j) {
		goto I
	}
	if uint32(d) <= 255 {
		goto J
	}
	m.StepsLeft = a - 1
	Fn16134(m, l0, 8436926)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	goto B
I:
	m.StepsLeft = a - 1
	Fn16134(m, l0, 8691319)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	z = aN + 1
	m.StepsLeft = a - 1
	A = Fn16122(m, l0, z)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+176)) = A
	if A == 0 {
		goto K
	}
	if z != 0 {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(b, uint32(l1)+197)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(l1)+196)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(l1)+184)) = S
	*(*int32)(unsafe.Add(b, uint32(l1)+180)) = P
	aX = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = aX | 128
	m.StepsLeft = a - 1
	aY = Fn24556(m, n)
	b = m.M
	a = m.StepsLeft
	B = aY + 1
	m.StepsLeft = a - 1
	C = Fn16122(m, l0, B)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+188)) = C
	if C == 0 {
		goto N
	}
	if B != 0 {
		goto O
	}
P:
	D = d<<2 + 4
	m.StepsLeft = a - 1
	q = Fn16122(m, l0, D)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+192)) = q
	if q == 0 {
		goto Q
	}
	if D != 0 {
		goto R
	}
S:
	if d != 0 {
		goto T
	}
U:
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = a8 | 1024
	goto b
V:
	x = g
	Y = d
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(x)))
	if p == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Z = Fn24556(m, p)
	b = m.M
	a = m.StepsLeft
	k = 0
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = k
	m.StepsLeft = a - 1
	aR = Fn16236(m, p, Z, f+12, f+8)
	b = m.M
	a = m.StepsLeft
	if aR == k {
		y = k
		goto g
	}
	aa = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if Z != aa {
		goto X
	}
Y:
	aT = *(*int32)(unsafe.Add(b, uint32(f)+12))
	y = aT
g:
	m.G0 = f + 16
	if y == 0 {
		goto f
	}
	ab = Y - 1
	if ab != 0 {
		x = x + 4
		Y = ab
		goto W
	}
	goto e
J:
	if d == 0 {
		goto e
	}
	goto V
Z:
	m.StepsLeft = a - 1
	Fn16134(m, l0, 8544856)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	goto Z
X:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(p+aa))))
	if aS != 0 {
		y = k
		goto g
	}
	goto Y
K:
	m.StepsLeft = a - 1
	Fn16134(m, l0, 8680979)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
L:
	base.MemoryCopy(m, A, e, z)
	goto M
N:
	m.StepsLeft = a - 1
	Fn16125(m, l0, 8475203)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
O:
	base.MemoryCopy(m, C, n, B)
	goto P
Q:
	m.StepsLeft = a - 1
	Fn16125(m, l0, 8494880)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
R:
	base.MemoryFill(m, q, int32(0), D)
	goto S
T:
	ac = 1
	if d <= ac {
		goto aa
	}
	ad = d
ab:
	ae = ad
	r = g
	E = q
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	a4 = Fn24556(m, a3)
	b = m.M
	a = m.StepsLeft
	F = a4 + 1
	m.StepsLeft = a - 1
	G = Fn16122(m, l0, F)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(E))) = G
	if G == 0 {
		goto ad
	}
	if F != 0 {
		goto ae
	}
af:
	af = 4
	ag = ae - 1
	if ag != 0 {
		ae = ag
		r = r + af
		E = E + af
		goto ac
	}
	goto U
aa:
	ad = ac
	goto ab
ad:
	m.StepsLeft = a - 1
	Fn16125(m, l0, 8544817)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
ae:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)))
	base.MemoryCopy(m, G, a7, F)
	goto af
}
func Fn16212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn16125(m, l0, 8833255)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn16178(m, l0, l2, 0)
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
	o = Fn16120(m, l0, k)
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
	Fn16171(m, l0, j, l2)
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
	az = Fn2142(m, ay, j, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = az
e:
	L = 0
	m.StepsLeft = b - 1
	aA = Fn16178(m, l0, L, L)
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
	O = Fn24556(m, j)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(l2) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn16125(m, l0, 8628749)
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
	an = Fn16178(m, l0, l2, 0)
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
	Fn16125(m, l0, 8395587)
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
	bb = Fn16178(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16133(m, l0, 8395762)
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
	Fn16117(m, l0, s)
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
	v = Fn16122(m, l0, n*10)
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
	Fn16117(m, l0, a9)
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
	Fn16125(m, l0, 8638050)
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
	Fn16125(m, l0, 8645996)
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
	A = Fn16121(m, l0, y, z, 1, 16)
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
	Fn16132(m, l0, 8833288)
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
	Fn16117(m, l0, y)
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
	Fn16134(m, l0, 8496188)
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
	aV = Fn24556(m, aa)
	a = m.M
	b = m.StepsLeft
	C = aV + 1
	m.StepsLeft = b - 1
	D = Fn16120(m, l0, C)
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
	Fn16117(m, l0, y)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16134(m, l0, 8395702)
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
	Fn16123(m, l0, 8802470)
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
	Fn16117(m, l0, a2)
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
	a0 = Fn24568(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = a0
	goto U
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, r, a6, af)
	goto P
}
func Fn16271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	b := m.M
	var ar, a5, c, as, at, A, au, d, av, k, B, aw, ax, e, l, ay int32
	var f, n, a6, az, C, aA, o, D, s, E, g, aB, aC, aD, F, p int32
	var aE, h, aF, aG, aH, q, G, aI, i, aJ, aK, aL, H, I, aM, aN int32
	var aO, aP, aQ, t, J, j, a7, aR, K, L, aS, aT, u, aU, aV, N int32
	var a8, aW, aX, a9, aY, aZ, ba, O, a0, P, a1, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, v, ah, r, ai int32
	var aj, ak, w, al, am, an, bb, a2, a3, x, ao, ap, aq, bc, y, z int32
	var bd, a4, be int32
	ar = 0
	a5 = m.G0
	c = a5 - 1408
	m.G0 = c
	as = 3
	at = l4 << (uint(as) % 32)
	A = -32
	au = 4
	d = at&A | au
	av = 28
	k = at | av
	B = 1
	aw = 2
	ax = l3 << (uint(aw) % 32)
	e = ax&A | aw
	l = ax | 30
	ay = l2 << (uint(as) % 32)
	f = ay&A | au
	n = ay | av
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)))
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if ar < az {
		C = az
	} else {
		C = ar
	}
	aA = l0 + 2064
	o = aA
	D = C
	s = 2147483647
	E = c + 384
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if D != 0 {
			g = *(*int32)(unsafe.Add(b, uint32(o-2048)))
			if g < f {
				aB = (g - f) << 1
				F = n
				p = aB * aB
			} else {
				if n < g {
					aC = (g - n) << 1
					F = f
					p = aC * aC
				} else {
					if (f+n)>>(uint(B)%32) < g {
						aD = f
					} else {
						aD = n
					}
					F = aD
					p = 0
				}
			}
			aE = (g - F) << 1
			h = *(*int32)(unsafe.Add(b, uint32(o-1024)))
			if h < e {
				aF = (h - e) * 3
				q = p + aF*aF
				G = l
			} else {
				if l < h {
					aG = (h - l) * 3
					q = p + aG*aG
					G = e
				} else {
					if (e+l)>>(uint(B)%32) < h {
						aH = e
					} else {
						aH = l
					}
					q = p
					G = aH
				}
			}
			aI = (h - G) * 3
			i = *(*int32)(unsafe.Add(b, uint32(o)))
			if i < d {
				aJ = i - d
				H = q + aJ*aJ
				I = k
			} else {
				if k < i {
					aK = i - k
					H = q + aK*aK
					I = d
				} else {
					if (d+k)>>(uint(B)%32) < i {
						aL = d
					} else {
						aL = k
					}
					H = q
					I = aL
				}
			}
			*(*int32)(unsafe.Add(b, uint32(E))) = H
			aM = i - I
			aN = aI*aI + aE*aE + aM*aM
			if aN < s {
				aO = aN
			} else {
				aO = s
			}
			aP = 4
			o = o + aP
			D = D - 1
			s = aO
			E = E + aP
			continue
		}
		break
		break
	}
	aQ = 0
	t = aQ
	J = c + 384
	j = aQ
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if t == C {
			break
		}
		a7 = *(*int32)(unsafe.Add(b, uint32(J)))
		if a7 <= s {
			*(*uint8)(unsafe.Add(b, uint32(c+128+j))) = uint8(t)
			aR = j + 1
		} else {
			aR = j
		}
		t = t + 1
		J = J + 4
		j = aR
		continue
		break
	}
	K = 127
	L = c + 384
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if K < 0 {
			break
		}
		*(*int32)(unsafe.Add(b, uint32(L))) = 2147483647
		K = K - 1
		L = L + 4
		continue
		break
	}
	aS = 0
	if aS < j {
		aT = j
	} else {
		aT = aS
	}
	u = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if aT != u {
			aU = 3
			aV = int32(*(*uint8)(unsafe.Add(b, uint32(c+128+u))))
			N = aV << 2
			a8 = *(*int32)(unsafe.Add(b, uint32(l0+1040+N)))
			aW = e - a8
			aX = aW * aU
			a9 = *(*int32)(unsafe.Add(b, uint32(N+(l0+16))))
			aY = f - a9
			aZ = aY << 1
			ba = *(*int32)(unsafe.Add(b, uint32(N+aA)))
			O = d - ba
			P = c + 384
			Q = c
			S = aX*aX + aZ*aZ + O*O
			U = aU
			W = aY<<6 + 256
			a0 = P
			a1 = Q
			R = S
			T = U
			V = W
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if 0 <= T {
					Y = a0
					aa = 7
					ac = a1
					ae = R
					ag = aW*72 + 144
					X = Y
					Z = aa
					ab = ac
					ad = ae
					af = ag
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= Z {
							ah = ad
							ai = X
							ak = O<<4 - -64
							al = ab
							an = 3
							v = ah
							r = ai
							aj = ak
							w = al
							am = an
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= am {
									bb = *(*int32)(unsafe.Add(b, uint32(r)))
									if v < bb {
										*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(aV)
										*(*int32)(unsafe.Add(b, uint32(r))) = v
									} else {
									}
									a2 = 1
									ah = v + aj
									ai = r + 4
									ak = aj + 128
									al = w + a2
									an = am - a2
									v = ah
									r = ai
									aj = ak
									w = al
									am = an
									continue
								}
								break
								break
							}
							Y = r
							aa = Z - 1
							ac = w
							ae = ad + af
							ag = af + 288
							X = Y
							Z = aa
							ab = ac
							ad = ae
							af = ag
							continue
						}
						break
						break
					}
					P = X
					Q = ab
					S = R + V
					U = T - 1
					W = V + 512
					a0 = P
					a1 = Q
					R = S
					T = U
					V = W
					continue
				}
				break
				break
			}
			u = u + 1
			continue
		}
		break
		break
	}
	a3 = c
	x = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if x != 4 {
			ao = a3
			ap = 0
			aq = l3<<6&-512 + l4<<1&-8
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if ap != 8 {
					bc = *(*int32)(unsafe.Add(b, uint32(a6+l2&1073741820<<2+x<<2)))
					y = 0
					z = ao
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if y != 8 {
							bd = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
							a4 = 1
							be = bd + a4
							*(*uint16)(unsafe.Add(b, uint32(y+(bc+aq)))) = uint16(be)
							y = y + 2
							z = z + a4
							continue
						}
						break
						break
					}
					ao = z
					ap = ap + 1
					aq = aq - -64
					continue
				}
				break
				break
			}
			a3 = ao
			x = x + 1
			continue
		}
		break
		break
	}
	m.G0 = c + 1408
	m.StepsLeft = a
	return
}
func Fn16453(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ch, c, ci, aS, cj, D, s, ck, cl, E, cm, aT, aU, ao, ap int32
	var aV, aW, cn, co, aX, F, aY, G, aZ, cp, aq, a0, ar, cq, cr, a1 int32
	var cs, ct, cu, as, cv, cw, a2, cx, cy, at, a3, cz, cA, cB, cC, au int32
	var cD, cE, a4, cF, cG, av, cH, a5, a6, cI, cJ, n, o, p, q, r int32
	var cK, cL, t, cM, u, h, i, j, k, cN, d, a7, a8, H, a9, ba int32
	var x, I, bb, y, aw, bc, bd, J, z, K, cO, A, ax, cP, L, cQ int32
	var N, be, bf, v, bg, cR, O, cS, ay, cT, P, bh, bi, Q, bj, az int32
	var bk, bl, aA, bm, bn, aB, R, bo, bp, bq, aC, cU, br, bs, bt, bu int32
	var cV, S, cW, aD, cX, T, bv, bw, U, bx, by, aE, V, bz, bA, bB int32
	var aF, cY, bC, bD, bE, bF, cZ, W, c0, aG, c1, X, bG, bH, Y, bI int32
	var bJ, c2, Z, aa, bK, bL, w, bM, c3, ab, c4, aH, c5, ac, bN, bO int32
	var ad, bP, aI, bQ, bR, aJ, bS, bT, aK, ae, bU, aL, c6, bV, bW, bX int32
	var bY, bZ, b0, c7, af, c8, aM, c9, ag, b1, b2, ah, b3, b4, aN, ai int32
	var b5, aO, da, b6, b7, b8, b9, ca, cb, db, aj, dc, aP, dd, ak, cc int32
	var cd, al, ce, cf int32
	var l, B, de, df, dg, C, dh, aQ, e, di, am, an, dj, dk, dl, dm float64
	var f float64
	var cg, aR int64
	_, _, _, _, _, _, _, _ = cQ, cS, cW, c0, c2, c4, c8, dc
	g = 0
	ch = m.G0
	c = ch - 32
	m.G0 = c
	ci = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ci != 6 {
		goto t
	}
	D = l0 + 48
	s = *(*int32)(unsafe.Add(b, _consts[84]))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ck == 8 {
		goto u
	}
	aq = s
v:
	a0 = 1
	if aq != 0 {
		goto w
	}
	n = 18
	o = a0
	p = D
	q = g
	r = 9
b:
	m.StepsLeft = a - 1
	Fn693(m, r, o, q, n, p)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
x:
	m.G0 = c + 32
	m.StepsLeft = a
	return
h:
	cM = *(*int32)(unsafe.Add(b, uint32(D)))
	u = *(*int32)(unsafe.Add(b, uint32(cM-40)))
	h = *(*int32)(unsafe.Add(b, uint32(c)+28))
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	cN = m.G0
	d = cN - 16
	m.G0 = d
	a7 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a7
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
	a8 = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[85])))
	H = k - i
	a9 = 31
	ba = H >> (uint(a9) % 32)
	x = H ^ ba - ba
	l = base.F64_convert_i32_u(x)
	I = j - h
	bb = I >> (uint(a9) % 32)
	y = I ^ bb - bb
	B = base.F64_convert_i32_u(y)
	if base.F64_eq(B, B)&base.F64_eq(l, l) == a7 {
		goto y
	}
	cg = base.I64_reinterpret_f64(B)
	aw = base.I32_wrap_i64(int64(uint64(cg) >> 32))
	bc = base.I32_wrap_i64(cg)
	if aw-1072693248|bc == 0 {
		goto z
	}
	bd = int32(uint32(aw)>>30) & 2
	aR = base.I64_reinterpret_f64(l)
	J = bd | base.I32_wrap_i64(int64(uint64(aR)>>63))
	z = base.I32_wrap_i64(int64(uint64(aR)>>32)) & 2147483647
	if z|base.I32_wrap_i64(aR) == 0 {
		goto A
	}
	K = aw & 2147483647
	if K|bc == 0 {
		goto B
	}
	if K == 2146435072 {
		goto C
	}
	if base.B2i32(z != 2146435072)&base.B2i32(uint32(z) <= uint32(K+67108864)) == 0 {
		goto D
	}
	if bd != 0 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	dg = Fn24453(m, base.F64_abs(base.F64_div(l, B)))
	b = m.M
	a = m.StepsLeft
	C = dg
G:
	switch J - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		aQ = C
	}
i:
	e = aQ
a:
	cO = m.G0
	A = cO - 16
	m.G0 = A
	ax = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(ax) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(ax) {
		goto L
	}
	m.StepsLeft = a - 1
	cP = Fn24456(m, e, A)
	b = m.M
	a = m.StepsLeft
	am = *(*float64)(unsafe.Add(b, uint32(A)+8))
	an = *(*float64)(unsafe.Add(b, uint32(A)))
	switch cP&3 - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	m.StepsLeft = a - 1
	dj = Fn24457(m, an, am, 1)
	b = m.M
	a = m.StepsLeft
	f = dj
d:
	m.G0 = A + 16
	if uint32(x) <= uint32(y) {
		goto P
	}
	c2 = base.B2i32(k < i)
	if k < i {
		goto Q
	}
	Z = h
R:
	if i < k {
		goto S
	}
	aa = k
T:
	bK = d + 8
	bL = d + 12
	if base.F64_eq(f, float64(0)) != 0 {
		goto U
	}
	w = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a8), f))
V:
	bM = *(*int32)(unsafe.Add(b, uint32(bK)))
	c3 = *(*int32)(unsafe.Add(b, uint32(bL)))
	ab = c3 + 1
	c4 = base.B2i32(ab == 4)
	if ab == 4 {
		goto W
	}
	aH = bM
X:
	if aH == 0 {
		goto j
	}
	c5 = base.I32_div_s(w, int32(-2))
	ac = Z + c5
	bN = w + ac
	if ac < bN {
		goto Y
	}
	bO = ac
Z:
	ad = ac
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO == ad {
		goto j
	}
	m.StepsLeft = a - 1
	Fn15776(m, u, ad, aa, t)
	b = m.M
	a = m.StepsLeft
	ad = ad + 1
	goto aa
ab:
	cL = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = cL
	goto h
t:
	aS = 6
	m.StepsLeft = a - 1
	Fn692(m, aS, aS)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj == 0 {
		n = 0
		o = g
		p = g
		q = g
		r = 1
		goto b
	}
c:
	m.StepsLeft = a
	return
k:
	as = l0 + 80
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if cv == 4 {
		goto ac
	}
	a2 = 3
	m.StepsLeft = a - 1
	cx = Fn717(m, as, c+24, a2)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	if cx != 0 {
		goto l
	}
	n = 0
	o = a2
	p = as
	q = g
	r = 9
	goto b
w:
	cu = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	n = 0
	o = a0
	p = D
	q = cu + 16
	r = 3
	goto b
f:
	ar = l0 - -64
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if cq == 4 {
		goto ad
	}
	a1 = 2
	m.StepsLeft = a - 1
	cs = Fn717(m, ar, c+28, a1)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	if cs != 0 {
		goto k
	}
	n = 0
	o = a1
	p = ar
	q = g
	r = 9
	goto b
u:
	if s == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(b, uint32(D)))
	E = *(*int32)(unsafe.Add(b, uint32(cl)+16))
	if E == s {
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(s)+16)))
	if cm&1 != 0 {
		goto ae
	}
	aX = E
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	aY = base.B2i32(F == s)
	if F == s {
		G = aY
		goto g
	}
	if F != 0 {
		aX = F
		goto af
	}
	G = aY
g:
	aZ = G
ag:
	if aZ != 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(b, _consts[84]))
	aq = cp
	goto v
ae:
	aT = *(*int32)(unsafe.Add(b, uint32(E)+272))
	if aT == 0 {
		goto ah
	}
	aU = aT + 1
	ao = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = aU - 1
	aV = 0
	aW = base.B2i32(ap != aV)
	if ap == aV {
		G = aW
		goto g
	}
	cn = *(*int32)(unsafe.Add(b, uint32(E)+288))
	co = *(*int32)(unsafe.Add(b, uint32(cn+ao)))
	if co != s {
		aU = ap
		ao = ao + 4
		goto ai
	}
	G = aW
	goto g
ah:
	aZ = 0
	goto ag
ad:
	cr = *(*int32)(unsafe.Add(b, uint32(ar)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = cr
	goto k
l:
	at = l0 + 96
	a3 = 4
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if cz == a3 {
		goto aj
	}
	m.StepsLeft = a - 1
	cB = Fn717(m, at, c+20, 4)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	if cB != 0 {
		goto m
	}
	n = 0
	o = a3
	p = at
	q = g
	r = 9
	goto b
ac:
	cw = *(*int32)(unsafe.Add(b, uint32(as)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cw
	goto l
m:
	au = l0 + 112
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if cD == 4 {
		goto ak
	}
	a4 = 5
	m.StepsLeft = a - 1
	cF = Fn717(m, au, c+16, a4)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	if cF != 0 {
		goto n
	}
	n = 0
	o = a4
	p = au
	q = g
	r = 9
	goto b
aj:
	cA = *(*int32)(unsafe.Add(b, uint32(at)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = cA
	goto m
n:
	av = l0 + 128
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if cH == 4 {
		goto al
	}
	a6 = 6
	m.StepsLeft = a - 1
	cI = Fn717(m, av, c+12, a6)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	if cI != 0 {
		goto ab
	}
	n = 0
	o = a6
	p = av
	q = g
	r = 9
	goto b
ak:
	cE = *(*int32)(unsafe.Add(b, uint32(au)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = cE
	goto n
al:
	a5 = *(*int32)(unsafe.Add(b, uint32(av)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a5
	t = a5
	goto h
y:
	e = base.F64_add(l, B)
	goto a
z:
	m.StepsLeft = a - 1
	de = Fn24453(m, l)
	b = m.M
	a = m.StepsLeft
	e = de
	goto a
A:
	switch J - 2 {
	case 0:
		goto am
	case 1:
	default:
		aQ = l
		goto i
	}
	e = float64(-3.141592653589793)
	goto a
am:
	e = float64(3.141592653589793)
	goto a
B:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto a
an:
	dh = *(*float64)(unsafe.Add(b, uint32(J<<3)+uint32(_consts[86])))
	aQ = dh
	goto i
C:
	if z != 2146435072 {
		goto an
	}
	df = *(*float64)(unsafe.Add(b, uint32(J<<3)+uint32(_consts[87])))
	e = df
	goto a
D:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto a
E:
	if uint32(z+67108864) < uint32(K) {
		C = float64(0)
		goto G
	}
	goto F
J:
	e = base.F64_add(base.F64_add(C, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
I:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(C, float64(-1.2246467991473532e-16)))
	goto a
H:
	e = base.F64_neg(C)
	goto a
K:
	if uint32(ax) < 1045430272 {
		f = e
		goto d
	}
	m.StepsLeft = a - 1
	di = Fn24457(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = di
	goto d
L:
	f = base.F64_sub(e, e)
	goto d
O:
	m.StepsLeft = a - 1
	dm = Fn24455(m, an, am)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(dm)
	goto d
N:
	m.StepsLeft = a - 1
	dl = Fn24457(m, an, am, 1)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(dl)
	goto d
M:
	m.StepsLeft = a - 1
	dk = Fn24455(m, an, am)
	b = m.M
	a = m.StepsLeft
	f = dk
	goto d
e:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto x
P:
	if h < j {
		goto ao
	}
	L = j
ap:
	cQ = base.B2i32(j < h)
	if j < h {
		goto aq
	}
	N = i
ar:
	be = d + 8
	bf = d + 12
	if base.F64_eq(f, float64(0)) != 0 {
		goto as
	}
	v = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a8), f))
at:
	bg = *(*int32)(unsafe.Add(b, uint32(be)))
	cR = *(*int32)(unsafe.Add(b, uint32(bf)))
	O = cR + 1
	cS = base.B2i32(O == 4)
	if O == 4 {
		goto au
	}
	ay = bg
av:
	if ay == 0 {
		goto o
	}
	cT = base.I32_div_s(v, int32(-2))
	P = N + cT
	bh = v + P
	if P < bh {
		goto aw
	}
	bi = P
ax:
	Q = P
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi == Q {
		goto o
	}
	m.StepsLeft = a - 1
	Fn15776(m, u, L, Q, t)
	b = m.M
	a = m.StepsLeft
	Q = Q + 1
	goto ay
ao:
	L = h
	goto ap
aq:
	N = k
	goto ar
as:
	v = 1
	goto at
az:
	if j < h {
		goto aA
	}
	az = j
aB:
	bk = 1
	bl = (x - y) << (uint(bk) % 32)
	aA = x << (uint(bk) % 32)
	bm = aA - y
	if j < h {
		goto aC
	}
	bn = H
aD:
	if bn <= 0 {
		goto aE
	}
	aE = L
	V = bm
	bz = N
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == az {
		goto e
	}
	bA = 1
	bB = aE + bA
	aF = 0
	cY = base.B2i32(aF <= V)
	bC = bz + cY
	bD = d + 8
	bE = d + 12
	bF = *(*int32)(unsafe.Add(b, uint32(bD)))
	cZ = *(*int32)(unsafe.Add(b, uint32(bE)))
	W = cZ + bA
	c0 = base.B2i32(W == 4)
	if W == 4 {
		goto aG
	}
	aG = bF
aH:
	if aG == 0 {
		goto p
	}
	c1 = base.I32_div_s(v, int32(-2))
	X = bC + c1
	bG = v + X
	if X < bG {
		goto aI
	}
	bH = X
aJ:
	Y = X
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bH == Y {
		goto p
	}
	m.StepsLeft = a - 1
	Fn15776(m, u, bB, Y, t)
	b = m.M
	a = m.StepsLeft
	Y = Y + 1
	goto aK
o:
	if O == 4 {
		goto aL
	}
	bj = O
aM:
	*(*int32)(unsafe.Add(b, uint32(bf))) = bj
	*(*int32)(unsafe.Add(b, uint32(be))) = ay
	goto az
au:
	ay = base.B2i32(bg == 0)
	goto av
aw:
	bi = bh
	goto ax
aL:
	bj = 0
	goto aM
aA:
	az = h
	goto aB
aC:
	bn = 0 - H
	goto aD
aE:
	aB = L
	R = bm
	bo = N
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB == az {
		goto e
	}
	bp = 1
	bq = aB + bp
	aC = 0
	cU = base.B2i32(aC <= R)
	br = bo - cU
	bs = d + 8
	bt = d + 12
	bu = *(*int32)(unsafe.Add(b, uint32(bs)))
	cV = *(*int32)(unsafe.Add(b, uint32(bt)))
	S = cV + bp
	cW = base.B2i32(S == 4)
	if S == 4 {
		goto aO
	}
	aD = bu
aP:
	if aD == 0 {
		goto q
	}
	cX = base.I32_div_s(v, int32(-2))
	T = br + cX
	bv = v + T
	if T < bv {
		goto aQ
	}
	bw = T
aR:
	U = T
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bw == U {
		goto q
	}
	m.StepsLeft = a - 1
	Fn15776(m, u, bq, U, t)
	b = m.M
	a = m.StepsLeft
	U = U + 1
	goto aS
aT:
	if aC <= R {
		goto aU
	}
	by = aA
aV:
	aB = bq
	R = by + R
	bo = br
	goto aN
q:
	if S == 4 {
		goto aW
	}
	bx = S
aX:
	*(*int32)(unsafe.Add(b, uint32(bt))) = bx
	*(*int32)(unsafe.Add(b, uint32(bs))) = aD
	goto aT
aO:
	aD = base.B2i32(bu == aC)
	goto aP
aQ:
	bw = bv
	goto aR
aW:
	bx = 0
	goto aX
aU:
	by = bl
	goto aV
aY:
	if aF <= V {
		goto aZ
	}
	bJ = aA
a0:
	aE = bB
	V = bJ + V
	bz = bC
	goto aF
p:
	if W == 4 {
		goto a1
	}
	bI = W
a2:
	*(*int32)(unsafe.Add(b, uint32(bE))) = bI
	*(*int32)(unsafe.Add(b, uint32(bD))) = aG
	goto aY
aG:
	aG = base.B2i32(bF == aF)
	goto aH
aI:
	bH = bG
	goto aJ
a1:
	bI = 0
	goto a2
aZ:
	bJ = bl
	goto a0
Q:
	Z = j
	goto R
S:
	aa = i
	goto T
U:
	w = 1
	goto V
a3:
	if k < i {
		goto a4
	}
	aI = k
a5:
	bQ = 1
	bR = (y - x) << (uint(bQ) % 32)
	aJ = y << (uint(bQ) % 32)
	bS = aJ - x
	if k < i {
		goto a6
	}
	bT = I
a7:
	if bT <= 0 {
		goto a8
	}
	aN = aa
	ai = bS
	b5 = Z
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN == aI {
		goto e
	}
	aO = 0
	da = base.B2i32(aO <= ai)
	b6 = b5 + da
	b7 = 1
	b8 = aN + b7
	b9 = d + 8
	ca = d + 12
	cb = *(*int32)(unsafe.Add(b, uint32(b9)))
	db = *(*int32)(unsafe.Add(b, uint32(ca)))
	aj = db + b7
	dc = base.B2i32(aj == 4)
	if aj == 4 {
		goto ba
	}
	aP = cb
bb:
	if aP == 0 {
		goto r
	}
	dd = base.I32_div_s(w, int32(-2))
	ak = b6 + dd
	cc = w + ak
	if ak < cc {
		goto bc
	}
	cd = ak
bd:
	al = ak
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cd == al {
		goto r
	}
	m.StepsLeft = a - 1
	Fn15776(m, u, al, b8, t)
	b = m.M
	a = m.StepsLeft
	al = al + 1
	goto be
j:
	if ab == 4 {
		goto bf
	}
	bP = ab
bg:
	*(*int32)(unsafe.Add(b, uint32(bL))) = bP
	*(*int32)(unsafe.Add(b, uint32(bK))) = aH
	goto a3
W:
	aH = base.B2i32(bM == 0)
	goto X
Y:
	bO = bN
	goto Z
bf:
	bP = 0
	goto bg
a4:
	aI = i
	goto a5
a6:
	bT = 0 - I
	goto a7
a8:
	aK = aa
	ae = bS
	bU = Z
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aK == aI {
		goto e
	}
	aL = 0
	c6 = base.B2i32(aL <= ae)
	bV = bU - c6
	bW = 1
	bX = aK + bW
	bY = d + 8
	bZ = d + 12
	b0 = *(*int32)(unsafe.Add(b, uint32(bY)))
	c7 = *(*int32)(unsafe.Add(b, uint32(bZ)))
	af = c7 + bW
	c8 = base.B2i32(af == 4)
	if af == 4 {
		goto bi
	}
	aM = b0
bj:
	if aM == 0 {
		goto s
	}
	c9 = base.I32_div_s(w, int32(-2))
	ag = bV + c9
	b1 = w + ag
	if ag < b1 {
		goto bk
	}
	b2 = ag
bl:
	ah = ag
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b2 == ah {
		goto s
	}
	m.StepsLeft = a - 1
	Fn15776(m, u, ah, bX, t)
	b = m.M
	a = m.StepsLeft
	ah = ah + 1
	goto bm
bn:
	if aL <= ae {
		goto bo
	}
	b4 = aJ
bp:
	aK = bX
	ae = b4 + ae
	bU = bV
	goto bh
s:
	if af == 4 {
		goto bq
	}
	b3 = af
br:
	*(*int32)(unsafe.Add(b, uint32(bZ))) = b3
	*(*int32)(unsafe.Add(b, uint32(bY))) = aM
	goto bn
bi:
	aM = base.B2i32(b0 == aL)
	goto bj
bk:
	b2 = b1
	goto bl
bq:
	b3 = 0
	goto br
bo:
	b4 = bR
	goto bp
bs:
	if aO <= ai {
		goto bt
	}
	cf = aJ
bu:
	aN = b8
	ai = cf + ai
	b5 = b6
	goto a9
r:
	if aj == 4 {
		goto bv
	}
	ce = aj
bw:
	*(*int32)(unsafe.Add(b, uint32(ca))) = ce
	*(*int32)(unsafe.Add(b, uint32(b9))) = aP
	goto bs
ba:
	aP = base.B2i32(cb == aO)
	goto bb
bc:
	cd = cc
	goto bd
bv:
	ce = 0
	goto bw
bt:
	cf = bR
	goto bu
}
func Fn16654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var Y, Z, y, aa, ab, i, d, ac, z, ad, A, ae, e, j, k, af int32
	var l, ag, ah, ai, aj, ak, al, B, am, an, ao, C, n, ap, D, aq int32
	var ar, as, at, au, av, E, aw, ax, ay, az, aA, F, G, aB, H, o int32
	var I, br, p, aC, q, aD, aE, J, bs, aF, aG, f, a, aH, aI, r int32
	var g, aJ, K, aK, L, aL, h, s, t, aM, aN, u, aO, aP, aQ, aR int32
	var aS, aT, v, aU, N, O, P, w, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var Q, a3, a4, a5, R, a6, a7, a8, a9, S, T, ba, x, U, V, bb int32
	var bc, bd, be, bf, bg, bh, W, bi, bj, bk, bl, bm, bn, bo, X, bp int32
	var bq int32
	if l1 == 0 {
		goto d
	}
	if l2 < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(c, uint32(l0+l1<<2-4)))
	if uint32(l2) <= uint32(o) {
		goto f
	}
	I = l1 - 1
	if I == 0 {
		bq = o
		goto g
	}
	br = *(*int32)(unsafe.Add(c, uint32(l0+I<<2-4)))
	p = I
	aC = o
	q = br
h:
	if uint32(l2) < 256 {
		goto i
	}
	aD = 9
j:
	if uint32(l2) < 16777216 {
		goto k
	}
	aE = 25
l:
	if uint32(l2) < 65536 {
		goto m
	}
	J = aE
n:
	bs = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(l2)>>(uint(J)%32)))+uint32(_consts[88]))))
	aF = J + bs
	aG = aF - 1
	f = 33 - aF
	a = l2 << (uint(f) % 32)
	aH = int32(int64(a) ^ int64(int32(-1)))
	aI = 16
	r = int32(uint32(a) >> (uint(aI) % 32))
	g = base.I32_div_u_s(aH, r)
	aJ = 65535
	K = (aH-r*g)<<(uint(aI)%32) | aJ
	aK = a & aJ
	L = aK * g
	if uint32(L) <= uint32(K) {
		s = g
		t = K
		goto a
	}
	aL = g - 1
	h = int32(int64(K) + int64(a))
	if uint32(h) < uint32(a) {
		goto o
	}
	if uint32(L) <= uint32(h) {
		goto p
	}
	s = g - 2
	t = int32(int64(h) + int64(a))
a:
	aM = int32(int64(aC<<(uint(f)%32)) | int64(int32(uint32(q)>>(uint(aG)%32))))
	aN = t - L
	u = base.I32_div_u_s(aN, r)
	aO = (aN-u*r)<<16 | 65535
	aP = u * aK
	if uint32(aO) < uint32(aP) {
		goto q
	}
	v = u
r:
	aU = v | s<<16
	if p <= 1 {
		goto s
	}
	N = int32(uint32(aU) >> 16)
	O = v & 65535
	P = p<<2 + l0 - 8
	w = aM
	aV = q
	aW = p - 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 16
	aY = int32(uint32(w) >> (uint(aX) % 32))
	aZ = aY * N
	a0 = aY * O
	a1 = w & 65535
	a2 = a1 * O
	Q = a0 + a1*N + int32(uint32(a2)>>(uint(aX)%32))
	if uint32(Q) < uint32(a0) {
		goto u
	}
	a3 = aZ
v:
	a4 = 16
	a5 = a2&65535 | Q<<(uint(a4)%32)
	R = *(*int32)(unsafe.Add(c, uint32(P)))
	a6 = int32(int64(aV<<(uint(f)%32)) | int64(int32(uint32(R)>>(uint(aG)%32))))
	a7 = a5 + a6
	a8 = (w+(a3+int32(uint32(Q)>>(uint(a4)%32)))^-1-base.B2i32(uint32(a7) < uint32(a5)))*a + a6
	if uint32(a7) < uint32(a8) {
		goto w
	}
	a9 = 0
x:
	S = a9 + a8
	if uint32(a) <= uint32(S) {
		goto y
	}
	T = S
z:
	ba = aW - 1
	if 0 < ba {
		P = P - 4
		w = T
		aV = R
		aW = ba
		goto t
	}
	x = T
	U = N
	V = O
	bb = R
A:
	bc = 16
	bd = int32(uint32(x) >> (uint(bc) % 32))
	be = bd * U
	bf = bd * V
	bg = x & 65535
	bh = bg * V
	W = bf + bg*U + int32(uint32(bh)>>(uint(bc)%32))
	if uint32(W) < uint32(bf) {
		goto B
	}
	bi = be
C:
	bj = 16
	bk = bh&65535 | W<<(uint(bj)%32)
	bl = bb << (uint(f) % 32)
	bm = int32(int64(bk) + int64(bl))
	bn = int32(int64((x+(bi+int32(uint32(W)>>(uint(bj)%32)))^-1-base.B2i32(uint32(bm) < uint32(bk)))*a) + int64(bl))
	if uint32(bm) < uint32(bn) {
		goto D
	}
	bo = 0
E:
	X = bo + bn
	if uint32(a) <= uint32(X) {
		goto F
	}
	bp = X
G:
	bq = int32(uint32(bp) >> (uint(f) % 32))
g:
	m.StepsLeft = b
	return bq
d:
	m.StepsLeft = b
	return 0
e:
	Y = *(*int32)(unsafe.Add(c, uint32(l0+l1<<2-4)))
	if uint32(l2) <= uint32(Y) {
		goto H
	}
	Z = 0
I:
	y = Y - Z
	if l1 == 1 {
		H = y
		goto c
	}
	aa = l2 ^ -1
	ab = 16
	i = int32(uint32(l2) >> (uint(ab) % 32))
	d = base.I32_div_u_s(aa, i)
	ac = 65535
	z = (aa-d*i)<<(uint(ab)%32) | ac
	ad = l2 & ac
	A = d * ad
	if uint32(A) <= uint32(z) {
		j = d
		k = z
		goto b
	}
	ae = d - 1
	e = l2 + z
	if uint32(e) < uint32(l2) {
		goto J
	}
	if uint32(A) <= uint32(e) {
		goto K
	}
	j = d - 2
	k = l2 + e
b:
	af = k - A
	l = base.I32_div_u_s(af, i)
	ag = (af-l*i)<<16 | 65535
	ah = l * ad
	if uint32(ag) < uint32(ah) {
		goto L
	}
	B = l
M:
	if l1 < 2 {
		H = y
		goto c
	}
	am = B & 65535
	an = 16
	ao = int32(uint32(B|j<<(uint(an)%32)) >> (uint(an) % 32))
	C = l1<<2 + l0 - 8
	n = y
	ap = l1 - 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(c, uint32(C)))
	aq = 16
	ar = int32(uint32(n) >> (uint(aq) % 32))
	as = ar * ao
	at = ar * am
	au = n & 65535
	av = au * am
	E = at + au*ao + int32(uint32(av)>>(uint(aq)%32))
	if uint32(E) < uint32(at) {
		goto O
	}
	aw = as
P:
	ax = 16
	ay = D + (av&65535 | E<<(uint(ax)%32))
	az = D - (n+(aw+int32(uint32(E)>>(uint(ax)%32)))+base.B2i32(uint32(ay) < uint32(D))+1)*l2
	if uint32(ay) < uint32(az) {
		goto Q
	}
	aA = 0
R:
	F = aA + az
	if uint32(l2) <= uint32(F) {
		goto S
	}
	G = F
T:
	aB = ap - 1
	if 0 < aB {
		C = C - 4
		n = G
		ap = aB
		goto N
	}
	H = G
c:
	m.StepsLeft = b
	return H
H:
	Z = l2
	goto I
J:
	j = ae
	k = e
	goto b
K:
	j = ae
	k = e
	goto b
L:
	ai = -1
	aj = l2 + ag
	if uint32(aj) < uint32(ah) {
		goto U
	}
	ak = ai
V:
	if uint32(aj) < uint32(l2) {
		goto W
	}
	al = ak
X:
	B = l + al
	goto M
U:
	ak = -2
	goto V
W:
	al = ai
	goto X
O:
	aw = as + 65536
	goto P
Q:
	aA = l2
	goto R
S:
	G = F - l2
	goto T
f:
	p = l1
	aC = 0
	q = o
	goto h
i:
	aD = 1
	goto j
k:
	aE = 17
	goto l
m:
	J = aD
	goto n
o:
	s = aL
	t = h
	goto a
p:
	s = aL
	t = h
	goto a
q:
	aQ = -1
	aR = int32(int64(aO) + int64(a))
	if uint32(aR) < uint32(aP) {
		goto Y
	}
	aS = aQ
Z:
	if uint32(aR) < uint32(a) {
		goto aa
	}
	aT = aS
ab:
	v = u + aT
	goto r
Y:
	aS = -2
	goto Z
aa:
	aT = aQ
	goto ab
s:
	x = aM
	U = int32(uint32(aU) >> 16)
	V = v & 65535
	bb = q
	goto A
u:
	a3 = aZ + 65536
	goto v
w:
	a9 = a
	goto x
y:
	T = S - a
	goto z
B:
	bi = be + 65536
	goto C
D:
	bo = a
	goto E
F:
	bp = X - a
	goto G
}
func Fn16669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, aN, d, aO, h, di, dj, dk, dl, R, dm, aP, aQ, S, T, aR int32
	var U, aS, aT, aU, aV, u, aW, aX, V, aY, aZ, a0, W, a1, a2, a3 int32
	var e, f, dn, do, dp, dq, c, v, w, a4, x, a5, a6, y, X, a7 int32
	var a8, a9, ba, bb, bc, bd, z, be, bf, Y, Z, bg, bh, bi, aa, bj int32
	var bk, q, bl, bm, ab, ac, bn, ad, bo, bp, bq, br, A, bs, bt, ae int32
	var bu, bv, bw, bx, by, bz, bA, af, bB, bC, bD, bE, ag, bF, B, bG int32
	var bH, dr, bI, bJ, ah, bK, bL, ai, bM, bN, C, aj, bO, ak, bP, bQ int32
	var D, bR, bS, bT, bU, bV, al, bW, bX, bY, bZ, k, b0, b1, b2, b3 int32
	var am, b4, b5, b6, b7, E, b8, b9, ca, an, cb, ao, ap, cc, cd, aq int32
	var ce, cf, ar, cg, ch, as, r, F, ci, at, au, cj, ds, ck, cl, cm int32
	var cn, co, cp, cq, l, n, cr, dt, G, av, du, cs, dv, ct, dw, cu int32
	var cv, H, cw, aw, ax, cx, cy, ay, cz, cA, az, cB, cC, cD, s, I int32
	var cE, aA, aB, cF, dx, cG, cH, cI, cJ, cK, cL, cM, o, p, cN, dy int32
	var J, aC, dz, cO, dA, cP, dB, cQ, cR, aD, aE, K, cS, cT, cU, aF int32
	var aG, cV, aH, cW, cX, cY, cZ, L, c0, c1, aI, c2, c3, c4, c5, c6 int32
	var c7, aJ, aK, dC, c8, c9, N, da, dD, db, aL, dc, dd, O, de, i int32
	var j, P, aM, dE, df, t, Q, dg, dh int32
	if l2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g == 0 {
		goto c
	}
	aN = g >> 31
	d = g ^ aN - aN
	aO = l3 ^ g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto h
	}
	a3 = h >> 31
	e = h ^ a3 - a3
	if uint32(d) < uint32(e) {
		goto i
	}
	f = d
j:
	dn = *(*int32)(unsafe.Add(b, uint32(l0)))
	if dn <= f {
		goto k
	}
	dq = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = dq
l:
	if uint32(e) < uint32(d) {
		goto m
	}
	v = d
n:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 <= aO^h {
		goto o
	}
	bL = 0
	ai = bL - h
	bM = int32(uint32(l2) >> 16)
	bN = l2 & 65535
	C = c
	aj = w
	bO = v
	ak = bL
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = *(*int32)(unsafe.Add(b, uint32(C)))
	bQ = *(*int32)(unsafe.Add(b, uint32(aj)))
	D = 16
	bR = int32(uint32(bQ) >> (uint(D) % 32))
	bS = bR * bN
	bT = 65535
	bU = bQ & bT
	bV = bU * bN
	al = bS + bU*bM + int32(uint32(bV)>>(uint(D)%32))
	bW = al<<(uint(D)%32) | bV&bT
	bX = bP - bW
	*(*int32)(unsafe.Add(b, uint32(C))) = bX - ak
	bY = bR * bM
	if uint32(al) < uint32(bS) {
		goto q
	}
	bZ = bY
r:
	k = int32(uint32(al)>>(uint(D)%32)) + bZ + base.B2i32(uint32(bP) < uint32(bW)) + base.B2i32(uint32(bX) < uint32(ak))
	b0 = 4
	b1 = bO - 1
	if b1 != 0 {
		C = C + b0
		aj = aj + b0
		bO = b1
		ak = k
		goto p
	}
	if uint32(d) <= uint32(e) {
		goto s
	}
	cw = *(*int32)(unsafe.Add(b, uint32(c)))
	if cw == 0 {
		goto t
	}
	cA = e
	az = c
	cB = cw
u:
	cC = 0
	*(*int32)(unsafe.Add(b, uint32(az))) = cC - cB
	cD = -1
	s = cA - 1
	if s == cC {
		aD = cD
		goto d
	}
	I = az + 4
	cE = s & 3
	if cE != 0 {
		goto v
	}
	cK = I
	cL = I
	cM = s
w:
	if 3 <= uint32(s-1) {
		goto x
	}
y:
	aD = cD
d:
	aE = e << 2
	K = c + aE
	cS = d - e
	cT = int32(uint32(l2) >> 16)
	cU = l2 & 65535
	aF = K
	aG = aE + w
	cV = cS
	aH = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = *(*int32)(unsafe.Add(b, uint32(aG)))
	cX = 65535
	cY = cW & cX
	cZ = cY * cU
	L = 16
	c0 = int32(uint32(cW) >> (uint(L) % 32))
	c1 = c0 * cU
	aI = c1 + cY*cT + int32(uint32(cZ)>>(uint(L)%32))
	c2 = cZ&cX + aH + aI<<(uint(L)%32)
	*(*int32)(unsafe.Add(b, uint32(aF))) = c2
	c3 = c0 * cT
	if uint32(aI) < uint32(c1) {
		goto A
	}
	c4 = c3
B:
	c5 = int32(uint32(aI)>>(uint(L)%32)) + c4 + base.B2i32(uint32(c2) < uint32(aH))
	c6 = 4
	c7 = cV - 1
	if c7 != 0 {
		aF = aF + c6
		aG = aG + c6
		cV = c7
		aH = c5
		goto z
	}
	aJ = k + aD
	if aJ != -1 {
		goto C
	}
	aK = 0
D:
	dC = *(*int32)(unsafe.Add(b, uint32(K)))
	c8 = aK + dC
	*(*int32)(unsafe.Add(b, uint32(K))) = c8
	if uint32(aK) <= uint32(c8) {
		aL = 0
		goto e
	}
	c9 = cS
	N = c + aE + 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	da = c9 - 1
	if da == 0 {
		aL = 1
		goto e
	}
	dD = *(*int32)(unsafe.Add(b, uint32(N)))
	db = dD + 1
	*(*int32)(unsafe.Add(b, uint32(N))) = db
	if db == 0 {
		c9 = da
		N = N + 4
		goto E
	}
	aL = 0
e:
	dc = aL + c5
	*(*int32)(unsafe.Add(b, uint32(c+f<<2))) = dc
	dd = f + base.B2i32(dc != 0)
	if aJ != -1 {
		i = dd
		j = ai
		goto a
	}
	O = K
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	de = *(*int32)(unsafe.Add(b, uint32(O)))
	*(*int32)(unsafe.Add(b, uint32(O))) = de - 1
	if de == 0 {
		O = O + 4
		goto F
	}
	i = dd
	j = ai
a:
	P = i
	aM = i<<2 + c - 4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = *(*int32)(unsafe.Add(b, uint32(aM)))
	if dE != 0 {
		t = P
		Q = j
		goto b
	}
	df = 1
	if df < P {
		P = P - df
		aM = aM - 4
		goto G
	}
	t = 0
	Q = j
b:
	dg = 0
	if Q < dg {
		goto H
	}
	dh = t
I:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = dh
c:
	m.StepsLeft = a
	return
h:
	di = *(*int32)(unsafe.Add(b, uint32(l0)))
	if di <= d {
		goto J
	}
	dl = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	R = dl
K:
	dm = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aP = int32(uint32(l2) >> 16)
	aQ = l2 & 65535
	S = R
	T = dm
	aR = d
	U = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(T)))
	aT = 65535
	aU = aS & aT
	aV = aU * aQ
	u = 16
	aW = int32(uint32(aS) >> (uint(u) % 32))
	aX = aW * aQ
	V = aX + aU*aP + int32(uint32(aV)>>(uint(u)%32))
	aY = aV&aT + U + V<<(uint(u)%32)
	*(*int32)(unsafe.Add(b, uint32(S))) = aY
	aZ = aW * aP
	if uint32(V) < uint32(aX) {
		goto M
	}
	a0 = aZ
N:
	W = int32(uint32(V)>>(uint(u)%32)) + a0 + base.B2i32(uint32(aY) < uint32(U))
	a1 = 4
	a2 = aR - 1
	if a2 != 0 {
		S = S + a1
		T = T + a1
		aR = a2
		U = W
		goto L
	}
	*(*int32)(unsafe.Add(b, uint32(R+d<<2))) = W
	t = d + base.B2i32(W != 0)
	Q = aO
	goto b
J:
	m.StepsLeft = a - 1
	dj = Fn16525(m, l0, d+1)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk == 0 {
		R = dj
		goto K
	}
O:
	m.StepsLeft = a
	return
M:
	a0 = aZ + 65536
	goto N
i:
	f = e
	goto j
k:
	m.StepsLeft = a - 1
	do = Fn16525(m, l0, f+1)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto O
	}
	c = do
	goto l
m:
	v = e
	goto n
o:
	a4 = v << 2
	x = c + a4
	a5 = int32(uint32(l2) >> 16)
	a6 = l2 & 65535
	y = c
	X = w
	a7 = v
	a8 = 0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(y)))
	ba = *(*int32)(unsafe.Add(b, uint32(X)))
	bb = 65535
	bc = ba & bb
	bd = bc * a6
	z = 16
	be = int32(uint32(ba) >> (uint(z) % 32))
	bf = be * a6
	Y = bf + bc*a5 + int32(uint32(bd)>>(uint(z)%32))
	Z = a9 + bd&bb + Y<<(uint(z)%32)
	bg = a8 + Z
	*(*int32)(unsafe.Add(b, uint32(y))) = bg
	bh = a5 * be
	if uint32(Y) < uint32(bf) {
		goto Q
	}
	bi = bh
R:
	aa = int32(uint32(Y)>>(uint(z)%32)) + bi + base.B2i32(uint32(Z) < uint32(a9)) + base.B2i32(uint32(bg) < uint32(Z))
	bj = 4
	bk = a7 - 1
	if bk != 0 {
		y = y + bj
		X = X + bj
		a7 = bk
		a8 = aa
		goto P
	}
	q = d - e
	if q == 0 {
		goto S
	}
	if 0 < q {
		goto T
	}
	bA = 0
	af = bA - q
	bB = bA
U:
	bC = *(*int32)(unsafe.Add(b, uint32(x)))
	bD = bC + aa
	*(*int32)(unsafe.Add(b, uint32(x))) = bD
	if uint32(bD) < uint32(bC) {
		goto V
	}
W:
	bJ = 0
X:
	ah = bJ + bB
	bK = af
Y:
	*(*int32)(unsafe.Add(b, uint32(x+bK<<2))) = ah
	t = f + base.B2i32(ah != 0)
	Q = h
	goto b
Q:
	bi = bh + 65536
	goto R
S:
	ah = aa
	bK = 0
	goto Y
T:
	bl = int32(uint32(l2) >> 16)
	bm = l2 & 65535
	ab = x
	ac = a4 + w
	bn = q
	ad = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = *(*int32)(unsafe.Add(b, uint32(ac)))
	bp = 65535
	bq = bo & bp
	br = bq * bm
	A = 16
	bs = int32(uint32(bo) >> (uint(A) % 32))
	bt = bs * bm
	ae = bt + bq*bl + int32(uint32(br)>>(uint(A)%32))
	bu = br&bp + ad + ae<<(uint(A)%32)
	*(*int32)(unsafe.Add(b, uint32(ab))) = bu
	bv = bs * bl
	if uint32(ae) < uint32(bt) {
		goto aa
	}
	bw = bv
ab:
	bx = int32(uint32(ae)>>(uint(A)%32)) + bw + base.B2i32(uint32(bu) < uint32(ad))
	by = 4
	bz = bn - 1
	if bz != 0 {
		ab = ab + by
		ac = ac + by
		bn = bz
		ad = bx
		goto Z
	}
	af = q
	bB = bx
	goto U
aa:
	bw = bv + 65536
	goto ab
V:
	bE = 0 - g
	if bE < g {
		goto ac
	}
	ag = bE
ad:
	if uint32(ag) < uint32(e) {
		goto ae
	}
	bF = e
af:
	B = bF<<2 + c + 4
	bG = af
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = bG - 1
	if bH == 0 {
		bJ = 1
		goto X
	}
	dr = *(*int32)(unsafe.Add(b, uint32(B)))
	bI = dr + 1
	*(*int32)(unsafe.Add(b, uint32(B))) = bI
	if bI == 0 {
		B = B + 4
		bG = bH
		goto ag
	}
	goto W
ac:
	ag = g
	goto ad
ae:
	bF = ag
	goto af
q:
	bZ = bY + 65536
	goto r
s:
	if e != d {
		goto ah
	}
	if k != 0 {
		an = k
		goto f
	}
	i = f
	j = h
	goto a
f:
	cb = *(*int32)(unsafe.Add(b, uint32(c)))
	if cb == 0 {
		goto ai
	}
	cf = cb
	ar = c
	cg = f
aj:
	ch = 0
	*(*int32)(unsafe.Add(b, uint32(ar))) = ch - cf
	as = 1
	r = cg - as
	if r == ch {
		H = as
		goto g
	}
	F = ar + 4
	ci = r & 3
	if ci != 0 {
		goto ak
	}
	co = F
	cp = F
	cq = r
al:
	if 3 <= uint32(r-1) {
		goto am
	}
an:
	H = as
g:
	*(*int32)(unsafe.Add(b, uint32(c+f<<2))) = an - H
	i = f + base.B2i32(H != an)
	j = ai
	goto a
ah:
	b2 = c + d<<2
	b3 = *(*int32)(unsafe.Add(b, uint32(b2)))
	*(*int32)(unsafe.Add(b, uint32(b2))) = b3 - k
	if uint32(k) <= uint32(b3) {
		goto ao
	}
	am = 1
	b4 = e - d
	if b4 <= am {
		goto ap
	}
	b5 = b4
aq:
	b6 = 0 - g
	if b6 < g {
		goto ar
	}
	b7 = b6
as:
	E = b7<<2 + c + 4
	b8 = b5
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = b8 - 1
	if b9 == 0 {
		an = am
		goto f
	}
	ca = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(E))) = ca - 1
	if ca == 0 {
		E = E + 4
		b8 = b9
		goto at
	}
	i = f
	j = h
	goto a
ao:
	i = f
	j = h
	goto a
ap:
	b5 = am
	goto aq
ar:
	b7 = g
	goto as
ai:
	ao = c
	ap = f
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = 0
	*(*int32)(unsafe.Add(b, uint32(ao))) = cc
	if ap == 1 {
		H = cc
		goto g
	}
	cd = ap - 1
	aq = ao + 4
	ce = *(*int32)(unsafe.Add(b, uint32(aq)))
	if ce == 0 {
		ao = aq
		ap = cd
		goto au
	}
	cf = ce
	ar = aq
	cg = cd
	goto aj
ak:
	at = F
	au = F
	cj = ci
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ds = *(*int32)(unsafe.Add(b, uint32(au)))
	*(*int32)(unsafe.Add(b, uint32(at))) = ds ^ -1
	ck = 4
	cl = at + ck
	cm = au + ck
	cn = cj - 1
	if cn != 0 {
		at = cl
		au = cm
		cj = cn
		goto av
	}
	co = cl
	cp = cm
	cq = r & -4
	goto al
am:
	l = co
	n = cp
	cr = cq
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dt = *(*int32)(unsafe.Add(b, uint32(n)))
	G = -1
	*(*int32)(unsafe.Add(b, uint32(l))) = dt ^ G
	av = 4
	du = *(*int32)(unsafe.Add(b, uint32(n+av)))
	*(*int32)(unsafe.Add(b, uint32(l+av))) = du ^ G
	cs = 8
	dv = *(*int32)(unsafe.Add(b, uint32(n+cs)))
	*(*int32)(unsafe.Add(b, uint32(l+cs))) = dv ^ G
	ct = 12
	dw = *(*int32)(unsafe.Add(b, uint32(n+ct)))
	*(*int32)(unsafe.Add(b, uint32(l+ct))) = dw ^ G
	cu = 16
	cv = cr - av
	if cv != 0 {
		l = l + cu
		n = n + cu
		cr = cv
		goto aw
	}
	goto an
t:
	aw = e
	ax = c
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = 0
	*(*int32)(unsafe.Add(b, uint32(ax))) = cx
	if aw == 1 {
		aD = cx
		goto d
	}
	cy = aw - 1
	ay = ax + 4
	cz = *(*int32)(unsafe.Add(b, uint32(ay)))
	if cz == 0 {
		aw = cy
		ax = ay
		goto ax
	}
	cA = cy
	az = ay
	cB = cz
	goto u
v:
	aA = I
	aB = I
	cF = cE
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dx = *(*int32)(unsafe.Add(b, uint32(aB)))
	*(*int32)(unsafe.Add(b, uint32(aA))) = dx ^ -1
	cG = 4
	cH = aA + cG
	cI = aB + cG
	cJ = cF - 1
	if cJ != 0 {
		aA = cH
		aB = cI
		cF = cJ
		goto ay
	}
	cK = cH
	cL = cI
	cM = s & -4
	goto w
x:
	o = cK
	p = cL
	cN = cM
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dy = *(*int32)(unsafe.Add(b, uint32(p)))
	J = -1
	*(*int32)(unsafe.Add(b, uint32(o))) = dy ^ J
	aC = 4
	dz = *(*int32)(unsafe.Add(b, uint32(p+aC)))
	*(*int32)(unsafe.Add(b, uint32(o+aC))) = dz ^ J
	cO = 8
	dA = *(*int32)(unsafe.Add(b, uint32(p+cO)))
	*(*int32)(unsafe.Add(b, uint32(o+cO))) = dA ^ J
	cP = 12
	dB = *(*int32)(unsafe.Add(b, uint32(p+cP)))
	*(*int32)(unsafe.Add(b, uint32(o+cP))) = dB ^ J
	cQ = 16
	cR = cN - aC
	if cR != 0 {
		o = o + cQ
		p = p + cQ
		cN = cR
		goto az
	}
	goto y
A:
	c4 = c3 + 65536
	goto B
C:
	aK = aJ
	goto D
H:
	dh = dg - t
	goto I
}
func Fn17660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c int64
	var d, e, f int32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	m.StepsLeft = b - 1
	e = Fn17661(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return e
}
func Fn17661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, Z, aa, ab, r, ac, s, ad, ae, af, ag, ah, t, u int32
	var ai, aj, ak, d, al, f, am, an, ao, v, j, w, x, y, k, ap int32
	var z, A, B, h, aq, C, ar, D, l, as, at, au, av, aw, E, n int32
	var ax, ay, F, G, az, aA, aB, o, aC, aD, aE, c, aF, H, I, g int32
	var J, aG, aH, K, aI, L, N, aJ, aK, aL, aM, O, P, Q, R, i int32
	var S, p, aN, q, T, U, aO, V, aP, W, aQ, aR, aS, aT int32
	var aU int64
	X = m.G0
	e = X - 16
	m.G0 = e
	if l0 == l1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Y|Z != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if aa&1 != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ag = Fn17657(m, l0, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	u = t << 2
	if u != 0 {
		goto k
	}
l:
	if l2 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ak == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn17080(m, 856)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = 55130624
	*(*int32)(unsafe.Add(a, uint32(d)+852)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+848)) = am
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+260)))
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(ao)
	v = 4
	j = 256
	base.MemoryCopy(m, d+v, f+v, j)
	w = 264
	base.MemoryCopy(m, d+w, f+w, j)
	x = 520
	base.MemoryCopy(m, d+x, f+x, j)
	y = 776
	base.MemoryCopy(m, d+y, f+y, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if k == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap == 0 {
		goto e
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == z {
		goto n
	}
	F = k
	G = A
o:
	m.StepsLeft = b - 1
	Fn17337(m, G, F, e+12)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA <= 0 {
		goto c
	}
p:
	m.StepsLeft = b - 1
	Fn17664(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return l0
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s != 0 {
		goto s
	}
t:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ae)
	goto b
q:
	m.StepsLeft = b - 1
	Fn17082(m, r)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto r
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn17335(m, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto t
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, ai, aj, u)
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b - 1
	Fn17664(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	m.StepsLeft = b - 1
	Fn17664(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
c:
	if l2 != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aE == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn17080(m, 320)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	J = g + I
	m.StepsLeft = b - 1
	aG = Fn17660(m, c+I, J)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(aI)
	L = *(*int32)(unsafe.Add(a, uint32(g)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = L
	aU = *(*int64)(unsafe.Add(a, uint32(g)+180))
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = aU
	N = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if J != N {
		goto v
	}
	O = aG
	P = H
	Q = L
w:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = O
	R = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = Q + R<<3
	if i <= 128 {
		goto x
	}
	m.StepsLeft = b - 1
	p = Fn17080(m, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = p
	if p != 0 {
		q = p
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if V != 0 {
		goto y
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	Fn17665(m, l0, W, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aC == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17335(m, o)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
n:
	B = 0
	h = e + 12
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if B < aq {
		n = B
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn17080(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if C == 0 {
		goto A
	}
	D = 1
	m.StepsLeft = b - 1
	l = Fn17331(m, C, 10741, 10742, D, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if at <= 0 {
		n = D
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
B:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E
	n = E
i:
	if n == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	F = ay
	G = ax
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	goto B
v:
	m.StepsLeft = b - 1
	aJ = Fn17670(m, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+160))
	O = aJ
	P = aM
	Q = aL
	goto w
g:
	T = R << 2
	U = q + T
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = T + U
	if i == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+164))
	base.MemoryCopy(m, q, aO, i)
	goto h
x:
	S = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = S
	q = S
	goto g
y:
	m.StepsLeft = b - 1
	Fn17082(m, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto z
}
func Fn17670(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a, f, d, g, h int32
	var e int64
	_ = g
	m.StepsLeft = c - 1
	a = Fn17080(m, 152)
	b = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	m.StepsLeft = c
	return a
a:
	m.StepsLeft = c
	return 0
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+20)) = uint8(d)
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 4294967321
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 55130816
	*(*int32)(unsafe.Add(b, uint32(a))) = 55130676
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 52
	m.StepsLeft = c - 1
	g = Fn17661(m, a, l0, d)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, g, U, r, z, V, A, aM, aN, aO, aP, B, aQ, C, j, aR int32
	var W, s, X, Y, D, aS, t, u, Z, k, aa, ab, ac, aT, aU, aV int32
	var ad, aW, ae, aX, E, e, l, F, aY, aZ, a0, c, h, af, a1, ag int32
	var ah, ai, aj, ak, G, al, a2, am, a3, H, a4, an, f, n, ao, o int32
	var I, v, a5, a6, a7, a8, a9, J, ap, ba, aq, bb, ar, as, at, p int32
	var K, L, N, au, O, bc, bd, be, bf, bg, P, av, bh, aw, bi, ax int32
	var Q, ay, d, az, aA, bj, aB, aC, w, i, aD, aE, bk, q, bl, aF int32
	var R, bm, bn, aG, bo, bp, bq, br, bs, aH, aI, x, bt, bu, bv, bw int32
	var bx, by, bz, bA, S, aJ, bB, bC, bD, bE, bF, aK, aL, T int32
	_ = aS
	y = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 == g {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aT == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	m.StepsLeft = b - 1
	ad = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aX <= 0 {
		goto c
	}
	E = ae
	e = y
	l = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	if l < F {
		c = F
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aY <= l {
		c = F
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+l<<2)))
	c = a0
g:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(h) < 32 {
		i = e
		goto b
	}
	af = base.B2i32(l3 <= g)
	if af == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = h >> 5
	if h < 0 {
		goto q
	}
	ai = ah
r:
	aj = ah
	ak = ag
	G = ai - 1
s:
	if h < 0 {
		goto t
	}
	al = aj
u:
	if uint32(G) < uint32(al) {
		goto v
	}
	H = 65535
w:
	if base.B2i32(af == 0)&base.B2i32(uint32(ad) < uint32(H)) != 0 {
		q = e
		goto f
	}
	if H != ad {
		i = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if an < 0 {
		goto x
	}
	f = an >> 5
y:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < l3 {
		goto z
	}
	at = n - l3
	if at < f {
		goto A
	}
	p = f
B:
	if p < 2 {
		d = p
		goto d
	}
	K = 1
	L = f<<(uint(K)%32) - 4
	N = f - 2
	au = p - K
	O = n - K
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+36))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l1, O)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if P < 0 {
		goto D
	}
	av = P >> 5
E:
	if uint32(N) < uint32(av) {
		goto F
	}
	ax = 65535
G:
	if ax != be {
		goto h
	}
	Q = 1
	ay = au - Q
	if ay != 0 {
		L = L - 2
		N = N - Q
		au = ay
		O = O - Q
		goto C
	}
	d = p
d:
	if l4 == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < l3 {
		goto H
	}
	aA = az - l3
I:
	if d != aA {
		goto i
	}
	m.StepsLeft = b
	return 1
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == 0 {
		goto J
	}
	A = U
K:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, A, 65535)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = aO
L:
	if aa == 0 {
		goto M
	}
	if l4 != 0 {
		goto N
	}
	ab = 2
O:
	m.StepsLeft = b
	return ab
P:
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 65535 < aQ {
		k = y
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = C - 1
	if C < 2 {
		k = j
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B+C<<2-8)))
	if aR < 65536 {
		k = j
		goto e
	}
	W = int32(uint32(j) >> 1)
	if W == 0 {
		k = j
		goto e
	}
	s = W
	X = j
	Y = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(B+s<<2)))
	aS = base.B2i32(65535 < D)
	if 65535 < D {
		goto R
	}
	t = s
S:
	if 65535 < D {
		goto T
	}
	u = X
U:
	Z = int32(uint32(t+u) >> 1)
	if t != Z {
		s = Z
		X = u
		Y = t
		goto Q
	}
	k = u
e:
	aa = k & 1
	goto L
J:
	r = l0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if z == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if V == 0 {
		r = z + 4
		goto V
	}
	A = V
	goto K
a:
	m.StepsLeft = b
	return 0
R:
	t = Y
	goto S
T:
	u = s
	goto U
M:
	m.StepsLeft = b
	return 0
N:
	ab = 1
	goto O
c:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 <= R {
		x = R
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+40))
	m.StepsLeft = b - 1
	aG = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l1, R)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if br == 0 {
		x = aH
		goto j
	}
	if uint32(aG) < 65536 {
		goto W
	}
	aI = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + aI
	T = 2
k:
	m.StepsLeft = b
	return T
Y:
	if q == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < l3 {
		goto Z
	}
	aF = 0 - q
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl + aF
	m.StepsLeft = b
	return 2
f:
	goto Y
b:
	aD = l + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aD < bk {
		E = aE
		e = i
		l = aD
		goto o
	}
	q = i
	goto f
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = h >> 5
	ak = a1
	G = 0
	goto s
q:
	ai = ag
	goto r
t:
	al = ak
	goto u
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h&2 != 0 {
		goto ab
	}
	am = a2
ac:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+am))))
	H = a3
	goto w
ab:
	am = c + 6
	goto ac
x:
	f = a4
	goto y
h:
	d = 0
	goto d
z:
	ao = l3 - n
	if ao < f {
		goto ad
	}
	o = f
ae:
	if o < 2 {
		d = o
		goto d
	}
	I = 2
	v = 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l1, v+n)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if J < 0 {
		goto ag
	}
	ap = J >> 5
ah:
	if uint32(v) < uint32(ap) {
		goto ai
	}
	ar = 65535
aj:
	if a7 != ar&65535 {
		goto h
	}
	as = v + 1
	if as != o {
		I = I + 2
		v = as
		goto af
	}
	d = o
	goto d
ad:
	o = ao
	goto ae
ag:
	ap = a9
	goto ah
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J&2 != 0 {
		goto ak
	}
	aq = ba
al:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(aq+I))))
	ar = bb
	goto aj
ak:
	aq = c + 6
	goto al
A:
	p = at
	goto B
D:
	av = bg
	goto E
F:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P&2 != 0 {
		goto am
	}
	aw = bh
an:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(aw+L))))
	ax = bi
	goto G
am:
	aw = c + 6
	goto an
i:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aB < 0 {
		goto ao
	}
	aC = aB >> 5
ap:
	if d != aC {
		i = e
		goto b
	}
	if e < d {
		goto aq
	}
	w = e
ar:
	if l3 <= g {
		goto as
	}
	if d < e {
		q = w
		goto f
	}
	i = w
	goto b
H:
	aA = l3 - az
	goto I
ao:
	aC = bj
	goto ap
aq:
	w = d
	goto ar
as:
	i = w
	goto b
Z:
	aF = q
	goto aa
j:
	if x <= l3 {
		aK = x
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+40))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l0, bv)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz == 0 {
		aK = S
		goto l
	}
	aJ = S - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	if S <= 0 {
		aL = 2
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+40))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l1, aJ)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF - base.B2i32(65535 < uint32(bD))
	T = 2
	goto k
W:
	aI = 1
	goto X
m:
	T = aL
	goto k
l:
	aL = base.B2i32(l3 == aK) & base.B2i32(l4 != 0)
	goto m
}
func Fn18047(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>5))+uint32(_consts[89]))))
	if am == 0 {
		j = i
		e = f
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[90])))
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>5))+uint32(_consts[91]))))
	if an == 0 {
		j = i
		e = f
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[92])))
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
		bc = Fn17628(m, w, g)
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
		bo = Fn17628(m, y, z)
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
	Fn17737(m, bY, t, ae, l0+408, (ae-t)>>1, l1)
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
		bE = Fn17628(m, A, h)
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
		bQ = Fn17628(m, C, D)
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
func Fn18080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a0, i, a1, H, a2, l, af, n, A, o, I, g, U, ag, a3 int32
	var ah, ai, a4, aj, J, a5, ak, al, am, an, V, W, ao, a6, ap, c int32
	var aq, e, a7, a8, ar, as, p, a9, ba, bb, bc, bd, be, bf, K, B int32
	var bg, X, bh, q, bi, bj, at, r, bk, bl, s, bm, bn, bo, bp, bq int32
	var br, L, bs, j, au, bt, bu, bv, bw, av, aw, ax, ay, az, bx, C int32
	var Y, t, Z, by, bz, aA, aB, D, N, u, E, v, O, h, aC, bA int32
	var aD, aE, bB, aF, P, bC, aG, aH, aI, aJ, aa, ab, aK, bD, aL, d int32
	var f, bE, bF, aM, aN, w, bG, bH, bI, bJ, bK, bL, bM, Q, F, bN int32
	var ac, bO, x, bP, bQ, aO, y, bR, bS, z, bT, bU, bV, bW, bX, bY int32
	var R, bZ, k, aP, b0, b1, b2, b3, aQ, aR, aS, aT, aU, b4, G, ad int32
	var b5, b6, aV, aW, b7, b8, aX, b9, ca, S, cb, ae, aY, cc, cd, aZ int32
	_, _, _ = by, b5, cc
	T = 0
	a0 = m.G0
	i = a0 + -64
	m.G0 = i
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a1 <= T {
		goto s
	}
	aZ = T
t:
	m.G0 = i - -64
	m.StepsLeft = b
	return aZ
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(i))) = 23198628
	l = H
	af = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	o = int32(*(*int8)(unsafe.Add(a, uint32(A+l))))
	I = o & 255
	if 0 <= o {
		goto v
	}
	g = 65533
	U = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if n == U {
		c = g
		goto a
	}
	if 4294967264 <= uint32(o) {
		goto w
	}
	if uint32(o) < 4294967234 {
		c = g
		goto a
	}
	W = n
	ao = I & 31
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(W+A))))
	ap = (a6 ^ -128) & 255
	if 63 < uint32(ap) {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = W + 1
	c = ao<<6 | ap
a:
	aq = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(c) < uint32(a7) {
		t = aq
		goto l
	}
	if uint32(c) <= 65535 {
		goto y
	}
z:
	if c&-1024 != 55296 {
		goto A
	}
	X = 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(X) < uint32(bh) {
		j = X
		goto e
	}
	q = X
B:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(bi) <= uint32(q) {
		C = 0
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(bj) <= uint32(q) {
		j = q
		goto e
	}
	at = q & 6
	if 3 <= uint32(at) {
		goto C
	}
	Y = int32(uint32(at) >> 1)
m:
	t = Y
l:
	Z = int32(uint32(t) >> 8)
	if base.B2i32(Z == 0)&base.B2i32(l != H) != 0 {
		ae = l
		goto n
	}
	m.StepsLeft = b - 1
	by = Fn17205(m, i, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto f
	}
	if Z == 0 {
		goto D
	}
	if uint32(Z) < uint32(af&255) {
		goto o
	}
	switch t - 33154 {
	case 0, 2:
		goto o
	default:
	}
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if t&255 == 0 {
		ae = S
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if S != cb {
		l = S
		af = t
		goto u
	}
	ae = S
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ae
E:
	aY = 1
F:
	m.StepsLeft = b - 1
	cc = Fn17194(m, i)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto f
	}
	aZ = aY
	goto t
v:
	c = I
	goto a
w:
	if uint32(o) <= 4294967279 {
		goto G
	}
	if 4294967284 < uint32(o) {
		c = g
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ai)>>4))+uint32(_consts[93]))))
	aj = I - 240
	if int32(uint32(a4)>>(uint(aj)%32))&1 == 0 {
		c = g
		goto a
	}
	J = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = J
	if J == U {
		c = g
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(J+A))))
	ak = a5 ^ -128
	if 63 < uint32(ak&255) {
		c = g
		goto a
	}
	al = ai&63 | aj<<6
	am = ak
	an = J
H:
	V = an + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V
	if V == U {
		c = g
		goto a
	}
	W = V
	ao = am&255 | al<<6
	goto x
G:
	ag = I & 15
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[94]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	if int32(uint32(a3)>>(uint(int32(uint32(ah)>>5))%32))&1 == 0 {
		c = g
		goto a
	}
	al = ag
	am = ah & 63
	an = n
	goto H
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>8)))))
	as = 0
	if base.B2i32(ar == as)|base.B2i32(int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&ar == as) != 0 {
		t = aq
		goto l
	}
	goto z
c:
	Y = C
	goto m
e:
	au = 0
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(j) <= uint32(bt) {
		C = au
		goto c
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if j == bu|1 {
		C = au
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(j) < uint32(av) {
		goto I
	}
	aw = bw + (j - av)
J:
	ax = bv + aw&65534
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	az = int32(uint32(ay) >> 8)
	if ay&128 == 0 {
		C = az
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	C = bx<<8 | az
	goto c
A:
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(c) <= 65535 {
		goto K
	}
	if uint32(c) <= 1114111 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = bf - 1
h:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(a9+K<<1))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(B) < uint32(bg) {
		j = B
		goto e
	}
	if uint32(B) < 64512 {
		q = B
		goto B
	}
	Y = int32(uint32(B)>>1) & 255 * 257
	goto m
K:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>5)&134217726))))
	K = bb + c&63
	goto h
L:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if !(bc <= c) {
		m.StepsLeft = b - 1
		be = Fn17628(m, p, c)
		a = m.M
		b = m.StepsLeft
		K = be
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = bd - 2
	goto h
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	s = c + int32(uint32(q)>>3) - bl
	if uint32(s) <= 65535 {
		goto M
	}
	if uint32(s) <= 1114111 {
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = br - 1
i:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bk+L<<1))))
	j = bs
	goto e
M:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm+int32(uint32(s)>>5)&134217726))))
	L = bn + s&63
	goto i
N:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(bo <= s) {
		m.StepsLeft = b - 1
		bq = Fn17628(m, r, s)
		a = m.M
		b = m.StepsLeft
		L = bq
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	L = bp - 2
	goto i
I:
	aw = j
	goto J
f:
	m.StepsLeft = b
	return 0
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aA == aB {
		goto p
	}
	D = aA
	N = aB
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = u
	E = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	v = int32(*(*int8)(unsafe.Add(a, uint32(E+D))))
	O = v & 255
	if 0 <= v {
		goto P
	}
	h = 65533
	if u == N {
		d = h
		goto b
	}
	if 4294967264 <= uint32(v) {
		goto Q
	}
	if uint32(v) < 4294967234 {
		d = h
		goto b
	}
	ab = u
	aK = O & 31
R:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab+E))))
	aL = (bD ^ -128) & 255
	if 63 < uint32(aL) {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ab + 1
	d = aK<<6 | aL
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(d) < uint32(bE) {
		goto q
	}
	if uint32(d) <= 65535 {
		goto S
	}
T:
	if d&-1024 != 55296 {
		goto U
	}
	ac = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(ac) < uint32(bO) {
		k = ac
		goto g
	}
	x = ac
V:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(bP) <= uint32(x) {
		G = 0
		goto d
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(bQ) <= uint32(x) {
		k = x
		goto g
	}
	aO = x & 6
	if 3 <= uint32(aO) {
		goto W
	}
	ad = int32(uint32(aO) >> 1)
r:
	if 255 < uint32(ad) {
		goto X
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	Fn17735(m, b7, i, l0+404, l1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
	aX = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aX < b9 {
		aY = aX
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 3
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ca
	goto E
P:
	d = O
	goto b
Q:
	if uint32(v) <= 4294967279 {
		goto Y
	}
	if 4294967284 < uint32(v) {
		d = h
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+E))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aE)>>4))+uint32(_consts[93]))))
	aF = O - 240
	if int32(uint32(bB)>>(uint(aF)%32))&1 == 0 {
		d = h
		goto b
	}
	P = D + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = P
	if P == N {
		d = h
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(P+E))))
	aG = bC ^ -128
	if 63 < uint32(aG&255) {
		d = h
		goto b
	}
	aH = aE&63 | aF<<6
	aI = P
	aJ = aG
Z:
	aa = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aa
	if aa == N {
		d = h
		goto b
	}
	ab = aa
	aK = aJ&255 | aH<<6
	goto R
Y:
	aC = O & 15
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[94]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u+E))))
	if int32(uint32(bA)>>(uint(int32(uint32(aD)>>5))%32))&1 == 0 {
		d = h
		goto b
	}
	aH = aC
	aI = u
	aJ = aD & 63
	goto Z
X:
	m.StepsLeft = b - 1
	b5 = Fn17205(m, i, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aV != aW {
		D = aV
		N = aW
		goto O
	}
	goto p
S:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(d)>>8)))))
	aN = 0
	if base.B2i32(aM == aN)|base.B2i32(int32(1)<<(uint(int32(uint32(d)>>5)&7)%32)&aM == aN) != 0 {
		goto q
	}
	goto T
d:
	ad = G
	goto r
g:
	aP = 0
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(k) <= uint32(b0) {
		G = aP
		goto d
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if k == b1|1 {
		G = aP
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(k) < uint32(aQ) {
		goto aa
	}
	aR = b3 + (k - aQ)
ab:
	aS = b2 + aR&65534
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = int32(uint32(aT) >> 8)
	if aT&128 == 0 {
		G = aU
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS-1))))
	G = b4<<8 | aU
	goto d
U:
	w = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(d) <= 65535 {
		goto ac
	}
	if uint32(d) <= 1114111 {
		goto ad
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = bM - 1
j:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(bG+Q<<1))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(F) < uint32(bN) {
		k = F
		goto g
	}
	if uint32(F) < 64512 {
		x = F
		goto V
	}
	ad = int32(uint32(F)>>1) & 255 * 257
	goto r
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+int32(uint32(d)>>5)&134217726))))
	Q = bI + d&63
	goto j
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if !(bJ <= d) {
		m.StepsLeft = b - 1
		bL = Fn17628(m, w, d)
		a = m.M
		b = m.StepsLeft
		Q = bL
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = bK - 2
	goto j
W:
	y = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	z = d + int32(uint32(x)>>3) - bS
	if uint32(z) <= 65535 {
		goto ae
	}
	if uint32(z) <= 1114111 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bY - 1
k:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bR+R<<1))))
	k = bZ
	goto g
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT+int32(uint32(z)>>5)&134217726))))
	R = bU + z&63
	goto k
af:
	bV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if !(bV <= z) {
		m.StepsLeft = b - 1
		bX = Fn17628(m, y, z)
		a = m.M
		b = m.StepsLeft
		R = bX
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bW - 2
	goto k
aa:
	aR = k
	goto ab
}
func Fn18324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cO, d, w, cP, a4, e, cQ, cR, cS, cT, cU, a5, a6, cV, cW, ab int32
	var a7, cX, cY, a8, ac, ad, cZ, c0, a9, ba, bb, c1, c2, c3, c4, c5 int32
	var G, c6, bc, bd, c7, c8, c9, da, H, be, db, dc, dd, de, df, dg int32
	var dh, bf, bg, bh, bi, di, dj, dk, dl, b, bj, x, dm, dn, ae, bk int32
	var do, dp, bl, dq, dr, ds, dt, af, bm, bn, du, dv, I, ag, l, bo int32
	var y, j, bp, J, dw, bq, ah, ai, aj, z, br, bs, ak, bt, al, n int32
	var am, an, dx, dy, bu, o, f, dz, bv, bw, bx, ao, by, dA, bz, ap int32
	var aq, bA, dB, bB, bC, dC, bD, dD, p, K, ar, as, bE, dE, bF, bG int32
	var dF, bH, dG, at, L, dH, bI, bJ, au, bK, bL, bM, A, av, bN, g int32
	var N, bO, bP, bQ, aw, ax, bR, dI, bS, dJ, bT, dK, q, ay, O, az int32
	var aA, bU, dL, bV, bW, dM, bX, dN, B, P, Q, bY, R, bZ, aB, dO int32
	var dP, dQ, dR, dS, dT, dU, aC, dV, aD, b0, dW, dX, b1, dY, dZ, d0 int32
	var d1, aE, b2, b3, d2, d3, S, aF, r, b4, C, k, b5, T, d4, b6 int32
	var aG, aH, aI, D, b7, b8, aJ, b9, aK, s, aL, aM, d5, d6, ca, t int32
	var h, d7, cb, cc, cd, aN, ce, d8, cf, aO, aP, cg, d9, ch, ci, ea int32
	var cj, eb, u, U, aQ, aR, ck, ec, cl, cm, ed, cn, ee, aS, V, ef int32
	var co, cp, aT, cq, cr, cs, E, aU, ct, i, W, cu, cv, cw, aV, aW int32
	var cx, eg, cy, eh, cz, ei, v, aX, X, aY, aZ, cA, ej, cB, cC, ek int32
	var cD, el, F, Y, Z, cE, aa, cF, a0, em, en, cG, a1, cH, eo, ep int32
	var eq, er, cI, cJ, es, cK, a2, et, cL, eu, ev, cM, ew, ex, ey, ez int32
	var eA, eB, eC, eD int32
	var cN, a3 int64
	_, _, _ = dg, dS, eC
	cO = m.G0
	d = cO - 768
	m.G0 = d
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if base.B2i32(uint32(w) < 32)|w&17 == 0 {
		goto D
	}
E:
	m.G0 = d + 768
	m.StepsLeft = c
	return l0
D:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = base.I32_extend16_s(w)
	if a4 < 0 {
		goto F
	}
	e = a4 >> 5
G:
	if w&8 != 0 {
		goto H
	}
	if w&4 == 0 {
		goto I
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+704)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 23198628
	if cT != 1 {
		goto j
	}
J:
	if 59 <= e {
		goto k
	}
	a5 = 0
K:
	a6 = l0 + 6
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if cW&2 != 0 {
		goto L
	}
	ab = cV
M:
	if e <= 0 {
		goto l
	}
	a7 = e << 1
	if a7 == 0 {
		goto l
	}
	base.MemoryCopy(m, d - -64, ab, a7)
l:
	if a5 == 0 {
		goto N
	}
	ac = 29
	ad = 0
	m.StepsLeft = c - 1
	cZ = Fn17183(m, l0, ac, ac, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto b
	}
	a9 = a6
	ba = ac
O:
	if l3 != 0 {
		goto P
	}
Q:
	m.StepsLeft = c - 1
	G = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, a9, ba, d - -64, e, 0, d+764)
	a = m.M
	c = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if bc <= 0 {
		goto R
	}
	if bc == 15 {
		cG = d - -64
		a1 = G
		goto m
	}
S:
	m.StepsLeft = c - 1
	Fn17177(m, l0)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	eC = Fn17194(m, d+700)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto E
F:
	e = cP
	goto G
g:
	m.StepsLeft = c - 1
	Fn17261(m, d+472)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = c - 1
	Fn17177(m, l0)
	a = m.M
	c = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto g
o:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if ey <= 0 {
		goto g
	}
	goto n
m:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = cH
	m.StepsLeft = c - 1
	eo = Fn17183(m, l0, a1, a1, cH, d+472, 1)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	cI = er & 2
	if cI != 0 {
		goto T
	}
	cJ = eq
U:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cI != 0 {
		goto V
	}
	cK = es
W:
	m.StepsLeft = c - 1
	a2 = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, cJ, cK, cG, e, 0, d+764)
	a = m.M
	c = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+472))
	if cL != 0 {
		goto X
	}
Y:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if 0 < ev {
		goto S
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a2 <= 1023 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	ex = cM | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ex)
	goto b
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+480)) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = d + 496
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = cN
	if da&2 != 0 {
		goto aa
	}
	H = c9
ab:
	if l3 != 0 {
		goto ac
	}
ad:
	m.StepsLeft = c - 1
	dg = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2|16384, l3, d - -64, 200, H, e, d+472, d+764)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+764))
	if bf <= 0 {
		goto ae
	}
	if bf != 15 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+484))
	m.StepsLeft = c - 1
	Fn17261(m, d+472)
	a = m.M
	c = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cG = H
	a1 = em + e
	goto m
j:
	if 28 < e {
		goto k
	}
	a5 = 1
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	cQ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+704)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 23198628
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(d)+764)) = 0
	cR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+704)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 23198628
	goto J
L:
	ab = a6
	goto M
N:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cY&2 != 0 {
		goto af
	}
	a8 = cX
ag:
	a9 = ab
	ba = a8
	goto O
af:
	a8 = 29
	goto ag
a:
	m.StepsLeft = c
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(d)+696)) = d - -64
	bb = d + 700
	m.StepsLeft = c - 1
	Fn17187(m, bb, 0, d+696, e)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	m.StepsLeft = c - 1
	m.T0[c4].(func(*base.Module, int32, int32))(m, l3, bb)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto Q
R:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if !(G <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		c8 = bd | 65504
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c8)
		goto b
	}
	c7 = bd&31 | G<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c7)
	goto b
aa:
	H = l0 + 6
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H
	be = d + 700
	m.StepsLeft = c - 1
	Fn17187(m, be, 0, d+60, e)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l3)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+28))
	m.StepsLeft = c - 1
	m.T0[de].(func(*base.Module, int32, int32))(m, l3, be)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ad
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+484))
	if 0 < bg {
		goto ah
	}
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+472))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+480))
	b = d + 20
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = a3
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bj)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	dm = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(d+764)))
	if x < dn {
		R = x
		goto e
	}
	ae = d + 38
	bk = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < bk {
		goto aj
	}
	af = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(bk == af)|base.B2i32(bm <= af) == af {
		goto ak
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(dv)
	I = bm
al:
	if 0 < I {
		goto am
	}
an:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l <= ag {
		goto p
	}
	bo = 1
	y = ag + bo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = ag << (uint(bo) % 32)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(j+bp))))
	if uint32(J) <= 4095 {
		goto ao
	}
	o = y
	f = J
ap:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dz)
	if uint32(f) <= 28671 {
		goto aq
	}
	bz = int32(uint32(f) >> 6)
	ap = bz & 63
	if uint32(ap) < 61 {
		p = o
		K = ap
		goto q
	}
	aq = j + o<<1
	if ap == 61 {
		goto ar
	}
	bB = 2
	bC = o + bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(aq+bB))))
	bD = 32767
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	p = bC
	K = dC&bD | (bz<<30&1073741824 | dD&bD<<15)
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	ar = f & 63
	if uint32(ar) < 61 {
		at = p
		L = ar
		goto r
	}
	as = j + p<<1
	if ar == 61 {
		goto as
	}
	bF = 2
	bG = p + bF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(as+bF))))
	bH = 32767
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	at = bG
	L = dF&bH | (f<<30&1073741824 | dG&bH<<15)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dH != 0 {
		au = at
		bK = K
		bL = L
		goto s
	}
c:
	aB = 1
t:
	if aB == 0 {
		goto o
	}
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	dS = Fn17191(m, l0, dO, dP, d - -64, dQ, dR)
	a = m.M
	c = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	aC = 0
	dV = *(*int32)(unsafe.Add(a, uint32(d+764)))
	if aC < dV {
		aa = aC
		goto f
	}
	aD = d + 38
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < b0 {
		goto au
	}
	aE = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(b0 == aE)|base.B2i32(b2 <= aE) == aE {
		goto av
	}
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(d3)
	S = b2
aw:
	if 0 < S {
		goto ax
	}
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r <= aF {
		goto u
	}
	b4 = 1
	C = aF + b4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = aF << (uint(b4) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(k+b5))))
	if uint32(T) <= 4095 {
		goto az
	}
	t = C
	h = T
aA:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d7)
	if uint32(h) <= 28671 {
		goto aB
	}
	cf = int32(uint32(h) >> 6)
	aO = cf & 63
	if uint32(aO) < 61 {
		u = t
		U = aO
		goto v
	}
	aP = k + t<<1
	if aO == 61 {
		goto aC
	}
	ch = 2
	ci = t + ch
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(aP+ch))))
	cj = 32767
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	u = ci
	U = ea&cj | (cf<<30&1073741824 | eb&cj<<15)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	aQ = h & 63
	if uint32(aQ) < 61 {
		aS = u
		V = aQ
		goto w
	}
	aR = k + u<<1
	if aQ == 61 {
		goto aD
	}
	cl = 2
	cm = u + cl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(aR+cl))))
	cn = 32767
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aS = cm
	V = ed&cn | (h<<30&1073741824 | ee&cn<<15)
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ef != 0 {
		aT = aS
		cq = U
		cr = V
		goto x
	}
d:
	a0 = 1
y:
	if a0 != 0 {
		goto at
	}
	goto o
ah:
	bh = bg + e
	bi = 0
	m.StepsLeft = c - 1
	di = Fn17183(m, l0, bh, bh, 1, bi, bi)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto g
	}
	goto ai
p:
	bZ = 0
	*(*uint16)(unsafe.Add(a, uint32(ae)+8)) = uint16(bZ)
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	aB = bZ
	goto t
e:
	aB = R
	goto t
aj:
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = do + dp
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dq != 0 {
		goto aE
	}
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + bl
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = dt
	goto al
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr + bl
	goto aF
ak:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bn)
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du + bn
	goto c
am:
	if I == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I - 1
	goto c
ao:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dw)
	bq = J + 1
	if l <= y {
		al = y
		n = bq
		am = J
		an = x
		goto z
	}
	ah = y
	ai = bq
	aj = bp + j + 2
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	br = base.B2i32(4095 < uint32(z))
	if 4095 < uint32(z) {
		al = ah
		n = ai
		am = z
		an = br
		goto z
	}
	bs = 1
	ak = ah + bs
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	bt = ai + z + bs
	if ak != l {
		ah = ak
		ai = bt
		aj = aj + 2
		goto aG
	}
	al = l
	n = bt
	am = z
	an = br
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if dm == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dx + n
	dy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy + n
	if an == 0 {
		goto p
	}
	bu = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	o = bu
	f = am
	goto ap
s:
	if l <= au {
		goto c
	}
	bM = 1
	A = au
	av = bK
	bN = bL
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j+A<<1))))
	if uint32(g) < 4096 {
		R = bM
		goto e
	}
	N = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if uint32(g) <= 28671 {
		goto aI
	}
	bQ = int32(uint32(g) >> 6)
	aw = bQ & 63
	if uint32(aw) < 61 {
		q = N
		ay = aw
		goto A
	}
	ax = j + N<<1
	if aw == 61 {
		goto aJ
	}
	bS = A + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(ax+2))))
	bT = 32767
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	q = bS
	ay = dJ&bT | (bQ<<30&1073741824 | dK&bT<<15)
A:
	O = ay + av
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	az = g & 63
	if uint32(az) < 61 {
		goto aK
	}
	aA = j + q<<1
	if az == 61 {
		goto aL
	}
	bV = 2
	bW = q + bV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aA+bV))))
	bX = 32767
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	B = bW
	P = dM&bX | (g<<30&1073741824 | dN&bX<<15)
	Q = O
h:
	bY = P + bN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	if B < l {
		A = B
		av = Q
		bN = bY
		goto aH
	}
	R = bM
	goto e
aM:
	bI = ao * by
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = ao * bv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	au = o
	bK = bJ
	bL = bI
	goto s
aq:
	bv = int32(uint32(f) >> 12)
	bw = 1
	bx = f & 511
	ao = bx + bw
	by = int32(uint32(f)>>9) & 7
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dA != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	if bx == 0 {
		R = bw
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	goto c
ar:
	bA = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	p = bA
	K = dB & 32767
	goto q
as:
	bE = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	at = bE
	L = dE & 32767
	goto r
aI:
	bO = g&511 + 1
	bP = av + bO*int32(uint32(g)>>12)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP
	B = N
	P = int32(uint32(g)>>9) & 7 * bO
	Q = bP
	goto h
aJ:
	bR = A + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	q = bR
	ay = dI & 32767
	goto A
aK:
	B = q
	P = az
	Q = O
	goto h
aL:
	bU = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	B = bU
	P = dL & 32767
	Q = O
	goto h
u:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(aD)+8)) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	a0 = cF
	goto y
f:
	a0 = aa
	goto y
au:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dW + dX
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dY != 0 {
		goto aN
	}
aO:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0 + b1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = d1
	goto aw
aN:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dZ + b1
	goto aO
av:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b3)
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2 + b3
	goto d
ax:
	if S == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S - 1
	goto d
az:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d4)
	b6 = T + 1
	if r <= C {
		aK = C
		s = b6
		aL = T
		aM = aC
		goto B
	}
	aG = C
	aH = b6
	aI = b5 + k + 2
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	b7 = base.B2i32(4095 < uint32(D))
	if 4095 < uint32(D) {
		aK = aG
		s = aH
		aL = D
		aM = b7
		goto B
	}
	b8 = 1
	aJ = aG + b8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	b9 = aH + D + b8
	if aJ != r {
		aG = aJ
		aH = b9
		aI = aI + 2
		goto aP
	}
	aK = r
	s = b9
	aL = D
	aM = b7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if dU == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d5 + s
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6 + s
	if aM == 0 {
		goto u
	}
	ca = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	t = ca
	h = aL
	goto aA
x:
	if r <= aT {
		goto d
	}
	cs = 1
	E = aT
	aU = cq
	ct = cr
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(k+E<<1))))
	if uint32(i) < 4096 {
		aa = cs
		goto f
	}
	W = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if uint32(i) <= 28671 {
		goto aR
	}
	cw = int32(uint32(i) >> 6)
	aV = cw & 63
	if uint32(aV) < 61 {
		v = W
		aX = aV
		goto C
	}
	aW = k + W<<1
	if aV == 61 {
		goto aS
	}
	cy = E + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aW+2))))
	cz = 32767
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	v = cy
	aX = eh&cz | (cw<<30&1073741824 | ei&cz<<15)
C:
	X = aX + aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	aY = i & 63
	if uint32(aY) < 61 {
		goto aT
	}
	aZ = k + v<<1
	if aY == 61 {
		goto aU
	}
	cB = 2
	cC = v + cB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+cB))))
	cD = 32767
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	F = cC
	Y = ek&cD | (i<<30&1073741824 | el&cD<<15)
	Z = X
i:
	cE = Y + ct
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
	if F < r {
		E = F
		aU = Z
		ct = cE
		goto aQ
	}
	aa = cs
	goto f
aV:
	co = aN * ce
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	cp = aN * cb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp
	aT = t
	cq = cp
	cr = co
	goto x
aB:
	cb = int32(uint32(h) >> 12)
	cc = 1
	cd = h & 511
	aN = cd + cc
	ce = int32(uint32(h)>>9) & 7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if d8 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	if cd == 0 {
		aa = cc
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	goto d
aC:
	cg = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	u = cg
	U = d9 & 32767
	goto v
aD:
	ck = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aS = ck
	V = ec & 32767
	goto w
aR:
	cu = i&511 + 1
	cv = aU + cu*int32(uint32(i)>>12)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	F = W
	Y = int32(uint32(i)>>9) & 7 * cu
	Z = cv
	goto i
aS:
	cx = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	v = cx
	aX = eg & 32767
	goto C
aT:
	F = v
	Y = aY
	Z = X
	goto i
aU:
	cA = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	F = cA
	Y = ej & 32767
	Z = X
	goto i
T:
	cJ = l0 + 6
	goto U
V:
	cK = 29
	goto W
X:
	m.StepsLeft = c - 1
	Fn17082(m, cL)
	a = m.M
	c = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto Y
Z:
	ew = cM&31 | a2<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ew)
	goto b
}
func Fn18407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, cP, c, cQ, cR, cS, D, h, i, at, X, au, E, bw, av, aw int32
	var F, bx, by, bz, bA, ax, ay, az, Y, aA, aB, d, bB, cT, aC, aD int32
	var aE, Z, cU, aF, cV, bC, aG, bD, aH, aa, cW, G, H, bE, aI, bF int32
	var aJ, ab, cX, I, J, bG, aK, bH, aL, ac, cY, v, j, ad, bI, K int32
	var aM, e, f, w, bJ, bK, bL, x, bM, cZ, c0, bN, ae, L, aN, y int32
	var bO, c1, N, aO, bP, bQ, bR, z, bS, c2, c3, bT, af, O, aP, aQ int32
	var aR, bU, aS, aT, aU, aV, aW, aX, bV, ag, aY, aZ, bW, bX, bY, a0 int32
	var a1, bZ, b0, b1, a2, a3, a4, ah, a5, A, k, l, n, o, p, q int32
	var r, c4, b2, b3, b4, a6, b5, ai, c5, a7, c6, b6, b7, b8, aj, a8 int32
	var a9, b9, ca, ba, bb, cb, cc, cd, ak, bc, ce, c7, cf, bd, be, cg int32
	var ch, bf, ci, cj, ck, al, bg, am, cl, bh, cm, bi, cn, c8, co, c9 int32
	var bj, da, db, cp, B, cq, dc, cr, dd, P, cs, de, bk, bl, df, ct int32
	var bm, cu, bn, an, dg, Q, R, cv, bo, cw, bp, ao, dh, S, T, cx int32
	var bq, cy, br, ap, di, s, C, cz, g, cA, bs, U, cB, cC, cD, t int32
	var dj, cE, dk, dl, cF, aq, V, cG, cH, cI, dm, dn, bt, ar, cJ, cK int32
	var do, cL, cM, bu, cN, bv, u, dp, cO, W int32
	as = 0
	cP = m.G0
	c = cP - 368
	m.G0 = c
	cQ = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	cR = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	cS = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+2)))
	D = as
	h = c + 288
	i = c + 208
	at = as
	X = as
	au = cQ + (l0 + cR + cS<<16)
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if 12 <= uint32(at&65535) {
		goto w
	}
	if 191 < uint32(E) {
		goto x
	}
	av = int32(uint32(E&240) >> 4)
y:
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(av)
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(D)
	aw = D + av
	F = E & 15
	if 11 < uint32(F) {
		goto z
	}
	*(*uint16)(unsafe.Add(b, uint32(i)+2)) = uint16(F)
	*(*uint16)(unsafe.Add(b, uint32(h)+2)) = uint16(aw)
	by = 4
	ax = aw + F
	ay = i + by
	az = F
	Y = X + 2
	aA = h + by
i:
	aB = au + 1
	if uint32(Y&65535) < 32 {
		D = ax
		h = aA
		i = ay
		at = az
		X = Y
		au = aB
		goto v
	}
	if l4 != 0 {
		goto A
	}
	if l3 < l2 {
		W = 1
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l5)))
	cq = l0 + 18
	dc = *(*int32)(unsafe.Add(b, uint32(l0)))
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	dd = base.B2i32(l6 == 2)
	P = l2
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = P << 1 & 62
	de = int32(*(*uint16)(unsafe.Add(b, uint32(cs+(c+288)))))
	bk = aB + de
	bl = int32(*(*uint16)(unsafe.Add(b, uint32(c+208+cs))))
	if l6&-3 == 0 {
		s = bl
		C = bk
		goto e
	}
	if 60 <= uint32(cr) {
		goto C
	}
D:
	if bl&65535 == 0 {
		goto E
	}
	ct = bl
	bm = bk
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = 1
	bn = bm + cu
	an = ct - cu
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if dg == 59 {
		Q = an
		R = bn
		goto j
	}
	if an&65535 != 0 {
		ct = an
		bm = bn
		goto F
	}
	Q = an
	R = bn
j:
	if l6 < 2 {
		s = Q
		C = R
		goto e
	}
	if Q&65535 == 0 {
		goto G
	}
	cv = Q
	bo = R
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = 1
	bp = bo + cw
	ao = cv - cw
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if dh == 59 {
		S = ao
		T = bp
		goto k
	}
	if ao&65535 != 0 {
		cv = ao
		bo = bp
		goto H
	}
	S = ao
	T = bp
k:
	if l6 == 2 {
		s = S
		C = T
		goto e
	}
	if S&65535 == 0 {
		goto I
	}
	cx = S
	bq = T
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = 1
	br = bq + cy
	ap = cx - cy
	di = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if di == 59 {
		s = ap
		C = br
		goto e
	}
	if ap&65535 != 0 {
		cx = ap
		bq = br
		goto J
	}
	s = ap
	C = br
e:
	if s&65535 == 0 {
		u = B
		goto a
	}
	cz = s
	g = B
	cA = C
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = cz
	U = cA
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = 1
	cC = U + cB
	cD = bs - cB
	t = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if uint32(cr) <= uint32(t) {
		goto M
	}
	cE = int32(*(*uint16)(unsafe.Add(b, uint32(cq+t<<1))))
	if cE == 65534 {
		goto N
	}
	aq = cC
	V = cD
	cG = cE
O:
	cH = 65535
	cI = cG & cH
	if cI != cH {
		goto P
	}
	if t != 59 {
		goto Q
	}
	if dd&base.B2i32(g == B) == 0 {
		u = g
		goto a
	}
	dn = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if dn != 65535 {
		goto R
	}
	if V&65535 != 0 {
		bs = V
		U = aq
		goto L
	}
	u = B
a:
	dp = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if dp != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5)+4)) = P
	W = 0
f:
	m.G0 = c + 368
	m.StepsLeft = a
	return W
x:
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(D)
	bz = E&63 + 12
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bz)
	bA = 2
	ax = D + bz
	ay = i + bA
	az = 0
	Y = X + 1
	aA = h + bA
	goto i
w:
	bw = 4
	av = at<<(uint(bw)%32)&48 | int32(uint32(E&240)>>(uint(bw)%32)) + 12
	goto y
z:
	bx = 2
	ax = aw
	ay = i + bx
	az = F
	Y = X + 1
	aA = h + bx
	goto i
A:
	if l2 <= l3 {
		goto S
	}
T:
	W = 1
	goto f
U:
	W = 0
	goto f
S:
	d = l2
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = d << 1 & 62
	cT = int32(*(*uint16)(unsafe.Add(b, uint32(bB+(c+288)))))
	aC = aB + cT
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(c+208+bB))))
	aE = 200
	Z = 0
	cU = *(*int32)(unsafe.Add(b, uint32(l0)))
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if l6&-3 == Z {
		v = aC
		j = aD
		goto b
	}
	if uint32(aF) < 60 {
		goto l
	}
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if cV == 65535 {
		goto l
	}
	p = c
	q = aE
	r = Z
c:
	if q&65535 != 0 {
		goto W
	}
X:
	b2 = r & 65535
	if base.B2i32(l6 != 2)|b2 == 0 {
		goto Y
	}
	bj = b2
Z:
	if bj != 0 {
		goto aa
	}
ab:
	cp = d + 1
	if l3+1 != cp {
		d = cp
		goto V
	}
	goto T
b:
	if j&65535 == 0 {
		p = c
		q = aE
		r = Z
		goto c
	}
	ad = l0 + 18
	bI = l0 + cU
	K = v
	aM = j
	e = c
	f = aE
	w = Z
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = 1
	bK = K + bJ
	bL = aM - bJ
	x = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if uint32(aF) <= uint32(x) {
		goto ad
	}
	bM = int32(*(*uint16)(unsafe.Add(b, uint32(ad+x<<1))))
	if bM == 65534 {
		goto ae
	}
	ae = bK
	L = bL
	aN = bM
af:
	if aN != 65535 {
		goto ag
	}
	if x != 59 {
		goto ah
	}
	if w&65535|base.B2i32(l6 != 2) != 0 {
		p = e
		q = f
		r = w
		goto c
	}
	y = 0
	bO = 65535
	c1 = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if base.B2i32(L&bO == y)|base.B2i32(c1 != bO) != 0 {
		p = e
		q = f
		r = y
		goto c
	}
	N = ae
	aO = L
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = 1
	bQ = N + bP
	bR = aO - bP
	z = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if uint32(aF) <= uint32(z) {
		a2 = bQ
		a3 = bR
		a4 = z
		ah = y
		goto m
	}
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(ad+z<<1))))
	if bS == 65534 {
		goto aj
	}
	af = bQ
	O = bR
	aP = bS
ak:
	if aP != 65535 {
		aU = af
		aV = O
		aW = y
		aX = aP
		goto n
	}
	if z != 59 {
		aQ = af
		aR = O
		bU = z
		aS = y
		goto o
	}
	if O&65535 != 0 {
		N = af
		aO = O
		goto ai
	}
	p = e
	q = f
	r = y
	goto c
l:
	if aD == 0 {
		goto al
	}
	bC = aD
	aG = aC
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = 1
	aH = aG + bD
	aa = bC - bD
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if cW == 59 {
		G = aH
		H = aa
		goto p
	}
	if aa&65535 != 0 {
		bC = aa
		aG = aH
		goto am
	}
	G = aH
	H = aa
p:
	if l6 < 2 {
		v = G
		j = H
		goto b
	}
	if H&65535 == 0 {
		goto an
	}
	bE = H
	aI = G
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = 1
	aJ = aI + bF
	ab = bE - bF
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if cX == 59 {
		I = aJ
		J = ab
		goto q
	}
	if ab&65535 != 0 {
		bE = ab
		aI = aJ
		goto ao
	}
	I = aJ
	J = ab
q:
	if l6 == 2 {
		v = I
		j = J
		goto b
	}
	if J&65535 == 0 {
		goto ap
	}
	bG = J
	aK = I
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 1
	aL = aK + bH
	ac = bG - bH
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if cY == 59 {
		v = aL
		j = ac
		goto b
	}
	if ac&65535 != 0 {
		bG = ac
		aK = aL
		goto aq
	}
	v = aL
	j = ac
	goto b
al:
	G = aC
	H = 0
	goto p
an:
	I = G
	J = 0
	goto q
ap:
	v = I
	j = 0
	goto b
ar:
	p = l
	q = n
	r = o
	goto c
d:
	if k&65535 != 0 {
		K = A
		aM = k
		e = l
		f = n
		w = o
		goto ac
	}
	goto ar
m:
	if a4 == 59 {
		p = e
		q = f
		r = ah
		goto c
	}
	if f&65535 == 0 {
		goto as
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(a4)
	a5 = 1
	A = a2
	k = a3
	l = e + a5
	n = f - a5
	o = ah + a5
	goto d
ad:
	a2 = bK
	a3 = bL
	a4 = x
	ah = w
	goto m
ae:
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(K)+1)))
	c0 = int32(*(*uint16)(unsafe.Add(b, uint32(ad+x<<9+cZ<<1))))
	bN = 2
	ae = K + bN
	L = aM - bN
	aN = c0
	goto af
n:
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aX+bI))))
	if bV == 0 {
		A = aU
		k = aV
		l = e
		n = f
		o = aW
		goto d
	}
	ag = e
	aY = f
	aZ = aX + (bI + 1)
	bW = bV
	bX = aW
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY&65535 != 0 {
		goto au
	}
	a0 = ag
	a1 = 0
av:
	bZ = 1
	b0 = bX + bZ
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if b1 != 0 {
		ag = a0
		aY = a1
		aZ = aZ + bZ
		bW = b1
		bX = b0
		goto at
	}
	A = aU
	k = aV
	l = a0
	n = a1
	o = b0
	goto d
ag:
	aU = ae
	aV = L
	aW = w
	aX = aN
	goto n
o:
	if f&65535 == 0 {
		goto aw
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(bU)
	aT = 1
	A = aQ
	k = aR
	l = e + aT
	n = f - aT
	o = aS + aT
	goto d
ah:
	aQ = ae
	aR = L
	bU = x
	aS = w
	goto o
aj:
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(N)+1)))
	c3 = int32(*(*uint16)(unsafe.Add(b, uint32(ad+z<<9+c2<<1))))
	bT = 2
	af = N + bT
	O = aO - bT
	aP = c3
	goto ak
aw:
	A = aQ
	k = aR
	l = e
	n = 0
	o = aS + 1
	goto d
au:
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(bW)
	bY = 1
	a0 = ag + bY
	a1 = aY - bY
	goto av
as:
	A = a2
	k = a3
	l = e
	n = 0
	o = ah + 1
	goto d
W:
	c4 = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(c4)
	goto X
Y:
	if d < 64976 {
		goto r
	}
	b3 = 30
	if uint32(d) < 65008 {
		ai = b3
		goto h
	}
	if 1114111 < uint32(d) {
		goto r
	}
	b4 = 65534
	if d&b4 == b4 {
		ai = b3
		goto h
	}
r:
	m.StepsLeft = a - 1
	a6 = Fn18213(m, d)
	b = m.M
	a = m.StepsLeft
	if a6 == 18 {
		goto ax
	}
	if 32 < uint32(a6) {
		a7 = 8571837
		goto ay
	}
	ai = a6
h:
	c5 = *(*int32)(unsafe.Add(b, uint32(ai<<2)+uint32(_consts[95])))
	a7 = c5
ay:
	c6 = 60
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(c6)
	b6 = c + 1
	b7 = 199
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if b8 != 0 {
		goto az
	}
	ak = b6
	bc = b7
	ce = 3
aA:
	if bc&65535 != 0 {
		goto aB
	}
	bd = ak
	be = 0
aC:
	if d != 0 {
		goto aD
	}
	al = 4
aE:
	if be&65535 == 0 {
		goto s
	}
	bg = d
	am = al
	cl = be
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = bg & 15
	if uint32(bh) < 10 {
		goto aG
	}
	cm = bh + 55
aH:
	*(*uint8)(unsafe.Add(b, uint32(am+(bd-1)))) = uint8(cm)
	bi = cl - 1
	cn = bg >> 4
	if base.B2i32(cn == 0)&base.B2i32(am < 2) != 0 {
		goto aI
	}
	if bi&65535 != 0 {
		bg = cn
		am = am - 1
		cl = bi
		goto aF
	}
aI:
	if bi&65535 == 0 {
		goto s
	}
	c8 = 62
	*(*uint8)(unsafe.Add(b, uint32(bd+al))) = uint8(c8)
s:
	co = (al + ce) & 65535
	c9 = 0
	*(*uint8)(unsafe.Add(b, uint32(c+co))) = uint8(c9)
	bj = co
	goto Z
ax:
	if d&-1024 == 55296 {
		goto aJ
	}
	b5 = 32
aK:
	ai = b5
	goto h
aJ:
	b5 = 31
	goto aK
az:
	aj = b6
	a8 = b7
	a9 = 1
	b9 = b8
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8&65535 != 0 {
		goto aM
	}
	ba = aj
	bb = 0
aN:
	cb = 1
	cc = a9 + cb
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(a7+cc&65535-cb))))
	if cd != 0 {
		aj = ba
		a8 = bb
		a9 = cc
		b9 = cd
		goto aL
	}
	ak = ba
	bc = bb
	ce = a9 + 3
	goto aA
aM:
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(b9)
	ca = 1
	ba = aj + ca
	bb = a8 - ca
	goto aN
aB:
	c7 = 45
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(c7)
	cf = 1
	bd = ak + cf
	be = bc - cf
	goto aC
aD:
	cg = 0
	ch = d
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = cg + 1
	ci = ch >> 4
	if ci != 0 {
		cg = bf
		ch = ci
		goto aO
	}
	cj = 4
	if uint32(bf) <= uint32(cj) {
		goto aP
	}
	ck = bf
aQ:
	al = ck
	goto aE
aP:
	ck = cj
	goto aQ
aG:
	cm = bh | 48
	goto aH
aa:
	m.StepsLeft = a - 1
	da = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l5, d, l6, c, bj)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto aR
	}
	if da == 0 {
		goto U
	}
	goto ab
aR:
	m.StepsLeft = a
	return 0
aS:
	W = cO
	goto f
g:
	cO = 1
	if l3 != P {
		P = P + cO
		goto B
	}
	goto aS
C:
	df = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+136)))
	if df != 65535 {
		u = B
		goto a
	}
	goto D
E:
	Q = 0
	R = bk
	goto j
G:
	S = 0
	T = R
	goto k
I:
	s = 0
	C = T
	goto e
aT:
	u = bu
	goto a
t:
	if bv&65535 != 0 {
		cz = bv
		g = bu
		cA = cN
		goto K
	}
	goto aT
u:
	bu = g + 1
	cN = cL
	bv = cM
	goto t
P:
	bt = cI + (l0 + dc)
	ar = g
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if cJ == 0 {
		bu = ar
		cN = aq
		bv = V
		goto t
	}
	cK = 1
	do = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if do == cJ {
		bt = bt + cK
		ar = ar + cK
		goto aU
	}
	goto g
M:
	if t == 59 {
		u = g
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t != dj {
		goto g
	}
	cL = cC
	cM = cD
	goto u
N:
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	dl = int32(*(*uint16)(unsafe.Add(b, uint32(cq+t<<9+dk<<1))))
	cF = 2
	aq = U + cF
	V = bs - cF
	cG = dl
	goto O
Q:
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t == dm {
		cL = aq
		cM = V
		goto u
	}
	goto g
R:
	u = B
	goto a
}
func Fn19234(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var av, B, aw, ax, C, ac, be, ad, bf, v, bg, S, w, j, T, q int32
	var x, ae, y, af, ay, az, ag, D, z, E, F, aA, r, aB, aC, aD int32
	var ah, ai, aE, aF, aG, aH, aI, aJ, aj, U, V, ak, aK, al, aL, aM int32
	var aN, f, b, h, A, c, d, g, s, G, W, aO, i, aP, aQ, aR int32
	var bh, aS, aT, aU, aV, aW, bi, aX, aY, aZ, bj, a0, a1, bk, a2, X int32
	var am, a3, a4, an, a5, bl, a6, t, k, l, n, o, p, a7, a8, a9 int32
	var ba, bb, H, I, J, K, L, N, O, P, u, Y, Q, Z, R, aa int32
	var ab, bm, bn, bc, bd, ao, ap, aq, ar, as, at, au int32
	av = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+36)))
	if aw != 0 {
		goto i
	}
	ax = av
j:
	C = B + 37
	ac = *(*int32)(unsafe.Add(a, uint32(B)+44))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = ax
	w = be
	j = bg
	T = aw
	q = bf
	x = ac
	ae = base.B2i32(ac&16777216 == 0)
	y = int32(uint32(ac) >> 16)
	af = av
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if ae == 0 {
		goto k
	}
	if uint32(v) <= uint32(j) {
		goto l
	}
	aN = 0
	f = S
	b = w
	h = j
	A = T
	c = q
	d = x
	g = y
	s = af
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(ad) <= uint32(c) {
		goto n
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(C+A&255))) = uint8(G)
	W = A + 1
	if 125 < uint32(G) {
		goto o
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[96]))))
	i = base.I32_extend8_s(aO)
	aP = 253
	if aO&aP != aP {
		goto p
	}
	aQ = i
q:
	aR = 255
	if g&aR == aR {
		goto r
	}
	aS = 16777216
	aT = 12
	if d&65535 != 0 {
		goto s
	}
	aU = 0
	if aQ&255 == 253 {
		goto t
	}
	ap = b
	aq = h
	ar = c
	as = aU
	at = s
	au = g
e:
	S = at
	w = ap
	j = aq
	T = A
	q = ar
	x = as
	ae = 0
	y = au
	af = s
	goto d
i:
	ax = -1
	goto j
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bm {
		ao = u
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bn == 0 {
		ao = u
		goto f
	}
	if R&65535 != 0 {
		goto u
	}
	bc = 0
v:
	if Q == v {
		goto w
	}
	bd = u
x:
	ao = bd
f:
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = R&65535 | (aa&255<<16 | ab)
	m.StepsLeft = e
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	u = H
	Y = I
	Q = J
	Z = K
	R = L
	aa = N
	ab = O
	goto c
k:
	ay = v - j
	az = (ad - q) >> 1
	if ay < az {
		goto y
	}
	ag = az
z:
	if 0 < ag {
		goto A
	}
	aH = w
	aI = j
	aJ = q
B:
	aj = aH
	U = aI
	V = aJ
	ak = 0
C:
	aK = 16777216
	if base.B2i32(uint32(V) < uint32(ad))|base.B2i32(uint32(v) <= uint32(U)) != 0 {
		u = ak
		Y = aj
		Q = U
		Z = V
		R = x
		aa = y
		ab = aK
		goto c
	}
	H = ak
	I = aj
	J = U
	K = V
	L = x
	N = y
	O = aK
	P = 15
	goto b
D:
	al = 1
	aL = 0
	aM = D + al
	S = aM
	w = z
	j = E + al
	T = aL
	q = F
	x = aL
	ae = al
	y = 255
	af = aM
	goto d
y:
	ag = ay
	goto z
A:
	D = S
	z = w
	E = j
	F = q
	aA = ag + 1
E:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(r != 92)&base.B2i32(uint32((r-32)&255) < 94) == 0 {
		goto F
	}
	if r == 43 {
		goto D
	}
G:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(r)
	if z != 0 {
		goto H
	}
	aD = D
	ah = 0
I:
	ai = 1
	aE = E + ai
	aF = F + 2
	aG = aA - ai
	if ai < aG {
		D = aD
		z = ah
		E = aE
		F = aF
		aA = aG
		goto E
	}
	aH = ah
	aI = aE
	aJ = aF
	goto B
F:
	if int32(1)<<(uint(r)%32)&9728 != 0 {
		goto J
	}
	aB = 0
K:
	if aB != 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aC = 1
	aj = z
	U = E + aC
	V = F
	ak = aC
	goto C
J:
	aB = base.B2i32(uint32(r) <= 13)
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(z))) = D
	aD = D + 1
	ah = z + 4
	goto I
l:
	u = T
	Y = w
	Q = j
	Z = q
	R = x
	aa = y
	ab = 0
	goto c
g:
	H = W
	I = b
	J = a8
	K = c
	L = a9
	N = g
	O = ba
	P = bb
	goto b
t:
	a8 = h + 1
	a9 = aU
	ba = aS
	bb = aT
	goto g
L:
	u = p
	Y = k
	Q = v
	Z = l
	R = n
	aa = o
	ab = aN
	goto c
n:
	H = A
	I = b
	J = h
	K = c
	L = d
	N = g
	O = aN
	P = 15
	goto b
p:
	if 0 <= i {
		goto M
	}
	a3 = 1
	a4 = s + a3
	an = h + a3
	a5 = 255
	if g&a5 == a5 {
		goto N
	}
	if d&65535 == 0 {
		goto O
	}
	a8 = an
	a9 = d
	ba = 16777216
	bb = 12
	goto g
o:
	aQ = 253
	goto q
r:
	bh = 43
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bh)
	H = 1
	I = b
	J = h
	K = c
	L = d
	N = 255
	O = 16777216
	P = 12
	goto b
s:
	H = A
	I = b
	J = h
	K = c
	L = d
	N = g
	O = aS
	P = aT
	goto b
a:
	a7 = h + 1
	if a7 != v {
		f = t
		b = k
		h = a7
		A = p
		c = l
		d = n
		g = o
		s = aV
		goto m
	}
	goto L
h:
	t = f
	k = b
	l = c
	n = i
	o = 1
	p = W
	goto a
M:
	aV = s + 1
	aW = g & 255
	switch aW {
	case 0:
		goto h
	case 1, 3, 4, 6:
		goto P
	case 2:
		goto Q
	case 5:
		goto R
	case 7:
		goto S
	default:
	}
	if aW == 255 {
		goto h
	}
	t = f
	k = b
	l = c
	n = d
	o = g
	p = W
	goto a
S:
	bk = d<<6 | i
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	a2 = c + 2
	if b == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	am = 0
	t = aV
	k = b + 4
	l = a2
	n = am
	o = am
	p = am
	goto a
R:
	bj = d<<2 | int32(uint32(i)>>4)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bj)
	if b != 0 {
		goto U
	}
	a0 = f
	a1 = 0
V:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(G)
	t = a0
	k = a1
	l = c + 2
	n = i & 15
	o = 6
	p = 1
	goto a
Q:
	bi = d<<4 | int32(uint32(i)>>2)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bi)
	if b != 0 {
		goto W
	}
	aX = f
	aY = 0
X:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(G)
	aZ = 3
	t = aX
	k = aY
	l = c + 2
	n = i & aZ
	o = aZ
	p = 1
	goto a
P:
	t = f
	k = b
	l = c
	n = d&65535<<6 | i
	o = g + 1
	p = W
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = s
	aY = b + 4
	goto X
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	a0 = s
	a1 = b + 4
	goto V
T:
	X = 0
	t = f
	k = X
	l = a2
	n = X
	o = X
	p = X
	goto a
N:
	bl = 43
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bl)
	if b != 0 {
		goto Y
	}
	a6 = 0
Z:
	ap = a6
	aq = an
	ar = c + 2
	as = d
	at = a4
	au = 255
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f - 1
	a6 = b + 4
	goto Z
O:
	ap = b
	aq = an
	ar = c
	as = 0
	at = a4
	au = g
	goto e
u:
	bc = u
	goto v
w:
	bd = bc
	goto x
}
func Fn21717(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, di, e, bE, dj, bF, dk, aC, dl, dm, bG, bH, dn, bI, bJ, bK int32
	var bL, do, bM, dp, f, am, dq, Z, an, dr, ds, dt, du, bN, dv, bO int32
	var bP, aD, C, bQ, aa, D, bR, bS, dw, aE, aF, dx, bT, aG, U, ao int32
	var aH, bU, aI, dy, bV, dz, aJ, aK, u, E, F, bW, bX, ap, dA, aq int32
	var bY, dB, dC, dD, V, bZ, b0, b1, b2, ar, as, aL, aM, v, G, b3 int32
	var b4, dE, aN, aO, dF, b5, aP, b6, ab, ac, H, b7, aQ, dG, b8, dH int32
	var aR, b9, g, k, l, w, ca, I, cb, cc, dI, aS, aT, dJ, cd, aU int32
	var ce, ad, ae, J, cf, aV, dK, cg, dL, aW, ch, h, n, o, ci, cj int32
	var ck, cl, aX, cm, cn, aY, aZ, a0, at, co, a1, a2, a3, a4, dM, cp int32
	var cq, cr, dN, dO, a5, cs, dP, dQ, a6, a7, ct, K, c, dR, dS, dT int32
	var dU, dV, dW, dX, dY, cu, x, dZ, cv, cw, d0, d1, a8, a9, W, d2 int32
	var af, ag, d3, d4, d5, d6, cx, d7, cy, cz, ba, L, cA, ah, N, cB int32
	var cC, d8, bb, bc, d9, cD, bd, X, au, be, cE, bf, ea, cF, eb, bg int32
	var bh, y, O, P, cG, cH, av, ec, aw, cI, cJ, ed, ee, Y, cK, cL int32
	var cM, cN, ax, ay, bi, bj, z, Q, cO, cP, ef, bk, bl, eg, cQ, bm int32
	var cR, ai, aj, R, cS, bn, eh, cT, ei, bo, cU, i, p, q, A, cV int32
	var S, cW, cX, ej, bp, bq, ek, cY, br, cZ, ak, al, T, c0, bs, el int32
	var c1, em, bt, c2, j, r, s, c3, c4, c5, c6, bu, c7, c8, bv, bw int32
	var bx, az, c9, by, bz, bA, aA, en, da, db, dc, eo, ep, bB, dd, eq int32
	var de, er, bC, bD, df, dg, es, t, d, et, eu, ev, ew, ex, ey, ez int32
	var eA, dh, B, eB, eC, eD, eE int32
	aB = 0
	di = m.G0
	e = di - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aB
	bE = 1
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dj != bE {
		goto Y
	}
	aC = l0 + 48
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dl == 6 {
		goto Z
	}
	bG = 1
	m.StepsLeft = b - 1
	bH = Fn710(m, aC, bG)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bH != 0 {
		bM = bH
		goto q
	}
	bI = aC
	bJ = 9
	bK = bG
	bL = 4
aa:
	m.StepsLeft = b - 1
	Fn693(m, bJ, bK, 0, bL, bI)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
l:
	m.G0 = e + 32
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn18197(m, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f = bM + 16
	am = 0
	dq = m.G0
	Z = dq + -64
	m.G0 = Z
	an = e + 28
	m.StepsLeft = b - 1
	dr = Fn19076(m, an)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		K = am
		goto i
	}
	if f == 0 {
		goto ab
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dt == 0 {
		K = am
		goto i
	}
	du = *(*int32)(unsafe.Add(a, _consts[97]))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if bN != 0 {
		goto ac
	}
	aq = f
ad:
	bY = *(*int32)(unsafe.Add(a, _consts[98]))
	dB = *(*int32)(unsafe.Add(a, _consts[99]))
	dC = *(*int32)(unsafe.Add(a, _consts[100]))
	dD = *(*int32)(unsafe.Add(a, _consts[101]))
	V = int32(uint32(bY) >> 1)
	bZ = bY
	b0 = am
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(dC+V<<1))))
	if bN == 0 {
		goto af
	}
	cl = dD + b1<<1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if base.B2i32(aX == 0)|base.B2i32(aX != cm) != 0 {
		a1 = aX
		a2 = cm
		goto r
	}
	cn = 1
	aY = aq + cn
	aZ = cl + cn
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if at == 0 {
		a1 = at
		a2 = a0
		goto r
	}
	co = 1
	if at == a0 {
		aY = aY + co
		aZ = aZ + co
		goto ag
	}
	a1 = at
	a2 = a0
r:
	a3 = a1 - a2
ah:
	if a3 < 0 {
		a6 = V
		a7 = b0
		goto s
	}
	if a3 != 0 {
		a6 = bZ
		a7 = V
		goto s
	}
	a4 = 0
	dM = *(*int32)(unsafe.Add(a, _consts[102]))
	cp = int32(*(*int16)(unsafe.Add(a, uint32(dM+V<<1))))
	if cp < a4 {
		goto ai
	}
aj:
	cq = *(*int32)(unsafe.Add(a, _consts[103]))
	cr = cp & 4095
	if uint32(cq) <= uint32(cr) {
		K = a4
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, _consts[104]))
	dO = *(*int32)(unsafe.Add(a, _consts[105]))
	a5 = 1
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(dN+(dO-a5)*cq<<(uint(a5)%32)+cr<<(uint(a5)%32)))))
	if cs == 0 {
		K = a4
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, _consts[106]))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP+cs<<1))))
	K = dQ
i:
	m.G0 = Z - -64
	c = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 < c {
		goto ak
	}
	cv = K & 65535
	m.StepsLeft = b - 1
	cw = Fn4563(m, cv)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cw
	m.StepsLeft = b - 1
	Fn4569(m, cw)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	a8 = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 & 65535
	if uint32(cv) <= uint32(a9) {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	d2 = m.G0
	af = d2 + -64
	m.G0 = af
	ag = e + 28
	m.StepsLeft = b - 1
	d3 = Fn19076(m, ag)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		t = W
		goto f
	}
	if f == 0 {
		goto am
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d5 == 0 {
		t = W
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[97]))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if cx != 0 {
		goto an
	}
	aw = f
ao:
	cI = *(*int32)(unsafe.Add(a, _consts[98]))
	cJ = *(*int32)(unsafe.Add(a, _consts[99]))
	ed = *(*int32)(unsafe.Add(a, _consts[100]))
	ee = *(*int32)(unsafe.Add(a, _consts[101]))
	Y = int32(uint32(cI) >> 1)
	cK = cI
	cL = W
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(ed+Y<<1))))
	if cx == 0 {
		goto aq
	}
	c6 = ee + cM<<1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if base.B2i32(bu == 0)|base.B2i32(bu != c7) != 0 {
		by = bu
		bz = c7
		goto t
	}
	c8 = 1
	bv = aw + c8
	bw = c6 + c8
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if az == 0 {
		by = az
		bz = bx
		goto t
	}
	c9 = 1
	if az == bx {
		bv = bv + c9
		bw = bw + c9
		goto ar
	}
	by = az
	bz = bx
t:
	bA = by - bz
as:
	if bA < 0 {
		bC = Y
		bD = cL
		goto u
	}
	if bA != 0 {
		bC = cK
		bD = Y
		goto u
	}
	aA = 0
	en = *(*int32)(unsafe.Add(a, _consts[102]))
	da = int32(*(*int16)(unsafe.Add(a, uint32(en+Y<<1))))
	if da < aA {
		goto at
	}
au:
	db = *(*int32)(unsafe.Add(a, _consts[103]))
	dc = da & 4095
	if uint32(db) <= uint32(dc) {
		t = aA
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, _consts[104]))
	ep = *(*int32)(unsafe.Add(a, _consts[105]))
	bB = 1
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(eo+(ep-bB)*db<<(uint(bB)%32)+dc<<(uint(bB)%32)))))
	if dd == 0 {
		t = aA
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, _consts[106]))
	de = eq + dd<<1
	er = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	if uint32(a9) < uint32(er) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 8
	t = aA
f:
	m.G0 = af - -64
	d = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 < d {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn758(m, l1, t)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	a8 = a8 + 1
	goto al
Y:
	bF = 1
	m.StepsLeft = b - 1
	Fn692(m, bF, bF)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk == 0 {
		bI = aB
		bJ = bE
		bK = aB
		bL = 0
		goto aa
	}
a:
	m.StepsLeft = b
	return
Z:
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	bM = dm
	goto q
ab:
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	K = am
	goto i
v:
	K = 0
	goto i
ac:
	m.StepsLeft = b - 1
	dv = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	if 60 <= uint32(dv) {
		goto ax
	}
	bO = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bP == bO {
		ap = Z
		goto m
	}
	aD = f
	C = bP
	bQ = bO
	aa = Z
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = aD + 1
	if base.I32_extend8_s(C) < 0 {
		goto w
	}
	bR = 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(C&255)+uint32(_consts[107]))))
	switch bS {
	case 0:
		goto w
	case 1:
		goto az
	case 2:
		u = D
		E = C
		F = bR
		goto j
	default:
	}
	u = D
	E = bS
	F = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(E)
	bW = aa + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bX != 0 {
		aD = u
		C = bX
		bQ = F
		aa = bW
		goto ay
	}
	ap = bW
m:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(dA)
	aq = Z
	goto ad
ax:
	*(*int32)(unsafe.Add(a, uint32(an))) = 15
	goto v
n:
	u = U
	E = ao
	F = aK
	goto j
aA:
	aK = 1
	goto n
x:
	if aG&255 == 0 {
		ap = aa
		goto m
	}
	U = aD + 2
	ao = aG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(ao) < 0 {
		goto y
	}
	aH = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ao&255)+uint32(_consts[107]))))
	switch bU {
	case 0:
		goto y
	case 1:
		goto aC
	case 2:
		goto aA
	default:
		u = U
		E = bU
		F = aH
		goto j
	}
az:
	if bQ&255 != 0 {
		u = D
		E = C
		F = bR
		goto j
	}
	aE = 0
	aF = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if aF < aE {
		u = D
		E = C
		F = aE
		goto j
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[107]))))
	bT = 1
	if uint32(bT) < uint32((dx-bT)&255) {
		u = D
		E = C
		F = aE
		goto j
	}
	aG = aF
	goto x
w:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = dw
	goto x
aD:
	ap = aa
	goto m
z:
	if aJ&255 != 0 {
		U = U + 1
		ao = aJ
		goto aB
	}
	goto aD
y:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aJ = dz
	goto z
aC:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if aI < 0 {
		aK = aH
		goto n
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[107]))))
	bV = 1
	if uint32((dy-bV)&255) <= uint32(bV) {
		aJ = aI
		goto z
	}
	aK = aH
	goto n
af:
	b2 = 0
	ar = aq
	as = dB + b1<<1
	aL = b2
	aM = b2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ar + 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if G == 0 {
		goto aF
	}
	if G < 0 {
		goto A
	}
	b3 = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[107]))))
	switch b4 {
	case 0:
		goto A
	case 1:
		goto aG
	case 2:
		g = G
		k = v
		l = b3
		goto b
	default:
	}
	g = b4
	k = v
	l = 0
b:
	w = as + 1
	ca = 0
	I = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if I == ca {
		goto aH
	}
	if I < 0 {
		goto B
	}
	cb = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[107]))))
	switch cc {
	case 0:
		goto B
	case 1:
		goto aI
	case 2:
		h = I
		n = w
		o = cb
		goto c
	default:
	}
	h = cc
	n = w
	o = 0
c:
	if (h|g)&255 != 0 {
		goto aJ
	}
	ck = ca
aK:
	a3 = ck
	goto ah
aF:
	g = 0
	k = v
	l = aL
	goto b
C:
	g = ac
	k = H
	l = ab
	goto b
aL:
	g = ac
	k = H
	l = 1
	goto b
D:
	b6 = ar + 2
	ab = 0
	if aP&255 == ab {
		goto aM
	}
	ac = aP
	H = b6
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(ac) < 0 {
		goto E
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac&255)+uint32(_consts[107]))))
	switch b7 {
	case 0:
		goto E
	case 1:
		goto aO
	case 2:
		goto aL
	default:
		g = b7
		k = H
		l = ab
		goto b
	}
aG:
	if aL&255 != 0 {
		g = G
		k = v
		l = b3
		goto b
	}
	aN = 0
	aO = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aO < aN {
		g = G
		k = v
		l = aN
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[107]))))
	b5 = 1
	if uint32(b5) < uint32((dF-b5)&255) {
		g = G
		k = v
		l = aN
		goto b
	}
	aP = aO
	goto D
A:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aP = dE
	goto D
aM:
	g = 0
	k = b6
	l = ab
	goto b
aP:
	g = 0
	k = b9
	l = ab
	goto b
F:
	b9 = H + 1
	if aR&255 != 0 {
		ac = aR
		H = b9
		goto aN
	}
	goto aP
E:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aR = dH
	goto F
aO:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if aQ < 0 {
		goto C
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107]))))
	b8 = 1
	if uint32(b8) < uint32((dG-b8)&255) {
		goto C
	}
	aR = aQ
	goto F
aH:
	h = 0
	n = w
	o = aM
	goto c
G:
	h = ae
	n = J
	o = ad
	goto c
aQ:
	h = ae
	n = J
	o = 1
	goto c
H:
	ce = as + 2
	ad = 0
	if aU&255 == ad {
		goto aR
	}
	ae = aU
	J = ce
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(ae) < 0 {
		goto I
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ae&255)+uint32(_consts[107]))))
	switch cf {
	case 0:
		goto I
	case 1:
		goto aT
	case 2:
		goto aQ
	default:
		h = cf
		n = J
		o = ad
		goto c
	}
aI:
	if aM&255 != 0 {
		h = I
		n = w
		o = cb
		goto c
	}
	aS = 0
	aT = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if aT < aS {
		h = I
		n = w
		o = aS
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[107]))))
	cd = 1
	if uint32(cd) < uint32((dJ-cd)&255) {
		h = I
		n = w
		o = aS
		goto c
	}
	aU = aT
	goto H
B:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aU = dI
	goto H
aR:
	h = 0
	n = ce
	o = ad
	goto c
aU:
	h = 0
	n = ch
	o = ad
	goto c
J:
	ch = J + 1
	if aW&255 != 0 {
		ae = aW
		J = ch
		goto aS
	}
	goto aU
I:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aW = dL
	goto J
aT:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if aV < 0 {
		goto G
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[107]))))
	cg = 1
	if uint32(cg) < uint32((dK-cg)&255) {
		goto G
	}
	aW = aV
	goto J
aJ:
	ci = 255
	cj = g&ci - h&ci
	if cj == 0 {
		ar = k
		as = n
		aL = l
		aM = o
		goto aE
	}
	ck = cj
	goto aK
s:
	ct = int32(uint32(a6+a7) >> 1)
	if V != ct {
		V = ct
		bZ = a6
		b0 = a7
		goto ae
	}
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(an))) = -122
	goto aj
ak:
	if uint32(c) <= 31 {
		goto aV
	}
	if uint32(c+128) <= 8 {
		goto aW
	}
	if uint32(c-65536) <= 34 {
		goto aX
	}
	if c&-32 == 65792 {
		goto aY
	}
	if uint32(c-66048) <= 13 {
		goto aZ
	}
	if uint32(c-66304) <= 21 {
		goto a0
	}
	if uint32(c-66560) <= 8 {
		goto a1
	}
	if c&-2 == 66816 {
		goto a2
	}
	cu = 8820663
a3:
	x = cu
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	m.StepsLeft = b - 1
	Fn21694(m, 0, c, 8525688, e+16)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
aV:
	dR = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[108])))
	x = dR
	goto g
aW:
	dS = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[109])))
	x = dS
	goto g
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[110])))
	x = dT
	goto g
aY:
	dU = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[111])))
	x = dU
	goto g
aZ:
	dV = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[112])))
	x = dV
	goto g
a0:
	dW = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[113])))
	x = dW
	goto g
a1:
	dX = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[114])))
	x = dX
	goto g
a2:
	dY = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[115])))
	cu = dY
	goto a3
am:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	t = W
	goto f
an:
	m.StepsLeft = b - 1
	d7 = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	if 60 <= uint32(d7) {
		goto a4
	}
	cy = 0
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cz == cy {
		av = af
		goto o
	}
	ba = f
	L = cz
	cA = cy
	ah = af
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ba + 1
	if base.I32_extend8_s(L) < 0 {
		goto K
	}
	cB = 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(L&255)+uint32(_consts[107]))))
	switch cC {
	case 0:
		goto K
	case 1:
		goto a6
	case 2:
		y = N
		O = L
		P = cB
		goto k
	default:
	}
	y = N
	O = cC
	P = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(O)
	cG = ah + 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cH != 0 {
		ba = y
		L = cH
		cA = P
		ah = cG
		goto a5
	}
	av = cG
o:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ec)
	aw = af
	goto ao
a4:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 15
	t = W
	goto f
p:
	y = X
	O = au
	P = bh
	goto k
a7:
	bh = 1
	goto p
L:
	if bd&255 == 0 {
		av = ah
		goto o
	}
	X = ba + 2
	au = bd
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(au) < 0 {
		goto M
	}
	be = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(au&255)+uint32(_consts[107]))))
	switch cE {
	case 0:
		goto M
	case 1:
		goto a9
	case 2:
		goto a7
	default:
		y = X
		O = cE
		P = be
		goto k
	}
a6:
	if cA&255 != 0 {
		y = N
		O = L
		P = cB
		goto k
	}
	bb = 0
	bc = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if bc < bb {
		y = N
		O = L
		P = bb
		goto k
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[107]))))
	cD = 1
	if uint32(cD) < uint32((d9-cD)&255) {
		y = N
		O = L
		P = bb
		goto k
	}
	bd = bc
	goto L
K:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bd = d8
	goto L
ba:
	av = ah
	goto o
N:
	if bg&255 != 0 {
		X = X + 1
		au = bg
		goto a8
	}
	goto ba
M:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bg = eb
	goto N
a9:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if bf < 0 {
		bh = be
		goto p
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[107]))))
	cF = 1
	if uint32((ea-cF)&255) <= uint32(cF) {
		bg = bf
		goto N
	}
	bh = be
	goto p
av:
	dg = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(de+a9<<(uint(dg)%32))+2)))
	t = cJ + es<<(uint(dg)%32)
	goto f
bb:
	t = 0
	goto f
aq:
	cN = 0
	ax = aw
	ay = cJ + cM<<1
	bi = cN
	bj = cN
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = ax + 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if Q == 0 {
		goto bd
	}
	if Q < 0 {
		goto O
	}
	cO = 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[107]))))
	switch cP {
	case 0:
		goto O
	case 1:
		goto be
	case 2:
		i = Q
		p = z
		q = cO
		goto d
	default:
	}
	i = cP
	p = z
	q = 0
d:
	A = ay + 1
	cV = 0
	S = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if S == cV {
		goto bf
	}
	if S < 0 {
		goto P
	}
	cW = 1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[107]))))
	switch cX {
	case 0:
		goto P
	case 1:
		goto bg
	case 2:
		j = S
		r = A
		s = cW
		goto e
	default:
	}
	j = cX
	r = A
	s = 0
e:
	if (j|i)&255 != 0 {
		goto bh
	}
	c5 = cV
bi:
	bA = c5
	goto as
bd:
	i = 0
	p = z
	q = bi
	goto d
Q:
	i = aj
	p = R
	q = ai
	goto d
bj:
	i = aj
	p = R
	q = 1
	goto d
R:
	cR = ax + 2
	ai = 0
	if bm&255 == ai {
		goto bk
	}
	aj = bm
	R = cR
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(aj) < 0 {
		goto S
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aj&255)+uint32(_consts[107]))))
	switch cS {
	case 0:
		goto S
	case 1:
		goto bm
	case 2:
		goto bj
	default:
		i = cS
		p = R
		q = ai
		goto d
	}
be:
	if bi&255 != 0 {
		i = Q
		p = z
		q = cO
		goto d
	}
	bk = 0
	bl = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if bl < bk {
		i = Q
		p = z
		q = bk
		goto d
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[107]))))
	cQ = 1
	if uint32(cQ) < uint32((eg-cQ)&255) {
		i = Q
		p = z
		q = bk
		goto d
	}
	bm = bl
	goto R
O:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bm = ef
	goto R
bk:
	i = 0
	p = cR
	q = ai
	goto d
bn:
	i = 0
	p = cU
	q = ai
	goto d
T:
	cU = R + 1
	if bo&255 != 0 {
		aj = bo
		R = cU
		goto bl
	}
	goto bn
S:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bo = ei
	goto T
bm:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if bn < 0 {
		goto Q
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[107]))))
	cT = 1
	if uint32(cT) < uint32((eh-cT)&255) {
		goto Q
	}
	bo = bn
	goto T
bf:
	j = 0
	r = A
	s = bj
	goto e
U:
	j = al
	r = T
	s = ak
	goto e
bo:
	j = al
	r = T
	s = 1
	goto e
V:
	cZ = ay + 2
	ak = 0
	if br&255 == ak {
		goto bp
	}
	al = br
	T = cZ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(al) < 0 {
		goto W
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(al&255)+uint32(_consts[107]))))
	switch c0 {
	case 0:
		goto W
	case 1:
		goto br
	case 2:
		goto bo
	default:
		j = c0
		r = T
		s = ak
		goto e
	}
bg:
	if bj&255 != 0 {
		j = S
		r = A
		s = cW
		goto e
	}
	bp = 0
	bq = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if bq < bp {
		j = S
		r = A
		s = bp
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[107]))))
	cY = 1
	if uint32(cY) < uint32((ek-cY)&255) {
		j = S
		r = A
		s = bp
		goto e
	}
	br = bq
	goto V
P:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	br = ej
	goto V
bp:
	j = 0
	r = cZ
	s = ak
	goto e
bs:
	j = 0
	r = c2
	s = ak
	goto e
X:
	c2 = T + 1
	if bt&255 != 0 {
		al = bt
		T = c2
		goto bq
	}
	goto bs
W:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bt = em
	goto X
br:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if bs < 0 {
		goto U
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[107]))))
	c1 = 1
	if uint32(c1) < uint32((el-c1)&255) {
		goto U
	}
	bt = bs
	goto X
bh:
	c3 = 255
	c4 = i&c3 - j&c3
	if c4 == 0 {
		ax = p
		ay = r
		bi = q
		bj = s
		goto bc
	}
	c5 = c4
	goto bi
u:
	df = int32(uint32(bC+bD) >> 1)
	if Y != df {
		Y = df
		cK = bC
		cL = bD
		goto ap
	}
	goto bb
at:
	*(*int32)(unsafe.Add(a, uint32(ag))) = -122
	goto au
aw:
	if uint32(d) <= 31 {
		goto bt
	}
	if uint32(d+128) <= 8 {
		goto bu
	}
	if uint32(d-65536) <= 34 {
		goto bv
	}
	if d&-32 == 65792 {
		goto bw
	}
	if uint32(d-66048) <= 13 {
		goto bx
	}
	if uint32(d-66304) <= 21 {
		goto by
	}
	if uint32(d-66560) <= 8 {
		goto bz
	}
	if d&-2 == 66816 {
		goto bA
	}
	dh = 8820663
bB:
	B = dh
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn21694(m, 0, d, 8525688, e)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4620(m, eC)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto l
bt:
	et = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[108])))
	B = et
	goto h
bu:
	eu = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[109])))
	B = eu
	goto h
bv:
	ev = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[110])))
	B = ev
	goto h
bw:
	ew = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[111])))
	B = ew
	goto h
bx:
	ex = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[112])))
	B = ex
	goto h
by:
	ey = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[113])))
	B = ey
	goto h
bz:
	ez = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[114])))
	B = ez
	goto h
bA:
	eA = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[115])))
	dh = eA
	goto bB
}
func Fn21985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(ac)%32))+uint32(_consts[116]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(o<<(uint(ac)%32))+uint32(_consts[117]))))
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
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[118]))))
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
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[119]))))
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
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[119]))))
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
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[120]))))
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
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[121]))))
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
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ah)+uint32(_consts[122]))))
	ai = 127397
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + ai
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ah)+uint32(_consts[123]))))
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[124]))))
	k = c
	l = aJ
	goto b
E:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[125]))))
	k = c
	l = aK
	goto b
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[126]))))
	k = c
	l = aM
	goto b
M:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[124]))))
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
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[119]))))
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
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[119]))))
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
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[120]))))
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[121]))))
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
	aP = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[122]))))
	at = 127397
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + at
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[123]))))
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
func Fn22822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	g = *(*int32)(unsafe.Add(a, _consts[127]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn22819(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, _consts[128]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn22819(m, j, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, _consts[129]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn22819(m, o, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn22819(m, s, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	Fn22819(m, w, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, _consts[132]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn22819(m, A, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[133]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn22819(m, E, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[134]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn22819(m, I, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[135]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn22819(m, N, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, _consts[136]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	Fn22819(m, R, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, _consts[137]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	Fn22819(m, V, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, _consts[138]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	Fn22819(m, Z, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, _consts[139]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn22819(m, ad, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, _consts[140]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn22819(m, ah, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, _consts[141]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	Fn22819(m, al, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, _consts[142]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	Fn22819(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[143]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	Fn22819(m, at, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, _consts[144]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	Fn22819(m, ax, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, _consts[145]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aB, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, _consts[146]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aF, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, _consts[147]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aJ, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, _consts[148]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, _consts[149]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aR, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[150]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aV, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, _consts[151]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	Fn22819(m, aZ, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, _consts[152]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	Fn22819(m, a3, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, _consts[153]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	Fn22819(m, a7, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, _consts[154]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bb, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, _consts[155]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bf, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, _consts[156]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bj, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[157]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bn, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, _consts[158]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	Fn22819(m, br, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, _consts[159]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bv, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, _consts[160]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bz, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, _consts[161]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bD, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, _consts[162]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bH, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, _consts[163]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bL, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, _consts[164]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bP, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, _consts[165]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bT, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, _consts[166]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.StepsLeft = b - 1
	Fn22819(m, bX, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, _consts[167]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	m.StepsLeft = b - 1
	Fn22819(m, b1, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, _consts[168]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.StepsLeft = b - 1
	Fn22819(m, b5, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, _consts[169]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	m.StepsLeft = b - 1
	Fn22819(m, b9, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, _consts[170]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cd, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, _consts[171]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.StepsLeft = b - 1
	Fn22819(m, ch, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, _consts[172]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cl, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, _consts[173]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cp, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, _consts[174]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = b - 1
	Fn22819(m, ct, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, _consts[175]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cx, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, _consts[176]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cB, cD)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, _consts[177]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cF, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, _consts[178]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cJ, cL)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, _consts[179]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cN, cP)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, _consts[180]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cR, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, _consts[181]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	m.StepsLeft = b - 1
	Fn22819(m, cV, cX)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn23119(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, c, u, y, ae, n, af, z, A, ag, B, o, C, ah, ai int32
	var e, p, aj, ak, D, E, al, am, h, i, an, F, G, H, ao, I int32
	var J, K, q, r, s, t, ap, L, N, k, f, j, O, aq, ar, g int32
	var P, as, Q, at, au, av, R, S, aw, ax, ay, az, aA, aB, aC, aD int32
	var T, aE, U, aF, aG, V, aH, aI, aJ, W, X, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, l, v, w, Y, aZ, x int32
	var Z, a0, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, ab, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, ac, bv, bw, bx, by, bz int32
	_, _, _, _, _, _, _, _, _, _, _, _ = at, aA, aC, aF, aI, aP, aT, a1, bb, bj, br, by
	d = 0
	ad = m.G0
	c = ad - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-4) <= 4294967292 {
		goto j
	}
	n = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B != 0 {
		o = B
		goto f
	}
	e = 0
l:
	if u == 1 {
		L = d
		N = d
		goto g
	}
	p = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aj - 1 {
	case 0:
		h = d
		i = d
		goto c
	default:
	case 5:
		goto m
	case 6:
		goto n
	}
	D = 2
	m.StepsLeft = b - 1
	E = Fn710(m, p, D)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		h = d
		i = E
		goto c
	}
	q = 9
	r = p
	s = 27
	t = D
e:
	m.StepsLeft = b - 1
	Fn693(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = O - ar
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 0
	m.StepsLeft = b - 1
	S = Fn3214(m, av+16, 8808683, 18, R, R)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aC = Fn3174(m, S, 3)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T == 0 {
		goto q
	}
	if 4096 <= uint32(T) {
		goto r
	}
	W = e + 16
	X = 0
	m.StepsLeft = b - 1
	aK = Fn3211(m, W, X, c+128, X)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	if aR&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	aS = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	aT = Fn547(m, aS, 0, 8394906, c+112)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
g:
	k = 0
	f = L
	j = N
	goto d
t:
	k = base.B2i32(H != 0)
	f = h
	j = i
	goto d
j:
	y = 1
	m.StepsLeft = b - 1
	Fn692(m, y, 3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		q = y
		r = d
		s = d
		t = d
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	q = 9
	r = I
	s = J
	t = K
	goto e
f:
	C = 16
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ai = Fn24556(m, o+C)
	a = m.M
	b = m.StepsLeft
	if ah == ai {
		e = o
		goto l
	}
	I = n
	J = C
	K = 1
	goto i
k:
	z = 1
	m.StepsLeft = b - 1
	A = Fn710(m, n, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A != 0 {
		o = A
		goto f
	}
	q = 9
	r = n
	s = 16
	t = z
	goto e
c:
	if u != 3 {
		k = 0
		f = h
		j = i
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch an - 2 {
	case 0:
		L = h
		N = i
		goto g
	case 1:
		k = 1
		f = h
		j = i
		goto d
	default:
	}
	F = 3
	G = l0 + 80
	m.StepsLeft = b - 1
	H = Fn714(m, G, F)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if H != 2 {
		goto t
	}
	I = G
	J = 2
	K = F
	goto i
m:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	h = d
	i = am
	goto c
n:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	h = ak
	i = d
	goto c
o:
	as = *(*int32)(unsafe.Add(a, _consts[131]))
	Q = 0
	m.StepsLeft = b - 1
	at = Fn547(m, as, Q, 8461540, Q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
p:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	aA = Fn547(m, az, 0, 8745155, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, _consts[141]))
	U = 0
	m.StepsLeft = b - 1
	aF = Fn547(m, aE, U, 8637271, U)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
r:
	V = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + V
	aH = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	aI = Fn547(m, aH, 0, 8614335, c+V)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	if f != 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	ab = Fn23120(m, bl, j, e, k, c+124)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ab == -1 {
		goto v
	}
	ac = 0
	if ab|base.B2i32(j == ac) == ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	m.StepsLeft = b - 1
	aM = Fn3210(m, W, 511, 1, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	aO = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	aP = Fn547(m, aO, 0, 8583105, c+32)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
u:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aV == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = aX
	v = aY
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if w == 0 {
		goto A
	}
	if w == 10 {
		goto B
	}
	x = l
	Z = w
C:
	if Z&255 != 6 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	a5 = Fn23120(m, a3, a4, e, k, c+124)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	switch a5 + 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
A:
	l = l + (aW<<1&8 ^ 24)
	v = v - 1
	goto y
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	x = Y + 8
	Z = aZ
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, _consts[141]))
	aa = 0
	m.StepsLeft = b - 1
	a1 = Fn547(m, a0, aa, 8669932, aa)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
F:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bg
	bi = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	bj = Fn547(m, bi, 0, 9023264, c+96)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	bb = Fn547(m, ba, 0, 8525242, c+80)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4986(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
v:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bp
	bq = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	br = Fn547(m, bq, 0, 8525242, c+48)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn4986(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
w:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	by = Fn547(m, bx, 0, 9023264, c - -64)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23365(m *base.Module, l0 int32, l1 int32) {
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
	bh = Fn730(m, bg, 8851131, c - -64)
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
	br = Fn24543(m, x+16, k+16, au)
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
	Fn23366(m, f, bu, V, l1)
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
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if ao != 0 {
		goto z
	}
A:
	ap = 0
	m.StepsLeft = b - 1
	Fn4525(m, ap, 8462118, ap)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
z:
	bj = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bk = *(*int32)(unsafe.Add(a, _consts[183]))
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
	bF = Fn24543(m, z+16, l+16, aC)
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
	Fn23366(m, f, bG, 0, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	bm = Fn4540(m, k)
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
	e = Fn5034(m, u&-8+24)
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
	h = Fn3265(m, e)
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
	Fn4986(m, e)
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
	cd = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	ce = Fn547(m, cd, -1, 8841094, c+48)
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
	Fn4986(m, p)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	bA = Fn4540(m, l)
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
	cx = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	cy = Fn547(m, cx, 0, 8425798, c)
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
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bW = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	bX = Fn547(m, bW, -1, 8426019, c+16)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Z
q:
	m.StepsLeft = b - 1
	a8 = Fn4556(m, h+88, K, d)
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
	i = Fn5034(m, d&-8+24)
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
	Fn23366(m, h, i, am, l1)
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
	Fn4986(m, i)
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
	b8 = Fn5034(m, al)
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
	cs = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	ct = Fn547(m, cs, be, 8425798, c+32)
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
	Fn4986(m, q)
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
	cp = Fn5034(m, an)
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
func Fn23719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a3, e, ak, a4, al, a5, am, an, a6, o, ao, a7, a8, ap, y int32
	var a9, ba, aq, c, p, k, d, ar, as, J, bb, z, K, at, A, bc int32
	var B, bd, be, au, bf, av, bg, aw, bh, bi, ax, ay, L, az, aA, N int32
	var f, O, bj, aB, aC, P, i, Q, bk, R, S, T, aD, bl, aE, q int32
	var U, V, W, aF, bm, aG, r, X, bn, C, aH, bo, aI, bp, aJ, bq int32
	var D, aK, br, bs, bt, bu, bv, bw, bx, aL, by, bz, bA, s, aM, aN int32
	var aO, t, aP, Y, bB, h, g, Z, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var u, bK, E, aa, ab, F, bL, bM, bN, j, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, ac, G, aQ, aR, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var aS, aT, b6, b7, b8, b9, aU, aV, l, n, ca, ad, cb, ae, af, ag int32
	var aW, cc, aX, v, ah, cd, H, aY, ce, aZ, cf, a0, cg, I, ch, a1 int32
	var ci, cj, ck, ai, cl, cm, aj, cn, a2, co, w int32
	x = 0
	a3 = m.G0
	e = a3 - 32
	m.G0 = e
	if l1 == x {
		goto x
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am == 10 {
		goto y
	}
	o = l1
	ao = am
z:
	switch ao&255 - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	m.StepsLeft = b - 1
	y = Fn4724(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ba&64 != 0 {
		goto C
	}
	aq = 262
D:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aq
	c = e + 16
	p = l2
	k = y
h:
	d = l0 - 72
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != 0 {
		goto E
	}
F:
	J = 0
	m.StepsLeft = b - 1
	Fn4525(m, J, 8754723, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	z = J
G:
	K = l0 - 56
	at = 1
	A = l0 - 44
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	switch bc - 2 {
	case 0:
		ax = p
		ay = x
		L = z
		az = at
		goto n
	case 1:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	B = Fn23655(m, d, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if B == 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if c != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if au == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bf != 9 {
		goto i
	}
	av = 0
	m.StepsLeft = b - 1
	Fn4525(m, av, 8672752, av)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
m:
	w = 57623504
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return w
x:
	ak = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if a4 != 3 {
		c = ak
		p = ak
		k = x
		goto h
	}
	al = 0
	m.StepsLeft = b - 1
	Fn4525(m, al, 8672752, al)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 == 0 {
		goto m
	}
b:
	m.StepsLeft = b
	return 0
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if a8 == 3 {
		goto J
	}
	ap = 0
K:
	c = o
	p = ap
	k = x
	goto h
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	c = o
	p = l2
	k = a7
	goto h
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	o = an + 8
	ao = a6
	goto z
J:
	ap = l2
	goto K
C:
	aq = 6
	goto D
E:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		z = as
		goto G
	}
	goto F
a:
	if c != e+16 {
		w = l4
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if cm == 0 {
		w = l4
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2
	if a2 != 0 {
		w = l4
		goto c
	}
	m.StepsLeft = b - 1
	Fn4986(m, aj)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	w = l4
	goto c
o:
	if aA == 1 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv == 0 {
		goto M
	}
N:
	if c != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL == 2 {
		goto Q
	}
	s = f
	aM = aL
R:
	if aM == 0 {
		goto S
	}
	if c == 0 {
		goto T
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = e + 12
	Y = 0
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bB != 0 {
		goto U
	}
	if t != 0 {
		ab = Y
		goto p
	}
	E = s
	aa = Y
q:
	if aP == 0 {
		ab = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	ab = E
p:
	F = ab
r:
	if F != 0 {
		aS = F
		goto V
	}
	if 2 <= uint32(l3-1) {
		goto a
	}
	if c == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = bM
	G = bL
	aQ = 1
W:
	aR = 0
	if base.B2i32(aR <= G)&base.B2i32(G <= ac) == aR {
		goto X
	}
Y:
	if aQ == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 < 0 {
		goto a
	}
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	b4 = Fn5470(m, b1, b2, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	aS = b4
V:
	aT = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn23663(m, d, aS, l4, aT, aT, b6, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	if L == 0 {
		goto a
	}
	aA = ax
	N = ay
	f = L
	O = az
	goto o
H:
	m.StepsLeft = b - 1
	aw = Fn23655(m, d, z)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = 1
	ay = aw
	L = aw
	az = base.B2i32(bi == 0)
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	aA = p
	N = be
	f = B
	O = at
	goto o
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b9 != 3 {
		goto a
	}
	aU = l0 - 48
	aV = l0 - 52
	l = 0
	n = N
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca < l {
		goto a
	}
	if O == 0 {
		goto ab
	}
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(aV)))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if ah == 0 {
		goto ad
	}
	if H == 0 {
		goto ae
	}
af:
	if cd != 0 {
		goto ag
	}
	aZ = 8
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(H+aZ)))
	if ah != 0 {
		goto ai
	}
	a0 = 0
aj:
	m.StepsLeft = b - 1
	cg = Fn5081(m, cf, a0)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		I = 1
		goto j
	}
ae:
	I = 0
j:
	if I == 0 {
		ai = l
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch == l {
		goto ak
	}
	ai = l + 1
t:
	cl = *(*int32)(unsafe.Add(a, uint32(n)+24))
	l = ai
	n = cl
	goto aa
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj == 4 {
		goto Z
	}
	aB = l0 - 48
	aC = l0 - 52
	P = k + 16
	i = N
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	if O == 0 {
		goto am
	}
an:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if U == P {
		goto ao
	}
	if U == 0 {
		goto ap
	}
	if P == 0 {
		goto aq
	}
	V = U
	W = P
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aF != bm {
		goto as
	}
	aG = 1
	if aF != 0 {
		V = V + aG
		W = W + aG
		goto ar
	}
	r = 1
d:
	if r == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(aC)))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if X == 0 {
		goto at
	}
	if C == 0 {
		goto au
	}
av:
	if bn != 0 {
		goto aw
	}
	aI = 8
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(C+aI)))
	if X != 0 {
		goto ay
	}
	aJ = 0
az:
	m.StepsLeft = b - 1
	bq = Fn5081(m, bp, aJ)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		D = 1
		goto l
	}
au:
	D = 0
l:
	if D == 0 {
		goto k
	}
	aK = 0
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn23663(m, d, i, l4, aK, aK, br, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto a
k:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	i = bu
	goto al
am:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	R = bk + 16
	if Q == R {
		goto aA
	}
	if Q == 0 {
		goto aB
	}
	if R == 0 {
		goto aC
	}
	S = Q
	T = R
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aD != bl {
		goto aE
	}
	aE = 1
	if aD != 0 {
		S = S + aE
		T = T + aE
		goto aD
	}
	q = 1
e:
	if q == 0 {
		goto k
	}
	goto an
aA:
	q = 1
	goto e
aB:
	q = 0
	goto e
aC:
	q = 0
	goto e
aE:
	q = 0
	goto e
ao:
	r = 1
	goto d
ap:
	r = 0
	goto d
aq:
	r = 0
	goto d
as:
	r = 0
	goto d
at:
	aH = 1
	if C == 0 {
		D = aH
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bo != 0 {
		goto av
	}
	D = aH
	goto l
aw:
	aI = 12
	goto ax
ay:
	aJ = X + 16
	goto az
M:
	m.StepsLeft = b - 1
	Fn6235(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto N
aF:
	if l3 == 3 {
		goto aG
	}
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn23663(m, d, f, l4, 1, k, bV, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto a
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bx != 4 {
		goto aF
	}
	goto P
T:
	if 2 <= uint32(l3-1) {
		goto a
	}
	goto s
Q:
	m.StepsLeft = b - 1
	by = Fn23655(m, d, f)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	s = by
	aM = bA
	goto R
S:
	if c == 0 {
		F = s
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN == 0 {
		F = s
		goto r
	}
	aO = 0
	if 2 <= uint32(l3-1) {
		goto a
	}
	ac = aO
	G = aN
	aQ = aO
	goto W
U:
	h = s
	g = Y
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(h == Z)|base.B2i32(base.B2i32(t < Z)|base.B2i32(g <= t) == Z) != 0 {
		E = h
		aa = g
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bC != 1 {
		u = g
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bF = Fn23656(m, h, bD, bE)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		u = g
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	switch bG - 1 {
	case 0:
		goto aJ
	case 1:
		goto u
	default:
		u = g
	}
f:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	h = bK
	g = u
	goto aI
u:
	if t == g {
		goto aK
	}
	u = g + 1
	goto f
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	bJ = Fn5081(m, bH, bI+16)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		u = g
		goto f
	}
	goto u
aK:
	E = h
	aa = t
	goto q
aG:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bN
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bO != 1 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bR = Fn23656(m, j, bP, bQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	bT = Fn5081(m, bS, k+16)
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto v
	}
w:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	j = bU
	goto aL
aM:
	if j == 0 {
		goto a
	}
	goto aH
v:
	goto aM
X:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	m.StepsLeft = b - 1
	Fn24281(m, 0, 2, 8426113, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto Y
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	ae = cb + 16
	if ad == ae {
		goto aN
	}
	if ad == 0 {
		goto aO
	}
	if ae == 0 {
		goto aP
	}
	af = ad
	ag = ae
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aW != cc {
		goto aR
	}
	aX = 1
	if aW != 0 {
		af = af + aX
		ag = ag + aX
		goto aQ
	}
	v = 1
g:
	if v == 0 {
		ai = l
		goto t
	}
	goto ac
aN:
	v = 1
	goto g
aO:
	v = 0
	goto g
aP:
	v = 0
	goto g
aR:
	v = 0
	goto g
ad:
	aY = 1
	if H == 0 {
		I = aY
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ce != 0 {
		goto af
	}
	I = aY
	goto j
ag:
	aZ = 12
	goto ah
ai:
	a0 = ah + 16
	goto aj
ak:
	a1 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	Fn23663(m, d, n, l4, a1, a1, ci, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23772(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[184]))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = R + 1
	m.StepsLeft = b - 1
	d = Fn23773(m, l0, l1)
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
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn24281(m, L, 2, 8766081, L)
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
	Fn4986(m, d)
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
	p = Fn23774(m, d, U)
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
	X = Fn4560(m)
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
	f = Fn23773(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	aa = Fn24556(m, t)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	u = Fn23775(m, t, aa, ab)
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
	af = Fn4592(m, ae, f, c+16)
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
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, _consts[184]))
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
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4702(m, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, r)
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
	i = Fn5019(m)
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
	Fn3260(m, k, av, aw, l, 3, c+32, l, l)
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
	Fn4986(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4702(m, r)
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
	aF = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	m.StepsLeft = b - 1
	aH = Fn4560(m)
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
	C = Fn23774(m, d, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23776(m, l0, C)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = c + 32
	m.StepsLeft = b - 1
	Fn746(m, n, 8658432, 3, C)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn747(m, n, 8694032, 4, 8605659)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn742(m, n, 8623476, 5, aO)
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
	h = Fn23773(m, l0, D)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	aW = Fn24556(m, E)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	F = Fn23775(m, E, aW, aX)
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
	a1 = Fn4592(m, a0, h, c)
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
	Fn4986(m, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	a6 = *(*int32)(unsafe.Add(a, _consts[184]))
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
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn4702(m, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, c+16)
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
	Fn4702(m, c+16)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	J = Fn23777(m, l0)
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
	Fn4702(m, c+32)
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
	bd = Fn4598(m, bc, 8502469, 10, c+16)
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
	bh = Fn4606(m, K, c+32)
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
	Fn4702(m, c+32)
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
func Fn24084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, e, az, J, aA, h, K, aB, aC, L, n, N, aD, O, aE, j int32
	var o, aF, aG, P, Q, R, aH, aI, S, aJ, i, T, aK, aL, U, p int32
	var c, aM, aN, aO, aP, V, q, k, W, aQ, r, aR, s, aS, t, aT int32
	var u, aU, v, aV, w, aW, x, aX, aY, X, aZ, a0, a1, y, z, a2 int32
	var a3, a4, l, a5, a6, a7, g, a8, a9, A, Y, ba, Z, B, aa, ab int32
	var bb, bc, ac, ad, bd, ae, be, bf, bg, bh, C int32
	var bi, bj, af, D, ag, ah, ai, aj, ak, E, F, f, bk, al, am, bl int64
	var bm, an, ao, G, bn, bo, bp, bq, ap, H, aq, ar, as, at, au, I int64
	var av, aw, ax, br, d int64
	_, _ = a8, a9
	ay = m.G0
	e = ay - 80
	m.G0 = e
	switch l4 {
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
	case 14:
		goto m
	case 22:
		goto n
	}
	m.StepsLeft = b - 1
	br = Fn23987(m, l0, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	d = br
a:
	m.G0 = e + 80
	m.StepsLeft = b
	return d
o:
	C = l1 + 32
	if C != 0 {
		goto p
	}
q:
	d = F
	goto a
l:
	ax = 0
	if l1 == 0 {
		d = ax
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn24556(m, ac)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto r
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn24569(m, bd)
	a = m.M
	b = m.StepsLeft
	ae = l1 + 32
	be = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	Fn24569(m, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn24079(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24569(m, l1)
	a = m.M
	b = m.StepsLeft
	d = ax
	goto a
k:
	ab = l1 + 32
	if 8 <= uint64(l3) {
		goto t
	}
	aw = -1
u:
	d = aw
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = -4294967276
	Y = 16
	*(*int64)(unsafe.Add(a, uint32(e+Y))) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	ba = m.G0
	Z = ba - Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e
	B = e
	I = int64(1) << (uint(base.I64_extend_i32_u(int32(22))) % 64)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = B + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	av = int64(*(*int32)(unsafe.Add(a, uint32(B))))
	if 0 <= av {
		B = aa
		I = I | int64(1)<<(uint(av)%64)
		goto v
	}
	d = I
	goto a
j:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(a7)
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap | 128
	H = 0
	if ap&8 == H {
		d = H
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	a8 = base.B2i32(g == 258)
	if g == 258 {
		goto w
	}
	ar = 28
x:
	a9 = base.B2i32(g == 257)
	if g == 257 {
		goto y
	}
	as = ar
z:
	if uint64(aq) < uint64(as) {
		goto A
	}
	if g == 258 {
		goto B
	}
	at = -28
C:
	if g == 257 {
		goto D
	}
	au = at
E:
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = au + aq
	d = H
	goto a
i:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == bp {
		goto F
	}
G:
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	d = 0 - bq
	goto a
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ak = ai - aj
	if uint64(l3) < uint64(ak) {
		goto H
	}
	E = ak
I:
	if E == 0 {
		goto J
	}
	F = -1
	m.StepsLeft = b - 1
	f = Fn23990(m, l0, l2, E)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if f < 0 {
		goto K
	}
	if f == 0 {
		goto L
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bk + f
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn8674(m, aN, l2, base.I32_wrap_i64(f))
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 1 {
		l = 0
		goto d
	}
	if f == 0 {
		l = 1
		goto d
	}
	V = c + 24
	q = c + 8
	k = l2
	al = f
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if W == 16 {
		goto N
	}
	y = W
O:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y + z
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+V))))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a4)
	am = al - 1
	if am != 0 {
		k = k + z
		al = am
		goto M
	}
	l = z
d:
	if l == 0 {
		goto o
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	an = bl
	ao = bm
	G = f
P:
	if an == ao {
		goto Q
	}
R:
	if G != 0 {
		d = G
		goto a
	}
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	d = 0 - bn
	goto a
g:
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+28)) = uint16(az)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if J == 258 {
		goto S
	}
	af = 18
T:
	if J == 257 {
		goto U
	}
	D = af
V:
	m.StepsLeft = b - 1
	ag = Fn23990(m, l0, e+48, D)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if ag < 0 {
		goto W
	}
	if D != ag {
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aD = Fn24556(m, N)
	a = m.M
	b = m.StepsLeft
	O = e + 48
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	j = l1 + 32
	m.StepsLeft = b - 1
	o = Fn24078(m, N, base.I64_extend_i32_u(aD), O, aE, e+46, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o
	if o != 0 {
		goto Y
	}
Z:
	d = -1
	goto a
n:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I64_extend_i32_u(base.B2i32(bi == bj))
	goto a
S:
	af = 14
	goto T
U:
	D = 10
	goto V
b:
	m.StepsLeft = b
	return 0
W:
	h = l1 + 32
	if l0 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	K = Fn23965(m, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aC
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
e:
	d = -1
	goto a
aa:
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	L = 0
	goto ab
X:
	n = l1 + 32
	if n != 0 {
		goto ac
	}
ad:
	d = -1
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 17
	goto ad
ae:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ah
	d = ah
	goto a
Y:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+46)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if P == 258 {
		goto af
	}
	Q = 16
ag:
	if P == 257 {
		goto ah
	}
	R = Q
ai:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(O+R))))
	if aG == aH {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn24079(m, o)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = S
	if j != 0 {
		goto aj
	}
ak:
	goto Z
af:
	Q = 12
	goto ag
ah:
	R = 8
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j))) = 27
	goto ak
H:
	E = l3
	goto I
J:
	an = ai
	ao = aj
	G = 0
	goto P
K:
	i = l1 + 32
	if l0 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	T = Fn23965(m, l0)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aL
am:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
f:
	d = F
	goto a
al:
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	U = 0
	goto am
L:
	p = l1 + 32
	if p != 0 {
		goto an
	}
ao:
	d = F
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 17
	goto ao
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	if r&255 == r {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	s = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(s)
	if s&255 == s {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	t = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(t)
	if t&255 == t {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	u = aT + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(u)
	if u&255 == u {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	v = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	if v&255 == v {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	w = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(w)
	if w&255 == w {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	x = aW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(x)
	if x&255 == x {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aY = aX + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aY)
c:
	X = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a0 = Fn24071(m, aZ, q, V)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		l = X
		goto d
	}
	y = X
	goto O
Q:
	m.StepsLeft = b - 1
	Fn24085(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto R
F:
	m.StepsLeft = b - 1
	Fn24085(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto G
w:
	ar = 24
	goto x
y:
	as = 20
	goto z
A:
	A = l1 + 32
	if A != 0 {
		goto ap
	}
aq:
	d = -1
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = 33
	goto aq
B:
	at = -24
	goto C
D:
	au = -20
	goto E
t:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bc
	aw = 8
	goto u
r:
	base.MemoryFill(m, ac, int32(0), ad)
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 20
	goto q
}
func Fn24626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, au, av, N, aw, f, ax, n, ay, c, O, az, aA, P, aB, e int32
	var aC, aD, Q, aE, aF, aG, aH, R, aI, S, aJ, T, aK, U, q, h int32
	var r, aL, aM, V, aN, W, aO, aP, X, aQ, Y, aR, aS, aT, aU, Z int32
	var aV, aW, aa, ab, aX, aY, aZ, a0, x, s, a1, a2, a3, a4, ac, j int32
	var a5, t, a6, a7, d, a8, a9, ba, bb, ad, i, y, bc, ae, af, bd int32
	var be, bf, bg, ag, bh, ah, bi, z, bj, bk, bl, bm, bn, u, bo, bp int32
	var bq, br, bs, bt, bu, ai, p, A, bv, bw, bx, by, aj, bz, bA, bB int32
	var bC, bD, bE, ak, al, am, B, C, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, g, an, bR, ao, D, bS, v, E, w, F, ap, G int32
	var aq, bT, bU, H, I, ar, J, bV, bW, K, bX, bY, as, at, bZ, k int32
	var l, b0, b1, b2, b3, L, b4, b5 int32
	_ = b4
	o = 0
	if l3 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	f = Fn8895(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	n = 0
	ay = m.G0
	c = ay - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n
	if l2 != 0 {
		goto q
	}
	O = n
r:
	if O == 0 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e == 0 {
		goto t
	}
	if l4&1 == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aF == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	S = Fn8156(m, l2, c+88)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if S != 0 {
		q = n
		h = S
		r = 8406683
		goto e
	}
	k = n
	l = 0
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn11765(m, b0, l, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn11763(m, b2, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	L = k
h:
	m.G0 = c + 96
	m.StepsLeft = b - 1
	b4 = Fn6331(m, f)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
o:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, l5)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 524550, N, N)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b
	return 0
q:
	O = f
	goto r
s:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422568)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 786690, P, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = n
	goto h
t:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422568)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 158, Q, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = n
	goto h
e:
	if l4&3 == 0 {
		Y = o
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aL == 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	X = Fn8152(m, l2, aP, c+84)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if X != 0 {
		Y = X
		goto i
	}
	k = 0
	l = h
	goto d
x:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = base.B2i32(T == 1172)
	if T == 1172 {
		goto y
	}
	U = 8483793
z:
	q = aK
	h = o
	r = U
	goto e
u:
	if l4&2 != 0 {
		q = n
		h = o
		r = 8406698
		goto e
	}
	if l4&4 != 0 {
		goto x
	}
	q = 1
	h = o
	r = 0
	goto e
v:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8422568)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 221, R, R)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = n
	l = o
	goto d
y:
	U = 0
	goto z
i:
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aR = Fn8075(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	m.StepsLeft = b - 1
	aT = Fn6358(m, f, 9071562, c - -64)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 < aT {
		goto j
	}
	k = 0
	l = h
	goto d
w:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, V, 8422568)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 220, W, W)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = V
	l = h
	goto d
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Z == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aV = Fn7225(m, f, 8925968, Z, h)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		k = 0
		l = h
		goto d
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aa != 0 {
		goto B
	}
	if l4&4 == 0 {
		k = 0
		l = h
		goto d
	}
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a0&1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	d = Fn6444(m, aZ)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn6449(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad == 0 {
		goto F
	}
	i = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if y != 0 {
		goto G
	}
	ae = i
H:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	bd = Fn6577(m, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	m.StepsLeft = b - 1
	bf = Fn6358(m, f, 9047890, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if z == 0 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	bk = Fn8081(m, e, ag, ah, z, d)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = i
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn != 407 {
		goto I
	}
	u = 0
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp != 407 {
		p = u
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bq == 0 {
		p = u
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if br == 0 {
		p = u
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bs == 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bt == 0 {
		p = u
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if bu != 0 {
		goto K
	}
	ai = 683
L:
	p = ai
f:
	A = p
M:
	if A == 0 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	bv = Fn6577(m, A)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	m.StepsLeft = b - 1
	bx = Fn6358(m, f, 9047874, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx <= 0 {
		g = i
		goto b
	}
	aj = 8926427
N:
	m.StepsLeft = b - 1
	bz = Fn7224(m, f, aj, ag)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	bB = Fn7224(m, f, 9034953, ah)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn7224(m, f, 9034947, z)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		g = i
		goto b
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am == ak {
		g = i
		goto b
	}
	switch al - 2 {
	case 0:
		B = 8927018
		goto g
	default:
		g = i
	case 2:
		goto O
	case 4:
		goto P
	}
b:
	if d != 0 {
		goto Q
	}
k:
	m.StepsLeft = b - 1
	Fn6448(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	k = g
	l = h
	goto d
B:
	ab = 0
	m.StepsLeft = b - 1
	aX = Fn7225(m, f, 8926782, aa, Y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if base.B2i32(l4&4 == ab)|base.B2i32(aX == 0) != 0 {
		k = ab
		l = h
		goto d
	}
	goto C
D:
	x = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s == x {
		k = x
		l = h
		goto d
	}
	m.StepsLeft = b - 1
	a1 = Fn6577(m, s)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8896123
	m.StepsLeft = b - 1
	a3 = Fn6358(m, f, 9047532, c+48)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		k = x
		l = h
		goto d
	}
	ac = 0
	switch s - 713 {
	case 0:
		goto R
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		t = ac
		goto l
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	case 10:
		j = 57160384
		goto c
	case 13:
		goto V
	case 14:
		goto W
	case 16:
		goto X
	case 17:
		goto Y
	case 18:
		goto Z
	case 19:
		goto aa
	case 20:
		goto ab
	case 21:
		goto ac
	default:
	}
	switch s - 409 {
	case 0:
		goto ad
	default:
		t = ac
	case 6:
		goto ae
	}
l:
	if t == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8884776
	m.StepsLeft = b - 1
	a6 = Fn6358(m, f, 9047532, c+32)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	k = base.B2i32(0 < a6)
	l = h
	goto d
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	t = a5
	goto l
T:
	j = 57160496
	goto c
S:
	j = 57160488
	goto c
ae:
	j = 57160480
	goto c
R:
	j = 57160472
	goto c
ad:
	j = 57160464
	goto c
ab:
	j = 57160456
	goto c
Z:
	j = 57160448
	goto c
X:
	j = 57160440
	goto c
V:
	j = 57160432
	goto c
U:
	j = 57160424
	goto c
ac:
	j = 57160416
	goto c
aa:
	j = 57160408
	goto c
Y:
	j = 57160400
	goto c
W:
	j = 57160392
	goto c
af:
	k = 1
	l = h
	goto d
E:
	k = 0
	l = h
	goto d
F:
	g = 0
	goto b
G:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ae = bc
	goto H
I:
	aj = 8926685
	goto N
J:
	A = 682
	goto M
K:
	ai = 0
	goto L
g:
	m.StepsLeft = b - 1
	C = Fn6946(m, e, am, al, c+92, d)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if C == 0 {
		g = i
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	bH = Fn7225(m, f, B, bG, C)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn11765(m, bJ, C, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bH == 0 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	bL = Fn7224(m, f, 9033141, ad)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		g = i
		goto b
	}
	if af != 0 {
		goto ag
	}
ah:
	if y != 0 {
		goto ai
	}
aj:
	g = 1
	goto b
P:
	B = 8926972
	goto g
O:
	B = 8926992
	goto g
ag:
	m.StepsLeft = b - 1
	bN = Fn7224(m, f, 9032979, af)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		g = i
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	bP = Fn7225(m, f, 8926734, y, ae)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		g = i
		goto b
	}
	goto aj
Q:
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if an != 0 {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = bR - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = *(*int32)(unsafe.Add(a, uint32(bS+ao<<2)))
	if uint32(D) <= uint32(v) {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = D - v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E - w
	F = 1
	ap = (E - F) & 15
	if w&F == 0 {
		H = w
		I = ap
		goto n
	}
	G = 1
	aq = w - G
	if E&15 != G {
		H = aq
		I = ap - G
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bU
	H = aq
	I = 15
n:
	if D == v+F {
		goto m
	}
	ar = H
	J = I
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto am
	}
	K = J - 1
an:
	if K != 0 {
		goto ao
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bY
	as = 15
ap:
	at = ar - 2
	if at != 0 {
		ar = at
		J = as
		goto al
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	goto k
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an - 1
	goto k
am:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bW
	K = 15
	goto an
ao:
	as = K - 1
	goto ap
}
