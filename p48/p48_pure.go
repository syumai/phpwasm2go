//go:build !arm64 && !amd64

package p48

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p42"
	"unsafe"
)

func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a8, b, u, g, L, V, ao, a9, ap, W, X, h, ba, aq, ar int32
	var as, at, au, bb, Y, i, N, bc, Z, bd, be, bf, av, bg, bh, v int32
	var bi, bj, aw, bk, l, aa, p, ax, ay, bl, bm, az, O, P, aA, aB int32
	var q, ab, w, aC, aD, bn, j, ac, aE, n, x, bo, Q, ad, bp, bq int32
	var br, aF, bs, bt, y, bu, bv, aG, bw, R, z, k, bx, by, bz, aH int32
	var aI, aJ, aK, e, r, ae, o, S, bA, aL, aM, bB, bC, T, af, bD int32
	var bE, bF, aN, bG, bH, A, bI, bJ, aO, bK, aP, aQ, bL, bM, ag, bN int32
	var bO, bP, ah, bQ, bR, bS, ai, bT, bU, bV, aR, bW, bX, bY, bZ, B int32
	var b0, b1, aS, b2, C, b3, b4, aT, b5, aU, D, b6, b7, aV, b8, s int32
	var aW, U, E, t, aX, b9, ca, aj, cb, cc, cd, aY, ce, cf, F, cg int32
	var ch, aZ, ci, G, cj, ck, a0, cl, a1, H, cm, cn, a2, co, cp, cq int32
	var ak, cr, cs, ct, al, cu, cv, cw, am, cx, cy, cz, a3, cA, cB, cC int32
	var cD, I, cE, cF, a4, cG, J, cH, cI, a5, cJ, a6, K, cK, cL, a7 int32
	var cM, d int32
	var an int64
	f = 0
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	g = l0 + 16
	L = f
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = l0 + L
	ao = V + 16
	if uint32(u+g) <= uint32(ao) {
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = a9 - 9
	if base.B2i32(23 < uint32(ap))|base.B2i32(int32(1)<<(uint(ap)%32)&8388639 == 0) != 0 {
		goto k
	}
	L = L + 1
	goto D
E:
	W = V + 16
	X = u - L
	h = l0 + u + 15
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(h+1) <= uint32(W) {
		goto l
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aq = ba - 9
	if base.B2i32(23 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&8388639 == 0) != 0 {
		goto l
	}
	ar = 1
	X = X - ar
	h = h - ar
	goto F
k:
	goto E
G:
	if X == 0 {
		goto m
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch as - 43 {
	case 0:
		at = f
		goto n
	default:
		Y = as
		i = W
		N = f
	case 2:
		goto H
	}
I:
	if 10 <= uint32((Y-48)&255) {
		goto J
	}
	l = h + 1
	if Y&255 != 48 {
		goto o
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((aa-48)&255) < 10 {
		goto o
	}
	if l == i+1 {
		goto m
	}
	p = aa & 255
	switch p - 71 {
	case 0, 4, 6:
		R = f
		z = i
		goto c
	case 1, 2, 3, 5, 7:
		goto p
	case 8:
		goto q
	default:
	}
	switch p - 103 {
	case 0, 4, 6:
		R = f
		z = i
		goto c
	case 1, 2, 3, 5, 7:
		goto p
	case 8:
		goto q
	default:
	}
	if p == 66 {
		goto r
	}
	ax = 16
	if p == 88 {
		O = ax
		P = 0
		goto d
	}
	if p == 98 {
		goto r
	}
	if p == 120 {
		O = ax
		P = 0
		goto d
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ay = 0
	m.StepsLeft = c - 1
	bl = Fn4498(m, ay, 8392859, b - -64)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bl
	d = ay
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
l:
	goto G
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = f
	goto b
n:
	au = V + 17
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	Y = bb
	i = au
	N = at
	goto I
H:
	at = 1
	goto n
J:
	m.StepsLeft = c - 1
	Fn5064(m, b+128, g, u)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if Z != 0 {
		goto K
	}
	av = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	m.StepsLeft = c - 1
	bg = Fn4498(m, 0, 8392762, b+96)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bg
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		d = f
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bi&64 != 0 {
		d = f
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = bj - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		d = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, v)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = c
	return 0
K:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bd)+16)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	av = bf
	goto L
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	m.StepsLeft = c - 1
	k = Fn23696(m, z, b+140, R)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if by == 68 {
		goto s
	}
	if l1 != 0 {
		goto M
	}
	aJ = 0
	if base.B2i32(k == -2147483648)&N != 0 {
		goto N
	}
	if k < 0 {
		goto s
	}
	if N != 0 {
		goto O
	}
	aK = k
P:
	e = aK
	r = aJ
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z != ae {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5064(m, b+128, g, bB)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	T = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if af != 0 {
		goto R
	}
	aN = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	m.StepsLeft = c - 1
	bG = Fn4498(m, 0, 8392762, b)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bG
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		d = T
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bI&64 != 0 {
		d = T
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		d = T
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, A)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = T
	goto b
o:
	R = f
	z = i
	goto c
d:
	aA = 2
	aB = i + aA
	if l == aB {
		goto h
	}
	q = aA
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = q + i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if uint32(l) <= uint32(ab) {
		goto U
	}
	aC = w - 9
	if base.B2i32(23 < uint32(aC))|base.B2i32(int32(1)<<(uint(aC)%32)&8388639 == 0) != 0 {
		goto V
	}
	q = q + 1
	goto T
r:
	az = 2
	O = az
	P = az
	goto d
q:
	O = 8
	P = 2
	goto d
h:
	m.StepsLeft = c - 1
	Fn5064(m, b+128, g, u)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Q = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad != 0 {
		goto W
	}
	aF = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	m.StepsLeft = c - 1
	bs = Fn4498(m, 0, 8392661, b+80)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		d = Q
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bu&64 != 0 {
		d = Q
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	aG = bv - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		d = Q
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, y)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d = Q
	goto b
i:
	if ac != 48 {
		x = j
		goto f
	}
	aE = j + i
	if l == aE+1 {
		x = j
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if uint32((n-48)&255) < 10 {
		x = j
		goto f
	}
	if n != 66 {
		goto Y
	}
Z:
	x = j + P
f:
	if x == 2 {
		R = O
		z = aB
		goto c
	}
	goto h
t:
	aD = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aD))))
	j = q + aD
	ac = bn
	goto i
V:
	switch w - 43 {
	case 0, 2:
		goto t
	default:
		j = q
		ac = w
		goto i
	}
aa:
	switch w - 43 {
	case 0, 2:
		goto t
	default:
		j = q
		ac = w
		goto i
	}
U:
	goto aa
Y:
	if base.B2i32(n == 79)|base.B2i32(n == 88)|(base.B2i32(n == 120)|base.B2i32(n == 111)) != 0 {
		goto h
	}
	if n != 98 {
		x = j
		goto f
	}
	goto Z
W:
	bp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+bp)+16)) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aF = br
	goto X
s:
	e = k
	r = 1
	goto e
M:
	if N == 0 {
		goto ab
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aH = base.B2i32(k != 1) | base.B2i32(l != bz)
	if aH != 0 {
		goto ac
	}
	aI = -1
ad:
	e = aI
	r = aH
	goto e
ab:
	e = k
	r = 0
	goto e
ac:
	aI = k
	goto ad
N:
	e = -2147483648
	r = aJ
	goto e
O:
	aK = 0 - k
	goto P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	if o != l {
		goto ae
	}
	t = e
	aX = r
af:
	if aX == 0 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5064(m, b+128, g, b9)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj != 0 {
		goto ah
	}
	aY = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	m.StepsLeft = c - 1
	ce = Fn4498(m, 0, 8392387, b+16)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G != 0 {
		goto al
	}
am:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == a1 {
		d = t
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if cm&64 != 0 {
		d = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		d = t
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, H)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d = t
	goto b
Q:
	o = ae
	S = ae - l0 - 16
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l) <= uint32(o) {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aL = bA - 9
	if base.B2i32(23 < uint32(aL))|base.B2i32(int32(1)<<(uint(aL)%32)&8388639 == 0) != 0 {
		goto u
	}
	aM = 1
	o = o + aM
	S = S + aM
	goto an
R:
	bD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(af+bD)+16)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aN = bF
	goto S
ag:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = t
	goto b
ao:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5064(m, b+128, g, cp)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak != 0 {
		goto ap
	}
aq:
	m.StepsLeft = c - 1
	Fn5064(m, b+120, g, S)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al != 0 {
		goto ar
	}
as:
	m.StepsLeft = c - 1
	Fn5064(m, b+112, h, 1)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		goto at
	}
	a3 = 0
au:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	m.StepsLeft = c - 1
	cC = Fn4498(m, 0, 8392484, b+48)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cC
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J != 0 {
		goto ax
	}
ay:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == a6 {
		d = E
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cK&64 != 0 {
		d = E
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		d = E
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, K)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	d = E
	goto b
ae:
	aP = 1073741824
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch aQ - 71 {
	case 0:
		s = aP
		goto g
	case 1, 2, 3, 5:
		goto az
	case 4:
		goto v
	case 6:
		goto w
	default:
	}
	switch aQ - 103 {
	case 0:
		s = aP
		goto g
	default:
	case 4:
		goto v
	case 6:
		goto w
	}
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn5064(m, b+128, g, bL)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ag != 0 {
		goto aA
	}
aB:
	m.StepsLeft = c - 1
	Fn5064(m, b+120, g, S)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah != 0 {
		goto aC
	}
aD:
	m.StepsLeft = c - 1
	Fn5064(m, b+112, h, 1)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai != 0 {
		goto aE
	}
	aR = 0
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	bX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	m.StepsLeft = c - 1
	bY = Fn4498(m, 0, 8392561, b+32)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C != 0 {
		goto aI
	}
aJ:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == aU {
		d = e
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if b6&64 != 0 {
		d = e
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		d = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn4982(m, D)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d = e
	goto b
g:
	if r != 0 {
		U = 1
		goto j
	}
	if l1 == 0 {
		goto aK
	}
	U = base.B2i32(uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(s))%32))) < uint32(e))
j:
	E = s * e
	if o != h {
		goto ao
	}
	t = E
	aX = U
	goto af
w:
	s = 1048576
	goto g
v:
	s = 1024
	goto g
aA:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+bN)+16)) = uint8(bO)
	goto aB
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+bQ)+16)) = uint8(bR)
	goto aD
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+bT)+16)) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aR = bV
	goto aF
aG:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if b0&64 != 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn4982(m, B)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto aH
aI:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if b3&64 != 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn4982(m, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto aJ
aK:
	aW = base.I32_ctz(s)
	if 0 < e {
		U = base.B2i32(uint32(int32(base.Ui32(int32(2147483647))>>(uint(aW)%32))) < uint32(e))
		goto j
	}
	U = base.B2i32(e < 0-int32(base.Ui32(int32(-2147483648))>>(uint(aW)%32)))
	goto j
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+cb)+16)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aY = cd
	goto ai
aj:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cg&64 != 0 {
		goto z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = ch - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn4982(m, F)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto ak
al:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cj&64 != 0 {
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	a0 = ck - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn4982(m, G)
	a = m.M
	c = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto am
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+cr)+16)) = uint8(cs)
	goto aq
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(al)+12))
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(al+cu)+16)) = uint8(cv)
	goto as
at:
	cx = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cx)+16)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a3 = cz
	goto au
av:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if cE&64 != 0 {
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = cF - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	if a4 != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn4982(m, I)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto aw
ax:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cH&64 != 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = cI - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn4982(m, J)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
}
func Fn608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l1
	m.StepsLeft = a - 1
	e = Fn607(m, l0&65535, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn1651(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	G = Fn5038(m, int32(uint32(s+aP)>>2), aP)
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
	Fn4555(m, c+276, cu, ah, ah)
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
	cI = Fn4587(m, c+276, A, t)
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
	Fn4982(m, bd)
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
	Fn4681(m, l2)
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
	aD = Fn4717(m, az)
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
	aF = Fn4723(m, i)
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
	af = Fn1653(m, l1, V+aJ, aG, F+aJ, b5, c)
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
	Fn4982(m, d)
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
	Fn4982(m, e)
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
	Fn4982(m, d)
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
	Fn4982(m, e)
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
	ae = Fn1652(m, l1, b1, F+16, b2, 1, 0)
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
	Fn23443(m, aH, 2, 8643377, aH)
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
	Fn23443(m, aS, 2, 8643377, aS)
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
	Fn4982(m, G)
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
	u = Fn4717(m, a1)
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
	Fn4614(m, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4982(m, G)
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
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Z = Fn4552(m, P, bi, x)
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
	bm = Fn4723(m, Z)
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
	cY = Fn5063(m, c+264, an, 0)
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
	Fn4982(m, B)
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
	Fn4614(m, bh)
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
	Fn4982(m, Q)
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
	c2 = Fn5063(m, c+264, ap, 0)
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
	S = Fn5035(m, h, 1, q, 24)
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
	da = Fn5063(m, c+264, ad, 0)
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
	C = Fn5030(m, q&-8+24)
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
	Fn4614(m, bI)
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
	Fn4697(m, l2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dp, n, dq, dr, b1, ds, aR, dt, du, b2, e, H, I, X, Y int32
	var c, aS, Z, aa, dv, dw, dx, dy, b3, dz, b4, dA, dB, dC, d, f int32
	var Q, h, o, p, dD, q, dE, bj, b5, dF, b6, b7, b8, g, u, dG int32
	var J, bk, am, aT, aU, dH, dI, dJ, b9, dK, bl, dL, ca, dM, dN, cb int32
	var dO, cc, dP, bm, r, cd, bn, bo, dQ, bp, ce, bq, dR, an, dS, dT int32
	var dU, dV, dW, br, cf, aV, cg, dX, bs, dY, ch, dZ, bt, ao, d0, ab int32
	var aW, d1, d2, d3, d4, bu, aX, ci, d5, d6, cj, d7, ck, ap, d8, aY int32
	var d9, cl, aZ, aq, ar, bv, cm, ea, bw, eb, ec, cn, co, cp, cq, ed int32
	var cr, cs, bx, ct, cu, cv, ee, C, ac, as, K, by, at, ef, eg, a0 int32
	var v, eh, ei, cw, au, ej, a1, ek, cx, a2, av, aw, cy, bz, cz, el int32
	var bA, em, en, cA, cB, cC, cD, a3, a4, bB, bC, L, bD, ax, a5, a6 int32
	var eo, ep, eq, cE, er, bE, es, cF, et, eu, cG, ev, cH, ew, bF, s int32
	var cI, cJ, bG, bH, ex, bI, cK, bJ, ey, ay, ez, eA, eB, eC, eD, bK int32
	var cL, a7, cM, eE, bL, eF, cN, eG, bM, az, eH, ad, eI, eJ, eK, eL int32
	var cO, cP, cQ, cR, aA, aB, cS, a8, bN, a9, cT, eM, bO, cU, cV, eN int32
	var t, D, E, N, R, aC, eO, cW, eP, eQ, cX, aD, eR, ba, eS, cY int32
	var bb, aE, aF, bP, cZ, eT, bQ, eU, eV, c0, c1, c2, c3, aG, aH, bR int32
	var bS, bT, c4, c5, c6, eW, w, x, y, z, A, c7, bU, eX, c8, c9 int32
	var da, eY, eZ, e0, db, e1, e2, bV, aI, aJ, bW, bc, bd, bX, be, e3 int32
	var F, B, ae, O, aK, bf, bg, bh, aL, aM, dc, dd, de, df, S, T int32
	var af, U, ag, V, ah, ai, l, i, j, k, P, W, aN, aj, aO, aP int32
	var dg, dh, di, bi, dj, e4, e5, dk, e6, e7, bY, dl, dm, e8, e9, fa int32
	var fb, bZ, b0, dn, aQ, fc, fd, do, ak, al int32
	G = 0
	dp = m.G0
	n = dp - 16
	m.G0 = n
	if base.B2i32(l0 == G)|base.B2i32(l1 == G) != 0 {
		ak = -1
		al = n
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b1 <= 0 {
		e = G
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aR = m.T0[ds].(func(*base.Module, int32) int32)(m, b1<<2)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	if aR == 0 {
		goto V
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = du << 2
	if b2 == 0 {
		e = aR
		goto x
	}
	base.MemoryFill(m, aR, int32(0), b2)
	e = aR
x:
	H = G
	I = G
	X = 0
	Y = G
	c = dr
	aS = G
	Z = G
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if c == aa {
		goto X
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	if dv != 0 {
		goto Y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if dw == 2 {
		l = H
		i = I
		j = aa
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	if e != 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dx <= X {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = dy + X*20
	dz = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if dz < 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	dA = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if dA != 0 {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if dB <= 0 {
		F = H
		B = I
		ae = Y
		O = Z
		goto k
	}
o:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dC <= X {
		goto Z
	}
	d = H
	f = I
	Q = X
	h = Y
	o = aS
	p = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = dD + Q*20
	dE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dE < 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 <= bj {
		goto ab
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		goto ac
	}
	u = l1 + o
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dG != 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eK != 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 < eL {
		goto y
	}
	w = d
	x = f
	y = h
	z = o
	A = p
e:
	c7 = 1
	bU = Q + c7
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bU < eX {
		d = w
		f = x
		Q = bU
		h = y
		o = z
		p = A
		goto aa
	}
	bV = c7
	aI = w
	aJ = x
	bW = bU
	bc = aa
	bd = y
	bX = z
	be = A
z:
	if bW == 0 {
		goto ae
	}
af:
	if bV == 0 {
		l = aI
		i = aJ
		j = bc
		k = c
		goto a
	}
	F = aI
	B = aJ
	ae = bd
	O = be
k:
	if ae <= 0 {
		goto ag
	}
	aK = ae - 1
	bf = B + aK<<4
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bf)))
	aM = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dc <= aM {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if dd == 0 {
		goto ah
	}
	if e == 0 {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	de = dc << 2
	if de == 0 {
		S = F
		T = B
		af = bg
		U = aM
		ag = aK
		V = aL
		ah = bh
		ai = O
		goto g
	}
	base.MemoryCopy(m, e, dd, de)
	S = F
	T = B
	af = bg
	U = aM
	ag = aK
	V = aL
	ah = bh
	ai = O
g:
	if U == 0 {
		H = S
		I = T
		X = af
		Y = ag
		c = V
		aS = ah
		Z = ai
		goto W
	}
	l = S
	i = T
	j = U
	k = V
a:
	if i == 0 {
		bZ = j
		b0 = e
		dn = k
		aQ = n
		goto ai
	}
	P = l
	W = i
	aN = j
	aj = e
	aO = k
	aP = n
l:
	dg = 0
	if base.B2i32(aj == dg)|base.B2i32(P <= dg) != 0 {
		goto p
	}
	dh = 0
	if P != 1 {
		goto aj
	}
	dl = dh
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(W+dl<<4)+12))
	if dm == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, dm)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
p:
	fa = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[fa].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	bZ = aN
	b0 = aj
	dn = aO
	aQ = aP
ai:
	if dn == 0 {
		goto al
	}
	if b0 != 0 {
		goto am
	}
an:
	do = 1
	switch bZ + do {
	case 0:
		goto ao
	case 1:
		ak = do
		al = aQ
		goto f
	default:
	}
	ak = bZ
	al = aQ
f:
	m.G0 = al + 16
	m.StepsLeft = b
	return ak
b:
	m.StepsLeft = b
	return 0
V:
	ak = -5
	al = n
	goto f
ap:
	l = aG
	i = aH
	j = -4
	k = c
	goto a
X:
	l = H
	i = I
	j = aa
	k = 0
	goto a
A:
	goto ap
B:
	S = aG
	T = aH
	af = db
	U = aa
	ag = bR
	V = e0
	ah = df
	ai = bS
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1
	goto o
Z:
	bV = 1
	aI = H
	aJ = I
	bW = X
	bc = aa
	bd = Y
	bX = aS
	be = Z
	goto z
q:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+eZ<<2)))
	db = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e1 == db {
		df = N
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = e2 + N
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(e+da<<2))) = 0
	goto q
aq:
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 1193046 <= uint32(c9) {
		goto q
	}
	da = c9
	goto C
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 1193046 <= uint32(c8) {
		goto q
	}
	if e != 0 {
		da = c8
		goto C
	}
	l = aG
	i = aH
	j = -4
	k = c
	goto a
h:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if eO != 1 {
		goto as
	}
at:
	if 10000000 < R {
		goto au
	}
	if E < t {
		goto av
	}
	if t <= 0 {
		goto aw
	}
	if 134217727 < uint32(t) {
		goto ax
	}
	cX = 1
	aD = int32(uint32(t+cX)>>(uint(cX)%32)) + t
ay:
	eR = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	ba = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, D, aD<<4)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if ba == 0 {
		goto az
	}
	cY = (aD - E) << 4
	if cY == 0 {
		bb = aD
		aE = ba
		goto D
	}
	base.MemoryFill(m, ba+E<<4, int32(0), cY)
	bb = aD
	aE = ba
D:
	aF = aE + E<<4
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bP <= 0 {
		goto E
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if cZ != 0 {
		goto aA
	}
	eT = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bQ = m.T0[eT].(func(*base.Module, int32) int32)(m, bP<<2)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bQ
	if bQ == 0 {
		goto aB
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c0 = bQ
	c1 = eV
aC:
	c2 = c1 << 2
	if c2 == 0 {
		goto E
	}
	base.MemoryCopy(m, c0, e, c2)
E:
	c3 = 1
	aG = bb
	aH = aE
	bR = E + c3
	bS = R + c3
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bT < 0 {
		goto ar
	}
	if e == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c4 == 0 {
		goto A
	}
	c5 = e + bT<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	eW = *(*int32)(unsafe.Add(a, uint32(c4+bT<<3)+4))
	if c6 < eW {
		goto aq
	}
	w = aG
	x = aH
	y = bR
	z = N
	A = bS
	goto e
ab:
	if e == 0 {
		goto aE
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+bj<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b6 = dF + bj<<3
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b5 < b7 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if b8 < b5 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	t = d
	D = f
	E = h
	N = o
	R = p
	aC = base.B2i32(b8 != b7)
	goto h
aE:
	l = d
	i = f
	j = -4
	k = c
	goto a
F:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eM <= cS {
		goto aF
	}
	bO = 0
aG:
	if bO <= 0 {
		F = aA
		B = aB
		ae = a8
		O = a9
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 <= cU {
		goto aH
	}
aI:
	if bO != 1 {
		w = aA
		x = aB
		y = a8
		z = bN
		A = a9
		goto e
	}
	t = aA
	D = aB
	E = a8
	N = bN
	R = a9
	aC = aW
	goto h
G:
	aA = C
	aB = ac
	cS = as
	a8 = K
	bN = by
	a9 = at
	cT = 1
	goto F
H:
	l = C
	i = ac
	j = cR
	k = bu
	goto a
I:
	cR = -5
	goto H
y:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cQ
	t = d
	D = f
	E = h
	N = o
	R = p
	aC = cQ
	goto h
J:
	bV = cP
	aI = d
	aJ = f
	bW = Q
	bc = -4
	bd = h
	bX = o
	be = p
	goto z
ac:
	cP = 0
	goto J
aJ:
	cO = 0
	if cO <= ab {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	cP = cO
	goto J
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	J = n + 12
	bk = 0
	if base.B2i32(u == bk)|base.B2i32(J == bk) == bk {
		goto aK
	}
	if J == 0 {
		goto aL
	}
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
aL:
	bm = -1
K:
	r = bm
r:
	if r < 0 {
		goto aM
	}
	cd = 0
	if r <= 255 {
		goto aN
	}
	if base.B2i32(uint32(r) < 55296)|base.B2i32(uint32(r-57344) < 8190)|base.B2i32(uint32(r-65536) <= 1048575) != 0 {
		goto s
	}
	ab = -1
m:
	switch ab {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		goto aJ
	}
aK:
	am = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aT = am & 255
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 0 <= am {
		goto aQ
	}
	if aU < 2 {
		goto c
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if -65 < dH {
		goto c
	}
	if uint32(am) <= 4294967263 {
		goto aR
	}
	if aU == 2 {
		goto c
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if -65 < dJ {
		goto c
	}
	if uint32(am) <= 4294967279 {
		goto aS
	}
	if uint32(aU) < 4 {
		goto c
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	if -65 < dM {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 4
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	cb = aT<<18&1835008 | dN&63<<12
	if uint32(cb-1114112) < 4293918720 {
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	cc = 63
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	r = dO&cc | dP&cc<<6 | cb
	goto r
aQ:
	if aU <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	r = aT
	goto r
aR:
	if uint32(am) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	r = aT<<6&1984 | dI&63
	goto r
aS:
	*(*int32)(unsafe.Add(a, uint32(J))) = 3
	b9 = aT << 12 & 61440
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = b9 | dK&63<<6
	if uint32(bl) < 2048 {
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ca = bl | dL&63
	if uint32(bl) < 55296 {
		bm = ca
		goto K
	}
	if uint32(b9) < 57344 {
		goto c
	}
	bm = ca
	goto K
aM:
	l = d
	i = f
	j = -7
	k = c
	goto a
aO:
	eI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eI != 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if eJ <= 0 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	goto y
aP:
	aW = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d1 < aW {
		t = d
		D = f
		E = h
		N = o
		R = p
		aC = aW
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d2 <= 0 {
		t = d
		D = f
		E = h
		N = o
		R = p
		aC = aW
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d3+d4<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 <= aX {
		goto aT
	}
aU:
	cj = Q + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d7 <= cj {
		goto aV
	}
	if 10000000 < p {
		goto aW
	}
	if h < d {
		goto aX
	}
	if d <= 0 {
		goto aY
	}
	if 134217727 < uint32(d) {
		goto aZ
	}
	ck = 1
	ap = int32(uint32(d+ck)>>(uint(ck)%32)) + d
a0:
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	aY = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, f, ap<<4)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	if aY == 0 {
		goto a1
	}
	cl = (ap - h) << 4
	if cl == 0 {
		aZ = ap
		aq = aY
		goto L
	}
	base.MemoryFill(m, aY+h<<4, int32(0), cl)
	aZ = ap
	aq = aY
L:
	ar = aq + h<<4
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bv <= 0 {
		goto M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if cm != 0 {
		goto a2
	}
	ea = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bw = m.T0[ea].(func(*base.Module, int32) int32)(m, bv<<2)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bw
	if bw == 0 {
		goto a3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = bw
	co = ec
a4:
	cp = co << 2
	if cp == 0 {
		goto M
	}
	base.MemoryCopy(m, cn, e, cp)
M:
	cq = 1
	ed = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cr = aZ
	cs = aq
	bx = ed
	ct = h + cq
	cu = p + cq
a5:
	if 0 <= bx {
		goto a6
	}
a7:
	C = cr
	ac = cs
	as = 1
	K = ct
	by = o
	at = cu
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as == ef {
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = eg + by
	v = l1 + a0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eh == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if as < ei {
		goto a9
	}
	if 10000000 < at {
		cR = -6
		goto H
	}
	if K < C {
		goto ba
	}
	if C <= 0 {
		goto bb
	}
	if 134217727 < uint32(C) {
		goto I
	}
	cw = 1
	au = int32(uint32(C+cw)>>(uint(cw)%32)) + C
bc:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	a1 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, ac, au<<4)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	if a1 == 0 {
		goto I
	}
	cx = (au - K) << 4
	if cx == 0 {
		a2 = au
		av = a1
		goto N
	}
	base.MemoryFill(m, a1+K<<4, int32(0), cx)
	a2 = au
	av = a1
N:
	aw = av + K<<4
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bz <= cy {
		goto O
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cz != 0 {
		goto bd
	}
	el = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bA = m.T0[el].(func(*base.Module, int32) int32)(m, bz<<2)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bA
	if bA == 0 {
		goto be
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cA = bA
	cB = en
bf:
	cC = cB << 2
	if cC == 0 {
		goto O
	}
	base.MemoryCopy(m, cA, e, cC)
O:
	cD = 1
	a3 = a2
	a4 = av
	bB = K + cD
	bC = at + cD
bg:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 4
	L = n + 12
	bD = 0
	if base.B2i32(v == bD)|base.B2i32(L == bD) == bD {
		goto bh
	}
	if L == 0 {
		goto bi
	}
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
bi:
	bF = -1
P:
	s = bF
t:
	if s < 0 {
		goto bj
	}
	cI = as + 1
	cJ = 0
	if s <= 255 {
		goto bk
	}
	if base.B2i32(uint32(s) < 55296)|base.B2i32(uint32(s-57344) < 8190)|base.B2i32(uint32(s-65536) <= 1048575) != 0 {
		goto u
	}
	ad = -1
n:
	if ad == 1 {
		C = a3
		ac = a4
		as = cI
		K = bB
		by = a0
		at = bC
		goto a8
	}
	aA = a3
	aB = a4
	cS = cI
	a8 = bB
	bN = a0
	a9 = bC
	cT = ad
	goto F
bl:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ab = base.B2i32(r == d0)
	goto m
i:
	ab = ao
	goto m
s:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bn-100) < 37 {
		goto Q
	}
	switch bn - 1 {
	case 0, 3, 4:
		ao = -1
		goto i
	case 1:
		goto bl
	case 2:
		goto bm
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto Q
	default:
		bt = cd
	}
R:
	ao = bt
	goto i
aN:
	if 31 < r {
		goto s
	}
	if base.B2i32(int32(1)<<(uint(r)%32)&9728 == 0)|base.B2i32(13 < uint32(r)) != 0 {
		ao = -1
		goto i
	}
	goto s
Q:
	bs = 0
	dY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	ch = Fn5147(m, bn, r, bs, bs, dY)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dZ == bs {
		bt = ch
		goto R
	}
	bt = base.B2i32(ch == 0)
	goto R
bm:
	bo = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if dQ <= bo {
		ao = bo
		goto i
	}
	bp = bo
	ce = 0
	bq = cd
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+56))
	an = *(*int32)(unsafe.Add(a, uint32(dR+bq)))
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	dT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+16))
	m.StepsLeft = b - 1
	br = Fn5147(m, dT, r, dU, dV, dW)
	a = m.M
	b = m.StepsLeft
	switch dS {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	}
	if br == 0 {
		aV = 1
		goto v
	}
	ab = 0
	goto m
bq:
	ao = aV
	goto i
v:
	cg = ce + 1
	dX = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cg < dX {
		bp = aV
		ce = cg
		bq = bq + 4
		goto bn
	}
	goto bq
bo:
	if br != 0 {
		goto br
	}
	cf = bp
bs:
	aV = cf
	goto v
bp:
	if br == 0 {
		aV = bp
		goto v
	}
	ab = 0
	goto m
br:
	cf = 1
	goto bs
aT:
	if e == 0 {
		goto bt
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ci == 0 {
		goto bu
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e+aX<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ci+aX<<3)+4))
	if d6 <= d5 {
		w = d
		x = f
		y = h
		z = o
		A = p
		goto e
	}
	goto aU
bt:
	l = d
	i = f
	j = -4
	k = c
	goto a
bu:
	l = d
	i = f
	j = -4
	k = c
	goto a
aV:
	cr = d
	cs = f
	bx = aX
	ct = h
	cu = p
	goto a5
aW:
	l = d
	i = f
	j = -6
	k = c
	goto a
aX:
	aZ = d
	aq = f
	goto L
aY:
	ap = 4
	goto a0
aZ:
	l = d
	i = f
	j = -5
	k = c
	goto a
a1:
	l = d
	i = f
	j = -5
	k = c
	goto a
a2:
	cn = cm
	co = bv
	goto a4
a3:
	P = aZ
	W = aq
	aN = -5
	aj = e
	aO = c
	aP = n
	goto l
a6:
	cv = e + bx<<2
	ee = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ee + 1
	goto a7
a9:
	a3 = C
	a4 = ac
	bB = K
	bC = at
	goto bg
ba:
	a2 = C
	av = ac
	goto N
bb:
	au = 4
	goto bc
bd:
	cA = cz
	cB = bz
	goto bf
be:
	P = a2
	W = av
	aN = -5
	aj = e
	aO = bu
	aP = n
	goto l
bh:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	a5 = ax & 255
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 <= ax {
		goto bv
	}
	if a6 < 2 {
		goto d
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if -65 < eo {
		goto d
	}
	if uint32(ax) <= 4294967263 {
		goto bw
	}
	if a6 == 2 {
		goto d
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if -65 < eq {
		goto d
	}
	if uint32(ax) <= 4294967279 {
		goto bx
	}
	if uint32(a6) < 4 {
		goto d
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	if -65 < et {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 4
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	cG = a5<<18&1835008 | eu&63<<12
	if uint32(cG-1114112) < 4293918720 {
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	cH = 63
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	s = ev&cH | ew&cH<<6 | cG
	goto t
bv:
	if a6 <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	s = a5
	goto t
bw:
	if uint32(ax) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	s = a5<<6&1984 | ep&63
	goto t
bx:
	*(*int32)(unsafe.Add(a, uint32(L))) = 3
	cE = a5 << 12 & 61440
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bE = cE | er&63<<6
	if uint32(bE) < 2048 {
		goto d
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	cF = bE | es&63
	if uint32(bE) < 55296 {
		bF = cF
		goto P
	}
	if uint32(cE) < 57344 {
		goto d
	}
	bF = cF
	goto P
bj:
	l = a3
	i = a4
	j = -7
	k = c
	goto a
by:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ad = base.B2i32(s == eH)
	goto n
j:
	ad = az
	goto n
u:
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bG-100) < 37 {
		goto S
	}
	switch bG - 1 {
	case 0, 3, 4:
		az = -1
		goto j
	case 1:
		goto by
	case 2:
		goto bz
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto S
	default:
		bM = cJ
	}
T:
	az = bM
	goto j
bk:
	if 31 < s {
		goto u
	}
	if base.B2i32(int32(1)<<(uint(s)%32)&9728 == 0)|base.B2i32(13 < uint32(s)) != 0 {
		az = -1
		goto j
	}
	goto u
S:
	bL = 0
	eF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	cN = Fn5147(m, bG, s, bL, bL, eF)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if eG == bL {
		bM = cN
		goto T
	}
	bM = base.B2i32(cN == 0)
	goto T
bz:
	bH = 0
	ex = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if ex <= bH {
		az = bH
		goto j
	}
	bI = bH
	cK = 0
	bJ = cJ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(ey+bJ)))
	ez = *(*int32)(unsafe.Add(a, uint32(ay)))
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	m.StepsLeft = b - 1
	bK = Fn5147(m, eA, s, eB, eC, eD)
	a = m.M
	b = m.StepsLeft
	switch ez {
	case 0:
		goto bB
	default:
	case 2:
		goto bC
	}
	if bK == 0 {
		a7 = 1
		goto w
	}
	ad = 0
	goto n
bD:
	az = a7
	goto j
w:
	cM = cK + 1
	eE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cM < eE {
		bI = a7
		cK = cM
		bJ = bJ + 4
		goto bA
	}
	goto bD
bB:
	if bK != 0 {
		goto bE
	}
	cL = bI
bF:
	a7 = cL
	goto w
bC:
	if bK == 0 {
		a7 = bI
		goto w
	}
	ad = 0
	goto n
bE:
	cL = 1
	goto bF
aF:
	bO = cT
	goto aG
aH:
	if e != 0 {
		cV = e + cU<<2
		eN = *(*int32)(unsafe.Add(a, uint32(cV)))
		*(*int32)(unsafe.Add(a, uint32(cV))) = eN - 1
		goto aI
	}
	l = aA
	i = aB
	j = -4
	k = c
	goto a
U:
	aG = t
	aH = D
	bR = E
	bS = R
	goto aD
as:
	cW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(aC == cW)|base.B2i32(eP < cW) != 0 {
		goto U
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eQ <= Q+1 {
		goto U
	}
	goto at
au:
	l = t
	i = D
	j = -6
	k = c
	goto a
av:
	bb = t
	aE = D
	goto D
aw:
	aD = 4
	goto ay
ax:
	l = t
	i = D
	j = -5
	k = c
	goto a
az:
	l = t
	i = D
	j = -5
	k = c
	goto a
aA:
	c0 = cZ
	c1 = bP
	goto aC
aB:
	P = bb
	W = aE
	aN = -5
	aj = e
	aO = c
	aP = n
	goto l
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e3 != 0 {
		S = aI
		T = aJ
		af = 0
		U = bc
		ag = bd
		V = c
		ah = bX
		ai = be
		goto g
	}
	goto af
ag:
	l = F
	i = B
	j = -1
	k = c
	goto a
ah:
	P = F
	W = B
	aN = -4
	aj = e
	aO = aL
	aP = n
	goto l
aj:
	di = dh
	bi = W + 28
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bi-16)))
	if dj != 0 {
		goto bH
	}
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dk != 0 {
		goto bJ
	}
bK:
	bY = di + 2
	if P&-2 != bY {
		di = bY
		bi = bi + 32
		goto bG
	}
	if P&1 == 0 {
		goto p
	}
	dl = bY
	goto ak
bH:
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto b
	}
	goto bI
bJ:
	e6 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[e6].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	goto bK
al:
	ak = -4
	al = aQ
	goto f
am:
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[fc].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	goto an
ao:
	ak = 0
	al = aQ
	goto f
}
func Fn6158(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, c, u, al, am, an, bi, ao, bj, bk, ap, aq, bl, ar, as, at int32
	var au, av, w, bm, aw, x, U, i, ax, ay, bn, y, V, z, A, az int32
	var bo, bp, bq, br, bs, d, bt, bu, aA, W, X, aB, bv, aC, B, bw int32
	var Y, bx, by, bz, C, aD, bA, Z, bB, aE, bC, bD, D, E, aF, aG int32
	var aH, bE, aI, bF, bG, bH, bI, F, bJ, bK, q, bL, G, aJ, aK, aL int32
	var bM, aM, bN, bO, bP, bQ, H, bR, bS, r, bT, bU, bV, aN, aa, h int32
	var aO, bW, bX, bY, aP, I, ab, J, K, aQ, bZ, b0, b1, b2, b3, aR int32
	var e, aS, L, N, ac, O, aT, b4, b5, b6, b7, b8, b9, l, g, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, aU, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, n, j, cB, cC, aV int32
	var cD, aW, cE, cF, cG, cH, cI, aX, cJ, aY, cK, cL, cM, cN, s, cO int32
	var cP, cQ, cR, cS, o, k, cT, cU, aZ, cV, a0, cW, cX, cY, cZ, c0 int32
	var a1, c1, a2, c2, c3, c4, c5, t, c6, c7, c8, c9, da, db, a3, ad int32
	var a4, ae, dc, dd, de, a5, df, v, a6, f, a7, P, af, Q, R, a8 int32
	var dg, dh, di, dj, dk, dl, p, S, dm, dn, a9, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, ba, dy, dz, bb, ag, bc, ah, dA, dB, dC, dD int32
	var bd, ai, be, aj, dE, dF, bf, ak, bg, T, dG, dH, dI int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bj, br, bH, bP, bW, b2, b7, cm, co, cv, cF, cL, cX, c3, dd, dj
	_, _, _ = dq, dB, dH
	bh = m.G0
	c = bh - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int32)(unsafe.Add(a, uint32(u)+16))
	am = 5
	an = al + am
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = an
	bi = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bi + am
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	if ao != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bj = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = aq
	as = ap
	at = bl
B:
	au = at&255 - 9
	if int32(1)<<(uint(au)%32)&8388627 != 0 {
		goto C
	}
	av = 0
D:
	if av == 0 {
		goto E
	}
	aw = 1
F:
	x = ar
	U = aw
	i = as
	ax = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto G
	}
	y = x
	V = x
	z = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if A == 32 {
		goto g
	}
	if 2 <= uint32((A-9)&255) {
		goto I
	}
	if A != 10 {
		goto g
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = az
	bo = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bo + az
J:
	bf = z + 1
	if bf < z {
		goto K
	}
	ak = bf
L:
	bg = 1
	T = y + bg
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dG != 0 {
		y = T
		V = V + bg
		z = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	m.StepsLeft = b - 1
	dH = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	x = T
	U = 0
	ax = ak
	goto t
A:
	ar = an
	as = u
	at = ao
	goto B
a:
	m.StepsLeft = b
	return
C:
	av = base.B2i32(uint32(au) <= 23)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 9055171
	w = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 65, 3, w, w, w, w, 8524179, c+80)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = 0
	goto F
G:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	x = bn
	U = 1
	i = ay
	goto t
g:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dF + 1
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	if z < 5 {
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if bp&64 != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if 249 < bq-V {
		goto h
	}
	m.StepsLeft = b - 1
	br = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	d = Fn6138(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d == 0 {
		goto N
	}
	aA = 8958171
	if d == aA {
		goto O
	}
	if d == 0 {
		goto P
	}
	W = d
	X = aA
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aB != bv {
		goto R
	}
	aC = 1
	if aB != 0 {
		W = W + aC
		X = X + aC
		goto Q
	}
	B = 1
i:
	if B != 0 {
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if bw&2 != 0 {
		goto S
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by != 49 {
		goto u
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bz != 46 {
		goto u
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aD = 1
	m.StepsLeft = b - 1
	Fn6063(m, l0, aD, 97, aD, d, C, C, C, 9054807, c+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aE != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
V:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aG = aF - 9
	if int32(1)<<(uint(aG)%32)&8388627 != 0 {
		goto W
	}
	aH = 0
X:
	if aH == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn6139(m, l0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bL == 0 {
		r = q
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aK = aJ - 9
	if int32(1)<<(uint(aK)%32)&8388627 != 0 {
		goto aa
	}
	aL = 0
ab:
	if aL != 0 {
		r = q
		goto k
	}
	if aJ != 63 {
		goto v
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if bM != 62 {
		goto v
	}
	aM = 2
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G + aM
	bN = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bN + aM
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bO != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bP = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return
I:
	if A != 13 {
		goto M
	}
	goto g
N:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 96, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto V
O:
	B = 1
	goto i
P:
	B = 0
	goto i
R:
	B = 0
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Y = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 108, 3, d, Y, Y, Y, 9054807, c - -64)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	Z = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 108, 3, d, Z, Z, Z, 9054807, c+48)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto j
T:
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto U
W:
	aH = base.B2i32(uint32(aG) <= 23)
	goto X
Y:
	if aF != 63 {
		goto w
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if bE != 62 {
		goto w
	}
	aI = 2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = E + aI
	bF = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = bF + aI
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bG != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bH = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9036391
	F = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 65, 3, F, F, F, F, 8524179, c+16)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Z
k:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+52)))
	if bT&64 != 0 {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if 249 < bU-bV {
		goto x
	}
	aN = 0
ac:
	aa = aN
	h = r
	aO = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = aP
	ab = aP
	J = aO
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if K == 32 {
		goto l
	}
	if 2 <= uint32((K-9)&255) {
		goto af
	}
	if K != 10 {
		goto l
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aQ
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bZ + aQ
ag:
	bd = J + 1
	if bd < J {
		goto ah
	}
	ai = bd
ai:
	be = 1
	aj = I + be
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dE != 0 {
		I = aj
		ab = ab + be
		J = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aj
	aa = 0
	aO = ai
	goto y
aa:
	aL = base.B2i32(uint32(aK) <= 23)
	goto ab
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 9036391
	H = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 65, 3, H, H, H, H, 8524179, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = bS
	goto k
x:
	aN = 1
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = 1
	h = bY
	goto y
l:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dD + 1
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	if J < 5 {
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if b0&64 != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < b1-ab {
		goto m
	}
	m.StepsLeft = b - 1
	b2 = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
m:
	aR = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = aR
	N = aS
	ac = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O == 32 {
		goto n
	}
	if 2 <= uint32((O-9)&255) {
		goto am
	}
	if O != 10 {
		goto n
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aT
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b4 + aT
an:
	a3 = L + 1
	if a3 < L {
		goto ao
	}
	ad = a3
ap:
	a4 = 1
	ae = N + a4
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dc != 0 {
		L = ad
		N = ae
		ac = ac + a4
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	m.StepsLeft = b - 1
	dd = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aR = ad
	goto ak
af:
	if K != 13 {
		goto aj
	}
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	a6 = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = a7
	af = a7
	Q = a6
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R == 32 {
		goto o
	}
	if 2 <= uint32((R-9)&255) {
		goto as
	}
	if R != 10 {
		goto o
	}
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	dg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dg + a8
at:
	bb = Q + 1
	if bb < Q {
		goto au
	}
	ag = bb
av:
	bc = 1
	ah = P + bc
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dA != 0 {
		P = ah
		af = af + bc
		Q = ag
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	m.StepsLeft = b - 1
	dB = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a6 = ag
	goto aq
aw:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	v = a5
	goto d
z:
	goto aw
n:
	db = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db + 1
	goto an
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	if L < 5 {
		l = e
		goto p
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if b5&64 != 0 {
		l = e
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < b6-ac {
		l = e
		goto p
	}
	m.StepsLeft = b - 1
	b7 = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = b9
p:
	g = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ca != 115 {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cb != 116 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cc != 97 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if cd != 110 {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ce != 100 {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if cf != 97 {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if cg != 108 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if ch != 111 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ci != 110 {
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if cj != 101 {
		goto b
	}
	aU = 10
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g + aU
	ck = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ck + aU
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if cl == 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	co = Fn6107(m, l0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if cs != 61 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn6107(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	switch cz - 34 {
	case 0:
		goto aB
	default:
	case 5:
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6066(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
b:
	v = -2
	goto d
am:
	if O != 13 {
		goto ax
	}
	goto n
ay:
	m.StepsLeft = b - 1
	cm = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	v = -2
	goto d
aB:
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch cT - 110 {
	case 0:
		goto aD
	default:
	case 11:
		goto aE
	}
q:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 78, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	t = -2
e:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if c8 != 34 {
		a5 = t
		goto z
	}
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	v = t
	goto d
aC:
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch cB - 110 {
	case 0:
		goto aF
	default:
	case 11:
		goto aG
	}
r:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 78, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	s = -2
f:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if cQ != 39 {
		a5 = s
		goto z
	}
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	v = s
	goto d
aG:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cH != 101 {
		goto r
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cI != 115 {
		goto r
	}
	aX = 3
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j + aX
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cJ + aX
	aY = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if cK != 0 {
		s = aY
		goto f
	}
	m.StepsLeft = b - 1
	cL = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	s = aY
	goto f
aF:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cC != 111 {
		goto r
	}
	aV = 2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j + aV
	cD = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cD + aV
	aW = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cE != 0 {
		s = aW
		goto f
	}
	m.StepsLeft = b - 1
	cF = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	s = aW
	goto f
aE:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cZ != 101 {
		goto q
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if c0 != 115 {
		goto q
	}
	a1 = 3
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k + a1
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = c1 + a1
	a2 = 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if c2 != 0 {
		t = a2
		goto e
	}
	m.StepsLeft = b - 1
	c3 = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	t = a2
	goto e
aD:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cU != 111 {
		goto q
	}
	aZ = 2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k + aZ
	cV = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cV + aZ
	a0 = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if cW != 0 {
		t = a0
		goto e
	}
	m.StepsLeft = b - 1
	cX = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	t = a0
	goto e
ao:
	ad = 2147483647
	goto ap
o:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dz + 1
	goto at
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	if Q < 5 {
		p = f
		goto s
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if dh&64 != 0 {
		p = f
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 249 < di-af {
		p = f
		goto s
	}
	m.StepsLeft = b - 1
	dj = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = dl
s:
	S = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch dm - 62 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
aK:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < dv {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if ba == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if ba != 62 {
		goto aL
	}
	goto c
as:
	if R != 13 {
		goto aH
	}
	goto o
aI:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6071(m, l0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
aJ:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dn != 62 {
		goto aK
	}
	a9 = 2
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S + a9
	do = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = do + a9
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if dp != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dq = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto c
au:
	ag = 2147483647
	goto av
ah:
	ai = 2147483647
	goto ai
K:
	ak = 2147483647
	goto L
}
func Fn6917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	dD = Fn6916(m, l0, l1, bz, dC, l6)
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
	Fn8063(m, l)
	b = m.M
	a = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, o, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, p, 9059171, 0)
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
	Fn11758(m, n, 9059171, 0)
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
	e = Fn11754(m, U, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn11754(m, U, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11754(m, U+4, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn11754(m, U, 9059171, 0)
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
	cC = Fn6912(m, cA, A, cB)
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
	w = Fn6912(m, l2, cL, u+12)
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
	Fn11758(m, w, 9059171, 0)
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
	h = Fn11754(m, c0+4, 9059171, ac)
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
	q = Fn8066(m, l0)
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
	fa = Fn8080(m, l0, l1)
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
	dL = Fn8079(m, l0, R, dK, l6)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, b4, b4)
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
	dA = Fn6916(m, l0, l1, l2, 0, l6)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bA = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 113, bA, bA)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, cH, 8612157)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cI = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, cI, cI)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cK = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, cK, cK)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, cO, cO)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, w, 9059171, 0)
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
	be = Fn11754(m, cT, 9059171, cV)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cR = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, cR, cR)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, w, 9059171, 0)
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
	Fn11758(m, w, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cW = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, cW, cW)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, w, 9059171, 0)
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
	c4 = Fn8066(m, l0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c8 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 786691, c8, c8)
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
	eH = Fn8067(m, c9, aJ)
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
	eK = Fn8086(m, l0, q, eJ, l6)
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
	eO = Fn8085(m, l0, eM, eN, q, l6)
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
	eF = Fn8067(m, c9, eE)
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
	fc = Fn8087(m, l0, l1, l6)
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
	eT = Fn8086(m, l0, l1, l1, l6)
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
	e8 = Fn8085(m, l0, l1, l1, dh, l6)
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
	eX = Fn8087(m, l0, l1, l6)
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
	e0 = Fn8067(m, l1, dh)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612157)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dl = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 163, dl, dl)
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
	Fn11758(m, j, 9059171, 0)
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
	Fn11758(m, dq, 9059171, 0)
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
	Fn11758(m, i, 9059171, 0)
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
	Fn8064(m, dt)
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
func Fn7323(m *base.Module, l0 int32) {
	a := m.M
	var ab, V, o, bp, ac, p, ad, W, ae, af, ag, ah, ai, aj int32
	var q, f, bq, br, l, X, ak, c, al, b, r, bs, s, d, t, g int64
	var bt, n, bu, u, v, h, bv, bw, w, i, bx, O, x, j, by, bz int64
	var G, y, k, am, an, e, bA, bB, ao, ap, aq, ar, as, at, bC, bD int64
	var H, au, av, aw, ax, z, bE, bF, ay, az, aA, aB, A, aC, aD, aE int64
	var aF, bG, bH, aG, aH, aI, aJ, B, C, aK, aL, aM, aN, bI, bJ, bK int64
	var aO, aP, D, aQ, aR, aS, aT, aU, aV, E, bL, bM, bN, aW, aX, aY int64
	var aZ, bO, bP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, Y, F, P, bQ, I, bf, bR, bS, bg, Z, bT, Q, bU, bh int64
	var bi, bV, J, bj, bW, bX, bk, bl, bY, K, bZ, bm, b0, bn, b1, R int64
	var b2, b3, L, b4, b5, b6, S, b7, b8, T, b9, ca, N, cb, cc, cd int64
	var U, ce, cf, bo, aa, cg, ch, ci, cj int64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = 5
	o = 2097151
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = base.I64_extend_i32_u(int32(uint32(bp) >> 3))
	f = -683901
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	l = 16
	X = 2031616
	ak = q*f + (bq | br<<(uint(l)%64)&X)
	c = -1048576
	al = ak - c
	b = 21
	r = base.I64_extend_i32_u(int32(uint32(ab)>>(uint(V)%32))&o) + al>>(uint(b)%64)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+49)))
	s = 7
	d = 2097151
	t = int64(uint64(bs)>>(uint(s)%64)) & d
	g = -997805
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+23))
	p = 24
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	n = 8
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = 4
	v = base.I64_extend_i32_u(int32(uint32(ad)>>(uint(W)%32)) & o)
	h = 654183
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(ab)>>(uint(p)%32)))|bv<<(uint(n)%64)|bw<<(uint(l)%64))>>(uint(u)%64)) & d
	i = 136657
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+57)))
	O = 6
	x = int64(uint64(bx)>>(uint(O)%64)) & d
	j = 666643
	by = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	G = 1
	y = int64(uint64(base.I64_extend_i32_u(int32(uint32(ad)>>(uint(p)%32)))|by<<(uint(n)%64)|bz<<(uint(l)%64))>>(uint(G)%64)) & d
	k = 470296
	am = t*g + int64(uint64(base.I64_extend_i32_u(int32(uint32(ac)>>(uint(p)%32)))|bt<<(uint(n)%64)|bu<<(uint(l)%64))>>(uint(u)%64))&d + v*h + w*i + x*j + y*k
	an = am - c
	e = -2097152
	bA = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+21)))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	ao = t*k + (bA | bB<<(uint(l)%64)&X) + v*j + w*h
	ap = ao - c
	aq = base.I64_extend_i32_u(int32(uint32(ac)>>(uint(V)%32))&o) + t*h + v*k + w*g + y*j + int64(uint64(ap)>>(uint(b)%64))
	ar = aq - c
	as = r*f + am - an&e + ar>>(uint(b)%64)
	at = as - c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	H = 3
	af = 6
	au = base.I64_extend_i32_u(int32(uint32(ae)>>(uint(af)%32))&o) + q*g + x*i + y*f
	av = au - c
	aw = q*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(ae)>>(uint(p)%32)))|bC<<(uint(n)%64)|bD<<(uint(l)%64))>>(uint(H)%64)) + x*f + av>>(uint(b)%64)
	ax = aw - c
	z = ak - al&e + ax>>(uint(b)%64)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+15))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ay = base.I64_extend_i32_u(int32(uint32(ag)>>(uint(af)%32))&o) + w*j
	az = ay - c
	aA = t*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ag)>>(uint(p)%32)))|bE<<(uint(n)%64)|bF<<(uint(l)%64))>>(uint(H)%64)) + w*k + int64(uint64(az)>>(uint(b)%64))
	aB = aA - c
	A = aw - ax&e
	aC = ao - ap&17592183947264 + int64(uint64(aB)>>(uint(b)%64)) + r*g + z*i + A*f
	aD = aC - c
	aE = aq + r*i - ar&e + z*f + aD>>(uint(b)%64)
	aF = aE - c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+31))
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	aG = base.I64_extend_i32_u(int32(uint32(ah)>>(uint(W)%32))&o) + t*f + v*i + q*k + x*h + y*g
	aH = aG - c
	aI = v*f + int64(uint64(base.I64_extend_i32_u(int32(uint32(ah)>>(uint(p)%32)))|bG<<(uint(n)%64)|bH<<(uint(l)%64))>>(uint(G)%64))&d + q*h + x*g + y*i + aH>>(uint(b)%64)
	aJ = aI - c
	B = au - av&e + aJ>>(uint(b)%64)
	C = aI - aJ&e
	aK = ay - az&8796090925056 + r*k + z*h + A*g + B*i + C*f
	aL = aK - c
	aM = aA - aB&9223372036852678656 + r*h + z*g + A*i + B*f + aL>>(uint(b)%64)
	aN = aM - c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+10))
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	aO = t*i + int64(uint64(bK)>>(uint(s)%64))&d + v*g + w*f + q*j + x*k + y*h + an>>(uint(b)%64)
	aP = aO - c
	D = aG - aH&e + aP>>(uint(b)%64)
	aQ = base.I64_extend_i32_u(int32(uint32(ai)>>(uint(W)%32))&o) + z*j + A*k + B*h + C*g + D*i
	aR = aQ - c
	aS = r*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ai)>>(uint(p)%32)))|bI<<(uint(n)%64)|bJ<<(uint(l)%64))>>(uint(G)%64))&d + z*k + A*h + B*g + C*i + D*f + aR>>(uint(b)%64)
	aT = aS - c
	aU = aO - aP&e + at>>(uint(b)%64)
	aV = aU - c
	E = aV >> (uint(b) % 64)
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+7)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	aW = B*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(aj)>>(uint(p)%32)))|bM<<(uint(n)%64)|bN<<(uint(l)%64))>>(uint(u)%64))&d + C*k + D*h
	aX = aW - c
	aY = A*j + int64(uint64(bL)>>(uint(s)%64))&d + B*k + C*h + D*g + aX>>(uint(b)%64)
	aZ = aY - c
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(l0))))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	a0 = D*j + (bO | bP<<(uint(l)%64)&X)
	a1 = a0 - c
	a2 = base.I64_extend_i32_u(int32(uint32(aj)>>(uint(V)%32))&o) + C*j + D*k + a1>>(uint(b)%64)
	a3 = a2 - c
	a4 = a0 - a1&e + E*j
	a5 = E*k + a2 - a3&e + a4>>(uint(b)%64)
	a6 = E*h + aW - aX&e + a3>>(uint(b)%64) + a5>>(uint(b)%64)
	a7 = aY + E*g - aZ&e + a6>>(uint(b)%64)
	a8 = E*i + aQ - aR&e + aZ>>(uint(b)%64) + a7>>(uint(b)%64)
	a9 = aS + E*f - aT&e + a8>>(uint(b)%64)
	ba = aK - aL&e + aT>>(uint(b)%64) + a9>>(uint(b)%64)
	bb = aM - aN&e + ba>>(uint(b)%64)
	bc = aC - aD&e + aN>>(uint(b)%64) + bb>>(uint(b)%64)
	bd = aE - aF&e + bc>>(uint(b)%64)
	be = as - at&e + aF>>(uint(b)%64) + bd>>(uint(b)%64)
	Y = be>>(uint(b)%64) + (aU - aV&e)
	F = Y >> (uint(b) % 64)
	P = F*j + a4&d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	bQ = int64(uint64(P) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bQ)
	I = F*k + a5&d + P>>(uint(b)%64)
	bf = 11
	bR = int64(uint64(I) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bR)
	bS = int64(uint64(I) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bS)
	bg = 31
	Z = 5
	bT = int64(uint64(P)>>(uint(l)%64))&bg | I<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bT)
	Q = F*h + a6&d + I>>(uint(b)%64)
	bU = int64(uint64(Q) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(bU)
	bh = 1572864
	bi = 19
	bV = Q<<(uint(u)%64) | int64(uint64(I&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bV)
	J = F*g + a7&d + Q>>(uint(b)%64)
	bj = 9
	bW = int64(uint64(J) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bW)
	bX = int64(uint64(J) >> (uint(G) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bX)
	bk = 2080768
	bl = 14
	bY = J<<(uint(s)%64) | int64(uint64(Q&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bY)
	K = F*i + a8&d + J>>(uint(b)%64)
	bZ = int64(uint64(K) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bZ)
	bm = 4
	b0 = int64(uint64(K) >> (uint(bm) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(b0)
	bn = 17
	b1 = K<<(uint(bm)%64) | int64(uint64(J&1966080)>>(uint(bn)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(b1)
	R = F*f + a9&d + K>>(uint(b)%64)
	b2 = int64(uint64(R) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(b2)
	b3 = R<<(uint(G)%64) | int64(uint64(K&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(b3)
	L = ba&d + R>>(uint(b)%64)
	b4 = int64(uint64(L) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(b4)
	b5 = int64(uint64(L) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b5)
	b6 = L<<(uint(O)%64) | int64(uint64(R&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b6)
	S = bb&d + L>>(uint(b)%64)
	b7 = int64(uint64(S) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b7)
	b8 = int64(uint64(S) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(b8)
	T = bc&d + S>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(T)
	b9 = S<<(uint(H)%64) | int64(uint64(L&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(b9)
	ca = int64(uint64(T) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ca)
	N = bd&d + T>>(uint(b)%64)
	cb = int64(uint64(N) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(cb)
	cc = int64(uint64(N) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cc)
	cd = int64(uint64(T)>>(uint(l)%64))&bg | N<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(cd)
	U = be&d + N>>(uint(b)%64)
	ce = int64(uint64(U) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ce)
	cf = U<<(uint(u)%64) | int64(uint64(N&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cf)
	bo = U >> (uint(b) % 64)
	aa = bo + Y&d
	cg = int64(uint64(aa) >> (uint(bn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(cg)
	ch = int64(uint64(aa) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ch)
	ci = aa<<(uint(s)%64) | int64(uint64(U&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ci)
	cj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bo)+base.I32_wrap_i64(Y)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(cj)
	return
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, b, v, w, x, h, i, j, k, y, l, n, o, d, p, q int32
	var U, z, A, V, W, X, B, C, Y, D, Z, E, aa, ab, F, ac int32
	var ad, ae, G, H, I, J, af, K, ag, L, r, e, ah, N, O, s int32
	var t, ai, aj, ak, al, am, an, ao, f, ap, aq, ar, P, as, Q, at int32
	var R, S, g int32
	var u int64
	_ = ap
	T = m.G0
	b = T - 144
	m.G0 = b
	v = 1
	if l2 == 0 {
		g = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == 0 {
		g = v
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto k
	}
	h = -1
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = b + 16
	k = l2
	y = w
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = 0
	base.MemoryFill(m, b+40, l, int32(104))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	n = 45664496
	o = l
	d = l
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	q = -1
	U = base.B2i32(p == q)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if U == base.B2i32(z != q) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if A != -1 {
		goto o
	}
p:
	if p == q {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W == p {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != z {
		goto a
	}
f:
	B = n + o*40
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if J != 0 {
		goto t
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if K == 0 {
		goto v
	}
	m.StepsLeft = c - 1
	ag = Fn6318(m, I, K)
	a = m.M
	c = m.StepsLeft
	if ag == 0 {
		r = B
		goto d
	}
a:
	L = d + 40
	if 3440 != L {
		o = o + 1
		d = L
		goto n
	}
	e = 0
e:
	if e != 0 {
		goto w
	}
	s = 3824
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	m.StepsLeft = c - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 7, e, b+40)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if t <= 0 {
		f = t
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aj == 0 {
		f = t
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	an = Fn8436(m, l0, i, h, ak, al, am)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = an
g:
	if 0 <= f {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if Q == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn11758(m, Q, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
h:
	g = 0
c:
	m.G0 = b + 144
	m.StepsLeft = c
	return g
k:
	h = x
	goto l
z:
	g = 1
	goto c
d:
	e = r
	goto e
v:
	r = n + d
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V&A == 0 {
		goto a
	}
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if C != Y {
		goto a
	}
	r = B
	goto d
r:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	switch Z {
	case 0, 2:
	default:
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if E == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	aa = Fn6318(m, D, E)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = 0
	H = ab
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	e = n + d
	goto e
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if F == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	ad = Fn6318(m, ac, F)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = ae
	H = 0
	goto A
s:
	e = 0
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af != J {
		goto a
	}
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	N = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if N != 0 {
		goto B
	}
	O = 3824
C:
	s = O
	goto x
B:
	O = N
	goto C
b:
	m.StepsLeft = c
	return 0
D:
	R = k + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		k = R
		y = S
		goto m
	}
	goto z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	m.StepsLeft = c - 1
	ap = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 8, e, b+40)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P != 0 {
		goto E
	}
j:
	if 0 < ar {
		goto D
	}
	goto h
E:
	m.StepsLeft = c - 1
	Fn11758(m, P, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn8429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, v, w, x, y, z, i, j, k, l, n, o, f, A int32
	var B, p, q, C, D, r, s, t, E, F, G, H, I, J, u, e int32
	var g, K, L, N int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == d {
		e = d
		goto a
	}
	h = c & 2048
	if h != 0 {
		goto j
	}
k:
	if c&49648 != 0 {
		goto l
	}
m:
	if c&1536 != 0 {
		goto n
	}
o:
	if c&6 != 0 {
		goto p
	}
q:
	if c&12288 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto g
	}
b:
	if h == 0 {
		goto c
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if j == 0 {
		goto c
	}
	g = j
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	L = m.T0[g].(func(*base.Module, int32, int32) int32)(m, K, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = b
	return L
a:
	m.StepsLeft = b
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	I = Fn8171(m, l0, 2, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	u = I
t:
	e = u
	goto a
c:
	if c&49648 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if l == 0 {
		goto e
	}
	g = l
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v != 0 {
		goto r
	}
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto b
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto b
	}
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto b
	}
	goto q
e:
	if c&1536 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if o != 0 {
		g = o
		goto h
	}
i:
	if c&6 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if q == p {
		r = p
		goto u
	}
	m.StepsLeft = b - 1
	C = m.T0[q].(func(*base.Module, int32, int32) int32)(m, B, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	r = C
u:
	m.StepsLeft = b
	return r
f:
	if c&12288 == 0 {
		e = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if t == 0 {
		e = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	F = m.T0[t].(func(*base.Module, int32, int32) int32)(m, E, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return F
	}
d:
	m.StepsLeft = b
	return 0
s:
	u = 0
	goto t
}
func Fn8430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, v, w, x, y, z, i, j, k, l, n, o, p, q int32
	var g, A, B, r, s, C, D, t, E, F, G, u, e, f, H, I int32
	var J int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == d {
		e = d
		goto a
	}
	h = c & 2048
	if h != 0 {
		goto j
	}
k:
	if c&49648 != 0 {
		goto l
	}
m:
	if c&1536 != 0 {
		goto n
	}
o:
	if c&6 != 0 {
		goto p
	}
q:
	if c&12288 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto g
	}
b:
	if h == 0 {
		goto c
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if j == 0 {
		goto c
	}
	f = j
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	I = m.T0[f].(func(*base.Module, int32, int32) int32)(m, H, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	m.StepsLeft = b
	return I
a:
	m.StepsLeft = b
	return e
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	F = Fn8171(m, l0, 1, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	u = F
t:
	e = u
	goto a
c:
	if c&49648 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if l == 0 {
		goto f
	}
	f = l
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v != 0 {
		goto r
	}
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto b
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto b
	}
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto b
	}
	goto q
f:
	if c&1536 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if o != 0 {
		f = o
		goto d
	}
h:
	if c&12288 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if q != 0 {
		f = q
		goto d
	}
i:
	if c&6 == 0 {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if A == 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if s == r {
		t = r
		goto u
	}
	m.StepsLeft = b - 1
	C = m.T0[s].(func(*base.Module, int32, int32) int32)(m, B, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	t = C
u:
	m.StepsLeft = b
	return t
e:
	m.StepsLeft = b
	return 0
s:
	u = 0
	goto t
}
func Fn8432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, c, s, h, d, e, i, j, f, k, t, l, n, o, p int32
	var u, v, q int32
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if r == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8431(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto a
	}
	d = h
	e = l1 + 20
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(d == i) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j == 0 {
		goto b
	}
	f = c
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn23706(m, d, k)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto g
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto f
	}
b:
	o = 0
h:
	if o != 0 {
		goto i
	}
	m.StepsLeft = a
	return -2
c:
	q = 0
j:
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a - 1
	u = Fn8429(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		q = u
		goto j
	}
d:
	m.StepsLeft = a
	return 0
g:
	o = f
	goto h
i:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	if p != 0 {
		d = p
		e = e + 20
		goto e
	}
	goto a
	goto a
}
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, I, d, g, J, q, K, r, L, N, O, P, Q, h, R, s int32
	var S, t, T, U, V, W, X, i, Y, j, Z, e, k, aa, u, ab int32
	var v, ac, ad, ae, af, ag, f, w, x, ah, y, ai, aj, ak, al, am int32
	var c, z, l, n, A, B, o, C, an, D, E, F, G, ao, ap, H int32
	p = 0
	if base.B2i32(l0 == p)|base.B2i32(l1 == p) != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&2048 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if J == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+108))
	r = K
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+56))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto b
	}
	l = z
	n = l1 + 20
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if base.B2i32(c == A)|base.B2i32(l == A) != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto h
	}
	o = c
	C = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	an = Fn23706(m, l, C)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto o
	}
	D = o + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		o = D
		C = E
		goto n
	}
h:
	F = 0
p:
	if F != 0 {
		goto q
	}
	m.StepsLeft = b
	return -2
j:
	H = 0
r:
	m.StepsLeft = b
	return H
b:
	m.StepsLeft = b - 1
	ao = Fn8430(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = ao
	goto r
c:
	if d&49648 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if R == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+108))
	t = S
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+116))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, T, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
	goto d
k:
	r = 0
	goto l
a:
	m.StepsLeft = b
	return 0
e:
	if d&1536 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if Y == 0 {
		goto f
	}
	w = i
u:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+108))
	y = ah
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, ai, y)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
	goto d
s:
	t = 0
	goto t
f:
	if d&12288 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if Z != 0 {
		w = j
		goto u
	}
i:
	e = 0
	if d&6 == e {
		f = e
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		f = e
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if aa == 0 {
		f = e
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)+108))
	v = ab
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ac, v)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
g:
	c = f
	goto d
x:
	v = 0
	goto y
v:
	y = 0
	goto w
o:
	F = o
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G != 0 {
		l = G
		n = n + 20
		goto m
	}
	goto b
	goto b
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Z, n, aa, ab, x, ac, ad, ae, y, af, z, h, ag, ah, ai int32
	var aj, ak, al, c, am, o, e, p, A, q, d, r, s, an, B, C int32
	var ao, ap, aq, D, E, ar, F, as, G, at, au, H, av, aw, ax, I int32
	var J, K, L, ay, N, az, O, t, f, aA, aB, P, aC, Q, R, aD int32
	var aE, aF, S, u, v, aG, aH, aI, aJ, aK, aL, aM, aN, j, T, aO int32
	var aP, aQ, k, U, aR, l, V, W, aS, X, aT, aU, aV, Y, aW, w int32
	var g int64
	_ = aO
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto t
	}
	if l2&n != 0 {
		h = n
		goto i
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8437737)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 148, y, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return w
e:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8437737)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, Y, Y)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = -2
	goto d
j:
	V = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if V == 0 {
		goto e
	}
	W = -1
	if l1 != W {
		goto u
	}
k:
	m.StepsLeft = b - 1
	X = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if X != -2 {
		w = X
		goto d
	}
	goto e
i:
	if h&2048 != 0 {
		goto v
	}
w:
	if h&49648 != 0 {
		goto x
	}
y:
	if h&1536 != 0 {
		goto z
	}
A:
	if h&6 != 0 {
		goto B
	}
C:
	if h&12288 == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak == 0 {
		goto l
	}
c:
	al = m.G0
	c = al - 192
	m.G0 = c
	base.MemoryFill(m, c+88, int32(0), int32(104))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	if l1 == -1 {
		goto D
	}
	o = l1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	e = c + 48
	p = 45664496
	A = 0
	q = A
	d = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	s = -1
	an = base.B2i32(r == s)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if an == base.B2i32(B != s) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if C != -1 {
		goto G
	}
H:
	if r == s {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ap == r {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aq != B {
		goto b
	}
m:
	D = p + q*40
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E != 0 {
		goto I
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if F != 0 {
		goto J
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if K == 0 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if L != 0 {
		goto L
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if N == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	az = Fn6318(m, K, N)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		t = D
		goto f
	}
b:
	O = d + 40
	if 3440 != O {
		q = q + 1
		d = O
		goto F
	}
	f = 0
g:
	if f == 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Q == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R == aD {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R != aE {
		l = -1
		goto h
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aF
	S = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c
	if S != 0 {
		goto P
	}
	u = 3824
Q:
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, 1, f, c+88)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if v <= 0 {
		k = v
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	switch aH - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		T = v
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = T
	m.StepsLeft = b - 1
	aO = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, 2, f, c+88)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	k = aQ
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if U == 0 {
		l = k
		goto h
	}
	m.StepsLeft = b - 1
	Fn11758(m, U, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	l = k
h:
	m.G0 = c + 192
	m.StepsLeft = b
	return l
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto j
	}
	h = z
	goto i
r:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if Z != 0 {
		goto U
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8437737)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 149, x, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
l:
	if i == 0 {
		goto e
	}
	goto j
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag != 0 {
		goto c
	}
	goto w
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 0 {
		goto c
	}
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai != 0 {
		goto c
	}
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj != 0 {
		goto c
	}
	goto C
D:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = am
	goto E
f:
	f = t
	goto g
N:
	t = p + d
	goto f
G:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ao&C == 0 {
		goto b
	}
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if E != ar {
		goto b
	}
	t = D
	goto f
J:
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	switch as {
	case 0, 2:
	default:
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if G == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	at = Fn6318(m, F, G)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = 0
	J = au
V:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	f = p + d
	goto g
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if H == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	aw = Fn6318(m, av, H)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	I = ax
	J = 0
	goto V
K:
	f = 0
	goto g
L:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay != L {
		goto b
	}
	goto M
O:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8610347)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, P, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = -2
	goto h
P:
	u = S
	goto Q
q:
	if j <= 0 {
		k = j
		goto o
	}
	T = j
	goto T
S:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	aM = Fn8432(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	j = aM
	goto q
R:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	aJ = Fn8433(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = aJ
	goto q
u:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS != l1 {
		w = W
		goto d
	}
	goto k
	goto k
}
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, e, h, i, j, c, k, l, n, o, p, q, r, s, d int32
	_, _, _ = i, l, o
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn6322(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8437(m, l0, l1, l2, l3, l5, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == -2 {
		goto e
	}
	m.StepsLeft = a - 1
	o = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c <= 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q == 0 {
		d = 1
		goto b
	}
c:
	m.StepsLeft = a - 1
	r = Fn8435(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612652)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 147, e, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return -2
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	l = Fn6323(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	eC = Fn10128(m, l3, bk, c+15, l2, d, l4, l5)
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
	K = 10915808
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
	b2 = 10916064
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
	e6 = Fn10127(m, aA, dp, l4, l5)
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
	Fn6420(m, c+528, 33)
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
	fi = Fn10127(m, l3, c+528, l4, l5)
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
	Fn6420(m, c+528, 33)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c+16, 512)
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
	U = 10915808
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
	ah = 10915808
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
	c3 = 10916064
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
	ap = 10915808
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
	Fn6420(m, dp, 33)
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
func Fn11354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, as, c8, at, au, av, aw, j, ax, ay, k, c9, az, aA, l, aB int32
	var aC, n, aD, aE, o, aF, aG, p, aH, aI, aJ, q, aK, aL, b, aM int32
	var da, aN, aO, aP, r, aQ, aR, s, db, aS, aT, t, aU, aV, u, aW int32
	var aX, v, aY, aZ, w, a0, a1, a2, x, a3, a4, c, a5, dc, a6, a7 int32
	var a8, y, a9, ba, z, dd, bb, bc, A, bd, be, B, bf, bg, C, bh int32
	var bi, D, bj, bk, bl, E, bm, bn, d, bo, de, bp, bq, br, F, bs int32
	var bt, G, df, bu, bv, H, bw, bx, I, by, bz, J, bA, bB, K, bC int32
	var bD, bE, L, bF, bG, e, bH, dg, bI, bJ, bK, N, bL, bM, O, dh int32
	var bN, bO, P, bP, bQ, Q, bR, bS, R, bT, bU, S, bV, bW, bX, T int32
	var bY, bZ, f, b0, di, b1, b2, b3, U, b4, b5, V, dj, b6, b7, W int32
	var b8, b9, X, ca, cb, Y, cc, cd, Z, ce, cf, cg, aa, ch, ci, g int32
	var cj, dk, ck, cl, cm, ab, cn, co, ac, dl, cp, cq, ad, cr, cs, ae int32
	var ct, cu, af, cv, cw, ag, cx, cy, cz, ah, cA, cB, h, cC, dm, cD int32
	var cE, cF, ai, cG, cH, aj, dn, cI, cJ, ak, cK, cL, al, cM, cN, am int32
	var cO, cP, an, cQ, cR, cS, ao, cT, cU, i, cV, cW, cX, ap, cY, cZ int32
	var c0, do, dp, c1, c2, aq, c3, c4, c5, c6, c7 int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = 16
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(uint32(av) >> (uint(as) % 32))
	j = au * aw
	if j != 0 {
		ax = 16
		ay = j&65535 - int32(uint32(j)>>(uint(ax)%32))
		k = ay - int32(uint32(ay)>>(uint(ax)%32))
	} else {
		k = 1 - (aw + au)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = c9 + int32(uint32(ar)>>(uint(as)%32))
	aA = (k ^ az) & 65535
	l = at * aA
	if l != 0 {
		aB = 16
		aC = l&65535 - int32(uint32(l)>>(uint(aB)%32))
		n = aC - int32(uint32(aC)>>(uint(aB)%32))
	} else {
		n = 1 - (aA + at)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = ar & 65535
	o = aD * aE
	if o != 0 {
		aF = 16
		aG = o&65535 - int32(uint32(o)>>(uint(aF)%32))
		p = aG - int32(uint32(aG)>>(uint(aF)%32))
	} else {
		p = 1 - (aD + aE)
	}
	aH = av + c8
	aI = (n + (p ^ aH)) & 65535
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = aI * aJ
	if q != 0 {
		aK = 16
		aL = q&65535 - int32(uint32(q)>>(uint(aK)%32))
		b = aL - int32(uint32(aL)>>(uint(aK)%32))
	} else {
		b = 1 - (aJ + aI)
	}
	aM = b + n
	da = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aO = (b ^ k) & 65535
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = aO * aP
	if r != 0 {
		aQ = 16
		aR = r&65535 - int32(uint32(r)>>(uint(aQ)%32))
		s = aR - int32(uint32(aR)>>(uint(aQ)%32))
	} else {
		s = 1 - (aP + aO)
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aS = db + (aH ^ aM)
	aT = (s ^ aS) & 65535
	t = aN * aT
	if t != 0 {
		aU = 16
		aV = t&65535 - int32(uint32(t)>>(uint(aU)%32))
		u = aV - int32(uint32(aV)>>(uint(aU)%32))
	} else {
		u = 1 - (aT + aN)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = (p ^ aM) & 65535
	v = aW * aX
	if v != 0 {
		aY = 16
		aZ = v&65535 - int32(uint32(v)>>(uint(aY)%32))
		w = aZ - int32(uint32(aZ)>>(uint(aY)%32))
	} else {
		w = 1 - (aW + aX)
	}
	a0 = da + (b ^ az)
	a1 = (u + (w ^ a0)) & 65535
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	x = a1 * a2
	if x != 0 {
		a3 = 16
		a4 = x&65535 - int32(uint32(x)>>(uint(a3)%32))
		c = a4 - int32(uint32(a4)>>(uint(a3)%32))
	} else {
		c = 1 - (a2 + a1)
	}
	a5 = c + u
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	a7 = (c ^ s) & 65535
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	y = a7 * a8
	if y != 0 {
		a9 = 16
		ba = y&65535 - int32(uint32(y)>>(uint(a9)%32))
		z = ba - int32(uint32(ba)>>(uint(a9)%32))
	} else {
		z = 1 - (a8 + a7)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bb = dd + (a0 ^ a5)
	bc = (z ^ bb) & 65535
	A = a6 * bc
	if A != 0 {
		bd = 16
		be = A&65535 - int32(uint32(A)>>(uint(bd)%32))
		B = be - int32(uint32(be)>>(uint(bd)%32))
	} else {
		B = 1 - (bc + a6)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bg = (w ^ a5) & 65535
	C = bf * bg
	if C != 0 {
		bh = 16
		bi = C&65535 - int32(uint32(C)>>(uint(bh)%32))
		D = bi - int32(uint32(bi)>>(uint(bh)%32))
	} else {
		D = 1 - (bf + bg)
	}
	bj = dc + (c ^ aS)
	bk = (B + (D ^ bj)) & 65535
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	E = bk * bl
	if E != 0 {
		bm = 16
		bn = E&65535 - int32(uint32(E)>>(uint(bm)%32))
		d = bn - int32(uint32(bn)>>(uint(bm)%32))
	} else {
		d = 1 - (bl + bk)
	}
	bo = d + B
	de = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bq = (d ^ z) & 65535
	br = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	F = bq * br
	if F != 0 {
		bs = 16
		bt = F&65535 - int32(uint32(F)>>(uint(bs)%32))
		G = bt - int32(uint32(bt)>>(uint(bs)%32))
	} else {
		G = 1 - (br + bq)
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bu = df + (bj ^ bo)
	bv = (G ^ bu) & 65535
	H = bp * bv
	if H != 0 {
		bw = 16
		bx = H&65535 - int32(uint32(H)>>(uint(bw)%32))
		I = bx - int32(uint32(bx)>>(uint(bw)%32))
	} else {
		I = 1 - (bv + bp)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bz = (D ^ bo) & 65535
	J = by * bz
	if J != 0 {
		bA = 16
		bB = J&65535 - int32(uint32(J)>>(uint(bA)%32))
		K = bB - int32(uint32(bB)>>(uint(bA)%32))
	} else {
		K = 1 - (by + bz)
	}
	bC = de + (d ^ bb)
	bD = (I + (K ^ bC)) & 65535
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = bD * bE
	if L != 0 {
		bF = 16
		bG = L&65535 - int32(uint32(L)>>(uint(bF)%32))
		e = bG - int32(uint32(bG)>>(uint(bF)%32))
	} else {
		e = 1 - (bE + bD)
	}
	bH = e + I
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bJ = (e ^ G) & 65535
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	N = bJ * bK
	if N != 0 {
		bL = 16
		bM = N&65535 - int32(uint32(N)>>(uint(bL)%32))
		O = bM - int32(uint32(bM)>>(uint(bL)%32))
	} else {
		O = 1 - (bK + bJ)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bN = dh + (bC ^ bH)
	bO = (O ^ bN) & 65535
	P = bI * bO
	if P != 0 {
		bP = 16
		bQ = P&65535 - int32(uint32(P)>>(uint(bP)%32))
		Q = bQ - int32(uint32(bQ)>>(uint(bP)%32))
	} else {
		Q = 1 - (bO + bI)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	bS = (K ^ bH) & 65535
	R = bR * bS
	if R != 0 {
		bT = 16
		bU = R&65535 - int32(uint32(R)>>(uint(bT)%32))
		S = bU - int32(uint32(bU)>>(uint(bT)%32))
	} else {
		S = 1 - (bR + bS)
	}
	bV = dg + (e ^ bu)
	bW = (Q + (S ^ bV)) & 65535
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	T = bW * bX
	if T != 0 {
		bY = 16
		bZ = T&65535 - int32(uint32(T)>>(uint(bY)%32))
		f = bZ - int32(uint32(bZ)>>(uint(bY)%32))
	} else {
		f = 1 - (bX + bW)
	}
	b0 = f + Q
	di = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	b2 = (f ^ O) & 65535
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	U = b2 * b3
	if U != 0 {
		b4 = 16
		b5 = U&65535 - int32(uint32(U)>>(uint(b4)%32))
		V = b5 - int32(uint32(b5)>>(uint(b4)%32))
	} else {
		V = 1 - (b3 + b2)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	b6 = dj + (bV ^ b0)
	b7 = (V ^ b6) & 65535
	W = b1 * b7
	if W != 0 {
		b8 = 16
		b9 = W&65535 - int32(uint32(W)>>(uint(b8)%32))
		X = b9 - int32(uint32(b9)>>(uint(b8)%32))
	} else {
		X = 1 - (b7 + b1)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	cb = (S ^ b0) & 65535
	Y = ca * cb
	if Y != 0 {
		cc = 16
		cd = Y&65535 - int32(uint32(Y)>>(uint(cc)%32))
		Z = cd - int32(uint32(cd)>>(uint(cc)%32))
	} else {
		Z = 1 - (ca + cb)
	}
	ce = di + (f ^ bN)
	cf = (X + (Z ^ ce)) & 65535
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	aa = cf * cg
	if aa != 0 {
		ch = 16
		ci = aa&65535 - int32(uint32(aa)>>(uint(ch)%32))
		g = ci - int32(uint32(ci)>>(uint(ch)%32))
	} else {
		g = 1 - (cg + cf)
	}
	cj = g + X
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	cl = (g ^ V) & 65535
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	ab = cl * cm
	if ab != 0 {
		cn = 16
		co = ab&65535 - int32(uint32(ab)>>(uint(cn)%32))
		ac = co - int32(uint32(co)>>(uint(cn)%32))
	} else {
		ac = 1 - (cm + cl)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	cp = dl + (ce ^ cj)
	cq = (ac ^ cp) & 65535
	ad = ck * cq
	if ad != 0 {
		cr = 16
		cs = ad&65535 - int32(uint32(ad)>>(uint(cr)%32))
		ae = cs - int32(uint32(cs)>>(uint(cr)%32))
	} else {
		ae = 1 - (cq + ck)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	cu = (Z ^ cj) & 65535
	af = ct * cu
	if af != 0 {
		cv = 16
		cw = af&65535 - int32(uint32(af)>>(uint(cv)%32))
		ag = cw - int32(uint32(cw)>>(uint(cv)%32))
	} else {
		ag = 1 - (ct + cu)
	}
	cx = dk + (g ^ b6)
	cy = (ae + (ag ^ cx)) & 65535
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	ah = cy * cz
	if ah != 0 {
		cA = 16
		cB = ah&65535 - int32(uint32(ah)>>(uint(cA)%32))
		h = cB - int32(uint32(cB)>>(uint(cA)%32))
	} else {
		h = 1 - (cz + cy)
	}
	cC = h + ae
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	cE = (h ^ ac) & 65535
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	ai = cE * cF
	if ai != 0 {
		cG = 16
		cH = ai&65535 - int32(uint32(ai)>>(uint(cG)%32))
		aj = cH - int32(uint32(cH)>>(uint(cG)%32))
	} else {
		aj = 1 - (cF + cE)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	cI = dn + (cx ^ cC)
	cJ = (aj ^ cI) & 65535
	ak = cD * cJ
	if ak != 0 {
		cK = 16
		cL = ak&65535 - int32(uint32(ak)>>(uint(cK)%32))
		al = cL - int32(uint32(cL)>>(uint(cK)%32))
	} else {
		al = 1 - (cJ + cD)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	cN = (ag ^ cC) & 65535
	am = cM * cN
	if am != 0 {
		cO = 16
		cP = am&65535 - int32(uint32(am)>>(uint(cO)%32))
		an = cP - int32(uint32(cP)>>(uint(cO)%32))
	} else {
		an = 1 - (cM + cN)
	}
	cQ = dm + (h ^ cp)
	cR = (al + (an ^ cQ)) & 65535
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	ao = cR * cS
	if ao != 0 {
		cT = 16
		cU = ao&65535 - int32(uint32(ao)>>(uint(cT)%32))
		i = cU - int32(uint32(cU)>>(uint(cT)%32))
	} else {
		i = 1 - (cS + cR)
	}
	cV = i + al
	cW = (i ^ aj) & 65535
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	ap = cW * cX
	if ap != 0 {
		cY = 16
		cZ = ap&65535 - int32(uint32(ap)>>(uint(cY)%32))
		c0 = cZ - int32(uint32(cZ)>>(uint(cY)%32))
	} else {
		c0 = 1 - (cX + cW)
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	c2 = (an ^ cV) & 65535
	aq = c1 * c2
	if aq != 0 {
		c3 = 16
		c4 = aq&65535 - int32(uint32(aq)>>(uint(c3)%32))
		c5 = c4 - int32(uint32(c4)>>(uint(c3)%32))
	} else {
		c5 = 1 - (c2 + c1)
	}
	c6 = 65535
	c7 = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5&c6 | (do+(i^cI))<<(uint(c7)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = (dp+(cV^cQ))&c6 | c0<<(uint(c7)%32)
	return
}
func Fn12142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, K, g, d, b, i, z, A, B, C, L, j, k, D, N, l int32
	var o, O, p, E, q, r, s, F, h, P, Q, t, R, u, n, v int32
	var S, w, T, U, G, H, V, I, e, f, J, W, x int32
	y = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	d = l0
	b = y
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == -2147483648 {
		goto b
	}
	if 0 <= i {
		e = d
		f = b
		goto a
	}
	switch int32(uint32(i+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		e = d
		f = b
		goto a
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto i
	case 3, 26, 32, 60, 61, 62:
		A = b
		goto c
	case 4, 27, 28, 31:
		z = b
		goto d
	case 5:
		B = b
		goto e
	case 6:
		goto j
	case 15:
		goto k
	case 16, 17, 18, 19:
		goto l
	case 20:
		goto m
	case 23:
		goto n
	case 24:
		goto o
	case 36, 37, 39:
		goto p
	case 40, 44, 46, 48, 50:
		goto q
	default:
		x = 170
	}
f:
	m.G0 = g + 16
	m.StepsLeft = c
	return x
b:
	x = 0
	goto f
r:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = W
	goto f
a:
	J = e + 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	d = J
	b = f
	goto h
n:
	if uint32(i+2145910769) < 2 {
		goto s
	}
	I = 0
t:
	e = d + I
	f = b
	goto a
p:
	j = g + 12
	k = g + 8
	D = 0
	N = m.G0
	l = N - 16
	m.G0 = l
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o + 4
	E = p
	q = 2147483647
	r = o
	s = D
	F = D
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 4
	m.StepsLeft = c - 1
	h = Fn12153(m, j, l+12, k, l4, l2, l3)
	a = m.M
	c = m.StepsLeft
	if h < 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if R < h {
		goto w
	}
x:
	if s < h {
		goto y
	}
	u = s
z:
	if t < q {
		goto A
	}
	n = q
B:
	if h != t {
		goto C
	}
	v = F
D:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S | h
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if T<<16 == -2147418112 {
		E = w
		q = n
		r = w
		s = u
		F = v
		goto u
	}
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	U = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	if uint32(u) <= uint32(U) {
		G = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 200
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = O
G:
	H = 0
H:
	m.G0 = l + 16
	if H == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = V
	f = b
	goto a
q:
	C = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	e = C + L<<2
	f = b
	goto a
e:
	e = d + 12
	f = B
	goto a
m:
	B = b + 1
	goto e
j:
	e = d + 16
	f = b
	goto a
c:
	e = d + 8
	f = A
	goto a
l:
	A = b + 1
	goto c
d:
	e = d + 4
	f = z
	goto a
k:
	z = b + 1
	goto d
i:
	e = d
	f = b + 1
	goto a
o:
	if 0 < b {
		goto I
	}
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
I:
	e = d
	f = b - 1
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P == 0 {
		goto J
	}
K:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if Q != -1 {
		goto G
	}
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(k))) = 125
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = h
	goto x
y:
	u = h
	goto z
A:
	n = t
	goto B
C:
	v = 1
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = 1
	goto H
E:
	G = 65535
	goto g
s:
	I = 4
	goto t
}
func Fn12147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, u, d, f, v, g, q, h, i, j, r, c, w, x, k, y int32
	var l, e, n, z, o, A, B, s, t int32
	p = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f + 4
	q = g
	h = 2147483647
	i = f
	j = p
	r = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 4
	m.StepsLeft = b - 1
	c = Fn12153(m, l0, d+12, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l4)+168))
	if y < c {
		goto d
	}
e:
	if j < c {
		goto f
	}
	l = j
g:
	if k < h {
		goto h
	}
	e = h
i:
	if c != k {
		goto j
	}
	n = r
k:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z | c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if A<<16 == -2147418112 {
		q = o
		h = e
		i = o
		j = l
		r = n
		goto b
	}
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	B = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	if uint32(l) <= uint32(B) {
		s = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 200
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = v
n:
	t = 0
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if x != -1 {
		goto n
	}
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 125
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+168)) = c
	goto e
f:
	l = c
	goto g
h:
	e = k
	goto i
j:
	n = 1
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	goto o
l:
	s = 65535
	goto a
}
func Fn12153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ce, c, a4, a5, d, az, W, t, n, H, u, o, cf, e, p int32
	var ab, a6, a7, a8, cg, aA, C, D, a9, ch, ba, bb, ac, X, ci, bc int32
	var bd, be, cj, E, q, f, ad, bf, bg, bh, bi, ck, cl, cm, bj, r int32
	var s, bk, cn, ae, aB, co, af, bl, cp, ag, aC, cq, aD, bm, aE, aF int32
	var aG, bn, I, cr, cs, aH, ct, aI, ah, aJ, cu, aK, cv, cw, bo, bp int32
	var cx, ai, cy, bq, cz, aL, R, cA, cB, cC, aM, aN, aO, br, bs, bt int32
	var aP, bu, aQ, cD, cE, cF, cG, aj, cH, bv, cI, v, ak, cJ, cK, F int32
	var aR, bw, bx, g, j, al, by, bz, bA, cL, bB, w, x, bC, cM, bD int32
	var bE, am, bF, an, cN, cO, aS, bG, bH, cP, ao, cQ, J, cR, aT, cS int32
	var aU, aV, aW, bI, ap, aq, bJ, cT, cU, bK, cV, S, cW, h, k, ar int32
	var bL, bM, bN, cX, bO, y, z, bP, cY, bQ, bR, aX, bS, K, as, Y int32
	var bT, cZ, at, c0, L, c1, aY, c2, c3, c4, aZ, a0, a1, bU, au, av int32
	var bV, c5, c6, bW, c7, T, bX, c8, bY, c9, aw, Z, bZ, da, b0, b1 int32
	var a2, b2, i, l, ax, b3, b4, b5, db, b6, A, B, b7, dc, b8, b9 int32
	var ay, ca, a3, N, G, O, P, Q, U, V, cb, dd, cc, cd int32
	aa = 0
	ce = m.G0
	c = ce - 32
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5 + 1
	if a5 <= 2000 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 135
a:
	cd = -1
T:
	m.G0 = c + 32
	m.StepsLeft = b
	return cd
S:
	d = a4
	az = aa
	W = aa
	t = aa
	n = aa
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= H {
		goto V
	}
	u = 1
	o = 0
	switch int32(uint32(H+2147418112) >> 16) {
	case 0, 24:
		ca = d
		goto y
	case 1, 25, 33:
		bS = o
		goto z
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
	case 7:
		goto ab
	case 8, 21, 43, 45, 47, 49:
		P = o
		Q = o
		U = t
		V = n
		goto j
	case 9, 13:
		goto ac
	default:
	case 11, 22:
		N = u
		G = u
		O = n
		goto i
	case 14:
		goto ad
	case 15:
		goto ae
	case 16, 17, 18, 19:
		K = o
		as = 12
		goto k
	case 20:
		goto af
	case 23:
		goto ag
	case 26:
		goto ah
	case 31:
		goto ai
	case 32:
		goto A
	case 34, 35, 38:
		goto aj
	case 36, 37, 39:
		goto ak
	case 40, 44, 46, 48, 50:
		goto al
	case 41, 42:
		goto am
	case 57, 58, 59:
		aw = o
		Z = u
		goto B
	case 60, 61, 62:
		goto an
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto a
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = dd + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cc
	d = cc
	az = Q
	W = P
	t = cb
	n = Q + V
	goto U
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
j:
	cb = P + U
	if cb < 65536 {
		goto ao
	}
	goto C
h:
	P = 0
	Q = o
	U = t
	V = n
	goto j
i:
	if t^2147483647 < G {
		goto C
	}
	P = G
	Q = N
	U = t
	V = O
	goto j
o:
	N = 1
	G = a3
	O = n
	goto i
V:
	a3 = 1
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	cd = t
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 190
	goto a
am:
	b2 = 0
	i = d
	l = b2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = int32(uint32(ax) >> 16)
	switch b3 - 32768 {
	case 0:
		b6 = 0
		goto D
	case 1:
		goto aq
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto ar
	case 3:
		goto as
	default:
	case 13:
		goto at
	case 24:
		goto au
	case 25:
		goto av
	case 41, 45, 47, 49, 51:
		goto aw
	}
	if ax < 0 {
		A = i
		B = l
		goto d
	}
	b8 = i
	b9 = l
ax:
	i = b8 + 4
	l = b9
	goto ap
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	N = u
	G = u
	O = n
	goto i
B:
	bZ = 0
	if base.B2i32(W == bZ)|base.B2i32(Z == bZ) != 0 {
		goto E
	}
	da = base.I32_div_u_s(t^2147483647, W)
	if uint32(Z-1) <= uint32(da) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 65536 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = c9
	Z = bY
	goto B
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = c8
	G = bX
	O = n
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + as
	Y = c + 24
	bT = c + 28
	cZ = m.G0
	at = cZ - 16
	m.G0 = at
	c0 = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	L = c0 + K<<3
	if K <= 0 {
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if c1&32 != 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if aY&1073741824 != 0 {
		T = -1
		goto l
	}
	if 0 <= aY {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	c3 = Fn12154(m, c2, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4
	T = aY & 65535
l:
	m.G0 = at + 16
	if T < 0 {
		goto a
	}
	bX = T
	goto F
z:
	K = bS
	as = 4
	goto k
ab:
	bS = H & 65535
	goto z
af:
	K = o
	as = 16
	goto k
ad:
	K = o
	as = 4
	goto k
ae:
	h = d + 4
	k = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = int32(uint32(ar) >> 16)
	switch bL - 32768 {
	case 0:
		bO = 0
		goto G
	case 1:
		goto az
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto aA
	case 3:
		goto aB
	default:
	case 13:
		goto aC
	case 24:
		goto aD
	case 25:
		goto aE
	case 41, 45, 47, 49, 51:
		goto aF
	}
	if ar < 0 {
		y = h
		z = k
		goto e
	}
	bQ = h
	bR = k
aG:
	h = bQ + 4
	k = bR
	goto ay
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if uint32(cJ) < uint32(v) {
		goto aH
	}
	if v == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l5)+120))
	F = cK
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == -2147483648 {
		goto H
	}
	if aR&-65536 == -2147155968 {
		goto aJ
	}
	if v|-2146959360 == aR {
		goto H
	}
	bw = F
aK:
	F = bw + 4
	goto aI
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = bv
	ak = cI
	goto m
ai:
	bv = H & 65535
	goto I
W:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cF&2 != 0 {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cG&32 != 0 {
		goto c
	}
	aj = H & 65535
	if 9 < uint32(aj) {
		bv = aj
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l5+44+aj<<2)))
	v = aj
	ak = cH
	goto m
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l5)+96))
	aL = o
	R = cz
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(cA) <= uint32(aL) {
		goto J
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(R+8))))
	if cB == bq {
		goto aM
	}
aN:
	aL = aL + 1
	R = R + 12
	goto aL
X:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cx&2 != 0 {
		goto c
	}
	goto A
ak:
	af = c + 24
	bl = 0
	cp = m.G0
	ag = cp - 16
	m.G0 = ag
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = aC + 4
	bm = aD
	aE = 2147483647
	aF = aC
	aG = bl
	bn = bl
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 4
	m.StepsLeft = b - 1
	I = Fn12153(m, af, ag+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if I < 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(l5)+168))
	if ct < I {
		goto aQ
	}
aR:
	if aG < I {
		goto aS
	}
	aI = aG
aT:
	if aH < aE {
		goto aU
	}
	ah = aE
aV:
	if I != aH {
		goto aW
	}
	aJ = bn
aX:
	cu = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cu | I
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+2)))
	if cv<<16 == -2147418112 {
		bm = aK
		aE = ah
		aF = aK
		aG = aI
		bn = aJ
		goto aO
	}
	if aJ == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ah
	cw = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	if uint32(aI) <= uint32(cw) {
		bo = ah
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 200
aZ:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = cq
a0:
	bp = 0
a1:
	m.G0 = ag + 16
	if bp != 0 {
		P = o
		Q = o
		U = t
		V = n
		goto j
	}
	goto a
aj:
	bc = d + 4
	bd = c + 24
	be = 0
	cj = m.G0
	E = cj - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = be
	q = bc
	f = be
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == -2147483648 {
		goto r
	}
	if 0 <= ad {
		r = q
		s = f
		goto b
	}
	switch int32(uint32(ad+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		r = q
		s = f
		goto b
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto a3
	case 3, 26, 32, 60, 61, 62:
		bg = f
		goto L
	case 4, 27, 28, 31:
		bf = f
		goto M
	case 5:
		bh = f
		goto N
	case 6:
		goto a4
	case 15:
		goto a5
	case 16, 17, 18, 19:
		goto a6
	case 20:
		goto a7
	case 23:
		goto a8
	case 24:
		goto a9
	case 36, 37, 39:
		goto ba
	case 40, 44, 46, 48, 50:
		goto bb
	default:
		ae = 170
	}
O:
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	if ae != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	co = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	switch base.I32_rotl(co+2144075776, int32(16)) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8:
		goto bc
	case 9, 10, 11:
		goto bd
	default:
		P = 0
		Q = o
		U = t
		V = n
		goto j
	}
ag:
	X = H & 65535
	if X == 17 {
		goto be
	}
	if X == 22 {
		goto a
	}
	if 16 < uint32(X-6) {
		goto h
	}
	if X != 14 {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l5)+104))
	if ci&524288 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 136
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 16
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 12
	goto h
ac:
	e = d
	p = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(ab) >> 16)
	switch a6 - 32768 {
	case 0:
		aA = 0
		goto s
	case 1:
		goto bg
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bh
	case 3:
		goto bi
	default:
	case 13:
		goto bj
	case 24:
		goto bk
	case 25:
		goto bl
	case 41, 45, 47, 49, 51:
		goto bm
	}
	if ab < 0 {
		C = e
		D = p
		goto g
	}
	ba = e
	bb = p
bn:
	e = ba + 4
	p = bb
	goto bf
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 8
	goto h
al:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + cf<<2 + 4
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	if ac != 0 {
		N = u
		G = u
		O = n
		goto i
	}
	goto p
g:
	a9 = a6 & 32767
	if 63 < uint32(a9) {
		goto bo
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[13]))))
	ba = C + ch<<2
	bb = D
	goto bn
s:
	ac = aA
	goto t
bj:
	aA = e
	goto s
bl:
	if p == 0 {
		goto bp
	}
	C = e
	D = p - 1
	goto g
bg:
	if 1|p != 0 {
		C = e
		D = p
		goto g
	}
	aA = e
	goto s
bh:
	C = e
	D = p + 1
	goto g
bm:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = e + cg<<2
	D = p
	goto g
bk:
	a8 = ab & 65535
	if 2 <= uint32(a8-27) {
		goto bq
	}
	C = e + 8
	D = p
	goto g
bi:
	if 9 < uint32(ab&65534) {
		goto br
	}
	a7 = 0
bs:
	C = e + a7
	D = p
	goto g
br:
	a7 = 4
	goto bs
bq:
	if 1 < uint32(a8-15) {
		C = e
		D = p
		goto g
	}
	C = e + 4
	D = p
	goto g
bp:
	ac = e
	goto t
bo:
	ac = 0
	goto t
be:
	N = u
	G = 2
	O = n
	goto i
P:
	if 1 < uint32(X-15) {
		a3 = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 4
	a3 = u
	goto o
r:
	ae = 0
	goto O
bt:
	cn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ae = cn
	goto O
b:
	bk = r + 4
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bk
	q = bk
	f = s
	goto a2
a8:
	if uint32(ad+2145910769) < 2 {
		goto bu
	}
	bj = 0
bv:
	r = q + bj
	s = f
	goto b
ba:
	m.StepsLeft = b - 1
	cl = Fn12147(m, E+12, E+8, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto bt
	}
	cm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = cm
	s = f
	goto b
bb:
	bi = q + 4
	ck = *(*int32)(unsafe.Add(a, uint32(bi)))
	r = bi + ck<<2
	s = f
	goto b
N:
	r = q + 12
	s = bh
	goto b
a7:
	bh = f + 1
	goto N
a4:
	r = q + 16
	s = f
	goto b
L:
	r = q + 8
	s = bg
	goto b
a6:
	bg = f + 1
	goto L
M:
	r = q + 4
	s = bf
	goto b
a5:
	bf = f + 1
	goto M
a3:
	r = q
	s = f + 1
	goto b
a9:
	if 0 < f {
		goto bw
	}
	if bd == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = q
	goto r
bw:
	r = q
	s = f - 1
	goto b
bu:
	bj = 4
	goto bv
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 12
	goto h
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB + 4
	goto h
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cr == 0 {
		goto bx
	}
by:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if cs != -1 {
		goto a0
	}
	goto aZ
bx:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto by
aQ:
	*(*int32)(unsafe.Add(a, uint32(l5)+168)) = I
	goto aR
aS:
	aI = I
	goto aT
aU:
	ah = aH
	goto aV
aW:
	aJ = 1
	goto aX
K:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo
	bp = 1
	goto a1
aY:
	bo = 65535
	goto K
bz:
	if H&-65536 == -2145320960 {
		v = aQ
		ak = ai
		goto m
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(R+10))))
	if cD != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cE&32 == 0 {
		v = aQ
		ak = ai
		goto m
	}
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ai
	goto a
bA:
	aQ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aQ != 0 {
		goto bz
	}
	goto J
aM:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = ai + cy
	aN = cC
	aO = bq
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto bC
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if br != bs {
		goto bD
	}
	aP = 1
	aM = aM + aP
	aN = aN + aP
	aO = aO - aP
	goto bB
Q:
	if bu == 0 {
		goto bA
	}
	goto aN
bE:
	bu = bt
	goto Q
bC:
	bu = 0
	goto Q
bD:
	if uint32(bs) < uint32(br) {
		goto bF
	}
	bt = -1
bG:
	goto bE
bF:
	bt = 1
	goto bG
aH:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	bx = F + 4
	g = bx
	j = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	by = int32(uint32(al) >> 16)
	switch by - 32768 {
	case 0:
		bB = 0
		goto R
	case 1:
		goto bJ
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bK
	case 3:
		goto bL
	default:
	case 13:
		goto bM
	case 24:
		goto bN
	case 25:
		goto bO
	case 41, 45, 47, 49, 51:
		goto bP
	}
	if al < 0 {
		w = g
		x = j
		goto f
	}
	bD = g
	bE = j
bQ:
	g = bD + 4
	j = bE
	goto bI
H:
	goto bH
aJ:
	bw = F + 4
	goto aK
u:
	if am == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(uint32(F) < uint32(bF))&base.B2i32(uint32(bF) < uint32(am)) != 0 {
		goto c
	}
	an = l4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	aS = c + 12
	bG = c + 28
	bH = 16
	cP = m.G0
	ao = cP - bH
	m.G0 = ao
	cQ = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	J = cQ + v<<3
	if v <= 0 {
		goto v
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cR&32 != 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if aT&1073741824 != 0 {
		S = -1
		goto n
	}
	if 0 <= aT {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cS
	S = aT & 65535
n:
	m.G0 = ao + 16
	if 0 <= S {
		bX = S
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cW == 0 {
		goto c
	}
	goto a
f:
	bC = by & 32767
	if 63 < uint32(bC) {
		goto bT
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[13]))))
	bD = w + cM<<2
	bE = x
	goto bQ
R:
	am = bB
	goto u
bM:
	w = g
	x = j
	goto f
bO:
	if j == 0 {
		goto bU
	}
	w = g
	x = j - 1
	goto f
bJ:
	if 2|j != 0 {
		w = g
		x = j
		goto f
	}
	bB = g
	goto R
bK:
	w = g
	x = j + 1
	goto f
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = g + cL<<2
	x = j
	goto f
bN:
	bA = al & 65535
	if 2 <= uint32(bA-27) {
		goto bV
	}
	w = g + 8
	x = j
	goto f
bL:
	if 9 < uint32(al&65534) {
		goto bW
	}
	bz = 0
bX:
	w = g + bz
	x = j
	goto f
bW:
	bz = 4
	goto bX
bV:
	if 1 < uint32(bA-15) {
		w = g
		x = j
		goto f
	}
	w = g + 4
	x = j
	goto f
bU:
	am = g
	goto u
bT:
	am = 0
	goto u
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if cN == F {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)))
	an = cO
	goto bR
v:
	aU = 2147483647
	aV = -1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aW = Fn12153(m, aS, ao+12, l2, l3, c+bH, l5)
	a = m.M
	b = m.StepsLeft
	if aW < 0 {
		goto bZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bI < aU {
		goto b0
	}
	ap = aU
b1:
	if aV < aW {
		goto b2
	}
	aq = aV
b3:
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	cT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cT != -2145845248 {
		goto b4
	}
	if 0 < v {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap
	S = aq
	goto n
bZ:
	bK = -1
	if v <= 0 {
		S = bK
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cV | 1073741824
	S = bK
	goto n
b0:
	ap = bI
	goto b1
b2:
	aq = aW
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 4
	aU = ap
	aV = aq
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aq | cU | -2147483648
	goto b6
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	goto h
e:
	bP = bL & 32767
	if 63 < uint32(bP) {
		goto b7
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[13]))))
	bQ = y + cY<<2
	bR = z
	goto aG
G:
	aX = bO
	goto w
aC:
	y = h
	z = k
	goto e
aE:
	if k == 0 {
		goto b8
	}
	y = h
	z = k - 1
	goto e
az:
	if 2|k != 0 {
		y = h
		z = k
		goto e
	}
	bO = h
	goto G
aA:
	y = h
	z = k + 1
	goto e
aF:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = h + cX<<2
	z = k
	goto e
aD:
	bN = ar & 65535
	if 2 <= uint32(bN-27) {
		goto b9
	}
	y = h + 8
	z = k
	goto e
aB:
	if 9 < uint32(ar&65534) {
		goto ca
	}
	bM = 0
cb:
	y = h + bM
	z = k
	goto e
ca:
	bM = 4
	goto cb
b9:
	if 1 < uint32(bN-15) {
		y = h
		z = k
		goto e
	}
	y = h + 4
	z = k
	goto e
b8:
	aX = h
	goto w
b7:
	aX = 0
	goto w
q:
	aZ = 2147483647
	a0 = -1
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a1 = Fn12153(m, Y, at+12, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	if a1 < 0 {
		goto cd
	}
	bU = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bU < aZ {
		goto ce
	}
	au = aZ
cf:
	if a0 < a1 {
		goto cg
	}
	av = a0
ch:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if c5 != -2145845248 {
		goto ci
	}
	if 0 < K {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	T = av
	goto l
cd:
	bW = -1
	if K <= 0 {
		T = bW
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 | 1073741824
	T = bW
	goto l
ce:
	au = bU
	goto cf
cg:
	av = a1
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 4
	aZ = au
	a0 = av
	goto cc
cj:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = au
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av | c6 | -2147483648
	goto ck
E:
	if aw != 0 {
		goto cl
	}
	b0 = az
cm:
	b1 = n - b0
	if aw != 0 {
		goto cn
	}
	a2 = 0
co:
	if Z == 0 {
		goto cp
	}
	N = a2
	G = (Z - 1) * W
	O = b1
	goto i
cl:
	b0 = 0
	goto cm
cn:
	a2 = (aw - 1) * az
	goto co
cp:
	P = o
	Q = a2
	U = t - W
	V = b1
	goto j
x:
	if ay != 0 {
		ca = ay
		goto y
	}
	goto p
d:
	b7 = b3 & 32767
	if 63 < uint32(b7) {
		goto cq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[13]))))
	b8 = A + dc<<2
	b9 = B
	goto ax
D:
	ay = b6
	goto x
at:
	A = i
	B = l
	goto d
av:
	if l == 0 {
		goto cr
	}
	A = i
	B = l - 1
	goto d
aq:
	if b2|l != 0 {
		A = i
		B = l
		goto d
	}
	b6 = i
	goto D
ar:
	A = i
	B = l + 1
	goto d
aw:
	db = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = i + db<<2
	B = l
	goto d
au:
	b5 = ax & 65535
	if 2 <= uint32(b5-27) {
		goto cs
	}
	A = i + 8
	B = l
	goto d
as:
	if 9 < uint32(ax&65534) {
		goto ct
	}
	b4 = 0
cu:
	A = i + b4
	B = l
	goto d
ct:
	b4 = 4
	goto cu
cs:
	if 1 < uint32(b5-15) {
		A = i
		B = l
		goto d
	}
	A = i + 4
	B = l
	goto d
cr:
	ay = i
	goto x
cq:
	ay = 0
	goto x
}
func Fn12155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, i, D, g, E, n, F, b, c, j, s, t, u, G, v, e int32
	var f, w, H, x, y, o, I, p, q, r, z, k, l, A, J, K int32
	var B, L, h int32
	C = m.G0
	i = C - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, uint32(l7)+128))
	g = D + l5<<3
	if l5 <= 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+110)))
	if E&32 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&1073741824 != 0 {
		h = -1
		goto b
	}
	if 0 <= n {
		goto c
	}
	if l2 != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	h = n & 65535
b:
	m.G0 = i + 16
	m.StepsLeft = d
	return h
c:
	p = 2147483647
	q = -1
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	r = Fn12153(m, l0, i+12, l3, l4, l6, l7)
	a = m.M
	d = m.StepsLeft
	if r < 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z < p {
		goto j
	}
	k = p
k:
	if q < r {
		goto l
	}
	l = q
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if J != -2145845248 {
		goto n
	}
	if 0 < l5 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	h = l
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = F
	c = 0
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(uint32(j) >> 16)
	switch s - 32768 {
	case 0:
		v = 0
		goto e
	case 1:
		goto r
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto s
	case 3:
		goto t
	default:
	case 13:
		goto u
	case 24:
		goto v
	case 25:
		goto w
	case 41, 45, 47, 49, 51:
		goto x
	}
	if j < 0 {
		e = b
		f = c
		goto a
	}
	x = b
	y = c
y:
	b = x + 4
	c = y
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto g
a:
	w = s & 32767
	if 63 < uint32(w) {
		goto z
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))))
	x = e + H<<2
	y = f
	goto y
e:
	o = v
	goto d
u:
	e = b
	f = c
	goto a
w:
	if c == 0 {
		goto A
	}
	e = b
	f = c - 1
	goto a
r:
	if 2|c != 0 {
		e = b
		f = c
		goto a
	}
	v = b
	goto e
s:
	e = b
	f = c + 1
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = b + G<<2
	f = c
	goto a
v:
	u = j & 65535
	if 2 <= uint32(u-27) {
		goto B
	}
	e = b + 8
	f = c
	goto a
t:
	if 9 < uint32(j&65534) {
		goto C
	}
	t = 0
D:
	e = b + t
	f = c
	goto a
C:
	t = 4
	goto D
B:
	if 1 < uint32(u-15) {
		e = b
		f = c
		goto a
	}
	e = b + 4
	f = c
	goto a
A:
	o = b
	goto d
z:
	o = 0
	goto d
i:
	B = -1
	if l5 <= 0 {
		h = B
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L | 1073741824
	h = B
	goto b
j:
	k = z
	goto k
l:
	l = r
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 4
	p = k
	q = l
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l | K | -2147483648
	goto p
}
func Fn12223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if 14 <= cr {
		goto Z
	}
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	mZ = int32(int64(vX) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(mZ)
	es = mZ
	cs = cr + 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = cs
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(m4)
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m5 + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = (v2-aC)&7 + aC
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = 0
	yK = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(yK)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = c
	if l3 != 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aD
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eO = eN + 65280
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if 12 <= aD {
		goto ah
	}
	eP = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	aE = aD + 5
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aE
	if 12 <= aE {
		goto aj
	}
	eQ = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	aF = aE + 5
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aF
	eR = d + 65533
	if 13 <= aF {
		goto al
	}
	om = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	eS = aF + 4
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = eS
	cz = eS
	on = om
	eT = -1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[20]))))
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+wZ<<2)+2686)))
	eU = int32(int64(on) | int64(oo<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(eU)
	if 14 <= cz {
		goto ao
	}
	ou = eU
	eV = cz + 3
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = eV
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
	yf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if yf == qG {
		goto au
	}
	fE = qG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	qH = yh + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(qH+2))))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(qH))))
	if fG == 0 {
		goto aw
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[22]))))
	fJ = qQ << 2
	qR = T + fJ
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1030)))
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1028)))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	fM = int32(int64(yn) | int64(qS<<(uint(fL)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fM)
	if 16-fK < fL {
		goto ax
	}
	cE = fM
	ad = fK + fL
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = ad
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
	q9 = int32(uint32(fQ)>>7) + 11093680
aC:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9))))
	fR = ra << 2
	rb = bZ + fR
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(rb)+2)))
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(rb))))
	fT = int32(int64(q8) | int64(rc<<(uint(cF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fT)
	if 16-fS < cF {
		goto aD
	}
	fU = fT
	ae = cF + fS
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = ae
	if uint32(ra) < 4 {
		rp = ae
		goto aF
	}
	yy = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[23])))
	fV = fQ - yy
	fW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[24])))
	if 16-fW < ae {
		goto aG
	}
	yD = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(yD)
	a5 = ae + fW
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = a5
	rp = a5
