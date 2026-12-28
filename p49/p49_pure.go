package p49

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p43"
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
	bl = Fn4500(m, ay, 8392961, b - -64)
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
	Fn5066(m, b+128, g, u)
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
	bg = Fn4500(m, 0, 8392864, b+96)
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
	Fn4984(m, v)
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
	k = Fn24536(m, z, b+140, R)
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
	Fn5066(m, b+128, g, bB)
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
	bG = Fn4500(m, 0, 8392864, b)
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
	Fn4984(m, A)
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
	Fn5066(m, b+128, g, u)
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
	bs = Fn4500(m, 0, 8392763, b+80)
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
	Fn4984(m, y)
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
	Fn5066(m, b+128, g, b9)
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
	ce = Fn4500(m, 0, 8392489, b+16)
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
	Fn4984(m, H)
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
	Fn5066(m, b+128, g, cp)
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
	Fn5066(m, b+120, g, S)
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
	Fn5066(m, b+112, h, 1)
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
	cC = Fn4500(m, 0, 8392586, b+48)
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
	Fn4984(m, K)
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
	Fn5066(m, b+128, g, bL)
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
	Fn5066(m, b+120, g, S)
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
	Fn5066(m, b+112, h, 1)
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
	bY = Fn4500(m, 0, 8392663, b+32)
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
	Fn4984(m, D)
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
	Fn4984(m, B)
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
	Fn4984(m, C)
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
	Fn4984(m, F)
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
	Fn4984(m, G)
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
	Fn4984(m, I)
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
	Fn4984(m, J)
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
func Fn5117(m *base.Module, l0 int32, l1 int32) int32 {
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
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	m.T0[e8].(func(*base.Module, int32))(m, dm)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto b
	}
p:
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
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
	eR = *(*int32)(unsafe.Add(a, _consts[3]))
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
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d8 = *(*int32)(unsafe.Add(a, _consts[3]))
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
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ej = *(*int32)(unsafe.Add(a, _consts[3]))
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
	el = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ch = Fn5149(m, bn, r, bs, bs, dY)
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
	br = Fn5149(m, dT, r, dU, dV, dW)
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
	cN = Fn5149(m, bG, s, bL, bL, eF)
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
	bK = Fn5149(m, eA, s, eB, eC, eD)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e6 = *(*int32)(unsafe.Add(a, _consts[2]))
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
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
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
func Fn6160(m *base.Module, l0 int32) {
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
	bj = Fn6070(m, l0)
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
	dH = Fn6070(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 9072903
	w = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 65, 3, w, w, w, w, 8527702, c+80)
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
	br = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	d = Fn6140(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d == 0 {
		goto N
	}
	aA = 8972214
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
	Fn6065(m, l0, aD, 97, aD, d, C, C, C, 9072539, c+32)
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
	Fn6141(m, l0)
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
	bP = Fn6070(m, l0)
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
	Fn6068(m, l0, 96, 0)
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
	Fn6065(m, l0, 1, 108, 3, d, Y, Y, Y, 9072539, c - -64)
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
	Fn6065(m, l0, 1, 108, 3, d, Z, Z, Z, 9072539, c+48)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto j
T:
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bH = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9053537
	F = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 65, 3, F, F, F, F, 8527702, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 9053537
	H = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 65, 3, H, H, H, H, 8527702, c)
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
	bW = Fn6070(m, l0)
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
	b2 = Fn6070(m, l0)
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
	dd = Fn6070(m, l0)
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
	dB = Fn6070(m, l0)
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
	Fn6068(m, l0, 34, 0)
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
	b7 = Fn6070(m, l0)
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
	co = Fn6109(m, l0)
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
	Fn6073(m, l0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn6109(m, l0)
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
	Fn6068(m, l0, 33, 0)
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
	cm = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6068(m, l0, 75, 0)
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
	Fn6073(m, l0)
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
	Fn6068(m, l0, 78, 0)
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
	Fn6073(m, l0)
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
	Fn6073(m, l0)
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
	Fn6068(m, l0, 78, 0)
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
	Fn6073(m, l0)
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
	cL = Fn6070(m, l0)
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
	cF = Fn6070(m, l0)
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
	c3 = Fn6070(m, l0)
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
	cX = Fn6070(m, l0)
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
	dj = Fn6070(m, l0)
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
	Fn6068(m, l0, 57, 0)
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
	Fn6073(m, l0)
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
	Fn6068(m, l0, 57, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6073(m, l0)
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
	dq = Fn6070(m, l0)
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
func Fn7326(m *base.Module, l0 int32) {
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
func Fn7936(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var k, a1, a2, a3, p, a4, a5, a6, D, a7, a8, a9, ba, bb, bc, E int32
	var bd, q, be, bf, bg, bh, bi, bj, bk, F, bl, bm, G, bn, bo, H int32
	var bp, l, bq, I, J, K, L, br, bs, bt, bu, bv, bw, N, bx, by int32
	var bz, d, bA, bB, O, bC, P, r, s, bD, bE, bF, t, u, bG, e int32
	var bH, bI, Q, bJ, R, bK, bL, bM, n, bN, bO, bP, bQ, S, bR, bS int32
	var bT, bU, T, bV, bW, bX, U, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, V, ce, cf, cg, W, ch, ci, cj, o int32
	var ck, cl, X, cm, Y, v, w, x, cn, co, cp, f, cq, Z, cr, aa int32
	var y, ab, cs, ac, z, ct, A, cu, ad, ae, cv, af, cw, cx, ag, cy int32
	var cz, ah, cA, cB, cC, ai, cD, cE, cF, aj, ak, al, am, an, cG, cH int32
	var h, cI, ao, ap, cJ, cK, cL, aq, cM, ar, as, cN, cO, cP, B, cQ int32
	var cR, cS, at, au, av, aw, ax, ay, cT, cU, g, cV, az, cW, cX, cY int32
	var cZ, c0, c1, C, c2, c3, aA, c4, i, aB, c5, aC, c6, c7, aD, c8 int32
	var c9, da, aE, db, dc, dd, aF, de, df, dg, aG, dh, aH, di, aI, aJ int32
	var dj, dk, dl, dm, dn, do, dp, aK, dq, aL, dr, j int32
	_, _ = aT, dm
	aM = m.G0
	c = aM - 16
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if aN != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if base.B2i32(aQ == 1) == 0 {
		j = 0
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+133)))
	if aR&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aT = Fn6324(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn7933(m, l0, 57193876, l0+180, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	aY = Fn7954(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = -1
	m.StepsLeft = b - 1
	k = Fn7473(m, l0, 87, c+4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if k != 0 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bc == -1 {
		goto O
	}
	E = 128
P:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bd | E
O:
	m.StepsLeft = b - 1
	q = Fn7473(m, l0, 663, c+4)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if q != 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bo == -1 {
		goto R
	}
	H = 128
S:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bp | H
R:
	m.StepsLeft = b - 1
	l = Fn7473(m, l0, 83, c+4)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l != 0 {
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if by == -1 {
		goto h
	}
U:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bz | 128
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	m.StepsLeft = b - 1
	d = Fn7473(m, l0, 126, c+4)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if d != 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bL == -1 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bM | 128
i:
	m.StepsLeft = b - 1
	n = Fn7473(m, l0, 71, c+4)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if n != 0 {
		goto W
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bT == -1 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bU | 128
j:
	m.StepsLeft = b - 1
	T = Fn7473(m, l0, 82, c+4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = T
	if T != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bW == -1 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bX | 128
k:
	m.StepsLeft = b - 1
	U = Fn7473(m, l0, 90, c+4)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = U
	if U != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bZ == -1 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b0 | 128
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	b3 = Fn8473(m, b1, b2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b5 | 32
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	b7 = Fn7937(m, l0, b6)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	b9 = Fn8484(m, l0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cb = Fn7938(m, b9, l0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cd | 8192
e:
	m.StepsLeft = b - 1
	V = Fn7473(m, l0, 85, c+4)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = V
	if V != 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf == -1 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cg | 128
m:
	m.StepsLeft = b - 1
	W = Fn7473(m, l0, 666, c+4)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = W
	if W != 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ci == -1 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cj | 128
n:
	m.StepsLeft = b - 1
	o = Fn7473(m, l0, 103, c+8)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = o
	if o == 0 {
		goto X
	}
Y:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	if o == X {
		goto Z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = cm
aa:
	if Y <= 0 {
		goto o
	}
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = 0
	if base.B2i32(v == x)|base.B2i32(w < x) != 0 {
		f = x
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if cn <= w {
		f = 0
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co+w<<2)))
	f = cp
p:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if cq == 0 {
		goto ac
	}
ad:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 32895
af:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = cu + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ae == 0 {
		goto ag
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = cv
ah:
	if ad < af {
		goto ab
	}
o:
	m.StepsLeft = b - 1
	ah = Fn7473(m, l0, 290, c+4)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ah
	if ah != 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cB == -1 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cC | 128
q:
	m.StepsLeft = b - 1
	ai = Fn7473(m, l0, 291, c+4)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ai
	if ai != 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cE == -1 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cF | 128
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aj != 0 {
		goto ai
	}
	an = 0
aj:
	if an <= 0 {
		goto s
	}
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	h = Fn7453(m, cH, cG)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto al
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = cI
am:
	m.StepsLeft = b - 1
	ap = Fn6583(m, ao)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if ap == 857 {
		goto an
	}
ao:
	if h == 0 {
		goto ap
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = base.B2i32(0 < cL)
aq:
	if aq == 0 {
		goto t
	}
	if h == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = cM
as:
	m.StepsLeft = b - 1
	as = Fn6583(m, ar)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	if as == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cO = Fn6585(m, c+12, 10903568, 15, 4, 3734)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto u
	}
	B = ap - 82
	if base.B2i32(8 < uint32(B))|base.B2i32(int32(base.Ui32(int32(297))>>(uint(B)%32))&1 == 0) != 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cR = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cQ | cR
t:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = cS + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if au != 0 {
		goto at
	}
	ay = 0
au:
	if at < ay {
		goto ak
	}
s:
	cU = m.G0
	g = cU - 16
	m.G0 = g
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	az = Fn7426(m, cV)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	cY = Fn6583(m, cX)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c0 = Fn7581(m, cY, g+8, g+12)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8450691)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, 144, aA, aA)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
c:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 1
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = dl | 256
	m.StepsLeft = b - 1
	dm = Fn6325(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if do&128 == 0 {
		j = 1
		goto d
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, aK, 8490855)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11755(m, 34, 158, aL, aL)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	j = aK
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	j = int32(uint32(aO^-1)>>7) & 1
	goto d
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	j = int32(uint32(aS^-1)>>7) & 1
	goto d
a:
	m.StepsLeft = b
	return 0
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aX | 1048576
	goto K
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = a0 | 64
	goto M
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2 != 0 {
		goto ax
	}
ay:
	p = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if p == 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a4 == 258 {
		goto az
	}
	m.StepsLeft = b - 1
	a9 = Fn6640(m, p)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = a9
v:
	m.StepsLeft = b - 1
	Fn6654(m, k, 57167392)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	E = 1
	goto P
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = a3 | 16
	goto ay
az:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8490855)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11755(m, 34, 168, D, D)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = a8 | 128
	goto v
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if bf&16 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	bg = Fn7471(m, l0, 85)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if 0 <= bg {
		goto w
	}
	m.StepsLeft = b - 1
	bi = Fn7471(m, l0, 86)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi < 0 {
		goto aA
	}
w:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bk | 128
aA:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		goto aB
	}
	G = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = G
	m.StepsLeft = b - 1
	Fn7713(m, q)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	H = 1024
	goto S
aB:
	m.StepsLeft = b - 1
	bl = Fn6640(m, F)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	G = bl
	goto aC
T:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J <= I {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = L
	if J == 1 {
		goto x
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = br<<8 | L
x:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bs | 2
	m.StepsLeft = b - 1
	Fn6432(m, l)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bu != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8490855)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = b - 1
	Fn11755(m, 34, 169, N, N)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto U
V:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bB | 4
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	if d == O {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bC
aE:
	if 0 < P {
		goto y
	}
aF:
	m.StepsLeft = b - 1
	Fn6278(m, d, 3480)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto i
aD:
	P = -1
	goto aE
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = 0
	if base.B2i32(d == s)|base.B2i32(r < s) != 0 {
		t = s
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= r {
		t = 0
		goto z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+r<<2)))
	t = bF
z:
	m.StepsLeft = b - 1
	u = Fn6583(m, t)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	switch u - 129 {
	case 0:
		e = 1
		goto b
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	case 5, 6, 7, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto A
	case 8, 10:
		goto aK
	case 51:
		goto aL
	default:
	}
	if u == 297 {
		goto aM
	}
	if u != 910 {
		goto A
	}
	e = 256
b:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bH | e
A:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	if d == 0 {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bJ
aO:
	if Q < R {
		goto y
	}
	goto aF
aM:
	e = 128
	goto b
aJ:
	e = 64
	goto b
aL:
	e = 32
	goto b
aK:
	e = 16
	goto b
aH:
	e = 8
	goto b
aI:
	e = 4
	goto b
aG:
	e = 2
	goto b
aN:
	R = -1
	goto aO
W:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < bO {
		goto aP
	}
	S = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = S
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bR | 8
	m.StepsLeft = b - 1
	Fn6432(m, n)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto j
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	S = bQ
	goto aQ
B:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cz | 128
	goto o
X:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl != -1 {
		goto B
	}
	goto Y
Z:
	Y = -1
	goto aa
aR:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8563526)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, 143, ag, ag)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto B
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == 0 {
		goto aS
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = cr
aT:
	if aa <= 0 {
		goto aR
	}
	goto ad
aS:
	aa = -1
	goto aT
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab <= 0 {
		goto aU
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	if ab == 1 {
		A = z
		goto C
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	A = ct<<8 | z
C:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A & 32895
	goto af
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = cs
	goto C
ag:
	af = -1
	goto ah
ai:
	m.StepsLeft = b - 1
	ak = Fn6279(m, aj)
	a = m.M
	b = m.StepsLeft
	al = 0
	if al < ak {
		goto aV
	}
	am = al
aW:
	an = am
	goto aj
aV:
	am = ak
	goto aW
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cT | 512
	goto s
al:
	ao = 0
	goto am
an:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = cK | 4096
	goto ao
u:
	goto aX
ap:
	aq = 0
	goto aq
ar:
	ar = 0
	goto as
at:
	m.StepsLeft = b - 1
	av = Fn6279(m, au)
	a = m.M
	b = m.StepsLeft
	aw = 0
	if aw < av {
		goto aY
	}
	ax = aw
aZ:
	ay = ax
	goto au
aY:
	ax = av
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = i
	switch i {
	case 0:
		goto a1
	case 1, 2, 3:
		goto D
	case 4:
		goto a2
	default:
	}
	if i == 64 {
		goto a3
	}
	if i != 809 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 105
f:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dk | 1
	goto c
av:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != 0 {
		goto a0
	}
	goto aw
g:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dj | 2
	goto f
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aJ-672) < 3 {
		goto g
	}
	if aJ != 64 {
		goto f
	}
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aI
	goto E
D:
	m.StepsLeft = b - 1
	dc = Fn6575(m, i)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn8037(m, dc)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if aF == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	aH = Fn8596(m, aF)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if aH <= 0 {
		goto c
	}
	aI = aH << 2
	goto F
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 39
	goto f
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 63
	goto g
a1:
	m.StepsLeft = b - 1
	aB = Fn8849(m, 0, C)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if aB == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	if aC == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	c6 = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, l0+96, l0+72, l0+80)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto E
	}
G:
	if az != 0 {
		goto a5
	}
a6:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8450691)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, 142, aE, aE)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
a5:
	m.StepsLeft = b - 1
	aD = Fn8234(m, az)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if aD != 0 {
		aI = aD
		goto F
	}
	goto a6
a4:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8450691)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn11755(m, 11, 141, aG, aG)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = 57185920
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
	ag = Fn6320(m, I, K)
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
	an = Fn8439(m, l0, i, h, ak, al, am)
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
	Fn11761(m, Q, 9076928, 0)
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
	aa = Fn6320(m, D, E)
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
	ad = Fn6320(m, ac, F)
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
	Fn11761(m, P, 9076928, 0)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn8432(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn8174(m, l0, 2, l1)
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
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn8174(m, l0, 1, l1)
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
func Fn8435(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn8434(m, l0)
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
	t = Fn24546(m, d, k)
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
	u = Fn8432(m, l0, l1)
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
func Fn8436(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = Fn24546(m, l, C)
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
	ao = Fn8433(m, l0, l1)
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
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8439128)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 148, y, y)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8439128)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 147, Y, Y)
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
	p = 57185920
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
	az = Fn6320(m, K, N)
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
	Fn11761(m, U, 9076928, 0)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8439128)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 149, x, x)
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
	at = Fn6320(m, F, G)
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
	aw = Fn6320(m, av, H)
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
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8615876)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 147, P, P)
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
	aM = Fn8435(m, l0, aL)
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
	aJ = Fn8436(m, l0, aI)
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
func Fn8439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	i = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8440(m, l0, l1, l2, l3, l5, l4)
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
	o = Fn6327(m)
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
	r = Fn8438(m, l0, l1, l2, l3, l4, l5)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8618236)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 147, e, e)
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
	l = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11357(m *base.Module, l0 int32, l1 int32) {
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
func Fn12145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn12156(m, j, l+12, k, l4, l2, l3)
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
func Fn12150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn12156(m, l0, d+12, l1, l2, l3, l4)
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
func Fn12156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c3 = Fn12157(m, c2, 2)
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
	I = Fn12156(m, af, ag+12, l2, l3, l4, l5)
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
	cl = Fn12150(m, E+12, E+8, l3, l4, l5)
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
	aW = Fn12156(m, aS, ao+12, l2, l3, c+bH, l5)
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
	a1 = Fn12156(m, Y, at+12, l2, l3, l4, l5)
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
func Fn12158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	r = Fn12156(m, l0, i+12, l3, l4, l6, l7)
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
func Fn12404(m *base.Module, l0 int32, l1 int32) int64 {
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
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))))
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
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[15]))))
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
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[15]))))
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[15]))))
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[14]))))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[14]))))
	if uint32(bR) < 3 {
		ab = ab + 1
		aF = c
		goto ae
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[15]))))
	if bS&70 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(c)-1))))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[16]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[16]))))
	bq = base.I64_rem_s(bo*3^bp<<2^c, int64(127))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bq))+uint32(_consts[17]))))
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
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))))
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
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[15]))))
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
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))))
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
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[15]))))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))))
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))))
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
	br = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[19]))))
	if c != br {
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[20]))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[21]))))
	if a7&223 != bU {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bV != bW&223 {
		goto h
	}
	if c < 3 {
		goto p
	}
	ad = l0 + 2
	ae = ac + 11113074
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
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[23]))))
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
func Fn12422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = 57637052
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
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[16]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[16]))))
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
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))))
	if aT == c7 {
		goto L
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[16]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[16]))))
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
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))))
	if aU == c8 {
		goto N
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[16]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[16]))))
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
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	if aV == c9 {
		goto P
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[16]))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[16]))))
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
	cG = 57637052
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
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[16]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[16]))))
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
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))))
	if K == a2 {
		goto ac
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[16]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[16]))))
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[16]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[16]))))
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
	br = 57637052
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
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[16]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[16]))))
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
	s = 8820004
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
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[16]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[16]))))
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
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))))
	if al == bX {
		goto az
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[16]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[16]))))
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))))
	if am == bY {
		goto aB
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[16]))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[16]))))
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
	bJ = 57637052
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
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[16]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[16]))))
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
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[16]))))
	ak = bW - dK
	goto r
ax:
	bW = 0
	goto q
s:
	u = u + 1
	goto ay
aP:
	dY = 8542589
	cg = 0
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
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
	d6 = *(*int32)(unsafe.Add(a, _consts[28]))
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
	dN = 8542570
	bZ = 0
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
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
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	cf = dV
a3:
	m.StepsLeft = b
	return cf
aX:
	b1 = b0
	an = 8542571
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[16]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[16]))))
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
	as = 8542590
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
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[16]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[16]))))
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
	f = 8820010
	g = aM + 11112448
c:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = f
	d = ed
b:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[16]))))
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
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[25]))))
	if aN == cP {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[16]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[16]))))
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
	c = 8820004
	d = 0
	goto b
bf:
	f = 8820004
	g = aG + 11112448
	goto c
bg:
	c = 8820005
	d = 0
	goto b
bh:
	f = 8820005
	g = aH + 11112448
	goto c
bi:
	c = 8820006
	d = 0
	goto b
bj:
	f = 8820006
	g = aI + 11112448
	goto c
bk:
	c = 8820007
	d = 0
	goto b
bl:
	f = 8820007
	g = aJ + 11112448
	goto c
bm:
	c = 8820008
	d = 0
	goto b
bn:
	f = 8820008
	g = aK + 11112448
	goto c
bo:
	c = 8820009
	d = 0
	goto b
bp:
	f = 8820009
	g = aL + 11112448
	goto c
bq:
	c = 8820010
	d = 0
	goto b
w:
	z = z + 1
	goto bs
bv:
	ei = 8542589
	cQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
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
	eq = *(*int32)(unsafe.Add(a, _consts[28]))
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
	aO = 8542590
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
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[16]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[16]))))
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
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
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
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[29]))))
	if aW == dh {
		goto bO
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[16]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[16]))))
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
func Fn12558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ah, bn, f, y, ai, bo, c, l, bp, z, bq, br, bs, bt, bu int32
	var bv, aj, bw, bx, by, bz, bA, bB, E, ak, al, bC, bD, R, am, bE int32
	var t, bF, bG, bH, bI, u, bJ, A, F, bK, bL, j, bM, bN, r, bO int32
	var h, an, G, bP, bQ, bR, ao, bS, bT, bU, bV, ap, bW, bX, o, bY int32
	var v, bZ, H, b0, aq, b1, b2, b3, b4, p, I, b5, b6, J, ar, b7 int32
	var s, S, b8, b9, ca, as, cb, cc, cd, K, ce, cf, cg, ch, T, ci int32
	var cj, at, au, av, q, w, U, aw, ax, ck, ay, cl, cm, L, az, aA int32
	var V, aB, W, aC, cn, aD, aE, aF, co, aG, aH, X, aI, cp, aJ, cq int32
	var aK, k, Y, Z, aa, cr, B, ab, cs, ct, aL, cu, x, ac, N, cv int32
	var cw, cx, aM, cy, cz, aN, aO, aP, cA, aQ, aR, cB, aS, cC, O, d int32
	var cD, cE, cF, aT, aU, aV, cG, cH, ad, cI, e, aW, aX, aY, aZ, cJ int32
	var a0, cK, a1, cL, P, ae, af, ag, cM, cN, a2, cO, cP, a3, cQ, Q int32
	var cR, cS, cT, cU, cV, C, cW, cX, cY, a4, cZ, a5, a6, a7, c0, c1 int32
	var a8, c2, a9, ba, bb, c3, c4, c5, bc, bd, c6, c7, be, bf, bg, bh int32
	var c8, bi, n, c9, da, db, i int32
	var dc, bj, dd, bk, D, de, bl, df, dg, bm, dh int64
	g = l4
	ah = 0
	bn = m.G0
	f = bn - 48
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(y) <= 2 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if bp == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bq&4 == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(br) < uint32(bs) {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if bt == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bu = Fn12316(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	E = bu
k:
	if E != 0 {
		i = E
		goto b
	}
i:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if ak&2 != 0 {
		goto v
	}
	R = ak
w:
	if l5 != 0 {
		t = 0
		goto l
	}
	am = 0
	if R&8 == am {
		t = am
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = bE
l:
	bF = R & 65527
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l)+228))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	bI = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	u = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, bH, g, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if u == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+228))
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if bK != 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = bL
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = D
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 48
	bN = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bM
	r = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	if bO == 0 {
		j = r
		goto z
	}
	de = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = de + bl
	df = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = df + bl
	if r == 0 {
		goto A
	}
	dg = *(*int64)(unsafe.Add(a, uint32(r)+32))
	h = r
	bm = dg
B:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	if 2 <= bm {
		goto C
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	bU = bT | an&8
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if bV != 0 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if bY&2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h == bZ {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = v
	if v != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H
e:
	dh = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dh - 1
	aq = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32, int32, int32))(m, b1, b2, aq)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	p = h
	I = aq
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn12563(m, c, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if J&17 == 0 {
		goto d
	}
	ar = J & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ar)
	if J&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	b7 = ar ^ 3
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(b7)
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	if S != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if b8 == 0 {
		goto n
	}
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+41)) = uint8(b9)
n:
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	if J&8 != 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ca != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
d:
	as = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if base.B2i32(I == as)|base.B2i32(cb == as) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn12563(m, p, b5)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if cd&32 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn12281(m, p)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
o:
	if t == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+220))
	m.StepsLeft = b - 1
	T = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, t, f+44, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if T != 0 {
		goto J
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(k)+28)))
	Z = Y | 8
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(Z)
	if Y&17 == 0 {
		x = k
		ac = Z
		goto q
	}
	aa = Z & 65519
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(aa)
	if Y&1 == 0 {
		x = k
		ac = aa
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0
	cr = aa ^ 3
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cr)
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = ab
	if ab != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if cs == 0 {
		goto r
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+41)) = uint8(ct)
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	aL = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+28)))
	x = aL
	ac = cu
q:
	if ac&32 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn12281(m, x)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	if l2&251 == 1 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(cz)))
	aO = 16711935
	aP = base.I32_rotr(aN&aO, int32(8)) | base.I32_rotr(aN, int32(24))&aO
	if aP == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn12565(m, l0, aP, 4, g, f+40)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if aQ != 0 {
		i = aQ
		goto b
	}
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)+220))
	m.StepsLeft = b - 1
	aS = m.T0[cB].(func(*base.Module, int32, int32, int32, int32) int32)(m, aR, l3, f+44, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if aS != 0 {
		i = aS
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+44))
	d = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cD == l3 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	cF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cF
	if l3 == 1 {
		goto O
	}
	aT = 0
P:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aT)
	aU = O
Q:
	m.StepsLeft = b - 1
	aV = Fn12326(m, aU)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if aV != 0 {
		goto R
	}
	ad = 0
	cI = m.G0
	e = cI - 96
	m.G0 = e
	if l2 == 4 {
		goto S
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cK == 0 {
		goto T
	}
U:
	P = 0
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if ae == P {
		bd = ad
		goto V
	}
	af = 1
	ag = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+64))
	a2 = cN + af
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a2-1))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = cM & (cO<<8 | cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Q = a3 + cQ
	if base.B2i32(l2 != 3) == 0 {
		goto X
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+40))
	if uint32(c1) < uint32(a3+4) {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = 16711935
	if base.I32_rotr(a9&ba, int32(8))|base.I32_rotr(a9, int32(24))&ba != y {
		goto g
	}
	bb = 16711935
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.I32_rotr(g, int32(24))&bb | base.I32_rotr(g&bb, int32(8))
	bd = ag
V:
	if bd != ae {
		n = P
		goto c
	}
Z:
	if l2 == 5 {
		goto aa
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 78089
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8575399
	bh = 11
	m.StepsLeft = b - 1
	Fn12224(m, bh, 8820234, e+16)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	n = bh
c:
	m.G0 = e + 96
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	m.StepsLeft = b - 1
	Fn12557(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if n != 0 {
		i = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn12565(m, l0, g, l2, l3, f+40)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+40))
	i = db
b:
	m.G0 = f + 48
	m.StepsLeft = b
	return i
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 78124
	*(*int32)(unsafe.Add(a, uint32(f))) = 8575399
	ai = 11
	m.StepsLeft = b - 1
	Fn12224(m, ai, 8820234, f)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo == 0 {
		i = ai
		goto b
	}
a:
	m.StepsLeft = b
	return 0
j:
	aj = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if aj != 0 {
		i = aj
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)+156))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+168))
	if uint32(bx) < uint32(bw) {
		goto ab
	}
	m.StepsLeft = b - 1
	bA = Fn12318(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	E = bA
	goto k
ab:
	m.StepsLeft = b - 1
	by = Fn12317(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	E = by
	goto k
v:
	m.StepsLeft = b - 1
	al = Fn12316(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if al != 0 {
		i = al
		goto b
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	R = bD
	goto w
x:
	p = 0
	I = ah
	goto f
y:
	dc = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dc + bj
	dd = *(*int64)(unsafe.Add(a, uint32(F)+32))
	bk = dd + bj
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = bk
	h = F
	bm = bk
	goto B
A:
	p = 0
	I = ah
	goto f
C:
	if an&32 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn12281(m, h)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 67624
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8575399
	ao = 11
	m.StepsLeft = b - 1
	Fn12224(m, ao, 8820234, f+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	i = ao
	goto b
ac:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+128)) = bQ - 1
	goto ad
D:
	ap = 1
	bW = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	Fn12563(m, h, bW+ap)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	p = h
	I = ap
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	goto F
m:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = H
	goto e
ae:
	b0 = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+41)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	if v == 0 {
		goto ae
	}
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = c
	goto n
I:
	K = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(K)+144))
	*(*int32)(unsafe.Add(a, uint32(K)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(K)+128))
	*(*int32)(unsafe.Add(a, uint32(K)+128)) = cf - 1
	goto o
J:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(cj) < uint32(t) {
		i = T
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+224))
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if av == au {
		goto h
	}
	q = av
	w = t - 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if U != 0 {
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ck) <= 4000 {
		goto ah
	}
	L = q + 12
	az = 500
	base.MemoryCopy(m, at, L, az)
	aA = 0
	base.MemoryFill(m, L, aA, az)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aA
	V = au
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = at + V<<2
	W = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 0
	if base.B2i32(W == aC)|base.B2i32(W == w+1) == aC {
		goto aj
	}
ak:
	aK = V + 1
	if aK != 125 {
		V = aK
		goto ai
	}
h:
	i = T
	goto b
ag:
	aw = base.I32_div_u_s(w, U)
	ax = *(*int32)(unsafe.Add(a, uint32(q+aw<<2)+12))
	if ax != 0 {
		q = ax
		w = w - U*aw
		goto af
	}
	goto h
