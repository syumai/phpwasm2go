package p99

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p93"
	"math"
	"unsafe"
)

func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, g, o, p, q, e, h, i, j, f, d, r, s, t int32
	var u, v, k, w, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if n&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	e = q
	h = g + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == p {
		goto b
	}
	if o != j {
		e = e + 4
		h = i
		goto d
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto e
	}
	if f&1 != 0 {
		goto f
	}
	if f&268435456 != 0 {
		goto g
	}
	d = 8481156
a:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 16
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	m.StepsLeft = b - 1
	Fn4519(m, k, 8839906, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = 8453291
	goto a
f:
	d = 8740647
	goto a
g:
	d = 8610617
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn1050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, K, g, L, N, k, l, O, n, h, P, Q, o, p, R int32
	var q, i, r, s, t, S, T, d, u, e, U, V, W, X, v, c int32
	var Y, Z, w, aa, x, ab, ac, y, ad, ae, z, af, ag, ah, A, ai int32
	var B, C, D, E, F, G, H, I, J, aj int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto k
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, g, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = k
		goto d
	}
	n = l
m:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto n
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn708(m, h, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p == 0 {
		B = h
		C = o
		goto d
	}
	q = p
o:
	if j == 2 {
		d = f
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 6 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	d = T
b:
	u = 16
	m.StepsLeft = b - 1
	e = Fn1048(m, n+u, q+u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8533442, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn691(m, J, I, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		G = f
		H = f
		I = f
		J = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	G = D
	H = F
	I = E
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	n = N
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q
	goto o
p:
	if r == 1 {
		d = f
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn708(m, i, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	D = i
	E = s
	F = 5
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af == 15649 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag == 15932 {
		goto h
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah != 25966 {
		goto e
	}
h:
	if e != 0 {
		goto u
	}
	A = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	m.StepsLeft = b
	return
c:
	if e != 0 {
		goto w
	}
	z = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
y:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ab != 15678 {
		goto z
	}
A:
	if e == -1 {
		goto B
	}
	y = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
i:
	if e == 1 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
F:
	c = d + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Y != 15676 {
		goto G
	}
H:
	if e == 1 {
		goto I
	}
	w = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
j:
	if e == -1 {
		goto K
	}
	v = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if X != 29804 {
		goto F
	}
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch W - 60 {
	case 0:
		goto j
	case 1:
		goto c
	case 2:
		goto i
	default:
		goto e
	}
K:
	v = 3
	goto L
M:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa != 29799 {
		goto y
	}
	goto i
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Z != 25964 {
		goto M
	}
	goto H
I:
	w = 2
	goto J
D:
	x = 3
	goto E
N:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ad == 15677 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29029 {
		goto t
	}
	goto c
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ac != 25959 {
		goto N
	}
	goto A
B:
	y = 2
	goto C
w:
	z = 2
	goto x
u:
	A = 3
	goto v
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, E, b, d, F, g, s, k, t, G, l, H, u, I, n, o int32
	var v, e, h, w, J, p, K, x, q, L, y, N, f, z, O, P int32
	var i, A, Q, R, B, S, T, C, j int32
	var D int64
	r = 0
	E = m.G0
	b = E - 4112
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn24553(m, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if uint32(d-4095) <= 4294963201 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 47 {
		goto g
	}
	o = 1
	v = d + o
	if v == 0 {
		e = d
		h = o
		goto a
	}
	base.MemoryCopy(m, b+16, l1, v)
	e = d
	h = o
a:
	if l2 == 2 {
		p = 0
		goto c
	}
	w = 0
	if e == w {
		p = w
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+15))))
	p = base.B2i32(J == 47)
c:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K != 0 {
		goto h
	}
	D = -1
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	x = 0
	m.StepsLeft = c - 1
	q = Fn1440(m, b+16, h, e, b+12, b, l2, x, x)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if q == -1 {
		goto j
	}
	y = 0
	if h|base.B2i32(q != y) == y {
		goto k
	}
	f = q
l:
	if base.B2i32(f == 0)|(p^1) != 0 {
		i = f
		goto e
	}
	z = b + 16 + f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	if O == 47 {
		i = f
		goto e
	}
	if 4094 < uint32(f) {
		j = -1
		goto b
	}
	P = 47
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(P)
	i = f + 1
e:
	A = b + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	B = Fn5033(m, R, i+1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = T + 1
	if C != 0 {
		goto m
	}
n:
	j = 0
b:
	m.G0 = b + 4112
	m.StepsLeft = c
	return j
f:
	*(*int32)(unsafe.Add(a, _consts[3])) = 28
	j = 1
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto o
	}
	k = 1
	t = d + g
	if uint32(t+k) <= 4094 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 37
	j = k
	goto b
o:
	s = d + 1
	if s != 0 {
		goto q
	}
r:
	e = d
	h = r
	goto a
q:
	base.MemoryCopy(m, b+16, l1, s)
	goto r
p:
	if g != 0 {
		goto s
	}
t:
	l = b + 16 + g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if H == 47 {
		goto u
	}
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(I)
	n = d + 1
	if n != 0 {
		goto v
	}
w:
	e = n + g
	h = k
	goto a
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, b+16, G, g)
	goto t
u:
	u = d + 1
	if u != 0 {
		goto x
	}
y:
	e = t
	h = k
	goto a
x:
	base.MemoryCopy(m, l, l1, u)
	goto y
v:
	base.MemoryCopy(m, l+1, l1, n)
	goto w
h:
	D = 0
	goto i
d:
	m.StepsLeft = c
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[3])) = 44
	j = 1
	goto b
k:
	N = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(N)
	f = 1
	goto l
m:
	base.MemoryCopy(m, B, A, C)
	goto n
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, D, bk, ac, bl, bm, bn, aB, bo, E, aC, bp, bq, F, h int32
	var G, br, ad, bs, bt, bu, aD, bv, aE, bw, bx, ae, w, aF, x, g int32
	var e, d, p, H, by, I, af, J, bz, K, ag, L, bA, aG, N, ah int32
	var O, bB, aH, j, k, y, aI, bC, P, ai, bD, aJ, aK, aL, aM, aj int32
	var aN, ak, q, r, Q, aO, bE, aP, aQ, aR, al, aS, aT, aU, aV, bF int32
	var f, s, i, R, bG, aW, S, am, T, bH, aX, U, an, V, bI, ao int32
	var W, ap, X, bJ, aY, aZ, l, n, z, a0, bK, Y, aq, bL, a1, a2 int32
	var a3, a4, ar, a5, as, t, u, Z, a6, bM, a7, a8, v, bN, at, au int32
	var av, a9, ba, bb, aw, bc, ax, bO, A, aa, ab, ay, bP, bd, be, o int32
	var B, bQ, bR, bS, bT, bf, C, bg, az, bh, bi, bU, aA, bV int32
	bj = m.G0
	c = bj - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk == 6 {
		F = l1
		h = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	if ac&65280 != 0 {
		goto p
	}
	aB = ac
q:
	if aB&255 == 6 {
		goto r
	}
	E = c + 16
	m.StepsLeft = b - 1
	aC = Fn721(m, E, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aC != 0 {
		F = E
		h = aC
		goto g
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 4, E)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bh = E
	bi = l2
s:
	m.StepsLeft = b - 1
	Fn4700(m, bh)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aA = bi
t:
	if aA == c {
		goto u
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if br == 6 {
		ae = l2
		w = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	if ad&65280 != 0 {
		goto v
	}
	aD = ad
w:
	if aD&255 == 6 {
		goto x
	}
	m.StepsLeft = b - 1
	aE = Fn721(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aE != 0 {
		ae = c
		w = aE
		goto h
	}
	m.StepsLeft = b - 1
	Fn696(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	az = c
y:
	if F != c+16 {
		aA = az
		goto t
	}
	bh = F
	bi = az
	goto s
p:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aB = bn
	goto q
r:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = c + 16
	h = bo
	goto g
a:
	m.StepsLeft = b
	return
h:
	aF = 16
	x = w + aF
	g = h + aF
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch d {
	case 0:
		C = g
		goto b
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	al = g + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto A
	}
	bO = m.G0
	A = bO - 1024
	m.G0 = A
	if uint32(al-g) <= uint32(d-1) {
		goto j
	}
	aa = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa+A))) = d + 1
	aa = aa + 4
	goto B
v:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aD = bu
	goto w
x:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = c
	w = bv
	goto h
b:
	if C != 0 {
		goto D
	}
	bg = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	az = ae
	goto y
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(e == H) == H {
		goto F
	}
	j = g
	k = e
	y = base.B2i32(e != H)
e:
	if y == 0 {
		goto l
	}
	aI = p & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aI == bC)|base.B2i32(uint32(k) < 4) == 0 {
		goto G
	}
	aN = j
	ak = k
H:
	if ak == 0 {
		goto l
	}
	q = aN
	r = ak
c:
	Q = q
	aO = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if p&255 == bE {
		goto J
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
l:
	aR = 0
K:
	C = aR
	goto b
F:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by == p&255 {
		goto L
	}
	I = e - 1
	af = 0
	J = h + 17
	if base.B2i32(J&3 == af)|base.B2i32(I == af) != 0 {
		j = J
		k = I
		y = base.B2i32(I != af)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bz == p&255 {
		q = J
		r = I
		goto c
	}
	K = e - 2
	ag = 0
	L = h + 18
	if base.B2i32(L&3 == ag)|base.B2i32(K == ag) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ag)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bA == p&255 {
		q = L
		r = K
		goto c
	}
	aG = 3
	N = e - aG
	ah = 0
	O = h + 19
	if base.B2i32(O&aG == ah)|base.B2i32(N == ah) != 0 {
		j = O
		k = N
		y = base.B2i32(N != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB == p&255 {
		q = O
		r = N
		goto c
	}
	aH = e - 4
	j = h + 20
	k = aH
	y = base.B2i32(aH != 0)
	goto e
L:
	q = g
	r = e
	goto c
G:
	P = j
	ai = k
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = bD ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		q = P
		r = ai
		goto c
	}
	aL = 4
	aM = P + aL
	aj = ai - aL
	if 3 < uint32(aj) {
		P = aM
		ai = aj
		goto M
	}
	aN = aM
	ak = aj
	goto H
J:
	aR = Q
	goto K
i:
	C = 0
	goto b
A:
	aS = d - 2
	aT = al - d
	aU = 1
	aV = d - aU
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aV))))
	f = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) < uint32(f) {
		goto i
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aT + aU - f
	R = 0
	if base.B2i32(f&3 == R)|base.B2i32(i == R) == R {
		goto O
	}
	l = f
	n = i
	z = base.B2i32(i != R)
f:
	if z == 0 {
		goto m
	}
	a0 = s & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a0 == bK)|base.B2i32(uint32(n) < 4) == 0 {
		goto P
	}
	a5 = l
	as = n
Q:
	if as == 0 {
		goto m
	}
	t = a5
	u = as
d:
	Z = t
	a6 = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s&255 == bM {
		goto S
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		Z = Z + a7
		a6 = a8
		goto R
	}
m:
	v = 0
T:
	if v == 0 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aV))))
	if bN == bF {
		goto U
	}
V:
	f = v + 1
	goto N
O:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG == s&255 {
		goto W
	}
	aW = 1
	S = i - aW
	am = 0
	T = f + aW
	if base.B2i32(T&3 == am)|base.B2i32(S == am) != 0 {
		l = T
		n = S
		z = base.B2i32(S != am)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH == s&255 {
		t = T
		u = S
		goto d
	}
	aX = 2
	U = i - aX
	an = 0
	V = f + aX
	if base.B2i32(V&3 == an)|base.B2i32(U == an) != 0 {
		l = V
		n = U
		z = base.B2i32(U != an)
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI == s&255 {
		t = V
		u = U
		goto d
	}
	ao = 3
	W = i - ao
	ap = 0
	X = f + ao
	if base.B2i32(X&ao == ap)|base.B2i32(W == ap) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ap)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bJ == s&255 {
		t = X
		u = W
		goto d
	}
	aY = 4
	aZ = i - aY
	l = f + aY
	n = aZ
	z = base.B2i32(aZ != 0)
	goto f
W:
	t = f
	u = i
	goto d
P:
	Y = l
	aq = n
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = bL ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		t = Y
		u = aq
		goto d
	}
	a3 = 4
	a4 = Y + a3
	ar = aq - a3
	if 3 < uint32(ar) {
		Y = a4
		aq = ar
		goto X
	}
	a5 = a4
	as = ar
	goto Q
S:
	v = Z
	goto T
U:
	at = 0
	if aS == at {
		ax = at
		goto n
	}
	au = w + 17
	av = v + 1
	a9 = aS
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ba == bb {
		goto Z
	}
	ax = ba - bb
n:
	if ax == 0 {
		C = v
		goto b
	}
	goto V
Z:
	aw = 1
	bc = a9 - aw
	if bc != 0 {
		au = au + aw
		av = av + aw
		a9 = bc
		goto Y
	}
	ax = at
	goto n
aa:
	C = bf
	goto b
o:
	m.G0 = A + 1024
	goto aa
j:
	bf = 0
	goto o
C:
	ab = d
	ay = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto ac
	}
	be = al - d
	o = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(be) < uint32(o) {
		goto j
	}
	B = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		bf = o
		goto o
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bQ == bR {
		B = B + 1
		goto ae
	}
	if o == be {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	bT = *(*int32)(unsafe.Add(a, uint32(A+bS<<2)))
	o = o + bT
	goto ad
ac:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(A+bP<<2))) = ab
	bd = 1
	ab = ab - bd
	ay = ay + bd
	goto ab
D:
	bg = 3
	goto E
u:
	m.StepsLeft = b - 1
	Fn4700(m, aA)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, at, bb, d, W, e, t, bc, au, u, X, v, bd, av, w, Y int32
	var x, be, Z, y, aa, z, bf, aw, ax, g, h, q, ay, bg, A, ab int32
	var bh, az, aA, aB, aC, ac, aD, ad, l, n, B, aE, bi, aF, aG, ae int32
	var aH, aI, bj, aJ, C, af, bk, bl, i, aK, bm, bn, bo, aL, aM, D int32
	var bp, bq, aN, ag, br, E, aO, aP, aQ, ah, bs, F, G, r, aR, bt int32
	var ai, c, H, aS, f, I, bu, aT, J, aj, K, bv, aU, L, ak, N int32
	var bw, al, O, am, P, bx, aV, aW, j, k, s, aX, by, Q, an, bz int32
	var aY, aZ, a0, a1, ao, a2, ap, o, p, R, a3, bA, a4, a5, S, aq int32
	var a6, a7, a8, a9, ba, T, U, ar, as, bB int32
	V = 0
	if l4 != 0 {
		goto l
	}
	aI = l0 + 16
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l1&255)+uint32(_consts[5]))))
	C = aI
	af = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI+bj) <= uint32(C) {
		i = af
		aK = aJ
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+uint32(_consts[5]))))
	C = C + 1
	af = af + base.B2i32(bl == aJ)
	goto m
e:
	if i == 0 {
		goto n
	}
	if l5 != 0 {
		goto o
	}
p:
	if l3 != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aN = bq - i
	m.StepsLeft = a - 1
	ag = Fn5032(m, aN&-8+24)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(ag)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ag))) = 94489280513
	E = ag
	aO = aN
r:
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = aO
	aP = 16
	aQ = E + aP
	ah = l0 + aP
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	F = ah + bs
	if l4 == 0 {
		goto s
	}
	c = ah
	H = aQ
	aS = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = F - c
	I = 0
	if base.B2i32(c&3 == I)|base.B2i32(f == I) == I {
		goto u
	}
	j = c
	k = f
	s = base.B2i32(f != I)
c:
	if s == 0 {
		goto g
	}
	aX = l1 & 255
	by = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aX == by)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	a2 = j
	ap = k
w:
	if ap == 0 {
		goto g
	}
	o = a2
	p = ap
a:
	R = o
	a3 = p
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if l1&255 == bA {
		goto y
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		R = R + a4
		a3 = a5
		goto x
	}
g:
	S = 0
z:
	if S != 0 {
		goto A
	}
	T = c
	U = H
B:
	if uint32(F) <= uint32(T) {
		as = U
		goto h
	}
	ar = F - T
	if ar != 0 {
		goto C
	}
D:
	as = ar + U
h:
	bB = 0
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bB)
	m.StepsLeft = a
	return E
l:
	at = l0 + 16
	bb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = at
	W = V
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = at + bb - d
	t = 0
	if base.B2i32(d&3 == t)|base.B2i32(e == t) == t {
		goto F
	}
	g = d
	h = e
	q = base.B2i32(e != t)
d:
	if q == 0 {
		goto i
	}
	ay = l1 & 255
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bg)|base.B2i32(uint32(h) < 4) == 0 {
		goto G
	}
	aD = g
	ad = h
H:
	if ad == 0 {
		goto i
	}
	l = aD
	n = ad
b:
	B = l
	aE = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if l1&255 == bi {
		goto J
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		B = B + aF
		aE = aG
		goto I
	}
i:
	ae = 0
K:
	if ae == 0 {
		i = W
		aK = V
		goto e
	}
	aH = 1
	d = ae + aH
	W = W + aH
	goto E
F:
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bc == l1&255 {
		goto L
	}
	au = 1
	u = e - au
	X = 0
	v = d + au
	if base.B2i32(v&3 == X)|base.B2i32(u == X) != 0 {
		g = v
		h = u
		q = base.B2i32(u != X)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bd == l1&255 {
		l = v
		n = u
		goto b
	}
	av = 2
	w = e - av
	Y = 0
	x = d + av
	if base.B2i32(x&3 == Y)|base.B2i32(w == Y) != 0 {
		g = x
		h = w
		q = base.B2i32(w != Y)
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if be == l1&255 {
		l = x
		n = w
		goto b
	}
	Z = 3
	y = e - Z
	aa = 0
	z = d + Z
	if base.B2i32(z&Z == aa)|base.B2i32(y == aa) != 0 {
		g = z
		h = y
		q = base.B2i32(y != aa)
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bf == l1&255 {
		l = z
		n = y
		goto b
	}
	aw = 4
	ax = e - aw
	g = d + aw
	h = ax
	q = base.B2i32(ax != 0)
	goto d
L:
	l = d
	n = e
	goto b
G:
	A = g
	ab = h
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = *(*int32)(unsafe.Add(b, uint32(A)))
	az = bh ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		l = A
		n = ab
		goto b
	}
	aB = 4
	aC = A + aB
	ac = ab - aB
	if 3 < uint32(ac) {
		A = aC
		ab = ac
		goto M
	}
	aD = aC
	ad = ac
	goto H
J:
	ae = B
	goto K
j:
	m.StepsLeft = a
	return l0
n:
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = bn + 1
	goto j
o:
	bo = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = bo + i
	goto p
q:
	aL = l3 - 1
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	D = Fn5046(m, i, aL, aM&-8+24)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	E = D
	aO = aM + aL*i
	goto r
f:
	m.StepsLeft = a
	return 0
N:
	m.StepsLeft = a
	return 0
s:
	G = ah
	r = aQ
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(F) <= uint32(G) {
		as = r
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[5]))))
	if bt == aK {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aR)
	ai = 1
k:
	G = G + 1
	r = r + ai
	goto O
P:
	if l3 == 0 {
		ai = l3
		goto k
	}
	base.MemoryCopy(m, r, l2, l3)
	ai = l3
	goto k
u:
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == l1&255 {
		goto Q
	}
	aT = 1
	J = f - aT
	aj = 0
	K = c + aT
	if base.B2i32(K&3 == aj)|base.B2i32(J == aj) != 0 {
		j = K
		k = J
		s = base.B2i32(J != aj)
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bv == l1&255 {
		o = K
		p = J
		goto a
	}
	aU = 2
	L = f - aU
	ak = 0
	N = c + aU
	if base.B2i32(N&3 == ak)|base.B2i32(L == ak) != 0 {
		j = N
		k = L
		s = base.B2i32(L != ak)
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bw == l1&255 {
		o = N
		p = L
		goto a
	}
	al = 3
	O = f - al
	am = 0
	P = c + al
	if base.B2i32(P&al == am)|base.B2i32(O == am) != 0 {
		j = P
		k = O
		s = base.B2i32(O != am)
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bx == l1&255 {
		o = P
		p = O
		goto a
	}
	aV = 4
	aW = f - aV
	j = c + aV
	k = aW
	s = base.B2i32(aW != 0)
	goto c
Q:
	o = c
	p = f
	goto a
v:
	Q = j
	an = k
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(Q)))
	aY = bz ^ aX*16843009
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		o = Q
		p = an
		goto a
	}
	a0 = 4
	a1 = Q + a0
	ao = an - a0
	if 3 < uint32(ao) {
		Q = a1
		an = ao
		goto R
	}
	a2 = a1
	ap = ao
	goto w
y:
	S = R
	goto z
A:
	aq = S - c
	if aq != 0 {
		goto S
	}
T:
	a6 = H + aq
	if l3 != 0 {
		goto U
	}
V:
	a7 = 1
	a8 = S + a7
	a9 = l3 + a6
	ba = aS - a7
	if ba != 0 {
		c = a8
		H = a9
		aS = ba
		goto t
	}
	T = a8
	U = a9
	goto B
S:
	base.MemoryCopy(m, H, c, aq)
	goto T
U:
	base.MemoryCopy(m, a6, l2, l3)
	goto V
C:
	base.MemoryCopy(m, U, T, ar)
	goto D
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, j, d, u, q, v, n, k, b, f, w, x, o, y, z, A int32
	var B, C, D, E, r, p, F, G, H, e, I, g, J, K, i, L int32
	var N, h, O, s, P, Q, l int32
	t = m.G0
	j = t - 256
	m.G0 = j
	m.StepsLeft = c - 1
	d = Fn5035(m, 4, l1, 24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = c - 1
	Fn1589(m, l2, l3, j)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = d + 16
	k = l0
	b = n
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < uint32(l0+l1) {
		goto f
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	g = b - n
	if uint32(q) <= uint32(g) {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	i = Fn5037(m, d, 1, g, 24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N & -513
	l = i
c:
	m.G0 = j + 256
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
	if w != 0 {
		goto h
	}
	o = b
i:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	e = o + 1
a:
	k = k + 1
	b = e
	goto e
j:
	switch f - 7 {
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
		goto q
	default:
	}
	r = 7
	p = 48
	F = f&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(F)
	G = int32(uint32(f)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	H = int32(uint32(f)>>3)&r | p
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	e = b + 4
	goto a
h:
	x = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if uint32((f-127)&255) <= 160 {
		goto j
	}
	o = b + 1
	goto i
p:
	E = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	e = b + 2
	goto a
l:
	D = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	e = b + 2
	goto a
o:
	C = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	e = b + 2
	goto a
k:
	B = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	e = b + 2
	goto a
q:
	A = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = b + 2
	goto a
m:
	z = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	e = b + 2
	goto a
n:
	y = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	e = b + 2
	goto a
g:
	l = d
	goto c
d:
	m.StepsLeft = c - 1
	h = Fn5032(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	s = g + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		l = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	l = h
	goto c
r:
	base.MemoryCopy(m, h+16, n, s)
	goto s
}
func Fn1894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, n, H, o, I, p, q, J, r, s, t, u, K, e, L int32
	var v, N, O, P, d, h, w, x, Q, i, j, y, z, R, S, T int32
	var U, V, A, B, W, C, f, X, Y, Z, aa, k, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, D, E, ao, F, g, ap, aq int32
	var ar, as, l, at int32
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != n {
		goto h
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	r = 1
	s = 9
	t = q
	u = 6
j:
	m.StepsLeft = b - 1
	Fn691(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if L == v {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	w = d + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch x - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if x == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4726(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn522(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto p
	}
	F = d
	g = D
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn686(m, g)
	a = m.M
	b = m.StepsLeft
	l = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8580065
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8521096, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	o = 1
	m.StepsLeft = b - 1
	Fn690(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		p = 0
		r = p
		s = n
		t = 0
		u = p
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, z, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto v
	}
	C = d
	f = A
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	k = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8580065
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8521096, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = j + i
	if base.B2i32(i < 0) == base.B2i32(y < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4726(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	f = W
	goto w
x:
	k = 8620802
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4726(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4726(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	g = ao
	goto q
r:
	l = 8620802
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l = ar + 16
	goto f
}
func Fn1895(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, k, H, l, I, n, o, J, p, q, r, s, K, e, L int32
	var N, O, P, d, h, t, u, Q, v, w, x, y, R, S, T, U int32
	var V, z, A, W, B, f, X, Y, Z, aa, i, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, C, D, ao, E, g, ap, aq, ar int32
	var as, j, at int32
	var F int64
	_, _, _ = ac, ak, am
	G = m.G0
	c = G - 48
	m.G0 = c
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto h
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto i
	}
	p = 6
	q = o
	r = 9
	s = 1
j:
	m.StepsLeft = b - 1
	Fn691(m, r, s, 0, p, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	h = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	t = d + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch u - 4 {
	case 0:
		goto l
	case 1, 2, 3:
		goto d
	case 4:
		goto m
	default:
	}
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	ae = Fn4731(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn522(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ah - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 10 {
		goto p
	}
	E = d
	g = C
q:
	if g == 0 {
		goto r
	}
	if g == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	as = Fn686(m, g)
	a = m.M
	b = m.StepsLeft
	j = as
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8589696
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8521096, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	d = d + (N<<1&8 ^ 24)
	h = h - 1
	goto k
h:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto j
	}
a:
	m.StepsLeft = b
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, y, c+32, 19)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto t
	}
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto v
	}
	B = d
	f = z
w:
	if f == 0 {
		goto x
	}
	if f == 8 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	i = aa
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8589696
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8521096, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.I64_extend_i32_s(v) * base.I64_extend_i32_s(w)
	x = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) == x>>31 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i32_s(v), base.F64_convert_i32_s(w))
	goto b
z:
	m.StepsLeft = b - 1
	ac = Fn4731(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if V&254 == 4 {
		goto z
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	f = W
	goto w
x:
	i = 8620802
	goto g
y:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i = Z + 16
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	am = Fn4731(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	m.StepsLeft = b - 1
	ak = Fn4731(m, l1, l1, c+32)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	g = ao
	goto q
r:
	j = 8620802
	goto f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	j = ar + 16
	goto f
}
func Fn2162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, i, Z, aa, r, s, ab, t, ac, ad, j, ae, af, ag, ah int32
	var u, v, w, x, k, ai, y, aj, ak, z, d, l, e, c, A, al int32
	var B, am, C, D, E, an, F, ao, ap, G, H, I, aq, J, ar, K int32
	var L, N, as, O, at, P, Q, R, au, S, T, U, V, av, W, f int32
	var X, n, o, aw, q, p, ax, ay, g int32
	h = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	m.StepsLeft = b - 1
	Z = Fn3178(m, l0, i+12, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 4 {
		g = h
		goto b
	}
	if l1 != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ab
h:
	m.StepsLeft = b - 1
	ac = Fn3191(m, l0, t-8, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn3178(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.B2i32(l1 == u)))))
	x = (v | w<<8) * 12
	m.StepsLeft = b - 1
	k = Fn5033(m, j, x+6)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = x + 4
	m.StepsLeft = b - 1
	aj = Fn3178(m, l0, k+2, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == y {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = h
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 16711935
	t = base.I32_rotr(r&s, int32(8)) | base.I32_rotr(r, int32(24))&s
	goto h
i:
	m.StepsLeft = b - 1
	Fn4984(m, j)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = h
	goto b
j:
	z = 0
	d = z
	l = h
	e = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != w*3072+v*12 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4984(m, k)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(e == q) != 0 {
		g = q
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn5040(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	g = p
	goto b
l:
	c = l + k
	if l1 != 0 {
		goto m
	}
	A = 3
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if l1 != 0 {
		goto o
	}
	B = 2
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	C = c + 4
	D = c + 5
	if l1 != 0 {
		goto q
	}
	E = D
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l1 != 0 {
		goto s
	}
	F = C
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch an<<8 | ao - 1 {
	case 0, 5:
		goto u
	default:
		n = d
		o = e
	case 2:
		goto v
	case 3:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	}
d:
	d = n
	l = l + 12
	e = o
	goto k
m:
	A = 2
	goto n
o:
	B = 3
	goto p
c:
	X = am | al<<8
	switch X - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch X - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		n = d
		o = e
		goto d
	}
y:
	T = c + 10
	if l1 != 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	W = av
A:
	f = W
	goto c
w:
	P = c + 10
	if l1 != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	S = au
C:
	f = S
	goto c
x:
	K = c + 10
	L = c + 11
	if l1 != 0 {
		goto D
	}
	N = L
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l1 != 0 {
		goto F
	}
	O = K
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	f = base.I32_extend16_s(as<<8 | at)
	goto c
v:
	G = c + 10
	H = c + 11
	if l1 != 0 {
		goto H
	}
	I = H
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l1 != 0 {
		goto J
	}
	J = G
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = aq<<8 | ar
	goto c
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	f = ap
	goto c
q:
	E = C
	goto r
s:
	F = D
	goto t
H:
	I = G
	goto I
J:
	J = H
	goto K
D:
	N = K
	goto E
F:
	O = L
	goto G
B:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
	goto C
z:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 16711935
	W = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
	goto A
f:
	n = d
	o = f
	goto d
e:
	n = f
	o = e
	goto d
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, k, T, U, V, o, E, p, q, u, F, W, X, v, d int32
	var g, w, Y, Z, G, x, y, H, I, c, f, e, z, J, A, B int32
	var K, L, r, N, O, C, D, P, Q, R, aa, ab, h, i, j, l int32
	var n, ac, ad, s int32
	t = 0
	S = m.G0
	k = S + -8192
	m.G0 = k
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if T != 123 {
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if U != 125 {
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if V == 0 {
		goto e
	}
d:
	o = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if 123 == E {
		p = o
		goto i
	}
	if E != 0 {
		o = o + 2
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto e
	}
	q = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = q + k
	F = l0 + q
	if p != F {
		goto k
	}
	X = 0
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(X)
	v = p + 2
	d = v
	g = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch w - 123 {
	case 0:
		goto m
	case 1:
		l = d
		n = g
		goto b
	case 2:
		goto n
	default:
	}
	if w != 91 {
		goto o
	}
	G = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G + 2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if y != 0 {
		goto q
	}
	H = 0
r:
	if H != 0 {
		G = x
		goto p
	}
	if y != 0 {
		goto s
	}
	I = d
t:
	l = I
	n = g
b:
	d = l + 2
	g = n
	goto l
c:
	m.G0 = k - -8192
	m.StepsLeft = a
	return s
e:
	m.StepsLeft = a - 1
	ac = Fn2171(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	s = ac
	goto c
k:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(W)
	q = q + 2
	goto j
n:
	if g == 0 {
		goto u
	}
	l = d
	n = g - 1
	goto b
m:
	l = d
	n = g + 1
	goto b
o:
	if w != 0 {
		l = d
		n = g
		goto b
	}
	m.StepsLeft = a - 1
	Y = Fn2171(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		s = Y
		goto c
	}
f:
	m.StepsLeft = a
	return 0
q:
	H = base.B2i32(y != 93)
	goto r
s:
	I = x
	goto t
u:
	c = v
	f = v
	e = t
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(c) {
		goto w
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	switch z - 123 {
	case 0:
		goto x
	case 1:
		h = c
		i = f
		j = e
		goto a
	case 2:
		goto y
	default:
	}
	if z == 44 {
		goto z
	}
	if z != 91 {
		h = c
		i = f
		j = e
		goto a
	}
	J = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = J + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if B != 0 {
		goto B
	}
	K = 0
C:
	if K != 0 {
		J = A
		goto A
	}
	if B != 0 {
		goto D
	}
	L = c
E:
	h = L
	i = f
	j = e
a:
	c = h + 2
	f = i
	e = j
	goto v
w:
	s = 0
	goto c
g:
	r = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = r + u
	O = r + f
	if uint32(c) <= uint32(O) {
		goto G
	}
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(O))))
	*(*uint16)(unsafe.Add(b, uint32(N))) = uint16(ab)
	r = r + 2
	goto F
z:
	if e != 0 {
		h = c
		i = f
		j = e
		goto a
	}
	goto g
y:
	if e == 0 {
		goto g
	}
	h = c
	i = f
	j = e - 1
	goto a
x:
	h = c
	i = f
	j = e + 1
	goto a
B:
	K = base.B2i32(B != 93)
	goto C
D:
	L = A
	goto E
H:
	h = c
	i = c + 2
	j = e
	goto a
G:
	C = N
	D = d + 2
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	*(*uint16)(unsafe.Add(b, uint32(C))) = uint16(P)
	Q = 2
	if P != 0 {
		C = C + Q
		D = D + Q
		goto I
	}
	m.StepsLeft = a - 1
	R = Fn2170(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	switch R + 3 {
	case 0, 3:
	default:
		s = R
		goto c
	}
J:
	goto H
	goto J
}
func Fn2681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d := m.M
	var h, f, i, j, k, l, n, o, c, g, a, b, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _ = j, A
	h = m.G0
	f = h - 32
	m.G0 = f
	i = *(*int32)(unsafe.Add(d, _consts[6]))
	m.StepsLeft = e - 1
	j = Fn737(m, f+16, i)
	d = m.M
	e = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, _consts[6]))
	n = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn814(m, l, n, 8422131, 7, l2)
	d = m.M
	e = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = 1
	switch l1 - c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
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
		a = 8634547
		b = c
	}
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	p = *(*int32)(unsafe.Add(d, _consts[7]))
	m.StepsLeft = e - 1
	q = Fn286(m, p, a)
	d = m.M
	e = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(d, uint32(f))) = q
	s = *(*int32)(unsafe.Add(d, _consts[6]))
	t = *(*int32)(unsafe.Add(d, uint32(f)+16))
	u = *(*int32)(unsafe.Add(d, _consts[8]))
	v = *(*int32)(unsafe.Add(d, uint32(u)+20))
	m.StepsLeft = e - 1
	Fn807(m, s, t, v, f)
	d = m.M
	e = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(d, _consts[6]))
	y = *(*int32)(unsafe.Add(d, uint32(f)+16))
	m.StepsLeft = e - 1
	Fn811(m, x, y, 8686387, 7, b)
	d = m.M
	e = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = e - 1
	A = Fn4604(m, l0, f+16)
	d = m.M
	e = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.G0 = f + 32
		m.StepsLeft = e
		return b
	}
c:
	m.StepsLeft = e
	return 0
b:
	a = g
	b = 0
	goto a
E:
	g = 8424782
	goto b
D:
	g = 8542026
	goto b
C:
	a = 8753003
	b = c
	goto a
B:
	a = 8717213
	b = c
	goto a
A:
	a = 8648423
	b = c
	goto a
z:
	g = 8495768
	goto b
y:
	g = 8468592
	goto b
x:
	a = 8618545
	b = c
	goto a
w:
	g = 8468728
	goto b
v:
	g = 8451412
	goto b
u:
	a = 8470857
	b = c
	goto a
t:
	a = 8434092
	b = c
	goto a
s:
	a = 8438126
	b = c
	goto a
r:
	a = 8510975
	b = c
	goto a
q:
	a = 8510999
	b = c
	goto a
p:
	a = 8438132
	b = c
	goto a
o:
	a = 8592810
	b = c
	goto a
n:
	a = 8510981
	b = c
	goto a
m:
	a = 8592834
	b = c
	goto a
l:
	a = 8771784
	b = c
	goto a
k:
	a = 8434117
	b = c
	goto a
j:
	g = 8434057
	goto b
i:
	a = 8434136
	b = c
	goto a
h:
	a = 8470840
	b = c
	goto a
g:
	g = 8434029
	goto b
f:
	a = 8438082
	b = c
	goto a
e:
	a = 8438103
	b = c
	goto a
d:
	g = 8732021
	goto b
}
func Fn2858(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, q, r, F, s, k, G, t, u, H, I, v, w, x int32
	var y, J, K, e, l, z, L, N, O, A, h, f, c, n, i, B int32
	var o, j, P, Q, R, S, g, T, U, C, D, V, W, X, Y, Z int32
	E = m.G0
	d = E - 16
	m.G0 = d
	p = 10
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto e
	}
	if q == 1 {
		e = p
		goto d
	}
	k = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto f
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn715(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	v = 9
	w = k
	x = u
h:
	y = 0
	m.StepsLeft = b - 1
	Fn691(m, v, x, y, y, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if base.B2i32(z == 6)&base.B2i32(e != 10) == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if e&-3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	n = -2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+16))))
	if base.B2i32(i != 32)&base.B2i32(4 < uint32((i-9)&255))|base.B2i32(c == f) == 0 {
		goto k
	}
	if uint32(f-c) < 3 {
		goto c
	}
	o = base.B2i32((i-43)&253 == 0)
	j = h + o + c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if P != 48 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	if Q|32 != 98 {
		goto c
	}
	if i != 45 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn5032(m, c^-1+f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	C = f - o - c - 2
	if C != 0 {
		goto m
	}
n:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g+f+n))) = uint8(D)
	m.StepsLeft = b - 1
	V = Fn24537(m, g, D, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = K
	goto d
e:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		s = 0
		v = r
		w = s
		x = s
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto d
i:
	if z == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	N = Fn4713(m, l, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = N
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	A = L
	goto p
c:
	m.StepsLeft = b - 1
	Y = Fn24537(m, h+16, 0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
k:
	B = 1
	c = c + B
	n = n - B
	goto j
l:
	m.StepsLeft = b - 1
	R = Fn24537(m, j+18, 0, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
m:
	base.MemoryCopy(m, g+o, j+18, C)
	goto n
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, E, af, F, i, u, v, ag, o, j, ah, w, x, G int32
	var H, f, p, ai, aj, I, g, ak, al, am, an, ao, h, J, ap, K int32
	var L, k, aq, ar, N, O, l, as, n, at, au, av, P, aw, Q, ax int32
	var R, S, q, ay, az, r, aA, aB, aC, aD, aE, e, T, U, aF, aG int32
	var y, z, aH, V, A, W, s, t, aI, X, aJ, aK, Y, B, Z, C int32
	var D, aL, aM, aN, aO, aP, aQ, d, aR, aS, aa, aT, ab, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, ac, a2, a3, a4, a5, a6, a7, a8 int32
	_, _, _, _, _ = al, an, aF, a4, a7
	ad = m.G0
	c = ad - 16
	m.G0 = c
	switch l3 - 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(J) <= 1 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if K == 48 {
		e = h
		goto f
	}
	L = K
q:
	if 57 < base.I32_extend8_s(L) {
		e = h
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	aq = Fn4706(m, h+16, J, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 4 {
		e = N
		goto f
	}
	O = 0
	m.StepsLeft = b - 1
	l = Fn24536(m, N+16, O, O)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if at&4 != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = Q + (ax|l)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto g
	}
	q = S + Q
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if l == ay {
		goto t
	}
u:
	R = q + 12
	goto s
n:
	if l1 == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae != 0 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < u {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u <= 47 {
		goto x
	}
y:
	o = i + 16
	j = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(ah == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		g = j
		goto c
	}
	G = v - w
	H = 10
	if base.B2i32(H < G)|base.B2i32(G == H)&base.B2i32(51 <= x) != 0 {
		g = j
		goto c
	}
	f = x - 48
	p = w + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if v == p {
		goto A
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	I = (aj - 48) & 255
	if 9 < uint32(I) {
		g = j
		goto c
	}
	f = f*10 + I
	p = p + 1
	goto z
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	goto w
d:
	m.StepsLeft = b - 1
	an = Fn4590(m, F, i, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
x:
	if u != 45 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ag-58)&255) < 246 {
		goto d
	}
	goto y
B:
	if g == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	al = Fn4606(m, F, ak, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
c:
	goto B
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 45 {
		goto C
	}
	if f < 0 {
		g = j
		goto c
	}
D:
	g = 1
	goto c
C:
	if f-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto D
a:
	m.StepsLeft = b
	return
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aR != 7 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a1 != 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a4 = Fn4604(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
f:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto K
	}
	y = U
L:
	z = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if V == -1 {
		goto i
	}
	A = V + z
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == e {
		C = A
		goto j
	}
	s = A
	t = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aI != y) != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn24540(m, t+16, e+16, X)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		C = s
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Y == -1 {
		goto i
	}
	B = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != e {
		s = B
		t = Z
		goto M
	}
	C = B
j:
	D = C
N:
	if D != 0 {
		d = D
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn4592(m, aN, aO, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto e
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	L = ap
	goto q
O:
	if r != 0 {
		d = r
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aD = Fn4603(m, aC, l, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
	goto e
h:
	goto O
g:
	r = 0
	goto h
r:
	au = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(au) <= uint32(l) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = av + l<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aw != 0 {
		r = P
		goto h
	}
	goto g
t:
	az = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if az == 0 {
		r = q
		goto h
	}
	goto u
K:
	m.StepsLeft = b - 1
	aF = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto L
i:
	D = 0
	goto N
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aS == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aT - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	aW = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	goto F
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a7 = Fn758(m, a6, l2, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
G:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY != 6 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if a0 != 0 {
		goto m
	}
	goto H
I:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
	goto J
}
func Fn3547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, K, L, d, o, p, N, O, f, P, q, Q, r, s, R int32
	var i, S, T, j, U, V, W, X, Y, Z, t, c, aa, ab, u, ac int32
	var ad, v, ae, af, ag, w, ah, ai, x, e, y, z, A, aj, k, B int32
	var ak, g, al, C, D, E, am, l, an, F, ao, G, ap, aq, ar, n int32
	var as, H, at, I, au, av, aw int32
	var ax int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 12 {
		goto i
	}
	d = h
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N == 0 {
		goto k
	}
	f = p
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P - 8 {
	case 0:
		r = d
		goto d
	default:
	case 2:
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3541(m, d, l0+X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	e = 57623504
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&65280 == 0 {
		g = e
		goto e
	}
	if y&255 == 10 {
		goto p
	}
	k = e
q:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	g = k
e:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = ax
	D = al
	E = C
r:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4699(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4699(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = L
	goto j
k:
	m.StepsLeft = b - 1
	Fn3323(m, o, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 57623504
		goto l
	}
a:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 10 {
		goto s
	}
	u = f
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(ai == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	e = v
	goto o
d:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4722(m, i)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		t = j
		c = j
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = 0
	E = W
	goto r
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto n
	}
	r = q + 8
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	t = T
	c = 0
	goto h
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ab + 8
	goto t
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = z + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aj == 0 {
		g = A
		goto e
	}
	k = A
	goto q
}
func Fn3567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, e, L, l, N, n, o, p, q, r, O, P, g, s, Q int32
	var t, u, R, S, v, T, U, h, V, W, i, X, w, Y, x, Z int32
	var aa, ab, ac, y, c, ad, ae, z, af, ag, ah, A, ai, aj, B, d int32
	var C, D, E, ak, j, F, al, f, am, G, an, ao, k, ap, H, aq int32
	var I, ar, as, at int32
	var au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch L - 8 {
	case 0:
		n = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3323(m, t, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 57623504
l:
	m.StepsLeft = b - 1
	Fn3541(m, e, v, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto e
	}
	d = 57623504
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 == 10 {
		goto n
	}
	j = d
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al + 1
	f = j
f:
	au = *(*int64)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + am
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(G))) = au
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ap == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aq - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4699(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return at + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	z = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, y, l0+J, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	B = 0
	if base.B2i32(aj == B)|base.B2i32(z == B) != 0 {
		goto e
	}
	d = z
	goto m
p:
	m.StepsLeft = b - 1
	h = Fn4722(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		y = h
		c = h
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if X == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3323(m, p, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	g = 57623504
	s = P
r:
	if s&255 != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	y = Q
	c = 0
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if N != 8 {
		goto j
	}
	n = l + 8
	goto d
q:
	g = q
	s = r
	goto r
a:
	m.StepsLeft = b
	return 0
k:
	v = u
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ak == 0 {
		f = E
		goto f
	}
	j = E
	goto o
}
func Fn3599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, g, r, i, s, D, E, c, t, u, F, v, j, w, G int32
	var H, k, I, J, h, K, x, l, y, L, N, O, P, Q, R, d int32
	var n, S, T, U, V, W, X, e, Y, o, Z, aa, p, z, ab, ac int32
	var ad, ae, q, af, A, ag, B, ah, ai, aj int32
	_ = W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if i&6 != 0 {
		goto j
	}
	if i != 8 {
		goto k
	}
	s = l0 + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if D != 0 {
		c = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3323(m, g, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 57623504
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch t - 8 {
	case 0:
		v = f
		goto g
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if t != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3541(m, f, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ad&6 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if af == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4699(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
j:
	c = l0 + g
	goto c
k:
	if i != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3593(m, j, w, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + aa
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if n == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if S&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3592(m, n, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = G + H
	I = *(*int32)(unsafe.Add(a, uint32(j)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, w, 2, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x == 15 {
		goto n
	}
	if x != 10 {
		d = h
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = l + 8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L == 0 {
		d = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3573(m, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = y
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if F != 8 {
		goto d
	}
	v = u + 8
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, n, F, o, p, q, r, s, G, H, h, t, I, J int32
	var K, L, N, i, O, P, u, d, Q, R, S, c, T, U, V, v int32
	var W, X, w, x, y, Y, j, z, Z, f, aa, A, ab, ac, e, B int32
	var ad, ae, k, l, af, C, ag, ah int32
	var ai, aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch E - 8 {
	case 0:
		o = g
		goto d
	default:
	case 2:
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if K == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != c {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if C&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	goto a
m:
	m.StepsLeft = b - 1
	i = Fn4722(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if i != 0 {
		u = i
		d = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3323(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	h = 57623504
	t = H
o:
	if t&255 != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	u = I
	d = 0
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if F != 8 {
		goto h
	}
	o = n + 8
	goto d
n:
	h = r
	t = s
	goto o
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		f = c
		goto f
	}
	if w&255 == 10 {
		goto p
	}
	j = c
q:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
	f = j
f:
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(A))) = ai
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Y == 0 {
		f = y
		goto f
	}
	j = y
	goto q
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn5028(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, e, H, h, I, q, J, K, i, L, r, N, s, O, P, f int32
	var t, Q, R, S, c, T, U, V, W, X, Y, j, Z, u, aa, v int32
	var ab, ac, ad, k, ae, af, w, ag, ah, l, ai, x, aj, y, ak, al int32
	var am, an, z, n, g, ao, A, ap, aq, B, C, D, o, ar, p, as int32
	var at, d, E, au, av, F int32
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+60))
	m.StepsLeft = b - 1
	c = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, e+12, Q, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto g
	}
	w = k
h:
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3335(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4699(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&16 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	z = t
	n = 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = g + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 1 {
		goto k
	}
	D = A
l:
	o = D << 4
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(ar-p) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = p + o
	d = p
	E = n
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	F = l1 + 28
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return F
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av
	goto o
e:
	q = 0
	m.StepsLeft = b - 1
	Fn4523(m, q, 8651602, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U == 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4699(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3310(m, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
g:
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+k)))
	w = af
	goto h
i:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = an
	n = 776
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) < uint32(g) {
		goto r
	}
	C = g
s:
	D = aq + A - C
	goto l
r:
	C = B
	goto s
m:
	m.StepsLeft = b - 1
	as = Fn3278(m, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	E = n | 262144
	goto n
}
func Fn4006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, u, v, T, U, k, V, W, X, d, Y, l, w, x, Z int32
	var n, y, z, aa, ab, ac, ad, c, ae, af, ag, ah, o, ai, aj, A int32
	var ak, al, am, B, C, f, an, D, E, p, q, F, G, ao, ap, H int32
	var g, I, h, J, aq, r, i, j, ar, K, as, at, L, N, O, s int32
	var au, t, av, aw, e, P, ax, ay, az, aA, Q, aB, aC int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(R+S)))
	if u == 0 {
		goto j
	}
	d = u
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch w - 6 {
	case 0:
		n = l
		goto e
	case 1, 2, 3:
		goto c
	case 4:
		goto l
	default:
	}
	if w == 0 {
		goto m
	}
c:
	Q = 0
	m.StepsLeft = b - 1
	Fn4523(m, Q, 8651602, Q)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	k = Fn3272(m, T, U, 512)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = k
	d = k
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	if aA != 0 {
		goto b
	}
	goto c
f:
	if c == 0 {
		goto n
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto o
	}
	A = o
p:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3335(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&16 != 0 {
		r = d
		i = 0
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto i
	}
	B = 776
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == f {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an&1 != 0 {
		goto r
	}
	H = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(g == d)
	if g == d {
		h = I
		goto d
	}
	if g != 0 {
		H = g
		goto s
	}
	h = I
d:
	J = h
t:
	if J == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = aq
	i = B
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = j + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 1 {
		goto u
	}
	O = K
v:
	s = O << 4
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = t + s
	e = t
	P = i
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
y:
	m.StepsLeft = b - 1
	ac = Fn4482(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if z == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if Z != 6 {
		goto c
	}
	n = x + 8
	goto e
n:
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3310(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn3311(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	r = C
	i = B
	goto h
r:
	D = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if D == 0 {
		goto z
	}
	E = D + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = E - 1
	F = 0
	G = base.B2i32(q != F)
	if q == F {
		h = G
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+p)))
	if ap != d {
		E = q
		p = p + 4
		goto A
	}
	h = G
	goto d
z:
	J = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(j) {
		goto B
	}
	N = j
C:
	O = at + K - N
	goto v
B:
	N = L
	goto C
w:
	m.StepsLeft = b - 1
	av = Fn3278(m, s)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	P = i | 262144
	goto x
}
func Fn4011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, S, T, u, U, V, n, v, w, W, X, Y, Z, d int32
	var aa, ab, ac, ad, ae, af, ag, ah, x, ai, o, aj, ak, y, al, e int32
	var am, an, z, A, i, ao, B, C, p, q, D, E, ap, aq, F, j int32
	var G, k, H, ar, as, r, at, I, J, au, av, h, g, l, aw, K int32
	var ax, ay, L, N, O, s, az, t, aA, aB, f, P, aC, aD int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	c = Fn3269(m, 0, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = S + T
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == U {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if w != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Y = Fn4482(m, c, v, n+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = Y
i:
	if d == 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ad&12 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if af&2 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ag + ah
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai != 2 {
		e = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o&1 != 0 {
		goto k
	}
	y = o
l:
	if y != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn3335(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = d
d:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&16 == 0 {
		goto m
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(at&15-I) {
		h = c
		g = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if au != 8 {
		h = J
		g = r
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+16))
	h = av
	g = r
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = l + aw + 3
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax != 1 {
		goto n
	}
	O = K
o:
	s = O << 4
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(az-t) < uint32(s) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = s + t
	f = t
	P = g
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return l1 + 28
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aD
a:
	m.StepsLeft = b
	return 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e = V
	goto d
h:
	m.StepsLeft = b - 1
	W = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = W
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3310(m, c, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	y = ak
	goto l
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if an != 8 {
		goto r
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if c == i {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao&1 != 0 {
		goto t
	}
	F = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto u
	}
	k = G
e:
	H = k
v:
	if H != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = ar
		g = z
		goto c
	}
r:
	m.StepsLeft = b - 1
	Fn3311(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	h = A
	g = z
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if B == 0 {
		goto w
	}
	C = B + 1
	p = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		k = E
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+p)))
	if aq != c {
		C = q
		p = p + 4
		goto x
	}
	k = E
	goto e
w:
	H = 0
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(L) < uint32(l) {
		goto y
	}
	N = l
z:
	O = ay + K - N
	goto o
y:
	N = L
	goto z
p:
	m.StepsLeft = b - 1
	aA = Fn3278(m, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	P = g | 262144
	goto q
}
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, T, l, u, v, U, n, w, x, V, W, X, Y, c int32
	var Z, aa, ab, ac, o, ad, ae, y, af, ag, ah, z, A, h, ai, B int32
	var C, p, q, D, E, aj, ak, F, i, G, j, H, al, am, r, an int32
	var I, J, ao, ap, g, f, k, aq, K, ar, as, L, N, O, s, at int32
	var t, au, av, e, P, aw, ax, ay, Q, az, aA int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3269(m, 0, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch u - 6 {
	case 0:
		n = l
		goto f
	case 1, 2, 3:
		goto d
	case 4:
		goto i
	default:
	}
	if u == 0 {
		goto j
	}
d:
	Q = 0
	m.StepsLeft = b - 1
	Fn4523(m, Q, 8651602, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	if ay != 0 {
		goto b
	}
	goto d
g:
	if c == 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	y = o
m:
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3335(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&16 == 0 {
		goto n
	}
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(an&15-I) {
		g = d
		f = r
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ao != 8 {
		g = J
		f = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ap
	f = r
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = k + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto o
	}
	O = K
p:
	s = O << 4
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(at-t) < uint32(s) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = t + s
	e = t
	P = f
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
s:
	m.StepsLeft = b - 1
	X = Fn4482(m, d, w, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if x == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if U != 6 {
		goto d
	}
	n = v + 8
	goto f
k:
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3310(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	y = ae
	goto m
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 8 {
		goto t
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if d == h {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto v
	}
	F = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == d)
	if i == d {
		j = G
		goto e
	}
	if i != 0 {
		F = i
		goto w
	}
	j = G
e:
	H = j
x:
	if H != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = al
		f = z
		goto c
	}
t:
	m.StepsLeft = b - 1
	Fn3311(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	g = A
	f = z
	goto c
v:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto y
	}
	C = B + 1
	p = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = C - 1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+p)))
	if ak != d {
		C = q
		p = p + 4
		goto z
	}
	j = E
	goto e
y:
	H = 0
	goto x
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(k) {
		goto A
	}
	N = k
B:
	O = as + K - N
	goto p
A:
	N = L
	goto B
q:
	m.StepsLeft = b - 1
	au = Fn3278(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	P = f | 262144
	goto r
}
func Fn4170(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, n, d, g, B, C, e, D, E, F, G int32
	var f, o, h, i, H, p, I, J, K, q, L, r, N, O, s, j int32
	var k, P, l, Q, R, t, u, S, T, U, v int32
	var V, W int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4700(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4700(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	o = g
h:
	if o&255 == 10 {
		goto i
	}
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto j
	}
	t = l
k:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= S {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	x = Fn4154(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return x
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	s = O
	goto d
f:
	if g == 10 {
		goto n
	}
	if g == 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	e = Fn5008(m)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = V
	s = e
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto p
g:
	m.StepsLeft = c - 1
	Fn3323(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	f = 57623504
	o = G
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if p&65280 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = R
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto m
}
func Fn4210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h, l, n, A, B, C, o, D, p, E, F, G, f, q, r int32
	var i, s, H, I, c, J, K, L, t, u, j, N, O, P, Q, R int32
	var S, T, U, V, W, X, d, e, Y, Z, v, aa, w, x, ab, ac int32
	var ad, g int32
	var k, ae, y float64
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto h
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	E = Fn3321(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = E
	q = G
i:
	r = 1
	if q&r == 0 {
		goto j
	}
	if f == 0 {
		e = r
		goto b
	}
	c = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch J - 3 {
	case 0:
		goto c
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
		goto q
	case 7:
		goto r
	default:
	}
s:
	d = 0
a:
	e = d ^ 1
b:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	if Y != 0 {
		goto t
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto u
	}
	if e != 0 {
		g = l1 + 56
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ab != 1 {
		g = x
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn3346(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	g = ac
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(D+n+4)))
	if p != 0 {
		f = p
		q = l
		goto i
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(C&15-o) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
j:
	i = 0
	if f == i {
		e = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(s) < 2 {
		e = i
		goto b
	}
	if s != 10 {
		e = 1
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	e = base.B2i32(I != 1)
	goto b
w:
	d = 1
	goto a
c:
	goto w
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	c = X + 8
	goto k
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = base.B2i32(W != 0)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if S == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	d = T
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	d = base.B2i32(P != 0)
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto c
	}
	j = 0
	if u == j {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if N == 48 {
		d = j
		goto a
	}
	goto c
m:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(k, k) != 0 {
		goto x
	}
	y = k
y:
	if base.F64_ne(y, float64(0)) != 0 {
		goto c
	}
	goto s
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(K != 0)
	goto a
x:
	m.StepsLeft = b - 1
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	y = ae
	goto y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Z
	goto d
z:
	if e == 0 {
		g = l1 + 56
		goto d
	}
	goto v
u:
	if v == 34 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto A
	}
	w = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = w
	g = l1 + 28
	goto d
A:
	w = 3
	goto B
}
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, c, h, d, y, S, T, U, V, W, X, Y, Z, e, z int32
	var g, aa, j, A, ab, B, k, ac, l, C, ad, D, n, ae, o, E int32
	var af, F, G, ag, p, H, I, ah, J, K, q, ai, r, aj, s, t int32
	var u, L, N, O, v, P, w, f, ak, Q, al, R int32
	x = 0
	i = x
	c = 5381
	h = x
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	y = l1 + h
	if 8 <= uint32(y) {
		goto j
	}
	g = l0 - h
	switch y - 1 {
	case 0:
		goto k
	case 1:
		o = g
		E = c
		goto a
	case 2:
		goto l
	case 3:
		l = g
		C = c
		goto b
	case 4:
		goto m
	case 5:
		j = g
		A = c
		goto c
	case 6:
		goto n
	default:
		p = c
	}
o:
	H = p | -2147483648
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	J = I + (p|ah)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto q
	}
	m.StepsLeft = b - 1
	f = Fn5036(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	Q = f + 16
	if l1 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+Q))) = uint8(al)
	R = f
v:
	m.StepsLeft = b
	return R
j:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	z = 8
	i = i + z
	c = S + (T+(U+(V+(W+(X+(Y+(Z+c*e)*e)*e)*e)*e)*e)*e)*e
	h = h - z
	goto i
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	p = ag + F*33
	goto o
a:
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	F = af + E*33
	G = o + 1
	goto d
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	E = ae + D*33
	goto a
b:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = ad + C*33
	n = l + 1
	goto e
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	C = ac + B*33
	goto b
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = ab + A*33
	k = j + 1
	goto f
n:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = l0 - h + 1
	A = aa + c*33
	goto c
k:
	F = c
	G = g
	goto d
l:
	D = c
	n = g
	goto e
m:
	B = c
	k = g
	goto f
q:
	q = K + I
	ai = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != l1 {
		goto g
	}
	s = 0
	if l1 == s {
		w = s
		goto h
	}
	t = r + 16
	u = l0
	L = l1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto x
	}
	w = N - O
h:
	if w == 0 {
		R = r
		goto v
	}
g:
	J = q + 12
	goto p
x:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto w
	}
	w = s
	goto h
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 0
t:
	base.MemoryCopy(m, Q, l0, l1)
	goto u
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, A, B, c, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, g, P, Q, l, R, S, T, U, V, W, n, o, p, f int32
	var X, q, Y, Z, aa, r, s, ab, t, u, v, w, h, i, x, y int32
	var z, ac, d, ad, ae, af int32
	_, _, _, _, _ = A, D, F, R, V
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto g
	}
	if j&8 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(U) {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4593(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	f = o + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (X | l1) << 2
	Y = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+q))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa <= l1 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = b
	return d
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l1 << 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(v) {
		goto d
	}
	w = v << 4
	h = u - w
	i = t + w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = 16
	h = h - x
	i = i + x
	goto l
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(C) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4564(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	A = Fn4571(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	if uint32(c) <= uint32(k) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	F = Fn4571(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto p
	}
	m.StepsLeft = b - 1
	R = Fn4570(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&128 != 0 {
		goto q
	}
	if e == 8 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn5032(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
f:
	P = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - Q<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto c
q:
	m.StepsLeft = b - 1
	I = Fn4982(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto f
r:
	m.StepsLeft = b - 1
	K = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
i:
	r = l1 + 1
	if r < l1 {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto j
s:
	s = 2147483647
	goto t
d:
	y = 1
	z = l1 + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + y
	d = t + u
	goto k
}
func Fn4607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, v, w, x, y, z, A, f, B, C, D, E, F int32
	var G, H, g, I, J, l, K, L, N, O, P, Q, n, o, p, e int32
	var R, q, S, T, U, r, s, V, W, h, t, u, X, Y, i, Z int32
	var aa, ab int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != -2147483648 {
		goto g
	}
	c = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto i
	}
	if k&8 != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N) < uint32(O) {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn4593(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		h = -1
		goto c
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	e = o + p
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (R | c) << 2
	S = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T+q))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U <= c {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	h = e
c:
	m.StepsLeft = b
	return h
g:
	c = j
	goto h
d:
	t = 1
	u = c + t
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + t
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Y + c<<4
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
	m.StepsLeft = b
	return i
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto d
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(v) <= uint32(int32(uint32(d)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn4564(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	h = -1
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(y) {
		goto m
	}
n:
	m.StepsLeft = b - 1
	z = Fn4571(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto n
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn4570(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto b
	}
	h = -1
	goto c
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&128 != 0 {
		goto p
	}
	if f == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	G = Fn5044(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
f:
	if g == 0 {
		goto r
	}
	I = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - J<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto d
p:
	m.StepsLeft = b - 1
	C = Fn4982(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
	goto f
q:
	m.StepsLeft = b - 1
	E = Fn5044(m, 136)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto f
r:
	m.StepsLeft = b
	return -1
k:
	r = c + 1
	if r < c {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto l
s:
	s = 2147483647
	goto t
}
func Fn4837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	f = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == f {
		goto g
	}
	if base.B2i32(int32(1)<<(uint(l0)%32)&7934 == 0)|base.B2i32(12 < uint32(l0)) != 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 7 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b
	return base.B2i32(y == 7)
e:
	if j == 6 {
		goto i
	}
j:
	q = l0 & 14
	if base.B2i32(q != 6)&base.B2i32(2 < uint32(n)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 != 12 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	aj = Fn4724(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
q:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 5 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4724(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn4706(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
t:
	if h != 6 {
		j = g
		goto e
	}
	goto f
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 - 9
	if 2 < uint32(n) {
		goto t
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn4706(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
	goto j
k:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4836(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4836(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
	goto l
n:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4836(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4836(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4713(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
v:
	if s != 0 {
		goto d
	}
	c = l
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 5 {
		goto w
	}
	m.StepsLeft = b - 1
	ah = Fn4724(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
x:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
w:
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
	goto x
u:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
	goto v
o:
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	aa = Fn4713(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
z:
	if t < 0 {
		goto c
	}
	goto d
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
	goto z
p:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
	goto q
r:
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
	goto s
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, V, W, X, s, Y, aT, aU, aV, g, t, Z, aW, aa, aX, aY int32
	var aZ, j, ab, ac, a0, ad, a1, ae, h, u, af, f, a2, ag, ah, ai int32
	var v, w, x, y, a3, a4, aj, ak, z, a5, A, B, a6, al, a7, a8 int32
	var C, am, an, ao, ap, a9, ba, D, E, bb, aq, F, ar, k, l, bc int32
	var as, bd, be, at, G, au, H, I, av, bf, bg, aw, bh, ax, ay, bi int32
	var bj, J, K, bk, az, L, aA, n, o, bl, aB, bm, bn, aC, N, aD int32
	var O, P, aE, bo, d, e, bp, Q, R, bq, aF, i, S, br, bs, aG int32
	var bt, aH, T, bu, aI, aJ, aK, aL, p, bv, aM, q, bw, bx, aN, aO int32
	var aP, aQ, aR, by, c, U, bz, aS int32
	_, _ = a9, bi
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+260))
	s = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if V == s {
		goto r
	}
	g = V
	t = W
s:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aW == g {
		goto t
	}
	j = g
	ab = t
u:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a0 != j {
		goto v
	}
	ad = 16
	m.StepsLeft = b - 1
	a1 = Fn4749(m, l1+ad, j, ac+ad, j)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto w
	}
	ae = 3
x:
	h = ae
b:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u != 0 {
		goto y
	}
	if h != 0 {
		c = r
		goto a
	}
d:
	av = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bf&64 != 0 {
		c = av
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aw = Fn4555(m, bg, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	if aw == 0 {
		c = av
		goto a
	}
	ax = aw + 132
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto z
	}
	J = ay
A:
	K = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(K+(bk|J)<<2)))
	if az == -1 {
		goto e
	}
	L = az + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aA == l2 {
		O = L
		goto f
	}
	n = L
	o = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bl != J) != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aB != bm {
		goto g
	}
	m.StepsLeft = b - 1
	bn = Fn24540(m, o+16, l2+16, aB)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		O = n
		goto f
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aC == -1 {
		goto e
	}
	N = aC + K
	aD = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aD != l2 {
		n = N
		o = aD
		goto B
	}
	O = N
f:
	P = O
C:
	if P == 0 {
		goto h
	}
	aE = P
D:
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = bo
E:
	e = 0
	if d == e {
		c = e
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	if bp&256 != 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q&2048 != 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bq&2 != 0 {
		c = e
		goto a
	}
	if Q&1 != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	if Q&4 == 0 {
		goto F
	}
	if R != aF {
		c = e
		goto a
	}
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aH) <= 6 {
		goto G
	}
	if aH != 7 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = m.G0
	aM = 16
	q = bv - aM
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 50
	m.StepsLeft = b - 1
	bw = Fn4920(m, p, q+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + aM
	if bw == 0 {
		c = e
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aO = 1
	if aN&65280 == 0 {
		c = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aP&15 != 8 {
		goto H
	}
	aQ = 0
I:
	if aQ != 0 {
		aR = aO
		goto j
	}
	U = p
J:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz + aS
	m.StepsLeft = b
	return aS
r:
	Y = 16
	m.StepsLeft = b - 1
	aT = Fn4749(m, l1+Y, s, X+Y, s)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[8]))
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = aV
		t = aU
		goto s
	}
	h = 1
	goto b
t:
	aa = 16
	m.StepsLeft = b - 1
	aX = Fn4749(m, l1+aa, g, Z+aa, g)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[8]))
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = aZ
		ab = aY
		goto u
	}
	h = 2
	goto b
v:
	h = 0
	goto b
w:
	ae = 0
	goto x
a:
	m.StepsLeft = b
	return c
h:
	d = 0
	goto E
y:
	switch h {
	case 0:
		goto K
	case 1:
		goto L
	default:
		c = r
		goto a
	}
k:
	ao = an + 132
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto M
	}
	D = ap
N:
	E = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(E+(bb|D)<<2)))
	if aq == -1 {
		goto l
	}
	F = aq + E
	ar = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ar == l2 {
		H = F
		goto m
	}
	k = F
	l = ar
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bc != D) != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if as != bd {
		goto n
	}
	m.StepsLeft = b - 1
	be = Fn24540(m, l+16, l2+16, as)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		H = k
		goto m
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if at == -1 {
		goto l
	}
	G = at + E
	au = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if au != l2 {
		k = G
		l = au
		goto O
	}
	H = G
m:
	I = H
P:
	if I != 0 {
		aE = I
		goto D
	}
	goto h
L:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	if B == A {
		C = A
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if a6&64 != 0 {
		C = A
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if al == 0 {
		goto Q
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	C = base.B2i32(a8&2 == 0)
o:
	am = C
R:
	if am == 0 {
		c = r
		goto a
	}
	an = u
	goto k
K:
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != a2 {
		goto d
	}
	ag = 16
	ah = l1 + ag
	ai = af + ag
	if ah == ai {
		goto S
	}
	v = ah
	w = ai
	x = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto U
	}
	y = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[5]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[5]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto T
	}
	z = aj - ak
p:
	if z != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	an = a5
	goto k
S:
	z = 0
	goto p
U:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto p
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	am = base.B2i32(a7 != 0)
	goto R
M:
	m.StepsLeft = b - 1
	a9 = Fn4538(m, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = ba
	goto N
l:
	I = 0
	goto P
c:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	bi = Fn4538(m, l2)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = bj
	goto A
e:
	P = 0
	goto C
F:
	i = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aF {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if S == 0 {
		c = e
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if br&2 != 0 {
		i = S
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aG = Fn4555(m, bs, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if aG != 0 {
		i = aG
		goto q
	}
	c = e
	goto a
j:
	m.StepsLeft = b - 1
	Fn4704(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	c = aR
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	aJ = 1
	if aI&65280 == 0 {
		c = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aK&15 != 8 {
		goto V
	}
	aL = 0
W:
	if aL != 0 {
		aR = aJ
		goto j
	}
	U = T
	goto J
V:
	aL = aK & 128
	goto W
H:
	aQ = aP & 128
	goto I
}
func Fn4904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, c, e, f, B, k, C, D, l, E, n, s, F, t, G int32
	var g, u, H, I, j, J, o, K, L, v, N, O, h, P, w, Q int32
	var R, x, S, T, U, V, W, X, Y, y, Z, aa, d, ab, ac, p int32
	var q, r, z, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	_, _, _, _, _, _ = Q, S, Z, ag, al, ap
	i = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if B != 256 {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if C != 64 {
		g = i
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D != 6 {
		g = i
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l == n {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if s != F {
		g = i
		goto b
	}
	t = 16
	m.StepsLeft = b - 1
	G = Fn24540(m, l+t, n+t, s)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(G == 0)
b:
	u = g
i:
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8497043, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8421690, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8847916, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	u = 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4875(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4882(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J != 256 {
		h = j
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if K != 64 {
		h = j
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if L != 6 {
		h = j
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N != 7 {
		h = j
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn24540(m, v+16, 8847971, 7)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(O == 0)
c:
	if h != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[22]))
	w = 1
	m.StepsLeft = b - 1
	Q = Fn4937(m, c+56, f, w, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	S = Fn4883(m, c+32, e, x, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == 256 {
		goto m
	}
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == 67 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if Y == 8 {
		goto d
	}
	y = c + 32
	m.StepsLeft = b - 1
	Z = Fn4830(m, y, 140, y, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	d = Fn4938(m, P)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ac != 4 {
		goto o
	}
p:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = base.B2i32(uint32(q-768) < 3) | base.B2i32(q == 516) | base.B2i32(q == 550)
	if d == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if z != 174 {
		goto q
	}
	ai = 33
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj&-2 | r
	if l0 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(ak)
s:
	m.StepsLeft = b - 1
	al = Fn4908(m, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	if l0 == 0 {
		goto e
	}
	switch l2 {
	case 0, 3:
		goto t
	default:
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W == 64 {
		goto d
	}
	goto n
o:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(p-768) < 3)|base.B2i32(p == 516)|base.B2i32(p == 550) != 0 {
		goto k
	}
	goto p
f:
	m.StepsLeft = b - 1
	an = Fn4830(m, l0, 30, c+56, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	goto g
q:
	if z != 85 {
		goto f
	}
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae&-2 | r
	if l0 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(af)
v:
	m.StepsLeft = b - 1
	ag = Fn4908(m, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
u:
	au = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto v
r:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto s
t:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	ap = Fn4885(m, l0, 31, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, L, c, e, d, N, j, O, P, k, Q, l, p, R, q, S int32
	var f, r, T, U, V, W, s, t, X, u, Y, Z, aa, ab, ac, ad int32
	var v, ae, af, ag, ah, ai, aj, ak, w, al, x, am, an, ao, ap, aq int32
	var ar, as, y, at, z, au, av, aw, ax, ay, az, aA, A, aB, B, aC int32
	var aD, aE, C, n, h, o, aF, i, D, aG, aH, E, F, G, aI, aJ int32
	var H, aK, I, aL, aM, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV, aW int32
	var K, aX, aY, aZ, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = Y, ab, af, ai, an, aq, av, ay, aD, aL, aN, aS, aU
	g = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	N = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if N != 256 {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	O = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if O != 64 {
		f = g
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	if P != 6 {
		f = g
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(b, _consts[8]))
	l = *(*int32)(unsafe.Add(b, uint32(Q)+88))
	if k == l {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)+12))
	R = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if p != R {
		f = g
		goto c
	}
	q = 16
	m.StepsLeft = a - 1
	S = Fn24540(m, k+q, l+q, p)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(S == 0)
c:
	r = f
f:
	if r == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4519(m, 64, 8497043, 0)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = a - 1
	Fn4519(m, 64, 8670508, 0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 1
	goto f
g:
	m.StepsLeft = a - 1
	Fn4875(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if U == 512 {
		goto i
	}
	s = 0
j:
	if s == 0 {
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(b, _consts[22]))
	u = c + 24
	m.StepsLeft = a - 1
	Y = Fn4937(m, u, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4868(m, c, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn4938(m, X)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if ad&65534 == 64 {
		goto m
	}
	v = 4
n:
	ae = *(*int32)(unsafe.Add(b, uint32(d+v)))
	*(*int32)(unsafe.Add(b, _consts[23])) = ae
	m.StepsLeft = a - 1
	af = Fn4885(m, l0, 22, u, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
o:
	C = 0
	n = d + 12
	h = C
	o = C
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(o) < uint32(aF) {
		goto q
	}
	if h != 0 {
		goto r
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if aP == 256 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn4868(m, c, e)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	if l2 != 0 {
		goto t
	}
	K = l0
u:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	m.StepsLeft = a - 1
	Fn4901(m, K, d, c, aX, l3)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	aZ = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(aZ)
	goto b
v:
	ax = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	ay = Fn4941(m, l0, d, 1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4868(m, c, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn4938(m, ax)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 2
	*(*uint8)(unsafe.Add(b, uint32(A)+27)) = uint8(B)
	aC = 24
	*(*uint8)(unsafe.Add(b, uint32(A)+24)) = uint8(aC)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(B)
	m.StepsLeft = a - 1
	aD = Fn4908(m, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	ap = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	aq = Fn4939(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4940(m, c, e, d)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn4938(m, ap)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 2
	*(*uint8)(unsafe.Add(b, uint32(y)+27)) = uint8(z)
	au = 23
	*(*uint8)(unsafe.Add(b, uint32(y)+24)) = uint8(au)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	m.StepsLeft = a - 1
	av = Fn4908(m, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
x:
	ah = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	ai = Fn4937(m, l0, d, 1, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4868(m, c, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4938(m, ah)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 2
	*(*uint8)(unsafe.Add(b, uint32(w)+27)) = uint8(x)
	am = 25
	*(*uint8)(unsafe.Add(b, uint32(w)+24)) = uint8(am)
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(x)
	m.StepsLeft = a - 1
	an = Fn4908(m, c)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	W = Fn4942(m, V)
	b = m.M
	a = m.StepsLeft
	s = W
	goto j
k:
	t = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	switch t - 512 {
	case 0:
		goto w
	case 1, 2:
		goto v
	case 3:
		goto x
	default:
	}
	if t == 129 {
		goto o
	}
	goto l
m:
	v = 20
	goto n
q:
	i = *(*int32)(unsafe.Add(b, uint32(n)))
	if i != 0 {
		goto y
	}
	G = h
z:
	n = n + 4
	h = G
	o = o + 1
	goto p
y:
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if aG != 129 {
		goto A
	}
	m.StepsLeft = a - 1
	E = Fn4899(m, D)
	b = m.M
	a = m.StepsLeft
	*(*uint16)(unsafe.Add(b, uint32(i)+2)) = uint16(E)
	F = E
B:
	G = base.B2i32((F|h)&65535 != 0)
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(i)+2)))
	F = aH
	goto B
r:
	m.StepsLeft = a - 1
	aI = Fn4888(m, e)
	b = m.M
	a = m.StepsLeft
	if aI != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aJ = Fn4887(m, e)
	b = m.M
	a = m.StepsLeft
	H = aJ
D:
	if H == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4882(m, e)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 1
	m.StepsLeft = a - 1
	aL = Fn4883(m, c, e, I, I)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn4830(m, c, 140, c, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
C:
	H = 1
	goto D
s:
	m.StepsLeft = a - 1
	aQ = Fn4870(m, c+24, e, 0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto E
	}
	m.StepsLeft = a - 1
	aU = Fn4885(m, c, 31, c+24, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
E:
	J = 0
	m.StepsLeft = a - 1
	aS = Fn4877(m, c, e, J, J)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
t:
	K = 0
	goto u
}
func Fn5354(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, h, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, e, I, J, c, i, j, K, L, N, O, P, Q, R, k, S int32
	var T, U, V, W, X, Y, d, f, l, Z, aa, ab, ac, ad, n, o int32
	var ae, af, ag, ah, ai, p, aj, ak, al, g, am, an, ao, q, r, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s, u, w, z, B, E, G, I, K, N, Q, U, X, ab, af, aj
	_, _, _ = am, aq, as
	m.StepsLeft = a - 1
	s = Fn5310(m, l0, 10, 9031014)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if h != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn5341(m, l0, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5310(m, l0, 1, 9035021)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	switch D - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
b:
	m.StepsLeft = a - 1
	as = Fn5310(m, l0, 2, 9067298)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	u = Fn5341(m, l0, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5310(m, l0, 1, 8927027)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
l:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn5310(m, l0, 1, 9004587)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	switch i - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
d:
	d = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(l-3) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	if Z == l {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ab = Fn5310(m, l0, 1, 9004434)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	n = 2
	o = ad - n
	if uint32(o) <= uint32(n) {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != ah {
		d = f
		goto q
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)))
	switch ai - 3 {
	case 0:
		p = 9034614
		goto g
	case 1:
		goto v
	default:
	}
w:
	al = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = al
e:
	if g != e {
		c = g
		goto m
	}
	m.StepsLeft = a - 1
	am = Fn5310(m, l0, 1, 9004434)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = 2
	r = ao - q
	if uint32(q) < uint32(r) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[24])))
	m.StepsLeft = a - 1
	aq = Fn5310(m, l0, 1, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	G = Fn5310(m, l0, 3, 8822264)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	E = Fn5310(m, l0, 5, 8821423)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	X = Fn5310(m, l0, 7, 8904876)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	if c == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	if S == i {
		goto x
	}
y:
	m.StepsLeft = a - 1
	U = Fn5310(m, l0, 1, 9004587)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = W
	goto e
o:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j != 0 {
		goto z
	}
A:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Q = Fn5341(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = a - 1
	K = Fn5341(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn5310(m, l0, 1, 8927027)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto A
x:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if T == 1 {
		goto c
	}
	goto y
r:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aa == 1 {
		goto f
	}
	goto s
t:
	ae = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[24])))
	m.StepsLeft = a - 1
	af = Fn5310(m, l0, 1, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
g:
	m.StepsLeft = a - 1
	aj = Fn5310(m, l0, 3, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	p = 9027834
	goto g
}
func Fn5608(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, l, F, p, q, r, G, s, t, e, i, H, I, u int32
	var J, o, v, w, x, y, f, K, L, z, j, g, N, O, A, P int32
	var c, Q, n, R, S, T, k, U int32
	var B, C float64
	var h int64
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == 0 {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto g
	}
	p = 1
	q = l - p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != p {
		goto h
	}
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = r + q<<2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	if e == i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	switch I - 1 {
	case 0, 8:
		goto k
	case 1:
		k = e
		goto d
	case 2:
		goto l
	case 3:
		goto m
	default:
		f = i
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, K, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O - 1
	k = g
d:
	m.StepsLeft = b - 1
	Fn5575(m, l0, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8472551
	m.StepsLeft = b - 1
	Fn5571(m, l0, 12, 9048604, d+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8537820
	m.StepsLeft = b - 1
	Fn5571(m, l0, 23, 9048604, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(r+l<<2-8)))
	s = G
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8747469
	m.StepsLeft = b - 1
	Fn5571(m, l0, 10, 9048604, d+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
l:
	B = *(*float64)(unsafe.Add(a, uint32(e)+16))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == 0 {
		f = i
		goto b
	}
	if o == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	v = Fn24553(m, o)
	a = m.M
	b = m.StepsLeft
	w = 0
	if w < v {
		goto o
	}
	x = w
p:
	y = x
q:
	f = base.B2i32(y != 0)
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		f = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	f = base.B2i32(J != 0)
	goto b
n:
	y = 0
	goto q
o:
	x = v
	goto p
e:
	A = 0
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		k = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+132))
	S = *(*int32)(unsafe.Add(a, uint32(n)+128))
	m.StepsLeft = b - 1
	Fn5534(m, R, 0, S, 12, n+136)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = A
	goto d
r:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	k = c
	goto d
}
func Fn5633(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, n, o, p, I, q, r, c, s, J int32
	var i, K, L, t, u, N, O, h, v, w, x, P, y, z, e, A int32
	var Q, j, R, S, T, U, V, W, X, B, Y, f, C, Z, aa, ab int32
	var ac, k, ad, ae, D, af int32
	E = m.G0
	d = E - 32
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l1 <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5630(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto i
	}
	n = 1
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != n {
		goto j
	}
	q = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = p + o<<2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if c == s {
		i = 0
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 4 {
		goto l
	}
	i = c
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, K, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8472551
	m.StepsLeft = b - 1
	Fn5571(m, l0, 12, 9048604, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	t = l1 + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5630(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto n
	}
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != v {
		goto o
	}
	y = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if e == A {
		j = 0
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == 4 {
		goto q
	}
	j = e
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, R, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, T, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8693625
	m.StepsLeft = b - 1
	Fn5571(m, l0, 11, 9048604, d+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	i = 0
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(p+g<<2-8)))
	q = I
	goto k
r:
	m.StepsLeft = b - 1
	Fn5575(m, l0, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	B = Fn5090(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	C = 0
	if f == C {
		k = C
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+132))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5534(m, Z, 0, aa, 12, f+136)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = ac
g:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	m.StepsLeft = b - 1
	Fn5576(m, k, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = t - 1
	if 2 < uint32(D) {
		t = D
		goto m
	}
	goto r
n:
	j = 0
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = P
	goto p
}
func Fn5634(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, k, d, W, t, X, w, Y, x, Z, aa, y, ab, ac, l, z int32
	var A, B, C, D, u, ad, E, F, n, G, f, o, H, ae, af, ag int32
	var e, I, J, K, ah, L, N, g, O, ai, p, q, aj, ak, al, am int32
	var an, r, h, P, v, Q, R, S, ao, c, T, i, U, ap, V, j int32
	var aq, ar, as, at, au, av, aw int32
	s = 0
	k = m.G0
	d = k + -64
	m.G0 = d
	if l0 == s {
		goto b
	}
	if l1 != 2 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t <= 1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if Y == 4 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5630(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab == 4 {
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8693625
	m.StepsLeft = b - 1
	Fn5571(m, l0, 11, 9048604, k+-48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8472551
	m.StepsLeft = b - 1
	Fn5571(m, l0, 12, 9048604, k+-16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8537820
	m.StepsLeft = b - 1
	Fn5571(m, l0, 23, 9048604, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h = *(*int32)(unsafe.Add(a, uint32(f)+24))
	P = 0
	if base.B2i32(r == P)|base.B2i32(h == P) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	if v <= 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q == 0 {
		goto e
	}
	R = 0
	if R < v {
		goto q
	}
	S = R
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = r
	T = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T&255 != ao {
		goto g
	}
	if c == h {
		goto t
	}
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	if U != ap {
		goto g
	}
	if i == S-1 {
		goto v
	}
	if U != 0 {
		i = i + 1
		goto u
	}
	j = c
c:
	m.StepsLeft = b - 1
	aq = Fn5635(m, l0, base.B2i32(j != 0))
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5575(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, at, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, av, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, aj, p)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5576(m, al, q)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8693625
	m.StepsLeft = b - 1
	Fn5571(m, l0, 11, 9048604, k+-32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	G = F + n<<2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == o {
		e = n
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae == 4 {
		e = n
		goto i
	}
	m.StepsLeft = b - 1
	Fn5630(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ag
i:
	if e <= 0 {
		p = o
		q = f
		goto d
	}
	I = 1
	J = e - I
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != I {
		goto w
	}
	L = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	N = K + J<<2
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if g == O {
		p = o
		q = f
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 4 {
		goto o
	}
	p = g
	q = f
	goto d
j:
	ad = *(*int32)(unsafe.Add(a, uint32(u+C<<2-8)))
	E = ad
	F = u
	n = D
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto y
	}
	z = 1
	A = l - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == z {
		E = s
		F = B
		n = 0
		goto h
	}
	C = l
	D = A
	u = B
	goto j
m:
	x = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = t
	D = x
	u = Z
	goto j
y:
	p = 0
	q = s
	goto d
w:
	ah = *(*int32)(unsafe.Add(a, uint32(K+e<<2-8)))
	L = ah
	goto x
e:
	j = 0
	goto c
p:
	j = r
	goto c
q:
	S = v
	goto r
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V != 0 {
		c = c + 1
		T = V
		goto s
	}
	goto e
t:
	j = c
	goto c
v:
	j = c
	goto c
}
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aI, j, n, aa, k, aJ, p, ab, ac, ad, y, aK, aL, ae, aM int32
	var aN, aO, af, ag, d, aP, c, z, ah, ai, A, aj, ak, B, al, am int32
	var C, an, ao, D, ap, E, F, aq, ar, G, as, at, e, h, f, o int32
	var aQ, H, q, r, I, au, J, av, aw, K, s, L, t, ax, ay, az int32
	var N, O, u, aA, P, aB, aC, Q, g, i, aR, aD, aE, v, aS, R int32
	var S, aT, T, aU, aV, aF, aW, aX, aY, U, aZ, V, aG, w, a0, a1 int32
	var W, a2, a3, a4, a5, a6, X, Y, aH, x, a7, l int32
	Z = 0
	aI = m.G0
	j = aI - 32
	m.G0 = j
	n = -1
	if base.B2i32(l0 == Z)|base.B2i32(l1 == Z) != 0 {
		l = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k <= aa {
		goto h
	}
	af = aa
i:
	ag = 0
	if af != 0 {
		V = ag
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		V = ag
		goto e
	}
	aP = m.G0
	c = aP - 1024
	m.G0 = c
	if d != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = c + 1024
	if U != 0 {
		V = U
		goto e
	}
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = n
c:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
l:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8787330
	x = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 114, 3, x, x, x, x, 8527702, j+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = n
	goto c
h:
	if k <= 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if aJ&8 != 0 {
		goto n
	}
	p = 20
o:
	if uint32(p) <= uint32(k) {
		goto l
	}
	ab = 1
	ac = int32(uint32(k+ab) >> (uint(ab) % 32))
	if uint32(p-ac) < uint32(k) {
		goto p
	}
	ad = ac + k
q:
	y = ad
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	ae = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, y<<2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = aO
	goto i
m:
	y = 5
	goto r
n:
	p = 40
	goto o
p:
	ad = p
	goto q
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = n
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aG == 2147483647 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(a1+W<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if W == 0 {
		goto u
	}
	X = aG
	Y = W
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = X + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aH
	l = Y
	goto c
j:
	z = 1023
	if (c^d)&3 != 0 {
		goto w
	}
	if d&3 == 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	if ah == 0 {
		goto y
	}
	ai = 1
	A = c + ai
	aj = 1022
	ak = 0
	B = d + ai
	if base.B2i32(B&3 == ak)|0 == ak {
		goto z
	}
	e = aj
	h = B
	f = A
	o = 1
d:
	if o == 0 {
		Q = f
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto A
	}
	if uint32(e) < 4 {
		s = e
		L = h
		t = f
		goto g
	}
	H = e
	q = h
	r = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	au = -2139062144
	if (16843008-I|I)&au != au {
		ax = H
		ay = q
		az = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	J = 4
	av = r + J
	aw = q + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		q = aw
		r = av
		goto B
	}
	s = K
	L = aw
	t = av
g:
	if s == 0 {
		Q = t
		goto f
	}
	ax = s
	ay = L
	az = t
C:
	N = ax
	O = ay
	u = az
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aA)
	if aA == 0 {
		goto E
	}
	P = 1
	aB = u + P
	aC = N - P
	if aC != 0 {
		N = aC
		O = O + P
		u = aB
		goto D
	}
	Q = aB
f:
	g = 0
	i = Q
b:
	if g != 0 {
		goto F
	}
G:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1023)) = uint8(aR)
	m.StepsLeft = b - 1
	aD = Fn24553(m, c)
	a = m.M
	b = m.StepsLeft
	aE = c + aD
	if aD != 0 {
		goto H
	}
	S = aE
I:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 47 {
		aF = 8980610
		goto J
	}
	T = S
K:
	if T == c {
		goto L
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aV)
M:
	aF = c
J:
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = aX
	goto k
w:
	s = z
	L = d
	t = c
	goto g
x:
	e = z
	h = d
	f = c
	o = 1
	goto d
y:
	g = z
	i = c
	goto b
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(al)
	if al == 0 {
		g = aj
		i = A
		goto b
	}
	am = 2
	C = c + am
	an = 1021
	ao = 0
	D = d + am
	if base.B2i32(D&3 == ao)|0 != ao {
		e = an
		h = D
		f = C
		o = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ap)
	if ap == 0 {
		g = an
		i = C
		goto b
	}
	E = 3
	F = c + E
	aq = 1020
	ar = 0
	G = d + E
	if base.B2i32(G&E == ar)|0 != ar {
		e = aq
		h = G
		f = F
		o = 1
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	if as == 0 {
		g = aq
		i = F
		goto b
	}
	at = 4
	e = 1019
	h = d + at
	f = c + at
	o = 1
	goto d
A:
	g = e
	i = f
	goto b
E:
	g = N
	i = u
	goto b
F:
	base.MemoryFill(m, i, int32(0), g)
	goto G
H:
	v = aE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 47 {
		T = v
		goto K
	}
	R = v - 1
	if uint32(c) < uint32(R) {
		v = R
		goto N
	}
	S = R
	goto I
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aU)
	goto M
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 9038559
	w = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 114, 3, w, w, w, w, 8527702, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = n
	goto c
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	X = a6
	Y = a5
	goto v
}
func Fn6141(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, i, g, h, p, w, x, y, z, A, B, e, d int32
	var C, D, E, F, G, H, I, J, q, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, al, j, am, an, ao, t, k, u, l, ap, aq int32
	var ar, v, as, at, au int32
	_, _, _, _, _ = z, N, P, W, aq
	n = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = o
	i = o
	g = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == 32 {
		goto c
	}
	if 2 <= uint32((h-9)&255) {
		goto i
	}
	if h != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w + p
j:
	t = g + 1
	if t < g {
		goto k
	}
	k = t
l:
	u = 1
	l = f + u
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap != 0 {
		f = l
		i = i + u
		g = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	aq = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = k
	goto g
m:
	m.StepsLeft = b - 1
	Fn6068(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	goto m
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao + 1
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if g < 5 {
		e = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		e = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < y-i {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 101 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D != 110 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 99 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if F != 111 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G != 100 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H != 105 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if I != 110 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if J != 103 {
		goto b
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	P = Fn6109(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 61 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6073(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn6109(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch aa - 34 {
	case 0:
		goto r
	default:
	case 5:
		goto s
	}
	m.StepsLeft = b - 1
	Fn6068(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	if h != 13 {
		goto n
	}
	goto c
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	N = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn6068(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6073(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6081(m, l0, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn6073(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn6143(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 39 {
		j = s
		goto f
	}
	v = s
	goto e
r:
	m.StepsLeft = b - 1
	Fn6073(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn6143(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 34 {
		j = r
		goto f
	}
	v = r
	goto e
k:
	k = 2147483647
	goto l
}
func Fn6251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, t, P, e, h, u, v, w, Q, i, R, j, S, x, y int32
	var T, z, k, l, A, B, c, n, U, V, W, X, o, C, D, E int32
	var Y, Z, aa, ab, f, ac, F, ad, ae, af, G, ag, p, H, d, q int32
	var ah, I, ai, aj, ak, al, am, an, ao, ap, J, K, r, aq, s, g int32
	var ar, L, as, at int32
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = base.I32_div_u_s(O<<8, t)
	if uint32(P) < uint32(N) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) <= uint32(u) {
		goto f
	}
	x = t
	y = u
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 2
	k = T + h<<(uint(z)%32)
	l = k + v<<(uint(z)%32)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == A {
		goto c
	}
	c = B
	n = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = base.I32_rem_u_s(U, e)
	if h == V {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	o = n
j:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != 0 {
		c = C
		n = o
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aa = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = base.I32_rem_u_s(f, ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(F) < uint32(ad) {
		goto m
	}
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ag + G<<2
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if H == 0 {
		s = p
		goto d
	}
	d = H
	q = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != f {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, am, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
e:
	J = d + 4
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 0 {
		d = K
		q = J
		goto o
	}
	s = J
d:
	m.StepsLeft = b - 1
	g = Fn11757(m, 12, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g != 0 {
		L = 0
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
		*(*int32)(unsafe.Add(a, uint32(g))) = l1
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(s))) = g
		as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = as + 1
		m.StepsLeft = b
		return L
	}
q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = at + 1
	m.StepsLeft = b
	return 0
f:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn11760(m, Q, e<<3, 9076928, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = e << 2
	if j != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = S
	y = w
	goto g
a:
	m.StepsLeft = b
	return 0
r:
	base.MemoryFill(m, i+j, int32(0), j)
	goto s
i:
	o = c + 4
	goto j
k:
	m.StepsLeft = b - 1
	Y = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = base.I32_rem_u_s(f, ae)
	G = af
	goto n
b:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		s = q
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l1
	m.StepsLeft = b
	return aq
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ak = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, ai, l1, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, r, aF, aG, aH, aI, aJ, aK, aL, s, t, aM, B, ae, af int32
	var C, u, aN, d, aO, aP, aQ, h, aR, ag, aS, L, N, aT, aU, ah int32
	var aV, ai, v, O, P, aW, aX, aY, k, Q, aZ, aj, ak, a0, al, am int32
	var w, l, a1, an, a2, ao, x, f, D, E, R, S, a3, a4, a5, i int32
	var a6, ap, F, G, aq, ar, H, T, U, g, c, y, I, as, a7, at int32
	var au, a8, a9, av, ba, bb, bc, bd, be, bf, J, aw, ax, V, W, X int32
	var e, Y, bg, Z, aa, K, z, A, ay, az, bh, aA, j, n, bi, bj int32
	var bk, bl, bm, aB, bn, o, p, bo, aC int32
	var ab, bp, aD, ac, ad, bq, br int64
	_ = bg
	q = 0
	if l3 != 0 {
		goto t
	}
	r = q
u:
	if l0 == 0 {
		goto v
	}
	if l1 <= 0 {
		goto w
	}
	if l4 == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aG = Fn11565(m, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(aL == 1) == 0 {
		goto A
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = base.I64_extend_i32_u(l1)
	t = 0
	if s == t {
		d = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aM == 0 {
		d = t
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if uint64(bp) < uint64(ab) {
		d = t
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if B == 0 {
		u = B
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae < 2 {
		u = B
		goto g
	}
	aD = base.I64_extend_i32_u(ae)
	af = B
	ac = aD
	ad = aD<<2 - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(af+base.I32_wrap_i64(int64(uint64(ab)>>(uint(ad)%64)))&15<<2)))
	if C == 0 {
		u = C
		goto g
	}
	if 2 < uint64(ac) {
		af = C
		ac = ac - 1
		ad = ad - 4
		goto B
	}
	u = C
g:
	if u == 0 {
		d = t
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u+base.I32_wrap_i64(ab)&15<<2)))
	d = aN
c:
	if d == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	h = 0
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ag = Fn11567(m, aR, 14)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ag == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(ag)))
	if L == 0 {
		goto l
	}
	if h == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	N = Fn6372(m, h, L)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6285(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if N != 0 {
		w = N
		l = N
		goto h
	}
m:
	am = 0
	o = am
	p = am
b:
	m.StepsLeft = b - 1
	Fn6285(m, p)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aC = o
G:
	m.StepsLeft = b
	return aC
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = aE
	goto u
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	aI = Fn11717(m, 64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		aC = q
		goto G
	}
	goto z
A:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b
	return 0
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aP = Fn6370(m, aO, l2, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = aP
	goto E
H:
	o = 0
	p = l
	goto b
d:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	aB = 1
	if l3 == 0 {
		o = aB
		p = n
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bn
	o = aB
	p = n
	goto b
h:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a2
K:
	if ao <= 0 {
		goto L
	}
	x = 0
	f = -1
	D = q
	E = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 0
	if base.B2i32(R == S)|base.B2i32(x < S) != 0 {
		i = S
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a3 <= x {
		i = 0
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+x<<2)))
	i = a5
n:
	if i == 0 {
		K = f
		z = D
		A = E
		goto i
	}
	if r != 0 {
		goto N
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G <= F {
		goto P
	}
	aq = F
	ar = F
	H = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = ap + 8 + H*24
	U = aq
	g = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = w + U*24
	y = U
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I == 2 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a7 <= H {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if au < at {
		V = y
		W = g
		goto p
	}
	if at != au {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if a8 == a9 {
		goto U
	}
	av = 1
V:
	if av == I {
		goto W
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if ba&1 != 0 {
		ax = g
		goto q
	}
	e = -1
e:
	if f < e {
		goto X
	}
	Y = f
Y:
	bg = base.B2i32(e <= f)
	if e <= f {
		goto Z
	}
	Z = i
aa:
	if e <= f {
		goto ab
	}
	aa = 1
ac:
	if e <= f {
		goto ad
	}
	if a1&1 == 0 {
		j = i
		n = l
		goto d
	}
	K = Y
	z = Z
	A = aa
i:
	ay = x + 1
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az == 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bh
af:
	if ay < aA {
		x = ay
		f = K
		D = z
		E = A
		goto M
	}
	if A == 0 {
		goto H
	}
	j = z
	n = l
	goto d
l:
	if h != 0 {
		w = h
		l = h
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah == 0 {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aV
ah:
	if ai <= 0 {
		goto m
	}
	v = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = 0
	if base.B2i32(O == P)|base.B2i32(v < P) != 0 {
		k = P
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if aW <= v {
		k = 0
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+v<<2)))
	k = aY
r:
	if k != 0 {
		goto aj
	}
ak:
	aj = v + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak == 0 {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a0
am:
	if aj < al {
		v = aj
		goto ai
	}
	goto m
F:
	w = L
	l = q
	goto h
ag:
	ai = -1
	goto ah
aj:
	Q = 0
	if r == Q {
		j = k
		n = Q
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aZ == r {
		j = k
		n = Q
		goto d
	}
	goto ak
al:
	al = -1
	goto am
J:
	ao = -1
	goto K
L:
	o = 0
	p = l
	goto b
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 != r {
		K = f
		z = D
		A = E
		goto i
	}
	goto O
P:
	e = 0
	goto e
an:
	e = X
	goto e
j:
	goto an
p:
	if V < G {
		aq = V
		ar = W
		H = H + 1
		goto Q
	}
	X = W
	goto j
ao:
	V = y + 1
	W = ax
	goto p
T:
	as = y + 1
	if as < G {
		c = c + 24
		y = as
		goto S
	}
	X = g
	goto j
q:
	goto ao
o:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	switch bb {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
s:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if bf&1 != 0 {
		J = g
		goto k
	}
	e = -1
	goto e
U:
	bq = *(*int64)(unsafe.Add(a, uint32(c+24)))
	br = *(*int64)(unsafe.Add(a, uint32(T)+16))
	av = base.B2i32(bq != br)
	goto V
W:
	ax = g + 1
	goto q
k:
	aw = y + 1
	if aw < G {
		U = aw
		g = J
		goto R
	}
	X = J
	goto j
f:
	J = g + 1
	goto k
ap:
	switch I {
	case 0:
		goto ar
	case 1:
		goto as
	default:
		goto f
	}
aq:
	if I == 1 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if bc&1 != 0 {
		J = g
		goto k
	}
	e = -1
	goto e
ar:
	be = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if be != 2 {
		goto s
	}
	goto f
as:
	bd = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bd != 2 {
		goto f
	}
	goto s
X:
	Y = e
	goto Y
Z:
	Z = D
	goto aa
ab:
	aa = E
	goto ac
ad:
	K = Y
	z = Z
	A = aa
	goto i
ae:
	aA = -1
	goto af
I:
	o = 0
	p = n
	goto b
}
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b8, r, c, b9, ca, aB, cb, d, aC, aD, aE, aF, s, cc, cd int32
	var aG, ce, cf, O, P, Q, R, e, S, aH, T, U, V, aI, cg, t int32
	var aJ, ch, aK, aL, aM, aN, aO, u, aP, W, f, g, h, aQ, X, aR int32
	var aS, aT, aU, aV, aW, Y, Z, aX, aa, aY, ab, aZ, ac, a0, ad, a1 int32
	var ae, af, a2, a3, a4, v, w, x, y, l, z, a5, a6, a7, ag, a8 int32
	var a9, ba, ah, bb, A, B, C, ai, bc, bd, be, bf, aj, bg, bh, bi int32
	var bj, bk, ak, bl, al, bm, D, am, bn, bo, n, o, ci, cj, bp, bq int32
	var br, ck, bs, cl, bt, an, bu, bv, bw, cm, bx, cn, by, bz, ao, i int32
	var j, k, bA, ap, bB, bC, bD, bE, bF, bG, aq, ar, bH, as, bI, at int32
	var bJ, au, bK, av, bL, bM, aw, bN, bO, bP, E, F, G, H, p, I int32
	var bQ, bR, bS, ax, bT, bU, bV, bW, bX, J, K, L, ay, bY, bZ, b0 int32
	var b1, az, b2, b3, b4, b5, aA, b6, b7, co, N int32
	q = 0
	b8 = m.G0
	r = b8 - 128
	m.G0 = r
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	b9 = Fn6517(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if b9 == 0 {
		N = q
		goto c
	}
	if 33 <= uint32(c) {
		goto e
	}
	d = r
f:
	if c != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = 0
	if c <= ao {
		goto a
	}
	if 4 <= uint32(c) {
		goto h
	}
	F = by
	G = d
	H = bz
	p = c
	I = ao
i:
	if p&1 != 0 {
		goto j
	}
	bT = F
	bU = G
	bV = H
	bW = I
	bX = p
k:
	if p == 1 {
		goto a
	}
	J = bT
	K = bU
	L = bV
	ay = bW
	bY = bX
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = bZ - ay
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b0 - b1
	az = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(K+az)))
	b3 = base.B2i32(uint32(b0) < uint32(b1)) + base.B2i32(uint32(bZ) < uint32(ay))
	b4 = b2 - b3
	b5 = *(*int32)(unsafe.Add(a, uint32(L+az)))
	*(*int32)(unsafe.Add(a, uint32(J+az))) = b4 - b5
	aA = 8
	b6 = bY - 2
	if b6 != 0 {
		J = J + aA
		K = K + aA
		L = L + aA
		ay = base.B2i32(uint32(b4) < uint32(b5)) + base.B2i32(uint32(b2) < uint32(b3))
		bY = b6
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	b7 = 1
	if d == r {
		N = b7
		goto c
	}
	m.StepsLeft = b - 1
	Fn11761(m, d, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	N = b7
c:
	m.G0 = r + 128
	m.StepsLeft = b
	return N
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	aB = Fn11757(m, c<<2, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if aB == 0 {
		N = q
		goto c
	}
	d = aB
	goto f
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != 0 {
		goto m
	}
	aD = d
n:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE != 0 {
		goto o
	}
	aF = d
p:
	s = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = 1
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = s
	R = d
	S = s
	T = q
	V = q
	O = P
	Q = R
	e = S
	aH = T
	U = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 2
	cg = *(*int32)(unsafe.Add(a, uint32(aD+U<<(uint(aI)%32))))
	t = 31
	aJ = cg & ((e + (s - cd)) >> (uint(t) % 32))
	ch = *(*int32)(unsafe.Add(a, uint32(aF+O<<(uint(aI)%32))))
	aK = ch & ((e + (s - cc)) >> (uint(t) % 32))
	aL = aH + aK
	aM = aJ + aL
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
	aN = base.B2i32(uint32(aL) < uint32(aK)) + base.B2i32(uint32(aM) < uint32(aJ))
	aO = e + 1
	if c != aO {
		P = int32(uint32(e+(aG-ce))>>(uint(t)%32)) + O
		R = Q + 4
		S = aO
		T = aN
		V = int32(uint32(e+(aG-cf))>>(uint(t)%32)) + U
		O = P
		Q = R
		e = S
		aH = T
		U = V
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = 0
	if c <= W {
		goto r
	}
	if 4 <= uint32(c) {
		goto s
	}
	w = u
	x = d
	y = aP
	l = c
	z = W
t:
	if l&1 != 0 {
		goto u
	}
	a8 = w
	a9 = x
	ba = y
	ah = z
	bb = l
v:
	if l == 1 {
		al = ah
		goto d
	}
	A = a8
	B = a9
	C = ba
	ai = ah
	bc = bb
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	be = bd - ai
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = be - bf
	aj = 4
	bg = *(*int32)(unsafe.Add(a, uint32(B+aj)))
	bh = base.B2i32(uint32(be) < uint32(bf)) + base.B2i32(uint32(bd) < uint32(ai))
	bi = bg - bh
	bj = *(*int32)(unsafe.Add(a, uint32(C+aj)))
	*(*int32)(unsafe.Add(a, uint32(A+aj))) = bi - bj
	bk = base.B2i32(uint32(bi) < uint32(bj)) + base.B2i32(uint32(bg) < uint32(bh))
	ak = 8
	bl = bc - 2
	if bl != 0 {
		A = A + ak
		B = B + ak
		C = C + ak
		ai = bk
		bc = bl
		goto w
	}
	al = bk
d:
	bm = al
x:
	D = aN - bm
	am = D ^ -1
	bn = 0
	if c != 1 {
		goto y
	}
	bu = bn
z:
	bv = bu << 2
	bw = u + bv
	cm = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bv + d
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cm&am | cn&D
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	goto a
m:
	aD = aC
	goto n
o:
	aF = aE
	goto p
r:
	bm = 0
	goto x
s:
	f = u
	g = d
	h = aP
	aQ = c
	X = W
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = aR - X
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS - aT
	aU = 4
	aV = *(*int32)(unsafe.Add(a, uint32(g+aU)))
	if uint32(aR) < uint32(X) {
		goto B
	}
	aW = 0
C:
	Y = aV + (aW - base.B2i32(uint32(aS) < uint32(aT)))
	Z = 4
	aX = *(*int32)(unsafe.Add(a, uint32(h+Z)))
	*(*int32)(unsafe.Add(a, uint32(f+aU))) = Y - aX
	aa = 8
	aY = *(*int32)(unsafe.Add(a, uint32(g+aa)))
	ab = aY - base.B2i32(uint32(Y) < uint32(aX)) - base.B2i32(uint32(aV) < uint32(Y))
	aZ = *(*int32)(unsafe.Add(a, uint32(h+aa)))
	*(*int32)(unsafe.Add(a, uint32(f+aa))) = ab - aZ
	ac = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(g+ac)))
	ad = a0 - base.B2i32(uint32(ab) < uint32(aZ)) - base.B2i32(uint32(aY) < uint32(ab))
	a1 = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	*(*int32)(unsafe.Add(a, uint32(f+ac))) = ad - a1
	ae = base.B2i32(uint32(a0) < uint32(ad)) + base.B2i32(uint32(ad) < uint32(a1))
	af = 16
	a2 = f + af
	a3 = h + af
	a4 = g + af
	v = aQ - Z
	if uint32(Z) <= uint32(v) {
		f = a2
		g = a4
		h = a3
		aQ = v
		X = ae
		goto A
	}
	if v == 0 {
		al = ae
		goto d
	}
	w = a2
	x = a4
	y = a3
	l = v
	z = ae
	goto t
B:
	aW = -1
	goto C
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	a6 = a5 - z
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 - a7
	ag = 4
	a8 = w + ag
	a9 = x + ag
	ba = y + ag
	ah = base.B2i32(uint32(a6) < uint32(a7)) + base.B2i32(uint32(a5) < uint32(z))
	bb = l - 1
	goto v
y:
	bo = bn
	n = d
	o = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ci&am | cj&D
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	bq = 4
	br = o + bq
	ck = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = n + bq
	cl = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ck&am | cl&D
	*(*int32)(unsafe.Add(a, uint32(bs))) = bp
	bt = 8
	an = bo + 2
	if c&-2 != an {
		bo = an
		n = n + bt
		o = o + bt
		goto D
	}
	if c&1 == 0 {
		goto a
	}
	bu = an
	goto z
h:
	i = by
	j = d
	k = bz
	bA = c
	ap = ao
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = bB - ap
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bC - bD
	bE = 4
	bF = *(*int32)(unsafe.Add(a, uint32(j+bE)))
	if uint32(bB) < uint32(ap) {
		goto F
	}
	bG = 0
G:
	aq = bF + (bG - base.B2i32(uint32(bC) < uint32(bD)))
	ar = 4
	bH = *(*int32)(unsafe.Add(a, uint32(k+ar)))
	*(*int32)(unsafe.Add(a, uint32(i+bE))) = aq - bH
	as = 8
	bI = *(*int32)(unsafe.Add(a, uint32(j+as)))
	at = bI - base.B2i32(uint32(aq) < uint32(bH)) - base.B2i32(uint32(bF) < uint32(aq))
	bJ = *(*int32)(unsafe.Add(a, uint32(k+as)))
	*(*int32)(unsafe.Add(a, uint32(i+as))) = at - bJ
	au = 12
	bK = *(*int32)(unsafe.Add(a, uint32(j+au)))
	av = bK - base.B2i32(uint32(at) < uint32(bJ)) - base.B2i32(uint32(bI) < uint32(at))
	bL = *(*int32)(unsafe.Add(a, uint32(k+au)))
	*(*int32)(unsafe.Add(a, uint32(i+au))) = av - bL
	bM = base.B2i32(uint32(bK) < uint32(av)) + base.B2i32(uint32(av) < uint32(bL))
	aw = 16
	bN = i + aw
	bO = k + aw
	bP = j + aw
	E = bA - ar
	if uint32(ar) <= uint32(E) {
		i = bN
		j = bP
		k = bO
		bA = E
		ap = bM
		goto E
	}
	if E == 0 {
		goto a
	}
	F = bN
	G = bP
	H = bO
	p = E
	I = bM
	goto i
F:
	bG = -1
	goto G
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	bR = bQ - I
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bR - bS
	ax = 4
	bT = F + ax
	bU = G + ax
	bV = H + ax
	bW = base.B2i32(uint32(bR) < uint32(bS)) + base.B2i32(uint32(bQ) < uint32(I))
	bX = p - 1
	goto k
}
func Fn6647(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var ai, e, l, v, h, w, c, x, n, y, z, A, B, f, C, o int32
	var aj, ak, al, am, p, D, E, F, G, H, q, I, an, J, K, L int32
	var N, r, d, g, s, O, P, Q, ao, R, S, ap, T, U, V, W int32
	var X, Y, Z, i, aa, j, ab, aq, ac, ad, ar, ae, af, t, ag, k int32
	var u, ah int64
	ai = m.G0
	e = ai - 16
	u = l1
	l = 7
	v = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(b, uint32(e+8+l))) = uint8(h)
	w = 1
	c = v + w
	ah = int64(uint64(u) >> 8)
	if ah != 0 {
		u = ah
		l = l - w
		v = c
		goto d
	}
	if c != 0 {
		goto e
	}
	if l0 == 0 {
		k = 1
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(ao)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return k
c:
	if c == 1 {
		k = s
		goto a
	}
	Y = 2
	Z = U
	i = X - Y
	aa = V
	j = W - Y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i+ab))))
	ac = 255
	ad = aa + (aq^d)&ac
	*(*uint8)(unsafe.Add(b, uint32(j+ab))) = uint8(ad)
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ae = 8
	af = (ar^d)&ac + int32(uint32(ad)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(af)
	t = 2
	ag = Z - t
	if ag != 0 {
		Z = ag
		i = i - t
		aa = int32(uint32(af) >> (uint(ae) % 32))
		j = j - t
		goto f
	}
	k = s
	goto a
g:
	R = c - 1
	S = Q + R
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	T = P + (ap ^ d&255)
	*(*uint8)(unsafe.Add(b, uint32(S))) = uint8(T)
	U = R
	V = int32(uint32(T) >> 8)
	W = S
	X = e + 15
	goto c
e:
	if l2 == 0 {
		goto h
	}
	n = 255
	if 128 < uint32(h&n) {
		goto i
	}
	if h&255 != 128 {
		goto j
	}
	if 2 <= uint32(c) {
		goto k
	}
	r = 0
l:
	d = 0 - r
	g = r
b:
	s = g + c
	if l0 == 0 {
		k = s
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(d)
	O = 1
	P = d & O
	Q = l0 + g
	if c&O != 0 {
		goto g
	}
	U = c
	V = P
	W = Q + c
	X = e + 16
	goto c
h:
	x = 0
	d = x
	g = base.B2i32(base.I32_extend8_s(h) < x)
	goto b
i:
	d = n
	g = 1
	goto b
j:
	d = n
	g = 0
	goto b
k:
	y = c - 1
	z = 3
	A = y & z
	B = 0
	if uint32(z) <= uint32(c-2) {
		goto m
	}
	F = B
	G = 1
n:
	H = A
	q = G + e - c + 16
	I = F
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	J = I | an
	K = 1
	L = H - K
	if L != 0 {
		H = L
		q = q + K
		I = J
		goto o
	}
	N = J
p:
	r = base.B2i32(N != 0)
	goto l
m:
	f = e - c + 20
	C = B
	o = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(f-2))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(f-3))))
	p = aj | (ak | (al | (C | am)))
	D = 4
	E = o + D
	if y&-4 != E {
		f = f + D
		C = p
		o = E
		goto q
	}
	if A == 0 {
		N = p
		goto p
	}
	F = p
	G = o + 5
	goto n
}
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, p, ar, as, G, at, au, av, H, aw, I, J, K, h, c int32
	var q, ax, L, ay, N, az, O, aA, aB, P, aC, aD, Q, j, R, S int32
	var T, U, V, w, x, W, X, Y, Z, aa, r, s, l, g, t, n int32
	var ab, y, ac, z, ad, e, d, k, A, aE, ae, aF, aG, B, aH, af int32
	var ag, ah, aI, aJ, aK, C, aL, ai, D, E, aM, aN, aO, aP, u, i int32
	var F, aj, ak, aQ, al, aR, am, an, ao, aS, ap, aT, v, o int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	p = l2 & 7
	switch p - 2 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
j:
	if l1 == 0 {
		o = 0
		goto f
	}
	if base.B2i32(p == 3)|base.B2i32(4 < uint32(p)) != 0 {
		o = -1
		goto f
	}
	I = l0 + l1
	J = 1
	K = l3 & J
	h = l1
	c = l0
	q = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch p - J {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	if h <= 0 {
		goto s
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = Q & 255
	if 0 <= Q {
		r = j
		s = 1
		goto g
	}
	if j&224 == 192 {
		goto t
	}
	if j&240 == 224 {
		goto u
	}
	if j&248 != 240 {
		goto v
	}
	if uint32(h) < 4 {
		goto w
	}
	x = -3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if W&192 != 128 {
		l = x
		goto d
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < X {
		l = x
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < Y {
		l = x
		goto d
	}
	Z = W<<12&258048 | j<<18&1835008
	if uint32(Z-1114112) < 4293918720 {
		goto x
	}
	aa = 63
	r = Y&aa | X&aa<<6 | Z
	s = 4
g:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = r
	l = s
d:
	g = l
a:
	if g < 0 {
		goto e
	}
	t = h - g
	n = c + g
h:
	if l0 == c {
		goto y
	}
	ab = 0
z:
	if K != 0 {
		goto A
	}
	y = 0
B:
	if n == I {
		goto C
	}
	ac = y
D:
	if K != 0 {
		goto E
	}
	z = y
F:
	if l2&8 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	ap = Fn6867(m, aS, l3|z, l4, l5)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ap < 0 {
		goto e
	}
	v = ap + q
k:
	if n != I {
		h = t
		c = n
		q = v
		goto o
	}
	o = v
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return o
e:
	o = -1
	goto f
m:
	if l1&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8659016)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 129, H, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto e
n:
	if l1&3 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8659016)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 133, G, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		o = -1
		goto f
	}
b:
	m.StepsLeft = b
	return 0
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	t = h
	n = c + 1
	goto h
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = aB << 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P | aC
	t = h
	n = c + 2
	goto h
r:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = ax << 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = ay<<16 | L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = az<<8 | N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | aA
	t = h
	n = c + 4
	goto h
s:
	g = 0
	goto a
t:
	if h == 1 {
		goto H
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R&192 != 128 {
		goto I
	}
	S = j << 6 & 1984
	if uint32(S) < 128 {
		goto J
	}
	r = R&63 | S
	s = 2
	goto g
H:
	g = -1
	goto a
I:
	g = -3
	goto a
J:
	g = -4
	goto a
u:
	if uint32(h) < 3 {
		goto K
	}
	T = -3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if U&192 != 128 {
		l = T
		goto d
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < V {
		l = T
		goto d
	}
	w = U<<6&4032 | j<<12&61440
	if uint32(w) < 2048 {
		goto L
	}
	if w&63488 != 55296 {
		goto M
	}
	g = -2
	goto a
K:
	g = -1
	goto a
L:
	g = -4
	goto a
M:
	r = w | V&63
	s = 3
	goto g
v:
	g = -2
	goto a
w:
	g = -1
	goto a
x:
	g = -4
	goto a
y:
	ab = 32
	goto z
A:
	y = ab
	goto B
C:
	ac = 64
	goto D
E:
	z = ac
	goto F
G:
	ad = 6
	e = f + ad
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e != 0 {
		goto N
	}
	if 128 <= uint32(d) {
		k = 4
		goto l
	}
	i = 1
c:
	if i < 0 {
		goto e
	}
	if i == 0 {
		v = q
		goto k
	}
	F = e
	aj = q
	ak = i
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	m.StepsLeft = b - 1
	al = Fn6867(m, aQ, l3|z, l4, l5)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if al < 0 {
		goto e
	}
	am = 1
	an = aj + al
	ao = ak - am
	if ao != 0 {
		F = F + am
		aj = an
		ak = ao
		goto O
	}
	v = an
	goto k
l:
	if uint32(d) <= 2047 {
		goto P
	}
	if uint32(d) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(d) {
		goto R
	}
	C = 4
	aL = base.B2i32(uint32(k) < uint32(C))
	if uint32(k) < uint32(C) {
		goto S
	}
	ai = C
T:
	if base.B2i32(e == 0)|aL != 0 {
		u = ai
		goto i
	}
	D = 63
	E = 128
	aM = d&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aM)
	aN = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aN)
	aO = int32(uint32(d)>>6)&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aO)
	aP = int32(uint32(d)>>12)&D | E
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aP)
	u = 4
i:
	i = u
	goto c
N:
	if 127 < uint32(d) {
		k = ad
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	i = 1
	goto c
P:
	A = 2
	aE = base.B2i32(uint32(k) < uint32(A))
	if uint32(k) < uint32(A) {
		goto U
	}
	ae = A
V:
	if base.B2i32(e == 0)|aE != 0 {
		u = ae
		goto i
	}
	aF = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aF)
	aG = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	i = 2
	goto c
U:
	ae = -1
	goto V
Q:
	if d&63488 == 55296 {
		goto W
	}
	B = 3
	aH = base.B2i32(uint32(k) < uint32(B))
	if uint32(k) < uint32(B) {
		goto X
	}
	af = B
Y:
	if base.B2i32(e == 0)|aH != 0 {
		u = af
		goto i
	}
	ag = 63
	ah = 128
	aI = d&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aI)
	aJ = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	aK = int32(uint32(d)>>6)&ag | ah
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aK)
	i = 3
	goto c
W:
	i = -2
	goto c
X:
	af = -1
	goto Y
R:
	i = -2
	goto c
S:
	ai = -1
	goto T
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, c, i, l, J, K, t, L, u, v, n, w, N, O, o int32
	var f, P, Q, R, S, T, U, V, W, X, e, Y, Z, aa, ab, ac int32
	var x, ad, ae, y, af, z, g, p, q, ag, ah, ai, d, aj, A, h int32
	var r, ak, al, am, j, an, ao, ap, aq, ar, B, as, C, D, E, at int32
	var F, au, av, aw, ax, ay, az, aA, aB, aC, G, aD, H, aE, s int32
	_ = aq
	k = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = c + 8
	if l == k {
		goto h
	}
	u = 1048576
	if u <= l2 {
		goto i
	}
	v = l2
j:
	n = 0
	m.StepsLeft = b - 1
	w = Fn6673(m, l, c+12, v, 57158664, l4, l5, l6, l7, n, n, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w <= 0 {
		goto k
	}
l:
	o = w
m:
	if o <= 0 {
		s = o
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	W = Fn6876(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aa = Fn6661(m, Y, Z-i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac - i
	if x != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	z = af
s:
	if 0 < z {
		goto t
	}
u:
	m.StepsLeft = b - 1
	au = Fn6879(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6278(m, aw, 3208)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	s = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8573324)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 786690, t, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		o = 0
		goto m
	}
a:
	m.StepsLeft = b
	return 0
i:
	v = u
	goto j
k:
	m.StepsLeft = b - 1
	Fn6658(m, l, 57158664)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
n:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn6660(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn6278(m, R, 3207)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn11761(m, T, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, f, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto o
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6278(m, aA, 3209)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, G, 8634993)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11755(m, 13, 524554, H, H)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = G
	goto c
b:
	m.StepsLeft = b - 1
	Fn6654(m, e, 57158600)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
d:
	if e == 0 {
		goto e
	}
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryCopy(m, ae, i, x)
	goto q
r:
	z = -1
	goto s
t:
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(g < q) != 0 {
		d = q
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag <= g {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g<<2)))
	d = ai
f:
	if d == 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aj
x:
	if 0 < A {
		goto y
	}
z:
	D = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at
B:
	if D < F {
		g = D
		goto v
	}
	goto u
w:
	A = -1
	goto x
y:
	h = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(h < r) != 0 {
		j = r
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= h {
		j = 0
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+h<<2)))
	j = am
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	ao = Fn6275(m, an, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn6281(m, d, h, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = h + 1
	if d == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	C = as
E:
	if B < C {
		h = B
		goto C
	}
	goto z
D:
	C = -1
	goto E
A:
	F = -1
	goto B
}
func Fn6921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, C, g, o, p, i, q, d, c, D, E, F, G, H, r int32
	var s, t, f, I, J, k, K, L, N, u, v, O, P, l, Q, w int32
	var R, S, T, U, j, V, x, y, W, X, Y, Z, h, aa, ab, z int32
	var ac, A, ad, n int32
	B = m.G0
	e = B - 16
	m.G0 = e
	if l5 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l5)+48))
	g = C
j:
	if l2 == 0 {
		goto k
	}
	p = 0
	if base.B2i32(l2 == 1)&base.B2i32(p < l3)|base.B2i32(l2 < p) != 0 {
		goto f
	}
	i = 0
	q = l2 + 7
	d = int32(uint32(q) >> 3)
	m.StepsLeft = a - 1
	c = Fn11757(m, d, 9076928, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		h = i
		goto b
	}
	if l0 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	O = Fn8542(m, g, c, d, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		h = i
		goto b
	}
c:
	l = q & 7
	if l3 < 0 {
		goto m
	}
	if l3 != 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(int64(U) | int64(int32(1)<<(uint(l)%32)))
d:
	V = j & int32(int64(int32(510)<<(uint(l)%32))^int64(int32(-1)))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(V)
	if l4 != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Y = Fn6521(m, c, d, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = base.B2i32(Y != 0)
b:
	m.StepsLeft = a - 1
	Fn11763(m, c, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = h
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return n
i:
	g = 0
	goto j
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, z, 8747398)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11755(m, 3, 118, A, A)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = z
	goto g
k:
	if base.B2i32(l3 != -1)|l4 != 0 {
		goto f
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = o
	n = 1
	goto g
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn8537(m, g, c, d, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		h = i
		goto b
	}
	if l0 != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn8542(m, g, e+15, 1, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	if uint32(r) < 42 {
		goto q
	}
	if 83 < uint32(r) {
		goto r
	}
	s = 255
s:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(s)
r:
	if d == 1 {
		goto c
	}
	t = d - 1
	f = c
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn8542(m, g, e+15, 1, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto h
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(e)+15)))
	if k < 0 {
		goto u
	}
	if uint32(k) <= 41 {
		goto v
	}
	if 83 < uint32(k) {
		goto e
	}
	N = 255
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(N)
e:
	u = 1
	v = t - u
	if v != 0 {
		t = v
		f = f + u
		goto t
	}
	goto c
h:
	h = 0
	goto b
q:
	s = 0
	goto s
u:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(K)
	goto e
v:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(f+1))) = uint8(L)
	goto e
m:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = Q
	goto d
n:
	w = 1
	if l2&7 != w {
		T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		j = int32(int64(T) | int64(int32(3)<<(uint(l-1)%32)))
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	S = R | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(S)
	j = w
	goto d
o:
	x = 1
	y = c + d - x
	W = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	X = W | x
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(X)
	goto p
}
func Fn6936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bS, f, bT, bU, bV, k, bW, bX, bY, s, bZ, b0, af, b1, ag int32
	var ah, J, t, K, ai, b2, g, aj, h, i, b3, b4, ak, al, u, L int32
	var am, p, b5, o, an, b6, c, v, ao, w, ap, N, aq, l, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, O, b7, aE, aF, aG int32
	var aH, x, b8, aI, aJ, aK, b9, d, y, aL, z, aM, P, aN, n, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, ca, a1, a2 int32
	var a3, a4, A, cb, a5, a6, j, a7, q, a8, cc, e, B, a9, C, ba int32
	var R, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, S int32
	var cd, bp, bq, br, bs, D, ce, bt, bu, bv, bw, bx, cf, by, bz, cg int32
	var bA, r, ch, bB, ci, bC, bD, cj, bE, ck, bF, bG, cl, T, bH, E int32
	var cm, F, U, cn, bI, V, bJ, co, cp, W, bK, cq, bL, X, cr, G int32
	var Y, H, Z, bM, aa, bN, cs, ct, ab, ac, bO, ad, cu, cv, ae, cw int32
	var cx, bP, bQ, bR int32
	_, _, _ = b8, cb, ce
	I = 0
	bS = m.G0
	f = bS - 32
	m.G0 = f
	if l1 == l2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6447(m, l4)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn6449(m, l4)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if k == 0 {
		W = I
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = bX + bY + 4
	m.StepsLeft = b - 1
	bZ = Fn6517(m, k, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		W = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	if s <= 0 {
		goto c
	}
	af = s << 2
	if af == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryFill(m, b1, int32(0), af)
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 < ag {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < E {
		goto j
	}
	bJ = E
k:
	if bJ == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	co = Fn6935(m, l0, k, l3)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	W = co
b:
	if l4 != 0 {
		goto n
	}
d:
	bR = W
o:
	m.G0 = f + 32
	m.StepsLeft = b
	return bR
g:
	m.StepsLeft = b - 1
	bT = Fn6937(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		bR = bT
		goto o
	}
a:
	m.StepsLeft = b
	return 0
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ag
	t = 0
	K = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = t | 1
	if J != ai {
		goto q
	}
	g = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < aj {
		goto s
	}
	T = J
t:
	bH = t + 2
	if bH < T {
		J = T
		t = bH
		K = K + 8
		goto p
	}
	goto i
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	g = b2
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(ah+t<<2)))
	i = g ^ h
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = 0
	al = aj
	u = ak
	L = ak
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = u + b4
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if al != L+1 {
		goto v
	}
	o = 0
w:
	an = 0
	b6 = m.G0
	c = b6 - 32
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	v = o & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	ao = 2
	w = o << (uint(ao) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v ^ w
	ap = 1
	N = v << (uint(ap) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w ^ N
	aq = v ^ N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq ^ w
	l = 28
	ar = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>4)&l)))
	as = int32(uint32(g) >> (uint(ap) % 32))
	at = *(*int32)(unsafe.Add(a, uint32(c+as&l)))
	au = 7
	av = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>(uint(au)%32))&l)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>10)&l)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>13)&l)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>16)&l)))
	az = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>19)&l)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>22)&l)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>25)&l)))
	aC = int32(uint32(ar)>>26) ^ int32(uint32(at)>>29) ^ int32(uint32(av)>>23) ^ int32(uint32(aw)>>20) ^ int32(uint32(ax)>>17) ^ int32(uint32(ay)>>14) ^ int32(uint32(az)>>11) ^ int32(uint32(aA)>>8) ^ int32(uint32(aB)>>5)
	aD = 12
	O = *(*int32)(unsafe.Add(a, uint32(c|int32(uint32(g)>>(uint(l)%32))&aD)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c+g&au<<(uint(ao)%32))))
	aE = b7 ^ at<<3 ^ ar<<6 ^ av<<9 ^ aw<<(uint(aD)%32) ^ ax<<15 ^ ay<<18 ^ az<<21 ^ aA<<24 ^ aB<<27
	if o&1073741824 == an {
		goto x
	}
	aF = g ^ O
	aG = int32(uint32(aF)>>2) ^ aC
	aH = aF<<30 ^ aE
y:
	x = 0
	b8 = base.B2i32(x <= o)
	if x <= o {
		goto z
	}
	aI = as
A:
	*(*int32)(unsafe.Add(a, uint32(f|12))) = aG ^ aI
	if x <= o {
		goto B
	}
	aJ = g << 31
C:
	*(*int32)(unsafe.Add(a, uint32(f|8))) = aH ^ aJ
	aK = 0
	b9 = m.G0
	d = b9 - 32
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	y = p & 1073741823
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	aL = 2
	z = p << (uint(aL) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y ^ z
	aM = 1
	P = y << (uint(aM) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z ^ P
	aN = y ^ P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN ^ z
	n = 28
	aO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>4)&n)))
	aP = int32(uint32(h) >> (uint(aM) % 32))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+aP&n)))
	aR = 7
	aS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>(uint(aR)%32))&n)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>10)&n)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>13)&n)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>16)&n)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>19)&n)))
	aX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>22)&n)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>25)&n)))
	aZ = int32(uint32(aO)>>26) ^ int32(uint32(aQ)>>29) ^ int32(uint32(aS)>>23) ^ int32(uint32(aT)>>20) ^ int32(uint32(aU)>>17) ^ int32(uint32(aV)>>14) ^ int32(uint32(aW)>>11) ^ int32(uint32(aX)>>8) ^ int32(uint32(aY)>>5)
	a0 = 12
	Q = *(*int32)(unsafe.Add(a, uint32(d|int32(uint32(h)>>(uint(n)%32))&a0)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+h&aR<<(uint(aL)%32))))
	a1 = ca ^ aQ<<3 ^ aO<<6 ^ aS<<9 ^ aT<<(uint(a0)%32) ^ aU<<15 ^ aV<<18 ^ aW<<21 ^ aX<<24 ^ aY<<27
	if p&1073741824 == aK {
		goto D
	}
	a2 = h ^ Q
	a3 = int32(uint32(a2)>>2) ^ aZ
	a4 = a2<<30 ^ a1
E:
	A = 0
	cb = base.B2i32(A <= p)
	if A <= p {
		goto F
	}
	a5 = aP
G:
	*(*int32)(unsafe.Add(a, uint32(f|4))) = a3 ^ a5
	if A <= p {
		goto H
	}
	a6 = h << 31
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = a4 ^ a6
	j = 28
	a7 = 24
	q = o ^ p
	a8 = 0
	cc = m.G0
	e = cc - 32
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	B = q & 1073741823
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	a9 = 2
	C = q << (uint(a9) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B ^ C
	ba = 1
	R = B << (uint(ba) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C ^ R
	bb = B ^ R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bb ^ C
	bc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>4)&j)))
	bd = int32(uint32(i) >> (uint(ba) % 32))
	be = *(*int32)(unsafe.Add(a, uint32(e+bd&j)))
	bf = 7
	bg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>(uint(bf)%32))&j)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>10)&j)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>13)&j)))
	bj = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>16)&j)))
	bk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>19)&j)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>22)&j)))
	bm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(i)>>25)&j)))
	bn = int32(uint32(bc)>>26) ^ int32(uint32(be)>>29) ^ int32(uint32(bg)>>23) ^ int32(uint32(bh)>>20) ^ int32(uint32(bi)>>17) ^ int32(uint32(bj)>>14) ^ int32(uint32(bk)>>11) ^ int32(uint32(bl)>>8) ^ int32(uint32(bm)>>5)
	bo = 12
	S = *(*int32)(unsafe.Add(a, uint32(e|int32(uint32(i)>>(uint(j)%32))&bo)))
	cd = *(*int32)(unsafe.Add(a, uint32(e+i&bf<<(uint(a9)%32))))
	bp = cd ^ be<<3 ^ bc<<6 ^ bg<<9 ^ bh<<(uint(bo)%32) ^ bi<<15 ^ bj<<18 ^ bk<<21 ^ bl<<(uint(a7)%32) ^ bm<<27
	if q&1073741824 == a8 {
		goto J
	}
	bq = i ^ S
	br = int32(uint32(bq)>>2) ^ bn
	bs = bq<<30 ^ bp
K:
	D = 0
	ce = base.B2i32(D <= q)
	if D <= q {
		goto L
	}
	bt = bd
M:
	*(*int32)(unsafe.Add(a, uint32(f+j))) = br ^ bt
	if D <= q {
		goto N
	}
	bu = i << 31
O:
	*(*int32)(unsafe.Add(a, uint32(f+a7))) = bs ^ bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+28))
	by = bv ^ (bw ^ (bx ^ cf))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = bv ^ (bw ^ (bz ^ cg))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	r = u + (b3 + K)
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bz ^ ch
	bB = r + 4
	ci = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ci ^ bA
	bC = 8
	bD = r + bC
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj ^ by
	bE = r + 12
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bx ^ ck
	bF = L + 2
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bF < bG {
		al = bG
		u = u + bC
		L = bF
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = cl
	goto t
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	o = b5
	goto w
x:
	aG = aC ^ int32(uint32(O)>>2)
	aH = aE ^ O<<30
	goto y
z:
	aI = x
	goto A
B:
	aJ = 0
	goto C
D:
	a3 = aZ ^ int32(uint32(Q)>>2)
	a4 = a1 ^ Q<<30
	goto E
F:
	a5 = A
	goto G
H:
	a6 = 0
	goto I
J:
	br = bn ^ int32(uint32(S)>>2)
	bs = bp ^ S<<30
	goto K
L:
	bt = D
	goto M
N:
	bu = 0
	goto O
j:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E
	U = cm + E<<2 - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if cn != 0 {
		V = F
		goto Q
	}
	bI = 1
	if bI < F {
		F = F - bI
		U = U - 4
		goto P
	}
	V = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	bJ = V
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto m
n:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if bK != 0 {
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bL = cq - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = bL
	X = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	G = *(*int32)(unsafe.Add(a, uint32(cr+bL<<2)))
	if uint32(X) <= uint32(G) {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	H = X - G
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = Y - H
	Z = 1
	bM = (Y - Z) & 15
	if H&Z == 0 {
		ab = H
		ac = bM
		goto f
	}
	aa = 1
	bN = H - aa
	if Y&15 != aa {
		ab = bN
		ac = bM - aa
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ct
	ab = bN
	ac = 15
f:
	if X == G+Z {
		goto e
	}
	bO = ab
	ad = ac
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto T
	}
	ae = ad - 1
U:
	if ae != 0 {
		goto V
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cx
	bP = 15
W:
	bQ = bO - 2
	if bQ != 0 {
		bO = bQ
		ad = bP
		goto S
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = G
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = bK - 1
	goto d
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cv
	ae = 15
	goto U
V:
	bP = ae - 1
	goto W
}
func Fn7209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, A, B, o, C, i, D, E, e, F, G, p, H, j, I int32
	var J, k, f, K, L, q, N, l, O, P, g, Q, R, r, S, n int32
	var T, U, V, W, s, t, u, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var v, ag, ah, w, ai, aj, ak, al, x, y, z int32
	var am, c, an int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == h {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&1 != 0 {
		goto d
	}
	i = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6511(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		j = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&1 != 0 {
		goto f
	}
	j = e
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6511(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == k {
		l = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L&1 != 0 {
		goto h
	}
	l = f
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6511(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		n = k
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q&2 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R&1 != 0 {
		goto j
	}
	n = g
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6511(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	am = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = am
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11761(m, V, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	u = Fn6312(m, t, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if u != 0 {
		goto k
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6513(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn6513(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn6513(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6513(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11761(m, ag, 9076928, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	w = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	x = v
	y = 3
	z = 40
m:
	*(*int32)(unsafe.Add(a, uint32(z+l0))) = y
	m.StepsLeft = b
	return x
k:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = an
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = 1
	y = al
	z = 52
	goto m
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto k
d:
	m.StepsLeft = b - 1
	o = Fn6515(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	i = o
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	p = Fn6515(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	j = p
	goto e
h:
	m.StepsLeft = b - 1
	q = Fn6515(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	l = q
	goto g
j:
	m.StepsLeft = b - 1
	r = Fn6515(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		n = r
		goto i
	}
	goto b
	goto b
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, F, c, G, q, r, s, h, H, I, k, J, K, L, f, t int32
	var N, u, e, i, O, P, l, n, Q, R, S, j, T, U, V, W int32
	var X, Y, Z, aa, g, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, w, o, am, an, ao, ap, aq, ar, x, as, at, y, z, A, au int32
	var B, av, aw, ax, ay, az, aA, aB, C, D, aC, E, d int32
	p = 0
	F = m.G0
	c = F - 80
	m.G0 = c
	if l1 == p {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = G
g:
	if q <= 0 {
		d = 1
		goto b
	}
	r = l3 + 8
	s = l3 + 4
	h = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 9076928
	m.StepsLeft = a - 1
	H = Fn6356(m, l2, 9067794, c - -64)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto i
	}
	k = 0
	if base.B2i32(l1 == k)|base.B2i32(h < k) != 0 {
		f = k
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J <= h {
		f = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+h<<2)))
	f = L
d:
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)))
	u = N
k:
	if 0 < u {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9076928
	m.StepsLeft = a - 1
	av = Fn6356(m, l2, 9033237, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	ay = Fn7500(m, l2, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto o
	}
	m.StepsLeft = a - 1
	aA = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		d = 0
		goto b
	}
	C = 1
	D = h + C
	if l1 == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = aC
q:
	if D < E {
		h = D
		goto h
	}
	d = C
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return d
f:
	q = -1
	goto g
a:
	m.StepsLeft = a
	return 0
i:
	d = 0
	goto b
j:
	u = -1
	goto k
l:
	e = 0
	i = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 9076928
	m.StepsLeft = a - 1
	O = Fn6356(m, l2, 9067740, c+48)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(i < n) != 0 {
		j = n
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l)))
	if Q <= i {
		j = 0
		goto e
	}
	R = *(*int32)(unsafe.Add(b, uint32(l)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+i<<2)))
	j = S
e:
	T = *(*int32)(unsafe.Add(b, uint32(j)))
	switch T {
	case 0:
		goto s
	case 1:
		goto t
	default:
		d = e
		goto b
	}
u:
	goto m
c:
	z = i + 1
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(b, uint32(A)))
	B = au
w:
	if z < B {
		i = z
		goto r
	}
	goto u
t:
	g = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	v = Fn7488(m, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn6583(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 9076928
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = r
	m.StepsLeft = a - 1
	ae = Fn6356(m, l2, 9032749, c+32)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn6560(m, l2, v)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		d = e
		goto b
	}
	if g == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	al = Fn6279(m, ak)
	b = m.M
	a = m.StepsLeft
	w = al
y:
	if w <= 0 {
		goto c
	}
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn7489(m, g, o)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn6898(m, l2, ac, am, l3+12)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	aq = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto A
	}
	d = e
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9076928
	m.StepsLeft = a - 1
	U = Fn6356(m, l2, 9033725, c+16)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	X = Fn6560(m, l2, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Z = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = e
		goto b
	}
	goto c
x:
	w = 0
	goto y
A:
	x = o + 1
	if g == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	at = Fn6279(m, as)
	b = m.M
	a = m.StepsLeft
	y = at
C:
	if y <= x {
		goto c
	}
	o = x
	goto z
B:
	y = 0
	goto C
v:
	B = -1
	goto w
n:
	d = 0
	goto b
o:
	d = 0
	goto b
p:
	E = -1
	goto q
}
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, c, x, U, y, V, W, n, X, o, p, Y, Z, aa, f, z int32
	var ab, A, d, B, C, q, D, E, ac, ad, ae, af, F, ag, ah, e int32
	var G, ai, r, g, H, aj, h, ak, al, am, an, s, ao, ap, aq, I int32
	var ar, as, at, au, J, av, aw, ax, ay, K, az, aA, i, t, L, aB int32
	var aC, aD, aE, u, aF, aG, aH, N, aI, aJ, aK, aL, O, aM, P, aN int32
	var Q, aO, aP, v, w, aQ, aR, aS, aT, R, S, j, k, l, aU, aV int32
	_, _, _, _, _, _, _ = ad, ak, as, az, aB, aJ, aO
	T = m.G0
	c = T - 96
	m.G0 = c
	m.StepsLeft = a - 1
	x = Fn6583(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn6559(m, c+16, 80, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, F, 8412587)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	Fn11755(m, 6, 121, 8515855, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	R = F
m:
	S = 0
	j = R
	k = S
	l = S
b:
	m.StepsLeft = a - 1
	Fn8549(m, j)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8445(m, k)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return l
c:
	G = *(*int32)(unsafe.Add(b, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(b, uint32(e)+16))
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	g = *(*int32)(unsafe.Add(b, uint32(e)+8))
	H = 0
	if l1 == H {
		h = H
		goto d
	}
	if l2 != -1 {
		h = l2
		goto d
	}
	m.StepsLeft = a - 1
	aj = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	h = aj
d:
	if g != -1 {
		goto n
	}
	i = 0
	t = 0
o:
	if r == -1 {
		goto p
	}
	m.StepsLeft = a - 1
	aB = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn6575(m, r)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn8467(m, l6, aD, l7)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if u != 0 {
		Q = u
		goto e
	}
	m.StepsLeft = a - 1
	aG = Fn6575(m, r)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn8037(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if N != 0 {
		Q = N
		goto e
	}
	m.StepsLeft = a - 1
	aJ = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, O, 8412587)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 161, P, P)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		j = i
		k = O
		l = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	y = *(*int32)(unsafe.Add(b, _consts[29]))
	if y != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	z = Fn6585(m, c+16, 57184080, 34, 24, 3790)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	goto j
q:
	m.StepsLeft = a - 1
	Fn6282(m, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	n = Fn6272(m, W, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[29]))
	p = 0
	if base.B2i32(o == p)|base.B2i32(n < p) != 0 {
		f = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(o)))
	if Y <= n {
		f = 0
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	aa = *(*int32)(unsafe.Add(b, uint32(Z+n<<2)))
	f = aa
f:
	if f != 0 {
		e = f
		goto c
	}
	goto r
k:
	A = c + 16
	d = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + d
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[30]))))
	if C == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(C)
	q = d + 1
	if 79 != q {
		d = q
		goto s
	}
	D = A + q
	E = d + 8871108
u:
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(ac)
	m.StepsLeft = a - 1
	ad = Fn24553(m, E)
	b = m.M
	a = m.StepsLeft
	goto l
t:
	D = B
	E = 8871107 + d
	goto u
n:
	m.StepsLeft = a - 1
	ak = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn6575(m, g)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn8574(m, l6, am, l7)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if s != 0 {
		K = s
		goto g
	}
	m.StepsLeft = a - 1
	ap = Fn6575(m, g)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn8034(m, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto g
	}
	m.StepsLeft = a - 1
	as = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, J, 8412587)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn6575(m, g)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m, 6, 160, aw, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = J
	goto m
g:
	m.StepsLeft = a - 1
	az = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = s
	t = K
	goto o
h:
	if G != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	aS = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = i
	k = w
	l = aS
	goto b
p:
	L = 0
	v = L
	w = L
	goto h
e:
	m.StepsLeft = a - 1
	aO = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	v = Q
	w = u
	goto h
v:
	m.StepsLeft = a - 1
	aQ = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, h, l3, t, v, l5, l6, l7)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	j = i
	k = w
	l = aQ
	goto b
}
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, L, x, N, O, y, j, P, p, Q, z, c, A, R, S int32
	var T, U, V, W, X, Y, B, Z, C, q, aa, k, ab, D, r, ac int32
	var ad, ae, af, E, g, ag, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var F, aG, G, s, aH, l, aI, H, t, aJ, aK, aL, aM, I, h, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, e, J, u, n int32
	var o, v, w, a0, i int32
	d = 0
	if l0 == d {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)+144))
	if N == 0 {
		i = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+148))
	if O == 0 {
		i = d
		goto c
	}
n:
	if l2 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	j = Fn8426(m, l1, l0, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		u = d
		n = d
		o = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	m.StepsLeft = b - 1
	Fn8425(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	if p == z {
		u = d
		n = d
		o = z
		goto d
	}
	c = p
	A = p
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aX = Fn6887(m, l0, c, 135)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = aX
b:
	J = e
s:
	u = c
	n = J
	o = A
d:
	if l2 == 0 {
		w = o
		goto e
	}
	if n != 0 {
		goto t
	}
	v = 0
u:
	if v == 0 {
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = 0
e:
	m.StepsLeft = b - 1
	Fn8274(m, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = n
c:
	m.StepsLeft = b
	return i
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if L != 0 {
		goto n
	}
	i = d
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if y != 0 {
		c = y
		A = d
		goto q
	}
	goto p
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn8280(m, c, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = d
	goto b
f:
	J = f
	goto s
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+144))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if U == W {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aj = Fn6575(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn8277(m, c, aj)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn8279(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+148))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, ao, l1, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av == 1) == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+144))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ay == aA {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn6891(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8280(m, c, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8274(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = d
	goto b
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y == 1) == 0 {
		e = d
		goto b
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	C = Fn6279(m, Z)
	a = m.M
	b = m.StepsLeft
	if B < C {
		goto y
	}
z:
	g = 0
h:
	if g == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
		e = ah
		goto b
	}
A:
	goto x
y:
	q = B
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn6280(m, aa, q)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = 135
	if ab&D != D {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == r {
		g = k
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ac != ad {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ae == af {
		g = k
		goto h
	}
i:
	E = q + 1
	if C != E {
		q = E
		goto B
	}
	goto z
g:
	m.StepsLeft = b - 1
	Fn8274(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	G = Fn6279(m, aG)
	a = m.M
	b = m.StepsLeft
	if F < G {
		goto C
	}
D:
	h = 0
j:
	if h == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn8280(m, c, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto b
k:
	m.StepsLeft = b - 1
	aQ = Fn6889(m, l0, c, f, 135)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+144))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aV
	goto f
C:
	s = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	l = Fn6280(m, aH, s)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = 135
	if aI&H != H {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == t {
		h = l
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aJ != aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aL == aM {
		h = l
		goto j
	}
l:
	I = s + 1
	if G != I {
		s = I
		goto F
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn8280(m, c, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = d
	goto b
t:
	v = u
	goto u
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, e, I, i, J, j, K, L, N, O, k, P, l, Q, R int32
	var S, n, T, o, U, f, h, V, p, g, q, r, W, s, X, Y int32
	var t, u, Z, aa, ab, v, ac, w, ad, ae, af, ag, ah, x, ai, aj int32
	var y, z, A, ak, al, am, an, ao, ap, aq, ar, B, C, as, at, au int32
	var av, D, aw, ax, ay, az, E, aA, F, aB, d int32
	var G, aC, aD int64
	_ = as
	H = m.G0
	c = H - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if L != 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = 1
	z = int32(uint32(aj)>>(uint(y)%32)) & y
h:
	A = 0
	if base.B2i32(z == A)|base.B2i32(l2 < A) != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, l2, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if C != 0 {
		goto i
	}
	D = B
j:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+44))
	m.StepsLeft = b - 1
	Fn6422(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = aq
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, i, 8882876)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 218, j, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if N == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if R&8 != 0 {
		goto l
	}
	f = c + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8606093
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	aC = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aD
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(q != 256)&base.B2i32(q != 128) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(W)+136))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
m:
	if v < 0 {
		x = p
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ac
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	af = *(*int32)(unsafe.Add(a, uint32(w)+84))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, l1, c+76, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = ag
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai | 2048
	d = x
	goto b
k:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, k, 8882876)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 188, l, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = k
	goto b
l:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, n, 8882876)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 188, o, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = n
	goto b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	if u == 0 {
		w = t
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, Z, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = aa
	goto m
d:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, E, 8882876)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 178, F, F)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = E
	goto b
g:
	z = 0
	goto h
i:
	m.StepsLeft = b - 1
	as = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au | 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = av
	goto j
}
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, c, N, O, P, Q, R, S, k, p, l, q, e, T, n int32
	var i, r, s, t, g, U, V, W, X, Y, u, Z, aa, v, ab, w int32
	var ac, x, ad, ae, af, y, ag, z, ah, A, B, o, j, f, C, ai int32
	var D, aj, E, ak, al, am, an, ao, F, ap, G, aq, ar, as, H, at int32
	var I, J, au, av, aw, K, d int32
	h = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if N&1 == h {
		d = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch O {
	case 0, 3:
		d = h
		goto b
	case 1:
		goto d
	default:
	}
e:
	if l5 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	if l1 != 0 {
		goto g
	}
	k = 4295
h:
	if l1 != 0 {
		goto i
	}
	p = 828
j:
	l = l0 + p
	if l1 != 0 {
		goto k
	}
	q = 792
l:
	e = l0 + q
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T == 0 {
		goto m
	}
	n = c + 12
	i = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 16 - s
	if uint32(r) < uint32(t) {
		goto n
	}
	g = t
o:
	if g != 0 {
		goto p
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V - g
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + g
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X + g
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	u = Y & -16
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 16 {
		o = l1
		j = 0
		f = u
		goto c
	}
	if uint32(l3) <= 15 {
		goto r
	}
	x = 16
	m.StepsLeft = b - 1
	ad = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l1, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if l1 != 0 {
		goto t
	}
	B = A
u:
	o = B
	j = x
	f = u
c:
	if f != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = at
	J = j
w:
	if I != 0 {
		goto x
	}
	K = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	d = K
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	m.StepsLeft = b - 1
	R = Fn9036(m, l0+624, l0+32, P, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 1 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = 1
	goto b
g:
	k = 4294
	goto h
i:
	p = 812
	goto j
k:
	q = 788
	goto l
m:
	o = l1
	j = 0
	f = l5 & -16
	goto c
n:
	g = r
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, l+s, U, g)
	goto q
r:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, v, 8625744)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 106, w, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = v
	goto b
s:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, y, 8625744)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 102, z, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = y
	goto b
t:
	B = l1 + 16
	goto u
v:
	C = j + f
	if uint32(l3) < uint32(C) {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	am = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, al, o, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar + f
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = as - f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	I = H
	J = C
	goto w
z:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, D, 8625744)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 106, E, E)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = D
	goto b
A:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, F, 8625744)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 102, G, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = F
	goto b
x:
	m.StepsLeft = b - 1
	au = Fn8908(m, l, e, 16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
		K = base.B2i32(aw == 0)
		goto y
	}
	d = 0
	goto b
}
func Fn9714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, K, L, l, N, O, u, P, e, Q, R, v, S, f, T, U int32
	var w, V, W, X, x, Y, n, o, y, z, p, Z, aa, c, ab, ac int32
	var ad, A, B, g, d, ae, h, af, ag, C, D, ah, ai, aj, E, F int32
	var ak, al, am, G, H, an, ao, ap, q, r, i, s, I, aq, ar, as int32
	var t, J, at, au, av, j, aw int32
	k = 0
	m.StepsLeft = a - 1
	K = Fn9715(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		j = k
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	au = Fn9716(m, l, e, o, n, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = au
b:
	m.StepsLeft = a
	return j
h:
	m.StepsLeft = a - 1
	Fn11763(m, c, l2, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666191)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 129, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666191)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 132, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666191)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 140, w, w)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666191)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 105, x, x)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	z = 1
	p = int32(uint32(o+z) >> (uint(z) % 32))
	m.StepsLeft = a - 1
	Z = Fn9716(m, l, e, p, n, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn11757(m, l2, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		j = k
		goto b
	}
	m.StepsLeft = a - 1
	ac = Fn9716(m, y, e+o-p, p, n, f, c, l2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto h
	}
	A = l2 & 3
	B = 0
	if 4 <= uint32(l2) {
		goto i
	}
	r = B
j:
	i = l1 + r
	s = r + c
	I = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	as = aq ^ ar
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(as)
	t = 1
	J = I - t
	if J != 0 {
		i = i + t
		s = s + t
		I = J
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn11763(m, c, l2, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
i:
	g = B
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = l1 + g
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	h = g + c
	af = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	C = 1
	D = d + C
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(h+C))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aj)
	E = 2
	F = d + E
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(h+E))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(am)
	G = 3
	H = d + G
	an = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(h+G))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(ap)
	q = g + 4
	if l2&-4 != q {
		g = q
		goto m
	}
	if A == 0 {
		goto l
	}
	r = q
	goto j
}
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bj, bk, ak, al, i, e, bl, bm, am, F, o, bn, p, an, q int32
	var ao, ap, bo, aq, bp, ar, as, r, G, j, k, at, au, H, s, bq int32
	var t, av, u, aw, ax, br, ay, bs, az, aA, v, I, l, aB, aC, c int32
	var bt, w, f, bu, J, K, L, bv, aD, bw, N, x, aE, aF, aG, O int32
	var aH, aI, P, Q, aJ, aK, R, S, aL, T, U, aM, V, W, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, bx, X, aV, aW, Y, aX, Z, aa, aY, ab int32
	var ac, aZ, ad, ae, a0, a1, y, by, bz, a2, bA, a3, bB, bC, bD, a4 int32
	var bE, bF, a5, bG, d, bH, bI, bJ, a6, bK, a7, af, z, bL, A, a8 int32
	var B, a9, ba, bM, bb, bN, bc, bd, C, ag, bO, bP, be, bQ, bR, D int32
	var bS, g, bT, bU, bV, bW, bf, bX, bY, bZ, b0, ah, b1, b2, bg, b3 int32
	var ai, b4, b5, b6, bh, b7, b8, bi, b9, n, ca, cb, h, E int32
	_, _ = bm, bK
	if l1&131 == 0 {
		goto p
	}
	aj = 3
	if l1&aj == aj {
		goto q
	}
	ak = 1
	if l1&ak != 0 {
		goto r
	}
	if l1&2 == 0 {
		E = ak
		goto d
	}
s:
	c = 0
	bt = m.G0
	w = bt - 16
	m.G0 = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == c {
		h = c
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bu == 0 {
		h = c
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = K - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bv&4 != 0 {
		goto t
	}
	if K == 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(bx+L<<2)))
	aV = 0
	aW = 16
	Y = int32(uint32(X) >> (uint(aW) % 32))
	if Y != 0 {
		goto v
	}
	aX = aV
w:
	if Y != 0 {
		goto x
	}
	Z = X
y:
	aa = int32(uint32(Z) >> 8)
	if aa != 0 {
		goto z
	}
	aY = 0
A:
	if aa != 0 {
		goto B
	}
	ab = Z
C:
	ac = int32(uint32(ab) >> 4)
	if ac != 0 {
		goto D
	}
	aZ = 0
E:
	if ac != 0 {
		goto F
	}
	ad = ab
G:
	ae = int32(uint32(ad) >> 2)
	if ae != 0 {
		goto H
	}
	a0 = 0
I:
	if ae != 0 {
		goto J
	}
	a1 = ad
K:
	y = L<<5 | base.B2i32(X != aV) | aX | aY | aZ | a0 + base.B2i32(1 < uint32(a1))
i:
	if 16385 <= y {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bB <= 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(a3)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	a4 = bD & 1
N:
	if a4 == 0 {
		goto O
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bH <= 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	a6 = bJ & 1
Q:
	if a6 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8803662)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn11755(m, 4, 178, be, be)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = c
b:
	m.G0 = w + 16
	E = base.B2i32(h != 0)
d:
	m.StepsLeft = b
	return E
p:
	m.StepsLeft = b
	return 1
q:
	m.StepsLeft = b - 1
	bj = Fn8733(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk == 0 {
		m.StepsLeft = b
		return base.B2i32(0 < bj)
	}
a:
	m.StepsLeft = b
	return 0
r:
	al = l1 & 2
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == i {
		l = i
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bl == 0 {
		l = i
		goto e
	}
	bm = 57121464
	if e == 0 {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != 0 {
		goto U
	}
	o = 1
V:
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	if F != bn {
		r = o
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, _consts[32]))
	if an < p {
		r = o
		goto f
	}
	if an <= p {
		goto W
	}
X:
	if F != 0 {
		goto Y
	}
	as = -1
Z:
	r = as
f:
	G = r
j:
	if G < 0 {
		l = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto aa
	}
	at = 0
ab:
	if at == 0 {
		goto ac
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto ad
	}
	s = 1
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != bq {
		v = s
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av < t {
		v = s
		goto g
	}
	if av <= t {
		goto af
	}
ag:
	if H != 0 {
		goto ah
	}
	aA = -1
ai:
	v = aA
g:
	I = v
k:
	l = int32(uint32(I) >> 31)
e:
	aB = 0
	aC = base.B2i32(al == i) & base.B2i32(l != aB)
	if al == aB {
		E = aC
		goto d
	}
	if l != 0 {
		goto s
	}
	E = aC
	goto d
T:
	if e != 0 {
		goto aj
	}
	am = 1
ak:
	G = am
	goto j
aj:
	am = -1
	goto ak
U:
	o = -1
	goto V
W:
	q = p<<2 - 4
	ao = p + 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ao - 1
	if ap <= 0 {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(bo+q)))
	bp = *(*int32)(unsafe.Add(a, _consts[33]))
	ar = *(*int32)(unsafe.Add(a, uint32(bp+q)))
	if uint32(ar) < uint32(aq) {
		r = o
		goto f
	}
	if uint32(ar) <= uint32(aq) {
		q = q - 4
		ao = ap
		goto al
	}
	goto X
am:
	G = 0
	goto j
Y:
	as = 1
	goto Z
aa:
	at = j
	goto ab
ac:
	if j != 0 {
		goto an
	}
	au = base.B2i32(k != 0)
ao:
	I = au
	goto k
an:
	au = -1
	goto ao
ad:
	s = -1
	goto ae
af:
	u = t<<2 - 4
	aw = t + 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = aw - 1
	if ax <= 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(br+u)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(bs+u)))
	if uint32(az) < uint32(ay) {
		v = s
		goto g
	}
	if uint32(az) <= uint32(ay) {
		u = u - 4
		aw = ax
		goto ap
	}
	goto ag
aq:
	I = 0
	goto k
ah:
	aA = 1
	goto ai
t:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aD {
		goto ar
	}
	aT = J
as:
	if K != 0 {
		goto at
	}
	aU = 0
au:
	y = aU
	goto i
ar:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	N = bw
	x = L
	aE = J
	aF = aD
	aG = J
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto aw
	}
	O = -1
ax:
	aH = 0
	aI = 16
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = int32(uint32(P) >> (uint(aI) % 32))
	if Q != 0 {
		goto ay
	}
	aJ = aH
az:
	aK = 0
	if Q != 0 {
		goto aA
	}
	R = P
aB:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto aC
	}
	aL = aK
aD:
	if S != 0 {
		goto aE
	}
	T = R
aF:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto aG
	}
	aM = 0
aH:
	if U != 0 {
		goto aI
	}
	V = T
aJ:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto aK
	}
	aN = 0
aL:
	if W != 0 {
		goto aM
	}
	aO = V
aN:
	if x != 0 {
		goto aO
	}
	aP = aJ | base.B2i32(P != aK) | aL | aM | aN + base.B2i32(1 < uint32(aO))
aP:
	aQ = (O^-1)&32 + aE + aP
	aR = 1
	aS = aF - aR
	if aS != 0 {
		N = N + 4
		x = x - aR
		aE = aQ
		aF = aS
		aG = O
		goto av
	}
	aT = aQ
	goto as
aw:
	O = aG
	goto ax
ay:
	aJ = aI
	goto az
aA:
	R = Q
	goto aB
aC:
	aL = 8
	goto aD
aE:
	T = S
	goto aF
aG:
	aM = 4
	goto aH
aI:
	V = U
	goto aJ
aK:
	aN = 2
	goto aL
aM:
	aO = W
	goto aN
aO:
	aP = aH
	goto aP
at:
	aU = aT
	goto au
u:
	y = 0
	goto i
v:
	aX = aW
	goto w
x:
	Z = Y
	goto y
z:
	aY = 8
	goto A
B:
	ab = aa
	goto C
D:
	aZ = 4
	goto E
F:
	ad = ac
	goto G
H:
	a0 = 2
	goto I
J:
	a1 = ae
	goto K
L:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8803662)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11755(m, 4, 105, a2, a2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = c
	goto b
M:
	a4 = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8803662)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a5 = 0
	m.StepsLeft = b - 1
	Fn11755(m, 4, 174, a5, a5)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = c
	goto b
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	D = Fn6442(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn6267(m, 1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if base.B2i32(D == 0)|base.B2i32(g == 0) != 0 {
		n = c
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	bV = Fn6497(m, g, bU, 57164564, D)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto aR
	}
l:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8803662)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bg = 0
	m.StepsLeft = b - 1
	Fn11755(m, 4, 174, bg, bg)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	n = c
c:
	m.StepsLeft = b - 1
	Fn6513(m, g)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6446(m, D)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	h = n
	goto b
P:
	a6 = 0
	goto Q
R:
	bK = 57121464
	if d == 0 {
		goto aS
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != 0 {
		goto aT
	}
	z = 1
aU:
	bL = *(*int32)(unsafe.Add(a, _consts[31]))
	if af != bL {
		C = z
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a8 < A {
		C = z
		goto h
	}
	if a8 <= A {
		goto aV
	}
aW:
	if af != 0 {
		goto aX
	}
	bd = -1
aY:
	C = bd
h:
	ag = C
m:
	if 0 < ag {
		goto aQ
	}
	goto S
aS:
	if d != 0 {
		goto aZ
	}
	a7 = 1
a0:
	ag = a7
	goto m
aZ:
	a7 = -1
	goto a0
aT:
	z = -1
	goto aU
aV:
	B = A<<2 - 4
	a9 = A + 1
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = a9 - 1
	if ba <= 0 {
		goto a2
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(bM+B)))
	bN = *(*int32)(unsafe.Add(a, _consts[33]))
	bc = *(*int32)(unsafe.Add(a, uint32(bN+B)))
	if uint32(bc) < uint32(bb) {
		C = z
		goto h
	}
	if uint32(bc) <= uint32(bb) {
		B = B - 4
		a9 = ba
		goto a1
	}
	goto aW
a2:
	ag = 0
	goto m
aX:
	bd = 1
	goto aY
a3:
	ai = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	b5 = Fn7258(m, b4, 5, D, 0, ai, w+12)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 1 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bh == 2 {
		n = ai
		goto c
	}
	if 511 < y {
		goto n
	}
	if bh == 1 {
		n = ai
		goto c
	}
n:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8803662)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	Fn11755(m, 4, 174, bi, bi)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	n = 0
	goto c
aR:
	bf = 0
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bX != 1 {
		ah = bf
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 1 {
		ah = bf
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = base.B2i32(b0 == 0)
o:
	if ah != 0 {
		goto a3
	}
	goto l
	goto l
}
func Fn10726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aY, l, c, aZ, h, ab, ac, ad, ae, af, g, i, a0, a1, j int32
	var y, a2, z, A, ag, a3, ah, ai, aj, B, C, a4, D, ak, E, F int32
	var al, a5, G, d, a6, a7, a8, f, H, a9, ba, I, J, am, bb, an int32
	var ao, ap, K, L, bc, N, aq, o, e, bd, be, bf, ar, p, as, bg int32
	var bh, bi, bj, at, O, bk, au, P, av, bl, bm, bn, aw, q, ax, bo int32
	var bp, bq, br, ay, Q, bs, az, R, aA, bt, bu, bv, aB, r, aC, bw int32
	var bx, by, bz, aD, S, bA, aE, T, aF, bB, bC, bD, aG, s, aH, bE int32
	var bF, bG, bH, aI, U, bI, aJ, V, aK, bJ, bK, bL, aL, t, aM, bM int32
	var bN, bO, bP, aN, W, bQ, aO, X, aP, bR, bS, bT, aQ, u, aR, bU int32
	var bV, bW, bX, aS, Y, bY, aT, Z, aU, aV, bZ, b0, b1, b2, k, aW int32
	var n, aX, b3, aa int32
	var v, w int64
	_, _ = a0, a7
	x = 0
	aY = m.G0
	l = aY - 16
	m.G0 = l
	m.StepsLeft = b - 1
	c = Fn11758(m, 56, 9076928, x)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if c == 0 {
		aa = x
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 + 240
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 192
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1 + 144
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	if l3 != 0 {
		goto o
	}
p:
	aa = c
e:
	m.G0 = l + 16
	m.StepsLeft = b
	return aa
a:
	m.StepsLeft = b
	return 0
o:
	ab = c + 40
	ac = c + 32
	ad = c + 24
	ae = c + 16
	af = c + 8
	g = l3
	i = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8980927
	a1 = m.G0
	j = a1 - 32
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	y = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if y == 0 {
		goto r
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if a2 != 0 {
		goto s
	}
	F = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = F + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
	if a5 == y {
		F = al
		goto t
	}
	G = al - 1
f:
	d = G + g
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 != 0 {
		goto u
	}
	if i != 0 {
		aX = i
		goto g
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, aV)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8551810)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 245, 8782831, l)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = aV
	goto e
v:
	m.StepsLeft = b - 1
	Fn24533(m, c, 6, 8, 5897)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+aX<<3))) = 0
	goto p
g:
	goto v
c:
	if n < 6 {
		g = d + e
		i = n
		goto q
	}
	aX = n
	goto g
b:
	aW = i + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aW
	n = aW
	goto c
r:
	G = 0
	goto f
s:
	z = 8980928
	A = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = j + int32(uint32(A)>>3)&28
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = int32(int64(a3) | int64(ah<<(uint(A)%32)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai != 0 {
		z = z + ah
		A = ai
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 0 {
		E = g
		goto h
	}
	B = g
	C = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(C)>>3)&28)))
	if int32(uint32(a4)>>(uint(C)%32))&1 == 0 {
		E = B
		goto h
	}
	D = B + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak != 0 {
		B = D
		C = ak
		goto x
	}
	E = D
h:
	G = E - g
	goto f
u:
	a7 = 8980927
	a8 = m.G0
	f = a8 - 32
	m.G0 = f
	H = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if H != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	ba = Fn24545(m, d, base.I32_extend8_s(H))
	a = m.M
	b = m.StepsLeft
	o = ba
d:
	m.G0 = f + 32
	e = o - d
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd <= 0 {
		goto A
	}
B:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl <= 0 {
		goto C
	}
D:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bt <= 0 {
		goto E
	}
F:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bB <= 0 {
		goto G
	}
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bJ <= 0 {
		goto I
	}
J:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 < bR {
		n = i
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aQ = 0
	if e == aQ {
		goto K
	}
	u = aQ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = bT + u
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	m.StepsLeft = b - 1
	bV = Fn6296(m, bU)
	a = m.M
	b = m.StepsLeft
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d+u))))
	m.StepsLeft = b - 1
	bX = Fn6296(m, bW)
	a = m.M
	b = m.StepsLeft
	aS = bV - bX
	if aS != 0 {
		Z = aS
		goto i
	}
	Y = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bY == Y {
		Z = Y
		goto i
	}
	aT = u + 1
	if uint32(aT) < uint32(e) {
		u = aT
		goto L
	}
	Z = Y
i:
	aU = Z
M:
	if aU == 0 {
		k = ab
		goto b
	}
	n = i
	goto c
N:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	I = 8980928
	J = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = f + int32(uint32(J)>>3)&28
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(bb) | int64(an<<(uint(J)%32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ao != 0 {
		I = I + an
		J = ao
		goto O
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 0 {
		o = d
		goto d
	}
	K = d
	L = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(L)>>3)&28)))
	if int32(uint32(bc)>>(uint(L)%32))&1 != 0 {
		o = K
		goto d
	}
	N = K + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != 0 {
		K = N
		L = aq
		goto P
	}
	o = N
	goto d
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if a9 != 0 {
		goto N
	}
	goto z
A:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ar = 0
	if e == ar {
		goto Q
	}
	p = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = bf + p
	bg = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	bh = Fn6296(m, bg)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*int8)(unsafe.Add(a, uint32(d+p))))
	m.StepsLeft = b - 1
	bj = Fn6296(m, bi)
	a = m.M
	b = m.StepsLeft
	at = bh - bj
	if at != 0 {
		P = at
		goto j
	}
	O = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bk == O {
		P = O
		goto j
	}
	au = p + 1
	if uint32(au) < uint32(e) {
		p = au
		goto R
	}
	P = O
j:
	av = P
S:
	if av == 0 {
		k = c
		goto b
	}
	goto B
Q:
	av = 0
	goto S
C:
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aw = 0
	if e == aw {
		goto T
	}
	q = aw
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = bn + q
	bo = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	bp = Fn6296(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = int32(*(*int8)(unsafe.Add(a, uint32(d+q))))
	m.StepsLeft = b - 1
	br = Fn6296(m, bq)
	a = m.M
	b = m.StepsLeft
	ay = bp - br
	if ay != 0 {
		R = ay
		goto k
	}
	Q = 0
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bs == Q {
		R = Q
		goto k
	}
	az = q + 1
	if uint32(az) < uint32(e) {
		q = az
		goto U
	}
	R = Q
k:
	aA = R
V:
	if aA == 0 {
		k = af
		goto b
	}
	goto D
T:
	aA = 0
	goto V
E:
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aB = 0
	if e == aB {
		goto W
	}
	r = aB
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bv + r
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	bx = Fn6296(m, bw)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*int8)(unsafe.Add(a, uint32(d+r))))
	m.StepsLeft = b - 1
	bz = Fn6296(m, by)
	a = m.M
	b = m.StepsLeft
	aD = bx - bz
	if aD != 0 {
		T = aD
		goto l
	}
	S = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bA == S {
		T = S
		goto l
	}
	aE = r + 1
	if uint32(aE) < uint32(e) {
		r = aE
		goto X
	}
	T = S
l:
	aF = T
Y:
	if aF == 0 {
		k = ae
		goto b
	}
	goto F
W:
	aF = 0
	goto Y
G:
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aG = 0
	if e == aG {
		goto Z
	}
	s = aG
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = bD + s
	bE = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	m.StepsLeft = b - 1
	bF = Fn6296(m, bE)
	a = m.M
	b = m.StepsLeft
	bG = int32(*(*int8)(unsafe.Add(a, uint32(d+s))))
	m.StepsLeft = b - 1
	bH = Fn6296(m, bG)
	a = m.M
	b = m.StepsLeft
	aI = bF - bH
	if aI != 0 {
		V = aI
		goto m
	}
	U = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bI == U {
		V = U
		goto m
	}
	aJ = s + 1
	if uint32(aJ) < uint32(e) {
		s = aJ
		goto aa
	}
	V = U
m:
	aK = V
ab:
	if aK == 0 {
		k = ad
		goto b
	}
	goto H
Z:
	aK = 0
	goto ab
I:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aL = 0
	if e == aL {
		goto ac
	}
	t = aL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bL + t
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	m.StepsLeft = b - 1
	bN = Fn6296(m, bM)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d+t))))
	m.StepsLeft = b - 1
	bP = Fn6296(m, bO)
	a = m.M
	b = m.StepsLeft
	aN = bN - bP
	if aN != 0 {
		X = aN
		goto n
	}
	W = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bQ == W {
		X = W
		goto n
	}
	aO = t + 1
	if uint32(aO) < uint32(e) {
		t = aO
		goto ad
	}
	X = W
n:
	aP = X
ae:
	if aP == 0 {
		k = ac
		goto b
	}
	goto J
ac:
	aP = 0
	goto ae
K:
	aU = 0
	goto M
}
func Fn11306(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var Z, ac, aA, aB, cJ, cK, cL, aC, aD, aE, aF, cM, b, aG, k, aH int32
	var at, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, n, f, q, ad, d, g, ae int32
	var r, af, s, ag, t, dH, dI, dJ, dK, dL, dM, dN, dO, ah, ai, aj int32
	var ak, aI, aa, aJ, au, aK, dP, aL, dQ, aM, dR, dS, av, aN, dT, dU int32
	var dV, dW, aO, aP, aw, aQ, aR, p, u, v, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, dX, c, a1, l, a2, ax, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, o, h, w, al, e, i, am, x, an, y, ao, z, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, ap, aq, ar, as, a3, ab, a4, ay, a5, e0, a6 int32
	var e1, a7, e2, e3, az, a8, e4, e5, e6, e7, a9, ba, e8 int32
	var bb, bc, bd, be, bf, bg, bh, bi, e9, bj, bk, bl, bm, bn, bo, bp int64
	var bq, fa, br, fb, bs, fc, bt, fd, bu, fe, bv, ff, bw, fg, bx, fh int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, I, J, K, L, N, O, P int64
	var Q, A, fi, B, fj, C, fk, D, fl, fm, fn, fo, fp, bH, fq, fr int64
	var fs, ft, fu, fv, fw, fx, bI, fy, fz, fA, fB, fC, fD, fE, fF, bJ int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, bK, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, bL, fW, fX, fY, fZ, f0, f1, f2, f3, bM, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, bN, gc, gd, ge, gf, gg, gh, gi, gj, bO, gk, gl, gm int64
	var gn, gp, gq, gr, gs, bP, gt, gu, gv, gw, gx, gy, gz, gA, bQ, gB int64
	var gC, gD, gE, gF, gG, gH, gI, bR, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var bS, gR, gS, gT, gU, gV, gW, gX, gY, bT, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, bU, g7, g8, g9, ha, hb, hc, hd, he, hf, bV, hg, hh, hi int64
	var hj, hk, hl, hm, hn, bW, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, bX, bY, bZ, b0, b1, b2, b3, b4, hE, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, hF, cd, hG, ce, hH, cf, hI, cg, hJ int64
	var ch, hK, ci, hL, cj, hM, ck, cl, cm, cn, co, cp, cq, cr, cs, R int64
	var S, T, U, V, W, X, Y, E, hN, F, hO, G, hP, H, hQ, hR int64
	var hS, hT, hU, ct, hV, hW, hX, hY, hZ, h0, h1, h2, cu, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, cv, ib, ic, id, ie, ig, ih, ii, ij, cw, ik int64
	var il, im, in, io, ip, iq, ir, cx, is, it, iu, iv, iw, ix, iy, iz int64
	var cy, iA, iB, iC, iD, iE, iF, iG, iH, cz, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, cA, iQ, iR, iS, iT, iU, iV, iW, iX, cB, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, cC, i6, i7, i8, i9, ja, jb, jc, jd, cD, je, jf int64
	var jg, jh, ji, jj, jk, jl, cE, jm, jn, jo, jp, jq, jr, js, jt, cF int64
	var ju, jv, jw, jx, jy, jz, jA, jB, cG, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, cH, jL, jM, jN, jO, jP, jQ, jR, jS, cI, jT, jU, jV, jW int64
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ac = int32(uint32(Z) >> 3)
	aA = Z & 7
	if aA != 0 {
		goto c
	}
	cL = 128
	*(*uint8)(unsafe.Add(a, uint32(l1+ac)+64)) = uint8(cL)
d:
	aC = ac + 1
	if 256 <= uint32(Z) {
		goto e
	}
	if 247 < uint32(Z) {
		goto a
	}
	aw = aC
f:
	aQ = 32 - aw
	if aQ == 0 {
		goto a
	}
	base.MemoryFill(m, l1+aw - -64, int32(0), aQ)
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	p = 16711935
	u = 8
	v = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = base.I32_rotr(aR&p, u) | base.I32_rotr(aR, v)&p
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = base.I32_rotr(aS&p, u) | base.I32_rotr(aS, v)&p
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = base.I32_rotr(aT&p, u) | base.I32_rotr(aT, v)&p
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = base.I32_rotr(aU&p, u) | base.I32_rotr(aU, v)&p
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = base.I32_rotr(aV&p, u) | base.I32_rotr(aV, v)&p
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = base.I32_rotr(aW&p, u) | base.I32_rotr(aW, v)&p
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = base.I32_rotr(aX&p, u) | base.I32_rotr(aX, v)&p
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = base.I32_rotr(aY&p, u) | base.I32_rotr(aY, v)&p
	aZ = -64
	a0 = l1 - aZ
	dX = m.G0
	c = dX + aZ
	a1 = a0 & 7
	l = a0
	a2 = 1
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if a1 != 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	hF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cc ^ hF
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd ^ hG
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	hH = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ce ^ hH
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	hI = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cf ^ hI
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	hJ = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cg ^ hJ
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	hK = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch ^ hK
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hL = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ci ^ hL
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	hM = *(*int64)(unsafe.Add(a, uint32(l)+56))
	ck = cc
	cl = cd
	cm = ce
	cn = cf
	co = cg
	cp = ch
	cq = ci
	cr = cj
	cs = cj ^ hM
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cs
	ax = 16384
	R = ck
	S = cl
	T = cm
	U = cn
	V = co
	W = cp
	X = cq
	Y = cr
j:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = 29
	o = 2040
	h = 3
	hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	F = 37
	hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	G = 45
	hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	H = 53
	w = 56
	hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	al = base.I32_wrap_i64(U)
	e = 6
	i = 16320
	hR = *(*int64)(unsafe.Add(a, uint32(al<<(uint(e)%32)&i)+uint32(_consts[39])))
	am = base.I32_wrap_i64(T)
	x = 2
	hS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(x)%32))&i)+uint32(_consts[40])))
	an = base.I32_wrap_i64(S)
	y = 10
	hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(y)%32))&i)+uint32(_consts[41])))
	ao = base.I32_wrap_i64(R)
	z = 18
	hU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(z)%32))&i)+uint32(_consts[42])))
	ct = hN ^ (hO ^ (hP ^ (hQ ^ (hR ^ (hS ^ (hT ^ hU))))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	hV = *(*int64)(unsafe.Add(a, uint32(eS<<(uint(e)%32))+uint32(_consts[36])))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	hW = *(*int64)(unsafe.Add(a, uint32(eT<<(uint(e)%32))+uint32(_consts[37])))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	hX = *(*int64)(unsafe.Add(a, uint32(eU<<(uint(e)%32))+uint32(_consts[38])))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	hY = *(*int64)(unsafe.Add(a, uint32(eV<<(uint(e)%32))+uint32(_consts[43])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	hZ = *(*int64)(unsafe.Add(a, uint32(eW<<(uint(e)%32))+uint32(_consts[39])))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h0 = *(*int64)(unsafe.Add(a, uint32(eX<<(uint(e)%32))+uint32(_consts[40])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h1 = *(*int64)(unsafe.Add(a, uint32(eY<<(uint(e)%32))+uint32(_consts[42])))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	h2 = *(*int64)(unsafe.Add(a, uint32(eZ<<(uint(e)%32))+uint32(_consts[41])))
	cu = ct ^ (hV ^ (hW ^ (hX ^ (hY ^ (hZ ^ (h0 ^ (h1 ^ h2)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cu
	ap = base.I32_wrap_i64(Y)
	h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(z)%32))&i)+uint32(_consts[42])))
	h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	h8 = *(*int64)(unsafe.Add(a, uint32(am<<(uint(e)%32)&i)+uint32(_consts[39])))
	h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(x)%32))&i)+uint32(_consts[40])))
	ia = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(y)%32))&i)+uint32(_consts[41])))
	cv = h3 ^ (h4 ^ (h5 ^ (h6 ^ (h7 ^ (h8 ^ (h9 ^ ia))))))
	ib = *(*int64)(unsafe.Add(a, uint32(eK<<(uint(e)%32))+uint32(_consts[42])))
	ic = *(*int64)(unsafe.Add(a, uint32(eL<<(uint(e)%32))+uint32(_consts[36])))
	id = *(*int64)(unsafe.Add(a, uint32(eM<<(uint(e)%32))+uint32(_consts[37])))
	ie = *(*int64)(unsafe.Add(a, uint32(eN<<(uint(e)%32))+uint32(_consts[38])))
	ig = *(*int64)(unsafe.Add(a, uint32(eO<<(uint(e)%32))+uint32(_consts[43])))
	ih = *(*int64)(unsafe.Add(a, uint32(eP<<(uint(e)%32))+uint32(_consts[39])))
	ii = *(*int64)(unsafe.Add(a, uint32(eQ<<(uint(e)%32))+uint32(_consts[41])))
	ij = *(*int64)(unsafe.Add(a, uint32(eR<<(uint(e)%32))+uint32(_consts[40])))
	cw = cv ^ (ib ^ (ic ^ (id ^ (ie ^ (ig ^ (ih ^ (ii ^ ij)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cw
	ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(y)%32))&i)+uint32(_consts[41])))
	aq = base.I32_wrap_i64(X)
	il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(z)%32))&i)+uint32(_consts[42])))
	im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	iq = *(*int64)(unsafe.Add(a, uint32(an<<(uint(e)%32)&i)+uint32(_consts[39])))
	ir = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32))&i)+uint32(_consts[40])))
	cx = ik ^ (il ^ (im ^ (in ^ (io ^ (ip ^ (iq ^ ir))))))
	is = *(*int64)(unsafe.Add(a, uint32(eC<<(uint(e)%32))+uint32(_consts[41])))
	it = *(*int64)(unsafe.Add(a, uint32(eD<<(uint(e)%32))+uint32(_consts[42])))
	iu = *(*int64)(unsafe.Add(a, uint32(eE<<(uint(e)%32))+uint32(_consts[36])))
	iv = *(*int64)(unsafe.Add(a, uint32(eF<<(uint(e)%32))+uint32(_consts[37])))
	iw = *(*int64)(unsafe.Add(a, uint32(eG<<(uint(e)%32))+uint32(_consts[38])))
	ix = *(*int64)(unsafe.Add(a, uint32(eH<<(uint(e)%32))+uint32(_consts[43])))
	iy = *(*int64)(unsafe.Add(a, uint32(eI<<(uint(e)%32))+uint32(_consts[40])))
	iz = *(*int64)(unsafe.Add(a, uint32(eJ<<(uint(e)%32))+uint32(_consts[39])))
	cy = cx ^ (is ^ (it ^ (iu ^ (iv ^ (iw ^ (ix ^ (iy ^ iz)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	iA = *(*int64)(unsafe.Add(a, uint32(ap<<(uint(e)%32)&i)+uint32(_consts[39])))
	iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32))&i)+uint32(_consts[40])))
	ar = base.I32_wrap_i64(W)
	iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(y)%32))&i)+uint32(_consts[41])))
	as = base.I32_wrap_i64(V)
	iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(z)%32))&i)+uint32(_consts[42])))
	iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	iG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	iH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	cz = iA ^ (iB ^ (iC ^ (iD ^ (iE ^ (iF ^ (iG ^ iH))))))
	iI = *(*int64)(unsafe.Add(a, uint32(eu<<(uint(e)%32))+uint32(_consts[39])))
	iJ = *(*int64)(unsafe.Add(a, uint32(ev<<(uint(e)%32))+uint32(_consts[40])))
	iK = *(*int64)(unsafe.Add(a, uint32(ew<<(uint(e)%32))+uint32(_consts[41])))
	iL = *(*int64)(unsafe.Add(a, uint32(ex<<(uint(e)%32))+uint32(_consts[42])))
	iM = *(*int64)(unsafe.Add(a, uint32(ey<<(uint(e)%32))+uint32(_consts[36])))
	iN = *(*int64)(unsafe.Add(a, uint32(ez<<(uint(e)%32))+uint32(_consts[37])))
	iO = *(*int64)(unsafe.Add(a, uint32(eA<<(uint(e)%32))+uint32(_consts[43])))
	iP = *(*int64)(unsafe.Add(a, uint32(eB<<(uint(e)%32))+uint32(_consts[38])))
	cA = cz ^ (iI ^ (iJ ^ (iK ^ (iL ^ (iM ^ (iN ^ (iO ^ iP)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cA
	iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	iR = *(*int64)(unsafe.Add(a, uint32(aq<<(uint(e)%32)&i)+uint32(_consts[39])))
	iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32))&i)+uint32(_consts[40])))
	iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(y)%32))&i)+uint32(_consts[41])))
	iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(z)%32))&i)+uint32(_consts[42])))
	iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	iW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	iX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	cB = iQ ^ (iR ^ (iS ^ (iT ^ (iU ^ (iV ^ (iW ^ iX))))))
	iY = *(*int64)(unsafe.Add(a, uint32(em<<(uint(e)%32))+uint32(_consts[43])))
	iZ = *(*int64)(unsafe.Add(a, uint32(en<<(uint(e)%32))+uint32(_consts[39])))
	i0 = *(*int64)(unsafe.Add(a, uint32(eo<<(uint(e)%32))+uint32(_consts[40])))
	i1 = *(*int64)(unsafe.Add(a, uint32(ep<<(uint(e)%32))+uint32(_consts[41])))
	i2 = *(*int64)(unsafe.Add(a, uint32(eq<<(uint(e)%32))+uint32(_consts[42])))
	i3 = *(*int64)(unsafe.Add(a, uint32(er<<(uint(e)%32))+uint32(_consts[36])))
	i4 = *(*int64)(unsafe.Add(a, uint32(es<<(uint(e)%32))+uint32(_consts[38])))
	i5 = *(*int64)(unsafe.Add(a, uint32(et<<(uint(e)%32))+uint32(_consts[37])))
	cC = cB ^ (iY ^ (iZ ^ (i0 ^ (i1 ^ (i2 ^ (i3 ^ (i4 ^ i5)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cC
	i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	i8 = *(*int64)(unsafe.Add(a, uint32(ar<<(uint(e)%32)&i)+uint32(_consts[39])))
	i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(x)%32))&i)+uint32(_consts[40])))
	ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(y)%32))&i)+uint32(_consts[41])))
	jb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(z)%32))&i)+uint32(_consts[42])))
	jc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	jd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	cD = i6 ^ (i7 ^ (i8 ^ (i9 ^ (ja ^ (jb ^ (jc ^ jd))))))
	je = *(*int64)(unsafe.Add(a, uint32(ee<<(uint(e)%32))+uint32(_consts[38])))
	jf = *(*int64)(unsafe.Add(a, uint32(ef<<(uint(e)%32))+uint32(_consts[43])))
	jg = *(*int64)(unsafe.Add(a, uint32(eg<<(uint(e)%32))+uint32(_consts[39])))
	jh = *(*int64)(unsafe.Add(a, uint32(eh<<(uint(e)%32))+uint32(_consts[40])))
	ji = *(*int64)(unsafe.Add(a, uint32(ei<<(uint(e)%32))+uint32(_consts[41])))
	jj = *(*int64)(unsafe.Add(a, uint32(ej<<(uint(e)%32))+uint32(_consts[42])))
	jk = *(*int64)(unsafe.Add(a, uint32(ek<<(uint(e)%32))+uint32(_consts[37])))
	jl = *(*int64)(unsafe.Add(a, uint32(el<<(uint(e)%32))+uint32(_consts[36])))
	cE = cD ^ (je ^ (jf ^ (jg ^ (jh ^ (ji ^ (jj ^ (jk ^ jl)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
	jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	jn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(X)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	jo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	jp = *(*int64)(unsafe.Add(a, uint32(as<<(uint(e)%32)&i)+uint32(_consts[39])))
	jq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(x)%32))&i)+uint32(_consts[40])))
	jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(y)%32))&i)+uint32(_consts[41])))
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(z)%32))&i)+uint32(_consts[42])))
	jt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(R)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	cF = jm ^ (jn ^ (jo ^ (jp ^ (jq ^ (jr ^ (js ^ jt))))))
	ju = *(*int64)(unsafe.Add(a, uint32(d6<<(uint(e)%32))+uint32(_consts[37])))
	jv = *(*int64)(unsafe.Add(a, uint32(d7<<(uint(e)%32))+uint32(_consts[38])))
	jw = *(*int64)(unsafe.Add(a, uint32(d8<<(uint(e)%32))+uint32(_consts[43])))
	jx = *(*int64)(unsafe.Add(a, uint32(d9<<(uint(e)%32))+uint32(_consts[39])))
	jy = *(*int64)(unsafe.Add(a, uint32(ea<<(uint(e)%32))+uint32(_consts[40])))
	jz = *(*int64)(unsafe.Add(a, uint32(eb<<(uint(e)%32))+uint32(_consts[41])))
	jA = *(*int64)(unsafe.Add(a, uint32(ec<<(uint(e)%32))+uint32(_consts[36])))
	jB = *(*int64)(unsafe.Add(a, uint32(ed<<(uint(e)%32))+uint32(_consts[42])))
	cG = cF ^ (ju ^ (jv ^ (jw ^ (jx ^ (jy ^ (jz ^ (jA ^ jB)))))))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cG
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32))&i)+uint32(_consts[40])))
	jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(y)%32))&i)+uint32(_consts[41])))
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(z)%32))&i)+uint32(_consts[42])))
	jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(V)>>(uint(E)%64)))&o<<(uint(h)%32))+uint32(_consts[36])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(U)>>(uint(F)%64)))&o<<(uint(h)%32))+uint32(_consts[37])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(T)>>(uint(G)%64)))&o<<(uint(h)%32))+uint32(_consts[38])))
	jI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(S)>>(uint(H)%64)))<<(uint(h)%32)|w)+uint32(_consts[39])))
	jJ = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	jK = *(*int64)(unsafe.Add(a, uint32(ao<<(uint(e)%32)&i)+uint32(_consts[39])))
	cH = jC ^ (jD ^ (jE ^ (jF ^ (jG ^ (jH ^ (jI ^ (jJ ^ jK)))))))
	jL = *(*int64)(unsafe.Add(a, uint32(dY<<(uint(e)%32))+uint32(_consts[40])))
	jM = *(*int64)(unsafe.Add(a, uint32(dZ<<(uint(e)%32))+uint32(_consts[41])))
	jN = *(*int64)(unsafe.Add(a, uint32(d0<<(uint(e)%32))+uint32(_consts[42])))
	jO = *(*int64)(unsafe.Add(a, uint32(d1<<(uint(e)%32))+uint32(_consts[36])))
	jP = *(*int64)(unsafe.Add(a, uint32(d2<<(uint(e)%32))+uint32(_consts[37])))
	jQ = *(*int64)(unsafe.Add(a, uint32(d3<<(uint(e)%32))+uint32(_consts[38])))
	jR = *(*int64)(unsafe.Add(a, uint32(d4<<(uint(e)%32))+uint32(_consts[39])))
	jS = *(*int64)(unsafe.Add(a, uint32(d5<<(uint(e)%32))+uint32(_consts[43])))
	cI = cH ^ (jL ^ (jM ^ (jN ^ (jO ^ (jP ^ (jQ ^ (jR ^ jS)))))))
	*(*int64)(unsafe.Add(a, uint32(c))) = cI
	a3 = ax + 8
	if a3 != 16464 {
		ax = a3
		R = cH
		S = cx
		T = cv
		U = ct
		V = cF
		W = cD
		X = cB
		Y = cz
		goto j
	}
	if a1 != 0 {
		goto k
	}
	jT = *(*int64)(unsafe.Add(a, uint32(l)))
	jU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = jT ^ jU ^ cI
	jV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = jV ^ jW ^ cy
	jX = *(*int64)(unsafe.Add(a, uint32(l)+16))
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = jX ^ jY ^ cw
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+24))
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = jZ ^ j0 ^ cu
	j1 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = j1 ^ j2 ^ cG
	j3 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = j3 ^ j4 ^ cE
	j5 = *(*int64)(unsafe.Add(a, uint32(l)+48))
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = j5 ^ j6 ^ cC
	j7 = *(*int64)(unsafe.Add(a, uint32(l)+56))
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = j7 ^ j8 ^ cA
l:
	ba = a2 - 1
	if ba != 0 {
		l = l - -64
		a2 = ba
		goto g
	}
	if l0 == 0 {
		goto m
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kg
	m.StepsLeft = j - 1
	Fn6422(m, l1, 168)
	a = m.M
	j = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto n
	}
	m.StepsLeft = j
	return 1
c:
	aB = l1 + ac
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+64)))
	cK = cJ | int32(base.Ui32(int32(128))>>(uint(aA)%32))
	*(*uint8)(unsafe.Add(a, uint32(aB)+64)) = uint8(cK)
	goto d
e:
	if 503 < uint32(Z) {
		goto b
	}
	aD = 63 - ac
	if aD == 0 {
		goto b
	}
	base.MemoryFill(m, l1+aC - -64, int32(0), aD)
b:
	aE = -64
	aF = l1 - aE
	cM = m.G0
	b = cM + aE
	aG = aF & 7
	k = aF
	aH = 1
o:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if aG != 0 {
		goto p
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	fa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq ^ fa
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br ^ fb
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs ^ fc
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	fd = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt ^ fd
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	fe = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu ^ fe
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv ^ ff
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	fg = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw ^ fg
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	fh = *(*int64)(unsafe.Add(a, uint32(k)+56))
	by = bq
	bz = br
	bA = bs
	bB = bt
	bC = bu
	bD = bv
	bE = bw
	bF = bx
	bG = bx ^ fh
q:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	at = 16384
	I = by
	J = bz
	K = bA
	L = bB
	N = bC
	O = bD
	P = bE
	Q = bF
r:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	A = 29
	n = 2040
	f = 3
	fi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	B = 37
	fj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	C = 45
	fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	D = 53
	q = 56
	fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	ad = base.I32_wrap_i64(L)
	d = 6
	g = 16320
	fm = *(*int64)(unsafe.Add(a, uint32(ad<<(uint(d)%32)&g)+uint32(_consts[39])))
	ae = base.I32_wrap_i64(K)
	r = 2
	fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(r)%32))&g)+uint32(_consts[40])))
	af = base.I32_wrap_i64(J)
	s = 10
	fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(s)%32))&g)+uint32(_consts[41])))
	ag = base.I32_wrap_i64(I)
	t = 18
	fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(t)%32))&g)+uint32(_consts[42])))
	bH = fi ^ (fj ^ (fk ^ (fl ^ (fm ^ (fn ^ (fo ^ fp))))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	fq = *(*int64)(unsafe.Add(a, uint32(dH<<(uint(d)%32))+uint32(_consts[36])))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	fr = *(*int64)(unsafe.Add(a, uint32(dI<<(uint(d)%32))+uint32(_consts[37])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	fs = *(*int64)(unsafe.Add(a, uint32(dJ<<(uint(d)%32))+uint32(_consts[38])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	ft = *(*int64)(unsafe.Add(a, uint32(dK<<(uint(d)%32))+uint32(_consts[43])))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	fu = *(*int64)(unsafe.Add(a, uint32(dL<<(uint(d)%32))+uint32(_consts[39])))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	fv = *(*int64)(unsafe.Add(a, uint32(dM<<(uint(d)%32))+uint32(_consts[40])))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	fw = *(*int64)(unsafe.Add(a, uint32(dN<<(uint(d)%32))+uint32(_consts[42])))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	fx = *(*int64)(unsafe.Add(a, uint32(dO<<(uint(d)%32))+uint32(_consts[41])))
	bI = bH ^ (fq ^ (fr ^ (fs ^ (ft ^ (fu ^ (fv ^ (fw ^ fx)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	ah = base.I32_wrap_i64(Q)
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(t)%32))&g)+uint32(_consts[42])))
	fz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	fD = *(*int64)(unsafe.Add(a, uint32(ae<<(uint(d)%32)&g)+uint32(_consts[39])))
	fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(r)%32))&g)+uint32(_consts[40])))
	fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(s)%32))&g)+uint32(_consts[41])))
	bJ = fy ^ (fz ^ (fA ^ (fB ^ (fC ^ (fD ^ (fE ^ fF))))))
	fG = *(*int64)(unsafe.Add(a, uint32(dz<<(uint(d)%32))+uint32(_consts[42])))
	fH = *(*int64)(unsafe.Add(a, uint32(dA<<(uint(d)%32))+uint32(_consts[36])))
	fI = *(*int64)(unsafe.Add(a, uint32(dB<<(uint(d)%32))+uint32(_consts[37])))
	fJ = *(*int64)(unsafe.Add(a, uint32(dC<<(uint(d)%32))+uint32(_consts[38])))
	fK = *(*int64)(unsafe.Add(a, uint32(dD<<(uint(d)%32))+uint32(_consts[43])))
	fL = *(*int64)(unsafe.Add(a, uint32(dE<<(uint(d)%32))+uint32(_consts[39])))
	fM = *(*int64)(unsafe.Add(a, uint32(dF<<(uint(d)%32))+uint32(_consts[41])))
	fN = *(*int64)(unsafe.Add(a, uint32(dG<<(uint(d)%32))+uint32(_consts[40])))
	bK = bJ ^ (fG ^ (fH ^ (fI ^ (fJ ^ (fK ^ (fL ^ (fM ^ fN)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&g)+uint32(_consts[41])))
	ai = base.I32_wrap_i64(P)
	fP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(t)%32))&g)+uint32(_consts[42])))
	fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	fU = *(*int64)(unsafe.Add(a, uint32(af<<(uint(d)%32)&g)+uint32(_consts[39])))
	fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(r)%32))&g)+uint32(_consts[40])))
	bL = fO ^ (fP ^ (fQ ^ (fR ^ (fS ^ (fT ^ (fU ^ fV))))))
	fW = *(*int64)(unsafe.Add(a, uint32(dr<<(uint(d)%32))+uint32(_consts[41])))
	fX = *(*int64)(unsafe.Add(a, uint32(ds<<(uint(d)%32))+uint32(_consts[42])))
	fY = *(*int64)(unsafe.Add(a, uint32(dt<<(uint(d)%32))+uint32(_consts[36])))
	fZ = *(*int64)(unsafe.Add(a, uint32(du<<(uint(d)%32))+uint32(_consts[37])))
	f0 = *(*int64)(unsafe.Add(a, uint32(dv<<(uint(d)%32))+uint32(_consts[38])))
	f1 = *(*int64)(unsafe.Add(a, uint32(dw<<(uint(d)%32))+uint32(_consts[43])))
	f2 = *(*int64)(unsafe.Add(a, uint32(dx<<(uint(d)%32))+uint32(_consts[40])))
	f3 = *(*int64)(unsafe.Add(a, uint32(dy<<(uint(d)%32))+uint32(_consts[39])))
	bM = bL ^ (fW ^ (fX ^ (fY ^ (fZ ^ (f0 ^ (f1 ^ (f2 ^ f3)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	f4 = *(*int64)(unsafe.Add(a, uint32(ah<<(uint(d)%32)&g)+uint32(_consts[39])))
	f5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(r)%32))&g)+uint32(_consts[40])))
	aj = base.I32_wrap_i64(O)
	f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&g)+uint32(_consts[41])))
	ak = base.I32_wrap_i64(N)
	f7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(t)%32))&g)+uint32(_consts[42])))
	f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	bN = f4 ^ (f5 ^ (f6 ^ (f7 ^ (f8 ^ (f9 ^ (ga ^ gb))))))
	gc = *(*int64)(unsafe.Add(a, uint32(dj<<(uint(d)%32))+uint32(_consts[39])))
	gd = *(*int64)(unsafe.Add(a, uint32(dk<<(uint(d)%32))+uint32(_consts[40])))
	ge = *(*int64)(unsafe.Add(a, uint32(dl<<(uint(d)%32))+uint32(_consts[41])))
	gf = *(*int64)(unsafe.Add(a, uint32(dm<<(uint(d)%32))+uint32(_consts[42])))
	gg = *(*int64)(unsafe.Add(a, uint32(dn<<(uint(d)%32))+uint32(_consts[36])))
	gh = *(*int64)(unsafe.Add(a, uint32(do<<(uint(d)%32))+uint32(_consts[37])))
	gi = *(*int64)(unsafe.Add(a, uint32(dp<<(uint(d)%32))+uint32(_consts[43])))
	gj = *(*int64)(unsafe.Add(a, uint32(dq<<(uint(d)%32))+uint32(_consts[38])))
	bO = bN ^ (gc ^ (gd ^ (ge ^ (gf ^ (gg ^ (gh ^ (gi ^ gj)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	gk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	gl = *(*int64)(unsafe.Add(a, uint32(ai<<(uint(d)%32)&g)+uint32(_consts[39])))
	gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(r)%32))&g)+uint32(_consts[40])))
	gn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32))&g)+uint32(_consts[41])))
	gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(t)%32))&g)+uint32(_consts[42])))
	gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	bP = gk ^ (gl ^ (gm ^ (gn ^ (gp ^ (gq ^ (gr ^ gs))))))
	gt = *(*int64)(unsafe.Add(a, uint32(db<<(uint(d)%32))+uint32(_consts[43])))
	gu = *(*int64)(unsafe.Add(a, uint32(dc<<(uint(d)%32))+uint32(_consts[39])))
	gv = *(*int64)(unsafe.Add(a, uint32(dd<<(uint(d)%32))+uint32(_consts[40])))
	gw = *(*int64)(unsafe.Add(a, uint32(de<<(uint(d)%32))+uint32(_consts[41])))
	gx = *(*int64)(unsafe.Add(a, uint32(df<<(uint(d)%32))+uint32(_consts[42])))
	gy = *(*int64)(unsafe.Add(a, uint32(dg<<(uint(d)%32))+uint32(_consts[36])))
	gz = *(*int64)(unsafe.Add(a, uint32(dh<<(uint(d)%32))+uint32(_consts[38])))
	gA = *(*int64)(unsafe.Add(a, uint32(di<<(uint(d)%32))+uint32(_consts[37])))
	bQ = bP ^ (gt ^ (gu ^ (gv ^ (gw ^ (gx ^ (gy ^ (gz ^ gA)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	gB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	gC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	gD = *(*int64)(unsafe.Add(a, uint32(aj<<(uint(d)%32)&g)+uint32(_consts[39])))
	gE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(r)%32))&g)+uint32(_consts[40])))
	gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(s)%32))&g)+uint32(_consts[41])))
	gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(t)%32))&g)+uint32(_consts[42])))
	gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	bR = gB ^ (gC ^ (gD ^ (gE ^ (gF ^ (gG ^ (gH ^ gI))))))
	gJ = *(*int64)(unsafe.Add(a, uint32(c3<<(uint(d)%32))+uint32(_consts[38])))
	gK = *(*int64)(unsafe.Add(a, uint32(c4<<(uint(d)%32))+uint32(_consts[43])))
	gL = *(*int64)(unsafe.Add(a, uint32(c5<<(uint(d)%32))+uint32(_consts[39])))
	gM = *(*int64)(unsafe.Add(a, uint32(c6<<(uint(d)%32))+uint32(_consts[40])))
	gN = *(*int64)(unsafe.Add(a, uint32(c7<<(uint(d)%32))+uint32(_consts[41])))
	gO = *(*int64)(unsafe.Add(a, uint32(c8<<(uint(d)%32))+uint32(_consts[42])))
	gP = *(*int64)(unsafe.Add(a, uint32(c9<<(uint(d)%32))+uint32(_consts[37])))
	gQ = *(*int64)(unsafe.Add(a, uint32(da<<(uint(d)%32))+uint32(_consts[36])))
	bS = bR ^ (gJ ^ (gK ^ (gL ^ (gM ^ (gN ^ (gO ^ (gP ^ gQ)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	gR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Q)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	gS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(P)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(O)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	gU = *(*int64)(unsafe.Add(a, uint32(ak<<(uint(d)%32)&g)+uint32(_consts[39])))
	gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32))&g)+uint32(_consts[40])))
	gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(s)%32))&g)+uint32(_consts[41])))
	gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(t)%32))&g)+uint32(_consts[42])))
	gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(I)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	bT = gR ^ (gS ^ (gT ^ (gU ^ (gV ^ (gW ^ (gX ^ gY))))))
	gZ = *(*int64)(unsafe.Add(a, uint32(cV<<(uint(d)%32))+uint32(_consts[37])))
	g0 = *(*int64)(unsafe.Add(a, uint32(cW<<(uint(d)%32))+uint32(_consts[38])))
	g1 = *(*int64)(unsafe.Add(a, uint32(cX<<(uint(d)%32))+uint32(_consts[43])))
	g2 = *(*int64)(unsafe.Add(a, uint32(cY<<(uint(d)%32))+uint32(_consts[39])))
	g3 = *(*int64)(unsafe.Add(a, uint32(cZ<<(uint(d)%32))+uint32(_consts[40])))
	g4 = *(*int64)(unsafe.Add(a, uint32(c0<<(uint(d)%32))+uint32(_consts[41])))
	g5 = *(*int64)(unsafe.Add(a, uint32(c1<<(uint(d)%32))+uint32(_consts[36])))
	g6 = *(*int64)(unsafe.Add(a, uint32(c2<<(uint(d)%32))+uint32(_consts[42])))
	bU = bT ^ (gZ ^ (g0 ^ (g1 ^ (g2 ^ (g3 ^ (g4 ^ (g5 ^ g6)))))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(r)%32))&g)+uint32(_consts[40])))
	g8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&g)+uint32(_consts[41])))
	g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(t)%32))&g)+uint32(_consts[42])))
	ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(N)>>(uint(A)%64)))&n<<(uint(f)%32))+uint32(_consts[36])))
	hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(L)>>(uint(B)%64)))&n<<(uint(f)%32))+uint32(_consts[37])))
	hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(K)>>(uint(C)%64)))&n<<(uint(f)%32))+uint32(_consts[38])))
	hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>(uint(D)%64)))<<(uint(f)%32)|q)+uint32(_consts[39])))
	he = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	hf = *(*int64)(unsafe.Add(a, uint32(ag<<(uint(d)%32)&g)+uint32(_consts[39])))
	bV = g7 ^ (g8 ^ (g9 ^ (ha ^ (hb ^ (hc ^ (hd ^ (he ^ hf)))))))
	hg = *(*int64)(unsafe.Add(a, uint32(cN<<(uint(d)%32))+uint32(_consts[40])))
	hh = *(*int64)(unsafe.Add(a, uint32(cO<<(uint(d)%32))+uint32(_consts[41])))
	hi = *(*int64)(unsafe.Add(a, uint32(cP<<(uint(d)%32))+uint32(_consts[42])))
	hj = *(*int64)(unsafe.Add(a, uint32(cQ<<(uint(d)%32))+uint32(_consts[36])))
	hk = *(*int64)(unsafe.Add(a, uint32(cR<<(uint(d)%32))+uint32(_consts[37])))
	hl = *(*int64)(unsafe.Add(a, uint32(cS<<(uint(d)%32))+uint32(_consts[38])))
	hm = *(*int64)(unsafe.Add(a, uint32(cT<<(uint(d)%32))+uint32(_consts[39])))
	hn = *(*int64)(unsafe.Add(a, uint32(cU<<(uint(d)%32))+uint32(_consts[43])))
	bW = bV ^ (hg ^ (hh ^ (hi ^ (hj ^ (hk ^ (hl ^ (hm ^ hn)))))))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	aI = at + 8
	if aI != 16464 {
		at = aI
		I = bV
		J = bL
		K = bJ
		L = bH
		N = bT
		O = bR
		P = bP
		Q = bN
		goto r
	}
	if aG != 0 {
		goto s
	}
	ho = *(*int64)(unsafe.Add(a, uint32(k)))
	hp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ho ^ hp ^ bW
	hq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = hq ^ hr ^ bM
	hs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	ht = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = hs ^ ht ^ bK
	hu = *(*int64)(unsafe.Add(a, uint32(k)+24))
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = hu ^ hv ^ bI
	hw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	hx = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = hw ^ hx ^ bU
	hy = *(*int64)(unsafe.Add(a, uint32(k)+40))
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = hy ^ hz ^ bS
	hA = *(*int64)(unsafe.Add(a, uint32(k)+48))
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hA ^ hB ^ bQ
	hC = *(*int64)(unsafe.Add(a, uint32(k)+56))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = hC ^ hD ^ bO
t:
	aP = aH - 1
	if aP != 0 {
		k = k - -64
		aH = aP
		goto o
	}
	aw = 0
	goto f
p:
	bb = *(*int64)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi ^ e9
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj ^ bh
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk ^ bg
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl ^ bf
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm ^ be
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn ^ bd
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo ^ bc
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	by = bi
	bz = bj
	bA = bk
	bB = bl
	bC = bm
	bD = bn
	bE = bo
	bF = bp
	bG = bp ^ bb
	goto q
s:
	aa = -64
u:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	aJ = l1 + aa
	au = -64
	aK = aJ - au
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = k + aa
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL-au))))
	aM = b + aa
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aM-au))))
	dS = dP ^ (dQ ^ dR)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dS)
	av = 65
	aN = aJ + av
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aL+av))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+av))))
	dW = dT ^ (dU ^ dV)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dW)
	aO = aa + 2
	if aO != 0 {
		aa = aO
		goto u
	}
	goto t
h:
	bX = *(*int64)(unsafe.Add(a, uint32(l)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	hE = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ hE
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5 ^ b3
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b6 ^ b2
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7 ^ b1
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b8 ^ b0
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b9 ^ bZ
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ca ^ bY
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	ck = b4
	cl = b5
	cm = b6
	cn = b7
	co = b8
	cp = b9
	cq = ca
	cr = cb
	cs = cb ^ bX
	goto i
k:
	ab = -64
v:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a4 = l1 + ab
	ay = -64
	a5 = a4 - ay
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = l + ab
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a6-ay))))
	a7 = c + ab
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7-ay))))
	e3 = e0 ^ (e1 ^ e2)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(e3)
	az = 65
	a8 = a4 + az
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+az))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+az))))
	e7 = e4 ^ (e5 ^ e6)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(e7)
	a9 = ab + 2
	if a9 != 0 {
		ab = a9
		goto v
	}
	goto l
m:
	m.StepsLeft = j
	return 0
n:
	m.StepsLeft = j
	return 0
}
func Fn11687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, s, aN, q, dH, dI, dJ, x, G, H, y, V, dK, aO, dL, z int32
	var A, r, f, aP, dM, I, W, X, t, aQ, J, dN, u, dO, d, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, dP, K, L, B, N, Y int32
	var Z, aa, ab, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, g, bg, bh, h, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, j int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, ac, ad, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, af, ag, ah int32
	var bR, bS, bT, bU, bV, bW, bX, ai, aj, ak, bY, bZ, b0, b1, b2, b3 int32
	var al, am, an, b4, b5, b6, b7, v, b8, C, b9, ca, dQ, cb, dR, dS int32
	var ao, dT, dU, dV, ap, O, dW, dX, dY, cc, P, cd, dZ, ce, cf, aq int32
	var ar, as, at, d0, e, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var d1, Q, R, D, S, au, av, aw, ax, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, k, cF, cG, l, cH, cI, cJ, cK, cL int32
	var cM, cN, n, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, ay, az, aA, c8, c9, da, db, dc int32
	var dd, de, df, aB, aC, aD, dg, dh, di, dj, dk, dl, dm, aE, aF, aG int32
	var dn, do, dp, dq, dr, ds, aH, aI, aJ, dt, du, dv, dw, w, dx, E int32
	var dy, dz, d2, dA, d3, d4, aK, d5, d6, d7, aL, T, d8, d9, ea, dB int32
	var dC, F, dD, dE, eb, dF, ec, ed, dG, ee, ef, eg, aM, U, eh, ei int32
	var ej int32
	var p int64
	_ = dN
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		z = l1
		A = l2
		r = l3
		goto a
	}
	aN = 0
	if base.B2i32(l3 == aN)|base.B2i32(63 < uint32(s)) == aN {
		goto c
	}
	G = l1
	H = l2
	y = l3
	V = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	if y == 0 {
		goto b
	}
	if V != 64 {
		z = G
		A = H
		r = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = dK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO != 0 {
		z = G
		A = H
		r = y
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL + 1
	z = G
	A = H
	r = y
a:
	f = b + 32
	aP = r & -64
	if aP != 0 {
		goto e
	}
	aq = z
	ar = A
f:
	as = r & 63
	if as == 0 {
		goto b
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	at = b + 48
	d0 = m.G0
	e = d0 + -64
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = at
	R = at
	D = 64
	S = d1
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = cq
	av = cp
	aw = co
	ax = cn
	cr = S
	cs = cm
	ct = ci
	cu = 1634760805
	cv = 857760878
	cw = 2036477234
	cx = ck
	cy = cg
	cz = cj
	cA = cl
	cB = ch
	cC = 1797285236
	cD = 22
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cE = ax + cC
	k = 16
	cF = base.I32_rotl(cy^cE, k)
	cG = cz + cF
	l = 12
	cH = base.I32_rotl(ax^cG, l)
	cI = cH + cE
	cJ = au + cu
	cK = base.I32_rotl(cr^cJ, k)
	cL = cs + cK
	cM = base.I32_rotl(au^cL, l)
	cN = cM + cJ
	n = 8
	cO = base.I32_rotl(cN^cK, n)
	cP = cO + cL
	o = 7
	cQ = base.I32_rotl(cP^cM, o)
	cR = cI + cQ
	cS = aw + cw
	cT = base.I32_rotl(cB^cS, k)
	cU = cx + cT
	cV = base.I32_rotl(aw^cU, l)
	cW = cV + cS
	cX = base.I32_rotl(cW^cT, n)
	cY = base.I32_rotl(cR^cX, k)
	cZ = av + cv
	c0 = base.I32_rotl(ct^cZ, k)
	c1 = cA + c0
	c2 = base.I32_rotl(av^c1, l)
	c3 = c2 + cZ
	c4 = base.I32_rotl(c3^c0, n)
	c5 = c4 + c1
	c6 = cY + c5
	c7 = base.I32_rotl(c6^cQ, l)
	ay = c7 + cR
	az = base.I32_rotl(ay^cY, n)
	aA = az + c6
	c8 = base.I32_rotl(aA^c7, o)
	c9 = base.I32_rotl(cF^cI, n)
	da = c9 + cG
	db = base.I32_rotl(da^cH, o)
	dc = cW + db
	dd = base.I32_rotl(c4^dc, k)
	de = cP + dd
	df = base.I32_rotl(de^db, l)
	aB = df + dc
	aC = base.I32_rotl(aB^dd, n)
	aD = aC + de
	dg = base.I32_rotl(aD^df, o)
	dh = cU + cX
	di = base.I32_rotl(dh^cV, o)
	dj = c3 + di
	dk = base.I32_rotl(cO^dj, k)
	dl = da + dk
	dm = base.I32_rotl(dl^di, l)
	aE = dm + dj
	aF = base.I32_rotl(aE^dk, n)
	aG = aF + dl
	dn = base.I32_rotl(aG^dm, o)
	do = base.I32_rotl(c2^c5, o)
	dp = do + cN
	dq = base.I32_rotl(c9^dp, k)
	dr = dh + dq
	ds = base.I32_rotl(dr^do, l)
	aH = ds + dp
	aI = base.I32_rotl(aH^dq, n)
	aJ = aI + dr
	dt = base.I32_rotl(aJ^ds, o)
	du = 2
	dv = cD - du
	if uint32(du) < uint32(dv) {
		au = c8
		av = dt
		aw = dn
		ax = dg
		cr = aF
		cs = aD
		ct = aC
		cu = aH
		cv = aE
		cw = aB
		cx = aJ
		cy = aI
		cz = aG
		cA = aA
		cB = az
		cC = ay
		cD = dv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aI + cg
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = az + ch
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aC + ci
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aF + S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aG + cj
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aJ + ck
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA + cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD + cm
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dg + cn
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dn + co
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dt + cp
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c8 + cq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay + 1797285236
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 2036477234
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE + 857760878
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1634760805
	dw = 64
	if uint32(dw) <= uint32(D) {
		goto i
	}
	w = D
j:
	dx = 0
	if D != 1 {
		goto k
	}
	T = dx
l:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R+T))))
	ea = d8 ^ d9
	*(*uint8)(unsafe.Add(a, uint32(Q+T))) = uint8(ea)
m:
	dB = D - w
	if dB != 0 {
		Q = Q + w
		R = R + w
		D = dB
		S = S + 1
		goto g
	}
	dC = 0
	if as != 1 {
		goto n
	}
	U = dC
o:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U+at))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(U+ar))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(U+aq))) = uint8(ej)
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
b:
	m.StepsLeft = c
	return 1
c:
	q = 0
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+(b+s+48)))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(q+l2))))
	dJ = dH ^ dI
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(dJ)
	x = q + 1
	if q == l3-1 {
		goto r
	}
	if uint32(q+s) < 63 {
		q = x
		goto q
	}
r:
	G = l1 + x
	H = l2 + x
	y = l3 - x
	V = x + s
	goto d
e:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = aP
	W = z
	X = A
	t = dM
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = 6
	J = t + int32(uint32(I)>>(uint(aQ)%32))
	dN = base.B2i32(uint32(J) < uint32(t))
	if uint32(J) < uint32(t) {
		goto t
	}
	u = I
u:
	if u != 0 {
		goto v
	}
w:
	if uint32(J) < uint32(t) {
		goto x
	}
	P = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	cd = I - u
	if P == 0 {
		goto z
	}
A:
	ce = W + u
	cf = X + u
	if cd != 0 {
		I = cd
		W = ce
		X = cf
		t = P
		goto s
	}
	aq = ce
	ar = cf
	goto f
t:
	u = 0 - t<<(uint(aQ)%32)
	goto u
v:
	dO = m.G0
	d = dO + -64
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	K = W
	L = X
	B = u
	N = dP
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = a1
	Z = a0
	aa = aZ
	ab = aY
	a2 = N
	a3 = aX
	a4 = aT
	a5 = 1634760805
	a6 = 857760878
	a7 = 2036477234
	a8 = aV
	a9 = aR
	ba = aU
	bb = aW
	bc = aS
	bd = 1797285236
	be = 22
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = ab + bd
	g = 16
	bg = base.I32_rotl(a9^bf, g)
	bh = ba + bg
	h = 12
	bi = base.I32_rotl(ab^bh, h)
	bj = bi + bf
	bk = Y + a5
	bl = base.I32_rotl(a2^bk, g)
	bm = a3 + bl
	bn = base.I32_rotl(Y^bm, h)
	bo = bn + bk
	i = 8
	bp = base.I32_rotl(bo^bl, i)
	bq = bp + bm
	j = 7
	br = base.I32_rotl(bq^bn, j)
	bs = bj + br
	bt = aa + a7
	bu = base.I32_rotl(bc^bt, g)
	bv = a8 + bu
	bw = base.I32_rotl(aa^bv, h)
	bx = bw + bt
	by = base.I32_rotl(bx^bu, i)
	bz = base.I32_rotl(bs^by, g)
	bA = Z + a6
	bB = base.I32_rotl(a4^bA, g)
	bC = bb + bB
	bD = base.I32_rotl(Z^bC, h)
	bE = bD + bA
	bF = base.I32_rotl(bE^bB, i)
	bG = bF + bC
	bH = bz + bG
	bI = base.I32_rotl(bH^br, h)
	ac = bI + bs
	ad = base.I32_rotl(ac^bz, i)
	ae = ad + bH
	bJ = base.I32_rotl(ae^bI, j)
	bK = base.I32_rotl(bg^bj, i)
	bL = bK + bh
	bM = base.I32_rotl(bL^bi, j)
	bN = bx + bM
	bO = base.I32_rotl(bF^bN, g)
	bP = bq + bO
	bQ = base.I32_rotl(bP^bM, h)
	af = bQ + bN
	ag = base.I32_rotl(af^bO, i)
	ah = ag + bP
	bR = base.I32_rotl(ah^bQ, j)
	bS = bv + by
	bT = base.I32_rotl(bS^bw, j)
	bU = bE + bT
	bV = base.I32_rotl(bp^bU, g)
	bW = bL + bV
	bX = base.I32_rotl(bW^bT, h)
	ai = bX + bU
	aj = base.I32_rotl(ai^bV, i)
	ak = aj + bW
	bY = base.I32_rotl(ak^bX, j)
	bZ = base.I32_rotl(bD^bG, j)
	b0 = bZ + bo
	b1 = base.I32_rotl(bK^b0, g)
	b2 = bS + b1
	b3 = base.I32_rotl(b2^bZ, h)
	al = b3 + b0
	am = base.I32_rotl(al^b1, i)
	an = am + b2
	b4 = base.I32_rotl(an^b3, j)
	b5 = 2
	b6 = be - b5
	if uint32(b5) < uint32(b6) {
		Y = bJ
		Z = b4
		aa = bY
		ab = bR
		a2 = aj
		a3 = ah
		a4 = ag
		a5 = al
		a6 = ai
		a7 = af
		a8 = an
		a9 = am
		ba = ak
		bb = ae
		bc = ad
		bd = ac
		be = b6
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am + aR
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad + aS
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ag + aT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj + N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ak + aU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = an + aV
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ae + aW
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah + aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bR + aY
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bY + aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b4 + a0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac + 1797285236
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 2036477234
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai + 857760878
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1634760805
	b7 = 64
	if uint32(b7) <= uint32(B) {
		goto D
	}
	v = B
E:
	b8 = 0
	if B != 1 {
		goto F
	}
	O = b8
G:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(O+d))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	dY = dW ^ dX
	*(*uint8)(unsafe.Add(a, uint32(K+O))) = uint8(dY)
H:
	cc = B - v
	if cc != 0 {
		K = K + v
		L = L + v
		B = cc
		N = N + 1
		goto B
	}
	goto w
D:
	v = b7
	goto E
F:
	C = b8
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = K + C
	ca = C + d
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cb = L + C
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dS = dQ ^ dR
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(dS)
	ao = 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ao))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cb+ao))))
	dV = dT ^ dU
	*(*uint8)(unsafe.Add(a, uint32(b9+ao))) = uint8(dV)
	ap = C + 2
	if v&126 != ap {
		C = ap
		goto I
	}
	if v&1 == 0 {
		goto H
	}
	O = ap
	goto G
x:
	P = 0
	goto y
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + 1
	goto A
i:
	w = dw
	goto j
k:
	E = dx
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = Q + E
	dz = E + e
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dA = R + E
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	d4 = d2 ^ d3
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(d4)
	aK = 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aK))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+aK))))
	d7 = d5 ^ d6
	*(*uint8)(unsafe.Add(a, uint32(dy+aK))) = uint8(d7)
	aL = E + 2
	if w&126 != aL {
		E = aL
		goto J
	}
	if w&1 == 0 {
		goto m
	}
	T = aL
	goto l
n:
	F = dC
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = F + aq
	dE = F + b
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(dE+48))))
	dF = F + ar
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	ed = eb ^ ec
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(ed)
	dG = 1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(dE+49))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(dF+dG))))
	eg = ee ^ ef
	*(*uint8)(unsafe.Add(a, uint32(dD+dG))) = uint8(eg)
	aM = F + 2
	if r&62 != aM {
		F = aM
		goto K
	}
	if r&1 == 0 {
		goto p
	}
	U = aM
	goto o
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, A, e, d, B, C, D, q, E, F, G, r, H, I int32
	var J, s, K, L, t, N, O, i, u, c, P, Q, R, v, S, T int32
	var U, V, W, X, Y, f, Z, aa, ab, ac, ad, w, ae, af, ag, x int32
	var ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as, at, au, y int32
	var av, aw, ax, j, k, ay, az, z, aA, aB, aC, aD, l, h, aE, aF int32
	var aG, aH, aI, aJ int32
	_, _, _ = V, aa, af
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == n {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	e = 149
j:
	if e == -1 {
		goto k
	}
	u = 0
	m.StepsLeft = a - 1
	c = Fn7999(m, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn7990(m, c, 26)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = n
		k = 120
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn6575(m, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn8574(m, 0, X, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ac = Fn6575(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn8034(m, ac)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	x = w
o:
	m.StepsLeft = a - 1
	ah = Fn7091(m, x, l3, -1, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
p:
	if g == 0 {
		j = f
		k = 524301
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	am = *(*int32)(unsafe.Add(b, uint32(al)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am)+4))
	m.StepsLeft = a - 1
	Fn8043(m, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	*(*int32)(unsafe.Add(b, uint32(aq)+4)) = g
	ar = *(*int32)(unsafe.Add(b, uint32(c)+20))
	as = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as)+8))
	m.StepsLeft = a - 1
	Fn6432(m, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn10817(m, g, 57183516, l4, -1, l1, 0)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(b, uint32(aw)+4))
	*(*int32)(unsafe.Add(b, uint32(ax)+8)) = y
	if y != 0 {
		goto q
	}
	j = f
	k = 103
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8413445)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, k, z, z)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8000(m, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8549(m, j)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
c:
	h = l
r:
	if h == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aF = Fn6275(m, aE, h)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	p = Fn6267(m, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	if p == 0 {
		goto e
	}
	goto h
a:
	m.StepsLeft = a
	return 0
d:
	if o == 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn8000(m, h)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
i:
	e = l2
	goto j
k:
	m.StepsLeft = a - 1
	d = Fn6602(m, 57181616)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	F = Fn6573(m, 21)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = F
	m.StepsLeft = a - 1
	r = Fn6434(m, 4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = r
	if r != 0 {
		goto v
	}
	s = 524301
w:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8812514)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, s, t, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8000(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
f:
	h = i
	goto r
u:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8812514)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	goto f
v:
	m.StepsLeft = a - 1
	I = Fn6664(m, l1, 57183516, d+20)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = d
		goto f
	}
	s = 100
	goto w
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8413445)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11755(m, 35, 524301, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	goto c
q:
	m.StepsLeft = a - 1
	Fn8549(m, f)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = c
	goto c
n:
	m.StepsLeft = a - 1
	aj = Fn7086(m, e, l3, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto p
m:
	m.StepsLeft = a - 1
	aa = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = f
	goto o
s:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6263(m, aH)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto t
}
func Fn12276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, c, w, x, f, L, y, N, O, q, g, z, h, r, A int32
	var i, P, Q, R, B, s, j, S, T, U, C, k, t, u, D, l int32
	var V, W, X, E, n, F, Y, d, o, Z, aa, G, H, ab, v, ac int32
	var p, ad, ae, I, J int32
	e = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	if l0 == e {
		goto f
	}
	w = 8752995
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch x - 109 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = w
		goto b
	case 9:
		goto h
	default:
	}
	if x != 186 {
		f = w
		goto b
	}
g:
	f = 8776736
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn12224(m, 21, 8542822, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 152486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8679647
	y = 21
	m.StepsLeft = b - 1
	Fn12224(m, y, 8820234, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	J = y
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return J
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+91)))
	if O == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	F = Fn12444(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
o:
	v = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if ac == v {
		I = v
		goto p
	}
	p = v
c:
	m.StepsLeft = b - 1
	ad = Fn12287(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 0
	J = I
	goto j
h:
	if l1 != 0 {
		goto k
	}
	goto i
f:
	f = 8871107
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	q = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		n = q
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 1 {
		goto q
	}
	u = q
	D = e
r:
	l = *(*int32)(unsafe.Add(a, uint32(z+D<<4)+4))
	if l == 0 {
		n = u
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X != 0 {
		goto s
	}
	E = u
t:
	n = E
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(n)
	goto m
q:
	h = z + 20
	r = q
	A = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i != 0 {
		goto v
	}
	s = r
w:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j != 0 {
		goto x
	}
	k = s
y:
	t = A + 2
	if g&2147483646 != t {
		h = h + 32
		r = k
		A = t
		goto u
	}
	if g&1 == 0 {
		n = k
		goto d
	}
	u = k
	D = t
	goto r
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R != 0 {
		goto z
	}
	B = r
A:
	s = B
	goto w
z:
	B = 0
	goto A
x:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if U != 0 {
		goto B
	}
	C = s
C:
	k = C
	goto y
B:
	C = 0
	goto C
s:
	E = 0
	goto t
n:
	d = F
	o = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if Z != 0 {
		p = d
		goto c
	}
	if base.B2i32(d != 513)|base.B2i32(25 <= o) == 0 {
		goto E
	}
	if d != 17 {
		p = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn12445(m, l0, -1, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		G = 1
		goto e
	}
	p = 17
	goto c
e:
	m.StepsLeft = b - 1
	H = Fn12444(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H != 0 {
		d = H
		o = G
		goto D
	}
	goto o
E:
	G = o + 1
	goto e
}
func Fn12721(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, g, v, w, h, x, y, z, A, B, C, D int32
	var k, E, F, G, e, H, I, J, K, L, i, N, O, P, j, Q int32
	var R, S, T, U, V, f, d, l, W, X, Y, Z int32
	var n, o, p, q int64
	_ = O
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	if C != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	if f != 0 {
		d = f
		goto b
	}
c:
	m.StepsLeft = c
	return 7
b:
	l = 0
	base.MemoryFill(m, d, l, int32(240))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d + 74
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(Z)
	m.StepsLeft = c
	return l
e:
	m.StepsLeft = c - 1
	U = Fn12427(m, b, 240)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
	goto d
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(r) <= 239 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if h != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z + 1
	m.StepsLeft = c - 1
	A = Fn12427(m, b, 240)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if s == 0 {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if u == 0 {
		goto e
	}
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = t + 1
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w + 1
	d = g
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = y + 1
	d = h
	goto b
a:
	m.StepsLeft = c
	return 0
h:
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = c - 1
	k = m.T0[D].(func(*base.Module, int32) int32)(m, 240)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(F) <= 239 {
		goto m
	}
n:
	n = *(*int64)(unsafe.Add(a, _consts[48]))
	if n <= 0 {
		goto f
	}
	o = int64(*(*uint32)(unsafe.Add(a, _consts[49])))
	p = base.I64_extend_i32_s(k)
	if n-p <= o {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
f:
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = c - 1
	e = m.T0[G].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[49]))
	i = J + L
	*(*int32)(unsafe.Add(a, _consts[49])) = i
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(N) < uint32(i) {
		goto p
	}
q:
	O = 57636696
	P = *(*int32)(unsafe.Add(a, _consts[53]))
	j = P + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(j) <= uint32(Q) {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = j
	d = e
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[47])) = 240
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[55]))
	if base.B2i32(q == 0)|base.B2i32(o < q-p) != 0 {
		goto f
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, _consts[52])) = i
	goto q
}
func Fn12856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, L, N, p, v, q, w, x, O, y, f, P, z, A, g, B int32
	var e, r, s, c, Q, h, R, C, i, S, T, U, V, j, D, E int32
	var t, F, W, k, X, G, Y, l, Z, H, u, I, aa, n, ab, J int32
	var d, K, ac int32
	_ = T
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if L != 0 {
		goto g
	}
	N = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+6)))
	if N&1056 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if p == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	if v <= 0 {
		goto d
	}
	q = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = p + 8 + q<<4
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if x == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w)+9)))
	if O&3 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if y == 0 {
		goto b
	}
	f = y
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if z != 0 {
		f = z
		goto j
	}
b:
	A = q + 1
	if A != v {
		q = A
		goto i
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if g == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	if B <= 0 {
		goto e
	}
	e = B
	r = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 8 + r*48
	c = *(*int32)(unsafe.Add(b, uint32(o)+300))
	if c == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	h = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(h)))
	if Q == R {
		goto n
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if C != 0 {
		h = C
		goto m
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(s)+40))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s)+14)))
	if S&8 == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j <= 0 {
		d = e
		goto a
	}
	D = i + 4
	E = 0
	if j != 1 {
		goto p
	}
	I = E
q:
	if c == 0 {
		d = e
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(D+I<<2)))
	n = c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(n)))
	if aa != ab {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
	d = e
a:
	K = r + 1
	if K < d {
		e = d
		r = K
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn13059(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto t
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 2
h:
	m.StepsLeft = a
	return 1
k:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	goto f
o:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn12414(m, l0, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(b, uint32(g)))
		d = V
		goto a
	}
t:
	m.StepsLeft = a
	return 0
p:
	t = E
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	F = D + t<<2
	W = *(*int32)(unsafe.Add(b, uint32(F)))
	k = c
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = *(*int32)(unsafe.Add(b, uint32(k)))
	if W == X {
		goto w
	}
	G = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if G != 0 {
		k = G
		goto v
	}
x:
	if c == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = c
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	if Y != Z {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 0
c:
	u = t + 2
	if u != j&2147483646 {
		t = u
		goto u
	}
	if j&1 == 0 {
		d = e
		goto a
	}
	I = u
	goto q
w:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto x
z:
	H = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if H != 0 {
		l = H
		goto y
	}
	goto c
s:
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if J != 0 {
		n = J
		goto r
	}
	d = e
	goto a
}
func Fn12933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, g, o, P, B, C, i, Q, D, E, F, G, R, S, T int32
	var p, U, V, H, I, W, X, c, Y, Z, aa, q, r, l, ab, ac int32
	var ad, ae, af, s, J, t, ag, u, ah, n, K, L, k, h, v, ai int32
	var aj, ak, w, x, N, al, y, am, f int32
	var an, ao, O, ap, aq, z, j int64
	var A float64
	_ = ad
	d = 0
	if l0 == d {
		f = d
		goto a
	}
	e = l0
	g = l2
	o = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if P&8 != 0 {
		goto m
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch B - 173 {
	case 0:
		goto n
	case 1:
		E = e
		goto e
	default:
	}
	if base.B2i32(g == 0)|base.B2i32(B != 157) != 0 {
		f = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		f = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if T&128 != 0 {
		f = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+260))
	if p == 0 {
		n = d
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+100))
	V = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	H = U + V*40
	I = H - 24
	W = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if W&1 != 0 {
		n = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	c = Fn12303(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		n = d
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if Z&144 != 0 {
		goto o
	}
p:
	q = H - 40
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	an = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	l = r & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	if r&18 == 0 {
		s = l
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if ab&32 != 0 {
		s = l
		goto f
	}
	ac = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ac)
	m.StepsLeft = b - 1
	ad = Fn12360(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	s = af
f:
	J = 0
	if int64(1)<<(uint(base.I64_extend_i32_u(s))%64)&1347440720 == 0 {
		u = J
		goto g
	}
	O = 0
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&36 != 0 {
		goto q
	}
	if t&8 != 0 {
		goto r
	}
	if t&18 == 0 {
		z = O
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		z = O
		goto h
	}
	m.StepsLeft = b - 1
	aq = Fn12240(m, c)
	a = m.M
	b = m.StepsLeft
	z = aq
h:
	j = z
c:
	if 2147483647 < uint64(j) {
		u = J
		goto g
	}
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(j)
	u = 1
g:
	m.StepsLeft = b - 1
	Fn12347(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	n = u
d:
	K = 1
	L = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if 31 < L {
		goto s
	}
	k = K << (uint(L-K) % 32)
t:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l3 != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = aj & (k ^ -1)
	ak = *(*int32)(unsafe.Add(a, uint32(h)+220))
	w = ak
i:
	*(*int32)(unsafe.Add(a, uint32(h)+220)) = k | w
	f = n
a:
	m.StepsLeft = b
	return f
j:
	al = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al * o
	y = 0
	if base.B2i32(l3 == y)|base.B2i32(N == y) == y {
		goto v
	}
k:
	m.StepsLeft = b
	return 1
m:
	x = e
	N = base.B2i32(g == 0)
	goto j
w:
	m.StepsLeft = b
	return 0
e:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if G != 0 {
		e = G
		g = F
		o = F - o
		goto l
	}
	goto w
n:
	C = e
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if i == 0 {
		f = d
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if Q&8 != 0 {
		x = i
		N = 1
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if D == 173 {
		C = i
		goto x
	}
	if D != 174 {
		f = d
		goto a
	}
	E = i
	goto e
b:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn12293(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto p
q:
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	j = ap
	goto c
r:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(A, float64(-9.223372036854775e+18)) != 0 {
		goto y
	}
	if base.F64_gt(A, float64(9.223372036854775e+18)) != 0 {
		goto z
	}
	j = base.I64_trunc_sat_f64_s(A)
	goto c
y:
	j = int64(-9223372036854775807 - 1)
	goto c
z:
	j = 9223372036854775807
	goto c
s:
	k = -2147483648
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if v&k != 0 {
		w = v
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = ai | k
	w = v
	goto i
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if am != 0 {
		f = d
		goto a
	}
	goto k
	goto k
}
func Fn12943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, u, l, v, E, w, n, x, F, c, d, G, h, i, H int32
	var I, J, K, L, N, O, P, Q, R, y, o, j, f, p, S, T int32
	var k, U, z, q, V, W, X, Y, e, r, Z, A, aa, ab, s, B int32
	var C, t, ac int32
	_ = W
	g = l2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if D == 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if v == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = -1
	n = E + 12
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != F {
		w = x
		n = n + 16
		goto h
	}
	c = x
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l4 < 0 {
		goto j
	}
	h = l4
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	i = h + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if H&128 != 0 {
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn12833(m, l0, h, c, l1, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto n
	}
	o = l3
	j = 0
	f = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = j + i
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	if S&3 != 2 {
		k = o
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T&128 == 0 {
		k = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
	k = 0
d:
	if l5 != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	q = *(*int32)(unsafe.Add(a, uint32(d)+108))
	V = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if V <= q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = Y + q*20
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(r)
s:
	m.StepsLeft = b - 1
	Fn12941(m, l0, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if A <= 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ab = k & 255
	*(*uint16)(unsafe.Add(a, uint32(aa+A*20-18))) = uint16(ab)
e:
	s = j + 1
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if B != 0 {
		o = k
		j = s
		f = B
		goto o
	}
	C = s
	t = s + i
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac < t {
		goto u
	}
v:
	m.StepsLeft = b
	return C
f:
	u = -999
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	m.StepsLeft = b
	return 0
g:
	c = -32768
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = G
	goto k
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+91)))
	if K|base.B2i32(c == 1) != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L+c<<4)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn13001(m, l0, c, P, base.B2i32(g == 114), Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if I == 0 {
		goto c
	}
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	C = 0
	t = i
	goto t
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l5+1)))))
	if U == 0 {
		goto e
	}
	goto q
r:
	m.StepsLeft = b - 1
	W = Fn12428(m, d, g, p, z, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	goto v
}
func Fn12947(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, d, q, A, f, B, C, g, r, D, s, t, E, h, u, j int32
	var v, F, G, H, I, i, J, K, L, N, O, w, P, Q, R, l int32
	var S, b, k, x, T, U, V, W, y, n, X, o, Y, z int32
	var e int64
	_ = G
	p = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = l0 + 132
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = p
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if r == 0 {
		goto e
	}
	t = r - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(t)
	E = *(*int32)(unsafe.Add(a, uint32(q+t&255<<2)))
	h = E
f:
	u = g + 2
	j = *(*int32)(unsafe.Add(a, uint32(d)+108))
	v = j + 7
	F = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if F <= j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+104))
	i = I + j*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i))) = 56
h:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(B<<4+C)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	m.StepsLeft = c - 1
	Fn12833(m, l0, 0, J, L, 114)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+112))
	w = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if O < w+5 {
		goto i
	}
	l = w
j:
	S = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b = S + l*20
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 420906795008
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = e
	x = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + x
	T = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	U = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(U)
	V = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = W + 5
	y = 1
	n = g + y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g - y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(X)
	if h == k {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(o) {
		goto c
	}
	Y = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(q+o<<2))) = h
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		f = z
		goto d
	}
a:
	m.StepsLeft = c
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	h = s
	goto f
g:
	m.StepsLeft = c - 1
	G = Fn12428(m, d, 56, u, v, g)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto h
	}
b:
	m.StepsLeft = c
	return
i:
	m.StepsLeft = c - 1
	P = Fn12417(m, d)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+108))
	l = R
	goto j
}
func Fn13018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, c, q, L, N, O, P, Q, R, S, r, T, U, V, g int32
	var W, s, t, X, u, v, Y, Z, j, aa, ab, ac, ad, k, ae, h int32
	var w, x, i, y, af, ag, z, l, A, n, ah, ai, e, o, aj, ak int32
	var B, f, al, C, D, E, F, G, H, p, am, I, an, ao, d int32
	m.StepsLeft = b - 1
	J = Fn13015(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	c = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q == 43 {
		goto k
	}
	r = q
l:
	if r&255 == 52 {
		goto m
	}
n:
	g = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = W - 158
	if s != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
d:
	d = 1
	goto a
b:
	m.StepsLeft = b
	return 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	N = Fn13018(m, l0, c, L, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	Q = Fn13018(m, l0, c, P, l3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	r = S
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	U = Fn13025(m, l0, c, T, l3, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto d
	}
	goto n
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ae - 2 {
	case 0:
		goto e
	case 1:
		goto p
	default:
		d = g
		goto a
	}
o:
	if s != 14 {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if X|32 != 105 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+80)))
	m.StepsLeft = b - 1
	j = Fn12464(m, v, t, Y, Z, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if j == 0 {
		d = g
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if ab&64 == 0 {
		d = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ac != 5 {
		d = g
		goto a
	}
	goto f
e:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	an = Fn13015(m, l0, I, l2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		c = I
		goto j
	}
	goto d
p:
	h = *(*int32)(unsafe.Add(a, uint32(k)+40))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w == 122 {
		goto e
	}
	if w == 171 {
		goto q
	}
r:
	e = h
	o = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aj&8 != 0 {
		H = e
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ak - 173 {
	case 0:
		goto t
	case 1:
		E = e
		goto h
	default:
		d = 0
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x&532480 == 0 {
		n = h
		goto i
	}
	i = h
	y = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y&524288 != 0 {
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag != 114 {
		n = i
		goto i
	}
	z = i + 12
w:
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if A&532480 != 0 {
		i = l
		y = A
		goto u
	}
	n = l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if ai != 0 {
		goto e
	}
	goto r
v:
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = af + 8
	goto w
x:
	p = 0
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(am != p)&base.B2i32(o != p) != 0 {
		d = p
		goto a
	}
	goto e
g:
	goto x
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if G != 0 {
		e = G
		o = F - o
		goto s
	}
	d = F
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		goto c
	}
	f = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if al&8 != 0 {
		H = f
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 173 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		f = D
		goto y
	}
	goto c
z:
	if C == 174 {
		E = f
		goto h
	}
	goto c
	goto c
}
func Fn13066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, l, S, z, e, T, f, U, V, A, W, B, X int32
	var Y, g, C, Z, c, aa, ab, h, D, E, F, n, G, H, I, J int32
	var o, ac, p, d, K, ad, ae, L, N, q int32
	var O, r, s, P, i, t, Q, u, R, v, j int64
	k = l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x <= w {
		goto e
	}
	g = w
f:
	C = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k&2 == 0 {
		goto g
	}
h:
	c = Z + g*48
	if l1 == 0 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ab&8 == 0 {
		p = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = base.I64_extend_i32_s(h)
	if 8 <= uint32(h) {
		goto j
	}
	if uint32(h) < 2 {
		p = 65266
		goto a
	}
	I = 40
	u = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = u << 1
	J = I - 10
	if uint64(u) < 4 {
		I = J
		u = R
		goto k
	}
	o = J
	v = R
b:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&7<<1)+uint32(_consts[56]))))
	p = o + ac - 280
a:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(p)
	d = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&532480 == 0 {
		q = d
		goto c
	}
	if K&524288 != 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 114 {
		q = d
		goto c
	}
	L = d + 12
n:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		d = N
		goto l
	}
o:
	q = 0
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	O = base.I64_extend_i32_u(x * 96)
	m.StepsLeft = b - 1
	e = Fn12249(m, z, O|16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if e == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	A = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = W * 48
	if B != 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X << 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Y
	goto f
d:
	m.StepsLeft = b
	return 0
p:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if base.B2i32(l1 == f)|base.B2i32(k&1 == f) == f {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn12230(m, z, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto t
q:
	base.MemoryCopy(m, A, y, B)
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	goto h
i:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aa)
	goto o
j:
	D = 40
	if 256 <= uint32(h) {
		goto u
	}
	n = D
	i = r
v:
	if uint64(i) < 16 {
		o = n
		v = i
		goto b
	}
	G = n
	t = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int64(uint64(t) >> 1)
	H = G + 10
	if 31 < uint64(t) {
		G = H
		t = Q
		goto w
	}
	o = H
	v = Q
	goto b
u:
	E = D
	s = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int64(uint64(s) >> 4)
	F = E + 40
	if 4095 < uint64(s) {
		E = F
		s = P
		goto x
	}
	n = F
	i = P
	goto v
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = ad + 8
	goto n
}
func Fn13216(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, l, n, o, p, g, q, r, i, s, h, t, u, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, j, d, k, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _ = n, I, K, aa, ac
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if q == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn12226(m, c, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if h != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	m.StepsLeft = b - 1
	Fn12225(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(x) <= uint32(e) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(y) <= uint32(e) {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if j != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn12307(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	if l != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn12227(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
q:
	m.StepsLeft = b - 1
	n = Fn12286(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	if i != 0 {
		goto c
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = t
	m.StepsLeft = b - 1
	Fn12606(m, c, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
e:
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	if E != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if C == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12229(m, c, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	goto b
s:
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 57636660
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = J - G
	K = 57636696
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = L - 1
	goto t
o:
	d = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(P) <= uint32(d) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(Q) <= uint32(d) {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(S) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
d:
	if k != 0 {
		d = k
		goto u
	}
	goto p
g:
	W = *(*int32)(unsafe.Add(a, _consts[44]))
	if W != 0 {
		goto w
	}
x:
	ae = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if U == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12229(m, c, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto d
w:
	X = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 57636660
	ab = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = ab - Y
	ac = 57636696
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ad - 1
	goto x
}
func Fn13343(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, c, H, n, o, I, i, J, p, q, K, L, j, r, s int32
	var t, u, v, w, x, N, e, O, P, y, Q, d, R, f, S, z int32
	var T, U, V, W, g, X, A, Y, Z, aa, ab, ac, B, ad, C, k int32
	var ae, l, af int32
	var D, E, ag, F int64
	h = 0
	D = 0
	G = m.G0
	c = G - 80
	m.G0 = c
	base.MemoryFill(m, c+32, h, int32(48))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	n = 1
	if H != n {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 1 {
		goto h
	}
	q = l0 + 48
	m.StepsLeft = b - 1
	K = Fn726(m, q, c+32, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto i
	}
	r = 9
j:
	if j != 0 {
		goto k
	}
	s = 13
l:
	t = 1
	u = q
	v = r
	w = j
	x = s
m:
	m.StepsLeft = b - 1
	Fn691(m, v, t, w, x, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if O == 0 {
		goto n
	}
	d = e - 56
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	if base.I32_wrap_i64(F) == 57624496 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if k != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(e-40)))
	if l == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
g:
	o = 1
	m.StepsLeft = b - 1
	Fn690(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = 0
		t = i
		u = i
		v = n
		w = h
		x = i
		goto m
	}
a:
	m.StepsLeft = b
	return
h:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	goto d
i:
	r = 11
	goto j
k:
	s = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn727(m, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4523(m, y, 8772025, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
o:
	f = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	z = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4683(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn727(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e-40)))
	if g == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Z&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4683(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	goto p
u:
	m.StepsLeft = b - 1
	Fn4422(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn4422(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	B = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, B, C, int32(156))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
	goto t
}
func Fn13430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, D, E, F, G, H, k, c int32
	var l, n, I, d, J, K, L, N, O, P, f, o, Q, R, S, T int32
	var U, V, W, g, X, Y, p, Z, aa, ab, ac, ad, q, r, s, t int32
	var u, ae, af, ag, ah, e, v, ai, aj, h, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = B, K, ag, ap, ar
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		goto e
	}
	j = i
f:
	if j&2 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto h
	}
	g = 23
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	m.StepsLeft = b - 1
	X = Fn5032(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z | 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&q != 0 {
		goto j
	}
	s = 2
k:
	t = r & 8
	if t != 0 {
		goto l
	}
	u = s
m:
	m.StepsLeft = b - 1
	ae = Fn13395(m, l0, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae {
	case 0:
		goto n
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	ar = Fn13392(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	y = Fn13391(m, l0, w, 8, x, 9, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = A
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	B = Fn13392(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D&8 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[58]))
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	G = Fn13391(m, l0, E, 8, F, 9, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	m.StepsLeft = b
	return k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(n) < uint32(c) {
		goto o
	}
	f = c
	o = l
p:
	if f != 0 {
		goto q
	}
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = U + V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(W), float64(1.015))) + 23
	goto i
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	d = Fn5033(m, l, I+(c+n))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = N + O
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = P
		o = d
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn13392(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, o+Q, R, f)
	goto r
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto s
	}
	h = p
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = al + (ak - h)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = am - an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn13392(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
n:
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn13392(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	s = 3
	goto k
l:
	u = q
	goto m
s:
	if e != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = aj
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, v, v+ai-e, e)
	goto v
}
func Fn13493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aY, v, k, l, w, x, n, ao, ap, d, aZ, aq, y, ar, e, a0 int32
	var z, as, A, B, C, D, E, F, G, H, at, a1, a2, au, I, J int32
	var K, L, N, O, P, Q, av, a3, a4, aw, ax, a5, ay, o, R, az int32
	var aA, a6, S, T, U, g, V, W, X, a7, a8, h, Y, Z, i, aB int32
	var p, a9, aa, ab, ac, j, aC, q, ba, f, aD, ad, ae, af, ag, r int32
	var aE, s, ah, ai, bb, bc, bd, aF, aG, aj, be, aH, aI, aJ, ak, t int32
	var al, aK, aL, aM, aN, aO, aP, aQ, aR, bf, u, am, aS, aT, bg, bh int32
	var c, bi, bj, bk, bl, an, bm, aU, aV, aW, bn, bo, aX int32
	aY = m.G0
	v = aY - 32
	m.G0 = v
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(l) < uint32(k) {
		goto d
	}
	w = l
e:
	if uint32(w) < uint32(l2) {
		goto f
	}
	x = w
g:
	n = l + k
	if uint32(x) < uint32(n) {
		goto h
	}
	ao = n
i:
	ap = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = l + ap
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	aq = 1
	y = d + aZ - aq
	ar = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = k + ar
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	z = e + a0 - aq
	as = 4
	if base.B2i32(uint32(as) < uint32(e))|base.B2i32(uint32(as) < uint32(d)) == 0 {
		goto j
	}
	S = d + e
	T = 3
	U = 2
	g = int32(uint32(S+T) >> (uint(U) % 32))
	V = int32(uint32(d+T) >> (uint(U) % 32))
	W = int32(uint32(e+T) >> (uint(U) % 32))
	X = g + (V + W)
	if 9 <= uint32(X) {
		goto k
	}
	h = v
l:
	Y = h
	Z = z
	i = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto n
	}
	aa = h + W<<2
	ab = aa
	ac = y
	j = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto p
	}
	f = aa + V<<2
	aD = 0
	ad = g
	ae = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad != 0 {
		goto r
	}
	af = aD
	ag = f
	r = aD
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == r {
		goto t
	}
	if 42 <= uint32(af) {
		goto u
	}
	aE = af
v:
	s = ag
	ah = V
	ai = aa
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto x
	}
	aG = 1
	af = aE + aG
	ag = ag + 4
	r = r + aG
	goto s
d:
	w = k
	goto e
f:
	x = l2
	goto g
h:
	ao = x
	goto i
b:
	bi = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = base.B2i32(bj != bi)
	bk = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = bk - n
	bl = *(*int32)(unsafe.Add(b, uint32(c)+8))
	an = bl
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bm != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(aU) < 2 {
		goto c
	}
	aV = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = aU - aV
	aW = an + aV
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aW
	an = aW
	goto y
j:
	if e != 4 {
		goto z
	}
	m.StepsLeft = a - 1
	a2 = Fn13489(m, z-3)
	b = m.M
	a = m.StepsLeft
	au = a2
A:
	if d != 4 {
		goto B
	}
	m.StepsLeft = a - 1
	a4 = Fn13489(m, y-3)
	b = m.M
	a = m.StepsLeft
	aw = a4
C:
	m.StepsLeft = a - 1
	ax = Fn13475(m, d+e, 0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	o = ay + (ap + n + ar) - 1
	R = au * aw
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(o) < uint32(ay) {
		c = ax
		goto b
	}
	az = 10
	aA = base.I32_div_u_s(R, az)
	a6 = R - aA*az
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(a6)
	o = o - 1
	R = aA
	goto D
z:
	B = z
	D = e
	F = 1
	H = 0
	A = B
	C = D
	E = F
	G = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		au = G
		goto A
	}
	at = 1
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	B = A - at
	D = C - at
	F = E * 10
	H = E*a1 + G
	A = B
	C = D
	E = F
	G = H
	goto E
B:
	J = y
	L = d
	O = 1
	Q = 0
	I = J
	K = L
	N = O
	P = Q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == 0 {
		aw = P
		goto C
	}
	av = 1
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	J = I - av
	L = K - av
	O = N * 10
	Q = N*a3 + P
	I = J
	K = L
	N = O
	P = Q
	goto F
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	a7 = Fn5035(m, X, 4, 0)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = a7
	goto l
n:
	aB = 4
	if uint32(aB) <= uint32(i) {
		goto G
	}
	p = i
H:
	m.StepsLeft = a - 1
	a9 = Fn13494(m, Z, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(Y))) = a9
	Y = Y + 4
	Z = Z - p
	i = i - p
	goto m
G:
	p = aB
	goto H
p:
	aC = 4
	if uint32(aC) <= uint32(j) {
		goto I
	}
	q = j
J:
	m.StepsLeft = a - 1
	ba = Fn13494(m, ac, q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(ab))) = ba
	ab = ab + 4
	ac = ac - q
	j = j - q
	goto o
I:
	q = aC
	goto J
K:
	m.StepsLeft = a - 1
	aj = Fn13475(m, S, 0)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	aI = 1
	aJ = g - aI
	ak = f
	t = S + aH - aI
	al = aJ
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if al != 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(b, uint32(f+aJ<<2)))
	u = t
	am = bf
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aH) <= uint32(u) {
		goto O
	}
	if uint32(X) < 9 {
		c = aj
		goto b
	}
	m.StepsLeft = a - 1
	Fn4984(m, h)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = aj
	goto b
t:
	m.StepsLeft = a - 1
	Fn13497(m, f, g)
	b = m.M
	a = m.StepsLeft
	goto K
r:
	*(*int32)(unsafe.Add(b, uint32(ae))) = 0
	ad = ad - 1
	ae = ae + 4
	goto q
u:
	m.StepsLeft = a - 1
	Fn13497(m, f, g)
	b = m.M
	a = m.StepsLeft
	aE = 0
	goto v
x:
	bb = *(*int32)(unsafe.Add(b, uint32(s)))
	bc = *(*int32)(unsafe.Add(b, uint32(ai)))
	bd = *(*int32)(unsafe.Add(b, uint32(h+r<<2)))
	*(*int32)(unsafe.Add(b, uint32(s))) = bb + bc*bd
	aF = 4
	s = s + aF
	ah = ah - 1
	ai = ai + aF
	goto w
M:
	aK = *(*int32)(unsafe.Add(b, uint32(ak)))
	aL = 100
	aM = base.I32_div_u_s(aK, aL)
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aK-aM*aL)+uint32(_consts[60]))))
	aO = 4
	aP = 3855
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aM)+uint32(_consts[60]))))
	*(*int32)(unsafe.Add(b, uint32(t-3))) = (aN<<(uint(aO)%32)|aN)&aP<<16 | (aQ<<(uint(aO)%32)|aQ)&aP
	aR = 4
	ak = ak + aR
	t = t - aR
	al = al - 1
	goto L
O:
	aS = 10
	aT = base.I32_div_u_s(am, aS)
	bg = am - aT*aS
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(bg)
	u = u - 1
	am = aT
	goto N
P:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	bo = Fn13483(m, c, bn)
	b = m.M
	a = m.StepsLeft
	if bo != 0 {
		goto Q
	}
R:
	m.G0 = v + 32
	m.StepsLeft = a
	return c
c:
	goto P
Q:
	aX = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aX
	goto R
}
func Fn13515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, f, q, r, s, e, t, u, g, v, w, x, y int32
	var d, z, h, A, B, C, D, E, F, i, j int32
	var k, l int64
	_, _ = x, C
	n = m.G0
	c = n - 416
	m.G0 = c
	m.StepsLeft = b - 1
	Fn332(m, 11146192, l1, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	f = c + 84
	base.MemoryFill(m, f, int32(0), int32(332))
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8554952, 13, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 11146272
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10705764
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	m.StepsLeft = b - 1
	e = Fn781(m, f, 0, 73760)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn783(m, e, 1, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	x = Fn792(m, e, w, c - -64, 641, g, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	d = Fn4982(m, 24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(h)
	A = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	l = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	C = Fn792(m, e, d, c+40, 641, h, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[65])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 8284
	j = 57637796
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = j
	base.MemoryCopy(m, j, int32(10705764), int32(92))
	*(*int32)(unsafe.Add(a, _consts[66])) = 8285
	*(*int32)(unsafe.Add(a, _consts[67])) = 8286
	*(*int32)(unsafe.Add(a, _consts[68])) = 8287
	*(*int32)(unsafe.Add(a, _consts[69])) = 8288
	*(*int32)(unsafe.Add(a, _consts[70])) = 16
	*(*int32)(unsafe.Add(a, _consts[71])) = 8289
	*(*int32)(unsafe.Add(a, _consts[72])) = 8290
	*(*int32)(unsafe.Add(a, _consts[73])) = 8291
	*(*int32)(unsafe.Add(a, _consts[74])) = 8292
	*(*int32)(unsafe.Add(a, _consts[75])) = 8293
	*(*int32)(unsafe.Add(a, _consts[76])) = 8294
	*(*int32)(unsafe.Add(a, _consts[77])) = 8295
	m.G0 = c + 416
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn13535(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn708(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 57637780
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn715(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn691(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[78])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn13531(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn13531(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn13498(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn13491(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn13476(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[80]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn545(m, af, w, 8565752, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn708(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 57637780
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn715(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn691(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[78])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn13531(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn13531(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn13501(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn13491(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn13476(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800524, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8777183, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[80]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn545(m, af, w, 8565737, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, f, q, r, s, g, t, u, v, h, w, x int32
	var d, y, z, A, B, C, i, D, E, F, j, G, H, e, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, k, ae int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto f
	}
	if c != 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if l != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn13804(m, n, o, 14)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q | 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if t&1 != 0 {
		goto i
	}
	h = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto k
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b
	return l1 + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8587
	goto c
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, ac, l1, 27)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = ae | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8578
	m.StepsLeft = b
	return l1
e:
	switch c - 32 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if c == 39 {
		goto m
	}
	if c != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8561
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if B&16 == 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if D&1 != 0 {
		goto p
	}
	j = i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = v
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, U, l1, 33)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if W&16 == 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aa = Fn13806(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8584
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, L, l1, 33)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	S = Fn13806(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8583
	goto c
n:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = F
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
v:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
s:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
}
func Fn14283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, u, v, O, w, x, P, Q, R, y, z, S, T, d, U int32
	var V, W, g, X, h, c, Y, A, Z, aa, B, ab, i, ac, ad, j int32
	var ae, C, k, af, D, ag, E, l, ah, s, ai, e, F, n, aj, ak int32
	var G, o, al, H, p, am, I, q, an, ao, ap, J, r, aq, K, L int32
	var N, ar, as, at int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	t = 1
	u = base.I32_rotl(f-t, int32(31))
	if t<<(uint(u)%32)&113 != 0 {
		goto m
	}
	v = 0
n:
	if v == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	if l4 != O {
		goto o
	}
	if l3 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if R == l1 {
		goto g
	}
	if l0 != 0 {
		goto p
	}
q:
	z = 11323640
r:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(z)+9)))
	m.StepsLeft = a - 1
	Fn13622(m, 8, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn13621(m, 3, 8443563, 1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
d:
	if l0 != 0 {
		goto s
	}
i:
	N = 11323640
t:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(N)+9)))
	m.StepsLeft = a - 1
	Fn13622(m, 3, ar)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
m:
	v = base.B2i32(uint32(u) <= 6)
	goto n
o:
	if l0 != 0 {
		goto u
	}
v:
	x = 11323640
w:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(x)+9)))
	m.StepsLeft = a - 1
	Fn13622(m, 4, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
u:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if w != 0 {
		x = w
		goto w
	}
	goto v
a:
	m.StepsLeft = a
	return 0
g:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		h = d
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	V = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if U != V {
		h = d
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if W == 9 {
		goto j
	}
	g = l1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		h = d
		goto e
	}
	if g == l2 {
		goto j
	}
	X = *(*int32)(unsafe.Add(b, uint32(g)+20))
	g = X
	goto x
p:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y != 0 {
		z = y
		goto r
	}
	goto q
y:
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if c == 2 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if Y != 2 {
		goto b
	}
	if int32(1)<<(uint(c)%32)&12896 != 0 {
		goto z
	}
	A = 0
A:
	if base.B2i32(15 <= uint32(c))|A != 0 {
		goto d
	}
	switch f - 9 {
	case 0, 4:
		goto B
	default:
	}
C:
	if c == 14 {
		goto D
	}
	if f != 13 {
		goto b
	}
E:
	switch c - 11 {
	case 0:
		goto F
	case 1, 2:
		goto b
	case 3:
		goto G
	default:
	}
	if c != 1 {
		goto b
	}
	I = l1 + 12
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(I)))
	if q != 0 {
		goto I
	}
J:
	if q != 0 {
		goto K
	}
	if l3 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ap != 14 {
		goto L
	}
M:
	goto h
e:
	goto y
j:
	h = -1
	goto e
k:
	m.StepsLeft = a
	return K
b:
	K = 1
	goto k
z:
	A = base.B2i32(uint32(c) <= 13)
	goto A
B:
	if uint32(c-3) <= 1 {
		goto N
	}
	switch f - 9 {
	case 0, 4:
		goto E
	default:
		goto C
	}
N:
	m.StepsLeft = a - 1
	Fn13621(m, 3, 8443776, 1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
D:
	m.StepsLeft = a - 1
	Fn13621(m, 3, 8443670, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
G:
	F = l1 + 12
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(F)))
	if n != 0 {
		goto P
	}
Q:
	if n != 0 {
		goto R
	}
	if l3 != 0 {
		goto S
	}
	H = l1 + 12
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(H)))
	if p != 0 {
		goto U
	}
V:
	if base.B2i32(p != 0) == 0 {
		goto b
	}
W:
	goto h
F:
	B = 0
	ab = m.G0
	i = ab - 16
	m.G0 = i
	m.StepsLeft = a - 1
	ac = Fn14280(m, l2, i+15)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		e = B
		goto f
	}
	j = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(i)+15)))
	if ae != j {
		e = j
		goto f
	}
	C = l1 + 12
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(C)))
	if k != 0 {
		goto Y
	}
Z:
	if k != 0 {
		s = 8443616
		goto l
	}
	if l3 == 0 {
		e = j
		goto f
	}
	D = 8443563
	ag = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if ag == 14 {
		s = D
		goto l
	}
	E = l3
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(E)+24))
	if l != 0 {
		goto ab
	}
ac:
	if base.B2i32(l != 0) == 0 {
		e = j
		goto f
	}
	s = D
l:
	m.StepsLeft = a - 1
	Fn13621(m, 3, s, 1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 0
f:
	m.G0 = i + 16
	if e != 0 {
		goto b
	}
	K = B
	goto k
Y:
	af = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if af != 1 {
		C = k + 24
		goto X
	}
	goto Z
ab:
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ah != 14 {
		E = l
		goto aa
	}
	goto ac
P:
	aj = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if aj != 14 {
		F = n + 24
		goto O
	}
	goto Q
R:
	m.StepsLeft = a - 1
	Fn13621(m, 3, 8690358, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
S:
	G = l3
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(G)+28))
	if o != 0 {
		goto ae
	}
af:
	if o != 0 {
		goto W
	}
	goto b
ae:
	al = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if al != 1 {
		G = o
		goto ad
	}
	goto af
U:
	am = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if am != 1 {
		H = p + 24
		goto T
	}
	goto V
I:
	an = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if an != 1 {
		I = q + 24
		goto H
	}
	goto J
K:
	m.StepsLeft = a - 1
	Fn13621(m, 3, 8443616, 1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
L:
	J = l3
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(J)+24))
	if r != 0 {
		goto ah
	}
ai:
	if base.B2i32(r != 0) == 0 {
		goto b
	}
	goto M
ah:
	aq = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if aq != 14 {
		J = r
		goto ag
	}
	goto ai
s:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L != 0 {
		N = L
		goto t
	}
	goto i
	goto i
}
func Fn14591(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, C, D, E, n, o, p, F, G, H, i, q, r, s int32
	var I, J, K, t, L, N, u, O, P, j, k, Q, d, e, R, S int32
	var T, g, U, V, f, W, v, w, x, y, X, Y, l, Z, h, aa int32
	var z int32
	_ = O
	A = m.G0
	b = A - 96
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	m.StepsLeft = c - 1
	D = Fn728(m, B, 9027433, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = n - 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		u = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if L == i {
		u = t
		goto d
	}
	m.StepsLeft = c - 1
	Fn13622(m, 4, 1)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	m.StepsLeft = c - 1
	Fn4523(m, 0, 8840991, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8805
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	m.StepsLeft = c - 1
	O = Fn14586(m, b+48, o, i, u)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	h = Z
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&64 != 0 {
		goto j
	}
	z = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	m.StepsLeft = c - 1
	Fn4523(m, 0, 8840991, b+16)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	k = 0
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(j+Q)+16)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d == k {
		h = k
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(R) <= uint32(e) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1 {
		goto e
	}
	m.StepsLeft = c - 1
	g = Fn5037(m, d, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -513
	l = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	h = l
	goto c
l:
	h = d
	goto c
e:
	m.StepsLeft = c - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(v) {
		goto m
	}
	w = v
n:
	x = w + 1
	if x != 0 {
		goto o
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		l = f
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y - 1
	l = f
	goto f
m:
	w = e
	goto n
o:
	y = 16
	base.MemoryCopy(m, f+y, d+y, x)
	goto p
j:
	z = 6
	goto k
}
func Fn15124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, e, p, k, Q, q, R, S, r, l, T, s, U, V, W int32
	var X, i, t, j, n, u, v, Y, Z, w, x, aa, ab, ac, y, ad int32
	var z, ae, A, B, C, af, f, h, D, E, F, ag, G, H, ah, I int32
	var ai, g, J, aj, K, o, ak, al, L, am, an, N, ao, O, ap, aq int32
	var d int32
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	k = Fn14983(m, e, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		d = k
		goto a
	}
	q = c + 12
	m.StepsLeft = b - 1
	R = Fn14999(m, e, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		d = r
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn14999(m, e, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		d = s
		goto a
	}
	switch R {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = 8
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		d = t
		goto a
	}
	if 63 < uint32(l) {
		goto g
	}
	j = int32(uint32(l) >> 4)
	n = j + 1
	if uint32(l4) < uint32(i*n) {
		goto h
	}
	u = 0
	v = c + 12
	m.StepsLeft = b - 1
	Y = Fn14913(m, p, 4, u, i, u, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		d = w
		goto a
	}
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ab = Fn14913(m, p, 4, x, aa, x, v)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ab
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		d = y
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	z = Fn14991(m, e, ad*n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z != 0 {
		d = 8
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn14993(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aq
	goto a
f:
	m.StepsLeft = b - 1
	W = Fn14986(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = W
	goto d
e:
	m.StepsLeft = b - 1
	U = Fn14982(m, e, c+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = U
	goto d
g:
	d = 8
	goto a
h:
	d = 8
	goto a
i:
	B = l & 15
	C = 1
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = af
	h = 0
	D = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 0 {
		g = E
		goto c
	}
	F = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	G = ag | E<<8
	if j == F {
		g = G
		goto c
	}
	H = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	I = ah | G<<8
	if j == H {
		g = I
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	g = ai | I<<8
c:
	if g == -1 {
		goto l
	}
	K = 8
	o = int32(uint32(g) >> (uint(B+C) % 32))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(ak) <= uint32(o) {
		d = K
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(al+h))) = o
	L = g & (int32(2)<<(uint(B)%32) - C)
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+o*20)))
	if uint32(an) <= uint32(L) {
		d = K
		goto a
	}
	N = L
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+h))) = N
	O = D - 1
	if O != 0 {
		f = f + n
		h = h + 4
		D = O
		goto k
	}
	goto j
l:
	J = 65535
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+h))) = J
	N = J
	goto m
}
func Fn15169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var K, q, r, ap, e, L, s, f, N, k, g, c, t, u, v, aq int32
	var w, O, P, x, y, Q, h, z, R, S, T, U, l, V, A, B int32
	var ar, W, X, C, Y, Z, n, i, d, D, E, F, as, G, aa, ab int32
	var H, I, ac, j, J, ad, ae int32
	var af, o, ag, ah, at, ai, aj, ak, p, al, am, au, an, ao int64
	_, _ = ap, ar
	if uint32(l1) < uint32(l0) {
	} else {
		K = 3
		q = *(*int32)(unsafe.Add(a, uint32(l4+l2<<(uint(K)%32))))
		r = *(*int32)(unsafe.Add(a, uint32(l4+l3<<(uint(K)%32))))
		ap = base.B2i32(r < q)
		if r < q {
			e = l2
		} else {
			e = l3
		}
		L = e << 3
		s = *(*int32)(unsafe.Add(a, uint32(l5+L)))
		if r < q {
			f = l3
		} else {
			f = l2
		}
		N = f << 3
		k = *(*int32)(unsafe.Add(a, uint32(l5+N)))
		g = *(*int32)(unsafe.Add(a, uint32(l4+L)))
		c = *(*int32)(unsafe.Add(a, uint32(N+l4)))
		if base.B2i32(g == c)&base.B2i32(s != k) == 0 {
			if c != g {
				t = s - k
				u = g - c
				v = 0
				af = base.I64_extend_i32_s(u)
				aq = base.B2i32(u < v)
				if u < v {
					o = 0 - af
				} else {
					o = af
				}
				if o == 0 {
					w = 2147483647
				} else {
					ag = base.I64_extend_i32_s(t)
					if t < 0 {
						ah = 0 - ag
					} else {
						ah = ag
					}
					at = base.I64_div_u_s(ah<<16+int64(uint64(o)>>1), o)
					w = base.I32_wrap_i64(at)
				}
				if base.B2i32(t < 0)^aq != 0 {
					O = v - w
				} else {
					O = w
				}
				ai = base.I64_extend_i32_s(O)
			} else {
				ai = 0
			}
			P = l0 << 3
			x = P + l5
			y = l4 + P
			Q = l1 - l0 + 1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = *(*int32)(unsafe.Add(a, uint32(y)))
				if h <= c {
					z = h + (k - c)
				} else {
					if g <= h {
						z = h + (s - g)
					} else {
						aj = ai * base.I64_extend_i32_s(h-c)
						z = k + base.I32_wrap_i64(int64(uint64(aj+aj>>63+32768)>>16))
					}
				}
				*(*int32)(unsafe.Add(a, uint32(x))) = z
				R = 8
				S = Q - 1
				if S != 0 {
					x = x + R
					y = y + R
					Q = S
					continue
				}
				break
				break
			}
		} else {
		}
		T = 4
		U = l5 + T
		l = l4 + T
		V = 3
		A = *(*int32)(unsafe.Add(a, uint32(l+f<<(uint(V)%32))))
		B = *(*int32)(unsafe.Add(a, uint32(l+e<<(uint(V)%32))))
		ar = base.B2i32(B < A)
		if B < A {
			W = f
		} else {
			W = e
		}
		X = W << 3
		C = *(*int32)(unsafe.Add(a, uint32(U+X)))
		if B < A {
			Y = e
		} else {
			Y = f
		}
		Z = Y << 3
		n = *(*int32)(unsafe.Add(a, uint32(U+Z)))
		i = *(*int32)(unsafe.Add(a, uint32(l+X)))
		d = *(*int32)(unsafe.Add(a, uint32(l+Z)))
		if base.B2i32(i == d)&base.B2i32(C != n) != 0 {
		} else {
			if d != i {
				D = C - n
				E = i - d
				F = 0
				ak = base.I64_extend_i32_s(E)
				as = base.B2i32(E < F)
				if E < F {
					p = 0 - ak
				} else {
					p = ak
				}
				if p == 0 {
					G = 2147483647
				} else {
					al = base.I64_extend_i32_s(D)
					if D < 0 {
						am = 0 - al
					} else {
						am = al
					}
					au = base.I64_div_u_s(am<<16+int64(uint64(p)>>1), p)
					G = base.I32_wrap_i64(au)
				}
				if base.B2i32(D < 0)^as != 0 {
					aa = F - G
				} else {
					aa = G
				}
				an = base.I64_extend_i32_s(aa)
			} else {
				an = 0
			}
			ab = l0<<3 | 4
			H = ab + l5
			I = l4 + ab
			ac = l1 - l0 + 1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				j = *(*int32)(unsafe.Add(a, uint32(I)))
				if j <= d {
					J = j + (n - d)
				} else {
					if i <= j {
						J = j + (C - i)
					} else {
						ao = an * base.I64_extend_i32_s(j-d)
						J = n + base.I32_wrap_i64(int64(uint64(ao+ao>>63+32768)>>16))
					}
				}
				*(*int32)(unsafe.Add(a, uint32(H))) = J
				ad = 8
				ae = ac - 1
				if ae != 0 {
					H = H + ad
					I = I + ad
					ac = ae
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn15468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, d, c, q, h, a8, a9, V, aq, ar, W, X, ba, r, bb, as int32
	var at, bc, s, au, y, bd, Y, Z, av, be, aw, ax, bf, z, ay, az int32
	var bg, A, t, bh, aA, f, aB, k, bi, bj, aC, bk, bl, bm, bn, bo int32
	var B, e, C, u, D, aD, aa, bp, E, aE, F, l, i, v, ab, ac int32
	var aF, G, H, aG, I, J, K, aH, aI, ad, aJ, g, aK, n, bq, aL int32
	var o, L, aM, ae, br, N, aN, O, p, j, w, af, ag, aO, P, Q int32
	var aP, R, S, T, aQ, aR, ah, aS, x, aT, ai, aj, ak, aU, aV, al int32
	var U, am, an, aW, aX, ao, aY, aZ, a0, a1, a2, a3, bs, a4, a5, bt int32
	var bu, bv, a6, ap int32
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l1 + q<<3
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 == 0 {
		goto s
	}
	av = 0
	m.StepsLeft = b - 1
	Fn15466(m, c)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av < be {
		t = av
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw - 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aw
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 3
	if uint32(bf) <= uint32(z) {
		A = ay
		goto c
	}
	az = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch bg - 9 {
	case 0, 23:
		t = ax
		goto e
	case 1, 4:
		goto u
	default:
		z = az
		goto t
	case 17:
		A = ay
		goto c
	case 50:
		goto v
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return ap
w:
	ap = l2
	goto f
k:
	aB = aA - f
	k = aB - 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	switch bi {
	case 0, 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
a:
	a6 = q + 1
	if a6 != l2 {
		q = a6
		goto r
	}
	goto w
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < a9 {
		goto l
	}
	V = 3
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ar) <= uint32(aq) {
		r = V
		goto b
	}
	W = aq
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch ba - 9 {
	case 0, 23:
		goto D
	case 1, 4:
		goto E
	default:
	case 17:
		r = V
		goto b
	case 50:
		goto F
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1 < bb {
		ap = q
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = as - 1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = as
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 3
	if uint32(bc) <= uint32(s) {
		goto H
	}
	y = s + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bd - 10 {
	case 0, 3:
		goto I
	default:
		s = y
		goto G
	case 16:
		Y = y
		Z = au
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	goto l
F:
	r = 1
	goto b
E:
	r = 2
	goto b
D:
	if X != ar {
		W = X
		goto C
	}
	r = V
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	aA = Y
	f = at
	goto k
I:
	Y = y
	Z = 2
	goto g
H:
	Y = s
	Z = au
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	if t == 0 {
		ap = q
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bh
	f = t
	goto k
e:
	goto J
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	t = ax
	goto e
v:
	A = 1
	goto c
u:
	A = 2
	goto c
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a5 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto a
A:
	if k == 4 {
		goto L
	}
	a4 = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(base.B2i32(a4 == 0))
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	B = d + 12
	e = k + f
	C = 10
	u = 0
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(e) <= uint32(D) {
		g = u
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch aD - 43 {
	case 0, 2:
		goto N
	default:
		E = D
		aE = 1
	}
O:
	F = base.I32_div_u_s(int32(2147483647), C)
	if uint32(e) <= uint32(E) {
		goto P
	}
	l = E
	i = u
	v = u
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ab {
	case 0, 9, 10, 12, 13, 32:
		I = l
		J = i
		K = v
		goto i
	default:
	}
	if base.I32_extend8_s(ab) < 0 {
		I = l
		J = i
		K = v
		goto i
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ab)+uint32(_consts[83]))))
	if uint32(C) <= uint32(ac) {
		I = l
		J = i
		K = v
		goto i
	}
	aF = 1
	if F < i {
		G = aF
		H = i
		goto m
	}
	if i == F {
		goto R
	}
S:
	G = v
	H = C*i + ac
m:
	aG = l + 1
	if aG != e {
		l = aG
		i = H
		v = G
		goto Q
	}
	I = e
	J = H
	K = G
i:
	if K&255 != 0 {
		goto T
	}
	aH = J
U:
	aI = I
	ad = aH
V:
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aE != 0 {
		goto W
	}
	aJ = 0 - ad
X:
	g = aJ
h:
	aK = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == f {
		ak = aK
		goto n
	}
	if uint32(e) <= uint32(n) {
		ai = n
		aj = g
		goto o
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bq != 35 {
		ai = n
		aj = g
		goto o
	}
	aL = n + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	o = 0
	if uint32(g-37) < 4294967261 {
		x = o
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(e) <= uint32(L) {
		x = o
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch aM - 43 {
	case 0, 2:
		goto Y
	default:
		N = L
		aN = 1
	}
Z:
	O = base.I32_div_u_s(int32(2147483647), g)
	if uint32(e) <= uint32(N) {
		goto aa
	}
	p = N
	j = o
	w = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch af {
	case 0, 9, 10, 12, 13, 32:
		R = p
		S = j
		T = w
		goto j
	default:
	}
	if base.I32_extend8_s(af) < 0 {
		R = p
		S = j
		T = w
		goto j
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(af)+uint32(_consts[83]))))
	if uint32(g) <= uint32(ag) {
		R = p
		S = j
		T = w
		goto j
	}
	aO = 1
	if O < j {
		P = aO
		Q = j
		goto p
	}
	if j == O {
		goto ac
	}
ad:
	P = w
	Q = g*j + ag
p:
	aP = p + 1
	if aP != e {
		p = aP
		j = Q
		w = P
		goto ab
	}
	R = e
	S = Q
	T = P
j:
	if T&255 != 0 {
		goto ae
	}
	aQ = S
af:
	aR = R
	ah = aQ
ag:
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aN != 0 {
		goto ah
	}
	aS = 0 - ah
ai:
	x = aS
d:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aL == aT {
		ak = aK
		goto n
	}
	ai = aT
	aj = x
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	ak = aj
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	goto a
y:
	m.StepsLeft = b - 1
	bo = Fn15435(m, d+8, k+f, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bo
	goto a
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aC = Fn14955(m, bj, aB, d+4)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bl != 0 {
		goto a
	}
	if k != 0 {
		goto aj
	}
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+k))) = uint8(bn)
	goto a
q:
	m.StepsLeft = b
	return 0
aj:
	base.MemoryCopy(m, aC, f, k)
	goto ak
N:
	aa = D + 1
	if aa == e {
		g = u
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	switch bp - 43 {
	case 0, 2:
		g = u
		goto h
	default:
		E = aa
		aE = base.B2i32(aD != 45)
		goto O
	}
P:
	aI = E
	ad = 0
	goto V
R:
	if C*F^2147483647 < ac {
		G = aF
		H = F
		goto m
	}
	goto S
T:
	aH = 2147483647
	goto U
W:
	aJ = ad
	goto X
Y:
	ae = L + 1
	if ae == e {
		x = o
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	switch br - 43 {
	case 0, 2:
		x = o
		goto d
	default:
		N = ae
		aN = base.B2i32(aM != 45)
		goto Z
	}
aa:
	aR = N
	ah = 0
	goto ag
ac:
	if g*O^2147483647 < ag {
		P = aO
		Q = O
		goto p
	}
	goto ad
ae:
	aQ = 2147483647
	goto af
ah:
	aS = ah
	goto ai
L:
	aU = 8667596
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aV == 0 {
		goto al
	}
	al = f + 1
	U = aU
	am = 3
	an = aV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if base.B2i32(am == aW)|(base.B2i32(an != aX)|base.B2i32(aX == aW)) != 0 {
		a0 = U
		a1 = an
		goto an
	}
	ao = 1
	aY = U + ao
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aZ != 0 {
		al = al + ao
		U = aY
		am = am - ao
		an = aZ
		goto am
	}
	a0 = aY
	a1 = 0
an:
	a2 = a0
	a3 = a1
ao:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = a3 - bs
	goto M
al:
	a2 = aU
	a3 = 0
	goto ao
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bu = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, f, k, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bu
	goto a
}
func Fn15491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D, E int32
	var b, F, G, H, I, J, K int64
	c = l2
	d = 0
	base.MemoryFill(m, l0, d, int32(656))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1 + 24
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if c != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+68)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
		F = *(*int64)(unsafe.Add(a, _consts[84]))
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = F
		*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(n)
		*(*uint16)(unsafe.Add(a, uint32(l0)+45)) = uint16(l)
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = l1 + 1508
		o = *(*int32)(unsafe.Add(a, uint32(l1)+1348))
		*(*int32)(unsafe.Add(a, uint32(l0)+604)) = o
		p = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
		*(*int32)(unsafe.Add(a, uint32(l0)+584)) = p
		q = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
		*(*int32)(unsafe.Add(a, uint32(l0)+580)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l1)+1472))
		*(*int32)(unsafe.Add(a, uint32(l0)+588)) = r
		s = *(*int32)(unsafe.Add(a, uint32(l1)+1468))
		*(*int32)(unsafe.Add(a, uint32(l0)+644)) = s
		t = *(*int32)(unsafe.Add(a, uint32(l1)+1364))
		*(*int32)(unsafe.Add(a, uint32(l0)+556)) = t
		u = *(*int32)(unsafe.Add(a, uint32(l1)+1368))
		G = *(*int64)(unsafe.Add(a, uint32(l1)+1372))
		*(*int64)(unsafe.Add(a, uint32(l0)+612)) = G
		*(*int32)(unsafe.Add(a, uint32(l0)+572)) = u
		H = *(*int64)(unsafe.Add(a, uint32(l1)+1496))
		*(*int64)(unsafe.Add(a, uint32(l0)+648)) = H
		v = *(*int32)(unsafe.Add(a, uint32(l1)+1360))
		*(*int32)(unsafe.Add(a, uint32(l0)+608)) = v
		return
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	I = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = I
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = A
	J = *(*int64)(unsafe.Add(a, uint32(l1)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+556)) = J
	B = *(*int32)(unsafe.Add(a, uint32(l1)+744))
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+736))
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = l1 + 584
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = e + 3100
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+593)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+548)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = E
	K = *(*int64)(unsafe.Add(a, uint32(l1)+772))
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = K
	return
}
func Fn15603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, z, g, ak, al, am, A, k, h, B, l, C, e, D, E int32
	var an, ao, n, ap, aq, o, F, G, H, I, p, J, K, ar, L, N int32
	var O, P, i, Q, as, at, R, au, av, j, f, q, S, aw, ax, ay int32
	var T, r, U, s, t, u, V, W, X, Y, Z, aa, v, ab, c, d int32
	var ac, ad, w, ae, af, x, ag, ah, ai int32
	y = 0
	aj = m.G0
	z = 16
	g = aj - z
	m.G0 = g
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = ak<<(uint(z)%32) | al<<24 | am<<8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	h = A | k
	if h != 0 {
		goto a
	}
	i = 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	if uint32(i) <= uint32(Q) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	R = Fn14966(m, l2, 4, Q, i, at, g+12)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if av != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = R
f:
	if h != 0 {
		goto g
	}
	ah = j
h:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = j
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return ai
a:
	B = 3
	l = k & B
	C = l1 + 7
	if uint32(B) <= uint32(k|A-1) {
		goto j
	}
	H = C
	I = y
k:
	p = H
	J = I
	K = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = 1
	N = J + ar + L
	O = K - L
	if O != 0 {
		p = p + 4
		J = N
		K = O
		goto l
	}
	P = N
m:
	i = P + 1
	goto b
j:
	e = C
	D = y
	E = h - l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	n = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = an + (ao + (ap + (D + aq))) + n
	F = e + 16
	G = E - n
	if G != 0 {
		e = F
		D = o
		E = G
		goto n
	}
	if l == 0 {
		P = o
		goto m
	}
	H = F
	I = o
	goto k
e:
	ai = 0
	goto i
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = as
	goto f
d:
	m.StepsLeft = b
	return 0
g:
	f = l1
	q = j
	S = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	T = aw | (ax<<8 | ay<<16)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	U = r + 1
	s = U & 7
	if s != 0 {
		goto p
	}
	aa = T
	v = q
	ab = U
q:
	if 7 <= uint32(r) {
		goto r
	}
	x = v
s:
	ag = S - 1
	if ag != 0 {
		f = f + 4
		q = x
		S = ag
		goto o
	}
	ah = x
	goto h
p:
	t = T
	u = q
	V = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	W = u + 4
	X = 1
	Y = t + X
	Z = V - X
	if Z != 0 {
		t = Y
		u = W
		V = Z
		goto t
	}
	aa = Y
	v = W
	ab = r - s + 1
	goto q
r:
	c = aa
	d = v
	ac = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + ad
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	w = 8
	*(*int32)(unsafe.Add(a, uint32(d+w))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(d+ad))) = c + 1
	ae = d + 32
	af = ac - w
	if af != 0 {
		c = c + w
		d = ae
		ac = af
		goto u
	}
	x = ae
	goto s
}
func Fn15678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, F, k, Y, G, H, Z, e, aa, c, t, I, f, J, l, g int32
	var u, K, n, L, v, N, ab, ac, O, ad, w, P, Q, R, x, o int32
	var p, h, ae, y, S, af, ag, ah, ai, T, z, q, i, A, r, B int32
	var U, aj, ak, al, C, V, s, D, E, am, an, ao, W, X, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == 0 {
		goto b
	}
	k = 3
	if l3|l4 < 0 {
		d = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	if uint32(Y) < uint32(l3+H) {
		d = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(Z) < uint32(l4+e) {
		d = k
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	c = aa * H
	if uint32(l2) < uint32(l1+int32(uint32(c+7)>>3)*e) {
		d = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = F + t*l4 + int32(uint32(l3)>>3)
	f = l3 & 7
	if f == 0 {
		goto c
	}
	if e == 0 {
		goto b
	}
	J = 8
	l = l1
	g = I
	u = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if uint32(c) < uint32(J) {
		goto e
	}
	n = 0
	L = K
	v = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = n + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	O = L | ac
	ad = ab | int32(uint32(O)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ad)
	w = n + 1
	P = 8
	Q = v - P
	R = O << (uint(P) % 32)
	if 15 < v {
		n = w
		L = R
		v = Q
		goto f
	}
	x = R
	o = Q
	p = w + l
	h = w + g
g:
	if o <= 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	y = ae&int32(base.Ui32(int32(65280))>>(uint(o)%32)) | x
	S = p + 1
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = af | int32(uint32(y)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	if J-f < o {
		goto j
	}
k:
	T = 1
	if T < u {
		l = S
		g = g + t
		u = u - T
		goto d
	}
b:
	d = 0
a:
	m.StepsLeft = b
	return d
c:
	z = 0
	if e == z {
		d = z
		goto a
	}
	q = l1
	i = I
	A = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < 8 {
		goto m
	}
	r = 0
	B = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = r + i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	al = aj | ak
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(al)
	C = r + 1
	V = B - 8
	if 15 < B {
		r = C
		B = V
		goto n
	}
	s = C + q
	D = V
	E = C + i
o:
	if 0 < D {
		goto p
	}
	W = s
q:
	X = 1
	if X < A {
		q = W
		i = i + t
		A = A - X
		goto l
	}
	d = z
	goto a
e:
	x = K
	o = c
	p = l
	h = g
	goto g
h:
	y = x
	S = p
	goto i
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ai = ah | int32(uint32(y<<8)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ai)
	goto k
m:
	s = q
	D = c
	E = i
	goto o
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = am | an&int32(base.Ui32(int32(65280))>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ao)
	W = s + 1
	goto q
}
func Fn16068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, e, c, p, v, d, f, w, j, x, y, z, k, l, K, L int32
	var N, O, P, Q, n, A, g, q, B, r, R, C, S, D, E, T int32
	var F, o, s, G, h, t, u, H, I, i, b int32
	J = m.G0
	e = J - 16
	m.G0 = e
	c = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	p = c & 255
	if 0 <= c {
		goto e
	}
	if uint32(c) <= 4294967255 {
		goto f
	}
	A = -1
	if base.B2i32(base.B2i32(c != -40)&base.B2i32(uint32(c) < 4294967263) == 0)&base.B2i32(25 < uint32((c+32)&255)) != 0 {
		b = A
		goto a
	}
	if uint32(l3) < 2 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	q = 255
	if base.B2i32(78 <= uint32((g-49)&q))&base.B2i32(109 < uint32((g+111)&q))|base.B2i32(c == -38)&base.B2i32(uint32((g+95)&q) < 51) != 0 {
		b = A
		goto a
	}
	if uint32(g) < 145 {
		goto h
	}
	B = -67
i:
	r = B + g
	R = base.B2i32(93 < uint32(r&255))
	if 93 < uint32(r&255) {
		goto j
	}
	C = 33
k:
	S = C + r
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(S)
	if uint32(c) < 4294967264 {
		goto l
	}
	D = 105
m:
	E = 33
	T = c<<1 + D + R + E
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(T)
	F = e + 14
	o = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	s = 255
	if base.B2i32(uint32((o-74)&s) < 52)|base.B2i32(uint32((o-E)&s) < 12)|base.B2i32(uint32((o-48)&s) <= 24) == 0 {
		goto n
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if 93 < uint32((G-33)&255) {
		goto o
	}
	h = o*94 + G
	if uint32(h) <= 4544 {
		goto p
	}
	if 6988 < uint32(h) {
		goto q
	}
	if 6894 < uint32(h) {
		goto r
	}
	t = 22407168
	u = -9090
d:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u+(t+h<<1)))))
	if H == 65533 {
		I = -1
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	I = 2
s:
	i = I
b:
	b = i
a:
	m.G0 = e + 16
	return b
e:
	if c == 92 {
		goto t
	}
	v = p
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	b = 1
	goto a
t:
	v = 8361
	goto u
f:
	d = -1
	if 79 < uint32((c+124)&255) {
		b = d
		goto a
	}
	if uint32(l3) < 2 {
		goto v
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	w = 255
	if base.B2i32(62 <= uint32((f-65)&w))&base.B2i32(125 < uint32((f+127)&w)) != 0 {
		b = d
		goto a
	}
	j = int32(uint32(p)>>2) & 31
	if 19 < uint32(j-1) {
		b = d
		goto a
	}
	x = int32(uint32(p<<8|f) >> 5)
	if int32(1)<<(uint(x)%32)&1023212796 == 0 {
		b = d
		goto a
	}
	y = int32(1) << (uint(f) % 32)
	if y&1073479678 == 0 {
		b = d
		goto a
	}
	z = 31
	k = f & z
	l = x & z
	if j == 1 {
		goto w
	}
	if l == 2 {
		goto x
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[88]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))))
	n = O + (P+Q*21)*28 + 43416
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = 2
	goto a
v:
	b = -2
	goto a
w:
	if l == 2 {
		goto y
	}
	if k != 1 {
		b = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))))
	n = L + 12592
	goto c
y:
	if y&-1178833 != 0 {
		b = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))))
	n = K + 12592
	goto c
x:
	if k != 1 {
		b = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))))
	n = N + 12592
	goto c
g:
	b = -2
	goto a
h:
	B = -49
	goto i
j:
	C = -61
	goto k
l:
	D = 78
	goto m
n:
	i = -1
	goto b
o:
	i = -1
	goto b
p:
	if !(4250 <= uint32(h)) {
		t = 22404928
		u = -6270
		goto d
	}
	i = -1
	goto b
q:
	t = 22411872
	u = -13978
	goto d
r:
	i = -1
	goto b
}
func Fn16316(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, O, w, d, c, P, x, Q, y, R, z, A, S, B, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, C, ad, D, p, ae, i, q, af int32
	var ag, ah, r, j, f, ai, aj, E, F, G, H, ak, al, s, I, am int32
	var an, g, ao, ap, t, aq, k, ar, as, l, n, u, at, h, o, v int32
	var au, av, aw, J, ax, K, L, ay, N int32
	e = 0
	O = m.G0
	w = 16
	d = O - w
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn5044(m, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	H = -1
g:
	s = H
d:
	if s == 0 {
		goto h
	}
	N = e
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return N
c:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = -1
	goto d
b:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		s = -1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	x = Fn16104(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	if x != 0 {
		goto c
	}
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn16104(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y < 0 {
		z = -1
		goto k
	}
	if y&128 != 0 {
		goto j
	}
	z = 0
k:
	if z != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn16312(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = A
	if A == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn16312(m, l0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	if B == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	V = Fn15752(m, 4, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Z = Fn15752(m, X<<2, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn5044(m, ab*ac<<2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	if C == 0 {
		goto b
	}
	D = e
	p = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if !(p < ae) {
		*(*int32)(unsafe.Add(b, uint32(d+12))) = c
		H = 0
		goto g
	}
	i = 0
	q = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i < af {
		goto n
	}
	D = q
	p = p + 1
	goto l
o:
	i = i + 8
	q = f
	goto m
n:
	m.StepsLeft = a - 1
	ag = Fn16104(m, l0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = i
	j = 7
	f = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == -1 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r < ai {
		goto q
	}
	F = f
r:
	G = 1
	r = r + G
	j = j - G
	f = F
	goto p
q:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = 1
	*(*int32)(unsafe.Add(b, uint32(aj+f<<2))) = int32(uint32(ag)>>(uint(j)%32)) & E
	F = f + E
	goto r
h:
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	am = *(*int32)(unsafe.Add(b, uint32(I)+4))
	an = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.StepsLeft = a - 1
	g = Fn15760(m, am, an)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	t = 255
	m.StepsLeft = a - 1
	aq = Fn15769(m, g, t, t, t, 0)
	b = m.M
	a = m.StepsLeft
	k = 0
	m.StepsLeft = a - 1
	ar = Fn15769(m, g, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	as = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = as
	n = e
	u = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if at <= n {
		K = l
		L = g
		goto e
	}
	h = 0
	o = l
	v = u << 2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if h < au {
		goto v
	}
	l = o
	n = n + 1
	u = h + u
	goto t
e:
	m.StepsLeft = a - 1
	Fn16314(m, K)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = L
	goto i
s:
	ap = *(*int32)(unsafe.Add(b, uint32(d)+12))
	K = ap
	L = 0
	goto e
v:
	av = *(*int32)(unsafe.Add(b, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(b, uint32(av+v)))
	if aw == 1 {
		goto w
	}
	J = ar
x:
	m.StepsLeft = a - 1
	Fn15774(m, g, h, n, J)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = h + 1
	o = ax
	v = v + 4
	goto u
w:
	J = aq
	goto x
}
func Fn16405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aJ, ab, aK, L, e, aL, aM, q, aN, ac, ad, N, O, ae, af int32
	var aO, aP, ag, r, ah, s, ai, aj, P, ak, aQ, d, t, aR, Q, u int32
	var aS, al, am, R, S, an, ao, aT, aU, ap, v, aq, w, ar, aV, aW int32
	var T, as, aX, at, au, av, x, y, z, A, B, aY, U, aZ, aw, c int32
	var k, a0, a1, f, C, a2, a3, V, D, a4, a5, a6, a7, E, F, G int32
	var H, ax, a8, l, ay, az, aA, aB, g, h, i, n, o, a9, ba, bb int32
	var aC, bc, aD, bd, aE, be, aF, W, X, p, aG, I, J, K, Y, Z int32
	var aH, bf, aa, bg, aI, bh int32
	j = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aJ != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aQ + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn691(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(aZ-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = k
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	if a1 != 0 {
		goto d
	}
	f = 0
	C = 5156
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 <= f {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	if a3 != 0 {
		goto p
	}
	D = k + C
	a4 = *(*int32)(unsafe.Add(a, uint32(D+1044)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-5140)))
	E = a4
	F = a5
	G = a6
	H = a7
q:
	ax = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if a8 == ax {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn690(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aX + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if q == e {
		d = e
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[91]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+N)))
	if aP != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aS&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, _consts[91]))
	T = aW
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+R)))
	if aU != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aV
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = Z - 16
	m.StepsLeft = b - 1
	Fn4700(m, aH)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = aI
	*(*int32)(unsafe.Add(a, uint32(Z-12))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa
	if aI&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = 0
	if ay < l {
		goto J
	}
	az = ay
K:
	aA = -1
	aB = c + 6200
	g = aB
	h = ax
	i = aA
	n = aA
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != az {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aB))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aG = X
P:
	Y = aG
	goto i
J:
	az = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if a9 != 0 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if h == ba {
		I = i
		J = n
		K = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aC = bb - G
	bc = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aD = bc - H
	bd = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aE = bd - F
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = be - E
	W = aC*aC + aD*aD + aE*aE + aF*aF
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aG = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	goto I
}
func Fn16406(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, ab, aL, L, e, aM, aN, q, aO, ac, ad, N, O, ae, af int32
	var aP, aQ, ag, r, ah, s, ai, aj, P, ak, aR, d, t, aS, Q, u int32
	var aT, al, am, R, S, an, ao, aU, aV, ap, v, aq, w, ar, aW, aX int32
	var T, as, aY, at, au, av, x, y, z, A, B, aZ, U, a0, aw, c int32
	var k, a1, a2, f, C, a3, a4, V, D, ax, a5, a6, a7, a8, E, F int32
	var G, H, ay, a9, l, az, aA, aB, aC, g, h, i, n, o, ba, bb int32
	var bc, aD, bd, aE, be, aF, bf, aG, W, X, p, aH, I, J, K, Y int32
	var Z, aI, bg, aa, bh, aJ, bi int32
	j = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 2 {
		goto j
	}
	L = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM == 8 {
		goto k
	}
	P = e
l:
	ak = 1
	if P == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	at = ak
	au = L
	av = aR + 16
n:
	x = 0
	y = at
	z = au
	A = av
	B = 3
b:
	m.StepsLeft = b - 1
	Fn691(m, B, y, A, x, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	m.StepsLeft = b
	return
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = 40
	c = *(*int32)(unsafe.Add(a, uint32(a0-aw)))
	k = *(*int32)(unsafe.Add(a, uint32(U-aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	if a2 != 0 {
		goto d
	}
	f = 0
	C = 4132
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 <= f {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	if a4 != 0 {
		goto p
	}
	D = k + C
	ax = 2068
	a5 = *(*int32)(unsafe.Add(a, uint32(D+ax)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D-ax)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D-3092)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D-4116)))
	E = a5
	F = a6
	G = a7
	H = a8
q:
	ay = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if a9 == ay {
		goto r
	}
	Y = G<<8 + H<<16 + F + E<<24
i:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = Y
	f = f + 1
	C = C + 4
	goto o
j:
	ab = 2
	m.StepsLeft = b - 1
	Fn690(m, ab, ab)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		x = j
		y = j
		z = j
		A = j
		B = 1
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	t = l0 - -64
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aS == 8 {
		goto s
	}
	T = d
t:
	as = 2
	if T == 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	at = as
	au = t
	av = aY + 16
	goto n
k:
	if e == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	q = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if q == e {
		d = e
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto w
	}
	ag = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(r == e)
	if r == e {
		s = ah
		goto f
	}
	if r != 0 {
		ag = r
		goto x
	}
	s = ah
f:
	ai = s
y:
	aj = *(*int32)(unsafe.Add(a, _consts[91]))
	if ai != 0 {
		d = aj
		goto e
	}
	P = aj
	goto l
v:
	d = 0
	goto e
w:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ac == 0 {
		goto z
	}
	ad = ac + 1
	N = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ad - 1
	ae = 0
	af = base.B2i32(O != ae)
	if O == ae {
		s = af
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+N)))
	if aQ != e {
		ad = O
		N = N + 4
		goto A
	}
	s = af
	goto f
z:
	ai = 0
	goto y
m:
	x = 18
	y = ak
	z = L
	A = j
	B = 9
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		U = Q
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if u == d {
		U = Q
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT&1 != 0 {
		goto B
	}
	ap = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(v == d)
	if v == d {
		w = aq
		goto g
	}
	if v != 0 {
		ap = v
		goto C
	}
	w = aq
g:
	ar = w
D:
	if ar != 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, _consts[91]))
	T = aX
	goto t
B:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto F
	}
	am = al + 1
	R = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = am - 1
	an = 0
	ao = base.B2i32(S != an)
	if S == an {
		w = ao
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+R)))
	if aV != d {
		am = S
		R = R + 4
		goto G
	}
	w = ao
	goto g
F:
	ar = 0
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	U = aW
	goto c
u:
	x = 18
	y = as
	z = t
	A = 0
	B = 9
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = Z - 32
	m.StepsLeft = b - 1
	Fn4700(m, aI)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(Z-24))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z-28))) = bh
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	if aJ&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
p:
	V = 255
	E = int32(uint32(f) >> 24)
	F = f & V
	G = int32(uint32(f)>>8) & V
	H = int32(uint32(f)>>16) & V
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = 0
	if az < l {
		goto J
	}
	aA = az
K:
	aB = -1
	aC = c + 6200
	g = aC
	h = ay
	i = aB
	n = aB
	o = 260100
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != aA {
		goto M
	}
	if i == -1 {
		goto N
	}
	X = i
O:
	p = X << 2
	*(*int32)(unsafe.Add(a, uint32(c+1040+p))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(c+16)))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(c+2064)))) = F
	*(*int32)(unsafe.Add(a, uint32(p+aC))) = E
	*(*int32)(unsafe.Add(a, uint32(p+(c+3088)))) = 0
	aH = X
P:
	Y = aH
	goto i
J:
	aA = l
	goto K
a:
	g = g + 4
	h = h + 1
	i = I
	n = J
	o = K
	goto L
M:
	ba = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if ba != 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if h == bb {
		I = i
		J = n
		K = o
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	aD = bc - G
	bd = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	aE = bd - H
	be = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	aF = be - F
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = bf - E
	W = aD*aD + aE*aE + aF*aF + aG*aG
	if o <= W {
		I = i
		J = n
		K = o
		goto a
	}
	if W != 0 {
		I = i
		J = h
		K = W
		goto a
	}
	Y = h
	goto i
Q:
	I = h
	J = n
	K = o
	goto a
N:
	if l == 256 {
		aH = n
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
	X = l
	goto O
H:
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	goto I
}
func Fn16453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ah, c, ai, J, aj, p, j, ak, al, q, am, K, L, w, x int32
	var N, O, an, ao, P, r, Q, s, R, ap, y, S, z, aq, ar, T int32
	var as, at, au, A, av, aw, U, ax, ay, B, V, az, aA, aB, aC, C int32
	var aD, aE, W, aF, aG, D, aH, X, Y, aI, aJ, e, f, g, h, i int32
	var aK, aL, E, aM, t, k, l, n, o, F, aN, Z, aa, G, ab, ac int32
	var H, aO, ad, ae, I, af, ag, u, v int32
	d = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 6 {
		goto k
	}
	p = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak == 8 {
		goto l
	}
	y = j
m:
	S = 1
	if y != 0 {
		goto n
	}
	e = 18
	f = p
	g = S
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn691(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	t = *(*int32)(unsafe.Add(a, uint32(aM-40)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(k != n)|base.B2i32(l != o) == 0 {
		goto p
	}
	if o < l {
		goto q
	}
	F = o
r:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = aN - 1
	if F < Z {
		goto s
	}
	aa = Z
t:
	if l < o {
		goto u
	}
	G = o
v:
	ab = 0
	if ab < G {
		goto w
	}
	ac = ab
x:
	if n < k {
		goto y
	}
	H = n
z:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ad = aO - 1
	if H < ad {
		goto A
	}
	ae = ad
B:
	if k < n {
		goto C
	}
	I = n
D:
	af = 0
	if af < I {
		goto E
	}
	ag = af
F:
	u = ac
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < u {
		goto f
	}
	v = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v <= ae {
		goto I
	}
	u = u + 1
	goto G
J:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aL
	goto e
k:
	J = 6
	m.StepsLeft = b - 1
	Fn690(m, J, J)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	A = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 4 {
		goto K
	}
	U = 3
	m.StepsLeft = b - 1
	ax = Fn715(m, A, c+24, U)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto h
	}
	e = 0
	f = A
	g = U
	h = d
	i = 9
	goto a
n:
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = 0
	f = p
	g = S
	h = au + 16
	i = 3
	goto a
c:
	z = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto L
	}
	T = 2
	m.StepsLeft = b - 1
	as = Fn715(m, z, c+28, T)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto g
	}
	e = 0
	f = z
	g = T
	h = d
	i = 9
	goto a
l:
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if q == j {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&1 != 0 {
		goto M
	}
	P = q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(r == j)
	if r == j {
		s = Q
		goto d
	}
	if r != 0 {
		P = r
		goto N
	}
	s = Q
d:
	R = s
O:
	if R != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	y = ap
	goto m
M:
	K = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if K == 0 {
		goto P
	}
	L = K + 1
	w = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = L - 1
	N = 0
	O = base.B2i32(x != N)
	if x == N {
		s = O
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+w)))
	if ao != j {
		L = x
		w = w + 4
		goto Q
	}
	s = O
	goto d
P:
	R = 0
	goto O
L:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	goto g
h:
	B = l0 + 96
	V = 4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if az == V {
		goto R
	}
	m.StepsLeft = b - 1
	aB = Fn715(m, B, c+20, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto i
	}
	e = 0
	f = B
	g = V
	h = d
	i = 9
	goto a
K:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	goto h
i:
	C = l0 + 112
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aD == 4 {
		goto S
	}
	W = 5
	m.StepsLeft = b - 1
	aF = Fn715(m, C, c+16, W)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto j
	}
	e = 0
	f = C
	g = W
	h = d
	i = 9
	goto a
R:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	goto i
j:
	D = l0 + 128
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aH == 4 {
		goto T
	}
	Y = 6
	m.StepsLeft = b - 1
	aI = Fn715(m, D, c+12, Y)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto J
	}
	e = 0
	f = D
	g = Y
	h = d
	i = 9
	goto a
S:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	goto j
T:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	E = X
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto o
f:
	goto U
p:
	m.StepsLeft = b - 1
	Fn15774(m, t, k, l, E)
	a = m.M
	b = m.StepsLeft
	goto f
q:
	F = l
	goto r
s:
	aa = F
	goto t
u:
	G = l
	goto v
w:
	ac = G
	goto x
y:
	H = k
	goto z
A:
	ae = H
	goto B
C:
	I = k
	goto D
E:
	ag = I
	goto F
I:
	m.StepsLeft = b - 1
	Fn15774(m, t, v, u, E)
	a = m.M
	b = m.StepsLeft
	v = v + 1
	goto H
}
func Fn16555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ak, al, am, g, h, i, an, ao, ap, cu, A, aq, B, ar, cv, C int32
	var as, D, E, at, au, av, aw, ax, ay, az, aA, aB, cw, F, aC, aD int32
	var G, aE, aF, aG, j, k, l, aH, aI, aJ, cx, H, aK, I, aL, cy int32
	var J, aM, K, L, aN, aO, aP, aQ, aR, aS, aT, aU, aV, cz, N, aW int32
	var aX, aY, aZ, a0, O, P, Q, cA, a1, a2, a3, a4, d, R, a5, a6 int32
	var a7, S, T, cB, a8, a9, U, ba, bb, e, f, bc, cC, V, cD, bd int32
	var cE, be, cF, bf, bg, bh, bi, bj, c, n, bk, bl, bm, bn, bo, o int32
	var p, q, bp, W, bq, br, bs, X, bt, bu, bv, bw, bx, Y, by, bz int32
	var bA, bB, bC, bD, bE, bF, cG, cH, bG, r, s, t, bH, bI, bJ, cI int32
	var Z, bK, aa, bL, cJ, ab, bM, bN, ac, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, cK, cL, bW, u, v, w, bX, ad, bY, bZ, b0, ae, b1, b2, b3 int32
	var b4, b5, af, b6, b7, b8, b9, ca, cb, cc, cd, cM, cN, ce, x, y int32
	var z, cf, cg, ch, cO, ag, ci, ah, cj, cP, ai, ck, cl, aj, cm, cn int32
	var co, cp, cq, cr, cs, ct, cQ, cR int32
	ak = 0
	al = l3 << 2
	am = l2 + l3<<3
	if l3 != 1 {
		goto d
	}
	ax = l0
	ay = l2
	az = am
	aA = ak
e:
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	cw = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = aB + cw
	aC = F + aA
	*(*int32)(unsafe.Add(a, uint32(ax))) = aC
	aD = base.B2i32(uint32(F) < uint32(aB)) | base.B2i32(uint32(aC) < uint32(F))
f:
	*(*int32)(unsafe.Add(a, uint32(l0+al))) = aD
	G = l2 + al
	aE = 0
	if l4 == aE {
		d = aE
		goto a
	}
	aF = l2 + l3*12
	aG = 0
	if l4 != 1 {
		goto g
	}
	aR = l5
	aS = G
	aT = aF
	aU = aG
h:
	aV = *(*int32)(unsafe.Add(a, uint32(aT)))
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = aV + cz
	aW = N + aU
	*(*int32)(unsafe.Add(a, uint32(aR))) = aW
	aX = base.B2i32(uint32(N) < uint32(aV)) | base.B2i32(uint32(aW) < uint32(N))
i:
	if aX == 0 {
		goto j
	}
	aY = 2
	aZ = l4 << (uint(aY) % 32)
	if l3 < l4 {
		goto k
	}
	a0 = l3
l:
	O = l2 + (aZ + l3<<(uint(aY)%32))
	P = l5 + aZ
	Q = l4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == a0 {
		bh = 1
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	a1 = 1
	a2 = cA + a1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	a3 = 4
	a4 = Q + a1
	if a2 == 0 {
		O = O + a3
		P = P + a3
		Q = a4
		goto m
	}
	d = a4
a:
	if base.B2i32(l5 == G)|base.B2i32(l3 <= d) != 0 {
		goto b
	}
	R = (l3 - d) & 3
	if R != 0 {
		goto o
	}
	U = d
p:
	if 4294967292 < uint32(d-l3) {
		goto b
	}
	ba = 2
	bb = U << (uint(ba) % 32)
	e = l2 + (bb + l3<<(uint(ba)%32))
	f = bb + l5
	bc = l3 - U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	V = 4
	cD = *(*int32)(unsafe.Add(a, uint32(e+V)))
	*(*int32)(unsafe.Add(a, uint32(f+V))) = cD
	bd = 8
	cE = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	*(*int32)(unsafe.Add(a, uint32(f+bd))) = cE
	be = 12
	cF = *(*int32)(unsafe.Add(a, uint32(e+be)))
	*(*int32)(unsafe.Add(a, uint32(f+be))) = cF
	bf = 16
	bg = bc - V
	if bg != 0 {
		e = e + bf
		f = f + bf
		bc = bg
		goto q
	}
b:
	bh = 0
n:
	bi = 2
	bj = l3 << (uint(bi) % 32)
	*(*int32)(unsafe.Add(a, uint32(l5+bj))) = bh
	c = l3 + 1
	n = bj
	bk = l3 + bi
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = bk - 1
	if bl <= 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	bn = *(*int32)(unsafe.Add(a, uint32(l5+n)))
	if bm == bn {
		n = n - 4
		bk = bl
		goto r
	}
	if uint32(bn) < uint32(bm) {
		goto c
	}
	bo = 0
	if c != 1 {
		goto s
	}
	bC = l1
	bD = l5
	bE = l0
	bF = bo
t:
	cG = *(*int32)(unsafe.Add(a, uint32(bD)))
	cH = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cG - cH - bF
u:
	bG = 0
	if c != 1 {
		goto v
	}
	bS = l0
	bT = l0
	bU = l5
	bV = bG
w:
	cK = *(*int32)(unsafe.Add(a, uint32(bU)))
	cL = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = cK + cL + bV
x:
	m.StepsLeft = b
	return -1
d:
	g = l0
	h = l2
	i = am
	an = l3 & -2
	ao = ak
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	A = ap + cu
	aq = ao + A
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	B = 4
	ar = *(*int32)(unsafe.Add(a, uint32(i+B)))
	cv = *(*int32)(unsafe.Add(a, uint32(h+B)))
	C = ar + cv
	as = C + (base.B2i32(uint32(A) < uint32(ap)) | base.B2i32(uint32(aq) < uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g+B))) = as
	D = base.B2i32(uint32(C) < uint32(ar)) | base.B2i32(uint32(as) < uint32(C))
	E = 8
	at = g + E
	au = i + E
	av = h + E
	aw = an - 2
	if aw != 0 {
		g = at
		h = av
		i = au
		an = aw
		ao = D
		goto y
	}
	if l3&1 == 0 {
		aD = D
		goto f
	}
	ax = at
	ay = av
	az = au
	aA = D
	goto e
g:
	j = l5
	k = G
	l = aF
	aH = l4 & -2
	aI = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	H = aJ + cx
	aK = aI + H
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	I = 4
	aL = *(*int32)(unsafe.Add(a, uint32(l+I)))
	cy = *(*int32)(unsafe.Add(a, uint32(k+I)))
	J = aL + cy
	aM = J + (base.B2i32(uint32(H) < uint32(aJ)) | base.B2i32(uint32(aK) < uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(j+I))) = aM
	K = base.B2i32(uint32(J) < uint32(aL)) | base.B2i32(uint32(aM) < uint32(J))
	L = 8
	aN = j + L
	aO = l + L
	aP = k + L
	aQ = aH - 2
	if aQ != 0 {
		j = aN
		k = aP
		l = aO
		aH = aQ
		aI = K
		goto z
	}
	if l4&1 == 0 {
		aX = K
		goto i
	}
	aR = aN
	aS = aP
	aT = aO
	aU = K
	goto h
j:
	d = l4
	goto a
k:
	a0 = l4
	goto l
o:
	a5 = 2
	a6 = d << (uint(a5) % 32)
	a7 = R
	S = l2 + (a6 + l3<<(uint(a5)%32))
	T = l5 + a6
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	a8 = 4
	a9 = a7 - 1
	if a9 != 0 {
		a7 = a9
		S = S + a8
		T = T + a8
		goto A
	}
	U = R + d
	goto p
c:
	bW = 0
	if c != 1 {
		goto B
	}
	ca = l1
	cb = l0
	cc = l5
	cd = bW
C:
	cM = *(*int32)(unsafe.Add(a, uint32(cb)))
	cN = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cM - cN - cd
D:
	ce = 0
	if c != 1 {
		goto E
	}
	cq = l0
	cr = l0
	cs = l5
	ct = ce
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	cR = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cQ + cR + ct
G:
	m.StepsLeft = b
	return 0
s:
	o = l1
	p = l5
	q = l0
	bp = c & -2
	W = bo
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = bq - br
	*(*int32)(unsafe.Add(a, uint32(o))) = bs - W
	X = 4
	bt = *(*int32)(unsafe.Add(a, uint32(p+X)))
	bu = *(*int32)(unsafe.Add(a, uint32(q+X)))
	bv = bt - bu
	bw = base.B2i32(uint32(bq) < uint32(br)) | base.B2i32(uint32(bs) < uint32(W))
	*(*int32)(unsafe.Add(a, uint32(o+X))) = bv - bw
	bx = base.B2i32(uint32(bt) < uint32(bu)) | base.B2i32(uint32(bv) < uint32(bw))
	Y = 8
	by = o + Y
	bz = q + Y
	bA = p + Y
	bB = bp - 2
	if bB != 0 {
		o = by
		p = bA
		q = bz
		bp = bB
		W = bx
		goto H
	}
	if c&1 == 0 {
		goto u
	}
	bC = by
	bD = bA
	bE = bz
	bF = bx
	goto t
v:
	r = l0
	s = l0
	t = l5
	bH = c & -2
	bI = bG
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = bJ + cI
	bK = bI + Z
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	aa = 4
	bL = *(*int32)(unsafe.Add(a, uint32(t+aa)))
	cJ = *(*int32)(unsafe.Add(a, uint32(s+aa)))
	ab = bL + cJ
	bM = ab + (base.B2i32(uint32(Z) < uint32(bJ)) | base.B2i32(uint32(bK) < uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(r+aa))) = bM
	bN = base.B2i32(uint32(ab) < uint32(bL)) | base.B2i32(uint32(bM) < uint32(ab))
	ac = 8
	bO = r + ac
	bP = t + ac
	bQ = s + ac
	bR = bH - 2
	if bR != 0 {
		r = bO
		s = bQ
		t = bP
		bH = bR
		bI = bN
		goto I
	}
	if c&1 == 0 {
		goto x
	}
	bS = bO
	bT = bQ
	bU = bP
	bV = bN
	goto w
B:
	u = l1
	v = l0
	w = l5
	bX = c & -2
	ad = bW
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	b0 = bY - bZ
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 - ad
	ae = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(v+ae)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w+ae)))
	b3 = b1 - b2
	b4 = base.B2i32(uint32(bY) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(ad))
	*(*int32)(unsafe.Add(a, uint32(u+ae))) = b3 - b4
	b5 = base.B2i32(uint32(b1) < uint32(b2)) | base.B2i32(uint32(b3) < uint32(b4))
	af = 8
	b6 = u + af
	b7 = w + af
	b8 = v + af
	b9 = bX - 2
	if b9 != 0 {
		u = b6
		v = b8
		w = b7
		bX = b9
		ad = b5
		goto J
	}
	if c&1 == 0 {
		goto D
	}
	ca = b6
	cb = b8
	cc = b7
	cd = b5
	goto C
E:
	x = l0
	y = l0
	z = l5
	cf = c & -2
	cg = ce
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = ch + cO
	ci = cg + ag
	*(*int32)(unsafe.Add(a, uint32(x))) = ci
	ah = 4
	cj = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	cP = *(*int32)(unsafe.Add(a, uint32(y+ah)))
	ai = cj + cP
	ck = ai + (base.B2i32(uint32(ag) < uint32(ch)) | base.B2i32(uint32(ci) < uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(x+ah))) = ck
	cl = base.B2i32(uint32(ai) < uint32(cj)) | base.B2i32(uint32(ck) < uint32(ai))
	aj = 8
	cm = x + aj
	cn = z + aj
	co = y + aj
	cp = cf - 2
	if cp != 0 {
		x = cm
		y = co
		z = cn
		cf = cp
		cg = cl
		goto K
	}
	if c&1 == 0 {
		goto G
	}
	cq = cm
	cr = co
	cs = cn
	ct = cl
	goto F
}
func Fn16572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var v, R, S, T, w, U, c, V, x, W, X, Y, Z, y, f, aa int32
	var z, ab, g, d, A, ac, h, i, j, ad, ae, af, bc, B, ag, C int32
	var ah, bd, D, ai, E, F, aj, ak, al, am, an, ao, ap, aq, ar, be int32
	var G, as, at, au, av, k, bf, aw, l, H, ax, n, o, p, ay, I int32
	var az, aA, aB, J, aC, aD, aE, aF, K, L, aG, aH, aI, aJ, aK, aL int32
	var aM, N, aN, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, e, r, a1, a2, O, P, a3, Q, a4, a5, s, bg, a6, t, a7 int32
	var u, a8, a9, ba, bb int32
	v = 0
	R = 1
	S = l3 - R
	T = S * l2
	w = 2
	U = T << (uint(w) % 32)
	c = l1 + U
	V = *(*int32)(unsafe.Add(a, uint32(c+l2<<(uint(w)%32))))
	x = l0 + U
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	W = v - l2
	X = v - l2<<3
	Y = 4
	Z = int32(uint32(S) >> (uint(R) % 32))
	y = x + Y
	f = x
	aa = c
	z = l2*(l3<<(uint(w)%32)-8) + l0 + Y
	ab = Z
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = W << 2
	d = f + g
	A = aa + g
	ac = 0
	if l2 != 1 {
		goto c
	}
	an = d
	ao = A
	ap = c
	aq = ac
d:
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	G = ar + be
	as = G + aq
	*(*int32)(unsafe.Add(a, uint32(an))) = as
	at = base.B2i32(uint32(G) < uint32(ar)) | base.B2i32(uint32(as) < uint32(G))
e:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = au + (at + V)
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if uint32(av) < uint32(au) {
		goto f
	}
g:
	l = g + d
	H = A + g
	ax = 0
	if l2 != 1 {
		goto h
	}
	aK = l
	aL = H
	aM = c
	N = ax
i:
	aN = *(*int32)(unsafe.Add(a, uint32(aL)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = aN - aO
	*(*int32)(unsafe.Add(a, uint32(aK))) = aP - N
	aQ = base.B2i32(uint32(aN) < uint32(aO)) | base.B2i32(uint32(aP) < uint32(N))
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = aQ + V
	*(*int32)(unsafe.Add(a, uint32(d))) = aR - aS
	if uint32(aR) < uint32(aS) {
		goto k
	}
l:
	aU = ab - 1
	if aU != 0 {
		y = y + X
		f = l
		aa = H
		z = z + X
		ab = aU
		goto b
	}
	aV = T << 2
	aW = l + aV
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	h = d
	i = A
	j = c
	ad = l2 & -2
	ae = ac
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	B = af + bc
	ag = ae + B
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	C = 4
	ah = *(*int32)(unsafe.Add(a, uint32(j+C)))
	bd = *(*int32)(unsafe.Add(a, uint32(i+C)))
	D = ah + bd
	ai = D + (base.B2i32(uint32(B) < uint32(af)) | base.B2i32(uint32(ag) < uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(h+C))) = ai
	E = base.B2i32(uint32(D) < uint32(ah)) | base.B2i32(uint32(ai) < uint32(D))
	F = 8
	aj = h + F
	ak = j + F
	al = i + F
	am = ad - 2
	if am != 0 {
		h = aj
		i = al
		j = ak
		ad = am
		ae = E
		goto o
	}
	if l2&1 == 0 {
		at = E
		goto e
	}
	an = aj
	ao = al
	ap = ak
	aq = E
	goto d
f:
	k = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = bf + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw == 0 {
		k = k + 4
		goto p
	}
	goto g
h:
	n = l
	o = H
	p = c
	ay = l2 & -2
	I = ax
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = az - aA
	*(*int32)(unsafe.Add(a, uint32(n))) = aB - I
	J = 4
	aC = *(*int32)(unsafe.Add(a, uint32(o+J)))
	aD = *(*int32)(unsafe.Add(a, uint32(p+J)))
	aE = aC - aD
	aF = base.B2i32(uint32(az) < uint32(aA)) | base.B2i32(uint32(aB) < uint32(I))
	*(*int32)(unsafe.Add(a, uint32(n+J))) = aE - aF
	K = base.B2i32(uint32(aC) < uint32(aD)) | base.B2i32(uint32(aE) < uint32(aF))
	L = 8
	aG = n + L
	aH = p + L
	aI = o + L
	aJ = ay - 2
	if aJ != 0 {
		n = aG
		o = aI
		p = aH
		ay = aJ
		I = K
		goto q
	}
	if l2&1 == 0 {
		aQ = K
		goto j
	}
	aK = aG
	aL = aI
	aM = aH
	N = K
	goto i
k:
	q = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aT - 1
	if aT == 0 {
		q = q + 4
		goto r
	}
	goto l
m:
	aY = 4
	aZ = l2 << 3
	a0 = 0 - aZ
	e = aW
	r = aX
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	a1 = Z
	a2 = e
	O = e + (aY - aZ)
	P = e + (aY - l2<<2)
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = W << 2
	Q = a2 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a5 = a4 + r
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if uint32(a5) < uint32(a4) {
		goto u
	}
v:
	t = Q + a3
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a7 - r
	if uint32(a7) < uint32(r) {
		goto w
	}
a:
	a9 = a1 - 1
	if a9 != 0 {
		a1 = a9
		a2 = t
		O = O + a0
		P = a0 + P
		goto t
	}
	ba = t + aV
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 0 {
		e = ba
		r = bb
		goto s
	}
	goto n
u:
	s = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = bg + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 == 0 {
		s = s + 4
		goto x
	}
	goto v
w:
	u = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a8 - 1
	if a8 == 0 {
		u = u + 4
		goto y
	}
	goto a
	goto a
}
func Fn16600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, ar, c, C, as, d, cG, cH, cI, cJ, f, at, D, cK, cL, e int32
	var au, g, h, i, av, E, aw, ax, ay, F, az, aA, aB, aC, G, H int32
	var aD, aE, aF, aG, aH, aI, aJ, I, aK, aL, aM, J, j, aN, k, l int32
	var n, aO, K, aP, aQ, aR, L, aS, aT, aU, aV, N, O, aW, aX, aY int32
	var aZ, a0, a1, a2, P, a3, a4, a5, a6, Q, a7, a8, a9, ba, bb, o int32
	var bc, bd, be, bf, bg, bh, p, q, r, bi, bj, bk, cM, R, bl, S int32
	var bm, cN, T, bn, U, V, bo, bp, bq, br, bs, bt, bu, bv, bw, cO int32
	var W, bx, by, bz, bA, X, bB, cP, cQ, cR, cS, bC, cT, cU, bD, s int32
	var t, u, bE, Y, bF, bG, bH, Z, bI, bJ, bK, bL, aa, ab, bM, bN int32
	var bO, bP, bQ, bR, bS, ac, bT, bU, bV, ad, bW, v, w, x, bX, ae int32
	var bY, bZ, b0, af, b1, b2, b3, b4, ag, ah, b5, b6, b7, b8, b9, ca int32
	var cb, ai, cc, cd, ce, cf, aj, cg, ch, ci, cj, y, ck, cl, cm, cn int32
	var z, A, B, co, cp, cq, cV, ak, cr, al, cs, cW, am, ct, an, ao int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cX, ap, cD, cE, cF int32
	_, _ = cK, cT
	aq = 2
	ar = l1 + l3&1073741822<<(uint(aq)%32)
	c = l3 >> 1
	C = c << (uint(aq) % 32)
	as = l0 + C
	d = l3 - c
	if d <= 59 {
		goto c
	}
	m.StepsLeft = b - 1
	cI = Fn16600(m, as, ar, l2+C, d, l4, l5)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	f = cI
d:
	at = c << 2
	D = l0 + at
	m.StepsLeft = b - 1
	cK = Fn16564(m, l5, D, d, l2, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = l1 + at
	au = 0
	if l3 != 1 {
		goto e
	}
	aH = e
	aI = e
	aJ = l5
	I = au
f:
	aK = *(*int32)(unsafe.Add(a, uint32(aI)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = aK - aL
	*(*int32)(unsafe.Add(a, uint32(aH))) = aM - I
	J = base.B2i32(uint32(aK) < uint32(aL)) | base.B2i32(uint32(aM) < uint32(I))
g:
	if f != 0 {
		goto h
	}
	Q = J
i:
	if Q != 0 {
		goto j
	}
	bA = f
k:
	X = d << 2
	bB = l1 + X
	if c <= 59 {
		goto l
	}
	m.StepsLeft = b - 1
	cR = Fn16600(m, l0, bB, l2+X, c, l4, l5)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bC = cR
m:
	m.StepsLeft = b - 1
	cT = Fn16564(m, l5, l2, d, l0, c)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bD = 0
	if l3 != 1 {
		goto n
	}
	bQ = l1
	bR = l1
	bS = l5
	ac = bD
o:
	bT = *(*int32)(unsafe.Add(a, uint32(bR)))
	bU = *(*int32)(unsafe.Add(a, uint32(bS)))
	bV = bT - bU
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bV - ac
	ad = base.B2i32(uint32(bT) < uint32(bU)) | base.B2i32(uint32(bV) < uint32(ac))
p:
	if bC != 0 {
		goto q
	}
	aj = ad
r:
	if aj != 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return bA
c:
	cG = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	cH = Fn16599(m, as, ar, d<<1, l2+C, d, cG)
	a = m.M
	b = m.StepsLeft
	f = cH
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	g = e
	h = e
	i = l5
	av = l3 & -2
	E = au
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = aw - ax
	*(*int32)(unsafe.Add(a, uint32(g))) = ay - E
	F = 4
	az = *(*int32)(unsafe.Add(a, uint32(h+F)))
	aA = *(*int32)(unsafe.Add(a, uint32(i+F)))
	aB = az - aA
	aC = base.B2i32(uint32(aw) < uint32(ax)) | base.B2i32(uint32(ay) < uint32(E))
	*(*int32)(unsafe.Add(a, uint32(g+F))) = aB - aC
	G = base.B2i32(uint32(az) < uint32(aA)) | base.B2i32(uint32(aB) < uint32(aC))
	H = 8
	aD = g + H
	aE = i + H
	aF = h + H
	aG = av - 2
	if aG != 0 {
		g = aD
		h = aF
		i = aE
		av = aG
		E = G
		goto u
	}
	if l3&1 == 0 {
		J = G
		goto g
	}
	aH = aD
	aI = aF
	aJ = aE
	I = G
	goto f
h:
	j = l1 + l3<<2
	aN = 0
	if c != 1 {
		goto v
	}
	a0 = j
	a1 = j
	a2 = l2
	P = aN
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = a3 - a4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a5 - P
	a6 = base.B2i32(uint32(a3) < uint32(a4)) | base.B2i32(uint32(a5) < uint32(P))
x:
	Q = a6 + J
	goto i
v:
	k = j
	l = j
	n = l2
	aO = c & -2
	K = aN
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = aP - aQ
	*(*int32)(unsafe.Add(a, uint32(k))) = aR - K
	L = 4
	aS = *(*int32)(unsafe.Add(a, uint32(l+L)))
	aT = *(*int32)(unsafe.Add(a, uint32(n+L)))
	aU = aS - aT
	aV = base.B2i32(uint32(aP) < uint32(aQ)) | base.B2i32(uint32(aR) < uint32(K))
	*(*int32)(unsafe.Add(a, uint32(k+L))) = aU - aV
	N = base.B2i32(uint32(aS) < uint32(aT)) | base.B2i32(uint32(aU) < uint32(aV))
	O = 8
	aW = k + O
	aX = n + O
	aY = l + O
	aZ = aO - 2
	if aZ != 0 {
		k = aW
		l = aY
		n = aX
		aO = aZ
		K = N
		goto y
	}
	if c&1 == 0 {
		a6 = N
		goto x
	}
	a0 = aW
	a1 = aY
	a2 = aX
	P = N
	goto w
j:
	a7 = 1
	if d <= a7 {
		goto z
	}
	a8 = d
A:
	a9 = Q
	ba = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bb - 1
	if bb == 0 {
		goto C
	}
D:
	bf = 0
E:
	bg = bf + ba
	bh = 0
	if l3 != 1 {
		goto F
	}
	bs = e
	bt = e
	bu = l2
	bv = bh
G:
	bw = *(*int32)(unsafe.Add(a, uint32(bu)))
	cO = *(*int32)(unsafe.Add(a, uint32(bt)))
	W = bw + cO
	bx = W + bv
	*(*int32)(unsafe.Add(a, uint32(bs))) = bx
	by = base.B2i32(uint32(W) < uint32(bw)) | base.B2i32(uint32(bx) < uint32(W))
H:
	bz = a9 - by
	if bz != 0 {
		a9 = bz
		ba = bg
		goto B
	}
	bA = bg
	goto k
z:
	a8 = a7
	goto A
C:
	o = c<<2 + l0 + 4
	bc = a8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = bc - 1
	if bd == 0 {
		bf = -1
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = be - 1
	if be == 0 {
		o = o + 4
		bc = bd
		goto I
	}
	goto D
F:
	p = e
	q = e
	r = l2
	bi = l3 & -2
	bj = bh
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	R = bk + cM
	bl = bj + R
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	S = 4
	bm = *(*int32)(unsafe.Add(a, uint32(r+S)))
	cN = *(*int32)(unsafe.Add(a, uint32(q+S)))
	T = bm + cN
	bn = T + (base.B2i32(uint32(R) < uint32(bk)) | base.B2i32(uint32(bl) < uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(p+S))) = bn
	U = base.B2i32(uint32(T) < uint32(bm)) | base.B2i32(uint32(bn) < uint32(T))
	V = 8
	bo = p + V
	bp = r + V
	bq = q + V
	br = bi - 2
	if br != 0 {
		p = bo
		q = bq
		r = bp
		bi = br
		bj = U
		goto J
	}
	if l3&1 == 0 {
		by = U
		goto H
	}
	bs = bo
	bt = bq
	bu = bp
	bv = U
	goto G
l:
	cP = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	cQ = Fn16599(m, l0, bB, l3&-2, l2+X, c, cP)
	a = m.M
	b = m.StepsLeft
	bC = cQ
	goto m
n:
	s = l1
	t = l1
	u = l5
	bE = l3 & -2
	Y = bD
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = bF - bG
	*(*int32)(unsafe.Add(a, uint32(s))) = bH - Y
	Z = 4
	bI = *(*int32)(unsafe.Add(a, uint32(t+Z)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u+Z)))
	bK = bI - bJ
	bL = base.B2i32(uint32(bF) < uint32(bG)) | base.B2i32(uint32(bH) < uint32(Y))
	*(*int32)(unsafe.Add(a, uint32(s+Z))) = bK - bL
	aa = base.B2i32(uint32(bI) < uint32(bJ)) | base.B2i32(uint32(bK) < uint32(bL))
	ab = 8
	bM = s + ab
	bN = u + ab
	bO = t + ab
	bP = bE - 2
	if bP != 0 {
		s = bM
		t = bO
		u = bN
		bE = bP
		Y = aa
		goto K
	}
	if l3&1 == 0 {
		ad = aa
		goto p
	}
	bQ = bM
	bR = bO
	bS = bN
	ac = aa
	goto o
q:
	bW = 0
	if d != 1 {
		goto L
	}
	b9 = e
	ca = e
	cb = l2
	ai = bW
M:
	cc = *(*int32)(unsafe.Add(a, uint32(ca)))
	cd = *(*int32)(unsafe.Add(a, uint32(cb)))
	ce = cc - cd
	*(*int32)(unsafe.Add(a, uint32(b9))) = ce - ai
	cf = base.B2i32(uint32(cc) < uint32(cd)) | base.B2i32(uint32(ce) < uint32(ai))
N:
	aj = cf + ad
	goto r
L:
	v = e
	w = e
	x = l2
	bX = d & -2
	ae = bW
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = bY - bZ
	*(*int32)(unsafe.Add(a, uint32(v))) = b0 - ae
	af = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(w+af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x+af)))
	b3 = b1 - b2
	b4 = base.B2i32(uint32(bY) < uint32(bZ)) | base.B2i32(uint32(b0) < uint32(ae))
	*(*int32)(unsafe.Add(a, uint32(v+af))) = b3 - b4
	ag = base.B2i32(uint32(b1) < uint32(b2)) | base.B2i32(uint32(b3) < uint32(b4))
	ah = 8
	b5 = v + ah
	b6 = x + ah
	b7 = w + ah
	b8 = bX - 2
	if b8 != 0 {
		v = b5
		w = b7
		x = b6
		bX = b8
		ae = ag
		goto O
	}
	if d&1 == 0 {
		cf = ag
		goto N
	}
	b9 = b5
	ca = b7
	cb = b6
	ai = ag
	goto M
s:
	cg = 1
	if c <= cg {
		goto P
	}
	ch = c
Q:
	ci = aj
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cj - 1
	if cj != 0 {
		goto b
	}
	y = l0 + 4
	ck = ch
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = ck - 1
	if cl == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cm - 1
	if cm == 0 {
		y = y + 4
		ck = cl
		goto S
	}
b:
	cn = 0
	if l3 != 1 {
		goto T
	}
	cy = l1
	cz = l1
	cA = l2
	cB = cn
U:
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	cX = *(*int32)(unsafe.Add(a, uint32(cz)))
	ap = cC + cX
	cD = ap + cB
	*(*int32)(unsafe.Add(a, uint32(cy))) = cD
	cE = base.B2i32(uint32(ap) < uint32(cC)) | base.B2i32(uint32(cD) < uint32(ap))
V:
	cF = ci - cE
	if cF != 0 {
		ci = cF
		goto R
	}
	goto t
P:
	ch = cg
	goto Q
T:
	z = l1
	A = l1
	B = l2
	co = l3 & -2
	cp = cn
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = cq + cV
	cr = cp + ak
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	al = 4
	cs = *(*int32)(unsafe.Add(a, uint32(B+al)))
	cW = *(*int32)(unsafe.Add(a, uint32(A+al)))
	am = cs + cW
	ct = am + (base.B2i32(uint32(ak) < uint32(cq)) | base.B2i32(uint32(cr) < uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(z+al))) = ct
	an = base.B2i32(uint32(am) < uint32(cs)) | base.B2i32(uint32(ct) < uint32(am))
	ao = 8
	cu = z + ao
	cv = B + ao
	cw = A + ao
	cx = co - 2
	if cx != 0 {
		z = cu
		A = cw
		B = cv
		co = cx
		cp = an
		goto W
	}
	if l3&1 == 0 {
		cE = an
		goto V
	}
	cy = cu
	cz = cw
	cA = cv
	cB = an
	goto U
}
func Fn16721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, d, f, q, r, s, t, g, L, u, v, N, O, h, w int32
	var i, x, y, P, Q, z, A, o, p, e, R, j, B, C, D, E int32
	var k, S, F, G, T, U, l, H, n, I, J, V, W, X, Y, Z int32
	K = m.G0
	c = K - 16
	m.G0 = c
	if uint32(l3-l4) <= 4 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	A = 1
	o = int32(uint32(l3+l4) >> (uint(A) % 32))
	p = o + A
	if l5 != 0 {
		goto d
	}
	e = c + 4
e:
	m.StepsLeft = a - 1
	Fn16721(m, l0, l1, l2, l3, p, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(b, uint32(j)))
	C = 2
	D = p << (uint(C) % 32)
	E = B + D + C
	*(*int32)(unsafe.Add(b, uint32(j))) = E
	if uint32(E) < uint32(B) {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(b, uint32(j+G<<2)))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = T + G
	m.StepsLeft = a - 1
	Fn16668(m, l2, l1, D)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(l))) = H - p
	if uint32(H) <= uint32(o) {
		goto h
	}
b:
	J = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(b, uint32(l+J<<2-4)))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = J - base.B2i32(V == 0)
	m.StepsLeft = a - 1
	Fn16524(m, e, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16721(m, e, l1, l2, o, l4, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16592(m, l0, l0, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16517(m, c+4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	d = l3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = 2
	s = d << (uint(r) % 32)
	t = q + s + r
	*(*int32)(unsafe.Add(b, uint32(f))) = t
	if uint32(t) < uint32(q) {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(b, uint32(f+v<<2)))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = N + v
	m.StepsLeft = a - 1
	Fn16668(m, l2, l1, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = w - d
	if uint32(w) < uint32(d) {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(b, uint32(h+y<<2-4)))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = y - base.B2i32(P == 0)
	m.StepsLeft = a - 1
	Fn16592(m, l0, l0, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = d - 1
	if uint32(l4) < uint32(z) {
		d = z
		goto j
	}
	goto i
k:
	g = f + 4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(g)))
	u = L + 1
	*(*int32)(unsafe.Add(b, uint32(g))) = u
	if u == 0 {
		g = g + 4
		goto o
	}
	goto l
a:
	m.StepsLeft = a
	return
m:
	i = h + 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = x - 1
	if x == 0 {
		i = i + 4
		goto p
	}
	goto n
d:
	e = l5
	goto e
f:
	k = j + 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	F = S + 1
	*(*int32)(unsafe.Add(b, uint32(k))) = F
	if F == 0 {
		k = k + 4
		goto q
	}
	goto g
h:
	n = l + 4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(n))) = I - 1
	if I == 0 {
		n = n + 4
		goto r
	}
	goto b
	goto b
}
func Fn16943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, o, w, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			o = u
			w = n ^ (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459
		} else {
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
			w = n
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = z ^ x
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b + G
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn17176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, h, F, o, i, p, G, f, q, H, r, j, I, s, k int32
	var J, K, l, e, L, t, u, v, N, O, d, w, P, x, y, z int32
	var Q, R, S, T, U, g, V, W, X, Y, Z, A, B, C, aa, ab int32
	var n, D int64
	_ = W
	E = m.G0
	b = E - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= h {
		goto g
	}
h:
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	m.G0 = b + 80
	m.StepsLeft = c
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 2147483647 {
		goto k
	}
	q = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23198628
	if f <= 28 {
		goto l
	}
	if 2147483636 < uint32(f) {
		goto b
	}
	r = (q<<1 + 21) & -16
	m.StepsLeft = c - 1
	j = Fn17078(m, r)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	k = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32(r-k) >> (uint(s) % 32))
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < 0 {
		goto m
	}
	e = l >> 5
n:
	if e != 0 {
		goto o
	}
	d = b + 12
p:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w&17 != 0 {
		g = d
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = int64(uint64(n) >> 32)
	if D == 0 {
		g = d
		goto c
	}
	if n < 0 {
		goto q
	}
	m.StepsLeft = c - 1
	T = Fn17173(m, d, base.I32_wrap_i64(n), 0, base.I32_wrap_i64(D))
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
c:
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	m.StepsLeft = c - 1
	W = Fn17174(m, l0, g, 0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23198628
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y&4 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = Z - 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B - C
	if B != C {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn17080(m, aa-4)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	goto i
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < 0 {
		goto r
	}
	i = o >> 5
s:
	p = i + h
	*(*int32)(unsafe.Add(a, uint32(b+76))) = p
	if base.B2i32(h < 0)^base.B2i32(p < i) == 0 {
		goto j
	}
	goto h
r:
	i = F
	goto s
b:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23198628
	goto b
l:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(H)
	goto d
a:
	m.StepsLeft = c
	return
m:
	e = K
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto t
	}
	t = L
u:
	u = 0
	if u < e {
		goto v
	}
	v = u
w:
	m.StepsLeft = c - 1
	N = Fn17173(m, b+12, t, e>>31&e, v)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto p
t:
	t = l1 + 6
	goto u
v:
	v = e
	goto w
q:
	if w&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = P - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y - z
	if y != z {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn17080(m, Q-4)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	g = d
	goto c
}
func Fn17268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, w, R, e, S, x, i, q, j, y, z, T, U, f, V int32
	var A, k, c, B, l, d, W, C, n, D, E, r, X, F, Y, Z int32
	var G, s, H, I, t, J, K, L, aa, o, g, ab, u, v, ac, ad int32
	var ae, N, O, af, p, P int32
	h = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if Q <= h {
		goto d
	}
	P = 0
e:
	m.StepsLeft = b
	return P
d:
	w = 0
	R = m.G0
	e = R - 224
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	if w < S {
		p = h
		goto a
	}
	x = 1
	if 0 < l3 {
		goto f
	}
	O = h
g:
	if l5 == 0 {
		p = x
		goto a
	}
	m.StepsLeft = b - 1
	Fn17261(m, l5, l1-l0, O)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	p = x
a:
	m.G0 = e + 224
	P = p
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8
	p = 0
	goto a
f:
	i = w
	q = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = l3 - i
	if 1073741823 <= j {
		goto j
	}
	y = j << 1
k:
	if j < 715827882 {
		goto l
	}
	z = y
m:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l4, 4, z, e+16, 200, e+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A - 3
	if A < 4 {
		goto n
	}
	k = i
	c = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	l = k + B
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2+k<<(uint(B)%32)))))
	if d&64512 != 55296 {
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2+l<<1))))
	C = W + d<<10
	n = C - 56613888
	D = k + 2
	if 56679423 < uint32(C) {
		goto q
	}
	E = D
	r = n
r:
	X = int32(uint32(r)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(X)
	G = E
	s = r
	H = c + 1
s:
	I = G
	t = H
	J = s
	K = int32(uint32(s)>>6)&63 | -128
t:
	L = t + f
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(K)
	aa = J&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(L+1))) = uint8(aa)
	o = I
	g = t + 2
u:
	if o < l3 {
		goto v
	}
c:
	if q^2147483647 < g {
		goto h
	}
	u = o
	v = g
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, l4, f, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	N = v + q
	if u < l3 {
		i = u
		q = N
		goto i
	}
	O = N
	goto g
j:
	y = 2147483647
	goto k
l:
	z = j * 3
	goto m
b:
	m.StepsLeft = b
	return 0
n:
	u = i
	v = 0
	goto w
q:
	F = c + f
	Y = int32(uint32(n)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(Y)
	Z = int32(uint32(n)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(Z)
	G = D
	s = n
	H = c + 2
	goto s
p:
	if uint32(d) <= 127 {
		goto x
	}
	if 2047 < uint32(d) {
		goto y
	}
	I = l
	t = c
	J = d
	K = int32(uint32(d)>>6) | -64
	goto t
x:
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(d)
	o = l
	g = c + 1
	goto u
y:
	E = l
	r = d
	goto r
v:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < ab {
		k = o
		c = g
		goto o
	}
	goto c
	goto c
}
func Fn17364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, e, aJ, aK, aL, K, L, aM, f, aN, d, N, aO, aP, aQ int32
	var g, aR, O, aS, aT, P, Q, R, p, h, q, r, S, T, s, U int32
	var V, W, X, Y, Z, aU, i, aa, t, ab, ac, u, j, v, w, ad int32
	var ae, x, af, ag, ah, ai, aj, ak, aV, al, aW, y, aX, am, an, ao int32
	var z, k, A, B, ap, aq, C, ar, as, at, au, av, aw, aY, l, ax int32
	var ay, D, az, aA, E, F, G, n, aB, H, I, aC, aD, o, aZ, a0 int32
	var a1, a2, a3, a4, aE, a5, a6, a7, aF, a8, J, a9, ba, bb, bc, aG int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var aH int64
	_, _, _, _ = aP, a2, a6, bi
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aI {
		goto d
	}
	c = l0 + 80
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aJ == e {
		goto k
	}
	K = 58
	m.StepsLeft = b - 1
	L = Fn24545(m, e, K)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aM == K {
		goto l
	}
	f = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	d = f - e
f:
	if d == 0 {
		goto g
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = N
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(N)
	m.StepsLeft = b - 1
	aP = Fn17147(m, c, e, d, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aR = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn24541(m, g, 47, aR+1)
	a = m.M
	b = m.StepsLeft
	aS = base.B2i32(d < 4)
	if d < 4 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if aT == 0 {
		goto b
	}
	P = g + d - 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R == 0 {
		goto o
	}
	p = P + 1
	h = Q
	q = 3
	r = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(q == S)|(base.B2i32(r != T)|base.B2i32(T == S)) != 0 {
		W = h
		X = r
		goto q
	}
	s = 1
	U = h + s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if V != 0 {
		p = p + s
		h = U
		q = q - s
		r = V
		goto p
	}
	W = U
	X = 0
q:
	Y = W
	Z = X
r:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z-aU != 0 {
		goto b
	}
	if O != 0 {
		goto s
	}
	i = g
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto u
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ab == 0 {
		goto v
	}
	ac = 1
	u = i + ac
	j = aa
	v = t - ac
	w = ab
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(v == ad)|(base.B2i32(w != ae)|base.B2i32(ae == ad)) != 0 {
		ah = j
		ai = w
		goto x
	}
	x = 1
	af = j + x
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag != 0 {
		u = u + x
		j = af
		v = v - x
		w = ag
		goto w
	}
	ah = af
	ai = 0
x:
	aj = ah
	ak = ai
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = ak - aV
z:
	if al != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	if aW == t+4 {
		goto h
	}
b:
	y = g + d
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y-1))))
	if aX != 47 {
		goto A
	}
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aE = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	m.StepsLeft = b - 1
	a6 = Fn17147(m, c, a4+aE, a5-aE, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto h
	}
	if 5 <= aF {
		goto C
	}
D:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bi = Fn17147(m, c, base.I32_wrap_i64(aH), base.I32_wrap_i64(int64(uint64(aH)>>32)), l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return bk
d:
	m.StepsLeft = b
	return 0
g:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto j
	}
	goto d
k:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	m.StepsLeft = b - 1
	aL = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	d = aL
	goto f
l:
	f = L
	goto m
n:
	m.StepsLeft = b - 1
	aN = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	d = aN
	goto f
a:
	m.StepsLeft = b
	return 0
o:
	Y = Q
	Z = 0
	goto r
s:
	i = O + 1
	goto t
u:
	al = 0
	goto z
v:
	aj = aa
	ak = 0
	goto y
A:
	if aS == 0 {
		goto E
	}
F:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if base.B2i32(l == 0)|base.B2i32(d <= l) != 0 {
		goto e
	}
	ax = y - l
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(D == 0)|base.B2i32(D != az) != 0 {
		H = D
		I = az
		goto i
	}
	aA = 1
	E = ax + aA
	F = ay + aA
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if n == 0 {
		H = n
		I = G
		goto i
	}
	aB = 1
	if n == G {
		E = E + aB
		F = F + aB
		goto G
	}
	H = n
	I = G
i:
	if H-I != 0 {
		goto e
	}
	aC = d - l
	aD = 0
	if aD < aC {
		goto H
	}
	o = aD
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if o < aZ {
		goto J
	}
e:
	m.StepsLeft = b - 1
	a2 = Fn17146(m, c, 47, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto B
E:
	am = y - 4
	an = 8466171
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ao == 0 {
		goto K
	}
	z = am + 1
	k = an
	A = 3
	B = ao
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(A == ap)|(base.B2i32(B != aq)|base.B2i32(aq == ap)) != 0 {
		at = k
		au = B
		goto M
	}
	C = 1
	ar = k + C
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 0 {
		z = z + C
		k = ar
		A = A - C
		B = as
		goto L
	}
	at = ar
	au = 0
M:
	av = at
	aw = au
N:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw-aY == 0 {
		goto g
	}
	goto F
K:
	av = an
	aw = 0
	goto N
H:
	o = aC
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+o))) = uint8(a1)
	goto e
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a8 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if J <= 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+J-1))))
	if ba == 47 {
		goto c
	}
	m.StepsLeft = b - 1
	bb = Fn17142(m, c, J+2, 0, l1)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = 47
	*(*uint8)(unsafe.Add(a, uint32(aG+bd))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(bf+bg))) = uint8(bh)
c:
	goto D
}
func Fn18117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, A, B, C, l, D, e, E, F, n, g, o, c, G, H, p int32
	var h, q, I, r, J, s, b, K, L, t, f, u, N, i, O, v int32
	var w, x, P, Q, y, j, R, S, T, z int32
	_ = B
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A <= k {
		goto e
	}
f:
	m.StepsLeft = d
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = d
	return
e:
	m.StepsLeft = d - 1
	B = Fn17198(m, l0+24, l1)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if l&17 != 0 {
		e = k
		goto c
	}
	if l&2 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = D
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	n = *(*int32)(unsafe.Add(a, uint32(F)+16))
	g = 1
	o = int32(uint32(n)>>(uint(g)%32)) & g
	if n&g == 0 {
		goto h
	}
	m.StepsLeft = d - 1
	b = Fn17078(m, 480)
	a = m.M
	d = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(f)
	u = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 55172492
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if t < f {
		goto i
	}
	v = t >> 5
j:
	w = 1
	x = e + v<<(uint(w)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 23198628
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(w)
	P = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = P
	y = b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto l
	}
d:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto f
a:
	m.StepsLeft = d
	return
g:
	e = l0 + 30
	goto c
h:
	m.StepsLeft = d - 1
	c = Fn17078(m, 392)
	a = m.M
	d = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 0
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	q = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 55172420
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	if p < h {
		goto m
	}
	s = p >> 5
n:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = e + s<<1
	y = c
	goto k
m:
	s = H
	goto n
i:
	v = L
	goto j
l:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = d - 1
	m.T0[S].(func(*base.Module, int32))(m, j)
	a = m.M
	d = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn18547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, D, E, v, F, G, H, I, J, k, w, i int32
	var x, y, d, K, L, N, e, l, O, P, n, o, Q, p, R, S int32
	var T, f, U, V, q, j, W, X, Y, g, r, Z, aa, s, t, ab int32
	var u, ac, ad, ae, h, af, ag int32
	var ah, ai int64
	_, _, _, _, _, _ = D, G, L, U, X, af
	z = m.G0
	c = z - 16
	m.G0 = c
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if B&1 != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = I + J
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k < w {
		goto h
	}
	i = w
i:
	x = k + v
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y < x {
		goto j
	}
	d = y
k:
	if d <= 0 {
		goto l
	}
	e = d - 1
	l = d<<2 - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = O + P
	o = e - n
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if Q == 1 {
		goto n
	}
	if 15 < uint32(o) {
		f = 0
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	f = base.I32_wrap_i64(int64(uint64(ah)>>(uint(base.I64_extend_i32_u(l-n<<2))%64))) & 15
b:
	m.StepsLeft = b - 1
	U = Fn17203(m, l0, base.I32_extend8_s(f)+48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 1
	if q < e+q {
		e = e - q
		l = l - 4
		goto m
	}
	j = -1
o:
	if i < 0 {
		goto p
	}
q:
	if j < i {
		goto d
	}
	g = j
	r = j << 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	s = Z + aa
	t = g - s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ab == 1 {
		goto s
	}
	if 15 < uint32(t) {
		h = 0
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	h = base.I32_wrap_i64(int64(uint64(ai)>>(uint(base.I64_extend_i32_u(r-s<<2))%64))) & 15
c:
	m.StepsLeft = b - 1
	af = Fn17203(m, l0, base.I32_extend8_s(h)+48)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if i < g {
		g = g - 1
		r = r - 4
		goto r
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	C = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(C)
	m.StepsLeft = b - 1
	D = Fn17173(m, l0, c+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	F = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(F)
	m.StepsLeft = b - 1
	G = Fn17173(m, l0, c+10, 0, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
h:
	i = k
	goto i
j:
	d = x
	goto k
l:
	K = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(K)
	m.StepsLeft = b - 1
	L = Fn17173(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = d - 1
	goto o
n:
	p = 0
	if o < p {
		f = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R <= o {
		f = p
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S-n+e))))
	f = T
	goto b
p:
	W = 46
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(W)
	m.StepsLeft = b - 1
	X = Fn17173(m, l0, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
s:
	u = 0
	if t < u {
		h = u
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac <= t {
		h = u
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad-s+g))))
	h = ae
	goto c
}
func Fn18698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, ai, d, s, k, aj, ak, e, t, G, al, u, H, am, an, ao int32
	var I, ap, v, b, aq, ar, f, as, l, at, J, K, au, av, aw, ax int32
	var g, n, L, ay, az, aA, aB, aC, N, aD, aE, w, x, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, y, O, aN, o, z, aO, P, aP, A, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, B, Q, p, R, aY, aZ, C, q, S, a0 int32
	var h, D, T, a1, r, a2, E, U, V, W, X, Y, a3, a4, Z, a5 int32
	var i, a6, aa, ab, ac, ad, ae, af, F, j, ag int64
	_, _, _, _, _, _, _ = an, ay, aA, aD, aL, aX, a3
	ah = 0
	ai = m.G0
	d = ai - 224
	m.G0 = d
	s = d + 168
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 177
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = k
	ak = m.G0
	e = ak - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if G&17 != 0 {
		u = k
		goto c
	}
	if G&2 != 0 {
		u = t + 6
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = al
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + H<<1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	an = Fn17182(m, d+28, 0, e+12, am-H)
	a = m.M
	c = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	m.G0 = e + 16
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	if I&17 != 0 {
		v = 0
		goto d
	}
	if I&2 != 0 {
		v = d + 34
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+44))
	v = ap
d:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = v
	b = d + 96
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = aq - ar
	as = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
	l = *(*int32)(unsafe.Add(a, uint32(d+92)))
	if l == 0 {
		goto l
	}
	J = -1
	K = base.B2i32(f == J)
	if K&1|base.B2i32(f < J) != 0 {
		goto e
	}
	if K|1 != 0 {
		goto m
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l+f<<1))))
	if au != 0 {
		goto e
	}
	g = f
	n = 8
f:
	if g <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	L = n | -32
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 0
g:
	m.StepsLeft = c - 1
	ay = Fn17149(m, d+168, b, d+164)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aA = Fn17192(m, b)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	N = d + 28
	m.StepsLeft = c - 1
	aD = Fn17192(m, N)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if w == 26 {
		Z = 65811
		goto h
	}
	if 0 < w {
		Z = w
		goto h
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(x)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aG
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = c - 1
	Fn18541(m, b, d+8, N)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < aI {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if int32(uint32(aJ&4)>>2) != 0 {
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if int32(uint32(aK&2)>>1) == 0 {
		goto p
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	m.StepsLeft = c - 1
	aL = Fn18502(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
j:
	m.StepsLeft = c - 1
	Fn17560(m, d+168)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.G0 = d + 224
	m.StepsLeft = c
	return
l:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(at)
	goto g
m:
	if f != -1 {
		g = f
		n = 8
		goto f
	}
	m.StepsLeft = c - 1
	aw = Fn17119(m, l)
	a = m.M
	c = m.StepsLeft
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	g = aw
	n = ax
	goto f
e:
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
n:
	L = n&31 | g<<5
	goto o
a:
	m.StepsLeft = c
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	goto j
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < O {
		goto q
	}
r:
	p = y
s:
	aa = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = aY + aZ
	q = R + C - 1
	if 0 <= q {
		goto t
	}
	F = aa
u:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a2&1 != 0 {
		goto v
	}
	j = F
w:
	if j == 0 {
		goto x
	}
	E = 0
	if base.I32_extend16_s(p) <= E {
		goto y
	}
	U = E
z:
	if j == 5 {
		goto A
	}
	V = 5
B:
	if j == 1 {
		goto C
	}
	W = V
D:
	X = U
	ag = j
	Y = W
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	m.StepsLeft = c - 1
	a3 = Fn18502(m, b)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto j
q:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+168))
	o = 1 - O
	z = aN
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aO == 46 {
		goto G
	}
	B = 1
	Q = o + B
	if Q != B {
		o = Q
		z = z + B
		goto F
	}
	goto r
G:
	P = y - o
	aP = m.G0
	A = aP - 16
	m.G0 = A
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aS = Fn17158(m, aR, P, d+104)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	aU = Fn17158(m, aT, P, d+128)
	a = m.M
	c = m.StepsLeft
	if (aS|aU)&255 != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	aX = Fn17158(m, aV, aW, A+12)
	a = m.M
	c = m.StepsLeft
k:
	m.G0 = A + 16
	p = o
	goto s
t:
	S = 2
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	h = q - C
	D = q<<(uint(S)%32) - C<<(uint(S)%32)
	ac = aa
	ad = base.I64_extend_i32_u(q) + 1
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a0&1 != 0 {
		goto I
	}
	if 15 < uint32(h) {
		r = 0
		goto b
	}
	r = base.I32_wrap_i64(int64(uint64(ab)>>(uint(base.I64_extend_i32_u(D))%64))) & 15
b:
	ae = base.I64_extend8_s(base.I64_extend_i32_u(r)) + ac*10
	af = ad - 1
	if 0 < af {
		h = h - 1
		D = D - 4
		ac = ae
		ad = af
		goto H
	}
	F = ae
	goto u
I:
	T = 0
	if base.B2i32(h < T)|base.B2i32(R <= h) != 0 {
		r = T
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(ab)))))
	r = a1
	goto b
v:
	j = 0 - F
	goto w
x:
	X = y
	ag = 65810
	Y = 9
	goto E
y:
	U = E - p
	goto z
A:
	V = 7
	goto B
C:
	W = 6
	goto D
}
func Fn18867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, o, p, q, r, J, K, L, N, O, f, P, d int32
	var Q, R, S, s, t, T, i, u, U, g, V, e, W, X, Y, j int32
	var v, w, x, k, y, l, Z, z, aa, ab, n, A, B, ac, C, ad int32
	var D, h, ae, af, ag, E, ah, ai, aj, ak, al, F, am, an int32
	var ao int64
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o < p {
		goto e
	}
	q = o
f:
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn17274(m, J, r, 8, 11510, K, 0, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	if 0 <= d {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f-d))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+(d^-1)))))
	s = R | S<<8
	t = 1 - d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + f
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T < 2 {
		goto c
	}
	i = 8
	u = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(V+i)))
	if 0 <= e {
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g-e))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+(e^-1)))))
	j = X | Y<<8
	v = 1 - e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = v + g
	w = c + 8
	x = 0
	k = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if k != j {
		n = x
		goto d
	}
	if k == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	l = k - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l))))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	if Z != aa {
		n = x
		goto d
	}
	m.StepsLeft = b - 1
	ab = Fn24540(m, y, z, l)
	a = m.M
	b = m.StepsLeft
	n = base.B2i32(ab == 0)
d:
	A = n
n:
	if A != 0 {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	B = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if B < ac {
		i = i + 8
		u = B
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	C = 1024
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if D <= C {
		goto p
	}
	h = D
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ae < h {
		goto r
	}
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	Fn18842(m, l1, 0, ai, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.G0 = c + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al <= 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	q = I
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
b:
	m.StepsLeft = b
	return
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	s = Q
	t = d + 1
	goto i
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
	j = W
	v = e + 1
	goto l
m:
	A = 1
	goto n
p:
	h = C
	goto q
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn17080(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn17078(m, h)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + (an - F)
	goto u
}
func Fn19061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, d, w, e, x, y, z, A, af, h, B, i, C, D, E, ag int32
	var j, F, k, ah, ai, aj, G, H, I, J, ak, l, K, n, L, N int32
	var O, al, o, P, am, an, c, Q, ao, R, ap, f, aq, S, T, U int32
	var ar, p, V, q, W, X, Y, as, g, at, au, Z, av, aw, r, ax int32
	var ay, aa, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var t, aM, aN, aO, u, aP, aQ, aR, ab, ac, aS, ad, v, aT, aU, aV int32
	var aW int32
	_, _ = aC, aF
	ae = m.G0
	d = ae - 16
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if 0 < w {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto f
	}
g:
	c = l0 + 16
	m.StepsLeft = b - 1
	Q = Fn19062(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = m.G0
	f = ap - 80
	m.G0 = f
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aq {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = -1
	if R == 0 {
		goto c
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = f + 76
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = *(*int32)(unsafe.Add(a, uint32(S)+28))
	p = U * 12
	V = U
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = V + 1
	if ar <= q {
		g = 0
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(S)))
	X = 12
	Y = p + X
	as = *(*int32)(unsafe.Add(a, uint32(W+p+X)))
	if as < 0 {
		p = Y
		V = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	g = Y + W
j:
	if g == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Z = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if Z == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	r = Fn17186(m, Z, at)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = f + 80
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < aL {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 0 {
		goto q
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn17531(m, ad)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	if v == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+200)))
	if aV != 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+200)))
	if aW == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = 12
	z = d + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(x)+28))
	h = A * y
	B = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = B + 1
	if af <= i {
		j = 0
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	D = 12
	E = h + D
	ag = *(*int32)(unsafe.Add(a, uint32(C+h+D)))
	if ag < 0 {
		h = E
		B = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	j = E + C
s:
	if j != 0 {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn17093(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
t:
	F = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if k != 0 {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = 12
	I = d + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)+28))
	l = J * H
	K = J
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = K + 1
	if ak <= n {
		o = 0
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(G)))
	N = 12
	O = l + N
	al = *(*int32)(unsafe.Add(a, uint32(L+l+N)))
	if al < 0 {
		l = O
		K = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	o = O + L
B:
	if o != 0 {
		F = o
		goto x
	}
	goto u
y:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn17303(m, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto w
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aw {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto c
l:
	m.StepsLeft = b - 1
	aa = Fn17186(m, f+12, au)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	s = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if s != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn17310(m, aA, s, r, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn17192(m, aa)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH <= 0 {
		goto h
	}
	goto c
C:
	m.StepsLeft = b - 1
	aC = Fn17186(m, s, aa)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto D
m:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto n
o:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	ac = Fn18749(m, ab)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	if ac == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn19187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, u, O, P, v, h, i, c, Q, R, w, j, f, k, x int32
	var y, e, z, S, T, A, l, n, B, C, U, V, W, D, X, o int32
	var g, p, q, E, F, G, r, H, Y, Z, s, I, J, K, aa, t int32
	var L int32
	N = m.G0
	d = N - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < u {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) <= uint32(h) {
		goto a
	}
	i = v
	c = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(R) < uint32(Q) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(Z) < uint32(Y) {
		goto a
	}
	L = 15
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	L = 0
	goto h
b:
	if t != 11 {
		goto a
	}
	goto c
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+36)) = uint8(P)
	t = u
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(J)+36)) = uint8(g)
	if base.I32_extend8_s(g) <= 0 {
		t = I
		goto b
	}
	K = g & 255
	if K != 0 {
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = aa
	goto b
k:
	if F == 65534 {
		goto l
	}
	s = 12
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	I = s
	goto d
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(w)+36)))
	if j != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	W = Fn19188(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = X
	g = D - c
	p = D
	q = W
	E = c
o:
	if 0 < o {
		I = o
		goto d
	}
	F = q & 65535
	if 65533 < uint32(F) {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G + 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 0 {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) < uint32(H) {
		i = H
		c = p
		goto f
	}
	goto a
n:
	f = base.I32_extend8_s(j)
	if f != 0 {
		goto r
	}
s:
	k = d + 13 + f
	x = 3 - f
	y = i - c
	if uint32(x) < uint32(y) {
		goto t
	}
	e = y
u:
	if e != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + e
	z = d + 13
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	m.StepsLeft = b - 1
	S = Fn19188(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = c + (T - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	l = e + j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 11 {
		goto x
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(V)
	o = B
	g = l
	p = A
	q = S
	E = d + 13
	goto o
r:
	base.MemoryCopy(m, d+13, w+37, f)
	goto s
t:
	e = x
	goto u
v:
	base.MemoryCopy(m, k, c, e)
	goto w
x:
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(l)
	C = base.I32_extend8_s(l)
	if C != 0 {
		goto y
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	goto c
y:
	base.MemoryCopy(m, n+37, z, C)
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = c - h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r + 4
	goto q
l:
	s = 10
	goto m
i:
	base.MemoryCopy(m, J+37, E, K)
	goto j
}
func Fn19304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, v, h, w, x, at, au, y, av, z, A, aw, ax, B, ay int32
	var C, D, E, F, az, G, H, I, i, J, aA, j, f, k, K, d int32
	var aB, L, g, aC, l, n, N, O, o, P, p, Q, R, S, T, U int32
	var e, V, aD, aE, aF, W, aG, aH, aI, q, X, Y, Z, r, aa, s int32
	var ab, aJ, ac, ad, ae, aK, aL, af, ag, aM, aN, ah, ai, aj, aO, t int32
	var ak, al, aP, am, aQ, aR, u, aS, an, ao, aT, aU, ap, aV, aq, ar int32
	_, _, _, _, _, _, _ = aw, aD, aG, aK, aM, aQ, aT
	as = m.G0
	c = as - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	w = h >> 5
	if h < 0 {
		goto d
	}
	x = w
e:
	if x == 0 {
		goto f
	}
	C = h
	D = v
	E = w
g:
	F = 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto h
	}
	H = E
i:
	if H == 1 {
		goto j
	}
	aF = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aF)
	W = 0
	m.StepsLeft = b - 1
	aG = Fn17189(m, l1, l2, W, c+14, W, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto k
	}
	X = q >> 5
l:
	if 0 < X {
		goto m
	}
	al = F
n:
	aP = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aP)
	am = 0
	m.StepsLeft = b - 1
	aQ = Fn17189(m, l1, l2+al, am, c+14, am, 1)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.G0 = c + 16
	if ap < 0 {
		goto o
	}
	aq = ap >> 5
p:
	if G < 0 {
		goto q
	}
	ar = G >> 5
r:
	m.StepsLeft = b
	return aq - ar
d:
	x = v
	goto e
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at&1 != 0 {
		goto s
	}
t:
	y = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if z < y {
		goto u
	}
	A = z >> 5
v:
	m.StepsLeft = b - 1
	aw = Fn17189(m, l0, y, A, 55420600, 0, -1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = B
	D = ay
	E = B >> 5
	goto g
s:
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(au)
	goto t
u:
	A = av
	goto v
a:
	m.StepsLeft = b
	return 0
w:
	u = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if an < u {
		goto x
	}
	ao = an >> 5
y:
	m.StepsLeft = b - 1
	aT = Fn17228(m, l1, l2, u, l0, u, ao)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
h:
	H = D
	goto i
j:
	I = 0
	i = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if J&i != 0 {
		e = 255
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = base.I32_extend16_s(J)
	if j < 0 {
		goto z
	}
	f = j >> 5
A:
	if I < f {
		goto B
	}
	k = f
C:
	K = f - k
	if i < K {
		goto D
	}
	d = K
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = 55420596
	m.StepsLeft = b - 1
	g = Fn17119(m, 55420596)
	a = m.M
	b = m.StepsLeft
	aC = base.B2i32(d < g)
	l = base.B2i32(g < d) - aC
	if d < g {
		goto F
	}
	n = g
G:
	if n <= 0 {
		e = l
		goto b
	}
	if j&2 != 0 {
		goto H
	}
	N = aB
I:
	O = k<<1 + N
	if O == L {
		e = l
		goto b
	}
	o = O
	P = n + 1
	p = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if Q == R {
		goto K
	}
	e = int32(uint32(Q-R)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55420596
	if base.I32_extend8_s(e) != 0 {
		goto w
	}
	V = 0
	m.StepsLeft = b - 1
	aD = Fn17189(m, l1, l2, V, 55420604, V, -1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55420604
	goto c
z:
	f = aA
	goto A
B:
	k = I
	goto C
D:
	d = i
	goto E
F:
	n = d
	goto G
H:
	N = l0 + 6
	goto I
K:
	S = 2
	T = 1
	U = P - T
	if T < U {
		o = o + S
		P = U
		p = p + S
		goto J
	}
	e = l
	goto b
k:
	X = aI
	goto l
m:
	Y = 0
	Z = q
	r = Y
	aa = Y
	s = F
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = l2 + s
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z&2 != 0 {
		goto M
	}
	ac = aJ
N:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac+r))))
	if ad == 39 {
		goto O
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ad)
	af = 1
	ag = 0
	m.StepsLeft = b - 1
	aM = Fn17189(m, l1, ab, ag, c+14, ag, af)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ah = af
P:
	ai = ah + s
	aj = aa + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < 0 {
		goto Q
	}
	ak = t >> 5
R:
	if aj < ak {
		Z = t
		r = r + 2
		aa = aj
		s = ai
		goto L
	}
	al = ai
	goto n
M:
	ac = l0 + 6
	goto N
O:
	ae = 0
	m.StepsLeft = b - 1
	aK = Fn17189(m, l1, ab, ae, 55420604, ae, -1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 55420604
	ah = 2
	goto P
Q:
	ak = aO
	goto R
x:
	ao = aS
	goto y
o:
	aq = aV
	goto p
q:
	ar = az
	goto r
}
func Fn20264(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, x, b, y, z, A, B, C, j, D, E, F, G, k, d, H int32
	var I, l, g, J, K, L, N, O, P, n, Q, o, R, S, T, U int32
	var p, q, V, W, X, Y, r, e, Z, aa, s, h, ab, ac, ad, ae int32
	var af, ag int32
	var t, f, u, v, w float64
	i = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if i < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	m.StepsLeft = c - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
	j = b + 8
	t = base.F64_convert_i32_s(int32(86400000))
	f = base.F64_floor(base.F64_div(l1, t))
	if j != 0 {
		goto f
	}
g:
	if base.F64_gt(f, float64(2.147483647e+09))|base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn20206(m, base.I32_trunc_sat_f64_s(f), b+24, b+20, b+16, b+12, b+28, l6)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d&3 != 0 {
		g = i
		goto d
	}
	H = base.I32_rem_s(d, int32(100))
	if H != 0 {
		g = 12
		goto d
	}
	I = base.I32_rem_s(d, int32(400))
	if I != 0 {
		goto i
	}
	l = 12
j:
	g = l
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(k+55442016+g))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, k, G, F&255, E, J, l6)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = N - P
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Q {
		goto a
	}
	if 0 < n {
		goto k
	}
	switch l3&3 - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto c
	}
	if l3&12 != 4 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	m.StepsLeft = c - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	u = base.F64_sub(l1, base.F64_convert_i32_s(T))
	p = b + 8
	v = base.F64_convert_i32_s(int32(86400000))
	w = base.F64_floor(base.F64_div(u, v))
	if p != 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	Fn20206(m, base.I32_trunc_sat_f64_s(w), b+24, b+20, b+16, b+12, b+28, l6)
	a = m.M
	c = m.StepsLeft
	q = 0
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if q < V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e&3 != 0 {
		h = q
		goto e
	}
	Z = base.I32_rem_s(e, int32(100))
	if Z != 0 {
		h = 12
		goto e
	}
	aa = base.I32_rem_s(e, int32(400))
	if aa != 0 {
		goto n
	}
	s = 12
o:
	h = s
e:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(r+55442016+h))))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	m.StepsLeft = c - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, e, r, Y, X&255, W, ab, l6)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae - ag
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l1), base.F64_mul(f, t)))
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
i:
	l = 0
	goto j
k:
	switch l2&3 - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto a
	}
	o = 12
	if l2&o != o {
		goto c
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(u), base.F64_mul(w, v)))
	goto m
n:
	s = 0
	goto o
}
func Fn20326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, j, F, r, G, s, t, h, o, H, p, I, J, K, q int32
	var d, L, N, u, i, O, e, P, v, w, f, Q, R, c, S, T int32
	var x, U, V, W, X, y, Y, z, Z, k, aa, ab, ac, ad, ae, af int32
	var ag, ah, A, ai, aj, B, ak, al, g, am, an, ao, ap, C, D, l int32
	_, _, _ = U, af, am
	n = 0
	E = m.G0
	j = E + -64
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n < F {
		l = n
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if G == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s <= 0 {
		l = 1
		goto d
	}
	t = s
j:
	h = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if H != 0 {
		goto l
	}
	d = o
m:
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if L&N == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto n
	}
	e = u
o:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < P {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	B = Fn17180(m, j, aj, -1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20391(m, e, v, l1, B, l3)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = B
c:
	m.StepsLeft = b - 1
	am = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
b:
	C = 1
	D = h + C
	if t != D {
		h = D
		goto k
	}
	l = C
d:
	m.G0 = j - -64
	m.StepsLeft = b
	return l
h:
	l = 1
	goto d
i:
	t = 1
	goto j
l:
	p = 0
	if h < p {
		q = p
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if I <= h {
		q = p
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+h<<2)))
	q = K
f:
	d = q
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto b
n:
	m.StepsLeft = b - 1
	i = Fn17078(m, 8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 55444192
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	e = i
	goto o
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	f = Fn17180(m, j, w, -1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < R {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn17078(m, 76)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Y {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = f
	goto c
g:
	m.StepsLeft = b - 1
	Fn17338(m, A, c, l3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = f
	goto c
e:
	m.StepsLeft = b - 1
	af = Fn17192(m, x)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = f
	goto c
s:
	m.StepsLeft = b - 1
	z = Fn17078(m, 24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	k = Fn17331(m, z, 12702, 0, l3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab <= 0 {
		A = k
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto e
r:
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23198628
	x = c + 4
	m.StepsLeft = b - 1
	U = Fn17174(m, x, f, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < X {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		goto s
	}
	A = y
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto e
}
func Fn20880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, k, C, D, l, E, F, p, G, H, f, I, g, q, i, J int32
	var h, r, s, j, K, t, u, v, c, d, e, w, x, n, o, L int32
	var N, y, z, A, O, P int32
	_, _ = L, O
	B = m.G0
	k = B + -64
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C <= 0 {
		goto d
	}
e:
	m.G0 = k - -64
	m.StepsLeft = b
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	l = Fn17184(m, k, D, -1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	p = Fn17308(m, F, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
b:
	m.StepsLeft = b - 1
	O = Fn17192(m, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	m.StepsLeft = b - 1
	f = Fn17308(m, H, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if 67108863 < uint32(g) {
		goto h
	}
	q = g<<6 | 4
i:
	m.StepsLeft = b - 1
	i = Fn17078(m, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	h = i + 4
	if g == 0 {
		goto j
	}
	r = 7
	if f&r != r {
		goto k
	}
	v = h
l:
	if 7 <= uint32(f&67108863) {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if f <= 0 {
		goto b
	}
	x = f + 1
	n = p
	o = i + 68
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	L = Fn17198(m, o, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = -64
	z = 1
	A = x - z
	if uint32(z) < uint32(A) {
		x = A
		n = n - y
		o = o - y
		goto n
	}
	goto b
h:
	q = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto b
k:
	s = (f + 1) & 7
	j = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(j+4))) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(j))) = 23198628
	t = j - -64
	u = s - 1
	if u != 0 {
		s = u
		j = t
		goto o
	}
	v = t
	goto l
m:
	c = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(d)
	e = 23198628
	*(*int32)(unsafe.Add(a, uint32(c+448))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	w = c + 512
	if w != h+g<<6 {
		c = w
		goto p
	}
	goto c
	goto c
}
func Fn21153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, ae, af, ag, ah, ai, g, d, aj, ak, z, A, al, e, am int32
	var an, B, C, ao, D, j, E, l, n, F, G, H, I, J, K, L int32
	var ap, aq, o, ar, N, O, as, p, k, q, P, f, at, Q, r, au int32
	var h, av, s, t, R, S, u, T, v, U, V, W, X, Y, i, Z int32
	var aa, aw, ax, ay, az, aA, w, ab, aB, aC, aD, aE, aF, x, aG, aH int32
	var aI, aJ, ac, aK, aL, aM, aN, aO, aP, aQ, y, aR, aS int32
	_, _, _, _, _ = af, aw, az, aP, aR
	ad = m.G0
	c = ad - 128
	m.G0 = c
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 23198628
	m.StepsLeft = b - 1
	af = Fn17198(m, c - -64, l0+4)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if ah&1 != 0 {
		goto e
	}
	g = c - -64
	m.StepsLeft = b - 1
	d = Fn17184(m, c, 8832913, 3)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if z < 0 {
		goto f
	}
	A = z >> 5
g:
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&1 != 0 {
		goto h
	}
	B = e + 8
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if D < C {
		goto i
	}
	j = D >> 5
j:
	E = e + 12
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 <= l {
		goto k
	}
	n = C
l:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	F = n
m:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if G <= H {
		goto n
	}
	J = G
o:
	*(*int32)(unsafe.Add(a, uint32(B))) = J
p:
	K = 0
	L = 3
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aq&2 != 0 {
		goto q
	}
	o = ap
r:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if O&1 != 0 {
		i = 255
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = base.I32_extend16_s(O)
	if p < 0 {
		goto s
	}
	k = p >> 5
t:
	if K < k {
		goto u
	}
	q = k
v:
	P = k - q
	if L < P {
		goto w
	}
	f = P
x:
	if o == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = ar << 1
	r = o + Q
	if N < 0 {
		goto z
	}
	h = N
A:
	av = base.B2i32(f < h)
	s = base.B2i32(h < f) - av
	if f < h {
		goto B
	}
	t = h
C:
	if t <= 0 {
		i = s
		goto b
	}
	if p&2 != 0 {
		goto D
	}
	R = at
E:
	S = q<<1 + R
	if S == r {
		i = s
		goto b
	}
	u = S
	T = t + 1
	v = r
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if U == V {
		goto G
	}
	i = int32(uint32(U-V)>>15) | 1
b:
	Z = base.I32_extend8_s(i)
H:
	aa = Z
I:
	m.G0 = e + 16
	m.StepsLeft = b - 1
	aw = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aa == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	x = Fn18262(m, c - -64, l1+4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if x == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aJ&64 != 0 {
		goto L
	}
	ac = 262
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aK = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	aL = Fn738(m, l2, aK, 1, c, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aL != -1 {
		y = l2
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	aP = Fn524(m, aO, 8576012, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	y = 0
c:
	m.StepsLeft = b - 1
	aR = Fn17192(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		m.G0 = c + 128
		m.StepsLeft = b
		return y
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn18202(m, l1, 1, 8754329)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
f:
	A = ak
	goto g
h:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aa = (an ^ -1) & 1
	goto I
i:
	j = ao
	goto j
k:
	if l <= j {
		F = l
		goto m
	}
	n = j
	goto l
n:
	I = j - F
	if H <= I {
		goto p
	}
	J = I
	goto o
q:
	o = d + 6
	goto r
s:
	k = as
	goto t
u:
	q = K
	goto v
w:
	f = L
	goto x
y:
	Z = base.I32_extend8_s(base.B2i32(f != 0))
	goto H
z:
	m.StepsLeft = b - 1
	au = Fn17119(m, r+Q)
	a = m.M
	b = m.StepsLeft
	h = au
	goto A
B:
	t = f
	goto C
D:
	R = g + 6
	goto E
G:
	W = 2
	X = 1
	Y = T - X
	if X < Y {
		u = u + W
		T = Y
		v = v + W
		goto F
	}
	i = s
	goto b
J:
	ay = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	az = Fn737(m, l2, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(w-20))) = ab
	*(*uint8)(unsafe.Add(a, uint32(w-24))) = uint8(ab)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = base.I32_div_s(aD, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(w-16))) = base.I64_extend_i32_s(aF)
	y = l2
	goto c
K:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn18202(m, l1, aH, 8932209)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
L:
	ac = 6
	goto M
}
func Fn21225(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, d, R, g, S, T, o, U, V, W, X, t, u, Y int32
	var Z, aa, ab, ac, ad, ae, af, h, e, ag, v, w, p, q, x, y int32
	var ah, ai, z, i, A, j, B, aj, ak, al, C, k, f, am, D, E int32
	var r, s, F, G, an, ao, H, l, I, n, J, ap, K, L, aq, ar int32
	var N, as, at, au, av int32
	var aw, ax, ay, az, O float64
	_, _ = Y, ak
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 9221120237041090560
	if l1 != 0 {
		goto e
	}
f:
	d = l0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch R - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
	m.StepsLeft = b - 1
	Fn18202(m, l1, 1, 8677409)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
a:
	az = *(*float64)(unsafe.Add(a, uint32(c)+24))
	O = az
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return O
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < Q {
		O = math.Float64frombits(uint64(0x7ff8000000000000))
		goto m
	}
	goto f
l:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	d = au + 8
	goto g
k:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(af)+16))
	e = *(*int32)(unsafe.Add(a, _consts[98]))
	if h != e {
		goto n
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ak = Fn21224(m, aj, c+24, 0, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
i:
	ax = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(ax, float64(1000))
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_convert_i32_s(ae), float64(1000))
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if S <= 57 {
		goto p
	}
	t = g
q:
	u = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = t + u
	m.StepsLeft = b - 1
	Y = Fn4498(m, c+u, 0, 8677482, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn18202(m, l1, 1, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4984(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = 0
	m.StepsLeft = b - 1
	U = Fn4706(m, g+16, T, c+20, c+24, o, o, o)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	switch U - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	t = X
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_convert_i32_s(W), float64(1000))
	goto a
s:
	aw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(aw, float64(1000))
	goto a
b:
	m.StepsLeft = b
	return float64(0)
t:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f = *(*int32)(unsafe.Add(a, _consts[99]))
	if k != f {
		goto u
	}
	K = C
v:
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	if L == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	ay = Fn20780(m, L, c+20)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ay
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18202(m, l1, N, 8778122)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ag&1 != 0 {
		goto x
	}
	z = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(i == e)
	if i == e {
		j = A
		goto c
	}
	if i != 0 {
		z = i
		goto y
	}
	j = A
c:
	B = j
z:
	if B == 0 {
		goto t
	}
	goto o
x:
	v = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if v == 0 {
		goto A
	}
	w = v + 1
	p = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = w - 1
	x = 0
	y = base.B2i32(q != x)
	if q == x {
		j = y
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+p)))
	if ai != e {
		w = q
		p = p + 4
		goto B
	}
	j = y
	goto c
A:
	B = 0
	goto z
C:
	m.StepsLeft = b - 1
	Fn18202(m, l1, 1, 8989655)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if am&1 != 0 {
		goto D
	}
	H = k
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(l == f)
	if l == f {
		n = I
		goto d
	}
	if l != 0 {
		H = l
		goto E
	}
	n = I
d:
	J = n
F:
	if J == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ap
	goto v
D:
	D = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if D == 0 {
		goto G
	}
	E = D + 1
	r = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = E - 1
	F = 0
	G = base.B2i32(s != F)
	if s == F {
		n = G
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+r)))
	if ao != f {
		E = s
		r = r + 4
		goto H
	}
	n = G
	goto d
G:
	J = 0
	goto F
w:
	m.StepsLeft = b - 1
	Fn18202(m, l1, 1, 8763494)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, E, c, F, o, G, e, H, I, p, q, J, f, g, r, K int32
	var L, s, t, N, h, i, u, O, P, v, w, Q, j, k, x, y int32
	var z, A, R, l, S, T, U, V, W, X, Y, n, Z, aa, ab, ac int32
	var B, ad, ae, C, af, ag, ah, ai, D, aj, ak, al, am, an, ao, ap int32
	_ = S
	d = 0
	E = m.G0
	c = E - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 3 {
		goto f
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, e, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q == 0 {
		j = e
		k = p
		goto c
	}
	f = q
h:
	g = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto i
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn708(m, g, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t == 0 {
		j = g
		k = s
		goto c
	}
	h = t
j:
	i = l0 + 80
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 6 {
		goto k
	}
	v = 3
	m.StepsLeft = b - 1
	w = Fn708(m, i, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto d
	}
	j = i
	k = v
c:
	x = j
	y = k
	z = 4
	A = 9
l:
	m.StepsLeft = b - 1
	Fn691(m, A, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
d:
	if 157 <= uint32(r) {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = c + 8
	base.MemoryFill(m, n, int32(0), int32(80))
	m.StepsLeft = b - 1
	Fn21101(m, n)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if u != 0 {
		goto n
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = B
o:
	if r != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ad = Fn21857(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = ad
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	ah = Fn21099(m, af, ag, C, 0, c+8|4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	D = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if D == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, D)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[100])) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < am {
		goto r
	}
	m.StepsLeft = b - 1
	Fn21236(m, c+8, l+16, Y, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	Fn21102(m, c+8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	o = 3
	m.StepsLeft = b - 1
	Fn690(m, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		x = d
		y = d
		z = d
		A = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	f = I
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	h = L
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	l = P
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	m.StepsLeft = b - 1
	S = Fn4498(m, c+8, 0, 8484279, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn18201(m, 1, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4984(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn18189(m, c+92, c+88, h+16, u, n|4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab <= 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn18201(m, 1, 8940214)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	C = f + 16
	goto q
r:
	m.StepsLeft = b - 1
	Fn18203(m, c+8, 8778339)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto s
}
func Fn21327(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, l, W, c, X, Y, C, D, Z, aa, ab, ac, ad, n, ae, af int32
	var ag, ah, E, o, ai, aj, ak, e, p, q, F, f, G, r, al, am int32
	var an, ao, ap, g, h, H, i, I, s, t, u, aq, ar, J, v, w int32
	var x, y, K, as, at, L, z, A, N, d, j, au, O, av, aw, P int32
	var ax, Q, ay, k, R, S, az, aA, T, U, V, aB int32
	_, _, _ = Y, Z, ab
	B = 0
	m.StepsLeft = b - 1
	l = Fn17078(m, 88)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	c = Fn21520(m, l, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 55477248
	Y = base.B2i32(l0 != c)
	if l0 != c {
		goto h
	}
i:
	goto g
h:
	if l0 != c {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if p != 0 {
		goto l
	}
	J = c + 80
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = v
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aB
	goto i
j:
	C = 4
	D = c + C
	m.StepsLeft = b - 1
	Z = Fn17198(m, D, l0+C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn17224(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != 0 {
		goto n
	}
	E = 0
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	goto k
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = ag
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	N = 0
	if base.B2i32(L == N)|base.B2i32(z <= N) != 0 {
		goto b
	}
	d = 0
	j = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = *(*int32)(unsafe.Add(a, uint32(au+d)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	P = m.T0[aw].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(Q+d))) = P
	if P == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if j < ay {
		d = d + 4
		j = j + 1
		goto r
	}
	goto b
c:
	m.StepsLeft = b - 1
	K = Fn17078(m, x<<2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	L = K
	z = at
	A = y
	goto d
l:
	if 0 < e {
		goto s
	}
	i = p
	I = e
t:
	s = c + 80
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t <= I {
		L = i
		z = t
		A = s
		goto d
	}
	u = l0 + 80
	if i == 0 {
		w = u
		x = t
		y = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn17080(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	w = u
	x = ar
	y = s
	goto c
s:
	q = p
	F = e
	f = B
	G = B
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+f)))
	if r != 0 {
		goto v
	}
	g = q
	h = F
w:
	*(*int32)(unsafe.Add(a, uint32(g+f))) = 0
	H = G + 1
	if H < h {
		q = g
		F = h
		f = f + 4
		G = H
		goto u
	}
	i = g
	I = h
	goto t
v:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g = ap
	h = ao
	goto w
m:
	w = l0 + 80
	x = v
	y = J
	goto c
e:
	if d == 0 {
		goto b
	}
	k = d - 4
	R = j
	S = Q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(k+S)))
	m.StepsLeft = b - 1
	Fn17080(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(T+k))) = 0
	U = 1
	V = R - U
	if U < V {
		k = k - 4
		R = V
		S = T
		goto x
	}
	goto b
	goto e
}
func Fn21512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, k, s, t, u, O, P, Q, R, f, e, v, w, x, y int32
	var i, S, T, z, d, A, U, V, l, W, X, Y, Z, aa, n, B int32
	var C, ab, ac, ad, ae, D, af, ag, ah, ai, aj, E, ak, F, al, G int32
	var o, am, p, H, I, an, J, ao, ap, K, aq, ar, as, at, au, L int32
	var q, g, h, r, j, av, aw, ax, ay, az, aA int32
	_, _, _, _ = S, ah, ax, az
	N = m.G0
	c = N - 144
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k < s {
		goto e
	}
f:
	m.G0 = c + 144
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(t)
	u = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = k
	e = s
	v = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if w&1 != 0 {
		goto h
	}
	x = w & 30
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(x)
	y = f
	i = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	S = Fn17203(m, c+76, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if uint32(i) < 65536 {
		goto k
	}
	z = 2
l:
	d = z + y
	if e <= d {
		n = i
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+40))
	m.StepsLeft = b - 1
	l = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, A, l)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		y = d
		i = l
		goto j
	}
	n = l
m:
	B = 0
	if base.B2i32(l3 == B)|base.B2i32(d != e) == B {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, c+76, c+12, c+140)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < aj {
		goto p
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if E&1 != 0 {
		goto q
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if F&1 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto r
	}
	o = G >> 5
s:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = base.I32_extend16_s(F)
	if p < 0 {
		goto t
	}
	H = p >> 5
u:
	if o != H {
		goto b
	}
	I = c + 76
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p&2 != 0 {
		goto v
	}
	J = an
w:
	ao = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if ap&2 != 0 {
		goto x
	}
	K = ao
y:
	m.StepsLeft = b - 1
	aq = Fn24540(m, K, J, o<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aq == 0) == 0 {
		goto b
	}
	g = e
	h = d
c:
	if h < g {
		f = h
		e = g
		v = n
		goto g
	}
	r = h
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	av = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = j
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aw + (j - av)
	m.StepsLeft = b - 1
	ax = Fn17192(m, c+12)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn17192(m, c+76)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	x = 2
	goto i
k:
	z = 1
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, C, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		r = f
		j = e
		goto d
	}
	goto o
p:
	r = d
	j = e
	goto d
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32, int32, int32))(m, l1, f, d, c+12)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if L < 0 {
		goto z
	}
	q = L >> 5
A:
	g = q + (f + e - d)
	h = q + f
	goto c
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak&1 == 0 {
		goto b
	}
	g = e
	h = d
	goto c
r:
	o = al
	goto s
t:
	H = am
	goto u
v:
	J = c + 18
	goto w
x:
	K = c + 82
	goto y
z:
	q = au
	goto A
}
func Fn21804(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, g, j, B, C, k, D, b, o, p, q, f, d, E, F, G int32
	var H, I, J, K, r, L, s, t, N, O, i, u, h, v, P, Q int32
	var l, n, R, S, T, w, x, U, V, W, X, Y, Z, aa, ab, y int32
	var ac, z, ad, ae, e int32
	A = m.G0
	g = A - 16
	m.G0 = g
	j = -1
	if l0 == 0 {
		e = j
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < B {
		e = j
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = c - 1
	k = Fn18115(m, C)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(o)
	p = -1
	if k < o {
		goto h
	}
	q = k
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f < k {
		goto j
	}
	d = q
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if E != 0 {
		goto l
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(L)
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != -1 {
		e = s
		goto b
	}
c:
	t = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < N {
		e = t
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d - 1
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if X != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn21805(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aa {
		e = t
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == -1 {
		goto p
	}
	z = y
q:
	m.StepsLeft = c - 1
	Fn21799(m, ab, z, l1)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = ae
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
h:
	q = p
	goto i
j:
	d = p
	goto k
l:
	if d != f {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = c - 1
	Fn21799(m, I, f, g+12)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < K {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
f:
	e = j
	goto b
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H+d <= f {
		goto c
	}
	goto s
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != -1 {
		goto t
	}
	l = d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	n = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	m.StepsLeft = c - 1
	Fn21799(m, R, n, l1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T != f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	goto d
t:
	u = 1
	h = i + u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v+i<<(uint(u)%32)))))
	if base.B2i32(h == f)|base.B2i32(P&64512 != 55296) != 0 {
		n = h
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v+h<<1))))
	if Q&64512 != 56320 {
		n = h
		goto g
	}
	l = i + 2
	goto u
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn21799(m, x, d+w, l1)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
v:
	m.StepsLeft = c - 1
	Fn21799(m, x, d+1, l1)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = c - 1
	Fn21805(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = ac
	goto q
}
func Fn22001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	d := m.M
	var u, C, e, c, n, v, i, r, j, f, D, g, w, k, h, o int32
	var s, x, y, z, p, A, q, t, B, a, b int32
	u = *(*int32)(unsafe.Add(d, uint32(l0)))
	C = *(*int32)(unsafe.Add(d, uint32(l1)))
	e = u + C
	c = u
	n = 0
g:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if uint32(e) <= uint32(c) {
		goto d
	}
	v = l2 + n
	if uint32(l2+l3<<2) <= uint32(v) {
		goto d
	}
	i = c + 1
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	j = base.I32_extend8_s(r)
	if 0 <= j {
		goto h
	}
	if 6 <= uint32((j+95)&255) {
		goto i
	}
	if uint32(e) <= uint32(i) {
		a = -1
		b = i
		goto a
	}
j:
	o = c + 2
	s = -1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((x+95)&255) {
		a = s
		b = o
		goto a
	}
	y = r*94 + x
	if 23985 < uint32(y) {
		a = s
		b = o
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(d, uint32(y<<1)+uint32(_consts[101]))))
	if z == 0 {
		a = s
		b = o
		goto a
	}
	a = z
	b = o
a:
	*(*int32)(unsafe.Add(d, uint32(v))) = a
	c = b
	n = n + 4
	goto g
e:
	p = c + 4
	A = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	if uint32((A+1)&255) < 162 {
		a = f
		b = p
		goto a
	}
	q = h*94 + A - 15134
	if g|base.B2i32(8852 <= uint32(q)) == 0 {
		t = 55945232
		goto f
	}
	if base.B2i32(g != 1)|base.B2i32(7811 <= uint32(q)) == 0 {
		t = 55962624
		goto f
	}
	if base.B2i32(g != 13)|base.B2i32(6750 < uint32(q)) != 0 {
		a = f
		b = p
		goto a
	}
	t = 55977936
f:
	B = int32(*(*uint16)(unsafe.Add(d, uint32(t+q<<1-322))))
	if B == 0 {
		a = f
		b = p
		goto a
	}
	a = B
	b = p
	goto a
b:
	if uint32(e) <= uint32(k) {
		a = f
		b = k
		goto a
	}
	goto e
d:
	*(*int32)(unsafe.Add(d, uint32(l1))) = e - c
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = l
	return n >> 2
h:
	a = r
	b = i
	goto a
c:
	if base.B2i32(g != 13)|base.B2i32(231 < uint32(h))|base.B2i32(uint32(e) <= uint32(k)) != 0 {
		a = f
		b = k
		goto a
	}
	goto e
k:
	if g != 1 {
		goto c
	}
	if uint32(h) < 243 {
		goto b
	}
	goto c
i:
	if base.B2i32(base.B2i32(j == -61)|base.B2i32(59 < uint32((j+62)&255)) == 0)&base.B2i32(uint32(i) < uint32(e)) != 0 {
		goto j
	}
	f = -1
	if base.B2i32(j != -114)|base.B2i32(uint32(e) <= uint32(i)) != 0 {
		a = f
		b = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	g = D - 161
	w = c + 2
	if base.B2i32(13 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8195 == 0)|base.B2i32(uint32(e) <= uint32(w)) != 0 {
		a = f
		b = w
		goto a
	}
	k = c + 3
	h = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	if uint32(h) < 161 {
		a = f
		b = k
		goto a
	}
	if g != 0 {
		goto k
	}
	if uint32(h) < 167 {
		goto b
	}
	if base.B2i32(h == 195)|base.B2i32(60 <= uint32((h+62)&255)) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn22042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, u, v, k, w, x, d, l, n, o, p, y int32
	var z, A, B, q, C, D, E, F, r, G, H, I, J, s, K, L int32
	var N, O, t, P, Q, R, S, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	switch l0 - 14 {
	case 0:
		goto l
	case 1:
		e = 0
		goto c
	default:
	}
	if l0 == 27 {
		goto m
	}
	g = c & 16
	h = 0
	if base.B2i32(g == h)|base.B2i32(93 < uint32(l0-33)) == h {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(127 < uint32(l0))|g == 0 {
		goto o
	}
	k = -1
	m.StepsLeft = b - 1
	w = m.T0[j].(func(*base.Module, int32, int32) int32)(m, k, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	f = k
d:
	m.StepsLeft = b
	return f
e:
	m.StepsLeft = b
	return -1
a:
	f = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	goto a
l:
	e = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	if l0 == 67 {
		goto a
	}
	t = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if 0 <= R {
		goto a
	}
	f = t
	goto d
j:
	if l0 == 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	s = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, s, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 <= N {
		goto a
	}
	f = s
	goto d
i:
	if l0 == 36 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	r = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, r, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 <= I {
		goto a
	}
	f = r
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 16
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(d-33) <= 37 {
		goto r
	}
	if base.B2i32(d == 73)|base.B2i32(93 < uint32(l0-33))|base.B2i32(56 <= uint32(d-71)) != 0 {
		goto f
	}
	l = l0 + d*94 - 6674
	if 5202 < uint32(l) {
		goto g
	}
	n = l<<1 + 55769246
s:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		p = o
		goto t
	}
g:
	p = -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, p, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A < 0 {
		goto e
	}
	goto a
m:
	e = c + 2
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = 17
	goto c
o:
	m.StepsLeft = b - 1
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if 0 <= u {
		goto a
	}
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	q = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	f = q
	goto d
r:
	if 94 <= uint32(l0-33) {
		goto f
	}
	if base.B2i32(d == 34)&base.B2i32(102 <= uint32(l0)) != 0 {
		goto g
	}
	n = d*380 + l0<<1 + 55742450
	goto s
q:
	e = c + 1
	goto c
p:
	e = c + 1
	goto c
}
func Fn22045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, i, v, w, x, y, j, k, h, f, l, n int32
	var e, z, A, B, C, o, D, E, F, G, p, H, I, J, K, L int32
	var q, N, O, P, Q, d, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if l0 == 126 {
		d = c + 2
		goto a
	}
	if c == 16 {
		goto m
	}
	if base.B2i32(127 < uint32(l0))|c != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if 0 <= t {
		goto c
	}
h:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return g
c:
	g = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto c
l:
	p = 0
	if base.B2i32(l0 != 125)|base.B2i32(c != 18) == p {
		d = p
		goto a
	}
	switch l0 - 123 {
	case 0:
		goto n
	case 1, 2:
		goto f
	case 3:
		goto o
	default:
	}
	if l0 == 10 {
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c - 2
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, q, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto c
	}
	g = q
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	if 93 < uint32(l0-33) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 93 < uint32(j-33) {
		goto i
	}
	k = 192
	h = l0 + j*k
	f = h - k
	switch h - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if f == 6180 {
		e = 12539
		goto e
	}
r:
	if base.B2i32(f&32736 == 7200)|base.B2i32(uint32(f-6368) < 11) != 0 {
		goto j
	}
	l = h - 128
	if base.B2i32(l == 6499)|base.B2i32(uint32(f-7547) < 10) != 0 {
		goto j
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[102]))))
	if n != 0 {
		e = n
		goto e
	}
j:
	e = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 0 {
		goto h
	}
	goto c
g:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, i, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto c
	}
	g = i
	goto d
m:
	if base.B2i32(71 < uint32(l0-48))&base.B2i32(9 <= uint32(l0-33)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 17
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	o = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, o, D)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto c
	}
	g = o
	goto d
s:
	e = 8741
	goto e
q:
	e = 8213
	goto e
p:
	d = c - 2
	goto a
o:
	if c != 2 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 126, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = L - 2
	goto a
n:
	if c != 2 {
		goto f
	}
	d = 16
	goto a
}
func Fn23159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, p, c, g, H, I, h, J, K, L, q, r, N, s, t, O int32
	var P, Q, R, S, T, i, j, u, f, v, k, U, e, V, w, W int32
	var l, X, Y, d, x, y, Z, n, aa, z, o, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, A, B, ak, al, am, C, an, D, ao, ap, E, F int32
	var aq, ar int32
	_ = al
	G = m.G0
	p = 16
	c = G - p
	m.G0 = c
	g = l1 + p
	*(*int32)(unsafe.Add(b, _consts[103])) = g
	if l5 != 1 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		goto b
	}
	I = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(I)
	m.StepsLeft = a - 1
	h = Fn5041(m, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(b, _consts[104])) = uint8(K)
	m.StepsLeft = a - 1
	Fn105(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(b, _consts[105])) = q
	r = 57530296
	m.StepsLeft = a - 1
	N = Fn4554(m, r, 8953870, 3)
	b = m.M
	a = m.StepsLeft
	s = 0
	*(*uint8)(unsafe.Add(b, _consts[106])) = uint8(base.B2i32(N != s))
	t = 4
	m.StepsLeft = a - 1
	O = Fn4554(m, r, 8809325, t)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, _consts[107])) = uint8(base.B2i32(O != s))
	m.StepsLeft = a - 1
	Fn4557(m, 57653372, t, 14999, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4557(m, 57653328, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4557(m, 57653052, 4, 14999, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4557(m, 57653100, 4, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 257
	*(*uint16)(unsafe.Add(b, _consts[108])) = uint16(T)
	i = h
	j = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = c + 10
	f = c + 12
	if i != 0 {
		k = i
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		k = v
		goto d
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	D = 0
	*(*uint8)(unsafe.Add(b, _consts[104])) = uint8(D)
	*(*uint8)(unsafe.Add(b, _consts[109])) = uint8(D)
	m.StepsLeft = a - 1
	Fn4616(m, 57653372)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57653328)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = 44
	base.MemoryCopy(m, int32(57653372), int32(57653052), E)
	base.MemoryCopy(m, int32(57653328), int32(57653100), E)
	F = 8
	*(*int32)(unsafe.Add(b, _consts[110])) = F
	*(*int32)(unsafe.Add(b, _consts[111])) = F
	m.StepsLeft = a - 1
	Fn4620(m, 57623920)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.MemoryFill(m, int32(57623920), int32(0), int32(44))
	m.StepsLeft = a - 1
	Fn4984(m, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	U = Fn24560(m, k, u)
	b = m.M
	a = m.StepsLeft
	e = U + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if V == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn24548(m, e, u)
	b = m.M
	a = m.StepsLeft
	l = W + e
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	d = e
	goto c
g:
	w = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = w
	d = w
	goto c
h:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Y)
	*(*int32)(unsafe.Add(b, uint32(f))) = l + 1
	d = e
	goto c
f:
	x = 58
	m.StepsLeft = a - 1
	y = Fn24545(m, d, x)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if Z == x {
		goto i
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aa = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	z = aa
l:
	o = 0
	m.StepsLeft = a - 1
	ab = Fn23161(m, d, z, o, o, c+4, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(B)+232)) = j
	ak = *(*int32)(unsafe.Add(b, uint32(B)+180))
	m.StepsLeft = a - 1
	al = Fn3172(m, ak, 3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	an = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(an)+180)) = C
	i = C
	j = j + 1
	goto e
i:
	n = y
	goto j
k:
	z = n - d
	goto l
m:
	ad = 0
	*(*uint16)(unsafe.Add(b, _consts[108])) = uint16(ad)
	m.StepsLeft = a - 1
	Fn4984(m, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57653052)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[111])) = 8
	m.StepsLeft = a - 1
	Fn4616(m, 57653100)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[110])) = 8
	m.StepsLeft = a - 1
	Fn4616(m, 57653372)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4616(m, 57653328)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4620(m, 57623920)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	base.MemoryFill(m, int32(57623920), A, int32(44))
	*(*uint8)(unsafe.Add(b, _consts[104])) = uint8(A)
	goto b
}
func Fn23184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, z, o, k, A, p, q, r, B, d, s, c, C, e, D int32
	var E, F, G, H, I, J, t, K, L, N, O, u, P, l, Q, v int32
	var R, S, f, T, w, U, V, x, n, W, X, Y, Z, aa, ab, y int32
	var ac, ad, ae, af, j, g int32
	h = -1
	if 49 < uint32(l2) {
		goto d
	}
	switch l3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if base.B2i32(uint32(r-46) < 2)|base.B2i32(r == 0) != 0 {
		g = h
		goto c
	}
f:
	B = m.G0
	d = B - 144
	m.G0 = d
	s = l1 - l0 + l2
	m.StepsLeft = a - 1
	c = Fn5042(m, l0, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn1443(m, c, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
m:
	t = 0
	m.StepsLeft = a - 1
	K = Fn3209(m, c, t, d, t)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	if l4 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn24541(m, c, 47, P+1)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto o
	}
p:
	v = 0
	m.StepsLeft = a - 1
	R = Fn3209(m, c, v, d, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	y = 1
	j = int32(uint32(ab)>>14)&y - y
e:
	m.G0 = d + 144
	g = j
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return -1
j:
	m.StepsLeft = a - 1
	k = Fn24561(m, l1, 8556715)
	b = m.M
	a = m.StepsLeft
	if k == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	if A == 47 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k)+5)))
	if base.B2i32(uint32(p-46) < 2)|base.B2i32(p == 0) != 0 {
		g = h
		goto c
	}
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32(q-46) < 2 {
		goto d
	}
	if q != 0 {
		goto f
	}
	g = h
	goto c
k:
	m.StepsLeft = a - 1
	i = Fn24561(m, l1, 8556715)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto d
	}
	if l1 != i {
		goto r
	}
s:
	if uint32(l1+l2-i) < 5 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+5)))
	if base.B2i32(uint32(o-46) < 2)|base.B2i32(o == 0) != 0 {
		goto f
	}
	g = h
	goto c
r:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if z == 47 {
		g = h
		goto c
	}
	goto s
h:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = 0
	goto e
i:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	E = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	F = Fn4554(m, 57653052, e, E)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(b, _consts[108])))
	if G == 1 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn4984(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
t:
	m.StepsLeft = a - 1
	H = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn4554(m, 57653372, e, H)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		goto i
	}
	goto u
n:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if O&64 != 0 {
		j = -1
		goto e
	}
	if l4 == 1 {
		goto v
	}
	u = 0
w:
	j = u
	goto e
v:
	u = -1
	goto w
b:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = -1
	goto e
o:
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(Q)
	goto p
x:
	m.StepsLeft = a - 1
	Fn4984(m, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn1443(m, c, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn24561(m, f, c)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto y
	}
z:
	m.StepsLeft = a - 1
	V = Fn24553(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn24541(m, f, 47, V+1)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto x
	}
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(n)
	m.StepsLeft = a - 1
	W = Fn3209(m, f, n, d, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, f)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+25)))
	if Z&64 == 0 {
		goto b
	}
	goto h
y:
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(s+w))) = uint8(U)
	goto z
}
func Fn23632(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, F, ag, ah, h, ai, aj, ak, al, G, am, an, ao, ap int32
	var aq, ar, as, i, at, j, au, av, aw, ax, ay, az, e, d, v, w int32
	var aA, l, k, aB, x, y, H, I, f, n, aC, aD, J, g, o, aE int32
	var aF, aG, K, aH, L, aI, N, O, p, aJ, aK, z, P, aL, aM, A int32
	var B, aN, Q, C, R, q, r, aO, S, aP, aQ, T, D, U, E, V int32
	var s, t, aR, aS, W, aT, u, aU, aV, X, aW, Y, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4 int32
	var a5, Z, a6, a7 float64
	var aa, ab, ac, ad, a8, a9 int64
	_, _, _, _ = ai, aL, a0, a2
	ae = m.G0
	c = ae - 16
	m.G0 = c
	if l1 == 0 {
		goto n
	}
o:
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn23583(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != -1 {
		goto p
	}
q:
	ar = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(ar)
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F < ag {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, _consts[113]))
	if base.F64_gt(a5, float64(0)) != 0 {
		goto r
	}
	G = F
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G + am
	goto o
r:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	ah = m.G0
	h = ah - 16
	m.G0 = h
	if c != 0 {
		goto t
	}
u:
	m.G0 = h + 16
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = base.F64_add(base.F64_div(base.F64_convert_i64_s(a8), float64(1e+06)), base.F64_convert_i64_s(a9))
	a6 = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_lt(Z, a6) != 0 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, _consts[113]))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(Z, a7)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = al
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	ai = Fn24361(m, 0, 1000, h+8)
	a = m.M
	b = m.StepsLeft
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = 1000000000
	ad = base.I64_div_u_s(ab, ac)
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	aj = base.I32_div_u_s(base.I32_wrap_i64(ab-ad*ac), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(aj)
	goto u
v:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if as != 10 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if at != 7 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(au) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn4586(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 != 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay - 1
i:
	az = *(*int32)(unsafe.Add(a, _consts[115]))
	e = *(*int32)(unsafe.Add(a, uint32(az)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v <= 47 {
		goto w
	}
x:
	l = d + 16
	k = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = base.B2i32(aB == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(l+x))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		g = k
		goto a
	}
	H = w - x
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= y) != 0 {
		g = k
		goto a
	}
	f = y - 48
	n = x + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if w == n {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	J = (aD - 48) & 255
	if 9 < uint32(J) {
		g = k
		goto a
	}
	f = f*10 + J
	n = n + 1
	goto y
b:
	m.StepsLeft = b
	return
p:
	aq = *(*int32)(unsafe.Add(a, _consts[116]))
	if aq == 2 {
		goto v
	}
	goto q
e:
	m.StepsLeft = b - 1
	a2 = Fn23588(m, 1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(a4)
	goto d
j:
	t = 0
	if s == t {
		u = t
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aR != 7 {
		u = t
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	W = Fn4554(m, aS, 8788470, 13)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		u = t
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	u = base.B2i32(aT == 3)
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aV = aU | u
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aV)
	X = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aW != 0 {
		goto A
	}
B:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a0 = Fn4590(m, aY, aZ, X)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto e
c:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto C
	}
	A = P
D:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B+(aN|A)<<2)))
	if Q == -1 {
		goto k
	}
	C = Q + B
	R = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if R == d {
		E = C
		goto l
	}
	q = C
	r = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aO != A) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != aP {
		goto m
	}
	m.StepsLeft = b - 1
	aQ = Fn24540(m, r+16, d+16, S)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		E = q
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if T == -1 {
		goto k
	}
	D = T + B
	U = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if U != d {
		q = D
		r = U
		goto E
	}
	E = D
l:
	V = E
F:
	s = V
	goto j
w:
	if v != 45 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aA-58)&255) < 246 {
		goto c
	}
	goto x
G:
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aE&4 != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = L + (aI|o)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto g
	}
	p = O + L
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aJ {
		goto J
	}
K:
	N = p + 12
	goto I
a:
	goto G
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aC == 45 {
		goto L
	}
	if f < 0 {
		g = k
		goto a
	}
M:
	g = 1
	goto a
L:
	if f-1 < 0 {
		g = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - f
	goto M
N:
	s = z
	goto j
h:
	goto N
g:
	z = 0
	goto h
H:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aF) <= uint32(o) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = aG + o<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aH != 0 {
		z = K
		goto h
	}
	goto g
J:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aK == 0 {
		z = p
		goto h
	}
	goto K
C:
	m.StepsLeft = b - 1
	aL = Fn4538(m, d)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aM
	goto D
k:
	V = 0
	goto F
A:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX + 1
	goto B
}
func Fn23674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, D, E, F, G, H, p, i, q, r, j, I, s, J int32
	var t, K, g, L, u, N, v, w, x, k, O, y, P, h, Q, R int32
	var l, S, f, T, n, U, V, W, X, z, Y, Z, aa, ab, ac, A int32
	var ad, ae, B, af, o, ag, ah, ai, C, aj, ak int32
	_ = W
	e = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -20
	m.StepsLeft = b - 1
	E = Fn728(m, D, 9026034, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = p - 72
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q != 0 {
		goto h
	}
i:
	j = 0
	m.StepsLeft = b - 1
	Fn4523(m, j, 8754710, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = j
j:
	J = *(*int32)(unsafe.Add(a, uint32(p-44)))
	if J == 3 {
		goto k
	}
	m.StepsLeft = b - 1
	g = Fn23653(m, i, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if k == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = O + 1
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn5433(m, P, d+-28)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if h != 0 {
		goto m
	}
	l = R
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	f = Fn5476(m, g, 0, l, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if U == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	z = Fn5516(m, g, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ab = Fn5439(m, f, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = ab
q:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ad|ae == 0 {
		o = e
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if B == 0 {
		o = e
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = af
e:
	m.StepsLeft = b - 1
	Fn23662(m, i, f, l1, 0, l, o, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		s = r
		goto j
	}
	goto i
k:
	t = 0
	m.StepsLeft = b - 1
	Fn24279(m, t, 2, 8502207, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	u = 0
	m.StepsLeft = b - 1
	Fn24279(m, u, 2, 8719226, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	l = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	W = Fn5439(m, f, n, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
p:
	A = z
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23998(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	f := m.M
	var p, A, q, Y, r, j, a, k, b, B, g, Z, C, s, l, t int32
	var D, E, F, G, u, H, I, v, J, K, w, x, y, aa, L, n int32
	var z, o, N, O, P, c, d, e, Q, R, S, T, U, V, W, h int32
	var X int32
	_ = Z
	p = 0
	if l0 == p {
		goto f
	}
	A = *(*int32)(unsafe.Add(f, uint32(l0)+8))
	if A == 0 {
		goto g
	}
	X = A
h:
	m.StepsLeft = i
	return X
f:
	m.StepsLeft = i
	return 1
g:
	q = int32(*(*uint16)(unsafe.Add(f, uint32(l0)+4)))
	if q == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(f, uint32(l0)))
	r = 1
	j = 0
	a = p
j:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	k = j + Y
	b = int32(*(*uint8)(unsafe.Add(f, uint32(k))))
	if 0 <= base.I32_extend8_s(b) {
		goto k
	}
	g = 1
	Z = base.B2i32(b&224 == 192)
	if b&224 == 192 {
		goto l
	}
	if b&240 == 224 {
		goto m
	}
	C = 0
	if b&248 != 240 {
		c = C
		d = a
		e = g
		goto a
	}
	s = C
	l = 3
	t = 7
c:
	D = j + l
	if uint32(q) <= uint32(D) {
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(f, uint32(k)+1)))
	if E&192 != 128 {
		goto o
	}
	F = b & t
	G = F << 6
	u = G | E&63
	if b&224 == 192 {
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(f, uint32(k)+2)))
	if H&192 != 128 {
		goto q
	}
	I = u << 6
	v = I | H&63
	if s != 0 {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(f, uint32(k)+3)))
	if J&192 != 128 {
		goto s
	}
	K = v << 6
	w = K | J&63
	x = K
	y = v
d:
	aa = *(*int32)(unsafe.Add(f, uint32(l<<2)+uint32(_consts[117])))
	if uint32(w) < uint32(aa) {
		goto t
	}
	L = 0
	if base.B2i32(y&131040 == 864)|base.B2i32(1114111 < uint32(x)) != 0 {
		c = L
		d = a
		e = g
		goto a
	}
	n = L
	z = D
	o = a
e:
	N = z + 1
	if uint32(N) < uint32(q) {
		r = n
		j = N
		a = o
		goto j
	}
	O = n
	P = o
u:
	c = O
	d = P
	e = 0
a:
	switch l1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2, 3:
		goto x
	default:
		h = 4
	case 5:
		goto y
	}
b:
	*(*int32)(unsafe.Add(f, uint32(l0)+8)) = h
	X = h
	goto h
i:
	O = 1
	P = p
	goto u
k:
	if int32(1)<<(uint(b)%32)&9728 != 0 {
		goto z
	}
	B = 0
A:
	if base.B2i32(31 < uint32(b))|B != 0 {
		n = r
		z = j
		o = a
		goto e
	}
	n = r
	z = j
	o = 1
	goto e
z:
	B = base.B2i32(uint32(b) <= 13)
	goto A
l:
	s = 0
	l = 1
	t = 31
	goto c
m:
	s = 1
	l = 2
	t = 15
	goto c
n:
	c = 0
	d = a
	e = g
	goto a
o:
	c = 0
	d = a
	e = g
	goto a
p:
	w = u
	x = G
	y = F
	goto d
q:
	c = 0
	d = a
	e = g
	goto a
r:
	w = v
	x = I
	y = u
	goto d
s:
	c = 0
	d = a
	e = g
	goto a
t:
	c = 0
	d = a
	e = g
	goto a
y:
	h = 5
	goto b
v:
	T = 1
	if (c^-1|d)&T == 0 {
		h = T
		goto b
	}
	U = 4
	if c&d != 0 {
		goto B
	}
	V = 3
C:
	if e != 0 {
		goto D
	}
	W = V
E:
	h = W
	goto b
w:
	if d != 0 {
		goto F
	}
	R = 1
G:
	if c != 0 {
		goto H
	}
	S = 5
I:
	h = S
	goto b
x:
	if e != 0 {
		goto J
	}
	Q = 2
K:
	h = Q
	goto b
J:
	Q = 5
	goto K
F:
	R = 5
	goto G
H:
	S = R
	goto I
B:
	V = U
	goto C
D:
	W = U
	goto E
}
func Fn24263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, k, x, y, z, A, B, C, D, E, l, n, g, F, G int32
	var H, o, I, J, K, L, N, O, P, Q, R, h, p, S, q, r int32
	var T, i, U, f, V, e, W, s, j, X, Y, Z, t, u, v, aa int32
	var ab, ac, ad, d, ae, af, ag int32
	var ah, ai int64
	w = m.G0
	c = w - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	if l2 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 108
	m.StepsLeft = b - 1
	C = Fn728(m, B, 8617516, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = E - 32
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn4527(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 36
	m.StepsLeft = b - 1
	z = Fn728(m, k, 8861128, c+32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto c
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	m.StepsLeft = b - 1
	x = Fn728(m, k, 8617530, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != -1 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	G = Fn24204(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	if l2 != 0 {
		goto k
	}
	ah = int64(*(*int32)(unsafe.Add(a, uint32(c)+108)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	P = Fn24060(m, g, ah, O, c+40)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g != 0 {
		goto j
	}
	goto h
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = 0
	p = c + 40
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = S - 32
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto l
	}
	i = h
m:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if base.B2i32(i == 0)|base.B2i32(U != 114) != 0 {
		d = h
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	f = Fn24141(m, i, ai, R)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		d = h
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X + 1
	if f == s {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	t = int32(uint32(Z)>>6) & 1
o:
	if 0 < t {
		goto p
	}
	u = 56365180
q:
	m.StepsLeft = b - 1
	v = Fn3170(m, u, e, 0, 8808670)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	ac = Fn5041(m, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+96)) = ac
	d = v
e:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if I == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	L = Fn24139(m, g, o+16, K, c+40)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	i = T
	goto m
n:
	t = -1
	goto o
p:
	u = 56365144
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	ag = af | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(ag)
	goto b
}
func Fn24480(m *base.Module, l0 float32) float32 {
	var h, c, n, i, b, o int32
	var p, f, g, q, a, j, r, e, s, t, u, d, v, w, k, x float32
	var y, z, A, l float32
	h = base.I32_reinterpret_f32(l0)
	c = h & 2147483647
	if 1100331076 <= uint32(c) {
		goto d
	}
	if uint32(c) < 1051816473 {
		goto e
	}
	if 1065686417 < uint32(c) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float32(-9.058001e-06)
	g = base.F32_add(l0, float32(0.6931381))
b:
	q = base.F32_sub(g, f)
	a = q
	b = i
	j = base.F32_sub(base.F32_sub(g, q), f)
g:
	r = base.F32_mul(a, float32(0.5))
	e = base.F32_mul(a, r)
	s = base.F32_add(base.F32_mul(e, base.F32_add(base.F32_mul(e, float32(0.001580717)), float32(-0.033333212))), float32(1))
	t = base.F32_sub(float32(3), base.F32_mul(s, r))
	u = base.F32_mul(e, base.F32_div(base.F32_sub(s, t), base.F32_sub(float32(6), base.F32_mul(a, t))))
	if b == 0 {
		goto h
	}
	d = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(u, j)), j), e)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	o = b << 23
	w = base.F32_reinterpret_i32(o + 1065353216)
	if 57 <= uint32(b) {
		goto k
	}
	y = float32(1)
	z = base.F32_reinterpret_i32(1065353216 - o)
	if uint32(b) <= 22 {
		goto l
	}
	A = base.F32_add(base.F32_sub(a, base.F32_add(d, z)), y)
m:
	l = base.F32_mul(A, w)
c:
	return l
e:
	if uint32(c) < 855638016 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float32(0)
	goto g
a:
	n = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l0, float32(1.442695)), base.F32_copysign(float32(0.5), l0)))
	p = base.F32_convert_i32_s(n)
	i = n
	f = base.F32_mul(p, float32(9.058001e-06))
	g = base.F32_add(l0, base.F32_mul(p, float32(-0.6931381)))
	goto b
d:
	if 2139095040 < uint32(c) {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if uint32(c) < 1118925336 {
		goto a
	}
	return base.F32_mul(l0, float32(1.7014118e+38))
n:
	return float32(-1)
f:
	i = 1
	f = float32(9.058001e-06)
	g = base.F32_add(l0, float32(-0.6931381))
	goto b
h:
	return base.F32_sub(a, base.F32_sub(base.F32_mul(a, u), e))
j:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto o
	}
	v = base.F32_sub(a, d)
	return base.F32_add(base.F32_add(v, v), float32(1))
i:
	return base.F32_add(base.F32_mul(base.F32_sub(a, d), float32(0.5)), float32(-0.5))
o:
	return base.F32_mul(base.F32_sub(d, base.F32_add(a, float32(0.5))), float32(-2))
k:
	k = base.F32_add(base.F32_sub(a, d), float32(1))
	if b == 128 {
		goto p
	}
	x = base.F32_mul(k, w)
q:
	return base.F32_add(x, float32(-1))
p:
	x = base.F32_mul(base.F32_add(k, k), float32(1.7014118e+38))
	goto q
l:
	A = base.F32_add(base.F32_sub(y, z), base.F32_sub(a, d))
	goto m
}
func Fn24864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, j, t, c, g, u, n, v, k, w, f, i, l, o, p int32
	var x, y, z, A, B, h, d, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, q, r, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	_ = F
	e = 0
	s = m.G0
	j = s - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	t = m.G0
	c = t - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e
	if l0 == e {
		h = e
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		h = e
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n < 2 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(v+n<<2-8)))
	if k == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	i = g
	l = base.B2i32(w == 0)
c:
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	if l == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 9033994, c - -64)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = f
	d = i
b:
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	D = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, D, 9032961, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn5091(m, c+92, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if H != 0 {
		goto j
	}
k:
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5533(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, r, 9033994, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, _consts[120]))
	Y = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, X, 9076877, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5533(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = c + 96
	m.G0 = j + 16
	m.StepsLeft = b
	return
f:
	f = g
	i = e
	l = e
	goto c
g:
	f = g
	i = e
	l = 1
	goto c
h:
	h = 0
	d = g
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, p, 9033954, c+80)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		h = f
		d = i
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, J, 8527702, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	O = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, r, 9033954, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