aF:
	rq = fE + 3
	yE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if uint32(rq) < uint32(yE) {
		fE = rq
		goto av
	}
	cG = rp
aH:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1026)))
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(T)+1024)))
	rs = int32(int64(yF) | int64(rr<<(uint(cG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(rs)
	if 16-fX < cG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = fX + cG
aJ:
	goto G
aK:
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	eM = int32(int64(wP) | int64(eq<<(uint(cq)%32)))
	aD = cq + 3
	goto H
X:
	et = l3 + 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if 14 <= ct {
		goto aL
	}
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	wi = int32(int64(wh) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(wi)
	ng = ct + 3
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = ng
	wj = 11094192
	nh = 0
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if wk == nh {
		goto aN
	}
	eu = nh
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	ni = wm + eu
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ni+2))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ni))))
	if ew == 0 {
		goto aP
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[22]))))
	cu = nr << 2
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[25]))))
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[26]))))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	eB = int32(int64(ws) | int64(ns<<(uint(eA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(eB)
	if 16-ez < eA {
		goto aQ
	}
	cv = eB
	ab = ez + eA
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = ab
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
	nJ = int32(uint32(eF)>>7) + 11093680
aV:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ))))
	cx = nK << 2
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[27]))))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+uint32(_consts[28]))))
	eH = int32(int64(nI) | int64(nL<<(uint(cw)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(eH)
	if 16-eG < cw {
		goto aW
	}
	eI = eH
	ac = cw + eG
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = ac
	if uint32(nK) < 4 {
		nY = ac
		goto aY
	}
	wD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[23])))
	eJ = eF - wD
	eK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[24])))
	if 16-eK < ac {
		goto aZ
	}
	wI = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(wI)
	a1 = ac + eK
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = a1
	nY = a1