ah:
	ay = q + int32(uint32(w)>>3)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+12)))
	cm = cl & base.I32_rotl(int32(-2), w&7)
	*(*uint8)(unsafe.Add(a, uint32(ay)+12)) = uint8(cm)
	goto h
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cn + aD
	aE = base.I32_rem_u_s(W-aD, int32(125))
	aF = L + aE<<2
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	if co != 0 {
		goto al
	}
	aJ = aF
am:
	cq = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cq
	goto ak
al:
	aG = aE
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = aG + 1
	if uint32(aH) <= 124 {
		goto ao
	}
	X = 0
ap:
	aI = L + X<<2
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cp != 0 {
		aG = X
		goto an
	}
	aJ = aI
	goto am
ao:
	X = aH
	goto ap
K:
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = k
	goto r
L:
	N = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(N)+128))
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = cw - 1
	goto p
M:
	m.StepsLeft = b - 1
	aM = Fn12564(m, l1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aM != 0 {
		i = aM
		goto b
	}
	if l2 != 1 {
		goto s
	}
	i = 0
	goto b
N:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aU = cE
	goto Q
O:
	aT = 100
	goto P
R:
	m.StepsLeft = b - 1
	Fn12557(m, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	i = aV
	goto b
S:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = 16711935
	if y == base.I32_rotr(aX&aY, int32(8))|base.I32_rotr(aX, int32(24))&aY {
		a0 = 16711935
		*(*int32)(unsafe.Add(a, uint32(aW))) = base.I32_rotr(g, int32(24))&a0 | base.I32_rotr(g&a0, int32(8))
		n = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 78049
	*(*int32)(unsafe.Add(a, uint32(e))) = 8575399
	aZ = 11
	m.StepsLeft = b - 1
	Fn12224(m, aZ, 8820234, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	n = aZ
	goto c
T:
	m.StepsLeft = b - 1
	a1 = Fn12566(m, d)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if a1 != 0 {
		n = a1
		goto c
	}
	goto U
g:
	bc = ag + 1
	if ae != bc {
		af = af + 2
		ag = bc
		goto W
	}
	goto Z
aq:
	*(*uint8)(unsafe.Add(a, uint32(C-1))) = uint8(g)
	c3 = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(C-3))) = uint8(c3)
	c4 = int32(uint32(g) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(c4)
	c5 = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(C-2))) = uint8(c5)
	n = P
	goto c
X:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	m.T0[cR].(func(*base.Module, int32, int32, int32))(m, d, Q, e+72)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cT) <= uint32(cU) {
		goto g
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	C = Q + cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	if uint32(cW+cY) < uint32(C) {
		goto ar
	}
	a5 = C - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = 16711935
	if y == base.I32_rotr(a6&a7, int32(8))|base.I32_rotr(a6, int32(24))&a7 {
		goto aq
	}
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 78068
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8575399
	a4 = 11
	m.StepsLeft = b - 1
	Fn12224(m, a4, 8820234, e+32)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	n = a4
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 78077
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8575399
	a8 = 11
	m.StepsLeft = b - 1
	Fn12224(m, a8, 8820234, e+48)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	n = a8
	goto c
as:
	bi = 16711935
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = base.I32_rotr(g, int32(24))&bi | base.I32_rotr(g&bi, int32(8))
	n = P
	goto c
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	be = c6 + c7
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bg = 16711935
	if y == base.I32_rotr(bf&bg, int32(8))|base.I32_rotr(bf, int32(24))&bg {
		goto as
	}
	goto t
	goto t
}
func Fn13281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn12741(m, l0, l1, F+G, cm, B+C)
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
	Fn12741(m, l0, l1+ad, ac, cU, cU)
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
	Fn12746(m, l0, l1)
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
	g5 = Fn12742(m, dK, u, dJ, d8, W, d9)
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
	eg = Fn13281(m, l0, h, l2, e, dl)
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
	Fn12741(m, l0, i, ei, ei, n+1)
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
	el = Fn13281(m, l0, ej, l2, e, dl)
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
	Fn12741(m, l0, f, cd+b1+W+cc, ef, ef)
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
	Fn12741(m, l0, i, eh, eh, n+ao)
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
func Fn15345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cu, c, aN, cv, aO, cw, cx, O, B, aP, aQ, P, cy, aR, cz int32
	var cA, aS, cB, j, C, aT, Q, d, cC, cD, cE, aU, R, cF, S, cG int32
	var T, aV, cH, cI, U, cJ, o, cK, cL, cM, cN, V, cO, cP, aW, cQ int32
	var aX, W, cR, aY, aZ, k, cS, cT, cU, a0, a1, cV, X, a2, h, cW int32
	var cX, a3, l, a4, a5, a6, Y, D, Z, aa, a7, a8, ab, a9, ba, bb int32
	var bc, bd, be, cY, bf, cZ, c0, c1, c2, s, t, c3, bg, bh, ac, E int32
	var ad, ae, bi, bj, af, bk, bl, bm, bn, bo, bp, c4, bq, c5, c6, br int32
	var c7, c8, bs, bt, c9, da, db, dc, dd, de, bu, ag, F, df, dg, bv int32
	var ah, G, bw, i, bx, ai, aj, ak, by, bz, bA, al, bB, am, bC, dh int32
	var di, dj, bD, bE, bF, bG, dk, dl, dm, bH, dn, do, dp, u, an, bI int32
	var dq, dr, bJ, ds, dt, bK, bL, du, ao, dv, dw, bM, dx, p, ap, dy int32
	var bN, dz, dA, dB, n, q, r, bO, aq, bP, ar, bQ, as, at, v, au int32
	var bR, bS, av, aw, ax, H, bT, ay, az, aA, bU, aB, aC, aD, I, bV int32
	var aE, aF, bW, bX, bY, bZ, w, x, b0, b1, b2, dC, e, b3, dD, b4 int32
	var dE, b5, dF, b6, dG, dH, dI, dJ, dK, b7, dL, dM, dN, b8, b9, dO int32
	var aG, dP, dQ, ca, aH, cb, y, z, cc, cd, aI, ce, cf, cg, aJ, J int32
	var ch, ci, dR, aK, cj, ck, aL, cl, dS, dT, dU, cm, K, dV, dW, cn int32
	var dX, dY, dZ, d0, f, d1, d2, d3, d4, d5, d6, d7, d8, d9, co, ea int32
	var eb, ec, A, ed, cp, aM, ee, cq, ef, cr, eg, eh, ei, ej, ek, L int32
	var cs, ct, el, em, g int32
	var en, eo, ep, eq, er, es, et int64
	N = 0
	cu = m.G0
	c = cu - 304
	m.G0 = c
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	*(*int32)(unsafe.Add(a, uint32(l1)+504)) = N
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = b - 1
	aO = Fn14973(m, cv, 8487863, aN)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+488)) = aO
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	O = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	B = 0
	if base.B2i32(O == B)|0 != 0 {
		j = B
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aP == 0 {
		j = B
		goto h
	}
	aQ = O + 20
	P = aQ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	m.StepsLeft = b - 1
	cA = Fn24546(m, cz, 8409933)
	a = m.M
	b = m.StepsLeft
	if cA != 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	j = cB
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = j
	if j == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aT = c + 4
	Q = 0
	base.MemoryFill(m, aT, Q, int32(288))
	*(*int64)(unsafe.Add(a, uint32(l1)+496)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.StepsLeft = b - 1
	m.T0[cD].(func(*base.Module, int32, int32, int32, int32))(m, aT, Q, Q, C)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(aU)
	m.StepsLeft = b - 1
	R = Fn14983(m, d, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = R
	if R != 0 {
		k = R
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn14991(m, d, 17)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = S
	if S != 0 {
		k = S
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	en = *(*int64)(unsafe.Add(a, uint32(T)))
	eo = *(*int64)(unsafe.Add(a, uint32(T+8)))
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if base.B2i32(en^8462919203430605093|(eo^7957656468079596645)|(ep^116) == 0) == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn14993(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn14983(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = U
	if U != 0 {
		k = U
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cK == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aW = Fn14955(m, C, o, c+292)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if aX != 0 {
		k = aX
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn14981(m, d, aW, o)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = W
	if W != 0 {
		k = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	aY = o
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	X = aZ
	a2 = aY
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	h = X + a2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	cW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32))(m, c+4)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a3) < uint32(h) {
		goto A
	}
B:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bL != 0 {
		e = bL
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+437)))
	if du != 42 {
		e = 2
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+420)) = ao
	dv = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(l1)+396)) = dv
	eq = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+428)) = eq
	dw = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+400)) = dw
	bM = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(l1)+424)) = bM
	dx = *(*int32)(unsafe.Add(a, uint32(c)+208))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = p
	if dx != 0 {
		goto C
	}
	ap = 3
D:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if dy != 1 {
		e = ap
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 0 < bN {
		goto E
	}
	b1 = p
	b2 = N
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+380)) = b2
	*(*int32)(unsafe.Add(a, uint32(l1)+376)) = b1
	dC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = dC
	e = ap
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if b3 != 0 {
		goto G
	}
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if b4 != 0 {
		goto I
	}
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if b5 != 0 {
		goto K
	}
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if b6 != 0 {
		goto M
	}
N:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if dH == 0 {
		goto O
	}
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b7 != 0 {
		goto Q
	}
R:
	if e != 0 {
		goto S
	}
	b8 = 0
	if l2 < b8 {
		g = b8
		goto c
	}
	if l2&65535 != 0 {
		goto T
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b9
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 8556436
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = dO
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aG
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	if dQ != 0 {
		goto U
	}
	ca = 529
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dP | ca | 2048
	if aG != 0 {
		goto W
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	if ci == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ci
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if aK == 0 {
		goto X
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if cj == 0 {
		goto Y
	}
	ck = aK + 20
	aL = ck
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	dS = *(*int32)(unsafe.Add(a, uint32(cl)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	m.StepsLeft = b - 1
	dU = Fn24546(m, dT, 8687761)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto aa
	}
	cm = aL + 4
	if uint32(cm) < uint32(ck+cj<<2) {
		aL = cm
		goto Z
	}
	K = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	er = *(*int64)(unsafe.Add(a, uint32(l1)+496))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = er
	if l3 != 0 {
		goto ab
	}
ac:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	m.StepsLeft = b - 1
	cn = Fn14947(m, dW, c+4, 0, l1+504, 1)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if cn != 0 {
		g = cn
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+504))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+88))
	m.StepsLeft = b - 1
	Fn14956(m, dZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+504))
	es = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(l1)+52)) = es
	et = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(l1)+60)) = et
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+158)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+80)) = uint16(d1)
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+76)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(d2)
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+78)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(d3)
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(d4)
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(d5)
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+72)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+74)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(d7)
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+160)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+82)) = uint16(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	co = base.B2i32(d9 != 0)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = co
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if ea&2 != 0 {
		goto ad
	}
ae:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if eb&32 != 0 {
		goto af
	}
ag:
	if aO == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 281489831782755
	A = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cp = 0
	m.StepsLeft = b - 1
	aM = Fn14967(m, ed, cp, c+4, cp)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if aM == 0 {
		goto k
	}
	cq = aM & 255
	if cq == 163 {
		goto k
	}
	if cq != 7 {
		g = aM
		goto c
	}
k:
	ef = 7
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ef)
	cr = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	switch eg - 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	default:
		g = cr
	}
c:
	m.G0 = c + 304
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
u:
	aS = P + 4
	if uint32(aS) < uint32(aQ+aP<<2) {
		P = aS
		goto t
	}
	j = B
	goto h
v:
	g = 11
	goto c
d:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if cS != 0 {
		e = k
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn14910(m, C, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if a1 != 0 {
		e = a1
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	X = a0
	a2 = cV
	goto z
w:
	aV = 2
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = aV
	m.StepsLeft = b - 1
	Fn14993(m, d)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	k = aV
	goto d
x:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cM + cN
	m.StepsLeft = b - 1
	V = Fn14984(m, d, o)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = V
	if V != 0 {
		k = V
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aY = cP
	goto y
A:
	l = a3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a4 != 70)|base.B2i32(uint32(h) <= uint32(l+25)) == 0 {
		goto an
	}
	if base.B2i32(a4 != 47)|base.B2i32(uint32(h) <= uint32(l+2)) != 0 {
		goto l
	}
	F = l + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[df].(func(*base.Module, int32))(m, c+4)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bv != 0 {
		e = bv
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == F {
		goto f
	}
	G = ah - F
	if base.B2i32(21 < uint32(G))|base.B2i32(uint32(h) <= uint32(ah)) != 0 {
		goto f
	}
	bw = 7
	i = 22182208
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bx != 0 {
		goto ap
	}
	an = i
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(an)))
	if bI != 0 {
		bw = bI
		i = an
		goto ao
	}
f:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	m.T0[ds].(func(*base.Module, int32))(m, c+4)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bK) < uint32(h) {
		l = bK
		goto am
	}
	goto B
l:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, c+4)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bJ != 0 {
		e = bJ
		goto b
	}
	goto f
an:
	a5 = 8395341
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a6 == 0 {
		goto ar
	}
	Y = l + 1
	D = a5
	Z = 12
	aa = a6
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(Z == a7)|(base.B2i32(aa != a8)|base.B2i32(a8 == a7)) != 0 {
		bb = D
		bc = aa
		goto at
	}
	ab = 1
	a9 = D + ab
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ba != 0 {
		Y = Y + ab
		D = a9
		Z = Z - ab
		aa = ba
		goto as
	}
	bb = a9
	bc = 0
at:
	bd = bb
	be = bc
au:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be-cY != 0 {
		goto l
	}
	bf = c + 4
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, bf)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	m.T0[c1].(func(*base.Module, int32))(m, bf)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(h) <= uint32(s) {
		ag = s
		goto m
	}
	t = s
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(c3 != 107)|base.B2i32(uint32(h) <= uint32(t+5)) == 0 {
		goto aw
	}
ax:
	bq = c + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[c5].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if br != 0 {
		e = br
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	m.T0[c7].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bs) < uint32(h) {
		t = bs
		goto av
	}
	ag = s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	goto f
ar:
	bd = a5
	be = 0
	goto au
ay:
	bt = c + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	m.T0[c9].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	m.T0[db].(func(*base.Module, int32, int32))(m, bt, c+292)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if de == 3 {
		goto az
	}
	bu = s
aA:
	ag = bu
	goto m
aw:
	bg = 8571903
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh == 0 {
		goto aB
	}
	ac = t + 1
	E = bg
	ad = 4
	ae = bh
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(ad == bi)|(base.B2i32(ae != bj)|base.B2i32(bj == bi)) != 0 {
		bm = E
		bn = ae
		goto aD
	}
	af = 1
	bk = E + af
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bl != 0 {
		ac = ac + af
		E = bk
		ad = ad - af
		ae = bl
		goto aC
	}
	bm = bk
	bn = 0
aD:
	bo = bm
	bp = bn
aE:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bp-c4 == 0 {
		goto ay
	}
	goto ax
aB:
	bo = bg
	bp = 0
	goto aE
az:
	bu = dd
	goto aA
ap:
	if bw != G {
		goto n
	}
	ai = 0
	if G == ai {
		am = ai
		goto o
	}
	aj = F
	ak = bx
	by = G
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bz == bA {
		goto aG
	}
	am = bz - bA
o:
	if am != 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bC == 11 {
		goto aH
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bD == 3 {
		goto aI
	}
	bE = 132
aJ:
	if bD == 6 {
		goto aK
	}
	bF = bE
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = l1 + bF
	if uint32(bC-9) <= 1 {
		goto aM
	}
	bH = 0
	dn = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	do = m.T0[dn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+4, i, c+292, bH, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	u = do
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	if u == 0 {
		goto f
	}
	e = u
	goto b
n:
	an = i + 40
	goto aq
aG:
	al = 1
	bB = by - al
	if bB != 0 {
		aj = aj + al
		ak = ak + al
		by = bB
		goto aF
	}
	am = ai
	goto o
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32, int32))(m, l1, c+4)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = dj
	goto p
aI:
	bE = 164
	goto aJ
aK:
	bF = 464
	goto aL
aM:
	bG = 0
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+4, i, c+292, bG, bG)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	u = dl
	goto p
C:
	ap = p
	goto D
E:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	n = 0
	q = p
	r = N
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = dA + n<<1
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(aq)
	bP = n << 2
	ar = *(*int32)(unsafe.Add(a, uint32(dB+bP)))
	bQ = bP + dz
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 8661297
	if base.B2i32(ar == aq)|base.B2i32(ao <= aq) != 0 {
		w = q
		x = r
		goto j
	}
	as = bM
	at = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(au == 0)|base.B2i32(au != bR) != 0 {
		ay = au
		az = bR
		goto q
	}
	bS = 1
	av = ar + bS
	aw = v + bS
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if H == 0 {
		ay = H
		az = ax
		goto q
	}
	bT = 1
	if H == ax {
		av = av + bT
		aw = aw + bT
		goto aP
	}
	ay = H
	az = ax
q:
	if ay-az == 0 {
		goto aQ
	}
	bZ = at + 1
	if ao != bZ {
		as = as + 4
		at = bZ
		goto aO
	}
	w = q
	x = r
j:
	b0 = n + 1
	if b0 != bN {
		n = b0
		q = w
		r = x
		goto aN
	}
	b1 = w
	b2 = x
	goto F
aQ:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = v
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(at)
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(aA == 0)|base.B2i32(aA != bU) != 0 {
		aE = aA
		aF = bU
		goto r
	}
	aB = 8661298
	aC = v + 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if I == 0 {
		aE = I
		aF = aD
		goto r
	}
	bV = 1
	if I == aD {
		aB = aB + bV
		aC = aC + bV
		goto aR
	}
	aE = I
	aF = aD
r:
	if aE-aF == 0 {
		w = q
		x = r
		goto j
	}
	bW = n + 1
	if bW < r {
		goto aS
	}
	bX = bW
aT:
	if n < q {
		goto aU
	}
	bY = q
aV:
	w = bY
	x = bX
	goto j
aS:
	bX = r
	goto aT
aU:
	bY = n
	goto aV
G:
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, c+96)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32))(m, c+196)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, c+148)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, c+244)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto N
O:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn14910(m, dI, dJ)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	goto P
Q:
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, c+4)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto R
S:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+496))
	m.StepsLeft = b - 1
	Fn14910(m, C, dM)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+496)) = 0
	g = e
	goto c
T:
	g = 6
	goto c
U:
	ca = 533
	goto V
W:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aH == 0 {
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cb == 0 {
		goto e
	}
	y = aG
	z = aH
	cc = cb
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = cc & 255
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cd == aI {
		goto aX
	}
	cf = cd - 32
	cg = 0
	if base.B2i32(cf == cg)|base.B2i32(cf == 13) == cg {
		goto aY
	}
	aJ = y
	J = z + 1
s:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ch != 0 {
		y = aJ
		z = J
		cc = ch
		goto aW
	}
	goto e
aX:
	ce = 1
	aJ = y + ce
	J = z + ce
	goto s
aY:
	switch aI - 32 {
	case 0, 13:
		goto aZ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto e
	default:
	}
	if aI != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = z
	goto e
aZ:
	aJ = y + 1
	J = z
	goto s
X:
	K = 0
	goto i
Y:
	K = 0
	goto i
aa:
	K = cl
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = co | 2
	goto ae
af:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ec | 32
	goto ag
ah:
	g = 0
	goto c
g:
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if cs == 0 {
		g = cr
		goto c
	}
	ct = 0
	m.StepsLeft = b - 1
	el = Fn14967(m, cs, ct, c+4, ct)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	g = el
	goto c
ak:
	ek = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ek)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1818326065
	L = A + 12
	goto g
ai:
	ej = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ej)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1094992451
	L = A + 8
	goto g
al:
	ei = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1094992453
	L = A + 4
	goto g
aj:
	eh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1094995778
	L = A
	goto g
}
func Fn16506(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c8, f, bb, c9, U, q, da, db, V, dc, bc, bd, ax, ay, be int32
	var bf, dd, de, bg, W, bh, X, bi, df, az, bj, dg, aA, bk, dh, bl int32
	var bm, bn, F, G, H, I, J, di, s, dj, dk, dl, e, l, aB, K int32
	var dm, dn, do, bo, dp, bp, dq, bq, br, Y, dr, ds, t, bs, bt, dt int32
	var aC, aD, du, dv, dw, u, dx, Z, dy, dz, dA, dB, bu, dC, aa, dD int32
	var dE, dF, dG, bv, dH, ab, dI, dJ, dK, dL, bw, dM, ac, dN, dO, dP int32
	var dQ, bx, aE, dR, j, g, r, dS, by, bz, aF, dT, bA, dU, ad, i int32
	var bB, L, N, bC, aG, dV, bD, bE, aH, bF, bG, aI, dW, bH, bI, aJ int32
	var bJ, bK, ae, af, dX, dY, dZ, d, bL, d0, d1, h, d2, c, d3, d4 int32
	var d5, d6, ag, ah, ai, bM, aj, ak, al, am, bN, an, d7, aK, bO, bP int32
	var bQ, bR, d8, aL, bS, bT, bU, bV, d9, ea, eb, ec, ed, ee, aM, aN int32
	var ef, bW, bX, eg, bY, bZ, aO, eh, ao, b0, b1, aP, ei, ap, b2, b3 int32
	var aQ, b4, b5, aR, b6, b7, ej, aq, ek, ar, el, v, b8, b9, ca, cb int32
	var cc, cd, ce, cf, em, O, P, cg, ch, w, aS, x, Q, ci, en, cj int32
	var eo, ep, eq, ck, cl, y, er, cm, o, es, et, eu, ev, ew, ex, cn int32
	var co, p, cp, cq, z, ey, aT, A, R, cr, ez, cs, eA, eB, eC, ct int32
	var cu, B, S, eD, aU, C, cv, aV, cw, cx, cy, cz, as, D, eE, eF int32
	var eG, eH, T, aW, cA, cB, cC, cD, cE, cF, aX, eI, at, cG, cH, aY int32
	var eJ, au, cI, cJ, aZ, cK, cL, a0, cM, eK, eL, cN, E, a1, cO, eM int32
	var eN, eO, eP, eQ, eR, k int32
	var eS, eT, av, eU, eV, cP, cQ, cR, cS, a2, a3, a4, cT, a5, cU, eW float64
	var cV, eX, eY, cW, aw, cX, eZ, cY, e0, cZ, e1, c0, e2, e3, e4, e5 float64
	var e6, c1, e7, c2, e8, e9, fa, fb, fc, a6, fd, a7, fe, c3, ff, c4 float64
	var fg, fh, fi, fj, fk, a8, fl, a9 float64
	var fm, c5, c6, ba, c7 int64
	_ = dY
	n = 0
	c8 = m.G0
	f = c8 - 112
	m.G0 = f
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bb&-2 != 2 {
		goto v
	}
	U = l0 + 48
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if da == 8 {
		goto w
	}
	az = q
x:
	bj = 1
	if az == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	F = bj
	G = U
	H = 3
	I = n
	J = dg + 16
f:
	m.StepsLeft = b - 1
	Fn691(m, H, F, J, I, G)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	k = f
b:
	m.G0 = k + 112
	m.StepsLeft = b
	return
m:
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+24))
	if dk == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8473670, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	k = f
	goto b
n:
	s = 0
	goto m
v:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 == 0 {
		F = 0
		G = n
		H = 1
		I = n
		J = n
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	aA = l0 - -64
	bk = 9
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dh != 7 {
		goto A
	}
	if bb == 2 {
		goto n
	}
	bl = l0 + 80
	bm = 7
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bn == bm {
		s = bl
		goto m
	}
	if bn == 1 {
		goto n
	}
	F = 3
	G = bl
	H = bk
	I = bm
	J = n
	goto f
w:
	if q == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if V == q {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if dc&1 != 0 {
		goto B
	}
	bg = V
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = base.B2i32(W == q)
	if W == q {
		X = bh
		goto i
	}
	if W != 0 {
		bg = W
		goto C
	}
	X = bh
i:
	bi = X
D:
	if bi != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, _consts[33]))
	az = df
	goto x
B:
	bc = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bc == 0 {
		goto E
	}
	bd = bc + 1
	ax = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = bd - 1
	be = 0
	bf = base.B2i32(ay != be)
	if ay == be {
		X = bf
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)+288))
	de = *(*int32)(unsafe.Add(a, uint32(dd+ax)))
	if de != q {
		bd = ay
		ax = ax + 4
		goto F
	}
	X = bf
	goto i
E:
	bi = 0
	goto D
y:
	F = bj
	G = U
	H = 9
	I = 18
	J = n
	goto f
A:
	F = 2
	G = aA
	H = bk
	I = 6
	J = n
	goto f
G:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8406231, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	k = f
	goto b
H:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8406280, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	k = f
	goto b
I:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8406190, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	k = f
	goto b
J:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8406210, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	k = f
	goto b
z:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	e = *(*int32)(unsafe.Add(a, uint32(dl-40)))
	l = 0
	aB = f + 32
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 6 {
		goto L
	}
	u = f + 108
	if s != 0 {
		goto M
	}
	aE = 0
N:
	dR = m.G0
	j = dR - 80
	m.G0 = j
	if aE == 0 {
		goto O
	}
	g = aE
P:
	r = f + 32
	m.StepsLeft = b - 1
	dS = Fn16283(m, g, r, j+16)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		goto Q
	}
R:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	E = f
	a1 = cN
o:
	m.G0 = j + 80
	if a1 == 0 {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if cO == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn16374(m, l1, cO)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	k = E
	goto b
L:
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if dm&4 != 0 {
		goto U
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bq = bp + (dq|l)<<2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == -1 {
		goto j
	}
	Y = br + bp
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if l == dr {
		goto W
	}
X:
	bq = Y + 12
	goto V
p:
	l = l + 1
	aB = aB + 8
	goto K
Y:
	if t == 0 {
		goto p
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bs == 10 {
		goto Z
	}
	aC = t
	aD = bs
aa:
	if uint32((aD-4)&255) <= 2 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	m.StepsLeft = b - 1
	Fn697(m, 2, 8635139, f+16)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	k = f
	goto b
k:
	goto Y
j:
	t = 0
	goto k
U:
	dn = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if uint32(dn) <= uint32(l) {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bo = do + l<<4
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if dp != 0 {
		t = bo
		goto k
	}
	goto j
W:
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ds == 0 {
		t = Y
		goto k
	}
	goto X
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	aC = bt + 8
	aD = dt
	goto aa
ab:
	if aD == 5 {
		goto ac
	}
	m.StepsLeft = b - 1
	eT = Fn4724(m, aC)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	av = eT
ad:
	*(*float64)(unsafe.Add(a, uint32(aB))) = av
	if base.F64_lt(av, float64(-2.147483648e+09))|base.F64_gt(av, float64(2.147483647e+09)) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 9223372034707292160
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = b - 1
	Fn698(m, 2, 8800142, f)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	k = f
	goto b
ac:
	eS = *(*float64)(unsafe.Add(a, uint32(aC)))
	av = eS
	goto ad
M:
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Z = Fn4554(m, dx, 8414331, 1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto J
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if dy == 4 {
		goto ae
	}
	m.StepsLeft = b - 1
	dA = Fn4713(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bu = dA
af:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = bu
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	aa = Fn4554(m, dC, 8409917, 1)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto I
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if dD == 4 {
		goto ag
	}
	m.StepsLeft = b - 1
	dF = Fn4713(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bv = dF
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = bv
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ab = Fn4554(m, dH, 8638447, 5)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto H
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if dI == 4 {
		goto ai
	}
	m.StepsLeft = b - 1
	dK = Fn4713(m, ab, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bw = dK
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = bw
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ac = Fn4554(m, dM, 8454145, 6)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto G
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if dN == 4 {
		goto ak
	}
	m.StepsLeft = b - 1
	dP = Fn4713(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bx = dP
al:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = bx
	aE = f + 92
	goto N
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	bu = dz
	goto af
ag:
	dE = *(*int32)(unsafe.Add(a, uint32(aa)))
	bv = dE
	goto ah
ai:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	bw = dJ
	goto aj
ak:
	dO = *(*int32)(unsafe.Add(a, uint32(ac)))
	bx = dO
	goto al
O:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	fm = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fm
	g = j
	goto P
Q:
	by = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	aF = Fn15761(m, by, bz)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF == 0 {
		E = f
		a1 = n
		goto o
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34]))) = bA
	dU = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[35]))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	i = 0
	bB = 1
	L = by - bB
	N = bz - bB
	bC = 2130706432
	if base.B2i32(i != L)|base.B2i32(i != N) == i {
		goto am
	}
	if N < i {
		goto an
	}
	aG = N
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bD = dV - 1
	if aG < bD {
		goto ap
	}
	bE = bD
aq:
	if i < N {
		goto ar
	}
	aH = N
as:
	bF = 0
	if bF < aH {
		goto at
	}
	bG = bF
au:
	if L < i {
		goto av
	}
	aI = L
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bH = dW - 1
	if aI < bH {
		goto ax
	}
	bI = bH
ay:
	if i < L {
		goto az
	}
	aJ = L
aA:
	bJ = 0
	if bJ < aJ {
		goto aB
	}
	bK = bJ
aC:
	ae = bG
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE < ae {
		goto q
	}
	af = bK
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af <= bI {
		goto aF
	}
	ae = ae + 1
	goto aD
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if dX == 0 {
		goto aH
	}
aI:
	d = j + 32
	bL = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c5
	c6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d))) = c6
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c5
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_s(bL - d1)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_s(bL - d0)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c6
	eU = *(*float64)(unsafe.Add(a, uint32(d)+32))
	eV = *(*float64)(unsafe.Add(a, uint32(d)+40))
	cP = *(*float64)(unsafe.Add(a, uint32(r)+32))
	cQ = *(*float64)(unsafe.Add(a, uint32(r)+40))
	cR = *(*float64)(unsafe.Add(a, uint32(r)))
	cS = *(*float64)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*float64)(unsafe.Add(a, uint32(d)))
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+16))
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cT = *(*float64)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	cU = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_add(base.F64_mul(a4, cT), base.F64_mul(a5, cU))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_add(base.F64_mul(a2, cT), base.F64_mul(a3, cU))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(base.F64_mul(cR, a4), base.F64_mul(cS, a5))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_mul(cR, a2), base.F64_mul(cS, a3))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(eV, base.F64_add(base.F64_mul(a4, cP), base.F64_mul(a5, cQ)))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(eU, base.F64_add(base.F64_mul(a2, cP), base.F64_mul(a3, cQ)))
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	d2 = m.G0
	c = d2 - 128
	m.G0 = c
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d6
	ag = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ai < ah {
		goto aJ
	}
	bM = ai
