package p109

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p103"
	"unsafe"
)

func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, d, A, B, h, i, C, q, j, k, l, r, s, t, n int32
	var u, o, D, v, E, F, e, G, H, I, w, J, K, L, N, O int32
	var p, P, Q, x, f, R, S, T, g, U, V, y, W, X, Y int32
	z = m.G0
	c = z - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if h != l4 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = D
c:
	m.StepsLeft = b - 1
	G = Fn189(m, d, l2, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if l2 != 0 {
		goto j
	}
	w = e
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+52))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn190(m, l0, d+48, e, w, l2, int32(uint32(J&8388608)>>23), K&805306368)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if N&16 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if p&1 != 0 {
		goto l
	}
	x = p
m:
	f = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn193(m, c+16, f, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = A
	goto c
g:
	e = 0
	goto c
d:
	m.StepsLeft = b - 1
	v = Fn3261(m, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8736204, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != C {
		goto d
	}
	q = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = l4 + q
	l = h + q
	r = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto p
	}
	o = s - t
e:
	if o != 0 {
		goto d
	}
	goto i
p:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto o
	}
	o = j
	goto e
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	w = I
	goto k
l:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+p)))
	x = Q
	goto m
n:
	m.StepsLeft = b - 1
	Fn4420(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, w, l, h, x, f, y, c, i, z, A, B, n, C, o, p int32
	var D, E, F, q, r, G, H, I, g, J, j, K, L, d, k, N int32
	var O, P, s, Q, t, u, R, S, v int32
	if l2 != 0 {
		goto g
	}
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if uint32(J) <= uint32(g) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1+g<<2)))
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+64))
	L = *(*int32)(unsafe.Add(b, uint32(j)+60))
	d = L
	k = K * 24
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(d+20)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = *(*int32)(unsafe.Add(b, uint32(s)+4))
	t = int32(uint32(Q) >> 6)
	u = 1
	R = P | t&u
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(R)
	if (l4^t)&u != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn392(m, O, s, l0, 0, l3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	v = 24
	d = d + v
	k = k - v
	goto i
b:
	m.StepsLeft = a
	return
g:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if uint32(w) <= uint32(e) {
		goto b
	}
	l = e << 2
	h = *(*int32)(unsafe.Add(b, uint32(l1+l)))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+64))
	f = l2 + l
	y = *(*int32)(unsafe.Add(b, uint32(h)+60))
	c = y
	i = x * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4614(m, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn5027(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
e:
	e = e + 1
	goto j
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(c+20)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	C = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = int32(uint32(C) >> 6)
	p = 1
	D = B | o&p
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(D)
	if (l4^o)&p != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn392(m, A, n, l0, E, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	q = 24
	c = c + q
	i = i - q
	goto k
a:
	m.StepsLeft = a
	return
c:
	g = g + 1
	goto h
}
func Fn401(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, k, x, l, y, n, o, e, z, A, g, h, B int32
	var C, D, f, i, E, c, F, j, p, G, H, I, q, J, r, K int32
	var s, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, t, ah, ai, aj, ak, al, am int32
	_, _, _ = G, ah, al
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u&4 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (y|l0)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	e = o + l
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == z {
		goto g
	}
h:
	n = e + 12
	goto f
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f = C
	i = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn389(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn4613(m, d, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	goto i
c:
	g = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(v) <= uint32(l0) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = w + l0<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if x != 0 {
		g = k
		goto d
	}
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A == 0 {
		g = e
		goto d
	}
	goto h
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if E == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aa = Fn364(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 2 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn363(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = f + (B<<1&8 ^ 24)
	i = i - 1
	goto j
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 1
	m.StepsLeft = b - 1
	ah = Fn382(m, ae, af, ag, t, t)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn387(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 2 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn388(m, U, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = c + 160
	J = *(*int32)(unsafe.Add(a, uint32(c)+316))
	r = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	s = Fn403(m, q, J, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+316))
	O = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn404(m, q, N, r, O, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p&524288 == 0 {
		goto b
	}
	G = 46101392
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn401(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn493(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, w, b, x, j, k, y, d, z, e, l, A, B, f, n, o int32
	var p, q, r, s, t, C, D, E, g, F, u, G, H, I, J, v int32
	var K, h, L int32
	_ = H
	i = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = 1
	if x != j {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 1 {
		goto f
	}
	l = l0 + 48
	m.StepsLeft = c - 1
	A = Fn726(m, l, b+32, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto g
	}
	n = 13
h:
	if f != 0 {
		goto i
	}
	o = 9
j:
	p = l
	q = n
	r = o
	s = f
	t = 1
k:
	m.StepsLeft = c - 1
	Fn691(m, r, t, s, q, p)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn727(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if E == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if u&65280 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
d:
	m.StepsLeft = c - 1
	H = Fn432(m, 46102064, 46102016)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[4])) = v
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[6])) = K
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[5])) = h
	if v&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
e:
	k = 1
	m.StepsLeft = c - 1
	Fn690(m, k, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		d = 0
		p = d
		q = d
		r = j
		s = i
		t = d
		goto k
	}
a:
	m.StepsLeft = c
	return
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	goto c
g:
	n = 0
	goto h
i:
	o = 11
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto b
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, g, a8, ax, B, ad, C, a9, ay, D, ae, E, ba, af, F int32
	var ag, G, bb, az, aA, h, i, u, aB, bc, H, ah, bd, aC, aD, aE int32
	var aF, ai, aG, aj, o, p, I, aH, be, aI, aJ, aK, v, bf, bg, bh int32
	var w, e, J, bi, K, ak, L, bj, N, al, O, bk, aL, P, am, Q int32
	var bl, aM, j, k, x, bm, R, an, bn, aN, aO, aP, aQ, ao, aR, ap int32
	var q, r, S, aS, bo, aT, aU, y, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, f, T, by, aV, U, aq, V, bz, aW, W, ar, X, bA, as, Y int32
	var at, Z, bB, aX, aY, l, n, z, bC, aa, au, bD, aZ, a0, a1, a2 int32
	var av, a3, aw, s, t, ab, a4, bE, a5, a6, ac, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, d, a7 int32
	c = 0
	A = m.G0
	g = A + -64
	m.G0 = g
	if base.B2i32(l0&3 == c)|base.B2i32(l1 == c) == c {
		goto n
	}
	h = l0
	i = l1
	u = base.B2i32(l1 != c)
f:
	if u == 0 {
		goto i
	}
	aB = 0
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(aB == bc)|base.B2i32(uint32(i) < 4) == aB {
		goto o
	}
	aG = h
	aj = i
p:
	if aj == 0 {
		goto i
	}
	o = aG
	p = aj
c:
	I = o
	aH = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if 0 == be {
		goto r
	}
	aI = 1
	aJ = aH - aI
	if aJ != 0 {
		I = I + aI
		aH = aJ
		goto q
	}
i:
	aK = 0
s:
	if aK != 0 {
		goto t
	}
	if uint32(l1) < 2 {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bh != 91 {
		goto j
	}
	w = l0 + 1
	e = l1 - 2
	J = 0
	if base.B2i32(w&3 == J)|base.B2i32(e == J) == J {
		goto u
	}
	j = w
	k = e
	x = base.B2i32(e != J)
g:
	if x == 0 {
		goto k
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(93 == bm)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	aR = j
	ap = k
w:
	if ap == 0 {
		goto k
	}
	q = aR
	r = ap
d:
	S = q
	aS = r
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 93 == bo {
		goto y
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto x
	}
k:
	y = 0
z:
	if y != 0 {
		goto A
	}
B:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = l0
	m.StepsLeft = a - 1
	bq = Fn4498(m, 0, 8998978, g)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bq
	d = c
a:
	m.G0 = g - -64
	m.StepsLeft = a
	return d
n:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a8 == 0 {
		goto C
	}
	ax = 1
	B = l1 - ax
	ad = 0
	C = l0 + ax
	if base.B2i32(C&3 == ad)|base.B2i32(B == ad) != 0 {
		h = C
		i = B
		u = base.B2i32(B != ad)
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == 0 {
		o = C
		p = B
		goto c
	}
	ay = 2
	D = l1 - ay
	ae = 0
	E = l0 + ay
	if base.B2i32(E&3 == ae)|base.B2i32(D == ae) != 0 {
		h = E
		i = D
		u = base.B2i32(D != ae)
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == 0 {
		o = E
		p = D
		goto c
	}
	af = 3
	F = l1 - af
	ag = 0
	G = l0 + af
	if base.B2i32(G&af == ag)|base.B2i32(F == ag) != 0 {
		h = G
		i = F
		u = base.B2i32(F != ag)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		o = G
		p = F
		goto c
	}
	az = 4
	aA = l1 - az
	h = l0 + az
	i = aA
	u = base.B2i32(aA != 0)
	goto f
C:
	o = l0
	p = l1
	goto c
o:
	H = h
	ah = i
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	aC = bd ^ 0
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		o = H
		p = ah
		goto c
	}
	aE = 4
	aF = H + aE
	ai = ah - aE
	if 3 < uint32(ai) {
		H = aF
		ah = ai
		goto D
	}
	aG = aF
	aj = ai
	goto p
r:
	aK = I
	goto s
t:
	m.StepsLeft = a - 1
	v = Fn5010(m)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 171798691840
		*(*int64)(unsafe.Add(b, uint32(v))) = 94489280513
		base.MemoryCopy(m, v+16, int32(8498365), int32(40))
		*(*int32)(unsafe.Add(b, uint32(l4))) = v
		bg = 0
		*(*uint8)(unsafe.Add(b, uint32(v)+56)) = uint8(bg)
		d = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
j:
	if l1 == 0 {
		goto l
	}
	f = l1 - 1
	T = 0
	if base.B2i32(l0&3 == T)|base.B2i32(f == T) == T {
		goto E
	}
	l = l0
	n = f
	z = base.B2i32(f != T)
h:
	if z == 0 {
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(58 == bC)|base.B2i32(uint32(n) < 4) == 0 {
		goto F
	}
	a3 = l
	aw = n
G:
	if aw == 0 {
		goto m
	}
	s = a3
	t = aw
e:
	ab = s
	a4 = t
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if 58 == bE {
		goto I
	}
	a5 = 1
	a6 = a4 - a5
	if a6 != 0 {
		ab = ab + a5
		a4 = a6
		goto H
	}
m:
	ac = 0
J:
	if ac == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bF = Fn835(m, ac+1, l2)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	bJ = Fn5040(m, l0, ac-l0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	d = bJ
	goto a
L:
	m.StepsLeft = a - 1
	bs = Fn835(m, y+2, l2)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	bw = Fn5040(m, w, y+(l0^-1))
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	d = bw
	goto a
u:
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bi == 93 {
		goto N
	}
	K = e - 1
	ak = 0
	L = l0 + 2
	if base.B2i32(L&3 == ak)|base.B2i32(K == ak) != 0 {
		j = L
		k = K
		x = base.B2i32(K != ak)
		goto g
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bj == 93 {
		q = L
		r = K
		goto d
	}
	N = e - 2
	al = 0
	a7 = 3
	O = l0 + a7
	if base.B2i32(O&a7 == al)|base.B2i32(N == al) != 0 {
		j = O
		k = N
		x = base.B2i32(N != al)
		goto g
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bk == 93 {
		q = O
		r = N
		goto d
	}
	aL = 3
	P = e - aL
	am = 0
	Q = l0 + 4
	if base.B2i32(Q&aL == am)|base.B2i32(P == am) != 0 {
		j = Q
		k = P
		x = base.B2i32(P != am)
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bl == 93 {
		q = Q
		r = P
		goto d
	}
	aM = e - 4
	j = l0 + 5
	k = aM
	x = base.B2i32(aM != 0)
	goto g
N:
	q = w
	r = e
	goto d
v:
	R = j
	an = k
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = *(*int32)(unsafe.Add(b, uint32(R)))
	aN = bn ^ 1566399837
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = an
		goto d
	}
	aP = 4
	aQ = R + aP
	ao = an - aP
	if 3 < uint32(ao) {
		R = aQ
		an = ao
		goto O
	}
	aR = aQ
	ap = ao
	goto w
y:
	y = S
	goto z
A:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(y)+1)))
	if bp == 58 {
		goto L
	}
	goto B
M:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = l0
	m.StepsLeft = a - 1
	bu = Fn4498(m, 0, 8998912, A+-48)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bu
	d = c
	goto a
l:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = l0
	m.StepsLeft = a - 1
	bL = Fn4498(m, 0, 8998949, A+-32)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bL
	d = c
	goto a
E:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if by == 58 {
		goto P
	}
	aV = 1
	U = f - aV
	aq = 0
	V = l0 + aV
	if base.B2i32(V&3 == aq)|base.B2i32(U == aq) != 0 {
		l = V
		n = U
		z = base.B2i32(U != aq)
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bz == 58 {
		s = V
		t = U
		goto e
	}
	aW = 2
	W = f - aW
	ar = 0
	X = l0 + aW
	if base.B2i32(X&3 == ar)|base.B2i32(W == ar) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ar)
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bA == 58 {
		s = X
		t = W
		goto e
	}
	as = 3
	Y = f - as
	at = 0
	Z = l0 + as
	if base.B2i32(Z&as == at)|base.B2i32(Y == at) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != at)
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bB == 58 {
		s = Z
		t = Y
		goto e
	}
	aX = 4
	aY = f - aX
	l = l0 + aX
	n = aY
	z = base.B2i32(aY != 0)
	goto h
P:
	s = l0
	t = f
	goto e
F:
	aa = l
	au = n
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = *(*int32)(unsafe.Add(b, uint32(aa)))
	aZ = bD ^ 976894522
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 != a0 {
		s = aa
		t = au
		goto e
	}
	a1 = 4
	a2 = aa + a1
	av = au - a1
	if 3 < uint32(av) {
		aa = a2
		au = av
		goto Q
	}
	a3 = a2
	aw = av
	goto G
I:
	ac = ab
	goto J
K:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = l0
	m.StepsLeft = a - 1
	bH = Fn4498(m, 0, 8998912, A+-16)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bH
	d = c
	goto a
}
func Fn962(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var o, c, G, H, I, d, e, J, p, K, q, L, N, O, r, f int32
	var s, g, h, t, u, v, w, x, i, y, z, A, P, B, C, D int32
	var j, k, Q, E int32
	var F, R, S, l, n int64
	o = 0
	F = 0
	if base.B2i32(l1&3 == F) == o {
		c = o
		goto a
	}
	R = base.I64_rem_s(l1, int64(100))
	if base.B2i32(R == 0) == 0 {
		c = 1
		goto a
	}
	S = base.I64_rem_s(l1, int64(400))
	c = base.B2i32(S == 0)
a:
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch G - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		n = F
	}
b:
	m.StepsLeft = a
	return n
c:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = (base.I64_extend_i32_u(c&base.B2i32(59 < E)) + base.I64_extend_i32_s(E-1)) * 86400
	goto b
e:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(d < 3)))
	J = base.I32_div_s(e, int32(400))
	p = base.I32_rem_s(e, int32(100))
	K = base.I32_div_s(e, int32(-100))
	q = 1
	L = base.I32_rem_s(d+9, int32(12))
	N = base.I32_div_s(base.I32_extend16_s(L*26+24), int32(10))
	O = base.I32_div_s(base.I32_extend8_s(p), int32(4))
	r = 7
	f = base.I32_rem_s(J+p+K<<(uint(q)%32)+base.I32_extend16_s(N+q)+base.I32_extend8_s(O), r)
	if f < 0 {
		goto f
	}
	s = f
g:
	g = I - s
	if g < 0 {
		goto h
	}
	h = g
i:
	t = c*48 + 9128496
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if v <= u {
		goto j
	}
	w = v
k:
	x = w
	i = h * 86400
	y = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = x - 1
	if z == 0 {
		goto m
	}
	A = y + 7
	P = *(*int32)(unsafe.Add(b, uint32(t+d<<2-4)))
	if A < P {
		x = z
		i = i + 604800
		y = A
		goto l
	}
m:
	B = d - 1
	C = 0
	if C < B {
		goto n
	}
	D = C
o:
	j = D
	k = t
	l = base.I64_extend_i32_s(i)
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		n = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(k)))
	j = j - 1
	k = k + 4
	l = l + base.I64_extend_i32_s(Q*86400)
	goto p
d:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a
	return base.I64_extend_i32_s(H * 86400)
f:
	s = f + r
	goto g
h:
	h = g + 7
	goto i
j:
	w = u
	goto k
n:
	D = B
	goto o
}
func Fn1161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, f, g, z, j, A, h, B, C, n, o, D, p, E, e int32
	var F, G, H, k, i, I, q, J, r, K, L, s, t, u, N, O int32
	var P, Q, l, v, R, S, w, T, x, U, V, W, c int32
	_ = P
	d = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	m.StepsLeft = b - 1
	g = Fn4552(m, l1, 8670551, 4)
	a = m.M
	b = m.StepsLeft
	if g == d {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z != 6 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4552(m, l1, 8681281, 13)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 4 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn4552(m, l1, 8688948, 8)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		c = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B != 6 {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	switch C - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		c = d
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
d:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if s != 0 {
		goto e
	}
	t = 9490196
f:
	m.StepsLeft = b - 1
	u = Fn1123(m, L+16, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	P = Fn737(m, f, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l-v))) = u
	*(*int32)(unsafe.Add(a, uint32(l-20))) = 3
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l-24))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = 0
	m.StepsLeft = b - 1
	U = Fn1145(m, S, w+v, T, x, f, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4698(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = U
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn4550(m, n+o, D, 9018264, 1, p+o, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = 0
	m.StepsLeft = b - 1
	i = Fn1145(m, G, e+16, H, k, k, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		c = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		c = i
		goto a
	}
	if q&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		c = i
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
	c = i
	goto a
e:
	t = s
	goto f
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, j, t, u, k, v, w, l, x, y, z, A, h, B int32
	var C, n, d, e, D, o, E, F, G, p, f, g, H, q, I, i int32
	var J, K int32
	var L int64
	_, _, _ = v, z, J
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn1125(m, 8418710, 13, s, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u&64 != 0 {
		goto c
	}
	k = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	v = Fn4595(m, l1, 8670551, 4, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+212))
	if x != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = 6
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l)+216))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn4595(m, l1, 8681281, 13, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+216))
	switch B - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	m.StepsLeft = b - 1
	J = Fn4595(m, l1, 8688948, 8, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	f = Fn23713(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(I)
	i = g
	goto b
g:
	L = int64(*(*int32)(unsafe.Add(a, uint32(h)+56)))
	m.StepsLeft = b - 1
	F = Fn1166(m, L)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+64))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	d = Fn23713(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto m
	}
n:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(E)
	i = e
	goto b
m:
	base.MemoryCopy(m, o, n, d)
	goto n
k:
	base.MemoryCopy(m, q, p, f)
	goto l
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var d, u, v, w, x, f, r, J, j, y, K, k, z, A, B, C int32
	var g, s, L, l, D, N, n, o, h, E, F, G, H, i, t, O int32
	var p, I, P, q, b, c int32
	d = -1
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		o = 127
		h = 9611552
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8, 9, 10:
		goto n
	case 11, 12:
		goto o
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
a:
	*(*int32)(unsafe.Add(e, uint32(l2))) = b
	c = 0
	goto b
n:
	if 93 < uint32(l0-32) {
		c = d
		goto b
	}
	b = l0
	goto a
o:
	if l0 == 92 {
		c = d
		goto b
	}
	if 4294967202 <= uint32(l0-126) {
		b = l0
		goto a
	}
	c = d
	goto b
c:
	if uint32(l0) < 128 {
		b = l0
		goto a
	}
	E = 0
	if 65535 < uint32(l0) {
		q = E
		goto d
	}
	F = h
	G = h + o<<2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 4
	i = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(H) < uint32(i) {
		q = E
		goto d
	}
	t = 2
	O = base.I32_div_s((H-i)>>(uint(t)%32), t)
	p = i + O<<(uint(t)%32)
	I = int32(*(*uint16)(unsafe.Add(e, uint32(p))))
	if l0 < I {
		F = i
		G = p
		goto p
	}
	if uint32(I) < uint32(l0) {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(e, uint32(p)+2)))
	q = P
d:
	if q != 0 {
		b = q
		goto a
	}
	c = d
	goto b
k:
	o = 128
	h = 9612576
	goto c
m:
	o = 128
	h = 9612064
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 9611040
	goto c
h:
	if base.B2i32(uint32(l0) < 128)|base.B2i32(uint32(l0-160) < 96) != 0 {
		b = l0
		goto a
	}
	z = 0
	if 65535 < uint32(l0) {
		n = z
		goto e
	}
	A = 9610928
	B = 9611036
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = B - 4
	g = A
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) < uint32(g) {
		n = z
		goto e
	}
	s = 2
	L = base.I32_div_s((C-g)>>(uint(s)%32), s)
	l = g + L<<(uint(s)%32)
	D = int32(*(*uint16)(unsafe.Add(e, uint32(l))))
	if l0 < D {
		A = g
		B = l
		goto s
	}
	if uint32(D) < uint32(l0) {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(e, uint32(l)+2)))
	n = N
e:
	if n != 0 {
		b = n
		goto a
	}
	c = d
	goto b
i:
	if base.B2i32(uint32(l0) < 164)|base.B2i32(uint32(l0-191) < 65) != 0 {
		b = l0
		goto a
	}
	u = 0
	if 65535 < uint32(l0) {
		k = u
		goto f
	}
	v = 9610816
	w = 9610924
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w - 4
	f = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(x) < uint32(f) {
		k = u
		goto f
	}
	r = 2
	J = base.I32_div_s((x-f)>>(uint(r)%32), r)
	j = f + J<<(uint(r)%32)
	y = int32(*(*uint16)(unsafe.Add(e, uint32(j))))
	if l0 < y {
		v = f
		w = j
		goto v
	}
	if uint32(y) < uint32(l0) {
		goto x
	}
	K = int32(*(*uint8)(unsafe.Add(e, uint32(j)+2)))
	k = K
f:
	if k != 0 {
		b = k
		goto a
	}
	c = d
	goto b
j:
	if base.B2i32(l0 == 173)|base.B2i32(uint32(l0) < 161) != 0 {
		b = l0
		goto a
	}
	if l0 == 8470 {
		goto y
	}
	if l0 == 167 {
		goto z
	}
	if base.B2i32(l0 == 1037)|base.B2i32(94 < uint32(l0-1025))|(base.B2i32(l0 == 1104)|base.B2i32(l0 == 1117)) != 0 {
		c = d
		goto b
	}
	b = l0 - 864
	goto a
g:
	if uint32(l0) <= 255 {
		b = l0
		goto a
	}
	c = d
	goto b
y:
	b = 240
	goto a
z:
	b = 253
	goto a
x:
	f = j + 4
	goto w
u:
	g = l + 4
	goto t
r:
	i = p + 4
	goto q
}
func Fn1587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, q, l, r, n, e, o, h, s, t, u, c, f, p, i, v int32
	var w, x, j, d, A, B, C, D, g, E, y, F, k int32
	z = m.G0
	q = z - 256
	m.G0 = q
	l = l0 + 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = l + r
	if l1&1 == 0 {
		c = l
		goto a
	}
	e = l
	o = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto g
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if 32 < uint32(h) {
		c = e
		goto a
	}
	if h&59 == 9 {
		goto c
	}
	s = h - 10
	if int32(1)<<(uint(s)%32)&4194311 != 0 {
		goto h
	}
	t = 0
i:
	if t != 0 {
		goto c
	}
	if h != 0 {
		c = e
		goto a
	}
c:
	u = 1
	e = e + u
	o = o - u
	goto f
a:
	if l1&2 == 0 {
		j = n
		goto d
	}
	f = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == c {
		goto j
	}
	p = f - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32(i) <= 32 {
		goto k
	}
l:
	j = f
d:
	d = j - c
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == A {
		goto m
	}
	if j == c {
		goto n
	}
	m.StepsLeft = a - 1
	g = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto p
	}
q:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(F)
	k = g
b:
	m.G0 = q + 256
	m.StepsLeft = a
	return k
g:
	c = n
	goto a
h:
	t = base.B2i32(uint32(s) <= 22)
	goto i
j:
	j = c
	goto d
k:
	if i&59 == 9 {
		f = p
		goto e
	}
	v = 0
	w = i - 10
	if int32(1)<<(uint(w)%32)&4194311 != 0 {
		goto r
	}
	x = v
s:
	if base.B2i32(i == v)|x != 0 {
		f = p
		goto e
	}
	goto l
r:
	x = base.B2i32(uint32(w) <= 22)
	goto s
m:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if B&64 != 0 {
		k = l0
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = C + 1
	k = l0
	goto b
n:
	D = *(*int32)(unsafe.Add(b, _consts[9]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, d, K, k, L, N, O, v, P, e, w, Q, R, f, g int32
	var h, S, l, T, U, V, x, W, y, X, Y, n, i, z, j, A int32
	var o, p, q, B, C, D, r, E, s, F, G, t, H, I, Z, u int32
	var aa int32
	J = m.G0
	b = J - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		f = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if k&65280 != 0 {
		goto f
	}
	v = k
g:
	if v&255 == 6 {
		goto h
	}
	e = b + 16
	m.StepsLeft = c - 1
	w = Fn721(m, e, 1)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		f = e
		g = w
		goto b
	}
	m.StepsLeft = c - 1
	Fn696(m, 1, 4, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	H = e
	I = l2
i:
	m.StepsLeft = c - 1
	Fn4698(m, H)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = I
j:
	if u == b {
		goto k
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 6 {
		n = l2
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l&65280 != 0 {
		goto l
	}
	x = l
m:
	if x&255 == 6 {
		goto n
	}
	m.StepsLeft = c - 1
	y = Fn721(m, b, 2)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y != 0 {
		n = b
		i = y
		goto c
	}
	m.StepsLeft = c - 1
	Fn696(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = b
o:
	if f != b+16 {
		u = t
		goto j
	}
	H = f
	I = t
	goto i
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	v = O
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = b + 16
	g = P
	goto b
a:
	m.StepsLeft = c
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(j) <= uint32(z) {
		goto p
	}
	G = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	t = n
	goto o
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = V
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	n = b
	i = W
	goto c
p:
	A = 16
	o = 0
	if j == o {
		s = o
		goto e
	}
	p = g + z - j + A
	q = i + A
	B = j
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto s
	}
	s = C - D
e:
	if s != 0 {
		goto t
	}
	F = 3
u:
	G = F
	goto q
s:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto r
	}
	s = o
	goto e
t:
	F = 2
	goto u
k:
	m.StepsLeft = c - 1
	Fn4698(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1664(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, l, F, n, i, G, H, o, p, I, q, r, s, t, J int32
	var j, g, c, K, u, L, N, h, e, d, f, v, w, x, y, z int32
	var A, B, O, P, C, D int32
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto e
	}
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, i, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		j = p
		goto b
	}
	q = o
	r = 9
	s = i
	t = 4
g:
	m.StepsLeft = b - 1
	Fn691(m, r, q, 0, t, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	c = Fn5030(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	u = c + 16
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(u+g))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = c + 16
	e = N
	d = h
	f = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h+O != d {
		goto k
	}
l:
	m.StepsLeft = b
	return
e:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	j = H
	goto b
h:
	base.MemoryCopy(m, u, j+16, g)
	goto i
d:
	e = C
	d = d + 1
	f = D
	goto c
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 92 {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
		B = 1
		C = e - B
		D = f + B
		goto d
	}
	w = 1
	x = f + w
	if e == w {
		e = 0
		f = x
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y != 48 {
		goto m
	}
	z = 0
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	A = 2
	C = e - A
	D = f + A
	goto d
m:
	z = y
	goto n
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - h
	goto l
}
func Fn1705(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, c, z, i, A, j, d, B, e, C, D, k, E, F, f int32
	var G, l, n, H, I, J, g, o, K, p, L, N, O, P, q, Q int32
	var R, S, r, T, s, t, u, v, w, x, U int32
	var V int64
	h = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-12)))
	B = *(*int32)(unsafe.Add(a, uint32(j-16)))
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	E = Fn715(m, e, c+28, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		s = e
		t = k
		goto c
	}
h:
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	H = Fn715(m, f, c+24, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		s = f
		t = n
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = J
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < o {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(B)+8))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c+8, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = q + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(V)>>1)), float64(4.656612873077393e-10)), base.F64_add(base.F64_sub(base.F64_convert_i32_s(Q), base.F64_convert_i32_s(q)), float64(1))))
l:
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	x = 0
	m.StepsLeft = b - 1
	Fn691(m, w, v, x, x, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	i = 2
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		u = h
		v = h
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	u = s
	v = t
	w = 9
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	g = l
	goto j
k:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8972680, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	R = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, o, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto l
}
func Fn1723(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E, V, W, X, bT int64
	var bU, d, c, bV, e, bW, n, bX, bY, Y, Z, a0, bZ, aa, F, a1 int32
	var o, ab, a2, a3, i, ac, ad, a4, b0, ae, G, a5, p, af, a6, a7 int32
	var a8, ag, ah, a9, b1, ai, H, ba, q, aj, bb, bc, j, ak, al, bd int32
	var b2, am, I, be, r, an, bf, bg, ao, ap, bh, b3, aq, J, bi, s int32
	var ar, bj, bk, b4, t, b5, b6, as, at, bl, b7, au, K, bm, u, av int32
	var bn, bo, L, b8, N, b9, v, bp, bq, br, bs, aw, w, ax, bt, bu int32
	var ca, ay, O, bv, x, az, bw, bx, cb, cc, f, aA, aB, by, cd, aC int32
	var P, bz, y, aD, bA, bB, k, ce, z, cf, cg, g, aE, aF, bC, ch int32
	var aG, Q, bD, A, aH, bE, bF, ci, h, aI, aJ, aK, bG, cj, aL, R int32
	var bH, B, aM, bI, bJ, bK, l, ck, C, aN, S, bL, bM, bN, bO, bP int32
	var bQ, bR, D, T, U, cl, cm, cn, co, cp, cq, bS, cr, aO, aP int32
	_, _, _ = bX, b5, cf
	aQ = 0
	bU = m.G0
	d = bU - 192
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+188)) = l0
	c = d + 96
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(c))) = -1167088121787636991
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = d + 80
	bW = m.G0
	n = bW - 16
	m.G0 = n
	if e != 0 {
		goto n
	}
o:
	m.G0 = n + 16
	Y = 16
	Z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a0 = Z + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a0
	bZ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = bZ + base.B2i32(uint32(a0) < uint32(Z)) + 0
	aa = int32(uint32(Z)>>3) & 63
	F = 64 - aa
	if uint32(Y) < uint32(F) {
		goto p
	}
	a1 = d + 124
	if F != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn1552(m, c, a1)
	b = m.M
	a = m.StepsLeft
	o = F
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(o+63) {
		goto t
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, e+o)
	b = m.M
	a = m.StepsLeft
	o = o - -64
	goto s
n:
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 0
	m.StepsLeft = a - 1
	bX = Fn23525(m, 0, 1000, n+8)
	b = m.M
	a = m.StepsLeft
	aR = *(*int64)(unsafe.Add(b, uint32(n)+8))
	aS = 1000000000
	aT = base.I64_div_u_s(aR, aS)
	*(*int64)(unsafe.Add(b, uint32(e))) = aT
	bY = base.I32_div_u_s(base.I32_wrap_i64(aR-aT*aS), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(bY)
	goto o
u:
	if bV == 0 {
		goto v
	}
	h = d + 96
	aI = l0 + 1
	aJ = 20
	aK = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bG = aK + 160
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bG
	cj = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cj + base.B2i32(uint32(bG) < uint32(aK)) + 0
	aL = int32(uint32(aK)>>3) & 63
	R = 64 - aL
	if uint32(aJ) < uint32(R) {
		goto w
	}
	bH = d + 124
	if R != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn1552(m, h, bH)
	b = m.M
	a = m.StepsLeft
	B = R
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aJ) <= uint32(B+63) {
		goto A
	}
	m.StepsLeft = a - 1
	Fn1552(m, h, aI+B)
	b = m.M
	a = m.StepsLeft
	B = B - -64
	goto z
a:
	a3 = Y - ab
	if a3 != 0 {
		goto B
	}
C:
	goto u
p:
	ab = 0
	a2 = aa
	goto a
q:
	base.MemoryCopy(m, aa+a1, e, F)
	goto r
t:
	ab = o
	a2 = 0
	goto a
B:
	base.MemoryCopy(m, c+a2+28, e+ab, a3)
	goto C
b:
	l = d + 96
	ck = m.G0
	C = ck - 16
	m.G0 = C
	aN = *(*int32)(unsafe.Add(b, uint32(l)+20))
	S = 16711935
	bL = 8
	bM = 24
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = base.I32_rotr(aN&S, bL) | base.I32_rotr(aN, bM)&S
	bN = *(*int32)(unsafe.Add(b, uint32(l)+24))
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = base.I32_rotr(bN&S, bL) | base.I32_rotr(bN, bM)&S
	bO = 56
	bP = int32(uint32(aN)>>3) & 63
	if uint32(bP) < uint32(bO) {
		goto D
	}
	bQ = 120
E:
	m.StepsLeft = a - 1
	Fn1549(m, l, 9682832, bQ-bP)
	b = m.M
	a = m.StepsLeft
	bR = 8
	m.StepsLeft = a - 1
	Fn1549(m, l, C+bR, bR)
	b = m.M
	a = m.StepsLeft
	D = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 20 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn23698(m, l, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = C + 16
	cq = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bS = 1
	*(*uint8)(unsafe.Add(b, uint32(cq))) = uint8(bS)
	cr = *(*int32)(unsafe.Add(b, uint32(d)+188))
	aP = cr + bS
	V = aQ
	X = aQ
	aO = aP
	E = V
	W = X
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 64 {
		goto I
	}
	bT = int64(*(*uint8)(unsafe.Add(b, uint32(aO))))
	aP = aO + 1
	V = E + 8
	X = bT<<(uint(E)%64) | W
	aO = aP
	E = V
	W = X
	goto H
v:
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	i = d + 72
	ac = 4
	ad = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a4 = ad + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a4
	b0 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b0 + base.B2i32(uint32(a4) < uint32(ad)) + 0
	ae = int32(uint32(ad)>>3) & 63
	G = 64 - ae
	if uint32(ac) < uint32(G) {
		goto J
	}
	a5 = d + 124
	if G != 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	Fn1552(m, c, a5)
	b = m.M
	a = m.StepsLeft
	p = G
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ac) <= uint32(p+63) {
		goto N
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, i+p)
	b = m.M
	a = m.StepsLeft
	p = p - -64
	goto M
O:
	a8 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = a8
	ag = 4
	ah = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a9 = ah + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a9
	b1 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b1 + base.B2i32(uint32(a9) < uint32(ah)) + a8
	ai = int32(uint32(ah)>>3) & 63
	H = 64 - ai
	if uint32(ag) < uint32(H) {
		goto P
	}
	ba = d + 124
	if H != 0 {
		goto Q
	}
R:
	m.StepsLeft = a - 1
	Fn1552(m, c, ba)
	b = m.M
	a = m.StepsLeft
	q = H
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ag) <= uint32(q+63) {
		goto T
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, i+q)
	b = m.M
	a = m.StepsLeft
	q = q - -64
	goto S
c:
	a7 = ac - af
	if a7 != 0 {
		goto U
	}
V:
	goto O
J:
	af = 0
	a6 = ae
	goto c
K:
	base.MemoryCopy(m, ae+a5, i, G)
	goto L
N:
	af = p
	a6 = 0
	goto c
U:
	base.MemoryCopy(m, c+a6+28, i+af, a7)
	goto V
W:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = d + 188
	j = d + 76
	ak = 4
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bd = al + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bd
	b2 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b2 + base.B2i32(uint32(bd) < uint32(al)) + 0
	am = int32(uint32(al)>>3) & 63
	I = 64 - am
	if uint32(ak) < uint32(I) {
		goto X
	}
	be = d + 124
	if I != 0 {
		goto Y
	}
Z:
	m.StepsLeft = a - 1
	Fn1552(m, c, be)
	b = m.M
	a = m.StepsLeft
	r = I
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ak) <= uint32(r+63) {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, j+r)
	b = m.M
	a = m.StepsLeft
	r = r - -64
	goto aa
d:
	bc = ag - aj
	if bc != 0 {
		goto ac
	}
ad:
	goto W
P:
	aj = 0
	bb = ai
	goto d
Q:
	base.MemoryCopy(m, ai+ba, i, H)
	goto R
T:
	aj = q
	bb = 0
	goto d
ac:
	base.MemoryCopy(m, c+bb+28, i+aj, bc)
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = c
	ao = 4
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bh = ap + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bh
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b3 + base.B2i32(uint32(bh) < uint32(ap)) + 0
	aq = int32(uint32(ap)>>3) & 63
	J = 64 - aq
	if uint32(ao) < uint32(J) {
		goto af
	}
	bi = d + 124
	if J != 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	Fn1552(m, c, bi)
	b = m.M
	a = m.StepsLeft
	s = J
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ao) <= uint32(s+63) {
		goto aj
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, j+s)
	b = m.M
	a = m.StepsLeft
	s = s - -64
	goto ai
e:
	bg = ak - an
	if bg != 0 {
		goto ak
	}
al:
	goto ae
X:
	an = 0
	bf = am
	goto e
Y:
	base.MemoryCopy(m, am+be, j, I)
	goto Z
ab:
	an = r
	bf = 0
	goto e
ak:
	base.MemoryCopy(m, c+bf+28, j+an, bg)
	goto al
am:
	b4 = m.G0
	t = b4 - 16
	m.G0 = t
	if e != 0 {
		goto an
	}
ao:
	m.G0 = t + 16
	as = 16
	at = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bl = at + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bl
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b7 + base.B2i32(uint32(bl) < uint32(at)) + 0
	au = int32(uint32(at)>>3) & 63
	K = 64 - au
	if uint32(as) < uint32(K) {
		goto ap
	}
	bm = d + 124
	if K != 0 {
		goto aq
	}
ar:
	m.StepsLeft = a - 1
	Fn1552(m, c, bm)
	b = m.M
	a = m.StepsLeft
	u = K
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(as) <= uint32(u+63) {
		goto at
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, e+u)
	b = m.M
	a = m.StepsLeft
	u = u - -64
	goto as
f:
	bk = ao - ar
	if bk != 0 {
		goto au
	}
av:
	goto am
af:
	ar = 0
	bj = aq
	goto f
ag:
	base.MemoryCopy(m, aq+bi, j, J)
	goto ah
aj:
	ar = s
	bj = 0
	goto f
au:
	base.MemoryCopy(m, c+bj+28, j+ar, bk)
	goto av
an:
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 0
	m.StepsLeft = a - 1
	b5 = Fn23525(m, 0, 1000, t+8)
	b = m.M
	a = m.StepsLeft
	aU = *(*int64)(unsafe.Add(b, uint32(t)+8))
	aV = 1000000000
	aW = base.I64_div_u_s(aU, aV)
	*(*int64)(unsafe.Add(b, uint32(e))) = aW
	b6 = base.I32_div_u_s(base.I32_wrap_i64(aU-aW*aV), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(b6)
	goto ao
aw:
	base.MemoryFill(m, d, int32(0), int32(65))
	L = 64
	b8 = m.G0
	N = b8 - 400
	m.G0 = N
	m.StepsLeft = a - 1
	b9 = Fn23571(m, N+10)
	b = m.M
	a = m.StepsLeft
	if b9 != 0 {
		aw = -1
		goto g
	}
	v = 0
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v+(N+75)))))
	*(*uint8)(unsafe.Add(b, uint32(d+v))) = uint8(bp)
	if bp == 0 {
		br = v
		goto ay
	}
	bq = v + 1
	if L != bq {
		v = bq
		goto ax
	}
	br = L
ay:
	if br != L {
		aw = 0
		goto g
	}
	bs = 0
	*(*uint8)(unsafe.Add(b, uint32(d+L-1))) = uint8(bs)
	aw = bs
g:
	m.G0 = N + 400
	if aw == 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	cb = Fn1722(m, d, 16)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto aB
	}
	if cb == 0 {
		goto aC
	}
aD:
	k = d + 80
	ce = m.G0
	z = ce - 16
	m.G0 = z
	if k != 0 {
		goto aE
	}
aF:
	m.G0 = z + 16
	g = d + 96
	aE = 16
	aF = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bC = aF + 128
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bC
	ch = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = ch + base.B2i32(uint32(bC) < uint32(aF)) + 0
	aG = int32(uint32(aF)>>3) & 63
	Q = 64 - aG
	if uint32(aE) < uint32(Q) {
		goto aG
	}
	bD = d + 124
	if Q != 0 {
		goto aH
	}
aI:
	m.StepsLeft = a - 1
	Fn1552(m, g, bD)
	b = m.M
	a = m.StepsLeft
	A = Q
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aE) <= uint32(A+63) {
		goto aK
	}
	m.StepsLeft = a - 1
	Fn1552(m, g, k+A)
	b = m.M
	a = m.StepsLeft
	A = A - -64
	goto aJ
h:
	bo = as - av
	if bo != 0 {
		goto aL
	}
aM:
	goto aw
ap:
	av = 0
	bn = au
	goto h
aq:
	base.MemoryCopy(m, au+bm, e, K)
	goto ar
at:
	av = u
	bn = 0
	goto h
aL:
	base.MemoryCopy(m, c+bn+28, e+av, bo)
	goto aM
az:
	m.StepsLeft = a - 1
	w = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bt = 3
	bu = ax + w<<(uint(bt)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bu
	ca = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ca + base.B2i32(uint32(bu) < uint32(ax)) + int32(uint32(w)>>29)
	ay = int32(uint32(ax)>>(uint(bt)%32)) & 63
	O = 64 - ay
	if uint32(w) < uint32(O) {
		goto aN
	}
	bv = d + 124
	if O != 0 {
		goto aO
	}
aP:
	m.StepsLeft = a - 1
	Fn1552(m, c, bv)
	b = m.M
	a = m.StepsLeft
	x = O
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(w) <= uint32(x+63) {
		goto aR
	}
	m.StepsLeft = a - 1
	Fn1552(m, c, d+x)
	b = m.M
	a = m.StepsLeft
	x = x - -64
	goto aQ
i:
	bx = w - az
	if bx != 0 {
		goto aS
	}
aT:
	goto aA
aN:
	az = 0
	bw = ay
	goto i
aO:
	base.MemoryCopy(m, ay+bv, d, O)
	goto aP
aR:
	az = x
	bw = 0
	goto i
aS:
	base.MemoryCopy(m, c+bw+28, d+az, bx)
	goto aT
aB:
	m.StepsLeft = a
	return 0
aC:
	f = d + 96
	aA = 16
	aB = *(*int32)(unsafe.Add(b, uint32(f)+20))
	by = aB + 128
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = by
	cd = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cd + base.B2i32(uint32(by) < uint32(aB)) + 0
	aC = int32(uint32(aB)>>3) & 63
	P = 64 - aC
	if uint32(aA) < uint32(P) {
		goto aU
	}
	bz = d + 124
	if P != 0 {
		goto aV
	}
aW:
	m.StepsLeft = a - 1
	Fn1552(m, f, bz)
	b = m.M
	a = m.StepsLeft
	y = P
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) <= uint32(y+63) {
		goto aY
	}
	m.StepsLeft = a - 1
	Fn1552(m, f, d+y)
	b = m.M
	a = m.StepsLeft
	y = y - -64
	goto aX
j:
	bB = aA - aD
	if bB != 0 {
		goto aZ
	}
a0:
	goto aD
aU:
	aD = 0
	bA = aC
	goto j
aV:
	base.MemoryCopy(m, aC+bz, d, P)
	goto aW
aY:
	aD = y
	bA = 0
	goto j
aZ:
	base.MemoryCopy(m, f+bA+28, d+aD, bB)
	goto a0
aE:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 0
	m.StepsLeft = a - 1
	cf = Fn23525(m, 0, 1000, z+8)
	b = m.M
	a = m.StepsLeft
	aX = *(*int64)(unsafe.Add(b, uint32(z)+8))
	aY = 1000000000
	aZ = base.I64_div_u_s(aX, aY)
	*(*int64)(unsafe.Add(b, uint32(k))) = aZ
	cg = base.I32_div_u_s(base.I32_wrap_i64(aX-aZ*aY), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = base.I64_extend_i32_u(cg)
	goto aF
a1:
	ci = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bK = ci
	goto b
k:
	bF = aE - aH
	if bF != 0 {
		goto a2
	}
a3:
	goto a1
aG:
	aH = 0
	bE = aG
	goto k
aH:
	base.MemoryCopy(m, aG+bD, k, Q)
	goto aI
aK:
	aH = A
	bE = 0
	goto k
a2:
	base.MemoryCopy(m, g+bE+28, k+aH, bF)
	goto a3
a4:
	bK = l0
	goto b
l:
	bJ = aJ - aM
	if bJ != 0 {
		goto a5
	}
a6:
	goto a4
w:
	aM = 0
	bI = aL
	goto l
x:
	base.MemoryCopy(m, aL+bH, aI, R)
	goto y
A:
	aM = B
	bI = 0
	goto l
a5:
	base.MemoryCopy(m, h+bI+28, aI+aM, bJ)
	goto a6
D:
	bQ = bO
	goto E
G:
	T = bK + 1 + D
	U = l + D
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(U)+3)))
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(b, uint32(U)+2)))
	*(*uint8)(unsafe.Add(b, uint32(T+1))) = uint8(cm)
	cn = *(*int32)(unsafe.Add(b, uint32(U)))
	co = int32(uint32(cn) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(T+2))) = uint8(co)
	cp = *(*int32)(unsafe.Add(b, uint32(U)))
	*(*uint8)(unsafe.Add(b, uint32(T+3))) = uint8(cp)
	D = D + 4
	goto F
m:
	m.StepsLeft = a
	return W
I:
	m.G0 = d + 192
	goto m
	goto m
}
func Fn1781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, s, h, t, d, i, u, v, L, j, N, O, e, w, k int32
	var x, y, P, l, z, n, A, o, f, B, C, Q, p, R, S, D int32
	var g, q, E, F, T, r, U, G, H, I, J int32
	K = m.G0
	c = K - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s != 0 {
		l = s + 16
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if h < 0 {
			t = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(t)
			d = t - h
			i = c + 30
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				u = 10
				v = base.I32_div_u_s(d, u)
				L = d - v*u | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(L)
				j = i - 1
				if 9 < uint32(d) {
					d = v
					i = j
					continue
				}
				break
				break
			}
			N = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(N)
			l = j
		} else {
			O = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(O)
			e = h
			w = c + 31
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = w - 1
				x = 10
				y = base.I32_div_u_s(e, x)
				P = e - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(P)
				if 9 < uint32(e) {
					e = y
					w = k
					continue
				}
				break
				break
			}
			l = k
		}
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if z != 0 {
		r = z + 16
	} else {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if n < 0 {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(A)
			o = c + 18
			f = A - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				Q = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(Q)
				p = o - 1
				if 9 < uint32(f) {
					o = p
					f = C
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(R)
			r = p
		} else {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(S)
			D = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = D - 1
				E = 10
				F = base.I32_div_u_s(g, E)
				T = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(T)
				if 9 < uint32(g) {
					D = q
					g = F
					continue
				}
				break
				break
			}
			r = q
		}
	}
	U = *(*int32)(unsafe.Add(b, _consts[13]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[13])) = 62910020
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn23706(m, l, r)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		J = base.B2i32(uint32(I) < uint32(H)) - base.B2i32(uint32(H) < uint32(I))
	} else {
		J = G
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return J
}
func Fn2124(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, c, n, D, g, E, F, o, p, G, h, e, H, q, I int32
	var r, J, K, L, i, s, N, j, k, l, t, u, v, w, O, P int32
	var x, y, z, Q, R, d, A, S, T, U, V, B int32
	f = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto i
	}
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto j
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, g, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto e
	}
	j = g
	k = o
	l = 4
f:
	t = l
	u = j
	v = k
	w = 9
k:
	m.StepsLeft = b - 1
	Fn691(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto l
	}
	if y != 0 {
		goto m
	}
	if 3 < uint32(z) {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[14])))
	d = R
c:
	if d == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	A = Fn2122(m, h, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != A {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	B = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	x = P
	goto g
i:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		u = f
		v = f
		w = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	r = 2
	m.StepsLeft = b - 1
	J = Fn722(m, e, c+12, c+8, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	j = e
	k = r
	l = 29
	goto f
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	h = F
	goto e
d:
	if n == 2 {
		x = 0
		goto g
	}
	s = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 7 {
		goto s
	}
	j = s
	k = 3
	l = 6
	goto f
h:
	i = 0
	goto d
v:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = 1
	goto d
u:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	i = q
	goto d
l:
	d = 9696512
	goto c
m:
	m.StepsLeft = b - 1
	Q = Fn2120(m, y)
	a = m.M
	b = m.StepsLeft
	d = Q
	goto c
n:
	d = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	B = 3
	goto r
}
func Fn2142(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, o, i, b, p, q, j, r, k, s, t, u, v, w, x, y int32
	var c, z, A, g, l, h, d int32
	var n int64
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != l0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(q-16180) {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != r {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != l0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(A-16180) {
		d = e
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = -4294967295
	h = c + 1340
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	d = g
a:
	m.StepsLeft = f
	return d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = f - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, t, k)
	a = m.M
	f = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		d = e
		goto a
	}
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	goto c
h:
	m.StepsLeft = f
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l & 1
	goto f
}
func Fn2229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, o, p, f, g, q, j, r, c, s, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, l, h, H, n int32
	e = m.G0
	d = e + -64
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2225(m, i, l3, e+-48)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if p == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	j = g + 16
	if f != 0 {
		goto e
	}
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	m.StepsLeft = b - 1
	c = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	x = Fn3258(m, w, c, e+-16, 1, e+-32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4698(m, e+-32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, e+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if x == -1 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if l&254 != 2 {
		h = 0
		goto c
	}
	h = base.B2i32(l == 3)
c:
	m.StepsLeft = b - 1
	Fn4698(m, e+-16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = h
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
d:
	n = 0
	goto h
e:
	base.MemoryCopy(m, j, l1, f)
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 16
	m.StepsLeft = b - 1
	Fn3108(m, l0, l3, 8, 2, 1, 39, 9010339, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	goto c
}
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, g, h, v, d, w, L, l, x, n, i, N, O, y, z int32
	var A, P, e, Q, R, j, o, c, p, S, q, B, T, C, D, U int32
	var r, s, V, E, t, F, W, G, X, k, H, I, Y, Z, J, K int32
	if l3 != 0 {
		goto h
	}
	u = l0 + l1<<2
	f = l0
	g = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(u) {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	if uint32(w) < uint32(L+g+2) {
		goto k
	}
l:
	j = l0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(u) {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = I + 1
	Y = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(J)
	K = J
o:
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return 2
h:
	K = l3
	goto o
j:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(h) < 128 {
		d = 1
		goto a
	}
	if uint32(h) < 2048 {
		d = 2
		goto a
	}
	if uint32(h) < 65536 {
		d = 3
		goto a
	}
	if uint32(h) < 1114112 {
		goto p
	}
	v = 0
q:
	d = v
a:
	if d != 0 {
		goto r
	}
	m.StepsLeft = b
	return 12
p:
	v = 4
	goto q
r:
	f = f + 4
	g = g + d
	goto i
k:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[20])))
	x = 2
	n = g + (w-l)<<(uint(x)%32) + x
	if l == l2 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn2374(m, l, n)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if A == 0 {
		goto e
	}
	e = A
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18]))) = e + n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[20]))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = e + (R - Q)
	goto l
s:
	m.StepsLeft = b - 1
	i = Fn2373(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[20])))
	z = O - y
	if z == 0 {
		e = i
		goto g
	}
	base.MemoryCopy(m, i, y, z)
	e = i
	goto g
f:
	m.StepsLeft = b
	return 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18])))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(c) <= 127 {
		goto t
	}
	if uint32(c) <= 2047 {
		goto u
	}
	if uint32(c) <= 65535 {
		goto v
	}
	if 1114111 < uint32(c) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	if uint32(o) < uint32(r+4) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = r + s
	V = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(V)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = E + s
	t = 63
	F = 128
	W = int32(uint32(c)>>12)&t | F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = G + s
	X = int32(uint32(c)>>6)&t | F
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(X)
	k = c&t | -128
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = H + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(k)
b:
	j = j + 4
	goto m
c:
	goto b
t:
	k = c
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	if uint32(o) < uint32(p+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = p + 1
	S = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	k = c&63 | -128
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	if uint32(o) < uint32(q+3) {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = q + B
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[19]))) = C + B
	D = 63
	U = int32(uint32(c)>>6)&D | 128
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	k = c&D | -128
	goto d
	goto b
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aj = Fn3175(m, l0, T)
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
	Fn4982(m, d)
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
	ab = Fn23699(m, o, 10, n)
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
	q = Fn23699(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	j = Fn23699(m, o, 10, n)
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
	aa = Fn23699(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	e = aa
	goto b
u:
	f = e - E + 1
	goto v
w:
	ac = *(*int32)(unsafe.Add(b, _consts[21]))
	if ac != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	H = f + v + 1
	m.StepsLeft = a - 1
	I = Fn5031(m, d, H)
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
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, d, t, c, u, v, w, g, x, y, i, z, j, A, B int32
	var h, C, k, l, n, D, E, F, o, G, H, I, J, p, K, L int32
	var q, N, r, O, P, Q, e int32
	var R int64
	f = 0
	s = m.G0
	d = s - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 11 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if u == 65 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = F & 64
	if o == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	H = Fn616(m, d+16, c+8, l1, d+15, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4697(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	if H != 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if L == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4697(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	e = f
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
d:
	e = -1
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	g = Fn430(m, v, l1, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if y == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4697(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l&15 != 8 {
		goto j
	}
	n = 0
k:
	if n == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		e = f
		goto a
	}
b:
	m.StepsLeft = b
	return 0
j:
	n = l & 128
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	e = f
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto i
}
func Fn3443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3441(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3441(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, z, A, B, C, D, E, F, G, e, f, H, I int32
	var h, J, q, i, j, k, r, s, t, l, u, n, K, L, g, N int32
	var v, O, w, P, Q, R, S, T, U int32
	var V, W, X, Y, o, p float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	R = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return R
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != J {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto o
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = V
	p = base.F64_convert_i32_s(D)
	goto e
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != C {
		goto d
	}
	goto c
p:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(F)
	p = Y
	goto e
q:
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	o = W
	p = X
	goto e
s:
	m.StepsLeft = b - 1
	K = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto f
l:
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I < 58 {
		goto s
	}
	goto m
o:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto n
	}
	n = i
	goto g
b:
	m.StepsLeft = b
	return 0
}
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3458(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3458(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, z, A, B, C, D, E, F, G, e, f, H, I int32
	var h, J, q, i, j, k, r, s, t, l, u, n, K, L, g, N int32
	var v, O, w, P, Q, R, S, T, U int32
	var V, W, X, Y, o, p float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	R = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return R
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != J {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto o
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = V
	p = base.F64_convert_i32_s(D)
	goto e
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == C {
		goto d
	}
	goto c
p:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(F)
	p = Y
	goto e
q:
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	o = W
	p = X
	goto e
s:
	m.StepsLeft = b - 1
	K = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto f
l:
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I < 58 {
		goto s
	}
	goto m
o:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto n
	}
	n = i
	goto g
b:
	m.StepsLeft = b
	return 0
}
func Fn3469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3344(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4982(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, C, D, e, l, n, o, p, E, F, g, q, G, h, H int32
	var I, J, c, r, K, L, s, N, O, d, P, Q, R, t, S, T int32
	var u, v, w, x, U, i, y, V, f, W, z, A, B, X int32
	var Y int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C == 0 {
		goto f
	}
	e = k
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p == 0 {
		goto h
	}
	g = o
	q = p
i:
	if q&255 == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	h = Fn4720(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		c = h
		r = h
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = J
	B = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = B
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 56
f:
	m.StepsLeft = b - 1
	Fn3321(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = 46101488
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3321(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	g = 46101488
	q = F
	goto i
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if K == 10 {
		goto l
	}
	s = e
m:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	m.StepsLeft = b - 1
	d = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, r, s, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	u = 0
	if base.B2i32(T == u)|base.B2i32(d == u) != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&65280 == 0 {
		f = d
		goto e
	}
	if v&255 == 10 {
		goto n
	}
	i = d
o:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
	f = i
e:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = Y
	A = z
	B = W
	goto k
j:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	r = G
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	s = L + 8
	goto m
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if U == 0 {
		f = x
		goto e
	}
	i = x
	goto o
}
func Fn3658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, h, i, r, c, s, t, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, l, I, n, J, K, L, N int32
	var O, o, P, Q, f int32
	var g, R, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		goto f
	}
	if uint32(h) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 3 {
	case 0:
		goto a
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
	default:
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
e:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return l1 + 28
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if r == 1 {
		o = i
		goto r
	}
	f = i
	goto e
a:
	e = l1 + 28
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4738(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto s
	}
	p = g
t:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		p = R
		goto t
	}
c:
	m.StepsLeft = b
	return 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
}
func Fn3661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, h, i, r, c, s, t, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, l, I, n, J, K, L, N int32
	var O, o, P, Q, f int32
	var g, R, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		goto f
	}
	if uint32(h) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 3 {
	case 0:
		goto a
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
	default:
	}
b:
	e = l1 + 28
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
e:
	m.StepsLeft = b
	return f
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if r == 1 {
		o = i
		goto r
	}
	f = i
	goto e
g:
	m.StepsLeft = b
	return l1 + 28
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4738(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto s
	}
	p = g
t:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		p = R
		goto t
	}
c:
	m.StepsLeft = b
	return 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
}
func Fn3663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, p, i, q, c, r, s, j, k, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, l, L int32
	var N, e int32
	var f, O, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		goto e
	}
	if uint32(h) <= 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
	case 0:
		goto a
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
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = G
o:
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3344(m, l0, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	e = L
c:
	m.StepsLeft = b
	return e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if q == 1 {
		l = i
		goto q
	}
	e = i
	goto c
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 3
	d = l1 + 28
	goto o
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4738(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto r
	}
	n = f
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		n = O
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
}
func Fn3666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, i, p, q, c, r, s, j, k, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, l, L int32
	var N, e int32
	var f, O, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		goto e
	}
	if uint32(h) <= 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
	case 0:
		goto a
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
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 2
	d = l1 + 28
o:
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3344(m, l0, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	e = L
c:
	m.StepsLeft = b
	return e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if p == 1 {
		l = i
		goto q
	}
	e = i
	goto c
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = H
	goto o
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4738(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto r
	}
	n = f
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		n = O
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, w, x, k, y, d, l, n, z, A int32
	var e, B, C, o, D, i, E, p, F, q, G, H, f, I, J, r int32
	var K, L, s, N int32
	var O, P, Q int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(w)>>(uint(x<<1+6)%32))&3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 10 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = f
a:
	m.StepsLeft = b
	return l1 + 28
c:
	if h == 12 {
		goto e
	}
	d = g
	l = h
f:
	if l&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4697(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = y
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = A
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	goto a
i:
	m.StepsLeft = b - 1
	Fn5026(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, v, w, x, y, d, j, z, k, e, l, A int32
	var n, f, B, g, h, C, i, D, E, o, p, F, G, H, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if r&2 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4698(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4698(m, b+72)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if x&16 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if i&65280 != 0 {
		goto g
	}
	o = i
h:
	if o&255 != 4 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p <= F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
	m.StepsLeft = c - 1
	s = Fn4152(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = c
		return s
	}
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	Fn4515(m, 8, 8728476, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto f
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	o = E
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	goto j
}
func Fn4417(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, d, q, B, C, D, r, E, F, G, s, H, f, g, c int32
	var I, h, t, i, j, k, l, J, K, L, N, O, P, Q, u, R int32
	var S, T, U, n, V, o, W, e, X, Y, v, p, w, x, y, Z int32
	_ = T
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(z) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn4413(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+16))
	v = *(*int32)(unsafe.Add(b, uint32(Y)+24))
	if v != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn4415(m, e, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
d:
	A = m.G0
	d = A - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q < 0 {
		goto f
	}
	r = q
g:
	if r&1073741824 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn4626(m, 46102124, G)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	f = H
j:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn4413(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+24))
	t = 4
	i = h
	j = h<<2 - t
	k = c + h<<(uint(t)%32) + 28
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i <= 0 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(k-4))) = 0
	Q = *(*int32)(unsafe.Add(b, uint32(g)+184))
	u = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	if u != 0 {
		goto m
	}
n:
	i = i - 1
	j = j - 4
	k = k - 16
	goto k
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return o
o:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	T = Fn737(m, d, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	V = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = V | 256
	o = n
	goto b
f:
	m.StepsLeft = a - 1
	B = Fn4429(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = D
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	E = Fn4417(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = E
	goto b
i:
	f = 0
	goto j
l:
	m.StepsLeft = a - 1
	l = Fn5008(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.MemoryCopy(m, l, f, int32(48))
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	L = Fn4417(m, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = L
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = O
	m.StepsLeft = a - 1
	Fn4428(m, c, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = c
	goto b
m:
	R = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(c+32+(R-32)&-16)+12)) = 5
	goto n
e:
	p = e + 40
	w = v << 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	x = 16
	y = w - x
	if y != 0 {
		p = p + x
		w = y
		goto p
	}
	goto c
	goto c
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, A, c, h, i, B, j, C, e, r, D, E, s, t int32
	var f, F, k, u, v, G, H, g, l, n, d, I, o, w, x, y int32
	z = *(*int32)(unsafe.Add(a, _consts[24]))
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if q != 255 {
		goto c
	}
d:
	c = p
	h = z * 12
	i = 0 - p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	s = E*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	if t == 46102284 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn5031(m, t, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = v
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	g = H
	l = v
b:
	*(*int32)(unsafe.Add(a, _consts[24])) = g + 8
	n = 12
	d = l + g*n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+n, int32(0), int32(84))
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	o = base.I32_div_s(d-I, n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	w = o
	x = o + 1
h:
	*(*int32)(unsafe.Add(a, _consts[26])) = x
	y = w
i:
	m.StepsLeft = b
	return y
c:
	A = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(A)
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	e = base.I32_div_s(0-(C+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	r = e + 1
	D = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(D) < uint32(r) {
		w = e
		x = r
		goto h
	}
	y = e
	goto i
j:
	j = 12
	c = c + j
	h = h - j
	i = i - j
	goto e
g:
	m.StepsLeft = b - 1
	f = Fn5030(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = f
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	u = k * 12
	if u == 0 {
		g = k
		l = f
		goto b
	}
	base.MemoryCopy(m, f, int32(46102284), u)
	g = k
	l = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, O, al, j, k, am, P, an, ao, ap, aq, Q, ar, as, y int32
	var z, at, R, A, S, n, o, au, T, av, aw, U, B, V, C, D int32
	var ax, W, ay, g, az, aA, aB, d, c, p, aC, q, E, r, aD, s int32
	var F, t, aE, X, u, G, v, aF, Y, e, f, l, aG, w, H, aH int32
	var Z, aa, ab, ac, I, ad, J, h, i, x, ae, aI, af, ag, K, aJ int32
	var ah, L, N, aK, aL, aM, aN, aO, aP, aQ, aR, ai int32
	_ = ar
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ak == 92 {
		goto l
	}
	switch l1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if l4 == 0 {
		goto e
	}
	if l3 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	W = Fn4553(m, l4, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	g = W
p:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 != 0 {
		ai = g
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	m.StepsLeft = b
	return g
l:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = al - O
	m.StepsLeft = b - 1
	k = Fn5030(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	P = k + 16
	if j != 0 {
		goto q
	}
r:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(an)
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
q:
	base.MemoryCopy(m, P, l0+17, j)
	goto r
g:
	m.StepsLeft = b
	return l0
f:
	m.StepsLeft = b
	return ai
c:
	m.StepsLeft = b - 1
	aQ = Fn4857(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = aQ
	goto f
n:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aP)
	goto c
m:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + 1
	goto g
e:
	d = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if base.B2i32(d&3 == p)|base.B2i32(c == p) == p {
		goto s
	}
	e = d
	f = c
	l = base.B2i32(c != p)
d:
	if l == 0 {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(92 == aG)|base.B2i32(uint32(f) < 4) == 0 {
		goto t
	}
	ad = e
	J = f
u:
	if J == 0 {
		goto h
	}
	h = ad
	i = J
b:
	x = h
	ae = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 92 == aI {
		goto w
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		x = x + af
		ae = ag
		goto v
	}
h:
	K = 0
x:
	if K == 0 {
		goto c
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aJ)
	ah = *(*int32)(unsafe.Add(a, _consts[27]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn4551(m, ah, d, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aN = Fn4908(m, N+16, aL, d+L+1, aM+(L^-1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return aN
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		goto y
	}
	y = Q
z:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(at|y)<<2)))
	if R == -1 {
		goto i
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == l0 {
		C = A
		goto j
	}
	n = A
	o = S
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(au != y) != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != av {
		goto k
	}
	m.StepsLeft = b - 1
	aw = Fn23700(m, o+16, l0+16, T)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		C = n
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto i
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != l0 {
		n = B
		o = V
		goto A
	}
	C = B
j:
	D = C
B:
	if D == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	g = ax
	goto p
y:
	m.StepsLeft = b - 1
	ar = Fn4536(m, l0)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = as
	goto z
i:
	D = 0
	goto B
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 92 {
		goto C
	}
	q = c - 1
	E = 0
	r = l0 + 17
	if base.B2i32(r&3 == E)|base.B2i32(q == E) != 0 {
		e = r
		f = q
		l = base.B2i32(q != E)
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 92 {
		h = r
		i = q
		goto b
	}
	s = c - 2
	F = 0
	t = l0 + 18
	if base.B2i32(t&3 == F)|base.B2i32(s == F) != 0 {
		e = t
		f = s
		l = base.B2i32(s != F)
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 92 {
		h = t
		i = s
		goto b
	}
	X = 3
	u = c - X
	G = 0
	v = l0 + 19
	if base.B2i32(v&X == G)|base.B2i32(u == G) != 0 {
		e = v
		f = u
		l = base.B2i32(u != G)
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aF == 92 {
		h = v
		i = u
		goto b
	}
	Y = c - 4
	e = l0 + 20
	f = Y
	l = base.B2i32(Y != 0)
	goto d
C:
	h = d
	i = c
	goto b
t:
	w = e
	H = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = aH ^ 1549556828
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		h = w
		i = H
		goto b
	}
	ab = 4
	ac = w + ab
	I = H - ab
	if 3 < uint32(I) {
		w = ac
		H = I
		goto D
	}
	ad = ac
	J = I
	goto u
w:
	K = x
	goto x
}
func Fn5160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, z, A, B, C, D, E, F, g, G, h, H, I, i, J, K int32
	var L, N, j, k, l, n, O, P, o, Q, R, S, c, p, T, Z int32
	var q, aa, ab, r, U, V, s, t, u, f, W, v, w, ac, ad, X int32
	var x, y, Y, ae, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		e = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = base.I32_rotl(A, int32(15))
	C = A ^ 15104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto f
	}
	i = C
	J = B
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = i * 81
	N = 7
	j = 5
	k = base.I32_rotl(L+base.I32_rotl(J+i*9, N)*j, N) * j
	l = k ^ L + base.I32_rotl(k, int32(14))
	n = l ^ k + base.I32_rotl(l, int32(26))
	O = n ^ l + base.I32_rotl(n, j)
	P = O ^ n + base.I32_rotl(O, int32(24))
	o = z - 1
	Q = P & o
	R = K + Q*20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		e = d
		goto a
	}
	c = R
	p = 0
	T = S
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != P|-2147483648 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(Z == 0)|base.B2i32(q != l1) != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		goto d
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(r == 0)|base.B2i32(r != U) != 0 {
		v = r
		w = U
		goto e
	}
	V = 1
	s = q + V
	t = l1 + V
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if f == 0 {
		v = f
		w = u
		goto e
	}
	W = 1
	if f == u {
		s = s + W
		t = t + W
		goto i
	}
	v = f
	w = u
e:
	if v-w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto d
	}
b:
	X = p + (Q + 1)
	if X&o != 0 {
		goto j
	}
	x = K
k:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		e = d
		goto a
	}
	Y = p + 1
	if uint32(Y) <= uint32((X-y)&o) {
		c = x
		p = Y
		T = y
		goto h
	}
	e = d
a:
	m.StepsLeft = b
	return e
f:
	E = D
	F = C
	g = l1 + 1
	G = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = (F + E&255) * 9
	H = base.I32_rotl(h+G, int32(7)) * 5
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I != 0 {
		E = I
		F = h
		g = g + 1
		G = H
		goto l
	}
	i = h
	J = H
	goto g
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = ae
	goto a
d:
	goto m
j:
	x = c + 20
	goto k
}
func Fn5177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, n, d, e, o, B, C, f, p, q, r, i, s, t, j int32
	var u, D, v, E, w, F, k, G, x, y, H, z, I, J, K, l int32
	var g, A int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = h - c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(n+d-e) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f-e) < uint32(l1) {
		goto f
	}
	if uint32(l1) < uint32(d) {
		goto g
	}
	i = l1 + e
	s = 100
	if uint32(f-s) < uint32(i) {
		goto h
	}
	t = i + s
i:
	j = t
j:
	u = j + 1
	if c == h {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	k = m.T0[F].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = H + 1
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, k, y, z)
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = k
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
n:
	g = 0
b:
	m.StepsLeft = b
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A | 1
	m.StepsLeft = b
	return -1
e:
	o = e + 1
	if o != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + n
	goto n
o:
	base.MemoryCopy(m, c, h, o)
	goto p
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&3 != 0 {
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 2
	m.StepsLeft = b
	return -1
g:
	q = 1
	if uint32(int32(uint32(f)>>(uint(q)%32))) < uint32(d) {
		goto q
	}
	r = d << (uint(q) % 32)
r:
	j = r
	goto j
q:
	r = f
	goto r
h:
	t = i
	goto i
k:
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	v = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		l = v
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w&3 != 0 {
		g = -1
		goto b
	}
	A = w
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&3 != 0 {
		g = -1
		goto b
	}
	A = x
	goto d
}
func Fn5209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, l, f, d, n, o, e, g, p, q, r, s, z, A int32
	var h, t, B, C, D, E, F, i, u, v, G, H, w, x, I, j int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = 0
	if l0 == l {
		e = l
		goto a
	}
	f = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = 255
	if base.B2i32(uint32((d-48)&n) < 10)|base.B2i32(uint32((d&223-65)&n) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-45) < 2))|base.B2i32(d == 126) != 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto j
	}
	if o&4 == 0 {
		goto e
	}
	if base.I32_extend8_s(d) < 33 {
		e = f
		goto a
	}
	switch d - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		e = f
		goto a
	default:
	}
e:
	e = 0
a:
	if e != 0 {
		goto b
	}
	g = k - 33
	if 31 < uint32(g) {
		goto d
	}
	if int32(1)<<(uint(g)%32)&-704622615 != 0 {
		goto b
	}
	if g != 4 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((p-48)&255) < 10 {
		goto f
	}
	switch p - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto f
	default:
	}
d:
	if l0 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
g:
	m.StepsLeft = b
	return j
b:
	if k == 37 {
		goto m
	}
	r = 1
n:
	c = c + r
	goto i
j:
	switch d - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		e = f
		goto a
	default:
		goto e
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((q-48)&255) < 10 {
		goto b
	}
	switch q - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto d
	}
m:
	r = 3
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = c - h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if B&2 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn5208(m, h, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	i = E
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	u = -1
	if i == 0 {
		j = u
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto s
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn5073(m, w, c-w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	if x == 0 {
		j = u
		goto g
	}
	goto l
o:
	z = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	C = Fn5073(m, h, t)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
	goto r
s:
	G = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto h
	goto h
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var t, l, u, E, n, o, a, p, c, h, i, v, F, G, w, x int32
	var H, y, I, z, J, K, A, q, r, B, C, s, j, k, D, d int32
	var e, f int32
	t = 0
	if l3 == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l4)))
	if u <= 0 {
		j = l1
		k = l3
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = l1 + E
	o = l3 + u
	a = l3
	p = l1
	c = t
e:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	h = l1 + c
	i = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if 0 <= i {
		goto f
	}
	v = i & 255
	if uint32(i) <= 4294967263 {
		goto g
	}
	x = -2
	if 4294967279 < uint32(i) {
		d = a
		e = x
		f = c
		goto a
	}
	if o-a < 3 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&47))))
	y = 6
	I = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	z = 63
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H<<(uint(y)%32)+I&z)+48)))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+J<<(uint(y)%32)+K&z)+48)))
	if A == 0 {
		d = a
		e = x
		f = c
		goto a
	}
	if uint32(n) <= uint32(h) {
		goto i
	}
	q = A
	r = 3
c:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	B = 1
	C = c + B
	s = a + r
	if uint32(s) < uint32(o) {
		a = s
		p = p + B
		c = C
		goto e
	}
	j = l1 + C
	k = s
b:
	D = j - l1
	d = k
	e = D
	f = D
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	*(*int32)(unsafe.Add(b, uint32(l4))) = d - l3
	m.StepsLeft = g
	return e
d:
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	m.StepsLeft = g
	return l
f:
	if uint32(h) < uint32(n) {
		q = i
		r = 1
		goto c
	}
	d = a
	e = -3
	f = c
	goto a
g:
	if o-a < 2 {
		j = h
		k = a
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&31))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0+F<<6+G&63)+48)))
	if w == 0 {
		goto j
	}
	if uint32(n) <= uint32(h) {
		goto k
	}
	q = w
	r = 2
	goto c
j:
	d = a
	e = -2
	f = c
	goto a
k:
	d = a
	e = -3
	f = c
	goto a
h:
	j = p
	k = a
	goto b
i:
	d = a
	e = -3
	f = c
	goto a
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, u, K, L, N, v, O, w, P, x, Q, f, l, R, S int32
	var n, y, T, z, U, V, A, c, g, W, X, h, i, B, C, Y int32
	var Z, o, aa, ab, p, d, ac, D, E, ad, F, ae, af, G, q, H int32
	var r, s, ag, ah, j, I, k, e int32
	t = 0
	if l0 == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto b
	}
	if l1 < 0 {
		goto j
	}
	u = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	L = Fn5184(m, K, l2, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		e = u
		goto a
	}
	v = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		k = l1
		goto d
	}
	A = v
l:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	if c == 0 {
		goto m
	}
	g = 0
	if c == g {
		h = g
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if W&3 != 0 {
		h = g
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = X
f:
	if uint32(h) < 4000 {
		k = g
		goto d
	}
	i = h
	B = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	if 2147483646 < uint32(i) {
		e = C
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	if c == o {
		p = o
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aa&3 != 0 {
		p = o
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ab
g:
	m.StepsLeft = b - 1
	d = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, Z, p, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if d < 0 {
		goto o
	}
	if uint32(i) <= uint32(d-1) {
		e = C
		goto a
	}
	E = 0
	if base.B2i32(c == E)|base.B2i32(d == E) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ad&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) < uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F - d
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + d
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af - d
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = d + G
	if base.B2i32(G < 0)^base.B2i32(q < d) != 0 {
		goto p
	}
	H = q
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	r = d + B
	s = 0
	if c == s {
		j = s
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ag&3 != 0 {
		j = s
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
h:
	if 3999 < uint32(j) {
		i = j
		B = r
		goto n
	}
	if r < 0 {
		goto r
	}
	I = r
s:
	k = I
d:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	goto b
c:
	m.StepsLeft = b
	return 0
k:
	w = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto t
	}
u:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	if l == f {
		n = f
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if R&3 != 0 {
		n = f
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = S
i:
	if 256 <= uint32(n) {
		goto v
	}
	z = f
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		A = w
		goto l
	}
	k = z
	goto d
t:
	m.StepsLeft = b - 1
	x = Fn5171(m, 4000)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		e = u
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	y = Fn5292(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if y < 0 {
		goto b
	}
	z = y
	goto w
m:
	m.StepsLeft = b
	return 0
o:
	if d == -1 {
		goto x
	}
	D = 0 - d
y:
	e = D
	goto a
x:
	D = 1546
	goto y
p:
	H = q>>31 ^ -2147483648
	goto q
r:
	I = 2147483647
	goto s
}
func Fn5479(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, f, k, q, K, L, N, r, l, s, O, c, P, Q int32
	var R, S, t, u, v, T, w, U, d, x, y, z, g, A, h, V int32
	var B, C, n, D, W, o, X, Y, E, p, F, Z, i, G, e, H int32
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(l1 == j) != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 18 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == 18 {
		goto a
	}
	f = l1
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if q != K {
		goto k
	}
	l = k
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s != 0 {
		f = s
		k = l
		goto j
	}
	if l != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 3 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 3 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if u == t {
		p = t
		goto d
	}
	v = -1
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	w = Fn5087(m, T, u, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if w == 0 {
		p = v
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(d == 0)|base.B2i32(d == c+44) != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if x == 0 {
		o = d
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if y == 0 {
		o = d
		goto f
	}
	z = -1
	if d == 0 {
		n = z
		goto g
	}
	g = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		n = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if C != 0 {
		g = C
		goto n
	}
	n = 0
g:
	D = n
q:
	if D != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = W
f:
	X = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	p = E
d:
	if p < 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn5443(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if F != 0 {
		i = F
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	e = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	G = i
	goto i
c:
	i = l1
	goto h
k:
	m.StepsLeft = b - 1
	L = Fn5471(m, f, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L < 0 {
		goto t
	}
	r = k
u:
	l = r
	goto l
b:
	m.StepsLeft = b
	return
t:
	r = 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	G = l1
	goto i
o:
	h = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(h+20) {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(V) < uint32(d)) {
		D = 1
		goto q
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		h = B
		goto v
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	e = H
	goto r
}
func Fn5509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, n, o, z, A, c, B, p, C, q, D, E, F, G, H int32
	var I, J, r, K, d, s, t, u, h, v, i, L, w, x, j, y int32
	var N, k, O, P, f, Q int32
	var e int64
	g = 0
	if l0 == g {
		goto i
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(l2 <= l) != 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(n) {
		f = g
		goto b
	}
	o = int32(1) << (uint(n) % 32)
	if o&408 == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	r = Fn5087(m, J, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(d == 0)|base.B2i32(d == l0+44) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		k = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+80))
	if t == 0 {
		k = d
		goto d
	}
	u = -1
	if d == 0 {
		j = u
		goto e
	}
	h = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		j = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if v != 0 {
		goto m
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if x != 0 {
		h = x
		goto l
	}
	j = 0
e:
	y = j
n:
	if y != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = N
d:
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	f = g
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	Fn5443(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
j:
	if o&2054 == 0 {
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = -1
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10763560
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	p = Fn5073(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p == 0 {
		goto g
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[31]))
	if D == q {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	m.StepsLeft = b - 1
	H = Fn5480(m, l0, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	f = q
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return -1
m:
	i = v
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(i+20) {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(L) < uint32(d)) {
		y = 1
		goto n
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		i = w
		goto o
	}
	goto f
	goto f
}
func Fn5775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, c, d, aa, ab, aT, v, ac, w, x, ad, aU, ae, k, aV, y int32
	var af, z, A, ag, aW, ah, l, aX, aY, aZ, B, ai, C, D, aj, a0 int32
	var ak, n, a1, E, al, F, G, am, a2, an, o, e, a3, ao, p, ap int32
	var a4, aq, ar, g, as, at, H, au, a5, h, q, I, J, K, av, a6 int32
	var aw, ax, ay, L, a7, N, O, az, a8, aA, i, a9, ba, aB, bb, bc int32
	var bd, be, P, aC, Q, R, aD, bf, aE, r, bg, S, aF, T, U, aG int32
	var bh, aH, s, V, aI, aJ, W, aK, X, Y, aL, bi, aM, t, aN, aO int32
	var u, bj, aP, aQ, bk, bl, bm, aR, j, bn, bo, bp, aS, f int32
	Z = 0
	if l0 == Z {
		goto q
	}
	c = l0
	d = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ab = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l1 == 0 {
		goto s
	}
	if aa == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aZ != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ai = 8690446
	if B == ai {
		goto t
	}
	if B == 0 {
		goto u
	}
	C = B
	D = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aj != a0 {
		goto w
	}
	ak = 1
	if aj != 0 {
		C = C + ak
		D = D + ak
		goto v
	}
	n = 1
f:
	if n == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	E = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	al = 8958035
	if E == al {
		goto x
	}
	if E == 0 {
		goto y
	}
	F = E
	G = al
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if am != a2 {
		goto A
	}
	an = 1
	if am != 0 {
		F = F + an
		G = G + an
		goto z
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5518(m, c, 8696541)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ao = 0
	if e == ao {
		goto h
	}
	p = ao
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = e + p
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	aq = a4 - 9
	ar = 0
	if base.B2i32(23 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&8388627 == ar) == ar {
		goto C
	}
	if p == 0 {
		goto D
	}
	h = e
	q = ap
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	switch I {
	case 0:
		L = h
		goto i
	default:
		aw = I
		ax = q
	case 9, 10, 13, 32:
		goto F
	}
G:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(aw)
	ay = 1
	h = h + ay
	q = ax + ay
	goto E
q:
	m.StepsLeft = a
	return 0
H:
	m.StepsLeft = a
	return f
c:
	if ab != 0 {
		c = ab
		d = f
		goto r
	}
	goto H
a:
	bd = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bd == 0 {
		f = d
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if be != 1 {
		f = d
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aC = 8711452
	if P == aC {
		goto I
	}
	if P == 0 {
		goto J
	}
	Q = P
	R = aC
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aD != bf {
		goto L
	}
	aE = 1
	if aD != 0 {
		Q = Q + aE
		R = R + aE
		goto K
	}
	r = 1
j:
	if r == 0 {
		f = d
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+36))
	S = *(*int32)(unsafe.Add(b, uint32(bg)+8))
	aF = 8958035
	if S == aF {
		goto M
	}
	if S == 0 {
		goto N
	}
	T = S
	U = aF
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aG != bh {
		goto P
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto O
	}
	s = 1
k:
	if s == 0 {
		f = d
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if V == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aI == 0 {
		j = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)+12))
	if aJ == 0 {
		j = d
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	aK = 8552323
	if W == aK {
		goto Q
	}
	if W == 0 {
		goto R
	}
	X = W
	Y = aK
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aL != bi {
		goto T
	}
	aM = 1
	if aL != 0 {
		X = X + aM
		Y = Y + aM
		goto S
	}
	t = 1
l:
	if t == 0 {
		j = d
		goto d
	}
	aN = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	if aO == 0 {
		goto o
	}
	u = aO
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bj == 1 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if aP != 0 {
		u = aP
		goto U
	}
o:
	aQ = 0
W:
	bk = *(*int32)(unsafe.Add(b, uint32(aQ)+12))
	m.StepsLeft = a - 1
	bl = Fn5775(m, bk, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		goto X
	}
	aR = d
Y:
	j = aR
d:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	bo = Fn5775(m, bn, l1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto Z
	}
	aS = j
aa:
	f = aS
	goto c
s:
	if aa == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aT != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ac = 8432405
	if v == ac {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	w = v
	x = ac
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ad != aU {
		goto ae
	}
	ae = 1
	if ad != 0 {
		w = w + ae
		x = x + ae
		goto ad
	}
	k = 1
m:
	if k == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+36))
	y = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	af = 8958035
	if y == af {
		goto af
	}
	if y == 0 {
		goto ag
	}
	z = y
	A = af
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ag != aW {
		goto ai
	}
	ah = 1
	if ag != 0 {
		z = z + ah
		A = A + ah
		goto ah
	}
	l = 1
n:
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5482(m, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5443(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	f = 1
	goto c
ab:
	k = 1
	goto m
ac:
	k = 0
	goto m
ae:
	k = 0
	goto m
af:
	l = 1
	goto n
ag:
	l = 0
	goto n
ai:
	l = 0
	goto n
b:
	m.StepsLeft = a
	return 0
t:
	n = 1
	goto f
u:
	n = 0
	goto f
w:
	n = 0
	goto f
x:
	o = 1
	goto g
y:
	o = 0
	goto g
A:
	o = 0
	goto g
aj:
	if e == 0 {
		f = d
		goto c
	}
	if l1 == e {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	if e == 0 {
		goto am
	}
	N = l1
	O = e
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if az != a8 {
		goto ao
	}
	aA = 1
	if az != 0 {
		N = N + aA
		O = O + aA
		goto an
	}
	i = 1
e:
	if i != 0 {
		goto ap
	}
	aB = d
aq:
	bb = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	m.T0[bb].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	f = aB
	goto c
h:
	goto aj
C:
	p = p + 1
	goto B
i:
	a7 = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a7)
	goto h
D:
	g = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch as {
	case 0:
		goto h
	default:
	case 9, 10, 13, 32:
		goto ar
	}
	g = g + 1
	goto p
ar:
	at = as
	H = g
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch at & 255 {
	case 0:
		L = g
		goto i
	default:
	case 9, 10, 13, 32:
		goto at
	}
	g = H
	goto p
at:
	au = H + 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	at = a5
	H = au
	goto as
F:
	J = I
	K = q
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch J & 255 {
	case 0:
		L = h
		goto i
	default:
		aw = J
		ax = K
		goto G
	case 9, 10, 13, 32:
	}
	av = K + 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	J = a6
	K = av
	goto au
ak:
	i = 1
	goto e
al:
	i = 0
	goto e
am:
	i = 0
	goto e
ao:
	i = 0
	goto e
ap:
	m.StepsLeft = a - 1
	Fn5482(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5443(m, c)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aB = 1
	goto aq
I:
	r = 1
	goto j
J:
	r = 0
	goto j
L:
	r = 0
	goto j
M:
	s = 1
	goto k
N:
	s = 0
	goto k
P:
	s = 0
	goto k
Q:
	t = 1
	goto l
R:
	t = 0
	goto l
T:
	t = 0
	goto l
V:
	aQ = u
	goto W
X:
	aR = 1
	goto Y
Z:
	aS = 1
	goto aa
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, k, f, g, y, c, z, h, A, B, C, D, l, n, o int32
	var E, F, p, q, i, r, G, H, I, J, d, K, j, L, N, O int32
	var P, s, t, u, Q, R, S, v, w int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if k != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if I != 0 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	w = v
h:
	m.StepsLeft = b
	return w
b:
	w = -1
	goto h
c:
	f = e
	g = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
l:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		f = c
		g = p
		goto i
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	h = 0
	if l0 != 0 {
		goto m
	}
	l = h
	n = h
	o = h
n:
	m.StepsLeft = b - 1
	Fn5532(m, o, l, n, 16, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = D
	n = C
	o = B
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	goto l
e:
	i = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto o
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	d = m.T0[J].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
		*(*int64)(unsafe.Add(a, uint32(d))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		S = *(*int32)(unsafe.Add(a, uint32(R)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
		m.StepsLeft = b
		return 0
	}
	j = 0
	if l0 != 0 {
		goto p
	}
	s = j
	t = j
	u = j
q:
	m.StepsLeft = b - 1
	Fn5532(m, u, s, t, 16, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	m.StepsLeft = b
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = P
	t = O
	u = N
	goto q
}
func Fn6140(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, d, z, A, B, C, n, D, E, F, G, H, I, J, K int32
	var o, f, c, e, i, p, j, q, r, s, k, L, t, N, O, P int32
	var g, u, Q, R, S, v, l, w, T, h, U, V int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	y = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	d = m.T0[y].(func(*base.Module, int32) int32)(m, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(b, uint32(B)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 10 <= uint32((n-48)&255) {
		h = d
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(n)
	m.StepsLeft = a - 1
	Fn6071(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(b, uint32(E)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 46 {
		h = d
		goto b
	}
	H = 46
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(H)
	m.StepsLeft = a - 1
	Fn6071(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(b, uint32(J)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if 9 < uint32((o-48)&255) {
		goto f
	}
	if x&524288 != 0 {
		goto g
	}
	f = 50000
h:
	c = 10
	e = d
	i = 2
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + 1
	if j < c {
		goto j
	}
	if 0 < c {
		goto k
	}
	k = 1
l:
	L = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	t = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, k)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		g = t
		u = k
		goto c
	}
	m.StepsLeft = a - 1
	Fn6061(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = e
b:
	U = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6061(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(l+w))) = uint8(T)
	m.StepsLeft = a
	return l
f:
	l = d
	w = 2
	goto d
g:
	f = 10000000
	goto h
m:
	l = g
	w = j
	goto d
c:
	*(*uint8)(unsafe.Add(b, uint32(g+i))) = uint8(p)
	m.StepsLeft = a - 1
	Fn6071(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(b, uint32(R)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if uint32((v-48)&255) < 10 {
		c = u
		e = g
		i = j
		p = v
		goto i
	}
	goto m
j:
	g = e
	u = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn6066(m, l0, 110, 8605571)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = e
	goto b
k:
	if uint32(f) <= uint32(c) {
		goto n
	}
	q = 1
	r = int32(uint32(c+q) >> (uint(q) % 32))
	if f-r < c {
		goto o
	}
	s = r + c
p:
	k = s
	goto l
o:
	s = f
	goto p
}
func Fn6159(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, c, o, e, f, j, g, p, u, v, w, x, y, z, d int32
	var A, B, C, D, E, F, k, h, G, q, H, I, J, K, L, N int32
	var r, l, s, n, O, P, Q int32
	_, _, _ = x, D, P
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < t {
		goto a
	}
	i = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = o
	f = i
	j = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 32 {
		goto c
	}
	if 2 <= uint32((g-9)&255) {
		goto h
	}
	if g != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + p
i:
	r = f + 1
	if r < f {
		goto j
	}
	l = r
k:
	s = 1
	n = e + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		e = n
		f = l
		j = j + s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	P = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = l
	goto e
a:
	m.StepsLeft = b
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if f < 5 {
		d = c
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if v&64 != 0 {
		d = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < w-j {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if A&64 != 0 {
		k = d
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < B-C {
		k = d
		goto f
	}
	m.StepsLeft = b - 1
	D = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = F
f:
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G != 60 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if q != 33 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if I != 45 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if J != 45 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6131(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if L < 2 {
		i = 0
		goto e
	}
	goto a
h:
	if g != 13 {
		goto l
	}
	goto c
b:
	m.StepsLeft = b
	return
m:
	if q != 63 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6132(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto n
j:
	l = 2147483647
	goto k
}
func Fn6444(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, f, Q, R, d, S int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11758(m, g, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	c = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if n != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if p != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if r != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if t != 0 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(b, uint32(c)+120))
	if v != 0 {
		goto t
	}
u:
	x = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if x != 0 {
		goto v
	}
w:
	z = *(*int32)(unsafe.Add(b, uint32(c)+160))
	if z != 0 {
		goto x
	}
y:
	B = *(*int32)(unsafe.Add(b, uint32(c)+180))
	if B != 0 {
		goto z
	}
A:
	D = *(*int32)(unsafe.Add(b, uint32(c)+200))
	if D != 0 {
		goto B
	}
C:
	F = *(*int32)(unsafe.Add(b, uint32(c)+220))
	if F != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(b, uint32(c)+240))
	if H != 0 {
		goto F
	}
G:
	J = *(*int32)(unsafe.Add(b, uint32(c)+260))
	if J != 0 {
		goto H
	}
I:
	L = *(*int32)(unsafe.Add(b, uint32(c)+280))
	if L != 0 {
		goto J
	}
K:
	O = *(*int32)(unsafe.Add(b, uint32(c)+300))
	if O != 0 {
		goto L
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	Q = *(*int32)(unsafe.Add(b, uint32(f)+324))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = Q
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		c = d
		goto g
	}
	goto f
h:
	m.StepsLeft = a - 1
	Fn6509(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn6509(m, c+20)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn6509(m, c+40)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn6509(m, c+60)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn6509(m, c+80)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn6509(m, c+100)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn6509(m, c+120)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = a - 1
	Fn6509(m, c+140)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = a - 1
	Fn6509(m, c+160)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = a - 1
	Fn6509(m, c+180)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Fn6509(m, c+200)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = a - 1
	Fn6509(m, c+220)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = a - 1
	Fn6509(m, c+240)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = a - 1
	Fn6509(m, c+260)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = a - 1
	Fn6509(m, c+280)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = a - 1
	Fn6509(m, c+300)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, h, u, Y, Z, v, aa, ab, i, w, ac, ad, x, ae, af, y int64
	var o, p, q, ag, ah, z, r, A, ai, aj, B, ak, C, al, D, E int64
	var s int64
	var c, d, F, j, G, H, I, J, K, L, N, O, k, e, l, f int32
	var P, Q, R, S, g, n, T, U, V, W, X int32
	t = 0
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto c
	}
	e = l0
	l = l1
	f = l2
	p = t
d:
	q = base.I64_extend_i32_u(l3)
	if f&1 != 0 {
		goto e
	}
	Q = e
	R = l
	r = p
	S = f
f:
	if f == 1 {
		s = r
		goto a
	}
	g = Q
	n = R
	T = S
	A = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	B = A + ai + aj*q
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(B)
	U = 4
	V = g + U
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	C = 32
	al = int64(*(*uint32)(unsafe.Add(a, uint32(n+U))))
	D = ak + int64(uint64(B)>>(uint(C)%64)) + al*q
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(D)
	E = int64(uint64(D) >> (uint(C) % 64))
	W = 8
	X = T - 2
	if X != 0 {
		g = g + W
		n = n + W
		T = X
		A = E
		goto g
	}
	s = E
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(s)
b:
	m.StepsLeft = b
	return 0
c:
	h = base.I64_extend_i32_u(l3)
	c = l0
	d = l1
	F = l2
	u = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v = u + Y + Z*h
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(v)
	j = 4
	G = c + j
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(d+j))))
	i = 32
	w = aa + ab*h + int64(uint64(v)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(w)
	H = 8
	I = c + H
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(d+H))))
	x = ac + ad*h + int64(uint64(w)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(x)
	J = 12
	K = c + J
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(d+J))))
	y = ae + af*h + int64(uint64(x)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(y)
	o = int64(uint64(y) >> (uint(i) % 64))
	L = 16
	N = c + L
	O = d + L
	k = F - j
	if uint32(j) <= uint32(k) {
		c = N
		d = O
		F = k
		u = o
		goto h
	}
	if k == 0 {
		s = o
		goto a
	}
	e = N
	l = O
	f = k
	p = o
	goto d
e:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	z = p + ag + ah*q
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(z)
	P = 4
	Q = e + P
	R = l + P
	r = int64(uint64(z) >> 32)
	S = f - 1
	goto f
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, a2, A, c, B, i, a3, a4, C, ad, D, E, ae, af, d int32
	var e, f, ag, j, F, G, H, ah, ai, aj, n, I, J, K, L, k int32
	var ak, o, N, al, am, l, p, q, r, s, O, P, an, t, u, ao int32
	var ap, Q, R, S, aq, ar, a5, as, at, au, av, aw, ax, ay, az, aA int32
	var T, U, aB, g, h, V, aC, a6, aD, aE, aF, aG, a7, aH, W, a8 int32
	var aI, X, a9, aJ, Y, aK, aL, aM, Z, v, ba int32
	var aN, aO, bb, bc, aP, bd, be, w, aQ, bf, bg, aR, bh, bi, aS, aa int64
	var aT, aU, bj, bk, aV, ab, aW, bl, bm, aX, bn, bo, x, aY, bp, bq int64
	var aZ, br, bs, a0, a1, ac int64
	_ = a2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = base.B2i32(y < z)
	if y < z {
		goto c
	}
	A = l2
d:
	c = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if y < z {
		goto e
	}
	B = l1
f:
	i = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	a3 = Fn6515(m, l0, i+1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	if a3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return 1
c:
	A = l1
	goto d
e:
	B = l2
	goto f
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = c << 2
	D = C + ad
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = 0
	af = 0
	if c <= af {
		goto k
	}
	if 4 <= uint32(c) {
		goto l
	}
	I = C
	J = E
	K = ae
	L = c
	aT = aN
m:
	aU = aT
	k = af
	ak = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(K+k))))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(J+k))))
	aV = bj + (aU + bk)
	*(*uint32)(unsafe.Add(a, uint32(I+k))) = uint32(aV)
	ab = int64(uint64(aV) >> 32)
	o = k + 4
	N = ak - 1
	if N != 0 {
		aU = ab
		k = o
		ak = N
		goto n
	}
	if uint32(L) < 4 {
		ac = ab
		goto a
	}
	al = 0
	am = al
	aW = ab
	l = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = l + (I + o)
	q = l + (K + o)
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	r = l + (J + o)
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	aX = bl + (aW + bm)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(aX)
	s = 4
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(q+s))))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(r+s))))
	x = 32
	aY = bn + (bo + int64(uint64(aX)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+s))) = uint32(aY)
	O = 8
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(q+O))))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(r+O))))
	aZ = bp + (bq + int64(uint64(aY)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+O))) = uint32(aZ)
	P = 12
	br = int64(*(*uint32)(unsafe.Add(a, uint32(q+P))))
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(r+P))))
	a0 = br + (bs + int64(uint64(aZ)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+P))) = uint32(a0)
	a1 = int64(uint64(a0) >> (uint(x) % 64))
	an = am + s
	if N != an {
		am = an
		aW = a1
		l = l + 16
		goto o
	}
	ac = a1
a:
	t = base.I32_wrap_i64(ac)
p:
	u = i - c
	if u == 0 {
		Z = D
		v = t
		goto b
	}
	ao = E + ad
	ap = u & 3
	if ap != 0 {
		goto q
	}
	aA = ao
	T = D
	U = t
	aB = u
r:
	if 4294967292 < uint32(c-i) {
		Z = T
		v = U
		goto b
	}
	g = aA
	h = T
	V = U
	aC = aB
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = a6 + V
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aE = 4
	aF = 0
	aG = base.B2i32(aD == aF) & V
	a7 = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	aH = aG + a7
	*(*int32)(unsafe.Add(a, uint32(h+aE))) = aH
	if aH != 0 {
		goto t
	}
	W = aG
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aI = W + a8
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI
	if aI != 0 {
		goto v
	}
	X = W
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aJ = X + a9
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aJ
	if aJ != 0 {
		goto x
	}
	Y = X
y:
	aK = 16
	aL = h + aK
	aM = aC - 4
	if aM != 0 {
		g = g + aK
		h = aL
		V = Y
		aC = aM
		goto s
	}
	Z = aL
	v = Y
b:
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + v
	goto j
k:
	t = 0
	goto p
l:
	d = C
	e = E
	f = ae
	ag = c
	aO = aN
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aP = bb + (aO + bc)
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(aP)
	j = 4
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(f+j))))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(e+j))))
	w = 32
	aQ = bd + be + int64(uint64(aP)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+j))) = uint32(aQ)
	F = 8
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(f+F))))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(e+F))))
	aR = bf + bg + int64(uint64(aQ)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+F))) = uint32(aR)
	G = 12
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(f+G))))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e+G))))
	aS = bh + bi + int64(uint64(aR)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+G))) = uint32(aS)
	aa = int64(uint64(aS) >> (uint(w) % 64))
	H = 16
	ah = d + H
	ai = f + H
	aj = e + H
	n = ag - j
	if uint32(j) <= uint32(n) {
		d = ah
		e = aj
		f = ai
		ag = n
		aO = aa
		goto z
	}
	if n == 0 {
		ac = aa
		goto a
	}
	I = ah
	J = aj
	K = ai
	L = n
	aT = aa
	goto m
q:
	Q = ao
	R = D
	S = t
	aq = u
	ar = ap
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = a5 + S
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	at = 4
	au = R + at
	av = Q + at
	aw = 1
	ax = aq - aw
	ay = base.B2i32(as == 0) & S
	az = ar - aw
	if az != 0 {
		Q = av
		R = au
		S = ay
		aq = ax
		ar = az
		goto A
	}
	aA = av
	T = au
	U = ay
	aB = ax
	goto r
t:
	W = aF
	goto u
v:
	X = 0
	goto w
x:
	Y = 0
	goto y
}
func Fn6636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, f, u, g, v, w, h, x, y, z, i, A, c, B, C int32
	var j, D, d int32
	var k, E, l, F, n, G, o, H, p, I, q, J, r, K, e int64
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&-257 != 2 {
		goto d
	}
	if 256 <= uint32(g) {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 9 <= uint32(c) {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 0 {
		goto g
	}
	if c == 0 {
		e = 0
		goto b
	}
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	if c == 1 {
		e = k
		goto b
	}
	E = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	l = E | k<<8
	if c == 2 {
		e = l
		goto b
	}
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	n = F | l<<8
	if c == 3 {
		e = n
		goto b
	}
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	o = G | n<<8
	if c == 4 {
		e = o
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	p = H | o<<8
	if c == 5 {
		e = p
		goto b
	}
	I = int64(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	q = I | p<<8
	if c == 6 {
		e = q
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	r = J | q<<8
	if c == 7 {
		e = r
		goto b
	}
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	e = K | r<<8
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8933159)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8933159)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 225, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8933159)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 226, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8933204)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 223, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
}
func Fn6825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, c, O, P, w, g, l, Q, R, S, k, n, d, T, e, x int32
	var o, U, y, p, z, V, A, h, q, B, C, W, D, E, f, r int32
	var F, X, G, i, Y, Z, s, t, u, aa, ab, ac, H, I, ad, J int32
	var j, ae, K, af, L, ag, v int32
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn6814(m, l1, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	w = P
h:
	if w <= 0 {
		v = 1
		goto c
	}
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(g < l) != 0 {
		k = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if Q <= g {
		k = 0
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+g<<2)))
	k = S
d:
	n = *(*int32)(unsafe.Add(b, uint32(k)+4))
	d = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	T = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn23701(m, d, 44, T+1)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto j
	}
	x = e + 1
	if d == e {
		goto k
	}
	o = 171
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if U == 0 {
		j = o
		goto b
	}
	y = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = y + 1
	z = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	if uint32(z) <= 127 {
		goto m
	}
	A = 0
n:
	if A != 0 {
		y = p
		goto l
	}
	h = d
	q = e - d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if uint32(C) <= 127 {
		goto p
	}
	D = 0
q:
	if D != 0 {
		h = h + B
		q = q - B
		goto o
	}
	E = e
	f = q
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = E - 1
	F = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if uint32(F) <= 127 {
		goto s
	}
	G = 0
t:
	if G != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	i = Fn11754(m, f+1, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		j = o
		goto b
	}
	if f != 0 {
		goto v
	}
w:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(i+f))) = uint8(Z)
	s = p
	t = i
	u = i
e:
	m.StepsLeft = a - 1
	aa = Fn6584(m, s, n, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, u, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa != 0 {
		goto x
	}
	j = 171
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, K, 8449468)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, j, L, L)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = K
c:
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
f:
	j = 172
	goto b
g:
	w = -1
	goto h
j:
	s = d
	t = n
	u = 0
	goto e
k:
	s = x
	t = n
	u = 0
	goto e
m:
	V = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1)+uint32(_consts[33]))))
	A = base.B2i32(8&V != 0)
	goto n
p:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1)+uint32(_consts[33]))))
	D = base.B2i32(8&W != 0)
	goto q
s:
	X = int32(*(*uint16)(unsafe.Add(b, uint32(F<<1)+uint32(_consts[33]))))
	G = base.B2i32(8&X != 0)
	goto t
u:
	if r != h {
		E = r
		f = f - 1
		goto r
	}
	j = o
	goto b
v:
	base.MemoryCopy(m, i, h, f)
	goto w
x:
	H = 1
	I = g + H
	if c == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)))
	J = ad
z:
	if J <= I {
		v = H
		goto c
	}
	g = I
	goto i
y:
	J = -1
	goto z
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, c, o, F, G, H, I, p, J, K, q, f, e, L, N int32
	var O, r, s, P, Q, R, S, t, T, U, V, g, j, W, u, v int32
	var w, k, x, l, y, X, z, Y, Z, h, aa, A, B, C, D, n int32
	var i int32
	_ = U
	E = m.G0
	d = E - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto d
	}
	if l2 != 0 {
		goto g
	}
h:
	if l0 == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = I
j:
	m.StepsLeft = b - 1
	J = Fn6340(m, p, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	i = 0
	goto c
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if l2 == q {
		goto k
	}
	f = l1
	e = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto m
	}
n:
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	W = base.B2i32(j == 10)
	if j == 10 {
		v = g
		goto p
	}
	u = g + 1
	if e != u {
		g = u
		goto o
	}
	v = e
p:
	w = v + W
	if w != 0 {
		goto q
	}
	D = f
	n = e
r:
	if j == 10 {
		goto s
	}
t:
	if n != 0 {
		f = D
		e = n
		goto l
	}
	i = 1
	goto c
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		goto d
	}
	goto f
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(H == 10)
	goto h
i:
	p = 0
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	i = 1
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		goto u
	}
v:
	if l0 == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = S
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	m.StepsLeft = b - 1
	U = Fn6354(m, t, 8511513, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto n
u:
	if l0 == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = O
z:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	P = Fn23713(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn6340(m, r, s, P, d+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	goto v
y:
	r = 0
	goto z
w:
	t = 0
	goto x
q:
	k = f
	x = e
	l = w
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if l0 == y {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = X
C:
	m.StepsLeft = b - 1
	Y = Fn6340(m, z, k, l, d+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + aa
	A = x - h
	B = k + h
	C = l - h
	if C != 0 {
		k = B
		x = A
		l = C
		goto A
	}
	D = B
	n = A
	goto r
B:
	z = 0
	goto C
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto t
}
func Fn6937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, q, aw, P, ax, r, j, Q, R, S, s, T, U, t, u int32
	var V, W, v, w, X, x, y, Y, z, A, Z, aa, ab, ac, ad, ae int32
	var af, ag, ay, B, ah, ai, C, aj, D, E, ak, F, G, al, H, I int32
	var am, an, d, c, az, aA, aB, aC, ao, J, aD, K, L, k, ap, N int32
	var g, l, n, h, O, aq, ar, i, aE, e, as, o, aF, aG, at, aH int32
	var aI, aJ, au, aK, av int32
	f = 0
	p = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	q = p - 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+16)))
	if aw&4 != 0 {
		goto e
	}
	if p == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l3)))
	B = *(*int32)(unsafe.Add(b, uint32(ay+q<<2)))
	ah = 0
	ai = 16
	C = int32(uint32(B) >> (uint(ai) % 32))
	if C != 0 {
		goto g
	}
	aj = ah
h:
	if C != 0 {
		goto i
	}
	D = B
j:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto k
	}
	ak = 0
l:
	if E != 0 {
		goto m
	}
	F = D
n:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto o
	}
	al = 0
p:
	if G != 0 {
		goto q
	}
	H = F
r:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto s
	}
	am = 0
t:
	if I != 0 {
		goto u
	}
	an = H
v:
	d = q<<5 | base.B2i32(B != ah) | aj | ak | al | am + base.B2i32(1 < uint32(an))
c:
	m.StepsLeft = a - 1
	c = Fn11754(m, d<<2+4, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
	av = f
x:
	m.StepsLeft = a
	return av
e:
	P = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if 0 < P {
		goto y
	}
	af = f
z:
	if p != 0 {
		goto A
	}
	ag = 0
B:
	d = ag
	goto c
y:
	ax = *(*int32)(unsafe.Add(b, uint32(l3)))
	r = ax
	j = q
	Q = f
	R = P
	S = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto D
	}
	s = -1
E:
	T = 0
	U = 16
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	u = int32(uint32(t) >> (uint(U) % 32))
	if u != 0 {
		goto F
	}
	V = T
G:
	W = 0
	if u != 0 {
		goto H
	}
	v = t
I:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto J
	}
	X = W
K:
	if w != 0 {
		goto L
	}
	x = v
M:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto N
	}
	Y = 0
O:
	if y != 0 {
		goto P
	}
	z = x
Q:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto R
	}
	Z = 0
S:
	if A != 0 {
		goto T
	}
	aa = z
U:
	if j != 0 {
		goto V
	}
	ab = V | base.B2i32(t != W) | X | Y | Z + base.B2i32(1 < uint32(aa))
W:
	ac = (s^-1)&32 + Q + ab
	ad = 1
	ae = R - ad
	if ae != 0 {
		r = r + 4
		j = j - ad
		Q = ac
		R = ae
		S = s
		goto C
	}
	af = ac
	goto z
D:
	s = S
	goto E
F:
	V = U
	goto G
H:
	v = u
	goto I
J:
	X = 8
	goto K
L:
	x = w
	goto M
N:
	Y = 4
	goto O
P:
	z = y
	goto Q
R:
	Z = 2
	goto S
T:
	aa = A
	goto U
V:
	ab = T
	goto W
A:
	ag = af
	goto B
f:
	d = 0
	goto c
g:
	aj = ai
	goto h
i:
	D = C
	goto j
k:
	ak = 8
	goto l
m:
	F = E
	goto n
o:
	al = 4
	goto p
q:
	H = G
	goto r
s:
	am = 2
	goto t
u:
	an = I
	goto v
a:
	m.StepsLeft = a
	return 0
w:
	aA = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if aA <= 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l3)))
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	ao = aC & 1
Y:
	if ao == 0 {
		o = f
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if J <= 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l3)))
	K = 0
	L = J
	k = J << 5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = L - 1
	N = *(*int32)(unsafe.Add(b, uint32(aD+ap<<2)))
	if N != 0 {
		goto ab
	}
	i = K
ac:
	if 1 < L {
		K = i
		L = ap
		k = k - 32
		goto aa
	}
	if i <= 0 {
		e = i
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(c)))
	if 661 < aE {
		o = 0
		goto b
	}
	e = i
d:
	if d < e {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(c+e<<2))) = -1
	as = e + 1
	if as != 0 {
		goto ae
	}
	o = as
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612074)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11752(m, 3, 106, at, at)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	au = o
af:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	av = au
	goto x
ae:
	m.StepsLeft = a - 1
	aI = Fn6934(m, l0, l1, l2, c, l4)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	au = aI
	goto af
X:
	ao = 0
	goto Y
Z:
	e = 0
	goto d
ab:
	g = K
	l = -2147483648
	n = 32
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l&N != 0 {
		goto ah
	}
	h = g
ai:
	if N&int32(uint32(l)>>1) != 0 {
		goto aj
	}
	O = h
ak:
	aq = 2
	ar = n - aq
	if ar != 0 {
		g = O
		l = int32(uint32(l) >> (uint(aq) % 32))
		n = ar
		goto ag
	}
	i = O
	goto ac
ah:
	if g <= d {
		goto al
	}
am:
	h = g + 1
	goto ai
al:
	*(*int32)(unsafe.Add(b, uint32(c+g<<2))) = k + n - 33
	goto am
aj:
	if h <= d {
		goto an
	}
ao:
	O = h + 1
	goto ak
an:
	*(*int32)(unsafe.Add(b, uint32(c+h<<2))) = k + n - 34
	goto ao
ad:
	o = e + 1
	goto b
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, w, c, x, g, h, y, d, l, z, A, B, e, i, C, D int32
	var E, o, F, G, H, I, p, q, J, j, K, L, r, N, O, P int32
	var Q, R, s, f, S, t, T, U, V, W, X, Y, Z, u, aa, ab int32
	var v, ac, n int32
	_ = G
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l2 == k {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = x
f:
	m.StepsLeft = a - 1
	h = Fn6263(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8832595)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, v, v)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = k
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
e:
	g = -1
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	if 0 < g {
		goto h
	}
i:
	n = h
	goto c
h:
	d = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(d < l) != 0 {
		e = l
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	if z <= d {
		e = 0
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(b, uint32(A+d<<2)))
	e = B
d:
	m.StepsLeft = a - 1
	i = Fn6600(m, 45647576)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	G = Fn6273(m, h, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+4))
	p = 59
	m.StepsLeft = a - 1
	q = Fn23705(m, I, p)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if J == p {
		goto l
	}
	j = 0
m:
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j + 1
	O = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = O
	P = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	Q = Fn7495(m, P, l1, c+4, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	f = Fn6308(m, s, j-s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6575(m, f, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = t
	if t != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8832595)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn11752(m, 34, 119, 8512655, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn6276(m, h, 3490)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	goto c
o:
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = d + 1
	if g != u {
		d = u
		goto j
	}
	goto i
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8832595)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	j = q
	goto m
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8832595)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 143, r, r)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, s, t, u, v, h, d, w, x, y, i, z, j int32
	var A, B, C, D, k, E, l, e, F, n, G, H, I, J, K, L int32
	var o, N, O, f, p, P int32
	g = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if g != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn11755(m, 12, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = Fn6581(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 746 {
		goto j
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		j = h
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn6265(m, 3558)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		j = d
		goto e
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8711631)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524299, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if uint32(g) <= uint32(q) {
		goto d
	}
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	if l4 != 0 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = I + 1
	if l2 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = J + 1
	m.StepsLeft = a
	return c
j:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	goto c
e:
	m.StepsLeft = a - 1
	A = Fn6273(m, j, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8711631)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8711631)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == O {
		goto n
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = p - 1
g:
	goto b
k:
	l = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	if l == 0 {
		goto o
	}
	n = l
p:
	m.StepsLeft = a - 1
	G = Fn6273(m, n, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	goto l
o:
	m.StepsLeft = a - 1
	e = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+16)) = e
	if e == 0 {
		goto f
	}
	n = e
	goto p
m:
	m.StepsLeft = a
	return c
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto b
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, k, w, x, y, z, A, B, e, C, f, D int32
	var E, l, n, g, F, G, o, H, h, I, J, K, L, p, i, N int32
	var q, O, P, Q, R, d int32
	var r, j int64
	_, _, _ = w, A, C
	s = m.G0
	c = s - 96
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn6322(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn6634(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn6323(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	l = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	if e == 258 {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	g = -1
	m.StepsLeft = b - 1
	F = Fn6354(m, l0, 8511563, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		d = g
		goto b
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= H {
		goto g
	}
	q = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+q))))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Q = Fn6354(m, l0, 8413431, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = g
		goto b
	}
i:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	u = Fn6342(m, l0, 8966914)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto j
	}
	k = 0
k:
	d = k
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	k = -1
	goto k
d:
	C = base.B2i32(e == 258)
	if e == 258 {
		goto l
	}
	f = 9059171
m:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = f
	r = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if e == 258 {
		goto n
	}
	j = r
o:
	*(*int64)(unsafe.Add(a, uint32(c+72))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	m.StepsLeft = b - 1
	D = Fn6354(m, l0, 8967928, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto i
	}
	d = -1
	goto b
l:
	f = 8966645
	goto m
n:
	j = 0 - r
	goto o
e:
	n = 8973973
	goto f
g:
	h = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+h))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 58
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	K = Fn6354(m, l0, 8796174, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		d = g
		goto b
	}
	p = 1
	i = h + p
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < N-p {
		h = i
		goto p
	}
	q = i
	goto h
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, E, ah, F, ai, e, aj, ak, f, G, al, H, am, g, an, ao int32
	var h, I, ap, J, aq, i, ar, as, j, K, at, L, au, k, av, aw int32
	var l, N, ax, O, ay, n, az, aA, o, P, aB, Q, aC, p, aD, aE int32
	var q, R, aF, S, aG, r, aH, aI, s, T, aJ, U, aK, t, aL, aM int32
	var u, V, aN, W, aO, v, aP, aQ, w, X, aR, Y, aS, x, aT, aU int32
	var y, Z, aV, aa, aW, z, aX, aY, A, ab, aZ, ac, a0, ad, B, a1 int32
	var a2, C, ae, a3, af, a4, ag, D, a5, a6, d int32
	c = 0
	if base.B2i32(l1 == c)|0 != 0 {
		e = c
		goto c
	}
	E = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah <= E {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		e = c
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	e = int32(uint32(ai)>>7) & 1
c:
	if e != 0 {
		goto z
	}
	h = 0
	if base.B2i32(l1 == h)|0 != 0 {
		i = h
		goto d
	}
	I = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap <= I {
		i = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		i = h
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	i = int32(uint32(aq)>>6) & 1
d:
	if i == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	ar = Fn6342(m, l0, 8850653)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = c
		goto b
	}
C:
	j = 0
	if base.B2i32(l1 == j)|0 != 0 {
		k = j
		goto e
	}
	K = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at <= K {
		k = j
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		k = j
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	k = int32(uint32(au)>>5) & 1
e:
	if k == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	av = Fn6342(m, l0, 9017866)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto r
	}
	d = c
b:
	m.StepsLeft = b
	return d
f:
	d = 1
	goto b
s:
	m.StepsLeft = b - 1
	a5 = Fn6342(m, l0, 8823714)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		d = c
		goto b
	}
	goto f
D:
	C = 0
	if base.B2i32(l1 == C)|0 != 0 {
		D = C
		goto g
	}
	ae = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 <= ae {
		D = C
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af == 0 {
		D = C
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(af+ae))))
	ag = 1
	D = int32(uint32(a4)>>(uint(ag)%32)) & ag
g:
	if D == 0 {
		goto f
	}
	goto s
t:
	A = 0
	if base.B2i32(l1 == A)|0 != 0 {
		B = A
		goto h
	}
	ab = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ <= ab {
		B = A
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		B = A
		goto h
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ab))))
	ad = 1
	B = int32(uint32(a0)>>(uint(ad)%32)) & ad
h:
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a1 = Fn6342(m, l0, 9017866)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto s
	}
	d = c
	goto b
u:
	m.StepsLeft = b - 1
	aX = Fn6342(m, l0, 8863002)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		d = c
		goto b
	}
	goto t
E:
	y = 0
	if base.B2i32(l1 == y)|0 != 0 {
		z = y
		goto i
	}
	Z = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV <= Z {
		z = y
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		z = y
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa+Z))))
	z = int32(uint32(aW)>>2) & 1
i:
	if z == 0 {
		goto D
	}
	goto u
v:
	w = 0
	if base.B2i32(l1 == w)|0 != 0 {
		x = w
		goto j
	}
	X = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR <= X {
		x = w
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		x = w
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+X))))
	x = int32(uint32(aS)>>2) & 1
j:
	if x == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aT = Fn6342(m, l0, 9017866)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto u
	}
	d = c
	goto b
w:
	m.StepsLeft = b - 1
	aP = Fn6342(m, l0, 8816547)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = c
		goto b
	}
	goto v
F:
	u = 0
	if base.B2i32(l1 == u)|0 != 0 {
		v = u
		goto k
	}
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN <= V {
		v = u
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		v = u
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W+V))))
	v = int32(uint32(aO)>>3) & 1
k:
	if v == 0 {
		goto E
	}
	goto w
x:
	s = 0
	if base.B2i32(l1 == s)|0 != 0 {
		t = s
		goto l
	}
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ <= T {
		t = s
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		t = s
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	t = int32(uint32(aK)>>3) & 1
l:
	if t == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aL = Fn6342(m, l0, 9017866)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto w
	}
	d = c
	goto b
y:
	m.StepsLeft = b - 1
	aH = Fn6342(m, l0, 8883581)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = c
		goto b
	}
	goto x
G:
	q = 0
	if base.B2i32(l1 == q)|0 != 0 {
		r = q
		goto m
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF <= R {
		r = q
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S == 0 {
		r = q
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	r = int32(uint32(aG)>>4) & 1
m:
	if r == 0 {
		goto F
	}
	goto y
q:
	o = 0
	if base.B2i32(l1 == o)|0 != 0 {
		p = o
		goto n
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= P {
		p = o
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		p = o
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	p = int32(uint32(aC)>>4) & 1
n:
	if p == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aD = Fn6342(m, l0, 9017866)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto y
	}
	d = c
	goto b
r:
	m.StepsLeft = b - 1
	az = Fn6342(m, l0, 8872616)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = c
		goto b
	}
	goto q
A:
	l = 0
	if base.B2i32(l1 == l)|0 != 0 {
		n = l
		goto o
	}
	N = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= N {
		n = l
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		n = l
		goto o
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	n = int32(uint32(ay)>>5) & 1
o:
	if n == 0 {
		goto G
	}
	goto r
z:
	m.StepsLeft = b - 1
	aj = Fn6342(m, l0, 8850151)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = c
		goto b
	}
	f = 0
	if base.B2i32(l1 == f)|0 != 0 {
		g = f
		goto p
	}
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al <= G {
		g = f
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		g = f
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H+G))))
	g = int32(uint32(am)>>6) & 1
p:
	if g == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	an = Fn6342(m, l0, 9017866)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto B
	}
	d = c
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, w, f, x, l, g, i, y, z, A, d, B, C, h, D, E int32
	var F, G, H, I, J, K, L, N, O, n, o, P, p, Q, q, r int32
	var R, S, T, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, j, s, aj, ak, t, u, al, v, c int32
	k = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	if l1 == k {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = x
f:
	if l <= 0 {
		c = 1
		goto b
	}
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(l1 == i)|base.B2i32(g < i) != 0 {
		d = i
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= g {
		d = 0
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(b, uint32(z+g<<2)))
	d = A
c:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = 9059171
	*(*int32)(unsafe.Add(b, uint32(f))) = l3
	m.StepsLeft = a - 1
	B = Fn6354(m, l2, 8511513, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto h
	}
	h = 0
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	switch D {
	case 0:
		goto i
	case 1:
		goto j
	default:
		c = h
	}
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
e:
	l = -1
	goto f
k:
	c = t
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	c = 0
	goto b
d:
	if s <= 0 {
		c = j
		goto b
	}
	m.StepsLeft = a - 1
	aj = Fn6342(m, l2, 9059145)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= 0 {
		c = j
		goto b
	}
	t = 1
	u = g + t
	if l1 == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = al
m:
	if u < v {
		g = u
		goto g
	}
	goto k
j:
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	P = *(*int32)(unsafe.Add(b, uint32(o)+4))
	p = *(*int32)(unsafe.Add(b, uint32(n)))
	Q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	q = *(*int32)(unsafe.Add(b, uint32(o)))
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	R = Fn6581(m, r)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn6581(m, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn6558(m, l2, r)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		goto n
	}
	m.StepsLeft = a - 1
	X = Fn6342(m, l2, 8913361)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto o
	}
	e = 0
	m.StepsLeft = a - 1
	Z = Fn6896(m, l2, R, Q, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	ab = Fn6342(m, l2, 9015683)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn6558(m, l2, q)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	af = Fn6342(m, l2, 8913361)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	ah = Fn6896(m, l2, T, P, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = e
	s = ah
	goto d
i:
	E = *(*int32)(unsafe.Add(b, uint32(d)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	m.StepsLeft = a - 1
	G = Fn6558(m, l2, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn6342(m, l2, 9015683)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		c = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K)+4))
	m.StepsLeft = a - 1
	N = Fn6558(m, l2, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = h
	s = N
	goto d
n:
	c = 0
	goto b
o:
	c = 0
	goto b
l:
	v = -1
	goto m
}
func Fn7794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, H, j, I, J, p, k, q, r, K, L, s, N, O, P, Q int32
	var R, S, ac, T, U, ad, t, V, u, v, w, l, W, x, y, d int32
	var ae, af, z, ag, ah, ai, aj, X, ak, al, am, an, c, n, ao, ap int32
	var Y, aq, Z, A, B, ar, as, at, C, au, g, o, av, e, aw, aa int32
	var D, E, F, ax, ay, ab, az, h, i, aA, aB, G int32
	f = 0
	H = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if H == f {
		D = f
		E = f
		F = 124
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	I = 8693406
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		goto g
	}
	p = j + 1
	k = I
	q = 7
	r = J
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(q == K)|(base.B2i32(r != L)|base.B2i32(L == K)) != 0 {
		P = k
		Q = r
		goto i
	}
	s = 1
	N = k + s
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O != 0 {
		p = p + s
		k = N
		q = q - s
		r = O
		goto h
	}
	P = N
	Q = 0
i:
	R = P
	S = Q
j:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if S-ac == 0 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[34])))
	if base.B2i32(t == 0)|base.B2i32(t != V) != 0 {
		x = t
		y = V
		goto e
	}
	u = j + 1
	v = 8693505
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if l == 0 {
		x = l
		y = w
		goto e
	}
	W = 1
	if l == w {
		u = u + W
		v = v + W
		goto l
	}
	x = l
	y = w
e:
	if x-y != 0 {
		G = f
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6600(m, 45637176)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		G = -1
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	z = Fn7788(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	al = Fn8514(m, d, z)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7789(m, l1, z)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	Fn6871(m, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if al == 0 {
		h = c
		i = n
		goto b
	}
	if c == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)))
	Y = ap
o:
	if Y <= 0 {
		h = c
		i = n
		goto b
	}
	if c == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)))
	Z = aq
q:
	A = Z - 1
	B = 0
	if base.B2i32(c == B)|base.B2i32(A < B) != 0 {
		C = B
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)))
	if ar <= A {
		C = 0
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as+A<<2)))
	C = at
f:
	au = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if au != 0 {
		goto r
	}
	g = 0
	o = c
s:
	av = *(*int32)(unsafe.Add(b, uint32(l0)))
	if av != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	e = Fn6600(m, 45657188)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto u
	}
	if g != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o
	aa = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = aa
	m.StepsLeft = a
	return aa
d:
	m.StepsLeft = a
	return G
b:
	m.StepsLeft = a - 1
	Fn6276(m, i, 3457)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, h, 3207)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = -1
	goto d
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8693971)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, F, ab, ab)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = D
	i = E
	goto b
r:
	D = c
	E = n
	F = 161
	goto c
g:
	R = I
	S = 0
	goto j
k:
	T = 0
	m.StepsLeft = a - 1
	U = Fn7796(m, l1, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if U != 0 {
		g = U
		o = T
		goto s
	}
	h = T
	i = f
	goto b
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn6871(m, d)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8693971)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 150, X, X)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
n:
	Y = -1
	goto o
p:
	Z = -1
	goto q
t:
	D = o
	E = g
	F = 160
	goto c
u:
	h = o
	i = g
	goto b
v:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = a
	return 1
}
func Fn8192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, c, e, f, o, p, q, r, s, t, u, v, w, x, y int32
	var j, z, A, g, B, C, h, D, E, F, G, H, I, J, K, k int32
	var L, l, N, O, P, Q, R, S, T, U, V, W, d int32
	i = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	f = Fn8252(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f <= 407 {
		goto e
	}
	if f == 408 {
		goto f
	}
	if f != 920 {
		goto d
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	switch s - 2 {
	case 0:
		goto h
	default:
		d = 0
	case 3:
		goto i
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	T = Fn8169(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11758(m, V, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = T
	goto b
i:
	m.StepsLeft = b - 1
	O = Fn8251(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn7283(m, O, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	goto c
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, k, 8403288)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 224, l, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = k
	goto b
f:
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 5 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn7248(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	h = Fn6440(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn6942(m, E, F, 2, c+12, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = G
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	m.StepsLeft = b - 1
	Fn6444(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	w = Fn8248(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(w)+64))
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = y
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	if f == 28 {
		goto g
	}
	if f != 116 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 2 {
		goto j
	}
	d = 0
	goto b
h:
	m.StepsLeft = b - 1
	t = Fn8251(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	goto c
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, e, A, B, o, C, D, E, F, G, H, I, i, J, j int32
	var p, q, k, g, l, K, L, N, h, O, r, P, Q, n, s, t int32
	var u, R, S, c, T, v, U, w, V, x, W, X, y, Y, f int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if base.B2i32(l1 == d)|base.B2i32(l4 == d) == d {
		goto f
	}
	if l0 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn8238(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		f = 1
		goto b
	}
c:
	i = e + 12
	if l2 != 0 {
		goto j
	}
	u = 0
	if l1 == u {
		c = u
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn8846(m, i, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
d:
	if l4|c == 0 {
		goto k
	}
	x = 1
	if l0 == 0 {
		f = x
		goto b
	}
	if l4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if c != 0 {
		goto n
	}
	y = -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	f = x
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8680905)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 786691, o, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if E == 0 {
		goto i
	}
	goto h
j:
	if l3 == -1 {
		goto q
	}
	j = l3
r:
	if i != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	if p != 0 {
		goto u
	}
	k = 15
v:
	g = k
	l = k<<2 + 45676620
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= 15 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	N = Fn6278(m, L, g-16)
	a = m.M
	b = m.StepsLeft
	h = N
y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if O&1 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	P = Fn23713(m, r)
	a = m.M
	b = m.StepsLeft
	if P != j {
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn6319(m, r, l2, j)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		t = h
		goto z
	}
e:
	n = 1
	s = g - n
	if uint32(n) < uint32(s+n) {
		g = s
		l = l - 4
		goto w
	}
A:
	t = 0
z:
	c = t
	goto d
q:
	m.StepsLeft = b - 1
	J = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	j = J
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto t
u:
	m.StepsLeft = b - 1
	q = Fn6277(m, p)
	a = m.M
	b = m.StepsLeft
	if q < -14 {
		goto A
	}
	k = q + 15
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	h = K
	goto y
k:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, v, 8680905)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 156, w, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = v
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	goto m
n:
	if l1 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	y = X
	goto o
}
func Fn8312(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, c, y, z, g, A, h, B, l, C, e, n, i, D, E int32
	var F, o, G, p, H, q, I, r, J, j, K, s, L, N, O, t int32
	var P, Q, R, S, T, U, u, k, V, v, W, w, X, Y, Z, d int32
	f = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 912 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	h = Fn7247(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)+72))
	if l == 0 {
		goto e
	}
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	n = 12
	i = c + 4
	m.StepsLeft = a - 1
	D = Fn7912(m, l, c+n, c+8, i, e+n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		j = f
		goto c
	}
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(i)))
	if 0 <= F {
		goto d
	}
	p = 150
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, q, 8610326)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, p, r, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = q
c:
	m.G0 = e + 16
	if j == 0 {
		d = f
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	s = Fn8593(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s <= 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	R = Fn6508(m, Q)
	b = m.M
	a = m.StepsLeft
	S = base.I32_div_s(R+7, int32(8))
	T = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	U = Fn6508(m, T)
	b = m.M
	a = m.StepsLeft
	u = 1
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if S-s-base.B2i32(U&7 == u) < k {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(g)+36)) = k
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = Y
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = k
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(g)+28)) = Z
	d = u
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	d = 1
	goto b
d:
	o = 1
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if G == o {
		j = o
		goto c
	}
	p = 139
	goto f
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448881)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 143, t, t)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, v, 8448881)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 150, w, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = v
	goto b
}
func Fn8498(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, h, x, i, y, j, z, A, k, B, l, C, n, d int32
	var D, E, o, F, G, H, I, p, g, J, K, L, N, q, O, r int32
	var P, Q, R, s, t, S, f, T, U, V, W, X, u, Y, Z, e int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = l0 + base.B2i32(n == 45)
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if D != 48 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if E|32 != 120 {
		goto c
	}
	o = d + 2
	m.StepsLeft = a - 1
	F = Fn6565(m, c+12, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = o
	g = F
f:
	if g != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6511(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, q, 8845184)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 100, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, h, 8845184)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 109, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, k, 8845184)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524291, l, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = k
	goto b
i:
	if n == 45 {
		goto j
	}
	s = 1
k:
	t = 0
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn6639(m, S, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6511(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	if s == 0 {
		goto m
	}
n:
	e = f
	goto b
c:
	m.StepsLeft = a - 1
	H = Fn6566(m, c+12, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = d
	g = H
	goto f
g:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(p+g))))
	if J == 0 {
		goto i
	}
	goto h
j:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	s = base.B2i32(base.B2i32(R == 0) != 0)
	goto k
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8845184)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 101, u, u)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = t
	goto b
m:
	Z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = Z | 256
	goto n
}
func Fn8556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, e, u, v, h, w, i, x, y, z, j, A, f, B, C int32
	var k, D, E, l, g, F, G, n, H, I, o, p, J, q, K, L int32
	var r, N, O, P, Q, R, s, S, c int32
	d = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	if l4 < d {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669998)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 786690, s, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669998)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 221, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if x == i {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+68))
	if E != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	O = Fn8558(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto b
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669998)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 148, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
	goto b
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669998)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 131, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
	goto b
g:
	l = *(*int32)(unsafe.Add(b, uint32(f)+88))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669998)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 189, n, n)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if g != 1 {
		goto k
	}
	o = 0
l:
	m.StepsLeft = a - 1
	p = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, I, l1, e+12, o+l4, l3, l4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		c = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	c = p
	goto b
h:
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if 0 < g {
		goto j
	}
	goto i
k:
	o = g
	goto l
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8669998)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 189, r, r)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn8790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, d, f, k, y, z, A, l, B, g, C, D, n, E, o int32
	var F, p, G, H, I, q, J, c, h, K, i, L, N, O, r, P int32
	var s, Q, R, S, T, t, U, u, V, W, X, Y, e, v, Z, aa int32
	var ab, w int32
	j = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	k = -1
	y = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if y == j {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if A == 0 {
		goto c
	}
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if B == l {
		c = l
		h = k
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn6429(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn7855(m, f, g+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = p
	if 0 < p {
		c = g
		h = 16
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723697)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11752(m, 10, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
b:
	v = 0
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11758(m, Z, 9059171, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, e)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = v
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return w
d:
	K = *(*int32)(unsafe.Add(b, uint32(f)+64))
	m.StepsLeft = a - 1
	i = Fn6639(m, K, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	s = Fn6612(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn6571(m, 116)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u == 0 {
		e = c
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	X = Fn7427(m, l0, u, h, c, W, s)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		w = 1
		goto f
	}
	e = c
	goto b
c:
	c = 0
	h = k
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, n, 8723697)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 10, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = n
	goto b
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723697)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 10, 524301, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = c
	goto b
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723697)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 10, 524301, t, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn9490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, o, p, q, r, F, d, s, i, t, u, e, v, f, g int32
	var G, j, H, w, I, x, J, k, y, z, l, n, A, K, B, C int32
	var D, L, N int32
	var h int64
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = -1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	o = l1 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	r = 64 - q
	if r != 0 {
		goto c
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn9489(m, l1, o, F)
	a = m.M
	b = m.StepsLeft
	if p&3 != 0 {
		goto e
	}
	d = l0
f:
	s = p + 3
	i = int32(uint32(s) >> 2)
	if i == 0 {
		goto a
	}
	t = i & 3
	u = 0
	if 16 <= uint32(s) {
		goto g
	}
	y = u
h:
	z = y << 2
	l = d + z
	n = l1 + z
	A = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	B = 4
	C = A - 1
	if C != 0 {
		l = l + B
		n = n + B
		A = C
		goto i
	}
a:
	if l0 != d {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6420(m, l1, 120)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
c:
	base.MemoryFill(m, o+q, int32(0), r)
	goto d
e:
	d = c
	goto f
g:
	e = 0
	v = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + d
	g = l1 + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	j = 4
	H = *(*int32)(unsafe.Add(a, uint32(g+j)))
	*(*int32)(unsafe.Add(a, uint32(f+j))) = H
	w = 8
	I = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = I
	x = 12
	J = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = J
	k = v + j
	if i&1073741820 != k {
		e = e + 16
		v = k
		goto l
	}
	if t == 0 {
		goto a
	}
	y = k
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if D != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn6420(m, d, 32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, d, D)
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn9655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, d, e, x, q, i, c, y, z, A, B, C, D, E, F int32
	var r, G, H, j, s, k, o, I, l, J, K, p, L, N, O, P int32
	var Q, R, S, T, t, n, u, v, g, U, V, h int32
	f = 0
	w = m.G0
	d = w - 80
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn8593(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e <= 0 {
		h = f
		goto c
	}
	q = base.I32_div_u_s(l6, e)
	if l5 == 0 {
		h = f
		goto c
	}
	i = q + base.B2i32(l6 != q*e)
	if 255 < uint32(i) {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn8677(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn8674(m, c, l1, l2, l0, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		g = f
		goto d
	}
	if i == 0 {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(B)
	m.StepsLeft = a - 1
	C = Fn8675(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn8675(m, c, d+15, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	r = d + 16
	m.StepsLeft = a - 1
	G = Fn8676(m, c, r, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if uint32(e) < uint32(l6) {
		goto f
	}
	j = l6
g:
	if j != 0 {
		goto h
	}
i:
	s = 1
	if i == s {
		g = s
		goto d
	}
	k = j
	o = 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = o + 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(I)
	l = 0
	m.StepsLeft = a - 1
	J = Fn8674(m, c, l, l, l, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	p = d + 16
	m.StepsLeft = a - 1
	L = Fn8675(m, c, p, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn8675(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Q = Fn8675(m, c, d+15, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	S = Fn8676(m, c, p, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	t = l6 - k
	if uint32(e) < uint32(t) {
		goto k
	}
	n = t
l:
	if n != 0 {
		goto m
	}
n:
	u = 1
	v = o + u
	if uint32(v) < uint32(i) {
		k = k + n
		o = v
		goto j
	}
	g = u
d:
	m.StepsLeft = a - 1
	Fn6420(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8678(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = g
c:
	m.G0 = d + 80
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	g = 1
	goto d
b:
	g = 0
	goto d
f:
	j = e
	goto g
h:
	base.MemoryCopy(m, l5, r, j)
	goto i
k:
	n = e
	goto l
m:
	base.MemoryCopy(m, k+l5, p, n)
	goto n
}
func Fn9713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, w, d, x, y, k, z, j, A, B, C, D, E, r, l, i int32
	var F, c, G, H, I, J, s, K, t, e, L, N, O, P, o, Q int32
	var R, S, T, U, p, u, q, v, f, g, h, V, W, X int32
	n = 0
	w = m.G0
	d = w - 80
	m.G0 = d
	m.StepsLeft = a - 1
	x = Fn8668(m, l0, l1, l2, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		q = n
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn8667(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn8666(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	D = Fn8670(m, j, d+16, d+12, 64)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		p = j
		goto d
	}
	r = j
	l = l5
	i = l6
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7028(m, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8666(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	I = Fn8669(m, c, d+16, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		q = c
		goto c
	}
	if uint32(i) <= uint32(k) {
		e = 0
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn8666(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto f
	}
	t = 0
	f = t
	g = t
	h = c
b:
	m.StepsLeft = a - 1
	Fn7028(m, h)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7028(m, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.G0 = d + 80
	m.StepsLeft = a
	return f
c:
	v = 0
	f = v
	g = v
	h = q
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	q = n
	goto c
d:
	u = 0
	f = u
	g = p
	h = u
	goto b
g:
	m.StepsLeft = a - 1
	B = Fn8669(m, j, l3, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = j
		goto d
	}
	goto h
k:
	f = o
	g = e
	h = 0
	goto b
j:
	p = 0
	goto d
f:
	if l3 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	L = Fn8669(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = 0
		g = e
		h = c
		goto b
	}
l:
	if uint32(i) <= uint32(k) {
		goto m
	}
	o = 0
	m.StepsLeft = a - 1
	Q = Fn8670(m, c, l, o, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		f = o
		g = e
		h = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn7028(m, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn8670(m, e, d+16, d+12, 64)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		r = e
		l = l + k
		i = i - k
		goto i
	}
	goto k
m:
	m.StepsLeft = a - 1
	O = Fn8670(m, c, d+16, d+12, 64)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto n
	}
	if i != 0 {
		goto o
	}
p:
	f = 1
	g = e
	h = c
	goto b
n:
	f = 0
	g = e
	h = c
	goto b
o:
	base.MemoryCopy(m, l, d+16, i)
	goto p
}
func Fn9767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, d, B, h, C, i, j, k, l, D, E, n, F, G, o, H int32
	var p, I, J, K, L, N, O, q, P, r, Q, s, e, t, R, S int32
	var T, f, U, V, u, g, W, v, w, x, X, Y, y, Z, z, aa int32
	var c int32
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	B = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if B == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if F == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	J = Fn9769(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(N) < uint32(L) {
		goto h
	}
	s = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == s {
		f = s
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if t == 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	R = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = T
c:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if l2 <= 0 {
		goto j
	}
	u = l2
k:
	m.StepsLeft = a - 1
	g = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l1, u, l3, l4, l5, d+12, 4)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	w = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if w == 0 {
		c = g
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(v)+36))
	if x == 0 {
		c = g
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)))
	i = C
m:
	j = *(*int32)(unsafe.Add(b, _consts[36]))
	if j != 0 {
		l = j
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[37]))
	if k != 0 {
		l = k
		goto d
	}
	n = 0
n:
	c = n
	goto b
l:
	i = 0
	goto m
d:
	m.StepsLeft = a - 1
	D = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		n = D
		goto n
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, o, 8398116)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 187, p, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = o
	goto b
g:
	c = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, q, 8398116)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 194, r, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = q
	goto b
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, y, 8440460)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 182, z, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = y
	goto b
j:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	u = V
	goto k
}
func Fn9773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, as, B, C, d, at, au, av, D, e, E, aw, F, G int32
	var f, ax, ay, az, H, g, I, aA, J, K, h, aB, aC, aD, L, i int32
	var N, aE, O, P, j, aF, aG, aH, Q, k, R, aI, S, T, l, aJ int32
	var aK, aL, U, n, V, aM, W, X, o, aN, aO, aP, Y, p, Z, aQ int32
	var aa, ab, q, aR, aS, aT, ac, r, ad, aU, ae, af, s, aV, aW, aX int32
	var ag, t, ah, aY, ai, aj, u, aZ, a0, a1, ak, v, al, a2, am, an int32
	var w, a3, a4, ao, x, ap, a5, aq, ar, y, a6, a7 int32
	var a8, a9 int64
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto c
	}
	c = l1
	A = z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	as = Fn23706(m, 8668360, A)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto z
	}
	B = c + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		c = B
		A = C
		goto y
	}
c:
	d = 0
A:
	if d == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	au = Fn6719(m, d, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto e
	}
	e = l1
	E = D
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn23706(m, 8630198, E)
	b = m.M
	a = m.StepsLeft
	if aw == 0 {
		goto C
	}
	F = e + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		e = F
		E = G
		goto B
	}
e:
	f = 0
D:
	if f == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	ay = Fn6719(m, f, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto f
	}
	goto b
z:
	d = c
	goto A
a:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if H == 0 {
		goto g
	}
	g = l1
	I = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn23706(m, 8600517, I)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto F
	}
	J = g + 20
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	if K != 0 {
		g = J
		I = K
		goto E
	}
g:
	h = 0
G:
	if h == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	aC = Fn6725(m, h, aB)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto h
	}
	goto b
C:
	f = e
	goto D
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		goto i
	}
	i = l1
	N = L
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aE = Fn23706(m, 8600502, N)
	b = m.M
	a = m.StepsLeft
	if aE == 0 {
		goto I
	}
	O = i + 20
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != 0 {
		i = O
		N = P
		goto H
	}
i:
	j = 0
J:
	if j == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	aG = Fn6725(m, j, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto j
	}
	goto b
F:
	h = g
	goto G
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		goto k
	}
	k = l1
	R = Q
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn23706(m, 8600868, R)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto L
	}
	S = k + 20
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	if T != 0 {
		k = S
		R = T
		goto K
	}
k:
	l = 0
M:
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	aK = Fn6725(m, l, aJ)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto l
	}
	goto b
I:
	j = i
	goto J
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	if U == 0 {
		goto m
	}
	n = l1
	V = U
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn23706(m, 8600855, V)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto O
	}
	W = n + 20
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	if X != 0 {
		n = W
		V = X
		goto N
	}
m:
	o = 0
P:
	if o == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	aO = Fn6725(m, o, aN)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto n
	}
	goto b
L:
	l = k
	goto M
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Y == 0 {
		goto o
	}
	p = l1
	Z = Y
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aQ = Fn23706(m, 8600736, Z)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		goto R
	}
	aa = p + 20
	ab = *(*int32)(unsafe.Add(b, uint32(aa)))
	if ab != 0 {
		p = aa
		Z = ab
		goto Q
	}
o:
	q = 0
S:
	if q == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	aS = Fn6725(m, q, aR)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto p
	}
	goto b
O:
	o = n
	goto P
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ac == 0 {
		goto q
	}
	r = l1
	ad = ac
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aU = Fn23706(m, 8600774, ad)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		goto U
	}
	ae = r + 20
	af = *(*int32)(unsafe.Add(b, uint32(ae)))
	if af != 0 {
		r = ae
		ad = af
		goto T
	}
q:
	s = 0
V:
	if s == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	aW = Fn6725(m, s, aV)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto r
	}
	goto b
R:
	q = p
	goto S
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ag == 0 {
		goto s
	}
	t = l1
	ah = ag
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aY = Fn23706(m, 8468136, ah)
	b = m.M
	a = m.StepsLeft
	if aY == 0 {
		goto X
	}
	ai = t + 20
	aj = *(*int32)(unsafe.Add(b, uint32(ai)))
	if aj != 0 {
		t = ai
		ah = aj
		goto W
	}
s:
	u = 0
Y:
	if u == 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	a0 = Fn6725(m, u, aZ)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto t
	}
	goto b
U:
	s = r
	goto V
t:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ak == 0 {
		goto u
	}
	v = l1
	al = ak
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a2 = Fn23706(m, 8691371, al)
	b = m.M
	a = m.StepsLeft
	if a2 == 0 {
		goto aa
	}
	am = v + 20
	an = *(*int32)(unsafe.Add(b, uint32(am)))
	if an != 0 {
		v = am
		al = an
		goto Z
	}
u:
	w = 0
ab:
	if w == 0 {
		goto v
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	a3 = Fn6731(m, w, a8)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto v
	}
	goto b
X:
	u = t
	goto Y
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ao == 0 {
		goto w
	}
	x = l1
	ap = ao
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a5 = Fn23706(m, 8618767, ap)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto ad
	}
	aq = x + 20
	ar = *(*int32)(unsafe.Add(b, uint32(aq)))
	if ar != 0 {
		x = aq
		ap = ar
		goto ac
	}
w:
	y = 0
ae:
	if y == 0 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	a6 = Fn6731(m, y, a9)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto x
	}
	goto b
aa:
	w = v
	goto ab
x:
	m.StepsLeft = a
	return 1
ad:
	y = x
	goto ae
}
func Fn9802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, o, N, f, g, p, O, q, h, r, P, s, t, i, u int32
	var Q, R, S, T, v, U, V, w, j, x, W, y, z, k, A, X int32
	var Y, Z, aa, ab, ac, B, l, C, ad, D, E, F, n, G, ae, af int32
	var e, ag, H, I, ah, ai, J, aj, K, ak, al, am, d int32
	L = m.G0
	c = L - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if o == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = N
g:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	p = 1
	if l1 == g {
		d = p
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	if O == 0 {
		d = p
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	h = l1
	r = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn23706(m, 8398171, r)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto i
	}
	s = h + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		h = s
		r = t
		goto h
	}
c:
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto d
	}
	j = l1
	x = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn23706(m, 8727005, x)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto n
	}
	y = j + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		j = y
		x = z
		goto m
	}
d:
	k = 0
o:
	if k != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto e
	}
	l = l1
	C = B
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn23706(m, 8428640, C)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto s
	}
	D = l + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		l = D
		C = E
		goto r
	}
e:
	F = 0
t:
	if F == 0 {
		d = 1
		goto b
	}
	n = 0
	G = l0 + 4
	m.StepsLeft = a - 1
	ae = Fn8897(m, G, l1, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = n
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(G)))
	if e != 0 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	al = Fn8900(m, l0, l1, 8888389, 0, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	f = 0
	goto g
i:
	i = h
	goto j
k:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn6737(m, i, c+12, u, c+8)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = u
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	m.StepsLeft = a - 1
	Fn11758(m, S, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		v = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+168)) = v
		U = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l0)+152)) = U
		V = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+160)) = V
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	k = j
	goto o
p:
	A = 0
	m.StepsLeft = a - 1
	X = Fn6737(m, k, c+12, A, c+8)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = A
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	Fn11758(m, Z, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+168)) = 0
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = ab
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = ac
	goto q
s:
	F = l
	goto t
u:
	if e == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = 1
	I = int32(uint32(ag)>>(uint(H)%32)) & H
x:
	if I != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	K = Fn8593(m, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K <= 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = K
	goto v
w:
	I = 0
	goto x
y:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8490495)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 183, J, J)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = n
	goto b
}
func Fn9850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, c, f, e, u, g, v, l, w, x, y, n, z, A, B int32
	var j, h, i, C, D, E, F, G, H, I, J, K, o, L, N, O int32
	var P, p, Q, R, q, r, S, T, s, U, V, W, d int32
	k = l2
	t = m.G0
	c = t - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	e = *(*int32)(unsafe.Add(b, uint32(f)+12))
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(u)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	v = g << 3
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(v)
	l = 5
	w = int32(uint32(g) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(w)
	x = int32(uint32(g) >> 13)
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(x)
	y = int32(uint32(g) >> 21)
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(y)
	if k != 255 {
		goto d
	}
	n = l
e:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn8453(m, e, z, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	j = f + 242
	h = g
	i = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn8454(m, e, c+10, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	E = Fn8454(m, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	if l5 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn8454(m, e, l5, l6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(k)
	n = 6
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	d = 0
	goto b
j:
	d = s
	goto b
h:
	d = 0
	goto b
i:
	d = 0
	goto b
c:
	if l7 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	I = Fn8454(m, e, l7, l8)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = 0
		goto b
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if uint32(h) < uint32(K) {
		goto l
	}
	p = 0
	m.StepsLeft = a - 1
	Q = Fn8455(m, e, i, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+16))
	r = h - q
	if r == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	T = S + 1
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(T)
	s = 0
	U = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	V = Fn8453(m, e, U, s)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		h = r
		i = i + q
		goto g
	}
	goto j
l:
	o = 0
	m.StepsLeft = a - 1
	L = Fn8455(m, e, j, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = o
		goto b
	}
	if h != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn6420(m, j, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 1
	goto b
n:
	base.MemoryCopy(m, i, j, h)
	goto o
m:
	d = 1
	goto b
}
func Fn10122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, c, F, g, G, j, s, k, h, l, i, H, I, J, K int32
	var L, t, N, O, e, n, o, P, Q, u, v, d, w, x, p, y int32
	var z, q, A, B, C, D, f int32
	var R, S, T, U int64
	r = 0
	E = m.G0
	c = E - 224
	m.G0 = c
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	R = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(c))) = R
	S = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(g)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(g)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = U
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(G)+40))
	if j <= r {
		f = 1
		goto a
	}
	s = F
	k = r
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s
	l = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+33)) = uint8(l)
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(k)
	i = 0
	H = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	I = Fn8453(m, l0, H, i)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		f = i
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn8454(m, l0, c, 34)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		f = i
		goto a
	}
	t = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn8459(m, l0, c+48, 168)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto f
	}
	e = t
	n = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 511 < e {
		goto h
	}
	o = c + 48 + n
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o+2))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o+1))))
	v = Q | u<<8&3840
	if uint32(v) <= 3328 {
		goto i
	}
	d = e
j:
	if uint32(d) <= 511 {
		goto k
	}
	q = d
l:
	if uint32(q) < 512 {
		t = q
		goto e
	}
h:
	A = h + 512
	B = l + 1
	if B != j {
		h = A
		l = B
		goto d
	}
	C = 1
	D = k + C
	if D != j {
		s = A
		k = D
		goto c
	}
	f = C
a:
	m.G0 = c + 224
	m.StepsLeft = a
	return f
f:
	f = 0
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	*(*uint16)(unsafe.Add(b, uint32(e+h))) = uint16(v)
	d = e + 2
	goto j
k:
	w = 4
	x = P<<(uint(w)%32) | int32(uint32(u)>>(uint(w)%32))
	if uint32(x) <= 3328 {
		goto m
	}
	p = d
n:
	y = 3
	z = n + y
	if uint32(z-y) < 165 {
		e = p
		n = z
		goto g
	}
	q = p
	goto l
m:
	*(*uint16)(unsafe.Add(b, uint32(d+h))) = uint16(x)
	p = d + 2
	goto n
}
func Fn10181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, F, c, g, G, n, H, o, I, J, K, p, i, q, L, r int32
	var s, j, N, O, t, k, u, P, v, w, l, Q, R, S, f, h int32
	var T, x, U, y, V, z, W, A, X, B, Y, C, Z, D, aa, E int32
	var ab, ac, ad, ae, af, e int32
	d = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	if base.B2i32(l1&3 == d)|base.B2i32(l0 == d) != 0 {
		e = d
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	G = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if G != 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(b, uint32(o)+12))
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	K = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if base.B2i32(l2 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if p == 0 {
		goto c
	}
	i = l2
	q = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn23706(m, 8797163, q)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto g
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto f
	}
c:
	j = 0
h:
	if j != 0 {
		goto i
	}
j:
	if l1&1 == 0 {
		f = d
		goto d
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if t == 0 {
		goto e
	}
	k = l2
	u = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn23706(m, 8417031, u)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto l
	}
	v = k + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		k = v
		u = w
		goto k
	}
e:
	l = 0
m:
	if l == 0 {
		f = d
		goto d
	}
	m.StepsLeft = a - 1
	Q = Fn6753(m, l, c+8, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	f = S
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h|f == 0 {
		goto n
	}
	z = 0
	if base.B2i32(h == z)|base.B2i32(h == J+K) == z {
		goto o
	}
	C = 0
	if base.B2i32(f == C)|base.B2i32(f == H+I) == C {
		goto p
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	ae = Fn10171(m, l0, ac, h, ad, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
g:
	j = i
	goto h
i:
	m.StepsLeft = a - 1
	N = Fn6753(m, j, c+12, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		e = d
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	l = k
	goto m
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, x, 8800180)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 128, y, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = x
	goto b
o:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, A, 8800180)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, B, B)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = A
	goto b
p:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, D, 8800180)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = D
	goto b
}
func Fn10675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, s, e, t, u, i, v, w, x, j, y, k, l, z, A int32
	var f, c, B, n, C, g, D, E, F, G, o, H, p, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, d, h int32
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	m.StepsLeft = a - 1
	s = Fn6508(m, r)
	b = m.M
	a = m.StepsLeft
	e = base.I32_div_s(s+7, int32(8))
	if e == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if uint32(l3) < uint32(e) {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l == 4 {
		goto g
	}
	m.StepsLeft = a - 1
	U = Fn7866(m, l5, l4, l1, k, l)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
h:
	if d < 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
i:
	h = 1
b:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433200)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 158, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	goto i
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433200)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 106, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	z = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	A = Fn6508(m, z)
	b = m.M
	a = m.StepsLeft
	f = base.I32_div_s(A+7, int32(8))
	m.StepsLeft = a - 1
	c = Fn11754(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		h = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n != 0 {
		p = n
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn8464(m, C, 8954146, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
	if g != 0 {
		p = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433200)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	N = Fn8658(m, I, c, f, l4, l5, J, K, p, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	R = Fn7866(m, f, c, l1, Q, 3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = R
	goto h
j:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, c, o, Q, R, p, e, q, S, r, s, f, t, T, U, u int32
	var V, W, v, g, w, X, x, y, h, z, Y, Z, A, aa, ab, B int32
	var i, C, ac, D, E, j, ad, ae, F, k, G, af, H, I, l, J int32
	var ag, ah, ai, K, aj, L, ak, al, am, n, an, N, ao, O, ap, aq int32
	var ar, as, at, au, d int32
	_ = ar
	P = m.G0
	c = P - 16
	m.G0 = c
	o = 1
	if l1 == 0 {
		d = o
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		d = o
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if R == 1 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	e = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	S = Fn23706(m, 8505588, q)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto j
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto i
	}
e:
	f = 0
k:
	if f != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	g = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	X = Fn23706(m, 8681474, w)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto o
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto n
	}
f:
	h = 0
p:
	if h == 0 {
		goto d
	}
	z = 0
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11758(m, Y, 9059171, z)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = A
	m.StepsLeft = a - 1
	aa = Fn6735(m, h, l0+20, A)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = z
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto g
	}
	i = l1
	C = B
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn23706(m, 8458386, C)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto r
	}
	D = i + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		i = D
		C = E
		goto q
	}
g:
	j = 0
s:
	if j != 0 {
		goto t
	}
u:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto h
	}
	k = l1
	G = F
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	af = Fn23706(m, 8458731, G)
	b = m.M
	a = m.StepsLeft
	if af == 0 {
		goto w
	}
	H = k + 20
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		k = H
		G = I
		goto v
	}
h:
	l = 0
x:
	if l != 0 {
		goto y
	}
z:
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
j:
	f = e
	goto k
l:
	t = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11758(m, T, 9059171, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = u
	m.StepsLeft = a - 1
	V = Fn6735(m, f, l0+24, u)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = t
		goto b
	}
	goto m
a:
	m.StepsLeft = a
	return 0
o:
	h = g
	goto p
c:
	d = 0
	goto b
r:
	j = i
	goto s
t:
	m.StepsLeft = a - 1
	ad = Fn6717(m, j, l0+40)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	goto u
w:
	l = k
	goto x
y:
	J = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = J
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ag != 1 {
		goto A
	}
	L = c + 12
	m.StepsLeft = a - 1
	ak = Fn6753(m, l, L, c+8)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	n = Fn6869(m, L, am)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)))
	if N == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(b, uint32(N)+4))
	O = ao
C:
	m.StepsLeft = a - 1
	ap = Fn8473(m, n, O, 0, c+4)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = ap
	m.StepsLeft = a - 1
	ar = Fn6360(m, l0+20, 9, 8410169, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6871(m, n)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if au == 0 {
		d = 0
		goto b
	}
	goto z
A:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8490547)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 222, K, K)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
B:
	O = 0
	goto C
}
func Fn11555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, c, d, aj, ak, B, i, r, al, am, an, s, C, ao, D, ap int32
	var aq, E, ar, as, at, l, F, G, H, n, I, J, au, av, t, K int32
	var f, L, aw, N, O, g, P, Q, u, v, w, ax, R, ay, az, x int32
	var aA, S, j, y, aB, aC, aD, k, aE, aF, T, U, o, V, h, W int32
	var aG, X, Y, p, Z, aa, ab, q, z, A, aH, ac, aI, aJ, ad, aK int32
	var ae, aL, af, ag, ah, aM, aN, aO, aP, e int32
	_, _, _ = av, ay, aI
	ai = m.G0
	c = ai - 512
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn6814(m, l4, l3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	if l0 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	aO = Fn11515(m, l1+12, l2, l3)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
b:
	m.G0 = c + 512
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
l:
	if l5 == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l5)))
	B = ak
o:
	if B <= 0 {
		goto c
	}
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	if base.B2i32(l5 == r)|base.B2i32(i < r) != 0 {
		s = r
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(l5)))
	if al <= i {
		s = 0
		goto d
	}
	am = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am+i<<2)))
	s = an
d:
	if s != l3 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8619796)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 14, 126, E, E)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = -1
	goto b
c:
	m.StepsLeft = a - 1
	as = Fn6273(m, l5, l3)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	x = 0
t:
	if d == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(b, uint32(d)))
	S = aA
v:
	if S <= 0 {
		goto e
	}
	j = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 0
	if base.B2i32(d == y)|base.B2i32(j < y) != 0 {
		k = y
		goto f
	}
	aB = *(*int32)(unsafe.Add(b, uint32(d)))
	if aB <= j {
		k = 0
		goto f
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(b, uint32(aC+j<<2)))
	k = aD
f:
	aE = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	aF = Fn23713(m, aE)
	b = m.M
	a = m.StepsLeft
	if 512 <= uint32(aF+x) {
		goto x
	}
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(c+x))) = uint8(U)
	o = *(*int32)(unsafe.Add(b, uint32(k)+4))
	V = 512
	h = U
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = c + h
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aG == 0 {
		goto z
	}
	X = h + 1
	if V != X {
		h = X
		goto y
	}
	ac = o
A:
	m.StepsLeft = a - 1
	aI = Fn23713(m, ac)
	b = m.M
	a = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	ad = Fn11555(m, l0, l1, c, aJ, l4, l5)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= ad {
		goto B
	}
	if l5 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ag == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = ag - 1
g:
	e = ad
	goto b
n:
	B = -1
	goto o
q:
	C = i + 1
	if l5 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l5)))
	D = ao
D:
	if C < D {
		i = C
		goto p
	}
	goto c
C:
	D = -1
	goto D
r:
	e = -1
	goto b
s:
	l = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = c + l
	G = l2 + l
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if H == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(H)
	n = l + 1
	if 511 != n {
		l = n
		goto E
	}
	I = c + n
	J = l2 + n
G:
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(au)
	m.StepsLeft = a - 1
	av = Fn23713(m, J)
	b = m.M
	a = m.StepsLeft
	t = 8966392
	K = 512
	f = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = c + f
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aw == 0 {
		goto I
	}
	N = f + 1
	if K != N {
		f = N
		goto H
	}
	R = t
J:
	m.StepsLeft = a - 1
	ay = Fn23713(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	x = az
	goto t
F:
	I = F
	J = G
	goto G
I:
	if f == 511 {
		goto K
	}
	O = c + f
	g = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = g + O
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[38]))))
	if Q == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(Q)
	u = g + 1
	if f^-1+K != u {
		g = u
		goto L
	}
	v = g + 8966393
	w = u + O
h:
	ax = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ax)
	R = v
	goto J
K:
	v = t
	w = L
	goto h
M:
	v = t + g
	w = P
	goto h
e:
	if l5 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ah == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = ah - 1
i:
	e = 1
	goto b
u:
	S = -1
	goto v
x:
	if l5 == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(b, uint32(l5)))
	if T == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = T - 1
j:
	e = -1
	goto b
z:
	if h == 511 {
		goto N
	}
	Y = c + h
	p = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = p + Y
	aa = o + p
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ab == 0 {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(Z))) = uint8(ab)
	q = p + 1
	if h^-1+V != q {
		p = q
		goto O
	}
	z = o + q
	A = q + Y
k:
	aH = 0
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(aH)
	ac = z
	goto A
N:
	z = o
	A = W
	goto k
P:
	z = aa
	A = Z
	goto k
B:
	ae = j + 1
	if d == 0 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(b, uint32(d)))
	af = aL
R:
	if af <= ae {
		goto e
	}
	j = ae
	goto w
Q:
	af = -1
	goto R
m:
	m.StepsLeft = a - 1
	aM = Fn11515(m, l0+36, l2, l3)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
}
func Fn11685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, c, d, g, n, o, p, q, r, s, t, u, v, h int32
	var i, j, w, x, y, z, A, B, C, D int32
	var e, k int64
	if l1|l2 != 0 {
		goto a
	}
b:
	return 1
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	if l2 != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto b
c:
	l = m.G0
	f = 16
	c = l - f
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	d = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = 0
	if base.B2i32(f < d)|base.B2i32(d == g) == g {
		goto f
	}
g:
	if l1 != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	return 1
f:
	base.MemoryCopy(m, c-d+16, l2, d)
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	goto e
}
func Fn11759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, o, p, q, g, r, h, s, t, i, j, u, v, w, k int32
	var e, x, l, y, c, z, A, n, B int32
	if l0 == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	if uint32(l2) < uint32(l1) {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, _consts[39]))
	if i != 7380 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	if v == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	k = Fn23725(m, l2)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		e = k
		goto d
	}
c:
	if l3|l4 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786688, n, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c
e:
	f = *(*int32)(unsafe.Add(b, _consts[39]))
	if f != 7380 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	if p == 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	g = Fn23725(m, l2)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		c = g
		goto b
	}
	goto c
l:
	m.StepsLeft = a - 1
	d = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if d == 0 {
		goto c
	}
	c = d
	goto b
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return 0
n:
	q = 1
	*(*uint8)(unsafe.Add(b, _consts[40])) = uint8(q)
	goto o
f:
	if l1 != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(b, _consts[41]))
	if h != 7382 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn23726(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn6420(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6420(m, l0+l2, l1-l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
d:
	if l1 != 0 {
		goto s
	}
t:
	if l1 != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(b, _consts[41]))
	if l != 7382 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn23726(m, l0)
	b = m.M
	a = m.StepsLeft
x:
	c = e
	goto b
h:
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	e = j
	goto d
i:
	w = 1
	*(*uint8)(unsafe.Add(b, _consts[40])) = uint8(w)
	goto j
s:
	base.MemoryCopy(m, e, l0, l1)
	goto t
u:
	m.StepsLeft = a - 1
	Fn6420(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = a
	return 0
}
func Fn12144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, aD, y, L, aE, c, E, aF, aG, aH, aI, aJ, aK, aL, N int32
	var aM, aN, aO, aP, F, k, aQ, z, O, aR, l, G, aS, P, aT, aU int32
	var Q, R, aV, aW, aX, aY, aZ, a0, a1, S, a2, a3, a4, a5, T, a6 int32
	var a7, U, a8, d, V, a9, ba, W, X, v, n, bb, A, Y, bc, o int32
	var H, bd, Z, be, bf, aa, ab, bg, bh, bi, bj, bk, bl, bm, ac, bn int32
	var bo, bp, bq, ad, br, bs, ae, bt, e, w, p, bu, B, af, bv, q int32
	var I, bw, ag, bx, by, ah, ai, bz, bA, bB, bC, bD, bE, bF, aj, bG int32
	var bH, bI, bJ, ak, bK, bL, al, bM, f, bN, bO, bP, r, bQ, C, am int32
	var bR, s, J, bS, an, bT, bU, ao, ap, bV, bW, bX, bY, bZ, b0, b1 int32
	var aq, b2, b3, b4, b5, ar, b6, b7, as, b8, g, t, b9, D, at, ca int32
	var u, K, cb, au, cc, cd, av, aw, ce, cf, cg, ch, ci, cj, ck, ax int32
	var cl, cm, cn, co, ay, cp, cq, az, cr, h, aA, cs, ct, cu, cv, aB int32
	var cw, cx, aC, cy, i int32
	j = 0
	x = l3 + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = l0
	L = aD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[42]))))
	c = y + aE
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch E - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto p
	case 1:
		goto q
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto n
	case 10, 11, 12, 14:
		goto n
	case 21, 26:
		goto r
	case 36, 38, 40, 42, 44:
		goto s
	case 49:
		goto t
	case 51, 52:
		goto n
	default:
	}
	if !(2 <= uint32(E-4)) {
	}
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch F - 127 {
	case 0, 4:
		goto u
	case 1, 2, 3, 5, 7:
		i = j
		goto a
	case 6:
		goto v
	case 8, 9, 13, 14:
		goto w
	case 10, 11, 15, 16:
		goto x
	case 12, 17:
		goto y
	default:
	}
	if uint32(F) <= 27 {
		goto z
	}
A:
	aA = F - 85
	if base.B2i32(9 < uint32(aA))|base.B2i32(int32(1)<<(uint(aA)%32)&515 == 0) != 0 {
		i = j
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(cs != 13)|base.B2i32(0 < l3) != 0 {
		i = j
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if ct&l1 != 0 {
		i = j
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cu|l4 != 0 {
		i = j
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cv&128 != 0 {
		i = j
		goto a
	}
g:
	aB = 120
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	aC = cw + (y + cx<<8)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cy == aB {
		y = aC
		L = aB
		goto o
	}
	i = 1
a:
	m.StepsLeft = b
	return i
z:
	if int32(1)<<(uint(F)%32)&134217734 != 0 {
		goto g
	}
	goto A
v:
	t = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = c
	at = b9
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[42]))))
	m.StepsLeft = b - 1
	u = Fn12152(m, D+ca, 0)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch K - 127 {
	case 0, 4:
		goto C
	case 1, 2, 3, 5, 7:
		h = t
		goto b
	case 6:
		goto D
	case 8, 9, 13, 14:
		goto E
	case 10, 11, 15, 16:
		goto F
	case 12, 17:
		goto G
	default:
	}
	if uint32(K) <= 27 {
		goto H
	}
I:
	ax = K - 85
	if base.B2i32(9 < uint32(ax))|base.B2i32(int32(1)<<(uint(ax)%32)&515 == 0) != 0 {
		h = t
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if base.B2i32(cl != 13)|base.B2i32(0 < x) != 0 {
		h = t
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cm&l1 != 0 {
		h = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cn|l4 != 0 {
		h = t
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if co&128 != 0 {
		h = t
		goto b
	}
h:
	ay = 120
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	az = cp + (D + cq<<8)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cr == ay {
		D = az
		at = ay
		goto B
	}
	h = 1
b:
	if h == 0 {
		i = j
		goto a
	}
	goto g
y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bN+(c+bO<<8)))))
	if bP != 120 {
		i = j
		goto a
	}
	r = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = c
	am = bQ
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[42]))))
	m.StepsLeft = b - 1
	s = Fn12152(m, C+bR, 0)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch J - 127 {
	case 0, 4:
		goto K
	case 1, 2, 3, 5, 7:
		g = r
		goto c
	case 6:
		goto L
	case 8, 9, 13, 14:
		goto M
	case 10, 11, 15, 16:
		goto N
	case 12, 17:
		goto O
	default:
	}
	if uint32(J) <= 27 {
		goto P
	}
Q:
	aq = J - 85
	if base.B2i32(9 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&515 == 0) != 0 {
		g = r
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if base.B2i32(b2 != 13)|base.B2i32(0 < l3) != 0 {
		g = r
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if b3&l1 != 0 {
		g = r
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if b4|l4 != 0 {
		g = r
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if b5&128 != 0 {
		g = r
		goto c
	}
i:
	ar = 120
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	as = b6 + (C + b7<<8)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b8 == ar {
		C = as
		am = ar
		goto J
	}
	g = 1
c:
	if g != 0 {
		goto g
	}
	i = j
	goto a
u:
	w = 1
	p = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = c
	af = bu
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[42]))))
	m.StepsLeft = b - 1
	q = Fn12152(m, B+bv, 0)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch I - 127 {
	case 0, 4:
		goto S
	case 1, 2, 3, 5, 7:
		f = p
		goto d
	case 6:
		goto T
	case 8, 9, 13, 14:
		goto U
	case 10, 11, 15, 16:
		goto V
	case 12, 17:
		goto W
	default:
	}
	if uint32(I) <= 27 {
		goto X
	}
Y:
	aj = I - 85
	if base.B2i32(9 < uint32(aj))|base.B2i32(int32(1)<<(uint(aj)%32)&515 == 0) != 0 {
		f = p
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if base.B2i32(bG != 13)|base.B2i32(0 < l3) != 0 {
		f = p
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bH&l1 != 0 {
		f = p
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bI|w != 0 {
		f = p
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bJ&128 != 0 {
		f = p
		goto d
	}
j:
	ak = 120
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	al = bK + (B + bL<<8)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bM == ak {
		B = al
		af = ak
		goto R
	}
	f = 1
d:
	if f != 0 {
		goto g
	}
	i = j
	goto a
x:
	V = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	W = a9 | ba<<8
	if 32 <= uint32(W) {
		goto Z
	}
	X = V << (uint(W) % 32)
aa:
	v = X | l1
	n = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = c
	Y = bb
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[42]))))
	m.StepsLeft = b - 1
	o = Fn12152(m, A+bc, 0)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch H - 127 {
	case 0, 4:
		goto ac
	case 1, 2, 3, 5, 7:
		e = n
		goto e
	case 6:
		goto ad
	case 8, 9, 13, 14:
		goto ae
	case 10, 11, 15, 16:
		goto af
	case 12, 17:
		goto ag
	default:
	}
	if uint32(H) <= 27 {
		goto ah
	}
ai:
	ac = H - 85
	if base.B2i32(9 < uint32(ac))|base.B2i32(int32(1)<<(uint(ac)%32)&515 == 0) != 0 {
		e = n
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if base.B2i32(bn != 13)|base.B2i32(0 < l3) != 0 {
		e = n
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bo&v != 0 {
		e = n
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bp|l4 != 0 {
		e = n
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bq&128 != 0 {
		e = n
		goto e
	}
k:
	ad = 120
	br = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	ae = br + (A + bs<<8)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bt == ad {
		A = ae
		Y = ad
		goto ab
	}
	e = 1
e:
	if e != 0 {
		goto g
	}
	i = j
	goto a
w:
	k = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = c
	O = aQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[42]))))
	m.StepsLeft = b - 1
	l = Fn12152(m, z+aR, 0)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch G - 127 {
	case 0, 4:
		goto ak
	case 1, 2, 3, 5, 7:
		d = k
		goto f
	case 6:
		goto al
	case 8, 9, 13, 14:
		goto am
	case 10, 11, 15, 16:
		goto an
	case 12, 17:
		goto ao
	default:
	}
	if uint32(G) <= 27 {
		goto ap
	}
aq:
	S = G - 85
	if base.B2i32(9 < uint32(S))|base.B2i32(int32(1)<<(uint(S)%32)&515 == 0) != 0 {
		d = k
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if base.B2i32(a2 != 13)|base.B2i32(0 < l3) != 0 {
		d = k
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if a3&l1 != 0 {
		d = k
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if a4|l4 != 0 {
		d = k
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if a5&128 != 0 {
		d = k
		goto f
	}
l:
	T = 120
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	U = a6 + (z + a7<<8)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a8 == T {
		z = U
		O = T
		goto aj
	}
	d = 1
f:
	if d != 0 {
		goto g
	}
	i = j
	goto a
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))))
	c = c + aP
	goto m
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c = aN + (c + aO)
	goto m
r:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aJ != 149 {
		goto n
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = aK + (c + aL<<8)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aM != 121 {
		goto n
	}
	c = N + 3
	goto m
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c = aH + (c + aI<<8) + 4
	goto m
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c = aF + (c + aG<<8)
	goto m
ap:
	if int32(1)<<(uint(G)%32)&134217734 != 0 {
		goto l
	}
	goto aq
al:
	m.StepsLeft = b - 1
	a1 = Fn12144(m, l, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		d = k
		goto f
	}
	goto l
ao:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+(l+aY<<8)))))
	if aZ != 120 {
		d = k
		goto f
	}
	m.StepsLeft = b - 1
	a0 = Fn12144(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto l
	}
	d = k
	goto f
ak:
	m.StepsLeft = b - 1
	aW = Fn12144(m, l, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto l
	}
	d = k
	goto f
an:
	P = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	Q = aT | aU<<8
	if 32 <= uint32(Q) {
		goto ar
	}
	R = P << (uint(Q) % 32)
as:
	m.StepsLeft = b - 1
	aV = Fn12144(m, l, R|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto l
	}
	d = k
	goto f
am:
	m.StepsLeft = b - 1
	aS = Fn12144(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto l
	}
	d = k
	goto f
ar:
	R = P
	goto as
Z:
	X = V
	goto aa
ah:
	if int32(1)<<(uint(H)%32)&134217734 != 0 {
		goto k
	}
	goto ai
ad:
	m.StepsLeft = b - 1
	bm = Fn12144(m, o, v, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		e = n
		goto e
	}
	goto k
ag:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bi+(o+bj<<8)))))
	if bk != 120 {
		e = n
		goto e
	}
	m.StepsLeft = b - 1
	bl = Fn12144(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto k
	}
	e = n
	goto e
ac:
	m.StepsLeft = b - 1
	bh = Fn12144(m, o, v, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto k
	}
	e = n
	goto e
af:
	Z = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	aa = be | bf<<8
	if 32 <= uint32(aa) {
		goto at
	}
	ab = Z << (uint(aa) % 32)
au:
	m.StepsLeft = b - 1
	bg = Fn12144(m, o, ab|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto k
	}
	e = n
	goto e
ae:
	m.StepsLeft = b - 1
	bd = Fn12144(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto k
	}
	e = n
	goto e
at:
	ab = Z
	goto au
X:
	if int32(1)<<(uint(I)%32)&134217734 != 0 {
		goto j
	}
	goto Y
T:
	m.StepsLeft = b - 1
	bF = Fn12144(m, q, l1, l2, l3+w, w)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		f = p
		goto d
	}
	goto j
W:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB+(q+bC<<8)))))
	if bD != 120 {
		f = p
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn12144(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto j
	}
	f = p
	goto d
S:
	m.StepsLeft = b - 1
	bA = Fn12144(m, q, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto j
	}
	f = p
	goto d
V:
	ag = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ah = bx | by<<8
	if 32 <= uint32(ah) {
		goto av
	}
	ai = ag << (uint(ah) % 32)
aw:
	m.StepsLeft = b - 1
	bz = Fn12144(m, q, ai|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto j
	}
	f = p
	goto d
U:
	m.StepsLeft = b - 1
	bw = Fn12144(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto j
	}
	f = p
	goto d
av:
	ai = ag
	goto aw
P:
	if int32(1)<<(uint(J)%32)&134217734 != 0 {
		goto i
	}
	goto Q
L:
	m.StepsLeft = b - 1
	b1 = Fn12144(m, s, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		g = r
		goto c
	}
	goto i
O:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+(s+bY<<8)))))
	if bZ != 120 {
		g = r
		goto c
	}
	m.StepsLeft = b - 1
	b0 = Fn12144(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto i
	}
	g = r
	goto c
K:
	m.StepsLeft = b - 1
	bW = Fn12144(m, s, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto i
	}
	g = r
	goto c
N:
	an = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	ao = bT | bU<<8
	if 32 <= uint32(ao) {
		goto ax
	}
	ap = an << (uint(ao) % 32)
ay:
	m.StepsLeft = b - 1
	bV = Fn12144(m, s, ap|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto i
	}
	g = r
	goto c
M:
	m.StepsLeft = b - 1
	bS = Fn12144(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto i
	}
	g = r
	goto c
ax:
	ap = an
	goto ay
H:
	if int32(1)<<(uint(K)%32)&134217734 != 0 {
		goto h
	}
	goto I
D:
	m.StepsLeft = b - 1
	ck = Fn12144(m, u, l1, l2, l3+2, l4)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		h = t
		goto b
	}
	goto h
G:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(cg+(u+ch<<8)))))
	if ci != 120 {
		h = t
		goto b
	}
	m.StepsLeft = b - 1
	cj = Fn12144(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cf = Fn12144(m, u, l1, l2, x, 1)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto h
	}
	h = t
	goto b
F:
	au = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	av = cc | cd<<8
	if 32 <= uint32(av) {
		goto az
	}
	aw = au << (uint(av) % 32)
aA:
	m.StepsLeft = b - 1
	ce = Fn12144(m, u, aw|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	cb = Fn12144(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto h
	}
	h = t
	goto b
az:
	aw = au
	goto aA
}
func Fn12680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, f, p, q, r, g, s, t, u, h, v, w int32
	var d, x, y, z, A, B, i, C, D, E, j, F, G, e, H, I int32
	var J, K, L int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto d
	}
	if c != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if k != 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12640(m, l, n, 14)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p | 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if q&16 == 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if s&1 != 0 {
		goto h
	}
	h = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
b:
	m.StepsLeft = b
	return l2
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12640(m, K, l1, 41)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8161
	m.StepsLeft = b
	return l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if A&16 == 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if C&1 != 0 {
		goto n
	}
	j = i
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	m.StepsLeft = b
	return l1 + 1
d:
	m.StepsLeft = b
	return l1 + 1
c:
	if c == 62 {
		goto k
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn12756(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = u
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn12756(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = E
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn13063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, o, p, q, h, j, k, r, s, t, u, v, w, x int32
	var y, g, z, l, A, B, e, f, C, n, D, E, F, G int32
	i = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -12
	m.StepsLeft = b - 1
	p = Fn728(m, o, 8524192, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = h - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	g = Fn13064(m, j, u, w, x, y, d+-17)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if E != 1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if A == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
e:
	base.MemoryCopy(m, n, g, e)
	goto f
}
func Fn13101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, f, l, z, n, A, g, B, C, o, p, D, q, r, s int32
	var t, E, h, u, c, v, F, G, H, w, I, d, i, J, K, L int32
	var N, O, P, Q, R, j, S, T, e, U, V, x, W int32
	_ = P
	k = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != l {
		goto e
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, g, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto c
	}
	q = g
	r = 9
	s = o
	t = 4
g:
	m.StepsLeft = b - 1
	Fn691(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = u - 16
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if l2 != 0 {
		goto i
	}
	T = m.G0
	e = T - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	U = Fn13028(m, w, c, h, 8359, e+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
k:
	m.G0 = e + 16
	goto b
e:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	h = C
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	I = m.G0
	d = I - 16
	m.G0 = d
	m.StepsLeft = b - 1
	i = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	K = Fn13028(m, w, c, h, 8360, d+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	P = Fn737(m, l1, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(R-16)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 11101648
m:
	m.G0 = d + 16
	goto b
l:
	m.StepsLeft = b - 1
	Fn4616(m, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn13496(m, x, l1, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn13138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, H, f, g, I, w, d, x, h, y, z, k, A, B, J, C int32
	var l, n, K, o, D, i, j, p, q, r, E, L, F, s, t, u int32
	var G, N, v, O, c int32
	e = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	if l0 == e {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w != 0 {
		goto h
	}
	d = 9059171
i:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if x != 0 {
		goto j
	}
	h = 9059171
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if y == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if A != 0 {
		B = A
		goto b
	}
	c = e
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
g:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	m.StepsLeft = a - 1
	Fn13134(m, g, g, 115, g, 9023095, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = e
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	d = w
	goto i
c:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = K
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o <= l {
		c = n
		goto a
	}
	D = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = D - 1
	j = *(*int32)(unsafe.Add(b, uint32(C+i<<2)))
	if j == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if h == p {
		goto e
	}
	if p == 0 {
		goto d
	}
	q = p
	r = h
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if E != L {
		goto p
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto o
	}
e:
	s = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if s == d {
		goto q
	}
	if s == 0 {
		goto f
	}
	t = s
	u = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if G != N {
		goto s
	}
	v = 1
	if G != 0 {
		t = t + v
		u = u + v
		goto r
	}
	c = v
	goto a
b:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = B
	l = J
	n = 0
	goto c
t:
	if z != 0 {
		B = k
		goto b
	}
	C = k
	l = e
	n = 1
	goto c
j:
	h = x
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 0 {
		goto t
	}
	c = base.B2i32(z == 0)
	goto a
u:
	c = n
	goto a
p:
	if l < i {
		D = i
		goto n
	}
	goto u
f:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	c = base.B2i32(O == 0)
	goto a
d:
	if y != 0 {
		o = i
		goto m
	}
	if j == 0 {
		goto f
	}
	goto e
q:
	c = 1
	goto a
s:
	c = 0
	goto a
}
func Fn13152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, t, d, u, f, v, k, g, w, l, x, y, z, A, c int32
	var B, n, o, p, C, D, E, F, G, H, q, r, I, J, K, L int32
	var N, i, O, s int32
	var e int64
	_ = I
	h = 0
	if l0 == h {
		d = h
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		d = h
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	d = t
d:
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 8 < uint32(f) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 1 {
		goto i
	}
	k = l1
j:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if int32(1)<<(uint(f)%32)&408 == 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn5508(m, d, g+16, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = O + 1
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
i:
	k = 46099648
	goto j
k:
	if f == 1 {
		goto c
	}
	if f != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13241(m, l0, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if x != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13556(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	q = 0
n:
	r = q
o:
	m.StepsLeft = b - 1
	I = Fn5480(m, d, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn13556(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10763560
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	o = g + 16
	if o == n {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn5073(m, o, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5443(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	goto o
f:
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	q = c
	goto n
}
func Fn13194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, R, d, v, S, w, T, x, e, c, U, V, f, W, y, z int32
	var k, l, A, B, X, Y, C, g, D, h, E, Z, n, F, aa, o int32
	var p, q, r, s, ab, t, G, H, ac, ad, ae, I, J, af, ag, ah int32
	var K, L, ai, N, O, aj, P, i, ak, Q, al, u, am, an int32
	j = 0
	R = m.G0
	d = R - 32
	m.G0 = d
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != v {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[44]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto h
	}
	n = c
i:
	F = 1
	if n == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = F
	p = 3
	q = e
	r = aa + 16
	s = 0
e:
	m.StepsLeft = b - 1
	Fn691(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = t - 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if J == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = 1
	O = base.I32_rotl(ai-N, int32(31))
	if (base.B2i32(6 < uint32(O))|int32(base.Ui32(int32(14))>>(uint(O)%32)))&N != 0 {
		goto m
	}
	P = t - 12
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = ak + 1
	if Q == 0 {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	u = al
f:
	m.StepsLeft = b - 1
	Fn13127(m, u, K, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13496(m, K, l1, G)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	w = 1
	m.StepsLeft = b - 1
	Fn690(m, w, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		x = 0
		o = x
		p = v
		q = j
		r = j
		s = x
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	if c == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if f == c {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if W&1 != 0 {
		goto o
	}
	C = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(g == c)
	if g == c {
		h = D
		goto d
	}
	if g != 0 {
		C = g
		goto p
	}
	h = D
d:
	E = h
q:
	if E != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	n = Z
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto r
	}
	z = y + 1
	k = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = z - 1
	A = 0
	B = base.B2i32(l != A)
	if l == A {
		h = B
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+k)))
	if Y != c {
		z = l
		k = k + 4
		goto s
	}
	h = B
	goto d
r:
	E = 0
	goto q
j:
	o = F
	p = 9
	q = e
	r = j
	s = 18
	goto e
k:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, d+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn12458(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	u = 0
	goto f
}
func Fn13364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, g, v, e, w, x, y, d, h, n, z, A, o int32
	var B, C, D, i, E, F, p, G, j, H, I, f, k, J, K, L int32
	var q, r, N, O, P, Q, R, S, T, U, l int32
	var V int64
	c = l0 - 40
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
c:
	g = 46102712
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[46])) = v
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = x
	h = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	n = d + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if A == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	if o == B {
		goto j
	}
	i = o
k:
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = F + 16
e:
	d = d + (w<<1&8 ^ 24)
	h = h - 1
	goto i
b:
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	T = Fn4438(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = I
	k = H * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if J != 0 {
		goto o
	}
p:
	q = 24
	f = f + q
	k = k - q
	goto n
j:
	m.StepsLeft = b - 1
	Fn4694(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[46]))
		i = D
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn13356(m, p, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	r = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (N - r) >> 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if Q != 0 {
		goto g
	}
	l = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn13356(m, K, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
g:
	m.StepsLeft = b - 1
	R = Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
	goto b
}
func Fn13503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, q, f, r, s, g, t, u, c, v, w, x int32
	var y, e, h, z, A, B, C, D, E, F, G, H, I, J, K, j int32
	var L, N, k, O, P, i int32
	var Q, R, S int64
	_ = J
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if o != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	r = Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4584(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		i = g
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(u)
	m.StepsLeft = b - 1
	c = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(w)
	Q = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = y
	h = x * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	k = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(P)
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	p = Fn4439(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = p
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0-16, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4698(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
e:
	m.StepsLeft = b - 1
	J = Fn4588(m, g, A, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	j = 24
	e = e + j
	h = h - j
	goto g
}
func Fn13565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, j, c, s, k, d, e, t, l, u, v, n, w, x, y int32
	var f, o, z, p, A, B, C, D, q, h int32
	var g int64
	i = 0
	r = m.G0
	j = 256
	c = r - j
	m.G0 = c
	base.MemoryFill(m, c, i, j)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s == i {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn13566(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1&128 == 0 {
		goto e
	}
f:
	if l1&64 != 0 {
		goto g
	}
h:
	if l1&16 != 0 {
		goto i
	}
j:
	if l1&32 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	x = Fn13567(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = -1
		goto b
	}
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p = Fn1675(m, o+16, z, f, f, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	if p != 0 {
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1&256 != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	q = 6
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	h = f
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return h
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(u)
	goto d
a:
	m.StepsLeft = b
	return 0
o:
	base.MemoryCopy(m, l, k+16, d)
	goto p
e:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(n)
	goto f
g:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(w)
	goto h
i:
	g = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	goto j
k:
	base.MemoryFill(m, c+127, int32(1), int32(129))
	goto l
m:
	q = 1
	goto n
}
func Fn13665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, c, q, g, x, h, y, d, z, e, A, B, f int32
	var C, r, s, D, k, t, u, E, F, v, w, G, H, I, J, i int32
	var j int64
	l = 0
	if l0 == l {
		goto f
	}
	n = 6
	if l1 == 0 {
		i = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if o == 0 {
		goto g
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if g <= p {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if g == 0 {
		d = h
		goto c
	}
	base.MemoryFill(m, h, int32(0), g)
	d = h
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, 12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	t = 64
	if d == 0 {
		i = t
		goto b
	}
	v = t
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if w != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = v
b:
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b
	return 35
g:
	m.StepsLeft = b
	return 34
h:
	if g == 0 {
		d = l
		goto c
	}
	i = n
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b
	return 64
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = u
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, 36)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	r = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if r != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b
	return 0
m:
	u = 64
	goto e
n:
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		u = s
		goto e
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var s, t, i, Q, n, R, S, u, o, v, w, x, g, c, y, d int32
	var j, z, T, U, A, p, B, k, C, e, D, l, f, V, E, F int32
	var G, H, q, I, J, r, h, K, L int32
	var N, O, P int64
	_ = V
	s = l0 + l2*1348
	t = s + 52
	i = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if i != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
		n = i + Q*44
	} else {
		n = 0
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = base.I32_div_u_s(R, int32(40))
	if uint32(i) < uint32(n) {
		u = 32
		o = l1 + l2*452
		N = int64(*(*int32)(unsafe.Add(a, uint32(o)+48)))
		O = N * base.I64_extend_i32_u(S)
		v = base.I32_wrap_i64(int64(uint64(O+O>>63+32768) >> 16))
		if u <= v {
			w = u
		} else {
			w = v
		}
		x = *(*int32)(unsafe.Add(a, uint32(o+48)+216))
		g = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if x == 0 {
			} else {
				c = w
				y = x
				d = o + 268
				j = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					z = *(*int32)(unsafe.Add(a, uint32(d+24)))
					if z&1 == 0 {
						r = c
						h = j
					} else {
						T = *(*int32)(unsafe.Add(a, uint32(t)+24))
						U = int32(*(*int8)(unsafe.Add(a, uint32(g)+13)))
						if base.B2i32(z&2 == 0)^base.B2i32(T == U) != 0 {
							r = c
							h = j
						} else {
							A = d + 12
							p = int32(*(*int16)(unsafe.Add(a, uint32(g))))
							B = *(*int32)(unsafe.Add(a, uint32(d)))
							k = p - B
							C = 31
							e = k >> (uint(C) % 32)
							D = *(*int32)(unsafe.Add(a, uint32(A)))
							l = p - D
							f = l >> (uint(C) % 32)
							V = base.B2i32(uint32(l^f-f) < uint32(k^e-e))
							if uint32(l^f-f) < uint32(k^e-e) {
								E = A
							} else {
								E = d
							}
							if uint32(l^f-f) < uint32(k^e-e) {
								F = D
							} else {
								F = B
							}
							G = p - F
							H = G >> 31
							P = base.I64_extend_i32_u(G^H-H) * N
							q = base.I32_wrap_i64(int64(uint64(P+P>>63+32768) >> 16))
							if q < c {
								I = E
							} else {
								I = j
							}
							if c < q {
								J = c
							} else {
								J = q
							}
							r = J
							h = I
						}
					}
					K = y - 1
					if K != 0 {
						c = r
						y = K
						d = d + 28
						j = h
						continue
					}
					break
					break
				}
				if h == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
				}
			}
			L = g + 44
			if uint32(L) < uint32(n) {
				g = L
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn13987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, e, c, n, A, d, B, o, C, g, p, D, E, F, q int32
	var G, H, I, i, r, j, k, h, s, t, u, J, K, v, w, L int32
	var N, x, y, O, l int32
	f = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if c == f {
		l = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+3128))
	if n == 0 {
		goto e
	}
	x = f
	y = n
f:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(O)
	l = x
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	d = Fn13669(m, A, 2, e+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		l = o
		goto b
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
	g = *(*int32)(unsafe.Add(a, uint32(c)+1496))
	if g == 65535 {
		goto a
	}
	if 391 <= uint32(g) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+3080))
	if q == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	i = H
h:
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn23721(m, i, 8687710)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	j = r + 7
	m.StepsLeft = b - 1
	k = Fn23721(m, j, 8654607)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(k == j) != 0 {
		goto a
	}
	h = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((s-48)&255) <= 9 {
		goto j
	}
	v = s - 10
	if base.B2i32(22 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&4194313 == 0) != 0 {
		goto d
	}
k:
	w = h + 1
	if w != k {
		h = w
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+3128)) = d
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = N
	y = d
	goto f
c:
	m.StepsLeft = b
	return 0
g:
	p = g - 391
	D = *(*int32)(unsafe.Add(a, uint32(c)+1356))
	if uint32(D) <= uint32(p) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	F = *(*int32)(unsafe.Add(a, uint32(E+p<<2)))
	i = F
	goto h
l:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	goto a
d:
	goto l
j:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 6551 < uint32(t) {
		goto d
	}
	u = t * 10
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	K = u + J - 48
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	goto k
}
func Fn14018(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, d, i, j, p, e, k, q, r, l, s, t, f, n int32
	var u, o, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if g != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn13624(m, c, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn13624(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	Fn13624(m, c, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn13624(m, c, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn13624(m, c, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	m.StepsLeft = b - 1
	Fn13624(m, c, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn13624(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn13624(m, c, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn13624(m, c, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	m.StepsLeft = b - 1
	Fn13624(m, c, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	m.StepsLeft = b - 1
	Fn13624(m, c, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if h != 0 {
		goto f
	}
	o = g
g:
	m.StepsLeft = b - 1
	Fn13624(m, c, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 0
	goto e
f:
	d = 4
	i = h
	j = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	e = p + d
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto i
	}
	f = i
j:
	n = j + 1
	if uint32(n) < uint32(f) {
		d = d + 8
		i = f
		j = n
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	o = u
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn13624(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	m.StepsLeft = b - 1
	Fn13624(m, c, l)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+300))
		f = t
		goto j
	}
a:
	m.StepsLeft = b
	return
}
func Fn14055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, N, d, O, r, i, s, k, t, e, P, u, j, Q, v, w int32
	var l, n, o, x, y, z, A, B, C, D, E, F, G, f, g, H int32
	var c, p, I, J, K, L, R, h int32
	q = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	O = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if O != 0 {
		h = q
		goto a
	}
	r = 8
	i = l0 + 1
	if uint32(l1) < uint32(i) {
		h = r
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = s & 15
	t = int32(uint32(s) >> 4)
	e = k + t
	if uint32(l1) < uint32(i+e<<1) {
		h = r
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 0
	m.StepsLeft = b - 1
	j = Fn13680(m, P, 4, u, e, u, d+12)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		h = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = j + k<<2
	w = 0
	if e == w {
		h = w
		goto a
	}
	l = e & 3
	if l != 0 {
		goto d
	}
	D = e
	E = j
	F = i
e:
	if 3 <= uint32(e-1) {
		goto f
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = R
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b
	return 0
d:
	n = j
	o = i
	x = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_extend16_s(y<<(uint(z)%32) | int32(uint32(y)>>(uint(z)%32)))
	A = o + 2
	B = n + 4
	C = x - 1
	if C != 0 {
		n = B
		o = A
		x = C
		goto g
	}
	D = k + t - l
	E = B
	F = A
	goto e
f:
	G = D
	f = E
	g = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend16_s(H<<(uint(c)%32) | int32(uint32(H)>>(uint(c)%32)))
	p = 4
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(f+p))) = base.I32_extend16_s(I<<(uint(c)%32) | int32(uint32(I)>>(uint(c)%32)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g+p))))
	*(*int32)(unsafe.Add(a, uint32(f+c))) = base.I32_extend16_s(J<<(uint(c)%32) | int32(uint32(J)>>(uint(c)%32)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = base.I32_extend16_s(K<<(uint(c)%32) | int32(uint32(K)>>(uint(c)%32)))
	L = G - p
	if L != 0 {
		G = L
		f = f + 16
		g = g + c
		goto h
	}
	goto b
	goto b
}
func Fn14137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, q, G, c, H, r, e, k, f, I, g, J, s, t, l int32
	var u, n, v, w, h, x, K, y, L, i, z, A, o, B, N, C int32
	var O, p, D, P, Q, E, j int32
	F = m.G0
	d = F - 16
	m.G0 = d
	q = 6
	if l1 < 0 {
		j = q
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G <= l1 {
		j = q
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = H + l3
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(e) {
		goto c
	}
	k = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = (k + int32(uint32(k)>>2) + 1024) & -1024
	if uint32(f) < uint32(r) {
		k = f
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	g = Fn13627(m, I, 1, e, f, c, d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		j = s
		goto a
	}
	t = -1
	l = l2 - c
	if l < 0 {
		goto f
	}
	u = l
g:
	if uint32(e) <= uint32(l) {
		goto h
	}
	n = u
i:
	if base.B2i32(c == 0)|base.B2i32(g == c) != 0 {
		i = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= 0 {
		i = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		goto k
	}
l:
	y = h + 4
	if uint32(y) < uint32(w+v<<2) {
		h = y
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if n < 0 {
		goto m
	}
	z = i + n
n:
	A = z
	o = i
o:
	B = l1 << 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(B+N))) = l3
	C = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto p
	}
	D = C
q:
	*(*int32)(unsafe.Add(a, uint32(O+B))) = D
	if l3 != 0 {
		goto r
	}
	E = p
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + l3
	j = C
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
c:
	A = l2
	o = c
	goto o
e:
	m.StepsLeft = b
	return 0
f:
	u = t
	goto g
h:
	n = t
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + (x - c)
	goto l
m:
	z = l2
	goto n
p:
	D = o + p
	goto q
r:
	if l3 != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = Q
	goto s
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, P+p, A, l3)
	goto u
}
func Fn14476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, q, r, s, t, u, c, v, l, w, h, n, g, e, x int32
	var y, z, A, B, i, j, C, D, E, F, G, k, f, H int32
	var o int64
	d = 0
	m.StepsLeft = a - 1
	p = Fn14467(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn14467(m, 4, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn14467(m, 4, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5042(m, 7300)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(7300))
	m.StepsLeft = a - 1
	l = Fn5042(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[52]))) = l
	if l == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[53]))) = o
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[54]))) = h
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[55]))) = o
	if h < l1 {
		goto d
	}
	n = h
e:
	g = d
	e = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != n {
		goto g
	}
	k = 1
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[56]))) = k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[57]))) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[59]))) = 412316860512
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[60]))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[61]))) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[62]))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[63]))) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[64]))) = l1 - k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[65]))) = l0 - k
	f = c
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	n = l1
	goto e
g:
	m.StepsLeft = a - 1
	x = Fn5043(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(b, uint32(z+e))) = x
	A = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[52])))
	B = *(*int32)(unsafe.Add(b, uint32(A+e)))
	if B != 0 {
		goto h
	}
	i = e - 4
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < j {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[52])))
	m.StepsLeft = a - 1
	Fn4982(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	g = g + 1
	e = e + 4
	goto f
j:
	C = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[52])))
	D = *(*int32)(unsafe.Add(b, uint32(C+i)))
	m.StepsLeft = a - 1
	Fn4982(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = i - 4
	j = j - 1
	goto i
}
func Fn14663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, v, c, k, w, x, l, n, y, z, A, e, B, i, C, D int32
	var g, E, d, F, o, p, G, q, H, I, h, J, K, r, s, t int32
	var L, N, O, P, u, Q, R, S, f int32
	_, _, _ = w, y, Q
	j = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch k {
	case 0:
		goto c
	case 1:
		goto f
	default:
	}
	l = 1
	n = k - l
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = n
	if n != l {
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn14627(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14582(m, l0, 8706615)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
c:
	e = l2 + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(B) < uint32(e) {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if i != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	g = Fn14569(m, l0, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = g
	d = g
k:
	m.StepsLeft = a - 1
	Fn14620(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if G&32 != 0 {
		goto l
	}
	q = base.B2i32(o&2048 == 0)
m:
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	I = Fn2139(m, H, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = I
e:
	h = 0
	m.StepsLeft = a - 1
	J = Fn14627(m, l0, h, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = h
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(r)
	m.StepsLeft = a - 1
	s = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	t = d + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	m.StepsLeft = a - 1
	L = Fn23713(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = L
	m.StepsLeft = a - 1
	N = Fn14591(m, l0, l1, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn14582(m, l0, 8395478)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = h
	goto b
f:
	m.StepsLeft = a - 1
	w = Fn14627(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn14627(m, l0, l2, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14582(m, l0, 8395478)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = u
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(e) <= uint32(C) {
		d = i
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn14566(m, l0, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	base.MemoryFill(m, g, int32(0), e)
	goto j
l:
	q = base.B2i32(o&p != p)
	goto m
n:
	f = 3
	goto b
}
func Fn14910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, e, w, x, O, f, d, P, Q, i, R, y, z, r, s int32
	var A, B, S, T, C, j, D, k, E, U, t, F, G, V, W, u int32
	var X, H, Y, Z, aa, ab, ac, l, n, o, p, q, ad, ae, I, J int32
	var af, K, c, g, ag, L, v, ah int32
	h = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto i
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[66]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto j
	}
	t = d
k:
	F = 1
	if t != 0 {
		goto l
	}
	l = 9
	n = 0
	o = F
	p = f
	q = 18
b:
	m.StepsLeft = b - 1
	Fn691(m, l, o, n, q, p)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto m
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == -1 {
		goto n
	}
	if g < -1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if ag != 0 {
		goto o
	}
	if 255 < uint32(g) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if L != -1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = g
	*(*int32)(unsafe.Add(a, uint32(c+g<<2)+uint32(_consts[67]))) = 127
a:
	v = c
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(af-40)))
	if I != 0 {
		v = K
		goto c
	}
	c = K
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	I = 0
	J = ae
	goto h
i:
	x = 1
	m.StepsLeft = b - 1
	Fn690(m, x, 2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		l = x
		n = h
		o = h
		p = h
		q = 0
		goto b
	}
f:
	m.StepsLeft = b
	return
l:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l = 3
	n = ac + 16
	o = F
	p = f
	q = 0
	goto b
d:
	G = 1
	if w == G {
		goto s
	}
	u = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch X - 1 {
	case 0:
		I = G
		J = 0
		goto h
	default:
	case 3:
		goto r
	}
	H = 2
	m.StepsLeft = b - 1
	Y = Fn715(m, u, e+12, H)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if Y == 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-40)))
	c = ab
	goto g
j:
	if d == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if i == d {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto u
	}
	C = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == d)
	if j == d {
		k = D
		goto e
	}
	if j != 0 {
		C = j
		goto v
	}
	k = D
e:
	E = k
w:
	if E != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	t = U
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto x
	}
	z = y + 1
	r = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = z - 1
	A = 0
	B = base.B2i32(s != A)
	if s == A {
		k = B
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+r)))
	if T != d {
		z = s
		r = r + 4
		goto y
	}
	k = B
	goto e
x:
	E = 0
	goto w
s:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(V-40)))
	v = W
	goto c
t:
	l = 9
	n = 0
	o = H
	p = u
	q = 1
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = g
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c+L<<2)+uint32(_consts[67]))) = 0
	goto q
}
func Fn14937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, d, ag, ah, ai, aj, ak, c, al, B, f, am, g, an, h int32
	var ao, ap, u, k, aq, ar, as, at, C, D, i, E, l, F, n, o int32
	var G, au, j, H, I, J, p, v, av, w, K, q, L, x, y, aw int32
	var N, O, P, e, r, z, s, t, ax, ay, Q, az, R, aA, S, aB int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	A = 0
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ah = Fn728(m, 1, 8849953, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = *(*int32)(unsafe.Add(a, uint32(ak-40)))
	if c == 0 {
		ad = A
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if al != 0 {
		goto e
	}
	B = 9491
f:
	f = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= f {
		ad = 1
		goto b
	}
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < an {
		goto i
	}
	f = f + 1
	goto g
b:
	if ad != 0 {
		goto j
	}
	ae = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
e:
	B = 9490
	goto f
i:
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, g, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if ap != 0 {
		goto l
	}
	k = h << 2
	aq = *(*int32)(unsafe.Add(a, uint32(c+6200+k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k+(c+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(k+(c+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(k+(c+16))))
	C = ar
	D = as
	i = aq
	E = at
m:
	l = 255 - E
	F = 255
	n = F - D
	o = F - C
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if au == G {
		goto n
	}
	x = n<<8 + l<<16 + o + i<<24
o:
	if x == -1 {
		goto p
	}
	ac = x
q:
	m.StepsLeft = b - 1
	Fn14489(m, c, g, f, ac)
	a = m.M
	b = m.StepsLeft
	g = g + 1
	goto h
l:
	u = 255
	C = h & u
	D = int32(uint32(h)>>8) & u
	i = int32(uint32(h)>>24) & 127
	E = int32(uint32(h)>>16) & u
	goto m
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = 0
	if H < j {
		goto r
	}
	I = H
s:
	J = c + 3088
	p = G
	v = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != I {
		goto u
	}
	if j == 256 {
		L = -1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	w = j
w:
	K = w << 2
	*(*int32)(unsafe.Add(a, uint32(J+K))) = 0
	q = c + K
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(q+16))) = l
	*(*int32)(unsafe.Add(a, uint32(q+2064))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67]))) = i
	L = w
v:
	x = L
	goto o
r:
	I = j
	goto s
u:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if av != 0 {
		w = p
		goto w
	}
	p = p + 1
	v = v + 4
	goto t
p:
	y = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if aw == y {
		goto x
	}
	ab = n<<8 + l<<16 + o + i<<24
y:
	ac = ab
	goto q
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = 0
	if O < N {
		goto z
	}
	P = O
A:
	e = c + 6200
	r = -1
	z = 1
	s = y
	t = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == P {
		ab = r
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if ax == 0 {
		goto C
	}
	Y = r
	Z = z
	aa = t
D:
	e = e + 4
	r = Y
	z = Z
	s = s + 1
	t = aa
	goto B
z:
	P = N
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	Q = ay - n
	az = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	R = az - l
	aA = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	S = aA - o
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aB - i
	U = Q*Q + R*R + S*S + T*T
	V = z | base.B2i32(U < t)
	if V != 0 {
		goto E
	}
	W = t
F:
	if V != 0 {
		goto G
	}
	X = r
H:
	Y = X
	Z = 0
	aa = W
	goto D
E:
	W = U
	goto F
G:
	X = s
	goto H
j:
	ae = 3
	goto k
}
func Fn15215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, g, z, A, l, B, C, D, E, F, G, n, H, o int32
	var d, I, J, K, p, q, r, L, N, O, P, Q, R, S, s, t int32
	var T, u, e, U, V, W, X, h, v, w, Y, x, f, Z, aa, ab int32
	var ac, i, ad, ae, j int32
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch k - 4 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	switch k - 5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if s == 10 {
		goto m
	}
	u = l2
	e = s
n:
	if e == 0 {
		goto o
	}
	if e == 8 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn686(m, e)
	a = m.M
	b = m.StepsLeft
	h = X
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if v == 10 {
		goto q
	}
	x = l3
	f = v
r:
	if f == 0 {
		goto s
	}
	if f == 8 {
		goto t
	}
	m.StepsLeft = b - 1
	ac = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	i = ac
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(l4)<<2)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	m.StepsLeft = b - 1
	Fn4523(m, 8515410, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	j = -1
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
u:
	m.StepsLeft = b - 1
	Fn4525(m, 8643679, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	L = Fn15216(m, l2, c+20, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	m.T0[l0].(func(*base.Module, int32, int32, int32))(m, P, Q, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	goto g
v:
	J = *(*int32)(unsafe.Add(a, uint32(g-8)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if n != 0 {
		goto w
	}
	p = 0
x:
	q = p
	goto h
c:
	if 0 <= d {
		q = d
		goto h
	}
	m.StepsLeft = b - 1
	Fn15275(m, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = -1
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	d = o
	goto c
y:
	n = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if uint32(n) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn15275(m, l4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if z == A {
		goto y
	}
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	E = Fn4772(m, D, c+28, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 4 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = G
	goto c
k:
	m.StepsLeft = b - 1
	l = Fn4705(m, l3, c+27)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if C != 1 {
		d = l
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return 0
w:
	p = K
	goto x
m:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	e = T
	goto n
o:
	h = 8615200
	goto e
p:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = W + 16
	goto e
q:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	f = Y
	goto r
s:
	i = 8615200
	goto f
t:
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	i = ab + 16
	goto f
}
func Fn15336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, d, H, l, g, n, s, I, t, h, i, j, o, c, u int32
	var J, v, K, w, x, y, p, L, z, N, A, O, B, C, D, q int32
	var P, E, F int32
	var G, k, e int64
	f = l0 + 104
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = r & 7
	H = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	G = base.I64_extend_i32_u(l2 << 3)
	l = 0
	g = 95
	k = G
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(l == n)&base.B2i32(k == 0)|base.B2i32(g+-64 < n) == n {
		goto b
	}
	h = 8 - d
	i = l1
	j = r
	o = 0 - l2<<3
	c = H
	e = G
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 <= uint64(e) {
		goto d
	}
	if base.B2i32(e == 0) == 0 {
		goto e
	}
f:
	E = c
	F = j - o
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = E
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = F
	m.StepsLeft = a
	return
b:
	s = l0 + g
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	t = I + (base.I32_wrap_i64(k)&255 + l)
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(t)
	l = int32(uint32(t) >> 8)
	g = g - 1
	k = int64(uint64(k) >> 8)
	goto a
d:
	u = c + f
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	K = J | int32(uint32(v)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(K)
	w = j + h
	if w != 512 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn15337(m, l0)
	b = m.M
	a = m.StepsLeft
	x = 0
	y = x
	p = x
i:
	L = v << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(p+f))) = uint8(L)
	i = i + 1
	j = y + d
	o = o + 8
	c = p
	e = e - 8
	goto c
h:
	y = w
	p = c + 1
	goto i
j:
	B = j + h
	if B != 512 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn15337(m, l0)
	b = m.M
	a = m.StepsLeft
	C = 0
	D = C
	q = C
l:
	P = A << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(q+f))) = uint8(P)
	E = q
	F = D + d
	goto g
e:
	z = c + f
	N = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	O = N | int32(uint32(A)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(O)
	if e == 8 {
		goto j
	}
	goto f
k:
	D = B
	q = c + 1
	goto l
}
func Fn15563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, y, z, h, A, B, C, D, E, F, c, d, i, G, H int32
	var I, j, J, k, l, K, L, N, O, P, Q, R, S, n, T, U int32
	var V, W, X, o, p, q, e, f, r, s, Y, t, Z, u, v, w int32
	g = 0
	if l1 < g {
		goto c
	}
	if l1 == 0 {
		goto d
	}
e:
	c = l1
	d = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto g
	}
	i = base.I32_div_s(c, int32(10))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	H = Fn15557(m, l0, G+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P <= 0 {
		c = i
		d = d - 1
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = o + d
	q = o - 1
	if q <= p {
		goto a
	}
	e = p
	f = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = f + r
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Y)
	u = 1
	v = e + u
	w = f - u
	if v < w {
		e = v
		f = w
		goto j
	}
	goto a
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	R = Fn15557(m, l0, Q+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(n+T))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(X)
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	y = Fn15557(m, l0, x+2, 0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		goto e
	}
	goto a
b:
	m.StepsLeft = b
	return
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 45
	*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(E)
	goto l
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = c - i*10
	l = k >> 31
	K = k ^ l - l + 48
	*(*uint8)(unsafe.Add(a, uint32(j+J))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(L+N))) = uint8(O)
	goto i
}
func Fn15812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var K, L, N, c, O, g, h, P, i, ad, ae, j, k, l, Q, R int32
	var n, o, p, d, S, q, r, T, s, t, U, af, u, v, w, e int32
	var x, ag, ah, y, z, V, W, A, B, C, f, X, D, E, Y, F int32
	var G, H, I, Z, J, aa, ai, ab, aj, ak, ac int32
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U <= 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = U
	w = K
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(v+w) >> 1)
	x = *(*int32)(unsafe.Add(a, uint32(af+e<<2)))
	if 0 <= x {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = ah + x&2147483647
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto a
	}
	W = 1
	A = l1 + W
	B = y + W
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == 0 {
		D = f
		E = C
		goto a
	}
	X = 1
	if f == C {
		A = A + X
		B = B + X
		goto i
	}
	D = f
	E = C
a:
	Y = D - E
	if Y < 0 {
		goto j
	}
	if Y == 0 {
		H = e
		I = u
		goto b
	}
	F = v
	G = e + 1
k:
	if G < F {
		v = F
		w = G
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<2)))
	ac = ak
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ac
	m.StepsLeft = b
	return 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N <= 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = N
	h = K
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = g + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(L+P&-2))))
	if i < O {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ae + i + (0 - O)
q:
	k = int32(uint32(P) >> 1)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(l == 0)|base.B2i32(l != Q) != 0 {
		q = l
		r = Q
		goto c
	}
	R = 1
	n = l1 + R
	o = j + R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d == 0 {
		q = d
		r = p
		goto c
	}
	S = 1
	if d == p {
		n = n + S
		o = o + S
		goto r
	}
	q = d
	r = p
c:
	T = q - r
	if T < 0 {
		goto s
	}
	if T == 0 {
		H = k
		I = c
		goto b
	}
	s = g
	t = k + 1
t:
	if t < s {
		g = s
		h = t
		goto o
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ad + i
	goto q
s:
	s = k
	t = h
	goto t
e:
	m.StepsLeft = b
	return 0
g:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = ag + x
	goto h
j:
	F = e
	G = w
	goto k
l:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(Z+H<<1))))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if aa <= J {
		goto u
	}
	ab = J
v:
	ac = ab | 1610612736
	goto m
u:
	ai = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ab = ai + (J - aa)
	goto v
}
func Fn16104(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, e, q, r, d, s, t, u, v, w, x int32
	var f, y, z, A, B, g, C, h, D, E, F, G, H, I, J, K int32
	var L, N, i, O, j, P, Q int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l|n != 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if o&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn15744(m, e, 10034, 10035, 1, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	m.StepsLeft = b - 1
	Fn16077(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	f = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	F = Fn15601(m, f, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn15764(m, H, F, 10096, c+12)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J <= 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K|L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15748(m, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(Q)
	goto b
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	m.StepsLeft = b - 1
	Fn16077(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z|A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15748(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(E)
	goto b
j:
	m.StepsLeft = b - 1
	Fn15495(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto k
h:
	m.StepsLeft = b - 1
	Fn15495(m, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto i
}
func Fn16483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, n, y, d, e, i, c, o, z, p, q, A, r, j int32
	var B, s, t, u, v, k, l, w, C, x, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f == g {
		b = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	n = h + f
	if 0 <= g {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = f
	return -1
a:
	return b
b:
	d = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	e = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	i = e & 255
	if 0 <= e {
		goto c
	}
	c = 65533
	if d == g {
		b = c
		goto a
	}
	if 4294967264 <= uint32(e) {
		goto d
	}
	if uint32(e) < 4294967234 {
		b = c
		goto a
	}
	l = d
	w = i & 31
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	x = (C ^ -128) & 255
	if 63 < uint32(x) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = l + 1
	b = w<<6 | x
	goto a
c:
	return i
d:
	if uint32(e) <= 4294967279 {
		goto f
	}
	if 4294967284 < uint32(e) {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[71]))))
	r = i - 240
	if int32(uint32(A)>>(uint(r)%32))&1 == 0 {
		b = c
		goto a
	}
	j = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	if j == g {
		b = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	s = B ^ -128
	if 63 < uint32(s&255) {
		b = c
		goto a
	}
	t = j
	u = q&63 | r<<6
	v = s
g:
	k = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k
	if k == g {
		b = c
		goto a
	}
	l = k
	w = v&255 | u<<6
	goto e
f:
	o = i & 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[70]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	if int32(uint32(z)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		b = c
		goto a
	}
	t = d
	u = o
	v = p & 63
	goto g
}
func Fn16485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var t, f, c, d, n, u, e, g, o, p, v, i, w, x, j, y int32
	var k, z, l, q, b, r, s int32
	if l1 <= 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	d = t
	n = l1 + 1
d:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if c <= d {
		goto e
	}
f:
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if base.B2i32(e == c)|base.B2i32(uint32((g+11)&255) < 205) != 0 {
		b = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	p = base.I32_extend8_s(o)
	if g&240 == 224 {
		goto g
	}
	if uint32(g) <= 223 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[71]))))
	if int32(uint32(x)>>(uint(g&7)%32))&1 == 0 {
		b = e
		goto a
	}
	j = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	if c == j {
		b = c
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j+f))))
	if -65 < y {
		b = j
		goto a
	}
	k = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k
	if c == k {
		b = c
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(k+f))))
	if -65 < z {
		b = k
		goto a
	}
	l = 4
c:
	q = l + d
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = q
	b = q
a:
	r = 1
	s = n - r
	if r < s {
		d = b
		n = s
		goto d
	}
b:
	m.StepsLeft = h
	return
e:
	if 0 <= c {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if u == 0 {
		goto b
	}
	goto f
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[70]))))
	if int32(uint32(v)>>(uint(int32(uint32(p&224)>>5))%32))&1 == 0 {
		b = e
		goto a
	}
	i = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	if c == i {
		b = c
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(i+f))))
	if -64 <= w {
		b = i
		goto a
	}
	l = 3
	goto c
h:
	if -64 <= p {
		b = e
		goto a
	}
	l = 2
	goto c
}
func Fn16553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, I, J, K, au, av, aw, ax, L, ay, N, g, F, n, O, az int32
	var P, aA, o, aB, aC, aD, c, p, aE, d, q, Q, aF, aG, R, S int32
	var T, aH, U, aI, r, aJ, aK, aL, V, aM, G, s, t, h, W, X int32
	var aN, aO, u, aP, v, w, e, x, i, y, aQ, Y, Z, aR, f, aa int32
	var ab, j, z, A, k, ac, B, aS, ad, ae, aT, H, af, ag, aU, C int32
	var ah, ai, D, aj, ak, al, E, am, an, ao, ap, aq, l, ar, aV int32
	var as int64
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < at {
		goto e
	}
	I = -1
	if l1 != I {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if L == N {
		goto h
	}
	g = L
	F = N
	n = I
	O = l0 + 8
i:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn15493(m, 824)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if P == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	o = Fn16024(m, P, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16006(m, g)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aD + 1
	c = o
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == -1 {
		goto m
	}
	d = l1
n:
	q = 0
	if d < q {
		r = q
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if d < Q {
		goto o
	}
	if d&2147483640 != 4096 {
		r = q
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+64))
	R = 1
	S = aG + Q<<(uint(R)%32) + d<<(uint(R)%32) + -8192
p:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if T == 0 {
		r = q
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+68))
	U = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+T<<(uint(U)%32))+2)))
	r = aI<<16 - U
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK <= 0 {
		goto q
	}
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aM {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 0
	t = -1
	h = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if h == s {
		l = t
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W&12 != 0 {
		goto r
	}
	u = 3071
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aP != 0 {
		goto t
	}
	ag = 1
u:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = c + 56 + C
	ai = h + aU<<1 + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if uint32(u) < uint32(D) {
		goto w
	}
	aj = 0
x:
	if 4095 < uint32(D) {
		goto y
	}
	ak = aj
z:
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(ak)
	al = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ai+al))))
	if uint32(u) < uint32(E) {
		goto A
	}
	am = 0
B:
	if 4095 < uint32(E) {
		goto C
	}
	an = am
D:
	*(*uint16)(unsafe.Add(a, uint32(ah+al))) = uint16(an)
	ao = C + 4
	if ao != 768 {
		C = ao
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = 0
	if ag&base.B2i32(ap&2 == aq) == aq {
		goto E
	}
F:
	l = ap | u<<16
a:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l1 == -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ar | 256
e:
	m.StepsLeft = b
	return l0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return l0
h:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aV & -257
	m.StepsLeft = b
	return l0
g:
	if l1&-4 != 4096 {
		goto H
	}
	J = l1 - 4096
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if J != int32(uint32(au)>>4)&7 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ax | 256
	m.StepsLeft = b
	return l0
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return l0
I:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	g = K
	F = aw
	n = J
	O = l0 + 8
	goto i
j:
	c = g
	goto l
b:
	m.StepsLeft = b
	return 0
m:
	aE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d = int32(uint32(aE)>>4)&7 | 4096
	goto n
o:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+64))
	S = aF + d<<1
	goto p
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V | n<<4
	goto d
q:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = aL & -113
	if uint32(n) < 4 {
		goto J
	}
	if n != -1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V | aJ&112
	goto d
r:
	X = int32(uint32(W)>>4)&7 + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(aN) <= uint32(X) {
		l = t
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(h+X<<1))))
	u = aO
	goto s
t:
	v = 4096
	w = 0
	e = s
	x = s
	i = s
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn16021(m, G, v)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(y)>>24)))))
	Z = 0
	if base.B2i32(2 <= uint32(y))&base.B2i32(Y == Z) == Z {
		goto L
	}
	m.StepsLeft = b - 1
	aR = Fn16029(m, c, y)
	a = m.M
	b = m.StepsLeft
	f = aR
M:
	if v == 4100 {
		goto N
	}
	if f == 0 {
		j = w
		z = e
		A = x
		k = i
		goto f
	}
	if uint32(f) < uint32(e) {
		l = t
		goto a
	}
	if e == x {
		goto O
	}
	aa = 0
P:
	if base.B2i32(w == 0)|i != 0 {
		goto Q
	}
	ab = aa
R:
	j = w
	z = f
	A = x
	k = ab
f:
	ac = v + 1
	if ac != 4104 {
		v = ac
		w = j
		e = z
		x = A
		i = k
		goto K
	}
	m.StepsLeft = b - 1
	B = Fn16021(m, G, 25)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(B)>>24)))))
	ae = 0
	if base.B2i32(2 <= uint32(B))&base.B2i32(ad == ae) == ae {
		goto S
	}
	m.StepsLeft = b - 1
	aT = Fn16029(m, c, B)
	a = m.M
	b = m.StepsLeft
	H = aT
T:
	if uint32(H) < uint32(z) {
		l = t
		goto a
	}
	if k != 0 {
		goto U
	}
	af = H
V:
	ag = base.B2i32(uint32(j) < uint32(af)) & base.B2i32(uint32(A) < uint32(j))
	goto u
L:
	f = y&16777215 | Y<<24
	goto M
N:
	j = f
	z = e
	A = e
	k = i
	goto f
O:
	aa = f
	goto P
Q:
	ab = i
	goto R
S:
	H = B&16777215 | ad<<24
	goto T
U:
	af = k
	goto V
w:
	aj = D & 4088
	goto x
y:
	ak = D & 64512
	goto z
A:
	am = E & 4088
	goto B
C:
	an = E & 64512
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c+160))) = as
	*(*int64)(unsafe.Add(a, uint32(c+152))) = as
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ar & -257
	m.StepsLeft = b
	return l0
}
func Fn16753(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, k, F, G, H, l, I, n, o, d, J, p, e, f int32
	var K, c, q, r, g, s, t, u, L, N, h, v, w, O, P, Q int32
	var x, y, R, S, i, z, T, j, A, U, B int32
	_ = E
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C <= 0 {
		goto g
	}
	B = 0
h:
	m.StepsLeft = b
	return B
g:
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	if D == 2 {
		goto c
	}
	E = 46121776
	k = 0
	F = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if F == k {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[72]))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	if I != 1 {
		n = k
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = base.B2i32(U <= 0)
	goto h
c:
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	if A <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto b
l:
	if n == 0 {
		goto c
	}
	o = 0
	m.StepsLeft = b - 1
	d = Fn15787(m, o, 8418495, 8422447, 10556, o, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < p {
		j = p
		goto e
	}
	e = 0
	if d == e {
		c = e
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		c = e
		goto f
	}
	m.StepsLeft = b - 1
	K = Fn15768(m, f)
	a = m.M
	b = m.StepsLeft
	c = K + f
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q <= 11 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = q << 2
	t = g - s
	if 16 <= t {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = h - g
	if 16 <= v {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Q - h
	if 16 <= x {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, _consts[76])) = int32(uint32(i) >> 24)
	z = 255
	*(*int32)(unsafe.Add(a, _consts[77])) = int32(uint32(i)>>16) & z
	*(*int32)(unsafe.Add(a, _consts[78])) = int32(uint32(i)>>8) & z
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[79])) = 10557
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = T
e:
	*(*int32)(unsafe.Add(a, _consts[73])) = j
	*(*int32)(unsafe.Add(a, _consts[72])) = 2
	goto b
i:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	G = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(G)
	goto j
d:
	goto l
k:
	l = 1
	*(*int32)(unsafe.Add(a, _consts[72])) = l
	n = l
	goto d
a:
	m.StepsLeft = b
	return 0
m:
	r = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	j = r
	goto e
n:
	u = -1
	m.StepsLeft = b - 1
	L = Fn16039(m, u, u, c+s, t, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = L
	goto o
p:
	w = -1
	m.StepsLeft = b - 1
	O = Fn16039(m, w, w, c+g, v, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = O
	goto q
r:
	y = -1
	m.StepsLeft = b - 1
	R = Fn16039(m, y, y, c+h, x, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = R
	goto s
}
func Fn16803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Q, c, t, R, u, S, T, U, v, V, w, g, x, W, X int32
	var y, Y, Z, z, aa, h, A, d, n, ab, ac, B, ad, o, f, ae int32
	var af, C, p, i, ag, ah, D, ai, E, q, j, F, aj, ak, al, r int32
	var G, H, I, am, an, ao, ap, aq, ar, as, at, J, au, k, K, av int32
	var aw, L, ax, ay, N, az, l, O, e, aA, aB, P int32
	_, _ = ak, an
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= s {
		goto i
	}
	P = 0
j:
	m.StepsLeft = b
	return P
i:
	if uint32(l0-4096) <= 26 {
		goto k
	}
	k = 0
	if l0 < k {
		l = k
		goto d
	}
	if uint32(l0) <= 75 {
		goto l
	}
	if uint32(l0) < 4096 {
		l = k
		goto d
	}
	if uint32(l0) <= 4122 {
		goto m
	}
	if uint32(l0) <= 16383 {
		goto n
	}
	if 16397 < uint32(l0) {
		goto o
	}
	N = l0 - 16384
	if 13 <= uint32(N) {
		l = k
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[83])))
	l = az
d:
	e = l
b:
	m.StepsLeft = b - 1
	aA = Fn16804(m, e, l1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = aA
	goto j
k:
	c = l0 * 12
	t = c + 46121792
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if R == 2 {
		goto g
	}
	u = 0
	S = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if S == u {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if U == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	if V != 1 {
		w = u
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(t-48904)))
	if 0 < J {
		goto s
	}
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	m.StepsLeft = b
	return au
u:
	if w == 0 {
		goto g
	}
	g = 0
	if l0 < g {
		h = g
		goto e
	}
	if uint32(l0) <= 75 {
		goto v
	}
	if uint32(l0) < 4096 {
		h = g
		goto e
	}
	if uint32(l0) <= 4122 {
		goto w
	}
	if uint32(l0) <= 16383 {
		goto x
	}
	if 16397 < uint32(l0) {
		goto y
	}
	z = l0 - 16384
	if 13 <= uint32(z) {
		h = g
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[83])))
	h = aa
e:
	d = h
c:
	m.StepsLeft = b - 1
	n = Fn16804(m, d, l1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if B == 0 {
		goto z
	}
	o = 0
	m.StepsLeft = b - 1
	f = Fn16068(m, B, o, o)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	C = base.I32_div_s(af, int32(2))
	if 0 < C {
		goto A
	}
B:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if am&1 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	ap = Fn16079(m, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(t-48904))) = as
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 2
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	m.StepsLeft = b
	return at
p:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(T)
	goto q
h:
	goto u
r:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = v
	w = v
	goto h
y:
	if l0&2147483646 == 28672 {
		goto D
	}
	A = 0
E:
	d = A
	goto c
v:
	x = l0 * 12
	W = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
		d = X
		goto c
	}
	d = 2
	goto c
w:
	y = l0 * 20
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	if Y == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
		d = Z
		goto c
	}
	d = 2
	goto c
x:
	d = base.B2i32(l0&12287 == 8192)
	goto c
D:
	A = 2
	goto E
a:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto f
A:
	p = o
	i = s
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+i<<3+4)))
	D = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = *(*int32)(unsafe.Add(a, uint32(ai+i<<3)))
	if E <= D {
		goto G
	}
	H = p
H:
	I = i + 1
	if I != C {
		p = H
		i = I
		goto F
	}
	goto B
G:
	q = p
	j = E
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn16750(m, j, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q != F {
		goto J
	}
	r = q
K:
	G = j + 1
	if D+1 != G {
		q = r
		j = G
		goto I
	}
	H = r
	goto H
J:
	m.StepsLeft = b - 1
	ak = Fn16072(m, f, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = F
	goto K
C:
	m.StepsLeft = b - 1
	an = Fn16123(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = f
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[90])) = 10603
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto t
o:
	if l0&2147483646 == 28672 {
		goto L
	}
	O = 0
M:
	e = O
	goto b
l:
	K = l0 * 12
	av = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	if av == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
		e = aw
		goto b
	}
	e = 2
	goto b
m:
	L = l0 * 20
	ax = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	if ax == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89])))
		e = ay
		goto b
	}
	e = 2
	goto b
n:
	e = base.B2i32(l0&12287 == 8192)
	goto b
L:
	O = 2
	goto M
}
func Fn16882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, d, bU, bV, u, bW, bX, bY, bZ, b0, G, b1, H, b2, e, n int32
	var c, j, I, ak, J, K, al, b3, L, am, an, ao, ap, aq, ar, f int32
	var g, as, b4, at, b5, au, b6, av, b7, aw, b8, ax, b9, ay, ca, az int32
	var cb, v, aA, cc, cd, ce, cf, aB, w, x, aC, aD, aE, N, aF, cg int32
	var O, aG, ch, ci, k, aH, aI, cj, aJ, aK, ck, aL, aM, cl, aN, aO int32
	var cm, aP, y, aQ, aR, aS, aT, aU, aV, P, aW, cn, aX, Q, aY, aZ int32
	var a0, a1, o, R, a2, p, q, S, a3, a4, a5, l, a6, a7, a8, T int32
	var a9, U, V, co, ba, bb, bc, bd, be, bf, z, h, i, bg, cp, bh int32
	var cq, bi, cr, bj, cs, bk, ct, bl, cu, bm, cv, A, cw, bn, bo, cx int32
	var W, cy, bp, X, cz, B, bq, br, bs, cA, bt, cB, cC, Y, bu, Z int32
	var aa, bv, ab, cD, ac, bw, bx, cE, cF, cG, cH, by, cI, r, bz, bA int32
	var C, cJ, cK, cL, cM, ad, s, ae, D, bB, bC, bD, E, cN, af, cO int32
	var bE, bF, cP, bG, bH, bI, cQ, cR, F, bJ, bK, bL, bM, cS, bN, ag int32
	var bO, bP, ah, t, bQ, ai, cT, bR, cU, cV, cW, cX, cY, aj int32
	var cZ, bS, c0 int64
	bT = m.G0
	d = bT - 32
	m.G0 = d
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bU - bV + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bW != 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX != 1 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bY&112 != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u <= bZ {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = b0 | 1024
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G | 4096
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = u - b1
	if H <= 0 {
		goto l
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cZ
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b2
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = e - H
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(bS) - H
	c = l0 + 9
	j = e - n
	if j <= 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ce + j
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cf | 2048
	aB = 1
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= aB {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if n < 0 {
		goto c
	}
	x = aB
o:
	if j == 1 {
		o = c
		R = x
		a2 = 0
		goto p
	}
	aC = e + (n ^ -1)
	aD = 3
	aE = aC & aD
	if uint32(aD) <= uint32(j-2) {
		goto q
	}
	aT = c
	aU = x
r:
	aV = aE
	P = aT
	aW = aU
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cn != 0 {
		goto t
	}
	Q = aW
u:
	aY = 1
	aZ = aV - aY
	if aZ != 0 {
		aV = aZ
		P = P + aY
		aW = Q
		goto s
	}
	a0 = Q
v:
	a1 = j - 1
	o = c + a1
	R = a0
	a2 = a1
p:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = j - a2
	S = q - 1
	if S == 0 {
		goto w
	}
	bo = S << 2
	cx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	W = int32(uint32(cx*int32(uint32(p)>>(uint(S)%32))) >> 17)
	cy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	if p != W*cy {
		goto x
	}
	bp = R
y:
	X = int32(uint32(W*6554) >> 16)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(W+X*-10)+uint32(_consts[93]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp + cz
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	bq = 1 - q
	if B-bq <= 0 {
		goto b
	}
	br = 1
	bs = 2
	cA = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(bs)%32))+uint32(_consts[92])))
	bt = q << (uint(bs) % 32)
	cB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	Y = o + br
	bu = X
	Z = l0 + 9
	aa = B - br
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ab = int32(uint32(int32(uint32(bv)>>(uint(q)%32))*cC) >> 17)
	cD = bu + (bv-ab*cB)*cA
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cD)
	if aa <= 0 {
		goto b
	}
	ac = 1
	bw = Z + ac
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(ab)
	bx = aa - ac
	if 0 < q+bx {
		Y = Y + ac
		bu = ab
		Z = bw
		aa = bx
		goto z
	}
b:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cF == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cG | 32
d:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn16883(m, l0, d, cH, l3)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if by&32 != 0 {
		goto A
	}
B:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u < cI {
		goto C
	}
D:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cW != 1 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cX&112 != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = cY | 1024
	goto g
l:
	if G&32 == 0 {
		goto a
	}
	aj = G | 12288
	goto g
m:
	I = l0 + 9
	if c != I {
		goto E
	}
F:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cc == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cd | 2080
	goto d
E:
	if e <= 0 {
		goto i
	}
	ak = e & 7
	if ak == 0 {
		goto G
	}
	J = c
	K = I
	al = ak
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b3)
	L = 1
	am = J + L
	an = K + L
	ao = al - L
	if ao != 0 {
		J = am
		K = an
		al = ao
		goto H
	}
	ap = am
	aq = an
	ar = e & -8
I:
	if uint32(e) < 8 {
		goto i
	}
	f = ap
	g = aq
	as = ar + 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b4)
	at = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+at))))
	*(*uint8)(unsafe.Add(a, uint32(g+at))) = uint8(b5)
	au = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+au))))
	*(*uint8)(unsafe.Add(a, uint32(g+au))) = uint8(b6)
	av = 3
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+av))))
	*(*uint8)(unsafe.Add(a, uint32(g+av))) = uint8(b7)
	aw = 4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+aw))))
	*(*uint8)(unsafe.Add(a, uint32(g+aw))) = uint8(b8)
	ax = 5
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ax))))
	*(*uint8)(unsafe.Add(a, uint32(g+ax))) = uint8(b9)
	ay = 6
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	*(*uint8)(unsafe.Add(a, uint32(g+ay))) = uint8(ca)
	az = 7
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+az))))
	*(*uint8)(unsafe.Add(a, uint32(g+az))) = uint8(cb)
	v = 8
	aA = as - v
	if v < aA {
		f = f + v
		g = g + v
		as = aA
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto F
G:
	ap = c
	aq = I
	ar = e
	goto I
q:
	k = c
	aH = x
	aI = aC & -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cj != 0 {
		goto L
	}
	aK = aH
M:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if ck != 0 {
		goto N
	}
	aM = aK
O:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if cl != 0 {
		goto P
	}
	aO = aM
Q:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if cm != 0 {
		goto R
	}
	y = aO
S:
	aQ = 4
	aR = k + aQ
	aS = aI - aQ
	if aS != 0 {
		k = aR
		aH = y
		aI = aS
		goto K
	}
	if aE == 0 {
		a0 = y
		goto v
	}
	aT = aR
	aU = y
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ci)
	goto d
c:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ch | 32
	goto j
T:
	if w == 1 {
		goto c
	}
	if 0 < e {
		goto U
	}
V:
	if w == 0 {
		goto j
	}
	goto c
n:
	if n < 0 {
		goto T
	}
	x = w
	goto o
U:
	N = c
	aF = e + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cg != 0 {
		goto X
	}
	O = 1
	aG = aF - O
	if O < aG {
		N = N + O
		aF = aG
		goto W
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
L:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = aJ
	goto M
N:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	aM = aL
	goto O
P:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN
	aO = aN
	goto Q
R:
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	y = aP
	goto S
t:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	Q = aX
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(cE)
	goto b
w:
	if 5 <= uint32(p) {
		goto Y
	}
	if p == 0 {
		goto Z
	}
	a5 = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
Z:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	a6 = l0 + 9
	a7 = l & 7
	if a7 == 0 {
		goto ab
	}
	a8 = o
	T = a6
	a9 = a7
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = a8 + U
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(co)
	ba = T + U
	bb = a9 - U
	if bb != 0 {
		a8 = V
		T = ba
		a9 = bb
		goto ac
	}
	bc = V
	bd = ba
	be = l & -8
ad:
	if uint32(l) < 8 {
		goto b
	}
	bf = be + 8
	z = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = bd + z
	i = bc + z
	bg = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i+bg))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cp)
	bh = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i+bh))))
	*(*uint8)(unsafe.Add(a, uint32(h+bg))) = uint8(cq)
	bi = 3
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(i+bi))))
	*(*uint8)(unsafe.Add(a, uint32(h+bh))) = uint8(cr)
	bj = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(i+bj))))
	*(*uint8)(unsafe.Add(a, uint32(h+bi))) = uint8(cs)
	bk = 5
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(h+bj))) = uint8(ct)
	bl = 6
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(i+bl))))
	*(*uint8)(unsafe.Add(a, uint32(h+bk))) = uint8(cu)
	bm = 7
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(h+bl))) = uint8(cv)
	A = 8
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	*(*uint8)(unsafe.Add(a, uint32(h+bm))) = uint8(cw)
	bn = bf - A
	if A < bn {
		bf = bn
		z = z + A
		goto ae
	}
	goto b
Y:
	a3 = 5
	if p != a3 {
		goto af
	}
	a4 = R + a3
ag:
	a5 = a4
	goto aa
af:
	a4 = 7
	goto ag
ab:
	bc = o
	bd = a6
	be = l
	goto ad
x:
	bp = 1
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = by | 8192
	goto B
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = 1
	bA = 0
	C = r + bz
	if C <= 1 {
		goto ah
	}
	if r <= 49 {
		goto ai
	}
	ad = r
aj:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	ae = 1
	D = c + ad - ae
	bB = s + D
	bC = bz - s
	bD = bC + ae
	if bD == ae {
		goto ak
	}
	if uint32(C) <= 49 {
		goto al
	}
	bE = C
am:
	if ad == 0 {
		goto an
	}
	bF = 2
	cP = *(*int32)(unsafe.Add(a, uint32(bD<<(uint(bF)%32))+uint32(_consts[92])))
	bG = 0
	bH = bG - bC
	bI = bH << (uint(bF) % 32)
	cQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[92])))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[91])))
	F = D
	bJ = bG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bL = int32(uint32(int32(uint32(bK)>>(uint(bH)%32))*cR) >> 17)
	bM = F + s
	if uint32(bM) <= uint32(c+bE-1) {
		goto ap
	}
aq:
	bN = cP * (bK - bL*cQ)
	ag = F - 1
	if uint32(c) <= uint32(ag) {
		F = ag
		bJ = bN
		goto ao
	}
	bO = ag
	bP = bN
ar:
	ah = bP
	t = bO + s
k:
	if uint32(t) < uint32(c) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ah)
	bQ = t - 1
	if uint32(bQ) < uint32(c) {
		goto f
	}
	ai = bQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cT)
	bR = ai - 1
	if uint32(c) <= uint32(bR) {
		ai = bR
		goto as
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU - 1
	goto D
ah:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	cL = cJ * cK
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cL)
	goto f
ai:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[96]))))
	ad = cM
	goto aj
ak:
	if uint32(D) < uint32(c) {
		ah = bA
		t = bB
		goto k
	}
	E = D
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(E+s))) = uint8(cN)
	af = E - 1
	if uint32(c) <= uint32(af) {
		E = af
		goto at
	}
	bO = af
	bP = bA
	goto ar
al:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[94]))))
	bE = cO
	goto am
an:
	ah = 0
	t = bB
	goto k
ap:
	cS = bJ + bL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(cS)
	goto aq
}
func Fn16961(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, w, g, x, y, l, z, A, h, f, d, n int32
	var i, B, o, p, C, D, q, E, j, r, F, G, H int32
	var I, e, k, J int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t+l1 < 17 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	c = Fn15493(m, 40)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w <= 0 {
		goto b
	}
	g = 0
	k = I
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = base.I32_wrap_i64(k) & 15
	*(*uint8)(unsafe.Add(a, uint32(x+g))) = uint8(y)
	l = g + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l < z {
		g = l
		k = int64(uint64(k) >> 4)
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 1 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = h + l1
	if f != 0 {
		goto f
	}
	j = h
g:
	if j != 0 {
		goto h
	}
i:
	if l1 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryFill(m, F, int32(0), l1)
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G - l1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H + l1
	m.StepsLeft = b
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = J << (uint(base.I64_extend_i32_u(l1<<2)) % 64)
	goto d
a:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d < f {
		goto j
	}
	q = h
k:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(E)
	j = q
	goto g
j:
	n = f << 1
	m.StepsLeft = b - 1
	i = Fn15493(m, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto l
	}
m:
	p = f - d
	if p != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn15495(m, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = D
	goto k
l:
	base.MemoryCopy(m, i, o, d)
	goto m
n:
	base.MemoryFill(m, i+d, int32(0), p)
	goto o
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryCopy(m, r+l1, r, j)
	goto i
}
func Fn17098(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, B, b, C, n, o, d, i, p, j, q, D, k, l, E, r int32
	var F, G, s, t, H, u, v, g, I, J, K, w, h, x, y, z int32
	var A, e int32
	var L, N int64
	f = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < f {
		goto c
	}
	o = n >> 5
d:
	if o == 0 {
		e = f
		goto a
	}
	d = 0
	i = f
	p = f
	j = f
	q = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if u < 0 {
		goto g
	}
	v = u >> 5
h:
	if v <= 0 {
		e = i
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	Fn17095(m, b+32, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < I {
		e = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = 0
	y = 5
	if base.B2i32(x <= h)|base.B2i32(uint32(h+y) < uint32(y)) == x {
		goto i
	}
	if 0 <= w {
		d = w
		i = g
		p = h
		j = J
		q = K
		goto e
	}
	e = g
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	o = C
	goto d
f:
	switch j {
	case 0:
	default:
		goto b
	case 2:
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto k
	}
	t = s >> 5
l:
	if d < t {
		goto b
	}
	e = i
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto m
	}
	l = k >> 5
n:
	if base.B2i32(uint32(l) <= uint32(d))|base.B2i32(d != l-1) != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto o
	}
	r = E
p:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+r))))
	if F != 39 {
		goto b
	}
	e = 0
	goto a
m:
	l = D
	goto n
o:
	r = l0 + 6
	goto p
k:
	t = G
	goto l
g:
	v = H
	goto h
i:
	z = h + 15
	A = 0
	if base.B2i32(9 < uint32(z))|base.B2i32(int32(1)<<(uint(z)%32)&993 == A) == A {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e = 1
	goto a
}
func Fn17306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, k, q, e, G, r, s, t, H, c, l, u, h, v, j int32
	var w, I, J, x, f, K, y, z, n, A, B, d, C, L, N, o int32
	var O, P, Q, D, E, p, R, S, g int32
	_, _ = G, K
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(i)
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == -1 {
		g = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = base.B2i32(uint32(e+59) < 8)
	if uint32(e+59) < 8 {
		goto d
	}
	r = e - 30
e:
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = i
	l = H
	u = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = 0
	if base.B2i32(v < j)&base.B2i32(j < t)|base.B2i32(t < j)&base.B2i32(j < v) != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != k {
		d = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+w<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(s+k<<2)))
	if I != J {
		d = c
		goto b
	}
	if uint32(e+59) < 8 {
		goto g
	}
	x = c
h:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = base.B2i32(uint32(f+51) < 4294967288)
	if uint32(f+51) < 4294967288 {
		goto i
	}
	y = x
j:
	if uint32(f+51) < 4294967288 {
		goto k
	}
	z = f*3 + 180
l:
	if z != r {
		goto m
	}
	n = y
n:
	if uint32(e+59) < 8 {
		goto o
	}
	A = n
p:
	if uint32(f+51) < 4294967288 {
		goto q
	}
	B = n
r:
	d = B
b:
	C = u - 1
	if C != 0 {
		c = d
		l = l + 4
		u = C
		goto f
	}
	if d == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L + N
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return g
c:
	o = 0
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < O {
		g = o
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn16997(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = 0
	if P|base.B2i32(E < D) == E {
		goto t
	}
	if 0 < D {
		g = o
		goto a
	}
	p = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R < 2 {
		g = p
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		g = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = p
	goto a
d:
	r = e*3 + 180
	goto e
g:
	x = h
	goto h
i:
	y = h
	goto j
k:
	z = f - 30
	goto l
m:
	n = c
	goto n
o:
	A = c
	goto p
q:
	B = A
	goto r
s:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
}
func Fn17320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, c, H, g, I, e, n, o, d, p, q, f, J, r, s int32
	var K, t, L, u, N, h, v, i, w, x, O, y, z, P, Q, R int32
	var A, B, j, C, D, S, E, T, U, k, F, V, W, X int32
	l = 0
	G = m.G0
	c = G - 112
	m.G0 = c
	m.StepsLeft = b - 1
	Fn17315(m, c+4, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(g)
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e <= g {
		goto b
	}
	n = e & 3
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 4 <= uint32(e) {
		goto d
	}
	v = l
e:
	i = o + v<<2
	w = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0 - O
	y = w - 1
	if y != 0 {
		i = i + 4
		w = y
		goto f
	}
b:
	z = c + 4
	m.StepsLeft = b - 1
	Fn17303(m, z, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16999(m, l0, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, c+56)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < A {
		goto g
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if V != 0 {
		goto i
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	d = o
	p = l
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 0
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f - J
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(d+r)))
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f - K
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f - L
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f - N
	h = p + r
	if e&2147483644 != h {
		d = d + 16
		p = h
		goto j
	}
	if n == 0 {
		goto b
	}
	v = h
	goto e
g:
	B = 0
	j = B
	C = B
	D = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(S+j)))
	if E != 0 {
		goto l
	}
	k = D
m:
	F = C + 1
	if F < k {
		j = j + 4
		C = F
		D = k
		goto k
	}
	goto h
l:
	m.StepsLeft = b - 1
	Fn15508(m, E)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = U
	goto m
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn15495(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ai, c, aj, ak, al, am, an, ao, ap, aq, s, A, ar, as, B int32
	var C, D, t, at, au, u, v, E, w, F, G, H, h, I, J, K int32
	var x, L, e, f, i, y, j, N, O, k, z, l, P, Q, R, S int32
	var n, av, aw, g int32
	var ax int64
	var ay, az, o, p, aA, T, U, V, W, X, Y, Z, aB, aC, q, r float64
	var aD, aa, ab, ac, ad, ae, af, ag, aE, aF, aG, aH, ah float64
	d = 0
	ai = m.G0
	c = ai - 304
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < aj {
		g = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak != 2 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	g = d
b:
	m.G0 = c + 304
	m.StepsLeft = b
	return g
g:
	m.StepsLeft = b - 1
	am = Fn17333(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		g = d
		goto b
	}
	if am&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn17335(m, c+248, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17335(m, c+192, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+244))
	A = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if A == 0 {
		goto i
	}
	if s == 0 {
		n = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = s
	ar = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = A
	as = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = as
	ax = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	B = c + 96
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C < t {
		goto j
	}
	J = 0
k:
	if J < D {
		goto l
	}
	K = C
m:
	x = K
d:
	L = x
n:
	n = L
c:
	m.StepsLeft = b - 1
	Fn15975(m, c+192)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, c+248)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = n
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al != 2 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	g = d
	goto b
o:
	e = c + 96
	m.StepsLeft = b - 1
	Fn17336(m, e, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	f = c + 8
	m.StepsLeft = b - 1
	Fn17336(m, f, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ay = *(*float64)(unsafe.Add(a, uint32(e)+8))
	az = *(*float64)(unsafe.Add(a, uint32(e)))
	i = c + 124
	y = -120
	o = ay
	p = az
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto q
	}
	Y = o
	Z = p
r:
	O = y + 8
	if O != 0 {
		i = i + 4
		y = O
		o = Y
		p = Z
		goto p
	}
	aB = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(f)))
	k = c + 36
	z = -120
	q = aB
	r = aC
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto t
	}
	af = q
	ag = r
u:
	Q = z + 8
	if Q != 0 {
		k = k + 4
		z = Q
		q = af
		r = ag
		goto s
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+96))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+104))
	aG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ah = base.F64_sub(base.F64_div(aE, aF), base.F64_div(aG, aH))
	if base.F64_lt(ah, float64(0)) != 0 {
		goto v
	}
	R = 0
w:
	if base.F64_gt(ah, float64(0)) != 0 {
		goto x
	}
	S = R
y:
	n = S
	goto c
i:
	if s == 0 {
		goto o
	}
	n = -1
	goto c
j:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	u = D
	v = at
	E = t
	w = au
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	if u == 0 {
		x = F
		goto d
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if G < H {
		goto A
	}
	if H < G {
		x = F
		goto d
	}
	h = 1
	I = E - h
	if I != 0 {
		u = u - h
		v = v + h
		E = I
		w = w + h
		goto z
	}
	J = t
	goto k
A:
	L = -1
	goto n
l:
	K = -1
	goto m
q:
	aA = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	N = j >> 31
	m.StepsLeft = b - 1
	T = Fn23636(m, aA, base.F64_convert_i32_u(j^N-N))
	a = m.M
	b = m.StepsLeft
	if j < 0 {
		goto B
	}
	V = base.F64_mul(T, p)
	*(*float64)(unsafe.Add(a, uint32(e))) = V
	W = o
	X = V
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Y = W
	Z = X
	goto r
B:
	U = base.F64_mul(T, o)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = U
	W = U
	X = p
	goto C
t:
	aD = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	P = l >> 31
	m.StepsLeft = b - 1
	aa = Fn23636(m, aD, base.F64_convert_i32_u(l^P-P))
	a = m.M
	b = m.StepsLeft
	if l < 0 {
		goto D
	}
	ac = base.F64_mul(aa, r)
	*(*float64)(unsafe.Add(a, uint32(f))) = ac
	ad = q
	ae = ac
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	af = ad
	ag = ae
	goto u
D:
	ab = base.F64_mul(aa, q)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ab
	ad = ab
	ae = r
	goto E
v:
	R = -1
	goto w
x:
	S = 1
	goto y
}
func Fn17362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, k, B, l, f, C, D, E, n, F, G, H, d, I int32
	var o, J, p, g, K, L, N, q, O, P, Q, e, R, r, s, h int32
	var t, S, u, v, w, i, x int32
	var j, y int64
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	switch A - 65533 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if t != 65534 {
		goto h
	}
i:
	if t == 65532 {
		goto j
	}
	u = -1
k:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	v = base.I32_wrap_i64(int64(uint64(j) >> 16))
	w = 65535
	if v&w == w {
		goto l
	}
	i = base.I32_wrap_i64(j)
m:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(i)
	y = 281470681743360
	if j&y == y {
		goto n
	}
	x = v
o:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(x)
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	goto g
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	J = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	p = c + 12
	m.StepsLeft = b - 1
	g = Fn15835(m, o, J, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	L = Fn15836(m, g, 8473204, c+8, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < O {
		e = q
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 1 {
		e = q
		goto c
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	e = base.I32_extend16_s(Q - 48)
c:
	if g != 0 {
		goto q
	}
r:
	r = 2
	if e < r {
		goto s
	}
	s = e
t:
	h = s
	goto b
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	l = c + 12
	m.StepsLeft = b - 1
	f = Fn15835(m, k, B, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	D = Fn15836(m, f, 8473204, c+8, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 1
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < F {
		d = n
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 1 {
		d = n
		goto d
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	d = H - 48
d:
	if f == 0 {
		h = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn15818(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		h = d
		goto b
	}
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn15818(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
s:
	s = r
	goto t
h:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if S != 65532 {
		goto p
	}
	goto i
j:
	u = 3
	goto k
l:
	i = u
	goto m
n:
	x = i
	goto o
}
func Fn17673(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, n, b, o, p, q, d, r, s, t, h, u, v, w, x, i int32
	var e, y, z, f, A, j, k, B, C, D, E, F, G, l int32
	var H, I, J int64
	g = 0
	n = m.G0
	b = n - 512
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= g {
		goto c
	}
	l = g
d:
	m.G0 = b + 512
	m.StepsLeft = c
	return l
c:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	m.StepsLeft = c - 1
	d = Fn17670(m, l0, b+28, b, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		goto e
	}
	h = 0
	base.MemoryFill(m, b+252, h, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+285)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if w == h {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if j == 0 {
		goto b
	}
	k = b + 252
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, k, b, l1)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C <= 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn17539(m, k)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	Fn17668(m, d)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = base.B2i32(G <= 0)
		goto d
	}
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	Fn17668(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 10961
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 10962
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x
	i = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(z)
	f = int32(*(*int8)(unsafe.Add(a, uint32(e)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(f)
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 1
	goto g
h:
	base.MemoryCopy(m, i, e+72, f)
	goto i
}
func Fn17716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, f, e, s, k, l, t, g, h, u, i, n, c, o, p, q int32
	var d, j, v, w, x, y, z, A, B, C, D, E, F, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if k < 0 {
		goto e
	}
	l = k >> 5
f:
	if f == l {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < 0 {
		goto g
	}
	h = g >> 5
h:
	if uint32(h) <= uint32(f) {
		d = 65535
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto i
	}
	i = u
j:
	n = i + f<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto k
	}
	if f <= 0 {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(n-2))))
	if q&64512 != 55296 {
		d = c
		goto a
	}
	d = c + q<<10 - 56613888
a:
	j = d
l:
	switch j + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto b
	case 38:
		goto m
	case 44:
		goto n
	case 46:
		goto o
	case 165:
		goto p
	default:
	}
	if j != 8240 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+129)) = uint8(y)
b:
	m.StepsLeft = b - 1
	Fn17717(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		goto d
	}
q:
	m.StepsLeft = b
	return
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	goto q
c:
	goto r
e:
	l = s
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+133)) = uint8(E)
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+132)) = uint8(C)
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+130)) = uint8(A)
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+128)) = uint8(w)
	goto b
g:
	h = t
	goto h
i:
	i = e + 6
	goto j
k:
	o = f + 1
	if o == h {
		d = c
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i+o<<1))))
	if p&64512 != 56320 {
		d = c
		goto a
	}
	j = c<<10 + p - 56613888
	goto l
}
func Fn18139(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, n, o, d, e, f, C, D, E, p, h, q, r, s int32
	var j, F, G, H, I, J, i, t, K, k, L, l, u, v, w int32
	var g, x, y, z int64
	_ = F
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A <= 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto f
	}
	o = n >> 5
g:
	g = base.I64_extend_i32_s(o)
	if l2 < g {
		goto h
	}
	x = g
i:
	if 0 <= l2 {
		goto j
	}
	d = 0
k:
	if l1 < g {
		goto l
	}
	y = g
m:
	if 0 <= l1 {
		goto n
	}
	e = 0
o:
	if e <= d {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	m.StepsLeft = c
	return
r:
	if l4 != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32))(m, b, e, d, f)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = e
b:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if t&17 != 0 {
		k = 0
		goto c
	}
	if t&2 != 0 {
		k = b + 6
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	if l4 == 0 {
		goto t
	}
u:
	u = d + f - i
	if i < f {
		goto v
	}
	v = u
w:
	if l4 != 0 {
		goto x
	}
	w = u
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	goto e
f:
	o = B
	goto g
h:
	x = l2
	goto i
j:
	d = base.I32_wrap_i64(x)
	goto k
l:
	y = l1
	goto m
n:
	e = base.I32_wrap_i64(y)
	goto o
p:
	if l3 < g {
		goto z
	}
	z = g
A:
	if 0 <= l3 {
		goto B
	}
	f = 0
C:
	if base.B2i32(f <= e)|base.B2i32(d <= f) != 0 {
		goto r
	}
	goto q
z:
	z = l3
	goto A
B:
	f = base.I32_wrap_i64(z)
	goto C
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, b, e, d, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = d - e
	if f < e {
		goto D
	}
	h = e
E:
	q = 0
	if base.B2i32(p != 2147483647)|base.B2i32(q < h) == q {
		goto F
	}
	j = 0
	m.StepsLeft = c - 1
	F = Fn15604(m, b, h, p, j, j, j)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		i = h
		goto b
	}
a:
	m.StepsLeft = c
	return
D:
	h = d
	goto E
F:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if r&1 != 0 {
		goto G
	}
	s = r & 30
H:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	i = h
	goto b
G:
	s = 2
	goto H
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = L + (d - i)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(l)
	goto u
v:
	v = f
	goto w
x:
	w = v
	goto y
}
func Fn18194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, n, F, G, H, s, t, u, e, v, o, I, J, K, c, L int32
	var f, g, w, p, N, O, P, d, Q, R, S, T, U, V, x, W int32
	var y, X, z, h, i, A, Y, Z, j, aa, ab, k, B, ac, ad, C int32
	var D, ae, q, af, l, r int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	s = H + 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = n - 1
	if t < u {
		goto g
	}
h:
	r = 0
b:
	m.StepsLeft = b
	return r
g:
	e = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	if e < o {
		c = o
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if I <= e {
		c = o
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+e<<2)))
	c = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	if f < n {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l < u {
		e = l
		goto i
	}
	goto h
j:
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if g < p {
		d = p
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N <= g {
		d = p
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+g<<2)))
	d = P
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U != V {
		goto a
	}
	if s <= 0 {
		r = 1
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = 0
	h = z
	i = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if h < X {
		goto n
	}
	j = A
o:
	if h < W {
		goto p
	}
	k = A
q:
	if j == k {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != j {
		goto r
	}
f:
	if k == B {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != ad {
		goto a
	}
e:
	C = 1
	D = h + C
	if s != D {
		h = D
		i = i + 4
		goto m
	}
	r = C
	goto b
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = af + 1
	goto k
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	if q < n {
		g = q
		goto l
	}
	goto s
n:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	j = Z
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+i)))
	k = ab
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != ac {
		goto a
	}
	goto f
	goto f
}
func Fn18438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, t, e, f, g, h, n, i, o, j, p, u, q, v, w, x int32
	var d int32
	var c, r, s, k int64
	l = 0
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	if l < t {
		d = l
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+448))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+448)) = 1
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+200)) = r
	s = r
	j = 0
f:
	m.StepsLeft = a - 1
	p = Fn18439(m, l0, base.I32_wrap_i64(int64(uint64(s)>>32)), l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l1 <= 0 {
		d = p
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn18442(m, l0, p, int32(uint32(j)>>16), 1, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l1 == 1 {
		d = q
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn18442(m, l0, q, j&16191, 2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return w
a:
	m.StepsLeft = a
	return d
g:
	k = c - 4629700417037541376
	d = base.I32_wrap_i64(int64(uint64(k)>>43))&1040384 | base.I32_wrap_i64(int64(uint64(k)>>42))&8128 | int32(uint32(base.I32_wrap_i64(k))>>24)&63
	goto a
d:
	f = e - 1
	g = e<<3 + l0 + 192
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int64)(unsafe.Add(b, uint32(g)))
	h = base.I32_wrap_i64(c)
	if uint32(h-1174405120) <= 3221225471 {
		goto i
	}
	if int32(uint32(h)>>8)&3 <= l1 {
		goto g
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+448)) = f
	o = f - 1
	if o != -1 {
		f = o
		g = g - 8
		goto h
	}
	goto e
i:
	if 72057594037927935 < uint64(c) {
		i = 0
		goto c
	}
	if base.B2i32(c&4278190080 == 0) == 0 {
		i = 1
		goto c
	}
	if c == 0 {
		goto k
	}
	n = 2
l:
	i = n
c:
	if l1 < i {
		goto j
	}
	if c&-72057594037927936 != -144115188075855872 {
		s = c
		j = h
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 8750065
	*(*int32)(unsafe.Add(b, uint32(l3))) = 16
	m.StepsLeft = a
	return 0
k:
	n = 15
	goto l
b:
	m.StepsLeft = a
	return 0
}
func Fn18484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, A, B, C, c, n, g, o, D, E, F, G, H, p, I int32
	var J, q, d, r, K, s, L, e, N, t, O, i, P, Q, u, v int32
	var R, j, S, w, k, x, f, y, T, U, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae, af, ag int32
	_ = I
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= l {
		goto i
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto b
	}
	if 1 < uint32(l1-259) {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+668)))
	if B != 0 {
		goto f
	}
	C = m.G0
	c = C - 208
	m.G0 = c
	n = l0 + 368
	g = 0
	m.StepsLeft = b - 1
	o = Fn15942(m, c+4, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+32))
	F = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	G = Fn23706(m, E, F)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(G == 0) == 0 {
		goto j
	}
	p = l
k:
	m.StepsLeft = b - 1
	I = Fn15938(m, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	d = c + 4
	m.StepsLeft = b - 1
	r = Fn15835(m, q, p, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn15837(m, r, 8489457, r, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn15837(m, s, 8422481, s, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(e == t)|base.B2i32(t < O) != 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if d != 0 {
		goto l
	}
m:
	f = 0
g:
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(f == y)|base.B2i32(y < T) != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U < 2 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+669)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+670)) = uint8(W)
c:
	m.StepsLeft = b - 1
	Fn15818(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.G0 = c + 208
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+668)) = uint8(Y)
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if Z != 0 {
		goto b
	}
	switch l1 - 258 {
	case 0:
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	m.StepsLeft = b
	return
i:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = l1
	goto e
a:
	m.StepsLeft = b
	return
j:
	H = *(*int32)(unsafe.Add(a, uint32(n)+196))
	p = H
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < P {
		f = i
		goto g
	}
	if e != 0 {
		goto p
	}
	x = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	goto m
p:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if u&-268435456 == -536870912 {
		goto r
	}
	w = 0
	k = i
s:
	if c != 0 {
		goto t
	}
u:
	if k != 0 {
		f = k
		goto g
	}
	x = 17
	goto q
r:
	v = u & 268435455
	if v != 0 {
		goto v
	}
	j = 43373784
w:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	w = S
	k = j + 4
	goto s
v:
	R = *(*int32)(unsafe.Add(a, uint32(Q+20)+4))
	j = R + v<<2
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	h = Fn18348(m, l0+368, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto b
	}
	if h != 0 {
		goto x
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = 0
	goto b
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+670)))
	if ab == 0 {
		goto b
	}
	goto d
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+669)))
	if aa != 0 {
		goto d
	}
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn18588(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, z, d, A, p, B, q, C, f, D, r, s, E, t, F, g int32
	var u, v, G, h, i, j, k, H, w, l, I, J, K, L, N, O int32
	var P, Q, c, R, S, n, o, x, T, y, U, V, W, X, Y, Z int32
	_ = I
	e = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != p {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D != 6 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t != 0 {
		g = t
		goto d
	}
	F = *(*int32)(unsafe.Add(b, 12))
	w = 0
	l = F
h:
	if 157 <= uint32(l) {
		goto i
	}
	if l != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	P = Fn20273(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
k:
	m.StepsLeft = a - 1
	R = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = R
	n = 43760944
	o = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	if x == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	T = Fn23702(m, c, x)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		y = o
		goto e
	}
	n = n + 4
	o = o + 1
	goto l
a:
	m.StepsLeft = a
	return
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, h, j, 0, k, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	q = 1
	m.StepsLeft = a - 1
	Fn690(m, q, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = p
	i = e
	j = e
	k = e
	goto c
d:
	u = 16
	v = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	G = Fn23713(m, g+u)
	b = m.M
	a = m.StepsLeft
	if v == G {
		w = g
		l = v
		goto h
	}
	h = 9
	i = f
	j = 1
	k = u
	goto c
g:
	r = 1
	m.StepsLeft = a - 1
	s = Fn708(m, f, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto d
	}
	h = 9
	i = f
	j = r
	k = 16
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = 156
	m.StepsLeft = a - 1
	I = Fn4496(m, d+12, 0, 8481902, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn16616(m, 1, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4982(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto b
j:
	c = w + 16
	goto k
n:
	if 0 <= base.I32_extend16_s(y) {
		goto o
	}
	m.StepsLeft = a - 1
	Fn18589(m, c, l1, 8709347)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18589(m, c, l1, 8434278)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18589(m, c, l1, 8591415)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18589(m, c, l1, 8446873)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18589(m, c, l1, 8667800)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	goto n
m:
	y = 65535
	goto e
o:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8764210, 13, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, f, H, I, J, K, p, q, r, c, d, h, e, s, i, j int32
	var k, t, l, u, n, v, w, x, y, g, z, A, B, C, L, D int32
	var o, E, F int32
	G = m.G0
	f = G - 16
	m.G0 = f
	if uint32(l1) <= 23 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if H != 0 {
		goto c
	}
d:
	p = l0 + l1<<2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if q == 10000 {
		goto e
	}
	o = q
f:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = o + E
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = o
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+104)) = uint8(E)
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+128))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, l0, f+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	r = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = l0 + 136
	h = 10000
	e = 0
	s = -1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(d-4)))
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	t = base.B2i32(c < k) & base.B2i32(k < h)
	if t != 0 {
		goto i
	}
	l = h
j:
	u = base.B2i32(c < j) & base.B2i32(j < l)
	if u != 0 {
		goto k
	}
	n = l
l:
	v = base.B2i32(c < i) & base.B2i32(i < n)
	if v != 0 {
		goto m
	}
	w = n
n:
	if t != 0 {
		goto o
	}
	x = s
p:
	if u != 0 {
		goto q
	}
	y = x
r:
	if v != 0 {
		goto s
	}
	g = y
t:
	z = e + 3
	if z != 24 {
		d = d + 12
		h = w
		e = z
		s = g
		goto h
	}
	if g < 0 {
		D = c
		goto u
	}
	A = 1
	B = c + A
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(l0+128+g<<2))) = B
	C = r + A
	if C != 24 {
		r = C
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	D = L
u:
	o = D + 1
	goto f
i:
	l = k
	goto j
k:
	n = j
	goto l
m:
	w = i
	goto n
o:
	x = e
	goto p
q:
	y = e + 1
	goto r
s:
	g = e + 2
	goto t
}
func Fn19232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, c int32
	var w, x, y, z, A, B, C, D, E, F, d, G, H, I, J, K int32
	var L, N, O, P, Q, e, R, S, T, U, V, W, X, Y, Z, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g {
		goto a
	}
	if 23 < uint32(l1) {
		goto c
	}
	switch l1 - 5 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+56))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+64))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Z {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+8))
	if f < T {
		goto c
	}
	if f <= X {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+64))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(e < J)|base.B2i32(O < e) != 0 {
		goto c
	}
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+168))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+164))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, y)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(d <= 0)|base.B2i32(D < d) != 0 {
		goto c
	}
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+136))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+160))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, p, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(c <= 0)|base.B2i32(t < c) != 0 {
		goto c
	}
	goto a
b:
	m.StepsLeft = b
	return
}
func Fn19424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, x, y, z, c, n, g, o, A, B, C, D, E, p, F int32
	var G, q, e, d, H, I, J, K, i, L, N, r, s, O, j, P int32
	var t, k, u, f, v, Q, R, S, T, U, V, W, X, Y, h, Z int32
	var aa, ab, ac, ad int32
	_, _ = F, I
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= l {
		goto j
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto b
	}
	if 1 < uint32(l1-259) {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+689)))
	if y != 0 {
		goto f
	}
	z = m.G0
	c = z - 208
	m.G0 = c
	n = l0 + 476
	g = 0
	m.StepsLeft = b - 1
	o = Fn15942(m, c+4, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+32))
	C = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	D = Fn23706(m, B, C)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D == 0) == 0 {
		goto k
	}
	p = l
l:
	m.StepsLeft = b - 1
	F = Fn15938(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	e = c + 4
	m.StepsLeft = b - 1
	d = Fn15835(m, q, p, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn15837(m, d, 8658603, d, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K <= 0 {
		goto m
	}
	if d == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	Fn15818(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 208
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+689)) = uint8(V)
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	if W != 0 {
		goto b
	}
	switch l1 - 258 {
	case 0:
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	m.StepsLeft = b
	return
j:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = l1
	goto e
a:
	m.StepsLeft = b
	return
k:
	E = *(*int32)(unsafe.Add(a, uint32(n)+196))
	p = E
	goto l
m:
	if d == 0 {
		goto g
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if e != 0 {
		goto p
	}
q:
	f = 0
h:
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(f == v)|base.B2i32(v < Q) != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R < 2 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+690)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+691)) = uint8(T)
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < L {
		f = i
		goto h
	}
	if d != 0 {
		goto r
	}
	u = 1
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if r&-268435456 == -536870912 {
		goto t
	}
	t = 0
	k = i
u:
	if c != 0 {
		goto v
	}
w:
	if k != 0 {
		f = k
		goto h
	}
	u = 17
	goto s
t:
	s = r & 268435455
	if s != 0 {
		goto x
	}
	j = 43373784
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	t = P
	k = j + 4
	goto u
x:
	O = *(*int32)(unsafe.Add(a, uint32(N+20)+4))
	j = O + s<<2
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	h = Fn18348(m, l0+476, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+692)) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa <= 0 {
		goto b
	}
	if h != 0 {
		goto z
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+692)) = 0
	goto b
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+691)))
	if Y == 0 {
		goto b
	}
	goto d
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+690)))
	if X != 0 {
		goto d
	}
	goto b
z:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn19548(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, c, E, n, F, o, G, i, H, I, p, q, J, r, s int32
	var t, u, K, j, L, v, N, O, P, Q, R, d, k, g, f, S int32
	var T, U, e, V, W, w, X, Y, x, y, Z, l, aa, z, A, B int32
	var ab, ac, ad, ae, C, af, ag int32
	_, _ = V, af
	h = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	m.StepsLeft = b - 1
	Fn16610(m, h)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != n {
		goto d
	}
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, i, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		j = q
		goto c
	}
	r = 9
	s = i
	t = p
	u = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, r, t, 0, u, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	m.StepsLeft = b - 1
	N = Fn16676(m, c+12, j+16, L, c+76)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto h
	}
	R = m.G0
	d = R - 240
	m.G0 = d
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = k
	g = d + 120
	base.MemoryFill(m, g, k, int32(112))
	f = d + 232
	m.StepsLeft = b - 1
	S = Fn18936(m, c+12, g, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if U <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn15818(m, S)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	Fn15818(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = d + 240
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	C = 4
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	m.StepsLeft = b - 1
	af = Fn15607(m, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
d:
	o = 1
	m.StepsLeft = b - 1
	Fn690(m, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = n
	s = h
	t = h
	u = 0
	goto f
e:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = I
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn16616(m, P, 8926788)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = v
	goto k
i:
	e = d + 8
	base.MemoryFill(m, e, int32(0), int32(112))
	m.StepsLeft = b - 1
	V = Fn15843(m, g, 8493667, e, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = d + 236
	if f != 0 {
		goto l
	}
b:
	m.StepsLeft = b - 1
	Fn15818(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
l:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < X {
		goto b
	}
	if e != 0 {
		goto m
	}
	B = 1
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if x&-268435456 == -536870912 {
		goto o
	}
	z = 0
	A = 0
p:
	if w != 0 {
		goto q
	}
r:
	if A != 0 {
		goto b
	}
	B = 17
	goto n
o:
	y = x & 268435455
	if y != 0 {
		goto s
	}
	l = 43373784
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	z = aa
	A = l + 4
	goto p
s:
	Z = *(*int32)(unsafe.Add(a, uint32(Y+20)+4))
	l = Z + y<<2
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	goto r
}
func Fn19551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, v, k, w, l, x, g, y, z, n, o, A, p, q int32
	var r, s, B, h, C, i, D, E, F, G, d, H, I, J, K, e int32
	var L, t, N, j, O, P int32
	_ = O
	f = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	m.StepsLeft = b - 1
	Fn16610(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != k {
		goto d
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, g, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto b
	}
	p = g
	q = 9
	r = n
	s = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, q, r, 0, s, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11519572
	m.StepsLeft = b - 1
	D = Fn16676(m, c+8, h+16, C, c+72)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn18933(m, c+8, c+77, 3, c+72)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[103])) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < J {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(N)
	j = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b - 1
	O = Fn15607(m, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = f
	q = k
	r = f
	s = 0
	goto f
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = z
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn16616(m, F, 8926788)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = i
	goto c
i:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8591399)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = i
	goto c
j:
	base.MemoryCopy(m, t, c+77, d)
	goto k
}
func Fn19601(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, c, t, u, v, w, i, x, y, z, A, j, B, C, f int32
	var k, D, l, n, E, o, F, g, G, H, I, J, p, d, e, K int32
	var q, L, r, N, O int32
	_ = N
	h = 0
	s = m.G0
	c = s - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = h
	m.StepsLeft = b - 1
	Fn16610(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 216
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 220
	if v == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	x = Fn729(m, u, i, 8621603, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 2 <= uint32(z) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+216))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	k = f - 16
	m.StepsLeft = b - 1
	Fn16610(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if l == 0 {
		goto f
	}
	o = 12
	F = *(*int32)(unsafe.Add(a, uint32(c)+220))
	g = f - o
	m.StepsLeft = b - 1
	Fn19244(m, c+o, l, F, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[103])) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < I {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	d = Fn23713(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(L)
	r = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	m.StepsLeft = b - 1
	N = Fn15938(m, c+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = l0 + 16
	goto d
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A == 8 {
		goto k
	}
	j = 2
l:
	m.StepsLeft = b - 1
	Fn698(m, j, 8878263, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	j = 1
	goto l
f:
	n = 0
	m.StepsLeft = b - 1
	Fn4521(m, n, 8553925, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn16618(m, k, 8768209)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 2
	goto j
h:
	base.MemoryCopy(m, q, p, d)
	goto i
}
func Fn19702(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, t, u, h, v, i, w, e, x, y, j, k, z, l int32
	var n, o, p, A, f, B, C, D, E, F, G, H, I, J, K, q int32
	var L, N, O, P, Q, r, g, R, S, T, U int32
	_, _, _ = C, R, T
	d = 0
	s = m.G0
	c = s - 144
	m.G0 = c
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	m.StepsLeft = b - 1
	Fn16610(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto e
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn708(m, e, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto b
	}
	l = e
	n = 9
	o = j
	p = 4
g:
	m.StepsLeft = b - 1
	Fn691(m, n, o, 0, p, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	T = Fn15607(m, c+80)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = c + 144
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	C = Fn16676(m, c+80, f+16, B, c+76)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, _consts[103])) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < F {
		goto h
	}
	m.StepsLeft = b - 1
	Fn19338(m, c+12, c+80)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, _consts[103])) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < J {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn16677(m, c+12, c+76)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, _consts[103])) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if Q&64 != 0 {
		goto k
	}
	r = 262
l:
	g = r
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.StepsLeft = b - 1
	R = Fn15607(m, c+12)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
e:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = d
	n = h
	o = d
	p = 0
	goto g
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	f = y
	goto b
h:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8645233)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8569294)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 2
	goto d
j:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8918364)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 2
	goto d
k:
	r = 6
	goto l
}
func Fn19723(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, c, w, h, x, i, y, f, z, A, j, k, B, l, n int32
	var o, p, C, g, q, D, r, d, E, F, G, H, I, J, K, L int32
	var N, O, P, s, t, Q, R, u, S, T, U, V int32
	e = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	h = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != h {
		goto e
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn708(m, f, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		g = k
		goto c
	}
	l = f
	n = 9
	o = j
	p = 4
g:
	m.StepsLeft = a - 1
	Fn691(m, n, o, 0, p, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if 4096 <= uint32(q) {
		goto h
	}
	if q != 0 {
		goto i
	}
	r = 0
j:
	m.StepsLeft = a - 1
	d = Fn15858(m, r, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[103])) = F
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < G {
		goto k
	}
	m.StepsLeft = a - 1
	Fn15698(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[103])) = J
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < K {
		goto l
	}
	m.StepsLeft = a - 1
	N = Fn15693(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < P {
		goto m
	}
	t = N
n:
	m.StepsLeft = a - 1
	Q = Fn4559(m, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = Q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn15697(m, d, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn15692(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = e
	n = h
	o = e
	p = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	g = A
	goto c
h:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8639569, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	r = g + 16
	goto j
k:
	m.StepsLeft = a - 1
	Fn16612(m, 0, 8426574)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
l:
	m.StepsLeft = a - 1
	Fn16612(m, 0, 8426600)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
m:
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	t = s
	goto n
o:
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn757(m, l1, u, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, O, d, P, Q, e, p, R, S, T, U, V, W, X, q, r int32
	var Y, Z, aa, h, ab, f, ac, ad, s, t, u, v, w, x, ae, i int32
	var y, j, z, A, B, af, k, C, D, ag, ah, E, F, G, H, g int32
	var ai, aj, I, l, J, ak, al, n, c, am, K, L, N, an int32
	_, _ = W, ai
	o = 0
	if l2 == o {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d < P {
		goto e
	}
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	Q = m.G0
	e = Q - 16
	m.G0 = e
	p = 46126820
	R = *(*int32)(unsafe.Add(a, _consts[105]))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	if S != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if T == 0 {
		goto f
	}
g:
	V = *(*int32)(unsafe.Add(a, _consts[105]))
	if V != 0 {
		goto b
	}
	W = 46120644
	X = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = p
	*(*int32)(unsafe.Add(a, _consts[107])) = X
	*(*int32)(unsafe.Add(a, _consts[105])) = p
b:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	if r == q {
		goto h
	}
	h = r
i:
	ab = m.G0
	f = ab - 16
	m.G0 = f
	if 0 <= d {
		goto j
	}
k:
	s = 0
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	t = s + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+140))
	v = 12
	w = f + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+28))
	i = x * v
	y = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = y + 1
	if ae <= j {
		k = 0
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	A = 12
	B = i + A
	af = *(*int32)(unsafe.Add(a, uint32(z+i+A)))
	if af < 0 {
		i = B
		y = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	k = B + z
o:
	if k != 0 {
		goto p
	}
	D = 46126736
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ag != 0 {
		n = D
		goto c
	}
	ah = 2
	*(*uint16)(unsafe.Add(a, _consts[110])) = uint16(ah)
	*(*int32)(unsafe.Add(a, _consts[111])) = 11519572
	E = *(*int32)(unsafe.Add(a, _consts[112]))
	if E == 0 {
		goto q
	}
	G = E
r:
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	if H == 32 {
		goto s
	}
	I = G
	l = H
t:
	*(*int32)(unsafe.Add(a, _consts[113])) = l + 1
	J = I + l<<2
	*(*int32)(unsafe.Add(a, uint32(J+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 12919
u:
	ak = 1
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(ak)
	n = D
c:
	m.G0 = f + 16
	c = n
v:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d + 1
	if l1 != 0 {
		goto w
	}
x:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if N&17 != 0 {
		goto a
	}
	if N&2 != 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b
	return an
f:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(U)
	goto g
h:
	m.StepsLeft = b - 1
	Y = Fn19951(m, e+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto z
	}
	if Y == 0 {
		c = o
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[108]))
	h = aa
	goto i
z:
	m.StepsLeft = b
	return 0
j:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+140))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if d < ad {
		s = d
		goto l
	}
	goto k
A:
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = al
	goto c
p:
	C = t - 1
	if 0 < C {
		t = C
		goto m
	}
	goto A
q:
	F = 62909756
	*(*int32)(unsafe.Add(a, _consts[112])) = F
	G = F
	goto r
s:
	m.StepsLeft = b - 1
	g = Fn23727(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto u
	}
	ai = 62909748
	aj = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, _consts[112])) = g
	I = g
	l = 0
	goto t
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if K < 0 {
		goto B
	}
	L = K >> 5
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto x
B:
	L = am
	goto C
y:
	m.StepsLeft = b
	return c + 6
}
func Fn19967(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, f, g, s, d, t, u, v, w, h, e, x int32
	var y, z, A, B, C, i, j, D, E, k, l, F, G, n, H, I int32
	var J, K, L, N, O, P int32
	var Q, R, S int64
	o = m.G0
	c = o - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn16610(m, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto e
	}
	f = 0
	g = c + 8
	if g == f {
		e = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s <= 0 {
		goto f
	}
	h = f
g:
	e = h
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[103])) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < y {
		goto h
	}
	m.StepsLeft = b - 1
	A = Fn15693(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < C {
		goto i
	}
	j = A
j:
	m.StepsLeft = b - 1
	D = Fn4559(m, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c + 8
	m.StepsLeft = b - 1
	l = Fn15696(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	n = Fn16606(m, l, G, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn755(m, l1, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	d = Fn15493(m, 36)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	Q = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	m.StepsLeft = b - 1
	v = Fn19958(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	h = d
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	e = 0
	goto c
h:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8479166)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = i
	goto j
m:
	m.StepsLeft = b - 1
	Fn15692(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[103])) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4616(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8479210)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	goto m
}
func Fn20090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, c, A, j, B, k, C, g, D, l, n, E, F, o, p int32
	var q, r, G, H, s, I, h, t, J, u, v, K, L, i, N, O int32
	var P, Q, w, d, e, R, x, S, y, T, U int32
	_ = T
	f = 0
	z = m.G0
	c = z - 208
	m.G0 = c
	m.StepsLeft = b - 1
	Fn16610(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != j {
		goto d
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	E = Fn715(m, g, c+204, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	o = g
	p = 9
	q = n
g:
	r = 0
	m.StepsLeft = b - 1
	Fn691(m, p, q, r, r, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 208
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if 2 <= uint32(s) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = h - 40
	m.StepsLeft = b - 1
	Fn16610(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h-32)))
	if u == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+204))
	i = h - 36
	m.StepsLeft = b - 1
	Fn18352(m, c, u, L, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[103])) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < P {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d = Fn23713(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	x = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d+x))) = uint8(S)
	y = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b - 1
	T = Fn15938(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+204))
	s = H
	goto c
d:
	k = 1
	m.StepsLeft = b - 1
	Fn690(m, k, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = f
	p = j
	q = f
	goto g
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l
	s = l
	goto c
h:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8878263, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	v = 0
	m.StepsLeft = b - 1
	Fn4521(m, v, 8529277, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn16618(m, t, 8768209)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = 2
	goto m
k:
	base.MemoryCopy(m, x, w, d)
	goto l
}
func Fn20215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, s, t, j, c, k, I, l, u, J, v, K, n, L int32
	var N, O, P, Q, o, p, R, q, w, d, x, y, z, e, A, S int32
	var T, B, f, g, C, U, V, W, X, Y, Z, D, aa, ab, h, ac int32
	var r, i, E, ad, ae, af, ag int32
	var ah int64
	_ = ah
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto d
	}
	if l1 <= 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if s < 0 {
		goto i
	}
	t = s >> 5
j:
	if t <= l1 {
		goto k
	}
	j = l0 + 24
	c = l1
	k = l1 << 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if l < 0 {
		goto m
	}
	u = l >> 5
n:
	if uint32(c) < uint32(u) {
		goto o
	}
	n = 65535
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	N = Fn16584(m, L, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = c
		goto e
	}
	if n&64512 == 55296 {
		goto q
	}
r:
	B = c - 1
	if B != 0 {
		c = B
		k = k - 2
		goto l
	}
	f = 0
e:
	if l1 <= f {
		goto s
	}
	g = f
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, C, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ah = Fn16557(m, X, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Z {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m.StepsLeft = b - 1
	h = m.T0[ab].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == g {
		goto u
	}
	if l1 < h {
		goto v
	}
	r = h
w:
	if h < l1 {
		g = r
		goto t
	}
	i = r
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, E, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
d:
	goto g
h:
	i = l1
	goto c
i:
	t = H
	goto j
k:
	i = l1
	goto c
m:
	u = I
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l&2 != 0 {
		goto x
	}
	v = J
y:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(v+k))))
	n = K
	goto p
x:
	v = l0 + 30
	goto y
a:
	m.StepsLeft = b
	return
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if o < 0 {
		goto z
	}
	p = o >> 5
A:
	if uint32(p) <= uint32(c) {
		e = 65535
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if o&2 != 0 {
		goto B
	}
	q = R
C:
	w = q + c<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if d&63488 != 55296 {
		e = d
		goto b
	}
	if d&1024 == 0 {
		goto D
	}
	if c <= 0 {
		e = d
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if z&64512 != 55296 {
		e = d
		goto b
	}
	e = d + z<<10 - 56613888
b:
	A = e
E:
	m.StepsLeft = b - 1
	S = Fn16584(m, P, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = c
		goto e
	}
	goto r
z:
	p = Q
	goto A
B:
	q = l0 + 30
	goto C
D:
	x = c + 1
	if x == p {
		e = d
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q+x<<1))))
	if y&64512 != 56320 {
		e = d
		goto b
	}
	A = d<<10 + y - 56613888
	goto E
s:
	i = l1
	goto c
v:
	r = g
	goto w
}
func Fn20359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn20360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn20367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, b, f, g, c, h, i, j int32
	if uint32(l0-9400) <= 270 {
		goto a
	}
	if uint32(l0-9964) <= 375 {
		goto b
	}
	j = 0
c:
	return j
a:
	switch l0 - 9408 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if uint32(l0-9541) <= 5 {
		goto f
	}
	if l0 == 9660 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[120]))))
	if 57344 < uint32(b) {
		goto h
	}
	f = b
i:
	if 61440 < uint32(b) {
		goto j
	}
	g = f
k:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127479
	return 127482
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127466
	return 127480
f:
	d = l0 << 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))))
	return l + e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 35
	return 8419
h:
	f = b | 983040
	goto i
j:
	g = b | 65536
	goto k
b:
	if l0 == 10064 {
		goto l
	}
	if uint32(l0-10150) <= 8 {
		goto m
	}
	if l0 != 10288 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	return 8419
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127471
	return 127477
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 10101
	return 8419
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[121]))))
	if 57344 < uint32(c) {
		goto p
	}
	h = c
q:
	if 61440 < uint32(c) {
		goto r
	}
	i = h
s:
	j = i
	goto c
n:
	if l0 != 10231 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127482
	return 127480
p:
	h = c | 983040
	goto q
r:
	i = c | 65536
	goto s
}
func Fn20421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, E, q, e, b, c, r, f, g, s, h, i, t, u, v int32
	var F, w, j, x, y, z, A, B, C, k, D, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + E
	e = q - 1
	b = p
	c = l2
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(o) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto d
	}
	if base.B2i32(b != e)|base.B2i32(uint32(o) <= uint32(c)) == 0 {
		goto e
	}
	C = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (C - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = D
	goto a
d:
	r = b + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = f & 255
	if 0 <= f {
		goto g
	}
	s = -1
	if base.B2i32(g == 128)|base.B2i32(uint32(g-254) < 2) != 0 {
		D = s
		goto b
	}
	h = b + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 189 < uint32((i-65)&255) {
		goto h
	}
	if uint32(f) < 4294967239 {
		goto i
	}
	if uint32(i) < 161 {
		w = 0
		goto j
	}
	t = 44090256
	u = 188
	v = -37734
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v+(t+u*g+i<<1)))))
	w = F
j:
	j = w & 65535
	if j != 0 {
		goto l
	}
	x = r
m:
	if f == -55 {
		goto n
	}
	y = h
o:
	if j != 0 {
		goto p
	}
	z = -1
q:
	l = y
	n = z
	goto a
g:
	D = g
	goto b
h:
	l = h
	n = s
	goto a
i:
	t = 44063648
	u = 380
	v = -49150
	goto k
l:
	x = h
	goto m
n:
	y = x
	goto o
p:
	z = j
	goto q
e:
	A = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if A < 0 {
		goto r
	}
	B = A & 255
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c + 4
	k = q
	goto f
r:
	B = -1
	goto s
}
func Fn20681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, c, l, n, I, h, J, K, o, p, L, i, q, j, r int32
	var s, t, N, u, v, w, x, y, z, A, O, P, e, Q, B, f int32
	var R, C, D, E, F, G, S, T, U, V, W, k, g int32
	d = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, h, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto e
	}
	u = h
	v = o
	w = 4
h:
	x = 9
	y = u
	z = w
	A = v
i:
	m.StepsLeft = b - 1
	Fn691(m, x, A, 0, z, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	B = -2
	m.StepsLeft = b - 1
	f = Fn20612(m, e, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		g = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	E = 1
	F = C + E
	if base.B2i32(47 <= uint32(F))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(136339844497535))>>(uint(base.I64_extend_i32_u(F))%64)))&E == D) == D {
		goto k
	}
	G = base.B2i32(uint32(C-79) < 3)
l:
	if G != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, c+16, 5, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= k {
		goto o
	}
	g = k
d:
	if g == -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	e = P
	goto c
f:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		x = n
		y = d
		z = d
		A = d
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 1 {
		e = d
		goto c
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto p
	}
	if r == 1 {
		e = d
		goto c
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn708(m, j, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	u = j
	v = s
	w = 5
	goto h
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	i = K
	goto e
j:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
k:
	G = 1
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn4525(m, 8649444, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = B
	goto d
n:
	g = -1
	goto d
}
func Fn20760(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, i, z, d, T, U, V, A, B, W, X, C, Y, r, e int32
	var s, Z, D, j, t, aa, ab, k, u, ac, ad, l, E, f, F, G int32
	var ae, v, w, H, af, g, I, ag, J, n, ah, h, ai, K, L, x int32
	var y, N, O, aj, ak, P, o, Q, p, R, al, q, am, an, ao, ap int32
	var aq, ar, as, at, au int32
	_ = at
	S = m.G0
	c = S - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = i - 56
	m.StepsLeft = b - 1
	d = Fn20708(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto h
	}
	A = i - 36
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto i
	}
	C = B
j:
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(Y+C*12+4)))
	if uint32(e) < uint32(r) {
		goto k
	}
	s = e
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = Z & 4
	if D != 0 {
		goto m
	}
	k = e
	u = e*24 + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+u))))
	if ad != 0 {
		l = k
		goto f
	}
	k = k + 1
	u = u + 24
	goto n
b:
	m.StepsLeft = b
	return
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn20722(m, d, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	C = X
	goto j
d:
	if f == 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 12 {
		goto p
	}
	v = F
	w = f
q:
	if v&255 == 10 {
		goto r
	}
	g = w
	I = v
s:
	if I&255 != 8 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if ag&4 != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if n != h {
		goto u
	}
	q = J
v:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto a
k:
	s = r
	goto l
c:
	f = 0
	goto d
f:
	if uint32(r) <= uint32(l) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != 0 {
		goto w
	}
	f = E + l*24
	goto d
m:
	j = e
	t = e<<4 | 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+t))))
	if ab != 0 {
		l = j
		goto f
	}
	j = j + 1
	t = t + 16
	goto x
w:
	f = E + l<<4
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	v = ae
	w = G
	goto q
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	aq = *(*int32)(unsafe.Add(a, uint32(i-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	m.StepsLeft = b - 1
	at = Fn738(m, l1, as, 2, c, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	g = H + 8
	I = af
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ai&1 != 0 {
		goto y
	}
	P = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(o == h)
	if o == h {
		p = Q
		goto e
	}
	if o != 0 {
		P = o
		goto z
	}
	p = Q
e:
	R = p
A:
	if R == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	q = al
	goto v
y:
	K = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if K == 0 {
		goto B
	}
	L = K + 1
	x = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = L - 1
	N = 0
	O = base.B2i32(y != N)
	if y == N {
		p = O
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	if ak != h {
		L = y
		x = x + 4
		goto C
	}
	p = O
	goto e
B:
	R = 0
	goto A
}
func Fn20963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, i, f, j, y, z, k, A, g, l, B, h, C int32
	var D, n, E, F, G, d, H, I, o, p, q, r, s, J, K, L int32
	var N, O, t, P, e, Q, u, R int32
	_ = N
	v = m.G0
	c = v - 8208
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 4152
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		g = j
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn20939(m, i-4168)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		g = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4525(m, 8391195, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	l = g + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if B != 47 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn23547(m, l, c+4112, 4095)
	a = m.M
	b = m.StepsLeft
	d = G
f:
	if d == -1 {
		goto g
	}
	t = c + 4112
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(P)
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(R)
	goto b
e:
	h = 0
	m.StepsLeft = b - 1
	C = Fn1450(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn23547(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn23443(m, n, 2, 8394298, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[122]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[123]))
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p == 0 {
		goto j
	}
	r = p
k:
	if uint32(o) <= 76 {
		goto l
	}
	s = 0
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[124]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn23601(m, J+44714472, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	N = Fn545(m, H, 0, 8519676, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 62910020
	*(*int32)(unsafe.Add(a, _consts[13])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn21180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, s, t, e, l, u, v, w, n, x, d, y, o, h, z int32
	var A, B, C, p, i, f, g, D, E, q, F, G, r, c int32
	var H, I, J, K, L, N, O, P, Q, R int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(j) < uint32(k+1) {
		goto c
	}
	n = k
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x | 2
	d = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 1
	h = int32(uint32(d-o) >> (uint(o) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y+h*z, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = p + i*h
	g = p + d*i
	if i == 32 {
		goto f
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	d = h
	goto e
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = t * j
	m.StepsLeft = b - 1
	l = Fn5035(m, s, 2, e, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if e != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v << 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = w
	goto d
b:
	m.StepsLeft = b
	return
h:
	base.MemoryFill(m, e+l, int32(0), e)
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = E & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	if F != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = G + r*d
	if r == 32 {
		goto m
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b
	return
a:
	goto j
f:
	H = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q | 1
	goto l
m:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b
	return
}
func Fn21315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, i, r, s, g, h, t, u, v, w, e int32
	var x, y, j, k, z, A, B, C, D, E, F, G, H, I, f, J int32
	var K, L, N, O, P, Q, R, l, S int32
	_ = z
	n = m.G0
	c = n - 80
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	d = l0 + 32
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn4552(m, 46128900, d, 5)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = s
g:
	if g != 0 {
		goto h
	}
	h = 8911162
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	v = Fn4498(m, 0, 8522262, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if x != 2 {
		goto l
	}
	j = c - -64
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	z = Fn737(m, j, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn813(m, B, C, 8710211, 7, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn814(m, E, F, 8724996, 4, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	f = c + 48
	m.StepsLeft = b - 1
	Fn756(m, f, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn753(m, f, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn808(m, k, L, 8566331, 9, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn548(m, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	l = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	d = l1 + 8
	goto e
f:
	g = 0
	goto g
h:
	h = g
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	t = Fn4498(m, 0, 8519606, c+32)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8831035, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, E, b, c, w, x, y, z, A, d, F, G, H, B, C, D int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	f = e & 255
	if 0 <= e {
		b = f
		c = l1
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = l1 + 1
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = l1 + 2
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				l = k&127 | j<<7
				if 0 <= k {
					b = l
					c = l1 + 3
				} else {
					n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					o = n&127 | l<<7
					if 0 <= n {
						b = o
						c = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						q = p&127 | o<<7
						if 0 <= p {
							b = q
							c = l1 + 5
						} else {
							r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							s = r&127 | q<<7
							if 0 <= r {
								b = s
								c = l1 + 6
							} else {
								t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								u = 7
								v = t&127 | s<<(uint(u)%32)
								if 0 <= t {
									b = v
									c = l1 + u
								} else {
									E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									b = E&127 | v<<7
									c = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	w = c + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(x) {
		y = 4
		z = b - l1 + w
		if uint32(z) <= uint32(y) {
			A = y
		} else {
			A = z
		}
		D = A
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		G = *(*int32)(unsafe.Add(a, uint32(F)+40))
		H = base.I32_rem_u_s(b-d, G-4)
		B = d + H
		if uint32(x) < uint32(B) {
			C = d
		} else {
			C = B
		}
		D = w - l1 + C + 4
	}
	return D & 65535
}
func Fn21714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, t, G, H, j, c, I, u, v, w, k, l, J, e int32
	var x, K, y, L, z, A, g, N, B, h, n, o, p, O, C int32
	var q, D, P, Q, R, r, i, s, E int64
	F = m.G0
	f = F - 16
	m.G0 = f
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	d = 2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < l1 {
		d = d << 1
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[127]))
	if t != 0 {
		goto e
	}
f:
	j = d*60 + 16
	m.StepsLeft = a - 1
	c = Fn21363(m, base.I64_extend_i32_u(j))
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = u
	o = 7
	p = u
	s = q
c:
	m.StepsLeft = a - 1
	Fn21672(m, p)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	C = o
	E = s
i:
	*(*int64)(unsafe.Add(b, uint32(l2))) = E
	m.G0 = f + 16
	m.StepsLeft = a
	return C
g:
	if j != 0 {
		goto j
	}
k:
	v = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v + d*56
	if l1 <= w {
		h = 0
		n = 1
		i = q
		goto b
	}
	k = 1
	l = 0
	D = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = J + l
	m.StepsLeft = a - 1
	x = Fn21787(m, l0, e, l0+48, D)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	A = x
n:
	R = *(*int64)(unsafe.Add(b, uint32(e+8)))
	o = A
	p = c
	s = R
	goto c
e:
	m.StepsLeft = a - 1
	G = m.T0[t].(func(*base.Module, int32) int32)(m, 100)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	goto f
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, c, int32(0), j)
	goto k
b:
	if n != 0 {
		C = h
		E = i
		goto i
	}
	o = h
	p = c
	s = i
	goto c
o:
	h = g
	n = B
	i = r
	goto b
p:
	m.StepsLeft = a - 1
	g = Fn21786(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(z)))
	B = base.B2i32(g == 0)
	if l1 <= k {
		h = g
		n = B
		i = r
		goto b
	}
	if g == 0 {
		k = k + 1
		l = l + 56
		D = r
		goto l
	}
	goto o
m:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 0
	m.StepsLeft = a - 1
	y = Fn21788(m, e, f+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = e + 8
	P = *(*int64)(unsafe.Add(b, uint32(f)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(z))) = P + Q
	if y == 0 {
		goto p
	}
	A = y
	goto n
}
func Fn21821(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, e, j, k, l, n, o, p, q, r, s, t, f, u, c int32
	var d, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L int32
	var g int64
	_, _, _, _ = o, q, G, I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = i - 8
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	if 2 <= uint64(g) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	if j != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
l:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(e))) = g - 1
	goto l
j:
	k = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 46129364
		p = *(*int32)(unsafe.Add(a, _consts[130]))
		*(*int32)(unsafe.Add(a, _consts[130])) = p - l
		q = 46129400
		r = *(*int32)(unsafe.Add(a, _consts[131]))
		*(*int32)(unsafe.Add(a, _consts[131])) = r - 1
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(v) <= uint32(c) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(w) <= uint32(c) {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(y) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
c:
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	if C != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn21357(m, d, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
n:
	D = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 46129364
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = H - E
	I = 46129400
	J = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = J - 1
	goto o
}
func Fn21855(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, b, i, j, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L int32
	var f, N int64
	_, _, _ = n, B, D
	g = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(N)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	m.StepsLeft = c - 1
	n = Fn21819(m, b, g)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn21481(m, J, d, K, 0, 14118)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(q) <= uint32(d) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(r) <= uint32(d) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(d) < uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn21483(m, H)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
c:
	x = *(*int32)(unsafe.Add(a, _consts[128]))
	if x != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = c - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if v == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn21357(m, e, d)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	goto b
h:
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = c - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 46129364
	C = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = C - z
	D = 46129400
	E = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = E - 1
	goto i
}
func Fn21886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, q, r, s, t, i, u, v, w, d, x, y, z, A, B int32
	var e, C, D, E, f, F, G, H, I, g, c, J int32
	var j, k, l, n, o, K int64
	_ = D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if p == 3 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[128]))
	if s != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	g = H
g:
	if g == 0 {
		goto a
	}
	c = g
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	J = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	q = Fn21377(m, h, 16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = q
		goto g
	}
b:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	i = m.T0[t].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	if uint32(v) <= 15 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[136]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[130])))
	l = base.I64_extend_i32_s(i)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[130]))
	e = z + B
	*(*int32)(unsafe.Add(a, _consts[130])) = e
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	if uint32(C) < uint32(e) {
		goto k
	}
l:
	D = 46129400
	E = *(*int32)(unsafe.Add(a, _consts[131]))
	f = E + 1
	*(*int32)(unsafe.Add(a, _consts[131])) = f
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(f) <= uint32(F) {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = f
	c = d
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[135])) = 16
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[137])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[140]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[138])) = e
	goto l
}
func Fn21964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, j, q, r, s, t, u, e, k, v, l, n, w, d, x int32
	var g, y, z, A, B, f, o, h, C, D, E, F, G, H, i, I int32
	_ = z
	p = m.G0
	c = p - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto c
	}
	e = j
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if k == 0 {
		goto e
	}
	n = k - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(n)
	w = *(*int32)(unsafe.Add(a, uint32(l0+n&255<<2)+132))
	d = w
f:
	if l1 <= 1 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)+108))
	y = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if y <= g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = g + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)+104))
	f = B + g*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = 146
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o != 0 {
		goto k
	}
	h = l0
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h)+27)))
	D = C | 2
	*(*uint16)(unsafe.Add(a, uint32(h)+27)) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F+l2<<4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn21944(m, l0, 8787311, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(i) {
		goto b
	}
	I = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2)+132)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	t = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto d
m:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	s = r | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(s)
	goto n
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	d = l
	goto f
g:
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8805929, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	z = Fn21529(m, e, 146, l1, d, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	h = o
	goto l
}
func Fn21981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, c, d, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, i, E, j, F, f, G, e, H, k, I, J int32
	var K, L, g int32
	_, _ = y, A
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if h&1 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(n) <= uint32(c) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
c:
	if l3 != 0 {
		goto i
	}
	f = l2
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn21377(m, G, 16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	if e == 0 {
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	L = K | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = 1
f:
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	l = h & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(l)
	goto c
d:
	u = *(*int32)(unsafe.Add(a, _consts[128]))
	if u != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn21357(m, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	v = *(*int32)(unsafe.Add(a, _consts[129]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 46129364
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = z - w
	A = 46129400
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = B - 1
	goto m
i:
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn21965(m, E, l2, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		g = i
		goto f
	}
	f = j
	goto j
k:
	k = 0
	if f == k {
		g = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn21759(m, I, f, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn22253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, o, p, q, r, b, h, s, t, u, v, w, x, i, y int32
	var j, k, z, A, e, l, B, C, D, E, F, G, f, n, H, I int32
	var J, K, L int32
	var N, O, P, Q, R int64
	_, _ = D, J
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	if 0 <= o {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = r
f:
	if b == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if base.B2i32(int64(1)<<(uint(N)%64)&-6148914691236517206 == 0) == 0 {
		goto g
	}
	if h != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	n = f & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(n)
	if f&18 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if H&32 != 0 {
		goto a
	}
	I = n | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	m.StepsLeft = c - 1
	J = Fn21479(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
c:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	p = Fn21498(m, l0, 40)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		b = p
		goto f
	}
b:
	m.StepsLeft = c
	return
g:
	if h == 0 {
		goto a
	}
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(v+w*20-4)))
	m.StepsLeft = c - 1
	i = Fn21687(m, b, d, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = 0
	if t != 0 {
		goto i
	}
	k = base.B2i32(i <= j)
j:
	if k == 0 {
		goto k
	}
	goto c
i:
	k = base.B2i32(j <= i)
	goto j
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 != 0 {
		goto l
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	l = e & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if B&32 != 0 {
		goto a
	}
	C = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	m.StepsLeft = c - 1
	D = Fn21479(m, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = c
	return
l:
	m.StepsLeft = c - 1
	Fn21419(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn22287(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var x, b, c, d, k, l, n, o, p, q, r, s, t, u, v int32
	var w int64
	var e, f, y, z, A, B, C, g, h, D, E, F, G, H, i, j float64
	var I, J, K, L, N float64
	x = m.G0
	b = x - 32
	if uint64(l1-4503599627370496) <= 18437736874454810624 {
		w = base.I64_rem_s(l1, int64(16384))
		e = base.F64_convert_i64_s(l1 - w)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(f, e)
		c = b + 16
		d = b + 24
		k = base.F64_gt(base.F64_abs(f), base.F64_abs(e))
		if k != 0 {
			l = c
		} else {
			l = d
		}
		y = *(*float64)(unsafe.Add(a, uint32(l)))
		z = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if k != 0 {
			n = d
		} else {
			n = c
		}
		A = *(*float64)(unsafe.Add(a, uint32(n)))
		B = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(z, base.F64_add(A, base.F64_sub(y, B)))
		C = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = C
		g = base.F64_convert_i64_s(w)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(h, g)
		o = base.F64_gt(base.F64_abs(h), base.F64_abs(g))
		if o != 0 {
			p = c
		} else {
			p = d
		}
		D = *(*float64)(unsafe.Add(a, uint32(p)))
		E = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if o != 0 {
			q = d
		} else {
			q = c
		}
		F = *(*float64)(unsafe.Add(a, uint32(q)))
		G = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(E, base.F64_add(F, base.F64_sub(D, G)))
		H = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = H
		return
	}
	i = base.F64_convert_i64_s(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(j, i)
	r = b + 16
	s = b + 24
	t = base.F64_gt(base.F64_abs(j), base.F64_abs(i))
	if t != 0 {
		u = r
	} else {
		u = s
	}
	I = *(*float64)(unsafe.Add(a, uint32(u)))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		v = s
	} else {
		v = r
	}
	K = *(*float64)(unsafe.Add(a, uint32(v)))
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(J, base.F64_add(K, base.F64_sub(I, L)))
	N = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	return
}
func Fn22318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, v, w, h, x, d, e, f, n, o, y, p, q, r, z int32
	var i, j, k, s, A, B, t, u, l, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _ = G, I
	if l1 == 186 {
		goto c
	}
	g = l3 + 1
	m.StepsLeft = a - 1
	c = Fn21363(m, base.I64_extend_i32_s(g))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[141]))))
	if x < 0 {
		goto i
	}
j:
	if l4 == 0 {
		goto k
	}
	i = c
	j = l4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if k == s {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[142]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[142]))))
	t = A - B
	if t != 0 {
		l = t
		goto b
	}
n:
	u = 1
	i = i + u
	j = j + u
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn21483(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 7
e:
	base.MemoryFill(m, c, int32(0), g)
	goto f
g:
	base.MemoryCopy(m, c, l2, l3)
	goto h
i:
	if h == 91 {
		goto o
	}
	d = h
p:
	e = 1
	f = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e+c))))
	if d == n {
		goto r
	}
	p = n
	q = e
s:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	r = 1
	e = q + r
	f = f + r
	goto q
o:
	d = 93
	goto p
t:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(z)
	goto j
r:
	o = e + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
	if d != y {
		goto t
	}
	p = d
	q = o
	goto s
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = l
	C = *(*int32)(unsafe.Add(b, _consts[128]))
	if C != 0 {
		goto u
	}
v:
	K = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	l = 1
	goto b
m:
	if k != 0 {
		goto n
	}
	l = 0
	goto b
u:
	D = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 46129364
	H = *(*int32)(unsafe.Add(b, _consts[130]))
	*(*int32)(unsafe.Add(b, _consts[130])) = H - E
	I = 46129400
	J = *(*int32)(unsafe.Add(b, _consts[131]))
	*(*int32)(unsafe.Add(b, _consts[131])) = J - 1
	goto v
}
func Fn22321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, o, p, u, v, w, x, i, c, k, y, z, q, f, A int32
	var B, C, D, r, E, F, G, g, s, H, I, l, J, h, K int32
	var t, L, N, d int64
	var n float64
	_, _ = D, F
	j = 0
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == j {
		i = j
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	p = 514
	if o&p != p {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if u != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = v
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if k&36 != 0 {
		goto f
	}
	if k&8 != 0 {
		goto g
	}
	if k&18 == 0 {
		d = t
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		d = t
		goto a
	}
	z = m.G0
	q = 16
	f = z - q
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	D = Fn21510(m, A, f+8, B, C)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + q
	d = N
a:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn21418(m, E, i, -1, r, -1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	g = base.I32_wrap_i64(d)
	if g != 0 {
		goto h
	}
	s = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if I&1 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
d:
	if o&1 != 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn21370(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = w
		goto c
	}
e:
	m.StepsLeft = b
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	d = L
	goto a
g:
	n = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(n, float64(-9.223372036854775e+18)) != 0 {
		goto l
	}
	if base.F64_gt(n, float64(9.223372036854775e+18)) != 0 {
		goto m
	}
	d = base.I64_trunc_sat_f64_s(n)
	goto a
l:
	d = int64(-9223372036854775807 - 1)
	goto a
m:
	d = 9223372036854775807
	goto a
h:
	s = g
	goto i
j:
	switch g - 100 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if g == 516 {
		h = 8861953
		goto b
	}
	l = g & 255
	if base.B2i32(28 < uint32(l))|int32(1)<<(uint(l)%32)&21037060 != 0 {
		h = 8532413
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[143])))
	h = J
b:
	m.StepsLeft = b - 1
	Fn21481(m, l0, h, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	goto k
o:
	h = 8703569
	goto b
n:
	h = 8703313
	goto b
}
func Fn22504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, c, p, q, r, s, t, u, v, e, i, w, x, d, y int32
	var j, z, A, B, k, l, C, f, g, D, E, F, n, G, H, I int32
	var J, K, L, N int32
	_ = J
	h = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	p = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if p != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[146]))
	r = *(*int32)(unsafe.Add(a, _consts[147]))
	if q|r&8 == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	u = Fn723(m, t, 9009479, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if i == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	d = Fn22503(m, e, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	if k != 0 {
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn3214(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = l
	f = l
c:
	m.StepsLeft = b - 1
	g = Fn3211(m, d+16, 8797458, 8, 0, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	if g == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn3195(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn3171(m, g, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	L = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
f:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if s&8 != 0 {
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if w == 47 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn23721(m, e+16, 8961404)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	A = Fn101(m, j, 8421123, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
}
func Fn22564(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, f, n, o, d, g, p, h, q, r, s, t, u int32
	var i, v, w, x, y, e, z, A, B, C, D, E, F, G, H, I int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(f)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	d = f - o
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+200))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, _consts[151]))
	h = 0
	m.StepsLeft = a - 1
	q = Fn545(m, p, h, 8459427, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	t = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	v = *(*int32)(unsafe.Add(b, uint32(i)+200))
	w = *(*int32)(unsafe.Add(b, uint32(i)+196))
	m.StepsLeft = a - 1
	Fn746(m, l1, 8634038, 4, v, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(y)+192))
	switch e - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	switch e - 16 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	G = Fn4498(m, 0, 8968796, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn744(m, l1, 8681182, 9, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8943560)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8922343)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8856761)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8943868)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8925080)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8954146)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8681182, 9, 8928544)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22582(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, t, u, v, i, w, x, g, j, y, k, z, A, e, B int32
	var C, D, l, E, F, G, n, H, I, f, J, h, K, o, p, L int32
	var N, O, P, Q, R, q, S, T, U, V, W, r, X, Y, Z, aa int32
	var ab int32
	var s, ac, ad int64
	_, _, _, _, _, _, _ = z, E, J, L, Q, V, Y
	d = m.G0
	c = d + -64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d + -8
	m.StepsLeft = b - 1
	u = Fn728(m, t, 8848767, d+-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = i - x
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	C = Fn22471(m, e+16, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	n = 16
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = m.G0
	f = I - n
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	s = 1000000000
	m.StepsLeft = b - 1
	J = Fn23525(m, 0, s, f+8)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = base.I64_div_u_s(ac, s)
	m.G0 = f + 16
	m.StepsLeft = b - 1
	h = Fn22484(m, G, e+n, H, 8799473, 2, d+-4, base.I32_wrap_i64(ad))
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != S {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn22643(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	V = Fn22645(m, U, d+-4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	X = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Y = Fn545(m, X, 0, 8524179, d+-32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4982(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	k = 0
	m.StepsLeft = b - 1
	z = Fn545(m, y, k, 8459427, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, _consts[151]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn545(m, D, l, 8394885, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Q = Fn545(m, o, 0, 8756781, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	L = Fn545(m, o, 0, 8521395, d+-48)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4982(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto g
}
func Fn22908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, o, p, q, r, i, s, t, u, v, w, x, y, z, A int32
	var B, j, C, D, f, E, k, l, d, n, F, g, G, H, I, J int32
	var K, h int32
	_, _, _, _ = q, v, A, J
	e = m.G0
	c = e + -64
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i&16 != 0 {
		goto f
	}
	if i&512 != 0 {
		goto g
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 2737 {
		h = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	if base.B2i32(E == 1)&base.B2i32(k != f) != 0 {
		g = 0
		goto d
	}
	l = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = base.B2i32(d == 0)
	if d == 0 {
		g = n
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(d == k)|base.B2i32(F != 1) != 0 {
		l = d
		goto h
	}
	g = n
d:
	if g != 0 {
		h = j
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	I = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	J = Fn545(m, I, 0, 8827462, e+-48)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	h = -1
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return h
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	q = Fn545(m, p, 0, 8826228, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1
	u = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	v = Fn545(m, u, 0, 8826136, e+-16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	A = Fn545(m, z, 0, 8825830, e+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, t, u, H, I, v, J, K, L, w, N, O int32
	var i, l, P, Q, n, R, f, S, T, o, x, g, p, q, U, j int32
	var y, h, V, r, s, z, A, d, k, W, X, B, e, Y, Z, aa int32
	var ab, ac, C int32
	_, _ = Z, ab
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if t == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	K = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i = O
	l = N * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+84))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if Q != R {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if f == 0 {
		o = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		o = 6
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	o = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p <= 47 {
		goto j
	}
k:
	j = g + 16
	y = c + 28
	h = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = base.B2i32(V == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(j+r))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		e = h
		goto a
	}
	z = q - r
	A = 10
	if base.B2i32(A < z)|base.B2i32(z == A)&base.B2i32(51 <= s) != 0 {
		e = h
		goto a
	}
	d = s - 48
	k = r + 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	if q == k {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	B = (X - 48) & 255
	if 9 < uint32(B) {
		e = h
		goto a
	}
	d = d*10 + B
	k = k + 1
	goto l
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	if u != 0 {
		goto n
	}
o:
	v = 0
	m.StepsLeft = b - 1
	Fn4521(m, v, 8459948, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[154]))
	if H == I {
		goto c
	}
	goto o
d:
	C = 24
	i = i + C
	l = l - C
	goto i
e:
	m.StepsLeft = b - 1
	ab = Fn4588(m, x, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto d
j:
	if p != 45 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((U-58)&255) < 246 {
		goto e
	}
	goto k
p:
	if e == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Z = Fn4604(m, x, Y, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto d
a:
	goto p
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 45 {
		goto q
	}
	if d < 0 {
		e = h
		goto a
	}
r:
	e = 1
	goto a
q:
	if d-1 < 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - d
	goto r
}
func Fn22989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, g, k, u, v, l, w, x, h, y, z, f int32
	var i, A, j, B, n, d, e, C, o, D, E, p, F, G, H, I int32
	_ = H
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = int32(uint32(x) >> 8)
	if h == 8388607 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[156]))
	z = *(*int32)(unsafe.Add(a, _consts[157]))
	f = z
	i = y * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	G = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	H = Fn545(m, G, 0, 8826659, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	m.StepsLeft = b - 1
	Fn4521(m, l, 8459948, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = *(*int32)(unsafe.Add(a, _consts[154]))
	if u == v {
		goto a
	}
	goto j
f:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if B != h {
		goto c
	}
	if l2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn22712(m, l1, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
c:
	p = 24
	f = f + p
	i = i - p
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	d = Fn23713(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(D)
	goto a
l:
	base.MemoryCopy(m, o, n, d)
	goto m
}
func Fn23012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, n, e, D, o, p, E, g, F, h, G, j, H, I, q int32
	var r, J, K, d, k, s, L, l, t, u, v, w, x, N, O, P int32
	var Q, R, y, S, i, T, U, z, V, W, A, X, Y, f int32
	var B, Z int64
	_ = Z
	C = m.G0
	c = C - 160
	m.G0 = c
	n = c + 16
	base.MemoryFill(m, n, int32(0), int32(144))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn23013(m, e, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p < 0 {
		f = o
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn23513(m, p, n)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		f = o
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+64))
	g = base.I32_wrap_i64(B)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if B == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5030(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Z = Fn23521(m, H, 0, j)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = m.G0
	d = K - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q + r
	m.StepsLeft = b - 1
	k = Fn23527(m, I, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
f:
	m.G0 = d + 16
	if g != l {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(A+X)+16)) = uint8(Y)
	f = j
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	f = 0
	goto b
e:
	if k == 76 {
		goto h
	}
	s = k
i:
	*(*int32)(unsafe.Add(a, _consts[123])) = s
	l = -1
	goto f
h:
	s = 8
	goto i
g:
	if l == -1 {
		goto j
	}
	y = 0
	m.StepsLeft = b - 1
	Fn23443(m, y, 2, 8749539, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	z = U - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	f = -1
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[123]))
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	if u == 0 {
		goto l
	}
	w = u
m:
	if uint32(t) <= 76 {
		goto n
	}
	x = 0
o:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[124]))))
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	P = Fn23601(m, N+44714472, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8976346, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	v = 62910020
	*(*int32)(unsafe.Add(a, _consts[13])) = v
	w = v
	goto m
n:
	x = t
	goto o
}
func Fn23073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, d, j, e, u, f, v, k, w int32
	var x, y, z, h, A, g, B, C, l, D, i, E, F int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn728(m, o, 9010752, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn23067(m, 8883463, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	if d != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[158]))
	if g == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if E&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[158])) = i
	goto b
f:
	j = d + 16
	m.StepsLeft = b - 1
	e = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		h = 6
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	h = 262
	goto c
i:
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(w)
	h = 262
	goto c
j:
	base.MemoryCopy(m, k, j, e)
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	goto h
}
func Fn23077(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, f, o, p, q, r, s, t, c, u, v int32
	var w, x, e, y, z, A, B, C, g, D, E, F, h, G int32
	var H, I int64
	_ = z
	i = m.G0
	d = i - 16
	m.G0 = d
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 11
	m.StepsLeft = b - 1
	l = Fn728(m, k, 9009655, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if f != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[160]))
	if o != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23054(m, 2, 8657851)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if f != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if r&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn23052(m, 8440293)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	H = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	w = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4717(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn335(m, c, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23138(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, k, l, n, o, i, x, p, f, y, e, d int32
	var g, j, z, A, B, C, D, E, q, F, G, H, I, r, J, K int32
	var L, N, O, P, Q, R, S, T, U, h, V, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	v = Fn728(m, u, 9009493, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k - 72
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto e
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8745873, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = i
g:
	m.StepsLeft = b - 1
	f = Fn23127(m, l, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(k-68)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto i
	}
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if J != 9 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+60))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, K)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = O
j:
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&64 != 0 {
		goto l
	}
	s = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		p = o
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	if g == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 9 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, d, 0, A)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = D
n:
	if r == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	q = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, d, f, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = H
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, f, 0, Q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	s = 6
	goto m
}
func Fn23391(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, u, v, w, j, x, y, z, A, e, k, B, C, l, D int32
	var E, F, n, G, H, g, I, o, J, p, K, q, L, N, h, O int32
	var i, P, r, Q, s, R, f, t int32
	d = m.G0
	c = d + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if v == 8 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = b - 1
	x = Fn729(m, u, j, 8478846, d+-48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(A-8)))
	if e == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = 0
	m.StepsLeft = b - 1
	D = Fn24003(m, C, l, l)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	o = Fn23363(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o < 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn23364(m, e, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(p < 0) != 0 {
		f = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	h = N
i:
	if h == 0 {
		f = g
		goto b
	}
	if h == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = O
k:
	if i == 0 {
		f = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if P != 2 {
		f = g
		goto b
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	s = Fn5308(m, Q, r, e+28)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s < 0 {
		f = g
		goto b
	}
	f = o + p + s
b:
	if f == -1 {
		goto l
	}
	t = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	j = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	k = 0
	m.StepsLeft = b - 1
	Fn4521(m, k, 8459385, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8696059
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if E == 8 {
		goto n
	}
	n = 2
o:
	m.StepsLeft = b - 1
	Fn698(m, n, 8598905, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	n = 1
	goto o
h:
	h = 0
	goto i
j:
	i = 0
	goto k
l:
	t = 2
	goto m
}
func Fn23511(m *base.Module, l0 int32, l1 int64, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var K, b, i, l, L, e, N, n, o, p int32
	var q, f, r, s, j, t, u, v, g, w, x, y, z, A, B, O int64
	var C, D, E, h, d, F, k, G, H, I, J, P, Q int64
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1|int64(-9223372036854775807-1) == 0 {
		goto a
	}
	if uint64(l1) < 2 {
		goto b
	}
	i = 16
	l = b + i
	L = m.G0
	e = L - i
	m.G0 = e
	N = m.G0
	n = N - i
	m.G0 = n
	q = 3087900671
	f = 3671234140
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(f) {
		goto d
	}
	j = f
e:
	t = -4 - j*-1266874889709551616
	u = 4000000000
	v = base.I64_div_u_s(t, u)
	g = v
	w = t - v*u
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(g) {
		goto g
	}
	z = g
h:
	A = z + j<<32
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	B = 9223372036
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	o = 16
	m.G0 = n + o
	*(*int64)(unsafe.Add(a, uint32(l))) = A
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = B
	m.G0 = e + o
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	D = 0
	if C == D {
		goto i
	}
	p = base.B2i32(uint64(C) < uint64(D))
j:
	if p != 0 {
		goto a
	}
b:
	E = 1000000000
	h = 0
	d = 32
	F = int64(uint64(l1) >> (uint(d) % 64))
	k = 4294967295
	G = l1 & k
	H = G * E
	I = int64(uint64(H)>>(uint(d)%64)) + G*h
	J = E*F + I&k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h + h*l1 + F*h + int64(uint64(I)>>(uint(d)%64)) + int64(uint64(J)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H&k | J<<(uint(d)%64)
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	r = f - 1
	s = q + 4000000000
	if uint64(s) < 4294967296 {
		q = s
		f = r
		goto c
	}
	j = r
	goto e
g:
	x = g - 1
	y = w + 4000000000
	if uint64(y) < 4294967296 {
		g = x
		w = y
		goto f
	}
	z = x
	goto h
i:
	p = base.B2i32(uint64(O) < uint64(l1))
	goto j
}
func Fn23598(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-48) < 10) | base.B2i32(uint32(l0|32-97) < 6)
}
func Fn23912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, d, w, c, h, i, x, y, z, j, k, A, B, C, f int32
	var l, D, n, o, E, F, G, p, H, q, I, r, s, J, K, t int32
	var g, L, N, O, P, Q, u int32
	var R int64
	e = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	w = m.G0
	c = w - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	Fn16610(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if z == 8 {
		goto c
	}
	k = 0
d:
	m.StepsLeft = b - 1
	A = Fn729(m, y, k, 8848991, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	l = f - 16
	m.StepsLeft = b - 1
	Fn16610(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if n == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if p == 0 {
		goto f
	}
	r = 1
	s = n + h>>(uint(r)%32)
	if h&r != 0 {
		goto g
	}
	t = i
h:
	g = f - 12
	m.StepsLeft = b - 1
	L = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, s, p, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[103])) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < P {
		goto i
	}
	if L != 0 {
		goto j
	}
	u = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = c + 32
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = l0 + 16
	goto d
e:
	o = 0
	m.StepsLeft = b - 1
	Fn4521(m, o, 8553925, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto l
	}
	q = 2
m:
	m.StepsLeft = b - 1
	Fn701(m, 0, q, 8745856, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	q = 1
	goto m
g:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	t = K
	goto h
i:
	m.StepsLeft = b - 1
	Fn16618(m, l, 8735258)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	u = 3
	goto k
}
func Fn23933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn708(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn715(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn691(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn20612(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn20618(m, r, u, z, W, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn20619(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn708(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn23934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn708(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn715(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn691(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn20612(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn20624(m, l2, r, u, W, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn20619(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn708(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn23947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, g, d, s, c, l, t, u, v, n, w, x, h, y, f int32
	var z, A, B, o, C, D, E, F, j, G, e, k, H, I, J, i int32
	var K, L, N, O, P, Q, R, p, S, T int32
	_, _ = N, P
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.G0
	c = s - 48
	m.G0 = c
	l = d - 16
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(t) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	f = Fn4559(m, y+3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4622(m, f, h, 303)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	o = c + 32
	m.StepsLeft = b - 1
	Fn20704(m, g, 8496397, 5, f, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E&1 | 2
	m.StepsLeft = b - 1
	Fn20704(m, g, 8753107, 11, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(e) < uint32(H) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn20704(m, g, 8560006, 4, f, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	u = Fn4432(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i = I + J*e
	K = *(*int32)(unsafe.Add(a, _consts[166]))
	if K == g {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn4604(m, j, e, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
b:
	e = e + 1
	goto f
h:
	m.StepsLeft = b - 1
	Fn21189(m, c, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4604(m, j, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