aY:
	nZ = eu + 3
	wJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if uint32(nZ) < uint32(wJ) {
		eu = nZ
		goto aO
	}
	cy = nY
a0:
	eL = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	n0 = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	n1 = int32(int64(wK) | int64(n0<<(uint(cy)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(n1)
	if 16-eL < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = eL + cy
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = 2461016260608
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = gd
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
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = r0 - gg
	if f4 != 0 {
		goto ba
	}
bb:
	if ag < bc {
		goto bc
	}
	cO = ag
bd:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	bj = r7
	B = cM
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 1
	gy = bj - gx
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = gy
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
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	gL = 1
	gM = sc - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = gM
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(k+gM<<(uint(ai)%32)))) = cS
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	gN = sd - gL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = gN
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
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if g8 < g9 {
		bj = g9
		B = B + g8
		goto bk
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	ha = sm - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = ha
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
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	sq = *(*int32)(unsafe.Add(a, uint32(k+sp<<(uint(cW)%32))))
	sr = 0
	*(*uint16)(unsafe.Add(a, uint32(bs+sq<<(uint(cW)%32))+2)) = uint16(sr)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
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
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = sx + hk*(c2+bu)
	if hb == 0 {
		goto L
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(hb+hh)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = sy + (c2+sz)*hk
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = 2461016260608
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = ig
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
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = s5 - ij
	if h6 != 0 {
		goto bM
	}
bN:
	if an < bB {
		goto bO
	}
	dh = an
bP:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	im = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	bI = tc
	C = df
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	iA = bI - iz
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = iA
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
	th = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	iN = 1
	iO = th - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = iO
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+iO<<(uint(ap)%32)))) = dl
	ti = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	iP = ti - iN
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = iP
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
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if ja < jb {
		bI = jb
		C = C + ja
		goto bW
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	jc = tr - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = jc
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
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	tv = *(*int32)(unsafe.Add(a, uint32(n+tu<<(uint(dp)%32))))
	tw = 0
	*(*uint16)(unsafe.Add(a, uint32(bR+tv<<(uint(dp)%32))+2)) = uint16(tw)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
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
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = tC + jm*(dv+bT)
	if jd == 0 {
		goto P
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(jd+jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = tD + (dv+tE)*jm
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = 2461016260608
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = kP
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
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = uy - kS
	if kG != 0 {
		goto cs
	}
ct:
	if aw < b3 {
		goto cu
	}
	dY = aw
cv:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	ca = uF
	D = dW
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = 1
	k9 = ca - k8
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = k9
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
	uK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	lm = 1
	ln = uK - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = ln
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+ln<<(uint(ay)%32)))) = d2
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	lo = uL - lm
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = lo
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
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if lJ < lK {
		ca = lK
		D = D + lJ
		goto cC
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	lL = uU - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = lL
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
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	uY = *(*int32)(unsafe.Add(a, uint32(p+uX<<(uint(d6)%32))))
	uZ = 0
	*(*uint16)(unsafe.Add(a, uint32(cj+uY<<(uint(d6)%32))+2)) = uint16(uZ)
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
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
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = u5 + lV*(ec+cl)
	if lM == 0 {
		goto T
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(lM+lS)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = u6 + (ec+u7)*lV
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
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = mL + 17
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if cq < 14 {
		goto aK
	}
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	mO = int32(int64(vP) | int64(eq<<(uint(cq)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(mO)
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mP + mQ
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mP+vQ))) = uint8(mO)
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mR + mQ
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(mR+vR))) = uint8(vS)
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if 1 < cN {
		gh = cN
		be = bb
		goto be
	}
	f9 = cN
	ga = bb
	goto a6
c8:
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	f7 = rV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = f7
	*(*int32)(unsafe.Add(a, uint32(l0+2908+f7<<2))) = aS
	rW = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+(l0+5208)))) = uint8(rW)
	bb = aS
	goto c9
a8:
	bd = ge
	goto a9
ba:
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(f4+gf)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = r1 - r2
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
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = sF + sG*(ak-hu)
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
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if 1 < dg {
		ik = dg
		bD = bA
		goto bQ
	}
	ib = dg
	ic = bA
	goto bI
dq:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	h9 = s0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = h9
	*(*int32)(unsafe.Add(a, uint32(l0+2908+h9<<2))) = aV
	s1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+(l0+5208)))) = uint8(s1)
	bA = aV
	goto dr
bK:
	bC = ih
	goto bL
bM:
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+ii)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = s6 - s7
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
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = tK + tL*(ar-jw)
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
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if 1 < dX {
		kT = dX
		b5 = b2
		goto cw
	}
	kL = dX
	kM = b2
	goto co
ei:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	kJ = ut + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = kJ
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kJ<<2))) = aY
	uu = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+(l0+5208)))) = uint8(uu)
	b2 = aY
	goto ej
cq:
	b4 = kQ
	goto cr
cs:
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(kG+kR)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uz - uA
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
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = vd + ve*(aA-l9)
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
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	mT = int32(int64(vT) | int64(l3<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mU + mV
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(mU+vU))) = uint8(mT)
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mW + mV
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(mW+vV))) = uint8(vW)
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	mY = int32(uint32(l3&65535) >> (uint(16-mX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(mY)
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
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(m2+vZ))) = uint8(v0)
	goto F
ac:
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, v9+wa, l1, A)
	goto ad
aL:
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	nb = int32(int64(wc) | int64(et<<(uint(ct)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nb)
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nc + nd
	wd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nc+wd))) = uint8(nb)
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ne + nd
	we = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(ne+we))) = uint8(wf)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	wg = int32(uint32(et&65535) >> (uint(16-nf) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(wg)
	ng = nf - 13
	goto aM
aN:
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	cy = wl
	goto a0
aP:
	nj = ev << 2
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[34]))))
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj)+uint32(_consts[35]))))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	nl = int32(int64(wn) | int64(nk<<(uint(ey)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nl)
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
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(no+wp))) = uint8(wq)
	np = 16
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	wr = int32(uint32(nk) >> (uint(np-nq) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(wr)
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
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(nv+wu))) = uint8(wv)
	nw = 16
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	ny = int32(uint32(ns) >> (uint(nw-nx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(ny)
	cv = ny
	ab = ez + nx - nw
	goto aR
aS:
	ww = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[36])))
	eC = ev - ww
	eD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[37])))
	if 16-eD < ab {
		goto ez
	}
	nG = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nG)
	nH = nG
	eE = ab + eD
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = eE
	cw = eE
	nI = nH
	goto aT
ez:
	nz = int32(int64(cv) | int64(eC<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nz)
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nA + nB
	wx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nA+wx))) = uint8(nz)
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nC + nB
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(nC+wy))) = uint8(wz)
	nD = 16
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	nF = int32(uint32(eC&65535) >> (uint(nD-nE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nF)
	nH = nF
	eE = nE + eD - nD
	goto eA
aU:
	nJ = eF + 11093424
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
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(nO+wB))) = uint8(wC)
	nP = 16
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	nR = int32(uint32(nL) >> (uint(nP-nQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nR)
	eI = nR
	ac = nQ + eG - nP
	goto aX
aZ:
	nS = int32(int64(eI) | int64(eJ<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(nS)
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nT + nU
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nT+wE))) = uint8(nS)
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nV + nU
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(nV+wF))) = uint8(wG)
	nW = 16
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	wH = int32(uint32(eJ&65535) >> (uint(nW-nX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(wH)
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
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(n4+wM))) = uint8(wN)
	n5 = 16
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	wO = int32(uint32(n0) >> (uint(n5-n6) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(wO)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = n6 + eL - n5
	goto a2
ah:
	n7 = int32(int64(eM) | int64(eO<<(uint(aD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(n7)
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n8 + n9
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n8+wQ))) = uint8(n7)
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oa + n9
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(oa+wR))) = uint8(wS)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	eP = int32(uint32(eO&65535) >> (uint(16-ob) % 32))
	aE = ob - 11
	goto ai
aj:
	oc = int32(int64(eP) | int64(a2<<(uint(aE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(oc)
	od = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = od + oe
	wT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(od+wT))) = uint8(oc)
	of = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = of + oe
	wU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(of+wU))) = uint8(wV)
	og = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	eQ = int32(uint32(a2&65535) >> (uint(16-og) % 32))
	aF = og - 11
	goto ak
al:
	oh = int32(int64(eQ) | int64(eR<<(uint(aF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(oh)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oi + oj
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oi+wW))) = uint8(oh)
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ok + oj
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(ok+wX))) = uint8(wY)
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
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
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(or+w1))) = uint8(w2)
	os = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	ot = int32(uint32(oo) >> (uint(16-os) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(ot)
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if w != 0 {
		goto eI
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aK
	fh = aG + 65526
	if 10 <= aK {
		goto eM
	}
	xC = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xC)
	aL = aK + 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aL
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
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	oC = a3
	cA = w3
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	oE = int32(int64(w4) | int64(oD<<(uint(cA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(oE)
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(oB)+2)))
	if 16-e2 < cA {
		goto eW
	}
	e3 = e2 + cA
eX:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = e3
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
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(oH+w6))) = uint8(w7)
	oI = 16
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	w8 = int32(uint32(oD) >> (uint(oI-oJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(w8)
	e3 = e2 + oJ - oI
	goto eX
eI:
	if e0 == w {
		goto eY
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	oL = oy + w<<2
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(oL))))
	oN = int32(int64(w9) | int64(oM<<(uint(x)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(oN)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(oL)+2)))
	if 16-e4 < x {
		goto eZ
	}
	e5 = e4 + x
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = e5
	oT = aG
	cB = e5
e1:
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	e6 = int32(int64(xe) | int64(oU<<(uint(cB)%32)))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-e7 < cB {
		goto e2
	}
	aI = e7 + cB
	e8 = e6
e3:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aI
	e9 = oT + 65533
	if 15 <= aI {
		goto e4
	}
	xm = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xm)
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
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+xb))) = uint8(xc)
	oR = 16
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xd = int32(uint32(oM) >> (uint(oR-oS) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xd)
	e5 = e4 + oS - oR
	goto e0
e2:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(e6)
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oV + oW
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oV+xf))) = uint8(e6)
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oX + oW
	xg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(oX+xg))) = uint8(xh)
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	oZ = 16
	aI = e7 + oY - oZ
	e8 = int32(uint32(oU) >> (uint(oZ-oY) % 32))
	goto e3
e4:
	o0 = int32(int64(e8) | int64(e9<<(uint(aI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(o0)
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o1 + o2
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o1+xi))) = uint8(o0)
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o3 + o2
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(o3+xj))) = uint8(xk)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xl = int32(uint32(e9&65535) >> (uint(16-o4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xl)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aJ
	fd = aG + 65534
	if 14 <= aJ {
		goto e7
	}
	xu = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xu)
	aL = aJ + 3
	goto c
e5:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fa)
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o7 + o8
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o7+xn))) = uint8(fa)
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o9 + o8
	xo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(o9+xo))) = uint8(xp)
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	pb = 16
	aJ = fb + pa - pb
	fc = int32(uint32(o6) >> (uint(pb-pa) % 32))
	goto e6
e7:
	pc = int32(int64(fc) | int64(fd<<(uint(aJ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(pc)
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pe = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pd + pe
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pd+xq))) = uint8(pc)
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pf + pe
	xr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(pf+xr))) = uint8(xs)
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xt = int32(uint32(fd&65535) >> (uint(16-pg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xt)
	aL = pg - 13
	goto c
eK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fe)
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi + pj
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pi+xv))) = uint8(fe)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pk + pj
	xw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(pk+xw))) = uint8(xx)
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	pm = 16
	aK = ff + pl - pm
	fg = int32(uint32(ph) >> (uint(pm-pl) % 32))
	goto eL
eM:
	pn = int32(int64(fg) | int64(fh<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(pn)
	po = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = po + pp
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(po+xy))) = uint8(pn)
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pq + pp
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(pq+xz))) = uint8(xA)
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xB = int32(uint32(fh&65535) >> (uint(16-pr) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xB)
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if y != 0 {
		goto ff
	}
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aQ
	fD = aM + 65526
	if 10 <= aQ {
		goto fj
	}
	yd = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(yd)
	aR = aQ + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aR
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
	xE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	pH = a4
	cC = xE
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	pJ = int32(int64(xF) | int64(pI<<(uint(cC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(pJ)
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(pG)+2)))
	if 16-fo < cC {
		goto ft
	}
	fp = fo + cC
fu:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = fp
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
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(pM+xH))) = uint8(xI)
	pN = 16
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xJ = int32(uint32(pI) >> (uint(pN-pO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xJ)
	fp = fo + pO - pN
	goto fu
ff:
	if fm == y {
		goto fv
	}
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	pQ = pD + y<<2
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(pQ))))
	pS = int32(int64(xK) | int64(pR<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(pS)
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(pQ)+2)))
	if 16-fq < z {
		goto fw
	}
	fr = fq + z
fx:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = fr
	pY = aM
	cD = fr
fy:
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fs = int32(int64(xP) | int64(pZ<<(uint(cD)%32)))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-ft < cD {
		goto fz
	}
	aO = ft + cD
	fu = fs
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aO
	fv = pY + 65533
	if 15 <= aO {
		goto fB
	}
	xX = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xX)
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
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(pV+xM))) = uint8(xN)
	pW = 16
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xO = int32(uint32(pR) >> (uint(pW-pX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xO)
	fr = fq + pX - pW
	goto fx
fz:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fs)
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p0 + p1
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p0+xQ))) = uint8(fs)
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p2 + p1
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(p2+xR))) = uint8(xS)
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	p4 = 16
	aO = ft + p3 - p4
	fu = int32(uint32(pZ) >> (uint(p4-p3) % 32))
	goto fA
fB:
	p5 = int32(int64(fu) | int64(fv<<(uint(aO)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(p5)
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p6 + p7
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p6+xT))) = uint8(p5)
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p8 + p7
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(p8+xU))) = uint8(xV)
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	xW = int32(uint32(fv&65535) >> (uint(16-p9) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(xW)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = aP
	fz = aM + 65534
	if 14 <= aP {
		goto fE
	}
	x5 = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(x5)
	aR = aP + 3
	goto d
fC:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fw)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qd
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qc+xY))) = uint8(fw)
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qe + qd
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(qe+xZ))) = uint8(x0)
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	qg = 16
	aP = fx + qf - qg
	fy = int32(uint32(qb) >> (uint(qg-qf) % 32))
	goto fD
fE:
	qh = int32(int64(fy) | int64(fz<<(uint(aP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qi + qj
	x1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qi+x1))) = uint8(qh)
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qk + qj
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(qk+x2))) = uint8(x3)
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	x4 = int32(uint32(fz&65535) >> (uint(16-ql) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(x4)
	aR = ql - 13
	goto d
fh:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(fA)
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qn + qo
	x6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qn+x6))) = uint8(fA)
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qp + qo
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(qp+x7))) = uint8(x8)
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	qr = 16
	aQ = fB + qq - qr
	fC = int32(uint32(qm) >> (uint(qr-qq) % 32))
	goto fi
fj:
	qs = int32(int64(fC) | int64(fD<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qt + qu
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qt+x9))) = uint8(qs)
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv + qu
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(qv+ya))) = uint8(yb)
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	yc = int32(uint32(fD&65535) >> (uint(16-qw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(yc)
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
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	cG = yg
	goto aH
aw:
	qI = T + fF<<2
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(qI)+2)))
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	qK = int32(int64(yi) | int64(qJ<<(uint(fI)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(qK)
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
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(qN+yk))) = uint8(yl)
	qO = 16
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	ym = int32(uint32(qJ) >> (uint(qO-qP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(ym)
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
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(qV+yp))) = uint8(yq)
	qW = 16
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	qY = int32(uint32(qS) >> (uint(qW-qX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(qY)
	cE = qY
	ad = fK + qX - qW
	goto ay
az:
	yr = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[36])))
	fN = fF - yr
	fO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[37])))
	if 16-fO < ad {
		goto fF
	}
	q6 = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(q6)
	q7 = q6
	fP = ad + fO
fG:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = fP
	cF = fP
	q8 = q7
	goto aA
fF:
	qZ = int32(int64(cE) | int64(fN<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q0 + q1
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(q0+ys))) = uint8(qZ)
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q2 + q1
	yt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+yt))) = uint8(yu)
	q3 = 16
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	q5 = int32(uint32(fN&65535) >> (uint(q3-q4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(q5)
	q7 = q5
	fP = q4 + fO - q3
	goto fG
aB:
	q9 = fQ + 11093424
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
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(rf+yw))) = uint8(yx)
	rg = 16
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	ri = int32(uint32(rc) >> (uint(rg-rh) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(ri)
	fU = ri
	ae = rh + fS - rg
	goto aE
aG:
	rj = int32(int64(fU) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(rj)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rk + rl
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rk+yz))) = uint8(rj)
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rm + rl
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(rm+yA))) = uint8(yB)
	rn = 16
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	yC = int32(uint32(fV&65535) >> (uint(rn-ro) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(yC)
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
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(rv+yH))) = uint8(yI)
	rw = 16
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	yJ = int32(uint32(rr) >> (uint(rw-rx) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(yJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = rx + fX - rw
	goto aJ
af:
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if 9 <= rB {
		goto fH
	}
	if rB <= 0 {
		goto V
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rF + 1
	yP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(rF+yP))) = uint8(yQ)
V:
	rG = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = uint16(rG)
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = rG
	rH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = (yR-rH)&7 + rH
	goto ag
fH:
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rC + rD
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(rC+yL))) = uint8(yM)
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rE + rD
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(rE+yN))) = uint8(yO)
	goto V
}
func Fn13743(m *base.Module, l0 int32, l1 int32) int32 {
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
	dm = Fn13679(m, l1)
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
	Fn13744(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bn = dq << 3
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[38])))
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
	d1 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(k)+224)) = d1
	d8 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(k)+216)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[41]))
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
	dc = Fn13745(m, db, aB, k+428, k+424)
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
	Fn13620(m, d5, dd, k)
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
	am = bn + 11305312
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
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[42]))))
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
	bx = aI + 11299776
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
	w = Fn13745(m, y-1, aG, i+428, i+424)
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
	dy = Fn13621(m, aH, bA, 1)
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
func Fn14390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn13681(m, B, aq, b+224, b+16)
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
	aX = 11403008
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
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
	f = Fn13622(m, bh, bi, b+248)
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
	Fn13624(m, bn, f)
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
	aw = Fn13680(m, bf, 4, K, av, bs, b+244)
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
	Fn13624(m, bw, f)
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
	Fn23505(m, L, az)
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
func Fn15075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, i, o, p, aU, d, aV, c, aW, e, f, aX, aY, u, ah, aZ int32
	var a0, ai, v, a1, cF, cG, w, cH, cI, cJ, cK, aj, cL, cM, ak, a2 int32
	var a3, a4, x, y, a5, z, cN, cO, al, cP, cQ, am, a6, an, j, a7 int32
	var r, ao, a8, cR, cS, g, a9, n, ap, A, ba, bb, bc, B, bd, be int32
	var bf, bg, bh, aq, C, bi, bj, bk, D, bl, bm, bn, bo, bp, cT, cU int32
	var cV, cW, q, bq, E, F, ar, G, br, H, bs, bt, bu, bv, bw, I int32
	var as, bx, J, by, bz, bA, K, s, bB, t, cX, at, bC, bD, bE, bF int32
	var bG, bH, au, av, cY, cZ, aw, bI, bJ, bK, L, N, bL, O, c0, c1 int32
	var ax, c2, c3, ay, bM, bN, c4, bO, P, c5, bP, c6, Q, bQ, c7, c8 int32
	var h, bR, az, R, bS, bT, bU, S, bV, bW, bX, bY, bZ, T, aA, b0 int32
	var b1, aB, U, b2, c9, da, V, db, dc, dd, de, aC, df, dg, aD, b3 int32
	var b4, b5, W, X, Y, b6, dh, di, b7, aE, dj, dk, aF, b8, dl, dm int32
	var dn, do, Z, dp, dq, aG, b9, aH, aa, ab, ac, ca, dr, ds, cb, aI int32
	var dt, du, aJ, cc, aK, cd, aL, aM, aN, ad, ce, aO, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aP, cn, co, ae, aQ, cp, cq, cr, cs, af, k, ct int32
	var l, dv, aR, dw, cu, dx, cv, dy, cw, dz, cx, dA, cy, dB, cz, cA int32
	var cB, cC, aS, aT, ag, cD, dC int32
	var dD, dE, dF int64
	cE = m.G0
	i = cE - 16
	m.G0 = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p <= o {
		goto i
	}
	aU = l2
	d = o
	aV = l1
	c = p
j:
	aW = 0
	e = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aW <= d {
		goto k
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	j = an - d
	if c < an {
		goto l
	}
	Q = j << 2
	if uint32(Q) <= 32512 {
		goto m
	}
	m.StepsLeft = b - 1
	c7 = Fn14981(m, i+12, Q)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	h = c7
n:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bR - 1
	if bR == 0 {
		goto o
	}
	if base.B2i32(e == h)|base.B2i32(uint32(j) < 2) != 0 {
		goto b
	}
	bW = (d ^ -1) << 2
	if bW == 0 {
		goto b
	}
	bX = 4
	base.MemoryCopy(m, h+bX, e+bX, bW)
b:
	if c <= j {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dl < c {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = do
r:
	if j&1 != 0 {
		goto s
	}
	aG = d
t:
	if d != -1 {
		goto u
	}
v:
	aK = o + p
	if aK == 0 {
		ag = c
		goto f
	}
	cd = j << 2
	aL = Z + cd
	aM = cd + f
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	ad = aK - 1
	if ad == 0 {
		aS = aL
		aT = aN
		goto g
	}
	ce = ad & 7
	if ce != 0 {
		goto w
	}
	ae = aL
	aQ = aN
	cp = ad
	cq = aM
x:
	if uint32(aK-2) < 7 {
		aS = ae
		aT = aQ
		goto g
	}
	cr = aQ
	cs = cp
	af = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ae + af
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	ct = 4
	l = af + cq
	dv = *(*int32)(unsafe.Add(a, uint32(l+ct)))
	*(*int32)(unsafe.Add(a, uint32(k+ct))) = dv
	aR = 8
	dw = *(*int32)(unsafe.Add(a, uint32(l+aR)))
	*(*int32)(unsafe.Add(a, uint32(k+aR))) = dw
	cu = 12
	dx = *(*int32)(unsafe.Add(a, uint32(l+cu)))
	*(*int32)(unsafe.Add(a, uint32(k+cu))) = dx
	cv = 16
	dy = *(*int32)(unsafe.Add(a, uint32(l+cv)))
	*(*int32)(unsafe.Add(a, uint32(k+cv))) = dy
	cw = 20
	dz = *(*int32)(unsafe.Add(a, uint32(l+cw)))
	*(*int32)(unsafe.Add(a, uint32(k+cw))) = dz
	cx = 24
	dA = *(*int32)(unsafe.Add(a, uint32(l+cx)))
	*(*int32)(unsafe.Add(a, uint32(k+cx))) = dA
	cy = 28
	dB = *(*int32)(unsafe.Add(a, uint32(l+cy)))
	*(*int32)(unsafe.Add(a, uint32(k+cy))) = dB
	cz = 32
	cA = af + cz
	cB = *(*int32)(unsafe.Add(a, uint32(l+cz)))
	cC = cs - aR
	if cC != 0 {
		cr = cB
		cs = cC
		af = cA
		goto y
	}
	aS = ae + cA
	aT = cB
g:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	ag = c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	cD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn14982(m, cD)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return
i:
	aU = l1
	d = p
	aV = l2
	c = o
	goto j
k:
	aX = d << 2
	aY = aW
	u = aX + 4
	ah = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah <= 0 {
		goto A
	}
	aZ = 4
	a0 = aY + aZ
	ai = u - aZ
	v = ah - 1
	a1 = 8
	cF = *(*int32)(unsafe.Add(a, uint32(u+e-a1)))
	cG = *(*int32)(unsafe.Add(a, uint32(u+f-a1)))
	if cF&cG == 0 {
		aY = a0
		u = ai
		ah = v
		goto z
	}
	w = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cH < w {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = cK
C:
	if w&1 != 0 {
		goto D
	}
	ak = 0
E:
	if v == 0 {
		goto e
	}
	a2 = ak << 2
	a3 = a2 + a0
	a4 = -4 - aX
	x = a3 + (e + a4) + ai
	y = a4 + f + a3 + ai
	a5 = ak - 1
	z = aj + a2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cN & cO
	al = 4
	cP = *(*int32)(unsafe.Add(a, uint32(x+al)))
	cQ = *(*int32)(unsafe.Add(a, uint32(y+al)))
	*(*int32)(unsafe.Add(a, uint32(z+al))) = cP & cQ
	am = 8
	a6 = a5 + 2
	if v != a6 {
		x = x + am
		y = y + am
		a5 = a6
		z = z + am
		goto F
	}
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
B:
	m.StepsLeft = b - 1
	cI = Fn14974(m, l0, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ == 0 {
		aj = cI
		goto C
	}
a:
	m.StepsLeft = b
	return
D:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cL & cM
	ak = 1
	goto E
l:
	a7 = 0
	r = a7 - c
	ao = a7 - (o+p)<<2
	if uint32(ao) <= 32512 {
		goto G
	}
	m.StepsLeft = b - 1
	cR = Fn14981(m, i+12, ao)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = cR
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a9 - 1
	n = g + r<<2
	if a9 == 0 {
		goto I
	}
	if base.B2i32(g == f)|base.B2i32(uint32(r) < 2) != 0 {
		goto c
	}
	bf = (c ^ -1) << 2
	if bf == 0 {
		goto c
	}
	bg = 4
	base.MemoryCopy(m, g+bg, f+bg, bf)
c:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh - 1
	if bh == 0 {
		goto J
	}
	if base.B2i32(d == -1)|base.B2i32(e == n) != 0 {
		goto d
	}
	bn = (d ^ -1) << 2
	if bn == 0 {
		goto d
	}
	bo = 4
	base.MemoryCopy(m, g-c<<2+bo, e+bo, bn)
d:
	bp = 1 - d
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cT < bp {
		goto K
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = cW
L:
	if o != p {
		goto M
	}
N:
	if r&1 != 0 {
		goto O
	}
	aw = c
P:
	if c != -1 {
		goto Q
	}
R:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bN != 0 {
		goto S
	}
T:
	bO = q + j<<2
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	P = q
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	bP = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP == 0 {
		P = P + 4
		goto U
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d - c6
	goto e
G:
	a8 = i - (ao+15)&-16
	m.G0 = a8
	g = a8
	goto H
I:
	ap = -1
	A = 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == c {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A+f)))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(A+g))) = ba - bb
	bc = ap - bb
	B = A + 4
	if ba == 0 {
		ap = bc
		A = B
		goto V
	}
	if base.B2i32(g == f)|base.B2i32(r <= 0-bc) != 0 {
		goto c
	}
	bd = 0
	be = bd - (c<<2 + B)
	if be == bd {
		goto c
	}
	base.MemoryCopy(m, B+g, B+f, be)
	goto c
J:
	aq = -1
	C = 4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == d {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C+e)))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(C+n))) = bi - bj
	bk = aq - bj
	D = C + 4
	if bi == 0 {
		aq = bk
		C = D
		goto W
	}
	if base.B2i32(e == n)|base.B2i32(j <= 0-bk) != 0 {
		goto d
	}
	bl = 0
	bm = bl - (d<<2 + D)
	if bm == bl {
		goto d
	}
	base.MemoryCopy(m, D+n, D+e, bm)
	goto d
K:
	m.StepsLeft = b - 1
	cU = Fn14974(m, l0, bp)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	q = cU
	goto L
M:
	bq = r << 2
	E = q + bq
	F = bq + n
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = c + (d ^ -1)
	if G == 0 {
		au = ar
		av = E
		goto h
	}
	br = G & 7
	if br != 0 {
		goto X
	}
	as = ar
	bx = G
	J = E
	by = F
Y:
	if uint32(c-d-2) < 7 {
		au = as
		av = J
		goto h
	}
	bz = as
	bA = bx
	K = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = K + J
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	bB = 4
	t = K + by
	cX = *(*int32)(unsafe.Add(a, uint32(t+bB)))
	*(*int32)(unsafe.Add(a, uint32(s+bB))) = cX
	at = 8
	dD = *(*int64)(unsafe.Add(a, uint32(t+at)))
	*(*int64)(unsafe.Add(a, uint32(s+at))) = dD
	bC = 16
	dE = *(*int64)(unsafe.Add(a, uint32(t+bC)))
	*(*int64)(unsafe.Add(a, uint32(s+bC))) = dE
	bD = 24
	dF = *(*int64)(unsafe.Add(a, uint32(t+bD)))
	*(*int64)(unsafe.Add(a, uint32(s+bD))) = dF
	bE = 32
	bF = K + bE
	bG = *(*int32)(unsafe.Add(a, uint32(t+bE)))
	bH = bA - at
	if bH != 0 {
		bz = bG
		bA = bH
		K = bF
		goto Z
	}
	au = bG
	av = bF + J
h:
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	goto N
X:
	H = 0
	bs = ar
	bt = G
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H+E))) = bs
	bu = bt - 1
	bv = 4
	bw = *(*int32)(unsafe.Add(a, uint32(H+F+bv)))
	I = H + bv
	if I != br<<2 {
		H = I
		bs = bw
		bt = bu
		goto aa
	}
	as = bw
	bx = bu
	J = I + E
	by = I + F
	goto Y