aK:
	if ag < ah {
		goto aL
	}
	aj = bM
aM:
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if am < al {
		goto aN
	}
	bN = am
aO:
	if ak < al {
		goto aP
	}
	an = bN
aQ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = al + d7 - 1
	if am < aK {
		goto aR
	}
	bO = am
aS:
	if ak < aK {
		goto aT
	}
	bP = bO
aU:
	bQ = 1
	bR = bP - an + bQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bR
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = ah + d8 - bQ
	if ai < aL {
		goto aV
	}
	bS = ai
aW:
	if ag < aL {
		goto aX
	}
	bT = bS
aY:
	bU = bT - aj + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	bV = 0
	if base.B2i32(bV < aj)|base.B2i32(bV < an) != 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU < d9 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ea <= bR {
		b7 = 1
		goto aZ
	}
r:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c+124))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c+120))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c+116))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ee
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = 1
	bX = aM + ef - bW
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = aN + eg - bW
	bZ = 0
	if bZ < bY {
		goto a0
	}
	aO = bZ
a1:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = eh - 1
	if aO < ao {
		goto a2
	}
	b0 = ao
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = b0
	b1 = 0
	if b1 < bX {
		goto a4
	}
	aP = b1
a5:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = ei - 1
	if aP < ap {
		goto a6
	}
	b2 = ap
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = b2
	b3 = 0
	if b3 < aN {
		goto a8
	}
	aQ = b3
a9:
	if aQ < ao {
		goto ba
	}
	b4 = ao
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = b4
	b5 = 0
	if b5 < aM {
		goto bc
	}
	aR = b5
bd:
	if aR < ap {
		goto be
	}
	b6 = ap
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = b6
	b7 = 0
aZ:
	m.StepsLeft = b - 1
	ej = Fn16283(m, g, d, c+16)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eW = *(*float64)(unsafe.Add(a, uint32(d)))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	eX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eY = *(*float64)(unsafe.Add(a, uint32(d)+16))
	cW = base.F64_sub(base.F64_mul(eW, cV), base.F64_mul(eX, eY))
	ba = base.I64_reinterpret_f64(cW) & 9223372036854775807
	c7 = 9218868437227405312
	if base.B2i32(ba == 0)|base.B2i32(ba == c7)|base.B2i32(uint64(c7) < uint64(ba)) != 0 {
		goto bg
	}
	v = c - -64
	aw = base.F64_div(float64(1), cW)
	cX = base.F64_mul(cV, aw)
	*(*float64)(unsafe.Add(a, uint32(v))) = cX
	eZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cY = base.F64_mul(aw, base.F64_neg(eZ))
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = cY
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+16))
	cZ = base.F64_mul(aw, base.F64_neg(e0))
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = cZ
	e1 = *(*float64)(unsafe.Add(a, uint32(d)))
	c0 = base.F64_mul(aw, e1)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = c0
	e2 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	e3 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = base.F64_sub(base.F64_mul(cX, base.F64_neg(e2)), base.F64_mul(cZ, e3))
	e4 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	e5 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = base.F64_sub(base.F64_mul(cY, base.F64_neg(e4)), base.F64_mul(c0, e5))
	b8 = 1
bh:
	if b8 == 0 {
		goto s
	}
	b9 = 31
	ca = aq >> (uint(b9) % 32)
	cb = ek + (aq ^ ca - ca)
	cc = ar >> (uint(b9) % 32)
	cd = ar ^ cc - cc + el
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2130706432
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	if em != 0 {
		goto bi
	}
	cm = h + 6200
	o = aq
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb < o {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(base.F64_convert_i32_s(o), float64(0.5))
	if o < 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if es <= o {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	if et != 0 {
		goto bk
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+o<<2)))
	cn = ex
	co = 0
bl:
	p = ar
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd < p {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(base.F64_convert_i32_s(p), float64(0.5))
	cp = c + 32
	cq = c + 48
	z = c - -64
	fe = *(*float64)(unsafe.Add(a, uint32(z)+32))
	c3 = *(*float64)(unsafe.Add(a, uint32(cq)))
	ff = *(*float64)(unsafe.Add(a, uint32(z)))
	c4 = *(*float64)(unsafe.Add(a, uint32(cq)+8))
	fg = *(*float64)(unsafe.Add(a, uint32(z)+16))
	*(*float64)(unsafe.Add(a, uint32(cp))) = base.F64_add(fe, base.F64_add(base.F64_mul(c3, ff), base.F64_mul(c4, fg)))
	fh = *(*float64)(unsafe.Add(a, uint32(z)+40))
	fi = *(*float64)(unsafe.Add(a, uint32(z)+8))
	fj = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(cp)+8)) = base.F64_add(fh, base.F64_add(base.F64_mul(c3, fi), base.F64_mul(c4, fj)))
	if p < 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ey <= p {
		goto c
	}
	aT = c + 4
	fk = *(*float64)(unsafe.Add(a, uint32(c)+32))
	a8 = base.F64_add(fk, base.F64_convert_i32_s(cf))
	fl = *(*float64)(unsafe.Add(a, uint32(c)+40))
	a9 = base.F64_add(fl, base.F64_convert_i32_s(ce))
	A = 0
	R = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.F64_ge(a8, base.F64_add(base.F64_convert_i32_s(cr), float64(-2))) == A {
		B = A
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.F64_le(a8, base.F64_add(base.F64_convert_i32_s(cr+ez-1), float64(2))) == 0 {
		B = A
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.F64_ge(a9, base.F64_add(base.F64_convert_i32_s(cs), float64(-2))) == 0 {
		B = A
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if base.F64_le(a9, base.F64_add(base.F64_convert_i32_s(cs+eA-1), float64(2))) == 0 {
		B = A
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aT)))
	eC = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	m.StepsLeft = b - 1
	ct = Fn16282(m, eB, a8, a9, eC, R)
	a = m.M
	b = m.StepsLeft
	cu = 2130706432
	if ct&cu == cu {
		B = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	B = 1
d:
	if B == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	eD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	if eD != 0 {
		goto bn
	}
	aU = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aU < C {
		goto bo
	}
	cv = aU
bp:
	aV = 255
	cw = S & aV
	cx = int32(uint32(S) >> 24)
	cy = int32(uint32(S)>>8) & aV
	cz = int32(uint32(S)>>16) & aV
	as = aU
	D = cm
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != cv {
		goto br
	}
	if C == 256 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C + 1
	T = C << 2
	*(*int32)(unsafe.Add(a, uint32(h+1040+T))) = cy
	*(*int32)(unsafe.Add(a, uint32(T+(h+16)))) = cz
	*(*int32)(unsafe.Add(a, uint32(T+(h+2064)))) = cw
	*(*int32)(unsafe.Add(a, uint32(T+cm))) = cx
	*(*int32)(unsafe.Add(a, uint32(T+(h+3088)))) = 0
	aW = C
bs:
	if aW < 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(p+cn))) = uint8(aW)
g:
	p = p + 1
	goto bm
q:
	goto aG
am:
	m.StepsLeft = b - 1
	Fn15774(m, ad, i, i, bC)
	a = m.M
	b = m.StepsLeft
	goto q
an:
	aG = i
	goto ao
ap:
	bE = aG
	goto aq
ar:
	aH = i
	goto as
at:
	bG = aH
	goto au
av:
	aI = i
	goto aw
ax:
	bI = aI
	goto ay
az:
	aJ = i
	goto aA
aB:
	bK = aJ
	goto aC
aF:
	m.StepsLeft = b - 1
	Fn15774(m, ad, af, ae, bC)
	a = m.M
	b = m.StepsLeft
	af = af + 1
	goto aE
aH:
	m.StepsLeft = b - 1
	dY = Fn15807(m, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aI
aJ:
	bM = ah
	goto aK
aL:
	aj = ag
	goto aM
aN:
	bN = al
	goto aO
aP:
	an = ak
	goto aQ
aR:
	bO = aK
	goto aS
aT:
	bP = ak
	goto aU
aV:
	bS = aL
	goto aW
aX:
	bT = ag
	goto aY
a0:
	aO = bY
	goto a1
a2:
	b0 = aO
	goto a3
a4:
	aP = bX
	goto a5
a6:
	b2 = aP
	goto a7
a8:
	aQ = aN
	goto a9
ba:
	b4 = aQ
	goto bb
bc:
	aR = aM
	goto bd
be:
	b6 = aR
	goto bf
u:
	if b7 == 0 {
		goto bt
	}
bu:
	m.G0 = c + 128
	if cA != 0 {
		E = f
		a1 = bA
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn15762(m, eK)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto R
s:
	cA = 0
	goto u
bg:
	b8 = 0
	goto bh
t:
	cA = 1
	goto u
bi:
	O = aq
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb < O {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(base.F64_convert_i32_s(O), float64(0.5))
	P = ar
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(P <= cd) {
		O = O + 1
		goto bv
	}
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(base.F64_convert_i32_s(P), float64(0.5))
	cg = c + 32
	ch = c + 48
	w = c - -64
	e6 = *(*float64)(unsafe.Add(a, uint32(w)+32))
	c1 = *(*float64)(unsafe.Add(a, uint32(ch)))
	e7 = *(*float64)(unsafe.Add(a, uint32(w)))
	c2 = *(*float64)(unsafe.Add(a, uint32(ch)+8))
	e8 = *(*float64)(unsafe.Add(a, uint32(w)+16))
	*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_add(e6, base.F64_add(base.F64_mul(c1, e7), base.F64_mul(c2, e8)))
	e9 = *(*float64)(unsafe.Add(a, uint32(w)+40))
	fa = *(*float64)(unsafe.Add(a, uint32(w)+8))
	fb = *(*float64)(unsafe.Add(a, uint32(w)+24))
	*(*float64)(unsafe.Add(a, uint32(cg)+8)) = base.F64_add(e9, base.F64_add(base.F64_mul(c1, fa), base.F64_mul(c2, fb)))
	aS = c + 4
	fc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	a6 = base.F64_add(fc, base.F64_convert_i32_s(cf))
	fd = *(*float64)(unsafe.Add(a, uint32(c)+40))
	a7 = base.F64_add(fd, base.F64_convert_i32_s(ce))
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.F64_ge(a6, base.F64_add(base.F64_convert_i32_s(ci), float64(-2))) == x {
		y = x
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if base.F64_le(a6, base.F64_add(base.F64_convert_i32_s(ci+en-1), float64(2))) == 0 {
		y = x
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if base.F64_ge(a7, base.F64_add(base.F64_convert_i32_s(cj), float64(-2))) == 0 {
		y = x
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if base.F64_le(a7, base.F64_add(base.F64_convert_i32_s(cj+eo-1), float64(2))) == 0 {
		y = x
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	eq = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	m.StepsLeft = b - 1
	ck = Fn16282(m, ep, a6, a7, eq, Q)
	a = m.M
	b = m.StepsLeft
	cl = 2130706432
	if ck&cl == cl {
		y = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	y = 1
e:
	if y != 0 {
		goto bx
	}
by:
	P = P + 1
	goto bw
bx:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15774(m, h, P, O, er)
	a = m.M
	b = m.StepsLeft
	goto by
c:
	o = o + 1
	goto bj
bk:
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+o<<2)))
	cn = 0
	co = ev
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(co+p<<2))) = S
	goto g
bo:
	cv = C
	goto bp
br:
	eE = *(*int32)(unsafe.Add(a, uint32(D-6184)))
	if eE != cz {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D-5160)))
	if eF != cy {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D-4136)))
	if eG != cw {
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if eH == cx {
		aW = as
		goto bs
	}
l:
	as = as + 1
	D = D + 4
	goto bq
bt:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cF = 0
	if cF < cE {
		goto bz
	}
	aX = cF
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = eI - 1
	if aX < at {
		goto bB
	}
	cG = at
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = cG
	cH = 0
	if cH < cD {
		goto bD
	}
	aY = cH
bE:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = eJ - 1
	if aY < au {
		goto bF
	}
	cI = au
bG:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = cI
	cJ = 0
	if cJ < cC {
		goto bH
	}
	aZ = cJ
bI:
	if aZ < at {
		goto bJ
	}
	cK = at
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = cK
	cL = 0
	if cL < cB {
		goto bL
	}
	a0 = cL
bM:
	if a0 < au {
		goto bN
	}
	cM = au
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = cM
	goto bu
bz:
	aX = cE
	goto bA
bB:
	cG = aX
	goto bC
bD:
	aY = cD
	goto bE
bF:
	cI = aY
	goto bG
bH:
	aZ = cC
	goto bI
bJ:
	cK = aZ
	goto bK
bL:
	a0 = cB
	goto bM
bN:
	cM = a0
	goto bO
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	k = E
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	k = E
	goto b
}
func Fn16624(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c7 = Fn16530(m, i+12, Q)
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
	Fn16531(m, cD)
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
	cI = Fn16523(m, l0, w)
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
	cR = Fn16530(m, i+12, ao)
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
	cU = Fn16523(m, l0, bp)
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
	Fn16531(m, bN)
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
	dc = Fn16523(m, l0, V)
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
	dm = Fn16523(m, l0, c)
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
func Fn17169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn18101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, X, a4, h, a5, Y, a6, Z, a7, l, a8, aa, a9, ab, ac, ba int32
	var bb, bc, ad, bd, be, bf, K, bg, c, bh, ae, bi, bj, bk, bl, af int32
	var bm, d, bn, ag, e, bo, bp, ah, ai, p, bq, br, bs, bt, bu, bv int32
	var bw, C, x, bx, L, by, q, bz, bA, aj, r, bB, bC, s, bD, bE int32
	var bF, bG, bH, bI, D, bJ, j, ak, bK, bL, bM, bN, al, am, an, ao int32
	var ap, bO, y, n, aq, N, bP, bQ, bR, bS, bT, bU, bV, bW, ar, as int32
	var bX, f, bY, g, bZ, b0, at, au, t, b1, b2, b3, b4, b5, b6, b7 int32
	var E, z, b8, O, b9, u, ca, cb, av, v, cc, cd, w, ce, cf, cg int32
	var ch, ci, cj, F, ck, k, aw, cl, cm, cn, co, ax, ay, az, aA, aB int32
	var cp, A, G, cq, cr, cs, ct, cu, aC, cv, aD, aE, cw, cx, cy, cz int32
	var aF, cA, aG, aH, cB, aI, aJ, aK, aL, cC, cD, aM, P, aN, aO, cE int32
	var cF, cG, Q, cH, cI, aP, aQ, cJ, cK, cL, H, aR, aS, cM, cN, cO int32
	var cP, cQ, cR, aT, cS, aU, cT, B, aV, R, I, cU, S, T, cV, U int32
	var aW, i, aX, aY, aZ, o, V, a0, cW, a1, cX, W, cY, cZ, a2, a3 int32
	var c0, c1, c2, c3, c4, c5 int32
	_, _, _, _, _, _, _, _, _, _, _ = bb, be, bQ, bT, bV, cr, ct, cF, cH, cN, c3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch J - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if J < 3 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aV == 0 {
		goto o
	}
	R = l0 + 400
	I = aV - 1
	cU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if S < 0 {
		goto B
	}
	T = S >> 5
C:
	if uint32(T) <= uint32(I) {
		o = 65535
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if S&2 != 0 {
		goto D
	}
	U = cV
E:
	aW = U + I<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if i&63488 != 55296 {
		o = i
		goto b
	}
	if i&1024 == 0 {
		goto F
	}
	if I <= 0 {
		o = i
		goto b
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aW-2))))
	if aZ&64512 != 55296 {
		o = i
		goto b
	}
	o = i + aZ<<10 - 56613888
b:
	V = o
G:
	if uint32(V) < 65536 {
		goto H
	}
	a0 = -2
I:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = a0 + cW
	m.StepsLeft = b
	return V
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 1
	goto h
c:
	m.StepsLeft = b
	return B
A:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if cP == cQ {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	aT = Fn17979(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if uint32(aT) < 65536 {
		goto J
	}
	aU = -2
K:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aU + cT
	B = aT
	goto c
z:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	m.StepsLeft = b - 1
	h = m.T0[a4].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h < 0 {
		goto L
	}
	if uint32(h) < 768 {
		B = h
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>5))+uint32(_consts[42]))))
	if Y == 0 {
		B = h
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[43])))
	if int32(uint32(a6)>>(uint(h)%32))&1 == 0 {
		B = h
		goto c
	}
	if h&2096897 != 3841 {
		goto M
	}
	ab = -1
N:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 <= ab {
		goto O
	}
P:
	K = 0
	bg = m.G0
	c = bg + -64
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh <= K {
		goto Q
	}
	aP = K
R:
	m.G0 = c - -64
	if aP != 0 {
		goto h
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = 2
	m.StepsLeft = b
	return -1
i:
	if h&2147482624 != 56320 {
		aR = l
		goto q
	}
	if l < 0 {
		goto S
	}
	H = l
T:
	if H&-1024 != 55296 {
		aR = H
		goto q
	}
	m.StepsLeft = b
	return h + H<<10 - 56613888
M:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	m.StepsLeft = b - 1
	l = m.T0[a7].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l < 192 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>5))+uint32(_consts[44]))))
	if aa == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[45])))
	if int32(uint32(a9)>>(uint(l)%32))&1 == 0 {
		goto i
	}
	ab = l
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto P
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ae, 1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = bj
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	af = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	d = Fn17979(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if d < 0 {
		goto r
	}
	ag = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(d) < uint32(bo) {
		N = ag
		goto s
	}
	if uint32(d) <= 65535 {
		goto V
	}
W:
	if d&-1024 != 55296 {
		goto X
	}
	L = 1
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(L) < uint32(by) {
		j = L
		goto f
	}
	q = L
Y:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(bz) <= uint32(q) {
		y = 0
		goto d
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(bA) <= uint32(q) {
		j = q
		goto f
	}
	aj = q & 6
	if 3 <= uint32(aj) {
		goto Z
	}
	n = int32(uint32(aj) >> 1)
t:
	aq = n & 255
	if aq != 0 {
		goto aa
	}
	N = n
s:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(bP) <= 31 {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	bT = Fn17978(m, bS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
r:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aM < 0 {
		goto ac
	}
	P = aM >> 5
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = cC - P
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, aO, P, aN)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 2
	Q = aN
u:
	m.StepsLeft = b - 1
	cH = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aP = Q
	goto R
v:
	aL = int32(uint32(aK) >> 8)
	if aL != 0 {
		af = aL
		goto U
	}
	goto r
aa:
	m.StepsLeft = b - 1
	bV = Fn17203(m, c, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ar = af & 255
	if uint32(ar) < uint32(aq) {
		goto ae
	}
	as = 0
af:
	if as == 0 {
		goto ag
	}
	if uint32(n) < 256 {
		goto j
	}
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	f = Fn17979(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if f < 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if uint32(f) < uint32(bZ) {
		goto x
	}
	if uint32(f) <= 65535 {
		goto ah
	}
ai:
	if f&-1024 != 55296 {
		goto aj
	}
	O = 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(O) < uint32(b9) {
		k = O
		goto g
	}
	u = O
ak:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	if uint32(ca) <= uint32(u) {
		A = 0
		goto e
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(cb) <= uint32(u) {
		k = u
		goto g
	}
	av = u & 6
	if 3 <= uint32(av) {
		goto al
	}
	G = int32(uint32(av) >> 1)
y:
	if G != 0 {
		goto am
	}
x:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	cr = Fn17978(m, cq)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
j:
	aC = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aD < aC {
		goto an
	}
	aE = aD >> 5
ao:
	m.StepsLeft = b - 1
	Fn17234(m, c, aE)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn17733(m, cx, c, l0+400, l1)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cz {
		Q = aC
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 4
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aF
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aG < 0 {
		goto ap
	}
	aH = aG >> 5
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aF - aH
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if aI < 0 {
		goto ar
	}
	aJ = aI >> 5
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aJ
	Q = 1
	goto u
V:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bp+int32(uint32(d)>>8)))))
	ai = 0
	if base.B2i32(ah == ai)|base.B2i32(int32(1)<<(uint(int32(uint32(d)>>5)&7)%32)&ah == ai) != 0 {
		N = ag
		goto s
	}
	goto W
d:
	n = y
	goto t
f:
	ak = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(j) <= uint32(bK) {
		y = ak
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if j == bL|1 {
		y = ak
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(j) < uint32(al) {
		goto at
	}
	am = bN + (j - al)
au:
	an = bM + am&65534
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ap = int32(uint32(ao) >> 8)
	if ao&128 == 0 {
		y = ap
		goto d
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(an-1))))
	y = bO<<8 | ap
	goto d
X:
	p = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(d) <= 65535 {
		goto av
	}
	if uint32(d) <= 1114111 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bw - 1
k:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bq+C<<1))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(x) < uint32(bx) {
		j = x
		goto f
	}
	if uint32(x) < 64512 {
		q = x
		goto Y
	}
	n = int32(uint32(x)>>1) & 255 * 257
	goto t
av:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br+int32(uint32(d)>>5)&134217726))))
	C = bs + d&63
	goto k
aw:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if !(bt <= d) {
		m.StepsLeft = b - 1
		bv = Fn17626(m, p, d)
		a = m.M
		b = m.StepsLeft
		C = bv
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bu - 2
	goto k
Z:
	r = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	s = d + int32(uint32(q)>>3) - bC
	if uint32(s) <= 65535 {
		goto ax
	}
	if uint32(s) <= 1114111 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bI - 1
l:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bB+D<<1))))
	j = bJ
	goto f
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+int32(uint32(s)>>5)&134217726))))
	D = bE + s&63
	goto l
ay:
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(bF <= s) {
		m.StepsLeft = b - 1
		bH = Fn17626(m, r, s)
		a = m.M
		b = m.StepsLeft
		D = bH
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bG - 2
	goto l
at:
	am = j
	goto au
ab:
	m.StepsLeft = b - 1
	bQ = Fn17203(m, c, d)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = N
	goto v
ae:
	as = ar
	goto af
ag:
	switch n - 33154 {
	case 0, 2:
		goto w
	default:
		aK = n
		goto v
	}
az:
	goto j
am:
	m.StepsLeft = b - 1
	ct = Fn17203(m, c, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 255 < uint32(G) {
		goto w
	}
	goto az
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(f)>>8)))))
	au = 0
	if base.B2i32(at == au)|base.B2i32(int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&at == au) != 0 {
		goto x
	}
	goto ai
e:
	G = A
	goto y
g:
	aw = 0
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if uint32(k) <= uint32(cl) {
		A = aw
		goto e
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if k == cm|1 {
		A = aw
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	if uint32(k) < uint32(ax) {
		goto aA
	}
	ay = co + (k - ax)
aB:
	az = cn + ay&65534
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aB = int32(uint32(aA) >> 8)
	if aA&128 == 0 {
		A = aB
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	A = cp<<8 | aB
	goto e
aj:
	t = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(f) <= 65535 {
		goto aC
	}
	if uint32(f) <= 1114111 {
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = b7 - 1
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b1+E<<1))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+22)))
	if uint32(z) < uint32(b8) {
		k = z
		goto g
	}
	if uint32(z) < 64512 {
		u = z
		goto ak
	}
	G = int32(uint32(z)>>1) & 255 * 257
	goto y
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+int32(uint32(f)>>5)&134217726))))
	E = b3 + f&63
	goto m
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(b4 <= f) {
		m.StepsLeft = b - 1
		b6 = Fn17626(m, t, f)
		a = m.M
		b = m.StepsLeft
		E = b6
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = b5 - 2
	goto m
al:
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	w = f + int32(uint32(u)>>3) - cd
	if uint32(w) <= 65535 {
		goto aE
	}
	if uint32(w) <= 1114111 {
		goto aF
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = cj - 1
n:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cc+F<<1))))
	k = ck
	goto g
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce+int32(uint32(w)>>5)&134217726))))
	F = cf + w&63
	goto n
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(cg <= w) {
		m.StepsLeft = b - 1
		ci = Fn17626(m, v, w)
		a = m.M
		b = m.StepsLeft
		F = ci
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	F = ch - 2
	goto n
aA:
	ay = k
	goto aB
an:
	aE = cv
	goto ao
ap:
	aH = cA
	goto aq
ar:
	aJ = cB
	goto as
ac:
	P = cD
	goto ad
q:
	if aR < 0 {
		B = h
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cM = *(*int32)(unsafe.Add(a, uint32(aS)+44))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	H = cK
	goto T
J:
	aU = -1
	goto K
o:
	switch J {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = c5
	goto p
B:
	T = cU
	goto C
D:
	U = l0 + 406
	goto E
F:
	aX = I + 1
	if aX == T {
		o = i
		goto b
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(U+aX<<1))))
	if aY&64512 != 56320 {
		o = i
		goto b
	}
	V = i<<10 + aY - 56613888
	goto G
H:
	a0 = -1
	goto I
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = b - 1
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, a3, c0-c1, 1)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aI
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cX = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	m.StepsLeft = b - 1
	W = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, a1, 1)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = W
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if W == cZ {
		goto aJ
	}
	a2 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = a2
	goto h
aJ:
	a2 = 1
	goto aK
}
func Fn18155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ck = Fn17906(m, a5, a4, ac, a3, a6, l3+k, a6)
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
	bg = 55172800
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bh
	bi = 23198628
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
	ct = Fn18062(m, bl, bm, y, l5)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cv = Fn18072(m, bm)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cx = Fn18072(m, bl)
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
	bw = 55174088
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
	bB = 23198628
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = bB
	bC = 55172800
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
	cD = Fn18150(m, V, b+504, b+8)
	a = m.M
	c = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 55174088
	m.StepsLeft = c - 1
	cF = Fn18072(m, b+32)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 55174088
	m.StepsLeft = c - 1
	cH = Fn18072(m, b+528)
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
	b3 = Fn18149(m, b2, e, p)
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
	cc = Fn18149(m, cb, a0, p)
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
	bW = Fn18149(m, bV, d, p)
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
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aq)>>4))+uint32(_consts[46]))))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[47]))))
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
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aC)>>4))+uint32(_consts[46]))))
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[47]))))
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[48]))))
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
	aO = int32(uint32(q)>>4)&11 + 23198528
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
	aO = f&15 + 8971421
	goto af
ab:
	if uint32(r) <= 239 {
		goto ag
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[48]))))
	if int32(uint32(b8)>>(uint(r&7)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	goto p
ag:
	aQ = r & 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[47]))))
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
	cj = Fn17906(m, a5, a4, ac, a3, l2-k, l3+k, l4-k)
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
	ba = 55172872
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
	cn = Fn18062(m, bc, bd, y, l5)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cp = Fn17754(m, bd)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cr = Fn17754(m, bc)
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
	bv = 55174008
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bv
	bF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	m.StepsLeft = c - 1
	cB = Fn18150(m, V, b+504, b+8)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	o = cB
	goto e
}
func Fn18844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, V, W, X, r, Y, Z, aa, ab, o, ac, B, p, ad, j, ae int32
	var C, af, D, ag, ah, f, ai, aj, ak, al, am, an, ao, q, E, h int32
	var l, ap, aq, ar, as, F, at, au, av, aw, G, ax, s, ay, H, az int32
	var I, aA, aB, n, aC, J, t, K, aD, aE, e, aF, aG, u, aH, aI int32
	var aJ, aK, L, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, k, v int32
	var N, O, aW, aX, aY, aZ, a0, w, a1, x, a2, g, a3, a4, P, y int32
	var c, a5, a6, a7, a8, a9, ba, i, bb, bc, bd, be, bf, bg, Q, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, R, z, br, S, T, bs, d int32
	var bt, bu, bv, bw, bx, U, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI int32
	_ = Z
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A < V {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	r = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = base.B2i32(r != l3)
	if r != l3 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m.StepsLeft = b - 1
	o = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = l1 + 1
	if B != l2 {
		h = B
		l = o
		goto f
	}
	p = 0
	ad = m.G0
	j = ad - 16
	m.G0 = j
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae <= p {
		goto j
	}
	E = p
k:
	m.G0 = j + 16
	m.StepsLeft = b
	return E
d:
	m.StepsLeft = b
	return 0
f:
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
	F = l2 - 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, F, l3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar == av {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	m.StepsLeft = b - 1
	w = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, l2, l3)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn18846(m, l0, h, l2, l3, w, l4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn17078(m, 28)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	if x != 0 {
		goto n
	}
	P = 0
o:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = 55397228
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w*37 + P + 597268342
	c = g
p:
	if r != l3 {
		goto q
	}
	if c == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	i = Fn17078(m, 24)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if i == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bc {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Q = Fn17320(m, bg, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if Q == 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R != 0 {
		z = R
		goto g
	}
h:
	S = 0
	T = -1232566318
w:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(i))) = 55396832
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T + l
	d = i
b:
	bt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bt {
		goto x
	}
	if d == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	U = Fn17320(m, bx, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if U != 0 {
		goto z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17313(m, bD, d, 1, l4)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bF <= 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
B:
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	h = l1
	l = A
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 55396688
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	C = o + 41383797
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	D = Fn17320(m, af, j)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	f = Fn17078(m, 16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f))) = 55396688
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17313(m, aj, f, 1, l4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if al <= 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = p
e:
	E = q
	goto k
C:
	ah = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = ah
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	q = p
	goto e
E:
	q = f
	goto e
l:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	s = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, F, l3)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn18844(m, l0, h, l2, s, l4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = s - l3
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	m.StepsLeft = b - 1
	n = m.T0[aB].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if n < I {
		goto F
	}
	N = H
	O = I
G:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l3, O, N)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = aY
	goto p
F:
	J = 0
	t = s
	K = H
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	m.StepsLeft = b - 1
	e = m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, t+(J-n), n, K)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aG {
		goto I
	}
	if e == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	L = Fn17320(m, aK, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if L != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17313(m, aQ, e, 1, l4)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aS <= 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
M:
	k = 0
c:
	v = t - n
	if n < J-l3+v {
		t = v
		K = k
		goto H
	}
	N = k
	O = v - l3
	goto G
I:
	u = 0
	if e == u {
		k = u
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = u
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto M
K:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	k = aP
	goto c
L:
	k = e
	goto c
m:
	d = 0
	goto b
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = a4
	goto o
q:
	d = c
	goto b
r:
	d = c
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ba*37 + l
	d = c
	goto b
t:
	d = 0
	goto b
g:
	br = *(*int32)(unsafe.Add(a, uint32(z)+4))
	S = z
	T = br*37 - 1232566318
	goto w
u:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto h
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17313(m, bi, c, 1, l4)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bk <= 0 {
		z = c
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto h
x:
	if d == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.StepsLeft = b - 1
	m.T0[bv].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto B
z:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	m.StepsLeft = b - 1
	m.T0[bA].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	m.StepsLeft = b
	return bC
A:
	m.StepsLeft = b
	return d
}
func Fn18846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, az, h, aA, aB, aC, aD, aE, v, w, x, y, I, z, aF, aG int32
	var n, aH, aI, aJ, aK, aL, aM, aN, J, A, aO, aP, aQ, aR, K, L int32
	var j, aS, c, aT, B, N, O, o, p, q, r, f, P, aU, aV, k int32
	var aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, Q, a6, R, S, T int32
	var a7, a8, U, C, a9, V, W, X, ba, bb, Y, bc, Z, aa, ab, bd int32
	var be, s, bf, bg, bh, bi, bj, bk, bl, ac, bm, ad, ae, af, bn, bo int32
	var ag, D, bp, ah, ai, aj, bq, br, ak, bs, al, am, bt, bu, an, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, t, ao, E, F, u, ap int32
	var d, bG, aq, G, bH, ar, bI, as, at, au, av, bJ, H, bK, bL, aw int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i, ax, ay, l int32
	g = 0
	az = m.G0
	h = az - 96
	m.G0 = h
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g < aA {
		l = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < l4 {
		goto h
	}
	K = l1
	L = l4
	j = g
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aS {
		l = g
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn17078(m, 72)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	l = g
b:
	m.G0 = h + 96
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
h:
	v = l1
	w = l4
	x = h
	y = h - -64
	I = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = base.I32_div_s(w, int32(2))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	m.StepsLeft = b - 1
	n = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, l3, z)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aK)
	m.StepsLeft = b - 1
	aM = Fn18846(m, l0, v, n, l3, z, l5)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	J = I + 1
	A = w - z
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ < A {
		v = n
		w = A
		x = x + 4
		y = y + 2
		I = J
		goto k
	}
	K = n
	L = A
	j = J
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 55396988
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4473924
	B = 1
	N = L - B
	if N <= B {
		goto l
	}
	O = N
m:
	o = c + 40
	p = c + 16
	q = c + 60
	r = l3 + 1
	f = K
	P = O
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	m.StepsLeft = b - 1
	k = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, l3)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	m.StepsLeft = b - 1
	e = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f+1, l3, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if f != e-1 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != r {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	m.StepsLeft = b - 1
	Q = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = R << 2
	*(*int32)(unsafe.Add(a, uint32(o+S))) = Q
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(q+R<<(uint(T)%32)))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(p+S))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7 + T
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 37
	aa = Q + (a8*U+k)*U
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	ab = P - 1
	if ab != 0 {
		f = e
		P = ab
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	m.StepsLeft = b - 1
	s = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if e != l2-1 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != r {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	m.StepsLeft = b - 1
	ac = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = ad << 2
	*(*int32)(unsafe.Add(a, uint32(o+ae))) = ac
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(q+ad<<(uint(af)%32)))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(ae+p))) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bn + af
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = 37
	am = ac + (bo*ag+s)*ag
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	bt = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bt <= 0 {
		goto q
	}
r:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	t = 0
f:
	if j <= 0 {
		l = t
		goto b
	}
	ao = 1
	E = j<<(uint(ao)%32) + h + 62
	F = j<<2 + h - 4
	u = t
	ap = j + ao
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d = Fn17078(m, 28)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if d != 0 {
		goto t
	}
	H = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H < bK {
		i = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	i = H
c:
	ax = 1
	ay = ap - ax
	if uint32(ax) < uint32(ay) {
		E = E - 2
		F = F - 4
		u = i
		ap = ay
		goto s
	}
	l = i
	goto b
l:
	O = B
	goto m
d:
	m.StepsLeft = b - 1
	C = Fn18844(m, l0, f, e, r, l5)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	W = V << 2
	*(*int32)(unsafe.Add(a, uint32(o+W))) = 0
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(q+V<<(uint(X)%32)))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(p+W))) = C
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ba + X
	if C != 0 {
		goto u
	}
	Y = 0
v:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = 37
	aa = Y + (bc*Z+k)*Z
	goto o
u:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Y = bb
	goto v
e:
	m.StepsLeft = b - 1
	D = Fn18844(m, l0, e, l2, r, l5)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = ah << 2
	*(*int32)(unsafe.Add(a, uint32(o+ai))) = 0
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(q+ah<<(uint(aj)%32)))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(ai+p))) = D
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq + aj
	if D != 0 {
		goto w
	}
	ak = 0
x:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 37
	am = ak + (bs*al+s)*al
	goto p
w:
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ak = br
	goto x
q:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	an = Fn17320(m, bu, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if an != 0 {
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17313(m, bA, c, 1, l5)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bC <= 0 {
		t = c
		goto f
	}
	goto r
y:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	t = bz
	goto f
g:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	i = 0
	goto c
z:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aw = Fn17320(m, bL, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if aw != 0 {
		goto A
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17313(m, bR, d, 1, l5)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bT <= 0 {
		goto B
	}
	goto g
t:
	aq = 0
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto C
	}
	ar = aq
D:
	if u != 0 {
		goto E
	}
	as = aq
F:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55397136
	av = 37
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = (at*av+ar)*av + as - 195751071
	bJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bJ <= au {
		goto z
	}
	goto g
C:
	bH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ar = bH
	goto D
E:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	as = bI
	goto F
A:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	i = bQ
	goto c
B:
	i = d
	goto c
}
func Fn18928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, p, bn, q, D, bo, ac, E, ad, ae, bp, bq, br, bs, bt, f int32
	var bu, bv, e, g, bw, h, bx, d, af, ag, by, F, ah, ai, bz, s int32
	var i, aj, G, bA, H, ak, bB, bC, al, am, bD, I, an, ao, bE, t int32
	var j, ap, J, bF, K, aq, bG, bH, L, bI, N, bJ, O, P, bK, bL int32
	var ar, as, Q, at, au, bM, av, bN, bO, R, aw, bP, bQ, bR, bS, ax int32
	var ay, S, az, aA, bT, aB, bU, bV, T, aC, bW, bX, bY, bZ, b0, b1 int32
	var n, k, u, b2, b3, b4, b, r, b5, b6, b7, b8, b9, ca, aD, aE int32
	var cb, cc, aF, cd, ce, aG, cf, cg, aH, ch, ci, aI, cj, ck, aJ, cl int32
	var cm, aK, cn, co, aL, cp, cq, aM, cr, cs, aN, ct, cu, aO, cv, cw int32
	var aP, cx, cy, aQ, cz, cA, aR, cB, cC, aS, cD, cE, aT, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aU, U, v, w, aV int32
	var aW, c9, da, db, dc, aX, dd, de, df, dg, dh, di, aY, dj, dk, aZ int32
	var V, x, y, a0, a1, a2, dl, W int32
	var dm, dn, a3, a4, l, a5, o, a6 int64
	var do, a7, dp, a8, dq, a9, ba, bb, bc, bd, be, bf, bg, dr, z, A float64
	var ds, bh, bi, bj, X, Y, dt, du, B, C, dv, bk, bl, bm, Z, aa float64
	ab = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == bn {
		goto l
	}
m:
	m.StepsLeft = c - 1
	f = Fn17078(m, 384)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dl+a2<<2))) = f
	W = f
e:
	m.StepsLeft = c
	return W
l:
	if p == 8 {
		goto p
	}
	q = p << 1
q:
	if q <= 0 {
		W = ab
		goto e
	}
	m.StepsLeft = c - 1
	D = Fn17078(m, q<<2)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if D == 0 {
		W = ab
		goto e
	}
	if p <= 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < ac {
		goto r
	}
	E = ac
s:
	if E < q {
		goto t
	}
	ad = q
u:
	ae = ad << 2
	if ae == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, D, bp, ae)
f:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bq != 0 {
		goto v
	}
w:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	goto m
p:
	q = 32
	goto q
a:
	m.StepsLeft = c
	return 0
r:
	E = p
	goto s
t:
	ad = E
	goto u
v:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	Fn17080(m, br)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto w
n:
	bv = m.G0
	e = bv - 224
	m.G0 = e
	g = e + 116
	m.StepsLeft = c - 1
	Fn18586(m, g, l1, l4)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = e + 8
	m.StepsLeft = c - 1
	Fn18586(m, h, l2, l4)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = f + 8
	dm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dm
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(by)
	F = e + 136
	if af == F {
		goto x
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
g:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	s = f + 64
	i = e + 168
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(bA)
	H = e + 177
	if aj == H {
		goto y
	}
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(i))) = H
h:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 0
	dn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = dn
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = am
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(bD)
	I = e + 28
	if al == I {
		goto z
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	t = f + 172
	j = e + 60
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(bF)
	K = e + 69
	if ap == K {
		goto A
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(j))) = K
j:
	bH = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = bH
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = 0
	L = f + 228
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(L))) = f + 237
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = N
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(N)
	O = f + 284
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(O))) = f + 293
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = P
	bK = *(*int32)(unsafe.Add(a, uint32(d)+276))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(P)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+352)) = a3
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = a4
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = a4
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = a3
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(P)
	m.StepsLeft = c - 1
	Fn17560(m, e+60)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < ar {
		goto B
	}
C:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if bP != 0 {
		goto D
	}
E:
	m.StepsLeft = c - 1
	Fn17560(m, e+168)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if 0 < ax {
		goto F
	}
G:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if bW != 0 {
		goto H
	}
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bZ {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b0 != 2 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
c:
	m.G0 = e + 224
	goto o
x:
	ah = f + 32
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	ai = ag << 2
	if ai == 0 {
		goto g
	}
	base.MemoryCopy(m, ah, F, ai)
	goto g
y:
	ak = f + 73
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if G == 0 {
		goto h
	}
	base.MemoryCopy(m, ak, H, G)
	goto h
z:
	an = f + 140
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = an
	ao = am << 2
	if ao == 0 {
		goto i
	}
	base.MemoryCopy(m, an, I, ao)
	goto i
A:
	aq = f + 181
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if J == 0 {
		goto j
	}
	base.MemoryCopy(m, aq, K, J)
	goto j
B:
	as = 0
	Q = as
	at = as
	au = ar
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(bM+Q)))
	if av != 0 {
		goto M
	}
	R = au
N:
	aw = at + 1
	if aw < R {
		Q = Q + 4
		at = aw
		au = R
		goto L
	}
	goto C
M:
	m.StepsLeft = c - 1
	Fn17093(m, av)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = bO
	goto N
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = c - 1
	Fn17080(m, bQ)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto E
F:
	ay = 0
	S = ay
	az = ay
	aA = ax
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(bT+S)))
	if aB != 0 {
		goto P
	}
	T = aA
Q:
	aC = az + 1
	if aC < T {
		S = S + 4
		az = aC
		aA = T
		goto O
	}
	goto G
P:
	m.StepsLeft = c - 1
	Fn17093(m, aB)
	a = m.M
	c = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+120))
	T = bV
	goto Q
H:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+124))
	m.StepsLeft = c - 1
	Fn17080(m, bX)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto I
R:
	n = f + 12
	k = f + 120
	m.StepsLeft = c - 1
	u = Fn18918(m, n, k, l3, l4)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b3 {
		goto c
	}
	if u == 2 {
		goto S
	}
	b4 = m.G0
	b = b4 - 272
	m.G0 = b
	r = b + 184
	m.StepsLeft = c - 1
	Fn18920(m, r, n, l3, l4)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17138(m, f+228, r)
	a = m.M
	c = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17560(m, r)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn18920(m, r, k, l3, l4)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17138(m, f+284, r)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17560(m, r)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+328))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if aE == 0 {
		goto T
	}
	if aD != 0 {
		goto d
	}
U:
	if u != 1 {
		goto V
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = o
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if aE != 0 {
		goto W
	}
	aZ = n
X:
	m.StepsLeft = c - 1
	Fn18921(m, b+184, aZ, l3, l4)
	a = m.M
	c = m.StepsLeft
	dt = *(*float64)(unsafe.Add(a, uint32(b)+192))
	du = *(*float64)(unsafe.Add(a, uint32(b)+184))
	V = -120
	x = b + 212
	B = du
	C = dt
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto Z
	}
	Z = B
	aa = C
aa:
	a1 = V + 8
	if a1 != 0 {
		V = a1
		x = x + 4
		B = Z
		C = aa
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = aa
	*(*float64)(unsafe.Add(a, uint32(d)+336)) = Z
d:
	m.G0 = b + 272
	goto c
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if b1 != 2 {
		goto R
	}
	goto K
S:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto c
T:
	if aD != 0 {
		goto U
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	m.StepsLeft = c - 1
	Fn18921(m, b+96, n, l3, l4)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn18921(m, b+8, k, l3, l4)
	a = m.M
	c = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aF = cb + cc
	cd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aG = cd + ce
	cf = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aH = cf + cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aI = ch + ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aJ = cj + ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aK = cl + cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	co = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = cn + co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aM = cp + cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = cr + cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = ct + cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aP = cv + cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = cx + cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aR = cz + cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aS = cB + cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aT = cD + cE
	do = *(*float64)(unsafe.Add(a, uint32(b)+192))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+104))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+184))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+112))
	switch u {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aU
	dr = *(*float64)(unsafe.Add(a, uint32(b)+24))
	U = -120
	v = b + 212
	z = base.F64_mul(base.F64_mul(a8, dp), bd)
	A = base.F64_mul(base.F64_mul(a7, do), bg)
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto ae
	}
	X = z
	Y = A
af:
	aW = U + 8
	if aW != 0 {
		U = aW
		v = v + 4
		z = X
		A = Y
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = Y
	*(*float64)(unsafe.Add(a, uint32(d)+336)) = X
	c9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < c9 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if da != 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if db != 0 {
		goto ag
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if dg != 0 {
		goto b
	}
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dh != 0 {
		goto ai
	}
aj:
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = base.F64_div(base.F64_mul(dr, be), bf)
	*(*float64)(unsafe.Add(a, uint32(d)+352)) = base.F64_div(base.F64_mul(a7, dq), a8)
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(base.B2i32(u == 0))
	goto d
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aT - cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aS - cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aR - cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aQ - cX
	cY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aP - cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aO - cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aN - c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aM - c1
	bb = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aL - c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aK - c3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aJ - c4
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aI - c5
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aH - c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aG - c7
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = aF - c8
	bd = bc
	be = bc
	bf = bb
	bg = bb
	goto k
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cF + aT
	cG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cG + aS
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cH + aR
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cI + aQ
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ + aP
	cK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cK + aO
	cL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cL + aN
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cM + aM
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN + aL
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cO + aK
	cP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cP + aJ
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cQ + aI
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cR + aH
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cS + aG
	cT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aU = cT + aF
	bd = ba
	be = a9
	bf = ba
	bg = a9
	goto k
ae:
	ds = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[49])))
	aV = w >> 31
	m.StepsLeft = c - 1
	bh = Fn24472(m, ds, base.F64_convert_i32_u(w^aV-aV))
	a = m.M
	c = m.StepsLeft
	if w < 0 {
		goto ak
	}
	bi = base.F64_mul(z, bh)
	bj = A
al:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	X = bi
	Y = bj
	goto af
ak:
	bi = z
	bj = base.F64_mul(A, bh)
	goto al
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if dd != 1 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if de != 30 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if df == 0 {
		goto ah
	}
	goto b
ai:
	di = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if dj != 1 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if dk != 30 {
		goto b
	}
	goto aj
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65804
	goto d
W:
	aZ = k
	goto X
Z:
	dv = *(*float64)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	a0 = y >> 31
	m.StepsLeft = c - 1
	bk = Fn24472(m, dv, base.F64_convert_i32_u(y^a0-a0))
	a = m.M
	c = m.StepsLeft
	if y < 0 {
		goto am
	}
	bl = base.F64_mul(B, bk)
	bm = C
an:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	Z = bl
	aa = bm
	goto aa
am:
	bl = B
	bm = base.F64_mul(C, bk)
	goto an
}
func Fn19226(m *base.Module, l0 int32, l1 int32) {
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
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[50]))))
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
	K = *(*int32)(unsafe.Add(a, uint32(v*12)+uint32(_consts[51])))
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
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[52]))))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[53]))))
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
	cm = *(*int32)(unsafe.Add(a, uint32(a3*12)+uint32(_consts[54])))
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
	O = *(*int32)(unsafe.Add(a, uint32(q*12)+uint32(_consts[51])))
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
func Fn20018(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, cn, c, j, co, aQ, cp, aR, cq, cr, aS, cs, ag, ct, cu, aT int32
	var S, cv, T, cw, cx, U, ah, cy, aU, f, g, cz, aV, cA, cB, cC int32
	var w, V, aW, cD, cE, cF, x, aX, cG, cH, cI, cJ, cK, cL, k, h int32
	var s, cM, cN, cO, cP, aY, cQ, cR, aZ, cS, a0, cT, cU, cV, a1, cW int32
	var cX, a2, cY, a3, cZ, c0, c1, a4, c2, c3, a5, c4, a6, c5, c6, c7 int32
	var a7, c8, c9, a8, da, a9, db, ba, dc, dd, ai, bb, de, df, bc, bd int32
	var be, dg, aj, dh, bf, bg, di, ak, dj, bh, bi, al, W, am, an, bj int32
	var bk, ao, X, bl, bm, ap, dk, bn, aq, dl, dm, dn, bo, bp, bq, do int32
	var br, dp, bs, dq, ar, y, as, dr, ds, dt, i, bt, at, bu, du, p int32
	var dv, t, z, bv, A, B, bw, d, q, dw, bx, dx, dy, dz, C, D int32
	var by, bz, l, Y, bA, bB, bC, dA, bD, dB, dC, au, bE, bF, bG, dD int32
	var bH, dE, dF, E, u, Z, dG, dH, bI, dI, bJ, bK, bL, dJ, dK, dL int32
	var dM, aa, bM, F, G, bN, e, H, dN, bO, dO, dP, dQ, I, J, bP int32
	var bQ, n, ab, bR, bS, bT, dR, bU, dS, dT, av, bV, bW, bX, dU, bY int32
	var dV, dW, K, L, dX, dY, dZ, v, d0, d1, d2, d3, aw, bZ, b0, d4 int32
	var ax, ay, d5, az, r, b1, N, aA, b2, d6, d7, b3, d8, d9, b4, ea int32
	var aB, b5, aC, b6, eb, b7, ec, ed, ee, ef, o, aD, eg, ac, b8, aE int32
	var b9, eh, O, ca, aF, aG, aH, P, cb, aI, cc, aJ, cd, ei, ce, cf int32
	var cg, ch, ej, ci, aK, aL, Q, ek, el, cj, em, en, eo, ep, eq, er int32
	var es, ad, et, aM, eu, ev, ew, ex, ae, af, ey, aN, aO, R, ck, ez int32
	var cl, cm, eA, eB, eC, eD, eE, eF, eG, eH int32
	_, _, _, _, _, _, _, _, _ = dJ, dL, dX, ec, ee, ey, eB, eE, eG
	aP = 0
	cn = m.G0
	c = cn - 400
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn17658(m, c+248, l0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if l1 != 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if aQ == 0 {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aR = base.B2i32(cp != 0)
A:
	if aR == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	Fn17333(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
p:
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 12424
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 12425
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 12426
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = j
	m.StepsLeft = b - 1
	aS = Fn17653(m, c+72, 0, 1114111)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn20019(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	aT = base.I32_div_s(cu, int32(2))
	if 0 < aT {
		goto B
	}
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bq == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = base.B2i32(do != 0)
E:
	if br != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn17660(m, l0, j)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eE = Fn17664(m, aS)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eG = Fn17664(m, j)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH == 0 {
		m.G0 = c + 400
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
z:
	aR = 0
	goto A
B:
	S = aP
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	T = *(*int32)(unsafe.Add(a, uint32(cv+S<<3)))
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+S<<3+4)))
	U = cx - 1
	if l1 == 0 {
		goto I
	}
	if U < T {
		goto m
	}
	f = T
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + 224
	if uint32(f) <= 55295 {
		goto K
	}
	if uint32(f) <= 65535 {
		goto L
	}
	if 1114111 < uint32(f) {
		w = 3596
		goto f
	}
	if 919551 < uint32(f) {
		w = 13368
		goto f
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[55]))))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+cB<<1)+uint32(_consts[56]))))
	w = f&31 + cC<<2
f:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[56]))))
	if V&8 == 0 {
		goto M
	}
	x = int32(uint32(V)>>3) & 8190
	aX = int32(*(*int16)(unsafe.Add(a, uint32(x)+uint32(_consts[57]))))
	if aX < 0 {
		goto N
	}
	if f == 305 {
		goto b
	}
	if f != 105 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32))(m, cJ, 73)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
b:
	bo = f + 1
	if U+1 != bo {
		f = bo
		goto J
	}
m:
	bp = S + 1
	if bp != aT {
		S = bp
		goto H
	}
	goto C
I:
	if U < T {
		goto m
	}
	ah = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn18276(m, ah, c+224)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aU = ah + 1
	if U+1 != aU {
		ah = aU
		goto O
	}
	goto m
K:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[56]))))
	w = f&31 + cz<<2
	goto f
L:
	if uint32(f) < 56320 {
		goto P
	}
	aV = 0
Q:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+aV)+uint32(_consts[56]))))
	w = f&31 + cA<<2
	goto f
P:
	aV = 640
	goto Q
M:
	if V&3 == 0 {
		goto b
	}
	aW = base.I32_extend16_s(V) >> 7
	if aW == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32, int32))(m, cD, aW+f)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
q:
	k = x + 55325154
	h = aX & 65535
	s = h & 256
	if h&1 != 0 {
		goto R
	}
S:
	if h&2 != 0 {
		goto T
	}
U:
	if h&4 != 0 {
		goto V
	}
W:
	if h&8 != 0 {
		goto X
	}
Y:
	if h&16 != 0 {
		goto Z
	}
aa:
	if h&64 == 0 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h&63)+uint32(_consts[58]))))
	if s == 0 {
		goto ab
	}
	bf = k + bc<<2
	bg = 0
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+2)))
	ak = di & 15
	if base.B2i32(h&128 == bg)|base.B2i32(ak == bg) != 0 {
		an = ak
		bj = bf + 4
		goto r
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h&127)+uint32(_consts[58]))))
	bh = 2
	bi = ak
	al = k + dj<<(uint(bh)%32) + bh
ac:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	am = 30
	bk = bi
	ao = W&15<<1 + al + int32(uint32(W)>>3)&am + int32(uint32(W)>>7)&am + int32(uint32(W)>>11)&am + 2
ad:
	X = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 1
	bm = X + bl
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+X<<(uint(bl)%32)))))
	if ap&64512 != 55296 {
		goto af
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(ao+bm<<1))))
	bn = dk + ap<<10 - 56613888
	aq = X + 2
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32, int32))(m, dl, bn)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if aq < bk {
		X = aq
		goto ae
	}
	goto b
N:
	if f == 304 {
		goto b
	}
	if f != 73 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32, int32))(m, cG, 105)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
R:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto ah
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[59]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[60]))))
	aY = cO<<16 | cP
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[cQ].(func(*base.Module, int32, int32))(m, cM, aY)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto S
ah:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[59]))))
	aY = cN
	goto ai
T:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h&1)+uint32(_consts[58]))))
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto aj
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(k+aZ<<1))))
	a1 = cV
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, cS, a1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto U
aj:
	a0 = k + aZ<<2
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+2)))
	a1 = cT<<16 | cU
	goto ak
V:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h&3)+uint32(_consts[58]))))
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto al
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(k+a2<<1))))
	a4 = c1
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32, int32))(m, cY, a4)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto W
al:
	a3 = k + a2<<2
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+2)))
	a4 = cZ<<16 | c0
	goto am
X:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h&7)+uint32(_consts[58]))))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto an
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(k+a5<<1))))
	a7 = c7
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[c8].(func(*base.Module, int32, int32))(m, c4, a7)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto Y
an:
	a6 = k + a5<<2
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+2)))
	a7 = c5<<16 | c6
	goto ao
Z:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[58]))))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = 0
	if s == a9 {
		goto ap
	}
	ba = k + a8<<2
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+2)))
	ai = dc<<16 | dd
aq:
	if h&1024 != 0 {
		goto ar
	}
	bb = ai
as:
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[de].(func(*base.Module, int32, int32))(m, da, bb+f)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aa
ap:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(k+a8<<1))))
	ai = db
	goto aq
ar:
	bb = a9 - ai
	goto as
r:
	if an == 0 {
		goto b
	}
	bk = an
	ao = bj
	goto ad
ab:
	bd = k + bc<<1
	be = 0
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	aj = dg & 15
	if base.B2i32(h&128 == be)|base.B2i32(aj == be) != 0 {
		an = aj
		bj = bd + 2
		goto r
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h&127)+uint32(_consts[58]))))
	bi = aj
	al = k + dh<<1
	goto ac
af:
	bn = ap
	aq = bm
	goto ag
D:
	br = 0
	goto E
F:
	dp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(dp)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23198628
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if 0 < dq {
		goto at
	}
au:
	m.StepsLeft = b - 1
	eB = Fn17192(m, c+8)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto G
at:
	ar = bs
	y = aP
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 0
	if y < as {
		i = as
		goto s
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if dr <= y {
		i = as
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+y<<2)))
	i = dt
s:
	if l1 != 0 {
		goto aw
	}
	b7 = c + 8
	m.StepsLeft = b - 1
	ec = Fn17198(m, b7, i)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ee = Fn18323(m, b7)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	o = c + 224
	aD = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ac&2 != 0 {
		goto ax
	}
	b8 = eg
ay:
	if ac&17 != 0 {
		goto az
	}
	aE = b8
aA:
	b9 = 0
	eh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ac < b9 {
		goto aB
	}
	O = ac >> 5
aC:
	if base.B2i32(aE == b9)|base.B2i32(uint32(O-4) < 4294967294) != 0 {
		R = aD
		goto g
	}
	ca = 1
	aF = aD
	aG = 73
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = base.I32_div_s(aF+aG, int32(2))
	P = aH * 10
	cb = P + 55328506
	aI = cb
	cc = O + ca
	aJ = aE
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if cd == 0 {
		goto aF
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	ce = ei - cd
	if ce != 0 {
		aK = ce
		goto aG
	}
	cf = 2
	cg = 1
	ch = cc - cg
	if uint32(cg) < uint32(ch) {
		aI = aI + cf
		cc = ch
		aJ = aJ + cf
		goto aE
	}
	if O == 3 {
		goto aH
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(cb+O<<(uint(ca)%32)))))
	if ej != 0 {
		goto aI
	}
	ci = 0
aJ:
	aK = ci
aG:
	if aK != 0 {
		ae = aK
		goto t
	}
aH:
	aL = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[61]))))
	if Q == 0 {
		R = aL
		goto g
	}
	if Q&64512 == 55296 {
		goto aK
	}
	ep = *(*int32)(unsafe.Add(a, uint32(o)))
	eq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[eq].(func(*base.Module, int32, int32))(m, ep, Q)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18276(m, Q, o)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[62]))))
	if ad == 0 {
		R = aL
		goto g
	}
	if ad&64512 == 55296 {
		goto aL
	}
	aM = ad
aM:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	ev = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[ev].(func(*base.Module, int32, int32))(m, eu, aM)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18276(m, aM, o)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	R = aL
g:
	ck = R
aN:
	if ck != 0 {
		goto u
	}
aO:
	m.StepsLeft = b - 1
	Fn17696(m, j, c+8)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
u:
	cl = y + 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cl < eA {
		ar = cm
		y = cl
		goto av
	}
	goto au
aw:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	at = base.I32_extend16_s(bt)
	bu = 0
	if bt&17 != 0 {
		p = bu
		goto v
	}
	if at&2 != 0 {
		p = i + 6
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = du
v:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at < 0 {
		goto aP
	}
	t = at >> 5
aQ:
	z = bu
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t <= z {
		goto u
	}
	bv = 1
	A = z + bv
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p+z<<(uint(bv)%32)))))
	if B&64512 != 55296 {
		d = B
		q = A
		goto n
	}
	if t == A {
		d = B
		q = A
		goto n
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(p+A<<1))))
	if bw&64512 != 56320 {
		d = B
		q = A
		goto n
	}
	d = B<<10 + bw - 56613888
	q = z + 2
n:
	if uint32(d) <= 55295 {
		goto aS
	}
	if uint32(d) <= 65535 {
		goto aT
	}
	if 1114111 < uint32(d) {
		C = 3596
		goto h
	}
	if 919551 < uint32(d) {
		C = 13368
		goto h
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[55]))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+dy<<1)+uint32(_consts[56]))))
	C = d&31 + dz<<2
h:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[56]))))
	if D&8 == 0 {
		goto aU
	}
	by = int32(uint32(D)>>3) & 8190
	bz = int32(*(*int16)(unsafe.Add(a, uint32(by)+uint32(_consts[57]))))
	if 0 <= bz {
		goto aV
	}
	if d == 73 {
		u = 105
		goto i
	}
	if d == 304 {
		E = d
		goto d
	}
aV:
	l = bz & 65535
	if l&512 != 0 {
		E = d
		goto d
	}
	Y = by + 55325154
	if l&16 != 0 {
		goto aW
	}
	bA = 0
aX:
	if bA == 0 {
		goto aY
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[58]))))
	bC = 0
	if l&256 == bC {
		goto aZ
	}
	bD = Y + bB<<2
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+2)))
	au = dB<<16 | dC
a0:
	if l&1024 != 0 {
		goto a1
	}
	bE = au
a2:
	u = d + bE
