package p69

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p63"
	"math"
	"unsafe"
)

func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aM = Fn715(m, z, d+-44, V)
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
	aQ = Fn715(m, A, d+-48, W)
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
	L = Fn718(m, B, Y)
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
	Fn691(m, K, J, 0, H, I)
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
	Fn690(m, 1, 6)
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
	bs = Fn339(m, 8629967, 19)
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
	al = Fn1122(m)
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
	f = Fn995(m)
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
	Fn977(m, f, bw)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn1080(m, f, R, Q, base.F64_sub(float64(90), S), 1, d+-8, d+-16, d+-24, d+-32, d+-40)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn996(m, f)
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
	bp = Fn339(m, 8711343, 21)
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
	N = Fn718(m, C, aa)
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
	O = Fn718(m, E, ab)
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
	P = Fn718(m, F, ac)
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
	bq = Fn339(m, 8711365, 22)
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
	br = Fn339(m, 8629948, 18)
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
	Fn698(m, 2, 8877653, 0)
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
	ap = Fn970(m, an, bu, G+8)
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
	bi = Fn4498(m, 0, 8786669, e)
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
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = Fn4559(m, l2)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn4521(m, a4, 8468577, n)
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
	Fn703(m, 1)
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
	av = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn698(m, 2, 8967799, U)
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
	aY = Fn5030(m, w)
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
	Fn4982(m, p)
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
	Fn4565(m, a6)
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
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.StepsLeft
	b := m.M
	var X, i, n, Y, w, x, Z, y, aa, z, A, aR, ab, aS, B, ac int64
	var C, ad, ae, D, E, af, f, ag, o, ah, ai, aj, ak, al, F, G int64
	var H, am, I, an, ao, ap, aq, J, ar, as, at, p, q, r, au, av int64
	var aw, ax int64
	var aT, d, s, g, K, L, N, aU, t, h, ay, az, aV, aA, j, O int32
	var k, P, Q, aW, R, aX, aB, aC, aD, S, T, aY, U, aZ, a0, u int32
	var aE, a1, aF, aG, a2, aH, aI, V, aJ, aK, c, W, aL, aM, aN, aO int32
	var aP, l, aQ, v int32
	var e float64
	X = 0
	aT = m.G0
	d = aT - 32
	m.G0 = d
	s = l1 + l2
	g = 0
	K = s<<2 + 9707036
	L = s<<3 + 9707064
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = l0 + g
	if uint32(l0+l1) <= uint32(N) {
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aU != 48 {
		t = N
		goto b
	}
	g = g + 1
	K = K - 4
	L = L - 8
	goto e
g:
	h = l1 - g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = t + h
	az = ay - 1
	if uint32(t) < uint32(az) {
		goto i
	}
j:
	if h == 0 {
		e = float64(0)
		goto a
	}
	aA = s - g
	if 309 < aA {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aA < -323 {
		e = float64(0)
		goto a
	}
	j = t
	i = X
	O = h
	k = g - s
	P = K
	Q = L
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(ay) <= uint32(j))|base.B2i32(1844674407370955160 < uint64(i)) == 0 {
		goto l
	}
	if O != 0 {
		goto m
	}
	n = i
	Y = 0
n:
	aB = 0 - k
	if n == 0 {
		goto o
	}
	w = n
	x = X
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w < 0 {
		y = x
		goto c
	}
	Z = 1
	w = w << (uint(Z) % 64)
	x = x + Z
	goto p
b:
	goto g
f:
	t = l0
	goto b
i:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if aV == 48 {
		h = h - 1
		goto h
	}
	goto j
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return e
l:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	R = 1
	j = j + R
	i = i*10 + base.I64_extend_i32_u(aW-48)&255
	O = O - R
	k = k + R
	P = P - 4
	Q = Q - 8
	goto k
m:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	n = i + base.I64_extend_i32_u(base.B2i32(52 < uint32(aX)))
	Y = 4
	goto n
c:
	if aB < -348 {
		e = float64(0)
		goto a
	}
	aa = y & 4294967295
	z = Y << (uint(aa) % 64)
	A = n << (uint(aa) % 64)
	aC = base.I32_wrap_i64(y)
	aD = 8
	S = d + aD
	T = 0
	*(*int32)(unsafe.Add(b, uint32(S)+12)) = T
	aY = base.I32_div_s(aB+348, aD)
	U = aY << 4
	aZ = int32(*(*int16)(unsafe.Add(b, uint32(U)+uint32(_consts[2]))))
	*(*int32)(unsafe.Add(b, uint32(S)+8)) = aZ
	aR = *(*int64)(unsafe.Add(b, uint32(U)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(b, uint32(S))) = aR
	a0 = int32(*(*int16)(unsafe.Add(b, uint32(U)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(b, uint32(d+28))) = a0
	ab = *(*int64)(unsafe.Add(b, uint32(d)+8))
	u = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if k == T-u {
		goto q
	}
	aE = 0 - (u + k)
	if uint32(aE) <= 7 {
		goto r
	}
	aF = T
	B = 0
s:
	if 19-h < aE {
		goto t
	}
	ac = z
u:
	C = 32
	ad = B * (A & 4294967295)
	ae = 2147483648
	D = B*int64(uint64(A)>>(uint(C)%64)) + int64(uint64(ad)>>(uint(C)%64)) + int64(uint64(ad&ae+ae)>>(uint(C)%64))
	E = ac
	aG = aF - aC - -64
v:
	a2 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if E == 0 {
		goto w
	}
	af = 9
x:
	f = 32
	ag = int64(uint64(D) >> (uint(f) % 64))
	o = 4294967295
	ah = ab & o
	ai = ag * ah
	aj = int64(uint64(ab) >> (uint(f) % 64))
	ak = D & o
	al = ak * aj
	F = int64(uint64(ai)>>(uint(f)%64)) + ag*aj + int64(uint64(al)>>(uint(f)%64)) + int64(uint64(ai&o+int64(uint64(ak*ah)>>(uint(f)%64))+al&o+2147483648)>>(uint(f)%64))
	if F == 0 {
		goto y
	}
	G = F
	H = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G < 0 {
		I = H
		goto d
	}
	am = 1
	G = G << (uint(am) % 64)
	H = H + am
	goto z
o:
	y = 64
	goto c
q:
	D = A
	E = z
	aG = 0 - aC
	goto v
r:
	aS = *(*int64)(unsafe.Add(b, uint32(Q-u<<3)))
	a1 = *(*int32)(unsafe.Add(b, uint32(P-u<<2)))
	aF = a1
	B = aS
	goto s
t:
	ac = z + 4
	goto u
w:
	af = 8
	goto x
d:
	an = I & 4294967295
	ao = (af + E) << (uint(an) % 64)
	ap = F << (uint(an) % 64)
	aH = aG + a2
	aI = base.I32_wrap_i64(I)
	V = aH - aI
	aJ = V + 1202
	if uint32(aJ) <= uint32(V+128) {
		goto A
	}
	aK = 0
B:
	if -1086 < V - -64 {
		goto C
	}
	c = aK
D:
	if 3 < uint32(c) {
		goto E
	}
	aq = base.I64_extend_i32_u(4 - c)
	J = int64(uint64(ap) >> (uint(aq) % 64))
	ar = ao>>(uint(aq)%64) + 9
	W = 60
F:
	aL = 4
	if uint32(aL) <= uint32(c) {
		goto G
	}
	aM = c
H:
	aN = 4
	if uint32(c) <= uint32(aN) {
		goto I
	}
	aO = c
J:
	aP = 1
	as = base.I64_extend_i32_u(W)
	at = -1
	l = aH + aM + aO - aI - c<<(uint(aP)%32) + 1198
	p = int64(uint64(J)>>(uint(as)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(W-aP))%64)+ar) <= uint64(J&(at<<(uint(as)%64)^at)<<3)))
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9007199254740992 <= uint64(p) {
		goto L
	}
	aQ = l - 1074
	if 971 < aQ {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if aQ < -1074 {
		e = float64(0)
		goto a
	}
	v = l
	q = p
	r = base.I64_extend_i32_u(l+1) << 52
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = q & 4503599627370496
	if base.B2i32(v-1074 < -1073)|base.B2i32(au != 0) == 0 {
		goto N
	}
	av = 0
	if au == av {
		goto O
	}
	aw = r
P:
	if v != 0 {
		goto Q
	}
	ax = aw
R:
	e = base.F64_reinterpret_i64(q&4503599627370495 | ax)
	goto a
y:
	I = 64
	goto d
A:
	aK = aJ
	goto B
C:
	c = 53
	goto D
E:
	J = ap
	ar = ao
	W = 64 - c
	goto F
G:
	aM = aL
	goto H
I:
	aO = aN
	goto J
L:
	l = l + 1
	p = int64(uint64(p) >> 1)
	goto K
N:
	v = v - 1
	q = q << 1
	r = r - 4503599627370496
	goto M
O:
	aw = av
	goto P
Q:
	ax = r
	goto R
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		ai = 45172928
		goto h
	}
	if uint32(ab) < 7372 {
		ai = 45144080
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
func Fn2778(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn708(m, r, z)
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
	Fn691(m, q, o, p, l, n)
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
	Z = Fn2677(m, d, e, 32, 0)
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
	Fn690(m, y, y)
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
	f = *(*int32)(unsafe.Add(b, _consts[5]))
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
	V = *(*int32)(unsafe.Add(b, _consts[5]))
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
	av = Fn2677(m, d, e, 2, 0)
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
	at = Fn2677(m, d, e, 128, 1)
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
	ar = Fn2677(m, d, e, 8, 0)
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
	ap = Fn2677(m, d, e, 4, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto b
l:
	ah = 46096207
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	J = 16
	aj = ai | J
	*(*uint8)(unsafe.Add(b, _consts[6])) = uint8(aj)
	m.StepsLeft = a - 1
	ak = Fn2677(m, d, e, J, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 46096207
	an = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	ao = an & 239
	*(*uint8)(unsafe.Add(b, _consts[6])) = uint8(ao)
	c = ak
	goto b
k:
	m.StepsLeft = a - 1
	af = Fn2678(m, d, e)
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
	ad = Fn2677(m, d, e, 16, 0)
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
	ab = Fn2678(m, d, e)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	goto b
q:
	ax = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	ay = Fn524(m, ax, 8422404, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn3175(m *base.Module, l0 int32, l1 int32) int32 {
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
	b7 = Fn5045(m, a4, G)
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
	l = Fn5042(m, r)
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
	n = Fn1396(m, l0, l, s, ah, ah)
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
	Fn4982(m, l)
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
	Fn4982(m, l)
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
	Fn4982(m, l)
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
	Fn1399(m, g)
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
	Fn1399(m, e)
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
	Fn1399(m, c)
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
	bD = Fn5045(m, az, R)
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
	bB = Fn5037(m, az, R)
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
	Fn1399(m, d)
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
	Fn1399(m, f)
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
	b5 = Fn5037(m, a4, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	H = b5
	goto D
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, a6, c, j, a7, g, F, a8, am, an, u, a9, ba, v, bb, ao int32
	var ap, w, bc, bd, aq, G, ar, n, H, be, as, bf, f, k, bg, bh int32
	var I, J, K, at, bi, au, o, x, bj, bk, L, N, O, av, bl, aw int32
	var p, ax, h, bm, y, ay, P, Q, R, bn, az, aA, S, aB, T, U int32
	var V, W, aC, bo, aD, q, X, bp, z, aE, Y, Z, aa, bq, aF, aG int32
	var ab, aH, ac, br, ad, ae, af, aI, bs, aJ, r, aK, l, bt, bu, aL int32
	var ag, aM, s, ah, bv, bw, aN, aO, A, bx, by, aP, aQ, bz, bA, aR int32
	var aS, B, bB, bC, d, i, bD, aT, t, bE, aU, ai, bF, bG, aj, bH int32
	var bI, bJ, bK, bL, bM, bN, aV, bO, bP, bQ, aW, bR, bS, bT, bU, C int32
	var aX, ak, bV, aY, bW, bX, aZ, a0, a1, a2, bY, bZ, a3, b0, b1, b2 int32
	var a4, b3, b4, b5, b6, b7, D, a5, b8, b9, ca, E, e int32
	_, _, _, _, _, _, _ = a9, bc, bt, bx, bB, bW, b8
	al = 0
	a6 = m.G0
	c = a6 - 96
	m.G0 = c
	if l0 == al {
		e = al
		goto c
	}
	j = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a7 <= 0 {
		d = j
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		d = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		d = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	switch a8 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		d = j
	case 3:
		goto y
	case 4:
		goto z
	}
b:
	m.StepsLeft = b - 1
	i = Fn5418(m, l0, l1, l2, c+92)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aT < t {
		goto A
	}
	if t <= 0 {
		goto B
	}
	if 178956970 < uint32(t) {
		goto C
	}
	aU = 1
	ai = int32(uint32(t+aU)>>(uint(aU)%32)) + t
D:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aj = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, bF, ai*12)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aj != 0 {
		goto E
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bI&2 == 0 {
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6061(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = d
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return e
g:
	d = 1
	goto b
z:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aP == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	aQ = Fn5098(m, aP, l3, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aQ == -5 {
		goto G
	}
	if 0 <= aQ {
		d = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	m.StepsLeft = b - 1
	bB = Fn5378(m, l0, aR, 504, 2, aS, l3, B, B, 9029964, c+32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = B
	goto b
y:
	v = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if v != 0 {
		goto H
	}
	aL = c + 92
	ag = 0
	if base.B2i32(l3 == ag)|base.B2i32(aL == ag) != 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aM == 58 {
		goto n
	}
	s = ag
	ah = aM
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto p
	}
	if ah != 58 {
		goto J
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+s+1))))
	if bw == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
h:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	bx = Fn5378(m, l0, aN, 515, 2, l3, aO, A, A, 9033520, c+48)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = A
	goto b
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	u = 0
	m.StepsLeft = b - 1
	a9 = Fn5378(m, l0, am, 528, 2, an, u, u, u, 9022720, c+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = u
	goto b
w:
	d = 0
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if bb == 1 {
		goto K
	}
	aq = c + 92
	G = 0
	if base.B2i32(l3 == G)|base.B2i32(aq == G) != 0 {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ar == 58 {
		goto o
	}
	n = G
	H = ar
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto q
	}
	if H != 58 {
		goto M
	}
	as = l3 + n + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	f = as
N:
	if f == 0 {
		goto O
	}
	h = v
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bm - 2 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	}
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	m.StepsLeft = b - 1
	bt = Fn5378(m, l0, l, 519, 2, l, l, l, l, 9038879, c+80)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
K:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	w = 0
	m.StepsLeft = b - 1
	bc = Fn5378(m, l0, ao, 529, 2, ap, w, w, w, 9025997, c - -64)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = w
	goto b
o:
	f = 0
	goto N
q:
	goto o
M:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+(l3+1)))))
	n = n + 1
	H = be
	goto L
O:
	k = v
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	switch bg - 2 {
	case 0:
		goto T
	default:
		goto e
	case 2:
		goto U
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != 0 {
		k = ax
		goto S
	}
	goto h
U:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	switch bj - 1 {
	case 0:
		goto f
	case 1:
		goto V
	default:
		goto e
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bh != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I == l3 {
		goto W
	}
	if I == 0 {
		goto X
	}
	if l3 == 0 {
		goto Y
	}
	J = I
	K = l3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if at != bi {
		goto aa
	}
	au = 1
	if at != 0 {
		J = J + au
		K = K + au
		goto Z
	}
	o = 1
i:
	if o == 0 {
		goto f
	}
	goto g
W:
	o = 1
	goto i
X:
	o = 0
	goto i
Y:
	o = 0
	goto i
aa:
	o = 0
	goto i
V:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bk != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if L == l3 {
		goto ab
	}
	if L == 0 {
		goto ac
	}
	if l3 == 0 {
		goto ad
	}
	N = L
	O = l3
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av != bl {
		goto af
	}
	aw = 1
	if av != 0 {
		N = N + aw
		O = O + aw
		goto ae
	}
	p = 1
j:
	if p != 0 {
		goto g
	}
	goto f
ab:
	p = 1
	goto j
ac:
	p = 0
	goto j
ad:
	p = 0
	goto j
af:
	p = 0
	goto j
d:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aK != 0 {
		h = aK
		goto P
	}
	goto h
R:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	switch bp - 1 {
	case 0:
		goto d
	case 1:
		goto ag
	default:
		goto e
	}
Q:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if base.B2i32(y == l3)|base.B2i32(ay <= 0) != 0 {
		goto r
	}
	if y == 0 {
		goto ah
	}
	if l3 == 0 {
		goto ai
	}
	P = y
	Q = l3
	R = ay - 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aA = bn - az
	if aA != 0 {
		aB = aA
		goto ak
	}
	if R == 0 {
		goto r
	}
	S = 1
	if az != 0 {
		P = P + S
		Q = Q + S
		R = R - S
		goto aj
	}
r:
	aB = 0
ak:
	T = aB
s:
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == f {
		goto al
	}
	if U == 0 {
		goto am
	}
	if f == 0 {
		goto an
	}
	V = U
	W = f
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aC != bo {
		goto ap
	}
	aD = 1
	if aC != 0 {
		V = V + aD
		W = W + aD
		goto ao
	}
	q = 1
k:
	if q == 0 {
		goto d
	}
	goto g
ah:
	T = -1
	goto s
ai:
	T = 1
	goto s
al:
	q = 1
	goto k
am:
	q = 0
	goto k
an:
	q = 0
	goto k
ap:
	q = 0
	goto k
ag:
	z = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if z == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if base.B2i32(z == l3)|base.B2i32(aE <= 0) != 0 {
		goto t
	}
	if z == 0 {
		goto aq
	}
	if l3 == 0 {
		goto ar
	}
	Y = z
	Z = l3
	aa = aE - 1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aG = bq - aF
	if aG != 0 {
		aH = aG
		goto at
	}
	if aa == 0 {
		goto t
	}
	ab = 1
	if aF != 0 {
		Y = Y + ab
		Z = Z + ab
		aa = aa - ab
		goto as
	}
t:
	aH = 0
at:
	ac = aH
u:
	if ac != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if ad == f {
		goto au
	}
	if ad == 0 {
		goto av
	}
	if f == 0 {
		goto aw
	}
	ae = ad
	af = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aI != bs {
		goto ay
	}
	aJ = 1
	if aI != 0 {
		ae = ae + aJ
		af = af + aJ
		goto ax
	}
	r = 1
l:
	if r != 0 {
		goto g
	}
	goto d
aq:
	ac = -1
	goto u
ar:
	ac = 1
	goto u
au:
	r = 1
	goto l
av:
	r = 0
	goto l
aw:
	r = 0
	goto l
ay:
	r = 0
	goto l
n:
	goto h
p:
	goto n
J:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s+(l3+1)))))
	s = s + 1
	ah = bv
	goto I
G:
	m.StepsLeft = b - 1
	Fn5375(m, l0)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = 0
	goto c
v:
	ak = aX + C*12
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	if i == 0 {
		E = C
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bV != 4 {
		E = C
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aY == 0 {
		goto az
	}
	a0 = aY
aA:
	a1 = 0
	m.StepsLeft = b - 1
	a2 = Fn5096(m, a0, a1, a1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(bZ+a3*12)+8)) = a2
	if a2 != 0 {
		E = a3
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b0&2 != 0 {
		goto aB
	}
	a4 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, a4, b3, b4, 23, a4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = d
	goto c
A:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = aT
	aX = bE
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = bU
	aX = aj
	goto v
F:
	aW = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, aW, bR, bS, 23, aW)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = d
	goto c
C:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bL&2 != 0 {
		goto aC
	}
	aV = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, aV, bO, bP, 23, aV)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = d
	goto c
B:
	ai = 10
	goto D
aC:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6061(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = d
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E + 1
	e = d
	goto c
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b6+b7*12)+8)) = D
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	m.StepsLeft = b - 1
	b8 = Fn5378(m, l0, i, 1, 2, a5, D, D, D, 9028223, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = ca
	goto m
az:
	m.StepsLeft = b - 1
	bW = Fn5374(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if aZ == 0 {
		goto aD
	}
	a0 = aZ
	goto aA
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6061(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn5938(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ax, w, ay, f, x, az, y, j, z, aA, aB, A, aC, B, k int32
	var C, aD, D, aE, aF, aG, aH, aI, E, aJ, aK, F, aL, aM, G, aN int32
	var H, l, I, aO, J, K, aP, aQ, aR, L, aS, aT, N, aU, aV, O int32
	var g, P, Q, aW, aX, R, aY, aZ, a0, S, n, T, a1, c, a2, U int32
	var a3, a4, V, a5, a6, a7, W, a8, a9, X, ba, Y, bb, bc, bd, Z int32
	var o, aa, be, ab, bf, ac, bg, p, ad, bh, bi, bj, bk, bl, bm, ae int32
	var bn, bo, af, q, ag, d, ah, ai, aj, ak, r, al, am, bp, an, bq int32
	var br, bs, s, ao, bt, ap, bu, bv, h, bw, bx, aq, t, ar, as, by int32
	var at, bz, bA, bB, bC, bD, au, u, bE, i, av, bF, bG, bH, bI, aw int32
	var bJ, bK, bL int32
	var e int64
	v = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ax == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5857(m, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if x != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if y != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if A != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != 0 {
		goto p
	}
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if S != 0 {
		goto r
	}
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bc == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bd <= 0 {
		goto b
	}
	Z = 0
	o = Z
	aa = Z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(be+o)))
	if ab == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5865(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ac = aa + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ac < bg {
		o = o + 4
		aa = ac
		goto t
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad != 0 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn5549(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn5547(m)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bl
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae != 0 {
		goto w
	}
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if af != 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn6035(m, x)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto i
j:
	j = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto k
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < aC {
		goto B
	}
	F = A
C:
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto m
B:
	B = 0
	k = B
	C = B
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	D = *(*int32)(unsafe.Add(a, uint32(aD+k)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = C + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if E < aJ {
		k = k + 4
		C = E
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	F = aK
	goto C
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < aN {
		goto E
	}
	N = G
F:
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto o
E:
	H = 0
	l = H
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	J = *(*int32)(unsafe.Add(a, uint32(aO+l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		goto H
	}
I:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = I + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if L < aS {
		l = l + 4
		I = L
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = aT
	goto F
H:
	m.StepsLeft = b - 1
	Fn6035(m, K)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto I
p:
	g = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto K
	}
L:
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if R != 0 {
		goto M
	}
N:
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if P != 0 {
		g = P
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto q
K:
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn5698(m, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto N
r:
	if 0 < S {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto s
O:
	n = 0
	T = v
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c = *(*int32)(unsafe.Add(a, uint32(a1+n)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if a2&1 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != 0 {
		goto R
	}
S:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if a7&2 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if W == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	Y = T + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if Y < bb {
		n = n + 4
		T = Y
		goto Q
	}
	goto P
R:
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn6035(m, X)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto U
u:
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto v
w:
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto x
y:
	q = af
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ai != 0 {
		goto X
	}
Y:
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h != 0 {
		goto Z
	}
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aw != 0 {
		goto ab
	}
f:
	bK = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if ah != 0 {
		d = ah
		goto W
	}
	if ag != 0 {
		q = ag
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto z
X:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < aj {
		goto ac
	}
	ap = ai
ad:
	bu = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bu].(func(*base.Module, int32))(m, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto Y
ac:
	ak = 0
	r = ak
	al = ak
	am = aj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(bp+r)))
	if an != 0 {
		goto af
	}
	s = am
ag:
	ao = al + 1
	if ao < s {
		r = r + 4
		al = ao
		am = s
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = bt
	goto ad
af:
	bq = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bq].(func(*base.Module, int32))(m, an)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	s = bs
	goto ag
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bw != 24 {
		i = h
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bx <= 0 {
		i = h
		goto g
	}
	aq = 0
	t = aq
	ar = h
	as = aq
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(by+t)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, bz)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	au = as + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if au < bE {
		t = t + 4
		ar = u
		as = au
		goto ah
	}
	i = u
g:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if av != 0 {
		goto ai
	}
aj:
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto aa
ai:
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto aj
ab:
	m.StepsLeft = b - 1
	Fn5150(m, aw, 2988)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, d6, d7, d8, bI, d9, ea, eb, ec, ed, ee, bJ, ef, F, eg, eh int32
	var ei, s, G, ej, d, ek, e, el, em, en, av, t, aw, bK, bL, ax int32
	var bM, ay, az, bN, aA, aB, bO, aC, aD, bP, bQ, bR, bS, aE, u, bT int32
	var bU, v, bV, bW, bX, bY, bZ, b0, aF, b1, b2, b3, eo, ep, eq, c int32
	var H, aG, er, es, b4, et, aH, eu, b5, b6, h, w, ev, ew, b7, ex int32
	var ey, x, ez, eA, b8, b9, ca, cb, g, aI, cc, cd, ce, cf, aJ, y int32
	var cg, I, J, i, ch, ci, j, k, cj, K, ck, cl, cm, cn, co, L int32
	var aK, aL, aM, N, cp, aN, aO, cq, O, cr, P, Q, aP, cs, ct, cu int32
	var cv, aQ, f, aR, l, n, o, cw, aS, cx, cy, cz, cA, cB, cC, aT int32
	var aU, cD, aV, cE, aW, cF, aX, cG, aY, cH, aZ, a0, cI, cJ, cK, R int32
	var S, T, U, z, V, cL, cM, cN, a1, cO, cP, cQ, a2, cR, W, X int32
	var Y, a3, cS, cT, cU, cV, a4, cW, cX, cY, cZ, c0, a5, c1, a6, a7 int32
	var Z, aa, A, c2, ab, c3, ac, ad, eB, a8, eC, c4, eD, c5, eE, a9 int32
	var c6, c7, ba, bb, c8, eF, c9, da, db, p, q, r, dc, B, bc, bd int32
	var be, dd, de, df, ae, bf, bg, bh, bi, C, dg, af, bj, dh, di, D int32
	var ag, ah, ai, aj, bk, bl, dj, dk, eG, dl, dm, dn, eH, eI, bm, do int32
	var eJ, dp, bn, eK, ak, bo, al, bp, dq, bq, dr, eL, eM, br, bs, ds int32
	var bt, eN, eO, bu, eP, eQ, dt, du, am, eR, an, bv, eS, dv, bw, dw int32
	var ao, eT, ap, bx, eU, dx, by, dy int32
	var eV, bz, eW, bA, dz, dA, dB, dC, aq, dD, eX, dE, eY, ar, dF, eZ int64
	var dG, e0, dH, bB, dI, E, dJ, e1, dK, bC, dL, e2, dM, e3, as, dN int64
	var e4, dO, e5, dP, dQ, bD, dR, dS, e6, e7, dT, e8, e9, at, dU, fa int64
	var fb, dV, fc, fd, dW, bE, dX, dY, fe, ff, dZ, bF, d0, fg, fh, d1 int64
	var fi, fj, au, d2, fk, fl, d3, fm, fn, d4, d5, bG int64
	bH = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d6 == bH {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)))
	eb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ea+eb<<2-4)))
	if ec == 0 {
		goto n
	}
	F = 0
	m.StepsLeft = b - 1
	Fn6445(m, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if l0 == 0 {
		goto o
	}
	s = l0
p:
	m.StepsLeft = b - 1
	G = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	em = Fn6514(m, e, l3)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t<<2-4)))
	bK = 0
	bL = 16
	ax = int32(uint32(aw) >> (uint(bL) % 32))
	if ax != 0 {
		goto q
	}
	bM = bK
r:
	if ax != 0 {
		goto s
	}
	ay = aw
t:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto u
	}
	bN = 0
v:
	if az != 0 {
		goto w
	}
	aA = ay
x:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto y
	}
	bO = 0
z:
	if aB != 0 {
		goto A
	}
	aC = aA
B:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto C
	}
	bP = 0
D:
	if aD != 0 {
		goto E
	}
	bQ = aC
F:
	bR = base.B2i32(aw != bK) | bM | bN | bO | bP + base.B2i32(1 < uint32(bQ))
	bS = 32
	aE = base.I32_rem_s(bR, bS)
	u = bS - bR
	if t <= 0 {
		goto d
	}
	if t != 1 {
		goto G
	}
	b1 = F
	b2 = F
H:
	b3 = av + b1<<2
	eo = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = int32(int64(eo<<(uint(u)%32)) | int64(b2))
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	ep = Fn6470(m, d, l2, u)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c < H {
		goto I
	}
	aG = c + 1
	m.StepsLeft = b - 1
	er = Fn6515(m, d, aG)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto b
	}
	b4 = (c-H)<<2 + 4
	if b4 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = aG
L:
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = eu + c<<2
	if c != 1 {
		goto M
	}
	bz = 0
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(b5-4)))
	w = aH - c
	m.StepsLeft = b - 1
	ev = Fn6515(m, s, w)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7 ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	x = c + 1
	m.StepsLeft = b - 1
	ez = Fn6515(m, G, x)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto b
	}
	if 0 < w {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	dn = 1
	if l1 == 0 {
		bm = dn
		goto e
	}
	m.StepsLeft = b - 1
	eH = Fn6472(m, l1, d, u)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		bm = dn
		goto e
	}
b:
	bm = 0
e:
	if l4 != 0 {
		goto Q
	}
f:
	if bm == 0 {
		goto R
	}
	if l0 != 0 {
		goto S
	}
T:
	if l1 != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return 1
m:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8417084)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bI = 0
	m.StepsLeft = b - 1
	Fn11752(m, 3, 103, bI, bI)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8417084)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bJ = 0
	m.StepsLeft = b - 1
	Fn11752(m, 3, 107, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	eh = Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	s = eh
	goto p
q:
	bM = bL
	goto r
s:
	ay = ax
	goto t
u:
	bN = 8
	goto v
w:
	aA = az
	goto x
y:
	bO = 4
	goto z
A:
	aC = aB
	goto B
C:
	bP = 2
	goto D
E:
	bQ = aD
	goto F
G:
	bT = 0 - aE
	bU = int32(uint32(bT)>>8) | bT
	v = av
	bV = F
	bW = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(bW) | int64(bX<<(uint(u)%32)))
	bY = v + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = int32(int64(int32(uint32(bX)>>(uint(aE)%32))&bU) | int64(bZ<<(uint(u)%32)))
	b0 = int32(uint32(bZ)>>(uint(aE)%32)) & bU
	aF = bV + 2
	if t&2147483646 != aF {
		v = v + 8
		bV = aF
		bW = b0
		goto W
	}
	if t&1 == 0 {
		goto d
	}
	b1 = aF
	b2 = b0
	goto H
I:
	aH = H
	goto L
J:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, et+H<<2, int32(0), b4)
	goto K
M:
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b5-8))))
	bz = eV
	goto N
O:
	b8 = 2
	b9 = 4
	ca = w << (uint(b8) % 32)
	cb = c & 3
	g = b6 + aH<<(uint(b8)%32) - b9
	aI = b6 + ca
	cc = ca + ey
	cd = bH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = g - 4
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if cf == h {
		i = -1
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if g == aI {
		goto Y
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(g-8))))
	bA = eW
Z:
	m.StepsLeft = b - 1
	y = Fn6451(m, cf, aJ, h)
	a = m.M
	b = m.StepsLeft
	dz = bz * base.I64_extend_i32_u(y)
	if uint64(dz) <= uint64(base.I64_extend_i32_u(aJ-y*h)<<32|bA) {
		i = y
		goto c
	}
	cg = 1
	I = aJ + h*(cg-y)
	J = y - cg
	dA = dz
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < uint32(h) {
		i = J
		goto c
	}
	dB = dA - bz
	if uint64(base.I64_extend_i32_u(I)<<32|bA) < uint64(dB) {
		I = I + h
		J = J - 1
		dA = dB
		goto aa
	}
	i = J
c:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = 0
	if c <= 0 {
		goto ab
	}
	if 4 <= uint32(c) {
		goto ac
	}
	aK = ch
	aL = ci
	aM = c
	dI = dC
ad:
	E = base.I64_extend_i32_u(i)
	N = 0
	dJ = dI
	cp = aM
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(aL+N))))
	dK = e1*E + dJ
	*(*uint32)(unsafe.Add(a, uint32(aK+N))) = uint32(dK)
	aN = N + 4
	bC = int64(uint64(dK) >> 32)
	aO = cp - 1
	if aO != 0 {
		N = aN
		dJ = bC
		cp = aO
		goto ae
	}
	if uint32(aM) < 4 {
		bD = bC
		goto g
	}
	cq = 0
	O = cq
	cr = cq
	dL = bC
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = O + (aK + aN)
	Q = O + (aL + aN)
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	dM = e2*E + dL
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(dM)
	aP = 4
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+aP))))
	as = 32
	dN = e3*E + int64(uint64(dM)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+aP))) = uint32(dN)
	cs = 8
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+cs))))
	dO = e4*E + int64(uint64(dN)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+cs))) = uint32(dO)
	ct = 12
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+ct))))
	dP = e5*E + int64(uint64(dO)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(P+ct))) = uint32(dP)
	dQ = int64(uint64(dP) >> (uint(as) % 64))
	cu = cr + aP
	if aO != cu {
		O = O + 16
		cr = cu
		dL = dQ
		goto af
	}
	bD = dQ
g:
	cv = base.I32_wrap_i64(bD)
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aQ+c<<2))) = cv
	f = aI - 4
	aR = 0
	if x <= aR {
		goto ah
	}
	if 4 <= uint32(x) {
		goto ai
	}
	S = f
	T = f
	U = aQ
	z = x
	V = aR
aj:
	if z&1 != 0 {
		goto ak
	}
	cO = S
	cP = T
	cQ = U
	a2 = V
	cR = z
al:
	if z == 1 {
		a6 = a2
		goto h
	}
	W = cO
	X = cP
	Y = cQ
	a3 = a2
	cS = cR
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	cU = cT - a3
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cU - cV
	a4 = 4
	cW = *(*int32)(unsafe.Add(a, uint32(X+a4)))
	cX = base.B2i32(uint32(cU) < uint32(cV)) + base.B2i32(uint32(cT) < uint32(a3))
	cY = cW - cX
	cZ = *(*int32)(unsafe.Add(a, uint32(Y+a4)))
	*(*int32)(unsafe.Add(a, uint32(W+a4))) = cY - cZ
	c0 = base.B2i32(uint32(cY) < uint32(cZ)) + base.B2i32(uint32(cW) < uint32(cX))
	a5 = 8
	c1 = cS - 2
	if c1 != 0 {
		W = W + a5
		X = X + a5
		Y = Y + a5
		a3 = c0
		cS = c1
		goto am
	}
	a6 = c0
h:
	a7 = a6
an:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if c <= 0 {
		goto i
	}
	aa = 0
	A = aa - a7
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(uint32(c) < uint32(b9)) == aa {
		goto ao
	}
	c6 = aa
ap:
	c7 = c6 << 2
	ba = c2 + c7
	bb = c7 + Z
	c8 = cb
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF & A
	c9 = 4
	da = c8 - 1
	if da != 0 {
		ba = ba + c9
		bb = bb + c9
		c8 = da
		goto aq
	}
i:
	dR = 0
	db = 0
	if c <= db {
		goto ar
	}
	if 4 <= uint32(c) {
		goto as
	}
	bf = f
	bg = f
	bh = Z
	bi = c
	dX = dR
at:
	dY = dX
	C = db
	dg = bi
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(bh+C))))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(bg+C))))
	dZ = fe + (dY + ff)
	*(*uint32)(unsafe.Add(a, uint32(bf+C))) = uint32(dZ)
	bF = int64(uint64(dZ) >> 32)
	af = C + 4
	bj = dg - 1
	if bj != 0 {
		dY = bF
		C = af
		dg = bj
		goto au
	}
	if uint32(bi) < 4 {
		bG = bF
		goto j
	}
	dh = 0
	di = dh
	d0 = bF
	D = dh
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = D + (bf + af)
	ah = D + (bh + af)
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	ai = D + (bg + af)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	d1 = fg + (d0 + fh)
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(d1)
	aj = 4
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ah+aj))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+aj))))
	au = 32
	d2 = fi + (fj + int64(uint64(d1)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+aj))) = uint32(d2)
	bk = 8
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bk))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bk))))
	d3 = fk + (fl + int64(uint64(d2)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bk))) = uint32(d3)
	bl = 12
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bl))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bl))))
	d4 = fm + (fn + int64(uint64(d3)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bl))) = uint32(d4)
	d5 = int64(uint64(d4) >> (uint(au) % 64))
	dj = di + aj
	if bj != dj {
		di = dj
		d0 = d5
		D = D + 16
		goto av
	}
	bG = d5
j:
	dk = base.I32_wrap_i64(bG)
aw:
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dk + eG
	dl = cc - 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = i - a7
	dm = cd + 1
	if dm != w {
		g = ce
		aI = f
		cc = dl
		cd = dm
		goto X
	}
	goto P
Y:
	bA = 0
	goto Z
ab:
	cv = 0
	goto ag
ac:
	aq = base.I64_extend_i32_u(i)
	j = ch
	k = ci
	cj = c
	dD = dC
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	dE = eX*aq + dD
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(dE)
	K = 4
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(k+K))))
	ar = 32
	dF = eY*aq + int64(uint64(dE)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+K))) = uint32(dF)
	ck = 8
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(k+ck))))
	dG = eZ*aq + int64(uint64(dF)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+ck))) = uint32(dG)
	cl = 12
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(k+cl))))
	dH = e0*aq + int64(uint64(dG)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+cl))) = uint32(dH)
	bB = int64(uint64(dH) >> (uint(ar) % 64))
	cm = 16
	cn = j + cm
	co = k + cm
	L = cj - K
	if uint32(K) <= uint32(L) {
		j = cn
		k = co
		cj = L
		dD = bB
		goto ax
	}
	if L == 0 {
		bD = bB
		goto g
	}
	aK = cn
	aL = co
	aM = L
	dI = bB
	goto ad
ah:
	a7 = 0
	goto an
ai:
	l = f
	n = f
	o = aQ
	cw = x
	aS = aR
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = cx - aS
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cy - cz
	cA = 4
	cB = *(*int32)(unsafe.Add(a, uint32(n+cA)))
	if uint32(cx) < uint32(aS) {
		goto az
	}
	cC = 0
aA:
	aT = cB + (cC - base.B2i32(uint32(cy) < uint32(cz)))
	aU = 4
	cD = *(*int32)(unsafe.Add(a, uint32(o+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+cA))) = aT - cD
	aV = 8
	cE = *(*int32)(unsafe.Add(a, uint32(n+aV)))
	aW = cE - base.B2i32(uint32(aT) < uint32(cD)) - base.B2i32(uint32(cB) < uint32(aT))
	cF = *(*int32)(unsafe.Add(a, uint32(o+aV)))
	*(*int32)(unsafe.Add(a, uint32(l+aV))) = aW - cF
	aX = 12
	cG = *(*int32)(unsafe.Add(a, uint32(n+aX)))
	aY = cG - base.B2i32(uint32(aW) < uint32(cF)) - base.B2i32(uint32(cE) < uint32(aW))
	cH = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	*(*int32)(unsafe.Add(a, uint32(l+aX))) = aY - cH
	aZ = base.B2i32(uint32(cG) < uint32(aY)) + base.B2i32(uint32(aY) < uint32(cH))
	a0 = 16
	cI = l + a0
	cJ = o + a0
	cK = n + a0
	R = cw - aU
	if uint32(aU) <= uint32(R) {
		l = cI
		n = cK
		o = cJ
		cw = R
		aS = aZ
		goto ay
	}
	if R == 0 {
		a6 = aZ
		goto h
	}
	S = cI
	T = cK
	U = cJ
	z = R
	V = aZ
	goto aj
az:
	cC = -1
	goto aA
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(T)))
	cM = cL - V
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cM - cN
	a1 = 4
	cO = S + a1
	cP = T + a1
	cQ = U + a1
	a2 = base.B2i32(uint32(cM) < uint32(cN)) + base.B2i32(uint32(cL) < uint32(V))
	cR = z - 1
	goto al
ao:
	ab = 0
	c3 = aa
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + Z
	ad = ab + c2
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB & A
	a8 = 4
	eC = *(*int32)(unsafe.Add(a, uint32(ad+a8)))
	*(*int32)(unsafe.Add(a, uint32(ac+a8))) = eC & A
	c4 = 8
	eD = *(*int32)(unsafe.Add(a, uint32(ad+c4)))
	*(*int32)(unsafe.Add(a, uint32(ac+c4))) = eD & A
	c5 = 12
	eE = *(*int32)(unsafe.Add(a, uint32(ad+c5)))
	*(*int32)(unsafe.Add(a, uint32(ac+c5))) = eE & A
	a9 = c3 + a8
	if c&2147483644 != a9 {
		ab = ab + 16
		c3 = a9
		goto aB
	}
	if cb == 0 {
		goto i
	}
	c6 = a9
	goto ap
ar:
	dk = 0
	goto aw
as:
	p = f
	q = f
	r = Z
	dc = c
	dS = dR
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	dT = e6 + (dS + e7)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(dT)
	B = 4
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(r+B))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(q+B))))
	at = 32
	dU = e8 + e9 + int64(uint64(dT)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+B))) = uint32(dU)
	bc = 8
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(r+bc))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(q+bc))))
	dV = fa + fb + int64(uint64(dU)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+bc))) = uint32(dV)
	bd = 12
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(r+bd))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(q+bd))))
	dW = fc + fd + int64(uint64(dV)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(p+bd))) = uint32(dW)
	bE = int64(uint64(dW) >> (uint(at) % 64))
	be = 16
	dd = p + be
	de = r + be
	df = q + be
	ae = dc - B
	if uint32(B) <= uint32(ae) {
		p = dd
		q = df
		r = de
		dc = ae
		dS = bE
		goto aC
	}
	if ae == 0 {
		bG = bE
		goto j
	}
	bf = dd
	bg = df
	bh = de
	bi = ae
	dX = bE
	goto at
Q:
	do = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if do != 0 {
		goto aD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dp = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dp
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(eK+dp<<2)))
	if uint32(bn) <= uint32(ak) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = bn - ak
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bo - al
	bp = 1
	dq = (bo - bp) & 15
	if al&bp == 0 {
		br = al
		bs = dq
		goto l
	}
	bq = 1
	dr = al - bq
	if bo&15 != bq {
		br = dr
		bs = dq - bq
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eM
	br = dr
	bs = 15
l:
	if bn == ak+bp {
		goto k
	}
	ds = br
	bt = bs
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt == 0 {
		goto aF
	}
	bu = bt - 1
aG:
	if bu != 0 {
		goto aH
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eQ
	dt = 15
aI:
	du = ds - 2
	if du != 0 {
		ds = du
		bt = dt
		goto aE
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ak
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = do - 1
	goto f
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eO
	bu = 15
	goto aG
aH:
	dt = bu - 1
	goto aI
R:
	m.StepsLeft = b
	return 0
S:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < am {
		goto aJ
	}
	dw = am
aK:
	if dw == 0 {
		goto aL
	}
aM:
	goto T
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = am
	bv = eR + am<<2 - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS != 0 {
		bw = an
		goto aO
	}
	dv = 1
	if dv < an {
		an = an - dv
		bv = bv - 4
		goto aN
	}
	bw = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	dw = bw
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aM
U:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ao {
		goto aP
	}
	dy = ao
aQ:
	if dy == 0 {
		goto aR
	}
aS:
	goto V
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = ao
	bx = eT + ao<<2 - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eU != 0 {
		by = ap
		goto aU
	}
	dx = 1
	if dx < ap {
		ap = ap - dx
		bx = bx - 4
		goto aT
	}
	by = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = by
	dy = by
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto aS
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, cm, fx, fy, fz, cn, fA, fB, co, cp, fC, fD, cq, fE, fF int32
	var fG, fH, fI, cr, fJ, N, cs, aw, O, q, fK, fL, z, ax, ay, az int32
	var fM, ct, fN, aA, P, cu, cv, cw, aB, cx, cy, aC, aD, cz, cA, aE int32
	var aF, cB, aG, aH, cC, aI, aJ, cD, cE, cF, cG, cH, cI, cJ, cK, fO int32
	var aK, cL, cM, aL, cN, aM, aN, cO, aO, aP, cP, aQ, aR, cQ, cR, aS int32
	var A, aT, cS, fP, aU, fQ, d, cT, fR, n, fS, h, fT, cU, fU, fV int32
	var r, aV, cV, cW, fW, f, Q, R, fX, fY, s, t, i, aW, aX, cX int32
	var cY, B, C, cZ, c0, aY, c1, c2, aZ, c3, c4, c5, c6, c7, a0, fZ int32
	var c8, c9, a1, da, a2, db, dc, dd, de, df, S, dg, f0, T, dh, di int32
	var a3, a4, U, dj, dk, f1, V, dl, dm, f2, W, dn, do, dp, dq, D int32
	var dr, f3, X, ds, a5, a6, Y, dt, du, f4, Z, dv, dw, f5, aa, dx int32
	var dy, dz, E, a7, f6, f7, dA, f8, f9, ga, gb, gc, u, a8, dB, dC int32
	var gd, g, ab, ac, ge, gf, v, w, j, a9, ba, dD, dE, F, G, dF int32
	var dG, bb, dH, dI, bc, dJ, dK, dL, dM, dN, bd, gg, dO, dP, be, dQ int32
	var bf, dR, dS, dT, dU, dV, ad, dW, gh, ae, dX, dY, bg, bh, af, dZ int32
	var d0, gi, ag, d1, d2, gj, ah, d3, d4, d5, d6, H, d7, gk, ai, d8 int32
	var bi, bj, aj, d9, ea, gl, ak, eb, ec, gm, al, ed, ee, ef, I, bk int32
	var gn, gp, eg, gq, gr, gs, gt, eh, gu, gv, ei, gw, gx, gy, o, ej int32
	var gz, ek, bl, gA, am, bm, an, bn, el, bo, em, gB, gC, bp, bq, en int32
	var br, gD, gE, bs, gF, gG, eo, ep, gH, gI, gJ, eq, gK, J, gL, gM int32
	var er, gN, ao, es, ap, aq, x, gO, gP, bt, gQ, K, bu, et, bv, gR int32
	var c, eu, gS, l, gT, p, gU, ar, gV, ev, gW, gX, bw, bx, by, gY int32
	var ew, gZ, bz, as, ex, ey, ez, bA, eA, eB, bB, bC, eC, eD, bD, bE int32
	var eE, bF, bG, eF, bH, bI, eG, eH, eI, eJ, eK, eL, eM, eN, g0, bJ int32
	var eO, eP, bK, eQ, bL, bM, eR, bN, bO, eS, bP, bQ, eT, eU, bR, g1 int32
	var g2, eV, g3, g4, g5, g6, g7, bS, bT, bU, g8, eW, g9, bV, at, eX int32
	var eY, eZ, bW, e0, e1, bX, bY, e2, e3, bZ, b0, e4, b1, b2, e5, b3 int32
	var b4, e6, e7, e8, e9, fa, fb, fc, fd, ha, b5, fe, ff, b6, fg, b7 int32
	var b8, fh, b9, ca, fi, cb, cc, fj, fk, cd, hb, hc, fl, hd, he, hf int32
	var hg, fm, hh, hi, hj, hk, hl, hm, hn, ho, fn, hp, hq, fo, hr, hs int32
	var ht, k, fp, hu, fq, ce, hv, au, cf, av, cg, fr, ch, fs, hw, hx int32
	var ci, cj, ft, ck, hy, hz, cl, hA, hB, fu, fv, hC, hD, hE, fw, hF int32
	var L, hG, hH int32
	e = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if cm != 0 {
		goto k
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if fx&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436496)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cn = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 786689, cn, cn)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fB == y {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436496)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 101, cq, cq)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if fF&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	hG = m.T0[cm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	m.StepsLeft = b
	return hG
E:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(cp == 0)|base.B2i32(co == cp) != 0 {
		goto l
	}
	goto F
G:
	fG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if fG == 406 {
		goto H
	}
	if l3 == 0 {
		goto I
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	es = 4
	if base.B2i32(uint32(ao) < uint32(es))|base.B2i32(ao&252 == es) == 0 {
		goto d
	}
	ap = ao & 1
	aq = 0
	x = ao & 254
	if base.B2i32(ap == aq)|base.B2i32(base.B2i32(x == aq)|base.B2i32(x == 4) == aq) == aq {
		goto d
	}
	if x == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bt = Fn8077(m, l0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	K = base.I32_div_s(bt+7, int32(8))
	bu = 1
	if x == 2 {
		goto K
	}
	et = K<<(uint(bu)%32) | bu
L:
	if et != l3 {
		goto d
	}
	if l4 != 0 {
		c = l4
		eu = e
		goto m
	}
	m.StepsLeft = b - 1
	bv = Fn6441(m)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if bv != 0 {
		c = bv
		eu = bv
		goto m
	}
	L = 0
e:
	m.StepsLeft = b
	return L
H:
	if l3 == 0 {
		goto M
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cs = 4
	if base.B2i32(uint32(N) < uint32(cs))|base.B2i32(N&252 == cs) == 0 {
		goto f
	}
	aw = N & 1
	O = 0
	q = N & 254
	if base.B2i32(aw == O)|base.B2i32(base.B2i32(q == O)|base.B2i32(q == 4) == O) == O {
		goto f
	}
	if q == 0 {
		goto N
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	az = ay - 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if fM&4 != 0 {
		goto O
	}
	if ay == 0 {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = *(*int32)(unsafe.Add(a, uint32(fO+az<<2)))
	cL = 0
	cM = 16
	aL = int32(uint32(aK) >> (uint(cM) % 32))
	if aL != 0 {
		goto Q
	}
	cN = cL
R:
	if aL != 0 {
		goto S
	}
	aM = aK
T:
	aN = int32(uint32(aM) >> 8)
	if aN != 0 {
		goto U
	}
	cO = 0
V:
	if aN != 0 {
		goto W
	}
	aO = aM
X:
	aP = int32(uint32(aO) >> 4)
	if aP != 0 {
		goto Y
	}
	cP = 0
Z:
	if aP != 0 {
		goto aa
	}
	aQ = aO
ab:
	aR = int32(uint32(aQ) >> 2)
	if aR != 0 {
		goto ac
	}
	cQ = 0
ad:
	if aR != 0 {
		goto ae
	}
	cR = aQ
af:
	aS = az<<5 | base.B2i32(aK != cL) | cN | cO | cP | cQ + base.B2i32(1 < uint32(cR))
n:
	A = base.I32_div_s(aS+7, int32(8))
	aT = 1
	if q == 2 {
		goto ag
	}
	cS = A<<(uint(aT)%32) | aT
ah:
	if l3 != cS {
		goto f
	}
	if l4 != 0 {
		d = l4
		cT = 0
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aU = Fn6440(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if aU != 0 {
		d = aU
		cT = aU
		goto o
	}
	J = 0
g:
	m.StepsLeft = b
	return J
M:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436437)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cr = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 100, cr, cr)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	J = 0
	goto g
f:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436437)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eq = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, eq, eq)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	J = 0
	goto g
N:
	if l3 != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	fK = Fn8080(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	J = fK
	goto g
O:
	ct = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 0 < ct {
		goto ai
	}
	cJ = ax
aj:
	if ay != 0 {
		goto ak
	}
	cK = 0
al:
	aS = cK
	goto n
ai:
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = fN
	P = az
	cu = ax
	cv = ct
	cw = ax
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto an
	}
	aB = -1
ao:
	cx = 0
	cy = 16
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	aD = int32(uint32(aC) >> (uint(cy) % 32))
	if aD != 0 {
		goto ap
	}
	cz = cx
aq:
	cA = 0
	if aD != 0 {
		goto ar
	}
	aE = aC
as:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto at
	}
	cB = cA
au:
	if aF != 0 {
		goto av
	}
	aG = aE
aw:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto ax
	}
	cC = 0
ay:
	if aH != 0 {
		goto az
	}
	aI = aG
aA:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto aB
	}
	cD = 0
aC:
	if aJ != 0 {
		goto aD
	}
	cE = aI
aE:
	if P != 0 {
		goto aF
	}
	cF = cz | base.B2i32(aC != cA) | cB | cC | cD + base.B2i32(1 < uint32(cE))
aG:
	cG = (aB^-1)&32 + cu + cF
	cH = 1
	cI = cv - cH
	if cI != 0 {
		aA = aA + 4
		P = P - cH
		cu = cG
		cv = cI
		cw = aB
		goto am
	}
	cJ = cG
	goto aj
an:
	aB = cw
	goto ao
ap:
	cz = cy
	goto aq
ar:
	aE = aD
	goto as
at:
	cB = 8
	goto au
av:
	aG = aF
	goto aw
ax:
	cC = 4
	goto ay
az:
	aI = aH
	goto aA
aB:
	cD = 2
	goto aC
aD:
	cE = aJ
	goto aE
aF:
	cF = cx
	goto aG
ak:
	cK = cJ
	goto al
P:
	aS = 0
	goto n
Q:
	cN = cM
	goto R
S:
	aM = aL
	goto T
U:
	cO = 8
	goto V
W:
	aO = aN
	goto X
Y:
	cP = 4
	goto Z
aa:
	aQ = aP
	goto ab
ac:
	cQ = 2
	goto ad
ae:
	cR = aR
	goto af
ag:
	cS = A + aT
	goto ah
o:
	m.StepsLeft = b - 1
	Fn6445(m, d)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn6447(m, d)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6447(m, d)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if h == 0 {
		o = e
		goto c
	}
	cU = l2 + 1
	m.StepsLeft = b - 1
	fU = Fn6519(m, cU, A, n)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU == 0 {
		o = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = 0
	if r != 0 {
		goto aH
	}
	cV = aV
aI:
	if cV == 0 {
		goto aJ
	}
	fW = m.G0
	f = fW - 16
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if fX&4 == 0 {
		goto aK
	}
aL:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < t {
		goto aM
	}
	i = t
aN:
	if i <= 0 {
		S = aV
		goto aO
	}
	aW = R
	aX = Q
	cX = i
	cY = aV
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aW)))
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	cZ = B ^ C
	c0 = 31
	aY = (B - C ^ C | cZ ^ B) >> (uint(c0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	c1 = -1
	c2 = aY ^ c1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c2
	aZ = (C ^ (B ^ (C - B) | cZ)) >> (uint(c0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ
	c3 = aZ ^ c1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c3
	c4 = 1
	c5 = c3&(aY|cY&c2) | aZ&c4
	c6 = 4
	c7 = cX - c4
	if c7 != 0 {
		aW = aW + c6
		aX = aX + c6
		cX = c7
		cY = c5
		goto aP
	}
	S = c5
aO:
	if s <= t {
		D = S
		goto p
	}
	dg = s - i
	if dg&1 != 0 {
		goto aQ
	}
	a3 = S
	a4 = i
aR:
	if dg == 1 {
		D = a3
		goto p
	}
	U = R + a4<<2
	dj = s - a4
	dk = a3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f1 != 0 {
		goto aT
	}
	V = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	dl = -1
	dm = V ^ dl
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dm
	f2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f2 != 0 {
		goto aV
	}
	W = dl
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	dn = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dn
	do = 1
	dp = dn&do | W&(dm&do|dk&V)
	dq = dj - 2
	if dq != 0 {
		U = U + 8
		dj = dq
		dk = dp
		goto aS
	}
	D = dp
p:
	if t <= s {
		E = D
		goto h
	}
	dr = t - i
	if dr&1 != 0 {
		goto aX
	}
	a5 = i
	a6 = D
aY:
	if dr == 1 {
		E = a6
		goto h
	}
	Y = Q + a5<<2
	dt = t - a5
	du = a6
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if f4 != 0 {
		goto a0
	}
	Z = -1
a1:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	dv = -1
	dw = Z ^ dv
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dw
	f5 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if f5 != 0 {
		goto a2
	}
	aa = dv
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	dx = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dx
	dy = dx | aa&(dw|du&Z)
	dz = dt - 2
	if dz != 0 {
		Y = Y + 8
		dt = dz
		du = dy
		goto aZ
	}
	E = dy
h:
	a7 = E
q:
	if 0 <= a7 {
		goto a4
	}
	if q == 2 {
		goto a5
	}
	m.StepsLeft = b - 1
	gb = Fn6519(m, cU+A, A, h)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb == 0 {
		o = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = 0
	if u != 0 {
		goto a6
	}
	dB = a8
a7:
	if dB == 0 {
		goto a8
	}
	gd = m.G0
	g = gd - 16
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ge&4 == 0 {
		goto a9
	}
ba:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v < w {
		goto bb
	}
	j = w
bc:
	if j <= 0 {
		ad = a8
		goto bd
	}
	a9 = ac
	ba = ab
	dD = j
	dE = a8
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	dF = F ^ G
	dG = 31
	bb = (F - G ^ G | dF ^ F) >> (uint(dG) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bb
	dH = -1
	dI = bb ^ dH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dI
	bc = (G ^ (F ^ (G - F) | dF)) >> (uint(dG) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bc
	dJ = bc ^ dH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dJ
	dK = 1
	dL = dJ&(bb|dE&dI) | bc&dK
	dM = 4
	dN = dD - dK
	if dN != 0 {
		a9 = a9 + dM
		ba = ba + dM
		dD = dN
		dE = dL
		goto be
	}
	ad = dL
bd:
	if v <= w {
		H = ad
		goto r
	}
	dW = v - j
	if dW&1 != 0 {
		goto bf
	}
	bg = ad
	bh = j
bg:
	if dW == 1 {
		H = bg
		goto r
	}
	af = ac + bh<<2
	dZ = v - bh
	d0 = bg
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if gi != 0 {
		goto bi
	}
	ag = -1
bj:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	d1 = -1
	d2 = ag ^ d1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d2
	gj = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if gj != 0 {
		goto bk
	}
	ah = d1
bl:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ah
	d3 = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d3
	d4 = 1
	d5 = d3&d4 | ah&(d2&d4|d0&ag)
	d6 = dZ - 2
	if d6 != 0 {
		af = af + 8
		dZ = d6
		d0 = d5
		goto bh
	}
	H = d5
r:
	if w <= v {
		I = H
		goto i
	}
	d7 = w - j
	if d7&1 != 0 {
		goto bm
	}
	bi = j
	bj = H
bn:
	if d7 == 1 {
		I = bj
		goto i
	}
	aj = ab + bi<<2
	d9 = w - bi
	ea = bj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if gl != 0 {
		goto bp
	}
	ak = -1
bq:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	eb = -1
	ec = ak ^ eb
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ec
	gm = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if gm != 0 {
		goto br
	}
	al = eb
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	ed = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ed
	ee = ed | al&(ec|ea&ak)
	ef = d9 - 2
	if ef != 0 {
		aj = aj + 8
		d9 = ef
		ea = ee
		goto bo
	}
	I = ee
i:
	bk = I
s:
	if 0 <= bk {
		goto bt
	}
	if q != 6 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gr <= 0 {
		goto bu
	}
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	eh = gt & 1
bv:
	if eh == aw {
		goto t
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436437)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, ei, ei)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	o = e
c:
	if d != 0 {
		goto bw
	}
u:
	m.StepsLeft = b - 1
	Fn6444(m, cT)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	J = o
	goto g
aH:
	cV = n
	goto aI
aJ:
	cW = 0
	a7 = base.B2i32(r == cW) - base.B2i32(n == cW)
	goto q
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c8 = a0 - fZ
	if c8 != 0 {
		E = c8
		goto h
	}
	c9 = a0<<2 - 4
	a1 = c9 + Q
	da = a0 + 1
	a2 = R + c9
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = da - 1
	if db <= 0 {
		goto bz
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a1)))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)))
	de = 4
	if dd == dc {
		a1 = a1 - de
		da = db
		a2 = a2 - de
		goto by
	}
	if uint32(dc) < uint32(dd) {
		goto bA
	}
	df = -1
bB:
	E = df
	goto h
aK:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if fY&4 == 0 {
		goto bx
	}
	goto aL
aM:
	i = s
	goto aN
bz:
	a7 = 0
	goto q
bA:
	df = 1
	goto bB
aQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(R+i<<2)))
	if f0 != 0 {
		goto bC
	}
	T = -1
bD:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	dh = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dh
	di = 1
	a3 = dh&di | T&S
	a4 = i + di
	goto aR
bC:
	T = 0
	goto bD
aT:
	V = 0
	goto aU
aV:
	W = 0
	goto aW
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(Q+i<<2)))
	if f3 != 0 {
		goto bE
	}
	X = -1
bF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	ds = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ds
	a5 = i + 1
	a6 = ds | X&D
	goto aY
bE:
	X = 0
	goto bF
a0:
	Z = 0
	goto a1
a2:
	aa = 0
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436437)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dA = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, dA, dA)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	o = e
	goto c
v:
	o = 1
	goto c
a5:
	m.StepsLeft = b - 1
	f9 = Fn6939(m, l0, l1, n, aw, d)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 != 0 {
		goto v
	}
	o = e
	goto c
a6:
	dB = h
	goto a7
a8:
	dC = 0
	bk = base.B2i32(u == dC) - base.B2i32(h == dC)
	goto s
bG:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dO = bd - gg
	if dO != 0 {
		I = dO
		goto i
	}
	dP = bd<<2 - 4
	be = dP + ab
	dQ = bd + 1
	bf = ac + dP
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ - 1
	if dR <= 0 {
		goto bI
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	dT = *(*int32)(unsafe.Add(a, uint32(bf)))
	dU = 4
	if dT == dS {
		be = be - dU
		dQ = dR
		bf = bf - dU
		goto bH
	}
	if uint32(dS) < uint32(dT) {
		goto bJ
	}
	dV = -1
bK:
	I = dV
	goto i
a9:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gf&4 == 0 {
		goto bG
	}
	goto ba
bb:
	j = v
	goto bc
bI:
	bk = 0
	goto s
bJ:
	dV = 1
	goto bK
bf:
	gh = *(*int32)(unsafe.Add(a, uint32(ac+j<<2)))
	if gh != 0 {
		goto bL
	}
	ae = -1
bM:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	dX = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dX
	dY = 1
	bg = dX&dY | ae&ad
	bh = j + dY
	goto bg
bL:
	ae = 0
	goto bM
bi:
	ag = 0
	goto bj
bk:
	ah = 0
	goto bl
bm:
	gk = *(*int32)(unsafe.Add(a, uint32(ab+j<<2)))
	if gk != 0 {
		goto bN
	}
	ai = -1
bO:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	d8 = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d8
	bi = j + 1
	bj = d8 | ai&H
	goto bn
bN:
	ai = 0
	goto bO
bp:
	ak = 0
	goto bq
br:
	al = 0
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436437)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	eg = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, eg, eg)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	o = e
	goto c
t:
	m.StepsLeft = b - 1
	gx = Fn8081(m, l0, l1, n, h, d)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 0 {
		goto v
	}
	o = e
	goto c
bu:
	eh = 0
	goto bv
bw:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ej != 0 {
		goto bP
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ek = gz - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ek
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(gA+ek<<2)))
	if uint32(bl) <= uint32(am) {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bl - am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm - an
	bn = 1
	el = (bm - bn) & 15
	if an&bn == 0 {
		bp = an
		bq = el
		goto x
	}
	bo = 1
	em = an - bo
	if bm&15 != bo {
		bp = em
		bq = el - bo
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gC
	bp = em
	bq = 15
x:
	if bl == am+bn {
		goto w
	}
	en = bp
	br = bq
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 0 {
		goto bR
	}
	bs = br - 1
bS:
	if bs != 0 {
		goto bT
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gG
	eo = 15
bU:
	ep = en - 2
	if ep != 0 {
		en = ep
		br = eo
		goto bQ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	goto u
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ej - 1
	goto u
bR:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gE
	bs = 15
	goto bS
bT:
	eo = bs - 1
	goto bU
I:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436466)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	er = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 100, er, er)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	L = 0
	goto e
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436466)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	fw = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, fw, fw)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	L = 0
	goto e
J:
	if l3 != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	gO = Fn8080(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	L = gO
	goto e
K:
	et = K + bu
	goto L
m:
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if ar == 0 {
		k = e
		goto b
	}
	ev = l2 + 1
	m.StepsLeft = b - 1
	gW = Fn6519(m, ev, K, l)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		k = e
		goto b
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = bx - 1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gY&4 != 0 {
		goto bV
	}
	if bx == 0 {
		goto bW
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g0+by<<2)))
	eO = 0
	eP = 16
	bK = int32(uint32(bJ) >> (uint(eP) % 32))
	if bK != 0 {
		goto bX
	}
	eQ = eO
bY:
	if bK != 0 {
		goto bZ
	}
	bL = bJ
b0:
	bM = int32(uint32(bL) >> 8)
	if bM != 0 {
		goto b1
	}
	eR = 0
b2:
	if bM != 0 {
		goto b3
	}
	bN = bL
b4:
	bO = int32(uint32(bN) >> 4)
	if bO != 0 {
		goto b5
	}
	eS = 0
b6:
	if bO != 0 {
		goto b7
	}
	bP = bN
b8:
	bQ = int32(uint32(bP) >> 2)
	if bQ != 0 {
		goto b9
	}
	eT = 0
ca:
	if bQ != 0 {
		goto cb
	}
	eU = bP
cc:
	bR = by<<5 | base.B2i32(bJ != eO) | eQ | eR | eS | eT + base.B2i32(1 < uint32(eU))
y:
	if bt < bR {
		goto cd
	}
	if x == 2 {
		goto ce
	}
	m.StepsLeft = b - 1
	g6 = Fn6519(m, ev+K, K, p)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		k = e
		goto b
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = bT - 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if g8&4 != 0 {
		goto cf
	}
	if bT == 0 {
		goto cg
	}
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ha+bU<<2)))
	fe = 0
	ff = 16
	b6 = int32(uint32(b5) >> (uint(ff) % 32))
	if b6 != 0 {
		goto ch
	}
	fg = fe
ci:
	if b6 != 0 {
		goto cj
	}
	b7 = b5
ck:
	b8 = int32(uint32(b7) >> 8)
	if b8 != 0 {
		goto cl
	}
	fh = 0
cm:
	if b8 != 0 {
		goto cn
	}
	b9 = b7
co:
	ca = int32(uint32(b9) >> 4)
	if ca != 0 {
		goto cp
	}
	fi = 0
cq:
	if ca != 0 {
		goto cr
	}
	cb = b9
cs:
	cc = int32(uint32(cb) >> 2)
	if cc != 0 {
		goto ct
	}
	fj = 0
cu:
	if cc != 0 {
		goto cv
	}
	fk = cb
cw:
	cd = bU<<5 | base.B2i32(b5 != fe) | fg | fh | fi | fj + base.B2i32(1 < uint32(fk))
z:
	if bt < cd {
		goto cx
	}
	if x != 6 {
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if he == 0 {
		goto cy
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+136))
	m.StepsLeft = b - 1
	hk = m.T0[hj].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ar, p, l, c)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		k = e
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if hm <= 0 {
		goto cz
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ar)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	fn = ho & 1
cA:
	if fn == ap {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436466)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	fo = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, fo, fo)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	k = e
b:
	if c != 0 {
		goto cB
	}
A:
	m.StepsLeft = b - 1
	Fn6444(m, eu)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	L = k
	goto e
bV:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < ew {
		goto cC
	}
	eM = bw
cD:
	if bx != 0 {
		goto cE
	}
	eN = 0
cF:
	bR = eN
	goto y
cC:
	gZ = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = gZ
	as = by
	ex = bw
	ey = ew
	ez = bw
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		goto cH
	}
	bA = -1
cI:
	eA = 0
	eB = 16
	bB = *(*int32)(unsafe.Add(a, uint32(bz)))
	bC = int32(uint32(bB) >> (uint(eB) % 32))
	if bC != 0 {
		goto cJ
	}
	eC = eA
cK:
	eD = 0
	if bC != 0 {
		goto cL
	}
	bD = bB
cM:
	bE = int32(uint32(bD) >> 8)
	if bE != 0 {
		goto cN
	}
	eE = eD
cO:
	if bE != 0 {
		goto cP
	}
	bF = bD
cQ:
	bG = int32(uint32(bF) >> 4)
	if bG != 0 {
		goto cR
	}
	eF = 0
cS:
	if bG != 0 {
		goto cT
	}
	bH = bF
cU:
	bI = int32(uint32(bH) >> 2)
	if bI != 0 {
		goto cV
	}
	eG = 0
cW:
	if bI != 0 {
		goto cX
	}
	eH = bH
cY:
	if as != 0 {
		goto cZ
	}
	eI = eC | base.B2i32(bB != eD) | eE | eF | eG + base.B2i32(1 < uint32(eH))
c0:
	eJ = (bA^-1)&32 + ex + eI
	eK = 1
	eL = ey - eK
	if eL != 0 {
		bz = bz + 4
		as = as - eK
		ex = eJ
		ey = eL
		ez = bA
		goto cG
	}
	eM = eJ
	goto cD
cH:
	bA = ez
	goto cI
cJ:
	eC = eB
	goto cK
cL:
	bD = bC
	goto cM
cN:
	eE = 8
	goto cO
cP:
	bF = bE
	goto cQ
cR:
	eF = 4
	goto cS
cT:
	bH = bG
	goto cU
cV:
	eG = 2
	goto cW
cX:
	eH = bI
	goto cY
cZ:
	eI = eA
	goto c0
cE:
	eN = eM
	goto cF
bW:
	bR = 0
	goto y
bX:
	eQ = eP
	goto bY
bZ:
	bL = bK
	goto b0
b1:
	eR = 8
	goto b2
b3:
	bN = bM
	goto b4
b5:
	eS = 4
	goto b6
b7:
	bP = bO
	goto b8
b9:
	eT = 2
	goto ca
cb:
	eU = bQ
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436466)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	eV = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, eV, eV)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	k = e
	goto b
B:
	k = 1
	goto b
ce:
	m.StepsLeft = b - 1
	g4 = Fn6939(m, l0, l1, l, ap, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 != 0 {
		goto B
	}
	k = e
	goto b
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < eW {
		goto c1
	}
	fc = bS
c2:
	if bT != 0 {
		goto c3
	}
	fd = 0
c4:
	cd = fd
	goto z
c1:
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = g9
	at = bU
	eX = bS
	eY = eW
	eZ = bS
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto c6
	}
	bW = -1
c7:
	e0 = 0
	e1 = 16
	bX = *(*int32)(unsafe.Add(a, uint32(bV)))
	bY = int32(uint32(bX) >> (uint(e1) % 32))
	if bY != 0 {
		goto c8
	}
	e2 = e0
c9:
	e3 = 0
	if bY != 0 {
		goto da
	}
	bZ = bX
db:
	b0 = int32(uint32(bZ) >> 8)
	if b0 != 0 {
		goto dc
	}
	e4 = e3
dd:
	if b0 != 0 {
		goto de
	}
	b1 = bZ
df:
	b2 = int32(uint32(b1) >> 4)
	if b2 != 0 {
		goto dg
	}
	e5 = 0
dh:
	if b2 != 0 {
		goto di
	}
	b3 = b1
dj:
	b4 = int32(uint32(b3) >> 2)
	if b4 != 0 {
		goto dk
	}
	e6 = 0
dl:
	if b4 != 0 {
		goto dm
	}
	e7 = b3
dn:
	if at != 0 {
		goto do
	}
	e8 = e2 | base.B2i32(bX != e3) | e4 | e5 | e6 + base.B2i32(1 < uint32(e7))
dp:
	e9 = (bW^-1)&32 + eX + e8
	fa = 1
	fb = eY - fa
	if fb != 0 {
		bV = bV + 4
		at = at - fa
		eX = e9
		eY = fb
		eZ = bW
		goto c5
	}
	fc = e9
	goto c2
c6:
	bW = eZ
	goto c7
c8:
	e2 = e1
	goto c9
da:
	bZ = bY
	goto db
dc:
	e4 = 8
	goto dd
de:
	b1 = b0
	goto df
dg:
	e5 = 4
	goto dh
di:
	b3 = b2
	goto dj
dk:
	e6 = 2
	goto dl
dm:
	e7 = b4
	goto dn
do:
	e8 = e0
	goto dp
c3:
	fd = fc
	goto c4
cg:
	cd = 0
	goto z
ch:
	fg = ff
	goto ci
cj:
	b7 = b6
	goto ck
cl:
	fh = 8
	goto cm
cn:
	b9 = b8
	goto co
cp:
	fi = 4
	goto cq
cr:
	cb = ca
	goto cs
ct:
	fj = 2
	goto cu
cv:
	fk = cc
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436466)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	fl = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, fl, fl)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	k = e
	goto b
j:
	m.StepsLeft = b - 1
	hs = Fn8081(m, l0, l1, l, p, c)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		k = e
		goto b
	}
	goto B
cy:
	if ap == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8436466)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	fm = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 102, fm, fm)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	k = e
	goto b
cz:
	fn = 0
	goto cA
cB:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fp != 0 {
		goto dq
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fq = hu - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fq
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(hv+fq<<2)))
	if uint32(ce) <= uint32(au) {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = ce - au
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf - av
	cg = 1
	fr = (cf - cg) & 15
	if av&cg == 0 {
		ci = av
		cj = fr
		goto D
	}
	ch = 1
	fs = av - ch
	if cf&15 != ch {
		ci = fs
		cj = fr - ch
		goto D
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hx
	ci = fs
	cj = 15
D:
	if ce == au+cg {
		goto C
	}
	ft = ci
	ck = cj
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == 0 {
		goto ds
	}
	cl = ck - 1
dt:
	if cl != 0 {
		goto du
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hB
	fu = 15
dv:
	fv = ft - 2
	if fv != 0 {
		ft = fv
		ck = fu
		goto dr
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	goto A
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fp - 1
	goto A
ds:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hz
	cl = 15
	goto dt
du:
	fu = cl - 1
	goto dv
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bh, k, ak, bi, bj, e, c, t, al, am, bk, l, bl, G, an, ao int32
	var H, u, I, J, ap, aq, K, ar, as, at, au, av, aw, bm, bn, bo int32
	var ax, ay, v, L, f, az, aA, g, aB, h, aC, w, bp, aD, bq, aE int32
	var br, aF, bs, x, N, aG, aH, y, aI, aJ, bt, O, aK, aL, j, P int32
	var Q, aM, aN, aO, R, S, z, aP, A, B, T, n, o, U, C, D int32
	var aQ, aR, p, E, bu, q, aS, V, aT, aU, bv, W, r, bw, X, Y int32
	var aV, aW, aX, Z, aY, aa, ab, aZ, ac, a0, a1, bx, a2, a3, a4, i int32
	var a5, a6, ad, a7, a8, d, by, bz, a9, ba, bA, bB, bC, ae, af, bD int32
	var bE, bF, bG, s, bb, bc, bH, bI, ag, bd, F, bJ, bK, be, bL, bM int32
	var bf, ah, bg, bN, ai, aj int32
	bh = m.G0
	k = bh - 2096
	m.G0 = k
	ak = -1
	if l1 == 0 {
		ai = k
		aj = ak
		goto d
	}
	m.StepsLeft = a - 1
	bi = Fn6705(m, k+20, l1, l2)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		ai = k
		aj = ak
		goto d
	}
	e = l0
	c = k
	t = 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 46
	m.StepsLeft = a - 1
	am = Fn23705(m, e, al)
	b = m.M
	a = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bk == al {
		goto j
	}
	l = 0
k:
	if l != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bl = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	G = bl
m:
	an = 8966633
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ao == 0 {
		goto n
	}
	H = e + 1
	u = an
	I = 3
	J = ao
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if base.B2i32(I == ap)|(base.B2i32(J != aq)|base.B2i32(aq == ap)) != 0 {
		at = u
		au = J
		goto p
	}
	K = 1
	ar = u + K
	as = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if as != 0 {
		H = H + K
		u = ar
		I = I - K
		J = as
		goto o
	}
	at = ar
	au = 0
p:
	av = at
	aw = au
q:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if aw-bm != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 512
	ay = 4
	v = e + ay
	L = c + 48
	f = 0
	az = c + 16
	aA = *(*int32)(unsafe.Add(b, uint32(az)))
	g = G - ay
	if g == f {
		goto e
	}
	aB = g & 3
	if 4 <= uint32(g) {
		goto s
	}
	aG = f
	aH = f
t:
	y = aG
	aI = aH
	aJ = aB
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(y+v))))
	if bt == 45 {
		goto v
	}
	O = aI
w:
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		y = y + aK
		aI = O
		aJ = aL
		goto u
	}
	j = O
x:
	if j == 0 {
		goto e
	}
	if uint32(aA) < uint32(j) {
		i = f
		goto b
	}
	P = 0
	Q = L
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*int8)(unsafe.Add(b, uint32(P+v))))
	if aM < 0 {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(Q))) = aM
	aN = P + 1
	if j != aN {
		P = aN
		Q = Q + 4
		goto y
	}
	R = j
	S = j + 1
z:
	if uint32(S) < uint32(g) {
		goto A
	}
	a4 = R
B:
	*(*int32)(unsafe.Add(b, uint32(az))) = a4
	i = 1
b:
	a5 = i
C:
	if a5 == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if a6 == 0 {
		F = t
		goto g
	}
	ad = L
	a7 = a6
	a8 = t
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(d) <= 127 {
		goto E
	}
	if uint32(d) <= 2047 {
		goto F
	}
	if uint32(d) <= 65535 {
		goto G
	}
	if 1114111 < uint32(d) {
		goto f
	}
	ae = 63
	af = 128
	bD = d&ae | af
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(bD)
	bE = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(bE)
	bF = int32(uint32(d)>>6)&ae | af
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(bF)
	bG = int32(uint32(d)>>12)&ae | af
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(bG)
	s = 4
c:
	bb = c + 10
	bc = 0
	*(*uint8)(unsafe.Add(b, uint32(s+bb))) = uint8(bc)
	m.StepsLeft = a - 1
	bH = Fn6712(m, c+20, bb, s)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto H
	}
	ag = bc
I:
	bd = a7 - 1
	if bd != 0 {
		ad = ad + 4
		a7 = bd
		a8 = ag
		goto D
	}
	F = ag
g:
	if l != 0 {
		goto J
	}
	m.StepsLeft = a - 1
	bL = Fn6711(m, c+20, 0, 1)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto K
	}
	bf = 0
L:
	ah = c
	bg = bf
M:
	m.StepsLeft = a - 1
	Fn6714(m, ah+20)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ai = ah
	aj = bg
d:
	m.G0 = ai + 2096
	m.StepsLeft = a
	return aj
a:
	m.StepsLeft = a
	return 0
f:
	ah = c
	bg = -1
	goto M
j:
	l = am
	goto k
l:
	G = l - e
	goto m
n:
	av = an
	aw = 0
	goto q
r:
	m.StepsLeft = a - 1
	bn = Fn6712(m, c+20, e, G)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto N
	}
	ax = 0
O:
	F = ax
	goto g
N:
	ax = t
	goto O
P:
	a5 = 0
	goto C
e:
	aO = 0
	R = aO
	S = aO
	goto z
s:
	h = f
	aC = f
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = h + v
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bp == 45 {
		goto R
	}
	aD = aC
S:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(w+1))))
	if bq == 45 {
		goto T
	}
	aE = aD
U:
	br = int32(*(*uint8)(unsafe.Add(b, uint32(w+2))))
	if br == 45 {
		goto V
	}
	aF = aE
W:
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(w+3))))
	if bs == 45 {
		goto X
	}
	x = aF
Y:
	N = h + 4
	if N != g&-4 {
		h = N
		aC = x
		goto Q
	}
	if aB == 0 {
		j = x
		goto x
	}
	aG = N
	aH = x
	goto t
R:
	aD = h
	goto S
T:
	aE = h + 1
	goto U
V:
	aF = h + 2
	goto W
X:
	x = h + 3
	goto Y
v:
	O = y
	goto w
A:
	z = R
	aP = S
	A = 0
	B = 72
	T = 128
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 1
	o = 36
	U = A
	C = aP
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C+v))))
	aQ = D - 65
	if uint32(aQ&255) <= 25 {
		p = aQ
		goto h
	}
	aR = D - 97
	if uint32(aR&255) <= 25 {
		p = aR
		goto h
	}
	if uint32((D-58)&255) < 246 {
		goto P
	}
	p = D - 22
h:
	E = 0
	bu = base.I32_div_u_s(U^-1, n)
	if uint32(bu) < uint32(p) {
		i = E
		goto b
	}
	q = n*p + U
	if uint32(B+26) <= uint32(o) {
		goto ab
	}
	aS = o + (0 - B)
ac:
	if uint32(o) <= uint32(B) {
		goto ad
	}
	V = aS
ae:
	if uint32(V) <= uint32(p) {
		goto af
	}
	bv = base.I32_div_u_s(q, int32(700))
	if A != 0 {
		goto ag
	}
	W = bv
ah:
	r = z + 1
	bw = base.I32_div_u_s(W, r)
	X = W + bw
	if uint32(X) < 456 {
		goto ai
	}
	Y = X
	aV = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = aV + 36
	aX = base.I32_div_u_s(Y, int32(35))
	if 15959 < uint32(Y) {
		Y = aX
		aV = aW
		goto aj
	}
	Z = aX
	aY = aW
ak:
	aa = base.I32_div_u_s(q, r)
	if base.B2i32(uint32(T^-1) < uint32(aa))|base.B2i32(uint32(aA) <= uint32(z)) != 0 {
		i = E
		goto b
	}
	ab = q - r*aa
	aZ = 2
	ac = L + ab<<(uint(aZ)%32)
	a0 = (z - ab) << (uint(aZ) % 32)
	if a0 != 0 {
		goto al
	}
am:
	a1 = aa + T
	*(*int32)(unsafe.Add(b, uint32(ac))) = a1
	bx = base.I32_div_u_s(Z*36&65532, (Z+38)&65535)
	a2 = 1
	a3 = C + a2
	if uint32(a3) < uint32(g) {
		z = r
		aP = a3
		A = ab + a2
		B = aY + bx
		T = a1
		goto Z
	}
	a4 = r
	goto B
ab:
	aS = 26
	goto ac
ad:
	V = 1
	goto ae
af:
	aT = 36 - V
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aT)*base.I64_extend_i32_u(n))>>32)) != 0 {
		i = E
		goto b
	}
	aU = C + 1
	if uint32(aU) < uint32(g) {
		n = n * aT
		o = o + 36
		U = q
		C = aU
		goto aa
	}
	i = E
	goto b
ag:
	W = int32(uint32(q-A) >> 1)
	goto ah
ai:
	Z = X
	aY = 0
	goto ak
al:
	base.MemoryCopy(m, ac+4, ac, a0)
	goto am
E:
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(d)
	s = 1
	goto c
F:
	by = d&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(by)
	bz = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(bz)
	s = 2
	goto c
G:
	a9 = 63
	ba = 128
	bA = d&a9 | ba
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(bA)
	bB = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(bB)
	bC = int32(uint32(d)>>6)&a9 | ba
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(bC)
	s = 3
	goto c
H:
	ag = a8
	goto I
J:
	m.StepsLeft = a - 1
	bJ = Fn6711(m, c+20, 46, 1)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto an
	}
	be = 0
ao:
	e = l + 1
	t = be
	goto i
an:
	be = F
	goto ao
K:
	bf = F
	goto L
}
func Fn8019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bi, g, y, P, bj, h, bk, i, aj, z, A, ak, n, B, al int32
	var o, am, an, ao, ap, aq, Q, R, ar, as, at, au, av, C, D, r int32
	var e, S, T, E, s, bl, U, aw, ax, ay, t, V, az, j, F, aA int32
	var aB, bm, W, aC, bn, bo, bp, aD, aE, X, aF, G, Y, aG, bq, aH int32
	var br, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, Z, bs, k, H, p, I int32
	var aR, q, aS, aT, aU, aV, aW, aa, ab, aX, aY, aZ, a0, a1, J, K int32
	var u, f, x, a2, a3, bt, a4, bu, bv, bw, a5, ac, a6, a7, ad, bx int32
	var a8, ae, a9, ba, v, l, by, bz, bb, bc, bA, c, L, af, bB, ag int32
	var bC, bD, w, ah, bE, N, bF, bd, d, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, O, bO, bP, bQ, bR, be, bS, bf, bT, bg int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, bh, b2, b3 int64
	ai = 0
	bi = m.G0
	g = bi - 16
	m.G0 = g
	if l0 == ai {
		goto k
	}
	P = 0
	bj = m.G0
	h = bj - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	if l1 == -1 {
		goto l
	}
	i = l1
m:
	aj = g + 12
	z = g + 8
	if 0 < i {
		goto n
	}
	a7 = 2
	m.StepsLeft = b - 1
	ad = Fn11754(m, a7, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ad == 0 {
		l = P
		goto d
	}
	a8 = ad
	ae = ad
	a9 = a7
o:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(ba)
	if z == ba {
		v = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	v = ae
g:
	if aj == 0 {
		l = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	l = v
d:
	m.G0 = h + 16
	if l == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = by
	bc = bz
q:
	bA = m.G0
	c = bA - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l4
	L = 0
	if l6 <= L {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	af = Fn7031(m, l9, 8871162, l10)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af == 0 {
		O = L
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn7027(m, af)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6769(m, af)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ag == 0 {
		O = L
		goto h
	}
	w = c + 32
	m.StepsLeft = b - 1
	ah = Fn8591(m, l8)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = 0
	if base.B2i32(ah == N)|N == N {
		goto r
	}
	bd = N
s:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(w))) = 8428640
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8476924
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bG
	bU = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8448072
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bH
	bW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 156
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8745538
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bI
	bY = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8539906
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bJ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	bK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bK
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = b3
	m.StepsLeft = b - 1
	bL = Fn7029(m, ag, l7, l6, w)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7028(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = base.B2i32(bL != 0)
h:
	m.G0 = c + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn11760(m, bO, bP, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bg = O
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return bg
p:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, be, 8412813)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bf = 0
	m.StepsLeft = b - 1
	Fn11752(m, 35, 524323, bf, bf)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bg = be
	goto t
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	bb = y
	bc = y
	goto q
l:
	m.StepsLeft = b - 1
	bk = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	i = bk
	goto m
n:
	A = P
	ak = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A + l0
	B = i - A
	if B <= 0 {
		goto v
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = al & 255
	if 0 <= al {
		C = o
		D = 1
		goto i
	}
	if o&224 == 192 {
		goto w
	}
	if o&240 == 224 {
		goto x
	}
	if o&248 != 240 {
		goto y
	}
	if uint32(B) < 4 {
		goto z
	}
	R = -3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ar&192 != 128 {
		r = R
		goto e
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < as {
		r = R
		goto e
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < at {
		r = R
		goto e
	}
	au = ar<<12&258048 | o<<18&1835008
	if uint32(au-1114112) < 4293918720 {
		goto A
	}
	av = 63
	C = at&av | as&av<<6 | au
	D = 4
i:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = C
	r = D
e:
	e = r
b:
	if e < 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1114111 < uint32(aL) {
		goto C
	}
	if 65535 < uint32(aL) {
		goto D
	}
	aM = 2
E:
	aN = aM + ak
	aO = A + e
	if aO < i {
		A = aO
		ak = aN
		goto u
	}
	aP = 0
	aQ = aN + 2
	m.StepsLeft = b - 1
	Z = Fn11754(m, aQ, 9059171, aP)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if Z == 0 {
		l = aP
		goto d
	}
	k = Z
	H = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = H + l0
	I = i - H
	if I <= 0 {
		goto G
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = aR & 255
	if 0 <= aR {
		J = q
		K = 1
		goto j
	}
	if q&224 == 192 {
		goto H
	}
	if q&240 == 224 {
		goto I
	}
	if q&248 != 240 {
		goto J
	}
	if uint32(I) < 4 {
		goto K
	}
	ab = -3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aX&192 != 128 {
		u = ab
		goto f
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aY {
		u = ab
		goto f
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	if -65 < aZ {
		u = ab
		goto f
	}
	a0 = aX<<12&258048 | q<<18&1835008
	if uint32(a0-1114112) < 4293918720 {
		goto L
	}
	a1 = 63
	J = aZ&a1 | aY&a1<<6 | a0
	K = 4
j:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	u = K
f:
	f = u
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 65536 <= uint32(x) {
		goto M
	}
	bv = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = bw
	ac = k + 2
N:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a5)
	a6 = H + f
	if a6 < i {
		k = ac
		H = a6
		goto F
	}
	a8 = ac
	ae = Z
	a9 = aQ
	goto o
v:
	e = 0
	goto b
w:
	if B == 1 {
		goto O
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if am&192 != 128 {
		goto P
	}
	an = o << 6 & 1984
	if uint32(an) < 128 {
		goto Q
	}
	C = am&63 | an
	D = 2
	goto i
O:
	e = -1
	goto b
P:
	e = -3
	goto b
Q:
	e = -4
	goto b
x:
	if uint32(B) < 3 {
		goto R
	}
	ao = -3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ap&192 != 128 {
		r = ao
		goto e
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < aq {
		r = ao
		goto e
	}
	Q = ap<<6&4032 | o<<12&61440
	if uint32(Q) < 2048 {
		goto S
	}
	if Q&63488 != 55296 {
		goto T
	}
	e = -2
	goto b
R:
	e = -1
	goto b
S:
	e = -4
	goto b
T:
	C = Q | aq&63
	D = 3
	goto i
y:
	e = -2
	goto b
z:
	e = -1
	goto b
A:
	e = -4
	goto b
B:
	S = 0
	if 1073741823 < uint32(i) {
		l = S
		goto d
	}
	T = i << 1
	E = T + 2
	if E < T {
		l = S
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn11754(m, E, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if s == 0 {
		l = S
		goto d
	}
	U = 1
	aw = int32(uint32(T-U)>>(uint(U)%32)) + U
	ax = aw & 3
	ay = 0
	if 4 <= uint32(i) {
		goto U
	}
	X = ay
V:
	aF = 1
	G = X + s
	Y = l0 + int32(uint32(X)>>(uint(aF)%32))
	aG = ax << (uint(aF) % 32)
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bq)
	aH = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(G+aH))) = uint8(br)
	aI = 2
	aJ = aG - aI
	if aJ != 0 {
		G = G + aI
		Y = Y + aH
		aG = aJ
		goto W
	}
X:
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(s+E-2))) = uint16(aK)
	if z == aK {
		v = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	v = s
	goto g
a:
	m.StepsLeft = b
	return 0
U:
	t = l0
	V = ay
	az = aw & -4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = V + s
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(F)
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(j+aA))) = uint8(F)
	aB = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(j+aB))) = uint8(bm)
	W = 4
	*(*uint8)(unsafe.Add(a, uint32(j+W))) = uint8(F)
	aC = 3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(t+aB))))
	*(*uint8)(unsafe.Add(a, uint32(j+aC))) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(F)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t+aA))))
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t+aC))))
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(bp)
	aD = V + 8
	aE = az - W
	if aE != 0 {
		t = t + W
		V = aD
		az = aE
		goto Y
	}
	if ax == 0 {
		goto X
	}
	X = aD
	goto V
C:
	l = 0
	goto d
D:
	aM = 4
	goto E
G:
	f = 0
	goto c
H:
	if I == 1 {
		goto Z
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aS&192 != 128 {
		goto aa
	}
	aT = q << 6 & 1984
	if uint32(aT) < 128 {
		goto ab
	}
	J = aS&63 | aT
	K = 2
	goto j
Z:
	f = -1
	goto c
aa:
	f = -3
	goto c
ab:
	f = -4
	goto c
I:
	if uint32(I) < 3 {
		goto ac
	}
	aU = -3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aV&192 != 128 {
		u = aU
		goto f
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if -65 < aW {
		u = aU
		goto f
	}
	aa = aV<<6&4032 | q<<12&61440
	if uint32(aa) < 2048 {
		goto ad
	}
	if aa&63488 != 55296 {
		goto ae
	}
	f = -2
	goto c
ac:
	f = -1
	goto c
ad:
	f = -4
	goto c
ae:
	J = aa | aW&63
	K = 3
	goto j
J:
	f = -2
	goto c
K:
	f = -1
	goto c
L:
	f = -4
	goto c
M:
	a2 = x - 65536
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a2
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(x)
	a3 = 8
	bt = int32(uint32(x)>>(uint(a3)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bt)
	a4 = int32(uint32(a2) >> 10)
	bu = int32(uint32(a4+55296) >> (uint(a3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bu)
	a5 = a4
	ac = k + 4
	goto N
r:
	m.StepsLeft = b - 1
	bF = Fn23713(m, ah)
	a = m.M
	b = m.StepsLeft
	bd = bF
	goto s
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, O, d, k, l, n, P, t, Q, u, R, v, w, x, S, e int32
	var aw, j, y, ax, ay, T, az, aA, z, aB, U, aC, V, W, X, o int32
	var Y, Z, aa, ab, p, g, ac, ad, ae, af, A, f, aD, B, aE, aF int32
	var aG, aH, C, D, E, F, aI, ag, ah, ai, q, aj, ak, al, am, an int32
	var r, h, ao, ap, aq, ar, G, c, aJ, H, aK, aL, aM, aN, I, J int32
	var K, i, aO, aP, L, aQ, aR, aS, as, aT, at, aU, au, av, s int32
	N = 0
	if base.B2i32(l0 == N)|base.B2i32(l2 == N) != 0 {
		s = -1
		goto a
	}
	if base.B2i32(l1 == 128)|base.B2i32(l1 == 256)|base.B2i32(l1 == 192) == 0 {
		goto d
	}
	if l1 == 128 {
		goto e
	}
	if l1 == 192 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 14
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 16711935
	k = 8
	l = 24
	n = base.I32_rotr(O&d, k) | base.I32_rotr(O, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = base.I32_rotr(P&d, k) | base.I32_rotr(P, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.I32_rotr(Q&d, k) | base.I32_rotr(Q, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = base.I32_rotr(R&d, k) | base.I32_rotr(R, l)&d
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = v
	if l1 == 128 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 16711935
	Y = 8
	Z = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = base.I32_rotr(X&o, Y) | base.I32_rotr(X, Z)&o
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = base.I32_rotr(aa&o, Y) | base.I32_rotr(aa, Z)&o
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ab
	if l1 == 192 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = 16711935
	aj = 8
	ak = 24
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = base.I32_rotr(ai&q, aj) | base.I32_rotr(ai, ak)&q
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = base.I32_rotr(al&q, aj) | base.I32_rotr(al, ak)&q
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = am
	an = 0
	if l1 != 256 {
		s = an
		goto a
	}
	r = -192
	h = am
	ao = t
	ap = u
	aq = n
	ar = v
	G = 10892320
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = r + l2
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1020
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&H)+uint32(_consts[13]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&H)+uint32(_consts[10]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&H)+uint32(_consts[11]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[12]))))
	I = aJ ^ (aK ^ (aL<<24 ^ aq ^ aM<<16 ^ aN<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = I
	J = ao ^ I
	*(*int32)(unsafe.Add(a, uint32(c+228))) = J
	K = J ^ ap
	*(*int32)(unsafe.Add(a, uint32(c+232))) = K
	i = K ^ ar
	*(*int32)(unsafe.Add(a, uint32(c+236))) = i
	if r == 0 {
		s = an
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[13]))))
	aP = *(*int32)(unsafe.Add(a, uint32(c+208)))
	L = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&L)+uint32(_consts[10]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&L)+uint32(_consts[11]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&L)+uint32(_consts[12]))))
	as = aO ^ (aP ^ aQ<<24 ^ aR<<16 ^ aS<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = as
	aT = *(*int32)(unsafe.Add(a, uint32(c+212)))
	at = aT ^ as
	*(*int32)(unsafe.Add(a, uint32(c+244))) = at
	aU = *(*int32)(unsafe.Add(a, uint32(c+216)))
	au = aU ^ at
	*(*int32)(unsafe.Add(a, uint32(c+248))) = au
	av = h ^ au
	*(*int32)(unsafe.Add(a, uint32(c+252))) = av
	r = r + 32
	h = av
	ao = J
	ap = K
	aq = I
	ar = i
	G = G + 4
	goto i
a:
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b
	return -2
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 10
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 12
	goto b
c:
	s = 0
	goto a
g:
	w = 10892320
	x = -160
	S = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l2 + x
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	j = *(*int32)(unsafe.Add(a, uint32(e+172)))
	y = 1020
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&y)+uint32(_consts[10]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&y)+uint32(_consts[11]))))
	T = 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[12]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&y)+uint32(_consts[13]))))
	z = aw ^ (ax<<24 ^ S ^ ay<<(uint(T)%32) ^ az<<8 ^ aA)
	*(*int32)(unsafe.Add(a, uint32(e+176))) = z
	aB = *(*int32)(unsafe.Add(a, uint32(e+164)))
	U = aB ^ z
	*(*int32)(unsafe.Add(a, uint32(e+180))) = U
	aC = *(*int32)(unsafe.Add(a, uint32(e+168)))
	V = aC ^ U
	*(*int32)(unsafe.Add(a, uint32(e+184))) = V
	*(*int32)(unsafe.Add(a, uint32(e+188))) = j ^ V
	W = x + T
	if W != 0 {
		w = w + 4
		x = W
		S = z
		goto j
	}
	goto c
h:
	p = -168
	g = ab
	ac = t
	ad = u
	ae = n
	af = v
	A = 10892320
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = p + l2
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	B = 1020
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>22)&B)+uint32(_consts[13]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>14)&B)+uint32(_consts[10]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&B)+uint32(_consts[11]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g&255<<2)+uint32(_consts[12]))))
	C = aD ^ (aE ^ (aF<<24 ^ ae ^ aG<<16 ^ aH<<8))
	*(*int32)(unsafe.Add(a, uint32(f+192))) = C
	D = ac ^ C
	*(*int32)(unsafe.Add(a, uint32(f+196))) = D
	E = D ^ ad
	*(*int32)(unsafe.Add(a, uint32(f+200))) = E
	F = E ^ af
	*(*int32)(unsafe.Add(a, uint32(f+204))) = F
	if p == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+184)))
	ag = aI ^ F
	*(*int32)(unsafe.Add(a, uint32(f+208))) = ag
	ah = g ^ ag
	*(*int32)(unsafe.Add(a, uint32(f+212))) = ah
	p = p + 24
	g = ah
	ac = D
	ad = E
	ae = C
	af = F
	A = A + 4
	goto k
}
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	a := m.M
	var ao, b, Q, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, N, c, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, R, d, aV, q, S, T, aW, U, V, o, W int32
	var X, aX, aY, Y, Z, aa, ab, ac, ad, ae, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var g, r, s, t, u, v, w, x, h, i, y, z, A, B, C, D int64
	var E, j, bf, bg, O, P, bh, af, n, bi, p, bj, f, bk, ag, bl int64
	var bm, ah, bn, ai, bo, aj, bp, ak, bq, al, br, am, bs, an, bt, bu int64
	var bv, bw, bx, by, bz, bA, k, F, G, H, I, J, K, L, l int64
	ao = m.G0
	b = ao - 32
	m.G0 = b
	Q = l1 & 7
	if Q != 0 {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
		*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ar)
		as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
		*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(az)
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aA)
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aB)
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aC)
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aD)
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aE)
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		r = 56
		s = 65280
		t = 40
		u = 16711680
		v = 24
		w = 4278190080
		x = 8
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g<<(uint(r)%64) | g&s<<(uint(t)%64) | (g&u<<(uint(v)%64) | g&w<<(uint(x)%64)) | (int64(uint64(g)>>(uint(x)%64))&w | int64(uint64(g)>>(uint(v)%64))&u | (int64(uint64(g)>>(uint(t)%64))&s | int64(uint64(g)>>(uint(r)%64))))
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h<<(uint(r)%64) | h&s<<(uint(t)%64) | (h&u<<(uint(v)%64) | h&w<<(uint(x)%64)) | (int64(uint64(h)>>(uint(x)%64))&w | int64(uint64(h)>>(uint(v)%64))&u | (int64(uint64(h)>>(uint(t)%64))&s | int64(uint64(h)>>(uint(r)%64))))
	}
	if l3 != 0 {
		N = 0
		for {
			e--
			if e < 0 {
				e = base.StepsOut(m, e)
			}
			c = l2 + N
			if l2&7 != 0 {
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aG)
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aH)
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
				*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aI)
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aJ)
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aK)
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aL)
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aM)
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
				*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aN)
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
				*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aO)
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
				*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aP)
				aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
				*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aQ)
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aR)
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aS)
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aT)
				aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aU)
			} else {
				i = *(*int64)(unsafe.Add(a, uint32(c)))
				y = 56
				z = 65280
				A = 40
				B = 16711680
				C = 24
				D = 4278190080
				E = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = i<<(uint(y)%64) | i&z<<(uint(A)%64) | (i&B<<(uint(C)%64) | i&D<<(uint(E)%64)) | (int64(uint64(i)>>(uint(E)%64))&D | int64(uint64(i)>>(uint(C)%64))&B | (int64(uint64(i)>>(uint(A)%64))&z | int64(uint64(i)>>(uint(y)%64))))
				j = *(*int64)(unsafe.Add(a, uint32(c+8)))
				*(*int64)(unsafe.Add(a, uint32(b))) = j<<(uint(y)%64) | j&z<<(uint(A)%64) | (j&B<<(uint(C)%64) | j&D<<(uint(E)%64)) | (int64(uint64(j)>>(uint(E)%64))&D | int64(uint64(j)>>(uint(C)%64))&B | (int64(uint64(j)>>(uint(A)%64))&z | int64(uint64(j)>>(uint(y)%64))))
			}
			R = 16
			d = b + R
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
			q = b
			S = R
			T = aV
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
				U = aW ^ T&255
				V = l0 + U&15<<4
				bf = *(*int64)(unsafe.Add(a, uint32(V)+8))
				bg = *(*int64)(unsafe.Add(a, uint32(V)))
				O = bg
				P = bf
				o = 14
				W = U
				for {
					e--
					if e < 0 {
						e = base.StepsOut(m, e)
					}
					X = l0 + W&-16
					bh = *(*int64)(unsafe.Add(a, uint32(X)))
					af = 4
					n = bh ^ int64(uint64(O)>>(uint(af)%64))
					bi = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&15<<2)+uint32(_consts[14]))))
					p = n ^ bi<<32
					bj = *(*int64)(unsafe.Add(a, uint32(X)+8))
					f = bj ^ (O<<60 | int64(uint64(P)>>(uint(af)%64)))
					if o != -1 {
						aX = int32(*(*uint8)(unsafe.Add(a, uint32(q+o))))
						aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
						Y = aX ^ aY
						Z = 15
						aa = l0 + Y&Z<<4
						bk = *(*int64)(unsafe.Add(a, uint32(aa)+8))
						ag = 4
						bl = *(*int64)(unsafe.Add(a, uint32(aa)))
						bm = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&Z<<2)+uint32(_consts[14]))))
						O = bl ^ int64(uint64(p)>>(uint(ag)%64)) ^ bm<<32
						P = bk ^ (n<<60 | int64(uint64(f)>>(uint(ag)%64)))
						o = o - 1
						W = Y
						continue
					}
					break
					break
				}
				*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(n)
				ab = base.I32_wrap_i64(f)
				*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ab)
				ah = 8
				bn = int64(uint64(f) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(bn)
				ai = 16
				bo = int64(uint64(f) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bo)
				aj = 24
				bp = int64(uint64(f) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bp)
				ak = 32
				bq = int64(uint64(f) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bq)
				al = 40
				br = int64(uint64(f) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(br)
				am = 48
				bs = int64(uint64(f) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bs)
				an = 56
				bt = int64(uint64(f) >> (uint(an) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bt)
				bu = int64(uint64(n) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bu)
				bv = int64(uint64(n) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bv)
				bw = int64(uint64(n) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bw)
				bx = int64(uint64(p) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bx)
				by = int64(uint64(p) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(by)
				bz = int64(uint64(p) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bz)
				bA = int64(uint64(p) >> (uint(an) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bA)
				ac = 16
				ad = S - ac
				if ad != 0 {
					q = q + ac
					S = ad
					T = ab
					continue
				}
				break
				break
			}
			ae = N + 16
			if uint32(ae) < uint32(l3) {
				N = ae
				continue
			}
			break
			break
		}
	} else {
	}
	if Q != 0 {
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aZ)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(a1)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(a2)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a3)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(a4)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(a5)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(a6)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(a7)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a8)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(a9)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(ba)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bb)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bd)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(be)
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+24))
		F = 56
		G = 65280
		H = 40
		I = 16711680
		J = 24
		K = 4278190080
		L = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = k<<(uint(F)%64) | k&G<<(uint(H)%64) | (k&I<<(uint(J)%64) | k&K<<(uint(L)%64)) | (int64(uint64(k)>>(uint(L)%64))&K | int64(uint64(k)>>(uint(J)%64))&I | (int64(uint64(k)>>(uint(H)%64))&G | int64(uint64(k)>>(uint(F)%64))))
		l = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l<<(uint(F)%64) | l&G<<(uint(H)%64) | (l&I<<(uint(J)%64) | l&K<<(uint(L)%64)) | (int64(uint64(l)>>(uint(L)%64))&K | int64(uint64(l)>>(uint(J)%64))&I | (int64(uint64(l)>>(uint(H)%64))&G | int64(uint64(l)>>(uint(F)%64))))
	}
	m.G0 = b + 32
	m.StepsLeft = e
	return
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, aN, aO, aP, aQ, aR, R, aS, aT, aU, aV, S, aW, s, aX, z int32
	var F, t, G, o, aY, e, aZ, h, a0, T, H, U, A, g, a1, V int32
	var c, a2, W, f, a3, X, a4, r, B, d, a5, Y, u, Z, a6, a7 int32
	var aa, a8, a9, C, ab, ac, I, ba, bb, v, ad, w, ae, bc, bd, af int32
	var be, bf, D, ag, ah, bg, bh, p, bi, bj, ai, aj, ak, al, am, J int32
	var x, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, K, an, y int32
	var ao, bw, bx, ap, by, bz, L, N, bA, bB, O, P, E, aq, ar, Q int32
	var as, at, au, bC, bD, av, bE, bF, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, bG, bH, bI, aG, bJ, bK, aH, bL, bM, aI, bN, i, j, k int32
	var l, n, bO, bP, bQ, bR, bS, aJ int32
	var aK, aL, aM int64
	q = 0
	m.StepsLeft = a - 1
	aN = Fn9695(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	aJ = q
h:
	m.StepsLeft = a
	return aJ
a:
	m.StepsLeft = a
	return 0
g:
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if aP == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if aT == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	aK = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	o = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	e = Fn8592(m, s)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8593(m, s)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = 0
	if base.B2i32(h <= T)|base.B2i32(e <= T) != 0 {
		aH = 218
		goto c
	}
	H = e + z - 1
	U = base.I32_rem_u_s(H, e)
	A = H - U
	m.StepsLeft = a - 1
	g = Fn11754(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	c = Fn11754(m, h, 9059171, V)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	f = Fn11754(m, e+1, 9059171, W)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if t != 0 {
		goto l
	}
	r = q
m:
	B = r + A
	m.StepsLeft = a - 1
	d = Fn11754(m, B, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if base.B2i32(g == V)|base.B2i32(c == W)|(base.B2i32(f == 0)|base.B2i32(d == 0)) != 0 {
		i = c
		j = d
		k = f
		l = q
		n = g
		goto b
	}
	if e != 0 {
		goto n
	}
o:
	if H == U {
		v = d
		goto d
	}
	Y = 0
	if A != 1 {
		goto p
	}
	ac = Y
	I = d
q:
	ba = base.I32_rem_u_s(ac, z)
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(F+ba))))
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(bb)
	v = I + 1
d:
	if r == 0 {
		goto e
	}
	ad = 0
	if r != 1 {
		goto r
	}
	ag = ad
	ah = v
s:
	bg = base.I32_rem_u_s(ag, t)
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(G+bg))))
	*(*uint8)(unsafe.Add(b, uint32(ah))) = uint8(bh)
e:
	p = 0
	m.StepsLeft = a - 1
	bi = Fn8453(m, o, s, p)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	ai = 2
	aj = 1
	ak = e & aj
	al = e & 2147483646
	am = e - aj
	J = l1
	x = l2
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bk = Fn8454(m, o, g, e)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bm = Fn8454(m, o, d, B)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bo = Fn8456(m, o, c, 0)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	if uint64(aK) < 2 {
		goto f
	}
	aL = aK - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bq = Fn8453(m, o, s, 0)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bs = Fn8454(m, o, c, h)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		i = c
		j = d
		k = f
		l = p
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	bu = Fn8456(m, o, c, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto v
	}
	i = c
	j = d
	k = f
	l = p
	n = g
b:
	m.StepsLeft = a - 1
	Fn11758(m, i, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, n, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, j, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, o)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aJ = l
	goto h
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659658)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 130, R, R)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659658)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 131, S, S)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659556)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, aH, aI, aI)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = q
	j = q
	k = q
	l = q
	n = q
	goto b
k:
	aH = 524294
	goto c
l:
	X = e + t - 1
	a4 = base.I32_rem_u_s(X, e)
	r = X - a4
	goto m
n:
	base.MemoryFill(m, g, aX, e)
	goto o
p:
	u = Y
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = u + d
	a6 = base.I32_rem_u_s(u, z)
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(F+a6))))
	*(*uint8)(unsafe.Add(b, uint32(Z))) = uint8(a7)
	aa = 1
	a8 = base.I32_rem_u_s(u+aa, z)
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(F+a8))))
	*(*uint8)(unsafe.Add(b, uint32(Z+aa))) = uint8(a9)
	C = u + 2
	if A&-2 != C {
		u = C
		goto w
	}
	ab = C + d
	if A&1 == 0 {
		v = ab
		goto d
	}
	ac = C
	I = ab
	goto q
r:
	w = ad
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = w + v
	bc = base.I32_rem_u_s(w, t)
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(G+bc))))
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(bd)
	af = 1
	be = base.I32_rem_u_s(w+af, t)
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(G+be))))
	*(*uint8)(unsafe.Add(b, uint32(ae+af))) = uint8(bf)
	D = w + 2
	if r&-2 != D {
		w = D
		goto x
	}
	if r&1 == 0 {
		goto e
	}
	ag = D
	ah = D + v
	goto s
y:
	i = c
	j = d
	k = f
	l = p
	n = g
	goto b
f:
	if uint32(x) < uint32(h) {
		goto z
	}
	K = h
A:
	if K != 0 {
		goto B
	}
C:
	if uint32(x) <= uint32(h) {
		goto D
	}
	an = 0
	if am != 0 {
		goto E
	}
	N = an
F:
	bA = base.I32_rem_u_s(N, h)
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(c+bA))))
	*(*uint8)(unsafe.Add(b, uint32(N+f))) = uint8(bB)
G:
	if B != 0 {
		goto H
	}
I:
	m.StepsLeft = a - 1
	bJ = Fn8453(m, o, s, 0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		J = J + h
		x = x - h
		goto t
	}
	goto y
v:
	aM = aL - 1
	if aM == 0 {
		goto f
	}
	aL = aM
	goto u
z:
	K = x
	goto A
B:
	base.MemoryCopy(m, J, c, K)
	goto C
D:
	i = c
	j = d
	k = f
	l = 1
	n = g
	goto b
E:
	y = an
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = y + f
	bw = base.I32_rem_u_s(y, h)
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(c+bw))))
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(bx)
	ap = 1
	by = base.I32_rem_u_s(y+ap, h)
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(c+by))))
	*(*uint8)(unsafe.Add(b, uint32(ao+ap))) = uint8(bz)
	L = y + 2
	if al != L {
		y = L
		goto J
	}
	if ak == 0 {
		goto G
	}
	N = L
	goto F
H:
	O = d - ai
	P = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am == 0 {
		goto L
	}
	E = e
	aq = 1
	ar = al
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = E + O
	as = 1
	at = Q + as
	au = E + (f - ai)
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(au+as))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	av = bC + (aq + bD)
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(av)
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aw = 8
	ax = bE + (bF + int32(uint32(av&65280)>>(uint(aw)%32)))
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(ax)
	ay = int32(uint32(ax) >> (uint(aw) % 32))
	az = 2
	aA = E - az
	aB = ar - az
	if aB != 0 {
		E = aA
		aq = ay
		ar = aB
		goto M
	}
	if ak == 0 {
		goto N
	}
	aC = aA
	aD = ay
O:
	aE = aC - 1
	aF = aE + (P + d)
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(aE+f))))
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	bI = bG + (aD + bH)
	*(*uint8)(unsafe.Add(b, uint32(aF))) = uint8(bI)
N:
	aG = e + P
	if uint32(aG) < uint32(B) {
		O = O + e
		P = aG
		goto K
	}
	goto I
L:
	aC = e
	aD = 1
	goto O
}
func Fn10677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, ay, h, az, aA, aB, d, i, aC, aD, B, aE, aF, aG, C, aH int32
	var aI, aJ, D, aK, c, aL, aM, aN, aO, aP, aQ, aR, E, aS, aT, F int32
	var aU, r, aV, aW, aX, aY, G, aZ, H, a0, a1, a2, a3, a4, s, a5 int32
	var a6, I, a7, a8, a9, t, ba, f, bb, bc, J, bd, be, bf, bg, bh int32
	var K, bi, L, N, O, P, bj, bk, Q, l, R, n, bl, S, bm, T int32
	var bn, U, bo, V, u, W, X, Y, v, Z, aa, bp, ab, ac, ad, ae int32
	var af, w, ag, ah, x, ai, aj, ak, bq, al, am, an, ao, ap, j, o int32
	var k, aq, br, ar, bs, as, bt, y, bu, bv, bw, at, au, z, av, bx int32
	var by, bz, aw, ax, bA, bB, A, bC, p, q, e int32
	g = 0
	ay = m.G0
	h = ay - 16
	m.G0 = h
	az = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(b, uint32(az)+20))
	m.StepsLeft = a - 1
	aB = Fn6508(m, aA)
	b = m.M
	a = m.StepsLeft
	d = base.I32_div_s(aB+7, int32(8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i == 7 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(d) {
		goto g
	}
	if i != 4 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn11754(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aN = Fn7868(m, l5, l4, c, aM, 3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != d {
		goto j
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aT == 4 {
		goto k
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if s == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	ba = m.G0
	f = ba + -64
	m.G0 = f
	if base.B2i32(58 < uint32(d))&base.B2i32(48 <= uint32(l3)) == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	be = Fn8534(m, a9, f, 48, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto n
	}
	L = d - 51
	N = 3
	O = L & N
	P = 0
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	Q = P - base.B2i32(bj == P)&base.B2i32(bk == 2)
	if uint32(N) <= uint32(d-52) {
		goto o
	}
	X = Q
	Y = 2
p:
	v = Y + c
	Z = X
	aa = O
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bp != 0 {
		goto r
	}
	ab = -256
s:
	ac = ab & Z
	ad = 1
	ae = aa - ad
	if ae != 0 {
		v = v + ad
		Z = ac
		aa = ae
		goto q
	}
	af = ac
t:
	w = d + c
	ag = w - 48
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	x = 255
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(w-47))))
	aj = base.B2i32(ah == int32(uint32(s)>>8)&x) & base.B2i32(ai == s&x)
	ak = 0
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(w-49))))
	if bq != 0 {
		goto u
	}
	al = x
v:
	am = 0
	an = 255
	if am < t {
		goto w
	}
	ao = aj
x:
	if ao != 0 {
		goto y
	}
	ap = am
z:
	j = ap & af
	o = j ^ -1
	k = ak
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = k + ag
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	ar = f + k
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = o
	as = l1 + k
	bt = bs&o | br&j
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bt)
	y = 1
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(ar+y))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aq+y))))
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(f)+60)) = o
	bw = bu&o | bv&j
	*(*uint8)(unsafe.Add(b, uint32(as+y))) = uint8(bw)
	at = 48
	au = k + 2
	if au != at {
		k = au
		goto A
	}
	z = at
c:
	m.G0 = f - -64
	av = z
B:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	A = av
C:
	bC = *(*int32)(unsafe.Add(b, uint32(l2)))
	p = A >> 31
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	q = p ^ -1
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(l2))) = q&A | bC&p
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = q
	e = q & 1
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return e
h:
	by = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if bz != 0 {
		goto D
	}
	aw = 8
E:
	if i == 1 {
		goto F
	}
	ax = i
G:
	m.StepsLeft = a - 1
	bA = Fn7868(m, l5, l4, l1, by, ax)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	A = bA
	goto C
e:
	if l1 == 0 {
		goto H
	}
	if 47 < uint32(l3) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433538)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 142, B, B)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = g
	goto b
H:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 48
	e = 1
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	if d != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2))) = d
		e = 1
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433538)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 158, C, C)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = g
	goto b
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433538)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 142, D, D)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = g
	goto b
j:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433538)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 162, E, E)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = g
	goto b
k:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if F != 0 {
		H = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	r = Fn8464(m, aU, 8954146, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = r
	if r != 0 {
		H = r
		goto d
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433538)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 786691, G, G)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = g
	goto b
d:
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	a2 = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	a3 = Fn8660(m, l1, l3, c, d, d, a0, a1, H, a2)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	av = a3
	goto B
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433538)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 161, I, I)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = g
	goto b
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8835012)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 159, J, J)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = -1
	goto c
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8835012)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, K, K)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = -1
	goto c
o:
	l = 0
	R = Q
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + c
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(n+5))))
	if bl != 0 {
		goto J
	}
	S = -256
K:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	if bm != 0 {
		goto L
	}
	T = -256
M:
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(n+3))))
	if bn != 0 {
		goto N
	}
	U = -256
O:
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(n+4))))
	if bo != 0 {
		goto P
	}
	V = -256
Q:
	u = S & (T & R & U & V)
	W = l + 4
	if L&-4 != W {
		l = W
		R = u
		goto I
	}
	if O == 0 {
		af = u
		goto t
	}
	X = u
	Y = l + 6
	goto p
J:
	S = -1
	goto K
L:
	T = -1
	goto M
N:
	U = -1
	goto O
P:
	V = -1
	goto Q
r:
	ab = -1
	goto s
u:
	al = ak
	goto v
w:
	ao = aj | base.B2i32(ah == int32(uint32(t)>>8)&an)&base.B2i32(ai == t&an)
	goto x
y:
	ap = al
	goto z
D:
	aw = i
	goto E
F:
	ax = aw
	goto G
}
func Fn11671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, y, W, z, X, Y, A, Z, B, C, aa, D, ab, k, ac, ad int32
	var E, ae, l, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap, aq int32
	var f, F, g, ar, as, at, e, G, H, au, o, I, av, p, J, aw int32
	var q, K, ax, r, L, ay, s, N, az, t, O, aA, u, P, aB, aC int32
	var h, aD, aE, aF, aG, aH, aI, aJ, aK, v, Q, aL, aM, i, aN, w int32
	var aO, j, R, aP, S, aQ, x, aR, T, aS, d, U, V int32
	var aT, aU int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 {
	case 0:
		goto g
	default:
		d = -1
	case 8:
		goto h
	case 9:
		goto i
	case 16:
		goto j
	case 17:
		goto k
	case 18:
		goto l
	case 19:
		goto m
	case 22:
		goto n
	case 24:
		goto o
	case 37:
		goto p
	}
a:
	m.StepsLeft = c
	return d
e:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = V
	m.StepsLeft = c
	return V
b:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = U
	m.StepsLeft = c
	return U
c:
	d = 1
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if R != 0 {
		goto q
	}
r:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if aP == l0+32 {
		goto s
	}
	S = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	x = Fn11754(m, aQ, 9059171, S)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+720)) = x
	if x == 0 {
		d = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if T == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, x, aS, T)
	goto c
n:
	v = 0
	if l2 != 13 {
		d = v
		goto a
	}
	Q = l0 + 48
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+5))
	*(*int64)(unsafe.Add(a, uint32(Q)+5)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 13
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48)+11)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48)+12)))
	i = aL<<8 | aM
	if uint32(i) < 8 {
		d = v
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN != 0 {
		goto t
	}
	if uint32(i) < 24 {
		d = v
		goto a
	}
	w = i - 24
u:
	aO = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0+48)+11)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(l0+48)+12)) = uint8(w)
	m.StepsLeft = c
	return 16
o:
	h = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if aD == h {
		d = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aE == 0 {
		d = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF != 0 {
		d = h
		goto a
	}
	if l2 != 0 {
		goto v
	}
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+720))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	Fn9088(m, b+288, aI, aJ)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	goto b
m:
	n = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if am == n {
		d = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if an == 0 {
		d = n
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+720))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	Fn9088(m, b+288, ao, ap)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if l2 < f {
		goto x
	}
	F = f
y:
	if l2 <= 0 {
		goto z
	}
	g = F
A:
	if g != 0 {
		goto B
	}
C:
	as = *(*int32)(unsafe.Add(a, uint32(b)+720))
	at = *(*int32)(unsafe.Add(a, uint32(b)+724))
	e = as + at
	G = 1
	H = e - G
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	o = au + G
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(o)
	if o&255 == o {
		goto b
	}
	I = e - 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = av + 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(p)
	if p&255 == p {
		goto b
	}
	J = e - 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	q = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(q)
	if q&255 == q {
		goto b
	}
	K = e - 4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	r = ax + 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(r)
	if r&255 == r {
		goto b
	}
	L = e - 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	s = ay + 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(s)
	if s&255 == s {
		goto b
	}
	N = e - 6
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = az + 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(t)
	if t&255 == t {
		goto b
	}
	O = e - 7
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	u = aA + 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(u)
	if u&255 == u {
		goto b
	}
	P = e - 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aC = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	goto b
l:
	if l2 == -1 {
		goto D
	}
	l = 0
	if l2 < 4 {
		d = l
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if af-l2 < 8 {
		d = l
		goto a
	}
	if l2 != 0 {
		goto E
	}
F:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+720))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+724))
	m.StepsLeft = c - 1
	ak = Fn8541(m, ai+l2, aj-l2)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if 0 < ak {
		goto e
	}
	d = l
	goto a
j:
	k = 0
	if uint32(l2-17) < 4294967280 {
		d = k
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac == 0 {
		d = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ad < 0 {
		d = k
		goto a
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l3, l0+48, l2)
	goto c
k:
	D = 0
	if uint32(l2-17) < 4294967280 {
		d = D
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab != 0 {
		d = D
		goto a
	}
	if l2 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = l2
	goto c
i:
	if l2 <= 0 {
		goto I
	}
	if uint32(l2) < 17 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if l2 <= Y {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if A != l0+32 {
		goto J
	}
K:
	B = 0
	m.StepsLeft = c - 1
	C = Fn11754(m, l2, 9059171, B)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = C
	if C == 0 {
		d = B
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = l2
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = z
	goto c
L:
	z = 0
	goto M
I:
	m.StepsLeft = c
	return 0
J:
	m.StepsLeft = c - 1
	Fn11758(m, A, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto K
	}
d:
	m.StepsLeft = c
	return 0
G:
	base.MemoryCopy(m, l0+48, l3, l2)
	goto H
D:
	E = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if E == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, ae, l3, E)
	goto e
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, ag, l3, l2)
	goto F
x:
	F = l2
	goto y
z:
	g = f
	goto A
B:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+720))
	base.MemoryCopy(m, l3, ar+f-g, g)
	goto C
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+720))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+724))
	base.MemoryCopy(m, aG+aH-l2, l3, l2)
	goto w
t:
	w = i - 8
	goto u
q:
	if R == b {
		*(*int32)(unsafe.Add(a, uint32(j)+664)) = j
		goto r
	}
	m.StepsLeft = c
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(j)+720)) = l3 + 32
	goto c
}
func Fn12230(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, di, as, dj, K, L, dk, at, au, dl, dm, y, dn, do, s, av int32
	var dp, aw, f, ax, ay, az, z, aA, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var dq, aY, aZ, a0, a1, A, a2, a3, a4, a5, a6, a7, a8, k, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, B, bp int32
	var g, C, c, bq, dr, h, ds, dt, du, br, l, n, dv, N, O, bs int32
	var bt, bu, P, bv, bw, bx, by, bz, Q, e, dw, bA, dx, bB, dy, bC int32
	var dz, bD, dA, bE, dB, bF, dC, bG, dD, bH, dE, bI, dF, bJ, dG, bK int32
	var dH, bL, dI, bM, dJ, bN, dK, bO, dL, R, bP, bQ, bR, D, E, bS int32
	var S, o, bT, bU, bV, bW, d, bX, bY, bZ, dM, b0, dN, b1, dO, b2 int32
	var dP, b3, dQ, b4, dR, b5, dS, b6, dT, b7, dU, b8, dV, b9, dW, ca int32
	var dX, cb, dY, cc, dZ, cd, d0, ce, cf, d1, F, T, cg, ch, G, U int32
	var t, V, W, ci, cj, ck, X, cl, cm, cn, Y, co, cp, d2, Z, cq int32
	var cr, cs, ct, aa, ab, cu, p, cv, cw, d3, cx, d4, cy, d5, cz, d6 int32
	var ac, cA, cB, cC, u, ad, cD, d7, cE, cF, ae, cG, cH, cI, af, cJ int32
	var cK, d8, ag, cL, cM, cN, cO, ah, ai, cP, q, cQ, cR, d9, cS, ea int32
	var cT, eb, cU, ec, aj, cV, cW, cX, ak, al, cY, ed, ee, cZ, c0, c1 int32
	var am, ef, eg, eh, ei, ej, c2, v, an, c3, ek, c4, c5, c6, c7, el int32
	var c8, c9, da, w, ao, em, en, H, eo, ep, ap, db, eq, aq, er, es int32
	var ar, r, et, eu, x, dc, dd, I, ev, de, df, dg, J, ew, ex, dh int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	as = di
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	L = dj - (as + K)
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(i-262+dk) <= uint32(K) {
		goto k
	}
	B = L
	bp = K
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C == 0 {
		goto b
	}
	if uint32(C) < uint32(B) {
		goto m
	}
	c = B
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if B != 0 {
		goto o
	}
	c2 = bq
p:
	v = c2 + c
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if uint32(an+v) < 3 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c4 = ek - an
	c5 = c3 + c4
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c5+1))))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c9 = c7 & int32(int64(el)^int64(c6<<(uint(c8)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c9
	da = c9
	w = c4
	ao = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = 1
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(w+(c3+2)))))
	ap = int32(int64(ep)^int64(da<<(uint(c8)%32))) & c7
	db = eo + ap<<(uint(H)%32)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	*(*uint16)(unsafe.Add(a, uint32(em+en&w<<(uint(H)%32)))) = uint16(eq)
	aq = ao - H
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ap
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(w)
	if 2 < uint32(v+aq) {
		da = ap
		w = w + H
		ao = aq
		goto q
	}
c:
	if 261 < uint32(v) {
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es != 0 {
		as = v
		goto j
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if uint32(ar) <= uint32(r) {
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = et + eu
	if uint32(r) < uint32(x) {
		goto r
	}
	de = x + 258
	if uint32(de) <= uint32(r) {
		goto d
	}
	df = de - r
	dg = ar - r
	if uint32(df) < uint32(dg) {
		goto s
	}
	J = dg
t:
	if J != 0 {
		goto u
	}
v:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	dh = ex + J
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = dh
d:
	m.StepsLeft = b
	return
k:
	at = i - L
	if at != 0 {
		goto x
	}
y:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = dl - i
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	y = dm - i
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dn - i
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if uint32(y) < uint32(do) {
		goto z
	}
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	av = 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aw = dp + s<<(uint(av)%32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = s & 3
	if ax != 0 {
		goto B
	}
	aE = s
	aF = aw
C:
	if 3 <= uint32(s-av) {
		goto D
	}
E:
	aX = 1
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aY = dq + f<<(uint(aX)%32)
	aZ = f & 3
	if aZ == 0 {
		goto F
	}
	a0 = aZ
	a1 = aY
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = a1 - 2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	a3 = a2 - f
	if uint32(a3) <= uint32(a2) {
		goto H
	}
	a4 = 0
I:
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a4)
	a5 = a0 - 1
	if a5 != 0 {
		a0 = a5
		a1 = A
		goto G
	}
	a6 = f & -4
	a7 = A
J:
	if 3 <= uint32(f-aX) {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = 1
	B = L + i
	bp = y
	goto l
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, au, au+i, at)
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = y
	goto A
B:
	ay = ax
	az = aw
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = az - 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aB = aA - f
	if uint32(aB) <= uint32(aA) {
		goto N
	}
	aC = 0
O:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aC)
	aD = ay - 1
	if aD != 0 {
		ay = aD
		az = z
		goto M
	}
	aE = s & -4
	aF = z
	goto C
N:
	aC = aB
	goto O
D:
	aG = aE
	j = aF - 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aI = aH - f
	if uint32(aI) <= uint32(aH) {
		goto Q
	}
	aJ = 0
R:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aJ)
	aK = j + 6
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aM = aL - f
	if uint32(aM) <= uint32(aL) {
		goto S
	}
	aN = 0
T:
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aN)
	aO = j + 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	aQ = aP - f
	if uint32(aQ) <= uint32(aP) {
		goto U
	}
	aR = 0
V:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aR)
	aS = j + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = aT - f
	if uint32(aU) <= uint32(aT) {
		goto W
	}
	aV = 0
X:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aV)
	aW = aG - 4
	if aW != 0 {
		aG = aW
		j = j - 8
		goto P
	}
	goto E
Q:
	aJ = aI
	goto R
S:
	aN = aM
	goto T
U:
	aR = aQ
	goto V
W:
	aV = aU
	goto X
F:
	a6 = f
	a7 = aY
	goto J
H:
	a4 = a3
	goto I
K:
	a8 = a6
	k = a7 - 8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ba = a9 - f
	if uint32(ba) <= uint32(a9) {
		goto Z
	}
	bb = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bb)
	bc = k + 6
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	be = bd - f
	if uint32(be) <= uint32(bd) {
		goto ab
	}
	bf = 0
ac:
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(bf)
	bg = k + 4
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	bi = bh - f
	if uint32(bi) <= uint32(bh) {
		goto ad
	}
	bj = 0
ae:
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(bj)
	bk = k + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	bm = bl - f
	if uint32(bm) <= uint32(bl) {
		goto af
	}
	bn = 0
ag:
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(bn)
	bo = a8 - 4
	if bo != 0 {
		a8 = bo
		k = k - 8
		goto Y
	}
	goto L
Z:
	bb = ba
	goto aa
ab:
	bf = be
	goto ac
ad:
	bj = bi
	goto ae
af:
	bn = bm
	goto ag
m:
	c = C
	goto n
o:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = dr + bp + bq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C - c
	if c != 0 {
		goto ah
	}
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+24))
	switch du - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
e:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eh + c
	ei = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ei + c
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c2 = ej
	goto p
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, ds, c)
	goto ai
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	eg = Fn2138(m, ef, h, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = eg
	goto e
aj:
	br = *(*int32)(unsafe.Add(a, uint32(g)+48))
	l = br & 65535
	n = int32(uint32(br) >> 16)
	if c == 1 {
		goto al
	}
	if h != 0 {
		goto am
	}
	c1 = 1
an:
	am = c1
f:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = am
	goto e
al:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = l + dv
	if 65520 < uint32(N) {
		goto ao
	}
	O = N
ap:
	bs = O + n
	bt = bs << 16
	if 65520 < uint32(bs) {
		goto aq
	}
	bu = bt
ar:
	am = bu | O
	goto f
ao:
	O = N - 65521
	goto ap
aq:
	bu = bt + 983040
	goto ar
am:
	if 16 <= uint32(c) {
		goto as
	}
	if c == 0 {
		u = l
		ad = n
		goto g
	}
	cj = c & 3
	if cj == 0 {
		goto at
	}
	ck = c
	X = h
	cl = l
	cm = n
	cn = cj
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	co = X + Y
	cp = ck - Y
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = cl + d2
	cq = Z + cm
	cr = cn - Y
	if cr != 0 {
		ck = cp
		X = co
		cl = Z
		cm = cq
		cn = cr
		goto au
	}
	cs = cp
	ct = co
	aa = Z
	ab = cq
av:
	if uint32(c) < 4 {
		u = aa
		ad = ab
		goto g
	}
	cu = cs
	p = ct
	cv = aa
	cw = ab
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cx = cv + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	cy = cx + d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	cz = cy + d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	ac = cz + d6
	cA = ac + (cz + (cy + (cx + cw)))
	cB = 4
	cC = cu - cB
	if cC != 0 {
		cu = cC
		p = p + cB
		cv = ac
		cw = cA
		goto aw
	}
	u = ac
	ad = cA
g:
	cD = 65521
	d7 = base.I32_rem_u_s(ad, cD)
	if 65520 < uint32(u) {
		goto ax
	}
	cE = u
ay:
	am = d7<<16 | cE
	goto f
h:
	c1 = c0<<16 | cZ
	goto an
a:
	cY = 65521
	ed = base.I32_rem_u_s(al, cY)
	ee = base.I32_rem_u_s(ak, cY)
	cZ = ee
	c0 = ed
	goto h
i:
	if uint32(t) < 4 {
		ak = ah
		al = ai
		goto a
	}
	cP = cN
	q = cO
	cQ = ah
	cR = ai
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cS = cQ + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	cT = cS + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	cU = cT + eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	aj = cU + ec
	cV = aj + (cU + (cT + (cS + cR)))
	cW = 4
	cX = cP - cW
	if cX != 0 {
		cP = cX
		q = q + cW
		cQ = aj
		cR = cV
		goto az
	}
	ak = aj
	al = cV
	goto a
aA:
	cF = t
	ae = U
	cG = V
	cH = W
	cI = ci
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	cJ = ae + af
	cK = cF - af
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ag = cG + d8
	cL = ag + cH
	cM = cI - af
	if cM != 0 {
		cF = cK
		ae = cJ
		cG = ag
		cH = cL
		cI = cM
		goto aB
	}
	cN = cK
	cO = cJ
	ah = ag
	ai = cL
	goto i
as:
	if 5552 <= uint32(c) {
		goto aC
	}
	bT = h
	bU = c
	bV = l
	bW = n
aD:
	d = bT
	bX = bU
	bY = bV
	bZ = bW
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b0 = bY + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	b1 = b0 + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	b2 = b1 + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b3 = b2 + dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	b4 = b3 + dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	b5 = b4 + dR
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	b6 = b5 + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	b7 = b6 + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	b8 = b7 + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	b9 = b8 + dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	ca = b9 + dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cb = ca + dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	cc = cb + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	cd = cc + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ce = cd + d0
	cf = 15
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+cf))))
	F = ce + d1
	T = b0 + bZ + b1 + b2 + b3 + b4 + b5 + b6 + b7 + b8 + b9 + ca + cb + cc + cd + ce + F
	cg = 16
	ch = d + cg
	G = bX - cg
	if uint32(cf) < uint32(G) {
		d = ch
		bX = G
		bY = F
		bZ = T
		goto aE
	}
	if G == 0 {
		ak = F
		al = T
		goto a
	}
	U = ch
	t = G
	V = F
	W = T
aF:
	ci = t & 3
	if ci != 0 {
		goto aA
	}
	cN = t
	cO = U
	ah = V
	ai = W
	goto i
aC:
	P = h
	bv = c
	bw = l
	bx = n
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bw
	bz = bx
	Q = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = P + Q
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bA = by + dw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bB = bA + dx
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bC = bB + dy
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bD = bC + dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bE = bD + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bF = bE + dB
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bG = bF + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bH = bG + dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bI = bH + dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bJ = bI + dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bK = bJ + dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bL = bK + dH
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bM = bL + dI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bN = bM + dJ
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bO = bN + dK
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	R = bO + dL
	bP = bA + bz + bB + bC + bD + bE + bF + bG + bH + bI + bJ + bK + bL + bM + bN + bO + R
	bQ = Q + 16
	if bQ != 5552 {
		by = R
		bz = bP
		Q = bQ
		goto aH
	}
	bR = 65521
	D = base.I32_rem_u_s(bP, bR)
	E = base.I32_rem_u_s(R, bR)
	bS = 5552
	S = P + bS
	o = bv - bS
	if 5551 < uint32(o) {
		P = S
		bv = o
		bw = E
		bx = D
		goto aG
	}
	if o == 0 {
		cZ = E
		c0 = D
		goto h
	}
	if uint32(o) < 16 {
		U = S
		t = o
		V = E
		W = D
		goto aF
	}
	bT = S
	bU = o
	bV = E
	bW = D
	goto aD
at:
	cs = c
	ct = h
	aa = l
	ab = n
	goto av
ax:
	cE = u - cD
	goto ay
r:
	dc = 258
	dd = ar - x
	if uint32(dc) <= uint32(dd) {
		goto aI
	}
	I = dd
aJ:
	if I != 0 {
		goto aK
	}
aL:
	dh = x + I
	goto w
aI:
	I = dc
	goto aJ
aK:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, ev+x, int32(0), I)
	goto aL
s:
	J = df
	goto t
u:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, ew+r, int32(0), J)
	goto v
}
func Fn13321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aE, e, aF, aG, aH, t, aI, I, u, aJ, aK, aL, aM, v, aN int32
	var aO, J, aP, K, aQ, aR, aS, aT, aU, g, aV, aW, w, aX, aY, aZ int32
	var a0, a1, a2, a3, L, N, p, a4, a5, O, a6, x, P, a7, f, c int32
	var a8, a9, Q, ba, R, S, bb, bc, d, y, T, U, V, W, z, bd int32
	var X, be, bf, l, bg, Y, bh, Z, i, aa, ab, bi, ac, A, bj, ad int32
	var q, B, bk, C, ae, af, ag, bl, ah, ai, j, aj, ak, bm, al, D int32
	var bn, am, r, bo, E, an, ao, bp, ap, F, bq, h, aq, br, bs, bt int32
	var bu, ar, as, bv, bw, bx, by, at, au, bz, av, bA, bB, aw, bC, ax int32
	var n, bD, ay, o, bE, az, G, aA, H, aB, aC, bF, bG, bH, aD int32
	var k int64
	_, _, _, _, _, _ = aV, aX, aZ, a1, a3, bv
	s = 0
	aE = m.G0
	e = aE - 4192
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 4184
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 4188
	m.StepsLeft = b - 1
	aG = Fn728(m, aF, 8524199, e+16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if t == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = I - 16
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if l2 == 1 {
		goto q
	}
	m.StepsLeft = b - 1
	aT = Fn5732(m, v, t)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
r:
	aV = 46103488
	aW = *(*int32)(unsafe.Add(a, _consts[20]))
	w = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = w
	aX = 46103476
	aY = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = w
	aZ = 46103492
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = w
	a1 = 46103496
	a2 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	a3 = 46103484
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = 1
	if g != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	p = Fn5734(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5733(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aW
	*(*int32)(unsafe.Add(a, _consts[21])) = aY
	*(*int32)(unsafe.Add(a, _consts[22])) = a0
	*(*int32)(unsafe.Add(a, _consts[23])) = a2
	*(*int32)(unsafe.Add(a, _consts[24])) = L
	if L == 0 {
		goto u
	}
v:
	if p == 0 {
		goto w
	}
	x = 0
	if u == x {
		f = x
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P == 0 {
		f = x
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	f = a7
j:
	m.StepsLeft = b - 1
	c = Fn5772(m, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if c == 0 {
		goto x
	}
	if c != 0 {
		goto y
	}
z:
	S = e + 32
	m.StepsLeft = b - 1
	Fn13315(m, S, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = m.G0
	d = bc + -64
	m.G0 = d
	y = 0
	if base.B2i32(c == y)|base.B2i32(f == y) == y {
		goto A
	}
	aC = -1
B:
	m.G0 = d - -64
	m.StepsLeft = b - 1
	Fn13316(m, S)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5716(m, p)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5773(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aC != 0 {
		goto C
	}
	aD = 3
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
b:
	m.G0 = e + 4192
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
p:
	aK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	aN = Fn23713(m, v)
	a = m.M
	b = m.StepsLeft
	if aN != t {
		goto E
	}
	m.StepsLeft = b - 1
	J = Fn13300(m, v, e+80)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if J == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn5731(m, J)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = aR
	goto r
E:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8498287, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
F:
	K = 0
	m.StepsLeft = b - 1
	Fn23443(m, K, 2, 8726755, K)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = 3031
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[25])) = 1
	goto v
w:
	O = 0
	m.StepsLeft = b - 1
	Fn23443(m, O, 2, 8867155, O)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	m.StepsLeft = b - 1
	Fn5716(m, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn4521(m, Q, 8421172, Q)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
y:
	R = 3031
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U == 0 {
		n = T
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if W == V {
		goto G
	}
	m.StepsLeft = b - 1
	X = Fn5760(m, c, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	bf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	l = Fn5767(m, c, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Y == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bh == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 0 {
		goto H
	}
I:
	q = 0
g:
	if q == 0 {
		h = l
		goto d
	}
	if l != -1 {
		goto l
	}
	h = l
d:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aq != 0 {
		goto J
	}
K:
	if h != 0 {
		goto L
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bu != 1 {
		goto M
	}
N:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = k
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as == ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = by
	au = c
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	m.StepsLeft = b - 1
	av = Fn5424(m, d, f)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = base.B2i32(av != 1)
	if av != 1 {
		goto Q
	}
	aw = h
R:
	if h|bB != 0 {
		n = aw
		goto c
	}
M:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bC != 0 {
		goto S
	}
	ax = 0
T:
	n = ax
c:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch bD - 1 {
	case 0:
		goto U
	default:
	case 8, 12:
		goto m
	}
h:
	if n == -1 {
		goto V
	}
	aB = n
W:
	aC = aB
	goto B
G:
	z = 0
	m.StepsLeft = b - 1
	Fn5754(m, c, 34, z, z, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = T
	goto c
l:
	F = 0
	m.StepsLeft = b - 1
	Fn5754(m, c, 35, F, F, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	h = -1
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if B == 0 {
		h = l
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < bk {
		goto X
	}
	ap = 1
Y:
	if base.B2i32(ap == 0)|base.B2i32(l == -1) != 0 {
		h = l
		goto d
	}
	goto l
H:
	i = Z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 20 < uint32(aa) {
		q = i
		goto g
	}
	ab = int32(1) << (uint(aa) % 32)
	if ab&1573248 != 0 {
		goto e
	}
	if ab&24 == 0 {
		q = i
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bi&4 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ac == 0 {
		goto e
	}
	A = ac
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bj {
	case 0:
		goto e
	default:
		q = i
		goto g
	case 9, 10, 13, 32:
		goto ab
	}
ac:
	goto I
e:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ad != 0 {
		i = ad
		goto Z
	}
	goto ac
ab:
	A = A + 1
	goto aa
X:
	C = 0
	ae = B
	af = -1
	ag = s
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(bl+C)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai != 0 {
		goto ae
	}
af:
	r = 0
i:
	m.StepsLeft = b - 1
	Fn5763(m, c, ah)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if r != 0 {
		goto ag
	}
	E = 0
ah:
	an = ag + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if an < bp {
		C = C + 4
		ae = ao
		af = E
		ag = an
		goto ad
	}
	ap = base.B2i32(E == -1)
	goto Y
ae:
	j = ai
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 20 < uint32(aj) {
		r = j
		goto i
	}
	ak = int32(1) << (uint(aj) % 32)
	if ak&1573248 != 0 {
		goto f
	}
	if ak&24 == 0 {
		r = j
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bm&4 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if al == 0 {
		goto f
	}
	D = al
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch bn {
	case 0:
		goto f
	default:
		r = j
		goto i
	case 9, 10, 13, 32:
		goto ak
	}
al:
	goto af
f:
	am = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if am != 0 {
		j = am
		goto ai
	}
	goto al
ak:
	D = D + 1
	goto aj
ag:
	E = af
	goto ah
J:
	m.StepsLeft = b - 1
	Fn5763(m, c, aq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn5757(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bt == 1 {
		goto N
	}
	n = h
	goto c
O:
	bv = 46103512
	bw = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[26]))
	at = bx
	au = 46103516
	goto P
Q:
	aw = -1
	goto R
S:
	ax = -1
	goto T
m:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay == 0 {
		goto h
	}
	o = ay
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bE == 1 {
		goto am
	}
an:
	G = o
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aA != 0 {
		o = aA
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 0 {
		goto h
	}
	if H != f {
		G = H
		goto ao
	}
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az != 0 {
		o = az
		goto n
	}
	goto an
V:
	aB = 1
	goto W
C:
	aD = 2
	goto D
}
func Fn13375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ax, c, l, ay, az, N, aA, aB, aC, O, d, P, aD, n, Q int32
	var aE, R, aF, S, T, U, aG, aH, aI, V, W, o, aJ, X, x, y int32
	var aK, Y, aL, p, z, aM, aN, aO, aP, aQ, aR, aS, q, aT, A, aU int32
	var B, Z, aa, aV, aW, r, aX, aY, e, aZ, a0, a1, a2, a3, ab, a4 int32
	var ac, C, ad, s, ae, D, a5, a6, a7, f, t, E, af, u, ag, a8 int32
	var a9, i, ba, bb, bc, F, ah, ai, bd, G, be, bf, v, H, bg, aj int32
	var ak, al, bh, bi, bj, am, an, bk, I, bl, bm, w, J, bn, ao, ap int32
	var aq, bo, ar, bp, bq, br, bs, bt, bu, as, j, k, bv, at, bw, bx int32
	var au, g, h, av, by, bz, bA, bB, K, bC int32
	var aw int64
	var bD float64
	_, _ = bp, bz
	L = 0
	ax = m.G0
	c = ax - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = L
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l-24))))
	*(*uint8)(unsafe.Add(a, uint32(c)+115)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 115
	if l3 != 0 {
		goto o
	}
	N = 46116336
p:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 116
	m.StepsLeft = b - 1
	aB = Fn728(m, az, 8799490, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto b
	}
	O = l - 16
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if S != 0 {
		goto s
	}
t:
	if n == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W == 0 {
		goto g
	}
	o = W
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aJ == 1 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if X != 0 {
		o = X
		goto u
	}
g:
	x = 0
w:
	if x != 0 {
		y = x
		goto h
	}
	p = 0
	z = L
x:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	aN = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if z == 0 {
		goto i
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+115)))
	if aP&1 == 0 {
		goto i
	}
	if l3 != 0 {
		goto y
	}
	q = c + 80
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(aT)
	m.StepsLeft = b - 1
	A = Fn5512(m, p)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	if A != 0 {
		goto z
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aW
	aw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aw
i:
	r = l - 28
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	e = Fn5658(m, aY, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+115)))
	if a1&z != 0 {
		goto A
	}
B:
	if e == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto D
	}
	if ac == 1 {
		goto k
	}
	g = 10696252
	h = 0
c:
	if l3 != 0 {
		goto E
	}
	av = 46116728
F:
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	bz = Fn737(m, l1, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(bB-16)))
	*(*uint8)(unsafe.Add(a, uint32(K)+42)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = 11101648
d:
	m.StepsLeft = b - 1
	Fn5571(m, e)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
o:
	N = 46116384
	goto p
a:
	m.StepsLeft = b
	return
q:
	P = 0
	m.StepsLeft = b - 1
	Fn4521(m, P, 8421207, P)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
r:
	if l3 != 0 {
		goto G
	}
	R = 0
	m.StepsLeft = b - 1
	Fn23443(m, R, 2, 8539395, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	Q = 0
	m.StepsLeft = b - 1
	Fn4521(m, Q, 8539395, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
h:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if n == aK {
		p = y
		z = 1
		goto x
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn4521(m, Y, 8441884, Y)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if U == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		y = V
		goto h
	}
	goto t
H:
	aG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
v:
	x = o
	goto w
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	m.StepsLeft = b - 1
	Fn12441(m, c+80, aR+8, p, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
z:
	B = A
	Z = -1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = Z + 1
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if aV != 0 {
		B = B + 4
		Z = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	goto j
A:
	m.StepsLeft = b - 1
	Fn12442(m, c+96)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto B
C:
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a3 != 0 {
		goto b
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn4521(m, ab, 8587348, ab)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
J:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bx != 0 {
		goto K
	}
	au = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	goto d
M:
	bD = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = bD
	goto d
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	j = Fn23713(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn5030(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	at = k + 16
	if j != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+at))) = uint8(bw)
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
k:
	C = 0
	ad = 10696252
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s == C {
		g = ad
		h = C
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == 0 {
		g = ad
		h = C
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn4559(m, ae)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = D
	m.StepsLeft = b - 1
	a6 = Fn4566(m, D)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn4698(m, c+80)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5571(m, e)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
D:
	switch ac - 1 {
	case 0:
		goto k
	case 1:
		goto J
	case 2:
		goto M
	case 3:
		goto N
	default:
		goto Q
	}
R:
	f = l - 40
	t = D
	E = 0
	af = -1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 1
	ag = af + u
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a8 <= ag {
		g = t
		h = u
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = *(*int32)(unsafe.Add(a, uint32(a9+E)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ba == 18 {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+32))
	an = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if an != 0 {
		goto V
	}
W:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	w = bm
	J = bl << 4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if bn != 0 {
		goto Y
	}
Z:
	ap = 16
	w = w + ap
	J = J - ap
	goto X
l:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	bp = Fn4602(m, ar, c - -64)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[27]))
	if br == 0 {
		t = ar
		E = E + 4
		af = ag
		goto T
	}
	goto S
U:
	if l3 != 0 {
		goto aa
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ai != 0 {
		goto ab
	}
ac:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+16))
	v = bf
	H = be << 4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if bg != 0 {
		goto ae
	}
af:
	ak = 16
	v = v + ak
	H = H - ak
	goto ad
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	if bb != 0 {
		g = t
		h = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn12457(m, 9, 8965400, 1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = t
	h = u
	goto c
ag:
	m.StepsLeft = b - 1
	Fn13496(m, F, c+48, al)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn13555(m, F, i, c - -64, bi-16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto l
m:
	goto ag
f:
	al = f + 24
	goto m
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bd == ah {
		goto f
	}
	goto ac
ae:
	m.StepsLeft = b - 1
	aj = Fn13388(m, v, ah)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		al = aj
		goto m
	}
	goto af
ah:
	m.StepsLeft = b - 1
	Fn13496(m, i, c - -64, aq)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto l
n:
	goto ah
e:
	aq = f + 24
	goto n
V:
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if bk == am {
		goto e
	}
	goto W
Y:
	m.StepsLeft = b - 1
	ao = Fn13388(m, w, am)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		aq = ao
		goto n
	}
	goto Z
O:
	base.MemoryCopy(m, at, as, j)
	goto P
K:
	au = 3
	goto L
E:
	av = 46116776
	goto F
}
func Fn13645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aO, aP, aQ, aR, aS, ab, aT, ac, ad, ae, t, aU, af, ag, ah int32
	var aV, aW, aX, ai, aY, aj, ak, al, u, aZ, am, an, a0, a1, bF, bG int32
	var bH, bI, bJ, bK, ao, ap, aq, v, w, x, y, ar, as, at, au, z int32
	var av, aw, A, ax, ay, a2, B, C, D, E, e, a3, F, a4, G, H int32
	var I, f, a5, a6, a7, a8, a9, ba, bb, bc, bd, g, be, bf, bg, bh int32
	var o, p, az, bi, bj, h, bk, bl, bm, bn, i, J, K, aA, L, bo int32
	var aB, bp, N, O, aC, P, bq, aD, br, j, Q, R, aE, S, bs, aF int32
	var bt, T, U, aG, V, bu, aH, bv, aI, aJ, aK, aL, aM, W, bw, q int32
	var k, r, s, l, bx, by, bz, c, bA, n, bB, bC, bL, bM, X, bD int32
	var bE, Y, Z, aa, bN, aN int32
	d = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aO != 1869968492 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	ao = d
	ap = d
l:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	if aq == 0 {
		B = d
		C = d
		D = d
		E = d
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq == 1 {
		goto m
	}
	y = v + 8
	ar = x
	as = w
	at = w
	au = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if as < z {
		goto o
	}
	av = as
p:
	if z < at {
		goto q
	}
	aw = at
r:
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if au < A {
		goto s
	}
	ax = au
t:
	if A < ar {
		goto u
	}
	ay = ar
v:
	a2 = y + 8
	if uint32(a2) < uint32(v+aq<<3) {
		y = a2
		ar = ay
		as = av
		at = aw
		au = ax
		goto n
	}
	B = ay
	C = av
	D = aw
	E = ax
d:
	e = 63
	a3 = ap & e
	F = a3 + C&e
	a4 = ao & e
	G = a4 + E&e
	H = D&e + a3
	I = B&e + a4
	f = 6
	a5 = ap >> (uint(f) % 32)
	a6 = a5 + C>>(uint(f)%32)
	a7 = ao >> (uint(f) % 32)
	a8 = a7 + E>>(uint(f)%32)
	a9 = D>>(uint(f)%32) + a5
	ba = B>>(uint(f)%32) + a7
	bb = 2
	switch l1 - bb {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		aI = F
		aJ = bb
		aK = I
		aL = G
		aM = H
	}
e:
	W = 6
	bw = 63
	q = aM>>(uint(W)%32) + a9
	k = aK>>(uint(W)%32) + ba
	r = aJ
	s = (aL+bw)>>(uint(W)%32) + a8
	l = (aI+bw)>>(uint(W)%32) + a6
a:
	bx = 1
	by = -16777216
	bz = 16777215
	c = s - k
	bA = 65535
	n = l - q
	if base.B2i32(k < by)|base.B2i32(bz < s)|(base.B2i32(bA < c)|base.B2i32(bA < n))|(base.B2i32(q < by)|base.B2i32(bz < l)) != 0 {
		X = bx
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bB == 0 {
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+12)))
	if bL<<4 < c {
		X = bx
		goto b
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+14)))
	X = base.B2i32(bM<<4 < n)
b:
	switch r - 1 {
	case 0:
		goto A
	default:
		Y = c
		Z = c
		aa = n
	case 4:
		goto B
	case 5:
		goto C
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(r)
	bN = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aa
	aN = X
f:
	m.StepsLeft = b
	return aN & 255
j:
	if aO != 1398163232 {
		aN = 1
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(ab == 0)|base.B2i32(ab != aT) != 0 {
		af = ab
		ag = aT
		goto g
	}
	ac = aS + 1
	ad = 8637747
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if t == 0 {
		af = t
		ag = ae
		goto g
	}
	aU = 1
	if t == ae {
		ac = ac + aU
		ad = ad + aU
		goto D
	}
	af = t
	ag = ae
g:
	if af-ag != 0 {
		goto E
	}
	a0 = aQ
	a1 = aR
F:
	bF = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, a0, l0, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto G
	}
	aN = bH
	goto f
E:
	ah = aP + 24
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(ai == 0)|base.B2i32(ai != aY) != 0 {
		am = ai
		an = aY
		goto h
	}
	aj = aX + 1
	ak = 8637747
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if u == 0 {
		am = u
		an = al
		goto h
	}
	aZ = 1
	if u == al {
		aj = aj + aZ
		ak = ak + aZ
		goto I
	}
	am = u
	an = al
h:
	if am-an != 0 {
		ah = ah + 4
		goto H
	}
	a0 = aV
	a1 = aW
	goto F
G:
	m.StepsLeft = b
	return 0
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ao = bJ
	ap = bK
	goto l
m:
	B = x
	C = w
	D = w
	E = x
	goto d
o:
	av = z
	goto p
q:
	aw = z
	goto r
s:
	ax = A
	goto t
u:
	ay = A
	goto v
y:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+180))
	R = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if R < Q {
		goto J
	}
	aE = R
K:
	S = *(*int32)(unsafe.Add(a, uint32(j)+196))
	if S < aE {
		goto L
	}
	bs = S
M:
	if Q < R {
		goto N
	}
	aF = R
O:
	if aF < S {
		goto P
	}
	bt = S
Q:
	T = *(*int32)(unsafe.Add(a, uint32(j)+184))
	U = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if T < U {
		goto R
	}
	aG = U
S:
	V = *(*int32)(unsafe.Add(a, uint32(j)+200))
	if aG < V {
		goto T
	}
	bu = V
U:
	if U < T {
		goto V
	}
	aH = U
W:
	if V < aH {
		goto X
	}
	bv = V
Y:
	aI = bs + F
	aJ = 6
	aK = I - bv
	aL = G - bu
	aM = bt + H
	goto e
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+184))
	K = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if J < K {
		goto Z
	}
	aA = K
aa:
	L = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if aA < L {
		goto ab
	}
	bo = L
ac:
	if K < J {
		goto ad
	}
	aB = K
ae:
	if L < aB {
		goto af
	}
	bp = L
ag:
	N = *(*int32)(unsafe.Add(a, uint32(i)+180))
	O = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if N < O {
		goto ah
	}
	aC = O
ai:
	P = *(*int32)(unsafe.Add(a, uint32(i)+196))
	if aC < P {
		goto aj
	}
	bq = P
ak:
	if O < N {
		goto al
	}
	aD = O
am:
	if P < aD {
		goto an
	}
	br = P
ao:
	aI = F - bo
	aJ = 5
	aK = I - br
	aL = G - bq
	aM = H - bp
	goto e
w:
	bc = I + 31
	bd = 6
	g = int32(uint32(bc)>>(uint(bd)%32)) + ba
	be = G + 32
	bf = int32(uint32(be)>>(uint(bd)%32)) + a8
	if g != bf {
		goto ap
	}
	bg = 63
	bh = 31
	if be&bg+bc&bg-bh <= bh {
		goto aq
	}
	o = g
	p = g + 1
i:
	az = 1
	bi = H + 31
	bj = 6
	h = a9 + int32(uint32(bi)>>(uint(bj)%32))
	bk = F + 32
	bl = int32(uint32(bk)>>(uint(bj)%32)) + a6
	if h != bl {
		goto ar
	}
	bm = 63
	bn = 31
	if bk&bm+bi&bm-bn <= bn {
		goto as
	}
	q = h
	k = o
	r = az
	s = p
	l = h + 1
	goto a
ap:
	o = g
	p = bf
	goto i
aq:
	o = g - 1
	p = g
	goto i
ar:
	q = h
	k = o
	r = az
	s = p
	l = bl
	goto a
as:
	q = h - 1
	k = o
	r = az
	s = p
	l = h
	goto a
Z:
	aA = J
	goto aa
ab:
	bo = aA
	goto ac
ad:
	aB = J
	goto ae
af:
	bp = aB
	goto ag
ah:
	aC = N
	goto ai
aj:
	bq = aC
	goto ak
al:
	aD = N
	goto am
an:
	br = aD
	goto ao
J:
	aE = Q
	goto K
L:
	bs = aE
	goto M
N:
	aF = Q
	goto O
P:
	bt = aF
	goto Q
R:
	aG = T
	goto S
T:
	bu = aG
	goto U
V:
	aH = T
	goto W
X:
	bv = aH
	goto Y
z:
	X = 0
	goto b
C:
	Y = c
	Z = c
	aa = n * 3
	goto c
B:
	bD = 3
	bE = c * bD
	Y = (bE + bD) & -4
	Z = bE
	aa = n
	goto c
A:
	Y = (c + 15) >> 3 & -2
	Z = c
	aa = n
	goto c
}
func Fn13773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, u, ah, bE, ai, aj, ak, l, bF, o, al, bG, J, bH, K, bI int32
	var bJ, am, an, e, bK, ao, f, bL, ap, aq, ar, as, at, au, av, aw int32
	var ax, L, ay, bM, v, bN, w, bO, az, bP, aA, aB, p, aC, N, bQ int32
	var bR, aD, aE, g, aF, bS, bT, q, bU, x, bV, bW, aG, i, bX, y int32
	var O, bY, P, aH, aI, Q, R, bZ, S, aJ, aK, aL, z, T, b0, U int32
	var V, c, aM, b1, W, b2, aN, aO, b3, aP, b4, n, aQ, b5, aR, aS int32
	var b6, aT, aU, aV, b7, d, b8, aW, aX, b9, aY, ca, aZ, j, cb, a0 int32
	var cc, cd, r, a1, ce, a2, a3, a4, cf, a5, cg, a6, X, A, a7, a8 int32
	var B, Y, Z, a9, ba, h, C, aa, bb, bc, k, bd, be, ch, bf, D int32
	var bg, bh, bi, bj, bk, ab, ac, ci, bl, E, ad, ae, af, cj, ck, bm int32
	var bn, bo, cl, cm, bp, bq, cn, s, co, cp, ag, br, bs, bt, cq, cr int32
	var cs, bu, t int32
	var bv, F, ct, bw, G, cu, bx, cv, by, bz, H, bA, bB, cw, I, bC int64
	bD = m.G0
	u = bD - 16
	m.G0 = u
	m.StepsLeft = b - 1
	ah = Fn13763(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto g
	}
	if ah != 0 {
		t = ah
		goto b
	}
	ai = 0
	aj = l0 + l3*1348
	ak = aj + 52
	l = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	if l != 0 {
		goto k
	}
	o = ai
l:
	if l1 != 0 {
		goto m
	}
	J = ai
n:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+2756))
	K = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	bI = base.I32_div_s(K, int32(256))
	if uint32(l) < uint32(o) {
		goto o
	}
p:
	aE = l0 + l3*1348
	g = aE + 52
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+2756))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aE)+60))
	if q != 0 {
		goto q
	}
	x = 0
r:
	bV = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[29])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if l3 != 0 {
		goto s
	}
	aG = 4
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0+aG)))
	if l3 != 0 {
		goto u
	}
	y = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = base.I64_extend_i32_s(O)
	bY = base.B2i32(O < y)
	if O < y {
		goto v
	}
	F = bv
w:
	if F == 0 {
		goto x
	}
	ct = base.I64_div_u_s(base.I64_extend_i32_s(int32(64))<<16+int64(uint64(F)>>1), F)
	P = base.I32_wrap_i64(ct)
y:
	if 0^bY != 0 {
		goto z
	}
	aH = P
A:
	aI = y
	Q = aH
B:
	R = 0
	bw = base.I64_extend_i32_s(i)
	bZ = base.B2i32(i < R)
	if i < R {
		goto C
	}
	G = bw
D:
	if G == 0 {
		goto E
	}
	cu = base.I64_div_u_s(base.I64_extend_i32_s(int32(32))<<16+int64(uint64(G)>>1), G)
	S = base.I32_wrap_i64(cu)
F:
	if 0^bZ != 0 {
		goto G
	}
	aJ = S
H:
	aK = 16
	bx = base.I64_extend_i32_s(i)
	cv = int64(*(*int32)(unsafe.Add(a, uint32(aF+l3*516)+252)))
	by = bx * cv
	aL = base.I32_wrap_i64(int64(uint64(by+by>>63+32768) >> 16))
	if aK <= aL {
		goto I
	}
	z = aL
J:
	T = 0
	bz = base.I64_extend_i32_s(i)
	b0 = base.B2i32(i < T)
	if i < T {
		goto K
	}
	H = bz
L:
	if H == 0 {
		goto M
	}
	bA = base.I64_extend_i32_s(z)
	if z < 0 {
		goto N
	}
	bB = bA
O:
	cw = base.I64_div_u_s(bB<<16+int64(uint64(H)>>1), H)
	U = base.I32_wrap_i64(cw)
P:
	if base.B2i32(z < 0)^b0 != 0 {
		goto Q
	}
	V = U
R:
	if uint32(q) < uint32(x) {
		goto S
	}
T:
	X = 0
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if A == X {
		t = X
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a7 == 0 {
		t = X
		goto b
	}
	a8 = A + a7*44
	B = A
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if Y != 0 {
		goto V
	}
W:
	ba = B + 44
	if uint32(ba) < uint32(a8) {
		B = ba
		goto U
	}
	h = A
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = h + 28
	aa = h + 24
	bb = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bc = 0
	k = bb
	bd = bc
	be = bc
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bf = ch & 1
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if D != 0 {
		goto Z
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bk == bj {
		goto c
	}
	ab = bj
	ac = bk
aa:
	if ab&1 == 0 {
		goto ab
	}
ac:
	bl = 1
	if ab&bl != 0 {
		E = D
		ad = bl
		ae = C
		goto h
	}
	E = ac
	ad = 0
	ae = aa
h:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 0 {
		goto ad
	}
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	s = cn
af:
	if ad != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
c:
	ag = be + bf
	br = bd + base.B2i32(bf == 0)
	bs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bs != bb {
		k = bs
		bd = br
		be = ag
		goto Y
	}
	bt = 0
	cq = base.B2i32(ag != bt) & base.B2i32(uint32(br) <= uint32(ag))
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cr == bt {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cs == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
i:
	bu = h + 44
	if uint32(bu) < uint32(a8) {
		h = bu
		goto X
	}
	t = 0
b:
	m.G0 = u + 16
	m.StepsLeft = b
	return t
g:
	m.StepsLeft = b
	return 0
k:
	bF = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = l + bF*44
	goto l
m:
	al = 12
	bG = *(*int32)(unsafe.Add(a, uint32(l2+l1*al-al)))
	J = bG
	goto n
o:
	bJ = base.I32_div_s(K*6000, int32(2048))
	if uint32(K+255) < 511 {
		goto ah
	}
	am = bI
ai:
	an = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	e = l
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if bK == an {
		goto ak
	}
al:
	aB = e + 44
	if uint32(aB) < uint32(o) {
		e = aB
		goto aj
	}
	p = l
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = p + 20
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if N == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if p == bQ {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(p+24))) = bR
j:
	aD = p + 44
	if uint32(aD) < uint32(o) {
		p = aD
		goto am
	}
	goto p
ah:
	am = 1
	goto ai
ak:
	ao = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
	f = l
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if an != 0-bL {
		goto d
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(f+2))))
	if ap <= ao {
		goto d
	}
	aq = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(f+8))))
	if aq < ar {
		goto ao
	}
	as = ar
ap:
	at = int32(*(*int16)(unsafe.Add(a, uint32(e)+6)))
	au = int32(*(*int16)(unsafe.Add(a, uint32(f+6))))
	if au < at {
		goto aq
	}
	av = au
ar:
	aw = as - av
	if aw < am {
		goto d
	}
	ax = ap - ao
	if J == 0 {
		v = ax
		goto e
	}
	L = base.I32_div_s(ax<<10, J)
	if 11024 < L {
		v = 32000
		goto e
	}
	if L < 1025 {
		v = 0
		goto e
	}
	ay = L - 1024
	bM = base.I32_div_u_s(ay*ay, int32(3000))
	v = bM
e:
	bN = base.I32_div_s(bJ, aw)
	w = v + bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if w < bO {
		goto as
	}
at:
	az = f + 28
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if bP <= w {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e
	*(*int32)(unsafe.Add(a, uint32(az))) = w
d:
	aA = f + 44
	if uint32(aA) < uint32(o) {
		f = aA
		goto an
	}
	goto al
ao:
	as = aq
	goto ap
aq:
	av = at
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	goto at
q:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	x = q + bU*44
	goto r
s:
	aG = 12
	goto t
u:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+12)))
	aI = bX
	Q = 0
	goto B
v:
	F = 0 - bv
	goto w
x:
	P = 2147483647
	goto y
z:
	aH = y - P
	goto A
C:
	G = 0 - bw
	goto D
E:
	S = 2147483647
	goto F
G:
	aJ = R - S
	goto H
I:
	z = aK
	goto J
K:
	H = 0 - bz
	goto L
M:
	U = 2147483647
	goto P
N:
	bB = 0 - bA
	goto O
Q:
	V = T - U
	goto R
S:
	c = q
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+10)))
	if aM < Q {
		goto a
	}
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aJ < b1 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if W == 4 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aM<<1 < Q*3 {
		goto av
	}
	aN = 0
aw:
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aO == 0 {
		goto ax
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = b4
	aQ = aO
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	aR = aP - b5
	aS = aR >> 31
	if aR^aS-aS < V {
		goto az
	}
aA:
	aT = aQ - 1
	if aT != 0 {
		n = n + 44
		aQ = aT
		goto ay
	}
	aU = aP
aB:
	m.StepsLeft = b - 1
	aV = Fn13781(m, g, aU, base.I32_extend8_s(W), aI&255, bW, u+12)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto g
	}
	if aV != 0 {
		t = aV
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(u)+12))
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b8)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	bC = base.I64_extend16_s(base.I64_extend_i32_u(aW)) * bx
	aX = base.I32_wrap_i64(int64(uint64(bC+bC>>63+32768) >> 16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
a:
	aZ = c + 44
	if uint32(aZ) < uint32(x) {
		c = aZ
		goto au
	}
	j = q
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cb != 4 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a0 == 0 {
		goto f
	}
	cc = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = cd
	a1 = a0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	a2 = cc - ce
	a3 = a2 >> 31
	if V <= a2^a3-a3 {
		goto aE
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r+36)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cf
	a5 = r + 40
	cg = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = j
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = j
f:
	a6 = j + 44
	if uint32(a6) < uint32(x) {
		j = a6
		goto aC
	}
	goto T
av:
	aN = b2
	goto aw
aF:
	b9 = *(*int32)(unsafe.Add(a, uint32(n+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	aY = n + 40
	ca = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = c
	goto a
ax:
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	aU = b3
	goto aB
az:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+13))))
	if b6 == W {
		goto aF
	}
	goto aA
aE:
	a4 = a1 - 1
	if a4 != 0 {
		r = r + 44
		a1 = a4
		goto aD
	}
	goto f
V:
	Z = Y
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = B
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if a9 != Y {
		Z = a9
		goto aG
	}
	goto W
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bh = base.B2i32(bg != 0) & base.B2i32(bg != h)
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bi != 0 {
		ab = bh
		ac = bi
		goto aa
	}
	if bh != 0 {
		E = D
		ad = 1
		ae = C
		goto h
	}
	goto c
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ci == 0 {
		goto c
	}
	goto ac
ad:
	cj = int32(*(*int16)(unsafe.Add(a, uint32(k)+2)))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(E)+2)))
	bm = cj - ck
	bn = 31
	bo = bm >> (uint(bn) % 32)
	cl = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(af))))
	bp = cl - cm
	bq = bp >> (uint(bn) % 32)
	if uint32(bp^bq-bq) <= uint32(bm^bo-bo) {
		s = af
		goto af
	}
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	co = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	cp = co | 2
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(cp)
	goto c
}
func Fn14259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	a := m.M
	var r, ab, d, ac, c, ad, s, ae, f, g, af, t, ag, a6, ah, z int32
	var n, P, ai, A, aj, u, ak, B, C, al, Q, am, an, ao, v, j int32
	var k, ap, aq, D, l, ar, as, E, e, a7, F, o, at, G, au, R int32
	var H, av, S, aw, ax, ay, w, p, az, q, T, h, aA, a8, a9, aB int32
	var aC, ba, U, V, I, W, X, i, aD, bb, bc, aE, aF, Y, bd, Z int32
	var J, aa, be, aG, aH, K, x, aI, aJ, aK, L, aL, bf, aM, aN, aO int32
	var aP, aQ, aR, aS, bg, aT, aU, N, y, aV, aW, aX, O, aY, bh, aZ int32
	var a0, a1, a2, a3, a4, a5 int32
	_, _ = bf, bh
	r = 0
	if l6 != 0 {
		goto i
	}
	ab = r
j:
	d = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if l6 != 0 {
		goto k
	}
	ac = 516
l:
	c = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if 2 <= uint32(l1) {
		goto m
	}
	D = r
	l = r
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if 2 <= uint32(l3) {
		goto o
	}
	q = D
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if l == 0 {
		goto e
	}
	T = l
	h = d + 36
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = h - 32
	switch T {
	case 0:
		goto e
	case 1:
		goto r
	default:
	}
	aB = h - 28
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(aA)))
	V = ba - U
	if aC <= V {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = V
	I = U
	W = V
f:
	*(*int32)(unsafe.Add(a, uint32(h-24))) = I + W
	*(*int32)(unsafe.Add(a, uint32(h-20))) = I
	T = T - 1
	h = h + 32
	goto q
i:
	ab = 1032
	goto j
k:
	ac = 1548
	goto l
m:
	ad = l1
	s = l2
	ae = 0
	f = r
	g = r
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = s + 2
	t = ae & 1
	if t != 0 {
		goto u
	}
	ag = s
v:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
	if t != 0 {
		goto w
	}
	ah = af
x:
	z = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
	n = a6 - z
	if t != 0 {
		goto y
	}
	P = c
z:
	ai = P + 4
	if t != 0 {
		goto A
	}
	A = f
B:
	if A == 0 {
		v = ai
		goto c
	}
	aj = A << 5
	u = P + 36
	ak = A
	B = aj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = u - 32
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if z < al {
		goto D
	}
	if z == al {
		goto E
	}
	an = 32
	ao = ak - 1
	if ao != 0 {
		u = u + an
		ak = ao
		B = B - an
		goto C
	}
	v = ai + aj
c:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	if t != 0 {
		goto F
	}
	j = f + 1
	k = g
a:
	ap = 1
	aq = ad - 2
	if uint32(ap) < uint32(aq) {
		ad = aq
		s = s + 4
		ae = ap
		f = j
		g = k
		goto t
	}
	D = j
	l = k
	goto n
u:
	ag = af
	goto v
w:
	ah = s
	goto x
y:
	P = d
	goto z
A:
	A = g
	goto B
D:
	if B == 0 {
		v = C
		goto c
	}
	base.MemoryCopy(m, u, C, B)
	v = C
	goto c
E:
	Q = u - 28
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if n < 0 {
		goto G
	}
	if n <= am {
		j = f
		k = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	j = f
	k = g
	goto a
G:
	if am <= n {
		j = f
		k = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	j = f
	k = g
	goto a
F:
	j = f
	k = g + 1
	goto a
o:
	ar = c + 4
	as = l3
	E = l4
	e = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+2)))
	o = a7 - F
	if e == 0 {
		w = ar
		goto d
	}
	at = e << 5
	G = 0
	au = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = G + c
	H = R + 4
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if F < av {
		goto J
	}
	if F == av {
		goto K
	}
	ax = au - 1
	if ax != 0 {
		G = G + 32
		au = ax
		goto I
	}
	w = ar + at
d:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	p = e + 1
b:
	az = as - 2
	if 1 < uint32(az) {
		as = az
		E = E + 4
		e = p
		goto H
	}
	q = p
	goto p
J:
	ay = at - G
	if ay == 0 {
		w = H
		goto d
	}
	base.MemoryCopy(m, R+36, H, ay)
	w = H
	goto d
K:
	S = R + 8
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if o < 0 {
		goto L
	}
	if o <= aw {
		p = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	p = e
	goto b
L:
	if aw <= o {
		p = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	p = e
	goto b
e:
	if q == 0 {
		goto g
	}
	X = q
	i = c + 36
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = i - 32
	switch X {
	case 0:
		goto g
	case 1:
		goto N
	default:
	}
	aE = i - 28
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y - bd
	if Z <= aF {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = Z
	J = Y
	aa = Z
h:
	*(*int32)(unsafe.Add(a, uint32(i-20))) = J + aa
	*(*int32)(unsafe.Add(a, uint32(i-24))) = J
	X = X - 1
	i = i + 32
	goto M
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(h-28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	I = a9
	W = a8
	goto f
s:
	I = U
	W = aC
	goto f
g:
	if l != 0 {
		goto P
	}
Q:
	if q != 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
N:
	bb = *(*int32)(unsafe.Add(a, uint32(i-28)))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = bc
	aa = bb
	goto h
O:
	J = Y
	aa = aF
	goto h
P:
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be - l5
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = l - 1
	if aH != 0 {
		goto T
	}
	aR = aG
	aS = d + 4
U:
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR + l5
	goto Q
T:
	K = aG
	x = d + 44
	aI = aH
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = x + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = base.I32_div_s(aK-K, int32(2))
	aL = L + K
	bf = base.B2i32(L < l5)
	if L < l5 {
		goto W
	}
	aM = K + l5
X:
	*(*int32)(unsafe.Add(a, uint32(x-32))) = aM
	if L < l5 {
		goto Y
	}
	aN = aK - l5
Z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = x + 32
	aQ = aI - 1
	if aQ != 0 {
		K = aO
		x = aP
		aI = aQ
		goto V
	}
	aR = aO
	aS = aP - 40
	goto U
W:
	aM = aL
	goto X
Y:
	aN = aL
	goto Z
R:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg - l5
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = q - 1
	if aU != 0 {
		goto aa
	}
	a4 = aT
	a5 = c + 4
ab:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4 + l5
	goto S
aa:
	N = aT
	y = c + 44
	aV = aU
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = y + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	O = base.I32_div_s(aX-N, int32(2))
	aY = O + N
	bh = base.B2i32(O < l5)
	if O < l5 {
		goto ad
	}
	aZ = N + l5
ae:
	*(*int32)(unsafe.Add(a, uint32(y-32))) = aZ
	if O < l5 {
		goto af
	}
	a0 = aX - l5
ag:
	*(*int32)(unsafe.Add(a, uint32(aW))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = y + 32
	a3 = aV - 1
	if a3 != 0 {
		N = a1
		y = a2
		aV = a3
		goto ac
	}
	a4 = a1
	a5 = a2 - 40
	goto ab
ad:
	aZ = aY
	goto ae
af:
	a0 = aY
	goto ag
}
func Fn14677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, ab, ac, g, t, ad, ae, af, u, ag, ah, v, ai, w, aj int32
	var ak, al, x, am, an, ao, y, ap, h, aq, ar, as, at, au, av, i int32
	var aw, ax, ay, az, z, A, aA, B, j, C, aB, aC, aD, D, aE, aF int32
	var E, aG, aH, aI, F, aJ, aK, aL, aM, aN, k, aO, aP, d, G, aQ int32
	var aR, aS, aT, aU, aV, H, aW, aX, I, aY, aZ, l, a0, a1, a2, a3 int32
	var a4, a5, J, K, n, a6, a7, o, L, a8, a9, ba, N, bb, bc, O int32
	var bd, P, be, bf, bg, p, Q, bh, bi, R, bj, q, bk, bl, bm, bn int32
	var r, bo, bp, S, bq, br, e, T, bs, U, s, V, bt, bu, bv, W int32
	var bw, bx, X, by, bz, Y, bA, Z, aa int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) == c {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if f == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&ab&16384 == 0 {
		goto b
	}
	if l3 == -1 {
		goto g
	}
	w = l3 * 28
	aj = *(*int32)(unsafe.Add(a, uint32(f+w)+4))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(al+w)+4)) = 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&x&8192 != 0 {
		goto h
	}
	h = x
i:
	if l2&h&256 != 0 {
		goto j
	}
	i = h
k:
	if l2&i&128 != 0 {
		goto l
	}
	F = i
m:
	if F&l2&16 != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if k == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&aO&32 == 0 {
		goto c
	}
	if l3 == -1 {
		goto p
	}
	l = l3 << 4
	a0 = *(*int32)(unsafe.Add(a, uint32(k+l)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+l)+8))
	m.StepsLeft = b - 1
	Fn14566(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	J = a5 + l
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = K
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	if n == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&a6&512 == 0 {
		goto d
	}
	if l3 == -1 {
		goto q
	}
	P = l3 * 20
	be = *(*int32)(unsafe.Add(a, uint32(n+P)+8))
	m.StepsLeft = b - 1
	Fn14566(m, l0, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(bg+P)+8)) = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&p&32768 != 0 {
		goto r
	}
	q = p
s:
	if l2&q&8 != 0 {
		goto t
	}
	r = q
u:
	if l2&r&4096 != 0 {
		goto v
	}
	e = r
w:
	if l2&e&64 != 0 {
		goto x
	}
	Z = e
y:
	if l3 == -1 {
		goto z
	}
	aa = l2 & -16929
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = Z & (aa ^ -1)
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < ac {
		goto B
	}
	v = f
C:
	m.StepsLeft = b - 1
	Fn14566(m, l0, v)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	goto b
B:
	g = 4
	t = c
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+g)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = t + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if u < ag {
		g = g + 28
		t = u
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	v = ah
	goto C
a:
	m.StepsLeft = b
	return
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am & -17
	an = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	m.StepsLeft = b - 1
	Fn14566(m, l0, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = y
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	h = ap
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	m.StepsLeft = b - 1
	Fn14566(m, l0, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au & -16385
	av = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	i = av
	goto k
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	m.StepsLeft = b - 1
	Fn14566(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+188)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if A != 0 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH & -1025
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	F = aI
	goto m
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	if aA != 0 {
		goto G
	}
	E = A
H:
	m.StepsLeft = b - 1
	Fn14566(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = 0
	goto F
G:
	B = 0
	j = B
	C = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+j)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = C + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	if uint32(D) < uint32(aE) {
		j = j + 4
		C = D
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	E = aF
	goto H
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+44)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN & -4097
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if 0 < aP {
		goto J
	}
	I = k
K:
	m.StepsLeft = b - 1
	Fn14566(m, l0, I)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+212)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ & -8193
	goto c
J:
	d = 8
	G = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+d-8)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+d)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	H = G + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if H < aW {
		d = d + 16
		G = H
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	I = aX
	goto K
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if 0 < a7 {
		goto M
	}
	O = n
N:
	m.StepsLeft = b - 1
	Fn14566(m, l0, O)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+204)) = 0
	goto d
M:
	o = 8
	L = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+o)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = L + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if N < bb {
		o = o + 20
		L = N
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	O = bc
	goto N
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if Q != 0 {
		goto P
	}
	R = p
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj & -65537
	q = R
	goto s
P:
	m.StepsLeft = b - 1
	Fn14566(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	R = bi
	goto Q
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.StepsLeft = b - 1
	Fn14566(m, l0, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm & -65
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	r = bn
	goto u
v:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn14566(m, l0, bo)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(S)
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bq & -9
	br = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	e = br
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if T != 0 {
		goto R
	}
	Y = e
S:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA & -32769
	Z = Y
	goto y
R:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs != 0 {
		goto T
	}
	X = T
U:
	m.StepsLeft = b - 1
	Fn14566(m, l0, X)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+232)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	Y = bz
	goto S
T:
	U = 0
	s = U
	V = U
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+s)))
	m.StepsLeft = b - 1
	Fn14566(m, l0, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	W = V + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(W) < uint32(bw) {
		s = s + 4
		V = W
		goto V
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	X = bx
	goto U
z:
	aa = l2
	goto A
}
func Fn14786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aK, c, aL, aM, aN, aO, aP, aQ, aR, d, aS, aT, aU, N, O int32
	var aV, aW, P, Q, R, S, x, y, n, T, U, z, aX, V, A, B int32
	var aY, W, X, aZ, a0, a1, Y, Z, g, j, o, aa, p, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, C, ao, ap, a2, a3, aq int32
	var k, ar, D, as, at, E, l, F, G, q, H, I, a4, au, a5, av int32
	var a6, a7, aw, a8, ax, a9, ba, bb, bc, bd, be, bf, ay, az, aA, h int32
	var J, aB, i, K, e, aC, bg, bh, bi, aD, bj, aE, aF, aG, bk, r int32
	var s, aH, bl, bm, aI, bn, bo, bp, bq, br, bs, bt, aJ, t, u, bu int32
	var bv, bw, bx, v, w, by, L int32
	f = 0
	aK = m.G0
	c = aK - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if base.B2i32(l3 <= f)|base.B2i32(l4 <= f) != 0 {
		L = f
		goto g
	}
	m.StepsLeft = a - 1
	aL = Fn14784(m, l0, c+44, c+40, c+28, c+20, c+16, c+36, c+32, c+12)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if uint32(aN-3) <= 1 {
		goto l
	}
	m.StepsLeft = a - 1
	aQ = Fn14475(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
m:
	if d == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	aT = Fn14777(m, l0, d, base.B2i32(aS == 2))
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	O = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aV = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch aV - 2 {
	case 0, 2:
		goto n
	default:
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Y = N
	Z = O
	g = f
	j = f
	o = aW
	aa = f
o:
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	ab = base.I32_div_s(l2, p)
	ac = 0
	if ac < ab {
		goto p
	}
	ad = ac
q:
	ae = l2 + l4
	af = base.I32_div_s(ae, p)
	ag = Y - 1
	if af < ag {
		goto r
	}
	ah = ag
s:
	ai = l1 + l3
	aj = base.I32_div_s(ai, p)
	ak = Z - 1
	if aj < ak {
		goto t
	}
	al = ak
u:
	am = base.I32_div_s(l1, p)
	an = 0
	if an < am {
		goto v
	}
	C = an
w:
	ao = 2
	ap = 0
	m.StepsLeft = a - 1
	a2 = Fn14564(m, l0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aq = 0
	k = ad
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= ah {
		goto y
	}
	if g != 0 {
		goto z
	}
A:
	if j == 0 {
		v = d
		w = o
		goto h
	}
	m.StepsLeft = a - 1
	Fn4982(m, j)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = d
	w = o
h:
	if w == 0 {
		L = v
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, w)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	L = v
g:
	m.G0 = c + 48
	m.StepsLeft = a
	return L
b:
	bx = *(*int32)(unsafe.Add(b, uint32(c)+12))
	v = 0
	w = bx
	goto h
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	aO = Fn14476(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aO
	goto m
e:
	m.StepsLeft = a - 1
	Fn14477(m, d)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if t != 0 {
		goto B
	}
i:
	if u == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4982(m, u)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
j:
	t = aJ
	u = 0
	goto e
d:
	aJ = 0
	goto j
n:
	P = N * O
	Q = 0
	if Q < P {
		goto C
	}
	R = Q
D:
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = R
	y = S + 4
	n = f
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto F
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	if aX != 0 {
		goto G
	}
	V = z
H:
	A = V * z
	if A <= 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn5043(m, A, 1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	W = 1
	m.StepsLeft = a - 1
	X = Fn5043(m, n+W, W)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if X == 0 {
		aJ = B
		goto j
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	Y = a0
	Z = a1
	g = B
	j = X
	o = S
	aa = A
	goto o
C:
	R = P
	goto D
F:
	T = *(*int32)(unsafe.Add(b, uint32(y)))
	if n < T {
		goto I
	}
	U = n
J:
	x = x - 1
	y = y + 8
	n = U
	goto E
I:
	U = T
	goto J
G:
	V = z << 2
	goto H
p:
	ad = ab
	goto q
r:
	ah = af
	goto s
t:
	al = aj
	goto u
v:
	C = am
	goto w
y:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+28))
	D = ar * k
	as = D + ar
	at = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if as < at {
		goto K
	}
	E = at
L:
	l = C
	F = aq
	G = C << (uint(ao) % 32)
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l <= al {
		goto N
	}
	aq = F
	k = k + 1
	goto x
K:
	E = as
	goto L
k:
	az = q + H
	if az < I {
		goto O
	}
	aA = I
P:
	h = D
	J = ay
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < E {
		goto R
	}
	l = l + 1
	F = J
	G = G + 4
	goto M
S:
	be = *(*int32)(unsafe.Add(b, _consts[31]))
	*(*int32)(unsafe.Add(b, uint32(c))) = be
	m.StepsLeft = a - 1
	Fn14473(m, 2, 8790125, c)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = g
	u = j
	goto e
N:
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	H = q * l
	I = *(*int32)(unsafe.Add(b, uint32(c)+44))
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch a4 - 2 {
	case 0, 2:
		goto T
	default:
	}
	au = q*k*I + H*(E-D)
	a5 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	if a5 != 0 {
		goto U
	}
	av = au
V:
	m.StepsLeft = a - 1
	a6 = Fn14563(m, l0, av+a2)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto S
	}
	ay = F
	goto k
T:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aa
	aw = 3
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ax = o + l<<(uint(aw)%32) + a8*k<<(uint(aw)%32)
	a9 = *(*int32)(unsafe.Add(b, uint32(ax)))
	ba = *(*int32)(unsafe.Add(b, uint32(ax)+4))
	m.StepsLeft = a - 1
	bb = Fn14785(m, a9, j, ba, g, c+8, l0)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		ay = 0
		goto k
	}
	m.StepsLeft = a - 1
	Fn14472(m, 8622883, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	t = g
	u = j
	goto e
U:
	av = au << 2
	goto V
O:
	aA = az
	goto P
W:
	h = h + 1
	J = e
	goto Q
R:
	aB = h - l2
	i = H
	K = ap - l1<<(uint(ao)%32) + q*G
	e = J
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aA <= i {
		goto W
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	bg = *(*int32)(unsafe.Add(b, uint32(c)+16))
	switch bg - 2 {
	case 0, 2:
		goto Y
	default:
	}
	if aC != 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	aD = Fn14555(m, l0)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aD != -1 {
		goto aa
	}
	aE = 0
ab:
	r = aE
	s = e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = r
	aH = s
ac:
	if base.B2i32(i < l1)|base.B2i32(ai <= i)|(base.B2i32(i < 0)|base.B2i32(h < l2)) != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if base.B2i32(bl <= i)|base.B2i32(ae <= h)|base.B2i32(h < 0) != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if bm <= h {
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	if bn != 0 {
		goto ad
	}
	bq = *(*int32)(unsafe.Add(b, uint32(d)))
	br = *(*int32)(unsafe.Add(b, uint32(bq+aB<<2)))
	*(*uint8)(unsafe.Add(b, uint32(br+(ap-l1)+i))) = uint8(aI)
c:
	i = i + 1
	K = K + 4
	e = aH
	goto X
Y:
	if aC != 0 {
		goto ae
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(e+g))))
	r = bk
	s = e + 1
	goto f
Z:
	m.StepsLeft = a - 1
	bh = Fn14559(m, c+24, l0)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		aH = e
		goto ac
	}
	r = 0
	s = e
	goto f
aa:
	aE = aD
	goto ab
ae:
	aF = *(*int32)(unsafe.Add(b, uint32(e+g)))
	aG = 16711935
	r = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	s = e + 4
	goto f
ad:
	bo = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[32])))
	bp = *(*int32)(unsafe.Add(b, uint32(bo+aB<<2)))
	*(*int32)(unsafe.Add(b, uint32(bp+K))) = aI
	goto c
z:
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Fn4982(m, t)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn15011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	a := m.M
	var eu, bw, e, c, F, G, H, ev, ew, ex, pT, bx, ey, by, ez, pU int32
	var bz, eA, eB, bA, eC, eD, eE, eF, eG, eH, eI, eJ, pV, pW, eK, I int32
	var J, K, eL, eM, eN, pX, bB, eO, bC, eP, pY, bD, eQ, eR, bE, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, pZ, p0, e0, L, N, O, e1, bF, e2 int32
	var e3, e4, bG, e5, e6, e7, e8, e9, bH, fa, fb, fc, fd, fe, ff, fg int32
	var fh, p1, p2, g, y, p3, bI, P, fi, bJ, fj, fk, fl, fm, fn, bK int32
	var fo, fp, fq, fr, fs, ft, bL, fu, bM, fv, k, l, fw, fx, fy, fz int32
	var bN, fA, fB, fC, fD, fE, fF, fG, fH, bO, bP, fI, Q, R, S, fJ int32
	var bQ, fK, fL, fM, bR, fN, fO, fP, fQ, bS, bT, fR, fS, fT, fU, fV int32
	var fW, fX, bU, fY, fZ, f0, f1, f2, p4, f3, T, U, V, f4, bV, f5 int32
	var f6, f7, bW, f8, f9, ga, gb, gc, bX, gd, ge, gf, gg, gh, gi, gj int32
	var gk, p5, p6, n, z, p7, bY, W, gl, bZ, gm, gn, gp, gq, gr, b0 int32
	var gs, gt, gu, gv, gw, gx, b1, gy, b2, gz, o, p, gA, gB, gC, gD int32
	var b3, gE, gF, gG, gH, gI, gJ, gK, gL, b4, b5, b6, X, f, A, Y int32
	var gM, gN, gO, b7, b8, gP, gQ, gR, gS, b9, ca, gT, gU, Z, gV, aa int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, cb, cc, q, g4, ab, ac, ad, g5 int32
	var cd, g6, g7, g8, ce, g9, ha, hb, hc, cf, cg, hd, he, hf, hg, hh int32
	var hi, hj, ch, hk, hl, hm, hn, ho, ae, hp, hq, hr, hs, af, ht, ag int32
	var ah, ai, hu, hv, hw, p8, ci, hx, cj, hy, p9, ck, hz, hA, cl, hB int32
	var hC, hD, hE, hF, hG, hH, hI, qa, qb, hJ, aj, ak, al, hK, cm, hL int32
	var hM, hN, cn, hO, hP, hQ, hR, hS, co, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, qc, qd, h, B, qe, cp, am, h1, cq, h2, h3, h4, h5, h6, cr int32
	var h7, h8, h9, ia, ib, ic, cs, id, ct, ie, r, s, ig, ih, ii, ij int32
	var cu, ik, il, im, in, io, ip, iq, ir, cv, cw, d, is, an, ao, ap int32
	var it, cx, iu, iv, iw, cy, ix, iy, iz, iA, iB, cz, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, qf, qg, iK, cA, aq, cB, iL, cC, iM, iN, ar, iO int32
	var iP, iQ, iR, iS, cD, iT, iU, iV, iW, iX, iY, iZ, as, at, au, i0 int32
	var cE, i1, i2, i3, cF, i4, i5, i6, i7, cG, cH, i8, i9, ja, jb, jc int32
	var jd, je, cI, jf, jg, jh, ji, jj, av, jk, jl, jm, jn, aw, ax, ay int32
	var jo, cJ, jp, jq, jr, cK, js, jt, ju, jv, cL, cM, jw, jx, jy, jz int32
	var jA, jB, jC, cN, jD, jE, jF, jG, jH, qh, jI, cO, az, cP, jJ, jK int32
	var jL, jM, jN, jO, jP, aA, jQ, jR, cQ, cR, jS, jT, jU, jV, jW, i int32
	var C, qi, cS, aB, jX, cT, jY, jZ, j0, j1, j2, cU, j3, j4, j5, j6 int32
	var j7, j8, cV, j9, cW, ka, t, u, kb, kc, kd, ke, cX, kf, kg, kh int32
	var ki, kj, kk, kl, km, cY, cZ, kn, aC, aD, aE, ko, c0, kp, kq, kr int32
	var c1, ks, kt, ku, kv, kw, c2, kx, ky, kz, kA, kB, kC, kD, kE, qj int32
	var qk, kF, kG, c3, c4, kH, c5, kI, aF, aG, kJ, c6, c7, kK, kL, kM int32
	var kN, kO, kP, aH, aI, aJ, kQ, c8, kR, kS, kT, c9, kU, kV, kW, kX int32
	var kY, da, kZ, k0, k1, k2, k3, k4, k5, k6, ql, qm, k7, aK, aL, aM int32
	var k8, db, k9, la, lb, dc, lc, ld, le, lf, lg, dd, lh, li, lj, lk int32
	var ll, lm, ln, lo, qn, qo, aN, de, lp, df, lq, lr, qp, dg, dh, ls int32
	var lt, lu, lv, di, dj, lw, lx, aO, ly, aP, lz, lA, lB, lC, lD, lE int32
	var lF, lG, dk, dl, lH, aQ, aR, aS, lI, dm, lJ, lK, lL, dn, lM, lN int32
	var lO, lP, lQ, do, lR, lS, lT, lU, lV, lW, lX, lY, qq, qr, lZ, l9 int32
	var ma, mb, mc, qs, md, me, dp, mf, mg, dq, dr, mh, ds, mi, dt, mj int32
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, aT, aU, aV, mu, du, mv int32
	var mw, mx, dv, my, mz, mA, mB, mC, dw, mD, mE, mF, mG, mH, mI, mJ int32
	var mK, qt, qu, mL, mM, dx, dy, mN, dz, mO, aW, aX, mP, dA, dB, mQ int32
	var mR, mS, mT, mU, mV, aY, aZ, a0, mW, mX, mY, qv, dC, mZ, dD, m0 int32
	var qw, dE, m1, m2, dF, m3, m4, m5, m6, m7, m8, m9, na, qx, qy, j int32
	var D, qz, dG, a1, nb, dH, nc, nd, ne, nf, ng, dI, nh, ni, nj, nk int32
	var nl, nm, dJ, nn, dK, no, v, w, np, nq, nr, ns, dL, nt, nu, nv int32
	var nw, nx, ny, nz, nA, dM, dN, nB, a2, a3, a4, nC, dO, nD, nE, nF int32
	var dP, nG, nH, nI, nJ, nK, dQ, nL, nM, nN, nO, nP, nQ, nR, nS, qA int32
	var qB, dR, nT, a5, nU, a6, a7, a8, nV, nW, nX, qC, dS, nY, dT, nZ int32
	var qD, dU, n0, dV, dW, n1, n2, n3, n4, n5, n6, n7, n8, n9, qE, dX int32
	var oa, ob, oc, od, a9, qF, oe, ba, of, bb, bc, bd, og, oh, oi, qG int32
	var dY, oj, dZ, ok, qH, d0, ol, d1, d2, om, on, oo, op, oq, or, os int32
	var ot, ou, qI, d3, ov, d4, be, qJ, ow, qK, ox, qL, bf, qM, oy, oz int32
	var oA, bg, bh, bi, oB, oC, oD, qN, d5, oE, d6, oF, qO, d7, oG, d8 int32
	var d9, oH, oI, oJ, oK, oL, oM, oN, oO, oP, qP, ea, oQ, eb, oR, oS int32
	var E, qQ, oT, oU, qR, oV, qS, bj, qT, oW, oX, oY, bk, bl, bm, oZ int32
	var o0, o1, qU, ec, o2, ed, o3, qV, ee, o4, ef, eg, o5, o6, o7, o8 int32
	var o9, pa, pb, pc, pd, qW, eh, pe, ei, x, qX, pf, qY, pg, qZ, bn int32
	var q0, ph, bo, ej, pi, bp, bq, br, pj, pk, pl, q1, ek, pm, el, pn int32
	var q2, em, po, en, eo, pp, pq, pr, ps, pt, pu, pv, pw, px, q3, ep int32
	var py, pz, pA, pB, bs, q4, pC, pD, bt, bu, bv, pE, pF, pG, q5, eq int32
	var pH, er, pI, q6, es, pJ, pK, et, pL, pM, pN, pO, pP, pQ, pR, pS int32
	var q7, q8 int32
	eu = 0
	bw = 1
	e = l1 << (uint(bw) % 32)
	c = e | bw
	if c != bw {
		goto o
	}
	eG = l6
	eH = l6
	eI = l5
	eJ = eu
p:
	pV = *(*int32)(unsafe.Add(a, uint32(eI)))
	pW = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = pV + pW + eJ
q:
	if l2&1 != 0 {
		goto r
	}
	e0 = 0
	if c != 1 {
		goto s
	}
	fe = l3
	ff = l5
	fg = l3
	fh = e0
t:
	p1 = *(*int32)(unsafe.Add(a, uint32(ff)))
	p2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = p1 - p2 - fh
d:
	g = 1
	y = 31
	p3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bI = int32(uint32(p3) >> (uint(g) % 32))
	P = c - g
	if P == 0 {
		bO = l3
		bP = bI
		goto e
	}
	fi = P & 3
	if fi != 0 {
		goto u
	}
	bL = l3
	fu = l3
	bM = bI
	fv = P
v:
	if uint32(c-2) < 3 {
		bO = bL
		bP = bM
		goto e
	}
	k = bL
	l = fu + 16
	fw = bM
	fx = fv
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 12
	fz = *(*int32)(unsafe.Add(a, uint32(l-fy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fz<<(uint(y)%32) + fw
	bN = 4
	fA = 8
	fB = *(*int32)(unsafe.Add(a, uint32(l-fA)))
	*(*int32)(unsafe.Add(a, uint32(k+bN))) = fB<<(uint(y)%32) | int32(uint32(fz)>>(uint(g)%32))
	fC = *(*int32)(unsafe.Add(a, uint32(l-bN)))
	*(*int32)(unsafe.Add(a, uint32(k+fA))) = fC<<(uint(y)%32) | int32(uint32(fB)>>(uint(g)%32))
	fD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k+fy))) = fD<<(uint(y)%32) | int32(uint32(fC)>>(uint(g)%32))
	fE = 16
	fF = k + fE
	fG = int32(uint32(fD) >> (uint(g) % 32))
	fH = fx - bN
	if fH != 0 {
		k = fF
		l = l + fE
		fw = fG
		fx = fH
		goto w
	}
	bO = fF
	bP = fG
e:
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if l1 == 0 {
		goto f
	}
	fI = 0
	if e != 1 {
		goto x
	}
	fV = l5
	fW = l5
	fX = l0
	bU = fI
y:
	fY = *(*int32)(unsafe.Add(a, uint32(fW)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fX)))
	f0 = fY - fZ
	*(*int32)(unsafe.Add(a, uint32(fV))) = f0 - bU
	f1 = base.B2i32(uint32(fY) < uint32(fZ)) | base.B2i32(uint32(f0) < uint32(bU))
z:
	if f1 == 0 {
		goto f
	}
	f2 = l5 + e<<2
	p4 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = p4 - 1
f:
	f3 = 0
	if c != 1 {
		goto A
	}
	gh = l5
	gi = l5
	gj = l3
	gk = f3
B:
	p5 = *(*int32)(unsafe.Add(a, uint32(gi)))
	p6 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = p5 - p6 - gk
C:
	n = 2
	z = 30
	p7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	bY = int32(uint32(p7) >> (uint(n) % 32))
	W = c - 1
	if W == 0 {
		b4 = l5
		b5 = bY
		goto g
	}
	gl = W & 3
	if gl != 0 {
		goto D
	}
	b1 = l5
	gy = l5
	b2 = bY
	gz = W
E:
	if uint32(c-2) < 3 {
		b4 = b1
		b5 = b2
		goto g
	}
	o = b1
	p = gy + 16
	gA = b2
	gB = gz
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = 12
	gD = *(*int32)(unsafe.Add(a, uint32(p-gC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = gD<<(uint(z)%32) + gA
	b3 = 4
	gE = 8
	gF = *(*int32)(unsafe.Add(a, uint32(p-gE)))
	*(*int32)(unsafe.Add(a, uint32(o+b3))) = gF<<(uint(z)%32) | int32(uint32(gD)>>(uint(n)%32))
	gG = *(*int32)(unsafe.Add(a, uint32(p-b3)))
	*(*int32)(unsafe.Add(a, uint32(o+gE))) = gG<<(uint(z)%32) | int32(uint32(gF)>>(uint(n)%32))
	gH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o+gC))) = gH<<(uint(z)%32) | int32(uint32(gG)>>(uint(n)%32))
	gI = 16
	gJ = o + gI
	gK = int32(uint32(gH) >> (uint(n) % 32))
	gL = gB - b3
	if gL != 0 {
		o = gJ
		p = p + gI
		gA = gK
		gB = gL
		goto F
	}
	b4 = gJ
	b5 = gK
g:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = l7 << 2
	X = l8 + b6
	f = l0 + l1*24
	A = 4
	Y = 28
	gM = f + b6
	gN = gM - A
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	b7 = gO << (uint(A) % 32)
	b8 = l7 - 1
	if b8 == 0 {
		cb = b7
		cc = X
		goto h
	}
	if b8&1 != 0 {
		goto G
	}
	gS = gN
	b9 = b7
	ca = X
	gT = b8
H:
	if l7 == 2 {
		cb = b9
		cc = ca
		goto h
	}
	gU = 8
	Z = gS - gU
	gV = b9
	aa = ca - gU
	gW = gT
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = 4
	gY = *(*int32)(unsafe.Add(a, uint32(Z+gX)))
	*(*int32)(unsafe.Add(a, uint32(aa+gX))) = gV | int32(uint32(gY)>>(uint(Y)%32))
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY<<(uint(A)%32) | int32(uint32(gZ)>>(uint(Y)%32))
	g0 = 8
	g1 = aa - g0
	g2 = gZ << (uint(A) % 32)
	g3 = gW - 2
	if g3 != 0 {
		Z = Z - g0
		gV = g2
		aa = g1
		gW = g3
		goto I
	}
	cb = g2
	cc = g1 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = cb
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(uint32(gO) >> (uint(Y) % 32))
	q = l7 + 1
	if q == 0 {
		goto a
	}
	g4 = 0
	if q != 1 {
		goto J
	}
	hh = l5
	hi = l5
	hj = l8
	ch = g4
K:
	hk = *(*int32)(unsafe.Add(a, uint32(hi)))
	hl = *(*int32)(unsafe.Add(a, uint32(hj)))
	hm = hk - hl
	*(*int32)(unsafe.Add(a, uint32(hh))) = hm - ch
	hn = base.B2i32(uint32(hk) < uint32(hl)) | base.B2i32(uint32(hm) < uint32(ch))
L:
	if hn == 0 {
		goto a
	}
	if c < q {
		goto M
	}
	ho = c
N:
	ae = l5 + b6 + 4
	hp = ho - l7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = hp - 1
	if hq == 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = hr - 1
	if hr == 0 {
		ae = ae + 4
		hp = hq
		goto O
	}
a:
	hs = 2
	af = l0 + e<<(uint(hs)%32)
	if l2&hs != 0 {
		goto P
	}
	hJ = 0
	if c != 1 {
		goto Q
	}
	hX = l4
	hY = af
	hZ = l4
	h0 = hJ
R:
	qc = *(*int32)(unsafe.Add(a, uint32(hY)))
	qd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = qc - qd - h0
i:
	h = 1
	B = 31
	qe = *(*int32)(unsafe.Add(a, uint32(l4)))
	cp = int32(uint32(qe) >> (uint(h) % 32))
	am = c - h
	if am == 0 {
		cv = l4
		cw = cp
		goto j
	}
	h1 = am & 3
	if h1 != 0 {
		goto S
	}
	cs = l4
	id = l4
	ct = cp
	ie = am
T:
	if uint32(c-2) < 3 {
		cv = cs
		cw = ct
		goto j
	}
	r = cs
	s = id + 16
	ig = ct
	ih = ie
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = 12
	ij = *(*int32)(unsafe.Add(a, uint32(s-ii)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ij<<(uint(B)%32) + ig
	cu = 4
	ik = 8
	il = *(*int32)(unsafe.Add(a, uint32(s-ik)))
	*(*int32)(unsafe.Add(a, uint32(r+cu))) = il<<(uint(B)%32) | int32(uint32(ij)>>(uint(h)%32))
	im = *(*int32)(unsafe.Add(a, uint32(s-cu)))
	*(*int32)(unsafe.Add(a, uint32(r+ik))) = im<<(uint(B)%32) | int32(uint32(il)>>(uint(h)%32))
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r+ii))) = in<<(uint(B)%32) | int32(uint32(im)>>(uint(h)%32))
	io = 16
	ip = r + io
	iq = int32(uint32(in) >> (uint(h) % 32))
	ir = ih - cu
	if ir != 0 {
		r = ip
		s = s + io
		ig = iq
		ih = ir
		goto U
	}
	cv = ip
	cw = iq
j:
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	d = l0 + e<<2
	is = 0
	if c != 1 {
		goto V
	}
	iG = d
	iH = d
	iI = l4
	iJ = is
W:
	qf = *(*int32)(unsafe.Add(a, uint32(iH)))
	qg = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = qf - qg - iJ
X:
	iK = 65
	cA = 0
	aq = l6
	cB = d
	iL = c
	cC = cA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aq)))
	iN = *(*int32)(unsafe.Add(a, uint32(cB)))
	ar = 16
	iO = int32(uint32(iN) >> (uint(ar) % 32))
	iP = iO * iK
	iQ = 65535
	iR = iN & iQ
	iS = iR * iK
	cD = iP + iR*cA + int32(uint32(iS)>>(uint(ar)%32))
	iT = cD<<(uint(ar)%32) | iS&iQ
	iU = iM - iT
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU - cC
	iV = iO * cA
	if uint32(cD) < uint32(iP) {
		goto Z
	}
	iW = iV
aa:
	iX = 4
	iY = iL - 1
	if iY != 0 {
		aq = aq + iX
		cB = cB + iX
		iL = iY
		cC = int32(uint32(cD)>>(uint(ar)%32)) + iW + base.B2i32(uint32(iM) < uint32(iT)) + base.B2i32(uint32(iU) < uint32(cC))
		goto Y
	}
	if l7 == 0 {
		goto b
	}
	iZ = 0
	if l7 != 1 {
		goto ab
	}
	jc = d
	jd = d
	je = f
	cI = iZ
ac:
	jf = *(*int32)(unsafe.Add(a, uint32(jd)))
	jg = *(*int32)(unsafe.Add(a, uint32(je)))
	jh = jf - jg
	*(*int32)(unsafe.Add(a, uint32(jc))) = jh - cI
	ji = base.B2i32(uint32(jf) < uint32(jg)) | base.B2i32(uint32(jh) < uint32(cI))
ad:
	if ji == 0 {
		goto b
	}
	if c < l7 {
		goto ae
	}
	jj = c
af:
	av = l0 + (l1<<3 + l7<<2)
	jk = jj - l7 + 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = jk - 1
	if jl == 0 {
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = jm - 1
	if jm == 0 {
		av = av + 4
		jk = jl
		goto ag
	}
b:
	if l1 == 0 {
		goto k
	}
	jn = 0
	if e != 1 {
		goto ah
	}
	jA = d
	jB = d
	jC = l0
	cN = jn
ai:
	jD = *(*int32)(unsafe.Add(a, uint32(jB)))
	jE = *(*int32)(unsafe.Add(a, uint32(jC)))
	jF = jD - jE
	*(*int32)(unsafe.Add(a, uint32(jA))) = jF - cN
	jG = base.B2i32(uint32(jD) < uint32(jE)) | base.B2i32(uint32(jF) < uint32(cN))
aj:
	if jG == 0 {
		goto k
	}
	jH = d + e<<2
	qh = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = qh - 1
k:
	jI = 45
	cO = 0
	az = l6
	cP = d
	jJ = c
	jK = cO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(az)))
	jM = *(*int32)(unsafe.Add(a, uint32(cP)))
	jN = 65535
	jO = jM & jN
	jP = jO * jI
	aA = 16
	jQ = int32(uint32(jM) >> (uint(aA) % 32))
	jR = jQ * jI
	cQ = jR + jO*cO + int32(uint32(jP)>>(uint(aA)%32))
	cR = jL + jP&jN + cQ<<(uint(aA)%32)
	jS = jK + cR
	*(*int32)(unsafe.Add(a, uint32(az))) = jS
	jT = cO * jQ
	if uint32(cQ) < uint32(jR) {
		goto al
	}
	jU = jT
am:
	jV = 4
	jW = jJ - 1
	if jW != 0 {
		az = az + jV
		cP = cP + jV
		jJ = jW
		jK = int32(uint32(cQ)>>(uint(aA)%32)) + jU + base.B2i32(uint32(cR) < uint32(jL)) + base.B2i32(uint32(jS) < uint32(cR))
		goto ak
	}
	i = 1
	C = 31
	qi = *(*int32)(unsafe.Add(a, uint32(l6)))
	cS = int32(uint32(qi) >> (uint(i) % 32))
	aB = c - i
	if aB == 0 {
		cY = l6
		cZ = cS
		goto l
	}
	jX = aB & 3
	if jX != 0 {
		goto an
	}
	cV = l6
	j9 = l6
	cW = cS
	ka = aB
ao:
	if uint32(c-2) < 3 {
		cY = cV
		cZ = cW
		goto l
	}
	t = cV
	u = j9 + 16
	kb = cW
	kc = ka
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = 12
	ke = *(*int32)(unsafe.Add(a, uint32(u-kd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ke<<(uint(C)%32) + kb
	cX = 4
	kf = 8
	kg = *(*int32)(unsafe.Add(a, uint32(u-kf)))
	*(*int32)(unsafe.Add(a, uint32(t+cX))) = kg<<(uint(C)%32) | int32(uint32(ke)>>(uint(i)%32))
	kh = *(*int32)(unsafe.Add(a, uint32(u-cX)))
	*(*int32)(unsafe.Add(a, uint32(t+kf))) = kh<<(uint(C)%32) | int32(uint32(kg)>>(uint(i)%32))
	ki = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t+kd))) = ki<<(uint(C)%32) | int32(uint32(kh)>>(uint(i)%32))
	kj = 16
	kk = t + kj
	kl = int32(uint32(ki) >> (uint(i) % 32))
	km = kc - cX
	if km != 0 {
		t = kk
		u = u + kj
		kb = kl
		kc = km
		goto ap
	}
	cY = kk
	cZ = kl
l:
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	kn = 0
	if c != 1 {
		goto aq
	}
	kB = l5
	kC = l5
	kD = d
	kE = kn
ar:
	qj = *(*int32)(unsafe.Add(a, uint32(kC)))
	qk = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = qj - qk - kE
as:
	kF = 0
	if kF < c {
		goto at
	}
au:
	kP = 0
	if c != 1 {
		goto av
	}
	k3 = d
	k4 = d
	k5 = l5
	k6 = kP
aw:
	ql = *(*int32)(unsafe.Add(a, uint32(k4)))
	qm = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = ql - qm - k6
ax:
	k7 = 0
	if c != 1 {
		goto ay
	}
	ll = l3
	lm = l6
	ln = l3
	lo = k7
az:
	qn = *(*int32)(unsafe.Add(a, uint32(lm)))
	qo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = qn - qo - lo
aA:
	aN = 3
	de = 29
	lp = c << 2
	df = l8 + lp
	lq = l4 + lp
	lr = lq - 4
	qp = *(*int32)(unsafe.Add(a, uint32(lr)))
	dg = qp << (uint(aN) % 32)
	dh = c - 1
	if dh == 0 {
		dk = dg
		dl = df
		goto m
	}
	if dh&1 != 0 {
		goto aB
	}
	lv = lr
	di = dg
	dj = df
	lw = dh
aC:
	if c == 2 {
		dk = di
		dl = dj
		goto m
	}
	lx = 8
	aO = lv - lx
	ly = di
	aP = dj - lx
	lz = lw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = 4
	lB = *(*int32)(unsafe.Add(a, uint32(aO+lA)))
	*(*int32)(unsafe.Add(a, uint32(aP+lA))) = ly | int32(uint32(lB)>>(uint(de)%32))
	lC = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = lB<<(uint(aN)%32) | int32(uint32(lC)>>(uint(de)%32))
	lD = 8
	lE = aP - lD
	lF = lC << (uint(aN) % 32)
	lG = lz - 2
	if lG != 0 {
		aO = aO - lD
		ly = lF
		aP = lE
		lz = lG
		goto aD
	}
	dk = lF
	dl = lE + 8
m:
	*(*int32)(unsafe.Add(a, uint32(dl-4))) = dk
	lH = 0
	if c != 1 {
		goto aE
	}
	lV = l6
	lW = l6
	lX = l8
	lY = lH
aF:
	qq = *(*int32)(unsafe.Add(a, uint32(lW)))
	qr = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = qq - qr - lY
aG:
	lZ = 9
	l9 = 2
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	mb = (l9 - lZ*ma) * ma
	mc = mb * (l9 - lZ*mb)
	qs = *(*int32)(unsafe.Add(a, uint32(l6)))
	md = qs * mc
	*(*int32)(unsafe.Add(a, uint32(l6))) = md
	if 2 <= c {
		goto aH
	}
aI:
	mt = 0
	if c != 1 {
		goto aJ
	}
	mH = l4
	mI = l4
	mJ = l6
	mK = mt
aK:
	qt = *(*int32)(unsafe.Add(a, uint32(mI)))
	qu = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = qt - qu - mK
aL:
	mL = 0
	if mL < c {
		goto aM
	}
aN:
	mV = 0
	if c != 1 {
		goto aO
	}
	m7 = l3
	m8 = l3
	m9 = l6
	na = mV
aP:
	qx = *(*int32)(unsafe.Add(a, uint32(m9)))
	qy = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = qx + qy + na
aQ:
	j = 1
	D = 31
	qz = *(*int32)(unsafe.Add(a, uint32(l3)))
	dG = int32(uint32(qz) >> (uint(j) % 32))
	a1 = c - j
	if a1 == 0 {
		dM = l3
		dN = dG
		goto n
	}
	nb = a1 & 3
	if nb != 0 {
		goto aR
	}
	dJ = l3
	nn = l3
	dK = dG
	no = a1
aS:
	if uint32(c-2) < 3 {
		dM = dJ
		dN = dK
		goto n
	}
	v = dJ
	w = nn + 16
	np = dK
	nq = no
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = 12
	ns = *(*int32)(unsafe.Add(a, uint32(w-nr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ns<<(uint(D)%32) + np
	dL = 4
	nt = 8
	nu = *(*int32)(unsafe.Add(a, uint32(w-nt)))
	*(*int32)(unsafe.Add(a, uint32(v+dL))) = nu<<(uint(D)%32) | int32(uint32(ns)>>(uint(j)%32))
	nv = *(*int32)(unsafe.Add(a, uint32(w-dL)))
	*(*int32)(unsafe.Add(a, uint32(v+nt))) = nv<<(uint(D)%32) | int32(uint32(nu)>>(uint(j)%32))
	nw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v+nr))) = nw<<(uint(D)%32) | int32(uint32(nv)>>(uint(j)%32))
	nx = 16
	ny = v + nx
	nz = int32(uint32(nw) >> (uint(j) % 32))
	nA = nq - dL
	if nA != 0 {
		v = ny
		w = w + nx
		np = nz
		nq = nA
		goto aT
	}
	dM = ny
	dN = nz
n:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	nB = 0
	if c != 1 {
		goto aU
	}
	nP = l6
	nQ = l6
	nR = l3
	nS = nB
aV:
	qA = *(*int32)(unsafe.Add(a, uint32(nQ)))
	qB = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = qA - qB - nS
aW:
	dR = l1 << 2
	nT = d + dR
	a5 = l0 + dR
	nU = 0
	if c != 1 {
		goto aX
	}
	n5 = a5
	n6 = a5
	n7 = l3
	n8 = nU
aY:
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)))
	qE = *(*int32)(unsafe.Add(a, uint32(n6)))
	dX = n9 + qE
	oa = dX + n8
	*(*int32)(unsafe.Add(a, uint32(n5))) = oa
	ob = base.B2i32(uint32(dX) < uint32(n9)) | base.B2i32(uint32(oa) < uint32(dX))
aZ:
	oc = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	od = ob + oc
	*(*int32)(unsafe.Add(a, uint32(nT)+4)) = od
	if uint32(od) < uint32(oc) {
		goto a0
	}
a1:
	ba = l0 + l1*12
	of = 0
	if l1 != 1 {
		goto a2
	}
	oq = ba
	or = ba
	os = l4
	ot = of
a3:
	ou = *(*int32)(unsafe.Add(a, uint32(os)))
	qI = *(*int32)(unsafe.Add(a, uint32(or)))
	d3 = ou + qI
	ov = d3 + ot
	*(*int32)(unsafe.Add(a, uint32(oq))) = ov
	d4 = base.B2i32(uint32(d3) < uint32(ou)) | base.B2i32(uint32(ov) < uint32(d3))
a4:
	be = l4 + dR
	qJ = *(*int32)(unsafe.Add(a, uint32(be)))
	ow = d + e<<2
	qK = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = qJ + (d4 + qK)
	*(*int32)(unsafe.Add(a, uint32(be))) = ox
	qL = *(*int32)(unsafe.Add(a, uint32(ow)))
	if uint32(ox) < uint32(d4+qL) {
		goto a5
	}
a6:
	oz = l0 + l1<<4
	oA = 0
	if l1 != 1 {
		goto a7
	}
	oL = oz
	oM = be
	oN = l5
	oO = oA
a8:
	oP = *(*int32)(unsafe.Add(a, uint32(oN)))
	qP = *(*int32)(unsafe.Add(a, uint32(oM)))
	ea = oP + qP
	oQ = ea + oO
	*(*int32)(unsafe.Add(a, uint32(oL))) = oQ
	eb = base.B2i32(uint32(ea) < uint32(oP)) | base.B2i32(uint32(oQ) < uint32(ea))
a9:
	oR = 2
	oS = l1 << (uint(oR) % 32)
	E = l5 + oS
	qQ = *(*int32)(unsafe.Add(a, uint32(E)))
	oT = e << (uint(oR) % 32)
	oU = l4 + oT
	qR = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = qQ + (eb + qR)
	*(*int32)(unsafe.Add(a, uint32(E))) = oV
	qS = *(*int32)(unsafe.Add(a, uint32(oU)))
	if uint32(oV) < uint32(eb+qS) {
		goto ba
	}
bb:
	oX = l0 + l1*20
	oY = 0
	if l1 != 1 {
		goto bc
	}
	o9 = oX
	pa = E
	pb = l6
	pc = oY
bd:
	pd = *(*int32)(unsafe.Add(a, uint32(pb)))
	qW = *(*int32)(unsafe.Add(a, uint32(pa)))
	eh = pd + qW
	pe = eh + pc
	*(*int32)(unsafe.Add(a, uint32(o9))) = pe
	ei = base.B2i32(uint32(eh) < uint32(pd)) | base.B2i32(uint32(pe) < uint32(eh))
be:
	x = l6 + oS
	qX = *(*int32)(unsafe.Add(a, uint32(x)))
	pf = l5 + oT
	qY = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = qX + (ei + qY)
	*(*int32)(unsafe.Add(a, uint32(x))) = pg
	qZ = *(*int32)(unsafe.Add(a, uint32(pf)))
	if uint32(pg) < uint32(ei+qZ) {
		goto bf
	}
bg:
	bo = l1 + 1
	if bo < l7 {
		goto bh
	}
	pD = 0
	if l7 != 1 {
		goto bi
	}
	pP = f
	pQ = f
	pR = x
	pS = pD
bj:
	q7 = *(*int32)(unsafe.Add(a, uint32(pR)))
	q8 = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = q7 + q8 + pS
c:
	m.StepsLeft = b
	return
o:
	F = l6
	G = l6
	H = l5
	ev = c & -2
	ew = eu
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	pT = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = ex + pT
	ey = ew + bx
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	by = 4
	ez = *(*int32)(unsafe.Add(a, uint32(H+by)))
	pU = *(*int32)(unsafe.Add(a, uint32(G+by)))
	bz = ez + pU
	eA = bz + (base.B2i32(uint32(bx) < uint32(ex)) | base.B2i32(uint32(ey) < uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(F+by))) = eA
	eB = base.B2i32(uint32(bz) < uint32(ez)) | base.B2i32(uint32(eA) < uint32(bz))
	bA = 8
	eC = F + bA
	eD = H + bA
	eE = G + bA
	eF = ev - 2
	if eF != 0 {
		F = eC
		G = eE
		H = eD
		ev = eF
		ew = eB
		goto bk
	}
	if c&1 == 0 {
		goto q
	}
	eG = eC
	eH = eE
	eI = eD
	eJ = eB
	goto p
r:
	eK = 0
	if c != 1 {
		goto bl
	}
	eW = l3
	eX = l3
	eY = l5
	eZ = eK
bm:
	pZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	p0 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = pZ + p0 + eZ
bn:
	goto d
bl:
	I = l3
	J = l3
	K = l5
	eL = c & -2
	eM = eK
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(K)))
	pX = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = eN + pX
	eO = eM + bB
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	bC = 4
	eP = *(*int32)(unsafe.Add(a, uint32(K+bC)))
	pY = *(*int32)(unsafe.Add(a, uint32(J+bC)))
	bD = eP + pY
	eQ = bD + (base.B2i32(uint32(bB) < uint32(eN)) | base.B2i32(uint32(eO) < uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(I+bC))) = eQ
	eR = base.B2i32(uint32(bD) < uint32(eP)) | base.B2i32(uint32(eQ) < uint32(bD))
	bE = 8
	eS = I + bE
	eT = K + bE
	eU = J + bE
	eV = eL - 2
	if eV != 0 {
		I = eS
		J = eU
		K = eT
		eL = eV
		eM = eR
		goto bo
	}
	if c&1 == 0 {
		goto bn
	}
	eW = eS
	eX = eU
	eY = eT
	eZ = eR
	goto bm
s:
	L = l3
	N = l5
	O = l3
	e1 = c & -2
	bF = e0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	e4 = e2 - e3
	*(*int32)(unsafe.Add(a, uint32(L))) = e4 - bF
	bG = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(N+bG)))
	e6 = *(*int32)(unsafe.Add(a, uint32(O+bG)))
	e7 = e5 - e6
	e8 = base.B2i32(uint32(e2) < uint32(e3)) | base.B2i32(uint32(e4) < uint32(bF))
	*(*int32)(unsafe.Add(a, uint32(L+bG))) = e7 - e8
	e9 = base.B2i32(uint32(e5) < uint32(e6)) | base.B2i32(uint32(e7) < uint32(e8))
	bH = 8
	fa = L + bH
	fb = O + bH
	fc = N + bH
	fd = e1 - 2
	if fd != 0 {
		L = fa
		N = fc
		O = fb
		e1 = fd
		bF = e9
		goto bp
	}
	if c&1 == 0 {
		goto d
	}
	fe = fa
	ff = fc
	fg = fb
	fh = e9
	goto t
u:
	bJ = l3
	fj = l3
	fk = fi
	fl = bI
	fm = P
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = 4
	bK = fj + fn
	fo = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fl + fo<<(uint(y)%32)
	fp = 1
	fq = fm - fp
	fr = bJ + fn
	fs = int32(uint32(fo) >> (uint(g) % 32))
	ft = fk - fp
	if ft != 0 {
		bJ = fr
		fj = bK
		fk = ft
		fl = fs
		fm = fq
		goto bq
	}
	bL = fr
	fu = bK
	bM = fs
	fv = fq
	goto v
x:
	Q = l5
	R = l5
	S = l0
	fJ = e & -2
	bQ = fI
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	fL = *(*int32)(unsafe.Add(a, uint32(S)))
	fM = fK - fL
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM - bQ
	bR = 4
	fN = *(*int32)(unsafe.Add(a, uint32(R+bR)))
	fO = *(*int32)(unsafe.Add(a, uint32(S+bR)))
	fP = fN - fO
	fQ = base.B2i32(uint32(fK) < uint32(fL)) | base.B2i32(uint32(fM) < uint32(bQ))
	*(*int32)(unsafe.Add(a, uint32(Q+bR))) = fP - fQ
	bS = base.B2i32(uint32(fN) < uint32(fO)) | base.B2i32(uint32(fP) < uint32(fQ))
	bT = 8
	fR = Q + bT
	fS = S + bT
	fT = R + bT
	fU = fJ - 2
	if fU != 0 {
		Q = fR
		R = fT
		S = fS
		fJ = fU
		bQ = bS
		goto br
	}
	if e&1 == 0 {
		f1 = bS
		goto z
	}
	fV = fR
	fW = fT
	fX = fS
	bU = bS
	goto y
A:
	T = l5
	U = l5
	V = l3
	f4 = c & -2
	bV = f3
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(U)))
	f6 = *(*int32)(unsafe.Add(a, uint32(V)))
	f7 = f5 - f6
	*(*int32)(unsafe.Add(a, uint32(T))) = f7 - bV
	bW = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(U+bW)))
	f9 = *(*int32)(unsafe.Add(a, uint32(V+bW)))
	ga = f8 - f9
	gb = base.B2i32(uint32(f5) < uint32(f6)) | base.B2i32(uint32(f7) < uint32(bV))
	*(*int32)(unsafe.Add(a, uint32(T+bW))) = ga - gb
	gc = base.B2i32(uint32(f8) < uint32(f9)) | base.B2i32(uint32(ga) < uint32(gb))
	bX = 8
	gd = T + bX
	ge = V + bX
	gf = U + bX
	gg = f4 - 2
	if gg != 0 {
		T = gd
		U = gf
		V = ge
		f4 = gg
		bV = gc
		goto bs
	}
	if c&1 == 0 {
		goto C
	}
	gh = gd
	gi = gf
	gj = ge
	gk = gc
	goto B
D:
	bZ = l5
	gm = l5
	gn = gl
	gp = bY
	gq = W
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = 4
	b0 = gm + gr
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gp + gs<<(uint(z)%32)
	gt = 1
	gu = gq - gt
	gv = bZ + gr
	gw = int32(uint32(gs) >> (uint(n) % 32))
	gx = gn - gt
	if gx != 0 {
		bZ = gv
		gm = b0
		gn = gx
		gp = gw
		gq = gu
		goto bt
	}
	b1 = gv
	gy = b0
	b2 = gw
	gz = gu
	goto E
G:
	gP = X - 4
	gQ = gM - 8
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = b7 | int32(uint32(gR)>>(uint(Y)%32))
	gS = gQ
	b9 = gR << (uint(A) % 32)
	ca = gP
	gT = l7 - 2
	goto H
J:
	ab = l5
	ac = l5
	ad = l8
	g5 = q & -2
	cd = g4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = g6 - g7
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8 - cd
	ce = 4
	g9 = *(*int32)(unsafe.Add(a, uint32(ac+ce)))
	ha = *(*int32)(unsafe.Add(a, uint32(ad+ce)))
	hb = g9 - ha
	hc = base.B2i32(uint32(g6) < uint32(g7)) | base.B2i32(uint32(g8) < uint32(cd))
	*(*int32)(unsafe.Add(a, uint32(ab+ce))) = hb - hc
	cf = base.B2i32(uint32(g9) < uint32(ha)) | base.B2i32(uint32(hb) < uint32(hc))
	cg = 8
	hd = ab + cg
	he = ad + cg
	hf = ac + cg
	hg = g5 - 2
	if hg != 0 {
		ab = hd
		ac = hf
		ad = he
		g5 = hg
		cd = cf
		goto bu
	}
	if q&1 == 0 {
		hn = cf
		goto L
	}
	hh = hd
	hi = hf
	hj = he
	ch = cf
	goto K
M:
	ho = q
	goto N
P:
	ht = 0
	if c != 1 {
		goto bv
	}
	hF = l4
	hG = l4
	hH = af
	hI = ht
bw:
	qa = *(*int32)(unsafe.Add(a, uint32(hH)))
	qb = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = qa + qb + hI
bx:
	goto i
bv:
	ag = l4
	ah = l4
	ai = af
	hu = c & -2
	hv = ht
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ai)))
	p8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = hw + p8
	hx = hv + ci
	*(*int32)(unsafe.Add(a, uint32(ag))) = hx
	cj = 4
	hy = *(*int32)(unsafe.Add(a, uint32(ai+cj)))
	p9 = *(*int32)(unsafe.Add(a, uint32(ah+cj)))
	ck = hy + p9
	hz = ck + (base.B2i32(uint32(ci) < uint32(hw)) | base.B2i32(uint32(hx) < uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ag+cj))) = hz
	hA = base.B2i32(uint32(ck) < uint32(hy)) | base.B2i32(uint32(hz) < uint32(ck))
	cl = 8
	hB = ag + cl
	hC = ai + cl
	hD = ah + cl
	hE = hu - 2
	if hE != 0 {
		ag = hB
		ah = hD
		ai = hC
		hu = hE
		hv = hA
		goto by
	}
	if c&1 == 0 {
		goto bx
	}
	hF = hB
	hG = hD
	hH = hC
	hI = hA
	goto bw
Q:
	aj = l4
	ak = af
	al = l4
	hK = c & -2
	cm = hJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ak)))
	hM = *(*int32)(unsafe.Add(a, uint32(al)))
	hN = hL - hM
	*(*int32)(unsafe.Add(a, uint32(aj))) = hN - cm
	cn = 4
	hO = *(*int32)(unsafe.Add(a, uint32(ak+cn)))
	hP = *(*int32)(unsafe.Add(a, uint32(al+cn)))
	hQ = hO - hP
	hR = base.B2i32(uint32(hL) < uint32(hM)) | base.B2i32(uint32(hN) < uint32(cm))
	*(*int32)(unsafe.Add(a, uint32(aj+cn))) = hQ - hR
	hS = base.B2i32(uint32(hO) < uint32(hP)) | base.B2i32(uint32(hQ) < uint32(hR))
	co = 8
	hT = aj + co
	hU = al + co
	hV = ak + co
	hW = hK - 2
	if hW != 0 {
		aj = hT
		ak = hV
		al = hU
		hK = hW
		cm = hS
		goto bz
	}
	if c&1 == 0 {
		goto i
	}
	hX = hT
	hY = hV
	hZ = hU
	h0 = hS
	goto R
S:
	cq = l4
	h2 = l4
	h3 = h1
	h4 = cp
	h5 = am
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = 4
	cr = h2 + h6
	h7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = h4 + h7<<(uint(B)%32)
	h8 = 1
	h9 = h5 - h8
	ia = cq + h6
	ib = int32(uint32(h7) >> (uint(h) % 32))
	ic = h3 - h8
	if ic != 0 {
		cq = ia
		h2 = cr
		h3 = ic
		h4 = ib
		h5 = h9
		goto bA
	}
	cs = ia
	id = cr
	ct = ib
	ie = h9
	goto T
V:
	an = d
	ao = d
	ap = l4
	it = c & -2
	cx = is
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ao)))
	iv = *(*int32)(unsafe.Add(a, uint32(ap)))
	iw = iu - iv
	*(*int32)(unsafe.Add(a, uint32(an))) = iw - cx
	cy = 4
	ix = *(*int32)(unsafe.Add(a, uint32(ao+cy)))
	iy = *(*int32)(unsafe.Add(a, uint32(ap+cy)))
	iz = ix - iy
	iA = base.B2i32(uint32(iu) < uint32(iv)) | base.B2i32(uint32(iw) < uint32(cx))
	*(*int32)(unsafe.Add(a, uint32(an+cy))) = iz - iA
	iB = base.B2i32(uint32(ix) < uint32(iy)) | base.B2i32(uint32(iz) < uint32(iA))
	cz = 8
	iC = an + cz
	iD = ap + cz
	iE = ao + cz
	iF = it - 2
	if iF != 0 {
		an = iC
		ao = iE
		ap = iD
		it = iF
		cx = iB
		goto bB
	}
	if c&1 == 0 {
		goto X
	}
	iG = iC
	iH = iE
	iI = iD
	iJ = iB
	goto W
Z:
	iW = iV + 65536
	goto aa
ab:
	as = d
	at = d
	au = f
	i0 = l7 & -2
	cE = iZ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(at)))
	i2 = *(*int32)(unsafe.Add(a, uint32(au)))
	i3 = i1 - i2
	*(*int32)(unsafe.Add(a, uint32(as))) = i3 - cE
	cF = 4
	i4 = *(*int32)(unsafe.Add(a, uint32(at+cF)))
	i5 = *(*int32)(unsafe.Add(a, uint32(au+cF)))
	i6 = i4 - i5
	i7 = base.B2i32(uint32(i1) < uint32(i2)) | base.B2i32(uint32(i3) < uint32(cE))
	*(*int32)(unsafe.Add(a, uint32(as+cF))) = i6 - i7
	cG = base.B2i32(uint32(i4) < uint32(i5)) | base.B2i32(uint32(i6) < uint32(i7))
	cH = 8
	i8 = as + cH
	i9 = au + cH
	ja = at + cH
	jb = i0 - 2
	if jb != 0 {
		as = i8
		at = ja
		au = i9
		i0 = jb
		cE = cG
		goto bC
	}
	if l7&1 == 0 {
		ji = cG
		goto ad
	}
	jc = i8
	jd = ja
	je = i9
	cI = cG
	goto ac
ae:
	jj = l7
	goto af
ah:
	aw = d
	ax = d
	ay = l0
	jo = e & -2
	cJ = jn
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ax)))
	jq = *(*int32)(unsafe.Add(a, uint32(ay)))
	jr = jp - jq
	*(*int32)(unsafe.Add(a, uint32(aw))) = jr - cJ
	cK = 4
	js = *(*int32)(unsafe.Add(a, uint32(ax+cK)))
	jt = *(*int32)(unsafe.Add(a, uint32(ay+cK)))
	ju = js - jt
	jv = base.B2i32(uint32(jp) < uint32(jq)) | base.B2i32(uint32(jr) < uint32(cJ))
	*(*int32)(unsafe.Add(a, uint32(aw+cK))) = ju - jv
	cL = base.B2i32(uint32(js) < uint32(jt)) | base.B2i32(uint32(ju) < uint32(jv))
	cM = 8
	jw = aw + cM
	jx = ay + cM
	jy = ax + cM
	jz = jo - 2
	if jz != 0 {
		aw = jw
		ax = jy
		ay = jx
		jo = jz
		cJ = cL
		goto bD
	}
	if e&1 == 0 {
		jG = cL
		goto aj
	}
	jA = jw
	jB = jy
	jC = jx
	cN = cL
	goto ai
al:
	jU = jT + 65536
	goto am
an:
	cT = l6
	jY = l6
	jZ = jX
	j0 = cS
	j1 = aB
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = 4
	cU = jY + j2
	j3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = j0 + j3<<(uint(C)%32)
	j4 = 1
	j5 = j1 - j4
	j6 = cT + j2
	j7 = int32(uint32(j3) >> (uint(i) % 32))
	j8 = jZ - j4
	if j8 != 0 {
		cT = j6
		jY = cU
		jZ = j8
		j0 = j7
		j1 = j5
		goto bE
	}
	cV = j6
	j9 = cU
	cW = j7
	ka = j5
	goto ao
aq:
	aC = l5
	aD = l5
	aE = d
	ko = c & -2
	c0 = kn
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aD)))
	kq = *(*int32)(unsafe.Add(a, uint32(aE)))
	kr = kp - kq
	*(*int32)(unsafe.Add(a, uint32(aC))) = kr - c0
	c1 = 4
	ks = *(*int32)(unsafe.Add(a, uint32(aD+c1)))
	kt = *(*int32)(unsafe.Add(a, uint32(aE+c1)))
	ku = ks - kt
	kv = base.B2i32(uint32(kp) < uint32(kq)) | base.B2i32(uint32(kr) < uint32(c0))
	*(*int32)(unsafe.Add(a, uint32(aC+c1))) = ku - kv
	kw = base.B2i32(uint32(ks) < uint32(kt)) | base.B2i32(uint32(ku) < uint32(kv))
	c2 = 8
	kx = aC + c2
	ky = aE + c2
	kz = aD + c2
	kA = ko - 2
	if kA != 0 {
		aC = kx
		aD = kz
		aE = ky
		ko = kA
		c0 = kw
		goto bF
	}
	if c&1 == 0 {
		goto as
	}
	kB = kx
	kC = kz
	kD = ky
	kE = kw
	goto ar
at:
	kG = 21845
	c3 = l5
	c4 = l5
	kH = c
	c5 = kF
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c4)))
	aF = 16
	aG = int32(uint32(kI)>>(uint(aF)%32)) * kG
	kJ = 65535
	c6 = kI & kJ * kG
	c7 = aG + c6 + int32(uint32(c6)>>(uint(aF)%32))
	kK = c7<<(uint(aF)%32) | c6&kJ
	kL = c5 - kK
	*(*int32)(unsafe.Add(a, uint32(c3))) = kL
	if uint32(c7) < uint32(aG) {
		goto bH
	}
	kM = aG
bI:
	kN = 4
	kO = kH - 1
	if kO != 0 {
		c3 = c3 + kN
		c4 = c4 + kN
		kH = kO
		c5 = kL - (int32(uint32(c7)>>(uint(aF)%32)) + kM) - base.B2i32(uint32(c5) < uint32(kK))
		goto bG
	}
	goto au
bH:
	kM = aG + 65536
	goto bI
av:
	aH = d
	aI = d
	aJ = l5
	kQ = c & -2
	c8 = kP
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aI)))
	kS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	kT = kR - kS
	*(*int32)(unsafe.Add(a, uint32(aH))) = kT - c8
	c9 = 4
	kU = *(*int32)(unsafe.Add(a, uint32(aI+c9)))
	kV = *(*int32)(unsafe.Add(a, uint32(aJ+c9)))
	kW = kU - kV
	kX = base.B2i32(uint32(kR) < uint32(kS)) | base.B2i32(uint32(kT) < uint32(c8))
	*(*int32)(unsafe.Add(a, uint32(aH+c9))) = kW - kX
	kY = base.B2i32(uint32(kU) < uint32(kV)) | base.B2i32(uint32(kW) < uint32(kX))
	da = 8
	kZ = aH + da
	k0 = aJ + da
	k1 = aI + da
	k2 = kQ - 2
	if k2 != 0 {
		aH = kZ
		aI = k1
		aJ = k0
		kQ = k2
		c8 = kY
		goto bJ
	}
	if c&1 == 0 {
		goto ax
	}
	k3 = kZ
	k4 = k1
	k5 = k0
	k6 = kY
	goto aw
ay:
	aK = l3
	aL = l6
	aM = l3
	k8 = c & -2
	db = k7
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	la = *(*int32)(unsafe.Add(a, uint32(aM)))
	lb = k9 - la
	*(*int32)(unsafe.Add(a, uint32(aK))) = lb - db
	dc = 4
	lc = *(*int32)(unsafe.Add(a, uint32(aL+dc)))
	ld = *(*int32)(unsafe.Add(a, uint32(aM+dc)))
	le = lc - ld
	lf = base.B2i32(uint32(k9) < uint32(la)) | base.B2i32(uint32(lb) < uint32(db))
	*(*int32)(unsafe.Add(a, uint32(aK+dc))) = le - lf
	lg = base.B2i32(uint32(lc) < uint32(ld)) | base.B2i32(uint32(le) < uint32(lf))
	dd = 8
	lh = aK + dd
	li = aM + dd
	lj = aL + dd
	lk = k8 - 2
	if lk != 0 {
		aK = lh
		aL = lj
		aM = li
		k8 = lk
		db = lg
		goto bK
	}
	if c&1 == 0 {
		goto aA
	}
	ll = lh
	lm = lj
	ln = li
	lo = lg
	goto az
aB:
	ls = df - 4
	lt = lq - 8
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = dg | int32(uint32(lu)>>(uint(de)%32))
	lv = lt
	di = lu << (uint(aN) % 32)
	dj = ls
	lw = c - 2
	goto aC
aE:
	aQ = l6
	aR = l6
	aS = l8
	lI = c & -2
	dm = lH
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	lK = *(*int32)(unsafe.Add(a, uint32(aS)))
	lL = lJ - lK
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lL - dm
	dn = 4
	lM = *(*int32)(unsafe.Add(a, uint32(aR+dn)))
	lN = *(*int32)(unsafe.Add(a, uint32(aS+dn)))
	lO = lM - lN
	lP = base.B2i32(uint32(lJ) < uint32(lK)) | base.B2i32(uint32(lL) < uint32(dm))
	*(*int32)(unsafe.Add(a, uint32(aQ+dn))) = lO - lP
	lQ = base.B2i32(uint32(lM) < uint32(lN)) | base.B2i32(uint32(lO) < uint32(lP))
	do = 8
	lR = aQ + do
	lS = aS + do
	lT = aR + do
	lU = lI - 2
	if lU != 0 {
		aQ = lR
		aR = lT
		aS = lS
		lI = lU
		dm = lQ
		goto bL
	}
	if c&1 == 0 {
		goto aG
	}
	lV = lR
	lW = lT
	lX = lS
	lY = lQ
	goto aF
aH:
	me = l6 + 4
	dp = 0
	mf = 9
	mg = c - 1
	dq = me
	dr = md
	mh = dp
	ds = me
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = *(*int32)(unsafe.Add(a, uint32(dq)))
	dt = 16
	mj = int32(uint32(dr) >> (uint(dt) % 32))
	mk = mj * mf
	ml = dr & 65535
	mm = mk + ml*dp + int32(uint32(mf*ml)>>(uint(dt)%32))
	mn = dp * mj
	if uint32(mm) < uint32(mk) {
		goto bN
	}
	mo = mn
bO:
	mp = mh + int32(uint32(mm)>>(uint(dt)%32)) + mo
	mq = (mi - mp) * mc
	*(*int32)(unsafe.Add(a, uint32(ds))) = mq
	mr = 4
	ms = mg - 1
	if ms != 0 {
		mg = ms
		dq = dq + mr
		dr = mq
		mh = base.B2i32(uint32(mi) < uint32(mp))
		ds = ds + mr
		goto bM
	}
	goto aI
bN:
	mo = mn + 65536
	goto bO
aJ:
	aT = l4
	aU = l4
	aV = l6
	mu = c & -2
	du = mt
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aU)))
	mw = *(*int32)(unsafe.Add(a, uint32(aV)))
	mx = mv - mw
	*(*int32)(unsafe.Add(a, uint32(aT))) = mx - du
	dv = 4
	my = *(*int32)(unsafe.Add(a, uint32(aU+dv)))
	mz = *(*int32)(unsafe.Add(a, uint32(aV+dv)))
	mA = my - mz
	mB = base.B2i32(uint32(mv) < uint32(mw)) | base.B2i32(uint32(mx) < uint32(du))
	*(*int32)(unsafe.Add(a, uint32(aT+dv))) = mA - mB
	mC = base.B2i32(uint32(my) < uint32(mz)) | base.B2i32(uint32(mA) < uint32(mB))
	dw = 8
	mD = aT + dw
	mE = aV + dw
	mF = aU + dw
	mG = mu - 2
	if mG != 0 {
		aT = mD
		aU = mF
		aV = mE
		mu = mG
		du = mC
		goto bP
	}
	if c&1 == 0 {
		goto aL
	}
	mH = mD
	mI = mF
	mJ = mE
	mK = mC
	goto aK
aM:
	mM = 4369
	dx = l3
	dy = l3
	mN = c
	dz = mL
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = *(*int32)(unsafe.Add(a, uint32(dy)))
	aW = 16
	aX = int32(uint32(mO)>>(uint(aW)%32)) * mM
	mP = 65535
	dA = mO & mP * mM
	dB = aX + dA + int32(uint32(dA)>>(uint(aW)%32))
	mQ = dB<<(uint(aW)%32) | dA&mP
	mR = dz - mQ
	*(*int32)(unsafe.Add(a, uint32(dx))) = mR
	if uint32(dB) < uint32(aX) {
		goto bR
	}
	mS = aX
bS:
	mT = 4
	mU = mN - 1
	if mU != 0 {
		dx = dx + mT
		dy = dy + mT
		mN = mU
		dz = mR - (int32(uint32(dB)>>(uint(aW)%32)) + mS) - base.B2i32(uint32(dz) < uint32(mQ))
		goto bQ
	}
	goto aN
bR:
	mS = aX + 65536
	goto bS
aO:
	aY = l3
	aZ = l3
	a0 = l6
	mW = c & -2
	mX = mV
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = *(*int32)(unsafe.Add(a, uint32(a0)))
	qv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dC = mY + qv
	mZ = mX + dC
	*(*int32)(unsafe.Add(a, uint32(aY))) = mZ
	dD = 4
	m0 = *(*int32)(unsafe.Add(a, uint32(a0+dD)))
	qw = *(*int32)(unsafe.Add(a, uint32(aZ+dD)))
	dE = m0 + qw
	m1 = dE + (base.B2i32(uint32(dC) < uint32(mY)) | base.B2i32(uint32(mZ) < uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aY+dD))) = m1
	m2 = base.B2i32(uint32(dE) < uint32(m0)) | base.B2i32(uint32(m1) < uint32(dE))
	dF = 8
	m3 = aY + dF
	m4 = a0 + dF
	m5 = aZ + dF
	m6 = mW - 2
	if m6 != 0 {
		aY = m3
		aZ = m5
		a0 = m4
		mW = m6
		mX = m2
		goto bT
	}
	if c&1 == 0 {
		goto aQ
	}
	m7 = m3
	m8 = m5
	m9 = m4
	na = m2
	goto aP
aR:
	dH = l3
	nc = l3
	nd = nb
	ne = dG
	nf = a1
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ng = 4
	dI = nc + ng
	nh = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ne + nh<<(uint(D)%32)
	ni = 1
	nj = nf - ni
	nk = dH + ng
	nl = int32(uint32(nh) >> (uint(j) % 32))
	nm = nd - ni
	if nm != 0 {
		dH = nk
		nc = dI
		nd = nm
		ne = nl
		nf = nj
		goto bU
	}
	dJ = nk
	nn = dI
	dK = nl
	no = nj
	goto aS
aU:
	a2 = l6
	a3 = l6
	a4 = l3
	nC = c & -2
	dO = nB
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = *(*int32)(unsafe.Add(a, uint32(a3)))
	nE = *(*int32)(unsafe.Add(a, uint32(a4)))
	nF = nD - nE
	*(*int32)(unsafe.Add(a, uint32(a2))) = nF - dO
	dP = 4
	nG = *(*int32)(unsafe.Add(a, uint32(a3+dP)))
	nH = *(*int32)(unsafe.Add(a, uint32(a4+dP)))
	nI = nG - nH
	nJ = base.B2i32(uint32(nD) < uint32(nE)) | base.B2i32(uint32(nF) < uint32(dO))
	*(*int32)(unsafe.Add(a, uint32(a2+dP))) = nI - nJ
	nK = base.B2i32(uint32(nG) < uint32(nH)) | base.B2i32(uint32(nI) < uint32(nJ))
	dQ = 8
	nL = a2 + dQ
	nM = a4 + dQ
	nN = a3 + dQ
	nO = nC - 2
	if nO != 0 {
		a2 = nL
		a3 = nN
		a4 = nM
		nC = nO
		dO = nK
		goto bV
	}
	if c&1 == 0 {
		goto aW
	}
	nP = nL
	nQ = nN
	nR = nM
	nS = nK
	goto aV
aX:
	a6 = a5
	a7 = a5
	a8 = l3
	nV = c & -2
	nW = nU
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(a8)))
	qC = *(*int32)(unsafe.Add(a, uint32(a7)))
	dS = nX + qC
	nY = nW + dS
	*(*int32)(unsafe.Add(a, uint32(a6))) = nY
	dT = 4
	nZ = *(*int32)(unsafe.Add(a, uint32(a8+dT)))
	qD = *(*int32)(unsafe.Add(a, uint32(a7+dT)))
	dU = nZ + qD
	n0 = dU + (base.B2i32(uint32(dS) < uint32(nX)) | base.B2i32(uint32(nY) < uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(a6+dT))) = n0
	dV = base.B2i32(uint32(dU) < uint32(nZ)) | base.B2i32(uint32(n0) < uint32(dU))
	dW = 8
	n1 = a6 + dW
	n2 = a8 + dW
	n3 = a7 + dW
	n4 = nV - 2
	if n4 != 0 {
		a6 = n1
		a7 = n3
		a8 = n2
		nV = n4
		nW = dV
		goto bW
	}
	if c&1 == 0 {
		ob = dV
		goto aZ
	}
	n5 = n1
	n6 = n3
	n7 = n2
	n8 = dV
	goto aY
a0:
	a9 = l1*12 + l0 + 8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = *(*int32)(unsafe.Add(a, uint32(a9)))
	oe = qF + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oe
	if oe == 0 {
		a9 = a9 + 4
		goto bX
	}
	goto a1
a2:
	bb = ba
	bc = ba
	bd = l4
	og = l1 & -2
	oh = of
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bd)))
	qG = *(*int32)(unsafe.Add(a, uint32(bc)))
	dY = oi + qG
	oj = oh + dY
	*(*int32)(unsafe.Add(a, uint32(bb))) = oj
	dZ = 4
	ok = *(*int32)(unsafe.Add(a, uint32(bd+dZ)))
	qH = *(*int32)(unsafe.Add(a, uint32(bc+dZ)))
	d0 = ok + qH
	ol = d0 + (base.B2i32(uint32(dY) < uint32(oi)) | base.B2i32(uint32(oj) < uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(bb+dZ))) = ol
	d1 = base.B2i32(uint32(d0) < uint32(ok)) | base.B2i32(uint32(ol) < uint32(d0))
	d2 = 8
	om = bb + d2
	on = bd + d2
	oo = bc + d2
	op = og - 2
	if op != 0 {
		bb = om
		bc = oo
		bd = on
		og = op
		oh = d1
		goto bY
	}
	if l1&1 == 0 {
		d4 = d1
		goto a4
	}
	oq = om
	or = oo
	os = on
	ot = d1
	goto a3
a5:
	bf = l1<<2 + l4 + 4
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bf)))
	oy = qM + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oy
	if oy == 0 {
		bf = bf + 4
		goto bZ
	}
	goto a6
a7:
	bg = oz
	bh = be
	bi = l5
	oB = l1 & -2
	oC = oA
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bi)))
	qN = *(*int32)(unsafe.Add(a, uint32(bh)))
	d5 = oD + qN
	oE = oC + d5
	*(*int32)(unsafe.Add(a, uint32(bg))) = oE
	d6 = 4
	oF = *(*int32)(unsafe.Add(a, uint32(bi+d6)))
	qO = *(*int32)(unsafe.Add(a, uint32(bh+d6)))
	d7 = oF + qO
	oG = d7 + (base.B2i32(uint32(d5) < uint32(oD)) | base.B2i32(uint32(oE) < uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bg+d6))) = oG
	d8 = base.B2i32(uint32(d7) < uint32(oF)) | base.B2i32(uint32(oG) < uint32(d7))
	d9 = 8
	oH = bg + d9
	oI = bi + d9
	oJ = bh + d9
	oK = oB - 2
	if oK != 0 {
		bg = oH
		bh = oJ
		bi = oI
		oB = oK
		oC = d8
		goto b0
	}
	if l1&1 == 0 {
		eb = d8
		goto a9
	}
	oL = oH
	oM = oJ
	oN = oI
	oO = d8
	goto a8
ba:
	bj = E + 4
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bj)))
	oW = qT + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oW
	if oW == 0 {
		bj = bj + 4
		goto b1
	}
	goto bb
bc:
	bk = oX
	bl = E
	bm = l6
	oZ = l1 & -2
	o0 = oY
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	qU = *(*int32)(unsafe.Add(a, uint32(bl)))
	ec = o1 + qU
	o2 = o0 + ec
	*(*int32)(unsafe.Add(a, uint32(bk))) = o2
	ed = 4
	o3 = *(*int32)(unsafe.Add(a, uint32(bm+ed)))
	qV = *(*int32)(unsafe.Add(a, uint32(bl+ed)))
	ee = o3 + qV
	o4 = ee + (base.B2i32(uint32(ec) < uint32(o1)) | base.B2i32(uint32(o2) < uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bk+ed))) = o4
	ef = base.B2i32(uint32(ee) < uint32(o3)) | base.B2i32(uint32(o4) < uint32(ee))
	eg = 8
	o5 = bk + eg
	o6 = bm + eg
	o7 = bl + eg
	o8 = oZ - 2
	if o8 != 0 {
		bk = o5
		bl = o7
		bm = o6
		oZ = o8
		o0 = ef
		goto b2
	}
	if l1&1 == 0 {
		ei = ef
		goto be
	}
	o9 = o5
	pa = o7
	pb = o6
	pc = ef
	goto bd
bf:
	bn = l1<<2 + l6 + 4
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ph = q0 + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ph
	if ph == 0 {
		bn = bn + 4
		goto b3
	}
	goto bg
bh:
	ej = l0 + l1*28
	pi = 0
	if bo != 1 {
		goto b4
	}
	pt = f
	pu = f
	pv = x
	pw = pi
b5:
	px = *(*int32)(unsafe.Add(a, uint32(pv)))
	q3 = *(*int32)(unsafe.Add(a, uint32(pu)))
	ep = px + q3
	py = ep + pw
	*(*int32)(unsafe.Add(a, uint32(pt))) = py
	pz = base.B2i32(uint32(ep) < uint32(px)) | base.B2i32(uint32(py) < uint32(ep))
b6:
	pA = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	pB = pz + pA
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = pB
	if uint32(pA) <= uint32(pB) {
		goto c
	}
	bs = ej + 8
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	pC = q4 + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pC
	if pC == 0 {
		bs = bs + 4
		goto b7
	}
	goto c
b4:
	bp = f
	bq = f
	br = x
	pj = bo & -2
	pk = pi
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(br)))
	q1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	ek = pl + q1
	pm = pk + ek
	*(*int32)(unsafe.Add(a, uint32(bp))) = pm
	el = 4
	pn = *(*int32)(unsafe.Add(a, uint32(br+el)))
	q2 = *(*int32)(unsafe.Add(a, uint32(bq+el)))
	em = pn + q2
	po = em + (base.B2i32(uint32(ek) < uint32(pl)) | base.B2i32(uint32(pm) < uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bp+el))) = po
	en = base.B2i32(uint32(em) < uint32(pn)) | base.B2i32(uint32(po) < uint32(em))
	eo = 8
	pp = bp + eo
	pq = br + eo
	pr = bq + eo
	ps = pj - 2
	if ps != 0 {
		bp = pp
		bq = pr
		br = pq
		pj = ps
		pk = en
		goto b8
	}
	if bo&1 == 0 {
		pz = en
		goto b6
	}
	pt = pp
	pu = pr
	pv = pq
	pw = en
	goto b5
bi:
	bt = f
	bu = f
	bv = x
	pE = l7 & -2
	pF = pD
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bv)))
	q5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	eq = pG + q5
	pH = pF + eq
	*(*int32)(unsafe.Add(a, uint32(bt))) = pH
	er = 4
	pI = *(*int32)(unsafe.Add(a, uint32(bv+er)))
	q6 = *(*int32)(unsafe.Add(a, uint32(bu+er)))
	es = pI + q6
	pJ = es + (base.B2i32(uint32(eq) < uint32(pG)) | base.B2i32(uint32(pH) < uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bt+er))) = pJ
	pK = base.B2i32(uint32(es) < uint32(pI)) | base.B2i32(uint32(pJ) < uint32(es))
	et = 8
	pL = bt + et
	pM = bv + et
	pN = bu + et
	pO = pE - 2
	if pO != 0 {
		bt = pL
		bu = pN
		bv = pM
		pE = pO
		pF = pK
		goto b9
	}
	if l7&1 == 0 {
		goto c
	}
	pP = pL
	pQ = pN
	pR = pM
	pS = pK
	goto bj
}
func Fn15043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bG, e, B, af, ag, p, C, ah, q, D, E, d, j, ai, bH int32
	var bI, bJ, bK, F, bL, bM, aj, ak, al, G, H, am, I, an, ao, ap int32
	var aq, r, ar, as, J, at, au, av, K, aw, ax, L, ay, az, aA, c int32
	var k, l, s, o, bN, bO, aB, aC, bP, aD, bQ, N, aE, bR, bS, n int32
	var aF, O, t, aG, aH, aI, P, aJ, aK, aL, aM, aN, aO, Q, aP, aQ int32
	var R, u, aR, aS, aT, aU, v, f, aV, g, bT, S, bU, aW, bV, aX int32
	var bW, aY, bX, aZ, bY, a0, bZ, a1, a2, a3, a4, a5, a6, T, a7, b0 int32
	var b1, w, a8, U, a9, ba, bb, V, bc, bd, be, bf, bg, bh, W, bi int32
	var bj, X, x, bk, bl, bm, bn, y, h, bo, i, b2, Y, b3, bp, b4 int32
	var bq, b5, br, b6, bs, b7, bt, b8, bu, bv, bw, bx, by, bz, Z, aa int32
	var ab, ac, bA, z, ad, A, b9, ca, cb, cc, bB, bC, bD, bE, cd, ce int32
	var bF, cf int32
	ae = 0
	bG = m.G0
	e = bG - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = 31
	ag = B >> (uint(af) % 32)
	p = B ^ ag - ag
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = C >> (uint(af) % 32)
	q = C ^ ah - ah
	if uint32(q) <= uint32(p) {
		goto f
	}
	D = l2
	E = l1
	d = q
	j = p
g:
	ai = B ^ C
	switch j {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(E)+8))
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = p + q
	if s < o {
		goto j
	}
	if c == l {
		goto k
	}
	if c != k {
		Z = k
		aa = l
		ab = 0
		goto d
	}
	T = j << 2
	if uint32(T) <= 32512 {
		goto l
	}
	m.StepsLeft = b - 1
	b0 = Fn14981(m, e+12, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	w = b0
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	U = j - 1
	a9 = U & 7
	if a9 == 0 {
		goto n
	}
	ba = a8
	bb = 0 - a9
	V = w
	bc = c
	bd = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba
	be = 1
	bf = bd - be
	bg = 4
	bh = V + bg
	W = bc + bg
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	bj = bb + be
	if bj != 0 {
		ba = bi
		bb = bj
		V = bh
		bc = W
		bd = bf
		goto o
	}
	X = bi
	x = bh
	bk = W
	bl = bf
p:
	if 7 <= uint32(j-2) {
		goto q
	}
	by = X
	bz = x
r:
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	Z = w
	aa = l
	ab = 0
d:
	ac = ab
	bA = 0
	z = c
	ad = Z
	A = aa
s:
	if ad == A {
		goto t
	}
	m.StepsLeft = b - 1
	cb = Fn15015(m, z, A, d, ad, j)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bB = cb
u:
	bC = 0
	bD = o - base.B2i32(bB == bC)
	if ai < bC {
		goto v
	}
	bE = bD
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bE
	if ac != 0 {
		goto x
	}
e:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bF == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, bF)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	D = l1
	E = l2
	d = p
	j = q
	goto g
i:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bH <= d {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = bK
z:
	bL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(bM)))
	ak = int32(uint32(aj) >> 16)
	al = aj & 65535
	G = F
	H = bL
	am = d
	I = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = 65535
	ap = an & ao
	aq = ap * al
	r = 16
	ar = int32(uint32(an) >> (uint(r) % 32))
	as = ar * al
	J = as + ap*ak + int32(uint32(aq)>>(uint(r)%32))
	at = aq&ao + I + J<<(uint(r)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	au = ar * ak
	if uint32(J) < uint32(as) {
		goto B
	}
	av = au
C:
	K = int32(uint32(J)>>(uint(r)%32)) + av + base.B2i32(uint32(at) < uint32(I))
	aw = 4
	ax = am - 1
	if ax != 0 {
		G = G + aw
		H = H + aw
		am = ax
		I = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F+d<<2))) = K
	L = 0
	ay = d + base.B2i32(K != L)
	if ai < L {
		goto D
	}
	az = ay
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
y:
	m.StepsLeft = b - 1
	bI = Fn14974(m, l0, d+1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ == 0 {
		F = bI
		goto z
	}
a:
	m.StepsLeft = b
	return
B:
	av = au + 65536
	goto C
D:
	az = L - ay
	goto E
j:
	if s != 0 {
		goto F
	}
G:
	aB = aA
	aC = 0
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aD = m.T0[bP].(func(*base.Module, int32) int32)(m, o<<2)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	ac = aB
	bA = aC
	z = aD
	ad = k
	A = l
	goto s
F:
	if base.B2i32(c != l)&base.B2i32(c != k) == 0 {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32, int32))(m, c, s<<2)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto G
I:
	aB = c
	aC = s << 2
	goto H
c:
	Z = aF
	aa = n
	ab = 0
	goto d
k:
	N = d << 2
	if uint32(N) <= 32512 {
		goto J
	}
	m.StepsLeft = b - 1
	bR = Fn14981(m, e+12, N)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	n = bR
K:
	if k == l {
		goto L
	}
	aF = k
M:
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	t = d - 1
	if t == 0 {
		goto N
	}
	aG = t & 7
	if aG == 0 {
		goto O
	}
	aH = O
	aI = 0 - aG
	P = n
	aJ = c
	aK = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	aL = 1
	aM = aK - aL
	aN = 4
	aO = P + aN
	Q = aJ + aN
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = aI + aL
	if aQ != 0 {
		aH = aP
		aI = aQ
		P = aO
		aJ = Q
		aK = aM
		goto P
	}
	R = aP
	u = aO
	aR = Q
	aS = aM
Q:
	if 7 <= uint32(d-2) {
		goto R
	}
	a5 = R
	a6 = u
S:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	goto c
J:
	aE = e - (N+15)&-16
	m.G0 = aE
	n = aE
	goto K
L:
	aF = n
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	goto c
O:
	R = O
	u = n
	aR = c
	aS = t
	goto Q
R:
	aT = R
	aU = aS
	v = ae
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = u + v
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	aV = 4
	g = aR + v
	bT = *(*int32)(unsafe.Add(a, uint32(g+aV)))
	*(*int32)(unsafe.Add(a, uint32(f+aV))) = bT
	S = 8
	bU = *(*int32)(unsafe.Add(a, uint32(g+S)))
	*(*int32)(unsafe.Add(a, uint32(f+S))) = bU
	aW = 12
	bV = *(*int32)(unsafe.Add(a, uint32(g+aW)))
	*(*int32)(unsafe.Add(a, uint32(f+aW))) = bV
	aX = 16
	bW = *(*int32)(unsafe.Add(a, uint32(g+aX)))
	*(*int32)(unsafe.Add(a, uint32(f+aX))) = bW
	aY = 20
	bX = *(*int32)(unsafe.Add(a, uint32(g+aY)))
	*(*int32)(unsafe.Add(a, uint32(f+aY))) = bX
	aZ = 24
	bY = *(*int32)(unsafe.Add(a, uint32(g+aZ)))
	*(*int32)(unsafe.Add(a, uint32(f+aZ))) = bY
	a0 = 28
	bZ = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	*(*int32)(unsafe.Add(a, uint32(f+a0))) = bZ
	a1 = 32
	a2 = v + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a4 = aU - S
	if a4 != 0 {
		aT = a3
		aU = a4
		v = a2
		goto T
	}
	a5 = a3
	a6 = u + a2
	goto S
l:
	a7 = e - (T+15)&-16
	m.G0 = a7
	w = a7
	goto m
n:
	X = a8
	x = w
	bk = c
	bl = U
	goto p
q:
	bm = X
	bn = bl
	y = ae
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	bo = 4
	i = bk + y
	b2 = *(*int32)(unsafe.Add(a, uint32(i+bo)))
	*(*int32)(unsafe.Add(a, uint32(h+bo))) = b2
	Y = 8
	b3 = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = b3
	bp = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(i+bp)))
	*(*int32)(unsafe.Add(a, uint32(h+bp))) = b4
	bq = 16
	b5 = *(*int32)(unsafe.Add(a, uint32(i+bq)))
	*(*int32)(unsafe.Add(a, uint32(h+bq))) = b5
	br = 20
	b6 = *(*int32)(unsafe.Add(a, uint32(i+br)))
	*(*int32)(unsafe.Add(a, uint32(h+br))) = b6
	bs = 24
	b7 = *(*int32)(unsafe.Add(a, uint32(i+bs)))
	*(*int32)(unsafe.Add(a, uint32(h+bs))) = b7
	bt = 28
	b8 = *(*int32)(unsafe.Add(a, uint32(i+bt)))
	*(*int32)(unsafe.Add(a, uint32(h+bt))) = b8
	bu = 32
	bv = y + bu
	bw = *(*int32)(unsafe.Add(a, uint32(i+bu)))
	bx = bn - Y
	if bx != 0 {
		bm = bw
		bn = bx
		y = bv
		goto U
	}
	by = bw
	bz = x + bv
	goto r
t:
	m.StepsLeft = b - 1
	Fn15042(m, z, A, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z+o<<2-4)))
	bB = ca
	goto u
v:
	bE = 0 - bD
	goto w
x:
	cd = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32, int32))(m, ac, bA)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, ay, az, aA, cz, aB, cA, cB, l, aC, aD, n, C, aE, aF, aG int32
	var aH, aI, aJ, aK, o, aL, aM, D, E, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, cC, cD, cE, aV, aW, p, G, aX, aY, aZ, a0, a1, a2, a3 int32
	var q, a4, a5, H, I, a6, a7, a8, J, a9, ba, cF, cG, bb, cH, cI int32
	var cJ, k, bc, bd, K, be, bf, bg, L, f, r, N, cK, cL, cM, cN int32
	var c, O, bh, bi, cO, cP, cQ, cR, g, bj, d, bk, s, t, u, bl int32
	var bm, bn, cS, P, bo, Q, bp, cT, R, bq, S, T, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, cU, U, bA, bB, bC, bD, V, W, X, cV, bE int32
	var bF, bG, bH, h, Y, bI, Z, aa, bJ, cW, bK, bL, ab, bM, ac, ad int32
	var bN, v, w, cX, ae, cY, bO, cZ, bP, c0, bQ, bR, af, bS, c1, c2 int32
	var c3, c4, i, bT, e, bU, x, y, z, bV, bW, bX, c5, ag, bY, ah int32
	var bZ, c6, ai, b0, aj, ak, b1, b2, b3, b4, b5, b6, b7, b8, b9, c7 int32
	var al, ca, cb, cc, cd, am, an, ao, c8, ce, cf, cg, ch, j, ap, ci int32
	var cj, aq, ar, c9, ck, cl, as, cm, at, cn, au, A, B, da, av, db int32
	var co, dc, cp, dd, cq, cr, aw, cs, ct, cu, de, cv, cw, df, dg, dh int32
	var cx, cy int32
	_, _, _, _ = cO, cQ, c1, c3
	if l2 == 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = l2 + k
	if k < bc {
		goto h
	}
	bd = bc
i:
	K = l0 + 16
	be = 2
	bf = (1 - l3) << (uint(be) % 32)
	bg = l0 + 8
	L = bg + bf
	f = k
	r = k<<(uint(be)%32) - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = f + l2
	if N <= k {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+r)))
	if cL != 0 {
		c = N
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K+bf)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+r)))
	if cN == 0 {
		f = f - 1
		r = r - 4
		goto j
	}
	c = N
b:
	O = bg + l3<<2
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	bi = base.B2i32(f < l2)
	if bi == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cQ = Fn15015(m, l4, l1, l2, bh, f)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == bj {
		h = bj
		goto c
	}
	bk = 0
	if d != 1 {
		goto n
	}
	bv = g
	bw = l4
	bx = g
	by = bk
o:
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	U = bz + cU
	bA = U + by
	*(*int32)(unsafe.Add(a, uint32(bv))) = bA
	bB = base.B2i32(uint32(U) < uint32(bz)) | base.B2i32(uint32(bA) < uint32(U))
p:
	if bB == 0 {
		goto q
	}
	if c < d {
		goto r
	}
	bC = c
s:
	bD = d << 2
	V = d
	W = l4 + bD
	X = g + bD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bC {
		af = 1
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	bE = 1
	bF = cV + bE
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	bG = 4
	bH = V + bE
	if bF == 0 {
		V = bH
		W = W + bG
		X = X + bG
		goto t
	}
	h = bH
c:
	if base.B2i32(l4 == g)|base.B2i32(c <= h) != 0 {
		goto d
	}
	Y = (c - h) & 3
	if Y != 0 {
		goto v
	}
	ab = h
w:
	if 4294967292 < uint32(h-c) {
		goto d
	}
	bM = ab << 2
	ac = l4
	ad = g
	bN = c - ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ad + bM
	w = ac + bM
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	ae = 4
	cY = *(*int32)(unsafe.Add(a, uint32(w+ae)))
	*(*int32)(unsafe.Add(a, uint32(v+ae))) = cY
	bO = 8
	cZ = *(*int32)(unsafe.Add(a, uint32(w+bO)))
	*(*int32)(unsafe.Add(a, uint32(v+bO))) = cZ
	bP = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(w+bP)))
	*(*int32)(unsafe.Add(a, uint32(v+bP))) = c0
	bQ = 16
	bR = bN - ae
	if bR != 0 {
		ac = ac + bQ
		ad = ad + bQ
		bN = bR
		goto x
	}
d:
	af = 0
u:
	bS = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if bi == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	c3 = Fn15015(m, l4, l1, l2, bS, f)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
z:
	i = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bT = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == bT {
		j = bT
		goto e
	}
	bU = 0
	if e != 1 {
		goto A
	}
	b5 = i
	b6 = l4
	b7 = i
	b8 = bU
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	al = b9 + c7
	ca = al + b8
	*(*int32)(unsafe.Add(a, uint32(b5))) = ca
	cb = base.B2i32(uint32(al) < uint32(b9)) | base.B2i32(uint32(ca) < uint32(al))
C:
	if cb == 0 {
		goto D
	}
	if c < e {
		goto E
	}
	cc = c
F:
	cd = e << 2
	am = e
	an = l4 + cd
	ao = i + cd
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == am {
		aw = 1
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	ce = 1
	cf = c8 + ce
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf
	cg = 4
	ch = am + ce
	if cf == 0 {
		am = ch
		an = an + cg
		ao = ao + cg
		goto G
	}
	j = ch
e:
	if base.B2i32(l4 == i)|base.B2i32(c <= j) != 0 {
		goto f
	}
	ap = (c - j) & 3
	if ap != 0 {
		goto I
	}
	as = j
J:
	if 4294967292 < uint32(j-c) {
		goto f
	}
	cm = as << 2
	at = l4
	cn = c - as
	au = i
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = cm + au
	B = at + cm
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	av = 4
	db = *(*int32)(unsafe.Add(a, uint32(B+av)))
	*(*int32)(unsafe.Add(a, uint32(A+av))) = db
	co = 8
	dc = *(*int32)(unsafe.Add(a, uint32(B+co)))
	*(*int32)(unsafe.Add(a, uint32(A+co))) = dc
	cp = 12
	dd = *(*int32)(unsafe.Add(a, uint32(B+cp)))
	*(*int32)(unsafe.Add(a, uint32(A+cp))) = dd
	cq = 16
	cr = cn - av
	if cr != 0 {
		at = at + cq
		cn = cr
		au = au + cq
		goto K
	}
f:
	aw = 0
H:
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw|af != 0 {
		goto L
	}
	cv = 2
	cw = c<<(uint(cv)%32) - 4
	df = *(*int32)(unsafe.Add(a, uint32(K+l3<<(uint(cv)%32))))
	dg = *(*int32)(unsafe.Add(a, uint32(cw+df)))
	dh = *(*int32)(unsafe.Add(a, uint32(cw+cs)))
	if dg|dh != 0 {
		goto M
	}
	cx = -1
N:
	cy = cx
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy + c
	m.StepsLeft = b
	return
g:
	ax = l0 + 8
	ay = 2
	az = l3 << (uint(ay) % 32)
	aA = ax + az
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = (1 - l3) << (uint(ay) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(ax+aB)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = int32(uint32(l) >> 16)
	aD = l & 65535
	n = cz
	C = cA
	aE = cB
	aF = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = 65535
	aJ = aH & aI
	aK = aJ * aD
	o = 16
	aL = int32(uint32(aH) >> (uint(o) % 32))
	aM = aL * aD
	D = aM + aJ*aC + int32(uint32(aK)>>(uint(o)%32))
	E = aG + aK&aI + D<<(uint(o)%32)
	aN = aF + E
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	aO = aC * aL
	if uint32(D) < uint32(aM) {
		goto Q
	}
	aP = aO
R:
	F = int32(uint32(D)>>(uint(o)%32)) + aP + base.B2i32(uint32(E) < uint32(aG)) + base.B2i32(uint32(aN) < uint32(E))
	aQ = 4
	aR = aE - 1
	if aR != 0 {
		n = n + aQ
		C = C + aQ
		aE = aR
		aF = F
		goto P
	}
	aS = 16
	aT = l0 + aS
	aU = az + aT
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	cD = *(*int32)(unsafe.Add(a, uint32(aB+aT)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = int32(uint32(l) >> (uint(aS) % 32))
	aW = l & 65535
	p = cC
	G = cD
	aX = cE
	aY = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = 65535
	a2 = a0 & a1
	a3 = a2 * aW
	q = 16
	a4 = int32(uint32(a0) >> (uint(q) % 32))
	a5 = a4 * aW
	H = a5 + a2*aV + int32(uint32(a3)>>(uint(q)%32))
	I = aZ + a3&a1 + H<<(uint(q)%32)
	a6 = aY + I
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	a7 = aV * a4
	if uint32(H) < uint32(a5) {
		goto T
	}
	a8 = a7
U:
	J = int32(uint32(H)>>(uint(q)%32)) + a8 + base.B2i32(uint32(I) < uint32(aZ)) + base.B2i32(uint32(a6) < uint32(I))
	a9 = 4
	ba = aX - 1
	if ba != 0 {
		p = p + a9
		G = G + a9
		aX = ba
		aY = J
		goto S
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = 2
	*(*int32)(unsafe.Add(a, uint32(cF+cG<<(uint(bb)%32)))) = F
	cH = *(*int32)(unsafe.Add(a, uint32(aU)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cH+cI<<(uint(bb)%32)))) = J
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ + base.B2i32(F|J != 0)
	m.StepsLeft = b
	return
Q:
	aP = aO + 65536
	goto R
T:
	a8 = a7 + 65536
	goto U
h:
	bd = k
	goto i
k:
	c = bd
	goto b
l:
	m.StepsLeft = b - 1
	cO = Fn15015(m, l4, bh, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
n:
	s = g
	t = l4
	u = g
	bl = d & -2
	bm = bk
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	P = bn + cS
	bo = bm + P
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	Q = 4
	bp = *(*int32)(unsafe.Add(a, uint32(u+Q)))
	cT = *(*int32)(unsafe.Add(a, uint32(t+Q)))
	R = bp + cT
	bq = R + (base.B2i32(uint32(P) < uint32(bn)) | base.B2i32(uint32(bo) < uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(s+Q))) = bq
	S = base.B2i32(uint32(R) < uint32(bp)) | base.B2i32(uint32(bq) < uint32(R))
	T = 8
	br = s + T
	bs = u + T
	bt = t + T
	bu = bl - 2
	if bu != 0 {
		s = br
		t = bt
		u = bs
		bl = bu
		bm = S
		goto V
	}
	if d&1 == 0 {
		bB = S
		goto p
	}
	bv = br
	bw = bt
	bx = bs
	by = S
	goto o
q:
	h = d
	goto c
r:
	bC = d
	goto s
v:
	bI = h << 2
	Z = g + bI
	aa = l4 + bI
	bJ = Y
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	bK = 4
	bL = bJ - 1
	if bL != 0 {
		Z = Z + bK
		aa = aa + bK
		bJ = bL
		goto W
	}
	ab = h + Y
	goto w
y:
	m.StepsLeft = b - 1
	c1 = Fn15015(m, l4, bS, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto z
A:
	x = i
	y = l4
	z = i
	bV = e & -2
	bW = bU
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = bX + c5
	bY = bW + ag
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	ah = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	c6 = *(*int32)(unsafe.Add(a, uint32(y+ah)))
	ai = bZ + c6
	b0 = ai + (base.B2i32(uint32(ag) < uint32(bX)) | base.B2i32(uint32(bY) < uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(x+ah))) = b0
	aj = base.B2i32(uint32(ai) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(ai))
	ak = 8
	b1 = x + ak
	b2 = z + ak
	b3 = y + ak
	b4 = bV - 2
	if b4 != 0 {
		x = b1
		y = b3
		z = b2
		bV = b4
		bW = aj
		goto X
	}
	if e&1 == 0 {
		cb = aj
		goto C
	}
	b5 = b1
	b6 = b3
	b7 = b2
	b8 = aj
	goto B
D:
	j = e
	goto e
E:
	cc = e
	goto F
I:
	ci = j << 2
	cj = ap
	aq = ci + i
	ar = l4 + ci
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	ck = 4
	cl = cj - 1
	if cl != 0 {
		cj = cl
		aq = aq + ck
		ar = ar + ck
		goto Y
	}
	as = ap + j
	goto J
L:
	ct = 2
	cu = c << (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(cs+cu))) = af
	de = *(*int32)(unsafe.Add(a, uint32(K+l3<<(uint(ct)%32))))
	*(*int32)(unsafe.Add(a, uint32(de+cu))) = aw
	cy = 1
	goto O
M:
	cx = 0
	goto N
}
func Fn15255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, gH, i, b6, b7, gI, b8, s, gJ, gK, gL, b9, ca, gM, cb, aF int32
	var gN, gO, gP, gQ, cc, J, gR, aG, gS, cd, ce, gT, gU, gV, aH, j int32
	var K, gW, q, cf, cg, gX, ch, ci, cj, ck, aI, aJ, aK, aL, cl, gY int32
	var cm, cn, aM, co, gZ, g0, r, cp, t, cq, cr, cs, g1, ct, g2, g3 int32
	var d, L, f, g4, cu, cv, cw, cx, cy, N, aN, cz, aO, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aP, cI, cJ, cK, cL, cM, aQ, aR, cN, cO, k int32
	var cP, cQ, aS, cR, O, u, P, cS, aT, cT, Q, R, S, cU, T, cV int32
	var cW, cX, cY, cZ, c0, aU, c1, c2, c3, aV, U, c4, aW, c5, c6, c7 int32
	var c8, c9, da, aX, db, dc, dd, de, df, aY, aZ, dg, a0, dh, l, g5 int32
	var n, g6, g7, g8, g9, ha, hb, hc, hd, a1, di, dj, he, V, dk, dl int32
	var a2, hf, dm, hg, a3, o, c, v, w, dn, a4, do, dp, dq, dr, ds int32
	var dt, du, dv, a5, dw, a6, dx, dy, hh, W, dz, dA, dB, X, Y, dC int32
	var dD, dE, a7, a8, dF, dG, a9, dH, dI, dJ, dK, dL, dM, x, dN, y int32
	var dO, dP, ba, dQ, dR, dS, dT, dU, dV, Z, dW, dX, bb, dY, dZ, aa int32
	var z, d0, bc, d1, bd, d2, A, ab, ac, d3, ad, d4, d5, d6, d7, d8 int32
	var d9, be, ea, eb, ec, bf, ae, ed, bg, ee, ef, eg, eh, ei, ej, bh int32
	var ek, el, em, en, eo, bi, bj, ep, bk, af, bl, hi, ag, eq, ah, er int32
	var es, bm, hj, et, eu, B, g, ev, ew, ai, C, ex, bn, ey, bo, ez int32
	var D, aj, ak, eA, eB, al, eC, eD, eE, eF, eG, eH, am, eI, bp, bq int32
	var br, an, eJ, eK, eL, eM, eN, eO, eP, eQ, bs, eR, eS, eT, bt, eU int32
	var eV, eW, eX, bu, bv, eY, ao, bw, bx, eZ, e0, e1, e2, e3, e4, e5 int32
	var by, e6, e7, e8, e9, fa, fb, fc, bz, fd, fe, bA, ff, bB, fg, fh int32
	var e, hk, fi, fj, bC, fk, fl, ap, E, fm, bD, fn, bE, fo, F, aq int32
	var ar, fp, as, fq, fr, fs, ft, fu, fv, bF, fw, fx, fy, bG, at, fz int32
	var bH, fA, fB, fC, fD, fE, fF, bI, fG, fH, fI, fJ, fK, bJ, bK, fL int32
	var bL, au, bM, hl, av, fM, aw, fN, fO, bN, hm, fP, fQ, G, h, fR int32
	var fS, ax, H, fT, bO, fU, bP, fV, I, ay, az, fW, fX, aA, fY, fZ int32
	var f0, f1, f2, f3, aB, f4, bQ, bR, bS, aC, f5, f6, f7, f8, f9, ga int32
	var gb, gc, bT, gd, ge, gf, bU, gg, gh, gi, gj, bV, bW, gk, aD, bX int32
	var bY, gl, gm, gn, gp, gq, gr, gs, bZ, gt, gu, gv, gw, gx, gy, gz int32
	var b0, gA, gB, b1, hn, b2, gC, gD, gE, gF, ho, hp, p, b3, b4, b5 int32
	var gG, hq int32
	aE = 0
	gH = m.G0
	i = gH - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 10
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b6-3) <= 4294967293 {
		goto u
	}
	b8 = 1
	s = l0 + 48
	m.StepsLeft = b - 1
	gJ = Fn15223(m, s, i+12, b8)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto b
	}
	if gJ == 0 {
		goto v
	}
	if b6 == 1 {
		goto w
	}
	aG = l0 - -64
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gS == 4 {
		goto x
	}
	ce = 2
	m.StepsLeft = b - 1
	gT = Fn715(m, aG, i+8, ce)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
	if gT == 0 {
		goto y
	}
	gV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = gV
k:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = 0
	gW = m.G0
	q = gW - 80
	m.G0 = q
	cf = 1000000
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch cg {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if cg <= 0 {
		goto B
	}
	cj = 1
C:
	ck = cj
D:
	aI = ck
l:
	if aI <= 0 {
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = g3
	L = j
	f = g2
F:
	if d == 0 {
		p = K
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if g4&1 == 0 {
		p = K
		goto a
	}
	if d <= 9 {
		goto G
	}
	k = -1060120681
	if d == 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
	if uint32(k) <= uint32(cP) {
		goto I
	}
	cQ = 0
J:
	aS = cP - cQ
	if d == 1 {
		a0 = aS
		goto m
	}
	cR = 1060120680
	O = 49359
	u = base.I32_div_u_s(cR, O)
	P = (cR-u*O)<<16 | 65535
	cS = 55191
	aT = u * cS
	if uint32(aT) <= uint32(P) {
		R = u
		S = P
		goto c
	}
	cT = u - 1
	Q = k + P
	if uint32(Q) < uint32(k) {
		goto K
	}
	if uint32(aT) <= uint32(Q) {
		goto L
	}
	R = u - 2
	S = P + -2120241362
c:
	cU = S - aT
	T = base.I32_div_u_s(cU, O)
	cV = (cU-T*O)<<16 | 65535
	cW = T * cS
	if uint32(cV) < uint32(cW) {
		goto M
	}
	aU = T
N:
	if d < 2 {
		a0 = aS
		goto m
	}
	c1 = aU & 65535
	c2 = 16
	c3 = int32(uint32(aU|R<<(uint(c2)%32)) >> (uint(c2) % 32))
	aV = d<<2 + f - 8
	U = aS
	c4 = d - 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	c5 = 16
	c6 = int32(uint32(U) >> (uint(c5) % 32))
	c7 = c6 * c3
	c8 = c6 * c1
	c9 = U & 65535
	da = c9 * c1
	aX = c8 + c9*c3 + int32(uint32(da)>>(uint(c5)%32))
	if uint32(aX) < uint32(c8) {
		goto P
	}
	db = c7
Q:
	dc = 16
	dd = aW + (da&65535 | aX<<(uint(dc)%32))
	de = aW - (U+(db+int32(uint32(aX)>>(uint(dc)%32)))+base.B2i32(uint32(dd) < uint32(aW))+1)*k
	if uint32(dd) < uint32(de) {
		goto R
	}
	df = 0
S:
	aY = df + de
	if uint32(k) <= uint32(aY) {
		goto T
	}
	aZ = aY
U:
	dg = c4 - 1
	if 0 < dg {
		aV = aV - 4
		U = aZ
		c4 = dg
		goto O
	}
	a0 = aZ
m:
	dh = a0
V:
	l = dh
W:
	g5 = base.I32_rem_u_s(l, int32(29))
	n = 0
	g6 = base.I32_rem_u_s(l, int32(23))
	g7 = base.I32_rem_u_s(l, int32(19))
	g8 = base.I32_rem_u_s(l, int32(17))
	g9 = base.I32_rem_u_s(l, int32(13))
	ha = base.I32_rem_u_s(l, int32(11))
	hb = base.I32_rem_u_s(l, int32(7))
	hc = base.I32_rem_u_s(l, int32(3))
	hd = base.I32_rem_u_s(l, int32(5))
	if base.B2i32(g5 == n)|base.B2i32(g6 == n)|(base.B2i32(g7 == n)|base.B2i32(g8 == n))|(base.B2i32(g9 == n)|base.B2i32(ha == n)|(base.B2i32(hb == n)|base.B2i32(hc == n)))|base.B2i32(hd == n) != 0 {
		p = K
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if a1 == 0 {
		goto X
	}
	di = a1 >> 31
	dj = a1 ^ di - di
	he = *(*int32)(unsafe.Add(a, uint32(L)+8))
	V = *(*int32)(unsafe.Add(a, uint32(he+dj<<2-4)))
	if uint32(V) < 256 {
		goto Y
	}
	dk = 9
Z:
	if uint32(V) < 16777216 {
		goto aa
	}
	dl = 25
ab:
	if uint32(V) < 65536 {
		goto ac
	}
	a2 = dl
ad:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(a2)%32)))+uint32(_consts[36]))))
	dm = *(*int32)(unsafe.Add(a, _consts[37]))
	hg = base.I32_div_u_s(dj<<5+hf+a2-33+dm-1, dm)
	a3 = hg
ae:
	if 32 <= uint32(a3) {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	ho = Fn15160(m, L, aH)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto b
	}
	p = ho
a:
	m.G0 = q + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
ah:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	gG = 0
	m.StepsLeft = b - 1
	Fn691(m, b3, b5, gG, gG, b4)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto b
	}
	goto ah
u:
	b7 = 1
	m.StepsLeft = b - 1
	Fn690(m, b7, 2)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI == 0 {
		b3 = b7
		b4 = aE
		b5 = aE
		goto d
	}
b:
	m.StepsLeft = b
	return
n:
	b3 = 1
	b4 = s
	b5 = b8
	goto d
v:
	gL = *(*int32)(unsafe.Add(a, _consts[0]))
	if gL != 0 {
		goto n
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if b9 == 10 {
		goto ai
	}
	cb = s
	aF = b9
aj:
	switch aF {
	case 0:
		cc = 8615200
		goto o
	default:
	case 2:
		goto ak
	case 3:
		goto al
	case 8:
		goto am
	}
	m.StepsLeft = b - 1
	gQ = Fn686(m, aF)
	a = m.M
	b = m.StepsLeft
	J = gQ
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, i)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto b
	}
	goto n
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+16)))
	cb = ca + 8
	aF = gM
	goto aj
o:
	J = cc
	goto e
al:
	cc = 8660671
	goto o
ak:
	J = 8674610
	goto e
am:
	gN = *(*int32)(unsafe.Add(a, uint32(cb)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	J = gP + 16
	goto e
w:
	aH = 10
	goto k
x:
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cd
	aH = cd
	goto k
y:
	b3 = 9
	b4 = aG
	b5 = ce
	goto d
A:
	gX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(gX)))
	if uint32(cf) < uint32(ch) {
		ck = 1
		goto D
	}
	if uint32(ch) < uint32(cf) {
		goto an
	}
	ci = 0
ao:
	aI = ci
	goto l
z:
	aI = -1
	goto l
an:
	ci = -1
	goto ao
B:
	cj = -1
	goto C
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aK != 0 {
		goto ap
	}
	co = -1
aq:
	if co <= 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = aJ
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ct = 0 - g1
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = ct
	d = ct
	L = q + 68
	f = aJ
	goto F
ap:
	aL = 1
	cl = aK >> 31
	if aK^cl-cl != aL {
		aM = aL
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1000000 < uint32(cm) {
		aM = aL
		goto p
	}
	if uint32(cm) < 1000000 {
		goto as
	}
	cn = 0
at:
	aM = cn
p:
	co = aM
	goto aq
as:
	cn = -1
	goto at
ar:
	gZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g0 != 0 {
		goto au
	}
	r = 0
av:
	if uint32(r) <= 2 {
		goto aw
	}
	cp = r
ax:
	if cp&1 != 0 {
		goto ay
	}
	cr = 2
	if r == cr {
		goto az
	}
	cs = 0
aA:
	p = cs
	goto a
au:
	r = gZ
	goto av
aw:
	cp = 2
	goto ax
ay:
	t = 3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = base.I32_div_u_s(r, t)
	if uint32(cq) < uint32(t) {
		goto aC
	}
	if r != t*cq {
		t = t + 2
		goto aB
	}
	p = K
	goto a
aC:
	p = 2
	goto a
az:
	cs = cr
	goto aA
G:
	cu = f + d<<2
	cv = *(*int32)(unsafe.Add(a, uint32(cu-4)))
	cw = -1060120681
	if uint32(cw) <= uint32(cv) {
		goto aD
	}
	cx = 0
aE:
	cy = cv - cx
	if 2 <= d {
		goto aF
	}
	cO = cy
aG:
	l = cO
	goto W
aD:
	cx = cw
	goto aE
aF:
	N = cy
	aN = cu - 8
	cz = d - 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cA = 16
	cB = int32(uint32(N) >> (uint(cA) % 32))
	cC = 21477
	cD = cB * cC
	cE = 25692
	cF = cB * cE
	cG = N & 65535
	cH = cG * cE
	aP = cF + cG*cC + int32(uint32(cH)>>(uint(cA)%32))
	if uint32(aP) < uint32(cF) {
		goto aI
	}
	cI = cD
aJ:
	cJ = 16
	cK = aO + (cH&65535 | aP<<(uint(cJ)%32))
	cL = aO - (N+(cI+int32(uint32(aP)>>(uint(cJ)%32)))+base.B2i32(uint32(cK) < uint32(aO))+1)*-1060120681
	if uint32(cK) < uint32(cL) {
		goto aK
	}
	cM = 0
aL:
	aQ = cM + cL
	if 3234846615 <= uint32(aQ) {
		goto aM
	}
	aR = aQ
aN:
	cN = cz - 1
	if 0 < cN {
		N = aR
		aN = aN - 4
		cz = cN
		goto aH
	}
	cO = aR
	goto aG
aI:
	cI = cD + 65536
	goto aJ
aK:
	cM = -1060120681
	goto aL
aM:
	aR = aQ + 1060120681
	goto aN
H:
	dh = 0
	goto V
I:
	cQ = k
	goto J
K:
	R = cT
	S = Q
	goto c
L:
	R = cT
	S = Q
	goto c
M:
	cX = -1
	cY = k + cV
	if uint32(cY) < uint32(cW) {
		goto aO
	}
	cZ = cX
aP:
	if uint32(cY) < uint32(k) {
		goto aQ
	}
	c0 = cZ
aR:
	aU = T + c0
	goto N
aO:
	cZ = -2
	goto aP
aQ:
	c0 = cX
	goto aR
P:
	db = c7 + 65536
	goto Q
R:
	df = k
	goto S
T:
	aZ = aY - k
	goto U
aS:
	p = 0
	goto a
X:
	a3 = 1
	goto ae
Y:
	dk = 1
	goto Z
aa:
	dl = 17
	goto ab
ac:
	a2 = dk
	goto ad
af:
	o = 31
	c = 1
	v = aE
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = base.I32_div_u_s(o, w)
	if uint32(w) <= uint32(dn) {
		goto aV
	}
	a4 = 16
	do = int32(uint32(o) >> (uint(a4) % 32))
	dp = int32(uint32(c) >> (uint(a4) % 32))
	dq = do * dp
	dr = 65535
	ds = o & dr
	dt = dp * ds
	du = c & dr
	dv = ds * du
	a5 = dt + do*du + int32(uint32(dv)>>(uint(a4)%32))
	if uint32(a5) < uint32(dt) {
		goto aW
	}
	dw = dq
aX:
	if dw != 0-int32(uint32(a5)>>16) {
		goto aY
	}
	b2 = v
	gC = dv&65535 | a5<<16
aZ:
	*(*int32)(unsafe.Add(a, uint32(q+b2<<2))) = o
	gD = gC
	gE = b2 + 1
a0:
	gF = o + 2
	if uint32(gF) < uint32(a3) {
		o = gF
		c = gD
		v = gE
		goto aT
	}
	goto ag
aV:
	if o != w*dn {
		w = w + 2
		goto aU
	}
	gD = c
	gE = v
	goto a0
aW:
	dw = dq + 65536
	goto aX
aY:
	if base.B2i32(9 < d) == 0 {
		goto a1
	}
	if d == 0 {
		goto a2
	}
	if c < 0 {
		goto a3
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
	if uint32(c) <= uint32(af) {
		goto a4
	}
	bl = d - 1
	if bl == 0 {
		fe = af
		goto a5
	}
	hi = *(*int32)(unsafe.Add(a, uint32(f+bl<<2-4)))
	ag = bl
	eq = af
	ah = hi
a6:
	if uint32(c) < 256 {
		goto a7
	}
	er = 9
a8:
	if uint32(c) < 16777216 {
		goto a9
	}
	es = 25
ba:
	if uint32(c) < 65536 {
		goto bb
	}
	bm = es
bc:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(bm)%32)))+uint32(_consts[36]))))
	et = bm + hj
	eu = et - 1
	B = 33 - et
	g = c << (uint(B) % 32)
	ev = int32(int64(g) ^ int64(int32(-1)))
	ew = 16
	ai = int32(uint32(g) >> (uint(ew) % 32))
	C = base.I32_div_u_s(ev, ai)
	ex = 65535
	bn = (ev-ai*C)<<(uint(ew)%32) | ex
	ey = g & ex
	bo = ey * C
	if uint32(bo) <= uint32(bn) {
		aj = C
		ak = bn
		goto f
	}
	ez = C - 1
	D = int32(int64(bn) + int64(g))
	if uint32(D) < uint32(g) {
		goto bd
	}
	if uint32(bo) <= uint32(D) {
		goto be
	}
	aj = C - 2
	ak = int32(int64(D) + int64(g))
f:
	eA = int32(int64(eq<<(uint(B)%32)) | int64(int32(uint32(ah)>>(uint(eu)%32))))
	eB = ak - bo
	al = base.I32_div_u_s(eB, ai)
	eC = (eB-al*ai)<<16 | 65535
	eD = al * ey
	if uint32(eC) < uint32(eD) {
		goto bf
	}
	am = al
bg:
	eI = am | aj<<16
	if ag <= 1 {
		goto bh
	}
	bp = int32(uint32(eI) >> 16)
	bq = am & 65535
	br = ag<<2 + f - 8
	an = eA
	eJ = ah
	eK = ag - 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 16
	eM = int32(uint32(an) >> (uint(eL) % 32))
	eN = eM * bp
	eO = eM * bq
	eP = an & 65535
	eQ = eP * bq
	bs = eO + eP*bp + int32(uint32(eQ)>>(uint(eL)%32))
	if uint32(bs) < uint32(eO) {
		goto bj
	}
	eR = eN
bk:
	eS = 16
	eT = eQ&65535 | bs<<(uint(eS)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(br)))
	eU = int32(int64(eJ<<(uint(B)%32)) | int64(int32(uint32(bt)>>(uint(eu)%32))))
	eV = eT + eU
	eW = (an+(eR+int32(uint32(bs)>>(uint(eS)%32)))^-1-base.B2i32(uint32(eV) < uint32(eT)))*g + eU
	if uint32(eV) < uint32(eW) {
		goto bl
	}
	eX = 0
bm:
	bu = eX + eW
	if uint32(g) <= uint32(bu) {
		goto bn
	}
	bv = bu
bo:
	eY = eK - 1
	if 0 < eY {
		br = br - 4
		an = bv
		eJ = bt
		eK = eY
		goto bi
	}
	ao = bv
	bw = bp
	bx = bq
	eZ = bt
bp:
	e0 = 16
	e1 = int32(uint32(ao) >> (uint(e0) % 32))
	e2 = e1 * bw
	e3 = e1 * bx
	e4 = ao & 65535
	e5 = e4 * bx
	by = e3 + e4*bw + int32(uint32(e5)>>(uint(e0)%32))
	if uint32(by) < uint32(e3) {
		goto bq
	}
	e6 = e2
br:
	e7 = 16
	e8 = e5&65535 | by<<(uint(e7)%32)
	e9 = eZ << (uint(B) % 32)
	fa = int32(int64(e8) + int64(e9))
	fb = int32(int64((ao+(e6+int32(uint32(by)>>(uint(e7)%32)))^-1-base.B2i32(uint32(fa) < uint32(e8)))*g) + int64(e9))
	if uint32(fa) < uint32(fb) {
		goto bs
	}
	fc = 0
bt:
	bz = fc + fb
	if uint32(g) <= uint32(bz) {
		goto bu
	}
	fd = bz
bv:
	fe = int32(uint32(fd) >> (uint(B) % 32))
a5:
	bA = fe
q:
	ff = bA
bw:
	bB = q - 4 + v<<2
	fg = v + 1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = fg - 1
	if fh <= 0 {
		goto by
	}
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	hk = base.I32_rem_u_s(ff, e)
	if hk != 0 {
		bB = bB - 4
		fg = fh
		goto bx
	}
	if d == 0 {
		goto bz
	}
	if e < 0 {
		goto bA
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
	if uint32(e) <= uint32(au) {
		goto bB
	}
	bM = d - 1
	if bM == 0 {
		gB = au
		goto bC
	}
	hl = *(*int32)(unsafe.Add(a, uint32(f+bM<<2-4)))
	av = bM
	fM = au
	aw = hl
bD:
	if uint32(e) < 256 {
		goto bE
	}
	fN = 9
bF:
	if uint32(e) < 16777216 {
		goto bG
	}
	fO = 25
bH:
	if uint32(e) < 65536 {
		goto bI
	}
	bN = fO
bJ:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(bN)%32)))+uint32(_consts[36]))))
	fP = bN + hm
	fQ = fP - 1
	G = 33 - fP
	h = e << (uint(G) % 32)
	fR = int32(int64(h) ^ int64(int32(-1)))
	fS = 16
	ax = int32(uint32(h) >> (uint(fS) % 32))
	H = base.I32_div_u_s(fR, ax)
	fT = 65535
	bO = (fR-ax*H)<<(uint(fS)%32) | fT
	fU = h & fT
	bP = fU * H
	if uint32(bP) <= uint32(bO) {
		ay = H
		az = bO
		goto g
	}
	fV = H - 1
	I = int32(int64(bO) + int64(h))
	if uint32(I) < uint32(h) {
		goto bK
	}
	if uint32(bP) <= uint32(I) {
		goto bL
	}
	ay = H - 2
	az = int32(int64(I) + int64(h))
g:
	fW = int32(int64(fM<<(uint(G)%32)) | int64(int32(uint32(aw)>>(uint(fQ)%32))))
	fX = az - bP
	aA = base.I32_div_u_s(fX, ax)
	fY = (fX-aA*ax)<<16 | 65535
	fZ = aA * fU
	if uint32(fY) < uint32(fZ) {
		goto bM
	}
	aB = aA
bN:
	f4 = aB | ay<<16
	if av <= 1 {
		goto bO
	}
	bQ = int32(uint32(f4) >> 16)
	bR = aB & 65535
	bS = av<<2 + f - 8
	aC = fW
	f5 = aw
	f6 = av - 1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = 16
	f8 = int32(uint32(aC) >> (uint(f7) % 32))
	f9 = f8 * bQ
	ga = f8 * bR
	gb = aC & 65535
	gc = gb * bR
	bT = ga + gb*bQ + int32(uint32(gc)>>(uint(f7)%32))
	if uint32(bT) < uint32(ga) {
		goto bQ
	}
	gd = f9
bR:
	ge = 16
	gf = gc&65535 | bT<<(uint(ge)%32)
	bU = *(*int32)(unsafe.Add(a, uint32(bS)))
	gg = int32(int64(f5<<(uint(G)%32)) | int64(int32(uint32(bU)>>(uint(fQ)%32))))
	gh = gf + gg
	gi = (aC+(gd+int32(uint32(bT)>>(uint(ge)%32)))^-1-base.B2i32(uint32(gh) < uint32(gf)))*h + gg
	if uint32(gh) < uint32(gi) {
		goto bS
	}
	gj = 0
bT:
	bV = gj + gi
	if uint32(h) <= uint32(bV) {
		goto bU
	}
	bW = bV
bV:
	gk = f6 - 1
	if 0 < gk {
		bS = bS - 4
		aC = bW
		f5 = bU
		f6 = gk
		goto bP
	}
	aD = bW
	bX = bQ
	bY = bR
	gl = bU
bW:
	gm = 16
	gn = int32(uint32(aD) >> (uint(gm) % 32))
	gp = gn * bX
	gq = gn * bY
	gr = aD & 65535
	gs = gr * bY
	bZ = gq + gr*bX + int32(uint32(gs)>>(uint(gm)%32))
	if uint32(bZ) < uint32(gq) {
		goto bX
	}
	gt = gp
bY:
	gu = 16
	gv = gs&65535 | bZ<<(uint(gu)%32)
	gw = gl << (uint(G) % 32)
	gx = int32(int64(gv) + int64(gw))
	gy = int32(int64((aD+(gt+int32(uint32(bZ)>>(uint(gu)%32)))^-1-base.B2i32(uint32(gx) < uint32(gv)))*h) + int64(gw))
	if uint32(gx) < uint32(gy) {
		goto bZ
	}
	gz = 0
b0:
	b0 = gz + gy
	if uint32(h) <= uint32(b0) {
		goto b1
	}
	gA = b0
b2:
	gB = int32(uint32(gA) >> (uint(G) % 32))
bC:
	b1 = gB
r:
	if b1 == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn15003(m, 8795904, 131, 8959491)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if d == 1 {
		goto b3
	}
	W = 2
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>1)&127)+uint32(_consts[38]))))
	dA = (W - c*dz) * dz
	dB = dA * (W - c*dA)
	X = int32(uint32(c) >> 16)
	Y = c & 65535
	if d <= W {
		goto b4
	}
	dC = d
b5:
	dD = dC - 1
	dE = dD
	a7 = f
	a8 = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a7)))
	dG = (dF - a8) * dB
	a9 = 16
	dH = int32(uint32(dG) >> (uint(a9) % 32))
	dI = dH * Y
	dJ = dG & 65535
	dK = dI + dJ*X + int32(uint32(dJ*Y)>>(uint(a9)%32))
	dL = X * dH
	if uint32(dK) < uint32(dI) {
		goto b7
	}
	dM = dL
b8:
	x = int32(uint32(dK)>>(uint(a9)%32)) + base.B2i32(uint32(dF) < uint32(a8)) + dM
	dN = dE - 1
	if dN != 0 {
		dE = dN
		a7 = a7 + 4
		a8 = x
		goto b6
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+dD<<2)))
	if uint32(y) <= uint32(c) {
		goto b9
	}
	dP = (y - x) * dB
	ba = 16
	dQ = int32(uint32(dP) >> (uint(ba) % 32))
	dR = dQ * Y
	dS = dP & 65535
	dT = dR + dS*X + int32(uint32(dS*Y)>>(uint(ba)%32))
	dU = dQ * X
	if uint32(dT) < uint32(dR) {
		goto ca
	}
	dV = dU
cb:
	Z = int32(uint32(dT)>>(uint(ba)%32)) + base.B2i32(uint32(y) < uint32(x)) + dV
h:
	ff = Z
	goto bw
b3:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6 == 0 {
		hh = base.I32_rem_u_s(0-a6, c)
		Z = hh
		goto h
	}
	dx = base.I32_rem_u_s(a6, c)
	if dx != 0 {
		goto cc
	}
	dy = 0
cd:
	Z = dy
	goto h
cc:
	dy = c - dx
	goto cd
b4:
	dC = W
	goto b5
b7:
	dM = dL + 65536
	goto b8
b9:
	if uint32(x) < uint32(y) {
		goto ce
	}
	dO = 0
cf:
	Z = x - y + dO
	goto h
ce:
	dO = c
	goto cf
ca:
	dV = dU + 65536
	goto cb
a2:
	bA = 0
	goto q
a3:
	dW = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
	if uint32(c) <= uint32(dW) {
		goto cg
	}
	dX = 0
ch:
	bb = dW - dX
	if d == 1 {
		bk = bb
		goto s
	}
	dY = c ^ -1
	dZ = 16
	aa = int32(uint32(c) >> (uint(dZ) % 32))
	z = base.I32_div_u_s(dY, aa)
	d0 = 65535
	bc = (dY-z*aa)<<(uint(dZ)%32) | d0
	d1 = c & d0
	bd = z * d1
	if uint32(bd) <= uint32(bc) {
		ab = z
		ac = bc
		goto i
	}
	d2 = z - 1
	A = c + bc
	if uint32(A) < uint32(c) {
		goto ci
	}
	if uint32(bd) <= uint32(A) {
		goto cj
	}
	ab = z - 2
	ac = c + A
i:
	d3 = ac - bd
	ad = base.I32_div_u_s(d3, aa)
	d4 = (d3-ad*aa)<<16 | 65535
	d5 = ad * d1
	if uint32(d4) < uint32(d5) {
		goto ck
	}
	be = ad
cl:
	if d < 2 {
		bk = bb
		goto s
	}
	ea = be & 65535
	eb = 16
	ec = int32(uint32(be|ab<<(uint(eb)%32)) >> (uint(eb) % 32))
	bf = d<<2 + f - 8
	ae = bb
	ed = d - 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ee = 16
	ef = int32(uint32(ae) >> (uint(ee) % 32))
	eg = ef * ec
	eh = ef * ea
	ei = ae & 65535
	ej = ei * ea
	bh = eh + ei*ec + int32(uint32(ej)>>(uint(ee)%32))
	if uint32(bh) < uint32(eh) {
		goto cn
	}
	ek = eg
co:
	el = 16
	em = bg + (ej&65535 | bh<<(uint(el)%32))
	en = bg - (ae+(ek+int32(uint32(bh)>>(uint(el)%32)))+base.B2i32(uint32(em) < uint32(bg))+1)*c
	if uint32(em) < uint32(en) {
		goto cp
	}
	eo = 0
cq:
	bi = eo + en
	if uint32(c) <= uint32(bi) {
		goto cr
	}
	bj = bi
cs:
	ep = ed - 1
	if 0 < ep {
		bf = bf - 4
		ae = bj
		ed = ep
		goto cm
	}
	bk = bj
s:
	bA = bk
	goto q
cg:
	dX = c
	goto ch
ci:
	ab = d2
	ac = A
	goto i
cj:
	ab = d2
	ac = A
	goto i
ck:
	d6 = -1
	d7 = c + d4
	if uint32(d7) < uint32(d5) {
		goto ct
	}
	d8 = d6
cu:
	if uint32(d7) < uint32(c) {
		goto cv
	}
	d9 = d8
cw:
	be = ad + d9
	goto cl
ct:
	d8 = -2
	goto cu
cv:
	d9 = d6
	goto cw
cn:
	ek = eg + 65536
	goto co
cp:
	eo = c
	goto cq
cr:
	bj = bi - c
	goto cs
a4:
	ag = d
	eq = 0
	ah = af
	goto a6
a7:
	er = 1
	goto a8
a9:
	es = 17
	goto ba
bb:
	bm = er
	goto bc
bd:
	aj = ez
	ak = D
	goto f
be:
	aj = ez
	ak = D
	goto f
bf:
	eE = -1
	eF = int32(int64(eC) + int64(g))
	if uint32(eF) < uint32(eD) {
		goto cx
	}
	eG = eE
cy:
	if uint32(eF) < uint32(g) {
		goto cz
	}
	eH = eG
cA:
	am = al + eH
	goto bg
cx:
	eG = -2
	goto cy
cz:
	eH = eE
	goto cA
bh:
	ao = eA
	bw = int32(uint32(eI) >> 16)
	bx = am & 65535
	eZ = ah
	goto bp
bj:
	eR = eN + 65536
	goto bk
bl:
	eX = g
	goto bm
bn:
	bv = bu - g
	goto bo
bq:
	e6 = e2 + 65536
	goto br
bs:
	fc = g
	goto bt
bu:
	fd = bz - g
	goto bv
by:
	b2 = 0
	gC = o
	goto aZ
bz:
	b1 = 0
	goto r
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
	if uint32(e) <= uint32(fi) {
		goto cB
	}
	fj = 0
cC:
	bC = fi - fj
	if d == 1 {
		bL = bC
		goto t
	}
	fk = e ^ -1
	fl = 16
	ap = int32(uint32(e) >> (uint(fl) % 32))
	E = base.I32_div_u_s(fk, ap)
	fm = 65535
	bD = (fk-E*ap)<<(uint(fl)%32) | fm
	fn = e & fm
	bE = E * fn
	if uint32(bE) <= uint32(bD) {
		aq = E
		ar = bD
		goto j
	}
	fo = E - 1
	F = e + bD
	if uint32(F) < uint32(e) {
		goto cD
	}
	if uint32(bE) <= uint32(F) {
		goto cE
	}
	aq = E - 2
	ar = e + F
j:
	fp = ar - bE
	as = base.I32_div_u_s(fp, ap)
	fq = (fp-as*ap)<<16 | 65535
	fr = as * fn
	if uint32(fq) < uint32(fr) {
		goto cF
	}
	bF = as
cG:
	if d < 2 {
		bL = bC
		goto t
	}
	fw = bF & 65535
	fx = 16
	fy = int32(uint32(bF|aq<<(uint(fx)%32)) >> (uint(fx) % 32))
	bG = d<<2 + f - 8
	at = bC
	fz = d - 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	fA = 16
	fB = int32(uint32(at) >> (uint(fA) % 32))
	fC = fB * fy
	fD = fB * fw
	fE = at & 65535
	fF = fE * fw
	bI = fD + fE*fy + int32(uint32(fF)>>(uint(fA)%32))
	if uint32(bI) < uint32(fD) {
		goto cI
	}
	fG = fC
cJ:
	fH = 16
	fI = bH + (fF&65535 | bI<<(uint(fH)%32))
	fJ = bH - (at+(fG+int32(uint32(bI)>>(uint(fH)%32)))+base.B2i32(uint32(fI) < uint32(bH))+1)*e
	if uint32(fI) < uint32(fJ) {
		goto cK
	}
	fK = 0
cL:
	bJ = fK + fJ
	if uint32(e) <= uint32(bJ) {
		goto cM
	}
	bK = bJ
cN:
	fL = fz - 1
	if 0 < fL {
		bG = bG - 4
		at = bK
		fz = fL
		goto cH
	}
	bL = bK
t:
	b1 = bL
	goto r
cB:
	fj = e
	goto cC
cD:
	aq = fo
	ar = F
	goto j
cE:
	aq = fo
	ar = F
	goto j
cF:
	fs = -1
	ft = e + fq
	if uint32(ft) < uint32(fr) {
		goto cO
	}
	fu = fs
cP:
	if uint32(ft) < uint32(e) {
		goto cQ
	}
	fv = fu
cR:
	bF = as + fv
	goto cG
cO:
	fu = -2
	goto cP
cQ:
	fv = fs
	goto cR
cI:
	fG = fC + 65536
	goto cJ
cK:
	fK = e
	goto cL
cM:
	bK = bJ - e
	goto cN
bB:
	av = d
	fM = 0
	aw = au
	goto bD
bE:
	fN = 1
	goto bF
bG:
	fO = 17
	goto bH
bI:
	bN = fN
	goto bJ
bK:
	ay = fV
	az = I
	goto g
bL:
	ay = fV
	az = I
	goto g
bM:
	f0 = -1
	f1 = int32(int64(fY) + int64(h))
	if uint32(f1) < uint32(fZ) {
		goto cS
	}
	f2 = f0
cT:
	if uint32(f1) < uint32(h) {
		goto cU
	}
	f3 = f2
cV:
	aB = aA + f3
	goto bN
cS:
	f2 = -2
	goto cT
cU:
	f3 = f0
	goto cV
bO:
	aD = fW
	bX = int32(uint32(f4) >> 16)
	bY = aB & 65535
	gl = aw
	goto bW
bQ:
	gd = f9 + 65536
	goto bR
bS:
	gj = h
	goto bT
bU:
	bW = bV - h
	goto bV
bX:
	gt = gp + 65536
	goto bY
bZ:
	gz = h
	goto b0
b1:
	gA = b0 - h
	goto b2
}
func Fn15676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, D, am, f, j, c, an, ao, g, E, F, ap, G, aq, H, h int32
	var I, J, k, l, ar, s, K, L, as, at, N, O, t, P, Q, R int32
	var i, S, T, n, o, au, u, U, V, av, aw, W, v, X, Y, ax int32
	var ay, p, Z, az, aa, q, w, aA, x, aB, ab, aC, r, aD, e, y int32
	var aE, aF, ac, ad, ae, aG, aH, d, z, aI, af, ag, aJ, ah, ai, aj int32
	var aK, ak, aL, A, B, C, aM int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < al {
		goto c
	}
	D = l1 | l2
	if D < 0 {
		goto h
	}
	if D == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am + 1
	if l1 != l2 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(7 < l2)|base.B2i32(5 < uint32(l1-1)) == 0 {
		goto k
	}
	Q = 60
	if base.B2i32(Q < l1)|base.B2i32(Q < l2) == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ay-c <= 4 {
		goto m
	}
	e = c
n:
	y = e + 1
	if l1 <= 60 {
		d = y
		z = l1<<6 | 28672
		goto e
	}
	if uint32(l1) <= 32767 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 1
	ae = 32768
	aG = int32(uint32(l1)>>15) | ae
	*(*uint16)(unsafe.Add(a, uint32(ac+y<<(uint(ad)%32)))) = uint16(aG)
	aH = l1 | ae
	*(*uint16)(unsafe.Add(a, uint32(ac+e<<(uint(ad)%32)+4))) = uint16(aH)
	d = e + 3
	z = int32(uint32(l1)>>24)&64 | 32640
e:
	if l2 <= 60 {
		goto p
	}
	if uint32(l2) <= 32767 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah + d<<1
	aj = 32768
	aK = int32(uint32(l2)>>15) | aj
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aK)
	ak = 2
	aL = l2 | aj
	*(*uint16)(unsafe.Add(a, uint32(ai+ak))) = uint16(aL)
	A = ah
	B = int32(uint32(l2)>>30) | 62
	C = d + ak
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	aM = B | z
	*(*uint16)(unsafe.Add(a, uint32(A+e<<1))) = uint16(aM)
c:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = l2 - l1
	if 0 < j {
		goto r
	}
	if base.B2i32(-2147483648-f <= j)|base.B2i32(0 <= f) == 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + j
	goto j
r:
	if f < 0 {
		goto g
	}
	if uint32(f^2147483647) < uint32(j) {
		goto a
	}
	goto g
k:
	if c <= 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an+c<<1-2))))
	g = ao
t:
	E = 511
	F = l2<<9 | l1<<12
	if base.B2i32(g&E == E)|base.B2i32(uint32(g-28671) < 4294942721)|base.B2i32(F != g&32256) == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h <= c {
		goto v
	}
	O = H
	t = c
w:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t + P
	*(*uint16)(unsafe.Add(a, uint32(O+t<<(uint(P)%32)))) = uint16(F)
	m.StepsLeft = b
	return
s:
	g = 65535
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 1
	aq = g + G
	*(*uint16)(unsafe.Add(a, uint32(ap+c<<(uint(G)%32)-2))) = uint16(aq)
	m.StepsLeft = b
	return
v:
	I = l0 + 24
	if I == H {
		goto x
	}
	if h == 2147483647 {
		goto a
	}
	if 1073741822 < h {
		goto y
	}
	J = h << 1
z:
	k = J
A:
	if k-h <= 4 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn15493(m, k<<1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if l == 0 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = K << 1
	if L != 0 {
		goto C
	}
D:
	if s != I {
		goto E
	}
	N = K
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	O = l
	t = N
	goto w
x:
	k = 2000
	goto A
y:
	J = 2147483647
	goto z
b:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	m.StepsLeft = b
	return
C:
	base.MemoryCopy(m, l, s, L)
	goto D
E:
	m.StepsLeft = b - 1
	Fn15495(m, s)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = at
	goto F
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i <= c {
		goto G
	}
	v = c
	X = R
H:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + Y
	ax = l1<<6 | l2 | 28672
	*(*uint16)(unsafe.Add(a, uint32(X+v<<(uint(Y)%32)))) = uint16(ax)
	m.StepsLeft = b
	return
G:
	S = l0 + 24
	if S == R {
		goto I
	}
	if i == 2147483647 {
		goto a
	}
	if 1073741822 < i {
		goto J
	}
	T = i << 1
K:
	n = T
L:
	if n-i <= 4 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn15493(m, n<<1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if o == 0 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = U << 1
	if V != 0 {
		goto N
	}
O:
	if u != S {
		goto P
	}
	W = U
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	v = W
	X = o
	goto H
I:
	n = 2000
	goto L
J:
	T = 2147483647
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	m.StepsLeft = b
	return
N:
	base.MemoryCopy(m, o, u, V)
	goto O
P:
	m.StepsLeft = b - 1
	Fn15495(m, u)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = aw
	goto Q
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = l0 + 24
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == az {
		goto R
	}
	if p == 2147483647 {
		goto S
	}
	if 1073741822 < p {
		goto T
	}
	aa = p << 1
U:
	q = aa
V:
	if q-p <= 4 {
		goto W
	}
	m.StepsLeft = b - 1
	w = Fn15493(m, q<<1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if w == 0 {
		goto X
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = aB << 1
	if ab != 0 {
		goto Y
	}
Z:
	if x != Z {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	r = 1
d:
	if r == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = aD
	goto n
R:
	q = 2000
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	r = 0
	goto d
T:
	aa = 2147483647
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	r = 0
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	r = 0
	goto d
Y:
	base.MemoryCopy(m, w, x, ab)
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn15495(m, x)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto ab
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = l1 | 32768
	*(*uint16)(unsafe.Add(a, uint32(aE+y<<1))) = uint16(aF)
	d = e + 2
	z = 32576
	goto e
p:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = aI
	B = l2
	C = d
	goto f
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = 1
	aJ = l2 | 32768
	*(*uint16)(unsafe.Add(a, uint32(af+d<<(uint(ag)%32)))) = uint16(aJ)
	A = af
	B = 61
	C = d + ag
	goto f
}
func Fn15952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bW, c, bX, s, aU, bY, aV, Z, aW, bZ, aX, aY, G, H, aa int32
	var I, i, aZ, J, ab, b0, b1, b2, ac, K, b3, a0, d, b4, ad, b5 int32
	var b6, b7, L, b8, b9, ca, cb, cc, cd, ce, cf, N, cg, ch, ci, cj int32
	var ck, cl, cm, cn, O, co, cp, cq, cr, cs, ct, cu, cv, cw, B, cx int32
	var cy, a1, a2, cz, a3, a4, f, cA, cB, cC, a5, cD, cE, cF, cG, cH int32
	var cI, t, a6, a7, cJ, ae, a8, g, a9, ba, cK, e, cL, cM, af, P int32
	var cN, bb, bc, cO, C, cP, Q, j, ag, R, bd, be, bf, bg, bh, cQ int32
	var D, cR, cS, bi, bj, S, E, ah, ai, aj, cT, bk, bl, ak, bm, bn int32
	var bo, bp, bq, br, bs, u, k, l, n, v, al, bt, am, an, ao, T int32
	var bu, ap, aq, cU, w, bv, cV, bw, ar, as, x, bx, by, bz, cW, bA int32
	var y, F, z, o, p, at, q, bB, cX, bC, h, U, bD, au, bE, bF int32
	var av, aw, ax, V, bG, ay, az, bH, aA, bI, bJ, aB, aC, aD, W, bK int32
	var aE, aF, bL, aG, bM, bN, aH, aI, aJ, X, bO, aK, aL, bP, aM, bQ int32
	var bR, aN, aO, aP, Y, bS, aQ, aR, bT, aS, cY, cZ, c0, c1, aT, c2 int32
	var c3, bU, bV, r int32
	_, _, _, _, _ = cb, cj, cr, cE, cT
	A = 0
	bW = m.G0
	c = bW - 80
	m.G0 = c
	bX = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A < bX {
		r = A
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto u
	}
	aU = l2
v:
	if aU != 0 {
		r = A
		goto c
	}
	if l3 == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aW = 0
	if base.B2i32(Z == aW)|base.B2i32(Z <= aW) != 0 {
		r = A
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto x
	}
	aX = 8738240
y:
	aY = Z
	G = aX
z:
	H = l0 + 16
	aa = 0
	I = l2 & base.B2i32(s != aa)
	i = aa
	aZ = aa
	J = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 != 0 {
		goto B
	}
	K = aZ
C:
	if K != 0 {
		goto D
	}
	d = 0
E:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(ad)
	b6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ad < b6 {
		goto F
	}
	L = c + 72
	*(*int32)(unsafe.Add(a, uint32(L))) = G
	if G == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	b8 = Fn23713(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b8
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	cb = Fn15562(m, c, b9, ca, l5)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if I == 0 {
		goto f
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cd == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ce = Fn15561(m, c, 95, l5)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	N = c - -64
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if s == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	cg = Fn23713(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cg
J:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	cj = Fn15562(m, ce, ch, ci, l5)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
f:
	if d == 0 {
		goto g
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cl == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cm = Fn15561(m, c, 95, l5)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	O = c + 56
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	if d == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	co = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = co
L:
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	cr = Fn15562(m, cm, cp, cq, l5)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
g:
	ct = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ct {
		aT = J
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	B = Fn15723(m, cv, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cy {
		goto i
	}
	a1 = 95
	m.StepsLeft = b - 1
	a2 = Fn23705(m, B, a1)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cz == a1 {
		goto M
	}
	a3 = 0
N:
	if a3 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	f = Fn15493(m, 56)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if f != 0 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cG {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
j:
	m.StepsLeft = b - 1
	Fn15753(m, l4, f, l5)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cI {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = 95
	m.StepsLeft = b - 1
	a7 = Fn23705(m, t, a6)
	a = m.M
	b = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cJ == a6 {
		goto Q
	}
	ae = 0
R:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a8)
	g = ae + 1
	a9 = 95
	m.StepsLeft = b - 1
	ba = Fn23705(m, g, a9)
	a = m.M
	b = m.StepsLeft
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cK == a9 {
		goto S
	}
	e = a8
T:
	if e == 0 {
		goto U
	}
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cM)
	af = e - g
V:
	P = 0
	if af != 4 {
		goto W
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32((cN&223-65)&255) < 26) == 0 {
		goto X
	}
	if e == 0 {
		goto Y
	}
	bb = 95
	m.StepsLeft = b - 1
	bc = Fn23705(m, e, bb)
	a = m.M
	b = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cO == bb {
		goto Z
	}
	C = 0
aa:
	if C == 0 {
		goto ab
	}
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cP)
	Q = e
	j = C
	ag = C - e
	R = g
ac:
	if ag&-2 == 2 {
		goto ad
	}
	S = Q
	E = ag
	ah = R
	ai = P
	aj = j
k:
	cT = base.B2i32(3 < uint32(E))
	if 3 < uint32(E) {
		goto ae
	}
	bk = S
af:
	if 3 < uint32(E) {
		goto ag
	}
	bl = 0
ah:
	u = bl
	k = t
	l = ah
	n = ai
	v = bk
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if base.B2i32(al == 0)|base.B2i32(al != bt) != 0 {
		ap = al
		aq = bt
		goto l
	}
	am = k + 1
	an = 8738241
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if T == 0 {
		ap = T
		aq = ao
		goto l
	}
	bu = 1
	if T == ao {
		am = am + bu
		an = an + bu
		goto ai
	}
	ap = T
	aq = ao
l:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto aj
	}
	ar = w
ak:
	if ap-aq != 0 {
		goto al
	}
	as = cU
am:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto an
	}
	bx = x
ao:
	if n == 0 {
		y = w
		F = u
		z = x
		o = ar
		p = as
		at = v
		q = bx
		goto m
	}
	if x != 0 {
		goto ap
	}
	by = n
aq:
	if I != 0 {
		goto ar
	}
	bz = x
as:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cW != 0 {
		goto at
	}
	bA = bz
au:
	y = w
	F = u
	z = x
	o = ar
	p = as
	at = v
	q = bA
m:
	if F != 0 {
		goto av
	}
	h = 0
aw:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p|U != 0 {
		goto ax
	}
ay:
	if y|o != 0 {
		goto az
	}
aA:
	if z|q != 0 {
		goto aB
	}
aC:
	if d|h != 0 {
		goto aD
	}
	bT = 1
aE:
	if at != 0 {
		goto b
	}
	if bT != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	aS = 1
	if d == 0 {
		aT = aS
		goto e
	}
	if h == 0 {
		goto n
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cY == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn15755(m, H, h, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	r = aS
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return r
u:
	aU = 0
	goto v
w:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto aF
	}
	aV = 8738240
aG:
	aY = 1
	G = aV
	goto z
aF:
	aV = bY
	goto aG
x:
	aX = bZ
	goto y
aH:
	r = bU
	goto c
B:
	ab = 0
	if i < ab {
		ac = ab
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if b0 <= i {
		ac = ab
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+i<<2)))
	ac = b2
o:
	K = ac
	goto C
D:
	m.StepsLeft = b - 1
	b3 = Fn23713(m, K)
	a = m.M
	b = m.StepsLeft
	if 4 <= uint32(b3) {
		goto aI
	}
	a0 = 0
aJ:
	d = a0
	goto E
aI:
	a0 = K
	goto aJ
F:
	m.StepsLeft = b - 1
	Fn15975(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 == 0 {
		r = J
		goto c
	}
a:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	goto L
h:
	m.StepsLeft = b - 1
	Fn15975(m, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bU = 0
	bV = i + 1
	if aY != bV {
		i = bV
		aZ = d
		J = bU
		goto A
	}
	goto aH
e:
	m.StepsLeft = b - 1
	Fn15975(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	r = aT
	goto c
p:
	bs = 0
	u = bs
	k = bp
	l = bq
	n = br
	v = bs
	goto d
i:
	ak = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto aK
	}
	bo = bn
aL:
	y = bm
	F = J
	z = bn
	o = bm
	p = ak
	at = ak
	q = bo
	goto m
M:
	a3 = a2
	goto N
O:
	a4 = 0
	bp = B
	bq = a4
	br = a4
	goto p
P:
	m.StepsLeft = b - 1
	cB = Fn23713(m, B)
	a = m.M
	b = m.StepsLeft
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 9
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = a5
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(a5)
	m.StepsLeft = b - 1
	cE = Fn15562(m, f, B, cB, l5)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto j
Q:
	ae = a7
	goto R
S:
	e = ba
	goto T
U:
	m.StepsLeft = b - 1
	cL = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	af = cL
	goto V
ad:
	if j == 0 {
		goto aM
	}
	bg = 95
	m.StepsLeft = b - 1
	bh = Fn23705(m, j, bg)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cQ == bg {
		goto aN
	}
	D = 0
aO:
	if D == 0 {
		goto aP
	}
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cS)
	bi = D
	bj = D - j
aQ:
	S = j
	E = bj
	ah = R
	ai = Q
	aj = bi
	goto k
ab:
	bd = 0
	m.StepsLeft = b - 1
	be = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	if be&-2 != 2 {
		S = e
		E = be
		ah = g
		ai = P
		aj = bd
		goto k
	}
	u = 0
	k = t
	l = g
	n = e
	v = bd
	goto d
W:
	Q = g
	j = e
	ag = af
	R = 0
	goto ac
X:
	u = g
	k = t
	l = 0
	n = P
	v = e
	goto d
Y:
	bp = t
	bq = g
	br = P
	goto p
Z:
	C = bc
	goto aa
aM:
	bf = 0
	u = bf
	k = t
	l = R
	n = Q
	v = bf
	goto d
aN:
	D = bh
	goto aO
aP:
	m.StepsLeft = b - 1
	cR = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	bi = 0
	bj = cR
	goto aQ
ae:
	bk = aj
	goto af
ag:
	bl = S
	goto ah
aK:
	bo = ak
	goto aL
aj:
	if w != 0 {
		goto aR
	}
	bv = l
aS:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cV != 0 {
		goto aT
	}
	bw = w
aU:
	ar = bw
	goto ak
aR:
	bv = w
	goto aS
aT:
	bw = bv
	goto aU
al:
	as = k
	goto am
an:
	bx = 0
	goto ao
ap:
	by = x
	goto aq
ar:
	bz = 0
	goto as
at:
	bA = by
	goto au
av:
	if d != 0 {
		goto aV
	}
	bB = F
aW:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cX != 0 {
		goto aX
	}
	bC = 0
aY:
	h = bC
	goto aw
aV:
	bB = d
	goto aW
aX:
	bC = bB
	goto aY
ax:
	bD = 0
	if base.B2i32(p == bD)^base.B2i32(U == bD) != 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(au == 0)|base.B2i32(au != bE) != 0 {
		ay = au
		az = bE
		goto q
	}
	bF = 1
	av = U + bF
	aw = p + bF
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if V == 0 {
		ay = V
		az = ax
		goto q
	}
	bG = 1
	if V == ax {
		av = av + bG
		aw = aw + bG
		goto aZ
	}
	ay = V
	az = ax
q:
	if ay-az != 0 {
		goto b
	}
	goto ay
az:
	bH = 0
	if base.B2i32(o == bH)^base.B2i32(y == bH) != 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(aA == 0)|base.B2i32(aA != bI) != 0 {
		aE = aA
		aF = bI
		goto r
	}
	bJ = 1
	aB = y + bJ
	aC = o + bJ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if W == 0 {
		aE = W
		aF = aD
		goto r
	}
	bK = 1
	if W == aD {
		aB = aB + bK
		aC = aC + bK
		goto a0
	}
	aE = W
	aF = aD
r:
	if aE-aF != 0 {
		goto b
	}
	goto aA
aB:
	bL = 0
	if base.B2i32(z == bL)^base.B2i32(q == bL) != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(aG == 0)|base.B2i32(aG != bM) != 0 {
		aK = aG
		aL = bM
		goto s
	}
	bN = 1
	aH = z + bN
	aI = q + bN
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if X == 0 {
		aK = X
		aL = aJ
		goto s
	}
	bO = 1
	if X == aJ {
		aH = aH + bO
		aI = aI + bO
		goto a1
	}
	aK = X
	aL = aJ
s:
	if aK-aL != 0 {
		goto b
	}
	goto aC
aD:
	bP = 0
	if base.B2i32(d == bP)^base.B2i32(h == bP) != 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(aM == 0)|base.B2i32(aM != bQ) != 0 {
		aQ = aM
		aR = bQ
		goto t
	}
	bR = 1
	aN = d + bR
	aO = h + bR
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if Y == 0 {
		aQ = Y
		aR = aP
		goto t
	}
	bS = 1
	if Y == aP {
		aN = aN + bS
		aO = aO + bS
		goto a2
	}
	aQ = Y
	aR = aP
t:
	bT = base.B2i32(aQ-aR == 0)
	goto aE
n:
	m.StepsLeft = b - 1
	Fn15758(m, H, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aT = aS
	goto e
}
func Fn16164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cb, ax, ay, aV, aW, aX, e, aY, cc, cd, ce, aZ, f, cf, cg int32
	var a0, s, ch, ci, cj, ck, cl, cm, cn, ad, O, co, az, cp, t, cq int32
	var cr, a1, u, cs, ct, v, cu, cv, cw, cx, cy, cz, ae, cA, j, a2 int32
	var cB, cC, cD, cE, a3, a4, a5, a6, a7, cF, P, af, a8, Q, R, a9 int32
	var ba, bb, bc, aA, bd, be, bf, bg, w, ag, bh, bi, k, bj, d, x int32
	var g, cG, cH, bk, bl, bm, bn, c, y, cI, cJ, cK, cL, cM, cN, cO int32
	var ah, S, cP, aB, cQ, z, cR, cS, bo, A, cT, cU, B, cV, cW, cX int32
	var cY, cZ, c0, ai, c1, l, bp, c2, c3, c4, c5, bq, br, bs, bt, bu int32
	var c6, T, n, bv, aC, h, c7, c8, c9, da, i, db, C, dc, dd, de int32
	var df, dg, dh, di, aj, U, dj, aD, dk, D, dl, dm, bw, E, dn, do int32
	var F, dp, dq, dr, ds, dt, du, ak, dv, o, bx, dw, dx, dy, dz, by int32
	var bz, bA, bB, bC, dA, V, al, bD, am, bE, bF, bG, p, G, dB, dC int32
	var dD, dE, dF, dG, dH, an, W, dI, aE, dJ, H, dK, dL, bH, I, dM int32
	var dN, J, dO, dP, dQ, dR, dS, dT, ao, dU, q, bI, dV, dW, dX, dY int32
	var bJ, bK, bL, bM, bN, dZ, X, aF, aG, ap, bO, bP, bQ, K, aH, aI int32
	var bR, Y, aJ, bS, aq, d0, L, d1, bT, bU, N, ar, d2, bV, Z, d3 int32
	var aa, as, d4, aK, aL, bW, at, bX, d5, aM, bY, d6, d7, aN, aO, bZ int32
	var au, d8, b0, d9, ea, b1, b2, b3, aP, eb, ec, aQ, ed, b4, aR, b5 int32
	var aS, b6, ee, b7, ef, eg, b8, b9, ca, av, aw, eh, ei, ej, aT, ab int32
	var aU, ac int32
	_, _, _ = cc, c7, eh
	r = 0
	if l2 != 0 {
		goto F
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	ax = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ax))))
	if aV == 0 {
		goto H
	}
	if uint32(aV) < uint32(cb) {
		ax = ay
		goto G
	}
H:
	aW = l1 + ay
	aX = 2
	e = aW - aX
	aY = 0
	if base.B2i32(l3 == aY)|base.B2i32(ay == aX) == aY {
		goto I
	}
J:
	ce = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ce {
		ac = e
		goto a
	}
	if uint32(e) <= uint32(l1) {
		Q = l1
		R = r
		goto f
	}
	aZ = aW - 4
	f = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(f) < uint32(cf) {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(f)>>8)))))
	if a0 == 0 {
		goto L
	}
	if int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&a0 == 0 {
		Q = e
		R = r
		goto f
	}
	if f&-1024 != 55296 {
		goto M
	}
	az = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(az) < uint32(cp) {
		j = az
		goto g
	}
	t = az
N:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(cq) <= uint32(t) {
		P = 0
		goto b
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(cr) <= uint32(t) {
		j = t
		goto g
	}
	a1 = t & 6
	if 3 <= uint32(a1) {
		goto O
	}
	af = int32(uint32(a1) >> 1)
v:
	if 1 < uint32(af) {
		goto P
	}
	a8 = e
Q:
	Q = a8
	R = af
f:
	a9 = 0
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ba == a9 {
		be = e
		goto R
	}
	bb = e
	bc = ba
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == 0 {
		goto T
	}
	aA = bb + 2
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bd != a9 {
		bb = aA
		bc = bd
		goto S
	}
	be = aA
R:
	bf = be
U:
	bg = Q
	w = bf
	ag = e
	bh = R
V:
	if w == ag {
		ac = ag
		goto a
	}
	bi = bg
	k = ag
	bj = bh
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k
	x = bj
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(g) < uint32(cG) {
		goto Y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(g)>>8)))))
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&bk != 0 {
		goto Z
	}
	bl = 0
aa:
	if bl == 0 {
		goto ab
	}
	if g&64512 != 55296 {
		c = g
		goto l
	}
	bm = d + 2
	if bm == w {
		c = g
		goto l
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if bn&64512 != 56320 {
		c = g
		goto l
	}
	c = g<<10 + bn - 56613888
l:
	if c&-1024 != 55296 {
		goto ac
	}
	aB = 1
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aB) < uint32(cQ) {
		l = aB
		goto h
	}
	z = aB
ad:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(cR) <= uint32(z) {
		T = 0
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(cS) <= uint32(z) {
		l = z
		goto h
	}
	bo = z & 6
	if 3 <= uint32(bo) {
		goto ae
	}
	n = int32(uint32(bo) >> 1)
w:
	if 255 < uint32(n) {
		goto af
	}
	if uint32(c) < 65536 {
		goto ag
	}
	bv = 4
ah:
	aC = n
	h = d + bv
x:
	if h != w {
		d = h
		x = aC
		goto X
	}
	if l3 == 0 {
		goto ai
	}
	if h == k {
		goto aj
	}
	m.StepsLeft = b - 1
	c7 = Fn16139(m, l3, k, h, l4)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto i
	}
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return ac
F:
	bg = l1
	w = l2
	ag = l1
	bh = r
	goto V
I:
	m.StepsLeft = b - 1
	cc = Fn16139(m, l3, l1, e, l4)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd == 0 {
		goto J
	}
i:
	m.StepsLeft = b
	return 0
K:
	Q = e
	R = r
	goto f
L:
	Q = e
	R = r
	goto f
b:
	af = P
	goto v
g:
	a2 = 0
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(j) <= uint32(cB) {
		P = a2
		goto b
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if j == cC|1 {
		P = a2
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(j) < uint32(a3) {
		goto ak
	}
	a4 = cE + (j - a3)
al:
	a5 = cD + a4&65534
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	a7 = int32(uint32(a6) >> 8)
	if a6&128 == 0 {
		P = a7
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a5-1))))
	P = cF<<8 | a7
	goto b
M:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(f) <= 65535 {
		goto am
	}
	if uint32(f) <= 1114111 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ad = cn - 1
m:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ch+ad<<1))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(O) < uint32(co) {
		j = O
		goto g
	}
	if uint32(O) < 64512 {
		t = O
		goto N
	}
	af = int32(uint32(O)>>1) & 255 * 257
	goto v
am:
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci+int32(uint32(f)>>5)&134217726))))
	ad = cj + f&63
	goto m
an:
	ck = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if !(ck <= f) {
		m.StepsLeft = b - 1
		cm = Fn16041(m, s, f)
		a = m.M
		b = m.StepsLeft
		ad = cm
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ad = cl - 2
	goto m
O:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	v = f + int32(uint32(t)>>3) - ct
	if uint32(v) <= 65535 {
		goto ao
	}
	if uint32(v) <= 1114111 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = cz - 1
n:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cs+ae<<1))))
	j = cA
	goto g
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu+int32(uint32(v)>>5)&134217726))))
	ae = cv + v&63
	goto n
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if !(cw <= v) {
		m.StepsLeft = b - 1
		cy = Fn16041(m, u, v)
		a = m.M
		b = m.StepsLeft
		ae = cy
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = cx - 2
	goto n
ak:
	a4 = j
	goto al
P:
	a8 = aZ
	goto Q
T:
	bf = 0
	goto U
aq:
	ac = ab
	goto a
af:
	if d == k {
		K = bi
		aH = x
		aI = k
		goto o
	}
	if l3 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	c9 = Fn16139(m, l3, k, d, l4)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto i
	}
	if c9 != 0 {
		goto y
	}
	m.StepsLeft = b
	return d
Y:
	aC = g ^ -1
	h = d + 2
	goto x
Z:
	bl = bk
	goto aa
ab:
	aC = 0
	h = d + 2
	goto x
c:
	n = T
	goto w
h:
	bp = 0
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(l) <= uint32(c2) {
		T = bp
		goto c
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if l == c3|1 {
		T = bp
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(l) < uint32(bq) {
		goto ar
	}
	br = c5 + (l - bq)
as:
	bs = c4 + br&65534
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	bu = int32(uint32(bt) >> 8)
	if bt&128 == 0 {
		T = bu
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs-1))))
	T = c6<<8 | bu
	goto c
ac:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(c) <= 65535 {
		goto at
	}
	if uint32(c) <= 1114111 {
		goto au
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ah = cO - 1
p:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(cI+ah<<1))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(S) < uint32(cP) {
		l = S
		goto h
	}
	if uint32(S) < 64512 {
		z = S
		goto ad
	}
	n = int32(uint32(S)>>1) & 255 * 257
	goto w
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(y)))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+int32(uint32(c)>>5)&134217726))))
	ah = cK + c&63
	goto p
au:
	cL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if !(cL <= c) {
		m.StepsLeft = b - 1
		cN = Fn16041(m, y, c)
		a = m.M
		b = m.StepsLeft
		ah = cN
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ah = cM - 2
	goto p
ae:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	B = c + int32(uint32(z)>>3) - cU
	if uint32(B) <= 65535 {
		goto av
	}
	if uint32(B) <= 1114111 {
		goto aw
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ai = c0 - 1
q:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(cT+ai<<1))))
	l = c1
	goto h
av:
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV+int32(uint32(B)>>5)&134217726))))
	ai = cW + B&63
	goto q
aw:
	cX = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if !(cX <= B) {
		m.StepsLeft = b - 1
		cZ = Fn16041(m, A, B)
		a = m.M
		b = m.StepsLeft
		ai = cZ
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ai = cY - 2
	goto q
ar:
	br = l
	goto as
ag:
	bv = 2
	goto ah
ai:
	m.StepsLeft = b
	return h
aj:
	m.StepsLeft = b
	return h
o:
	if uint32(c) < 65536 {
		goto ax
	}
	bR = 4
ay:
	Y = d + bR
	if uint32(aH&255) <= uint32(int32(uint32(n)>>8)) {
		goto az
	}
	if l3 == 0 {
		goto aA
	}
	aR = aI - K
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < b5-aS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aS
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	if eg&2 != 0 {
		goto aC
	}
	b8 = ef
aD:
	b9 = aS
	ca = b8
aE:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = b9
	m.StepsLeft = b - 1
	aw = Fn16165(m, l0, Y, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eh = Fn16152(m, l0, K, aw, av, av, l3, l4)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ej {
		ac = aw
		goto a
	}
	aT = aw
	ab = aw
	aU = av
z:
	if w != ab {
		bi = aT
		k = ab
		bj = aU
		goto W
	}
	goto aq
y:
	if x < 0 {
		goto aF
	}
	am = d - 2
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if base.B2i32(bE&64512 != 56320)|base.B2i32(uint32(am) <= uint32(k)) != 0 {
		aG = am
		ap = x
		goto A
	}
	bF = d - 4
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if bG&64512 != 55296 {
		aG = am
		ap = x
		goto A
	}
	p = bE + bG<<10 - 56613888
	if p&-1024 != 55296 {
		goto aG
	}
	aE = 1
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aE) < uint32(dJ) {
		q = aE
		goto j
	}
	H = aE
aH:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(dK) <= uint32(H) {
		X = 0
		goto d
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(dL) <= uint32(H) {
		q = H
		goto j
	}
	bH = H & 6
	if 3 <= uint32(bH) {
		goto aI
	}
	aF = int32(uint32(bH) >> 1)
B:
	aG = bF
	ap = aF
A:
	if 1 < uint32(ap) {
		goto aJ
	}
	bO = d
aK:
	bP = ap
	bQ = bO
aL:
	K = bQ
	aH = bP
	aI = d
	goto o
aF:
	i = x ^ -1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(i) < uint32(db) {
		K = d
		aH = 0
		aI = d
		goto o
	}
	if i&-1024 != 55296 {
		goto aM
	}
	aD = 1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aD) < uint32(dk) {
		o = aD
		goto k
	}
	D = aD
aN:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(dl) <= uint32(D) {
		V = 0
		goto e
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(dm) <= uint32(D) {
		o = D
		goto k
	}
	bw = D & 6
	if 3 <= uint32(bw) {
		goto aO
	}
	al = int32(uint32(bw) >> 1)
C:
	if 1 < uint32(al) {
		goto aP
	}
	bD = 0
aQ:
	bP = al
	bQ = d + bD
	goto aL
e:
	al = V
	goto C
k:
	bx = 0
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(o) <= uint32(dw) {
		V = bx
		goto e
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if o == dx|1 {
		V = bx
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(o) < uint32(by) {
		goto aR
	}
	bz = dz + (o - by)
aS:
	bA = dy + bz&65534
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	bC = int32(uint32(bB) >> 8)
	if bB&128 == 0 {
		V = bC
		goto e
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bA-1))))
	V = dA<<8 | bC
	goto e
aM:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(i) <= 65535 {
		goto aT
	}
	if uint32(i) <= 1114111 {
		goto aU
	}
	di = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aj = di - 1
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(dc+aj<<1))))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(U) < uint32(dj) {
		o = U
		goto k
	}
	if uint32(U) < 64512 {
		D = U
		goto aN
	}
	al = int32(uint32(U)>>1) & 255 * 257
	goto C
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(C)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(dd+int32(uint32(i)>>5)&134217726))))
	aj = de + i&63
	goto r
aU:
	df = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if !(df <= i) {
		m.StepsLeft = b - 1
		dh = Fn16041(m, C, i)
		a = m.M
		b = m.StepsLeft
		aj = dh
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aj = dg - 2
	goto r
aO:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	F = i + int32(uint32(D)>>3) - do
	if uint32(F) <= 65535 {
		goto aV
	}
	if uint32(F) <= 1114111 {
		goto aW
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ak = du - 1
s:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(dn+ak<<1))))
	o = dv
	goto k
aV:
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(dp+int32(uint32(F)>>5)&134217726))))
	ak = dq + F&63
	goto s
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if !(dr <= F) {
		m.StepsLeft = b - 1
		dt = Fn16041(m, E, F)
		a = m.M
		b = m.StepsLeft
		ak = dt
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ak = ds - 2
	goto s
aR:
	bz = o
	goto aS
aP:
	bD = -2
	goto aQ
d:
	aF = X
	goto B
j:
	bI = 0
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(q) <= uint32(dV) {
		X = bI
		goto d
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if q == dW|1 {
		X = bI
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(q) < uint32(bJ) {
		goto aX
	}
	bK = dY + (q - bJ)
aY:
	bL = dX + bK&65534
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	bN = int32(uint32(bM) >> 8)
	if bM&128 == 0 {
		X = bN
		goto d
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bL-1))))
	X = dZ<<8 | bN
	goto d
aG:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(p) <= 65535 {
		goto aZ
	}
	if uint32(p) <= 1114111 {
		goto a0
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	an = dH - 1
t:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(dB+an<<1))))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(W) < uint32(dI) {
		q = W
		goto j
	}
	if uint32(W) < 64512 {
		H = W
		goto aH
	}
	aF = int32(uint32(W)>>1) & 255 * 257
	goto B
aZ:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC+int32(uint32(p)>>5)&134217726))))
	an = dD + p&63
	goto t
a0:
	dE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if !(dE <= p) {
		m.StepsLeft = b - 1
		dG = Fn16041(m, G, p)
		a = m.M
		b = m.StepsLeft
		an = dG
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	an = dF - 2
	goto t
aI:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	J = p + int32(uint32(H)>>3) - dN
	if uint32(J) <= 65535 {
		goto a1
	}
	if uint32(J) <= 1114111 {
		goto a2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ao = dT - 1
u:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(dM+ao<<1))))
	q = dU
	goto j
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dO+int32(uint32(J)>>5)&134217726))))
	ao = dP + J&63
	goto u
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if !(dQ <= J) {
		m.StepsLeft = b - 1
		dS = Fn16041(m, I, J)
		a = m.M
		b = m.StepsLeft
		ao = dS
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ao = dR - 2
	goto u
aX:
	bK = q
	goto aY
aJ:
	bO = aG
	goto aK
ax:
	bR = 2
	goto ay
az:
	if n&254 != 0 {
		goto a3
	}
	aJ = Y
a4:
	if l3 == 0 {
		goto a5
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < 65536 {
		goto a6
	}
	aq = 2
a7:
	if bS < aq {
		goto a8
	}
	b2 = bS
a9:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = b2 - aq
	if uint32(c) <= 65535 {
		goto ba
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eb = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aP)+2)) = uint16(eb)
	ec = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(ec)
	aQ = aP + 4
bb:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aQ
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(ed)
	b4 = 1
bc:
	if b4 == 0 {
		ac = Y
		goto a
	}
	aT = aJ
	ab = Y
	aU = n
	goto z
a3:
	aJ = K
	goto a4
a5:
	aT = aJ
	ab = Y
	aU = n
	goto z
a6:
	aq = 1
	goto a7
a8:
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bU = d1 - bT
	N = bU >> 1
	if N < -1 {
		goto D
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if ar&16 == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bV = ar & 2
	if bV != 0 {
		goto bd
	}
	Z = d2
be:
	if N == -1 {
		goto bf
	}
	if N < Z {
		goto bg
	}
	bW = Z
bh:
	at = bW
bi:
	if at <= 1023 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = at
	bX = ar | -32
bk:
	d5 = bX & 65519
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(d5)
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bY = aq + N
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+4)))
	if d7&2 != 0 {
		goto bl
	}
	aN = d6 << 1
bm:
	if aN < bY {
		goto bn
	}
	aO = aN
bo:
	if aO <= 256 {
		goto bp
	}
	bZ = aO
bq:
	m.StepsLeft = b - 1
	au = Fn15611(m, aM, bZ)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = au
	if au == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = au + bU
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = au + (d0 - bT)
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	if ea&2 != 0 {
		goto bs
	}
	b1 = d9
bt:
	b2 = b1 - N
	goto a9
bd:
	Z = 29
	goto be
bf:
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if bV != 0 {
		goto bu
	}
	aa = d3
bv:
	if Z <= 0 {
		aL = aa
		goto E
	}
	as = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if d4 == 0 {
		aL = as
		goto E
	}
	aK = as + 2
	if uint32(aK) < uint32(aa+Z<<1) {
		as = aK
		goto bw
	}
	aL = aK
E:
	at = (aL - aa) >> 1
	goto bi
bu:
	aa = L + 6
	goto bv
bg:
	bW = N
	goto bh
bj:
	bX = ar&31 | at<<5
	goto bk
bl:
	aN = 58
	goto bm
bn:
	aO = bY
	goto bo
bp:
	bZ = 256
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	b4 = 0
	goto bc
bs:
	b1 = 29
	goto bt
ba:
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(c)
	aQ = b3 + 2
	goto bb
aA:
	m.StepsLeft = b
	return K
aB:
	b6 = b5 - aR
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = b6
	ee = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b9 = b6
	ca = ee + aR>>1
	goto aE
aC:
	b8 = 29
	goto aD
}
func Fn16184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, dB, c, dC, cq, dD, n, dE, e, cr, f, cs, ct, dF, dG, dH int32
	var dI, cu, o, dJ, j, cv, cw, S, cx, T, U, V, p, cy, W, X int32
	var Y, cz, Z, aa, ab, q, cA, ac, ad, ae, cB, af, ag, ah, r, cC int32
	var ai, aj, ak, cD, al, am, an, s, cE, ao, ap, aq, cF, ar, as, at int32
	var t, cG, au, av, aw, cH, ax, ay, az, u, cI, aA, aB, aC, cJ, aD int32
	var aE, aF, v, cK, aG, aH, aI, cL, aJ, aK, aL, w, cM, aM, aN, aO int32
	var cN, aP, aQ, aR, x, cO, aS, aT, aU, cP, aV, aW, aX, y, cQ, aY int32
	var aZ, a0, cR, a1, a2, a3, z, cS, a4, a5, a6, cT, a7, a8, a9, A int32
	var cU, ba, bb, bc, cV, bd, be, bf, B, cW, bg, bh, bi, cX, bj, bk int32
	var bl, C, cY, bm, bn, bo, cZ, bp, bq, br, D, c0, bs, bt, bu, c1 int32
	var bv, bw, bx, E, c2, by, bz, bA, c3, bB, bC, bD, F, c4, bE, bF int32
	var d, dK, c5, bG, c6, bH, bI, bJ, G, c7, bK, bL, bM, c8, bN, bO int32
	var bP, H, c9, bQ, bR, bS, da, bT, bU, bV, I, db, bW, bX, bY, dc int32
	var bZ, b0, b1, J, dd, b2, b3, b4, de, b5, b6, b7, K, df, b8, b9 int32
	var ca, dg, cb, cc, cd, L, dh, ce, cf, k, dL, di, N, dj, dk, dM int32
	var cg, dl, ch, O, dm, dN, dO, dn, P, dP, do, dQ, dR, dS, Q, dT int32
	var R, dU, dV, dp, dW, ci, cj, ck, dq, dr, ds, cl, dt, cm, du, dv int32
	var dX, dY, dw, dx, dy, dz, dA, dZ, g, i, h, d0, d1, cn, co, d2 int32
	var cp int32
	_, _ = dF, dH
	l = 0
	dB = m.G0
	c = dB - 304
	m.G0 = c
	dC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l < dC {
		cp = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 0
	m.StepsLeft = b - 1
	cq = Fn15835(m, l0, l1, c+300)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < n {
		goto I
	}
	switch n + 128 {
	case 0:
		goto J
	case 1:
		goto f
	default:
	}
g:
	e = cq
	cr = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + 188
	base.MemoryFill(m, f, int32(0), int32(112))
	cs = c + 76
	base.MemoryFill(m, cs, int32(0), int32(112))
	ct = c + 300
	m.StepsLeft = b - 1
	dF = Fn15837(m, e, l2, f, ct)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	if l3 != 0 {
		goto L
	}
M:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < cu {
		ch = cu
		O = cr
		goto h
	}
	m.StepsLeft = b - 1
	o = Fn15836(m, f, l4, l5, c+300)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	j = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if cv <= j {
		g = e
		i = j
		h = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = cv
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = cw
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if base.B2i32(S == cw)|base.B2i32(S != cx) != 0 {
		W = S
		X = cx
		goto i
	}
	T = l2 + 1
	U = 8506098
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if p == 0 {
		W = p
		X = V
		goto i
	}
	cy = 1
	if p == V {
		T = T + cy
		U = U + cy
		goto N
	}
	W = p
	X = V
i:
	if W-X == 0 {
		goto O
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if base.B2i32(bG == 0)|base.B2i32(bG != c6) != 0 {
		bK = bG
		bL = c6
		goto j
	}
	bH = l2 + 1
	bI = 8507103
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if G == 0 {
		bK = G
		bL = bJ
		goto j
	}
	c7 = 1
	if G == bJ {
		bH = bH + c7
		bI = bI + c7
		goto P
	}
	bK = G
	bL = bJ
j:
	if bK-bL != 0 {
		g = e
		i = j
		h = o
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if base.B2i32(bM == 0)|base.B2i32(bM != c8) != 0 {
		bQ = bM
		bR = c8
		goto k
	}
	bN = l4 + 1
	bO = 8593540
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if H == 0 {
		bQ = H
		bR = bP
		goto k
	}
	c9 = 1
	if H == bP {
		bN = bN + c9
		bO = bO + c9
		goto Q
	}
	bQ = H
	bR = bP
k:
	if bQ-bR == 0 {
		k = 43439056
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	da = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if base.B2i32(bS == 0)|base.B2i32(bS != da) != 0 {
		bW = bS
		bX = da
		goto l
	}
	bT = l4 + 1
	bU = 8415470
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if I == 0 {
		bW = I
		bX = bV
		goto l
	}
	db = 1
	if I == bV {
		bT = bT + db
		bU = bU + db
		goto R
	}
	bW = I
	bX = bV
l:
	if bW-bX == 0 {
		goto S
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(bY == 0)|base.B2i32(bY != dc) != 0 {
		b2 = bY
		b3 = dc
		goto m
	}
	bZ = l4 + 1
	b0 = 8628439
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if J == 0 {
		b2 = J
		b3 = b1
		goto m
	}
	dd = 1
	if J == b1 {
		bZ = bZ + dd
		b0 = b0 + dd
		goto T
	}
	b2 = J
	b3 = b1
m:
	if b2-b3 == 0 {
		goto U
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	de = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(b4 == 0)|base.B2i32(b4 != de) != 0 {
		b8 = b4
		b9 = de
		goto n
	}
	b5 = l4 + 1
	b6 = 8415467
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if K == 0 {
		b8 = K
		b9 = b7
		goto n
	}
	df = 1
	if K == b7 {
		b5 = b5 + df
		b6 = b6 + df
		goto V
	}
	b8 = K
	b9 = b7
n:
	if b8-b9 == 0 {
		goto W
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(ca == 0)|base.B2i32(ca != dg) != 0 {
		ce = ca
		cf = dg
		goto o
	}
	cb = l4 + 1
	cc = 8562126
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if L == 0 {
		ce = L
		cf = cd
		goto o
	}
	dh = 1
	if L == cd {
		cb = cb + dh
		cc = cc + dh
		goto X
	}
	ce = L
	cf = cd
o:
	if ce-cf != 0 {
		di = l4
		goto Y
	}
	k = 43439072
d:
	dL = *(*int32)(unsafe.Add(a, uint32((k-43439056)<<14>>16<<2)+uint32(_consts[47])))
	di = dL
Y:
	N = di
Z:
	dj = 0
	if base.B2i32(N == dj)|base.B2i32(l4 == N) == dj {
		goto aa
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if dl <= 0 {
		g = e
		i = j
		h = o
		goto c
	}
	ch = dl
	O = o
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = ch
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = dm
	m.StepsLeft = b - 1
	dN = Fn15836(m, f, 8625873, c+72, c+300)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < dn {
		goto ab
	}
	P = c + 16
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(P))) = c + 25
	do = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = do
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(do)
	dR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn15565(m, P, dN, dR, c+300)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	Q = c + 8
	*(*int32)(unsafe.Add(a, uint32(Q))) = l1
	if l1 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	dT = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dT
ad:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if R != dU {
		goto ae
	}
	if R != 0 {
		goto af
	}
ag:
	dx = e
	dy = 5
ah:
	*(*int32)(unsafe.Add(a, uint32(l6))) = dy
	dz = dx
	dA = 0
ai:
	m.StepsLeft = b - 1
	Fn15975(m, c+16)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	g = dz
	i = dA
	h = O
c:
	m.StepsLeft = b - 1
	Fn15818(m, cs)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15818(m, f)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	if i != 0 {
		e = g
		cr = h
		goto K
	}
	cn = g
	co = h
aj:
	if cn == 0 {
		cp = co
		goto e
	}
	m.StepsLeft = b - 1
	Fn15818(m, cn)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	cp = co
e:
	m.G0 = c + 304
	m.StepsLeft = b
	return cp
b:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(l6))) = n
	cn = cq
	co = l
	goto aj
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = n
	goto g
J:
	dE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if dE == -127 {
		goto g
	}
	goto f
L:
	m.StepsLeft = b - 1
	dH = Fn15837(m, f, l3, f, ct)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	goto M
O:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(Y == 0)|base.B2i32(Y != cz) != 0 {
		ac = Y
		ad = cz
		goto p
	}
	Z = l4 + 1
	aa = 8854879
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if q == 0 {
		ac = q
		ad = ab
		goto p
	}
	cA = 1
	if q == ab {
		Z = Z + cA
		aa = aa + cA
		goto ak
	}
	ac = q
	ad = ab
p:
	if ac-ad == 0 {
		d = 43438896
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(ae == 0)|base.B2i32(ae != cB) != 0 {
		ai = ae
		aj = cB
		goto q
	}
	af = l4 + 1
	ag = 8816600
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if r == 0 {
		ai = r
		aj = ah
		goto q
	}
	cC = 1
	if r == ah {
		af = af + cC
		ag = ag + cC
		goto al
	}
	ai = r
	aj = ah
q:
	if ai-aj == 0 {
		goto am
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if base.B2i32(ak == 0)|base.B2i32(ak != cD) != 0 {
		ao = ak
		ap = cD
		goto r
	}
	al = l4 + 1
	am = 8838257
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if s == 0 {
		ao = s
		ap = an
		goto r
	}
	cE = 1
	if s == an {
		al = al + cE
		am = am + cE
		goto an
	}
	ao = s
	ap = an
r:
	if ao-ap == 0 {
		goto ao
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(aq == 0)|base.B2i32(aq != cF) != 0 {
		au = aq
		av = cF
		goto s
	}
	ar = l4 + 1
	as = 8885598
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if t == 0 {
		au = t
		av = at
		goto s
	}
	cG = 1
	if t == at {
		ar = ar + cG
		as = as + cG
		goto ap
	}
	au = t
	av = at
s:
	if au-av == 0 {
		goto aq
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(aw == 0)|base.B2i32(aw != cH) != 0 {
		aA = aw
		aB = cH
		goto t
	}
	ax = l4 + 1
	ay = 8813140
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if u == 0 {
		aA = u
		aB = az
		goto t
	}
	cI = 1
	if u == az {
		ax = ax + cI
		ay = ay + cI
		goto ar
	}
	aA = u
	aB = az
t:
	if aA-aB == 0 {
		goto as
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(aC == 0)|base.B2i32(aC != cJ) != 0 {
		aG = aC
		aH = cJ
		goto u
	}
	aD = l4 + 1
	aE = 8814161
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if v == 0 {
		aG = v
		aH = aF
		goto u
	}
	cK = 1
	if v == aF {
		aD = aD + cK
		aE = aE + cK
		goto at
	}
	aG = v
	aH = aF
u:
	if aG-aH == 0 {
		goto au
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(aI == 0)|base.B2i32(aI != cL) != 0 {
		aM = aI
		aN = cL
		goto v
	}
	aJ = l4 + 1
	aK = 8816400
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if w == 0 {
		aM = w
		aN = aL
		goto v
	}
	cM = 1
	if w == aL {
		aJ = aJ + cM
		aK = aK + cM
		goto av
	}
	aM = w
	aN = aL
v:
	if aM-aN == 0 {
		goto aw
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(aO == 0)|base.B2i32(aO != cN) != 0 {
		aS = aO
		aT = cN
		goto w
	}
	aP = l4 + 1
	aQ = 8865381
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if x == 0 {
		aS = x
		aT = aR
		goto w
	}
	cO = 1
	if x == aR {
		aP = aP + cO
		aQ = aQ + cO
		goto ax
	}
	aS = x
	aT = aR
w:
	if aS-aT == 0 {
		goto ay
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if base.B2i32(aU == 0)|base.B2i32(aU != cP) != 0 {
		aY = aU
		aZ = cP
		goto x
	}
	aV = l4 + 1
	aW = 8865197
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if y == 0 {
		aY = y
		aZ = aX
		goto x
	}
	cQ = 1
	if y == aX {
		aV = aV + cQ
		aW = aW + cQ
		goto az
	}
	aY = y
	aZ = aX
x:
	if aY-aZ == 0 {
		goto aA
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(a0 == 0)|base.B2i32(a0 != cR) != 0 {
		a4 = a0
		a5 = cR
		goto y
	}
	a1 = l4 + 1
	a2 = 8816493
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if z == 0 {
		a4 = z
		a5 = a3
		goto y
	}
	cS = 1
	if z == a3 {
		a1 = a1 + cS
		a2 = a2 + cS
		goto aB
	}
	a4 = z
	a5 = a3
y:
	if a4-a5 == 0 {
		goto aC
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if base.B2i32(a6 == 0)|base.B2i32(a6 != cT) != 0 {
		ba = a6
		bb = cT
		goto z
	}
	a7 = l4 + 1
	a8 = 8847212
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if A == 0 {
		ba = A
		bb = a9
		goto z
	}
	cU = 1
	if A == a9 {
		a7 = a7 + cU
		a8 = a8 + cU
		goto aD
	}
	ba = A
	bb = a9
z:
	if ba-bb == 0 {
		goto aE
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if base.B2i32(bc == 0)|base.B2i32(bc != cV) != 0 {
		bg = bc
		bh = cV
		goto A
	}
	bd = l4 + 1
	be = 8860922
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if B == 0 {
		bg = B
		bh = bf
		goto A
	}
	cW = 1
	if B == bf {
		bd = bd + cW
		be = be + cW
		goto aF
	}
	bg = B
	bh = bf
A:
	if bg-bh == 0 {
		goto aG
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if base.B2i32(bi == 0)|base.B2i32(bi != cX) != 0 {
		bm = bi
		bn = cX
		goto B
	}
	bj = l4 + 1
	bk = 8881396
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if C == 0 {
		bm = C
		bn = bl
		goto B
	}
	cY = 1
	if C == bl {
		bj = bj + cY
		bk = bk + cY
		goto aH
	}
	bm = C
	bn = bl
B:
	if bm-bn == 0 {
		goto aI
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if base.B2i32(bo == 0)|base.B2i32(bo != cZ) != 0 {
		bs = bo
		bt = cZ
		goto C
	}
	bp = l4 + 1
	bq = 8881381
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if D == 0 {
		bs = D
		bt = br
		goto C
	}
	c0 = 1
	if D == br {
		bp = bp + c0
		bq = bq + c0
		goto aJ
	}
	bs = D
	bt = br
C:
	if bs-bt == 0 {
		goto aK
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if base.B2i32(bu == 0)|base.B2i32(bu != c1) != 0 {
		by = bu
		bz = c1
		goto D
	}
	bv = l4 + 1
	bw = 8816449
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if E == 0 {
		by = E
		bz = bx
		goto D
	}
	c2 = 1
	if E == bx {
		bv = bv + c2
		bw = bw + c2
		goto aL
	}
	by = E
	bz = bx
D:
	if by-bz == 0 {
		goto aM
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if base.B2i32(bA == 0)|base.B2i32(bA != c3) != 0 {
		bE = bA
		bF = c3
		goto E
	}
	bB = l4 + 1
	bC = 8839030
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if F == 0 {
		bE = F
		bF = bD
		goto E
	}
	c4 = 1
	if F == bD {
		bB = bB + c4
		bC = bC + c4
		goto aN
	}
	bE = F
	bF = bD
E:
	if bE-bF != 0 {
		c5 = l4
		goto aO
	}
	d = 43438956
a:
	dK = *(*int32)(unsafe.Add(a, uint32((d-43438896)<<14>>16<<2)+uint32(_consts[64])))
	c5 = dK
aO:
	N = c5
	goto Z
am:
	d = 43438900
	goto a
ao:
	d = 43438904
	goto a
aq:
	d = 43438908
	goto a
as:
	d = 43438912
	goto a
au:
	d = 43438916
	goto a
aw:
	d = 43438920
	goto a
ay:
	d = 43438924
	goto a
aA:
	d = 43438928
	goto a
aC:
	d = 43438932
	goto a
aE:
	d = 43438936
	goto a
aG:
	d = 43438940
	goto a
aI:
	d = 43438944
	goto a
aK:
	d = 43438948
	goto a
aM:
	d = 43438952
	goto a
S:
	k = 43439060
	goto d
U:
	k = 43439064
	goto d
W:
	k = 43439068
	goto d
aa:
	m.StepsLeft = b - 1
	dk = Fn15836(m, f, N, l5, c+300)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if 0 < cg {
		ch = cg
		O = dk
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = cg
	g = e
	i = j
	h = dk
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(l6))) = dn
	g = e
	i = 0
	h = O
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	goto ad
F:
	m.StepsLeft = b - 1
	dv = Fn15835(m, l0, du, c+300)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	if e != 0 {
		goto aP
	}
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if dw <= 0 {
		dz = dv
		dA = 1
		goto ai
	}
	dx = dv
	dy = dw
	goto ah
ae:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	du = dV
	goto F
af:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(Q)))
	ci = 0
	if R == ci {
		cm = ci
		goto H
	}
	cj = dp
	ck = dW
	dq = R
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if dr == ds {
		goto aR
	}
	cm = dr - ds
H:
	if cm != 0 {
		du = dp
		goto F
	}
	goto ag
aR:
	cl = 1
	dt = dq - cl
	if dt != 0 {
		cj = cj + cl
		ck = ck + cl
		dq = dt
		goto aQ
	}
	cm = ci
	goto H
aP:
	m.StepsLeft = b - 1
	Fn15818(m, e)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	goto G
	goto G
}
func Fn16213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aG, f, aH, aI, aJ, aK, aL, aM, aN, aO, aP, W, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, g, aY, X, aZ, E, a0, a1, a2, Y, a3, a4 int32
	var a5, a6, a7, Z, d, aa, ab, ac, a8, a9, ba, bb, bc, bd, ad, be int32
	var l, ae, F, bf, bg, bh, s, bi, bj, n, bk, bl, o, bm, af, ag int32
	var bn, G, bo, bp, bq, br, bs, t, bt, h, ah, bu, bv, u, bw, v int32
	var bx, by, bz, bA, bB, bC, bD, bE, ai, H, bF, bG, bH, bI, aj, bJ int32
	var bK, c, ak, bL, bM, bN, al, I, w, J, bO, bP, bQ, K, bR, bS int32
	var L, bT, bU, bV, bW, am, bX, bY, bZ, an, ao, k, ap, N, b0, aq int32
	var x, b1, ar, O, b2, as, y, P, at, b3, Q, au, av, aw, R, z int32
	var ax, b4, ay, az, A, aA, aB, aC, b5, aD, aE, b6, b7, b8, b9, ca int32
	var S, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aF, cm, cn, co int32
	var i, j, T, p, B, C, cp, cq, cr, q, r, cs, ct, U, V, cu int32
	var cv, cw, cx, D int32
	_, _, _, _, _, _, _, _ = aV, ba, bJ, bU, b6, b8, ce, cs
	e = 0
	aG = m.G0
	f = aG + -64
	m.G0 = f
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < aH {
		D = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto q
	}
	W = 46121292
	aQ = *(*int32)(unsafe.Add(a, _consts[65]))
	if aQ != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	if aR != 0 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aS == 0 {
		goto r
	}
s:
	aU = *(*int32)(unsafe.Add(a, _consts[65]))
	if aU != 0 {
		goto e
	}
	aV = 46120644
	aW = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = W
	*(*int32)(unsafe.Add(a, _consts[68])) = aW
	*(*int32)(unsafe.Add(a, _consts[65])) = W
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aX == 0 {
		goto t
	}
u:
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	d = 0
	aa = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ab&1 != 0 {
		goto w
	}
	ac = ab & 30
x:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ac)
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	ad = Fn15723(m, bd, f)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ad != 0 {
		c = ad
		ak = aa
		goto h
	}
	if 0 < Z {
		goto y
	}
z:
	if d != 0 {
		h = d
		goto i
	}
	m.StepsLeft = b - 1
	ag = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ag == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	G = Fn15744(m, ag, 10034, 0, 5, l3)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp <= 0 {
		h = G
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	t = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t < bt {
		q = t
		r = t
		goto c
	}
	h = t
i:
	m.StepsLeft = b - 1
	ah = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if ah != 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bv {
		i = h
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = h
	j = e
b:
	T = 0
	if i == T {
		q = T
		r = j
		goto c
	}
	p = i
	B = T
	C = j
f:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	m.StepsLeft = b - 1
	m.T0[cq].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	q = B
	r = C
c:
	m.StepsLeft = b - 1
	cs = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	U = r
	V = q
j:
	if V == 0 {
		D = U
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	D = cw
d:
	m.G0 = f - -64
	m.StepsLeft = b
	return D
a:
	m.StepsLeft = b
	return 0
q:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	D = aO
	goto d
r:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	aT = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(aT)
	goto s
C:
	q = u
	r = 0
	goto c
k:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	i = d
	j = e
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aF
	U = aF
	V = e
	goto j
t:
	m.StepsLeft = b - 1
	g = Fn15493(m, 56)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aZ <= X {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
G:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn15508(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	U = 0
	V = e
	goto j
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = 10157
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 10034
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a2 <= 0 {
		goto J
	}
	goto G
E:
	E = g + 4
	m.StepsLeft = b - 1
	Fn15716(m, E, 10156, 10035, 0, l3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a1 <= 0 {
		goto K
	}
	goto F
H:
	m.StepsLeft = b - 1
	Fn15718(m, Y)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto I
h:
	if ak == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn16208(m, bL, c+4, c, l3)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bN {
		i = d
		j = e
		goto b
	}
	if d == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al <= 0 {
		goto g
	}
	I = al + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = I - 2
	J = 0
	if w < J {
		K = J
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO <= w {
		K = J
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+w<<2)))
	K = bQ
l:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	L = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if L != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn15725(m, bS, L, c, l3)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	am = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am < bX {
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	m.StepsLeft = b - 1
	Fn15758(m, d, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	an = 1
	ao = I - an
	if uint32(an) < uint32(ao) {
		I = ao
		goto L
	}
g:
	if l2 == 0 {
		goto m
	}
	k = c + 4
	ap = 47
	N = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if aq < N {
		goto P
	}
	x = aq >> 5
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if ar&2 != 0 {
		goto R
	}
	O = b1
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = base.I32_extend16_s(ar)
	if as < 0 {
		goto T
	}
	y = as >> 5
U:
	if N < y {
		goto V
	}
	P = y
W:
	at = 0
	b3 = m.G0
	Q = b3 - 16
	m.G0 = Q
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(ap)
	au = y - P
	if x < au {
		goto X
	}
	av = au
Y:
	aw = 0
	if aw <= x {
		goto Z
	}
	R = aw
aa:
	if R <= 0 {
		A = at
		goto n
	}
	z = O + P<<1
	ax = R << 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ap == b4 {
		goto ac
	}
	ay = 2
	az = ax - ay
	if az != 0 {
		z = z + ay
		ax = az
		goto ab
	}
	A = at
n:
	m.G0 = Q + 16
	if A != 0 {
		goto ad
	}
	aA = -1
ae:
	if aA == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	b8 = Fn15613(m, l2, k)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ca&1 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if S != 0 {
		goto ah
	}
o:
	m.StepsLeft = b - 1
	ce = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = d
	j = 0
	goto b
ai:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	m.StepsLeft = b - 1
	bJ = Fn15601(m, o+4, f)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = n
	c = o
	ak = aj
	goto h
w:
	ac = 2
	goto x
y:
	l = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = 0
	if l < F {
		s = F
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bf <= l {
		s = F
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+l<<2)))
	s = bh
p:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	m.StepsLeft = b - 1
	n = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l0, l3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bl <= 0 {
		goto ak
	}
	if n != 0 {
		goto k
	}
	i = d
	j = e
	goto b
al:
	af = l + 1
	if Z != af {
		l = af
		goto aj
	}
	goto z
ak:
	if n == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	o = Fn15493(m, 72)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if o != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto k
B:
	m.StepsLeft = b - 1
	v = Fn15601(m, ah, f)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if by <= 0 {
		goto am
	}
an:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	i = h
	j = e
	goto b
A:
	u = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u < bw {
		q = u
		r = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto C
ao:
	m.StepsLeft = b - 1
	Fn15753(m, h, v, l3)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 0
	H = base.B2i32(bE <= ai)
	if H == ai {
		goto ap
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		d = h
		aa = 1
		goto v
	}
	p = h
	B = H
	C = e
	goto f
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bz&1 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto an
ap:
	p = h
	B = H
	C = e
	goto f
M:
	m.StepsLeft = b - 1
	bU = Fn15601(m, L, K)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto N
O:
	p = d
	B = 0
	C = am
	goto f
m:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+56))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, l0, ch)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	i = d
	j = ck
	goto b
P:
	x = b0
	goto Q
R:
	O = c + 10
	goto S
T:
	y = b2
	goto U
V:
	P = N
	goto W
X:
	av = x
	goto Y
Z:
	R = av
	goto aa
ac:
	A = z
	goto n
ad:
	aA = (A - O) >> 1
	goto ae
af:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aB&1 != 0 {
		goto aq
	}
	aC = aB & 30
ar:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aC)
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if aD < 0 {
		goto as
	}
	aE = aD >> 5
at:
	m.StepsLeft = b - 1
	b6 = Fn15645(m, l2, k, 1, aE-1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ag
aq:
	aC = 2
	goto ar
as:
	aE = b5
	goto at
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn16651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aZ, h, a0, a1, ab, a2, ac, ad, g, a3, D, ae, a4, o, af int32
	var p, E, c, ag, a5, ah, a6, a7, a8, q, a9, F, ai, aj, ba, ak int32
	var al, am, bb, i, r, an, G, H, ao, bc, ap, aq, ar, as, s, e int32
	var at, bd, au, be, bf, bg, t, bh, I, av, aw, J, K, ax, bi, ay int32
	var bj, n, L, N, d, az, bk, aA, bl, bm, bn, u, bo, O, P, aB int32
	var bp, aC, aD, Q, v, w, aE, bq, aF, aG, R, aH, aI, j, S, aJ int32
	var br, T, aK, aL, U, aM, aN, bs, aO, aP, x, V, W, aQ, bt, bu int32
	var aR, k, X, y, z, bv, aS, bw, bx, aT, aU, Y, f, aV, by, aW int32
	var bz, bA, bB, A, bC, Z, aX, l, bD, bE, aY, bF, B int32
	var bG, C, bH float64
	aa = 0
	aZ = m.G0
	h = aZ - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a0 != 6 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 16
	g = ac + ad
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = int32(uint32(a3) >> 1)
	ae = h + 12
	a4 = m.G0
	o = a4 - ad
	m.G0 = o
	if D == 0 {
		goto e
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = af
	if g == af {
		goto j
	}
	p = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = p + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ag = 1
	if uint32(c) <= 55295 {
		goto w
	}
	if uint32(c) <= 65535 {
		goto x
	}
	if 1114111 < uint32(c) {
		q = 4876
		goto f
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[69]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+a7<<1)+uint32(_consts[70]))))
	q = c&31 + a8<<2
f:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[70]))))
	if ag<<(uint(a9)%32)&28672 != 0 {
		F = ag
		goto k
	}
	if 159 < c {
		F = 0
		goto k
	}
	F = base.B2i32(c&-4 == 28) | base.B2i32(c == 133) | base.B2i32(uint32(c-9) < 5)
k:
	if F != 0 {
		p = E
		goto v
	}
	if c == 45 {
		aj = -2147483648
		goto l
	}
	ai = 2147483647
	if c == 43 {
		aj = ai
		goto l
	}
	ak = ai
	al = c
	am = E
y:
	bb = base.I32_rem_u_s(ak, int32(10))
	i = 0
	r = aa
	an = al
	G = am - 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = (an - 48) & 65535
	if 10 <= uint32(H) {
		goto A
	}
	ap = -1
	if base.B2i32(r < 0)|base.B2i32(214748364 < uint32(i)) != 0 {
		goto B
	}
	aq = 214748364
	if base.B2i32(i == aq)&base.B2i32(uint32(bb) < uint32(H)) != 0 {
		J = ap
		K = aq
		goto m
	}
	J = 1
	K = i*10 + H
m:
	ax = G + 2
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	i = K
	r = J
	an = bi
	G = ax
	goto z
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return B
d:
	B = l0
	goto c
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a1 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a2 + 1
	goto d
a:
	m.G0 = o + 16
	switch l {
	case 0:
		goto C
	default:
		B = l1
		goto c
	case 4:
		goto D
	case 5:
		goto E
	}
e:
	l = 0
	goto a
b:
	ay = o + 12
	bj = m.G0
	n = bj + -64
	m.G0 = n
	L = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(L+g))))
	az = 1
	if uint32(d) <= 55295 {
		goto G
	}
	if uint32(d) <= 65535 {
		goto H
	}
	if 1114111 < uint32(d) {
		u = 4876
		goto g
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[69]))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+bm<<1)+uint32(_consts[70]))))
	u = d&31 + bn<<2
g:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[70]))))
	if az<<(uint(bo)%32)&28672 != 0 {
		O = az
		goto n
	}
	if 159 < d {
		O = 0
		goto n
	}
	O = base.B2i32(d&-4 == 28) | base.B2i32(d == 133) | base.B2i32(uint32(d-9) < 5)
n:
	if O != 0 {
		L = N
		goto F
	}
	P = g + N
	aB = P - 2
	switch d - 43 {
	case 0, 2:
		goto I
	default:
	}
	aC = d
	aD = aB
J:
	Q = 0
	v = aC
	w = aD
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((v-48)&65535) <= 9 {
		goto L
	}
	if v&65535 != 46 {
		goto M
	}
	aF = Q
	aG = w
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = aG + 2
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if uint32((aH-48)&65535) < 10 {
		aF = 1
		aG = R
		goto N
	}
	aI = aH
	j = R
	S = aF
O:
	if base.B2i32(S == 0)|base.B2i32(aI&65503 != 69) != 0 {
		x = j
		goto o
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	switch aJ - 43 {
	case 0, 2:
		goto P
	default:
		T = j + 2
		aK = aJ
	}
Q:
	aL = T
	U = T + 2
	aM = j
	aN = aK
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((aN-48)&65535) {
		x = aM
		goto o
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	aO = 2
	aP = aL + aO
	aL = aP
	U = U + aO
	aM = aP
	aN = bs
	goto R
j:
	*(*int32)(unsafe.Add(a, _consts[31])) = 68
	goto b
w:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[70]))))
	q = c&31 + a5<<2
	goto f
x:
	if uint32(c) < 56320 {
		goto S
	}
	ah = 0
T:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ah)+uint32(_consts[70]))))
	q = c&31 + a6<<2
	goto f
S:
	ah = 640
	goto T
l:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	ak = aj
	al = ba
	am = p + 4
	goto y
B:
	J = ap
	K = i
	goto m
U:
	if r != 0 {
		goto V
	}
	ar = g
W:
	as = ar - 2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = as + 2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	at = 1
	if uint32(e) <= 55295 {
		goto Y
	}
	if uint32(e) <= 65535 {
		goto Z
	}
	if 1114111 < uint32(e) {
		t = 4876
		goto h
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[69]))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+bf<<1)+uint32(_consts[70]))))
	t = e&31 + bg<<2
h:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[70]))))
	if at<<(uint(bh)%32)&28672 != 0 {
		I = at
		goto p
	}
	if 159 < e {
		I = 0
		goto p
	}
	I = base.B2i32(e&-4 == 28) | base.B2i32(e == 133) | base.B2i32(uint32(e-9) < 5)
p:
	if I != 0 {
		as = s
		goto X
	}
	if g+D<<1 == s {
		goto aa
	}
	if s != g {
		goto b
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(aw-45) < 2 {
		goto b
	}
	if aw != 0 {
		goto e
	}
	goto b
A:
	if r < 0 {
		goto j
	}
	if c == 45 {
		goto ab
	}
	ao = i
ac:
	bc = *(*int32)(unsafe.Add(a, _consts[31]))
	if bc != 68 {
		goto U
	}
	goto b
ab:
	ao = 0 - i
	goto ac
V:
	ar = G
	goto W
Y:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[70]))))
	t = e&31 + bd<<2
	goto h
Z:
	if uint32(e) < 56320 {
		goto ad
	}
	au = 0
ae:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+au)+uint32(_consts[70]))))
	t = e&31 + be<<2
	goto h
ad:
	au = 640
	goto ae
aa:
	av = 4
	if ae == 0 {
		l = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ao
	l = av
	goto a
G:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[70]))))
	u = d&31 + bk<<2
	goto g
H:
	if uint32(d) < 56320 {
		goto af
	}
	aA = 0
ag:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+aA)+uint32(_consts[70]))))
	u = d&31 + bl<<2
	goto g
af:
	aA = 640
	goto ag
I:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aC = bp
	aD = P
	goto J
L:
	aE = w + 2
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	Q = 1
	v = bq
	w = aE
	goto K
M:
	aI = v
	j = w
	S = Q
	goto O
o:
	if S != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = g
	C = float64(0)
ai:
	m.G0 = n - -64
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(aT == g)&base.F64_eq(C, float64(0)) != 0 {
		goto q
	}
	aU = aT - 2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = aU + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aV = 1
	if uint32(f) <= 55295 {
		goto ak
	}
	if uint32(f) <= 65535 {
		goto al
	}
	if 1114111 < uint32(f) {
		A = 4876
		goto i
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[69]))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+bA<<1)+uint32(_consts[70]))))
	A = f&31 + bB<<2
i:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[70]))))
	if aV<<(uint(bC)%32)&28672 != 0 {
		Z = aV
		goto r
	}
	if 159 < f {
		Z = 0
		goto r
	}
	Z = base.B2i32(f&-4 == 28) | base.B2i32(f == 133) | base.B2i32(uint32(f-9) < 5)
r:
	if Z != 0 {
		aU = Y
		goto aj
	}
	if Y != g+D<<1 {
		goto q
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(C)&9223372036854775807) {
		goto e
	}
	aX = 5
	if h == 0 {
		l = aX
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(h))) = C
	l = aX
	goto a
P:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	T = j + 4
	aK = br
	goto Q
ah:
	V = 1
	W = (x - g - N + 2) >> (uint(V) % 32)
	if uint32(W) < 64 {
		k = n
		X = V
		goto s
	}
	aQ = W + 1
	if 32769 <= uint32(aQ) {
		goto am
	}
	aR = n - (W+16)&-16
	m.G0 = aR
	k = aR
	X = V
s:
	y = k
	z = aB
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(x) {
		goto ao
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aS)
	m.StepsLeft = b - 1
	bG = Fn305(m, k, aS)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto t
	}
	if base.B2i32(k == n)|X == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	C = bG
	goto ai
am:
	m.StepsLeft = b - 1
	bt = Fn5030(m, aQ)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu == 0 {
		k = bt
		X = 0
		goto s
	}
t:
	m.StepsLeft = b
	return 0
ao:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bv)
	y = y + 1
	z = z + 2
	goto an
ap:
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto t
	}
	goto aq
q:
	l = 0
	goto a
ak:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[70]))))
	A = f&31 + by<<2
	goto i
al:
	if uint32(f) < 56320 {
		goto ar
	}
	aW = 0
as:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+aW)+uint32(_consts[70]))))
	A = f&31 + bz<<2
	goto i
ar:
	aW = 640
	goto as
C:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bE == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = bH
	B = l1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	B = l1
	goto c
}
func Fn16698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, V, u, W, X, Y, g, h, v, f, e, c, Z, aa, ab, w int32
	var ac, ad, i, n, ae, o, d, af, ag, x, ah, ai, aj, j, p, ak int32
	var q, y, z, A, B, C, r, l, D, E, F, G, H, I, J, K int32
	var L, al, N, am, an, s, O, P, Q, R, S, ao, T, ap, aq, k int32
	var U int32
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if uint32(l0) <= 55295 {
		goto j
	}
	if uint32(l0) <= 65535 {
		goto k
	}
	if 1114111 < uint32(l0) {
		g = 3596
		goto b
	}
	if 919551 < uint32(l0) {
		g = 13368
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[71]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+X<<1)+uint32(_consts[72]))))
	g = l0&31 + Y<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[72]))))
	if h&8 == 0 {
		goto l
	}
	v = int32(uint32(h)>>3) & 8190
	f = v + 43646098
	e = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[73]))))
	if e&16384 != 0 {
		goto m
	}
	if e&128 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e&127)+uint32(_consts[74]))))
	C = 2
	if e&256 != 0 {
		goto n
	}
	r = f + B<<1
o:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	D = int32(uint32(l) >> 8)
	if l5 != 0 {
		goto p
	}
	E = int32(uint32(l) >> 12)
q:
	F = E & 15
	if F == 0 {
		goto a
	}
	G = 15
	if l5 != 0 {
		goto r
	}
	H = D & G
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + l&G<<1 + int32(uint32(l)>>3)&30 + H<<1 + 2
	m.StepsLeft = b
	return F
f:
	m.StepsLeft = b
	return 0
c:
	if l0 == k {
		goto t
	}
	U = t
u:
	m.StepsLeft = b
	return U ^ k
j:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[72]))))
	g = l0&31 + V<<2
	goto b
k:
	if uint32(l0) < 56320 {
		goto v
	}
	u = 0
w:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+u)+uint32(_consts[72]))))
	g = l0&31 + W<<2
	goto b
v:
	u = 640
	goto w
l:
	if h&3 != 1 {
		k = l0
		goto c
	}
	k = l0 + base.I32_extend16_s(h)>>7
	goto c
a:
	I = 3
	J = 0
	if base.B2i32(e&16 == J)|base.B2i32(h&I != 1) == J {
		goto x
	}
	if e&8 != 0 {
		goto y
	}
	P = 1
z:
	if P == 0 {
		Q = I
		goto g
	}
	if e&4 != 0 {
		Q = 2
		goto g
	}
	m.StepsLeft = b
	return l0 ^ -1
m:
	if base.B2i32(l0 != 105)|base.B2i32(l4 != 2) == 0 {
		goto A
	}
	if base.B2i32(l0 != 775)|base.B2i32(l4 != 3) != 0 {
		goto h
	}
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, -1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	if c < 0 {
		goto a
	}
	if 55296 <= uint32(c) {
		goto B
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[72]))))
	i = c&31 + ad<<2
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[72]))))
	if n&8 != 0 {
		goto C
	}
	o = n & 96
D:
	if o == 32 {
		goto f
	}
	if o != 96 {
		goto a
	}
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto i
	}
	if d < 0 {
		goto h
	}
	if uint32(d) <= 55295 {
		goto F
	}
	if uint32(d) <= 65535 {
		goto G
	}
	if 1114111 < uint32(d) {
		j = 3596
		goto e
	}
	if 919551 < uint32(d) {
		j = 13368
		goto e
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[71]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+ai<<1)+uint32(_consts[72]))))
	j = d&31 + aj<<2
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[72]))))
	if p&8 == 0 {
		goto H
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8190)+uint32(_consts[73]))))
	q = int32(uint32(ak)>>7) & 96
I:
	if q == 96 {
		goto E
	}
	if q == 32 {
		goto f
	}
h:
	if l0 != 1415 {
		goto a
	}
	if l5 != 0 {
		goto J
	}
	y = 43676942
K:
	if l5 != 0 {
		goto L
	}
	z = 43676954
M:
	if l4 == 6 {
		goto N
	}
	A = z
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	m.StepsLeft = b
	return 2
A:
	m.StepsLeft = b
	return 304
i:
	m.StepsLeft = b
	return 0
B:
	if 65536 <= uint32(c) {
		goto P
	}
	if uint32(c) < 56320 {
		goto Q
	}
	w = 0
R:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+w)+uint32(_consts[72]))))
	i = c&31 + ac<<2
	goto d
P:
	if 1114111 < uint32(c) {
		i = 3596
		goto d
	}
	if 919551 < uint32(c) {
		i = 13368
		goto d
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[71]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aa<<1)+uint32(_consts[72]))))
	i = c&31 + ab<<2
	goto d
Q:
	w = 640
	goto R
C:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8190)+uint32(_consts[73]))))
	o = int32(uint32(ae)>>7) & 96
	goto D
F:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[72]))))
	j = d&31 + ag<<2
	goto e
G:
	if uint32(d) < 56320 {
		goto S
	}
	x = 0
T:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+x)+uint32(_consts[72]))))
	j = d&31 + ah<<2
	goto e
S:
	x = 640
	goto T
H:
	q = p & 96
	goto I
J:
	y = 43676936
	goto K
L:
	z = 43676948
	goto M
N:
	A = y
	goto O
n:
	r = f + B<<(uint(C)%32) + C
	goto o
p:
	E = D
	goto q
r:
	H = 0
	goto s
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[74]))))
	L = 0
	if e&256 == L {
		goto U
	}
	N = f + K<<2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	s = am<<16 | an
V:
	if e&1024 != 0 {
		goto W
	}
	O = s
X:
	m.StepsLeft = b
	return l0 + O
U:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f+K<<1))))
	s = al
	goto V
W:
	O = L - s
	goto X
g:
	R = -1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(R<<(uint(Q)%32))^int64(R))&e)+uint32(_consts[74]))))
	if e&256 == 0 {
		goto Y
	}
	T = f + S<<2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	k = ap<<16 | aq
	goto c
y:
	P = l5
	goto z
Y:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+S<<1))))
	k = ao
	goto c
t:
	U = -1
	goto u
}
func Fn17258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, x, y, z, A, l, B, n, C, D, E, F, c, o int32
	var p, G, H, I, J, q, K, L, N, O, r, P, e, Q, R, S int32
	var s, T, U, d, V, t, f, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, g, h, ai, aj, ak, al, am, an, ao, ap, aq, i, ar int32
	var as, at, u, au, av, aw, ax, ay, az, aA, aB, j, aC, aD, aE, aF int32
	_, _, _, _, _, _ = R, Y, ag, ak, as, aA
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != l3 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	m.StepsLeft = b - 1
	l = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = l1 + 1
	if n != l2 {
		c = n
		o = l
		p = 1
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return E
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, l3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = l2 - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == N {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	m.StepsLeft = b - 1
	i = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn17260(m, l0, c, l2, l3, i)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = i - 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if i <= aw {
		j = u
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = 0
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, p, o, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		m.StepsLeft = b
		return aE
	}
a:
	m.StepsLeft = b
	return 0
d:
	c = l1
	o = k
	p = k
	goto b
e:
	P = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	e = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, q, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn17258(m, l0, c, l2, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = e - l3
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+52))
	m.StepsLeft = b - 1
	d = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d < s {
		goto f
	}
	h = s
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = ao + h - 1
	goto c
f:
	t = 0
	f = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+64))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, f+(t-d), d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l0, ac+(d-1))
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = f - d
	if d < t-l3+g {
		f = g
		goto h
	}
	h = g - l3
	goto g
}
func Fn17260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ah, c, ai, aj, ak, al, l, n, o, p, D, q, am, an, h int32
	var ao, ap, aq, ar, as, at, au, E, r, av, aw, ax, ay, F, e, f int32
	var i, s, G, j, d, t, u, H, az, aA, aB, aC, aD, aE, g, aF int32
	var aG, aH, aI, aJ, I, J, K, L, N, O, v, k, w, aK, aL, aM int32
	var aN, aO, P, Q, R, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX, T int32
	var x, y, z, U, V, W, aY, aZ, a0, a1, a2, X, a3, a4, a5, a6 int32
	var Y, a7, a8, a9, ba, bb, bc, Z, bd, aa, ab, ac, A, B, ad, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, ae, af, ag int32
	_, _, _ = aP, a5, bh
	C = 0
	ah = m.G0
	c = ah - 160
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < l4 {
		goto b
	}
	F = l1
	e = l4
	f = C
c:
	i = 1
	s = l3 + i
	G = e - i
	if G <= i {
		goto d
	}
	j = G
e:
	d = F
	t = c + 28
	u = c + 32
	H = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l3)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	m.StepsLeft = b - 1
	g = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d+1, l3, aB)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if g-1 == d {
		goto g
	}
	I = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(I)
	J = 1
	K = H - J
	if K != 0 {
		d = g
		t = t + J
		u = u + 4
		H = K
		goto f
	}
	L = j << 2
	N = c + 32
	*(*int32)(unsafe.Add(a, uint32(L+N))) = g
	O = L - 4
	v = j + 1
	k = O + N
	w = c + O
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v+c+26))))
	if aK == 0 {
		goto j
	}
k:
	P = 4
	Q = 1
	R = v - Q
	if Q < R {
		v = R
		k = k - P
		w = w - P
		goto i
	}
	m.StepsLeft = b - 1
	aP = Fn17258(m, l0, g, l2, s)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	m.StepsLeft = b - 1
	S = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 2 <= e {
		goto l
	}
	ab = S
m:
	if 0 < f {
		goto n
	}
	ag = ab
o:
	m.G0 = c + 160
	m.StepsLeft = b
	return ag
a:
	m.StepsLeft = b
	return 0
b:
	l = l1
	n = l4
	o = c + 128
	p = c - -64
	D = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = base.I32_div_s(n, int32(2))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+32))
	m.StepsLeft = b - 1
	h = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l3, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ar)
	m.StepsLeft = b - 1
	at = Fn17260(m, l0, l, h, l3, q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	E = D + 1
	r = n - q
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+44))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < r {
		l = h
		n = r
		o = o + 2
		p = p + 4
		D = E
		goto p
	}
	F = h
	e = r
	f = E
	goto c
d:
	j = i
	goto e
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = base.B2i32(aI == s)
	goto h
j:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(k+4)))
	m.StepsLeft = b - 1
	aN = Fn17258(m, l0, aL, aM, s)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	goto k
l:
	T = e<<2 - 8
	x = e - 1
	y = c + T
	z = c + 32 + T
	U = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	W = int32(*(*int8)(unsafe.Add(a, uint32(x+c+27))))
	if W != 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	X = U - a2
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l0, X, W)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Y = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l0, V, l3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+60))
	m.StepsLeft = b - 1
	Z = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aa = x - 1
	if 0 < aa {
		x = aa
		y = y - Y
		z = z - Y
		U = Z
		goto q
	}
	ab = Z
	goto m
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.StepsLeft = b - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, V)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	X = a0
	goto s
n:
	ac = 1
	A = f<<2 + c + 60
	B = f<<(uint(ac)%32) + c + 126
	ad = f + ac
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, be)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+60))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, l0, bj)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ae = 1
	af = ad - ae
	if uint32(ae) < uint32(af) {
		A = A - 4
		B = B - 2
		ad = af
		goto t
	}
	ag = bm
	goto o
}
func Fn17430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ai, d, aj, I, o, J, ak, t, al, am, p, K, u, L, v int32
	var an, h, w, N, q, O, ao, P, Q, R, e, f, g, S, r, s int32
	var T, U, x, ap, aq, ar, as, y, z, A, V, at, B, au, av, aw int32
	var ax, ay, az, W, aA, C, X, Y, j, aB, aC, D, aD, aE, aF, aG int32
	var aH, aI, E, aJ, c, Z, k, aa, l, aK, ab, i, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ac, ad int32
	var F, ae, af, a3, ag, a4, a5, G, ah, a6, a7, a8 int32
	var n int64
	_, _, _, _ = ay, aQ, aW, aY
	H = 0
	ai = m.G0
	d = ai - 528
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l7)))
	if H < aj {
		goto d
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+436)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+420)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = d + 440
	o = d + 472
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 481
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = J
	ak = *(*int32)(unsafe.Add(a, uint32(d)+472))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(J)
	m.StepsLeft = b - 1
	t = Fn17307(m, l1, d+420, l7)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(l6)+16)) = p
	K = p * 704
	u = p * 11
	if 67108863 < uint32(u) {
		goto f
	}
	L = K | 4
g:
	m.StepsLeft = b - 1
	v = Fn15493(m, L)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if v == 0 {
		r = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	h = v + 4
	if p == 0 {
		r = h
		goto b
	}
	w = K + -64
	N = 448
	if w&N != N {
		goto h
	}
	R = h
i:
	if uint32(w) < 448 {
		r = h
		goto b
	}
	e = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(e+452))) = uint16(f)
	g = 11519572
	*(*int32)(unsafe.Add(a, uint32(e+448))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+388))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+384))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+324))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+320))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+260))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+256))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+196))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+192))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+132))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e+128))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+68))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = g
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	S = e + 512
	if S != h+u<<6 {
		e = S
		goto j
	}
	r = h
b:
	s = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	if s != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l6)+20)) = r
	as = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if 0 < as {
		goto m
	}
n:
	C = 2
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X != 0 {
		goto o
	}
	Y = C
p:
	m.StepsLeft = b - 1
	j = Fn17394(m, l0, C, Y, l7)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l7)))
	if aC <= 0 {
		goto q
	}
	if j == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l6)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = l4
	E = d + 8
	aJ = m.G0
	c = aJ - 400
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	Z = 16
	k = c + Z
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(Z)
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(k))) = 43712032
	l = c + 28
	aK = 16
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(aK)
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l))) = 43712032
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -2
	aL = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = n
	aM = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 12884901888
	m.StepsLeft = b - 1
	aN = Fn15940(m, c+184)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17462(m, E, c, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn15938(m, aN)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17349(m, c+160)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17349(m, c+148)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17247(m, c+136)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17240(m, c+112)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn17004(m, l)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn17004(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.G0 = c + 400
	m.StepsLeft = b - 1
	Fn17468(m, l6+24, E)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17469(m, E)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn15975(m, o)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if 0 < ac {
		goto s
	}
t:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+436)))
	if a6 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+428))
	m.StepsLeft = b - 1
	Fn15495(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	m.G0 = d + 528
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 16
	goto r
f:
	L = -1
	goto g
h:
	q = h
	O = 0 - (int32(uint32(w)>>6)+1)&7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(q+4))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q))) = 11519572
	P = q - -64
	Q = O + 1
	if Q != 0 {
		q = P
		O = Q
		goto u
	}
	R = P
	goto i
k:
	T = s - 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn15508(m, T)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
v:
	x = U<<6 + s + -64
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ap = Fn15607(m, x)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if s != ap {
		x = x + -64
		goto x
	}
	goto w
m:
	y = 0
	z = y
	A = y
	V = y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	B = d + 8
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au+A)))
	m.StepsLeft = b - 1
	Fn17311(m, B, av, l7)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17416(m, l0, B, l2, l3, z+at, l7)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn17004(m, B)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	W = V + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if W < aA {
		z = z + 704
		A = A + 4
		V = W
		goto y
	}
	goto n
o:
	Y = base.B2i32(X != C)
	goto p
q:
	D = *(*int32)(unsafe.Add(a, uint32(l6)+432))
	if D != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l6)+432)) = j
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto c
z:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto A
s:
	ad = 0
	F = ad
	ae = ac
	af = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+428))
	ag = *(*int32)(unsafe.Add(a, uint32(a3+F)))
	if ag != 0 {
		goto C
	}
	G = ae
D:
	ah = af + 1
	if ah < G {
		F = F + 4
		ae = G
		af = ah
		goto B
	}
	goto t
C:
	m.StepsLeft = b - 1
	Fn15508(m, ag)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+424))
	G = a5
	goto D
}
func Fn17466(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, x, s, U, V, W, C, X, Y, D, E, Z, aa, F, ab, ac int32
	var G, ad, ae, H, af, ag, ah, I, ai, aj, ak, o, J, al, am, an int32
	var h, y, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var k, aC, aD, f, aE, t, aF, K, g, d, e, i, c, L, aG, u int32
	var r, l, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z, aS, v int32
	var p, q, aT, aU, aV, aW, aX, aY, aZ, a0, a1, N, a2, O, a3, a4 int32
	var P, a5, n, a6, a7, Q, a8, a9, ba, bb, bc, bd, A, be, bf, bg int32
	var bh, w, j, B, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, R int32
	var bw, bx, by, bz, S int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = V, X, Z, ab, ad, af, ai, ar, at, av, ax, az, aI, aK, aM, aO
	_, _, _, _, _, _, _, _, _ = aT, aV, aX, aZ, bl, bn, bp, br, bt
	T = m.G0
	x = 16
	s = T - x
	m.G0 = s
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bw
	m.StepsLeft = b - 1
	V = Fn16995(m, l0+x, l1+x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 28
	m.StepsLeft = b - 1
	X = Fn16995(m, l0+C, l1+C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = 40
	base.MemoryCopy(m, l0+D, l1+D, int32(69))
	E = 112
	m.StepsLeft = b - 1
	Z = Fn17236(m, l0+E, l1+E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = by
	F = 136
	m.StepsLeft = b - 1
	ab = Fn17243(m, l0+F, l1+F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = 148
	m.StepsLeft = b - 1
	ad = Fn17345(m, l0+G, l1+G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = 160
	m.StepsLeft = b - 1
	af = Fn17345(m, l0+H, l1+H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ah
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = bz
	I = 184
	m.StepsLeft = b - 1
	ai = Fn15943(m, l0+I, l1+I)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ak = m.G0
	o = ak - 16
	m.G0 = o
	J = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if J != 0 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if h != 0 {
		goto i
	}
j:
	k = s + 12
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aC|aD != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = 0
l:
	R = 16
	m.G0 = o + R
	m.G0 = s + R
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	al = Fn17467(m, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(h)+2388))
	if y != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	ar = Fn17833(m, h+268)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43741260
	m.StepsLeft = b - 1
	at = Fn15607(m, h+200)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn15607(m, h+136)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn15607(m, h+72)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn15607(m, h+8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
m:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
k:
	m.StepsLeft = b - 1
	f = Fn15493(m, 2392)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	K = 0
	base.MemoryFill(m, f, K, int32(2392))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+266)) = uint8(g)
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+204)) = uint16(d)
	e = 11519572
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+140)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+76)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = e
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	i = 43741260
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	c = f + 268
	*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1988)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1924)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1860)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+1788)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1724)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1660)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1596)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+1260)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1196)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1132)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+1068)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+732)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+668)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+404)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1984)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1856)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1852)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1784)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1720)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1656)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1588)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1324)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 43741404
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2388)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if L < aG {
		w = K
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if u != 0 {
		goto p
	}
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if a5 != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	w = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+404)) = w
	j = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if j != 0 {
		goto t
	}
u:
	goto l
o:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if t < aF {
		w = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	w = t
	goto b
p:
	r = f + 4
	if u == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn15498(m, u, 43717008, 43741308, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	z = Fn15498(m, u, 43717008, 43741452, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	v = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = r + v
	q = v + z
	m.StepsLeft = b - 1
	aT = Fn15613(m, p+272, q+8)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn15613(m, p+336, q+72)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn15613(m, p+400, q+136)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn15613(m, p+464, q+200)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+266))))
	*(*uint8)(unsafe.Add(a, uint32(p+530))) = uint8(a1)
	N = 264
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(q+N))))
	*(*uint16)(unsafe.Add(a, uint32(p+528))) = uint16(a2)
	O = v + N
	if O != 2112 {
		v = O
		goto w
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2116)))
	*(*uint8)(unsafe.Add(a, uint32(r)+2380)) = uint8(a3)
e:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2384)))
	if a4 != 0 {
		goto x
	}
	P = 264
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = r + P
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto e
v:
	m.StepsLeft = b - 1
	aI = Fn15613(m, f+8, l+4)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn15613(m, f+72, l+68)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn15613(m, f+136, l+132)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn15613(m, f+200, l+196)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+262)))
	*(*uint8)(unsafe.Add(a, uint32(r)+262)) = uint8(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+260)))
	*(*uint16)(unsafe.Add(a, uint32(r)+260)) = uint16(aR)
	goto e
x:
	P = 0
	goto y
r:
	m.StepsLeft = b - 1
	n = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < bd {
		goto c
	}
A:
	A = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if A != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+2388)) = n
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
c:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bh
	goto s
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 43715968
	m.StepsLeft = b - 1
	Q = Fn17158(m, n, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a9 <= 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
t:
	B = *(*int32)(unsafe.Add(a, uint32(j)+2388))
	if B != 0 {
		goto D
	}
f:
	m.StepsLeft = b - 1
	bl = Fn17833(m, j+268)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43741260
	m.StepsLeft = b - 1
	bn = Fn15607(m, j+200)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn15607(m, j+136)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn15607(m, j+72)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn15607(m, j+8)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, j)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto u
D:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn18541(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Y, c, Z, y, aa, j, ab, ac, z, A, ad, k, l, ae, af int32
	var ag, B, C, ah, n, o, D, ai, aj, E, ak, al, p, F, am, an int32
	var ao, ap, G, H, I, J, K, aq, ar, as, g, q, L, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, r, aE, N, aF, aG, O, aH, aI int32
	var aJ, aK, aL, aM, s, aN, h, aO, aP, t, u, P, aQ, e, aR, aS int32
	var aT, aU, i, aV, aW, aX, aY, aZ, a0, a1, a2, v, d, a3, f, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, Q, bh, bi, bj int32
	var bk, bl, w, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, R, bC, bD, bE, bF, bG, S, T, U, V, W, X, bH int32
	var bI, bJ, bK, bL, bM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aH, aK, aO, aV, aX, aZ, a1, a5, a7, be, bh, bj, br, bt, bv
	_, _, _ = bx, bz, bE
	x = 0
	Y = m.G0
	c = Y - 4832
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 4 {
		goto f
	}
	j = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto g
	}
	z = 1
	m.StepsLeft = b - 1
	A = Fn708(m, j, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if A == 0 {
		S = j
		T = z
		goto c
	}
	k = A
h:
	l = l0 - -64
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af == 6 {
		goto i
	}
	B = 2
	m.StepsLeft = b - 1
	C = Fn708(m, l, B)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if C == 0 {
		S = l
		T = B
		goto c
	}
	n = C
j:
	o = l0 + 80
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 4 {
		goto k
	}
	E = 3
	m.StepsLeft = b - 1
	ak = Fn715(m, o, c+4828, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		G = o
		H = E
		goto l
	}
m:
	p = l0 + 96
	F = 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if am == F {
		goto n
	}
	m.StepsLeft = b - 1
	ao = Fn715(m, p, c+4824, 4)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto d
	}
	G = p
	H = F
l:
	I = G
	J = H
	K = 9
o:
	U = K
	V = I
	W = J
	X = 0
p:
	m.StepsLeft = b - 1
	Fn691(m, U, W, 0, X, V)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
b:
	m.G0 = c + 4832
	m.StepsLeft = b
	return
c:
	U = 9
	V = S
	W = T
	X = 4
	goto p
d:
	m.StepsLeft = b - 1
	Fn16610(m, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D == 0 {
		goto q
	}
	if 157 <= uint32(D) {
		goto r
	}
	g = n + 16
s:
	q = 0
	m.StepsLeft = b - 1
	L = Fn15942(m, c+3320, g, q, q, q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn15959(m, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	m.StepsLeft = b - 1
	ax = Fn15938(m, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if aw == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if 4 <= uint32(aA) {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if 4 <= uint32(aC) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = 0
	r = c + 4756
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 11519572
	N = k + 16
	if N != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn18533(m, c+4352, r, c+4820)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if 0 < O {
		goto y
	}
	m.StepsLeft = b - 1
	s = Fn15493(m, 1032)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if s != 0 {
		goto z
	}
e:
	bB = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	R = Fn18539(m, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R-8))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
A:
	m.StepsLeft = b - 1
	Fn18543(m, c+4352)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn15607(m, r)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
f:
	y = 4
	m.StepsLeft = b - 1
	Fn690(m, y, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		I = x
		J = x
		K = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	k = ac
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	n = ag
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = aj
	goto m
n:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = an
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 156
	m.StepsLeft = b - 1
	Fn698(m, 2, 8481865, c+16)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	ar = Fn20273(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = ar
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn698(m, 2, 8744024, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8858830, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn698(m, 4, 8878668, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn17676(m, r, N, ae)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto x
y:
	aH = 46127352
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	aJ = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aJ)
	aK = 46127348
	aL = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	m.StepsLeft = b - 1
	Fn16616(m, O, 8569257)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = aL
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aI)
	goto A
z:
	h = c + 224
	m.StepsLeft = b - 1
	aO = Fn18537(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	t = c + 1256
	u = 0
	m.StepsLeft = b - 1
	P = Fn15942(m, c+20, g, u, u, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn18537(m, t)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+1024)) = 0
	m.StepsLeft = b - 1
	Fn17465(m, e+8, c+232)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17465(m, e+408, c+632)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+816))
	*(*int32)(unsafe.Add(a, uint32(e)+816)) = aU
	bI = *(*int64)(unsafe.Add(a, uint32(h)+808))
	*(*int64)(unsafe.Add(a, uint32(e)+808)) = bI
	i = e + 820
	m.StepsLeft = b - 1
	aV = Fn15945(m, i, c+1044)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn15934(m, i, P)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn15934(m, e+192, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn15934(m, e+592, i)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	v = c + 2288
	m.StepsLeft = b - 1
	d = Fn18536(m, v, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = d + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bJ
	m.StepsLeft = b - 1
	a5 = Fn16996(m, d+24, c+4368)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn16996(m, d+36, c+4380)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.MemoryCopy(m, d+48, c+4392, int32(69))
	m.StepsLeft = b - 1
	Fn17238(m, d+120, c+4464)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(f)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = bL
	m.StepsLeft = b - 1
	Fn17244(m, d+144, c+4488)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17346(m, d+156, c+4500)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17346(m, d+168, c+4512)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = bd
	bM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(f)+172)) = bM
	m.StepsLeft = b - 1
	be = Fn15934(m, d+192, c+4536)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+808)) = uint8(bg)
	Q = d + 820
	m.StepsLeft = b - 1
	bh = Fn15934(m, d+192, Q)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn15934(m, d+592, Q)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	w = c + 3320
	m.StepsLeft = b - 1
	bm = Fn18536(m, w, v)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+812)) = bl
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	m.StepsLeft = b - 1
	bp = Fn18536(m, s, w)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+816)) = bo
	m.StepsLeft = b - 1
	br = Fn18538(m, w)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn18538(m, v)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bv = Fn18538(m, t)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bx = Fn15938(m, P)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn18542(m, h)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn19626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ap, c, aq, ar, as, at, A, N, au, t, B, u, O, av, P int32
	var Q, aw, f, g, C, ax, ay, k, R, az, S, v, T, aA, U, V int32
	var aB, aC, w, aD, aE, h, i, r, D, E, W, X, Y, aF, Z, aa int32
	var j, l, n, o, p, aG, ab, aH, ac, aI, ad, aJ, aK, aL, aM, aN int32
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
	Fn16610(m, d)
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
	Fn4515(m, 8192, 8785069, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4524(m, 8469738, 0)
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
		j = D
		l = k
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
		j = D
		l = k
		n = r
		o = h
		p = i
		goto c
	}
	aa = Z
B:
	j = aa + 16
	l = k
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
	ad = Fn19569(m, p, o, 0, 1)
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
	x = Fn15493(m, 648)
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
	Fn16616(m, ag, 8705765)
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
	N = *(*int32)(unsafe.Add(a, _consts[89]))
	au = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if uint32(au) < uint32(A) {
		Q = -1
		goto M
	}
	t = N + 48
	B = A
	u = c + 272
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto O
	}
	Q = 0
M:
	if Q != -1 {
		goto p
	}
	goto o
O:
	bz = *(*int64)(unsafe.Add(a, uint32(t)))
	O = 8
	av = *(*int32)(unsafe.Add(a, uint32(t+O)))
	*(*int32)(unsafe.Add(a, uint32(u+O))) = av
	*(*int64)(unsafe.Add(a, uint32(u))) = bz
	P = 16
	t = t + P
	B = B - 1
	u = u + P
	goto N
f:
	m.StepsLeft = b - 1
	Fn691(m, J, I, 0, H, K)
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
	aD = Fn728(m, f, 8615463, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	j = 0
	l = g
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
	Fn4524(m, 8970275, 0)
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
	Fn690(m, R, 6)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = 0
	H = S
	I = S
	J = 1
	K = R
	goto f
x:
	j = 0
	l = k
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
	V = Fn708(m, v, U)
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
	I = U
	J = 9
	K = v
	goto f
y:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	h = aA
	i = d
	goto e
A:
	if W == 1 {
		j = D
		l = k
		n = r
		o = h
		p = i
		goto c
	}
	X = 2
	m.StepsLeft = b - 1
	Y = Fn708(m, E, X)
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
	I = X
	J = 9
	K = E
	goto f
C:
	ac = 0
	m.StepsLeft = b - 1
	Fn4521(m, ac, 8754938, ac)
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
	bs = Fn19627(m, q, br)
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
P:
	m.StepsLeft = b - 1
	aj = Fn15493(m, 648)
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
	bp = Fn19260(m, aj, bj, bk, bl, bm, bn, bo, c+236)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	q = bp
	goto d
Q:
	m.StepsLeft = b - 1
	ai = Fn15493(m, 648)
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
	bg = Fn19259(m, ai, bb, bc, bd, be, bf, c+236)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	q = bg
	goto d
R:
	m.StepsLeft = b - 1
	ah = Fn15493(m, 648)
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
	a8 = Fn19258(m, ah, a5, a6, a7, c+236)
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
		goto R
	default:
		goto P
	case 2:
		goto Q
	}
E:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if aK == 0 {
		goto S
	}
T:
	if l2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4698(m, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
S:
	aL = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	aM = Fn524(m, aL, 8768484, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto T
F:
	m.StepsLeft = b - 1
	aP = Fn20273(m)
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
	Fn15957(m, F, ae)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = c + 236
	m.StepsLeft = b - 1
	e = Fn19182(m, x, ad, F, G)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 43781856
	aV = m.G0
	af = 16
	s = aV - af
	m.G0 = s
	m.StepsLeft = b - 1
	aW = Fn23514(m, s)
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
		goto U
	}
m:
	m.StepsLeft = b - 1
	a1 = Fn15938(m, F)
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
U:
	an = float64(1.838821689216e+17)
	if base.F64_gt(z, an) != 0 {
		goto V
	}
	ao = float64(-1.84303902528e+17)
	if base.F64_lt(z, ao) != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	a0 = Fn15569(m, z)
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
V:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if aY != 0 {
		L = an
		goto i
	}
	goto h
W:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if aZ != 0 {
		L = ao
		goto i
	}
	goto h
K:
	m.StepsLeft = b - 1
	Fn4698(m, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto L
}
func Fn19889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, c, R, by, bz, s, o, bA, bB, e, bC, S, bD, E, at, au int32
	var bE, av, aw, T, U, V, ax, g, ay, d, h, bF, bG, f, bH, W int32
	var az, bI, aA, aB, aC, bJ, X, Y, bK, Z, p, aD, w, aE, F, t int32
	var G, bL, bM, q, bN, aa, bO, ab, aF, aG, aH, bP, aI, aJ, ac, aK int32
	var aL, bQ, aM, aN, u, aO, bR, ad, ae, bS, af, aP, i, aQ, aR, aS int32
	var r, aT, aU, ag, aV, j, aW, aX, bT, bU, aY, bV, ah, aZ, bW, ai int32
	var bX, aj, a0, a1, bY, ak, al, bZ, a2, b0, b1, b2, b3, b4, a3, a4 int32
	var a5, b5, x, y, a6, a7, a8, a9, b6, ba, z, bb, bc, bd, H, A int32
	var be, b7, bf, I, b8, am, an, ao, b9, J, bg, ap, ca, aq, K, ar int32
	var bh, bi, bj, L, cb, bk, cc, cd, ce, cf, bl, bm, cg, ch, ci, as int32
	var bn, cj, bo, ck, cl, cm, cn, co, cp, bp, bq, br, B, C, cq, cr int32
	var cs, ct, cu, bs, bt, k, l, n, bu, N, v, D, O, P, Q, cv int32
	var cw, bv, bw, cx, cy, cz, cA, cB, cC, cD int32
	_, _, _, _, _, _, _ = b2, cc, ck, cs, cy, cA, cC
	bx = m.G0
	c = bx - 208
	m.G0 = c
	m.StepsLeft = b - 1
	R = Fn16822(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if R == 0 {
		goto o
	}
	s = R + 1
	m.StepsLeft = b - 1
	o = Fn15493(m, s)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 43800764
	e = c + 144
	bC = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	S = *(*int32)(unsafe.Add(a, uint32(c+140)))
	if S == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn15534(m, S)
	a = m.M
	b = m.StepsLeft
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if E <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	au = at | -32
s:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E + 1
t:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(av)
	aw = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aw
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if U <= T {
		goto u
	}
	V = c + 18
	ax = T
	g = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	d = ax
	h = -1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+40))
	m.StepsLeft = b - 1
	f = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if ay == 0 {
		goto x
	}
	ai = 0
	if f < ai {
		aj = ai
		goto g
	}
	if uint32(f) <= 255 {
		goto y
	}
	if 27 < uint32(f-8206) {
		aj = ai
		goto g
	}
	aj = base.B2i32(uint32(f-8232) < 4294967272)
g:
	a0 = aj
z:
	if a0 != 0 {
		goto A
	}
	if f == 125 {
		goto B
	}
	m.StepsLeft = b - 1
	cq = Fn16092(m, l0+76, f)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto C
	}
	k = 0
	l = h
	n = d - 1
b:
	if uint32(f) < 65536 {
		goto D
	}
	bu = 2
E:
	N = k
	v = n + bu
	D = l
e:
	if v < g {
		ay = N
		d = v
		h = D
		goto w
	}
	O = v
	P = D
	Q = g
h:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cw + (Q - cv)
	if 0 <= P {
		goto F
	}
	bv = O
G:
	if l3 != 0 {
		goto H
	}
	bw = O
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bw
	m.StepsLeft = b - 1
	Fn15495(m, o)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cy = Fn15607(m, c+12)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cA = Fn15607(m, c+76)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cC = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
i:
	m.G0 = c + 208
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bz
	goto i
p:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bB
	goto i
q:
	bD = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bD)
	goto t
r:
	au = at&31 | E<<5
	goto s
u:
	O = T
	P = -1
	Q = U
	goto h
x:
	W = 0
	if f != 92 {
		k = W
		l = h
		n = d
		goto b
	}
	az = 0
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if aA < az {
		goto J
	}
	aB = aA >> 5
K:
	if aB == 0 {
		j = d
		goto f
	}
	aC = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if X < aC {
		goto L
	}
	Y = X >> 5
M:
	if uint32(Y) <= uint32(aC) {
		w = 65535
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if X&2 != 0 {
		goto N
	}
	Z = bK
O:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(Z+0))))
	if p&63488 != 55296 {
		w = p
		goto d
	}
	if p&1024 == 0 {
		goto P
	}
	w = p
d:
	aE = w
Q:
	if g <= d {
		goto j
	}
	F = az
	t = d
	G = aE
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+40))
	m.StepsLeft = b - 1
	q = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, l1, t)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if G == 126 {
		goto S
	}
	if G != q {
		goto j
	}
	if uint32(G) < 65536 {
		goto T
	}
	ac = 2
U:
	aK = ac + t
	aL = F + ac
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if aM < 0 {
		goto V
	}
	aN = aM >> 5
W:
	if aL == aN {
		j = aK
		goto f
	}
	u = aL
	aO = aK
X:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ad < 0 {
		goto Y
	}
	ae = ad >> 5
Z:
	if uint32(ae) <= uint32(u) {
		r = 65535
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad&2 != 0 {
		goto aa
	}
	af = bS
ab:
	aP = af + u<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if i&63488 != 55296 {
		r = i
		goto c
	}
	if i&1024 == 0 {
		goto ac
	}
	if u <= 0 {
		r = i
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aP-2))))
	if aS&64512 != 55296 {
		r = i
		goto c
	}
	r = i + aS<<10 - 56613888
c:
	aT = r
ad:
	aU = u
	ag = aO
	aV = aT
ae:
	if ag < g {
		F = aU
		t = ag
		G = aV
		goto R
	}
j:
	j = -1
f:
	if j < 0 {
		goto af
	}
	if g <= j {
		goto ag
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if aW&1 != 0 {
		goto ah
	}
	aY = 1
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = base.I32_extend16_s(aW)
	if ah < 0 {
		goto ai
	}
	aZ = ah >> 5
aj:
	if aZ == 0 {
		goto ak
	}
	bW = ah & 30
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bW)
	N = aY
	v = j
	D = d
	goto e
J:
	aB = bI
	goto K
L:
	Y = bJ
	goto M
N:
	Z = c + 150
	goto O
P:
	if 1 == Y {
		w = p
		goto d
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Z+2))))
	if aD&64512 != 56320 {
		w = p
		goto d
	}
	aE = p<<10 + aD - 56613888
	goto Q
S:
	aa = 0
	if q < aa {
		ab = aa
		goto k
	}
	if uint32(q) <= 255 {
		goto al
	}
	if 27 < uint32(q-8206) {
		ab = aa
		goto k
	}
	ab = base.B2i32(uint32(q-8232) < 4294967272)
k:
	aF = ab
am:
	if aF != 0 {
		goto an
	}
	aH = F + 1
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if aI < 0 {
		goto ao
	}
	aJ = aI >> 5
ap:
	if aH != aJ {
		u = aH
		aO = t
		goto X
	}
	j = t
	goto f
al:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[91]))))
	aF = int32(uint32(bO)>>2) & 1
	goto am
an:
	if uint32(q) < 65536 {
		goto aq
	}
	aG = 2
ar:
	aU = F
	ag = aG + t
	aV = 126
	goto ae
aq:
	aG = 1
	goto ar
ao:
	aJ = bP
	goto ap
T:
	ac = 1
	goto U
V:
	aN = bQ
	goto W
Y:
	ae = bR
	goto Z
aa:
	af = c + 150
	goto ab
ac:
	aQ = u + 1
	if aQ == ae {
		r = i
		goto c
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(af+aQ<<1))))
	if aR&64512 != 56320 {
		r = i
		goto c
	}
	aT = i<<10 + aR - 56613888
	goto ad
af:
	k = W
	l = d
	n = d
	goto b
ag:
	k = W
	l = d
	n = d
	goto b
ah:
	aX = c + 12
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if bT&1 != 0 {
		goto as
	}
at:
	N = 1
	v = j
	D = d
	goto e
as:
	bU = 2
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(bU)
	goto at
ai:
	aZ = bV
	goto aj
ak:
	N = aY
	v = j
	D = d
	goto e
y:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))))
	a0 = int32(uint32(bX)>>2) & 1
	goto z
A:
	a1 = 1
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if ak < 0 {
		goto au
	}
	al = ak >> 5
av:
	if al <= 0 {
		k = a1
		l = h
		n = d
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak&2 != 0 {
		goto aw
	}
	a2 = bZ
ax:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1+a2-2))))
	if b0 == 32 {
		k = a1
		l = h
		n = d
		goto b
	}
	b1 = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(b1)
	m.StepsLeft = b - 1
	b2 = Fn15588(m, c+12, c+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if a3 < 0 {
		goto ay
	}
	a4 = a3 >> 5
az:
	k = base.B2i32(a4 <= s)
	l = h
	n = d
	goto b
au:
	al = bY
	goto av
aw:
	a2 = V
	goto ax
ay:
	a4 = b4
	goto az
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if x < 0 {
		goto aA
	}
	y = x >> 5
aB:
	if y <= 0 {
		goto aC
	}
	a6 = 1
	a7 = y - a6
	a8 = x & 2
	if a8 != 0 {
		goto aD
	}
	a9 = a5
aE:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(a6)%32)+a9))))
	if b6 == 32 {
		goto aF
	}
	ba = y
aG:
	z = ba
	bb = a8
aH:
	if bb != 0 {
		goto aI
	}
	bc = a5
aJ:
	if x&17 != 0 {
		goto aK
	}
	bd = bc
aL:
	H = bd
	A = z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A < 0 {
		goto aN
	}
	if A == 0 {
		goto aO
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	bf = A - 1
	I = b7
aP:
	if uint32(I) <= 127 {
		goto aQ
	}
aR:
	am = 0
l:
	if am == 0 {
		goto aS
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(an)
	ao = c + 12
	b9 = m.G0
	J = b9 - 16
	m.G0 = J
	if s != 0 {
		goto aT
	}
	bg = 1
aU:
	ap = 0
	if base.B2i32(bg == ap)|base.B2i32(s < ap) == ap {
		goto aV
	}
aW:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	cd = Fn16818(m, 2, o, c+8)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cf {
		goto aX
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if bl&1 != 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+84))
	as = base.I32_extend16_s(bl)
	if as < 0 {
		goto aZ
	}
	bn = as >> 5
a0:
	if bn == 0 {
		goto m
	}
	cj = as & 30
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(cj)
m:
	bo = c + 76
	m.StepsLeft = b - 1
	ck = Fn15618(m, bo, cd)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32, int32, int32, int32))(m, l1, h, d+1, bo)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(c)+80)))
	if bp < 0 {
		goto a1
	}
	bq = bp >> 5
a2:
	br = bq + h
	B = br
	C = br + (g + (d ^ -1))
n:
	if B < C {
		ax = B
		g = C
		goto v
	}
	O = B
	P = -1
	Q = C
	goto h
aA:
	y = b5
	goto aB
aC:
	z = y
	bb = x & 2
	goto aH
aD:
	a9 = V
	goto aE
aF:
	ba = a7
	goto aG
aI:
	bc = V
	goto aJ
aK:
	bd = 0
	goto aL
aN:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if be != 0 {
		bf = A
		I = be
		goto aP
	}
	am = 1
	goto l
aO:
	am = 1
	goto l
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>3)&8188)+uint32(_consts[92])))
	if int32(uint32(b8)>>(uint(I)%32))&1 != 0 {
		H = H + 2
		A = bf
		goto aM
	}
	goto aR
aS:
	B = d
	C = g
	goto n
aT:
	bg = o
	goto aU
aV:
	ca = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ao)+4)))
	if aq < 0 {
		goto a3
	}
	K = aq >> 5
a4:
	if an < K {
		goto a5
	}
	ar = K
a6:
	bh = K - ar
	if z < bh {
		goto a7
	}
	bi = bh
a8:
	bj = 0
	if bj <= z {
		goto a9
	}
	L = bj
ba:
	if L <= s {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	m.StepsLeft = b - 1
	cc = Fn15549(m, o, s, L, J+12)
	a = m.M
	b = m.StepsLeft
	goto aW
a3:
	K = ca
	goto a4
a5:
	ar = an
	goto a6
a7:
	bi = z
	goto a8
a9:
	L = bi
	goto ba
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if aq&2 != 0 {
		goto bd
	}
	bk = cb
be:
	m.StepsLeft = b - 1
	Fn15521(m, ar<<1+bk, o, L)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	bk = c + 18
	goto be
aX:
	B = d
	C = g
	goto n
aY:
	bm = c + 76
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if cg&1 != 0 {
		goto bf
	}
bg:
	goto m
bf:
	ch = 2
	*(*uint16)(unsafe.Add(a, uint32(bm)+4)) = uint16(ch)
	goto bg
aZ:
	bn = ci
	goto a0
a1:
	bq = cp
	goto a2
C:
	m.StepsLeft = b - 1
	cs = Fn15618(m, c+12, f)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if bs < 0 {
		goto bh
	}
	bt = bs >> 5
bi:
	k = base.B2i32(bt <= R)
	l = h
	n = d
	goto b
bh:
	bt = cu
	goto bi
D:
	bu = 1
	goto E
F:
	bv = P
	goto G
H:
	bw = bv
	goto I
}
func Fn19996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, k, x, aZ, a0, ae, l, J, K, af, a1, ag, ah, ai, aj, ak int32
	var n, al, L, y, am, z, an, N, e, ao, a2, ap, a3, a4, a5, A int32
	var a6, aq, t, O, ar, P, a7, as, at, au, av, Q, aw, ax, R, ay int32
	var az, aA, aB, aC, aD, h, B, S, f, i, aE, T, C, aF, o, u int32
	var p, d, a8, aG, a9, ba, bb, D, bc, aH, U, v, aI, E, F, aJ int32
	var g, c, bd, aK, be, bf, bg, G, bh, aL, H, aM, aN, bi, q, bj int32
	var aO, V, I, j, W, X, Y, aP, bk, aQ, aR, aS, Z, aa, r, s int32
	var aT, bl, aU, bm, ab, bn, aV, bo, aW, aX, aY, w, ac int32
	switch l4 & 11 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	av = l4 & 8
	if av == 0 {
		goto o
	}
	Q = l0
	aw = l1 + 1
	ax = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	ay = 65535
	az = 65532
	aA = ax + base.B2i32(uint32((R-8239)&ay) < 65531)&base.B2i32(uint32((R-8298)&ay) < uint32(az))&base.B2i32(R&az != 8204)
	aB = Q + 2
	aC = 1
	aD = aw - aC
	if aC < aD {
		Q = aB
		aw = aD
		ax = aA
		goto p
	}
	h = aB - l1<<1
	B = aA
q:
	if B <= l3 {
		goto r
	}
	S = B
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	m.StepsLeft = b
	return S
c:
	m.StepsLeft = b
	return ac
r:
	f = l1
	i = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 1
	T = f - aE
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h+T<<(uint(aE)%32)))))
	if base.B2i32(C&64512 != 56320)|base.B2i32(f < 2) != 0 {
		o = T
		u = C
		goto h
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h+f<<1-4))))
	if aF&64512 != 55296 {
		o = T
		u = C
		goto h
	}
	o = f - 2
	u = C + aF<<10 - 56613888
h:
	if l4&1 == 0 {
		goto t
	}
	if o <= 0 {
		goto u
	}
	p = o
	d = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= 55295 {
		goto w
	}
	if uint32(d) <= 65535 {
		goto x
	}
	if 1114111 < uint32(d) {
		D = 4876
		goto d
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[69]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+ba<<1)+uint32(_consts[70]))))
	D = d&31 + bb<<2
d:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[70]))))
	if int32(1)<<(uint(bc&31)%32)&448 == 0 {
		goto y
	}
	aH = 1
	U = p - aH
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h+U<<(uint(aH)%32)))))
	if v&64512 != 56320 {
		goto z
	}
	if p < 2 {
		goto A
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(h+p<<1-4))))
	if aI&64512 != 55296 {
		E = v
		F = U
		goto i
	}
	E = v + aI<<10 - 56613888
	F = p - 2
i:
	aJ = 0
	if aJ < F {
		p = F
		d = E
		goto v
	}
	g = aJ
	c = E
a:
	if av == 0 {
		goto B
	}
	if c&-4 == 8204 {
		w = i
		goto b
	}
	switch c - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		w = i
		goto b
	default:
	}
B:
	if l4&2 != 0 {
		goto C
	}
	I = i
	j = g
D:
	if f <= j {
		w = I
		goto b
	}
	W = (f - j) & 3
	if W == 0 {
		goto E
	}
	X = I
	Y = h + j<<1
	aP = W
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bk)
	aQ = 2
	aR = X + aQ
	aS = aP - 1
	if aS != 0 {
		X = aR
		Y = Y + aQ
		aP = aS
		goto F
	}
	Z = aR
	aa = j + W
G:
	if 4294967292 < uint32(j-f) {
		w = Z
		goto b
	}
	r = Z
	s = h + aa<<1
	aT = f - aa
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bl)
	aU = 2
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(s+aU))))
	*(*uint16)(unsafe.Add(a, uint32(r+aU))) = uint16(bm)
	ab = 4
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(s+ab))))
	*(*uint16)(unsafe.Add(a, uint32(r+ab))) = uint16(bn)
	aV = 6
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(s+aV))))
	*(*uint16)(unsafe.Add(a, uint32(r+aV))) = uint16(bo)
	aW = 8
	aX = r + aW
	aY = aT - ab
	if aY != 0 {
		r = aX
		s = s + aW
		aT = aY
		goto H
	}
	w = aX
b:
	if 0 < g {
		f = g
		i = w
		goto s
	}
	ac = B
	goto c
n:
	if l3 < l1 {
		S = l1
		goto g
	}
	aj = l2
	ak = l1
	n = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	L = n - al
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0+L<<(uint(al)%32)))))
	if base.B2i32(y&64512 != 56320)|base.B2i32(n < 2) == 0 {
		goto I
	}
	z = L
	an = y
J:
	if z <= 0 {
		goto K
	}
	N = z
	e = an
L:
	ao = 1
	if uint32(e) <= 55295 {
		goto M
	}
	if uint32(e) <= 65535 {
		goto N
	}
	if 1114111 < uint32(e) {
		A = 4876
		goto e
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[69]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+a4<<1)+uint32(_consts[70]))))
	A = e&31 + a5<<2
e:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[70]))))
	if ao<<(uint(a6&31)%32)&448 != 0 {
		n = N
		goto j
	}
	aq = ao
	t = N
O:
	O = aj
	ar = t
	P = l0 + t<<1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(a7)
	as = 2
	at = O + as
	au = ar + 1
	if au < ak {
		O = at
		ar = au
		P = P + as
		goto P
	}
	if aq != 0 {
		aj = at
		ak = t
		n = t
		goto j
	}
	ac = l1
	goto c
m:
	if l3 < l1 {
		S = l1
		goto g
	}
	ad = l2
	k = l1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = k - 1
	if k < 2 {
		l = x
		goto k
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x<<1))))
	if aZ&-1024 != 56320 {
		l = x
		goto k
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+k<<1-4))))
	if a0&64512 == 55296 {
		goto R
	}
	ae = x
S:
	l = ae
k:
	J = ad
	K = l0 + l<<1
	af = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(a1)
	ag = 2
	ah = J + ag
	ai = af + 1
	if ai < k {
		J = ah
		K = K + ag
		af = ai
		goto T
	}
	if 0 < l {
		ad = ah
		k = l
		goto Q
	}
	ac = l1
	goto c
R:
	ae = k - 2
	goto S
K:
	aq = 0
	t = z
	goto O
I:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0+n<<1-4))))
	if am&64512 != 55296 {
		N = L
		e = y
		goto L
	}
	z = n - 2
	an = y + am<<10 - 56613888
	goto J
M:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[70]))))
	A = e&31 + a2<<2
	goto e
N:
	if uint32(e) < 56320 {
		goto U
	}
	ap = 0
V:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+ap)+uint32(_consts[70]))))
	A = e&31 + a3<<2
	goto e
U:
	ap = 640
	goto V
o:
	h = l0
	B = l1
	goto q
t:
	g = o
	c = u
	goto a
u:
	g = o
	c = u
	goto a
w:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[70]))))
	D = d&31 + a8<<2
	goto d
x:
	if uint32(d) < 56320 {
		goto W
	}
	aG = 0
X:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+aG)+uint32(_consts[70]))))
	D = d&31 + a9<<2
	goto d
W:
	aG = 640
	goto X
y:
	g = p
	c = d
	goto a
z:
	E = v
	F = U
	goto i
A:
	g = 0
	c = v
	goto a
C:
	if uint32(c) <= 55295 {
		goto Y
	}
	if uint32(c) <= 65535 {
		goto Z
	}
	if 1114111 < uint32(c) {
		G = 3796
		goto f
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[93]))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bf<<1)+uint32(_consts[94]))))
	G = c&31 + bg<<2
f:
	bh = int32(*(*int16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[94]))))
	aL = bh >> 13
	if aL == -4 {
		goto aa
	}
	q = c + aL
l:
	if uint32(q) <= 65535 {
		goto ab
	}
	bj = q&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bj)
	aO = int32(uint32(q)>>10) - 10304
	V = 2
ac:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aO)
	I = i + V<<1
	j = g + V
	goto D
Y:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[94]))))
	G = c&31 + bd<<2
	goto f
Z:
	if uint32(c) < 56320 {
		goto ad
	}
	aK = 0
ae:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aK)+uint32(_consts[94]))))
	G = c&31 + be<<2
	goto f
ad:
	aK = 640
	goto ae
aa:
	H = -156
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	aN = aM & 2097151
	if aN == c {
		goto ag
	}
	if aN <= c {
		goto ah
	}
ai:
	q = c
	goto l
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>19)&8188)+uint32(_consts[96])))
	q = bi & 2097151
	goto l
ah:
	if H != 0 {
		H = H + 4
		goto af
	}
	goto ai
ab:
	aO = q
	V = 1
	goto ac
E:
	Z = I
	aa = j
	goto G
}
func Fn20322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, ba, bb, O, P, w, n, o, Q, R, S, T, U, V, x, bc int32
	var bd, W, X, be, d, i, Y, y, e, p, j, z, Z, aa, bf, bg int32
	var ab, bh, ac, bi, k, bj, bk, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var bl, am, an, bm, ao, A, ap, aq, ar, as, at, au, av, aw, ax, B int32
	var C, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, D, E, aO, g, f, b, F, l, bn, aP, aQ, aR, bo, G, H int32
	var h, I, aS, aT, aU, q, aV, aW, J, aX, aY, bp, K, L, r, s int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, bq, t, u, v, br, a9 int32
	_ = bk
	N = 0
	ba = base.I32_div_u_s(l1<<2+8, int32(3))
	bb = base.I32_div_u_s(l1+44, int32(45))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O != 0 {
		goto h
	}
	P = 21
i:
	w = ba + bb<<1 + P + 4
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(n-o) < uint32(w) {
		goto j
	}
	d = o
	i = O
	Y = n
k:
	y = int32(uint32(i) >> 16)
	e = int32(uint32(i)>>8) & 255
	p = int32(uint32(i)>>1) & 127
	if i == 0 {
		goto l
	}
	ac = 0
	if base.B2i32(l3 == ac)|(l1|p|e) == ac {
		goto m
	}
	k = 2
	bj = base.I32_div_u_s(p<<(uint(k)%32), int32(3))
	bk = base.B2i32(e == k)
	if e == k {
		goto n
	}
	ad = -2
o:
	if e != 0 {
		goto p
	}
	ae = 0
q:
	af = 1
	if e == k {
		goto r
	}
	ag = 2
s:
	if e != 0 {
		goto t
	}
	ah = 0
u:
	ai = l1 + p + ah
	if 45 <= uint32(ai) {
		goto v
	}
	aj = ai + 32
w:
	*(*uint8)(unsafe.Add(a, uint32(d-bj+ae-af))) = uint8(aj)
	if e == 0 {
		au = d
		goto b
	}
	if e == k {
		goto x
	}
	am = 0
	if l1 == am {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = l0 + 4
	A = bm
	ap = l1 - 1
z:
	aq = A & 63
	if aq != 0 {
		goto A
	}
	ar = 96
B:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ar)
	as = int32(uint32(A)>>6)&3 | y<<2
	if as != 0 {
		goto C
	}
	at = 96
D:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	aG = ao
	aH = ap
	aI = am
	aJ = 0
	aK = d + 2
E:
	aL = aG
	aM = aH
	aN = aK
	D = aI
	E = aJ
	aO = 1
F:
	g = aL
	f = aM
	b = aN
	F = aO
	l = p
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 0 {
		goto G
	}
	if f != 0 {
		goto H
	}
	a8 = 0
	if base.B2i32(l3 == a8)|base.B2i32(l == a8) != 0 {
		t = b
		u = D
		v = E
		goto a
	}
	bq = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bq)
	t = b + 1
	u = D
	v = E
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = br&a9 | (v<<16&16711680 | (u<<8 | l<<(uint(a9)%32)))
	m.StepsLeft = c
	return
d:
	az = C & 63
	if az != 0 {
		goto I
	}
	aA = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aA)
	aB = int32(uint32(C)>>6)&3 | B<<2&60
	if aB != 0 {
		goto K
	}
	aC = 96
L:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aC)
	aD = 4
	aE = int32(uint32(B)>>(uint(aD)%32))&15 | y<<(uint(aD)%32)
	if aE != 0 {
		goto M
	}
	aF = 96
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	aG = ax
	aH = ay
	aI = ak
	aJ = 0
	aK = d + 3
	goto E
e:
	ax = av
	B = aw
	C = N
	ay = 0
	goto d
b:
	aL = l0
	aM = l1
	aN = au
	D = e
	E = y
	aO = 0
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	m.StepsLeft = c
	return
h:
	P = N
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	S = n - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(w) < uint32(T) {
		goto P
	}
	U = w
Q:
	V = U + S
	m.StepsLeft = c - 1
	x = Fn5047(m, Q, R, V, 17)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto R
	}
	if x == 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	W = 16
	X = x + W
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = X + (o - bd) - W
	i = be
	Y = X + V
	goto k
P:
	U = T
	goto Q
R:
	m.StepsLeft = c
	return
l:
	j = 0
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = d + j
	if j != 20 {
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bh)
		j = j + 1
		goto S
	}
	Z = 45
	if uint32(Z) <= uint32(l1) {
		goto T
	}
	aa = l1
U:
	bf = aa + 32
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bg | ab
	au = z + ab
	goto b
T:
	aa = Z
	goto U
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi - 1
	m.StepsLeft = c
	return
n:
	ad = -1
	goto o
p:
	ae = ad
	goto q
r:
	ag = af
	goto s
t:
	ah = ag
	goto u
v:
	aj = 77
	goto w
x:
	ak = 0
	if l1 == ak {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 1 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = l0 + 8
	B = al
	C = bl
	ay = l1 - 2
	goto d
V:
	av = l0
	aw = 0
	goto e
W:
	av = l0 + 4
	aw = al
	goto e
y:
	an = 0
	ao = l0
	A = an
	ap = an
	goto z
A:
	ar = aq + 32
	goto B
C:
	at = as + 32
	goto D
I:
	aA = az + 32
	goto J
K:
	aC = aB + 32
	goto L
M:
	aF = aE + 32
	goto N
G:
	if uint32(l) < 42 {
		goto X
	}
	bn = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bn)
	aP = 0
	if l3 != 0 {
		goto Y
	}
Z:
	aQ = 45
	if uint32(aQ) <= uint32(f) {
		goto aa
	}
	aR = f
ab:
	bo = aR + 32
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bo)
	G = b + 2
	H = aP
f:
	b = G
	F = 0
	l = H
	goto c
X:
	G = b
	H = l + 3
	goto f
ac:
	G = b + 1
	H = aP
	goto f
Y:
	if f == 0 {
		goto ac
	}
	goto Z
aa:
	aR = aQ
	goto ab
H:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 1 {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == 2 {
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = g + 12
	L = f - 3
	r = bp
	s = q
g:
	aZ = r & 63
	if aZ != 0 {
		goto af
	}
	a0 = 96
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a0)
	a1 = int32(uint32(h)>>2) & 63
	if a1 != 0 {
		goto ah
	}
	a2 = 96
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	a3 = int32(uint32(r)>>6)&3 | s<<2&60
	if a3 != 0 {
		goto aj
	}
	a4 = 96
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a4)
	a5 = 4
	a6 = int32(uint32(s)>>(uint(a5)%32))&15 | h<<(uint(a5)%32)&48
	if a6 != 0 {
		goto al
	}
	a7 = 96
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
	g = K
	f = L
	b = b + 4
	F = 1
	goto c
ad:
	I = 0
	if l3 != 0 {
		K = g + 4
		L = I
		r = I
		s = I
		goto g
	}
	aS = 2
	aT = int32(uint32(h)>>(uint(aS)%32)) & 63
	if aT != 0 {
		goto an
	}
	aU = 96
ao:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	t = b + 1
	u = aS
	v = h & 3
	goto a
an:
	aU = aT + 32
	goto ao
ae:
	if l3 != 0 {
		goto ap
	}
	aV = int32(uint32(h)>>2) & 63
	if aV != 0 {
		goto aq
	}
	aW = 96
ar:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	J = 4
	aX = int32(uint32(q)>>(uint(J)%32))&15 | h<<(uint(J)%32)&48
	if aX != 0 {
		goto as
	}
	aY = 96
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aY)
	t = b + 2
	u = J
	v = q & 15
	goto a
ap:
	K = g + 8
	L = 0
	r = 0
	s = q
	goto g
aq:
	aW = aV + 32
	goto ar
as:
	aY = aX + 32
	goto at
af:
	a0 = aZ + 32
	goto ag
ah:
	a2 = a1 + 32
	goto ai
aj:
	a4 = a3 + 32
	goto ak
al:
	a7 = a6 + 32
	goto am
}
func Fn20497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, U, V, W, X, o, Y, p, Z, aa, ab, ac, q, ad, ae int32
	var af, ag, c, r, s, ah, ai, t, aj, ak, al, u, am, i, v, f int32
	var j, w, x, an, ao, ap, aq, y, ar, as, at, au, z, A, B, av int32
	var aw, C, ax, ay, az, aA, k, D, g, l, E, F, aB, aC, aD, aE int32
	var G, aF, aG, aH, aI, H, I, J, aJ, aK, K, aL, aM, aN, L, e int32
	var N, O, aO, aP, aQ, aR, P, aS, aT, aU, aV, Q, R, S, aW, aX int32
	var T, aY, aZ, d int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h != 0 {
		goto f
	}
	if l0 == 38 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-32) <= 94 {
		goto h
	}
	t = -1
	m.StepsLeft = b - 1
	aj = m.T0[s].(func(*base.Module, int32, int32) int32)(m, t, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if 0 <= aj {
		goto a
	}
	d = t
c:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return -1
a:
	d = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = c | L&65535
	N = e & -1024
	if N != 56320 {
		goto j
	}
	O = L & 268369920
	if O != 0 {
		goto k
	}
	P = -1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, P, aS)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if 0 <= aU {
		goto a
	}
	d = P
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 9
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aN | c<<6
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 8
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = k & 65535
	g = D | int32(uint32(c)>>4)
	l = c << 12 & 61440
	E = k & 64512
	if E != 56320 {
		goto n
	}
	F = k & 268369920
	if F != 0 {
		goto o
	}
	G = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, G, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if 0 <= aH {
		goto a
	}
	d = G
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aA | c<<2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = az | c<<8
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = i & 65535
	f = v | int32(uint32(c)>>2)
	j = c << 14 & 49152
	w = i & 64512
	if w != 56320 {
		goto s
	}
	x = i & 268369920
	if x != 0 {
		goto t
	}
	y = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, y, ar)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		goto a
	}
	d = y
	goto c
u:
	u = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = u
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = am | c<<(uint(u)%32)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = al | c<<10
	goto a
f:
	n = l0 - 65
	if uint32(n) < 26 {
		c = n
		goto e
	}
	if uint32(l0-97) <= 25 {
		goto w
	}
	if uint32(l0-48) <= 9 {
		goto x
	}
	switch l0 - 43 {
	case 0:
		c = 62
		goto e
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	q = -1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, q, ad)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if 0 <= af {
		goto a
	}
	d = q
	goto c
e:
	switch h - 3 {
	case 0:
		goto u
	case 1:
		goto r
	case 2:
		goto q
	case 3:
		goto p
	case 4:
		goto m
	case 5:
		goto l
	case 6:
		goto i
	default:
		goto v
	}
w:
	c = l0 - 71
	goto e
x:
	c = l0 + 4
	goto e
y:
	c = 63
	goto e
z:
	if h == 1 {
		goto A
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Y == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	p = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, p, Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 0 <= ab {
		goto a
	}
	d = p
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 38, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if 0 <= W {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto a
h:
	m.StepsLeft = b - 1
	ah = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 0 {
		goto d
	}
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = 0
	if base.B2i32(base.B2i32(f == 38)|base.B2i32(uint32(v) < 32) == B)&base.B2i32(uint32(f) < 127) == B {
		goto C
	}
	C = -1
	m.StepsLeft = b - 1
	ax = m.T0[A].(func(*base.Module, int32, int32) int32)(m, C, z)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if 0 <= ax {
		goto a
	}
	d = C
	goto c
s:
	if w != 55296 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f<<16&67043328 | j + 4194304
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f&1023|int32(uint32(x)>>6), an)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap < 0 {
		goto d
	}
	goto a
C:
	m.StepsLeft = b - 1
	av = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av < 0 {
		goto d
	}
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = 0
	if base.B2i32(base.B2i32(g == 38)|base.B2i32(uint32(D) < 32) == J)&base.B2i32(uint32(g) < 127) == J {
		goto E
	}
	K = -1
	m.StepsLeft = b - 1
	aL = m.T0[I].(func(*base.Module, int32, int32) int32)(m, K, H)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if 0 <= aL {
		goto a
	}
	d = K
	goto c
n:
	if E != 55296 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g<<16&67043328 | l + 4194304
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, g&1023|int32(uint32(F)>>6), aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD < 0 {
		goto d
	}
	goto a
E:
	m.StepsLeft = b - 1
	aJ = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ < 0 {
		goto d
	}
	goto a
F:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(e != 38)&base.B2i32(4294967200 < uint32(e-127)) == Q {
		goto G
	}
	T = -1
	m.StepsLeft = b - 1
	aY = m.T0[S].(func(*base.Module, int32, int32) int32)(m, T, R)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY < 0 {
		d = T
		goto c
	}
	goto a
j:
	if N != 55296 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e<<16&67043328 + 4194304
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, e&1023|int32(uint32(O)>>6), aO)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ < 0 {
		goto d
	}
	goto a
G:
	m.StepsLeft = b - 1
	aW = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW < 0 {
		goto d
	}
	goto a
	goto a
}
func Fn20684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aK, f, aL, T, w, aM, H, aN, aO, U, V, aP, g, I, aQ int32
	var aR, W, aS, aT, J, aU, aV, X, Y, aW, q, K, aX, aY, Z, aZ int32
	var a0, L, aa, ab, ac, a1, a2, c, r, s, a3, ad, a4, ae, af, a5 int32
	var a6, a7, a8, a9, ba, t, bb, bc, bd, x, y, be, ag, u, v, N int32
	var O, ah, P, d, bf, e, bg, j, ai, k, aj, ak, al, Q, R, l int32
	var bh, bi, bj, am, bk, bl, bm, an, bn, h, z, bo, ao, ap, n, aq int32
	var ar, A, S, as, bp, at, au, bq, i, B, br, av, aw, o, ax, ay int32
	var C, az, aA, bs, bt, bu, bv, aB, bw, bx, by, aC, bz, bA, bB, aD int32
	var bC, bD, bE, aE, bF, aF, bG, aG, aH, aI, aJ, D, E, F, G, bH int32
	p = 0
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, _consts[98]))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-6) <= 4294967291 {
		goto n
	}
	H = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 6 {
		goto o
	}
	U = 1
	m.StepsLeft = b - 1
	V = Fn708(m, H, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if V == 0 {
		aI = H
		aJ = U
		goto h
	}
	g = V
p:
	I = l0 - -64
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aQ == 4 {
		goto q
	}
	W = 2
	m.StepsLeft = b - 1
	aS = Fn715(m, I, f+12, W)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		aG = I
		aH = W
		goto i
	}
r:
	if w == 2 {
		c = aL
		r = p
		goto c
	}
	J = l0 + 80
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aU == 6 {
		goto s
	}
	X = 3
	m.StepsLeft = b - 1
	Y = Fn708(m, J, X)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if Y == 0 {
		aI = J
		aJ = X
		goto h
	}
	q = Y
t:
	if uint32(w) < 4 {
		c = q
		r = p
		goto c
	}
	K = l0 + 96
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aX == 4 {
		goto u
	}
	Z = 4
	m.StepsLeft = b - 1
	aZ = Fn715(m, K, f+8, Z)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aG = K
		aH = Z
		goto i
	}
v:
	if w != 5 {
		c = q
		r = p
		goto c
	}
	L = l0 + 112
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aa != 6 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	c = q
	r = a2
c:
	m.StepsLeft = b - 1
	s = Fn20612(m, r, 5)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ad = Fn20615(m, g, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = 0
	if base.B2i32(af <= ae)&base.B2i32(uint32(ad) < uint32(ae)) == af {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 3 <= uint32(a9) {
		goto z
	}
	m.StepsLeft = b - 1
	t = Fn20615(m, c, s)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if t == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = bd - ad
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch be {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		u = y
		v = y
	}
g:
	N = base.I32_div_u_s(u, t)
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = base.I32_div_u_s(int32(-1), O)
	P = base.I32_div_u_s(v, t)
	if base.B2i32(uint32(ah) < uint32(N))|base.B2i32(uint32(ah) < uint32(P)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn20628(m, c, 0, u-t*N, s)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn20628(m, c, 0, v-t*P, s)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	j = O * N
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-ai) < uint32(j) {
		goto e
	}
	k = O * P
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(-25-aj) < uint32(k) {
		goto e
	}
	ak = ai + j
	al = k + aj
	if uint32(-25-al) < uint32(ak) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = ak + al
	if uint32(-25-R) < uint32(Q) {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn5044(m, 1, Q, R&-8+24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R + Q
	h = l + 16
	if j != 0 {
		goto F
	}
	ao = h
G:
	S = ao
H:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as != 0 {
		goto I
	}
J:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = S + bp
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if au != 0 {
		goto K
	}
L:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = at + bq
	if k != 0 {
		goto M
	}
	av = i
N:
	az = av
O:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aA != 0 {
		goto P
	}
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bs))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bu&64 != 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bv - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
j:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bx&64 != 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = by - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn691(m, F, E, 0, G, D)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn690(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		D = p
		E = p
		F = T
		G = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	D = aI
	E = aJ
	F = 9
	G = 4
	goto f
o:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	g = aO
	goto p
i:
	D = aG
	E = aH
	F = 9
	G = 0
	goto f
q:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR
	goto r
s:
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	q = aV
	goto t
u:
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aY
	goto v
w:
	if aa == 1 {
		c = q
		r = p
		goto c
	}
	ab = 5
	m.StepsLeft = b - 1
	ac = Fn708(m, L, ab)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ac != 0 {
		c = q
		r = ac
		goto c
	}
	D = L
	E = ab
	F = 9
	G = 5
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	m.StepsLeft = b - 1
	Fn703(m, 3)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn698(m, 4, 8864134, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn703(m, 3)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	ag = int32(uint32(x) >> 1)
	u = ag
	v = x - ag
	goto g
B:
	u = x
	v = y
	goto g
C:
	u = y
	v = x
	goto g
d:
	aF = 0
	m.StepsLeft = b - 1
	Fn4521(m, aF, 8415163, aF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
e:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bD&64 != 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = bE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&64 != 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
m:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	an = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
R:
	if z != 0 {
		goto S
	}
T:
	ap = h + j
	n = h + z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap) <= uint32(n) {
		goto V
	}
	aq = n - h
	ar = ap - n
	if aq < ar {
		goto W
	}
	A = ar
X:
	if A != 0 {
		goto Y
	}
Z:
	n = n + A
	goto U
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 1 {
		goto R
	}
	if j != 0 {
		goto aa
	}
ab:
	ao = h + j
	goto G
aa:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	base.MemoryFill(m, h, bo, j)
	goto ab
S:
	base.MemoryCopy(m, h, c+16, z)
	goto T
V:
	S = n
	goto H
W:
	A = aq
	goto X
Y:
	base.MemoryCopy(m, n, h, A)
	goto Z
I:
	base.MemoryCopy(m, S, d+16, as)
	goto J
K:
	base.MemoryCopy(m, at, g+16, au)
	goto L
ac:
	if B != 0 {
		goto ad
	}
ae:
	aw = i + k
	o = i + B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) <= uint32(o) {
		goto ag
	}
	ax = o - i
	ay = aw - o
	if ax < ay {
		goto ah
	}
	C = ay
ai:
	if C != 0 {
		goto aj
	}
ak:
	o = o + C
	goto af
M:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 1 {
		goto ac
	}
	if k != 0 {
		goto al
	}
am:
	av = i + k
	goto N
al:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	base.MemoryFill(m, i, br, k)
	goto am
ad:
	base.MemoryCopy(m, i, c+16, B)
	goto ae
ag:
	az = o
	goto O
ah:
	C = ax
	goto ai
aj:
	base.MemoryCopy(m, o, i, C)
	goto ak
P:
	base.MemoryCopy(m, az, e+16, aA)
	goto Q
}
func Fn21340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, c, e, X, Y, Z, aL, aM, aN, aO, aP, aQ, w, aa, ab int32
	var aR, ac, ad, aS, aT, x, d, aU, aV, ae, af, k, ag, aW, aX, aY int32
	var aZ, a0, ah, h, ai, aj, y, a1, a2, a3, a4, a5, a6, z, a7, A int32
	var B, a8, ak, C, a9, ba, bb, bc, bd, D, al, p, E, F, G, am int32
	var an, be, bf, bg, bh, bi, bj, bk, bl, bm, f, q, H, I, ao, l int32
	var J, K, bn, bo, ap, bp, aq, L, N, bq, br, r, s, bs, ar, t int32
	var as, bt, bu, bv, at, au, O, bw, bx, by, bz, bA, bB, P, bC, av int32
	var bD, u, Q, aw, R, ax, ay, S, T, U, v, az, V, W, aA, bE int32
	var bF, bG, aB, i, bH, aC, bI, aD, bJ, aE, n, bK, aF, bL, bM, bN int32
	var bO, bP, bQ, aG, g, aH, bR, bS, bT, bU, bV, bW, aI, o int32
	var aJ int64
	j = 0
	aK = m.G0
	c = aK - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == j {
		o = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == 0 {
		o = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if Y == 0 {
		o = j
		goto b
	}
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if Z == 0 {
		o = j
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aM&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aP = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = aP
i:
	aa = e + l1<<2 + 52
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	ab = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ac = aR & ab
	if ac != 0 {
		goto j
	}
	ad = 14090
k:
	m.StepsLeft = b - 1
	Fn4555(m, w, 8, ad, ac)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.MemoryFill(m, c+4, int32(0), int32(92))
	aT = *(*int32)(unsafe.Add(a, _consts[99]))
	x = aT << 2
	d = Z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU == 0 {
		o = ab
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	k = Fn23713(m, af)
	a = m.M
	b = m.StepsLeft
	ag = k&-8 + 24
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aW&ae != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aZ = Fn5030(m, ag)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ah = 22
	h = aZ
n:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	aj = h + 16
	if k != 0 {
		goto o
	}
p:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+k))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	a1 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	if x == y {
		z = ai
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a2&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	a5 = Fn5038(m, x, 1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	z = a5
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	a7 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = base.B2i32(a7 != -1)
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if aJ == 0 {
		goto r
	}
	A = base.I32_wrap_i64(aJ) | 524288
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A | 2048
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
e:
	f = c + 4
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(q)
	H = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if H == q {
		goto c
	}
	I = 12
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(I) <= uint32(ao) {
		goto u
	}
	l = ao
v:
	J = H + 8
	K = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != l<<1 {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bp&64 == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H+l*20)+8))
	if aq&100663296 == 0 {
		goto c
	}
	L = l<<1 + 2
	N = I - l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(int64(bq) | int64(int32(uint32(aq)>>19)&192<<(uint(L)%32)))
	L = L + 2
	N = N - 1
	goto y
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	aN = Fn4980(m, 44)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = aN
	goto i
j:
	ad = 14089
	goto k
m:
	m.StepsLeft = b - 1
	aX = Fn4980(m, ag)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = 150
	h = aX
	goto n
o:
	base.MemoryCopy(m, aj, af, k)
	goto p
q:
	m.StepsLeft = b - 1
	a3 = Fn5060(m, x, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = a3
	goto d
r:
	A = 524289
	goto s
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A&16384 != 0 {
		goto z
	}
	ak = 1
A:
	C = a8 + ak
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a9&1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bc = Fn5033(m, C, 20, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = bc
C:
	al = 0
	p = al
	E = al
	F = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == C {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	m.StepsLeft = b - 1
	Fn768(m, F, bk+E, base.B2i32(p == 0), bl&1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = p + 1
	E = E + 16
	F = F + 20
	goto D
z:
	ak = 2
	goto A
B:
	m.StepsLeft = b - 1
	ba = Fn5034(m, C, 20, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	D = ba
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 20
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if am == -1 {
		goto F
	}
	an = am
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B)+11)))
	if be&6 != 0 {
		goto H
	}
I:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh<<4)+11)))
	if bi&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G - 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj | 16384
	goto e
F:
	an = G
	goto G
H:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf | 4096
	goto I
J:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	r = Fn23713(m, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn5030(m, r+1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = ar + t
	if uint32(as) < uint32(ar+r) {
		goto L
	}
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(bv)
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 13
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = au
	m.StepsLeft = b - 1
	O = Fn4594(m, at, s, r, c+96)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if O != 0 {
		goto M
	}
	av = au
N:
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	u = 44639024
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(R == 0)|base.B2i32(R != ax) != 0 {
		V = R
		W = ax
		goto g
	}
	ay = 1
	S = Q + ay
	T = aw + ay
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if v == 0 {
		V = v
		W = U
		goto g
	}
	az = 1
	if v == U {
		S = S + az
		T = T + az
		goto P
	}
	V = v
	W = U
g:
	if V-W != 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if aA == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, _consts[102]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+336))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aB = 0
	m.StepsLeft = b - 1
	i = Fn266(m, av+32, bF, 2, bG&1, aB, aB)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[102]))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)+340))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bI
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+376))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aD
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bJ&64 != 0 {
		goto R
	}
	aE = 262
S:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	m.StepsLeft = b - 1
	n = Fn4496(m, c+96, 0, 8784296, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aF = n&-8 + 24
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bM&1 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	bP = Fn5030(m, aF)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aG = 22
	g = bP
U:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	aH = g + 16
	if n != 0 {
		goto V
	}
W:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+n))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn4982(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[102]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bW&64 != 0 {
		goto X
	}
	aI = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aI
f:
	d = d + 32
	goto l
c:
	goto J
u:
	l = I
	goto v
x:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = K + 2
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(int64(bn) | int64(int32(uint32(bo)>>19)&192<<(uint(ap)%32)))
	J = J + 20
	K = ap
	goto w
L:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(s+t))) = uint8(bu)
	t = t + 1
	goto K
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bx&128 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	bA = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	P = bA
aa:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	base.MemoryCopy(m, P, c+4, int32(92))
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	av = bC
	goto N
Z:
	m.StepsLeft = b - 1
	by = Fn4980(m, 92)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	P = by
	goto aa
Q:
	u = u + 8
	goto O
R:
	aE = 6
	goto S
T:
	m.StepsLeft = b - 1
	bN = Fn4980(m, aF)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aG = 150
	g = bN
	goto U
V:
	base.MemoryCopy(m, aH, bL, n)
	goto W
X:
	aI = 6
	goto Y
}
func Fn21576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, e, K, L, N, O, P, r, s, Q, t, R, g, S, i int32
	var T, U, u, V, W, X, Y, k, Z, j, aa, ab, ac, ad, ae, af int32
	var ag, l, ah, c, ai, v, n, w, aj, ak, d, al, am, an, ao, o int32
	var ap, aq, p, ar, as, x, at, y, au, av, f, aw, ax, ay, az, aA int32
	var aB, z, aC, aD, A, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, B, aX, aY, aZ, a0, a1, a2, C int32
	var a3, a4, D, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, E, F int32
	var bl, G, H, I, q, bm, bn, bo, bp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = U, X, af, ay, aA, aC, aI, aO, aQ, aZ, a1, a3, a9, bf, bh
	J = m.G0
	h = J - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if K != 0 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	bl = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if base.B2i32(e == 0)|base.B2i32(bl != 0) != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if e == O {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if P == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	t = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, r, h+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t != 0 {
		E = t
		goto f
	}
e:
	g = e + 8
	S = *(*int32)(unsafe.Add(a, _consts[104]))
	if S < g {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[105]))
	if i == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[105])) = T
	U = 46129732
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = u - 1
	V = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[108])) = base.B2i32(u <= V)
	W = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(W) < uint32(g) {
		goto m
	}
n:
	X = 46129368
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	k = Y + 1
	*(*int32)(unsafe.Add(a, _consts[110])) = k
	Z = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(k) <= uint32(Z) {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = k
	c = i
c:
	*(*int64)(unsafe.Add(a, uint32(c+e))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ai + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if v != 0 {
		goto o
	}
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn21577(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	al = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if al != 0 {
		goto q
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if f == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(f) < uint32(aw) {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(ax) <= uint32(f) {
		goto i
	}
	ay = 46129728
	az = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	*(*int32)(unsafe.Add(a, _consts[105])) = f
	aA = 46129368
	aB = *(*int32)(unsafe.Add(a, _consts[110]))
	z = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = aB - z
	aC = 46129732
	aD = *(*int32)(unsafe.Add(a, _consts[106]))
	A = aD + z
	*(*int32)(unsafe.Add(a, _consts[106])) = A
	aE = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[108])) = base.B2i32(A < aE)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	q = base.I64_extend_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = q
	aU = *(*int32)(unsafe.Add(a, _consts[114]))
	aV = base.I32_div_u_s(aU, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aV + 1
	bm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bn = base.I64_div_s(q+bm-1, q)
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(bn)
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bo)
	if l2 < 0 {
		goto s
	}
	B = l2
t:
	*(*uint16)(unsafe.Add(a, uint32(l0)+150)) = uint16(B)
	F = 0
u:
	m.G0 = h + 16
	m.StepsLeft = b
	return F
f:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bp)
	F = E
	goto u
d:
	E = 7
	goto f
v:
	aX = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(c) < uint32(aX) {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(aY) <= uint32(c) {
		goto j
	}
	aZ = 46129728
	a0 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	a1 = 46129368
	a2 = *(*int32)(unsafe.Add(a, _consts[110]))
	C = 1
	*(*int32)(unsafe.Add(a, _consts[110])) = a2 - C
	a3 = 46129732
	a4 = *(*int32)(unsafe.Add(a, _consts[106]))
	D = a4 + C
	*(*int32)(unsafe.Add(a, _consts[106])) = D
	a5 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[108])) = base.B2i32(D < a5)
	goto d
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto b
	}
	goto l
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	j = Fn21363(m, base.I64_extend_i32_s(g))
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(ae) < uint32(g) {
		goto w
	}
x:
	af = 46129372
	ag = *(*int32)(unsafe.Add(a, _consts[116]))
	l = ag + ac
	*(*int32)(unsafe.Add(a, _consts[116])) = l
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(l) <= uint32(ah) {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = l
	c = j
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[109])) = g
	goto n
w:
	*(*int32)(unsafe.Add(a, _consts[109])) = g
	goto x
o:
	n = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if w != 0 {
		n = w
		goto y
	}
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+36))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	ao = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	o = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, e, am+48, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if o == 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[119]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if p < 0 {
		goto z
	}
	x = p
A:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, o, x)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if y != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = o
	goto r
z:
	G = 1000000000
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	H = base.I64_div_s(0-base.I64_extend_i32_s(p)<<10, base.I64_extend_i32_s(ar+as))
	if G <= H {
		goto D
	}
	I = H
E:
	x = base.I32_wrap_i64(I)
	goto A
D:
	I = G
	goto E
B:
	au = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
i:
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 46129372
	aJ = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = aJ - aG
	aK = *(*int32)(unsafe.Add(a, _consts[121]))
	if aK != 0 {
		goto F
	}
G:
	aS = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
F:
	aL = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 46129364
	aP = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = aP - aM
	aQ = 46129400
	aR = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = aR - 1
	goto G
s:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	B = aW
	goto t
j:
	a6 = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 46129372
	ba = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = ba - a7
	bb = *(*int32)(unsafe.Add(a, _consts[121]))
	if bb != 0 {
		goto H
	}
I:
	bj = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto d
H:
	bc = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 46129364
	bg = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = bg - bd
	bh = 46129400
	bi = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = bi - 1
	goto I
}
func Fn21708(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b7, d, b8, b9, ca, cb, bd, cc, be, bf, cd, ce, cf, bg, e, cg int32
	var ao, ap, f, i, v, bh, ch, bi, ci, cj, g, ck, w, x, aq, R int32
	var cl, ar, as, cm, cn, bj, bk, p, at, S, bl, co, bm, bn, cp, cq int32
	var cr, bo, T, bp, bq, au, av, br, cs, aw, bs, ax, k, ct, cu, cv int32
	var cw, cx, cy, cz, cA, ay, U, y, z, az, q, bt, A, bu, bv, cB int32
	var cC, cD, cE, aA, aB, aC, bw, V, W, X, bx, aD, aE, aF, n, by int32
	var o, cF, cG, h, cH, B, C, aG, Y, cI, aH, aI, cJ, cK, bz, bA int32
	var r, aJ, Z, bB, cL, bC, bD, cM, cN, cO, bE, aa, bF, bG, aK, aL int32
	var bH, cP, aM, bI, aN, l, cQ, cR, cS, cT, cU, cV, cW, cX, aO, ab int32
	var D, E, aP, s, bJ, F, bK, bL, cY, cZ, c0, c1, aQ, aR, aS, bM int32
	var bN, bO, bP, c2, aT, aU, ac, aV, G, H, aW, t, bQ, I, bR, bS int32
	var c3, c4, c5, c6, aX, aY, aZ, bT, ad, ae, af, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, u, ag, J, bU, bV, di, dj, dk, dl, bW int32
	var bX, dm, dn, do, dp, dq, dr, ds, dt, du, dv, K int32
	var bY, bZ, b0, a0, c, a1, b1, ah, L, a2, a3, ai, aj, b2, a4, a5 int64
	var j, a6, b3, ak, N, a7, a8, b4, b5, a9, ba, al, O, bb, bc, am int64
	var an, P, Q, dw, b6, dx, dy int64
	_, _, _, _ = dc, de, dq, ds
	b7 = m.G0
	d = b7 - 16
	m.G0 = d
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b9 == 0 {
		goto g
	}
h:
	be = l0 + 40
	m.StepsLeft = b - 1
	bf = Fn21713(m, l0+72, be)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if bf != 0 {
		K = bf
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	bZ = base.I64_extend_i32_s(bg)
	m.StepsLeft = b - 1
	e = Fn21363(m, bZ)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	b0 = base.I64_rem_s(bY, bZ)
	ap = 0
	f = bg
	i = ce
	a0 = bY - b0
	v = base.I32_wrap_i64(b0)
j:
	bh = 1
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ch + bh
	c = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(c) <= 127 {
		goto k
	}
	if uint64(c) <= 16383 {
		goto l
	}
	g = d + 6
	if uint64(c) <= 72057594037927935 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(c)
	ax = base.I32_wrap_i64(c)
	k = 128
	ct = int32(uint32(ax)>>8) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(ct)
	cu = int32(uint32(ax)>>15) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(cu)
	cv = int32(uint32(ax)>>22) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(cv)
	cw = base.I32_wrap_i64(int64(uint64(c)>>29)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(cw)
	cx = base.I32_wrap_i64(int64(uint64(c)>>36)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cx)
	cy = base.I32_wrap_i64(int64(uint64(c)>>43)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cy)
	cz = base.I32_wrap_i64(int64(uint64(c)>>50)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cz)
	cA = base.I32_wrap_i64(int64(uint64(c)>>57)) | k
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cA)
	ay = 9
n:
	if 0 < ay {
		U = ay
		goto c
	}
	V = v
	W = ap
	X = v
	ai = 0
	aj = a0
d:
	bx = *(*int32)(unsafe.Add(a, uint32(be)))
	if bx != 0 {
		goto o
	}
	u = V
	ag = W
	J = X
	P = ai
	Q = aj
p:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU
	if ag == bU {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q + base.I64_extend_i32_s(u)
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dy + P
	if e == 0 {
		K = ag
		goto b
	}
	bX = ag
r:
	dm = *(*int32)(unsafe.Add(a, _consts[121]))
	if dm != 0 {
		goto s
	}
t:
	du = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	K = bX
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
g:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	m.StepsLeft = b - 1
	bd = Fn21785(m, cb, l0+120)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if bd != 0 {
		K = bd
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	ao = 0
	ap = 7
	f = ao
	i = ao
	a0 = 0
	v = ao
	goto j
c:
	y = v
	z = U
	az = ap
	q = v
	ah = 0
	L = a0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		V = y
		W = az
		X = q
		ai = ah
		aj = L
		goto d
	}
	bt = f - y
	if z < bt {
		goto v
	}
	A = bt
w:
	if A != 0 {
		goto x
	}
y:
	bu = y + A
	if f == bu {
		goto z
	}
	aA = bu
	aB = 0
	aC = q
	a2 = ah
	a3 = L
A:
	bw = z - A
	if 0 < bw {
		y = aA
		z = bw
		az = aB
		q = aC
		ah = a2
		L = a3
		goto u
	}
	V = aA
	W = aB
	X = aC
	ai = a2
	aj = a3
	goto d
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(c)
	U = bh
	goto c
l:
	bi = base.I32_wrap_i64(c)
	ci = bi & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ci)
	cj = int32(uint32(bi)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cj)
	U = 2
	goto c
m:
	ck = m.G0
	w = ck - 16
	a1 = c
	x = 1
	aq = w + 3
	R = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = base.I32_wrap_i64(a1) | 128
	*(*uint8)(unsafe.Add(a, uint32(R+(w+6)))) = uint8(cl)
	ar = 1
	as = R + ar
	b1 = int64(uint64(a1) >> 7)
	if b1 != 0 {
		a1 = b1
		x = x + ar
		aq = aq + ar
		R = as
		goto B
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	cn = cm & 127
	*(*uint8)(unsafe.Add(a, uint32(w)+6)) = uint8(cn)
	bj = x & 3
	bk = 0
	if 4 <= uint32(x) {
		goto C
	}
	bp = R
	bq = bk
D:
	au = g + bq
	av = w + 6 + bp
	br = bj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cs)
	aw = 1
	bs = br - aw
	if bs != 0 {
		au = au + aw
		av = av - aw
		br = bs
		goto E
	}
F:
	ay = as
	goto n
C:
	p = aq
	at = bk
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = g + at
	bl = 3
	co = int32(*(*uint8)(unsafe.Add(a, uint32(p+bl))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(co)
	bm = 1
	bn = 2
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(p+bn))))
	*(*uint8)(unsafe.Add(a, uint32(S+bm))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(p+bm))))
	*(*uint8)(unsafe.Add(a, uint32(S+bn))) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(S+bl))) = uint8(cr)
	bo = 4
	T = at + bo
	if x&-4 != T {
		p = p - bo
		at = T
		goto G
	}
	if bj == 0 {
		goto F
	}
	bp = T ^ -1 + as
	bq = T
	goto D
v:
	A = z
	goto w
x:
	base.MemoryCopy(m, y+e, d+6+(U-z), A)
	goto y
z:
	bv = f - q
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, q+e, bv, L+base.I64_extend_i32_s(q))
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aA = 0
	aB = cD
	aC = 0
	a2 = ah + base.I64_extend_i32_s(bv)
	a3 = L + base.I64_extend_i32_s(f)
	goto A
o:
	b2 = base.I64_extend_i32_s(f)
	aD = V
	aE = W
	aF = X
	n = bx
	a4 = ai
	a5 = aj
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(o) <= 127 {
		goto I
	}
	if uint32(o) <= 16383 {
		goto J
	}
	h = d + 6
	j = base.I64_extend_i32_s(o)
	if uint64(j) <= 72057594037927935 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(j)
	aN = base.I32_wrap_i64(j)
	l = 128
	cQ = int32(uint32(aN)>>8) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(cQ)
	cR = int32(uint32(aN)>>15) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(cR)
	cS = int32(uint32(aN)>>22) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(cS)
	cT = base.I32_wrap_i64(int64(uint64(j)>>29)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cT)
	cU = base.I32_wrap_i64(int64(uint64(j)>>36)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(cU)
	cV = base.I32_wrap_i64(int64(uint64(j)>>43)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(cV)
	cW = base.I32_wrap_i64(int64(uint64(j)>>50)) | l
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cW)
	cX = base.I32_wrap_i64(int64(uint64(j)>>57)) | l
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cX)
	aO = 9
L:
	if aO <= 0 {
		aT = aD
		aU = aE
		ac = o
		aV = aF
		a9 = a4
		ba = a5
		goto M
	}
	ab = aO
e:
	D = aD
	E = ab
	aP = aE
	s = aF
	ak = a4
	N = a5
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto O
	}
	bN = D
	bO = aP
	bP = s
	b4 = ak
	b5 = N
P:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = bN
	aU = bO
	ac = c2
	aV = bP
	a9 = b4
	ba = b5
M:
	if ac <= 0 {
		ad = aT
		ae = aU
		af = aV
		am = a9
		an = ba
		goto f
	}
	G = aT
	H = ac
	aW = aU
	t = aV
	al = a9
	O = ba
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != 0 {
		ad = G
		ae = aW
		af = t
		am = al
		an = O
		goto f
	}
	bQ = f - G
	if H < bQ {
		goto R
	}
	I = bQ
S:
	if I != 0 {
		goto T
	}
U:
	bR = G + I
	if f == bR {
		goto V
	}
	aX = bR
	aY = 0
	aZ = t
	bb = al
	bc = O
W:
	bT = H - I
	if 0 < bT {
		G = aX
		H = bT
		aW = aY
		t = aZ
		al = bb
		O = bc
		goto Q
	}
	ad = aX
	ae = aY
	af = aZ
	am = bb
	an = bc
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c7 == 0 {
		goto X
	}
Y:
	if by != 0 {
		aD = ad
		aE = ae
		aF = af
		n = by
		a4 = am
		a5 = an
		goto H
	}
	u = ad
	ag = ae
	J = af
	P = am
	Q = an
	goto p
I:
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(o)
	ab = 1
	goto e
J:
	cF = o & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(cF)
	cG = int32(uint32(o)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cG)
	ab = 2
	goto e
K:
	cH = m.G0
	B = cH - 16
	a6 = j
	C = 1
	aG = B + 3
	Y = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = base.I32_wrap_i64(a6) | 128
	*(*uint8)(unsafe.Add(a, uint32(Y+(B+6)))) = uint8(cI)
	aH = 1
	aI = Y + aH
	b3 = int64(uint64(a6) >> 7)
	if b3 != 0 {
		a6 = b3
		C = C + aH
		aG = aG + aH
		Y = aI
		goto Z
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	cK = cJ & 127
	*(*uint8)(unsafe.Add(a, uint32(B)+6)) = uint8(cK)
	bz = C & 3
	bA = 0
	if 4 <= uint32(C) {
		goto aa
	}
	bF = Y
	bG = bA
ab:
	aK = h + bG
	aL = B + 6 + bF
	bH = bz
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(cP)
	aM = 1
	bI = bH - aM
	if bI != 0 {
		aK = aK + aM
		aL = aL - aM
		bH = bI
		goto ac
	}
ad:
	aO = aI
	goto L
aa:
	r = aG
	aJ = bA
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = h + aJ
	bB = 3
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r+bB))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cL)
	bC = 1
	bD = 2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r+bD))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bC))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+bC))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bD))) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bB))) = uint8(cO)
	bE = 4
	aa = aJ + bE
	if C&-4 != aa {
		r = r - bE
		aJ = aa
		goto ae
	}
	if bz == 0 {
		goto ad
	}
	bF = aa ^ -1 + aI
	bG = aa
	goto ab
O:
	bJ = f - D
	if E < bJ {
		goto af
	}
	F = bJ
ag:
	if F != 0 {
		goto ah
	}
ai:
	bK = D + F
	if f == bK {
		goto aj
	}
	aQ = bK
	aR = 0
	aS = s
	a7 = ak
	a8 = N
ak:
	bM = E - F
	if 0 < bM {
		D = aQ
		E = bM
		aP = aR
		s = aS
		ak = a7
		N = a8
		goto N
	}
	bN = aQ
	bO = aR
	bP = aS
	b4 = a7
	b5 = a8
	goto P
af:
	F = E
	goto ag
ah:
	base.MemoryCopy(m, D+e, d+6+(ab-E), F)
	goto ai
aj:
	bL = f - s
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, s+e, bL, N+base.I64_extend_i32_s(s))
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aQ = 0
	aR = c0
	aS = 0
	a7 = ak + base.I64_extend_i32_s(bL)
	a8 = N + b2
	goto ak
R:
	I = H
	goto S
T:
	base.MemoryCopy(m, G+e, n+8+(ac-H), I)
	goto U
V:
	bS = f - t
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	m.StepsLeft = b - 1
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, t+e, bS, O+base.I64_extend_i32_s(t))
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aX = 0
	aY = c5
	aZ = 0
	bb = al + base.I64_extend_i32_s(bS)
	bc = O + b2
	goto W
X:
	c8 = *(*int32)(unsafe.Add(a, _consts[121]))
	if c8 != 0 {
		goto al
	}
am:
	dg = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto Y
al:
	c9 = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 46129364
	dd = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = dd - da
	de = 46129400
	df = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = df - 1
	goto am
q:
	if e == 0 {
		goto an
	}
	if J < u {
		goto ao
	}
	bW = 0
	b6 = P
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q + base.I64_extend_i32_s(u)
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dx + b6
	bX = bW
	goto r
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = Q + base.I64_extend_i32_s(u)
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dw + P
	K = 0
	goto b
ao:
	bV = u - J
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, J+e, bV, Q+base.I64_extend_i32_s(J))
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bW = dk
	b6 = P + base.I64_extend_i32_u(bV)
	goto ap
s:
	dn = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = 46129364
	dr = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = dr - do
	ds = 46129400
	dt = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = dt - 1
	goto t
}
func Fn22045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, r, f, s, t, q, ag, K, ah, ai, L, N, aj, ak, g, A int32
	var O, al, am, an, c, ao, P, ap, aq, ar, Q, as, at, au, av, aw int32
	var B, ax, ay, az, aA, C, u, R, aB, S, aC, T, U, aD, h, D int32
	var aE, d, aF, V, aG, aH, aI, W, aJ, aK, aL, aM, aN, E, aO, aP int32
	var aQ, aR, F, v, X, aS, aT, e, aU, Y, aV, aW, aX, Z, aY, aa int32
	var aZ, a0, a1, j, w, a2, i, G, ab, ac, ad, a3, a4, x, a5, a6 int32
	var a7, H, a8, a9, ba, bb, I, y, ae, bc, J, z, k, bd, be, bf int32
	var af, bg, bh, bi int32
	var l, n, o int64
	_ = bg
	p = 0
	r = m.G0
	f = r + -64
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn22078(m, t, l4, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l5 != 0 {
		goto i
	}
	L = p
j:
	if q != 0 {
		goto k
	}
l:
	if l2 != 0 {
		goto m
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s)+43)))
	if U == 2 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn21377(m, aT, 52)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	aV = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(aV)
	aW = 76
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+140))
	if Y < Z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Z
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8976897, r+-48)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	if U == 1 {
		goto o
	}
	aa = 13
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a0 = Fn21889(m, aZ, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = a0
	w = aa
b:
	if l3 == 0 {
		J = j
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a2 <= 0 {
		J = j
		goto d
	}
	i = j
	G = l3 + 8
	ab = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if ac != 0 {
		goto r
	}
	x = 0
s:
	if i == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a8 <= H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	I = i + H<<4
	*(*int32)(unsafe.Add(a, uint32(I+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(I+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(I+8))) = x
	y = i
e:
	ae = ab + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae < bc {
		i = y
		G = G + 16
		ab = ae
		goto q
	}
	J = y
d:
	z = 0
	m.StepsLeft = b - 1
	k = Fn21880(m, l0, J, q, L, z, z, z, 276955136, z)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if k != 0 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 0
	if l2 != 0 {
		goto x
	}
	af = -1
y:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = af
	m.StepsLeft = b - 1
	bg = Fn21876(m, l0, k, r+-28)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if k != 0 {
		goto z
	}
f:
	m.G0 = f - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	K = 0
	m.StepsLeft = b - 1
	ah = Fn21947(m, t, l5, K, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = ah
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -1
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = aj - 1
	goto l
m:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if ak == 0 {
		goto A
	}
	g = 0
	A = p
	O = p
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+A))))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn21377(m, an, 52)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c != 0 {
		goto C
	}
D:
	if g == 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ax <= B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	C = g + B<<4
	*(*int32)(unsafe.Add(a, uint32(C+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(C+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(C+8))) = c
	u = g
g:
	R = O + 1
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if uint32(R) < uint32(aB) {
		g = u
		A = A + 2
		O = R
		goto B
	}
	S = u
G:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+43)))
	if aC == 1 {
		goto H
	}
	T = 13
I:
	j = S
	w = T
	goto b
A:
	S = 0
	goto G
C:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	ap = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(ap)
	aq = 76
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+140))
	if Q <= P {
		goto J
	}
K:
	at = am + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(at)
	goto D
J:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8976897, r+-32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto K
E:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	av = Fn21889(m, au, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = av
	goto g
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	az = Fn21958(m, ay, g, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = az
	goto g
H:
	T = 12
	goto I
n:
	aD = int32(*(*int16)(unsafe.Add(a, uint32(s)+34)))
	if aD <= 0 {
		goto L
	}
	h = 0
	D = p
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn21377(m, aE, 52)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d != 0 {
		goto N
	}
O:
	if h == 0 {
		goto P
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aO <= E {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	F = h + E<<4
	*(*int32)(unsafe.Add(a, uint32(F+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(F+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(F+8))) = d
	v = h
h:
	X = D + 1
	aS = int32(*(*int16)(unsafe.Add(a, uint32(s)+34)))
	if X < aS {
		h = v
		D = X
		goto M
	}
	j = v
	w = 12
	goto b
L:
	j = 0
	w = 12
	goto b
N:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	aG = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aG)
	aH = 76
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(aI)+140))
	if W <= V {
		goto R
	}
S:
	aK = D + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(aK)
	goto O
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8976897, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto S
P:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aM = Fn21889(m, aL, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	v = aM
	goto h
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aQ = Fn21958(m, aP, h, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = aQ
	goto h
o:
	aa = 12
	goto p
r:
	ad = 0
	m.StepsLeft = b - 1
	a3 = Fn21947(m, t, ac, ad, ad)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = a3
	goto s
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a6 = Fn21889(m, a5, x)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	y = a6
	goto e
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ba = Fn21958(m, a9, i, x)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	y = ba
	goto e
v:
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = be | 134217728
	goto w
x:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	af = bf
	goto y
z:
	m.StepsLeft = b - 1
	Fn21759(m, t, k, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn22295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aj, F, ak, al, am, an, c, G, ao, ap, aq, H, ar, I, J int32
	var K, x, as, at, L, d, N, O, au, av, aw, ax, ay, h, n, r int32
	var az, aA, P, aB, aC, aD, e, y, Q, R, aE, aF, aG, s, z, aH int32
	var t, aI, aJ, aK, aL, k, aM, A, S, T, U, f, B, V, i, W int32
	var C, X, D, Y, Z, u, aN, aO, aa, aP, aQ, aR, o, ab, aS, aT int32
	var aU, aV, ac, aW, aX, aY, aZ, p, v, ad, a0, l, ae, af, a1, a2 int32
	var a3, a4, a5, j, q, w, a6, a7, ag, a8, a9, ba, g, ah, ai, bb int32
	var bc, bd int32
	var be, bf, bg int64
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = int64(*(*uint16)(unsafe.Add(a, uint32(aj)+16)))
	if int64(1)<<(uint(be)%64)&-6148914691236517206 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(F)+16)))
	if 0 <= ak {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = an
t:
	if c == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	if l1 == 1 {
		goto u
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G != 0 {
		goto v
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if u&2 == 0 {
		goto i
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aN != 1 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = aO
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0 + 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	af = 514
	if ae&af != af {
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if a1 != 1 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j = l
	q = a2
k:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if w&2 == 0 {
		goto l
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if a6 != 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g = a7
e:
	if q == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = ah + g
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bb) <= uint32(ai) {
		goto w
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if g == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, bd+ah, q, g)
c:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	al = Fn21498(m, l0, 36)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		c = al
		goto t
	}
a:
	m.StepsLeft = b
	return
u:
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
		goto b
	}
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(bf) <= uint64(bg+1) {
		goto x
	}
	I = 1
y:
	J = I + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K + x
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = 44
	*(*uint8)(unsafe.Add(a, uint32(K+as))) = uint8(at)
	L = J - x
	if uint32(x) < uint32(L) {
		J = L
		goto z
	}
	goto b
x:
	m.StepsLeft = b - 1
	H = Fn21371(m, c, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H <= 0 {
		goto b
	}
	I = H
	goto y
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 0 < ad {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	goto b
g:
	aX = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21373(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
m:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, _consts[125]))
	if aT == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ac = Fn21365(m, z, base.I64_extend_i32_u(aS<<2))
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if ac != 0 {
		p = ac
		v = ab
		goto f
	}
	goto g
v:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	O = 514
	if N&O != O {
		goto n
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if au != 1 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = d
	n = av
o:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if r&2 == 0 {
		goto p
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if az != 1 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = aA
h:
	y = 0
	if n == y {
		s = y
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q + e
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aE) <= uint32(R) {
		goto E
	}
	if e == 0 {
		s = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	if e == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, aG+Q, n, e)
r:
	s = e
q:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aH == s {
		goto F
	}
	t = c + 32
	if z != 0 {
		ab = t
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, _consts[125]))
	if aJ == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	k = Fn21363(m, base.I64_extend_i32_u(aI<<2+4))
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A < 2 {
		p = k
		v = t
		goto f
	}
	S = A - 1
	T = 7
	U = S & T
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(T) <= uint32(A-2) {
		goto I
	}
	X = E
J:
	D = k + X<<2
	Y = U
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	Z = Y - 1
	if Z != 0 {
		D = D + 4
		Y = Z
		goto K
	}
	p = k
	v = t
	goto f
n:
	if N&1 != 0 {
		h = d
		n = 0
		goto o
	}
	m.StepsLeft = b - 1
	aw = Fn21370(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = ay
	n = aw
	goto o
p:
	if r&16 != 0 {
		goto L
	}
	if r&1 != 0 {
		e = 0
		goto h
	}
	m.StepsLeft = b - 1
	aC = Fn21476(m, h, 1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto h
L:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r&1024 == 0 {
		e = P
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	e = aB + P
	goto h
E:
	m.StepsLeft = b - 1
	Fn21367(m, c, n, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto r
F:
	if z == 0 {
		goto b
	}
	ab = c + 32
	goto m
G:
	m.StepsLeft = b - 1
	aK = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	goto H
I:
	B = 0
	V = E
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = k + B
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i+28))) = f
	*(*int32)(unsafe.Add(a, uint32(i+24))) = f
	*(*int32)(unsafe.Add(a, uint32(i+20))) = f
	*(*int32)(unsafe.Add(a, uint32(i+16))) = f
	*(*int32)(unsafe.Add(a, uint32(i+12))) = f
	W = 8
	*(*int32)(unsafe.Add(a, uint32(i+W))) = f
	*(*int32)(unsafe.Add(a, uint32(i+4))) = f
	C = V + W
	if S&-8 != C {
		B = B + 32
		V = C
		goto M
	}
	if U == 0 {
		p = k
		v = t
		goto f
	}
	X = C
	goto J
i:
	if u&16 != 0 {
		goto N
	}
	if u&1 != 0 {
		o = 0
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn21476(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = aQ
	goto d
N:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u&1024 == 0 {
		o = aa
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	o = aP + aa
	goto d
C:
	m.StepsLeft = b - 1
	aU = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto g
	}
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(p+ad<<2-4))) = s
	goto B
j:
	if ae&1 != 0 {
		j = l
		q = 0
		goto k
	}
	m.StepsLeft = b - 1
	a3 = Fn21370(m, l, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = a5
	q = a3
	goto k
l:
	if w&16 != 0 {
		goto O
	}
	if w&1 != 0 {
		g = 0
		goto e
	}
	m.StepsLeft = b - 1
	a9 = Fn21476(m, j, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = a9
	goto e
O:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w&1024 == 0 {
		g = ag
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	g = a8 + ag
	goto e
w:
	m.StepsLeft = b - 1
	Fn21367(m, c, q, g)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn22313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, am, c, an, d, j, Q, R, ao, ap, aq, ar, e, k, S, T int32
	var as, at, au, av, l, f, A, aw, ax, U, n, ay, az, aA, aB, B int32
	var o, V, W, aC, aD, aE, aF, p, g, C, aG, aH, X, q, aI, aJ int32
	var aK, aL, aM, t, Y, D, aN, aO, E, aP, aQ, aR, aS, Z, aT, aa int32
	var aU, aV, aW, ab, ac, aX, F, ad, ae, aY, af, ag, G, aZ, r, H int32
	var ah, I, J, K, ai, a0, a1, aj, u, L, ak, a2, a3, v, w, a4 int32
	var a5, a6, N, a7, a8, a9, ba int32
	var x, bb, bc, h, bd, be, bf, i, y, al, z int64
	var O, P float64
	_, _ = aB, aL
	s = 0
	x = 0
	am = m.G0
	c = am - 352
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(an)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == s {
		e = s
		goto f
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	R = 514
	if Q&R != R {
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if ao != 1 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = ap
f:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		l = s
		goto g
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	T = 514
	if S&T != T {
		goto k
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if as != 1 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = at
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if A&36 != 0 {
		goto q
	}
	if A&8 != 0 {
		goto r
	}
	if A&18 == 0 {
		h = x
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aw == 0 {
		h = x
		goto b
	}
	ax = m.G0
	U = 16
	n = ax - U
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = b - 1
	aB = Fn21510(m, ay, n+8, az, aA)
	a = m.M
	b = m.StepsLeft
	bc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + U
	h = bc
b:
	bd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	B = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if o == B {
		p = B
		goto h
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	W = 514
	if V&W != W {
		goto l
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if aC != 1 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = aD
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if C&36 != 0 {
		goto s
	}
	if C&8 != 0 {
		goto t
	}
	if C&18 == 0 {
		i = x
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aG == 0 {
		i = x
		goto c
	}
	aH = m.G0
	X = 16
	q = aH - X
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	m.StepsLeft = b - 1
	aL = Fn21510(m, aI, q+8, aJ, aK)
	a = m.M
	b = m.StepsLeft
	bf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + X
	i = bf
c:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+372))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = t
	if base.B2i32(e == t)|base.B2i32(l == t) == t {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = aM
	m.G0 = c + 352
	m.StepsLeft = b
	return
j:
	if Q&1 != 0 {
		e = 0
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn21370(m, j, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		e = aq
		goto f
	}
a:
	m.StepsLeft = b
	return
k:
	if S&1 != 0 {
		l = s
		goto g
	}
	m.StepsLeft = b - 1
	au = Fn21370(m, k, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
	goto g
q:
	bb = *(*int64)(unsafe.Add(a, uint32(f)))
	h = bb
	goto b
r:
	O = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(O, float64(-9.223372036854775e+18)) != 0 {
		goto w
	}
	if base.F64_gt(O, float64(9.223372036854775e+18)) != 0 {
		goto x
	}
	h = base.I64_trunc_sat_f64_s(O)
	goto b
w:
	h = int64(-9223372036854775807 - 1)
	goto b
x:
	h = 9223372036854775807
	goto b
l:
	if V&1 != 0 {
		p = B
		goto h
	}
	m.StepsLeft = b - 1
	aE = Fn21370(m, o, 1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = aE
	goto h
s:
	be = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	i = be
	goto c
t:
	P = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(P, float64(-9.223372036854775e+18)) != 0 {
		goto y
	}
	if base.F64_gt(P, float64(9.223372036854775e+18)) != 0 {
		goto z
	}
	i = base.I64_trunc_sat_f64_s(P)
	goto c
y:
	i = int64(-9223372036854775807 - 1)
	goto c
z:
	i = 9223372036854775807
	goto c
u:
	y = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if base.I32_wrap_i64(i) != 0 {
		goto A
	}
B:
	Y = 0
	D = c + 48
	m.StepsLeft = b - 1
	aN = Fn22302(m, D, e, d, l, base.I32_wrap_i64(h))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		N = Y
		goto m
	}
	al = bd & 67108864
	if al != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if E == 0 {
		goto i
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+43)))
	if aP != 2 {
		goto i
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.StepsLeft = b - 1
	Fn21970(m, D, aQ, c+12)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Z = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	N = base.B2i32(aS == Z) | base.B2i32(aT == Z)
m:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
	if N|base.B2i32(p == 0)|base.B2i32(y&268435457 == 1) != 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn22308(m, l0, p, a7, a8, c+48)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	Fn22309(m, c+48)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto v
A:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y & -1610612737
	goto B
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if aa == 0 {
		goto d
	}
	if al == 0 {
		goto C
	}
	ab = aa
D:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if ac == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = aX + 12
	ad = -1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad + 1
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac != aY {
		F = F + 16
		ad = ae
		goto F
	}
	af = ae
G:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = ag - 1
	if ag <= 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = G
	H = aZ + G<<4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah == 0 {
		goto o
	}
	I = ah
	J = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == ai {
		goto K
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[126]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[126]))))
	if a0 != a1 {
		goto o
	}
L:
	aj = 1
	I = I + aj
	J = J + aj
	goto J
d:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
	goto n
C:
	m.StepsLeft = b - 1
	aU = Fn22305(m, c+48)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		N = Y
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+324))
	ab = aW
	goto D
E:
	af = -32768
	goto G
e:
	if v != af {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if a4&144 != 0 {
		goto M
	}
	a6 = 4
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(w))) = 1
	goto d
H:
	v = G
	goto e
N:
	v = -1
	goto e
o:
	if r != 0 {
		goto p
	}
	u = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[127]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u+e))))
	if L == ak {
		goto P
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[126]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[126]))))
	if a2 != a3 {
		goto p
	}
Q:
	u = u + 1
	goto O
K:
	if K != 0 {
		goto L
	}
	v = r
	goto e
p:
	if 0 < r {
		r = r - 1
		H = H - 16
		goto I
	}
	goto N
P:
	if L != 0 {
		goto Q
	}
	v = 0
	goto e
M:
	m.StepsLeft = b - 1
	Fn21417(m, w, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22926(m *base.Module, l0 int32, l1 int32) {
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
	Fn691(m, am, ap, 0, an, ao)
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
	bE = Fn22927(m, h+12, B)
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
	bH = Fn4769(m, x, O)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bI = Fn4769(m, O, x)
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
	Fn690(m, ac, 2)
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
	af = Fn708(m, A, 1)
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
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if aq != 0 {
		goto M
	}
N:
	ar = 0
	m.StepsLeft = b - 1
	Fn4521(m, ar, 8459948, ar)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto a
M:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bj = *(*int32)(unsafe.Add(a, _consts[128]))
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
	a4 = Fn4429(m, c)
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
	ct = Fn23700(m, z+16, j+16, a8)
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
	p = Fn4447(m, c, b3)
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
	Fn3256(m, b9, c, ca, l1, 1, h+16, a0, a0)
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
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto a
X:
	bY = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	bZ = Fn524(m, bY, 8593378, 0)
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
	aA = Fn4554(m, az+88, bt)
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
	bm = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	bn = Fn524(m, bm, 8505451, 0)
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
	bC = Fn23700(m, w+16, i+16, aG)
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
	bx = Fn4536(m, i)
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
	Fn4481(m, g)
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
	aR = Fn4429(m, o)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[129]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+R)))
	aS = bR
	goto aq
ar:
	bT = *(*int32)(unsafe.Add(a, _consts[129]))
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
	Fn5026(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto h
W:
	m.StepsLeft = b - 1
	Fn4420(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto a
P:
	m.StepsLeft = b - 1
	co = Fn4536(m, j)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = cp
	goto Q
n:
	bb = 0
	goto S
}
func Fn23480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	da = *(*int32)(unsafe.Add(b, _consts[102]))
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
	aP = 8919067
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
	*(*int32)(unsafe.Add(b, _consts[130])) = c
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
	J = 8866995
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
	G = 8840342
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
	A = 8556481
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
	D = 8526056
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
	x = 8847206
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
	r = 8570167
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
	u = 8638139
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
	o = 8850646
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
	k = 8816377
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
	W = 8954985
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
	Z = 8954834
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
	ac = 8951140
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
	af = 8950108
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
	ai = 8941437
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
	al = 8940855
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
	ao = 8938139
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
	ar = 8936414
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
	au = 8930688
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
	ax = 8930522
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
	aA = 8928421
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
	aD = 8928292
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
	aG = 8920718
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
	aJ = 8920612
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
	aM = 8919154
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
func Fn23512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn23744(m, h, 1000000000, ba, p, ba)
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
	br = Fn23509(m, d, l, I)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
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