O:
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cY | cZ
	aw = c + 1
	goto P
Q:
	bI = 2
	bJ = aw << (uint(bI) % 32)
	bK = bJ - c<<(uint(bI)%32)
	L = q + bK
	N = bK + g
	bL = aw
	O = g + (bJ - c<<3)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c0 | c1
	ax = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(O+ax)))
	c3 = *(*int32)(unsafe.Add(a, uint32(N+ax)))
	*(*int32)(unsafe.Add(a, uint32(L+ax))) = c2 | c3
	ay = 8
	bM = bL + 2
	if bM != 0 {
		L = L + ay
		N = N + ay
		bL = bM
		O = O + ay
		goto ab
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn14982(m, bN)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto T
m:
	bQ = i - (Q+15)&-16
	m.G0 = bQ
	h = bQ
	goto n
o:
	az = -1
	R = 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == d {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R+e)))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(R+h))) = bS - bT
	bU = az - bT
	S = R + 4
	if bS == 0 {
		az = bU
		R = S
		goto ac
	}
	if base.B2i32(e == h)|base.B2i32(j <= 0-bU) != 0 {
		goto b
	}
	bV = Q - S
	if bV == 0 {
		goto b
	}
	base.MemoryCopy(m, S+h, S+e, bV)
	goto b
p:
	bY = c << 2
	bZ = 0
	T = bY + 4
	aA = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA <= 0 {
		goto ae
	}
	b0 = 4
	b1 = bZ + b0
	aB = T - b0
	U = aA - 1
	b2 = 8
	c9 = *(*int32)(unsafe.Add(a, uint32(T+f-b2)))
	da = *(*int32)(unsafe.Add(a, uint32(T+h-b2)))
	if c9&(da^-1) == 0 {
		bZ = b1
		T = aB
		aA = U
		goto ad
	}
	V = U + 1
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	if db < V {
		goto af
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = de
ag:
	if V&1 != 0 {
		goto ah
	}
	aD = 0
ai:
	if U != 0 {
		goto aj
	}
ak:
	ag = V
	goto f
ae:
	ag = 0
	goto f
af:
	m.StepsLeft = b - 1
	dc = Fn14974(m, l0, V)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aC = dc
	goto ag
ah:
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = df & (dg ^ -1)
	aD = 1
	goto ai
aj:
	b3 = aD << 2
	b4 = b3 + b1
	b5 = -4 - bY
	W = aC + b3
	X = b4 + (h + b5) + aB
	Y = b5 + f + b4 + aB
	b6 = aD - 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	b7 = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh & (di ^ b7)
	aE = 4
	dj = *(*int32)(unsafe.Add(a, uint32(Y+aE)))
	dk = *(*int32)(unsafe.Add(a, uint32(X+aE)))
	*(*int32)(unsafe.Add(a, uint32(W+aE))) = dj & (dk ^ b7)
	aF = 8
	b8 = b6 + 2
	if U != b8 {
		W = W + aF
		X = X + aF
		Y = Y + aF
		b6 = b8
		goto al
	}
	goto ak
q:
	m.StepsLeft = b - 1
	dm = Fn14974(m, l0, c)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Z = dm
	goto r
s:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp & (dq ^ -1)
	aG = d + 1
	goto t
u:
	b9 = 2
	aH = aG<<(uint(b9)%32) - d<<(uint(b9)%32)
	aa = aH + f
	ab = aH + h
	ac = Z + aH
	ca = aG
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	cb = -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr & (ds ^ cb)
	aI = 4
	dt = *(*int32)(unsafe.Add(a, uint32(aa+aI)))
	du = *(*int32)(unsafe.Add(a, uint32(ab+aI)))
	*(*int32)(unsafe.Add(a, uint32(ac+aI))) = dt & (du ^ cb)
	aJ = 8
	cc = ca + 2
	if cc != 0 {
		aa = aa + aJ
		ab = ab + aJ
		ac = ac + aJ
		ca = cc
		goto am
	}
	goto v
w:
	aO = aL
	cf = aN
	cg = ce
	ch = ad
	ci = aM
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf
	cj = 1
	ck = ch - cj
	cl = 4
	cm = aO + cl
	aP = ci + cl
	cn = *(*int32)(unsafe.Add(a, uint32(aP)))
	co = cg - cj
	if co != 0 {
		aO = cm
		cf = cn
		cg = co
		ch = ck
		ci = aP
		goto an
	}
	ae = cm
	aQ = cn
	cp = ck
	cq = aP
	goto x
}
func Fn15157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(ag)%32)))+uint32(_consts[44]))))
	u = dz + l3<<5 + ag - 33
	ah = 11428096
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
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g&(0-g))+uint32(_consts[44]))))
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
	Fn15094(m, Y, Z, U+int32(uint32(int32(uint32(g)>>(uint(aL)%32)))>>1)*l4<<2, l4)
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
	dB = Fn14981(m, t+12, ai)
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
	Fn15156(m, l5, l1, l4)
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
	Fn15094(m, bo, aq, l5, l4)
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
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d&(0-d))+uint32(_consts[44]))))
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
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(x&(0-x))+uint32(_consts[44]))))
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
	Fn15156(m, f, e, l4)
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
	ed = int32(*(*uint8)(unsafe.Add(a, uint32((c2-D)&D)+uint32(_consts[44]))))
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
	Fn15156(m, f, e, l4)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15156(m, e, f, l4)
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
	Fn15156(m, f, e, l4)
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
	Fn14982(m, dx)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn15584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	f := m.StepsLeft
	a := m.M
	var b, ad, br, s, i, aE, ae, d, o, j, N, aF, bs, bt, aG, aH int32
	var aI, bu, bv, bw, aJ, af, H, aK, h, t, I, bx, by, aL, aM, bz int32
	var bA, bB, ag, ah, bC, bD, bE, bF, q, r, aN, aO, p, aP, ai, aQ int32
	var bG, aR, bH, aj, ak, al, bI, aS, bJ, u, e, O, am, l, bK, bL int32
	var aT, aU, bM, bN, bO, an, ao, ap, aq, bP, ar, bQ, bR, bS, aV, P int32
	var as, Q, R, S, aW, T, U, aX, aY, at, V, au, W, c, k, n int32
	var bT, bU, aZ, a0, bV, bW, bX, a1, av, J, a2, g, v, w, bY, bZ int32
	var a3, a4, b0, b1, b2, aw, ax, b3, b4, b5, b6, X, x, K, a5, a6 int32
	var y, z, A, a7, a8, a9, ba, bb, Y, B, ay, Z, b7, bc, aa, az int32
	var aA, C, D, bd, be, bf, bg, bh, bi, bj, aB, E, bk, ab, b8, bl int32
	var ac, aC, aD, bm, F, G, L, bn, b9, bo, ca, bp, bq int32
	b = l5
	ad = 0
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ad < br {
		goto v
	}
	s = 0
	if base.B2i32(base.B2i32(l1 < s)|base.B2i32(l4 < -1)|(base.B2i32(l3 == s)&base.B2i32(l4 != s)|base.B2i32(l0 == s)&base.B2i32(l1 != s))|base.B2i32(1114111 < b) == s)&base.B2i32(b&-2048 != 55296) == s {
		goto w
	}
	if l0 != 0 {
		goto x
	}
	i = 0
y:
	if l4 == -1 {
		goto z
	}
	aO = base.I32_div_s(i-l0, int32(3))
	if l3 != 0 {
		goto A
	}
	p = 0
B:
	aP = (p - l3) >> 1
	if aO < aP {
		goto C
	}
	ai = aP
D:
	if ai < 3 {
		goto E
	}
	aQ = int32(uint32(b) >> 6)
	bG = aQ | -64
	aR = int32(uint32(b) >> 12)
	bH = aR | -32
	aj = 63
	ak = -128
	al = b&aj | ak
	bI = int32(uint32(b)>>18) | -16
	aS = aQ&aj | ak
	bJ = aR&aj | ak
	u = l3
	e = l0
	O = ai
o:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	am = u + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(l) <= 127 {
		goto F
	}
	if uint32(l) <= 2047 {
		goto G
	}
	if uint32((l - -8192)&65535) <= 63487 {
		goto H
	}
	an = O - 1
	if an == 0 {
		T = u
		U = e
		goto I
	}
	if l&1024 != 0 {
		goto p
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if ao&64512 != 56320 {
		goto p
	}
	ap = 63
	aq = 128
	bP = ao&ap | aq
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bP)
	ar = l<<10 + ao - 56613888
	bQ = int32(uint32(ar)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bQ)
	bR = int32(uint32(ar)>>6)&ap | aq
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bR)
	bS = int32(uint32(ar)>>12)&ap | aq
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bS)
	aV = 4
	Q = e + aV
	R = an
	S = u + aV
q:
	aW = 1
	if aW < R {
		u = S
		e = Q
		O = R - aW
		goto o
	}
	T = S
	U = Q
I:
	aX = base.I32_div_s(i-U, int32(3))
	aY = (p - T) >> 1
	if aX < aY {
		goto J
	}
	at = aY
K:
	if 3 <= at {
		u = T
		e = U
		O = at
		goto o
	}
	V = T
	au = U
L:
	if uint32(V) < uint32(p) {
		goto M
	}
	a5 = V
	a6 = au
N:
	y = a6
	z = a5
	A = ad
d:
	if uint32(p) <= uint32(z) {
		F = y
		G = A
		goto b
	}
	if uint32(b) < 128 {
		goto O
	}
	a7 = 2
P:
	if 2048 <= uint32(b) {
		goto Q
	}
	a8 = a7
R:
	if uint32(b) < 65536 {
		goto S
	}
	a9 = 4
T:
	if 57344 <= uint32(b) {
		goto U
	}
	ba = 0
V:
	if uint32(b) < 55296 {
		goto W
	}
	bb = ba
X:
	Y = z
	B = A
Y:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ay = Y + 2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if uint32(Z) <= 127 {
		aa = B + 1
		goto e
	}
	if uint32(Z) <= 2047 {
		aa = B + 2
		goto e
	}
	if Z&63488 != 55296 {
		aa = B + 3
		goto e
	}
	if Z&1024|base.B2i32(uint32(p) <= uint32(ay)) != 0 {
		goto r
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if b7&64512 != 56320 {
		goto r
	}
	bc = 4
	az = B + bc
	aA = Y + bc
Z:
	if uint32(aA) < uint32(p) {
		Y = aA
		B = az
		goto Y
	}
	F = y
	G = az
b:
	L = F - l0 + G
	if l2 != 0 {
		goto aa
	}
ab:
	bn = 0
	if base.B2i32(l6 == bn)|base.B2i32(L < bn) != 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < b9 {
		goto j
	}
	if L < l1 {
		goto ac
	}
	if l1 == L {
		goto ad
	}
	bp = 15
ae:
	bq = bp
af:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bq
j:
	m.StepsLeft = f
	return
v:
	m.StepsLeft = f
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	m.StepsLeft = f
	return
x:
	i = l0 + l1
	goto y
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	m.StepsLeft = f
	return
ag:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	m.StepsLeft = f
	return
c:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bd == 0 {
		F = d
		G = D
		goto b
	}
	if uint32(b) < 128 {
		goto ah
	}
	be = 2
ai:
	if 2048 <= uint32(b) {
		goto aj
	}
	bf = be
ak:
	if uint32(b) < 65536 {
		goto al
	}
	bg = 4
am:
	if 57344 <= uint32(b) {
		goto an
	}
	bh = 0
ao:
	if uint32(b) < 55296 {
		goto ap
	}
	bi = bh
aq:
	bj = bd
	aB = C
	E = D
ar:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bk = aB + 2
	ab = bj & 65535
	if uint32(ab) <= 127 {
		ac = E + 1
		goto g
	}
	if uint32(ab) <= 2047 {
		ac = E + 2
		goto g
	}
	if ab&63488 != 55296 {
		ac = E + 3
		goto g
	}
	if ab&1024 != 0 {
		goto s
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if b8&64512 != 56320 {
		goto s
	}
	bl = 4
	aC = E + bl
	aD = aB + bl
as:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bm != 0 {
		bj = bm
		aB = aD
		E = aC
		goto ar
	}
	F = d
	G = aC
	goto b
z:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if aE == 0 {
		goto at
	}
	ae = l3
	d = l0
	o = aE
au:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	j = ae + 2
	N = o & 65535
	if uint32(N) <= 127 {
		goto av
	}
	if uint32(N) <= 2047 {
		goto aw
	}
	if uint32((o - -8192)&65535) <= 63487 {
		goto ax
	}
	if N&1024 != 0 {
		goto t
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aJ&64512 != 56320 {
		goto t
	}
	af = ae + 4
	H = N<<10 + aJ - 56613888
ay:
	if uint32(H-1114112) < 4293910528 {
		h = H
		t = af
		I = 0
		goto k
	}
	if uint32(H) < 65536 {
		goto az
	}
	aK = 4
aA:
	h = H
	t = af
	I = aK
k:
	if i-d < I {
		C = t
		D = I
		goto c
	}
	if uint32(h) <= 2047 {
		goto aB
	}
	if uint32(h) <= 65535 {
		goto aC
	}
	ag = 63
	ah = 128
	bC = h&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bC)
	bD = int32(uint32(h)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bD)
	bE = int32(uint32(h)>>6)&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bE)
	bF = int32(uint32(h)>>12)&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bF)
	q = t
	r = d + 4
a:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aN != 0 {
		ae = q
		d = r
		o = aN
		goto au
	}
	F = r
	G = 0
	goto b
at:
	F = l0
	G = ad
	goto b
av:
	if !(uint32(i) <= uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o)
		q = j
		r = d + 1
		goto a
	}
	C = j
	D = 1
	goto c
aw:
	aF = 2
	if i-d < aF {
		C = j
		D = aF
		goto c
	}
	bs = o&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bs)
	bt = int32(uint32(o)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bt)
	q = j
	r = d + 2
	goto a
ax:
	aG = 3
	if i-d < aG {
		C = j
		D = aG
		goto c
	}
	aH = 63
	aI = 128
	bu = o&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bu)
	bv = int32(uint32(o)>>6)&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bv)
	bw = int32(uint32(o&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bw)
	q = j
	r = d + 3
	goto a
aD:
	h = b
	t = j
	I = 3
	goto k
aE:
	if i-d <= 0 {
		C = j
		D = 1
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	q = j
	r = d + 1
	goto a
t:
	if base.B2i32(0 <= b) == 0 {
		goto f
	}
	if uint32(b) < 128 {
		goto aE
	}
	if uint32(b) < 2048 {
		goto aF
	}
	if uint32(b) < 55296 {
		goto aD
	}
	af = j
	H = b
	goto ay
aF:
	h = b
	t = j
	I = 2
	goto k
az:
	aK = 3
	goto aA
aB:
	bx = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bx)
	by = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(by)
	q = t
	r = d + 2
	goto a
aC:
	aL = 63
	aM = 128
	bz = h&aL | aM
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bz)
	bA = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bA)
	bB = int32(uint32(h)>>6)&aL | aM
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bB)
	q = t
	r = d + 3
	goto a
A:
	p = l3 + l4<<1
	goto B
C:
	ai = aO
	goto D
E:
	V = l3
	au = l0
	goto L
l:
	Q = as
	R = O
	S = am
	goto q
F:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	as = e + 1
	goto l
G:
	bK = l&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bK)
	bL = int32(uint32(l)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bL)
	as = e + 2
	goto l
H:
	aT = 63
	aU = 128
	bM = l&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bM)
	bN = int32(uint32(l)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bN)
	bO = int32(uint32(l)>>6)&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bO)
	as = e + 3
	goto l
p:
	if 0 <= b {
		goto aG
	}
	goto f
h:
	Q = P
	R = an
	S = am
	goto q
aH:
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bI)
	P = e + 4
	goto h
aG:
	if uint32(b) <= 127 {
		goto aI
	}
	if uint32(b) <= 2047 {
		goto aJ
	}
	if 65535 < uint32(b) {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	P = e + 3
	goto h
aI:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	P = e + 1
	goto h
aJ:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bG)
	P = e + 2
	goto h
J:
	at = aX
	goto K
M:
	W = V
	c = au
aK:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	k = W + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if uint32(n) <= 127 {
		goto aL
	}
	if uint32(n) <= 2047 {
		goto aM
	}
	if uint32((n - -8192)&65535) <= 63487 {
		goto aN
	}
	if n&1024|base.B2i32(uint32(p) <= uint32(k)) != 0 {
		goto u
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if a1&64512 != 56320 {
		goto u
	}
	av = W + 4
	J = n<<10 + a1 - 56613888
aO:
	if uint32(J-1114112) < 4293910528 {
		goto aP
	}
	if uint32(J) < 65536 {
		goto aQ
	}
	a2 = 4
aR:
	g = J
	v = a2
	w = av
i:
	if i-c < v {
		goto aS
	}
	if uint32(g) <= 127 {
		goto aT
	}
	if uint32(g) <= 2047 {
		goto aU
	}
	if uint32(g) <= 65535 {
		goto aV
	}
	aw = 63
	ax = 128
	b3 = g&aw | ax
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(b3)
	b4 = int32(uint32(g)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b4)
	b5 = int32(uint32(g)>>6)&aw | ax
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b5)
	b6 = int32(uint32(g)>>12)&aw | ax
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b6)
	X = c + 4
m:
	x = w
	K = X
n:
	if uint32(x) < uint32(p) {
		W = x
		c = K
		goto aK
	}
	a5 = x
	a6 = K
	goto N
aL:
	if !(uint32(i) <= uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
		x = k
		K = c + 1
		goto n
	}
	y = c
	z = k
	A = 1
	goto d
aM:
	if !(i-c < 2) {
		bT = n&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bT)
		bU = int32(uint32(n)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bU)
		x = k
		K = c + 2
		goto n
	}
	y = c
	z = k
	A = 2
	goto d
aN:
	if !(i-c < 3) {
		aZ = 63
		a0 = 128
		bV = n&aZ | a0
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bV)
		bW = int32(uint32(n)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bW)
		bX = int32(uint32(n)>>6)&aZ | a0
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bX)
		x = k
		K = c + 3
		goto n
	}
	y = c
	z = k
	A = 3
	goto d
aW:
	g = b
	v = 3
	w = k
	goto i
u:
	if base.B2i32(0 <= b) == 0 {
		goto f
	}
	if uint32(b) < 128 {
		goto aX
	}
	if uint32(b) < 2048 {
		goto aY
	}
	if uint32(b) < 55296 {
		goto aW
	}
	av = k
	J = b
	goto aO
aX:
	g = b
	v = 1
	w = k
	goto i
aY:
	g = b
	v = 2
	w = k
	goto i
aP:
	g = J
	v = 0
	w = av
	goto i
aQ:
	a2 = 3
	goto aR
aS:
	y = c
	z = w
	A = v
	goto d
aT:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
	X = c + 1
	goto m
aU:
	bY = g&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bY)
	bZ = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bZ)
	X = c + 2
	goto m
aV:
	a3 = 63
	a4 = 128
	b0 = g&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b0)
	b1 = int32(uint32(g)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b1)
	b2 = int32(uint32(g)>>6)&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b2)
	X = c + 3
	goto m
O:
	a7 = 1
	goto P
Q:
	a8 = 3
	goto R
S:
	a9 = 3
	goto T
U:
	ba = a9
	goto V
W:
	bb = a8
	goto X
e:
	az = aa
	aA = ay
	goto Z
r:
	if b < 0 {
		goto f
	}
	aa = B + bb
	goto e
ah:
	be = 1
	goto ai
aj:
	bf = 3
	goto ak
al:
	bg = 3
	goto am
an:
	bh = bg
	goto ao
ap:
	bi = bf
	goto aq
g:
	aC = ac
	aD = bk
	goto as
s:
	if b < 0 {
		goto ag
	}
	ac = E + bi
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	goto ab
ac:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+L))) = uint8(bo)
	ca = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ca == -124 {
		bq = bo
		goto af
	}
	goto j
ad:
	bp = -124
	goto ae
}
func Fn16570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, bH, b, u, bI, bJ, ah, ai, bK, aj, F, ak, al, am, bL, G int32
	var h, bM, bN, H, X, bO, g, I, bP, bQ, an, p, v, J, i, A int32
	var ao, bR, ap, aq, bS, ar, Y, bT, as, at, au, av, aw, ax, ay, bU int32
	var az, d, bV, bW, bX, w, K, j, B, aA, bY, aB, aC, bZ, aD, Z int32
	var b0, aE, aF, aG, aH, aI, aJ, aK, b1, aL, e, b2, b3, b4, b5, aa int32
	var q, x, L, N, f, aM, aN, aO, b6, aP, O, r, aQ, b7, C, aR int32
	var aS, aT, aU, b8, aV, aW, b9, aX, aY, P, aZ, ab, D, ca, a0, a1 int32
	var cb, cc, cd, ce, cf, a2, l, s, E, ac, k, cg, ch, a3, a4, ci int32
	var a5, cj, a6, ck, ad, cl, y, cm, a7, Q, a8, a9, ae, ba, bb, bc int32
	var bd, cn, co, cp, cq, cr, cs, R, be, z, bf, S, bg, bh, bi, bj int32
	var bk, bl, bm, ct, cu, cv, cw, cx, cy, T, bn, cz, bo, cA, af, bp int32
	var bq, br, ag, bs, bt, U, V, bu, bv, cB, cC, bw, n, bx, by, bz int32
	var bA, bB, bC, cD, cE, cF, cG, cH, cI, o int32
	var bD, bE, bF, bG, W int64
	_, _, _, _, _, _ = cp, cr, cv, cx, cF, cH
	t = 0
	bH = m.G0
	b = bH - 1008
	m.G0 = b
	if base.B2i32(l1 == l3)&base.B2i32(l2 == l4) != 0 {
		o = t
		goto e
	}
	if 0 <= l2 {
		goto q
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ai != bK {
		G = t
		goto j
	}
	aj = 1
	F = t
	ak = ai
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak&255 == 0 {
		o = t
		goto e
	}
	al = F + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F+(l1+aj)))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(F+(l3+aj)))))
	if am == bL {
		F = al
		ak = am
		goto r
	}
	G = al
j:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = G
	h = G
k:
	if 0 < h {
		goto s
	}
t:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	a2 = 1
	l = int32(uint32(cf)>>(uint(a2)%32)) & a2
	s = l0 + 8
f:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if ac < 0 {
		y = E
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	if k != l2 {
		goto u
	}
v:
	if l4 != k {
		goto w
	}
x:
	a3 = l1 + k
	a4 = E + 56
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ci)+52))
	if 0 <= l2 {
		goto y
	}
	a6 = -1
	m.StepsLeft = c - 1
	ck = Fn16321(m, a5, a4, ac, a3, a6, l3+k, a6)
	a = m.M
	c = m.StepsLeft
	ad = ck
z:
	if ad != -2 {
		T = ad
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	y = cl
h:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if cm&1 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l2
	R = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+876)) = uint8(l)
	be = -1
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = be
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(z)
	bf = 40
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 544
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = S
	bg = 43493744
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bh
	bi = 11519572
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(S)+24))
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+912)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	bl = b + 504
	bm = b + 8
	m.StepsLeft = c - 1
	ct = Fn16477(m, bl, bm, y, l5)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cv = Fn16487(m, bm)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cx = Fn16487(m, bl)
	a = m.M
	c = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	T = ct
l:
	if T != 0 {
		o = T
		goto e
	}
	bn = 0
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if bo < 61440 {
		o = bn
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cA {
		o = bn
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	bp = l3 + af
	bq = l1 + af
	br = 0
	if br < l2 {
		goto B
	}
	ag = br
C:
	bs = l2 - ag
	bt = l4 - ag
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if bo&1 == 0 {
		goto D
	}
	bw = 43495032
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bw
	bG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = bs
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+900)) = uint8(n)
	bx = -1
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = bx
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(n)
	by = 40
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+916)) = W
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+936)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bz
	bB = 11519572
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = bB
	bC = 43493744
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bp
	*(*uint8)(unsafe.Add(a, uint32(b)+404)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	*(*uint16)(unsafe.Add(a, uint32(b)+440)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
	m.StepsLeft = c - 1
	cD = Fn16565(m, V, b+504, b+8)
	a = m.M
	c = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 43495032
	m.StepsLeft = c - 1
	cF = Fn16487(m, b+32)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 43495032
	m.StepsLeft = c - 1
	cH = Fn16487(m, b+528)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	o = cD
e:
	m.G0 = b + 1008
	m.StepsLeft = c
	return o
q:
	if l2 != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = l2
	if l4 == l2 {
		o = t
		goto e
	}
	h = l2
	goto k
E:
	u = t
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l4 == u {
		goto H
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+u))))
	if bI != bJ {
		G = u
		goto j
	}
	ah = u + 1
	if l2 != ah {
		u = ah
		goto G
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = l4
	h = l4
	goto k
s:
	if l2 != h {
		goto I
	}
J:
	if h == l4 {
		g = l4
		goto m
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(l3+h))))
	if bN <= -65 {
		goto n
	}
	g = h
m:
	I = l0 + 8
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	an = 1
	p = int32(uint32(bQ)>>(uint(an)%32)) & an
	if l2 != g {
		goto K
	}
L:
	if l4 == g {
		l = p
		s = I
		goto f
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l3+g))))
	K = w & 255
	if 0 <= w {
		goto M
	}
	j = 65533
	B = g + 1
	if B == l4 {
		e = j
		goto b
	}
	if 4294967264 <= uint32(w) {
		goto N
	}
	if uint32(w) < 4294967234 {
		e = j
		goto b
	}
	aJ = B
	aK = K & 31
O:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aJ))))
	aL = (b1 ^ -128) & 255
	if 63 < uint32(aL) {
		e = j
		goto b
	}
	e = aK<<6 | aL
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	b3 = Fn16564(m, b2, e, p)
	a = m.M
	c = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		l = p
		s = I
		goto f
	}
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	aa = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = aa
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	if base.I32_extend8_s(q) < 0 {
		goto P
	}
	a0 = q
	a1 = aa
Q:
	if a1 <= 0 {
		l = p
		s = I
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	cc = Fn16564(m, cb, a0, p)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto o
	}
	l = p
	s = I
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = 0
	goto t
n:
	H = h
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H < 2 {
		goto R
	}
	X = H - 1
	bO = int32(*(*int8)(unsafe.Add(a, uint32(H+(l1-1)))))
	if bO < -64 {
		H = X
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = X
	g = X
	goto m
I:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(l1+h))))
	if bM < -64 {
		goto n
	}
	goto J
K:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1+g))))
	J = v & 255
	if 0 <= v {
		goto T
	}
	i = 65533
	A = g + 1
	if A == l2 {
		d = i
		goto c
	}
	if 4294967264 <= uint32(v) {
		goto U
	}
	if uint32(v) < 4294967234 {
		d = i
		goto c
	}
	ax = A
	ay = J & 31
V:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ax))))
	az = (bU ^ -128) & 255
	if 63 < uint32(az) {
		d = i
		goto c
	}
	d = ay<<6 | az
c:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	bW = Fn16564(m, bV, d, p)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto o
	}
	goto L
T:
	d = J
	goto c
U:
	if uint32(v) <= 4294967279 {
		goto W
	}
	if 4294967284 < uint32(v) {
		d = i
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aq)>>4))+uint32(_consts[45]))))
	ar = J - 240
	if int32(uint32(bS)>>(uint(ar)%32))&1 == 0 {
		d = i
		goto c
	}
	Y = g + 2
	if Y == l2 {
		d = i
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	as = bT ^ -128
	if 63 < uint32(as&255) {
		d = i
		goto c
	}
	at = as
	au = Y
	av = aq&63 | ar<<6
X:
	aw = au + 1
	if aw == l2 {
		d = i
		goto c
	}
	ax = aw
	ay = at&255 | av<<6
	goto V
W:
	ao = J & 15
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[46]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	if int32(uint32(bR)>>(uint(int32(uint32(ap)>>5))%32))&1 == 0 {
		d = i
		goto c
	}
	at = ap & 63
	au = A
	av = ao
	goto X
a:
	m.StepsLeft = c
	return 0
M:
	e = K
	goto b
N:
	if uint32(w) <= 4294967279 {
		goto Y
	}
	if 4294967284 < uint32(w) {
		e = j
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+B))))
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aC)>>4))+uint32(_consts[45]))))
	aD = K - 240
	if int32(uint32(bZ)>>(uint(aD)%32))&1 == 0 {
		e = j
		goto b
	}
	Z = g + 2
	if Z == l4 {
		e = j
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+Z))))
	aE = b0 ^ -128
	if 63 < uint32(aE&255) {
		e = j
		goto b
	}
	aF = aE
	aG = aC&63 | aD<<6
	aH = Z
Z:
	aI = aH + 1
	if aI == l4 {
		e = j
		goto b
	}
	aJ = aI
	aK = aF&255 | aG<<6
	goto O
Y:
	aA = K & 15
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[46]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l3+B))))
	if int32(uint32(bY)>>(uint(int32(uint32(aB)>>5))%32))&1 == 0 {
		e = j
		goto b
	}
	aF = aB & 63
	aG = aA
	aH = B
	goto Z
P:
	x = b + 1004
	if q&192 != 128 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L <= 0 {
		goto d
	}
	N = L - 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	if uint32((f+62)&255) <= 50 {
		goto aa
	}
	if base.B2i32(N <= 0)|base.B2i32(-65 < base.I32_extend8_s(f)) != 0 {
		goto d
	}
	aP = q & 63
	O = L - 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	if uint32((r+32)&255) <= 20 {
		goto ab
	}
	if base.B2i32(O <= 0)|base.B2i32(-65 < base.I32_extend8_s(r)) != 0 {
		goto d
	}
	aV = L - 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	if 4 < uint32((aW+16)&255) {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[47]))))
	aX = aW & 7
	if int32(uint32(b9)>>(uint(aX)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	aY = r<<12&258048 | aX<<18
	P = aY | (f<<6&4032 | aP)
	aZ = 65534
	if base.B2i32(uint32(P) < 64976)|1|(base.B2i32(P&aZ != aZ)|base.B2i32(1114111 < uint32(aY)))&base.B2i32(65008 <= uint32(P)) != 0 {
		ab = P
		goto i
	}
	D = 1114111
g:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	a0 = D
	a1 = ca
	goto Q
p:
	D = 65533
	goto g
i:
	D = ab
	goto g
ac:
	ab = 65533
	goto i
d:
	goto ac
aa:
	if uint32(f) <= 223 {
		goto ad
	}
	if uint32(f) <= 239 {
		goto ae
	}
	aN = f & 7
	aO = int32(uint32(q)>>4)&11 + 11519472
af:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if int32(uint32(b6)>>(uint(aN)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	D = q&63 | f<<6 - 12288
	goto g
ae:
	aM = 5
	aN = int32(uint32(q)>>(uint(aM)%32)) & aM
	aO = f&15 + 8957455
	goto af
ab:
	if uint32(r) <= 239 {
		goto ag
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[47]))))
	if int32(uint32(b8)>>(uint(r&7)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	goto p
ag:
	aQ = r & 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[46]))))
	if int32(uint32(b7)>>(uint(int32(uint32(f)>>5))%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	C = f<<6&4032 | aQ<<12 | aP
	if base.B2i32(uint32(C) < 64976)|1 != 0 {
		ab = C
		goto i
	}
	aR = 65535
	aS = 65534
	if C&aS == aS {
		goto ah
	}
	aT = C
ai:
	if uint32(C) < 65008 {
		goto aj
	}
	aU = aT
ak:
	D = aU
	goto g
ah:
	aT = aR
	goto ai
aj:
	aU = aR
	goto ak
u:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if 197 < uint32(cg) {
		y = E
		goto h
	}
	goto v
w:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l3+k))))
	if 197 < uint32(ch) {
		y = E
		goto h
	}
	goto x
y:
	m.StepsLeft = c - 1
	cj = Fn16321(m, a5, a4, ac, a3, l2-k, l3+k, l4-k)
	a = m.M
	c = m.StepsLeft
	ad = cj
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+876)) = uint8(l)
	a7 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = a7
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+536)) = uint8(Q)
	a8 = 40
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l2
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 544
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ae
	ba = 43493816
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bb
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bc = b + 504
	bd = b + 8
	m.StepsLeft = c - 1
	cn = Fn16477(m, bc, bd, y, l5)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cp = Fn16169(m, bd)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cr = Fn16169(m, bc)
	a = m.M
	c = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	T = cn
	goto l
B:
	ag = af
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bs
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bq
	bv = 43494952
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bv
	bF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	m.StepsLeft = c - 1
	cB = Fn16565(m, V, b+504, b+8)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	o = cB
	goto e
}
func Fn16695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[48]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+af<<1)+uint32(_consts[49]))))
	l = l0&31 + ag<<2
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[49]))))
	if n&8 == 0 {
		goto z
	}
	o = int32(uint32(n)>>3) & 8190
	x = o + 43646098
	i = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[50]))))
	if i&16384 != 0 {
		goto A
	}
	if i&128 == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i&127)+uint32(_consts[51]))))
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
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43646022
	m.StepsLeft = b
	return 3
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43644448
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
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[49]))))
	l = l0&31 + ad<<2
	goto e
y:
	if uint32(l0) < 56320 {
		goto F
	}
	J = 0
G:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+J)+uint32(_consts[49]))))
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
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[52]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))))
	k = a0<<16 | a1
	goto d
q:
	if l0 != 931 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn16696(m, l1, l2, 1)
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
	aU = Fn16696(m, l1, l2, -1)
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
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[49]))))
	r = c&31 + ax<<2
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[49]))))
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
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[48]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+aC<<1)+uint32(_consts[49]))))
	s = d&31 + aD<<2
h:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[49]))))
	if D&8 == 0 {
		goto S
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8190)+uint32(_consts[50]))))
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[49]))))
	u = e&31 + aJ<<2
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[49]))))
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
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[48]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+aO<<1)+uint32(_consts[49]))))
	v = f&31 + aP<<2
j:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[49]))))
	if F&8 == 0 {
		goto ab
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8190)+uint32(_consts[50]))))
	U = int32(uint32(aQ)>>7) & 96
ac:
	if U == 96 {
		goto Y
	}
	j = t
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43646016
	m.StepsLeft = b
	return 3
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43646010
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
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[49]))))
	p = g&31 + al<<2
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[49]))))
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
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[48]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+aq<<1)+uint32(_consts[49]))))
	q = h&31 + ar<<2
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[49]))))
	if A&8 == 0 {
		goto aj
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8190)+uint32(_consts[50]))))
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
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+K)+uint32(_consts[49]))))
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
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[48]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+ai<<1)+uint32(_consts[49]))))
	p = g&31 + aj<<2
	goto l
ap:
	K = 640
	goto aq
ae:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(y)>>3)&8190)+uint32(_consts[50]))))
	z = int32(uint32(am)>>7) & 96
	goto af
ah:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[49]))))
	q = h&31 + ao<<2
	goto m
ai:
	if uint32(h) < 56320 {
		goto ar
	}
	L = 0
as:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+L)+uint32(_consts[49]))))
	q = h&31 + ap<<2
	goto m
ar:
	L = 640
	goto as
aj:
	B = A & 96
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43646004
	m.StepsLeft = b
	return 2
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43646000
	m.StepsLeft = b
	return 2
al:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 43644448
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
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+N)+uint32(_consts[49]))))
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
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[48]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+au<<1)+uint32(_consts[49]))))
	r = c&31 + av<<2
	goto g
au:
	N = 640
	goto av
M:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8190)+uint32(_consts[50]))))
	O = int32(uint32(ay)>>7) & 96
	goto N
P:
	m.StepsLeft = b
	return 0
Q:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[49]))))
	s = d&31 + aA<<2
	goto h
R:
	if uint32(d) < 56320 {
		goto aw
	}
	P = 0
ax:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+P)+uint32(_consts[49]))))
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
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+R)+uint32(_consts[49]))))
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
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[48]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+aG<<1)+uint32(_consts[49]))))
	u = e&31 + aH<<2
	goto i
az:
	R = 640
	goto aA
W:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8190)+uint32(_consts[50]))))
	S = int32(uint32(aK)>>7) & 96
	goto X
Z:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[49]))))
	v = f&31 + aM<<2
	goto j
aa:
	if uint32(f) < 56320 {
		goto aB
	}
	T = 0
aC:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+T)+uint32(_consts[49]))))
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[51]))))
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
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[52]))))
	k = aZ
	goto d
D:
	ac = -1
	goto E
}
func Fn17525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bS
	dd = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = de
	df = *(*int64)(unsafe.Add(a, _consts[57]))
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
	e = Fn17664(m, c+32, l3)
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
	Fn17667(m, e)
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
	f = Fn15493(m, aj)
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
	Fn17667(m, e)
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
	j = Fn15493(m, aI<<10)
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
	Fn17667(m, e)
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
	Fn17526(m, n, d, bx)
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
	Fn17526(m, n, d, bB)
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
	Fn17526(m, n, d, bF)
	a = m.M
	b = m.StepsLeft
	goto aZ