i:
	if u == d {
		z = q
		goto aR
	}
	Z = c + 8
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if dG&1 != 0 {
		goto a3
	}
a4:
	bI = 0
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if bJ < bI {
		goto a5
	}
	bK = bJ >> 5
a6:
	if uint32(d) < 65536 {
		goto a7
	}
	bL = -2
a8:
	m.StepsLeft = b - 1
	dJ = Fn17189(m, Z, bI, bK, p, 0, bL+q)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dL = Fn17203(m, Z, u)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if q != t {
		goto a9
	}
ba:
	dZ = m.G0
	v = dZ - 16
	m.G0 = v
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if d0|d1 != 0 {
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if d2&1 != 0 {
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aw < 0 {
		goto bb
	}
	bZ = aw >> 5
bc:
	switch bZ - 1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if b2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d6 = Fn17345(m, b2, i)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if b3 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17080(m, b3)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = 0
c:
	m.G0 = v + 16
	goto aO
aP:
	t = dv
	goto aQ
d:
	u = E
	goto i
aS:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[56]))))
	C = d&31 + dw<<2
	goto h
aT:
	if uint32(d) < 56320 {
		goto bg
	}
	bx = 0
bh:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+bx)+uint32(_consts[56]))))
	C = d&31 + dx<<2
	goto h
bg:
	bx = 640
	goto bh
aU:
	if D&2 == 0 {
		E = d
		goto d
	}
	u = d + base.I32_extend16_s(D)>>7
	goto i
w:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bF)%32))^int64(int32(-1)))&l)+uint32(_consts[58]))))
	if l&256 == 0 {
		goto bi
	}
	bH = Y + bG<<2
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bH)+2)))
	E = dE<<16 | dF
	goto d
bj:
	if l&1 == 0 {
		E = d
		goto d
	}
	bF = 0
	goto w
aW:
	bA = D & 2
	goto aX
aY:
	if l&2 == 0 {
		goto bj
	}
	bF = 1
	goto w
aZ:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(Y+bB<<1))))
	au = dA
	goto a0
a1:
	bE = bC - au
	goto a2
bi:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(Y+bG<<1))))
	u = dD
	goto i
a3:
	dH = 2
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(dH)
	goto a4
a5:
	bK = dI
	goto a6
a7:
	bL = -1
	goto a8
a9:
	aa = q
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 1
	F = aa + bM
	G = int32(*(*uint16)(unsafe.Add(a, uint32(p+aa<<(uint(bM)%32)))))
	if G&64512 != 55296 {
		e = G
		H = F
		goto o
	}
	if t == F {
		e = G
		H = F
		goto o
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(p+F<<1))))
	if bN&64512 != 56320 {
		e = G
		H = F
		goto o
	}
	e = G<<10 + bN - 56613888
	H = aa + 2
o:
	if uint32(e) <= 55295 {
		goto bl
	}
	if uint32(e) <= 65535 {
		goto bm
	}
	if 1114111 < uint32(e) {
		I = 3596
		goto j
	}
	if 919551 < uint32(e) {
		I = 13368
		goto j
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[55]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+dP<<1)+uint32(_consts[56]))))
	I = e&31 + dQ<<2
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[56]))))
	if J&8 == 0 {
		goto bn
	}
	bP = int32(uint32(J)>>3) & 8190
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(bP)+uint32(_consts[57]))))
	if 0 <= bQ {
		goto bo
	}
	if e == 73 {
		L = 105
		goto k
	}
	if e == 304 {
		K = e
		goto e
	}
bo:
	n = bQ & 65535
	if n&512 != 0 {
		K = e
		goto e
	}
	ab = bP + 55325154
	if n&16 != 0 {
		goto bp
	}
	bR = 0
bq:
	if bR == 0 {
		goto br
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[58]))))
	bT = 0
	if n&256 == bT {
		goto bs
	}
	bU = ab + bS<<2
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+2)))
	av = dS<<16 | dT
bt:
	if n&1024 != 0 {
		goto bu
	}
	bV = av
bv:
	L = e + bV
k:
	m.StepsLeft = b - 1
	dX = Fn17203(m, c+8, L)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if H != t {
		aa = H
		goto bk
	}
	goto ba
e:
	L = K
	goto k
bl:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[56]))))
	I = e&31 + dN<<2
	goto j
bm:
	if uint32(e) < 56320 {
		goto bw
	}
	bO = 0
bx:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+bO)+uint32(_consts[56]))))
	I = e&31 + dO<<2
	goto j
bw:
	bO = 640
	goto bx
bn:
	if J&2 == 0 {
		K = e
		goto e
	}
	L = e + base.I32_extend16_s(J)>>7
	goto k
x:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bW)%32))^int64(int32(-1)))&n)+uint32(_consts[58]))))
	if n&256 == 0 {
		goto by
	}
	bY = ab + bX<<2
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
	K = dV<<16 | dW
	goto e
bz:
	if n&1 == 0 {
		K = e
		goto e
	}
	bW = 0
	goto x
bp:
	bR = J & 2
	goto bq
br:
	if n&2 == 0 {
		goto bz
	}
	bW = 1
	goto x
bs:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(ab+bS<<1))))
	av = dR
	goto bt
bu:
	bV = bT - av
	goto bv
by:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(ab+bX<<1))))
	L = dU
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1114112
	b5 = 1114111
	if uint32(b5) <= uint32(aB) {
		goto bA
	}
	aC = aB
bB:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aC + 1
	b6 = 2
	m.StepsLeft = b - 1
	Fn17699(m, j, v+4, b6, b6)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto c
bd:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw&2 != 0 {
		goto bC
	}
	b4 = d9
bD:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	aB = ea
	goto y
be:
	b0 = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if ax < b0 {
		goto bE
	}
	ay = ax >> 5
bF:
	if uint32(ay) <= uint32(b0) {
		N = 65535
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ax&2 != 0 {
		goto bG
	}
	az = d5
bH:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(az+0))))
	if r&63488 != 55296 {
		N = r
		goto l
	}
	if r&1024 == 0 {
		goto bI
	}
	N = r
l:
	aA = N
bJ:
	if 65535 < aA {
		aB = aA
		goto y
	}
	goto bf
bb:
	bZ = d3
	goto bc
bE:
	ay = d4
	goto bF
bG:
	az = i + 6
	goto bH
bI:
	if 1 == ay {
		N = r
		goto l
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(az+2))))
	if b1&64512 != 56320 {
		N = r
		goto l
	}
	aA = r<<10 + b1 - 56613888
	goto bJ
bC:
	b4 = i + 6
	goto bD
bA:
	aC = b5
	goto bB
ax:
	b8 = c + 14
	goto ay
az:
	aE = aD
	goto aA
aB:
	O = eh
	goto aC
bK:
	R = af
	goto g
t:
	af = 0
	ey = base.B2i32(ae < af)
	if ae < af {
		goto bL
	}
	aN = aH + 1
bM:
	if ae < af {
		goto bN
	}
	aO = aG
bO:
	if aN < aO {
		aF = aN
		aG = aO
		goto aD
	}
	goto bK
aF:
	ae = 1
	goto t
aI:
	ci = -1
	goto aJ
aK:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[62]))))
	cj = el + Q<<10 - 56613888
	em = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32, int32))(m, ek, cj)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18276(m, cj, o)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ck = 1
	goto aN
aL:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[63]))))
	aM = et + (ad<<10 - 56613888)
	goto aM
bL:
	aN = aF
	goto bM
bN:
	aO = aH
	goto bO
}
func Fn21978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bk, c, bl, bm, bn, bo, x, y, at, U, V, W, X, g, f int32
	var z, d, j, h, k, au, bp, bq, br, av, aw, bs, bt, A, s, Y int32
	var t, bu, ax, bv, bw, ay, az, bx, by, aA, aB, B, Z, bz, i, bA int32
	var bB, bC, bD, aC, aD, bE, bF, aa, ab, bG, C, D, bH, bI, ac, bJ int32
	var E, o, aE, bK, bL, aF, aG, aH, p, F, aI, aJ, bM, aK, aL, aM int32
	var aN, bN, bO, ad, aO, aP, e, G, bP, bQ, bR, bS, bT, bU, bV, aQ int32
	var bW, bX, ae, af, aR, aS, bY, bZ, b0, u, aT, ag, l, H, aU, ah int32
	var b1, q, ai, n, aj, aV, aW, ak, aX, aY, al, aZ, a0, b2, b3, b4 int32
	var b5, a1, a2, a3, b6, a4, a5, a6, a7, am, an, a8, a9, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, ba, ao, bb, cg, ch, ap, aq, bc, bd, ci int32
	var ar, v, cj, ck, be, w, as, bf, bg, cl, cm, bh, bi, cn, bj, I int32
	var J, K, L, N, O, co, cp, cq, cr, cs, ct, cu, P, Q, R, S int32
	var T int32
	r = 0
	bk = m.G0
	c = bk - 16
	m.G0 = c
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	m.StepsLeft = b - 1
	bn = Fn21896(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	x = l2 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y != 0 {
		goto s
	}
	U = r
	V = r
	W = r
	X = 0
k:
	g = l0
	f = l1
	z = X
	d = U
	j = V
	h = y
	k = W
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch z {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	u = int32(uint32(h) >> 24)
	aT = j
	ag = h
	l = k
	H = int32(uint32(h)>>16) & 255
v:
	aU = u * 12
	ah = l + H
	b1 = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[64])))
	q = 0
	ai = aU + 55938480 + H<<1
	n = aT
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = q + H
	if aj <= b1 {
		goto x
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+uint32(_consts[65]))))
	ao = base.I32_div_u_s(ba, int32(94))
	bb = l - q
	m.StepsLeft = b - 1
	cg = Fn21896(m, l2, c+12, c+8, bb+2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = ba - ao*94
	if uint32(aq&65535) < 63 {
		goto y
	}
	bc = 33
z:
	if ao&1 != 0 {
		goto A
	}
	bd = aq + bc + 32
B:
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(bd)
	ci = int32(uint32(ao+32)>>1) + 113
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ci)
	I = n
	J = bb
	K = ap + 2
	L = n
	N = ag
	O = l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	P = I
	Q = J
	R = L
	S = N
	T = O
i:
	g = P
	f = Q
	z = 0
	j = R
	h = S
	k = T
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
C:
	U = at
	V = l0
	W = l1
	X = 2
	goto k
D:
	U = at
	V = r
	W = r
	X = 1
	goto k
s:
	at = y & 65535
	if 16777215 < uint32(y) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto D
E:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cp
	m.StepsLeft = b - 1
	Fn22143(m, d, 14037, l2)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs
	m.StepsLeft = b - 1
	ct = Fn21896(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto b
	}
	P = g
	Q = f
	R = ab
	S = h
	T = aa
	goto i
l:
	if uint32(w) <= 255 {
		goto F
	}
	m.StepsLeft = b - 1
	cl = Fn21896(m, l2, c+12, c+8, as+2)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = 8
	cn = w<<(uint(bi)%32) | int32(uint32(w)>>(uint(bi)%32))
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(cn)
	bj = bh + 2
G:
	I = bf
	J = as
	K = bj
	L = j
	N = h
	O = k
	goto h
e:
	v = -88
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto I
	}
	be = Y
J:
	w = be
	as = f
	bf = g
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	goto b
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = b0
	goto j
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ
	goto m
u:
	if uint32(d) <= 1119 {
		goto L
	}
	if uint32(d+-8192) <= 4351 {
		goto M
	}
	if uint32(d-19968) <= 20991 {
		goto N
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(d) < uint32(aw) {
		A = av
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(bs) <= uint32(d) {
		A = av
		goto n
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((d-aw)<<1)+uint32(_consts[68]))))
	A = bt
n:
	if 8192 <= uint32(d) {
		Y = A
		goto o
	}
	E = A
p:
	if E != 0 {
		e = E
		goto c
	}
	if d == 160 {
		e = d
		goto c
	}
	if d != 165 {
		goto O
	}
	e = 92
c:
	G = 0
	if base.B2i32(base.B2i32(e == G)&base.B2i32(d != G) == G)&base.B2i32(uint32(e) <= 32895) == G {
		goto P
	}
	if uint32(e) <= 255 {
		goto Q
	}
	m.StepsLeft = b - 1
	bW = Fn21896(m, l2, c+12, c+8, f+2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = e & 255
	if e&256 != 0 {
		goto R
	}
	aR = af + 126
S:
	*(*uint8)(unsafe.Add(a, uint32(ae)+1)) = uint8(aR)
	if uint32(e) < 24320 {
		goto T
	}
	aS = 177
U:
	bY = int32(uint32(int32(uint32(e)>>8)+511)>>1) + aS
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bY)
	I = g
	J = f
	K = ae + 2
	L = j
	N = h
	O = k
	goto h
t:
	if f == 0 {
		goto K
	}
	au = 1
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	g = g + 4
	f = f - au
	z = au
	d = bp
	goto g
V:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[69]))))
	E = bJ
	goto p
L:
	if d == 92 {
		e = 128
		goto c
	}
	if d != 169 {
		goto V
	}
	e = 253
	goto c
o:
	t = -88
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto X
	}
	if 2 < uint32(d-63584) {
		E = Y
		goto p
	}
	if f == 0 {
		goto Y
	}
	aa = f - 1
	ab = g + 4
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	C = 55938484
	D = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 12 {
		goto E
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	if d != bH {
		goto q
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bG != bI {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		u = D
		aT = ab
		ag = ac
		l = aa
		H = 3
		goto v
	}
	z = 2
	j = ab
	h = ac
	k = aa
	goto g
f:
	Y = s & 65535
	goto o
aa:
	s = 11293
	goto f
M:
	if d == 8482 {
		s = 254
		goto f
	}
	if d == 8470 {
		goto aa
	}
	if d == 8212 {
		s = 8509
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[70]))))
	s = bq
	goto f
N:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[71]))))
	s = br
	goto f
X:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))))
	if bu != d {
		t = t + 2
		goto W
	}
	if f == 0 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	switch aB - 63610 {
	case 0:
		goto ac
	case 1, 2, 3:
		goto e
	case 4:
		goto ad
	case 5:
		goto ae
	default:
	}
	if aB != 8413 {
		goto e
	}
	if d == 22823 {
		i = 37
		goto d
	}
	if d == 23567 {
		goto af
	}
	if d != 25511 {
		goto e
	}
	i = 39
d:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[73]))))
	w = bA
	as = f - 1
	bf = g + 4
	goto l
ab:
	if l3 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = by
ah:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA
	goto m
ag:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))))
	m.StepsLeft = b - 1
	bv = Fn21896(m, l2, c+12, c+8, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 8
	bx = ax<<(uint(az)%32) | int32(uint32(ax&65280)>>(uint(az)%32))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bx)
	aA = ay + 2
	goto ah
ai:
	i = d - 8638
	goto d
ad:
	B = 0
	Z = 55939664
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 34 {
		goto e
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if d == bz {
		i = B
		goto d
	}
	B = B + 1
	Z = Z + 2
	goto aj
ak:
	i = 35
	goto d
af:
	i = 38
	goto d
ac:
	if uint32(d-8678) < 4 {
		goto ai
	}
	goto e
ae:
	if d == 8230 {
		i = 34
		goto d
	}
	if d == 65351 {
		goto ak
	}
	if d != 65357 {
		goto e
	}
	i = 36
	goto d
Y:
	if l3 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	aC = c + 8
	aD = c + 12
am:
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	ar = bF
	goto j
al:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bC
	m.StepsLeft = b - 1
	Fn22143(m, d, 14037, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = x
	aD = l2
	goto am
q:
	C = C + 12
	D = D + 1
	goto Z
an:
	o = -54
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto ap
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[75]))))
	if uint32(aE) <= uint32(d) {
		goto aq
	}
ar:
	o = o + 6
	goto ao
as:
	e = 8512
	goto c
O:
	if d == 65340 {
		goto as
	}
	goto an
ap:
	p = -20
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto au
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[76]))))
	if uint32(d) < uint32(aN) {
		goto r
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))))
	if uint32(bN) < uint32(d) {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(bO+(d-aN)<<1))))
	if ad != 0 {
		goto av
	}
r:
	p = p + 4
	goto at
aw:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[79]))))
	aF = bL + (d - aE)
	aG = 94
	aH = base.I32_div_u_s(aF, aG)
	e = aH<<8 | (aF - aH*aG) + 8481
	goto c
aq:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if uint32(d) <= uint32(bK) {
		goto aw
	}
	goto ar
av:
	aO = 94
	aP = base.I32_div_u_s(ad, aO)
	e = aP<<8 + (ad-aP*aO+33)&65535 + 8448
	goto c
au:
	F = -100
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	aJ = F + 4
	if aJ == aI {
		e = aI
		goto c
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[81]))))
	if d != bM {
		F = aJ
		goto ax
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[82]))))
	aL = 94
	aM = base.I32_div_u_s(aK, aL)
	e = aM<<8 + (aK-aM*aL+33)&65535 + 8448
	goto c
P:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bQ
	m.StepsLeft = b - 1
	Fn22143(m, d, 14037, l2)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT
	m.StepsLeft = b - 1
	bU = Fn21896(m, l2, c+12, c+8, f)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		P = g
		Q = f
		R = j
		S = h
		T = k
		goto i
	}
	goto b
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(e)
	I = g
	J = f
	K = aQ + 1
	L = j
	N = h
	O = k
	goto h
R:
	aR = af - base.B2i32(uint32(af) < 96) + 32
	goto S
T:
	aS = 113
	goto U
x:
	if q == l {
		goto ay
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if a3 != b6 {
		goto az
	}
	q = q + 1
	ai = ai + 2
	n = n + 4
	goto w
ay:
	if l3 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u<<24 | ah<<16 | d
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = b4
	a2 = b5
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	ar = a1
	goto j
aA:
	aV = 1
	if uint32(ah) <= uint32(aV) {
		goto aC
	}
	aW = ah
aD:
	ak = aW - 1
	aX = c + 8
	aY = c + 12
	al = u*12 + 55938482
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ak == 0 {
		a1 = aZ
		a2 = a0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	m.StepsLeft = b - 1
	Fn22143(m, b2, 14037, l2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ak = ak - 1
	aX = x
	aY = l2
	al = al + 2
	goto aE
aC:
	aW = aV
	goto aD
az:
	a4 = 1
	if uint32(aj) <= uint32(a4) {
		goto aF
	}
	a5 = aj
aG:
	a6 = q ^ -1 + l
	a7 = 12
	am = u*a7 + 55938482
	an = a5 - 1
	a8 = c + 8
	a9 = c + a7
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8
	if an == 0 {
		goto aI
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	m.StepsLeft = b - 1
	Fn22143(m, ce, 14037, l2)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	am = am + 2
	an = an - 1
	a8 = x
	a9 = l2
	goto aH
aF:
	a5 = a4
	goto aG
aI:
	m.StepsLeft = b - 1
	Fn22143(m, a3, 14037, l2)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb
	m.StepsLeft = b - 1
	cc = Fn21896(m, l2, c+12, c+8, a6)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		P = n + 4
		Q = a6
		R = n
		S = ag
		T = l
		goto i
	}
	goto b
y:
	bc = 32
	goto z
A:
	bd = aq - 97
	goto B
aJ:
	v = v + 2
	goto H
I:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[72]))))
	if d != cj {
		goto aJ
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[74]))))
	be = ck
	goto J
F:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(w)
	bj = bg + 1
	goto G
}
func Fn22901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cD, c, C, aP, cE, W, cF, cG, aQ, aR, cH, aS, X, aT, aU int32
	var aV, cI, aW, aX, p, aY, Y, aZ, a0, a1, cJ, a2, a3, v, a4, a5 int32
	var a6, a7, a8, i, g, f, Z, a9, ba, cK, aa, ab, cL, cM, cN, bb int32
	var cO, bc, bd, cP, cQ, be, bf, bg, cR, ac, cS, cT, cU, w, bh, bi int32
	var bj, ad, D, ae, af, bk, bl, ag, bm, bn, bo, bp, bq, br, cV, cW int32
	var cX, bs, ah, cY, ai, cZ, c0, c1, c2, c3, bt, bu, c4, aj, c5, c6 int32
	var x, ak, bv, c7, l, c8, bw, c9, da, db, dc, bx, dd, h, de, df int32
	var E, al, dg, dh, y, di, by, bz, am, an, bA, bB, dj, dk, bC, F int32
	var bD, G, bE, bF, dl, bG, bH, ao, ap, bI, bJ, dm, dn, bK, H, bL int32
	var I, bM, do, dp, dq, J, dr, ds, dt, du, aq, dv, dw, dx, bN, bO int32
	var bP, dy, dz, dA, K, dB, dC, dD, bQ, bR, dE, dF, dG, ar, as, L int32
	var bS, z, at, dH, dI, dJ, bT, dK, bU, dL, bV, bW, N, dM, dN, q int32
	var bX, bY, dO, au, r, O, dP, dQ, A, dR, dS, dT, av, dU, bZ, b0 int32
	var dV, dW, dX, b1, dY, dZ, d0, b2, b3, b4, b5, b6, d1, e, d2, b7 int32
	var d3, d4, aw, ax, d5, b8, ay, b9, P, Q, d6, ca, d7, d8, cb, az int32
	var cc, aA, aB, d9, aC, ea, cd, s, eb, ce, ec, ed, cf, ee, ef, eg int32
	var o, eh, aD, ei, ej, ek, cg, el, em, ch, en, eo, t, aE, ep, eq int32
	var ci, cj, er, aF, aG, u, ck, es, et, cl, eu, aH, j, aI, ev, ew int32
	var ex, aJ, ey, ez, eA, eB, cm, eC, eD, eE, eF, eG, eH, B, eI, aK int32
	var d, cn, eJ, eK, eL, co, eM, eN, eO, eP, eQ, eR, cp, eS, eT, aL int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, cq, e4, aM, e5, e6, cr int32
	var n, aN, R, cs, e7, e8, e9, ct, cu, aO, cv, cw, cx, fa, cy, fb int32
	var fc, cz, fd, fe, ff, cA, fg, fh, fi, fj, fk, fl, cB, cC, S, T int32
	var U, V, fm int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cL, cT, c0, c9, ds, dw, dC, dE, d2, d3, ef, fb, fk
	k = 0
	cD = m.G0
	c = cD - 656
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-5) <= 4294967291 {
		goto M
	}
	W = l0 + 48
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cF == 6 {
		goto N
	}
	aQ = 1
	m.StepsLeft = b - 1
	aR = Fn708(m, W, aQ)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aR != 0 {
		aS = aR
		goto m
	}
	S = 9
	T = aQ
	U = W
	V = 4
d:
	m.StepsLeft = b - 1
	Fn691(m, S, T, 0, V, U)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
b:
	m.G0 = c + 656
	m.StepsLeft = b
	return