aL:
	bK = 0
	m.StepsLeft = b - 1
	c8 = Fn17527(m, g, bJ, I, bK, bK, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 43723308
	goto a
D:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if db != 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 43723236
	goto E
}
func Fn17641(m *base.Module, l0 int32, l1 int32) {
	n := m.StepsLeft
	a := m.M
	var ak, e, J, x, y, aL, d, b5, b6, aM, r, aN, v, s, w, t int32
	var f, z, b7, K, b8, b9, A, aO, aP, al, aQ, ca, aR, aS, cb, aT int32
	var cc, am, aU, cd, aV, aW, ce, g, h, j, L, cf, aX, cg, aY, aZ int32
	var a0, ch, an, ci, a1, cj, a2, ao, a3, N, ck, cl, a4, cm, a5, a6 int32
	var ap, o, a7, q, a8, a9, cn, co, ba, cp, bb, bc, bd, B, O, cq int32
	var cr, C, be, bf, aq, bg, bh, cs, bi, ct, ar, bj, cu, as, bk, cv int32
	var P, Q, cw, bl, at, bm, cx, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, cy, R, S, T, U, V, b, i, p, c, W, cz, cA, cB, D int32
	var X, cC, bx, by, bz, cD, Y, bA, u, Z, aa, cE, bB, bC, au, bD int32
	var bE, cF, bF, cG, av, bG, cH, ab, bH, cI, cJ, cK, ac, bI, bJ, cL int32
	var bK, cM, aw, bL, cN, cO, bM, ax, cP, ay, cQ, cR, bN, bO, bP, az int32
	var bQ, cS, aA, bR, cT, cU, aB, bS, cV, E, ad, cW, aC, cX, F, aD int32
	var aE, G, aF, bT, cY, bU, bV, cZ, ae, aG, aH, bW, aI, bX, bY, aJ int32
	var bZ, b0, b1, aK, af, H, I, c0, b2, b3, b4, ag, ah, ai, aj, c1 int32
	var k, l int32
	_ = c0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(J) {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(x) {
		goto A
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = n
	return
A:
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if aL != 0 {
		goto B
	}
	if uint32(x) <= uint32(y) {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = J
	r = y
	aN = b6
	v = int32(uint32(b5) >> 7)
D:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	s = aM
	w = aN
	t = 0
E:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	f = r + t
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if b7 == 10 {
		goto F
	}
	g = s
	h = w
G:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(j) <= 160 {
		goto H
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if j != 8204 {
		goto I
	}
	if an == 0 {
		aJ = g
		bZ = h
		goto j
	}
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cj)
	R = g
	S = h
	T = 8204
	U = 232
	V = v
c:
	b = R
	i = S
	p = T
	c = U
	W = V
k:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if base.B2i32(cz != 256)|base.B2i32(an != 2673)|base.B2i32(uint32(p-2384) < 4294967216) != 0 {
		goto l
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))))
	if cA&1 == 0 {
		goto l
	}
	cB = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cB)
	D = c<<16 | c
	X = D | 59392
	if uint32(b) < uint32(e) {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D&16711680 != 0 {
		goto K
	}
	ac = ab
L:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(ac)+63)))
	bJ = 1
	cL = bI + bJ
	*(*uint8)(unsafe.Add(a, uint32(ac)+63)) = uint8(cL)
	bK = 76
	cM = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bI+ac+bK))) = uint8(cM)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aw)+63)))
	cN = bL + bJ
	*(*uint8)(unsafe.Add(a, uint32(aw)+63)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(aw+bL+bK))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = b
	l = f + 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.StepsLeft = n
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c1)+56)) = ah
	k = ag
	l = ai
	goto a
m:
	if uint32(x) <= uint32(H) {
		ag = aK
		ah = af
		ai = H
		aj = 0
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	c0 = base.B2i32(I&64512 == 56320)
	if I&64512 == 56320 {
		goto M
	}
	b2 = af
N:
	if I&64512 == 56320 {
		goto O
	}
	b3 = 0
P:
	if I&64512 == 56320 {
		goto Q
	}
	b4 = 12
R:
	ag = aK
	ah = b2
	ai = H + b3
	aj = b4
	goto b
B:
	aK = J
	af = aL
	H = y
	goto m
C:
	k = J
	l = y
	goto a
S:
	k = b1
	l = f + 2
	goto a
n:
	goto S
j:
	b0 = t + 2
	if uint32(r+b0) < uint32(x) {
		s = aJ
		w = bZ
		t = b0
		goto E
	}
	b1 = aJ
	goto n
o:
	k = bX
	l = bY
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(v*12)+uint32(_consts[59])))
	if uint32(s) < uint32(e) {
		goto T
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(z)+63)))
	aS = 1
	cb = aR + aS
	*(*uint8)(unsafe.Add(a, uint32(z)+63)) = uint8(cb)
	aT = 76
	cc = 239
	*(*uint8)(unsafe.Add(a, uint32(z+aR+aT))) = uint8(cc)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(am)+63)))
	cd = aU + aS
	*(*uint8)(unsafe.Add(a, uint32(am)+63)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(am+aU+aT))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = s
	l = f
	goto a
p:
	aW = s + 2
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ce {
		bX = aW
		bY = f
		goto o
	}
	g = aW
	h = aV
	goto G
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = 239
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b9)
	A = s + 1
	if w != 0 {
		goto U
	}
	if !(uint32(e) <= uint32(A)) {
		*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(K)
		aV = 0
		goto p
	}
V:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(al)+63)))
	ca = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(al)+63)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(al+aQ+76))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = A
	l = f
	goto a
U:
	aO = 1
	aP = (f-b8)>>(uint(aO)%32) - aO
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if uint32(e) <= uint32(A) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aP
	aV = w + 8
	goto p
H:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = j
	if uint32(g) < uint32(e) {
		goto W
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(L)+63)))
	cg = aX + 1
	*(*uint8)(unsafe.Add(a, uint32(L)+63)) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(L+aX+76))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = g
	l = f + 2
	goto a
q:
	a0 = g + 1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ch {
		b1 = a0
		goto n
	}
	aJ = a0
	bZ = aZ
	goto j
X:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = (f-cf+2)>>(uint(aY)%32) - aY
	aZ = h + 4
	goto q
W:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	if h != 0 {
		goto X
	}
	aZ = 0
	goto q
d:
	bX = aI
	bY = f + 2
	goto o
e:
	bW = f + 2
	if uint32(bW) < uint32(x) {
		aM = ae
		r = bW
		aN = aG
		v = aH
		goto D
	}
	aI = ae
	goto d
Y:
	a2 = 65535
	ao = j - 2304
	if 1151 < uint32(ao&a2) {
		bn = g
		bo = h
		bp = j
		bq = a2
		br = v
		goto r
	}
	if uint32((j-2406)&65535) <= 65533 {
		goto Z
	}
	o = j
	a7 = 1
	q = v
aa:
	a8 = o & 255
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[60]))))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[61]))))
	if cn&co != 0 {
		goto ab
	}
	ba = -1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if cp != 768 {
		goto ac
	}
	bb = a9
ad:
	if o != 2353 {
		goto ae
	}
	bc = bb
af:
	bd = bc
ag:
	B = bd & 65535
	if a7 == 0 {
		goto ah
	}
	P = g
	Q = h
ai:
	if o != 2417 {
		bn = P
		bo = Q
		bp = o
		bq = B
		br = q
		goto r
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if cw != 256 {
		bs = Q
		bt = o
		bu = B
		bv = q
		bw = P
		goto s
	}
	ae = P
	aG = Q
	aH = q
	goto e
I:
	if j != 8205 {
		goto Y
	}
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ci)
	if an != 0 {
		goto aj
	}
	a1 = 217
ak:
	R = g
	S = h
	T = 8205
	U = a1
	V = v
	goto c
aj:
	a1 = 233
	goto ak
s:
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cy)
	b = bw
	i = bs
	p = bt
	c = bu
	W = bv
	goto k
r:
	bs = bo
	bt = bp
	bu = bq
	bv = br
	bw = bn
	goto s
Z:
	a3 = int32(uint32(ao&65408) >> 7)
	N = ao & 1920
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if N != ck {
		goto t
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if cl != 0 {
		goto t
	}
	a5 = 1
al:
	if N != 256 {
		goto am
	}
	switch j - 2672 {
	case 0:
		ap = 2562
		goto u
	case 1:
		goto an
	default:
	}
am:
	ap = j
u:
	o = ap - N
	a7 = a5
	q = a3
	goto aa
t:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a4)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	cm = *(*int32)(unsafe.Add(a, uint32(a3*12)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	a5 = a4
	goto al
an:
	a6 = 2673
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(a6)
	ap = a6
	goto u
ab:
	bd = a9
	goto ag
ac:
	bb = ba
	goto ad
ae:
	bc = ba
	goto af
v:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(at)+63)))
	cx = bm + 1
	*(*uint8)(unsafe.Add(a, uint32(at)+63)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(at+bm+76))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	b = C
	i = bl
	p = o
	c = B
	W = q
	goto k
ah:
	O = *(*int32)(unsafe.Add(a, uint32(q*12)+uint32(_consts[59])))
	if uint32(g) < uint32(e) {
		goto ao
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(aq)+63)))
	bh = 1
	cs = bg + bh
	*(*uint8)(unsafe.Add(a, uint32(aq)+63)) = uint8(cs)
	bi = 76
	ct = 239
	*(*uint8)(unsafe.Add(a, uint32(aq+bg+bi))) = uint8(ct)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ar)+63)))
	cu = bj + bh
	*(*uint8)(unsafe.Add(a, uint32(ar)+63)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(ar+bj+bi))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	R = g
	S = h
	T = o
	U = B
	V = q
	goto c
w:
	bk = g + 2
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cv {
		R = bk
		S = as
		T = o
		U = B
		V = q
		goto c
	}
	P = bk
	Q = as
	goto ai
ap:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bf
	as = h + 8
	goto w
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cr = 239
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cr)
	C = g + 1
	if h != 0 {
		goto aq
	}
	if uint32(e) <= uint32(C) {
		bl = 0
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(O)
	as = 0
	goto w
aq:
	be = 1
	bf = (r-cq+t+2)>>(uint(be)%32) - be
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if uint32(C) < uint32(e) {
		goto ap
	}
	bl = h + 4
	goto v
f:
	if uint32(F) < uint32(e) {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(aF)+63)))
	cY = bT + 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+63)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(aF+bT+76))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = F
	l = f + 2
	goto a
as:
	cX = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cX)
	F = b + 2
	aD = Y
	aE = bz
	G = 0
	goto f
l:
	if c != 232 {
		goto at
	}
	cQ = 232
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cQ)
	if uint32(e) <= uint32(b) {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = 1
	bO = (r-cR+t+2)>>(uint(bN)%32) - bN
au:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	bP = b + 1
	if i != 0 {
		goto av
	}
	E = bP
	ad = 0
h:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cW <= 0 {
		ae = E
		aG = ad
		aH = W
		goto e
	}
	aI = E
	goto d
J:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = 1
	by = (r - cC + t + 2) >> (uint(bx) % 32)
	bz = by - bx
	if uint32(D) < 65536 {
		goto aw
	}
	cD = int32(uint32(D) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cD)
	Y = b + 1
	if i == 0 {
		goto ax
	}
	bA = by - 2
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	u = Y
	Z = bA
	aa = i + 4
ay:
	if uint32(e) <= uint32(u) {
		bC = u
		goto x
	}
	cE = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cE)
	bB = u + 1
	if aa == 0 {
		F = bB
		aD = u
		aE = Z
		G = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	F = bB
	aD = u
	aE = Z
	G = aa + 4
	goto f
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(au)+63)))
	bE = 1
	cF = bD + bE
	*(*uint8)(unsafe.Add(a, uint32(au)+63)) = uint8(cF)
	bF = 76
	cG = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(au+bD+bF))) = uint8(cG)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(av)+63)))
	cH = bG + bE
	*(*uint8)(unsafe.Add(a, uint32(av)+63)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(av+bG+bF))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = bC
	l = f + 2
	goto a
ax:
	if uint32(Y) < uint32(e) {
		goto as
	}
	bC = Y
	goto x
aw:
	u = b
	Z = bz
	aa = i
	goto ay
K:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ab)+63)))
	cI = bH + 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+63)) = uint8(cI)
	cJ = int32(uint32(D) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bH+ab+76))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = cK
	goto L
az:
	aC = f + 2
	if p&63488 != 55296 {
		ag = b
		ah = p
		ai = aC
		aj = 10
		goto b
	}
	if p&1024 == 0 {
		aK = b
		af = p
		H = aC
		goto m
	}
	ag = b
	ah = p
	ai = aC
	aj = 12
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	E = bP
	ad = i + 4
	goto h
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(aB)+63)))
	cV = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+63)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(aB+bS+76))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = b
	l = f + 2
	goto a
aA:
	if c&65280 == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aA)+63)))
	cT = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+63)) = uint8(cT)
	cU = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aA+bR+76))) = uint8(cU)
	goto g
y:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(az)+63)))
	cS = bQ + 1
	*(*uint8)(unsafe.Add(a, uint32(az)+63)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(az+bQ+76))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = ay
	l = f + 2
	goto a
aB:
	if uint32(e) <= uint32(ay) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c)
	E = b + 2
	ad = 0
	goto h
at:
	if c == 65535 {
		goto az
	}
	if uint32(e) <= uint32(b) {
		goto aA
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = 1
	ax = (r-cO+t+2)>>(uint(bM)%32) - bM
	if uint32(c) <= 255 {
		bO = ax
		goto au
	}
	cP = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cP)
	ay = b + 1
	if i == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if uint32(e) <= uint32(ay) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax
	E = b + 2
	ad = i + 8
	goto h
z:
	bV = aD + 2
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cZ {
		aI = bV
		goto d
	}
	ae = bV
	aG = bU
	aH = W
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	bU = G + 4
	goto z
ar:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(c)
	if G != 0 {
		goto aC
	}
	bU = 0
	goto z
M:
	b2 = I + af<<10 - 56613888
	goto N
O:
	b3 = 2
	goto P
Q:
	b4 = 10
	goto R
}
func Fn18401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	if c7 <= c {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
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
	Fn18374(m, ei, c, l3, l4)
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
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(c)>>10)&4194302)+uint32(_consts[65]))))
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
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bp+int32(uint32(c)>>10)&4194302)+uint32(_consts[65]))))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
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
	fp = Fn15607(m, k+80)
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
	fn = Fn15607(m, d+16)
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
	R = Fn16265(m, l4)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 11519572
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
	du = Fn23700(m, by, bx, av<<1)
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
	dZ = Fn15607(m, d+80)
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
	dX = Fn15607(m, d+b8)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	k = d
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 11519572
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
	dF = Fn15619(m, l1, bE, ax)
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
	aA = Fn15543(m, bI+az<<1, bL)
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
	dQ = Fn16268(m, dP)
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
	dT = Fn15607(m, d+16)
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
	r = Fn15603(m, i+80, l2, Q)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	cl = 0
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cm < cl {
		goto bA
	}
	cn = cm >> 5
bB:
	m.StepsLeft = b - 1
	eI = Fn15645(m, g, l1, cl, cn)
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
	eL = Fn15645(m, eI, r, co, cq)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16113(m, e+304, r)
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
	v = Fn15493(m, 88)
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
	Fn15753(m, s, v, l4)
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
	fj = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fl = Fn15607(m, r)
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
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+int32(uint32(c)>>10)&4194302)+uint32(_consts[65]))))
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
	cd = Fn18402(m, e, c, aj, 1, l4)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn18374(m, ef, c, cd, l4)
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
	*(*int32)(unsafe.Add(a, uint32(I))) = 11519572
	m.StepsLeft = b - 1
	al = Fn18400(m, e, I, H, l4)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eq = Fn15607(m, I)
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
	Fn18374(m, et, c, al<<13|199, l4)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ev = Fn16072(m, e+84, c)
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
	ff = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fh = Fn15607(m, r)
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
	t = Fn15493(m, 88)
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
	Fn15753(m, s, t, l4)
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
	eQ = Fn15601(m, t+4, g)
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
	e3 = Fn15534(m, a9+cy)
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
	e7 = Fn15601(m, v+4, g)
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
func Fn19668(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn15940(m, c+260)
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
	Fn16610(m, q)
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
	es = Fn15938(m, x)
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
	Fn16610(m, S)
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
	U = Fn20274(m, B)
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
	Fn15957(m, au, o)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn15945(m, x, au)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn15938(m, au)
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
	cA = Fn15959(m, x)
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
	Fn698(m, 1, 8744024, c+16)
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
	eq = *(*int32)(unsafe.Add(a, _consts[67]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[68]))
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
	A = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn16617(m, S, 1, 8729689)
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
	Fn16616(m, 1, 8697965)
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
	Fn16616(m, 1, 8697991)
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
	Fn16616(m, 1, 8850387)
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
	cl = Fn4496(m, c+28, 0, 8481902, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn16616(m, 1, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4982(m, cp)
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
	cr = Fn20273(m)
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
	cF = Fn19666(m, ba, cE, bb, x, S, c+244, c+28, c+243)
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
	bg = Fn19569(m, ap, aq, S, 4)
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
	Fn16604(m, c+236, c+232, ao, ar, bi)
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
	Fn16616(m, bj, 8926442)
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
	bm = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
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
	Y = Fn15493(m, 776)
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
	bB = Fn15942(m, h+84, o, aA, aA, aA)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dM = Fn19372(m, Y, f, bB, g)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dO = Fn15938(m, bB)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ac = dM
l:
	m.StepsLeft = b - 1
	dQ = Fn15607(m, f)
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
	ec = Fn5039(m, o)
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
	bp = Fn15942(m, h+84, o, ax, ax, ax)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cT = Fn19442(m, aw, V, bp)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn15938(m, bp)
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
	cO = Fn15936(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cQ = Fn19442(m, aw, V, cO)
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
	c1 = Fn15534(m, W)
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
	d = Fn16871(m, Y)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 43788180
	*(*int32)(unsafe.Add(a, uint32(d))) = 43786872
	m.StepsLeft = b - 1
	c6 = Fn15601(m, d+336, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+468)) = uint16(bt)
	bu = 11519572
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = bu
	*(*uint16)(unsafe.Add(a, uint32(d)+404)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = bu
	m.StepsLeft = b - 1
	c8 = Fn15936(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aa = Fn15943(m, d+528, c8)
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
	Fn15590(m, d+400)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, d+464)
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
	dy = Fn19290(m, aa, g)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+732)) = dy
	m.StepsLeft = b - 1
	Fn19369(m, d, aa, g)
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
	du = Fn18926(m, aa)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dw = Fn19186(m, du, aa, g)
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
	Fn16616(m, bE, 8769213)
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
	Fn19665(m, C, 1, dW, dX)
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
	Fn16616(m, bD, 8568810)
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
	Fn4982(m, U)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4982(m, bH)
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
func Fn21506(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var s, k, as, at, D, au, t, av, aw, E, u, ax, F, G, H, ay int64
	var az, aA, d, g, I, aB, aC, aD, J, K, v, L, aE, aF, c, bo int64
	var bp, bq, br, aG, aH, aI, w, aJ, N, aK, aL, e, aM, aN, x, O int64
	var P, aO, Q, h, R, f, aP, aQ, i, y, S, j int64
	var l, bs, aR, T, bt, aS, bu, bv, aT, U, bw, bx, by, aU, z, aV int32
	var bz, aW, bA, bB, bC, bD, bE, aX, bF, aY, bG, aZ, a0, bH, bI, bJ int32
	var V, W, bK, X, a1, Y, bL, a2, a3, Z, bM, aa, A, a4, bN, bO int32
	var a5, bP, bQ, ab, a6, bR, bS, bT, a7, a8, a9, B, ac, bU, bV, bW int32
	var ad, ae, bX, bY, ba, bb, bZ, b0, bc, af, bd, b1, ag, ah, be, b2 int32
	var b3, ai, b4, b5, C, n, o, bf, bg, b6, bh, aj, p, bi, ak, al int32
	var am, an, bj, ao, bk, q, bl, bm, bn, b7, ap, aq, r, b8, ar, b9 int32
	var ca int32
	s = 0
	k = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[70]))))
	switch bs {
	case 0:
		goto t
	case 1:
		goto u
	case 2, 27:
		e = k
		goto c
	case 3:
		goto k
	case 4, 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 21:
		goto L
	case 22:
		goto M
	case 23:
		goto N
	case 24:
		goto O
	case 25:
		goto P
	case 26:
		goto Q
	default:
	case 29:
		goto R
	case 30:
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
a:
	i = 1
e:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 2
d:
	m.StepsLeft = b
	return j
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	j = S
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	j = y
	goto d
f:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))))
	if b8&70 == 0 {
		i = f
		goto e
	}
	ar = base.I32_wrap_i64(f) + l0 + 1
	aP = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	aQ = aP + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[71]))))
	if ca&70 != 0 {
		ar = ar + 1
		aP = aQ
		goto T
	}
	i = aQ
	goto e
j:
	C = 0
	n = a0
	o = aZ
	x = s
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((n-58)&255) <= 245 {
		goto V
	}
	bg = o
W:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C+(l0+1)))))
	C = C + 1
	n = b6
	o = bg
	x = x + 1
	goto U
c:
	ai = l0 + base.I32_wrap_i64(e)
	aM = e - 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aM + 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[71]))))
	if b5&70 != 0 {
		ai = ai + 1
		aM = aN
		goto X
	}
	S = aN
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 110
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return 0
S:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b2 != 187 {
		e = k
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if b3 != 191 {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return 3
t:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b0 != 39 {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 155
	bc = l0 + 1
	aI = 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aI + 1
	af = bc + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[71]))))
	if b1&8 != 0 {
		bc = af
		aI = w
		goto Y
	}
	if bd == 39 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	ag = af
	N = w
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	be = 0
	if base.B2i32(ah == be)|base.B2i32(ah == 39) == be {
		goto ac
	}
	aK = N
	aL = base.I64_extend_i32_u(base.B2i32(ah != 0))
ad:
	m.StepsLeft = b
	return aL + aK
u:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[70]))))
	if 2 < uint32(bQ) {
		e = k
		goto c
	}
	ab = l0 + 2
	aF = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = aF + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[70]))))
	if uint32(bR) < 3 {
		ab = ab + 1
		aF = c
		goto ae
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[71]))))
	if bS&70 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(c)-1))))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[72]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[72]))))
	bq = base.I64_rem_s(bo*3^bp<<2^c, int64(127))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bq))+uint32(_consts[73]))))
	if a8 != 0 {
		goto ag
	}
m:
	m.StepsLeft = b
	return c
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a2 == 0 {
		goto ah
	}
	a3 = a2
	d = 1
	g = s
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = a3 & 255
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[71]))))
	if bM&70 != 0 {
		goto aj
	}
	if base.B2i32(Z != 40)|base.B2i32(g <= 0) == 0 {
		goto ak
	}
	if Z != 58 {
		v = d
		L = g
		goto n
	}
	aC = d + 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(aC)))))
	if bO != 58 {
		v = d
		L = g
		goto n
	}
	aD = aC
	J = g
al:
	K = aD + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(K)))))
	if a5 != 0 {
		a3 = a5
		d = K
		g = J
		goto ai
	}
	v = K
	L = J
n:
	if L != 0 {
		i = v
		goto e
	}
	aE = v
am:
	y = aE
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	Y = l0 + 1
	az = s
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = az + 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 246 <= uint32((bL-58)&255) {
		Y = Y + 1
		az = aA
		goto an
	}
	i = aA
	goto e
ao:
	X = l0 + 1
	H = 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a1 == 0 {
		y = H
		goto g
	}
	ay = H + 1
	if a1 != 93 {
		X = X + 1
		H = ay
		goto ap
	}
	S = ay
	goto i
k:
	aZ = 156
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a0 != 48 {
		goto j
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bH|32 != 120 {
		goto j
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[71]))))
	if bJ&8 == 0 {
		goto j
	}
	V = l0 + 3
	G = 3
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[71]))))
	if bK&8 == 0 {
		goto ar
	}
as:
	V = V + 1
	G = G + 1
	goto aq
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 245 < uint32((bG-58)&255) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 142
	goto a
at:
	aX = aR
	E = 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == l {
		goto av
	}
	ax = E
aw:
	F = ax + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(F)))))
	if aY != 0 {
		aX = aY
		E = F
		goto au
	}
	y = F
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 115
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 103
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	goto a
A:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bE != 124 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 112
	goto b
F:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bD != 61 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	goto b
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bC - 61 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 55
	goto a
C:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bB - 60 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 57
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 54
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bA == 61 {
		goto aE
	}
	aw = 1
aF:
	m.StepsLeft = b
	return aw
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 111
	goto a
G:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if by != 42 {
		goto l
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aU == 0 {
		goto l
	}
	z = l0 + 3
	aV = aU
	t = 3
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 42 {
		goto aH
	}
aI:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aW == 0 {
		av = t
		goto o
	}
	z = z + 1
	aV = aW
	t = t + 1
	goto aG
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 109
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 107
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 22
	goto a
B:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aT = bv - 45
	if aT != 0 {
		goto aJ
	}
	U = l0 + 2
	D = 2
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch bw {
	case 0, 10:
		goto aL
	default:
	}
	U = U + 1
	D = D + 1
	goto aK
x:
	T = l0 + 1
	as = s
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = as + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aS = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[71]))))
	if bu&aS != 0 {
		T = T + aS
		as = at
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	j = at
	goto d
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aR != 0 {
		goto at
	}
	y = 1
	goto g
z:
	if l != 93 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return 1
aN:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 108
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 113
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bx == 62 {
		goto aP
	}
	au = 2
aQ:
	m.StepsLeft = b
	return au
aJ:
	if aT == 17 {
		goto aO
	}
	goto aN
aL:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	j = D
	goto d
aP:
	au = 3
	goto aQ
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	j = av
	goto d
aR:
	av = t + 1
	goto o
aH:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bz == 47 {
		goto aR
	}
	goto aI
aE:
	aw = 2
	goto aF
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 105
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 56
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 106
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 58
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 104
	goto a
aS:
	if l == 39 {
		goto aT
	}
	S = u
	goto i
av:
	u = E + 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(u)))))
	if bF != l {
		goto aS
	}
	ax = u
	goto aw
aT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 118
	j = u
	goto d
ar:
	if W != 95 {
		r = W
		f = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 183
	goto as
ah:
	aE = 1
	goto am
aj:
	aD = d
	J = g + 1
	goto al
ak:
	aa = l0 + base.I32_wrap_i64(d) + 1
	I = d + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if A == 0 {
		goto aV
	}
	aB = I + 1
	if A != 41 {
		goto aW
	}
aX:
	if A == 41 {
		i = aB
		goto e
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return I
aW:
	a4 = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[71]))))
	if bN&a4 == 0 {
		aa = aa + a4
		I = aB
		goto aU
	}
	goto aX
af:
	e = c + 1
	goto c
p:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[74]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bZ
	goto m
ag:
	a9 = a8
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = a9 & 255
	br = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))))
	if c != br {
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[76]))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[77]))))
	if a7&223 != bU {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[78]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bV != bW&223 {
		goto h
	}
	if c < 3 {
		goto p
	}
	ad = l0 + 2
	ae = ac + 44641186
	aG = c - 2
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bX != bY&223 {
		goto h
	}
	ba = 1
	aH = aG - 1
	if base.B2i32(aH == 0) == 0 {
		ad = ad + ba
		ae = ae + ba
		aG = aH
		goto aZ
	}
	goto p
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[79]))))
	if bb != 0 {
		a9 = bb
		goto aY
	}
	goto m
Z:
	aJ = 1
	if w&aJ == 0 {
		aK = w
		aL = aJ
		goto ad
	}
	goto aa
ac:
	ag = ag + 1
	N = N + 1
	goto ab
q:
	if q|32 != 101 {
		r = q
		f = h
		goto f
	}
	bm = l0 + bk
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if uint32((bn-58)&255) <= 245 {
		goto a0
	}
a1:
	if bl == 156 {
		goto a2
	}
a3:
	ap = base.I32_wrap_i64(h) + l0 + 2
	R = h + 2
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((aq-58)&255) <= 245 {
		goto a5
	}
a6:
	ap = ap + 1
	R = R + 1
	goto a4
r:
	p = bh
	ak = o
	am = 154
	P = x
	aj = p
	bi = ak
	al = am
	O = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 0 {
		goto a7
	}
	an = base.I32_wrap_i64(O)
	aO = O
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = an + 1
	Q = aO + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+(l0+1)))))
	if 245 < uint32((ao-58)&255) {
		an = bj
		aO = Q
		goto a8
	}
	if ao != 95 {
		bk = bj
		q = ao
		bl = bi
		h = Q
		goto q
	}
	p = 0
	am = 183
	P = Q
	aj = p
	al = am
	O = P
	goto s
a9:
	bh = 1
	goto r
V:
	if n == 95 {
		bf = 183
		*(*int32)(unsafe.Add(a, uint32(l1))) = bf
		bg = bf
		goto W
	}
	if n != 46 {
		bk = C
		q = n
		bl = o
		h = x
		goto q
	}
	if o != 156 {
		goto a9
	}
	bh = 0
	goto r
a7:
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	p = 1
	ak = al
	aj = p
	bi = ak
	goto s
a0:
	switch bn - 43 {
	case 0, 2:
	default:
		r = q
		f = h
		goto f
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+2))))
	if uint32((b7-58)&255) < 246 {
		r = q
		f = h
		goto f
	}
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 154
	goto a3
a5:
	if aq == 95 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 183
		goto a6
	}
	r = aq
	f = R
	goto f
}
func Fn21523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aX, aY, l, dj, H, I, J, aZ, dk, dl, a0, a1, n, K, a2, dm int32
	var dn, do, L, h, i, a3, N, a4, a5, a6, O, P, a7, dp, dq, a8 int32
	var a9, ba, bb, bc, bd, be, o, dr, ds, Q, R, S, bf, dt, du, bg int32
	var bh, T, bi, j, bj, U, bk, bl, bm, V, W, bn, dv, dw, bo, bp int32
	var bq, br, bs, bt, bu, p, dx, dy, X, Y, Z, bv, dz, dA, bw, bx int32
	var aa, by, bz, ab, q, bA, bB, ac, bC, bD, bE, ad, bF, dB, dC, bG int32
	var bH, bI, bJ, bK, bL, bM, r, dD, dE, ae, af, ag, bN, dF, dG, bO int32
	var bP, ah, bQ, bR, ai, aj, s, bS, bT, bU, dH, dI, t, bV, bW, dJ int32
	var dK, ak, u, al, bX, dL, dM, v, am, bY, dN, bZ, b0, b1, an, b2 int32
	var b3, b4, ao, b5, dO, dP, b6, b7, b8, b9, ca, cb, w, dQ, dR, ap int32
	var aq, ar, cc, dS, dT, dU, cd, ce, dV, cf, dW, dX, dY, cg, ch, ci int32
	var as, cj, ck, cl, at, cm, dZ, d0, cn, co, cp, cq, cr, cs, x, d1 int32
	var d2, au, av, aw, ct, d3, d4, d5, cu, cv, d6, cw, ax, ay, k, cx int32
	var cy, cz, az, cA, cB, aA, aB, cC, d7, d8, cD, cE, cF, cG, cH, cI int32
	var cJ, y, d9, ea, aC, aD, aE, cK, eb, ec, cL, cM, aF, cN, cO, aG int32
	var aH, aI, aJ, aK, aL, aM, f, g, ed, c, d, ee, ef, z, aN, cP int32
	var eg, eh, ei, cQ, cR, cS, aO, cT, cU, cV, aP, cW, ej, ek, cX, cY int32
	var cZ, c0, c1, c2, A, el, em, aQ, aR, aS, c3, en, eo, ep, c4, c5 int32
	var eq, c6, e, B, aT, c7, er, es, C, aU, c8, et, eu, D, aV, c9 int32
	var ev, ew, E, da, ex, ey, db, dc, dd, de, df, dg, F, ez, eA, G int32
	var aW, dh, eB, eC, eD, di, eE int32
	if l2 != 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(L)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto A
	}
	a3 = 0
	N = l1 + 1
	a4 = i
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = (a3 + a4&223) * -1640531535
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a6 != 0 {
		a3 = a5
		N = N + 1
		a4 = a6
		goto B
	}
	O = a5
C:
	P = h + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if a7 != 0 {
		goto D
	}
	a9 = h + 12
	ba = h + 16
E:
	bb = 46129756
	bc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bc == 0 {
		T = bb
		goto d
	}
	bd = ba
	be = bc
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bd)))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if O != dr {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Q = ds
	R = l1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == bf {
		goto H
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[72]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[72]))))
	if dt != du {
		goto i
	}
I:
	bg = 1
	Q = Q + bg
	R = R + bg
	goto G
J:
	B = 7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[80]))))
	if aT == c7 {
		goto L
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[72]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[72]))))
	if er == es {
		goto j
	}
	C = 7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))))
	if aU == c8 {
		goto N
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[72]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[72]))))
	if et == eu {
		goto k
	}
	D = 7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[82]))))
	if aV == c9 {
		goto P
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[72]))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[72]))))
	if ev == ew {
		goto l
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
m:
	k = *(*int32)(unsafe.Add(a, uint32(ay+ax<<4)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cx == 0 {
		goto Q
	}
	cy = 0
	cz = cx
	az = l1 + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = (cy + cz&223) * -1640531535
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cB != 0 {
		cy = cA
		cz = cB
		az = az + 1
		goto R
	}
	aA = cA
S:
	aB = k + 8
	cC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cC != 0 {
		goto T
	}
	cE = k + 12
	cF = k + 16
U:
	cG = 46129756
	cH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cH == 0 {
		aF = cG
		goto e
	}
	cI = cH
	cJ = cF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(cJ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aA != d9 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aC = ea
	aD = l1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == cK {
		goto X
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[72]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[72]))))
	if eb != ec {
		goto n
	}
Y:
	cL = 1
	aC = aC + cL
	aD = aD + cL
	goto W
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < aX {
		goto Z
	}
aa:
	n = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))))
	if K == a2 {
		goto ac
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[72]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[72]))))
	if dm == dn {
		goto o
	}
	m.StepsLeft = b
	return 0
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aY+l<<4)))
	H = dj
	I = l2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J == aZ {
		goto af
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[72]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72]))))
	if dk != dl {
		goto ag
	}
ah:
	a0 = 1
	H = H + a0
	I = I + a0
	goto ae
ag:
	a1 = l + 1
	if a1 != aX {
		l = a1
		goto ad
	}
	goto aa
af:
	if J != 0 {
		goto ah
	}
	ax = l
	ay = aY
	goto m
o:
	n = n + 1
	goto ab
ai:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = 0
	ay = do
	goto m
ac:
	if K == 0 {
		goto ai
	}
	goto o
A:
	O = 0
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	dq = base.I32_rem_u_s(O, dp)
	a8 = a7 + dq<<3
	a9 = a8
	ba = a8 + 4
	goto E
d:
	bi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bi != 0 {
		e = bi
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if i == 0 {
		goto aj
	}
	bj = 0
	U = l1 + 1
	bk = i
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = (bj + bk&223) * -1640531535
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bm != 0 {
		bj = bl
		U = U + 1
		bk = bm
		goto ak
	}
	V = bl
al:
	W = j + 8
	bn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bn != 0 {
		goto am
	}
	bp = j + 12
	bq = j + 16
an:
	br = 46129756
	bs = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bs == 0 {
		aa = br
		goto f
	}
	bt = bq
	bu = bs
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != dx {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = dy
	Y = l1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == bv {
		goto aq
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[72]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[72]))))
	if dz != dA {
		goto p
	}
ar:
	bw = 1
	X = X + bw
	Y = Y + bw
	goto ap
as:
	T = bb
	goto d
i:
	bh = be - 1
	if bh != 0 {
		bd = o
		be = bh
		goto F
	}
	goto as
H:
	if S != 0 {
		goto I
	}
	T = o
	goto d
aj:
	V = 0
	goto al
am:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	dw = base.I32_rem_u_s(V, dv)
	bo = bn + dw<<3
	bp = bo
	bq = bo + 4
	goto an
f:
	by = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if by != 0 {
		e = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 3 <= bz {
		goto at
	}
au:
	ai = 0
	if l1 == ai {
		goto av
	}
	aj = l1
	s = 8808660
	bS = 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bT == 0 {
		goto ax
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[72]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[72]))))
	if bU != dI {
		bW = bU
		goto q
	}
	t = 1
	bV = bS - t
	if uint32(t) < uint32(bV) {
		aj = aj + t
		s = s + t
		bS = bV
		goto aw
	}
	ak = 0
r:
	if ak != 0 {
		e = ai
		goto a
	}
	u = 7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[81]))))
	if al == bX {
		goto az
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[72]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[72]))))
	if dL == dM {
		goto s
	}
	v = 7
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))))
	if am == bY {
		goto aB
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[72]))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[72]))))
	if dW != dX {
		e = ai
		goto a
	}