M:
	aP = 1
	m.StepsLeft = b - 1
	Fn690(m, aP, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE == 0 {
		S = aP
		T = k
		U = k
		V = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
m:
	if C != 1 {
		goto O
	}
	aY = k
P:
	i = 0
	g = aY
	f = k
e:
	Z = aS + 16
	a9 = 58
	m.StepsLeft = b - 1
	ba = Fn24545(m, Z, a9)
	a = m.M
	b = m.StepsLeft
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cK == a9 {
		goto Q
	}
	aa = 0
R:
	if aa != 0 {
		w = Z
		bh = aa
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	ab = c + 144
	m.StepsLeft = b - 1
	cL = Fn903(m, ab, 512, 8517416, c+128)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cN = Fn24553(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bb = Fn4554(m, 57536124, ab, cN)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto S
	}
	bc = 0
	bd = -1
T:
	*(*int32)(unsafe.Add(a, uint32(c+136))) = bc
	if bd == -1 {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bf = 58
	m.StepsLeft = b - 1
	bg = Fn24545(m, be, bf)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cR == bf {
		goto V
	}
	ac = 0
W:
	if ac != 0 {
		w = be
		bh = ac
		goto n
	}
	cS = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 144
	m.StepsLeft = b - 1
	cT = Fn545(m, cS, 0, 8986395, c)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
N:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = cG
	goto m
o:
	S = 9
	T = cB
	U = cC
	V = 5
	goto d
X:
	Y = l0 + 80
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aZ != 6 {
		goto Y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a2 == 0 {
		v = k
		goto p
	}
	a3 = a2
Z:
	v = a3 + 16
p:
	a4 = 4
	a5 = 0
	if C != a4 {
		i = a5
		g = p
		f = v
		goto e
	}
	a6 = l0 + 96
	a7 = 7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a8 == a7 {
		goto aa
	}
	if a8 == 1 {
		i = a5
		g = p
		f = v
		goto e
	}
	S = 9
	T = a4
	U = a6
	V = a7
	goto d
O:
	X = l0 - -64
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aT != 6 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if aW == 0 {
		p = k
		goto q
	}
	aX = aW
ac:
	p = aX + 16
q:
	if 3 <= uint32(C) {
		goto X
	}
	aY = p
	goto P
ab:
	if aT == 1 {
		p = k
		goto q
	}
	aU = 2
	m.StepsLeft = b - 1
	aV = Fn708(m, X, aU)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aV != 0 {
		aX = aV
		goto ac
	}
	cB = aU
	cC = X
	goto o
Y:
	if aZ == 1 {
		v = k
		goto p
	}
	a0 = 3
	m.StepsLeft = b - 1
	a1 = Fn708(m, Y, a0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if a1 == 0 {
		cB = a0
		cC = Y
		goto o
	}
	a3 = a1
	goto Z
aa:
	i = a6
	g = p
	f = v
	goto e
n:
	bi = 8926463
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bj == 0 {
		goto ad
	}
	ad = w + 1
	D = bi
	ae = 3
	af = bj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(ae == bk)|(base.B2i32(af != bl)|base.B2i32(bl == bk)) != 0 {
		bo = D
		bp = af
		goto af
	}
	ag = 1
	bm = D + ag
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bn != 0 {
		ad = ad + ag
		D = bm
		ae = ae - ag
		af = bn
		goto ae
	}
	bo = bm
	bp = 0
af:
	bq = bo
	br = bp
ag:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if br-cV != 0 {
		x = w
		ak = bh
		goto r
	}
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8513748, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, _consts[84]))
	if cX != 0 {
		goto b
	}
	bs = 0
	m.StepsLeft = b - 1
	ah = Fn3212(m, w+4, 8808670, 8, bs, bs)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if ah != 0 {
		goto ah
	}
ai:
	c2 = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	Fn701(m, c2, 1, 8875521, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
Q:
	aa = ba
	goto R
S:
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cO + 16
	bd = 0
	goto T
U:
	cP = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	Fn701(m, cP, 1, 8703731, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
V:
	ac = bg
	goto W
r:
	m.StepsLeft = b - 1
	bv = Fn4554(m, 57652804, x, ak-x)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto aj
	}
	l = 0
ak:
	if l == 0 {
		goto al
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	bx = Fn4554(m, 57652848, db, dc)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto am
	}
	h = 0
an:
	de = *(*int32)(unsafe.Add(a, _consts[85]))
	df = *(*int32)(unsafe.Add(a, _consts[86]))
	E = df
	al = de * 24
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		goto s
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if dg == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, _consts[87]))
	if l2 == dh {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(E)))
	if l2 == y {
		goto u
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if di&1 != 0 {
		goto ap
	}
	bC = l2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bD = base.B2i32(F == y)
	if F == y {
		G = bD
		goto f
	}
	if F != 0 {
		bC = F
		goto aq
	}
	G = bD
f:
	bE = G
ar:
	if bE != 0 {
		goto u
	}
t:
	bF = 24
	E = E + bF
	al = al - bF
	goto ao
ad:
	bq = bi
	br = 0
	goto ag
as:
	bt = 58
	m.StepsLeft = b - 1
	bu = Fn24545(m, ai, bt)
	a = m.M
	b = m.StepsLeft
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if c4 == bt {
		goto at
	}
	aj = 0
au:
	if aj != 0 {
		x = ai
		ak = aj
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	Fn701(m, c5, 1, 8994168, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	ai = Fn3187(m, ah, c+144, 512, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c0 = Fn3172(m, ah, 3)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if ai != 0 {
		goto as
	}
	goto ai
at:
	aj = bu
	goto au
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	l = c7
	goto ak
al:
	c8 = *(*int32)(unsafe.Add(a, _consts[83]))
	bw = 0
	m.StepsLeft = b - 1
	c9 = Fn545(m, c8, bw, 8541494, bw)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
am:
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	h = dd
	goto an
g:
	L = *(*int32)(unsafe.Add(a, uint32(as-8)))
	bS = 0
	if i == bS {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	at = 12
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if dH&4 != 0 {
		goto av
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bV = bU + (dL|at)<<2
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW == -1 {
		goto h
	}
	N = bW + bU
	dM = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if at == dM {
		goto ax
	}
ay:
	bV = N + 12
	goto aw
w:
	m.StepsLeft = b - 1
	dE = Fn737(m, l3, bR)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l3)))
	ar = 0
	as = dG
	goto g
az:
	if h != 0 {
		goto aA
	}
	bQ = l2
aB:
	if l3 == 0 {
		ar = bN
		as = l1
		goto g
	}
	bR = bQ
	goto w
x:
	ar = bP
	as = l1
	goto g
s:
	bN = 1
	bO = *(*int32)(unsafe.Add(a, _consts[87]))
	if l3|base.B2i32(bO == l2) != 0 {
		goto az
	}
	bP = bN
	goto x
aC:
	if l2 == 0 {
		goto s
	}
	if h != 0 {
		goto aD
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = du
	if l3 != 0 {
		goto aE
	}
	aq = 8459691
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aq
	dv = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	dw = Fn545(m, dv, 0, 8794451, c+80)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
u:
	goto aC
ap:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if by == 0 {
		goto aG
	}
	bz = by + 1
	am = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bz - 1
	bA = 0
	bB = base.B2i32(an != bA)
	if an == bA {
		G = bB
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+am)))
	if dk != y {
		bz = an
		am = am + 4
		goto aH
	}
	G = bB
	goto f
aG:
	bE = 0
	goto ar
aD:
	if l2 == h {
		goto y
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if dl&1 != 0 {
		goto aI
	}
	bK = l2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bL = base.B2i32(H == h)
	if H == h {
		I = bL
		goto i
	}
	if H != 0 {
		bK = H
		goto aJ
	}
	I = bL
i:
	bM = I
aK:
	if bM != 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l3 != 0 {
		goto aL
	}
	J = 8459691
aM:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = J
	*(*int32)(unsafe.Add(a, uint32(c+116))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = do
	dr = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	ds = Fn545(m, dr, 0, 8794348, c+96)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
y:
	if l3 != 0 {
		bR = l2
		goto w
	}
	bP = 1
	goto x
aI:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if bG == 0 {
		goto aN
	}
	bH = bG + 1
	ao = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = bH - 1
	bI = 0
	bJ = base.B2i32(ap != bI)
	if ap == bI {
		I = bJ
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+ao)))
	if dn != h {
		bH = ap
		ao = ao + 4
		goto aO
	}
	I = bJ
	goto i
aN:
	bM = 0
	goto aK
aL:
	J = 8460709
	goto aM
aE:
	aq = 8460709
	goto aF
aA:
	if bO == l2 {
		bQ = h
		goto aB
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l3 != 0 {
		goto aP
	}
	K = 8459691
aQ:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = K
	*(*int32)(unsafe.Add(a, uint32(c+68))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dy
	dB = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	dC = Fn545(m, dB, 0, 8794348, c+48)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
aP:
	K = 8460709
	goto aQ
z:
	m.StepsLeft = b - 1
	eJ = Fn22902(m, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if eJ != 0 {
		goto aR
	}
	co = 0
aS:
	eM = eL&253 | co
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(eM)
	m.StepsLeft = b - 1
	eN = Fn22902(m, i, 3, 2)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(eN)
	eP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eP == 0 {
		goto A
	}
	if g != 0 {
		goto aT
	}
aU:
	if f == 0 {
		goto B
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eR != 0 {
		goto B
	}
A:
	cp = 0
	m.StepsLeft = b - 1
	Fn24279(m, cp, 1, 8395776, cp)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
B:
	eT = *(*int32)(unsafe.Add(a, _consts[83]))
	aL = c + 136
	if aL != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[88])) = eT
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	if cn == 0 {
		goto aX
	}
aY:
	if i == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	cr = 0
	n = e6
	aN = e5
	R = cr
	cs = cr
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 0 {
		goto C
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if e7&4 != 0 {
		goto a0
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ct = e9
	cu = R
	aO = e8
	cv = n + 24
a1:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	cx = 0
	if base.B2i32(cw == cx)|aO == cx {
		goto a2
	}
a3:
	n = cv
	aN = aN - 1
	R = cu
	cs = aO
	goto aZ
D:
	aI = ak + 1
	m.StepsLeft = b - 1
	ev = Fn24553(m, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ev
	if aH != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	ey = Fn5041(m, aI)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ey
	if g != 0 {
		goto a5
	}
	cm = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cm
	if f == 0 {
		B = 0
		goto c
	}
	m.StepsLeft = b - 1
	eC = Fn5041(m, f)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	B = eC
c:
	eI = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+38)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	aK = aH
	d = j
	cn = 0
	goto z
v:
	aH = bS
	j = L
	goto D
a7:
	if q == 0 {
		goto v
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bX == 10 {
		goto a8
	}
	au = bX
	r = q
a9:
	if au&255 == 6 {
		goto ba
	}
	b1 = au
bb:
	if b1&255 == 4 {
		goto bc
	}
	m.StepsLeft = b - 1
	dZ = Fn4713(m, r, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b2 = dZ
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if f != 0 {
		goto be
	}
	b3 = 9076928
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
	if g != 0 {
		goto bg
	}
	b4 = 9076928
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b4
	b5 = 0
	m.StepsLeft = b - 1
	b6 = Fn4500(m, b5, 8516303, c+16)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if b2 != 0 {
		e = b6
		goto E
	}
	aF = b5
	aG = L
	u = b6
	ck = 0
bi:
	if u == 0 {
		goto j
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if es&64 != 0 {
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	cl = et - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cl
	if cl != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, u)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
j:
	if ck == 0 {
		aH = aF
		j = aG
		goto D
	}
	aK = aF
	d = aG
	cn = 1
	goto z
k:
	goto a7
h:
	q = 0
	goto k
av:
	dI = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(dI) <= uint32(at) {
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bT = dJ + 192
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+8)))
	if dK != 0 {
		q = bT
		goto k
	}
	goto h
ax:
	dN = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if dN == 0 {
		q = N
		goto k
	}
	goto ay
E:
	d2 = 57623964
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b7 == 0 {
		goto bj
	}
	aw = b7
bk:
	ax = *(*int32)(unsafe.Add(a, _consts[90]))
	d5 = *(*int32)(unsafe.Add(a, _consts[91]))
	b8 = *(*int32)(unsafe.Add(a, uint32(ax+(d5|aw)<<2)))
	if b8 == -1 {
		goto F
	}
	ay = b8 + ax
	b9 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if b9 == e {
		aA = ay
		goto G
	}
	P = ay
	Q = b9
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(Q == 0)|base.B2i32(d6 != aw) != 0 {
		goto H
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ca != d7 {
		goto H
	}
	m.StepsLeft = b - 1
	d8 = Fn24540(m, Q+16, e+16, ca)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		aA = P
		goto G
	}
H:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cb == -1 {
		goto F
	}
	az = cb + ax
	cc = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if cc != e {
		P = az
		Q = cc
		goto bl
	}
	aA = az
G:
	aB = aA
bm:
	if aB == 0 {
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[92]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	ea = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if d9 != ea {
		goto l
	}
	cd = 1
	s = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	ce = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	if ce == 0 {
		t = s
		aE = cd
		goto I
	}
	m.StepsLeft = b - 1
	ec = m.T0[ce].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != -1 {
		t = s
		aE = cd
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if 2 <= uint32(cf) {
		goto bn
	}
	m.StepsLeft = b - 1
	ef = Fn4612(m, 57623964, e)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	o = Fn5062(m, 1, 96)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aD
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	ej = ei | aD
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	cg = Fn4982(m, ek+aD)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = cg
	em = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = em + 1
	if ch != 0 {
		goto bo
	}
bp:
	en = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(L)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = eo
	t = o
	aE = 0
I:
	m.StepsLeft = b - 1
	Fn4984(m, L)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if ar != 0 {
		goto bq
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ci = eq
br:
	*(*int32)(unsafe.Add(a, uint32(ci-8))) = t
	cj = 1
	er = *(*int32)(unsafe.Add(a, uint32(t)+48))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = er + cj
	aF = cj
	aG = t
	u = e
	ck = aE
	goto bi
a8:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+16)))
	au = dO
	r = bY + 8
	goto a9
ba:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(O)+16)))
	if dP <= 57 {
		goto bs
	}
	av = O
bt:
	dU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if dU == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av + 16
	if f != 0 {
		goto bu
	}
	bZ = 9076928
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	if g != 0 {
		goto bw
	}
	b0 = 9076928
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b0
	m.StepsLeft = b - 1
	dV = Fn4500(m, 0, 8516324, c+32)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	e = dV
	goto E
J:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	b1 = dX
	goto bb
bs:
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	A = 0
	m.StepsLeft = b - 1
	dR = Fn4706(m, O+16, dQ, A, A, A, A, A)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	av = dT
	goto bt
bu:
	bZ = f
	goto bv
bw:
	b0 = g
	goto bx
bc:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	b2 = dY
	goto bd
be:
	b3 = f
	goto bf
bg:
	b4 = g
	goto bh
bj:
	m.StepsLeft = b - 1
	d3 = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = d4
	goto bk
F:
	aB = 0
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = cf - 1
	m.StepsLeft = b - 1
	Fn96(m, aC)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto l
bo:
	base.MemoryCopy(m, cg, e+16, ch)
	goto bp
bq:
	ci = l1
	goto br
K:
	m.StepsLeft = b - 1
	eG = Fn5063(m, f)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	B = eG
	goto c
by:
	m.StepsLeft = b - 1
	eE = Fn5063(m, g)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eE
	if f != 0 {
		goto K
	}
	B = 0
	goto c
a4:
	m.StepsLeft = b - 1
	ew = Fn5063(m, aI)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ew
	if g != 0 {
		goto by
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aJ
	if f == aJ {
		B = aJ
		goto c
	}
	goto K
a5:
	m.StepsLeft = b - 1
	eA = Fn5041(m, g)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cm = eA
	goto a6
aR:
	co = 2
	goto aS
aT:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eQ == 0 {
		goto A
	}
	goto aU
aV:
	eU = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(aL))) = eU
	eV = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = eV
	goto aW
bz:
	if aK != 0 {
		goto bA
	}
bB:
	cA = c + 136
	fg = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, _consts[89])) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	*(*int32)(unsafe.Add(a, _consts[88])) = fh
	fi = *(*int32)(unsafe.Add(a, _consts[84]))
	if fi != 0 {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	fk = Fn524(m, fj, 8778320, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
aX:
	eW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		goto bz
	}
	if aK == 0 {
		goto L
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e1 = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	e2 = Fn111(m, eZ, e0, d, e1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		goto L
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn24279(m, cq, 1, 8393865, cq)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l
	goto aY
C:
	cz = c + 136
	fd = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, _consts[89])) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*int32)(unsafe.Add(a, _consts[88])) = fe
	goto b
a0:
	ct = R
	cu = R + 1
	aO = cs
	cv = n + 16
	goto a1
a2:
	if cw == 10 {
		goto bC
	}
	cy = n
bD:
	m.StepsLeft = b - 1
	fb = Fn22903(m, d, ct, cy, 4)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto a3
bC:
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = fa + 8
	goto bD
bA:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ff - 1
	goto bB
}
func Fn24050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, aZ, ak, hM, c9, hN, c, hO, da, db, a0, hP, dc, hQ, hR, hS int32
	var dd, U, al, hT, de, df, dg, hU, a1, dh, hV, di, dj, dk, hW, a2 int32
	var hX, dl, dm, dn, hY, a3, hZ, do, dp, dq, h0, a4, h1, dr, ds, dt int32
	var h2, a5, h3, du, dv, dw, h4, a6, h5, dx, dy, h6, a7, h7, dz, dA int32
	var h8, a8, h9, dB, dC, ia, a9, ib, dD, dE, dF, ic, V, id, dG, dH int32
	var dI, ie, O, ba, ig, dJ, dK, dL, ih, bb, ii, dM, dN, dO, ij, bc int32
	var ik, dP, dQ, dR, il, bd, im, dS, dT, in, be, io, dU, dV, ip, bf int32
	var am, iq, ir, is, dW, dX, dY, dZ, it, d0, iu, iv, iw, d1, ix, e int32
	var E, iy, iz, iA, iB, iC, bg, d2, bh, iD, bi, W, l, an, n, d3 int32
	var F, iE, d4, bj, ao, bk, d5, d6, d7, d8, bl, d9, ea, bm, eb, ec int32
	var bn, bo, bp, iF, ed, ap, bq, aq, ee, ef, eg, o, p, v, eh, ei int32
	var ej, ek, el, em, en, G, eo, ep, iG, iH, br, iI, iJ, iK, bs, i int32
	var eq, iL, A, er, iM, ar, es, bt, as, et, iN, q, eu, ev, at, au int32
	var ew, iO, bu, iP, H, iQ, ex, ey, ez, iR, bv, av, eA, iS, eB, aw int32
	var eC, iT, B, eD, bw, iU, iV, iW, I, iX, iY, iZ, i0, bx, eE, by int32
	var i1, bz, X, r, ax, s, eF, J, i2, eG, bA, ay, bB, eH, eI, eJ int32
	var eK, bC, eL, eM, bD, eN, eO, bE, bF, bG, i3, eP, az, bH, aA, eQ int32
	var eR, eS, t, u, w, eT, eU, eV, eW, eX, eY, eZ, K, e0, e1, i4 int32
	var i5, j, e2, i6, aB, bI, e3, i7, P, i8, i9, ja, jb, e4, x, jc int32
	var bJ, jd, e5, je, bK, bL, e6, e7, e8, e9, aC, aD, aE, bM, C, jf int32
	var jg, jh, fa, fb, bN, ji, fc, jj, jk, k, fd, jl, aF, bO, fe, jm int32
	var Q, jn, jo, jp, jq, ff, y, jr, bP, js, fg, jt, bQ, bR, fh, fi int32
	var fj, fk, aG, aH, aI, bS, R, ju, jv, jw, fl, aJ, fm, bT, fn, fo int32
	var Y, aK, jx, fp, fq, fr, fs, ft, Z, aL, jy, fu, fv, fw, fx, fy int32
	var bU, S, bV, bW, fz, fA, L, fB, jz, aM, d, fC, bX, bY, jA, jB int32
	var fD, bZ, jC, jD, fE, jE, jF, fF, aa, fG, fH, b0, jG, jH, fI, ab int32
	var jI, jJ, fJ, jK, jL, fK, fL, jM, b1, ac, jN, fM, jO, jP, jQ, jR int32
	var fN, fO, jS, b2, fP, jT, jU, jV, jW, fQ, jX, jY, fR, jZ, j0, fS int32
	var j1, j2, j3, j4, b3, j5, j6, j7, j8, j9, ka, kb, kc, f, kd, ke int32
	var fT, kf, fU, kg, fV, b4, kh, fW, fX, ki, aN, kj, kk, fY, kl, km int32
	var fZ, kn, f0, f1, ko, b5, kp, f2, f3, kq, b6, kr, ks, kt, ku, kv int32
	var f4, f5, f6, kw, ad, kx, aO, f7, aP, f8, f9, ae, aQ, ky, ga, gb int32
	var gc, gd, ge, af, aR, kz, gf, gg, gh, gi, gj, b7, T, gk, b8, b9 int32
	var gl, gm, N, gn, kA, aS, g, gp, kB, gq, gr, gs, kC, ca, gt, kD int32
	var kE, gu, kF, gv, gw, cb, kG, gx, kH, kI, kJ, gy, gz, gA, kK, cc int32
	var gB, gC, kL, kM, kN, kO, kP, kQ, kR, gD, gE, gF, kS, cd, kT, kU int32
	var D, gG, gH, ce, gI, z, ag, aT, aU, ah, kV, cf, ai, aV, gJ, kW int32
	var kX int32
	var kY, kZ, gK, cg, ch, k0, gL, aW, gM, ci, gN, k1, cj, gO, k2, ck int64
	var gP, k3, cl, gQ, k4, cm, gR, k5, cn, gS, k6, co, gT, k7, cp, gU int64
	var k8, cq, gV, k9, cr, gW, la, cs, gX, lb, ct, gY, lc, cu, gZ, ld int64
	var cv, g0, le, cw, g1, lf, cx, g2, lg, g3, g4, g5, lh, li, g6, g7 int64
	var g8, g9, lj, ha, hb, hc, hd, he, hf, hg, hh, hi, lk, ll, lm, aX int64
	var ln, hj, cy, lo, lp, cz, hk, lq, lr, cA, ls, cB, hl, lt, lu, cC int64
	var cD, hm, lv, lw, cE, lx, hn, cF, ly, cG, ho, lz, lA, cH, lB, cI int64
	var hp, lC, lD, cJ, cK, hq, lE, lF, lG, hr, hs, lH, cL, ht, lI, hu int64
	var lJ, lK, cM, hv, lL, lM, cN, lN, cO, hw, lO, lP, cP, lQ, cQ, hx int64
	var lR, lS, cR, hy, aY, cS, hz, lT, hA, cT, lU, cU, hB, lV, cV, hC int64
	var lW, lX, cW, cX, hD, lY, lZ, cY, cZ, hE, l8, c0, hF, l9, c1, c2 int64
	var hG, hH, hI, ma, c3, c4, hJ, mb, c5, c6, mc, hK, c7, md, c8, hL int64
	var me, h int64
	_, _, _, _ = iE, i2, i8, jn
	aj = m.G0
	aZ = aj + -64
	m.G0 = aZ
	if l3 != 0 {
		goto br
	}
	ak = 46
bs:
	if l2 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	c9 = Fn24010(m, l1, base.I64_extend_i32_u(ak), aj+-48, l7)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto b
	}
	if c9 == 0 {
		goto i
	}
	c = c9
bu:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hO != 1 {
		goto D
	}
	cg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ch = 4 + cg
	if uint64(ch) < uint64(cg) {
		goto D
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ch) <= uint64(k0) {
		goto bv
	}
D:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(da)
	a0 = da
E:
	hP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if l3 != 0 {
		goto bw
	}
	dc = 9076922
bx:
	hQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if hP != hQ {
		goto by
	}
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	dd = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(l0))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dd
	U = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(U))) = aW
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = al
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = al
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = gM
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = -2118778880
	*(*uint16)(unsafe.Add(a, uint32(l0)+68)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = gM
	if l3 != 0 {
		goto bz
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hT != 1 {
		goto F
	}
	ci = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(ci) {
		goto F
	}
	gN = ci + 2
	k1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gN) <= uint64(k1) {
		goto bA
	}
F:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(de)
	a1 = de
G:
	dh = a1
bB:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(dh)
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hV != 1 {
		goto H
	}
	cj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cj) {
		goto H
	}
	gO = cj + 2
	k2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gO) <= uint64(k2) {
		goto bC
	}
H:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(di)
	a2 = di
I:
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(a2)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hX != 1 {
		goto J
	}
	ck = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(ck) {
		goto J
	}
	gP = ck + 2
	k3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gP) <= uint64(k3) {
		goto bD
	}
J:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dl)
	a3 = dl
K:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(a3)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hZ != 1 {
		goto L
	}
	cl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cl) {
		goto L
	}
	gQ = cl + 2
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gQ) <= uint64(k4) {
		goto bE
	}
L:
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(do)
	a4 = do
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h1 != 1 {
		goto N
	}
	cm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cm) {
		goto N
	}
	gR = cm + 2
	k5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gR) <= uint64(k5) {
		goto bF
	}
N:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dr)
	a5 = dr
O:
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(a5)
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h3 != 1 {
		goto P
	}
	cn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cn) {
		goto P
	}
	gS = cn + 2
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gS) <= uint64(k6) {
		goto bG
	}
P:
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(du)
	a6 = du
Q:
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(a6)
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h5 != 1 {
		goto R
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(co) {
		goto R
	}
	gT = co + 4
	k7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gT) <= uint64(k7) {
		goto bH
	}
R:
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dx)
	a7 = dx
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a7
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h7 != 1 {
		goto T
	}
	cp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(cp) {
		goto T
	}
	gU = cp + 4
	k8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gU) <= uint64(k8) {
		goto bI
	}
T:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dz)
	a8 = dz
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_u(a8)
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h9 != 1 {
		goto V
	}
	cq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(cq) {
		goto V
	}
	gV = cq + 4
	k9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gV) <= uint64(k9) {
		goto bJ
	}
V:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dB)
	a9 = dB
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(a9)
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ib != 1 {
		goto X
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cr) {
		goto X
	}
	gW = cr + 2
	la = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gW) <= uint64(la) {
		goto bK
	}
X:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dD)
	V = dD
Y:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if id != 1 {
		goto Z
	}
	cs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cs) {
		goto Z
	}
	gX = cs + 2
	lb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gX) <= uint64(lb) {
		goto bL
	}
Z:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dG)
	O = dG
aa:
	if l3 != 0 {
		goto bM
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ig != 1 {
		goto ab
	}
	ct = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(ct) {
		goto ab
	}
	gY = ct + 2
	lc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gY) <= uint64(lc) {
		goto bN
	}
ab:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dJ)
	bb = dJ
ac:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ii != 1 {
		goto ad
	}
	cu = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cu) {
		goto ad
	}
	gZ = cu + 2
	ld = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(gZ) <= uint64(ld) {
		goto bO
	}
ad:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dM)
	bc = dM
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bc
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ik != 1 {
		goto af
	}
	cv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551613 < uint64(cv) {
		goto af
	}
	g0 = cv + 2
	le = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(g0) <= uint64(le) {
		goto bP
	}
af:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dP)
	bd = dP
ag:
	*(*uint16)(unsafe.Add(a, uint32(l0)+68)) = uint16(bd)
	im = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if im != 1 {
		goto ah
	}
	cw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(cw) {
		goto ah
	}
	g1 = cw + 4
	lf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(g1) <= uint64(lf) {
		goto bQ
	}
ah:
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dS)
	be = dS
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = be
	io = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if io != 1 {
		goto aj
	}
	cx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(cx) {
		goto aj
	}
	g2 = cx + 4
	lg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(g2) <= uint64(lg) {
		goto bR
	}
aj:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dU)
	bf = dU
ak:
	am = bb
	g3 = base.I64_extend_i32_u(bf)
bS:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = g3
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iq == 0 {
		goto bT
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dW
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	dY = 1
	if dX&64 != 0 {
		goto bU
	}
	dZ = dY
bV:
	it = (dW - dX&dY) & dZ
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(it)
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	d0 = O + V + am
	g5 = base.I64_extend_i32_u(d0)
	if l2 != 0 {
		goto bW
	}
	if c != 0 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	d1 = Fn24010(m, l1, g5, 0, l7)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto b
	}
	if d1 == 0 {
		goto i
	}
	e = d1
bZ:
	if V == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	E = Fn24021(m, e, l1, V, 1, l7)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	if E == 0 {
		goto b0
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if iC&8 == 0 {
		goto p
	}
	bg = 0
	if E == bg {
		goto b1
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if d2 == 0 {
		goto b2
	}
	eo = d2
b3:
	ep = eo
b4:
	if ep != 5 {
		goto p
	}
	if l7 != 0 {
		goto b5
	}
b6:
	g8 = -1
	if l2 != 0 {
		h = g8
		goto a
	}
	if e != 0 {
		goto b7
	}
b8:
	h = g8
a:
	m.G0 = aZ - -64
	m.StepsLeft = b
	return h
br:
	ak = 30
	goto bs
al:
	if e != 0 {
		goto b9
	}
ca:
	h = -1
	goto a
q:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j5 == 0 {
		goto cb
	}
	if l2 == 0 {
		goto cc
	}
cd:
	if l3 == 0 {
		goto r
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ka&8 == 0 {
		goto r
	}
	aY = -1
	m.StepsLeft = b - 1
	kb = Fn23986(m, l1, l5, 1)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto b
	}
	if kb != 0 {
		h = aY
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn24010(m, l1, 24, aj+-48, l7)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto b
	}
	if f == 0 {
		h = aY
		goto a
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ke != 1 {
		goto am
	}
	cS = *(*int64)(unsafe.Add(a, uint32(f)+16))
	hz = cS + 4
	if uint64(hz) < uint64(cS) {
		goto am
	}
	lT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(hz) <= uint64(lT) {
		goto ce
	}
am:
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(fT)
	fU = fT
cf:
	kg = *(*int32)(unsafe.Add(a, uint32(fU)))
	if kg == 134695760 {
		goto cg
	}
ch:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kh != 1 {
		goto an
	}
	cU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551611 < uint64(cU) {
		goto an
	}
	hB = cU + 4
	lV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(hB) <= uint64(lV) {
		goto ci
	}
an:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(fW)
	aN = fW
ao:
	if l4 != 0 {
		goto cj
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kn != 1 {
		goto ap
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551611 < uint64(cZ) {
		goto ap
	}
	hE = cZ + 4
	l8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(hE) <= uint64(l8) {
		goto ck
	}
ap:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(f0)
	b5 = f0
aq:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kp != 1 {
		goto ar
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551611 < uint64(c0) {
		goto ar
	}
	hF = c0 + 4
	l9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(hF) <= uint64(l9) {
		goto cl
	}
ar:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(f2)
	b6 = f2
as:
	c1 = base.I64_extend_i32_u(b5)
	c2 = base.I64_extend_i32_u(b6)
cm:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kr == 0 {
		goto cn
	}
	if f != 0 {
		goto co
	}
cp:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f4 != aN {
		goto cq
	}
	f5 = 0
cr:
	if f5 != 0 {
		goto at
	}
	hG = *(*int64)(unsafe.Add(a, uint32(fl)))
	if base.B2i32(base.B2i32(hG == 0) == 0)&base.B2i32(c1 != hG) != 0 {
		goto at
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(hH == 0)|base.B2i32(hH == c2) != 0 {
		goto cs
	}
at:
	f6 = 21
	if l7 != 0 {
		goto ct
	}
cu:
	h = aY
	goto a
i:
	h = -1
	goto a
bt:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if hM == 1 {
		goto cv
	}
	gK = 0
cw:
	if uint64(base.I64_extend_i32_u(ak)) <= uint64(gK) {
		c = l2
		goto bu
	}
	if l7 != 0 {
		goto cx
	}
cy:
	h = -1
	goto a
cv:
	kY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	gK = kY - kZ
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 19
	goto cy
b:
	m.StepsLeft = b
	return 0
bv:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if db != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ch
		a0 = db + base.I32_wrap_i64(cg)
		goto E
	}
	a0 = 0
	goto E
bw:
	dc = 9076917
	goto bx
by:
	if l7 != 0 {
		goto cz
	}
cA:
	gL = -1
	if l2 != 0 {
		h = gL
		goto a
	}
	if c != 0 {
		goto cB
	}
cC:
	h = gL
	goto a
cz:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 19
	goto cA
cB:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hR == 1 {
		goto cD
	}
cE:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto cC
cD:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24566(m, hS)
	a = m.M
	b = m.StepsLeft
	goto cE
bz:
	dh = 0
	goto bB
bA:
	df = 0
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dg == df {
		a1 = df
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gN
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(dg+base.I32_wrap_i64(ci)))))
	a1 = hU
	goto G
bC:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dk == dj {
		a2 = dj
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gO
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(dk+base.I32_wrap_i64(cj)))))
	a2 = hW
	goto I
bD:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dn == dm {
		a3 = dm
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gP
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(dn+base.I32_wrap_i64(ck)))))
	a3 = hY
	goto K
bE:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq == dp {
		a4 = dp
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gQ
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(dq+base.I32_wrap_i64(cl)))))
	a4 = h0
	goto M
bF:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dt == ds {
		a5 = ds
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gR
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(dt+base.I32_wrap_i64(cm)))))
	a5 = h2
	goto O
bG:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dw == dv {
		a6 = dv
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gS
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(dw+base.I32_wrap_i64(cn)))))
	a6 = h4
	goto Q
bH:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dy != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = gT
		h6 = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_wrap_i64(co))))
		a7 = h6
		goto S
	}
	a7 = 0
	goto S
bI:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dA != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = gU
		h8 = *(*int32)(unsafe.Add(a, uint32(dA+base.I32_wrap_i64(cp))))
		a8 = h8
		goto U
	}
	a8 = 0
	goto U
bJ:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dC != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = gV
		ia = *(*int32)(unsafe.Add(a, uint32(dC+base.I32_wrap_i64(cq))))
		a9 = ia
		goto W
	}
	a9 = 0
	goto W
bK:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dF == dE {
		V = dE
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gW
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(dF+base.I32_wrap_i64(cr)))))
	V = ic
	goto Y
bL:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dI == dH {
		O = dH
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gX
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(dI+base.I32_wrap_i64(cs)))))
	O = ie
	goto aa
bM:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ba
	*(*uint16)(unsafe.Add(a, uint32(l0)+68)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ba
	am = 0
	g3 = 0
	goto bS
bN:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dL == dK {
		bb = dK
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gY
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(dL+base.I32_wrap_i64(ct)))))
	bb = ih
	goto ac
bO:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dO == dN {
		bc = dN
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gZ
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(dO+base.I32_wrap_i64(cu)))))
	bc = ij
	goto ae
bP:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dR == dQ {
		bd = dQ
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g0
	il = int32(*(*uint16)(unsafe.Add(a, uint32(dR+base.I32_wrap_i64(cv)))))
	bd = il
	goto ag
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dT != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g1
		in = *(*int32)(unsafe.Add(a, uint32(dT+base.I32_wrap_i64(cw))))
		be = in
		goto ai
	}
	be = 0
	goto ai
bR:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dV != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g2
		ip = *(*int32)(unsafe.Add(a, uint32(dV+base.I32_wrap_i64(cx))))
		bf = ip
		goto ak
	}
	bf = 0
	goto ak
bT:
	if l7 != 0 {
		goto cF
	}
cG:
	g4 = -1
	if l2 != 0 {
		h = g4
		goto a
	}
	if c != 0 {
		goto cH
	}
cI:
	h = g4
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 20
	goto cG
cH:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ir == 1 {
		goto cJ
	}
cK:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24566(m, is)
	a = m.M
	b = m.StepsLeft
	goto cK
bU:
	dZ = -1
	goto bV
bW:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iu == 1 {
		goto cL
	}
	g6 = 0
cM:
	if uint64(g5) <= uint64(g6) {
		e = c
		goto bZ
	}
	if l7 != 0 {
		goto cN
	}
cO:
	h = -1
	goto a
cL:
	lh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	li = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g6 = lh - li
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto cO
bX:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if iv == 1 {
		goto cP
	}
cQ:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto bY
cP:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24566(m, iw)
	a = m.M
	b = m.StepsLeft
	goto cQ
p:
	if O == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	br = Fn24020(m, e, l1, O, 0, l7)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto b
	}
	if br == 0 {
		goto cR
	}
	if l3 != 0 {
		goto cS
	}
	bs = l0 + 56
cT:
	m.StepsLeft = b - 1
	i = Fn24009(m, br, base.I64_extend_i32_u(O))
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto cU
	}
	eD = 0
	m.StepsLeft = b - 1
	Fn23968(m, l7, 14, eD)
	a = m.M
	b = m.StepsLeft
	bw = eD
av:
	m.StepsLeft = b - 1
	Fn24566(m, br)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto cV
	}
	if l3 == 0 {
		goto au
	}
	iW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(iW)