aC:
	v = v + 1
	goto aA
aD:
	aa = br
	goto f
p:
	bx = bu - 1
	if bx != 0 {
		bt = p
		bu = bx
		goto ao
	}
	goto aD
aq:
	if Z != 0 {
		goto ar
	}
	aa = p
	goto f
at:
	ab = 2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(L+ab<<4)+12))
	bA = 0
	if i != 0 {
		goto aF
	}
	ad = bA
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bF != 0 {
		goto aH
	}
	bH = q + 12
	bI = q + 16
aI:
	bJ = 46129756
	bK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bK == 0 {
		ah = bJ
		goto g
	}
	bL = bI
	bM = bK
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bL)))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ad != dD {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = dE
	af = l1
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == bN {
		goto aL
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[72]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[72]))))
	if dF != dG {
		goto t
	}
aM:
	bO = 1
	ae = ae + bO
	af = af + bO
	goto aK
aF:
	bB = bA
	ac = l1 + 1
	bC = i
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = (bB + bC&223) * -1640531535
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bE != 0 {
		bB = bD
		ac = ac + 1
		bC = bE
		goto aN
	}
	ad = bD
	goto aG
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dC = base.I32_rem_u_s(ad, dB)
	bG = bF + dC<<3
	bH = bG
	bI = bG + 4
	goto aI
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bQ != 0 {
		e = bQ
		goto a
	}
	bR = ab + 1
	if bR != bz {
		ab = bR
		goto aE
	}
	goto au
aO:
	ah = bJ
	goto g
t:
	bP = bM - 1
	if bP != 0 {
		bL = r
		bM = bP
		goto aJ
	}
	goto aO
aL:
	if ag != 0 {
		goto aM
	}
	ah = r
	goto g
av:
	ak = -1
	goto r
q:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[72]))))
	ak = bW - dK
	goto r
ax:
	bW = 0
	goto q
s:
	u = u + 1
	goto ay
aP:
	dY = 8538806
	cg = 0
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ch != 0 {
		goto aQ
	}
	at = cg
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cm != 0 {
		goto aS
	}
	co = j + 12
	cp = j + 16
aT:
	cq = *(*int32)(unsafe.Add(a, uint32(co)))
	if cq != 0 {
		goto aU
	}
aV:
	d6 = *(*int32)(unsafe.Add(a, _consts[84]))
	cw = d6
aW:
	m.StepsLeft = b
	return cw
az:
	if al == 0 {
		goto aP
	}
	goto s
aB:
	if am != 0 {
		goto aC
	}
	dN = 8538787
	bZ = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if b0 != 0 {
		goto aX
	}
	ao = bZ
aY:
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b5 != 0 {
		goto aZ
	}
	b7 = h + 12
	b8 = h + 16
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b9 != 0 {
		goto a1
	}
a2:
	dV = *(*int32)(unsafe.Add(a, _consts[84]))
	cf = dV
a3:
	m.StepsLeft = b
	return cf
aX:
	b1 = b0
	an = 8538788
	b2 = bZ
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = (b2 + b1&223) * -1640531535
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b4 != 0 {
		b1 = b4
		an = an + 1
		b2 = b3
		goto a4
	}
	ao = b3
	goto aY
aZ:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	dP = base.I32_rem_u_s(ao, dO)
	b6 = b5 + dP<<3
	b7 = b6
	b8 = b6 + 4
	goto a0
a1:
	ca = b8
	cb = b9
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ca)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ao != dQ {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ap = dR
	aq = dN
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar == cc {
		goto a7
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[72]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[72]))))
	if dT != dU {
		goto u
	}
a8:
	cd = 1
	ap = ap + cd
	aq = aq + cd
	goto a6
u:
	ce = cb - 1
	if ce != 0 {
		ca = w
		cb = ce
		goto a5
	}
	goto a2
a7:
	if ar != 0 {
		goto a8
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cf = dS
	goto a3
aQ:
	ci = ch
	as = 8538807
	cj = cg
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = (cj + ci&223) * -1640531535
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cl != 0 {
		ci = cl
		as = as + 1
		cj = ck
		goto a9
	}
	at = ck
	goto aR
aS:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	d0 = base.I32_rem_u_s(at, dZ)
	cn = cm + d0<<3
	co = cn
	cp = cn + 4
	goto aT
aU:
	cr = cp
	cs = cq
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(cr)))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if at != d1 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	au = d2
	av = dY
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw == ct {
		goto bc
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[72]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[72]))))
	if d4 != d5 {
		goto v
	}
bd:
	cu = 1
	au = au + cu
	av = av + cu
	goto bb
v:
	cv = cs - 1
	if cv != 0 {
		cr = x
		cs = cv
		goto ba
	}
	goto aV
bc:
	if aw != 0 {
		goto bd
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = d3
	goto aW
Q:
	aA = 0
	goto S
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d8 = base.I32_rem_u_s(aA, d7)
	cD = cC + d8<<3
	cE = cD
	cF = cD + 4
	goto U
e:
	cN = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if cN != 0 {
		e = cN
		goto a
	}
	cO = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aG == cO {
		goto be
	}
	if aG&223 != 83 {
		goto bf
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aH == 0 {
		goto bg
	}
	if aH&223 != 81 {
		goto bh
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aI == 0 {
		goto bi
	}
	if aI&223 != 76 {
		goto bj
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aJ == 0 {
		goto bk
	}
	if aJ&223 != 73 {
		goto bl
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aK == 0 {
		goto bm
	}
	if aK&223 != 84 {
		goto bn
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aL == 0 {
		goto bo
	}
	if aL&223 != 69 {
		goto bp
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aM == 0 {
		goto bq
	}
	if aM == 95 {
		goto br
	}
	f = 8808666
	g = aM + 44640560
c:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = f
	d = ed
b:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[72]))))
	if d != ef {
		e = cO
		goto a
	}
br:
	if ax == 1 {
		goto J
	}
	z = 7
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[81]))))
	if aN == cP {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[72]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[72]))))
	if eg == eh {
		goto w
	}
	m.StepsLeft = b
	return 0
bu:
	aF = cG
	goto e
n:
	cM = cI - 1
	if cM != 0 {
		cI = cM
		cJ = y
		goto V
	}
	goto bu
X:
	if aE != 0 {
		goto Y
	}
	aF = y
	goto e
be:
	c = 8808660
	d = 0
	goto b
bf:
	f = 8808660
	g = aG + 44640560
	goto c
bg:
	c = 8808661
	d = 0
	goto b
bh:
	f = 8808661
	g = aH + 44640560
	goto c
bi:
	c = 8808662
	d = 0
	goto b
bj:
	f = 8808662
	g = aI + 44640560
	goto c
bk:
	c = 8808663
	d = 0
	goto b
bl:
	f = 8808663
	g = aJ + 44640560
	goto c
bm:
	c = 8808664
	d = 0
	goto b
bn:
	f = 8808664
	g = aK + 44640560
	goto c
bo:
	c = 8808665
	d = 0
	goto b
bp:
	f = 8808665
	g = aL + 44640560
	goto c
bq:
	c = 8808666
	d = 0
	goto b
w:
	z = z + 1
	goto bs
bv:
	ei = 8538806
	cQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if cR != 0 {
		goto bw
	}
	aP = cQ
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if cW != 0 {
		goto by
	}
	cY = k + 12
	cZ = k + 16
bz:
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if c0 != 0 {
		goto bA
	}
bB:
	eq = *(*int32)(unsafe.Add(a, _consts[84]))
	c6 = eq
bC:
	e = c6
	goto a
bt:
	if aN == 0 {
		goto bv
	}
	goto w
bw:
	cS = cR
	aO = 8538807
	cT = cQ
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = (cT + cS&223) * -1640531535
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cV != 0 {
		cS = cV
		aO = aO + 1
		cT = cU
		goto bD
	}
	aP = cU
	goto bx
by:
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	ek = base.I32_rem_u_s(aP, ej)
	cX = cW + ek<<3
	cY = cX
	cZ = cX + 4
	goto bz
bA:
	c1 = cZ
	c2 = c0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c1)))
	el = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aP != el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aQ = em
	aR = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS == c3 {
		goto bG
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[72]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[72]))))
	if eo != ep {
		goto x
	}
bH:
	c4 = 1
	aQ = aQ + c4
	aR = aR + c4
	goto bF
x:
	c5 = c2 - 1
	if c5 != 0 {
		c1 = A
		c2 = c5
		goto bE
	}
	goto bB
bG:
	if aS != 0 {
		goto bH
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c6 = en
	goto bC
j:
	B = B + 1
	goto K
h:
	E = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	da = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if da != 0 {
		goto bI
	}
	dc = E + 12
	dd = E + 16
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(dc)))
	if de != 0 {
		goto bK
	}
bL:
	eE = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b
	return eE
L:
	if aT == 0 {
		goto h
	}
	goto j
k:
	C = C + 1
	goto M
N:
	if aU == 0 {
		goto h
	}
	goto k
l:
	D = D + 1
	goto O
P:
	if aV == 0 {
		goto h
	}
	goto l
bI:
	ex = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ey = base.I32_rem_u_s(int32(1927239730), ex)
	db = da + ey<<3
	dc = db
	dd = db + 4
	goto bJ
bK:
	df = de
	dg = dd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ez != 1927239730 {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G+eA))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[85]))))
	if aW == dh {
		goto bO
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[72]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[72]))))
	if eC != eD {
		goto y
	}
bP:
	G = G + 1
	goto bN
y:
	di = df - 1
	if di != 0 {
		df = di
		dg = F
		goto bM
	}
	goto bL
bO:
	if aW != 0 {
		goto bP
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b
	return eB
}
func Fn22374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, eF, d, cl, cm, at, Z, au, cn, av, z, co, cp, eG, cq, cr int32
	var aw, eH, eI, eJ, cs, ct, o, eK, eL, eM, eN, eO, eP, eQ, ax, ay int32
	var A, eR, az, eS, aA, aB, cu, cv, aC, eT, eU, aD, aE, eV, B, C int32
	var aF, aa, cw, cx, aG, cy, aH, D, cz, cA, eW, cB, cC, aI, eX, eY int32
	var eZ, cD, cE, p, e0, e1, e2, e3, e4, e5, e6, aJ, aK, E, e7, aL int32
	var e8, aM, aN, cF, cG, aO, e9, fa, aP, aQ, fb, F, G, fc, cH, aR int32
	var ab, aS, cI, fd, aT, aU, fe, cJ, cK, aV, H, cL, cM, ff, cN, cO int32
	var aW, fg, fh, fi, cP, cQ, q, fj, fk, fl, fm, fn, fo, fp, aX, aY int32
	var I, fq, aZ, fr, a0, a1, cR, cS, a2, fs, cT, ac, ad, cU, ft, fu int32
	var cV, fv, fw, ae, cW, cX, a3, cY, fx, a4, af, cZ, fy, a5, J, c0 int32
	var c1, fz, c2, c3, a6, fA, fB, fC, c4, c5, r, fD, fE, fF, fG, fH int32
	var fI, fJ, a7, a8, K, fK, a9, fL, ba, bb, c6, c7, ag, fM, bc, bd int32
	var ah, c8, c9, be, da, db, fN, bf, ai, dc, fO, bg, L, dd, de, fP int32
	var df, dg, bh, fQ, fR, fS, dh, di, s, fT, fU, fV, fW, fX, fY, fZ int32
	var bi, bj, N, f0, bk, f1, bl, bm, dj, dk, aj, f2, bn, bo, bp, ak int32
	var bq, dl, f3, g, O, br, bs, k, bt, dm, f4, bu, bv, f5, dn, bw int32
	var P, do, dp, f6, dq, dr, bx, f7, f8, f9, ds, dt, t, ga, gb, gc int32
	var gd, ge, gf, gg, by, bz, Q, gh, bA, gi, bB, bC, du, dv, al, gj int32
	var u, bD, dw, e, am, bE, dx, gk, bF, bG, gl, dy, bH, R, dz, dA int32
	var gm, dB, dC, bI, gn, gp, gq, dD, dE, v, gr, gs, gt, gu, gv, gw int32
	var gx, bJ, bK, S, gy, bL, gz, bM, bN, dF, dG, an, gA, dH, dI, ao int32
	var bO, ap, i, dJ, dK, T, f, y, bP, bQ, l, bR, dL, gB, bS, bT int32
	var dM, bU, U, dN, dO, gC, dP, dQ, bV, gD, gE, gF, dR, dS, w, gG int32
	var gH, gI, gJ, gK, gL, gM, bW, bX, V, gN, bY, gO, bZ, b0, dT, dU int32
	var aq, gP, b1, W, dV, h, dW, b2, dX, dY, gQ, b3, b4, dZ, b5, X int32
	var d0, d1, gR, d2, d3, b6, gS, gT, gU, d4, d5, x, gV, gW, gX, gY int32
	var gZ, g0, g1, b7, b8, Y, g2, b9, g3, ca, cb, d6, d7, ar, g4, cc int32
	var cd, as, d8, d9, ce, cf, cg, ea, eb, ec, ch, ed, ci, g5, cj, ee int32
	var ef, g6, g7, eg, g8, g9, ck, n, eh, ha, hb, hc, hd, he, hf, ei int32
	var hg, hh, hi, hj, ej, hk, ek, hl, el, hm, hn, ho, hp, hq, em, b int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE int64
	_ = f3
	j = 0
	eF = m.G0
	d = eF - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	cm = cl + l3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if at&15 != 12 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cH+l1))))
	if aR&15 != 12 {
		goto an
	}
ao:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ae) <= uint32(l3) {
		goto ap
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+l3))))
	a3 = int32(uint32(cX) >> 4)
	if 192 <= uint32(cX) {
		goto aq
	}
	a4 = a3
	af = 1
ar:
	cZ = a4 & 255
	et = base.I64_extend_i32_u(af) + (base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(a4)&255)
	if uint64(et) <= uint64(base.I64_extend_i32_u(ae)) {
		bc = cZ
		bd = af
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(et) <= uint64(base.I64_extend_i32_u(ae-fy)) {
		bc = cZ
		bd = af
		goto o
	}
	b = 2
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
p:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if hq != 0 {
		goto as
	}
	em = 0
at:
	b = em
	goto a
am:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(Z) <= uint32(l3) {
		goto au
	}
	au = int32(uint32(at) >> 4)
	if 192 <= uint32(at) {
		goto av
	}
	aD = 1
	aE = au
aw:
	eo = base.I64_extend_i32_u(aD) + (base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(aE)&255)
	if uint64(base.I64_extend_i32_u(Z)) < uint64(eo) {
		goto ax
	}
ay:
	B = aD
	C = aE & 255
d:
	aF = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) <= uint32(l1) {
		goto az
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+l1))))
	aG = int32(uint32(cx) >> 4)
	if 192 <= uint32(cx) {
		goto aA
	}
	aP = aG
	aQ = 1
aB:
	eq = base.I64_extend_i32_u(aQ) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(aP)&255)
	if uint64(base.I64_extend_i32_u(aa)) < uint64(eq) {
		goto aC
	}
aD:
	F = aQ
	G = aP & 255
e:
	m.StepsLeft = c - 1
	Fn21834(m, l0, l1, F+G, cm, B+C)
	a = m.M
	c = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto b
	}
	goto p
au:
	B = 0
	C = j
	goto d
av:
	if au == 12 {
		goto aE
	}
	av = d + 28
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch au - 13 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	cs = l3 + 8
	if uint32(z) <= uint32(cs) {
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = ct + l3
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if eK != 0 {
		goto f
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if eL != 0 {
		goto f
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if eM != 0 {
		goto f
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if eN != 0 {
		aA = 0
		aB = 0
		goto C
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	ax = eO<<16 | eP<<24 | eQ<<8
	ay = cs + ct
	A = 9
D:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = ax | eR
	en = base.I64_extend_i32_u(A) + (base.I64_extend_i32_u(az) + base.I64_extend_i32_u(l3))
	if uint64(en) <= uint64(base.I64_extend_i32_u(z)) {
		aA = A
		aB = az
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(z-eS)) < uint64(en) {
		goto q
	}
	aA = A
	aB = az
C:
	*(*int32)(unsafe.Add(a, uint32(av))) = aB
	aC = aA
E:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	B = aC
	C = eT
	goto d
aH:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cn+cl))))
	aD = 2
	aE = eU
	goto aw
aE:
	cn = l3 + 1
	if uint32(cn) < uint32(Z) {
		goto aH
	}
	B = 0
	C = j
	goto d
f:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cv
	aC = cv
	goto E
q:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cu
	aC = cu
	goto E
aG:
	cq = l3 + 4
	if uint32(z) <= uint32(cq) {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = cr + l3
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	ax = eH<<16 | eI<<24 | eJ<<8
	ay = cq + cr
	A = 5
	goto D
aF:
	co = l3 + 2
	if uint32(z) <= uint32(co) {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cp+1))))
	ax = eG << 8
	ay = co + cp
	A = 3
	goto D
ax:
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(Z-eV)) < uint64(eo) {
		B = 0
		C = j
		goto d
	}
	goto ay
az:
	F = 0
	G = aF
	goto e
aA:
	if aG == 12 {
		goto aI
	}
	aH = d + 28
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aG - 13 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	cD = l1 + 8
	if uint32(D) <= uint32(cD) {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = cE + l1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if e0 != 0 {
		goto g
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if e1 != 0 {
		goto g
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if e2 != 0 {
		goto g
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if e3 != 0 {
		aM = 0
		aN = 0
		goto F
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	aJ = e4<<16 | e5<<24 | e6<<8
	aK = cD + cE
	E = 9
G:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = aJ | e7
	ep = base.I64_extend_i32_u(E) + (base.I64_extend_i32_u(aL) + base.I64_extend_i32_u(l1))
	if uint64(ep) <= uint64(base.I64_extend_i32_u(D)) {
		aM = E
		aN = aL
		goto F
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(D-e8)) < uint64(ep) {
		goto r
	}
	aM = E
	aN = aL
F:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aN
	aO = aM
H:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	F = aO
	G = e9
	goto e
aL:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cw+cy))))
	aP = fa
	aQ = 2
	goto aB
aI:
	cy = l1 + 1
	if uint32(cy) < uint32(aa) {
		goto aL
	}
	F = 0
	G = aF
	goto e
g:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cG
	aO = cG
	goto H
r:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cF
	aO = cF
	goto H
aK:
	cB = l1 + 4
	if uint32(D) <= uint32(cB) {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = cC + l1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aI+2))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aI+1))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+3))))
	aJ = eX<<16 | eY<<24 | eZ<<8
	aK = cB + cC
	E = 5
	goto G
aJ:
	cz = l1 + 2
	if uint32(D) <= uint32(cz) {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cA+1))))
	aJ = eW << 8
	aK = cz + cA
	E = 3
	goto G
aC:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(aa-fb)) < uint64(eq) {
		F = 0
		G = aF
		goto e
	}
	goto aD
b:
	m.StepsLeft = c
	return 0
an:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) <= uint32(l1) {
		goto I
	}
	aS = int32(uint32(aR) >> 4)
	if 192 <= uint32(aR) {
		goto aM
	}
	aT = 1
	aU = aS
aN:
	er = base.I64_extend_i32_u(aT) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(aU)&255)
	if uint64(er) <= uint64(base.I64_extend_i32_u(ab)) {
		goto J
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(er) <= uint64(base.I64_extend_i32_u(ab-fe)) {
		goto J
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cJ
	ac = j
	ad = cJ
s:
	cU = 0
	m.StepsLeft = c - 1
	Fn21834(m, l0, l1+ad, ac, cU, cU)
	a = m.M
	c = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cV = fu + l1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	fw = fv&240 | 12
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(fw)
	goto ao
I:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cT
	ac = j
	ad = cT
	goto s
aO:
	aV = d + 28
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aS - 13 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	cP = l1 + 8
	if uint32(H) <= uint32(cP) {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = cQ + l1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if fj != 0 {
		goto h
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if fk != 0 {
		goto h
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	if fl != 0 {
		goto h
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if fm != 0 {
		a0 = 0
		a1 = 0
		goto K
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	aX = fn<<16 | fo<<24 | fp<<8
	aY = cP + cQ
	I = 9
L:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = aX | fq
	es = base.I64_extend_i32_u(I) + (base.I64_extend_i32_u(aZ) + base.I64_extend_i32_u(l1))
	if uint64(es) <= uint64(base.I64_extend_i32_u(H)) {
		a0 = I
		a1 = aZ
		goto K
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(H-fr)) < uint64(es) {
		goto t
	}
	a0 = I
	a1 = aZ
K:
	*(*int32)(unsafe.Add(a, uint32(aV))) = a1
	a2 = a0
M:
	fs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = fs
	ad = a2
	goto s
aM:
	if aS != 12 {
		goto aO
	}
	cI = l1 + 1
	if uint32(ab) <= uint32(cI) {
		goto I
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cI+cH))))
	aT = 2
	aU = fd
	goto aN
J:
	cK = aU & 255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cK
	ac = cK
	ad = aT
	goto s
h:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = cS
	a2 = cS
	goto M
t:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = cR
	a2 = cR
	goto M
aQ:
	cN = l1 + 4
	if uint32(H) <= uint32(cN) {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = cO + l1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aW+2))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aW+3))))
	aX = fg<<16 | fh<<24 | fi<<8
	aY = cN + cO
	I = 5
	goto L
aP:
	cL = l1 + 2
	if uint32(H) <= uint32(cL) {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cM+1))))
	aX = ff << 8
	aY = cL + cM
	I = 3
	goto L
ap:
	b = 2
	goto a
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) <= uint32(l1) {
		goto aR
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+l1))))
	be = int32(uint32(c9) >> 4)
	if 192 <= uint32(c9) {
		goto aS
	}
	bf = be
	ai = 1
aT:
	dc = bf & 255
	ev = base.I64_extend_i32_u(ai) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(bf)&255)
	if uint64(ev) <= uint64(base.I64_extend_i32_u(ah)) {
		bn = dc
		bo = ai
		goto u
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(ev) <= uint64(base.I64_extend_i32_u(ah-fO)) {
		bn = dc
		bo = ai
		goto u
	}
	b = 1
	goto a
aU:
	a5 = d + 28
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch a3 - 13 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
	c4 = l3 + 8
	if uint32(J) <= uint32(c4) {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = c5 + l3
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if fD != 0 {
		goto i
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if fE != 0 {
		goto i
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if fF != 0 {
		goto i
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if fG != 0 {
		ba = 0
		bb = 0
		goto N
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	a7 = fH<<16 | fI<<24 | fJ<<8
	a8 = c4 + c5
	K = 9
O:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a7 | fK
	eu = base.I64_extend_i32_u(K) + (base.I64_extend_i32_u(a9) + base.I64_extend_i32_u(l3))
	if uint64(eu) <= uint64(base.I64_extend_i32_u(J)) {
		ba = K
		bb = a9
		goto N
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(J-fL)) < uint64(eu) {
		goto v
	}
	ba = K
	bb = a9
N:
	*(*int32)(unsafe.Add(a, uint32(a5))) = bb
	ag = ba
P:
	if ag == 0 {
		goto aX
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = fM
	bd = ag
	goto o
aq:
	if a3 != 12 {
		goto aU
	}
	cY = l3 + 1
	if !(uint32(ae) <= uint32(cY)) {
		fx = int32(*(*uint8)(unsafe.Add(a, uint32(cY+cW))))
		a4 = fx
		af = 2
		goto ar
	}
	b = 2
	goto a
i:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = c7
	ag = c7
	goto P
v:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6
	ag = c6
	goto P
aW:
	c2 = l3 + 4
	if uint32(J) <= uint32(c2) {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a6 = c3 + l3
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(a6+2))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a6+1))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a6+3))))
	a7 = fA<<16 | fB<<24 | fC<<8
	a8 = c2 + c3
	K = 5
	goto O
aV:
	c0 = l3 + 2
	if uint32(J) <= uint32(c0) {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c1+1))))
	a7 = fz << 8
	a8 = c0 + c1
	K = 3
	goto O
aX:
	b = 2
	goto a
aR:
	b = 1
	goto a
u:
	bp = l3 + bd
	ak = bc + bp
	if uint32(bp) < uint32(ak) {
		goto aY
	}
aZ:
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ho == 0 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn21839(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto b
	}
	goto p
a0:
	bg = d + 28
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch be - 13 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	dh = l1 + 8
	if uint32(L) <= uint32(dh) {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = di + l1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	if fT != 0 {
		goto j
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if fU != 0 {
		goto j
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	if fV != 0 {
		goto j
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	if fW != 0 {
		bl = 0
		bm = 0
		goto Q
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	bi = fX<<16 | fY<<24 | fZ<<8
	bj = dh + di
	N = 9
R:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = bi | f0
	ew = base.I64_extend_i32_u(N) + (base.I64_extend_i32_u(bk) + base.I64_extend_i32_u(l1))
	if uint64(ew) <= uint64(base.I64_extend_i32_u(L)) {
		bl = N
		bm = bk
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(L-f1)) < uint64(ew) {
		goto w
	}
	bl = N
	bm = bk
Q:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bm
	aj = bl
S:
	if aj == 0 {
		goto a3
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = f2
	bo = aj
	goto u
aS:
	if be != 12 {
		goto a0
	}
	da = 1
	db = l1 + da
	if uint32(ah) <= uint32(db) {
		b = da
		goto a
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c8+db))))
	bf = fN
	ai = 2
	goto aT
j:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = dk
	aj = dk
	goto S
w:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = dj
	aj = dj
	goto S
a2:
	df = l1 + 4
	if uint32(L) <= uint32(df) {
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = dg + l1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+2))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bh+1))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bh+3))))
	bi = fQ<<16 | fR<<24 | fS<<8
	bj = df + dg
	N = 5
	goto R
a1:
	dd = l1 + 2
	if uint32(L) <= uint32(dd) {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+de+1))))
	bi = fP << 8
	bj = dd + de
	N = 3
	goto R
a3:
	b = 1
	goto a
aY:
	bq = l1 + bo
	dl = l4 + 1
	f3 = base.B2i32(999 < uint32(l4))
	g = bp
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O+g))))
	bs = br & 15
	if uint32(bs-11) < 4294967292 {
		goto a5
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(k) <= uint32(g) {
		goto a6
	}
	bt = int32(uint32(br) >> 4)
	if 192 <= uint32(br) {
		goto a7
	}
	bu = bt
	bv = 1
a8:
	ex = base.I64_extend_i32_u(bv) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(bu)&255)
	if uint64(ex) <= uint64(base.I64_extend_i32_u(k)) {
		goto T
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(ex) <= uint64(base.I64_extend_i32_u(k-f5)) {
		goto T
	}
	b = 2
	goto a
a5:
	b = 2
	goto a
a6:
	b = 2
	goto a
U:
	dw = g + bD
	e = dw + u
	if uint32(ak) <= uint32(e) {
		goto a9
	}
	if uint32(k) <= uint32(e) {
		goto ba
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O+e))))
	bE = int32(uint32(am) >> 4)
	if 192 <= uint32(am) {
		goto bb
	}
	bF = bE
	bG = 1
bc:
	ez = base.I64_extend_i32_u(bG) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(bF)&255)
	if uint64(ez) <= uint64(base.I64_extend_i32_u(k)) {
		goto V
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(ez) <= uint64(base.I64_extend_i32_u(k-gl)) {
		goto V
	}
	b = 2
	goto a
bd:
	bw = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch bt - 13 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	ds = g + 8
	if uint32(P) <= uint32(ds) {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = dt + g
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if ga != 0 {
		goto k
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if gb != 0 {
		goto k
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	if gc != 0 {
		goto k
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	if gd != 0 {
		bB = 0
		bC = 0
		goto W
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	by = ge<<16 | gf<<24 | gg<<8
	bz = ds + dt
	Q = 9
X:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = by | gh
	ey = base.I64_extend_i32_u(Q) + (base.I64_extend_i32_u(bA) + base.I64_extend_i32_u(g))
	if uint64(ey) <= uint64(base.I64_extend_i32_u(P)) {
		bB = Q
		bC = bA
		goto W
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(P-gi)) < uint64(ey) {
		goto x
	}
	bB = Q
	bC = bA
W:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bC
	al = bB
Y:
	if al == 0 {
		goto bg
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = gj
	bD = al
	goto U
a7:
	if bt != 12 {
		goto bd
	}
	dm = g + 1
	if !(uint32(k) <= uint32(dm)) {
		f4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+dm))))
		bu = f4
		bv = 2
		goto a8
	}
	b = 2
	goto a
T:
	dn = bu & 255
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dn
	u = dn
	bD = bv
	goto U
k:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = dv
	al = dv
	goto Y
x:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = du
	al = du
	goto Y
bf:
	dq = g + 4
	if uint32(P) <= uint32(dq) {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = dr + g
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+2))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+1))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+3))))
	by = f7<<16 | f8<<24 | f9<<8
	bz = dq + dr
	Q = 5
	goto X
be:
	do = g + 2
	if uint32(P) <= uint32(do) {
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+dp+1))))
	by = f6 << 8
	bz = do + dp
	Q = 3
	goto X
bg:
	b = 2
	goto a
a9:
	b = 2
	goto a
ba:
	b = 2
	goto a
Z:
	ao = dH + dI
	bO = ao + e
	if uint32(ak) < uint32(bO) {
		goto bh
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = bq + bn + ap
	if uint32(i) <= uint32(bq) {
		goto bi
	}
	dJ = base.B2i32(bs == 7) | base.B2i32(bs == 10)
	dK = O + dw
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bq
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(T+f))))
	bQ = bP & 15
	if uint32(bQ-11) < 4294967292 {
		b = y
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) <= uint32(f) {
		b = y
		goto a
	}
	bR = int32(uint32(bP) >> 4)
	if 192 <= uint32(bP) {
		goto bk
	}
	bS = bR
	bT = 1
bl:
	eB = base.I64_extend_i32_u(bT) + (base.I64_extend_i32_u(f) + base.I64_extend_i32_u(bS)&255)
	if base.B2i32(uint64(eB) <= uint64(base.I64_extend_i32_u(l)))|base.B2i32(uint64(eB) <= uint64(base.I64_extend_i32_u(l-ap))) == 0 {
		b = y
		goto a
	}
	dM = bS & 255
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dM
	b1 = bT
	W = dM
bm:
	dV = f + b1
	h = dV + W
	if base.B2i32(uint32(i) <= uint32(h))|base.B2i32(uint32(l) <= uint32(h)) != 0 {
		b = y
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h+T))))
	b2 = int32(uint32(dW) >> 4)
	if 192 <= uint32(dW) {
		goto bn
	}
	b3 = b2
	b4 = 1
bo:
	eD = base.I64_extend_i32_u(b4) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(b3)&255)
	if base.B2i32(uint64(eD) <= uint64(base.I64_extend_i32_u(l)))|base.B2i32(uint64(eD) <= uint64(base.I64_extend_i32_u(l-ap))) == 0 {
		goto bp
	}
	dZ = b3 & 255
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ
	cc = dZ
	cd = b4
bq:
	as = h + cd + cc
	if uint32(i) < uint32(as) {
		goto br
	}
	d8 = T + dV
	d9 = base.B2i32(bQ == 7) | base.B2i32(bQ == 10)
	if d9&dJ != 0 {
		goto bs
	}
	m.StepsLeft = c - 1
	g5 = Fn21835(m, dK, u, dJ, d8, W, d9)
	a = m.M
	c = m.StepsLeft
	if g5 == 0 {
		goto y
	}
	cj = f
aa:
	ee = am & 15
	if uint32(i) <= uint32(cj) {
		ck = ee
		goto ab
	}
	if ee == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	if 999 < uint32(l4) {
		goto bu
	}
	m.StepsLeft = c - 1
	eg = Fn22374(m, l0, h, l2, e, dl)
	a = m.M
	c = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto b
	}
	if eg != 0 {
		b = eg
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g9 + ap
c:
	if uint32(bO) < uint32(ak) {
		g = bO
		goto a4
	}
	goto aZ
bv:
	bH = d + 12
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch bE - 13 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	dD = e + 8
	if uint32(R) <= uint32(dD) {
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = dE + e
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if gr != 0 {
		goto l
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if gs != 0 {
		goto l
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if gt != 0 {
		goto l
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	if gu != 0 {
		bM = 0
		bN = 0
		goto ac
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(v+7))))
	bJ = gv<<16 | gw<<24 | gx<<8
	bK = dD + dE
	S = 9
ad:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = bJ | gy
	eA = base.I64_extend_i32_u(S) + (base.I64_extend_i32_u(bL) + base.I64_extend_i32_u(e))
	if uint64(eA) <= uint64(base.I64_extend_i32_u(R)) {
		bM = S
		bN = bL
		goto ac
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(R-gz)) < uint64(eA) {
		goto z
	}
	bM = S
	bN = bL
ac:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bN
	an = bM
ae:
	if an == 0 {
		goto by
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dH = gA
	dI = an
	goto Z
bb:
	if bE != 12 {
		goto bv
	}
	dx = e + 1
	if !(uint32(k) <= uint32(dx)) {
		gk = int32(*(*uint8)(unsafe.Add(a, uint32(O+dx))))
		bF = gk
		bG = 2
		goto bc
	}
	b = 2
	goto a
V:
	dy = bF & 255
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	dH = dy
	dI = bG
	goto Z
l:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = dG
	an = dG
	goto ae
z:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = dF
	an = dF
	goto ae
bx:
	dB = e + 4
	if uint32(R) <= uint32(dB) {
		goto z
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = dC + e
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bI+2))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bI+1))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bI+3))))
	bJ = gn<<16 | gp<<24 | gq<<8
	bK = dB + dC
	S = 5
	goto ad
bw:
	dz = e + 2
	if uint32(R) <= uint32(dz) {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(e+dA+1))))
	bJ = gm << 8
	bK = dz + dA
	S = 3
	goto ad
by:
	b = 2
	goto a
bh:
	b = 2
	goto a
ab:
	if ck == 0 {
		goto c
	}
	n = u + bD
	if ck != 12 {
		goto bz
	}
	ei = 0
	m.StepsLeft = c - 1
	Fn21834(m, l0, i, ei, ei, n+1)
	a = m.M
	c = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if hh != 0 {
		goto bA
	}
	if n != 0 {
		goto bB
	}
bC:
	ej = n + i
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(ej+hk))) = uint8(ek)
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ek
	if 999 < uint32(l4) {
		goto bD
	}
	m.StepsLeft = c - 1
	el = Fn22374(m, l0, ej, l2, e, dl)
	a = m.M
	c = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto b
	}
	if el != 0 {
		b = el
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hn + hl
	goto c
bi:
	ck = am & 15
	goto ab
bE:
	bU = d + 24
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch bR - 13 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	dR = f + 8
	if uint32(U) <= uint32(dR) {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = dS + f
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if gG != 0 {
		goto m
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if gH != 0 {
		goto m
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	if gI != 0 {
		goto m
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if gJ != 0 {
		bZ = 0
		b0 = 0
		goto af
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	bW = gK<<16 | gL<<24 | gM<<8
	bX = dR + dS
	V = 9
ag:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	bY = bW | gN
	eC = base.I64_extend_i32_u(V) + (base.I64_extend_i32_u(bY) + base.I64_extend_i32_u(f))
	if uint64(eC) <= uint64(base.I64_extend_i32_u(U)) {
		bZ = V
		b0 = bY
		goto af
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(U-gO)) < uint64(eC) {
		goto A
	}
	bZ = V
	b0 = bY
af:
	*(*int32)(unsafe.Add(a, uint32(bU))) = b0
	aq = bZ
ah:
	if aq == 0 {
		b = y
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = aq
	W = gP
	goto bm
bk:
	if bR != 12 {
		goto bE
	}
	dL = f + 1
	if uint32(l) <= uint32(dL) {
		b = y
		goto a
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dL+T))))
	bS = gB
	bT = 2
	goto bl
m:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = dU
	aq = dU
	goto ah
A:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = dT
	aq = dT
	goto ah
bG:
	dP = f + 4
	if uint32(U) <= uint32(dP) {
		goto A
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = dQ + f
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bV+2))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bV+1))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bV+3))))
	bW = gD<<16 | gE<<24 | gF<<8
	bX = dP + dQ
	V = 5
	goto ag
bF:
	dN = f + 2
	if uint32(U) <= uint32(dN) {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(f+dO+1))))
	bW = gC << 8
	bX = dN + dO
	V = 3
	goto ag