au:
	if am == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	I = Fn24021(m, e, l1, am, 0, l7)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	if I == 0 {
		goto cW
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if i0&8 == 0 {
		goto s
	}
	bx = 0
	if I == bx {
		goto cX
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if eE == 0 {
		goto cY
	}
	e0 = eE
cZ:
	e1 = e0
c0:
	if e1 != 5 {
		goto s
	}
	if l7 != 0 {
		goto c1
	}
c2:
	hd = -1
	if l2 != 0 {
		h = hd
		goto a
	}
	if e != 0 {
		goto c3
	}
c4:
	h = hd
	goto a
b0:
	iz = *(*int32)(unsafe.Add(a, uint32(l7)))
	if iz == 17 {
		goto c5
	}
c6:
	g7 = -1
	if l2 != 0 {
		h = g7
		goto a
	}
	if e != 0 {
		goto c7
	}
c8:
	h = g7
	goto a
c5:
	if l7 != 0 {
		goto c9
	}
da:
	goto c6
c9:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto da
c7:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iA == 1 {
		goto db
	}
dc:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto c8
db:
	iB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, iB)
	a = m.M
	b = m.StepsLeft
	goto dc
b1:
	ep = 1
	goto b4
b2:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if bh == 0 {
		goto dd
	}
	iD = *(*int32)(unsafe.Add(a, uint32(E)))
	bi = 1
	W = 0
	l = bg
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = W + iD
	n = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 0 <= base.I32_extend8_s(n) {
		goto df
	}
	F = 1
	iE = base.B2i32(n&224 == 192)
	if n&224 == 192 {
		goto dg
	}
	if n&240 == 224 {
		goto dh
	}
	d4 = 0
	if n&248 != 240 {
		o = d4
		p = l
		v = F
		goto c
	}
	bj = d4
	ao = 3
	bk = 7
aw:
	d5 = W + ao
	if uint32(bh) <= uint32(d5) {
		goto di
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if d6&192 != 128 {
		goto dj
	}
	d7 = n & bk
	d8 = d7 << 6
	bl = d8 | d6&63
	if n&224 == 192 {
		goto dk
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if d9&192 != 128 {
		goto dl
	}
	ea = bl << 6
	bm = ea | d9&63
	if bj != 0 {
		goto dm
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(an)+3)))
	if eb&192 != 128 {
		goto dn
	}
	ec = bm << 6
	bn = ec | eb&63
	bo = ec
	bp = bm
ax:
	iF = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[93])))
	if uint32(bn) < uint32(iF) {
		goto do
	}
	ed = 0
	if base.B2i32(bp&131040 == 864)|base.B2i32(1114111 < uint32(bo)) != 0 {
		o = ed
		p = l
		v = F
		goto c
	}
	ap = ed
	bq = d5
	aq = l
ay:
	ee = bq + 1
	if uint32(ee) < uint32(bh) {
		bi = ap
		W = ee
		l = aq
		goto de
	}
	ef = ap
	eg = aq
dp:
	o = ef
	p = eg
	v = 0
c:
	switch int32(2) {
	case 0:
		goto dq
	case 1:
		goto dr
	case 2, 3:
		goto ds
	default:
		G = 4
	case 5:
		goto dt
	}
g:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = G
	eo = G
	goto b3
dd:
	ef = 1
	eg = bg
	goto dp
df:
	if int32(1)<<(uint(n)%32)&9728 != 0 {
		goto du
	}
	d3 = 0
dv:
	if base.B2i32(31 < uint32(n))|d3 != 0 {
		ap = bi
		bq = W
		aq = l
		goto ay
	}
	ap = bi
	bq = W
	aq = 1
	goto ay
du:
	d3 = base.B2i32(uint32(n) <= 13)
	goto dv
dg:
	bj = 0
	ao = 1
	bk = 31
	goto aw
dh:
	bj = 1
	ao = 2
	bk = 15
	goto aw
di:
	o = 0
	p = l
	v = F
	goto c
dj:
	o = 0
	p = l
	v = F
	goto c
dk:
	bn = bl
	bo = d8
	bp = d7
	goto ax
dl:
	o = 0
	p = l
	v = F
	goto c
dm:
	bn = bm
	bo = ea
	bp = bl
	goto ax
dn:
	o = 0
	p = l
	v = F
	goto c
do:
	o = 0
	p = l
	v = F
	goto c
dt:
	G = 5
	goto g
dq:
	ek = 1
	if (o^-1|p)&ek == 0 {
		G = ek
		goto g
	}
	el = 4
	if o&p != 0 {
		goto dw
	}
	em = 3
dx:
	if v != 0 {
		goto dy
	}
	en = em
dz:
	G = en
	goto g
dr:
	if p != 0 {
		goto dA
	}
	ei = 1
dB:
	if o != 0 {
		goto dC
	}
	ej = 5
dD:
	G = ej
	goto g
ds:
	if v != 0 {
		goto dE
	}
	eh = 2
dF:
	G = eh
	goto g
dE:
	eh = 5
	goto dF
dA:
	ei = 5
	goto dB
dC:
	ej = ei
	goto dD
dw:
	em = el
	goto dx
dy:
	en = el
	goto dz
b5:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto b6
b7:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iG == 1 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto b8
dG:
	iH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, iH)
	a = m.M
	b = m.StepsLeft
	goto dH
cR:
	g9 = -1
	if l2 != 0 {
		h = g9
		goto a
	}
	if e != 0 {
		goto dI
	}
dJ:
	h = g9
	goto a
dI:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iJ == 1 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto dJ
dK:
	iK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, iK)
	a = m.M
	b = m.StepsLeft
	goto dL
cS:
	bs = U
	goto cT
cU:
	eq = 0
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iL == eq {
		H = eq
		goto t
	}
	A = 0
	er = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lj = Fn24007(m, i)
	a = m.M
	b = m.StepsLeft
	if uint64(lj) < 4 {
		goto dN
	}
	m.StepsLeft = b - 1
	iM = Fn24003(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn24003(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn24001(m, i, base.I64_extend_i32_u(ar))
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	q = Fn24565(m, 12)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto dP
	}
dQ:
	at = 0
	m.StepsLeft = b - 1
	Fn23968(m, l7, 14, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn23999(m, i)
	a = m.M
	b = m.StepsLeft
	if A == at {
		B = at
		goto d
	}
	au = A
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	iO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	Fn24566(m, iO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, au)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		au = ew
		goto dR
	}
	B = at
d:
	bw = B
	goto av
t:
	m.StepsLeft = b - 1
	iQ = Fn24000(m, i)
	a = m.M
	b = m.StepsLeft
	if iQ != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	ha = Fn24007(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ex = Fn24001(m, i, ha&4294967295)
	a = m.M
	b = m.StepsLeft
	ey = 0
	ez = base.I32_wrap_i64(ha)
	if base.B2i32(ex == ey)|base.B2i32(3 < uint32(ez)) == ey {
		goto dS
	}
dT:
	m.StepsLeft = b - 1
	Fn23968(m, l7, 21, 17)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn23999(m, i)
	a = m.M
	b = m.StepsLeft
	bv = 0
	if H == bv {
		B = bv
		goto d
	}
	av = H
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	iS = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.StepsLeft = b - 1
	Fn24566(m, iS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, av)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		av = eA
		goto dU
	}
	B = bv
	goto d
dV:
	H = bu
	goto t
dN:
	H = A
	goto t
dO:
	m.StepsLeft = b - 1
	Fn23968(m, l7, 21, 18)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn23999(m, i)
	a = m.M
	b = m.StepsLeft
	bt = 0
	if A == bt {
		B = bt
		goto d
	}
	as = A
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(as)))
	iN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn24566(m, iN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, as)
	a = m.M
	b = m.StepsLeft
	if et != 0 {
		as = et
		goto dW
	}
	B = bt
	goto d
aA:
	if A != 0 {
		goto dX
	}
	bu = q
dY:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iP != 0 {
		A = bu
		er = q
		goto dM
	}
	goto dV
dZ:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	goto aA
dP:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(ar)
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(iM)
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	if ar == eu {
		goto dZ
	}
	m.StepsLeft = b - 1
	ev = Fn24031(m, es, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ev
	if ev != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn24566(m, q)
	a = m.M
	b = m.StepsLeft
	goto dQ
dX:
	*(*int32)(unsafe.Add(a, uint32(er))) = q
	bu = A
	goto dY
az:
	m.StepsLeft = b - 1
	Fn23999(m, i)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto d0
	}
	eB = 1
	if H == 0 {
		B = eB
		goto d
	}
	aw = H
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aw)))
	iT = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	m.StepsLeft = b - 1
	Fn24566(m, iT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, aw)
	a = m.M
	b = m.StepsLeft
	if eC != 0 {
		aw = eC
		goto d1
	}
	B = eB
	goto d
dS:
	m.StepsLeft = b - 1
	iR = Fn24540(m, ex, 56365138, ez)
	a = m.M
	b = m.StepsLeft
	if iR == 0 {
		goto az
	}
	goto dT
d0:
	*(*int32)(unsafe.Add(a, uint32(bs))) = H
	bw = 1
	goto av
cV:
	hb = -1
	if l2 != 0 {
		h = hb
		goto a
	}
	if e != 0 {
		goto d2
	}
d3:
	h = hb
	goto a
d2:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iU == 1 {
		goto d4
	}
d5:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto d3
d4:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, iV)
	a = m.M
	b = m.StepsLeft
	goto d5
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e2 = 0
	i6 = m.G0
	aB = i6 - 16
	m.G0 = aB
	m.StepsLeft = b - 1
	bI = Fn24041(m, l0+52, aB+14, 28789, 768, e2)
	a = m.M
	b = m.StepsLeft
	if bI == e2 {
		goto d6
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+14)))
	if uint32(e3) < 5 {
		goto d7
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if i7 != 1 {
		goto d8
	}
	m.StepsLeft = b - 1
	P = Fn24009(m, bI, base.I64_extend_i32_u(e3)&65535)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto d9
	}
	m.StepsLeft = b - 1
	i8 = Fn24006(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i9 = Fn24004(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ja = Fn24023(m, j)
	a = m.M
	b = m.StepsLeft
	if i9 != ja {
		goto ea
	}
	m.StepsLeft = b - 1
	he = Fn24007(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jb = Fn24001(m, P, he&65535)
	a = m.M
	b = m.StepsLeft
	e4 = 0
	m.StepsLeft = b - 1
	x = Fn24028(m, jb, base.I32_wrap_i64(he)&65535, 2048, e4)
	a = m.M
	b = m.StepsLeft
	if x == e4 {
		goto eb
	}
	if l6 == 0 {
		aD = x
		aE = j
		goto u
	}
	m.StepsLeft = b - 1
	jc = Fn24024(m, j, x)
	a = m.M
	b = m.StepsLeft
	if jc != 0 {
		aD = x
		aE = j
		goto u
	}
	bJ = 1
	jd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jd == bJ {
		aC = bJ
		goto v
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if e5 == 0 {
		aC = bJ
		goto v
	}
	je = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = e5 - 1
	bL = je
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	e7 = 0
	e8 = base.B2i32(e7 <= e6)
	if e6 < e7 {
		aC = e8
		goto v
	}
	e9 = 1
	if bK != 0 {
		bK = bK - e9
		bL = bL + e9
		goto ec
	}
	aC = e8
v:
	if aC == 0 {
		aD = x
		aE = j
		goto u
	}
	aD = 0
	aE = x
u:
	m.StepsLeft = b - 1
	Fn24025(m, aE)
	a = m.M
	b = m.StepsLeft
	bM = aD
aB:
	m.StepsLeft = b - 1
	Fn23999(m, P)
	a = m.M
	b = m.StepsLeft
	C = bM
j:
	m.G0 = aB + 16
	if C == 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	if l6 == 0 {
		goto k
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if fa == 0 {
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(C)))
	bN = fb
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if ji != 0 {
		goto ef
	}
	if l7 != 0 {
		goto eg
	}
eh:
	hg = -1
	if l2 != 0 {
		h = hg
		goto a
	}
	if e != 0 {
		goto ei
	}
ej:
	h = hg
	goto a
cW:
	hc = -1
	if l2 != 0 {
		h = hc
		goto a
	}
	if e != 0 {
		goto ek
	}
el:
	h = hc
	goto a
ek:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iY == 1 {
		goto em
	}
en:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto el
em:
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, iZ)
	a = m.M
	b = m.StepsLeft
	goto en
cX:
	e1 = 1
	goto c0
cY:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if by == 0 {
		goto eo
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(I)))
	bz = 1
	X = 0
	r = bx
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = X + i1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if 0 <= base.I32_extend8_s(s) {
		goto eq
	}
	J = 1
	i2 = base.B2i32(s&224 == 192)
	if s&224 == 192 {
		goto er
	}
	if s&240 == 224 {
		goto es
	}
	eG = 0
	if s&248 != 240 {
		t = eG
		u = r
		w = J
		goto e
	}
	bA = eG
	ay = 3
	bB = 7
aC:
	eH = X + ay
	if uint32(by) <= uint32(eH) {
		goto et
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if eI&192 != 128 {
		goto eu
	}
	eJ = s & bB
	eK = eJ << 6
	bC = eK | eI&63
	if s&224 == 192 {
		goto ev
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if eL&192 != 128 {
		goto ew
	}
	eM = bC << 6
	bD = eM | eL&63
	if bA != 0 {
		goto ex
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+3)))
	if eN&192 != 128 {
		goto ey
	}
	eO = bD << 6
	bE = eO | eN&63
	bF = eO
	bG = bD
aD:
	i3 = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[93])))
	if uint32(bE) < uint32(i3) {
		goto ez
	}
	eP = 0
	if base.B2i32(bG&131040 == 864)|base.B2i32(1114111 < uint32(bF)) != 0 {
		t = eP
		u = r
		w = J
		goto e
	}
	az = eP
	bH = eH
	aA = r
aE:
	eQ = bH + 1
	if uint32(eQ) < uint32(by) {
		bz = az
		X = eQ
		r = aA
		goto ep
	}
	eR = az
	eS = aA
eA:
	t = eR
	u = eS
	w = 0
e:
	switch int32(2) {
	case 0:
		goto eB
	case 1:
		goto eC
	case 2, 3:
		goto eD
	default:
		K = 4
	case 5:
		goto eE
	}
h:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = K
	e0 = K
	goto cZ
eo:
	eR = 1
	eS = bx
	goto eA
eq:
	if int32(1)<<(uint(s)%32)&9728 != 0 {
		goto eF
	}
	eF = 0
eG:
	if base.B2i32(31 < uint32(s))|eF != 0 {
		az = bz
		bH = X
		aA = r
		goto aE
	}
	az = bz
	bH = X
	aA = 1
	goto aE
eF:
	eF = base.B2i32(uint32(s) <= 13)
	goto eG
er:
	bA = 0
	ay = 1
	bB = 31
	goto aC
es:
	bA = 1
	ay = 2
	bB = 15
	goto aC
et:
	t = 0
	u = r
	w = J
	goto e
eu:
	t = 0
	u = r
	w = J
	goto e
ev:
	bE = bC
	bF = eK
	bG = eJ
	goto aD
ew:
	t = 0
	u = r
	w = J
	goto e
ex:
	bE = bD
	bF = eM
	bG = bC
	goto aD
ey:
	t = 0
	u = r
	w = J
	goto e
ez:
	t = 0
	u = r
	w = J
	goto e
eE:
	K = 5
	goto h
eB:
	eW = 1
	if (t^-1|u)&eW == 0 {
		K = eW
		goto h
	}
	eX = 4
	if t&u != 0 {
		goto eH
	}
	eY = 3
eI:
	if w != 0 {
		goto eJ
	}
	eZ = eY
eK:
	K = eZ
	goto h
eC:
	if u != 0 {
		goto eL
	}
	eU = 1
eM:
	if t != 0 {
		goto eN
	}
	eV = 5
eO:
	K = eV
	goto h
eD:
	if w != 0 {
		goto eP
	}
	eT = 2
eQ:
	K = eT
	goto h
eP:
	eT = 5
	goto eQ
eL:
	eU = 5
	goto eM
eN:
	eV = eU
	goto eO
eH:
	eY = eX
	goto eI
eJ:
	eZ = eX
	goto eK
c1:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto c2
c3:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if i4 == 1 {
		goto eR
	}
eS:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto c4
eR:
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, i5)
	a = m.M
	b = m.StepsLeft
	goto eS
k:
	if l3 == 0 {
		goto eT
	}
eU:
	fl = l0 + 32
	lk = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if lk == 4294967295 {
		goto aF
	}
	ll = *(*int64)(unsafe.Add(a, uint32(fl)))
	if ll == 4294967295 {
		goto aF
	}
	lm = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if lm != 4294967295 {
		goto q
	}
aF:
	aJ = aj + -50
	fm = 1
	if l3 != 0 {
		goto eV
	}
	bT = 512
eW:
	fn = 0
	if bT&256 == fn {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if fo == 0 {
		goto w
	}
	Y = fo
	aK = fn
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if fm == jx {
		goto eY
	}
	fp = aK
eZ:
	fq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fq != 0 {
		Y = fq
		aK = fp
		goto eX
	}
w:
	if bT&512 == 0 {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ft == 0 {
		goto x
	}
	Z = ft
	aL = 0
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if fm == jy {
		goto e1
	}
	fu = aL
e2:
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fv != 0 {
		Z = fv
		aL = fu
		goto e0
	}
x:
	fy = 0
	m.StepsLeft = b - 1
	Fn23968(m, l7, 9, fy)
	a = m.M
	b = m.StepsLeft
	bU = fy
aG:
	S = bU
aH:
	if S != 0 {
		goto e3
	}
	if l4 == 0 {
		goto q
	}
	if l7 != 0 {
		goto e4
	}
e5:
	if l2 == 0 {
		goto al
	}
	goto i
d6:
	C = j
	goto j
d7:
	C = j
	goto j
d8:
	C = j
	goto j
d9:
	C = j
	goto j
ea:
	bM = j
	goto aB
eb:
	bM = j
	goto aB
ed:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if jf == 0 {
		goto k
	}
	if l7 != 0 {
		goto e6
	}
e7:
	hf = -1
	if l2 != 0 {
		h = hf
		goto a
	}
	if e != 0 {
		goto e8
	}
e9:
	h = hf
	goto a
e6:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 23
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto e7
e8:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if jg == 1 {
		goto fa
	}
fb:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto e9
fa:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, jh)
	a = m.M
	b = m.StepsLeft
	goto fb
ef:
	fc = bN + 1
	if uint32(fc) < uint32(fb+fa) {
		bN = fc
		goto ee
	}
	goto k
eg:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto eh
ei:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if jj == 1 {
		goto fc
	}
fd:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto ej
fc:
	jk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, jk)
	a = m.M
	b = m.StepsLeft
	goto fd
eT:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fd = 0
	jl = m.G0
	aF = jl - 16
	m.G0 = aF
	m.StepsLeft = b - 1
	bO = Fn24041(m, l0+52, aF+14, 25461, 768, fd)
	a = m.M
	b = m.StepsLeft
	if bO == fd {
		goto fe
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+14)))
	if uint32(fe) < 5 {
		goto ff
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if jm != 1 {
		goto fg
	}
	m.StepsLeft = b - 1
	Q = Fn24009(m, bO, base.I64_extend_i32_u(fe)&65535)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	jn = Fn24006(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jo = Fn24004(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jp = Fn24023(m, k)
	a = m.M
	b = m.StepsLeft
	if jo != jp {
		goto fi
	}
	m.StepsLeft = b - 1
	hh = Fn24007(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jq = Fn24001(m, Q, hh&65535)
	a = m.M
	b = m.StepsLeft
	ff = 0
	m.StepsLeft = b - 1
	y = Fn24028(m, jq, base.I32_wrap_i64(hh)&65535, 2048, ff)
	a = m.M
	b = m.StepsLeft
	if y == ff {
		goto fj
	}
	if l6 == 0 {
		aH = y
		aI = k
		goto y
	}
	m.StepsLeft = b - 1
	jr = Fn24024(m, k, y)
	a = m.M
	b = m.StepsLeft
	if jr != 0 {
		aH = y
		aI = k
		goto y
	}
	bP = 1
	js = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if js == bP {
		aG = bP
		goto z
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if fg == 0 {
		aG = bP
		goto z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(y)))
	bQ = fg - 1
	bR = jt
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	fi = 0
	fj = base.B2i32(fi <= fh)
	if fh < fi {
		aG = fj
		goto z
	}
	fk = 1
	if bQ != 0 {
		bQ = bQ - fk
		bR = bR + fk
		goto fk
	}
	aG = fj
z:
	if aG == 0 {
		aH = y
		aI = k
		goto y
	}
	aH = 0
	aI = y
y:
	m.StepsLeft = b - 1
	Fn24025(m, aI)
	a = m.M
	b = m.StepsLeft
	bS = aH
aI:
	m.StepsLeft = b - 1
	Fn23999(m, Q)
	a = m.M
	b = m.StepsLeft
	R = bS
l:
	m.G0 = aF + 16
	if R != 0 {
		goto aJ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ju == 0 {
		goto aJ
	}
	if l7 != 0 {
		goto fl
	}
fm:
	hi = -1
	if l2 != 0 {
		h = hi
		goto a
	}
	if e != 0 {
		goto fn
	}
fo:
	h = hi
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = R
	goto eU
fe:
	R = k
	goto l
ff:
	R = k
	goto l
fg:
	R = k
	goto l
fh:
	R = k
	goto l
fi:
	bS = k
	goto aI
fj:
	bS = k
	goto aI
fl:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto fm
fn:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if jv == 1 {
		goto fp
	}
fq:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto fo
fp:
	jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, jw)
	a = m.M
	b = m.StepsLeft
	goto fq
eV:
	bT = 256
	goto eW
fr:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	if aJ != 0 {
		goto fs
	}
ft:
	if fr == 0 {
		goto fu
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fs != 0 {
		bU = fs
		goto aG
	}
	goto w
eY:
	if aK&65535 == 0 {
		goto fr
	}
	fp = aK + 1
	goto eZ
fs:
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fr)
	goto ft
fu:
	S = 56365137
	goto aH
fv:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if aJ != 0 {
		goto fw
	}
fx:
	if fw == 0 {
		goto fy
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if fx != 0 {
		bU = fx
		goto aG
	}
	goto x
e1:
	if aL&65535 == 0 {
		goto fv
	}
	fu = aL + 1
	goto e2
fw:
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fw)
	goto fx
fy:
	S = 56365137
	goto aH
e3:
	aX = int64(*(*uint16)(unsafe.Add(a, uint32(aZ)+14)))
	bV = 0
	if 4294967295 < uint64(aX) {
		aM = bV
		goto A
	}
	if S == 0 {
		goto fz
	}
	m.StepsLeft = b - 1
	fA = Fn24565(m, 24)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		aM = bV
		goto A
	}
	L = fA
	fB = S
fA:
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = fB
	jz = 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(jz)
	*(*uint8)(unsafe.Add(a, uint32(L)+1)) = uint8(base.B2i32(S == 0))
	aM = L
A:
	d = aM
fB:
	if d == 0 {
		goto fC
	}
	ln = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if ln != 4294967295 {
		goto fD
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jE != 1 {
		goto aK
	}
	cD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cD) {
		goto aK
	}
	hm = cD + 8
	lv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hm) <= uint64(lv) {
		goto fE
	}
aK:
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jF)
	cE = 0
aL:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cE
	aa = l0 + 32
	lx = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if lx == 4294967295 {
		goto fF
	}
	if l3 == 0 {
		ab = aa
		goto m
	}
	fG = aa
fG:
	fH = 0
	hn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cF = hn + 8
	if uint64(cF) < uint64(hn) {
		b0 = fH
		goto aM
	}
	ly = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(ly) < uint64(cF) {
		b0 = fH
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cF
	b0 = 1
aM:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b0)
	ac = fG
n:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jN == 1 {
		goto fH
	}
	fM = 0
fI:
	if fM != 0 {
		goto aN
	}
	hr = aX - 24
	if 4 < uint64(hr) {
		goto o
	}
	switch base.I32_wrap_i64(hr) - 1 {
	case 0, 1, 2:
		goto o
	case 3:
		goto fJ
	default:
		fP = 0
	}
fK:
	hu = 0
	lJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(lJ) < uint64(hu) {
		goto fL
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hu
	jU = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jU)
fM:
	lK = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jV != 1 {
		goto aO
	}
	cM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cM) {
		goto aO
	}
	hv = cM + 8
	lL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hv) <= uint64(lL) {
		goto fN
	}
aO:
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jW)
	cN = 0
aP:
	if lK != cN {
		goto o
	}
	lN = *(*int64)(unsafe.Add(a, uint32(ac)))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jX != 1 {
		goto aQ
	}
	cO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cO) {
		goto aQ
	}
	hw = cO + 8
	lO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hw) <= uint64(lO) {
		goto fO
	}
aQ:
	jY = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jY)
	cP = 0
aR:
	if lN != cP {
		goto o
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jZ != 1 {
		goto aS
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cQ) {
		goto aS
	}
	hx = cQ + 8
	lR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hx) <= uint64(lR) {
		goto fP
	}
aS:
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j0)
	cR = 0
aT:
	if fP|base.B2i32(lQ != cR) == 0 {
		goto aN
	}
o:
	if l7 != 0 {
		goto fQ
	}
fR:
	if d != 0 {
		goto fS
	}
fT:
	b3 = 0
aU:
	if b3 != 0 {
		goto q
	}
	if l2 != 0 {
		goto i
	}
	goto al
fz:
	m.StepsLeft = b - 1
	bW = Fn24565(m, base.I32_wrap_i64(aX))
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		aM = bV
		goto A
	}
	m.StepsLeft = b - 1
	fz = Fn24565(m, 24)
	a = m.M
	b = m.StepsLeft
	if fz != 0 {
		L = fz
		fB = bW
		goto fA
	}
	m.StepsLeft = b - 1
	Fn24566(m, bW)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto fB
fC:
	if l7 != 0 {
		goto fU
	}
fV:
	b3 = 0
	goto aU
fU:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 14
	goto fV
m:
	lB = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if lB == 4294967295 {
		goto fW
	}
fX:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if jK != 65535 {
		ac = ab
		goto n
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jL != 1 {
		goto aV
	}
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551611 < uint64(cK) {
		goto aV
	}
	hq = cK + 4
	lE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hq) <= uint64(lE) {
		goto fY
	}
aV:
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fK)
	b1 = fK
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b1
	ac = ab
	goto n
fF:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jG != 1 {
		goto aX
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cG) {
		goto aX
	}
	ho = cG + 8
	lz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(ho) <= uint64(lz) {
		goto fZ
	}
aX:
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jH)
	cH = 0
aY:
	*(*int64)(unsafe.Add(a, uint32(aa))) = cH
	if l3 != 0 {
		ac = aa
		goto n
	}
	ab = aa
	goto m
fD:
	if l3 != 0 {
		goto f0
	}
	bZ = l0 + 32
	ls = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if ls != 4294967295 {
		ab = bZ
		goto m
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jC != 1 {
		goto aZ
	}
	cB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cB) {
		goto aZ
	}
	hl = cB + 8
	lt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hl) <= uint64(lt) {
		goto f1
	}
aZ:
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jD)
	cC = 0
a0:
	*(*int64)(unsafe.Add(a, uint32(bZ))) = cC
	ab = bZ
	goto m
f0:
	fC = 0
	hj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cy = hj + 8
	if uint64(cy) < uint64(hj) {
		bX = fC
		goto a1
	}
	lo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(lo) < uint64(cy) {
		bX = fC
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cy
	bX = 1
a1:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bX)
	bY = l0 + 32
	lp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if lp != 4294967295 {
		fG = bY
		goto fG
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jA != 1 {
		goto a2
	}
	cz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cz) {
		goto a2
	}
	hk = cz + 8
	lq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hk) <= uint64(lq) {
		goto f2
	}
a2:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jB)
	cA = 0
a3:
	*(*int64)(unsafe.Add(a, uint32(bY))) = cA
	ac = bY
	goto n
f2:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fD != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hk
		lr = *(*int64)(unsafe.Add(a, uint32(fD+base.I32_wrap_i64(cz))))
		cA = lr
		goto a3
	}
	cA = 0
	goto a3
f1:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fE != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hl
		lu = *(*int64)(unsafe.Add(a, uint32(fE+base.I32_wrap_i64(cB))))
		cC = lu
		goto a0
	}
	cC = 0
	goto a0
fE:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fF != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hm
		lw = *(*int64)(unsafe.Add(a, uint32(fF+base.I32_wrap_i64(cD))))
		cE = lw
		goto aL
	}
	cE = 0
	goto aL
fZ:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fI != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ho
		lA = *(*int64)(unsafe.Add(a, uint32(fI+base.I32_wrap_i64(cG))))
		cH = lA
		goto aY
	}
	cH = 0
	goto aY
fW:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jI != 1 {
		goto a4
	}
	cI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551607 < uint64(cI) {
		goto a4
	}
	hp = cI + 8
	lC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(hp) <= uint64(lC) {
		goto f3
	}
a4:
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jJ)
	cJ = 0
a5:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = cJ
	goto fX
f3:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fJ != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hp
		lD = *(*int64)(unsafe.Add(a, uint32(fJ+base.I32_wrap_i64(cI))))
		cJ = lD
		goto a5
	}
	cJ = 0
	goto a5
fY:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fL != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hq
		jM = *(*int32)(unsafe.Add(a, uint32(fL+base.I32_wrap_i64(cK))))
		b1 = jM
		goto aW
	}
	b1 = 0
	goto aW
aN:
	if d != 0 {
		goto f4
	}
f5:
	b3 = 1
	goto aU
fH:
	lF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	lG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fM = base.B2i32(lF == lG)
	goto fI
fJ:
	hs = 24
	lH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(lH) < uint64(hs) {
		goto f6
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hs
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jP)
f7:
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jR != 1 {
		goto a6
	}
	cL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if 18446744073709551611 < uint64(cL) {
		goto a6
	}
	ht = cL + 4
	lI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(ht) <= uint64(lI) {
		goto f8
	}
a6:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fN)
	b2 = fN
a7:
	fP = base.B2i32(jQ != b2)
	goto fK
f6:
	jO = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jO)
	goto f7
f8:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fO != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ht
		jS = *(*int32)(unsafe.Add(a, uint32(fO+base.I32_wrap_i64(cL))))
		b2 = jS
		goto a7
	}
	b2 = 0
	goto a7
fL:
	jT = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jT)
	goto fM
fN:
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fQ != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hv
		lM = *(*int64)(unsafe.Add(a, uint32(fQ+base.I32_wrap_i64(cM))))
		cN = lM
		goto aP
	}
	cN = 0
	goto aP
fO:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fR != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hw
		lP = *(*int64)(unsafe.Add(a, uint32(fR+base.I32_wrap_i64(cO))))
		cP = lP
		goto aR
	}
	cP = 0
	goto aR