bH:
	b5 = d + 20
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch b2 - 13 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
	d4 = h + 8
	if uint32(X) <= uint32(d4) {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = d5 + h
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if gV != 0 {
		goto n
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	if gW != 0 {
		goto n
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	if gX != 0 {
		goto n
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if gY != 0 {
		ca = 0
		cb = 0
		goto ai
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+6))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	b7 = gZ<<16 | g0<<24 | g1<<8
	b8 = d4 + d5
	Y = 9
aj:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	b9 = b7 | g2
	eE = base.I64_extend_i32_u(Y) + (base.I64_extend_i32_u(b9) + base.I64_extend_i32_u(h))
	if uint64(eE) <= uint64(base.I64_extend_i32_u(X)) {
		ca = Y
		cb = b9
		goto ai
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(X-g3)) < uint64(eE) {
		goto B
	}
	ca = Y
	cb = b9
ai:
	*(*int32)(unsafe.Add(a, uint32(b5))) = cb
	ar = ca
ak:
	if ar == 0 {
		goto bK
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cc = g4
	cd = ar
	goto bq
bn:
	if b2 != 12 {
		goto bH
	}
	dX = 1
	dY = h + dX
	if uint32(l) <= uint32(dY) {
		b = dX
		goto a
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+T))))
	b3 = gQ
	b4 = 2
	goto bo
bp:
	b = 1
	goto a
n:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = d7
	ar = d7
	goto ak
B:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = d6
	ar = d6
	goto ak
bJ:
	d2 = h + 4
	if uint32(X) <= uint32(d2) {
		goto B
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = d3 + h
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b6+2))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b6+1))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b6+3))))
	b7 = gS<<16 | gT<<24 | gU<<8
	b8 = d2 + d3
	Y = 5
	goto aj
bI:
	d0 = h + 2
	if uint32(X) <= uint32(d0) {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(h+d1+1))))
	b7 = gR << 8
	b8 = d0 + d1
	Y = 3
	goto aj
bK:
	b = 1
	goto a
br:
	b = 1
	goto a
y:
	if uint32(as) < uint32(i) {
		f = as
		goto bj
	}
	cj = as
	goto aa
bs:
	if u != W {
		goto y
	}
	ce = 0
	if u == ce {
		ci = ce
		goto al
	}
	cf = dK
	cg = d8
	ea = u
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if eb == ec {
		goto bM
	}
	ci = eb - ec
al:
	if ci != 0 {
		goto y
	}
	cj = f
	goto aa
bM:
	ch = 1
	ed = ea - ch
	if ed != 0 {
		cf = cf + ch
		cg = cg + ch
		ea = ed
		goto bL
	}
	ci = ce
	goto al
bt:
	ef = 0
	m.StepsLeft = c - 1
	Fn21834(m, l0, f, cd+b1+W+cc, ef, ef)
	a = m.M
	c = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if g7 == 0 {
		goto c
	}
	b = 3
	goto a
bu:
	b = 4
	goto a
bz:
	eh = 0
	m.StepsLeft = c - 1
	Fn21834(m, l0, i, eh, eh, n+ao)
	a = m.M
	c = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto b
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if hb != 0 {
		goto bN
	}
	if n != 0 {
		goto bO
	}
bP:
	if ao == 0 {
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	hf = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, he+i+n, hf+e, ao)
	goto c
bN:
	b = 3
	goto a
bO:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)))
	hd = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, hc+i, hd+g, n)
	goto bP
bA:
	b = 3
	goto a
bB:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)))
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, hi+i, hj+g, n)
	goto bC
bD:
	b = 4
	goto a
as:
	em = 3
	goto at
}
func Fn23449(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bq, c, ai, aj, e, I, br, bs, bt, J, ak, al, d, am, bu int32
	var K, bv, bw, bx, w, by, g, bz, L, bA, i, bB, h, bC, N, x int32
	var bD, an, j, bE, ao, ap, aq, bF, bG, ar, bH, as, bI, n, bJ, bK int32
	var bL, at, bM, au, bN, f, av, bO, bP, bQ, bR, bS, bT, o, bU, aw int32
	var bV, y, ax, bW, bX, bY, bZ, b0, ay, b1, b2, b3, az, aA, aB, b4 int32
	var b5, aC, aD, z, aE, b6, b7, aF, aG, b8, aH, b9, ca, cb, aI, cc int32
	var cd, p, aJ, q, k, ce, aK, cf, aL, A, aM, aN, aO, cg, ch, ci int32
	var O, aP, aQ, cj, ck, cl, cm, cn, l, P, co, aR, cp, cq, B, Q int32
	var cr, R, cs, ct, aS, aT, aU, cu, cv, C, S, cw, r, cx, cy, cz int32
	var cA, cB, cC, aV, cD, D, cE, T, s, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, aW, aX, cQ, cR, U, t, cS, E, F, aY, V, cT int32
	var W, aZ, X, Y, cU, a0, cV, a1, u, Z, aa, G, ab, a2, a3, a4 int32
	var cW, a5, a6, a7, a8, a9, ac, ba, bb, bc, bd, cX, be, ad, bf, cY int32
	var cZ, c0, bg, bh, ae, bi, af, bj, c1, ag, c2, c3, c4 int32
	var v, bk, c5, c6, bl, c7, bm, ah, bn, bo, bp, c8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bw, bA, bJ, bK, bL, bZ, b1, b2, cc, cg, cj, cm, cQ
	H = 0
	bq = m.G0
	c = bq - 208
	m.G0 = c
	ai = -1
	aj = H
	e = H
	I = H
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 1 {
		goto l
	}
	d = I
	am = aj
m:
	if am == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	cO = *(*int32)(unsafe.Add(a, _consts[87]))
	if cO != 0 {
		goto o
	}
p:
	aW = -1
	aX = *(*int32)(unsafe.Add(a, _consts[88]))
	if aX == 0 {
		U = aW
		t = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	cQ = Fn3171(m, aX, 3)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	U = aW
	t = e
e:
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	cS = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	E = 8838096
	F = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn23705(m, E, 61)
	a = m.M
	b = m.StepsLeft
	if E == aY {
		goto q
	}
	V = aY - E
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[90]))))
	if cT != 0 {
		u = F
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[91]))
	if W == 0 {
		u = F
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ == 0 {
		u = F
		goto b
	}
	X = aZ
	Y = W + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cU = Fn23715(m, E, X, V)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto s
	}
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a1 != 0 {
		X = a1
		Y = Y + 4
		goto r
	}
	u = F
b:
	Z = u
u:
	if Z == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	aa = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aa + 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	a2 = ab & 255
	if base.B2i32(a2 == 32)|base.B2i32(4294967290 < uint32(ab-14)) != 0 {
		aa = G
		goto w
	}
	a3 = 1
	switch a2 - 43 {
	case 0:
		a4 = a3
		goto f
	default:
	case 2:
		goto x
	}
	a5 = G - 1
	a6 = ab
	a7 = a3
y:
	a8 = 0
	a9 = a6 - 48
	if uint32(a9) <= 9 {
		goto z
	}
	ad = a8
A:
	if a7 != 0 {
		goto B
	}
	bf = ad
C:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	cY = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(cZ)+240)) = base.I64_extend_i32_s(bf)
v:
	m.G0 = c + 208
	m.StepsLeft = b
	return U
a:
	c0 = int32(m.ExcTag)
	c8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c0 == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn4555(m, 46101276, 1024, 2771, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 46101744
	bt = *(*int32)(unsafe.Add(a, _consts[86]))
	J = c + 32
	*(*int32)(unsafe.Add(a, _consts[86])) = J
	ak = c + 12
	al = 0
	if 0|base.B2i32(ak == al) == al {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d = bt
	am = 0
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	goto G
n:
	bu = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(bu)
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	bv = 46009120
	base.MemoryFill(m, bv, K, int32(36))
	*(*int32)(unsafe.Add(a, _consts[96])) = K
	*(*int64)(unsafe.Add(a, _consts[97])) = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = 4
	bw = 46009152
	bx = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = bx | 1048576
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(w)
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(w)
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(w)
	*(*uint16)(unsafe.Add(a, _consts[103])) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	by = m.G0
	g = by - 16
	m.G0 = g
	bz = *(*int32)(unsafe.Add(a, _consts[104]))
	if bz != 0 {
		goto H
	}
I:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(g))) = bk
	m.StepsLeft = b - 1
	bA = Fn23515(m, 44714392, g)
	a = m.M
	b = m.StepsLeft
	c5 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	c6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, _consts[105])) = c5 + c6*1000000000
	m.G0 = g + 16
	m.StepsLeft = b - 1
	i = Fn5022(m, 65536)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[106])) = i
	*(*int32)(unsafe.Add(a, _consts[107])) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 65536
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 16
	base.MemoryFill(m, int32(46101148), h, int32(56))
	m.StepsLeft = b - 1
	Fn431(m, 46101048, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 46101340, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 46101408, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[112])) = h
	m.StepsLeft = b - 1
	Fn105(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn84(m, 46101100, 40, 252, 0)
	a = m.M
	b = m.StepsLeft
	bl = 0
	*(*int64)(unsafe.Add(a, _consts[113])) = bl
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(N)
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(N)
	*(*int64)(unsafe.Add(a, _consts[116])) = bl
	*(*int32)(unsafe.Add(a, _consts[117])) = N
	x = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = x
	*(*int32)(unsafe.Add(a, _consts[119])) = 15
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(x)
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(x)
	*(*int32)(unsafe.Add(a, _consts[123])) = x
	*(*int32)(unsafe.Add(a, _consts[124])) = 46101520
	bD = 46101648
	*(*int32)(unsafe.Add(a, _consts[125])) = bD
	c7 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, _consts[127])) = c7
	bm = 0
	*(*int64)(unsafe.Add(a, _consts[128])) = bm
	an = 262144
	*(*int32)(unsafe.Add(a, _consts[129])) = an
	*(*int64)(unsafe.Add(a, _consts[130])) = bm
	m.StepsLeft = b - 1
	j = Fn5022(m, an)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, _consts[131])) = j
	ap = j + 262144
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap
	aq = j + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	*(*int32)(unsafe.Add(a, _consts[132])) = ap
	*(*int32)(unsafe.Add(a, _consts[133])) = aq
	m.StepsLeft = b - 1
	Fn4555(m, 46101656, 64, 131, ao)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn88(m, 46098316, 1731)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn4555(m, 46101700, 8, ar, ar)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn4555(m, 46101848, 8, as, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = n
	*(*int32)(unsafe.Add(a, _consts[135])) = n
	*(*int32)(unsafe.Add(a, _consts[136])) = n
	*(*int32)(unsafe.Add(a, _consts[137])) = n
	bJ = 46102032
	*(*int32)(unsafe.Add(a, _consts[138])) = n
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = 4
	bK = 46102048
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	*(*int64)(unsafe.Add(a, _consts[142])) = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = 16
	bL = 46102064
	*(*int32)(unsafe.Add(a, _consts[144])) = 0
	*(*int64)(unsafe.Add(a, _consts[145])) = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = 16
	m.StepsLeft = b - 1
	at = Fn5030(m, 4096)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = -1
	*(*int32)(unsafe.Add(a, _consts[148])) = 1024
	*(*int32)(unsafe.Add(a, _consts[149])) = 1
	*(*int32)(unsafe.Add(a, _consts[150])) = at
	au = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	m.StepsLeft = b - 1
	Fn4555(m, 46102124, 8, 2729, au)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = f
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(f)
	*(*uint16)(unsafe.Add(a, _consts[153])) = uint16(f)
	*(*int32)(unsafe.Add(a, _consts[154])) = f
	*(*int32)(unsafe.Add(a, _consts[155])) = f
	av = 46102284
	*(*int32)(unsafe.Add(a, _consts[156])) = av
	*(*int64)(unsafe.Add(a, _consts[157])) = 16
	base.MemoryFill(m, av, f, int32(192))
	bO = *(*int32)(unsafe.Add(a, _consts[158]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	*(*int32)(unsafe.Add(a, _consts[159])) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[127]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	*(*int32)(unsafe.Add(a, _consts[160])) = bR
	bS = *(*int32)(unsafe.Add(a, _consts[161]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, _consts[162])) = bT
	*(*int32)(unsafe.Add(a, _consts[163])) = -1
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[164])) = ah
	*(*int64)(unsafe.Add(a, _consts[165])) = ah
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[167])) = f
	*(*int64)(unsafe.Add(a, _consts[168])) = ah
	m.StepsLeft = b - 1
	o = Fn5038(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aw
	y = 0
	*(*int32)(unsafe.Add(a, _consts[169])) = y
	*(*int32)(unsafe.Add(a, _consts[170])) = o
	*(*int32)(unsafe.Add(a, _consts[171])) = o
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + ax
	*(*int32)(unsafe.Add(a, _consts[172])) = y
	m.StepsLeft = b - 1
	Fn4555(m, 46102664, ax, y, y)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4555(m, 46102804, 8, 131, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4555(m, 46102848, 8, 1732, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 46102892
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	*(*int64)(unsafe.Add(a, _consts[174])) = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = 4
	b0 = 1
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(b0)
	bn = 0
	*(*int64)(unsafe.Add(a, _consts[177])) = bn
	ay = 0
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(ay)
	b1 = 46008176
	*(*int32)(unsafe.Add(a, _consts[179])) = ay
	*(*int64)(unsafe.Add(a, _consts[180])) = bn
	*(*int32)(unsafe.Add(a, _consts[181])) = 4
	b2 = 46008212
	*(*int32)(unsafe.Add(a, _consts[182])) = 0
	*(*int64)(unsafe.Add(a, _consts[183])) = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = 8
	b3 = 0
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(b3)
	bo = 0
	*(*int64)(unsafe.Add(a, _consts[186])) = bo
	*(*int64)(unsafe.Add(a, _consts[187])) = bo
	az = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[189]))
	if aA == az {
		goto g
	}
	aB = aA << 2
	if aB == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[190]))
	b5 = *(*int32)(unsafe.Add(a, _consts[191]))
	base.MemoryFill(m, b4+b5<<2, int32(0), aB)
g:
	aC = *(*int32)(unsafe.Add(a, _consts[192]))
	if aC == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, _consts[193]))
	if aD == 0 {
		goto h
	}
	base.MemoryFill(m, aC, int32(0), aD)
h:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = z
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, _consts[195])) = z
	bp = 0
	*(*int64)(unsafe.Add(a, _consts[196])) = bp
	*(*int64)(unsafe.Add(a, _consts[197])) = bp
	aE = 88
	base.MemoryFill(m, int32(46097576), z, aE)
	base.MemoryFill(m, int32(46097712), z, aE)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn1376(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	b7 = *(*int32)(unsafe.Add(a, _consts[198]))
	aF = *(*int32)(unsafe.Add(a, _consts[199]))
	if aF == -1 {
		goto J
	}
	aG = aF
K:
	b8 = 0
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(b8)
	*(*int32)(unsafe.Add(a, _consts[198])) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[200]))
	if aH == 0 {
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b9 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = 0
i:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	if ca != 1 {
		goto j
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	if cb&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	aI = 1
	m.StepsLeft = b - 1
	cc = Fn1380(m, 8953356, 23, aI, aI)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	p = *(*int32)(unsafe.Add(a, _consts[204]))
	if p != 0 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, _consts[205]))
	if O != 0 {
		goto M
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if cl != 1 {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	cm = 46009152
	cn = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = cn&-2 | 1
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l
	P = 0
	base.MemoryFill(m, int32(46131904), P, int32(96))
	m.StepsLeft = b - 1
	Fn887(m, P, P)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[207]))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	B = cq
	Q = cp * 24
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, _consts[207]))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	C = cv
	S = cu * 24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l
	cD = m.G0
	D = cD - 16
	m.G0 = D
	cE = *(*int32)(unsafe.Add(a, _consts[208]))
	T = cE
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	if s == 0 {
		goto S
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+76)))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+84))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, cF, cG)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != -1 {
		T = T + 4
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8770497, D)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23568(m, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	v = 0
	*(*int64)(unsafe.Add(a, _consts[209])) = v
	*(*int64)(unsafe.Add(a, _consts[210])) = v
	*(*int64)(unsafe.Add(a, _consts[211])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[212])) = v
	*(*int64)(unsafe.Add(a, _consts[213])) = v
	*(*int64)(unsafe.Add(a, _consts[214])) = v
	*(*int32)(unsafe.Add(a, _consts[215])) = 1
	L = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = L
	*(*int32)(unsafe.Add(a, _consts[217])) = L
	*(*uint8)(unsafe.Add(a, _consts[218])) = uint8(L)
	goto I
J:
	aG = b7
	goto K
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aJ&64 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	k = Fn5030(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aK = k + 16
	if q != 0 {
		goto U
	}
V:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aK))) = uint8(cf)
	aL = 22
	A = k
	aM = k
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	if aL&64 != 0 {
		goto X
	}
	aN = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = c + 16
	m.StepsLeft = b - 1
	cg = Fn1344(m, aO, 0, 112)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = A
	m.StepsLeft = b - 1
	Fn4698(m, aO)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	l = A
	goto c
T:
	aL = aJ
	A = e
	aM = p
	goto W
U:
	base.MemoryCopy(m, aK, p+16, q)
	goto V
X:
	aN = 6
	goto Y
M:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	aP = 0
	if 1 < O {
		goto Z
	}
	aQ = aP
aa:
	m.StepsLeft = b - 1
	cj = Fn1344(m, aP, aQ, 112)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = e
	goto c
Z:
	aQ = O
	goto aa
O:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if cr != 0 {
		goto ab
	}
ac:
	aT = 24
	B = B + aT
	Q = Q - aT
	goto N
ab:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if cs == 0 {
		goto ad
	}
	aS = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(R)+9)) = uint8(aS)
	goto ac
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aS = base.B2i32(ct != 0)
	goto ae
Q:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if cw == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if cx != 1 {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cy != 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, cz)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(cB)
d:
	aV = 24
	C = C + aV
	S = S - aV
	goto P
S:
	m.G0 = D + 16
	cN = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(cN)
	U = 0
	t = l
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn904(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto p
q:
	Z = 0
	goto u
af:
	u = a0 + 1
	goto b
s:
	a0 = X + V
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cV == 61 {
		goto af
	}
	goto t
f:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	a5 = G
	a6 = cW
	a7 = a4
	goto y
x:
	a4 = 0
	goto f
z:
	ac = a5 + 1
	ba = a9
	bb = a8
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 10
	bd = bb*bc - ba
	cX = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	be = cX - 48
	if uint32(be) < uint32(bc) {
		ac = ac + 1
		ba = be
		bb = bd
		goto ag
	}
	ad = bd
	goto A
B:
	bf = 0 - ad
	goto C
D:
	bg = int32(c8)
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = c + 12
	af = 0
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if base.B2i32(bj == af)|base.B2i32(bi == af) == af {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if ag != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn23505(m, ae, bh)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c1 == bi {
		goto ak
	}
	ag = 0
al:
	goto ai
ak:
	ag = bj
	goto al
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ai = ag
	aj = bh
	e = c3
	I = c2
	goto k
}
func Fn23459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, c, g, aQ, k, cc, B, S, cd, aR, T, U, V, aS, aT, aU int32
	var W, aV, X, ce, cf, Y, Z, cg, aW, aa, ab, ac, aX, aY, aZ, ad int32
	var a0, ae, i, ch, a1, af, a2, ci, cj, ck, cl, cm, cn, co, cp, d int32
	var cq, cr, cs, t, ct, cu, cv, cw, n, cx, cy, cz, cA, a3, cB, a4 int32
	var cC, cD, cE, cF, a5, ag, a6, a7, a8, a9, ba, cG, cH, l, ah, cI int32
	var y, C, j, cJ, D, ai, E, cK, F, aj, G, cL, bb, H, ak, I int32
	var cM, bc, o, p, z, bd, cN, J, al, cO, be, bf, bg, bh, am, bi int32
	var an, u, v, K, bj, cP, bk, bl, bm, cQ, cR, bn, L, h, bo, ao int32
	var cS, f, q, cT, cU, cV, A, cW, cX, w, cY, bp, bq, br, bs, cZ int32
	var c0, c1, bt, bu, ap, c2, aq, c3, c4, bv, c5, bw, bx, by, c6, c7 int32
	var ar, c8, as, c9, da, db, bz, at, bA, bB, dc, e, dd, bC, bD, de int32
	var df, bE, dg, bF, dh, di, dj, dk, dl, dm, bG, dn, do, dp, dq, dr int32
	var bH, bI, ds, dt, du, bJ, r, bK, s, dv, dw, N, dx, bL, bM, dy int32
	var dz, bN, dA, dB, bO, bP, bQ, dC, dD, x, au, bR, av, aw, ax, O int32
	var bS, ay, az, aA, bT, aB, aC, aD, P, bU, aE, aF, aG, bV, aH, aI int32
	var aJ, Q, bW, aK, aL, dE, dF, aM, dG, dH, dI, dJ, dK, bX, bY, dL int32
	var dM, bZ, b0, b1, dN, dO, b2, dP, b3, dQ, aN, dR, dS, b4, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, b5, b6, b7, aO, b8, aP, d2, b9, ca int32
	var d3, d4, R, d5, d6 int32
	_, _, _, _, _, _, _, _, _, _, _ = cD, c3, c9, de, dt, dy, dC, dI, dN, dX, d0
	cb = m.G0
	c = cb - 208
	m.G0 = c
	g = l0 & 30719
	aQ = *(*int32)(unsafe.Add(a, _consts[219]))
	k = 1
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[220])))
	if cc != k {
		i = k
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[221]))
	if B == 0 {
		i = k
		goto d
	}
	if l3 != B {
		goto E
	}
F:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if ce != 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, _consts[223]))
	if cf != l2 {
		i = k
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[224]))
	if Y == l1 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z != cg {
		i = k
		goto d
	}
	aW = 16
	aa = 0
	if Z == aa {
		ae = aa
		goto l
	}
	ab = Y + aW
	ac = l1 + aW
	aX = Z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aY == aZ {
		goto H
	}
	ae = aY - aZ
l:
	if ae != 0 {
		i = k
		goto d
	}
k:
	i = 0
d:
	ch = *(*int32)(unsafe.Add(a, _consts[123]))
	a1 = 1
	af = base.I32_popcnt(g)
	if base.B2i32(ch != a1)|base.B2i32(af != a1) != 0 {
		goto m
	}
	a2 = base.I32_ctz(g)
	if base.B2i32(9 < uint32(a2))|base.B2i32(int32(1)<<(uint(a2)%32)&674 == 0) != 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, _consts[151]))
	if ci != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	Fn546(m, cj, l3, g)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
e:
	m.G0 = c + 208
	m.StepsLeft = b
	return
E:
	S = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if S != cd {
		i = k
		goto d
	}
	aR = 16
	T = 0
	if S == T {
		X = T
		goto n
	}
	U = B + aR
	V = l3 + aR
	aS = S
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aT == aU {
		goto J
	}
	X = aT - aU
n:
	if X != 0 {
		i = k
		goto d
	}
	goto F
J:
	W = 1
	aV = aS - W
	if aV != 0 {
		U = U + W
		V = V + W
		aS = aV
		goto I
	}
	X = T
	goto n
H:
	ad = 1
	a0 = aX - ad
	if a0 != 0 {
		ab = ab + ad
		ac = ac + ad
		aX = a0
		goto G
	}
	ae = aa
	goto l
m:
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if cl != 1 {
		d = aQ
		goto o
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if cm == 0 {
		d = aQ
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	co = Fn539(m, cn, 1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = co
o:
	if i != 0 {
		goto K
	}
	n = l1
L:
	cx = *(*int32)(unsafe.Add(a, _consts[93]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+160))
	if cy == 0 {
		goto p
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	cA = *(*int32)(unsafe.Add(a, _consts[227]))
	if cA != 0 {
		goto M
	}
	a3 = 0
N:
	cB = *(*int32)(unsafe.Add(a, _consts[228]))
	if cB != 0 {
		goto O
	}
	a4 = 0
P:
	if (cz|a3|a4)&32 != 0 {
		goto p
	}
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, _consts[227]))
	if cC != 0 {
		goto R
	}
p:
	if i == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, _consts[229]))
	if cF&g|l0&48 == 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[230])))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[232])))
	if base.B2i32(a5|ag == 0)&(a6&1) != 0 {
		goto b
	}
	a7 = 5
	a8 = 8532440
	if af != 1 {
		l = a8
		ah = a7
		goto q
	}
	a9 = base.I32_ctz(g)
	if 14 < uint32(a9) {
		l = a8
		ah = a7
		goto q
	}
	ba = a9 << 2
	cG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[233])))
	cH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[234])))
	l = cH
	ah = cG
q:
	if a5 != 0 {
		goto r
	}
	if a6&1 != 0 {
		bG = ag
		goto s
	}
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[235])))
	if cI != 1 {
		goto r
	}
	if ag&255 != 0 {
		goto t
	}
r:
	y = l3 + 16
	C = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if base.B2i32(y&3 == C)|base.B2i32(j == C) == C {
		goto S
	}
	o = y
	p = j
	z = base.B2i32(j != C)
g:
	if z == 0 {
		goto u
	}
	bd = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(bd == cN)|base.B2i32(uint32(p) < 4) == bd {
		goto T
	}
	bi = o
	an = p
U:
	if an == 0 {
		goto u
	}
	u = bi
	v = an
f:
	K = u
	bj = v
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 0 == cP {
		goto W
	}
	bk = 1
	bl = bj - bk
	if bl != 0 {
		K = K + bk
		bj = bl
		goto V
	}
u:
	bm = 0
X:
	if bm == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 0
	bn = 0
	L = bn
	h = bn
	bo = j
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bo) <= uint32(L) {
		goto aa
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(L+y))))
	if bt == 0 {
		goto ab
	}
	if h == 0 {
		goto ac
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = c7 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(ar) < uint32(c8) {
		bz = h
		at = ar
		goto ad
	}
	as = ar
ae:
	m.StepsLeft = b - 1
	c9 = Fn5063(m, c+192, as, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bz = db
	at = as
ad:
	*(*uint8)(unsafe.Add(a, uint32(bz+at+15))) = uint8(bt)
	bA = at
af:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bA
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = L + 1
	h = bB
	bo = dc
	goto Z
a:
	m.StepsLeft = b
	return
K:
	m.StepsLeft = b - 1
	Fn23451(m)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if l1 == 0 {
		goto ag
	}
	t = l1
ah:
	*(*int32)(unsafe.Add(a, _consts[236])) = g
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ct&64 == 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[221])) = l3
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cv&64 == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, _consts[223])) = l2
	*(*int32)(unsafe.Add(a, _consts[224])) = t
	n = t
	goto L
ag:
	cr = *(*int32)(unsafe.Add(a, _consts[237]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	t = cs
	goto ah
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cu + 1
	goto aj
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cw + 1
	goto al
M:
	a3 = 16
	goto N
O:
	a4 = 32
	goto P
R:
	m.StepsLeft = b - 1
	cD = Fn1334(m, 17)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto Q
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b2&64 != 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = dP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto h
	}
	if b2&128 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
h:
	if af != 1 {
		goto e
	}
	aN = base.I32_ctz(g)
	if 12 < uint32(aN) {
		goto e
	}
	if int32(1)<<(uint(aN)%32)&4421 == 0 {
		goto an
	}
ao:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if dS != 0 {
		goto ap
	}
	b4 = 255
aq:
	*(*int32)(unsafe.Add(a, _consts[238])) = b4
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[232])))
	if dT == 0 {
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	if dU != 0 {
		goto i
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	if dV&1 != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, _consts[239]))
	if dW != 200 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8535225
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 34
	m.StepsLeft = b - 1
	dX = Fn1381(m, 0, c+192)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
i:
	if l0&32768 != 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	d0 = Fn5048(m, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[150]))
	if b5 == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(b6) < 2 {
		goto v
	}
	b7 = 4
	aO = b5 + b7
	b8 = b6<<2 - b7
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP&1 == 0 {
		goto as
	}
at:
	b9 = 4
	ca = b8 - b9
	if ca != 0 {
		aO = aO + b9
		b8 = ca
		goto ar
	}
v:
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if base.B2i32(g != 64)&base.B2i32(g != 4)|base.B2i32(d3 != 1) == 0 {
		goto au
	}
w:
	m.StepsLeft = b - 1
	Fn4506(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[232])))
	do = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if dn&(do^-1)&1 == 0 {
		goto av
	}
aw:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[241])))
	if dq == 1 {
		goto ax
	}
	m.StepsLeft = b - 1
	bJ = Fn342(m, 8643065, 20)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto ay
	}
	r = 0
az:
	m.StepsLeft = b - 1
	bK = Fn342(m, 8643045, 19)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto aA
	}
	s = 0
aB:
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[242])))
	if dv == 1 {
		goto aC
	}
	x = *(*int32)(unsafe.Add(a, _consts[243]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[244])))
	if base.B2i32(au == 0)|base.B2i32(au != bR) != 0 {
		ay = au
		az = bR
		goto x
	}
	av = x + 1
	aw = 8627941
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if O == 0 {
		ay = O
		az = ax
		goto x
	}
	bS = 1
	if O == ax {
		av = av + bS
		aw = aw + bS
		goto aD
	}
	ay = O
	az = ax
x:
	if ay-az == 0 {
		goto y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	if base.B2i32(aA == 0)|base.B2i32(aA != bT) != 0 {
		aE = aA
		aF = bT
		goto z
	}
	aB = x + 1
	aC = 8628677
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if P == 0 {
		aE = P
		aF = aD
		goto z
	}
	bU = 1
	if P == aD {
		aB = aB + bU
		aC = aC + bU
		goto aE
	}
	aE = P
	aF = aD
z:
	if aE-aF == 0 {
		goto y
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[246])))
	if base.B2i32(aG == 0)|base.B2i32(aG != bV) != 0 {
		aK = aG
		aL = bV
		goto A
	}
	aH = x + 1
	aI = 8651440
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if Q == 0 {
		aK = Q
		aL = aJ
		goto A
	}
	bW = 1
	if Q == aJ {
		aH = aH + bW
		aI = aI + bW
		goto aF
	}
	aK = Q
	aL = aJ
A:
	if aK-aL != 0 {
		goto B
	}
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	if dE == 2 {
		goto C
	}
B:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto aG
	}
	bZ = 9059171
aH:
	*(*int32)(unsafe.Add(a, uint32(c+156))) = bZ
	*(*int32)(unsafe.Add(a, uint32(c+152))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+144))) = l2
	if dM != 0 {
		goto aI
	}
	b0 = 9059171
aJ:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
	if r != 0 {
		goto aK
	}
	b1 = 9059171
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b1
	m.StepsLeft = b - 1
	dN = Fn23440(m, 8524010, c+128)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
s:
	if bG&255 == 0 {
		goto b
	}
	goto t
c:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c+180))) = d + 16
	if dd != 0 {
		goto aM
	}
	bC = 9059171
aN:
	*(*int32)(unsafe.Add(a, uint32(c+176))) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l2
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = n + bD
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = e + bD
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	m.StepsLeft = b - 1
	de = Fn4496(m, c+192, 0, 8511590, c+160)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bE&64 != 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = dg - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto j
	}
	if bE&128 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
j:
	di = *(*int32)(unsafe.Add(a, uint32(c)+192))
	m.StepsLeft = b - 1
	Fn23438(m, di, ah)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+192))
	m.StepsLeft = b - 1
	Fn4982(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	bG = dm
	goto s
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cJ == 0 {
		goto aP
	}
	D = j - 1
	ai = 0
	E = l3 + 17
	if base.B2i32(E&3 == ai)|base.B2i32(D == ai) != 0 {
		o = E
		p = D
		z = base.B2i32(D != ai)
		goto g
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cK == 0 {
		u = E
		v = D
		goto f
	}
	F = j - 2
	aj = 0
	G = l3 + 18
	if base.B2i32(G&3 == aj)|base.B2i32(F == aj) != 0 {
		o = G
		p = F
		z = base.B2i32(F != aj)
		goto g
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cL == 0 {
		u = G
		v = F
		goto f
	}
	bb = 3
	H = j - bb
	ak = 0
	I = l3 + 19
	if base.B2i32(I&bb == ak)|base.B2i32(H == ak) != 0 {
		o = I
		p = H
		z = base.B2i32(H != ak)
		goto g
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cM == 0 {
		u = I
		v = H
		goto f
	}
	bc = j - 4
	o = l3 + 20
	p = bc
	z = base.B2i32(bc != 0)
	goto g
aP:
	u = y
	v = j
	goto f
T:
	J = o
	al = p
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	be = cO ^ 0
	bf = -2139062144
	if (16843008-be|be)&bf != bf {
		u = J
		v = al
		goto f
	}
	bg = 4
	bh = J + bg
	am = al - bg
	if 3 < uint32(am) {
		J = bh
		al = am
		goto aQ
	}
	bi = bh
	an = am
	goto U
W:
	bm = K
	goto X
Y:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if cQ&64 != 0 {
		e = l3
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cR + 1
	e = l3
	goto c
aa:
	if h == 0 {
		c1 = *(*int32)(unsafe.Add(a, _consts[219]))
		e = c1
		goto c
	}
	ao = 0
	cS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(h+cS)+16)) = uint8(ao)
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if f == ao {
		e = ao
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(cT) <= uint32(q) {
		goto aR
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cU&64 != 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if cV != 1 {
		goto D
	}
	m.StepsLeft = b - 1
	A = Fn5035(m, f, 1, q, 24)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	cX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cX & -513
	e = A
	goto c
aR:
	e = f
	goto c
D:
	m.StepsLeft = b - 1
	w = Fn5030(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(q) < uint32(bp) {
		goto aS
	}
	bq = bp
aT:
	br = bq + 1
	if br != 0 {
		goto aU
	}
aV:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cZ&64 != 0 {
		e = w
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c0 - 1
	e = w
	goto c
aS:
	bq = q
	goto aT
aU:
	bs = 16
	base.MemoryCopy(m, w+bs, f+bs, br)
	goto aV
ab:
	if h == 0 {
		goto aW
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = bu + 2
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if uint32(ap) < uint32(c2) {
		bw = h
		bx = ap
		by = bu
		goto aX
	}
	aq = ap
aY:
	m.StepsLeft = b - 1
	c3 = Fn5063(m, c+192, aq, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+192))
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = aq
	by = c5
aX:
	c6 = 12380
	*(*uint16)(unsafe.Add(a, uint32(bw+by)+16)) = uint16(c6)
	bA = bx
	goto af
aW:
	aq = 2
	goto aY
ac:
	as = 1
	goto ae
aM:
	bC = 9050513
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
av:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[235])))
	if dp&1 == 0 {
		goto b
	}
	goto aw
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = 16
	*(*int32)(unsafe.Add(a, uint32(c+bH))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d + bH
	if dr != 0 {
		goto aZ
	}
	bI = 9059171
a0:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bI
	ds = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 16
	m.StepsLeft = b - 1
	dt = Fn23440(m, 8896069, c)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
aZ:
	bI = 9050513
	goto a0
ay:
	r = bJ + 16
	goto az
aA:
	s = bK + 16
	goto aB
aC:
	switch g - 1 {
	case 0, 3:
		goto a1
	default:
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto a2
	}
	bO = 9059171
a3:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = bO
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	if dB != 0 {
		goto a4
	}
	bP = 9059171
a5:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	if r != 0 {
		goto a6
	}
	bQ = 9059171
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	m.StepsLeft = b - 1
	dC = Fn23440(m, 8524044, c+32)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	N = Fn23442(m, l3+16, dw)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if s != 0 {
		goto a8
	}
	bL = 9059171
a9:
	*(*int32)(unsafe.Add(a, uint32(c+84))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	if r != 0 {
		goto ba
	}
	bM = 9059171
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM
	m.StepsLeft = b - 1
	dy = Fn23440(m, 8524112, c - -64)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bN&64 != 0 {
		goto b
	}
	if bN&128 != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn4982(m, N)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto b
a8:
	bL = s
	goto a9
ba:
	bM = r
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn23726(m, N)
	a = m.M
	b = m.StepsLeft
	goto b
a2:
	bO = s
	goto a3
a4:
	bP = 9050513
	goto a5
a6:
	bQ = r
	goto a7
C:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	aM = *(*int32)(unsafe.Add(a, _consts[248]))
	m.StepsLeft = b - 1
	Fn23671(m, aM, 9016282, c+112)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	dI = Fn23678(m, l3+16, 1, dH, aM)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bX = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d + bX
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n + bX
	if dK != 0 {
		goto bd
	}
	bY = 9059171
be:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bY
	m.StepsLeft = b - 1
	Fn23671(m, aM, 9026684, c+96)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
y:
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	if dF != 2 {
		goto B
	}
	goto C
bd:
	bY = 9050513
	goto be
aG:
	bZ = s
	goto aH
aI:
	b0 = 9050513
	goto aJ
aK:
	b1 = r
	goto aL
am:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto h
bf:
	m.StepsLeft = b - 1
	Fn23568(m, -2)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if aN != 4 {
		goto e
	}
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[232])))
	if dR == 0 {
		goto bf
	}
	goto ao
ap:
	b4 = 121
	goto aq
as:
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = d2 | 256
	goto at
au:
	m.StepsLeft = b - 1
	Fn4800(m)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn431(m, 46101048, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 46101340, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 46101408, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[108])) = 0
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(R)
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(R)
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(R)
	*(*int32)(unsafe.Add(a, _consts[112])) = R
	goto w
	goto w
}