fP:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fS != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = hx
		lS = *(*int64)(unsafe.Add(a, uint32(fS+base.I32_wrap_i64(cQ))))
		cR = lS
		goto aT
	}
	cR = 0
	goto aT
fQ:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto fR
fS:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if j1 == 1 {
		goto f9
	}
ga:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto fT
f9:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn24566(m, j2)
	a = m.M
	b = m.StepsLeft
	goto ga
f4:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if j3 == 1 {
		goto gb
	}
gc:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto f5
gb:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn24566(m, j4)
	a = m.M
	b = m.StepsLeft
	goto gc
e4:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto e5
cb:
	if l7 != 0 {
		goto gd
	}
ge:
	hy = -1
	if l2 != 0 {
		h = hy
		goto a
	}
	if e != 0 {
		goto gf
	}
gg:
	h = hy
	goto a
gd:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 20
	goto ge
gf:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if j6 == 1 {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto gg
gh:
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, j7)
	a = m.M
	b = m.StepsLeft
	goto gi
cc:
	if e != 0 {
		goto gj
	}
gk:
	goto cd
gj:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if j8 == 1 {
		goto gl
	}
gm:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto gk
gl:
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, j9)
	a = m.M
	b = m.StepsLeft
	goto gm
r:
	hI = -1
	ma = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if ma < 0 {
		goto gn
	}
	kw = m.G0
	ad = kw - 16
	m.G0 = ad
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if kx != 99 {
		D = 1
		goto f
	}
	aO = 0
	f7 = l0 + 52
	aP = ad + 14
	f8 = 39169
	f9 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f9 == 0 {
		goto a8
	}
	ae = f9
	aQ = aO
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	if f8 == ky {
		goto gq
	}
	ga = aQ
gr:
	gb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gb != 0 {
		ae = gb
		aQ = ga
		goto gp
	}
a8:
	ge = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if ge == 0 {
		goto a9
	}
	af = ge
	aR = 0
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if f8 == kz {
		goto gt
	}
	gf = aR
gu:
	gg = *(*int32)(unsafe.Add(a, uint32(af)))
	if gg != 0 {
		af = gg
		aR = gf
		goto gs
	}
a9:
	gj = 0
	m.StepsLeft = b - 1
	Fn23968(m, aO, 9, gj)
	a = m.M
	b = m.StepsLeft
	b7 = gj
ba:
	T = b7
bb:
	if T != 0 {
		goto gv
	}
gw:
	if l7 != 0 {
		goto gx
	}
gy:
	D = aO
f:
	m.G0 = ad + 16
	if D == 0 {
		h = hI
		goto a
	}
	if l3 != 0 {
		goto gz
	}
	gG = 56
gA:
	gH = l0 + gG
	ce = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = 0
	if ce == gI {
		goto gB
	}
	z = ce
	ag = ce
	aT = gI
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if uint32(ah) <= 28788 {
		goto gD
	}
	if base.B2i32(ah == 39169)|base.B2i32(ah == 28789) != 0 {
		goto bc
	}
	ai = ag
	aV = z
B:
	if aU != 0 {
		z = aU
		ag = ai
		aT = aV
		goto gC
	}
	gJ = ai
gE:
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ
	h = base.I64_extend_i32_u(ak + d0)
	goto a
ce:
	kf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = kf + base.I32_wrap_i64(cS)
	goto cf
cg:
	fV = 0
	hA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cT = hA + 4
	if uint64(cT) < uint64(hA) {
		b4 = fV
		goto bd
	}
	lU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(lU) < uint64(cT) {
		b4 = fV
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cT
	b4 = 1
bd:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b4)
	goto ch
ci:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fX != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hB
		ki = *(*int32)(unsafe.Add(a, uint32(fX+base.I32_wrap_i64(cU))))
		aN = ki
		goto ao
	}
	aN = 0
	goto ao
cj:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kj != 1 {
		goto be
	}
	cV = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551607 < uint64(cV) {
		goto be
	}
	hC = cV + 8
	lW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(hC) <= uint64(lW) {
		goto gF
	}
be:
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(kk)
	cW = 0
bf:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kl != 1 {
		goto bg
	}
	cX = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 18446744073709551607 < uint64(cX) {
		goto bg
	}
	hD = cX + 8
	lY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(hD) <= uint64(lY) {
		goto gG
	}
bg:
	km = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(km)
	cY = 0
bh:
	c1 = cW
	c2 = cY
	goto cm
gF:
	fY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fY != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hC
		lX = *(*int64)(unsafe.Add(a, uint32(fY+base.I32_wrap_i64(cV))))
		cW = lX
		goto bf
	}
	cW = 0
	goto bf
gG:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fZ != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hD
		lZ = *(*int64)(unsafe.Add(a, uint32(fZ+base.I32_wrap_i64(cX))))
		cY = lZ
		goto bh
	}
	cY = 0
	goto bh
ck:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if f1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hE
		ko = *(*int32)(unsafe.Add(a, uint32(f1+base.I32_wrap_i64(cZ))))
		b5 = ko
		goto aq
	}
	b5 = 0
	goto aq
cl:
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if f3 != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = hF
		kq = *(*int32)(unsafe.Add(a, uint32(f3+base.I32_wrap_i64(c0))))
		b6 = kq
		goto as
	}
	b6 = 0
	goto as
cn:
	if l7 != 0 {
		goto gH
	}
gI:
	if f != 0 {
		goto gJ
	}
gK:
	h = aY
	goto a
gH:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 20
	goto gI
gJ:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ks == 1 {
		goto gL
	}
gM:
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
	goto gK
gL:
	kt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kt)
	a = m.M
	b = m.StepsLeft
	goto gM
co:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ku == 1 {
		goto gN
	}
gO:
	m.StepsLeft = b - 1
	Fn24566(m, f)
	a = m.M
	b = m.StepsLeft
	goto cp
gN:
	kv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kv)
	a = m.M
	b = m.StepsLeft
	goto gO
cs:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aN
	goto r
cq:
	f5 = f4
	goto cr
ct:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(l7))) = f6
	goto cu
gn:
	if l7 != 0 {
		goto gP
	}
gQ:
	h = hI
	goto a
gP:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(l7))) = 4
	goto gQ
gR:
	c3 = base.I64_extend_i32_u(gk) & 65535
	b8 = 0
	if 4294967295 < uint64(c3) {
		aS = b8
		goto C
	}
	if T == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	gm = Fn24565(m, 24)
	a = m.M
	b = m.StepsLeft
	if gm == 0 {
		aS = b8
		goto C
	}
	N = gm
	gn = T
gT:
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = gn
	kA = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(kA)
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(base.B2i32(T == 0))
	aS = N
C:
	g = aS
gU:
	if g == 0 {
		goto gV
	}
	gp = 1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if kB != gp {
		goto bi
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if 18446744073709551613 < uint64(c4) {
		goto bi
	}
	hJ = c4 + 2
	mb = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(hJ) <= uint64(mb) {
		goto gW
	}
bi:
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gq)
	ca = gq
bj:
	switch ca - 1 {
	case 0:
		gu = gp
		goto bk
	case 1:
		goto gX
	default:
	}
	gt = 0
	if l7 != 0 {
		goto gY
	}
gZ:
	if g != 0 {
		goto g0
	}
g1:
	D = gt
	goto f
g2:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+6)))
	if aP != 0 {
		goto g3
	}
g4:
	if gc == 0 {
		goto g5
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if gd != 0 {
		b7 = gd
		goto ba
	}
	goto a8
gq:
	if aQ&65535 == 0 {
		goto g2
	}
	ga = aQ + 1
	goto gr
g3:
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(gc)
	goto g4
g5:
	T = 56365137
	goto bb
g6:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	if aP != 0 {
		goto g7
	}
g8:
	if gh == 0 {
		goto g9
	}
	gi = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if gi != 0 {
		b7 = gi
		goto ba
	}
	goto a9
gt:
	if aR&65535 == 0 {
		goto g6
	}
	gf = aR + 1
	goto gu
g7:
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(gh)
	goto g8
g9:
	T = 56365137
	goto bb
gv:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+14)))
	if 6 < uint32(gk) {
		goto gR
	}
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto gy
gS:
	m.StepsLeft = b - 1
	b9 = Fn24565(m, base.I32_wrap_i64(c3))
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		aS = b8
		goto C
	}
	m.StepsLeft = b - 1
	gl = Fn24565(m, 24)
	a = m.M
	b = m.StepsLeft
	if gl != 0 {
		N = gl
		gn = b9
		goto gT
	}
	m.StepsLeft = b - 1
	Fn24566(m, b9)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto gU
gV:
	if l7 != 0 {
		goto ha
	}
hb:
	D = aO
	goto f
ha:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 20
	goto hb
bk:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if kF != 1 {
		goto bl
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	c6 = 2 + c5
	if uint64(c6) < uint64(c5) {
		goto bl
	}
	mc = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(c6) <= uint64(mc) {
		goto hc
	}
bl:
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gv)
	cb = gv
bm:
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if kG != 17729 {
		goto hd
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if kJ != 1 {
		goto bn
	}
	hK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	c7 = hK + 1
	if c7 == 0 {
		goto bn
	}
	md = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(c7) <= uint64(md) {
		goto he
	}
bn:
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gy)
	cc = gy
bo:
	gB = cc - 1
	if 3 <= uint32(gB&255) {
		goto hf
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+14)))
	if kN != 7 {
		goto hg
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(gu)
	kQ = gB&255 + 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+92)) = uint16(kQ)
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if kR != 1 {
		goto bp
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if 18446744073709551613 < uint64(c8) {
		goto bp
	}
	hL = c8 + 2
	me = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(hL) <= uint64(me) {
		goto hh
	}
bp:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gD)
	cd = gD
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cd
	if g != 0 {
		goto hi
	}
hj:
	D = 1
	goto f
gX:
	gu = 0
	goto bk
gW:
	gr = 0
	gs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gs == gr {
		ca = gr
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hJ
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(gs+base.I32_wrap_i64(c4)))))
	ca = kC
	goto bj
gY:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(l7))) = 24
	goto gZ
g0:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kD == 1 {
		goto hk
	}
hl:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto g1
hk:
	kE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kE)
	a = m.M
	b = m.StepsLeft
	goto hl
hc:
	gw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gw != 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = c6
		cb = gw + base.I32_wrap_i64(c5)
		goto bm
	}
	cb = 0
	goto bm
hd:
	gx = 0
	if l7 != 0 {
		goto hm
	}
hn:
	if g != 0 {
		goto ho
	}
hp:
	D = gx
	goto f
hm:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(l7))) = 24
	goto hn
ho:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kH == 1 {
		goto hq
	}
hr:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto hp
hq:
	kI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kI)
	a = m.M
	b = m.StepsLeft
	goto hr
he:
	gz = 0
	gA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gA == gz {
		cc = gz
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c7
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(gA+base.I32_wrap_i64(hK)))))
	cc = kK
	goto bo
hf:
	gC = 0
	if l7 != 0 {
		goto hs
	}
ht:
	if g != 0 {
		goto hu
	}
hv:
	D = gC
	goto f
hs:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(l7))) = 24
	goto ht
hu:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kL == 1 {
		goto hw
	}
hx:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto hv
hw:
	kM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kM)
	a = m.M
	b = m.StepsLeft
	goto hx
hg:
	if l7 != 0 {
		goto hy
	}
hz:
	if g != 0 {
		goto hA
	}
hB:
	D = 0
	goto f
hy:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(l7))) = 21
	goto hz
hA:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kO == 1 {
		goto hC
	}
hD:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto hB
hC:
	kP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kP)
	a = m.M
	b = m.StepsLeft
	goto hD
hh:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gF == gE {
		cd = gE
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hL
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(gF+base.I32_wrap_i64(c8)))))
	cd = kS
	goto bq
hi:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kT == 1 {
		goto hE
	}
hF:
	m.StepsLeft = b - 1
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto hj
hE:
	kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kU)
	a = m.M
	b = m.StepsLeft
	goto hF
gz:
	gG = 52
	goto gA
gB:
	gJ = 0
	goto gE
bc:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	Fn24566(m, kV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, z)
	a = m.M
	b = m.StepsLeft
	if z == ag {
		goto hG
	}
	cf = ag
hH:
	if aT == 0 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	ai = cf
	aV = aT
	goto B
gD:
	if base.B2i32(ah == 1)|base.B2i32(ah == 25461) != 0 {
		goto bc
	}
	ai = ag
	aV = z
	goto B
hG:
	cf = aU
	goto hH
hI:
	ai = cf
	aV = 0
	goto B
b9:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if kW == 1 {
		goto hJ
	}
hK:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto ca
hJ:
	kX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn24566(m, kX)
	a = m.M
	b = m.StepsLeft
	goto hK
}
func Fn24285(m *base.Module) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	cO = *(*int32)(unsafe.Add(a, _consts[95]))
	if cO != 0 {
		goto o
	}
p:
	aW = -1
	aX = *(*int32)(unsafe.Add(a, _consts[96]))
	if aX == 0 {
		U = aW
		t = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	cQ = Fn3172(m, aX, 3)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 0
	U = aW
	t = e
e:
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	cS = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	E = 8850222
	F = 0
	m.StepsLeft = b - 1
	Fn24378(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn24545(m, E, 61)
	a = m.M
	b = m.StepsLeft
	if E == aY {
		goto q
	}
	V = aY - E
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[98]))))
	if cT != 0 {
		u = F
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[99]))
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
	cU = Fn24555(m, E, X, V)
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
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn4557(m, 57623292, 1024, 2771, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 57623760
	bt = *(*int32)(unsafe.Add(a, _consts[94]))
	J = c + 32
	*(*int32)(unsafe.Add(a, _consts[94])) = J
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
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(bu)
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	bv = 57531136
	base.MemoryFill(m, bv, K, int32(36))
	*(*int32)(unsafe.Add(a, _consts[104])) = K
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = 4
	bw = 57531168
	bx = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = bx | 1048576
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(w)
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(w)
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(w)
	*(*uint16)(unsafe.Add(a, _consts[111])) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	by = m.G0
	g = by - 16
	m.G0 = g
	bz = *(*int32)(unsafe.Add(a, _consts[112]))
	if bz != 0 {
		goto H
	}
I:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(g))) = bk
	m.StepsLeft = b - 1
	bA = Fn24351(m, 56375208, g)
	a = m.M
	b = m.StepsLeft
	c5 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	c6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, _consts[113])) = c5 + c6*1000000000
	m.G0 = g + 16
	m.StepsLeft = b - 1
	i = Fn5024(m, 65536)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[114])) = i
	*(*int32)(unsafe.Add(a, _consts[115])) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 65536
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 16
	base.MemoryFill(m, int32(57623164), h, int32(56))
	m.StepsLeft = b - 1
	Fn431(m, 57623064, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 57623356, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 57623424, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[116])) = 0
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(h)
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[120])) = h
	m.StepsLeft = b - 1
	Fn105(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn84(m, 57623116, 40, 252, 0)
	a = m.M
	b = m.StepsLeft
	bl = 0
	*(*int64)(unsafe.Add(a, _consts[121])) = bl
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(N)
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(N)
	*(*int64)(unsafe.Add(a, _consts[124])) = bl
	*(*int32)(unsafe.Add(a, _consts[125])) = N
	x = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = x
	*(*int32)(unsafe.Add(a, _consts[127])) = 15
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(x)
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(x)
	*(*int32)(unsafe.Add(a, _consts[89])) = x
	*(*int32)(unsafe.Add(a, _consts[131])) = 57623536
	bD = 57623664
	*(*int32)(unsafe.Add(a, _consts[132])) = bD
	c7 = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, _consts[134])) = c7
	bm = 0
	*(*int64)(unsafe.Add(a, _consts[135])) = bm
	an = 262144
	*(*int32)(unsafe.Add(a, _consts[136])) = an
	*(*int64)(unsafe.Add(a, _consts[137])) = bm
	m.StepsLeft = b - 1
	j = Fn5024(m, an)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, _consts[138])) = j
	ap = j + 262144
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap
	aq = j + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	*(*int32)(unsafe.Add(a, _consts[139])) = ap
	*(*int32)(unsafe.Add(a, _consts[140])) = aq
	m.StepsLeft = b - 1
	Fn4557(m, 57623672, 64, 131, ao)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn88(m, 57620332, 1731)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn4557(m, 57623716, 8, ar, ar)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn4557(m, 57623864, 8, as, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = n
	*(*int32)(unsafe.Add(a, _consts[142])) = n
	*(*int32)(unsafe.Add(a, _consts[143])) = n
	*(*int32)(unsafe.Add(a, _consts[144])) = n
	bJ = 57624048
	*(*int32)(unsafe.Add(a, _consts[145])) = n
	*(*int64)(unsafe.Add(a, _consts[146])) = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = 4
	bK = 57624064
	*(*int32)(unsafe.Add(a, _consts[148])) = 0
	*(*int64)(unsafe.Add(a, _consts[149])) = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = 16
	bL = 57624080
	*(*int32)(unsafe.Add(a, _consts[151])) = 0
	*(*int64)(unsafe.Add(a, _consts[152])) = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = 16
	m.StepsLeft = b - 1
	at = Fn5032(m, 4096)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = -1
	*(*int32)(unsafe.Add(a, _consts[155])) = 1024
	*(*int32)(unsafe.Add(a, _consts[156])) = 1
	*(*int32)(unsafe.Add(a, _consts[157])) = at
	au = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	m.StepsLeft = b - 1
	Fn4557(m, 57624140, 8, 2729, au)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = f
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(f)
	*(*uint16)(unsafe.Add(a, _consts[159])) = uint16(f)
	*(*int32)(unsafe.Add(a, _consts[160])) = f
	*(*int32)(unsafe.Add(a, _consts[161])) = f
	av = 57624300
	*(*int32)(unsafe.Add(a, _consts[162])) = av
	*(*int64)(unsafe.Add(a, _consts[163])) = 16
	base.MemoryFill(m, av, f, int32(192))
	bO = *(*int32)(unsafe.Add(a, _consts[164]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	*(*int32)(unsafe.Add(a, _consts[165])) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[134]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	*(*int32)(unsafe.Add(a, _consts[166])) = bR
	bS = *(*int32)(unsafe.Add(a, _consts[167]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, _consts[168])) = bT
	*(*int32)(unsafe.Add(a, _consts[169])) = -1
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[170])) = ah
	*(*int64)(unsafe.Add(a, _consts[171])) = ah
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(f)
	*(*int32)(unsafe.Add(a, _consts[173])) = f
	*(*int64)(unsafe.Add(a, _consts[174])) = ah
	m.StepsLeft = b - 1
	o = Fn5040(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aw
	y = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = y
	*(*int32)(unsafe.Add(a, _consts[176])) = o
	*(*int32)(unsafe.Add(a, _consts[177])) = o
	ax = 8
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + ax
	*(*int32)(unsafe.Add(a, _consts[178])) = y
	m.StepsLeft = b - 1
	Fn4557(m, 57624680, ax, y, y)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4557(m, 57624820, 8, 131, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4557(m, 57624864, 8, 1732, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 57624908
	*(*int32)(unsafe.Add(a, _consts[179])) = 0
	*(*int64)(unsafe.Add(a, _consts[180])) = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = 4
	b0 = 1
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(b0)
	bn = 0
	*(*int64)(unsafe.Add(a, _consts[183])) = bn
	ay = 0
	*(*uint8)(unsafe.Add(a, _consts[184])) = uint8(ay)
	b1 = 57530192
	*(*int32)(unsafe.Add(a, _consts[185])) = ay
	*(*int64)(unsafe.Add(a, _consts[186])) = bn
	*(*int32)(unsafe.Add(a, _consts[187])) = 4
	b2 = 57530228
	*(*int32)(unsafe.Add(a, _consts[188])) = 0
	*(*int64)(unsafe.Add(a, _consts[189])) = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = 8
	b3 = 0
	*(*uint8)(unsafe.Add(a, _consts[191])) = uint8(b3)
	bo = 0
	*(*int64)(unsafe.Add(a, _consts[192])) = bo
	*(*int64)(unsafe.Add(a, _consts[193])) = bo
	az = 0
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, _consts[195]))
	if aA == az {
		goto g
	}
	aB = aA << 2
	if aB == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[196]))
	b5 = *(*int32)(unsafe.Add(a, _consts[197]))
	base.MemoryFill(m, b4+b5<<2, int32(0), aB)
g:
	aC = *(*int32)(unsafe.Add(a, _consts[198]))
	if aC == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, _consts[199]))
	if aD == 0 {
		goto h
	}
	base.MemoryFill(m, aC, int32(0), aD)
h:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = z
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, _consts[201])) = z
	bp = 0
	*(*int64)(unsafe.Add(a, _consts[202])) = bp
	*(*int64)(unsafe.Add(a, _consts[203])) = bp
	aE = 88
	base.MemoryFill(m, int32(57619592), z, aE)
	base.MemoryFill(m, int32(57619728), z, aE)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	m.StepsLeft = b - 1
	Fn1377(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	b7 = *(*int32)(unsafe.Add(a, _consts[204]))
	aF = *(*int32)(unsafe.Add(a, _consts[205]))
	if aF == -1 {
		goto J
	}
	aG = aF
K:
	b8 = 0
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(b8)
	*(*int32)(unsafe.Add(a, _consts[204])) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[206]))
	if aH == 0 {
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b9 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[207])) = 0
i:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[208])))
	if ca != 1 {
		goto j
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	if cb&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	aI = 1
	m.StepsLeft = b - 1
	cc = Fn1381(m, 8967255, 23, aI, aI)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	p = *(*int32)(unsafe.Add(a, _consts[210]))
	if p != 0 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, _consts[211]))
	if O != 0 {
		goto M
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	if cl != 1 {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = e
	cm = 57531168
	cn = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = cn&-2 | 1
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = l
	P = 0
	base.MemoryFill(m, int32(57655072), P, int32(96))
	m.StepsLeft = b - 1
	Fn887(m, P, P)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[213]))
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
	aU = *(*int32)(unsafe.Add(a, _consts[213]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[214]))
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
	Fn4517(m, 2, 8780360, D)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24407(m, 1)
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
	*(*int64)(unsafe.Add(a, _consts[215])) = v
	*(*int64)(unsafe.Add(a, _consts[216])) = v
	*(*int64)(unsafe.Add(a, _consts[217])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[218])) = v
	*(*int64)(unsafe.Add(a, _consts[219])) = v
	*(*int64)(unsafe.Add(a, _consts[220])) = v
	*(*int32)(unsafe.Add(a, _consts[221])) = 1
	L = 0
	*(*int32)(unsafe.Add(a, _consts[222])) = L
	*(*int32)(unsafe.Add(a, _consts[223])) = L
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(L)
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
	k = Fn5032(m, q&-8+24)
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
	Fn4700(m, aO)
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
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(cN)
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
	Fn24341(m, ae, bh)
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
func Fn24295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[225]))
	k = 1
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[226])))
	if cc != k {
		i = k
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[227]))
	if B == 0 {
		i = k
		goto d
	}
	if l3 != B {
		goto E
	}
F:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[228])))
	if ce != 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, _consts[229]))
	if cf != l2 {
		i = k
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[230]))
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
	ch = *(*int32)(unsafe.Add(a, _consts[89]))
	a1 = 1
	af = base.I32_popcnt(g)
	if base.B2i32(ch != a1)|base.B2i32(af != a1) != 0 {
		goto m
	}
	a2 = base.I32_ctz(g)
	if base.B2i32(9 < uint32(a2))|base.B2i32(int32(1)<<(uint(a2)%32)&674 == 0) != 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, _consts[84]))
	if ci != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, _consts[88]))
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
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if cl != 1 {
		d = aQ
		goto o
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if cm == 0 {
		d = aQ
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, _consts[231]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[101]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+160))
	if cy == 0 {
		goto p
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	cA = *(*int32)(unsafe.Add(a, _consts[232]))
	if cA != 0 {
		goto M
	}
	a3 = 0
N:
	cB = *(*int32)(unsafe.Add(a, _consts[233]))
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
	cC = *(*int32)(unsafe.Add(a, _consts[232]))
	if cC != 0 {
		goto R
	}
p:
	if i == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, _consts[234]))
	if cF&g|l0&48 == 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[235])))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[237])))
	if base.B2i32(a5|ag == 0)&(a6&1) != 0 {
		goto b
	}
	a7 = 5
	a8 = 8536127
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
	cG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[238])))
	cH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[239])))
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
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[240])))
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
	c9 = Fn5065(m, c+192, as, 0)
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
	Fn24287(m)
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
	*(*int32)(unsafe.Add(a, _consts[241])) = g
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ct&64 == 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[227])) = l3
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cv&64 == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, _consts[229])) = l2
	*(*int32)(unsafe.Add(a, _consts[230])) = t
	n = t
	goto L
ag:
	cr = *(*int32)(unsafe.Add(a, _consts[242]))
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
	Fn4984(m, d)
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
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if dS != 0 {
		goto ap
	}
	b4 = 255
aq:
	*(*int32)(unsafe.Add(a, _consts[243])) = b4
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[237])))
	if dT == 0 {
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if dU != 0 {
		goto i
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	if dV&1 != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, _consts[244]))
	if dW != 200 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 8539000
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 34
	m.StepsLeft = b - 1
	dX = Fn1382(m, 0, c+192)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[245]))
	m.StepsLeft = b - 1
	d0 = Fn5050(m, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[157]))
	if b5 == 0 {
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[156]))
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
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if base.B2i32(g != 64)&base.B2i32(g != 4)|base.B2i32(d3 != 1) == 0 {
		goto au
	}
w:
	m.StepsLeft = b - 1
	Fn4508(m)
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
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[237])))
	do = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if dn&(do^-1)&1 == 0 {
		goto av
	}
aw:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[246])))
	if dq == 1 {
		goto ax
	}
	m.StepsLeft = b - 1
	bJ = Fn342(m, 8649366, 20)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto ay
	}
	r = 0
az:
	m.StepsLeft = b - 1
	bK = Fn342(m, 8649346, 19)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto aA
	}
	s = 0
aB:
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[247])))
	if dv == 1 {
		goto aC
	}
	x = *(*int32)(unsafe.Add(a, _consts[248]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[249])))
	if base.B2i32(au == 0)|base.B2i32(au != bR) != 0 {
		ay = au
		az = bR
		goto x
	}
	av = x + 1
	aw = 8633923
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
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	if base.B2i32(aA == 0)|base.B2i32(aA != bT) != 0 {
		aE = aA
		aF = bT
		goto z
	}
	aB = x + 1
	aC = 8634659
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
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[251])))
	if base.B2i32(aG == 0)|base.B2i32(aG != bV) != 0 {
		aK = aG
		aL = bV
		goto A
	}
	aH = x + 1
	aI = 8658127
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
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if dE == 2 {
		goto C
	}
B:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto aG
	}
	bZ = 9076928
aH:
	*(*int32)(unsafe.Add(a, uint32(c+156))) = bZ
	*(*int32)(unsafe.Add(a, uint32(c+152))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+144))) = l2
	if dM != 0 {
		goto aI
	}
	b0 = 9076928
aJ:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l
	if r != 0 {
		goto aK
	}
	b1 = 9076928
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = b1
	m.StepsLeft = b - 1
	dN = Fn24276(m, 8527533, c+128)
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
	bC = 9076928
aN:
	*(*int32)(unsafe.Add(a, uint32(c+176))) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = l2
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = n + bD
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = e + bD
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l
	m.StepsLeft = b - 1
	de = Fn4498(m, c+192, 0, 8514692, c+160)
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
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
j:
	di = *(*int32)(unsafe.Add(a, uint32(c)+192))
	m.StepsLeft = b - 1
	Fn24274(m, di, ah)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+192))
	m.StepsLeft = b - 1
	Fn4984(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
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
		c1 = *(*int32)(unsafe.Add(a, _consts[225]))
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
	A = Fn5037(m, f, 1, q, 24)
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
	w = Fn5032(m, q&-8+24)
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
	c3 = Fn5065(m, c+192, aq, 0)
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
	bC = 9068174
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
av:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[240])))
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
	bI = 9076928
a0:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bI
	ds = *(*int32)(unsafe.Add(a, _consts[252]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 16
	m.StepsLeft = b - 1
	dt = Fn24276(m, 8909683, c)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
aZ:
	bI = 9068174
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
	bO = 9076928
a3:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = bO
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	if dB != 0 {
		goto a4
	}
	bP = 9076928
a5:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	if r != 0 {
		goto a6
	}
	bQ = 9076928
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	m.StepsLeft = b - 1
	dC = Fn24276(m, 8527567, c+32)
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
	N = Fn24278(m, l3+16, dw)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if s != 0 {
		goto a8
	}
	bL = 9076928
a9:
	*(*int32)(unsafe.Add(a, uint32(c+84))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	if r != 0 {
		goto ba
	}
	bM = 9076928
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM
	m.StepsLeft = b - 1
	dy = Fn24276(m, 8527635, c - -64)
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
	Fn4984(m, N)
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
	Fn24566(m, N)
	a = m.M
	b = m.StepsLeft
	goto b
a2:
	bO = s
	goto a3
a4:
	bP = 9068174
	goto a5
a6:
	bQ = r
	goto a7
C:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	aM = *(*int32)(unsafe.Add(a, _consts[253]))
	m.StepsLeft = b - 1
	Fn24509(m, aM, 9032961, c+112)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	dI = Fn24517(m, l3+16, 1, dH, aM)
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
	bY = 9076928
be:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bY
	m.StepsLeft = b - 1
	Fn24509(m, aM, 9043716, c+96)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
y:
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if dF != 2 {
		goto B
	}
	goto C
bd:
	bY = 9068174
	goto be
aG:
	bZ = s
	goto aH
aI:
	b0 = 9068174
	goto aJ
aK:
	b1 = r
	goto aL
am:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto h
bf:
	m.StepsLeft = b - 1
	Fn24407(m, -2)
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
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[237])))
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
	Fn4802(m)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn431(m, 57623064, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 57623356, 28)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn431(m, 57623424, 4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[116])) = 0
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(R)
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(R)
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(R)
	*(*int32)(unsafe.Add(a, _consts[120])) = R
	goto w
	goto w
}
