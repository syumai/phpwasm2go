package p115

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p109"
	"unsafe"
)

func Fn289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, c, v, h, i, w, j, k, x, y, f, l, n, o, p int32
	var q, r, s, z, A, d, B, C, D, E, F, G, t, H, g, I int32
	var J, K int64
	e = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	h = 1
	if v != h {
		goto c
	}
	k = l0 + 48
	m.StepsLeft = b - 1
	x = Fn726(m, k, c+32, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto e
	}
	l = 9
f:
	if f != 0 {
		goto g
	}
	n = 12
h:
	o = k
	p = l
	q = f
	r = 1
	s = n
i:
	m.StepsLeft = b - 1
	Fn691(m, p, r, q, s, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn727(m, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if B == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn4521(m, D, 8729719, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		o = j
		p = h
		q = e
		r = e
		s = j
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	l = 2
	goto f
g:
	n = 0
	goto h
l:
	base.MemoryCopy(m, d+112, c+32, int32(48))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = F
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = K
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if G != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if C == 0 {
		goto l
	}
	goto k
m:
	t = *(*int32)(unsafe.Add(a, uint32(d)+120))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	goto n
}
func Fn313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, B, i, C, D, j, k, q, l, E, r, s, d, e, c, F int32
	var t, n, f, G, u, v, w, g, x, H, I, o, p, y, z, A int32
	var J int32
	h = l1 >> 5
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = h + B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = C
	k = D
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j <= i {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn306(m, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	r = 0
	if r < h {
		goto e
	}
	s = r
f:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + (l + 20)
	if d != s<<2 {
		goto h
	}
	c = l0 + 20
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = c + F<<2
	n = l1 & 31
	if n == 0 {
		goto i
	}
	v = 0
	w = v
	g = v
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = g + c
	H = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(g+e))) = int32(int64(w) | int64(H<<(uint(n)%32)))
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	o = int32(uint32(I) >> (uint(32-n) % 32))
	p = g + 4
	if uint32(c+p) < uint32(t) {
		w = o
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(p+e))) = o
	y = i + base.B2i32(o != 0)
k:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = y
	if l0 != 0 {
		goto l
	}
a:
	m.StepsLeft = a
	return l
c:
	q = 1
	j = j << (uint(q) % 32)
	k = k + q
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	s = h
	goto f
h:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	d = d + 4
	goto g
i:
	f = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(f+c)))
	*(*int32)(unsafe.Add(b, uint32(f+e))) = G
	u = f + 4
	if uint32(c+u) < uint32(t) {
		f = u
		goto m
	}
	y = i
	goto k
l:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= z) {
		A = z << 2
		J = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[1])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = J
		*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[1]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn23726(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, c, y, e, f, n, g, z, h, A, B, o, C, p int32
	var q, r, s, D, t, E, u, F, i, G, j, H, k, I, J, K int32
	var v, l, L, N int32
	var O int64
	_, _ = A, I
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x&33554431 == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	m.StepsLeft = b - 1
	c = Fn4813(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
	h = e
e:
	m.StepsLeft = b - 1
	A = Fn5063(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = C
f:
	if e != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	u = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if l3 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(H) {
		v = i
		l = j
		goto k
	}
	k = j
l:
	m.StepsLeft = b - 1
	I = Fn5063(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = K
	l = k
k:
	L = 32
	*(*uint8)(unsafe.Add(a, uint32(v+l+15))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(z) {
		p = g
		q = f
		r = n
		goto f
	}
	h = g
	goto e
g:
	s = 16
	base.MemoryCopy(m, q+r+s, c+s, e)
	goto h
i:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	k = 1
	goto l
}
func Fn456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, d, R, p, S, g, T, U, q, r, V, h, i, W, X int32
	var s, t, Y, j, k, Z, u, v, aa, ab, ac, c, ad, w, x, e int32
	var y, f, l, z, A, n, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, ae int32
	o = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 3 {
		goto f
	}
	g = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, g, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r == 0 {
		G = g
		H = q
		goto b
	}
	h = r
h:
	i = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto i
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn708(m, i, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if t == 0 {
		G = i
		H = s
		goto b
	}
	j = t
j:
	k = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto k
	}
	v = 3
	m.StepsLeft = b - 1
	aa = Fn715(m, k, d+12, v)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		I = k
		J = v
		K = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ac
l:
	if c < 0 {
		goto m
	}
	w = 16
	x = h + w
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = j + w
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x == y {
		goto n
	}
	if uint32(e) < uint32(f) {
		goto o
	}
	l = f
p:
	if uint32(c) < uint32(l) {
		goto q
	}
	z = l
r:
	m.StepsLeft = b - 1
	A = Fn23700(m, x, y, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto s
	}
	if uint32(c) < uint32(f) {
		goto t
	}
	n = f
u:
	if uint32(e) < uint32(n) {
		goto v
	}
	B = 1
w:
	if uint32(c) < uint32(e) {
		goto x
	}
	C = e
y:
	if C != n {
		goto z
	}
	D = 0
A:
	E = D
B:
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
f:
	p = 3
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		L = 0
		N = o
		O = o
		P = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	L = K
	N = I
	O = J
	P = 9
	goto e
b:
	I = G
	J = H
	K = 4
	goto c
g:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	h = U
	goto h
i:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	j = X
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	c = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8958705, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
n:
	F = 0
	goto C
o:
	l = e
	goto p
q:
	z = c
	goto r
s:
	E = A
	goto B
t:
	n = c
	goto u
v:
	B = -1
	goto w
x:
	C = c
	goto y
z:
	D = B
	goto A
}
func Fn458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, d, V, u, W, g, X, Y, v, w, Z, h, i, aa, ab int32
	var x, y, ac, j, k, ad, z, A, ae, af, ag, c, ah, B, C, e int32
	var D, f, l, E, n, o, p, q, ai, aj, F, G, r, H, I, J int32
	var s, K, L, N, O, P, Q, R, S, T, ak int32
	t = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 3 {
		goto g
	}
	g = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn708(m, g, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w == 0 {
		K = g
		L = v
		goto b
	}
	h = w
i:
	i = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto j
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn708(m, i, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y == 0 {
		K = i
		L = x
		goto b
	}
	j = y
k:
	k = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto l
	}
	A = 3
	m.StepsLeft = b - 1
	ae = Fn715(m, k, d+12, A)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		N = k
		O = A
		P = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ag
m:
	if c < 0 {
		goto n
	}
	B = 16
	C = h + B
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = j + B
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto o
	}
	if uint32(e) < uint32(f) {
		goto p
	}
	l = f
q:
	if uint32(c) < uint32(l) {
		goto r
	}
	E = l
s:
	n = C
	o = D
	p = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto u
	}
	q = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[2]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[2]))))
	if F == G {
		n = n + q
		o = o + q
		p = p - q
		goto t
	}
	s = F - G
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn691(m, T, S, 0, Q, R)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
g:
	u = 3
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		Q = 0
		R = t
		S = t
		T = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	Q = P
	R = N
	S = O
	T = 9
	goto f
b:
	N = K
	O = L
	P = 4
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Y
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ab
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	c = z
	goto m
n:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8958705, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
o:
	s = 0
	goto d
p:
	l = e
	goto q
r:
	E = c
	goto s
u:
	if uint32(c) < uint32(f) {
		goto v
	}
	r = f
w:
	if uint32(e) < uint32(r) {
		goto x
	}
	H = 1
y:
	if uint32(c) < uint32(e) {
		goto z
	}
	I = e
A:
	if I != r {
		goto B
	}
	J = 0
C:
	s = J
	goto d
v:
	r = c
	goto w
x:
	H = -1
	goto y
z:
	I = c
	goto A
B:
	J = H
	goto C
}
func Fn481(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, h, z, A, B, i, C, j, D, E, f, d, F int32
	var G, k, H, l, n, o, p, q, r, s, I, t, u, v, g, w int32
	var J int32
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		f = l1
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if h&65280 != 0 {
		goto e
	}
	i = h
f:
	if i&255 == 6 {
		goto g
	}
	m.StepsLeft = c - 1
	j = Fn721(m, b, 1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		f = b
		d = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn696(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	w = b
h:
	m.StepsLeft = c - 1
	Fn4698(m, w)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&32 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(G) <= uint32(int32(uint32(k-1)>>2)) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(H+k)))
	if l == 0 {
		goto c
	}
	n = 3
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&n != 0 {
		goto j
	}
	p = n
k:
	if o&8 != 0 {
		goto l
	}
	q = 2
m:
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if f != b {
		goto i
	}
	w = f
	goto h
e:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	i = B
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = b
	d = C
	goto b
a:
	m.StepsLeft = c
	return
c:
	r = 2
	m.StepsLeft = c - 1
	s = Fn3261(m, d)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s == 0 {
		g = r
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if t&8 == 0 {
		g = r
		goto d
	}
	u = 3
	if t&u != 0 {
		goto n
	}
	v = u
o:
	g = v
	goto d
j:
	p = 2
	goto k
l:
	q = p
	goto m
n:
	v = 2
	goto o
}
func Fn765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, l, d, n, i, e, h, o, p, j, q, r, s, t, u int32
	var v, k, w, x, y, z, A, B, C, D, f, E, F int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = m.G0
	d = l - 32
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if n != 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == 0 {
		goto c
	}
	e = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if o == 1 {
		goto g
	}
h:
	e = e + 16
	goto f
i:
	m.StepsLeft = b
	return base.B2i32(f != 0)
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	m.StepsLeft = b - 1
	Fn4517(m, 16, 8698046, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto i
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	f = g
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	m.StepsLeft = b - 1
	Fn4515(m, 32, 8777617, d+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	f = -1
	goto b
e:
	goto k
g:
	m.StepsLeft = b - 1
	p = Fn23713(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4551(m, 46008280, h, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if r == 0 {
		goto e
	}
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, c, u, v, w, x, y, f, z, j, A, B, C, D, k int32
	var E, F, G, H, I, e, J, K, L, N, O, P, l, Q, n, R int32
	var g, h, o, p, q, i, r, s, S, T, U int32
	_, _ = B, L
	t = m.G0
	d = t - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn4980(m, 332)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(332))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	m.StepsLeft = b - 1
	Fn4823(m, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4528(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 | z | 397320
	j = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if j != 0 {
		goto d
	}
	k = f
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+76)))
	m.StepsLeft = b - 1
	G = Fn4781(m, E, base.B2i32(F == 1))
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	e = m.T0[I].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	L = Fn4588(m, K, e, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	l = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23726(m, e)
	a = m.M
	b = m.StepsLeft
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if Q == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 10 {
		goto f
	}
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&2 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn385(m, c, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	m.StepsLeft = b - 1
	B = Fn767(m, c, j, c+44, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	k = D
	goto e
f:
	g = n + 16
	h = 8704900
	o = 10
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto i
	}
	s = p - q
j:
	if s == 0 {
		goto b
	}
	goto g
i:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto h
	}
	s = 0
	goto j
}
func Fn1152(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, N, s, O, P, y, z, Q, t, u, v, e, A, c, R int32
	var f, S, B, C, w, x, D, E, T, U, F, g, G, h, H, V int32
	var I, J, K, L, W, i, j, k, l, n, X, o, p, q, Y, Z int32
	var aa int32
	_ = Z
	d = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto g
	}
	if r == 0 {
		goto h
	}
	s = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	y = 1
	m.StepsLeft = a - 1
	z = Fn708(m, s, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if z != 0 {
		t = z
		goto f
	}
	i = 0
	j = 4
	k = s
	l = y
	n = 9
c:
	m.StepsLeft = a - 1
	Fn691(m, n, l, i, j, k)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Z = Fn1145(m, Y-8, p, q, 0, o, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	o = e
	p = u
	q = v
	goto a
g:
	m.StepsLeft = a - 1
	Fn690(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto c
	}
b:
	m.StepsLeft = a
	return
h:
	o = 0
	p = d
	q = d
	goto a
f:
	u = t + 16
	v = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if r != 2 {
		goto j
	}
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 8 {
		goto k
	}
	I = A
l:
	if I&255 == 1 {
		o = 0
		p = u
		q = v
		goto a
	}
	J = 0
	K = 2
	L = *(*int32)(unsafe.Add(b, _consts[9]))
	if L == J {
		goto m
	}
	W = *(*int32)(unsafe.Add(b, uint32(L)+4))
	i = W + 16
	j = 0
	k = e
	l = K
	n = 4
	goto c
i:
	P = *(*int32)(unsafe.Add(b, uint32(s)))
	t = P
	goto f
j:
	o = 0
	p = u
	q = v
	goto a
k:
	c = *(*int32)(unsafe.Add(b, _consts[9]))
	if c == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(R)+16))
	if f == c {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if S&1 != 0 {
		goto n
	}
	F = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(g == c)
	if g == c {
		h = G
		goto e
	}
	if g != 0 {
		F = g
		goto o
	}
	h = G
e:
	H = h
p:
	if H != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	I = V
	goto l
n:
	B = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if B == 0 {
		goto q
	}
	C = B + 1
	w = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = C - 1
	D = 0
	E = base.B2i32(x != D)
	if x == D {
		h = E
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(f)+288))
	U = *(*int32)(unsafe.Add(b, uint32(T+w)))
	if U != c {
		C = x
		w = w + 4
		goto r
	}
	h = E
	goto e
q:
	H = 0
	goto p
m:
	i = J
	j = 19
	k = e
	l = K
	n = 9
	goto c
}
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, a, f, d, g, h, i, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, j, z, A, B, C, D, e int32
	_, _, _ = n, v, z
	k = m.G0
	a = k - 272
	m.G0 = a
	f = a + 48
	base.MemoryFill(m, f, int32(0), int32(224))
	d = l1 + 16
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	g = *(*int32)(unsafe.Add(b, _consts[10]))
	if g != 0 {
		goto e
	}
	h = 9490196
f:
	m.StepsLeft = c - 1
	i = Fn1051(m, a+36, a+44, f, a+40, h)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = i
	if uint32(i-360000) <= 4294247296 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = r
	s = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if s == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
b:
	e = 0
c:
	m.G0 = a + 272
	m.StepsLeft = c
	return e
e:
	h = g
	goto f
a:
	m.StepsLeft = c
	return 0
j:
	m.StepsLeft = c - 1
	Fn1191(m, l0, a+48)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4982(m, C)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 1
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	j = 0
	m.StepsLeft = c - 1
	z = Fn4496(m, l2, j, 8971132, a+32)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = j
	goto c
g:
	if l2 != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4982(m, p)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	n = Fn4496(m, l2, 0, 8971161, a)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto l
h:
	t = *(*int32)(unsafe.Add(b, uint32(a)+36))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto m
	}
d:
	x = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4982(m, x)
	b = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	v = Fn4496(m, l2, 0, 8971132, a+16)
	b = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, h, i, z, e, A, B, j, k, C, f, D, g, E int32
	var F, l, G, H, n, o, p, q, r, s, t, I, u, J, v, K int32
	var L, w, x, N, O, P, Q, R, S int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn708(m, e, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto d
	}
	n = e
	o = j
	p = 4
g:
	q = 9
	r = p
	s = n
	t = o
h:
	m.StepsLeft = b - 1
	Fn691(m, q, t, 0, r, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	if u != 0 {
		goto i
	}
	v = J
j:
	m.StepsLeft = b - 1
	K = Fn737(m, l1, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(w-24))) = 0
	x = w - 32
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	O = Fn1240(m, x, N, f+16, D, c+12)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1241(m, x, Q, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		q = i
		r = 0
		s = d
		t = d
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == 1 {
		goto c
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto k
	}
	l = 2
	m.StepsLeft = b - 1
	G = Fn715(m, g, c+8, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	n = g
	o = l
	p = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = B
	goto d
k:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto c
i:
	v = u
	goto j
}
func Fn1325(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, g, q, r, i, s, j, t, u, d, e, v, k, w, x int32
	var y, z, f, A, l, B, C, D, E, F, n, o, G, H int32
	var p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == h {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&1 != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	base.MemoryFill(m, c, int32(0), int32(44))
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4982(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn727(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4681(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4982(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn4420(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn4420(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, d, k, g, h, l, n, z, o, c, A, p, e, f, q, B int32
	var C, r, s, t, D, E, F, u, v, G, H, I, J, K, w, L int32
	var N, i, x, O, j int32
	y = m.G0
	d = y - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(b, _consts[13]))
	if k != 0 {
		goto e
	}
	g = 46009864
f:
	m.StepsLeft = a - 1
	h = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn4552(m, g, l0, h)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	m.StepsLeft = a - 1
	w = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	j = w
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
b:
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	x = 0
	m.StepsLeft = a - 1
	Fn23443(m, x, 2, i, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = x
	goto d
c:
	i = 8999147
	goto b
h:
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		j = e
		goto d
	}
	if q == 0 {
		i = n
		goto b
	}
	goto c
e:
	g = k
	goto f
g:
	n = 8999186
	m.StepsLeft = a - 1
	z = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn23701(m, l0, 46, z+1)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		i = n
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5033(m, 1, h, 3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = h + 1
	if p != 0 {
		goto i
	}
j:
	e = 0
	f = c + (o - l0)
	q = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(f == 0)|e != 0 {
		goto h
	}
	B = 42
	*(*uint16)(unsafe.Add(b, uint32(f)+1)) = uint16(B)
	m.StepsLeft = a - 1
	C = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn4552(m, g, c, C)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	D = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = t
	v = E
m:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn23701(m, c, 46, H+1)
	b = m.M
	a = m.StepsLeft
	e = v
	f = I
	q = u
	goto k
a:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, c, l0, p)
	goto j
l:
	s = 0
	u = s
	v = s
	goto m
}
func Fn1601(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, c, q, r, H, d, I, J, s, t, K, u, L, f, g int32
	var v, w, x, h, i, j, k, N, y, l, n, z, O, o, P, A int32
	var B, C, Q, p, D, R, S, T, E, F, U int32
	e = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch I - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn708(m, d, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t == 0 {
		goto k
	}
	u = t
l:
	f = u
	g = 0
m:
	if q == 1 {
		goto b
	}
	v = l0 - -64
	w = 7
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == w {
		goto n
	}
	if x == 1 {
		goto b
	}
	h = 9
	i = v
	j = w
	k = 2
d:
	m.StepsLeft = b - 1
	Fn691(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn1600(m, F, E, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
o:
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	E = g
	F = T
	goto e
p:
	if f != 0 {
		E = y
		F = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594387, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
b:
	if g != 0 {
		goto o
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	if n == l {
		p = l
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O == 1 {
		C = z
		goto g
	}
	m.StepsLeft = b - 1
	o = Fn3240(m, n)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch P - 1 {
	case 0:
		C = o
		goto g
	case 1:
		goto q
	default:
		p = l
	}
f:
	D = p
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4523(m, 8597289, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
n:
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != 0 {
		goto p
	}
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = r
		i = e
		j = 0
		k = e
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e
	g = L
	goto m
k:
	h = 9
	i = d
	j = 26
	k = s
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	u = J
	goto l
g:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	p = Q + 16
	goto f
q:
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A != 0 {
		goto s
	}
	B = 8593089
t:
	D = B
	goto r
s:
	B = A + 16
	goto t
}
func Fn1645(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, v, j, w, f, x, y, k, l, z, n, o, p, q, A int32
	var c, d, B, r, s, C, D, e, E, t, F, g, G, u int32
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, f, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = f
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))))
	if s == r {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(F)
	g = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G&64 != 0 {
		goto l
	}
	u = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	g = c
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto c
i:
	base.MemoryCopy(m, t, c+16, d)
	goto j
l:
	u = 6
	goto m
}
func Fn1646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, v, j, w, f, x, y, k, l, z, n, o, p, q, A int32
	var c, d, B, r, s, C, D, e, E, t, F, g, G, u int32
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, f, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = f
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto g
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r&255)+uint32(_consts[2]))))
	if s == r {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(F)
	g = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G&64 != 0 {
		goto l
	}
	u = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	g = c
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto c
i:
	base.MemoryCopy(m, t, c+16, d)
	goto j
l:
	u = 6
	goto m
}
func Fn1726(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, c, t, u, v, l, w, x, y, z, d, e, n, f int32
	var g, o, h, i, j, p int32
	var A, B, k int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if t == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	l = 8
	m.StepsLeft = b - 1
	w = Fn1722(m, c+l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn1723(m, 46014254)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = B
e:
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(z)
	d = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(int64(uint64(k) >> 32))
f:
	n = base.I32_div_s(e, int32(52774))
	f = (e+n*-52774)*40692 + n*-3791
	if f < 0 {
		goto g
	}
	g = f
h:
	*(*int32)(unsafe.Add(a, _consts[19])) = g
	o = base.I32_div_s(d, int32(53668))
	h = (d+o*-53668)*40014 + o*-12211
	if h < 0 {
		goto i
	}
	i = h
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = i
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	j = i - g
	if j <= 0 {
		goto k
	}
	p = j
l:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(p)), float64(4.656613e-10))
	m.StepsLeft = b
	return
b:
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
c:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	d = u
	e = v
	goto f
d:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = A
	goto e
g:
	g = f + 2147483399
	goto h
i:
	i = h + 2147483563
	goto j
k:
	p = j + 2147483562
	goto l
}
func Fn1731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, e, A, c, B, p, C, D, E, F, G, q, H, I, J int32
	var K, r int32
	s = m.G0
	d = s - 16
	m.G0 = d
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != g {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	w = Fn715(m, f, d+12, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = j
	l = f
	n = 9
g:
	o = 0
	m.StepsLeft = b - 1
	Fn691(m, n, k, o, o, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	if e <= 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn5030(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	D = Fn1534(m, p, C, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p+I))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = z
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn690(m, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	e = i
	goto c
h:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8959317, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	r = 6
	goto k
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, r, O, P, l, Q, s, R, t, S, u, T, g, n, v int32
	var U, w, o, x, i, j, V, y, W, X, z, p, A, q, B, C int32
	var D, Y, E, c, d, Z, aa, ab, F, ac, G, ad, H, I, k, ae int32
	var af, h, J, K, ag, ah, ai, aj, ak, al, am, L, an, e int32
	_, _ = aj, al
	N = m.G0
	f = N - 16
	m.G0 = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O + 1
	if r != 10 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if Y == D {
		goto j
	}
	E = l1
k:
	c = E
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ad|d)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	k = I + G
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if d == ae {
		goto n
	}
o:
	H = k + 12
	goto m
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P != 8 {
		e = 0
		goto a
	}
	if l2 != 0 {
		c = l1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != 1 {
		c = l1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(t)+232))
	if S != 0 {
		c = l1
		goto b
	}
	u = t + 44
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	g = *(*int32)(unsafe.Add(a, uint32(T)+268))
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n+(v|U)<<2)))
	if w == -1 {
		goto e
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == g {
		q = o
		goto f
	}
	i = o
	j = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(V != v) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != W {
		goto g
	}
	m.StepsLeft = b - 1
	X = Fn23700(m, j+16, g+16, y)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		q = i
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto e
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != g {
		i = p
		j = A
		goto r
	}
	q = p
f:
	B = q
s:
	if B != 0 {
		c = l1
		goto b
	}
	e = 0
	goto a
p:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 1 {
		c = l1
		goto b
	}
	goto q
e:
	B = 0
	goto s
j:
	E = C + D
	goto k
t:
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	m.StepsLeft = b - 1
	aj = Fn4601(m, l0, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	al = Fn4601(m, l0, d+1, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
	e = 0
	goto a
d:
	goto t
c:
	h = 0
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(d) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ab + d<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ac != 0 {
		h = F
		goto d
	}
	goto c
n:
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if af == 0 {
		h = k
		goto d
	}
	goto o
u:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 10 {
		goto v
	}
	K = -1
	if J == K {
		e = K
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ah
	goto a
v:
	e = J
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var F, aZ, f, l, a0, n, a1, o, G, a2, H, c, b, a3, d, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, I, J int32
	var bj, bk, bl, k int32
	var bm, K, L, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var N, p, q, r, s, O, P, Q, R, S, T, U, V, W, X, Y int64
	var bA, bB, bC, bD, Z, g, aa, ab, h, ac, ad, bE, bF, ae, af, ag int64
	var ah, ai, i, aj, ak, j, al, am, bG, bH, an, ao, ap, aq, ar, as int64
	var at, bI, bJ, au, av, aw, ax, ay, az, aA, aB, aC, t, u, v, aD int64
	var bK, bL, aE, aF, aG, aH, aI, aJ, aK, w, x, y, aL, bM, bN, aM int64
	var aN, aO, aP, aQ, aR, z, A, B, aS, bO, bP, aT, aU, aV, aW, aX int64
	var C, D, E, aY, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5 int64
	F = 0
	aZ = m.G0
	f = aZ + -64
	m.G0 = f
	l = -1
	if base.B2i32(l0 == F)|base.B2i32(l1 == F) != 0 {
		k = l
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if uint32(l2) < uint32(a0) {
		k = l
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if bm != 0 {
		k = l
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	L = K + base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = L
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bn + base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	if a1 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	o = l0 + 96
	G = 128 - n
	if G != 0 {
		goto e
	}
f:
	a2 = m.G0
	H = 128
	c = a2 - H
	base.MemoryCopy(m, c, o, H)
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	b = 0
	N = bz
	p = bs
	q = bt
	r = bu
	s = bv
	O = bo ^ 6620516959819538809
	P = bq ^ -7276294671716946913
	Q = br ^ 5840696475078001361
	R = bw
	S = bx
	T = by
	U = -6534734903238641935
	V = bp ^ 2270897969802886507
	W = 4354685564936845355
	X = -4942790177534073029
	Y = 7640891576956012808
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	d = 3
	bA = *(*int64)(unsafe.Add(a, uint32(c+a3<<(uint(d)%32))))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	bB = *(*int64)(unsafe.Add(a, uint32(c+a4<<(uint(d)%32))))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	bC = *(*int64)(unsafe.Add(a, uint32(c+a5<<(uint(d)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	bD = *(*int64)(unsafe.Add(a, uint32(c+a6<<(uint(d)%32))))
	Z = bD + (p + R)
	g = 32
	aa = base.I64_rotl(O^Z, g)
	ab = U + aa
	h = 40
	ac = base.I64_rotl(p^ab, h)
	ad = bC + (ac + Z)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	bE = *(*int64)(unsafe.Add(a, uint32(c+a7<<(uint(d)%32))))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	bF = *(*int64)(unsafe.Add(a, uint32(c+a8<<(uint(d)%32))))
	ae = bF + (N + s)
	af = base.I64_rotl(Q^ae, g)
	ag = Y + af
	ah = base.I64_rotl(s^ag, h)
	ai = bE + (ah + ae)
	i = 48
	aj = base.I64_rotl(ai^af, i)
	ak = aj + ag
	j = 1
	al = base.I64_rotl(ak^ah, j)
	am = bB + (ad + al)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	bG = *(*int64)(unsafe.Add(a, uint32(c+a9<<(uint(d)%32))))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	bH = *(*int64)(unsafe.Add(a, uint32(c+ba<<(uint(d)%32))))
	an = bH + (q + S)
	ao = base.I64_rotl(V^an, g)
	ap = W + ao
	aq = base.I64_rotl(q^ap, h)
	ar = bG + (aq + an)
	as = base.I64_rotl(ar^ao, i)
	at = base.I64_rotl(am^as, g)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	bI = *(*int64)(unsafe.Add(a, uint32(c+bb<<(uint(d)%32))))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	bJ = *(*int64)(unsafe.Add(a, uint32(c+bc<<(uint(d)%32))))
	au = bJ + (r + T)
	av = base.I64_rotl(P^au, g)
	aw = X + av
	ax = base.I64_rotl(r^aw, h)
	ay = bI + (ax + au)
	az = base.I64_rotl(ay^av, i)
	aA = az + aw
	aB = at + aA
	aC = base.I64_rotl(aB^al, h)
	t = bA + (aC + am)
	u = base.I64_rotl(t^at, i)
	v = u + aB
	aD = base.I64_rotl(v^aC, j)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	bK = *(*int64)(unsafe.Add(a, uint32(c+bd<<(uint(d)%32))))
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	bL = *(*int64)(unsafe.Add(a, uint32(c+be<<(uint(d)%32))))
	aE = base.I64_rotl(aa^ad, i)
	aF = aE + ab
	aG = base.I64_rotl(aF^ac, j)
	aH = bL + (ar + aG)
	aI = base.I64_rotl(az^aH, g)
	aJ = ak + aI
	aK = base.I64_rotl(aJ^aG, h)
	w = bK + (aK + aH)
	x = base.I64_rotl(w^aI, i)
	y = x + aJ
	aL = base.I64_rotl(y^aK, j)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	bM = *(*int64)(unsafe.Add(a, uint32(c+bf<<(uint(d)%32))))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	bN = *(*int64)(unsafe.Add(a, uint32(c+bg<<(uint(d)%32))))
	aM = ap + as
	aN = base.I64_rotl(aM^aq, j)
	aO = bN + (ay + aN)
	aP = base.I64_rotl(aj^aO, g)
	aQ = aF + aP
	aR = base.I64_rotl(aQ^aN, h)
	z = bM + (aR + aO)
	A = base.I64_rotl(z^aP, i)
	B = A + aQ
	aS = base.I64_rotl(B^aR, j)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	bO = *(*int64)(unsafe.Add(a, uint32(c+bh<<(uint(d)%32))))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	bP = *(*int64)(unsafe.Add(a, uint32(c+bi<<(uint(d)%32))))
	aT = base.I64_rotl(ax^aA, j)
	aU = bP + (aT + ai)
	aV = base.I64_rotl(aE^aU, g)
	aW = aM + aV
	aX = base.I64_rotl(aW^aT, h)
	C = bO + (aX + aU)
	D = base.I64_rotl(C^aV, i)
	E = D + aW
	aY = base.I64_rotl(E^aX, j)
	I = b - -64
	if I != 768 {
		b = I
		N = C
		p = aL
		q = aS
		r = aY
		s = aD
		O = D
		P = x
		Q = A
		R = t
		S = w
		T = z
		U = B
		V = u
		W = E
		X = v
		Y = y
		goto g
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C ^ bQ ^ y
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z ^ bR ^ v
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w ^ bS ^ E
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t ^ bT ^ B
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD ^ bU ^ A
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aY ^ bV ^ x
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aS ^ bW ^ u
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aL ^ bX ^ D
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b5
	J = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if J != 0 {
		goto h
	}
i:
	m.StepsLeft = e - 1
	Fn2094(m, f, 64)
	a = m.M
	e = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn2094(m, o, 128)
	a = m.M
	e = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn2094(m, l0, 64)
	a = m.M
	e = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	k = 0
a:
	m.G0 = f - -64
	m.StepsLeft = e
	return k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	goto d
e:
	base.MemoryFill(m, o+n, int32(0), G)
	goto f
h:
	base.MemoryCopy(m, l1, f, J)
	goto i
b:
	m.StepsLeft = e
	return 0
}
func Fn2132(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, D, E, h, F, e, i, G, H, I, J, K, r, L, j int32
	var s, t, u, N, O, P, Q, R, k, S, f, g, l, T, U, V int32
	var W, v, X, w, Y, Z, aa, ab, n, x, y, ac, o, ad, ae, af int32
	var ag, ah, ai, aj, p, z, A, ak, q, al, am, an, ao, B, ap, aq int32
	var c int32
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if D == 0 {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if E == 0 {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if h == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	e = l0 + 53
	i = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if G != h {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if H != 1 {
		goto g
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(J)
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	j = l0 + 101
	s = L + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 1
	if t == 0 {
		goto h
	}
	u = j + 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if N != r {
		j = u
		s = t
		goto k
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(P)
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	f = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == S {
		goto m
	}
	v = l0 + 102 + f<<1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if k != X {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto n
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	n = l0 + 168
	x = ab + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x - 1
	if y == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 12
	if ac != w {
		n = o
		x = y
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag == 0 {
		goto c
	}
i:
	B = 0
q:
	if B != 0 {
		c = d
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap != 0 {
		goto r
	}
s:
	c = 0
a:
	m.StepsLeft = b
	return c
g:
	e = e + 3
	i = i - 1
	goto j
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if Q == 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if R == 0 {
		c = d
		goto a
	}
	goto d
m:
	g = l0 + 54
	l = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(T) <= uint32(l) {
		B = 1
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if U == k {
		goto u
	}
v:
	g = g + 3
	l = l + 1
	goto t
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	m.StepsLeft = b - 1
	W = Fn2134(m, l0, V, 1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto i
	}
	goto v
b:
	f = f + 1
	goto l
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	p = l0 + 265
	z = aj + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z - 1
	if A == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p + 3
	if ak != w {
		p = q
		z = A
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != 0 {
		goto i
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto b
	}
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto e
	}
	goto o
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
	goto s
}
func Fn2143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, l, n, v, w, c, x, o, g, h, y, p, i, d int32
	var q, r, s, z, A, e, f, B, C, t int32
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if u == 49 {
		goto c
	}
	t = -6
d:
	m.StepsLeft = b
	return t
c:
	if l0 == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == j {
		goto f
	}
	n = k
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if v == 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, w, 1, 7128)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	o = 0
	base.MemoryFill(m, c+8, o, int32(7120))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = -2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == o {
		e = h
		f = g
		goto b
	}
	if l1 < 0 {
		goto k
	}
	if uint32(l1) < 48 {
		goto l
	}
	p = l1
m:
	i = int32(uint32(l1)>>4) + 5
	d = p
n:
	q = 8
	if d != 0 {
		goto o
	}
	r = 0
p:
	if r != 0 {
		e = h
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	m.StepsLeft = b - 1
	s = Fn2142(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if s == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = s
	f = A
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, B, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = e
	goto d
e:
	m.StepsLeft = b
	return -2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	l = 735
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	n = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 736
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return -4
k:
	if uint32(l1) < 4294967281 {
		e = h
		f = g
		goto b
	}
	i = 0
	d = 0 - l1
	goto n
l:
	p = l1 & 15
	goto m
o:
	r = base.B2i32(uint32(q) <= uint32(d-q))
	goto p
q:
	m.StepsLeft = b
	return 0
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, u, F, d, G, H, e, I, f, J, v, g, K, w, h int32
	var L, i, N, j, O, k, P, Q, l, R, n, S, x, o, T, U int32
	var p, V, W, q, X, r, Y, y, z, A, c, s, Z, B, C, D int32
	t = 0
	if uint32(l2) <= uint32(l1) {
		c = t
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = E - 48
	switch u {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3, 4, 5, 6, 7, 8, 9:
		goto g
	default:
		c = t
	}
a:
	m.StepsLeft = b
	return c
b:
	s = l1 + 2
	if uint32(s) < uint32(l2) {
		goto h
	}
	C = l2
i:
	D = C
j:
	m.StepsLeft = b
	return D
g:
	W = u & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(q) <= 2 {
		goto k
	}
l:
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto m
	}
	z = l2
n:
	A = z
o:
	c = A
	goto a
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = N - 48
	switch j {
	case 0, 1, 2, 3, 4:
		goto q
	case 5:
		goto r
	case 6, 7, 8, 9:
		goto s
	default:
		c = i
		goto a
	}
c:
	m.StepsLeft = b
	return l2
f:
	w = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= uint32(w) {
		goto t
	}
u:
	i = l1 + 1
	if uint32(i) < uint32(l2) {
		goto p
	}
	goto c
e:
	H = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 2 {
		goto v
	}
w:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = (J - 48) & 255
	if 9 < uint32(v) {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 2 {
		goto x
	}
y:
	goto b
d:
	F = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(d) <= 2 {
		goto z
	}
A:
	m.StepsLeft = b
	return l1 + 1
z:
	G = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l0+d)+1)) = uint8(F)
	goto A
v:
	I = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0+e)+1)) = uint8(H)
	goto w
x:
	K = g + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l0+g)+1)) = uint8(v)
	goto y
t:
	L = h + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0+h)+1)) = uint8(w)
	goto u
s:
	U = j & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(p) <= 2 {
		goto B
	}
C:
	m.StepsLeft = b
	return l1 + 2
r:
	Q = 5
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) <= 2 {
		goto D
	}
E:
	n = l1 + 2
	if uint32(l2) <= uint32(n) {
		c = l2
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = (S - 48) & 255
	if 5 < uint32(x) {
		c = n
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(o) <= 2 {
		goto F
	}
G:
	m.StepsLeft = b
	return l1 + 3
q:
	O = j & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) <= 2 {
		goto H
	}
I:
	goto b
H:
	P = k + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0+k)+1)) = uint8(O)
	goto I
D:
	R = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0+l)+1)) = uint8(Q)
	goto E
F:
	T = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0+o)+1)) = uint8(x)
	goto G
B:
	V = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0+p)+1)) = uint8(U)
	goto C
k:
	X = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0+q)+1)) = uint8(W)
	goto l
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = (Y - 48) & 255
	if !(9 < uint32(y)) {
		m.StepsLeft = b - 1
		Fn2285(m, l0, y)
		a = m.M
		b = m.StepsLeft
		z = l1 + 2
		goto n
	}
	A = r
	goto o
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = (Z - 48) & 255
	if !(9 < uint32(B)) {
		m.StepsLeft = b - 1
		Fn2285(m, l0, B)
		a = m.M
		b = m.StepsLeft
		C = l1 + 3
		goto i
	}
	D = s
	goto j
}
func Fn2874(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, e, l, A, n, o, B, p, q, r, C, s, h, t, D int32
	var E, i, f, u, g, F, G, j, v, H, d, I, J, K, L, w int32
	var N, x, k, y int32
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto e
	}
	n = l0 + 48
	o = 1
	if e == o {
		u = 0
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch B - 2 {
	case 0:
		goto f
	case 1:
		i = e
		f = o
		goto b
	default:
	}
	p = 2
	q = l0 - -64
	m.StepsLeft = a - 1
	r = Fn712(m, q, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r != 2 {
		goto g
	}
	s = 9
	h = p
	t = q
h:
	m.StepsLeft = a - 1
	Fn691(m, s, h, 0, h, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	if k != 0 {
		goto j
	}
	y = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto i
l:
	j = 0
	m.StepsLeft = a - 1
	v = Fn790(m, n, j, f, c+12, j, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if I != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4699(m, d+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = w
	N = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if N&64 != 0 {
		goto n
	}
	x = 262
o:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = x
	k = v
	goto c
d:
	g = 0
	m.StepsLeft = a - 1
	F = Fn790(m, n, g, u, g, g, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = F
	goto c
b:
	if 3 <= uint32(i) {
		goto l
	}
	u = f
	goto d
f:
	i = e
	f = 0
	goto b
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = E
	f = base.B2i32(r != 0)
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	Fn690(m, l, 3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = l
		h = 0
		t = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
m:
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn800(m, d, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = v
	goto c
n:
	x = 6
	goto o
j:
	y = 3
	goto k
}
func Fn2959(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, h, i, x, j, k, l, n, y, o, p, q, z int32
	var c, d, r, s, A, e, t, B, C, D, E, F, G, H, I, J int32
	var K, u, L int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto d
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto e
	}
	j = 1
	k = 9
	l = i
	n = 6
f:
	m.StepsLeft = b - 1
	Fn691(m, k, j, 0, n, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, _consts[38]))
	if p == 0 {
		goto g
	}
	c = p
h:
	m.StepsLeft = b - 1
	d = Fn4552(m, o, 8611746, 6)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 10 {
		goto i
	}
	e = d
	t = r
j:
	if t != 7 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	C = Fn4552(m, B, 8711949, 10)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	E = Fn4552(m, D, 8679447, 11)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn4552(m, F, 8543078, 13)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn4525(m, 8419817, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn690(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = 0
		j = h
		k = f
		l = 0
		n = h
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	q = Fn3214(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = q
	c = q
	goto h
b:
	m.StepsLeft = b - 1
	I = Fn2951(m, c, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto k
	}
l:
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	e = s + 8
	t = A
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	goto l
}
func Fn2974(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, y, j, k, l, n, o, p, q, r, z, c, e, A int32
	var B, C, s, D, E, F, G, H, I, J, K, t, u, L, f, N int32
	var v, O, P, Q, g, R, w, x int32
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	if h == 1 {
		c = d
		goto b
	}
	k = l0 - -64
	l = 9
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if n == l {
		goto f
	}
	if n == 1 {
		c = d
		goto b
	}
	o = k
	p = 15
	q = l
	r = 2
g:
	m.StepsLeft = a - 1
	Fn691(m, q, r, 0, p, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch A - 6 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	m.StepsLeft = a - 1
	F = Fn4719(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
h:
	m.StepsLeft = a - 1
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(b, _consts[38]))
	if t != 0 {
		f = t
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn3214(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[38])) = u
	f = u
d:
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	v = 0
	m.StepsLeft = a - 1
	O = Fn3206(m, N+16, v, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3102(m, f)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = O
k:
	if g != 0 {
		goto l
	}
	x = 2
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
c:
	m.StepsLeft = a
	return
e:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		j = 0
		o = j
		p = d
		q = i
		r = j
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	c = k
	goto b
i:
	B = *(*int32)(unsafe.Add(b, _consts[39]))
	C = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	s = Fn102(m, e, 8611746, B, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(s)+40))
	g = E
	goto k
j:
	I = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	J = Fn101(m, c, 8421123, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
	goto d
l:
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if R != 0 {
		goto n
	}
	w = 3
o:
	x = w
	goto m
n:
	w = 2
	goto o
}
func Fn3042(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, c, k, x, l, y, d, z, n, o, A, B, f, p, C int32
	var q, D, g, h, i, j, E, F, G, H, I, r, s, t, u, v int32
	var J, K, L, N int32
	e = 0
	w = m.G0
	c = w - 4208
	m.G0 = c
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != k {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	f = B
f:
	p = 16
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = f + p
	m.StepsLeft = b - 1
	D = Fn23713(m, q)
	a = m.M
	b = m.StepsLeft
	if C == D {
		goto g
	}
	g = 9
	h = d
	i = 1
	j = p
c:
	m.StepsLeft = b - 1
	Fn691(m, g, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 4208
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	F = Fn1442(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	H = Fn1445(m, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 52
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if s == 0 {
		goto j
	}
	u = s
k:
	if uint32(r) <= 76 {
		goto l
	}
	v = 0
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[44]))))
	K = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.StepsLeft = b - 1
	L = Fn23601(m, J+44714472, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8524179, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = k
		h = e
		i = e
		j = e
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, d, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto f
	}
	g = 9
	h = d
	i = n
	j = 16
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	t = 62910020
	*(*int32)(unsafe.Add(a, _consts[43])) = t
	u = t
	goto k
l:
	v = r
	goto m
}
func Fn3043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, c, k, x, l, y, d, z, n, o, A, B, f, p, C int32
	var q, D, g, h, i, j, E, F, G, H, I, r, s, t, u, v int32
	var J, K, L, N int32
	e = 0
	w = m.G0
	c = w - 4208
	m.G0 = c
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != k {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	f = B
f:
	p = 16
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = f + p
	m.StepsLeft = b - 1
	D = Fn23713(m, q)
	a = m.M
	b = m.StepsLeft
	if C == D {
		goto g
	}
	g = 9
	h = d
	i = 1
	j = p
c:
	m.StepsLeft = b - 1
	Fn691(m, g, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 4208
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	F = Fn1442(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	H = Fn1445(m, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 52
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if s == 0 {
		goto j
	}
	u = s
k:
	if uint32(r) <= 76 {
		goto l
	}
	v = 0
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[44]))))
	K = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.StepsLeft = b - 1
	L = Fn23601(m, J+44714472, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8524179, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = k
		h = e
		i = e
		j = e
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, d, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto f
	}
	g = 9
	h = d
	i = n
	j = 16
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	t = 62910020
	*(*int32)(unsafe.Add(a, _consts[43])) = t
	u = t
	goto k
l:
	v = r
	goto m
}
func Fn3126(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, j, A, k, l, B, C, e, D, E, F, G, n, o, p int32
	var q, r, s, t, H, c, I, u, J, f, v, g, w, K, d, h int32
	var L, N, x, O, P, Q, R, S, y int32
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != i {
		goto d
	}
	l = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if n != 0 {
		goto g
	}
	o = 9
h:
	if n != 0 {
		goto i
	}
	p = 14
j:
	q = p
	r = o
	s = l
	t = 1
k:
	m.StepsLeft = b - 1
	Fn691(m, r, t, 0, q, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if I&128 != 0 {
		goto l
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if v == f {
		d = f
		h = 1
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if g == 0 {
		d = f
		h = 1
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	d = g
	h = 0
c:
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	if N&1 != 0 {
		goto m
	}
	x = 67
n:
	m.StepsLeft = b - 1
	O = Fn3171(m, c, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3102(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
p:
	if O != 0 {
		goto q
	}
	y = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		q = k
		r = i
		s = 0
		t = k
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[39]))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == F {
		goto b
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
g:
	o = 1
	goto h
i:
	p = 0
	goto j
l:
	u = 0
	m.StepsLeft = b - 1
	Fn23443(m, u, 2, 8762407, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
m:
	x = 83
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn94(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
q:
	y = 2
	goto r
}
func Fn3216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, c, p, j, q, r, s, t, h, u, k, v, w, x, y int32
	var z, A, f, B, C, g, D, l, E, d, F, n, G, H, I, J int32
	var i, K, L, N int32
	_ = L
	o = m.G0
	e = o - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(p) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		h = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = t
b:
	m.StepsLeft = b - 1
	u = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4552(m, h, l1, u)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto e
	}
	f = k
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if B == 10 {
		goto g
	}
	g = l3
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if D != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(F) < 2 {
		goto k
	}
	m.StepsLeft = b - 1
	n = Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		i = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I - 1
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	i = J
c:
	m.StepsLeft = b - 1
	K = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn4595(m, i, l2, K, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	h = c
	goto b
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z = Fn4595(m, x, l1, y, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = C + 8
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	goto j
k:
	i = d
	goto c
}
func Fn3331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, v, w, x, c, y, h, z, A, B, f, e, l int32
	var i, n, o, j, d, C, p, g, q, r, D int32
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 92 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4553(m, k, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
d:
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = (B + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(l-i) {
		goto g
	}
	n = f + 16
	o = l - e
	if uint32(o) < uint32(n) {
		goto h
	}
	j = o
i:
	m.StepsLeft = b - 1
	d = Fn5030(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	p = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = p + f
	g = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
a:
	m.StepsLeft = b
	return c
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	u = Fn4551(m, k, l0+17, t-1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	if h == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto j
h:
	j = n
	goto i
k:
	base.MemoryFill(m, g, int32(0), q)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(D+r))) = g
	m.StepsLeft = b
	return c
}
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, l, u, v, w, x, c, y, h, z, A, B, f, e, n int32
	var i, o, p, j, d, C, q, g, r, s, D int32
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 92 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4551(m, k, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
d:
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = (B + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(n-i) {
		goto g
	}
	o = f + 16
	p = n - e
	if uint32(p) < uint32(o) {
		goto h
	}
	j = p
i:
	m.StepsLeft = b - 1
	d = Fn5030(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	q = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = q + f
	g = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
a:
	m.StepsLeft = b
	return c
c:
	l = 1
	m.StepsLeft = b - 1
	u = Fn4551(m, k, l0+l, l1-l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	if h == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto j
h:
	j = o
	goto i
k:
	base.MemoryFill(m, g, int32(0), r)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(D+s))) = g
	m.StepsLeft = b
	return c
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, A, d, o, p, B, j, t, h, C, q, r, u int32
	var v, f, k, D, E, w, g, F, G, H, I, J, i, K, L, N int32
	var s, l, O, P, Q, x, R, S, T, n int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch z - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn3317(m, l0, e, c, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	switch H - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	n = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(P) <= uint32(l) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q + l<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R != 0 {
		n = x
		goto d
	}
f:
	m.StepsLeft = b - 1
	S = Fn4606(m, l0, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	n = S
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	l = s
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N
	goto g
b:
	m.StepsLeft = b - 1
	K = Fn4593(m, l0, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	n = K
	goto d
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	e = G + 8
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		i = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto n
	}
o:
	j = d + 16
	t = c + 12
	h = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = base.B2i32(C == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(j+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto a
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto a
	}
	f = r - 48
	k = q + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == k {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	w = (E - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto a
	}
	f = f*10 + w
	k = k + 1
	goto p
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	s = A
	goto g
n:
	if o != 45 {
		i = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((B-58)&255) < 246 {
		i = d
		goto b
	}
	goto o
r:
	if g == 0 {
		i = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = F
	goto e
a:
	goto r
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 45 {
		goto s
	}
	if f < 0 {
		g = h
		goto a
	}
t:
	g = 1
	goto a
s:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto t
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	i = J
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn3649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4771(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 1
	if k < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4403(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn3701(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, n, o, p, q, J, d, g, r, K, s, h int32
	var t, e, f, L, u, N, O, v, i, w, j, k, x, l, P, y int32
	var z, Q, A, R, S, T, B, C, U, V, W, X, Y, D, Z, E int32
	var aa, ab, ac int32
	_, _ = G, Y
	F = m.G0
	c = F - 16
	m.G0 = c
	G = 46101748
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if o&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = o & 4437
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if p == 0 {
		goto f
	}
	l = p
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	if P != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	if y == 0 {
		goto h
	}
	B = l
	C = y
i:
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	W = Fn4587(m, C, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto a
	}
	Y = 46102104
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = Z
	E = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+36)))
	*(*uint8)(unsafe.Add(a, uint32(E)+37)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[49]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+38)) = uint8(ac)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	d = *(*int32)(unsafe.Add(a, uint32(J)+80))
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(g+(r|K)<<2)))
	if s == -1 {
		goto c
	}
	h = s + g
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == d {
		j = h
		goto d
	}
	e = h
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(L != r) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn23700(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		j = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	i = v + g
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w != d {
		e = i
		f = w
		goto j
	}
	j = i
d:
	k = j
k:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[49])) = x
	l = x
	goto g
c:
	k = 0
	goto k
h:
	m.StepsLeft = b - 1
	z = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = z
	A = 0
	m.StepsLeft = b - 1
	Fn4555(m, z, 8, A, A)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[50]))
		T = *(*int32)(unsafe.Add(a, _consts[49]))
		B = T
		C = S
		goto i
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, I, t, u, J, e, j, v, K, w, k, x, g, h, L int32
	var y, N, O, z, l, A, n, o, P, Q, f, R, p, S, T, B int32
	var U, V, W, d, i, X, C, Y, Z, D, E, F, q, aa, r, ab int32
	var ac, c, G, ad int32
	s = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if t == s {
		goto f
	}
	d = t
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = i + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 1 {
		goto h
	}
	F = C
i:
	q = F << 4
	aa = *(*int32)(unsafe.Add(a, _consts[52]))
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(aa-r) < uint32(q) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = r + q
	c = r
	G = s
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
f:
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(J)+16))
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(v|K)<<2)))
	if w == -1 {
		goto a
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == e {
		n = k
		goto b
	}
	g = k
	h = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(L != v) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != N {
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn23700(m, h+16, e+16, y)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = g
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto a
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != e {
		g = l
		h = A
		goto l
	}
	n = l
b:
	o = n
m:
	if o == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if p&1 != 0 {
		goto o
	}
	B = p
p:
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3333(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(V+W))) = f
	d = f
	goto g
a:
	o = 0
	goto m
n:
	m.StepsLeft = b - 1
	P = Fn3704(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = b
		return P
	}
e:
	m.StepsLeft = b
	return 0
o:
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, uint32(S+p)))
	B = T
	goto p
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(D) < uint32(i) {
		goto q
	}
	E = i
r:
	F = Z + C - E
	goto i
q:
	E = D
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	ab = Fn3276(m, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	c = ab
	G = 262144
	goto k
}
func Fn3766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, g, p, e, q, r, s, t, h, j, u, f, v, k, w int32
	var l, x, d, y, z, A, B, C, D, n, E, o, F, G, H int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if p&1 != 0 {
		goto d
	}
	if g == 0 {
		goto e
	}
	h = c
	j = g
f:
	if j == 10 {
		goto g
	}
	f = h
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	d = f
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	m.StepsLeft = b - 1
	A = Fn4602(m, z, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3311(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if D == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	d = c
	goto b
d:
	if g == 10 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	e = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	d = c
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto k
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn3321(m, i, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	h = 46101488
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	f = u + 8
	goto h
}
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, d, k, l, w, c, n, o, x, p, e, q, y, z, f int32
	var A, B, g, C, D, E, F, h, G, r, s, H, I, J, K, i int32
	var L, t, N, u, O, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 12 {
		goto e
	}
	c = d
	n = k
f:
	switch n&255 - 8 {
	case 0:
		p = c
		goto c
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3539(m, c, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4697(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = y + z
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, q, 2, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4080(m, e, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if x != 8 {
		goto h
	}
	p = o + 8
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	c = l
	n = w
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D == 15 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h != 0 {
		goto k
	}
	s = 0
l:
	m.StepsLeft = b - 1
	Fn3653(m, g, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 1
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if G&33554431 != 0 {
		goto m
	}
	r = 0
n:
	s = r
	goto l
m:
	r = h
	goto n
}
func Fn4089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, d, k, l, w, c, n, o, x, p, e, q, y, z, f int32
	var A, B, g, C, D, E, h, F, r, s, G, H, I, J, i, K int32
	var t, L, u, N, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 12 {
		goto e
	}
	c = d
	n = k
f:
	switch n&255 - 8 {
	case 0:
		p = c
		goto c
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3539(m, c, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if K == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4697(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = y + z
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, q, 2, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4090(m, e, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if x != 8 {
		goto h
	}
	p = o + 8
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	c = l
	n = w
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D == 15 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h != 0 {
		goto k
	}
	s = 0
l:
	m.StepsLeft = b - 1
	Fn3655(m, g, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 1
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if F&33554431 != 0 {
		goto m
	}
	r = 0
n:
	s = r
	goto l
m:
	r = h
	goto n
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, t, u, g, v, w, h, i, x, y, z, A, B, C, j int32
	var c, d, D, k, E, l, F, G, H, I, n, J, o, p, K, q int32
	var L, r, s, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 8 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = h & 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, w, i, x+h&-2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = C
	c = A ^ i
e:
	d = l0 + j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if D == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4697(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	if H != 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if K != 1 {
		r = p
		goto c
	}
	s = p
i:
	m.StepsLeft = b - 1
	N = Fn3344(m, l0, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = e
	c = u & 1
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
c:
	m.StepsLeft = b
	return r
j:
	if c == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if L == 1 {
		s = q
		goto i
	}
	r = q
	goto c
g:
	if n == 34 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	o = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = o
	m.StepsLeft = b
	return l1 + 28
l:
	o = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, e, t, f, g, u, h, i, v, w, x, y, z int32
	var A, B, c, C, D, j, E, k, l, F, n, G, o, p, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 8 {
	case 0:
		f = d
		goto a
	default:
	case 2:
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = B & 1
b:
	C = *(*int32)(unsafe.Add(a, _consts[45]))
	if C != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if F != 1 {
		o = l
		goto c
	}
	p = l
i:
	m.StepsLeft = b - 1
	H = Fn3344(m, l0, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = b
	return H
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = A & 1
	goto b
a:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = h & 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, u, i, v+h&-2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	c = y ^ i
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if t != 8 {
		goto j
	}
	f = e + 8
	goto a
d:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D
c:
	m.StepsLeft = b
	return o
k:
	if c == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if G == 1 {
		p = n
		goto i
	}
	o = n
	goto c
g:
	if j == 34 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
h:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, e, k, l, D, c, n, o, p, E, q, h, F, G int32
	var H, I, r, f, J, K, s, L, i, N, t, O, u, P, Q, R int32
	var v, S, w, T, U, g, V, W, x, X, j, Y, y, Z, z, aa int32
	var ab, ac, A int32
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k - 8 {
	case 0:
		v = e
		goto c
	default:
		c = e
		n = k
	case 2:
		goto g
	}
h:
	if n == 8 {
		v = c
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto i
	}
	q = c
	h = o
j:
	switch h {
	case 0:
		r = 8615200
		goto d
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	I = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	f = I
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4523(m, 8516968, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if N == s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4697(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = R
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	g = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	x = 262
p:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4697(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ac + 28
	goto n
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	c = l + 8
	n = D
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	h = E
	goto j
d:
	f = r
	goto a
l:
	r = 8660671
	goto d
k:
	f = 8674610
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = H + 16
	goto a
b:
	m.StepsLeft = b
	return 0
o:
	x = 6
	goto p
}
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, u, c, v, g, h, w, i, x, j, y, z, A, d, B int32
	var e, C, k, D, l, E, F, G, H, n, I, o, p, J, q, K int32
	var r, s, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4241(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4697(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	if G != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if d != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if J != 1 {
		r = p
		goto d
	}
	s = p
k:
	m.StepsLeft = b - 1
	L = Fn3344(m, l0, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	z = Fn4240(m, y, f, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
d:
	m.StepsLeft = b
	return r
l:
	if d == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if K == 1 {
		s = q
		goto k
	}
	r = q
	goto d
i:
	if n == 34 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, g, x, y, c, d, z, A, B, l, C, n, D, o, p int32
	var h, E, F, j, e, q, r, s, G, k, t, H, i, I, u, J int32
	var K, L, N, O, P, v int32
	var Q int64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x == 7 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3811(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = P
h:
	m.StepsLeft = b
	return v + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3305(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3807(m, g, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y != 4 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = n + (D|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto l
	}
	h = p + n
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == E {
		goto m
	}
n:
	o = h + 12
	goto k
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q&65280 == 0 {
		i = e
		goto e
	}
	if q&255 == 10 {
		goto o
	}
	k = e
p:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	i = k
e:
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(u))) = Q
	v = l1
	goto h
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(c) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = B + c<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if C != 0 {
		e = l
		goto d
	}
	goto b
q:
	if j == 0 {
		goto b
	}
	e = j
	goto d
f:
	goto q
l:
	j = 0
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if F == 0 {
		j = h
		goto f
	}
	goto n
o:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = r + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if G == 0 {
		i = s
		goto e
	}
	k = s
	goto p
a:
	m.StepsLeft = b
	return 0
}
func Fn4404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, r, h, s, i, t, u, v, w, x, f, j, y, k int32
	var z, A, B, C, g, l, D, n, o, E, p, e int32
	var F int64
	_, _ = u, z
	q = m.G0
	c = q - 48
	m.G0 = c
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	m.StepsLeft = b - 1
	d = Fn4817(m, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if t&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn4819(m, h, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn4523(m, 8662686, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = -2147483648
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		e = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		e = g
		goto b
	}
	if l&128 != 0 {
		p = g
		goto c
	}
	o = g
e:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = o
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	e = p
	goto b
d:
	m.StepsLeft = b - 1
	u = Fn4819(m, h, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	m.StepsLeft = b - 1
	Fn4523(m, 8662526, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 2147483647
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		e = f
		goto b
	}
	if j&128 == 0 {
		o = f
		goto e
	}
	p = f
	goto c
}
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, h, t, q, f, i, u, v, g, j, w, x, e, k, l int32
	var r, y, z, n, o, s, A, B, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(d) < uint32(c) {
		goto e
	}
	h = d
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = t & 4
	if q != 0 {
		goto g
	}
	g = d
	j = d*24 + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == h {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		e = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto h
e:
	h = c
	goto f
a:
	m.StepsLeft = a
	return -1
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if q != 0 {
		goto i
	}
	n = e
	o = e*24 + 32
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == c-1 {
		goto c
	}
	s = n + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+o))))
	if B == 0 {
		n = s
		o = o + 24
		goto j
	}
	p = s
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return 0
g:
	f = d
	i = d<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v != 0 {
		e = f
		goto b
	}
	f = f + 1
	i = i + 16
	goto k
c:
	p = c
	goto d
i:
	k = e
	l = e<<4 + 24
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == c-1 {
		goto c
	}
	r = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+l))))
	if z == 0 {
		k = r
		l = l + 16
		goto l
	}
	p = r
	goto d
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, c, L, N, O, p, P, q, Q, r, s, f, R, S int32
	var g, t, d, T, U, h, k, V, u, e, W, X, Y, v, Z, w int32
	var aa, x, y, i, ab, ac, l, z, ad, ae, af, A, ag, ah, B, ai int32
	var aj, ak, C, al, D, am, E, F, j, an, ao, n, G, ap, aq, ar int32
	var H, as, at, I, au int32
	_ = K
	o = 46102712
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[57])) = J
	K = 46102664
	c = int32(uint32(l0) >> 3)
	L = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if L&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	r = q + (Q|c)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	f = s + q
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == R {
		goto k
	}
l:
	r = f + 12
	goto j
a:
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	au = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (au - I) >> 4
	m.StepsLeft = b
	return
m:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = t & -4
	switch t&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
c:
	goto m
b:
	g = 0
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(N) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[59]))
	p = O + c<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if P != 0 {
		g = p
		goto c
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if S == 0 {
		g = f
		goto c
	}
	goto l
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ai&4 != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (am|c)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	j = F + D
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c == an {
		goto r
	}
s:
	E = j + 12
	goto q
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = U
	k = T * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if V == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&3 != 1 {
		goto e
	}
	e = u & -4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W&4 != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = w + (aa|c)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto f
	}
	i = y + w
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == ab {
		goto w
	}
x:
	x = i + 12
	goto v
e:
	B = 24
	h = h + B
	k = k - B
	goto t
y:
	z = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	if z == ad {
		goto z
	}
	A = z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	ag = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 13
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = ah + 16
	goto e
g:
	goto y
f:
	l = 0
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(X) <= uint32(c) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = Y + c<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Z != 0 {
		l = v
		goto g
	}
	goto f
w:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ac == 0 {
		l = i
		goto g
	}
	goto x
z:
	m.StepsLeft = b - 1
	Fn4694(m, o)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[57]))
		A = af
		goto A
	}
B:
	m.StepsLeft = b
	return
C:
	G = *(*int32)(unsafe.Add(a, _consts[57]))
	ap = *(*int32)(unsafe.Add(a, _consts[62]))
	if G == ap {
		goto D
	}
	H = G
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 13
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = at + 16
	goto a
h:
	goto C
d:
	n = 0
	goto h
p:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aj) <= uint32(c) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ak + c<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if al != 0 {
		n = C
		goto h
	}
	goto d
r:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ao == 0 {
		n = j
		goto h
	}
	goto s
D:
	m.StepsLeft = b - 1
	Fn4694(m, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	H = ar
	goto E
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, w, n, o, x, e, f, y, h, z, A, B, p, C, q int32
	var D, r, s, i, E, F, g, c, G, H, I, t, u, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, d int32
	var j, W, v float64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto f
	}
	n = l1
	o = k
g:
	if o != 8 {
		goto h
	}
	e = 0
	f = l0 - 48
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	h = int32(uint32(y) >> 3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = q + (D|h)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	i = s + q
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == E {
		goto k
	}
l:
	r = i + 12
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = w
	goto g
h:
	m.StepsLeft = b - 1
	Fn4523(m, 8460252, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return d
m:
	if g == 0 {
		d = e
		goto a
	}
	if l2 != 0 {
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = base.B2i32(V != 1)
	goto a
d:
	goto m
c:
	g = 0
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(A) <= uint32(h) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = B + h<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		g = p
		goto d
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if F == 0 {
		g = i
		goto d
	}
	goto l
n:
	c = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 3 {
	case 0:
		goto b
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
	default:
		d = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	c = U + 8
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b
	return base.B2i32(T != 0)
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 17 {
		d = 1
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4738(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	m.StepsLeft = b
	return Q
s:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto b
	}
	if u == 0 {
		d = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if J != 48 {
		goto b
	}
	d = e
	goto a
q:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	v = j
w:
	if base.F64_eq(v, float64(0)) != 0 {
		d = e
		goto a
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
v:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	v = W
	goto w
}
func Fn4734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = n | o<<4&240
	switch e - 68 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch e - 84 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = 2
	}
c:
	return d
b:
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
	goto c
a:
	j = 5
	goto d
f:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
h:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
e:
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto i
	case 1:
		d = f
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
j:
	h = base.I32_div_s(c, b)
	if c == h*b {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto d
}
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, w, x, f, y, z, d, g, k, c, A, B, l, n, o int32
	var p, q, h, r, s, C, t, D, u, v, i int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 == 0 {
		i = j
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = x
f:
	u = t
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	i = v
a:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = D
	v = -1
	goto g
i:
	f = l0 + 16
	if 3 <= uint32(e) {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8696135, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w == 0 {
		goto i
	}
	goto e
l:
	d = l0 + 17
	g = e - 2
	m.StepsLeft = b - 1
	k = Fn23699(m, d, 0, g)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
	c = g
n:
	if uint32(c) < uint32(g) {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8696106, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y != 0 {
		goto l
	}
	goto k
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	n = c + d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o - c - 2
	m.StepsLeft = b - 1
	q = Fn23699(m, n, l, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto r
	}
	h = p
s:
	if h+c+2 != o {
		goto t
	}
	r = 0
u:
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + s + 2
	if l3 == 0 {
		i = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = C - s - 2
	goto f
m:
	c = k - d
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+f+1))))
	if A == 0 {
		goto q
	}
	goto p
r:
	h = q - n
	goto s
t:
	r = h + 1
	goto u
h:
	m.StepsLeft = b
	return -1
}
func Fn4888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, q, r, g, k, s, e, c, h, d, t, u, v, w, l int32
	var x, y, z, A, n, B, C, D, f, E, F, o, G, H, i int32
	_ = p
	p = 46101048
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	if j <= 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	g = q + r*(j-1)
g:
	if g == 0 {
		goto c
	}
	k = l1 + 8
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	e = l0
	c = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(c) {
		goto i
	}
j:
	m.StepsLeft = b
	return base.B2i32(e == 0)
c:
	m.StepsLeft = b
	return 1
f:
	g = 0
	goto g
b:
	e = i
	c = c - 12
	goto h
d:
	if e < 2 {
		goto c
	}
	if h != 0 {
		goto k
	}
l:
	i = e - 1
	goto b
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h - 159 {
	case 0:
		goto m
	case 1, 2:
		goto d
	case 3:
		goto n
	default:
	}
	if h != 62 {
		goto d
	}
	goto j
m:
	m.StepsLeft = b - 1
	n = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 671
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	i = e
	goto b
n:
	m.StepsLeft = b - 1
	d = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(u)
	v = 162
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	if l1 == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(l)
	if l == 1 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	i = e
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	x = Fn4830(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	goto e
k:
	m.StepsLeft = b - 1
	f = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(F)
	o = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	*(*uint8)(unsafe.Add(a, uint32(f)+25)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	goto l
}
func Fn5054(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, t, u, v, w, x, y, h, i, j, k, l, z, f, n int32
	var A, e, g, B, C, o, D, p, q, E, F, r, s int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 0 {
		goto e
	}
	h = d
	i = d
	j = d
	k = d
	l = d
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	if z != 1 {
		goto a
	}
	f = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 30 {
		goto a
	}
	n = f << 2
	A = *(*int32)(unsafe.Add(a, uint32(n+(b+20))))
	e = A
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	o = e + C - 4
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B ^ D ^ o
	q = 16711935
	if g == base.I32_rotr(p&q, int32(8))|base.I32_rotr(p, int32(24))&q {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	Fn4979(m, 8753069)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+224))
	v = *(*int32)(unsafe.Add(a, uint32(b)+220))
	w = *(*int32)(unsafe.Add(a, uint32(b)+208))
	x = *(*int32)(unsafe.Add(a, uint32(b)+212))
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	h = y
	i = w
	j = x
	k = u
	l = v
	goto f
a:
	m.StepsLeft = c - 1
	Fn4985(m, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
h:
	f = f + 1
	goto g
c:
	m.StepsLeft = c
	return
i:
	if h|j == 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	s = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto j
k:
	r = 0
	if i == r {
		s = r
		goto l
	}
	goto d
	goto d
}
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, o, c, r, i, s, t, f, u, j, v, w, k, p int32
	var g, q, x, h, y, z, e int32
	d = 0
	if l2 < d {
		goto d
	}
	c = l2
e:
	if l0 != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return e
h:
	m.StepsLeft = a - 1
	k = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if c^2147483647 < k {
		e = d
		goto a
	}
	p = 0
	if p < k {
		goto i
	}
	g = p
j:
	q = g + c
	x = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	h = m.T0[x].(func(*base.Module, int32) int32)(m, q+1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		e = d
		goto a
	}
	if g != 0 {
		goto k
	}
l:
	if c != 0 {
		goto m
	}
n:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(h+q))) = uint8(z)
	e = h
	goto a
c:
	m.StepsLeft = a - 1
	f = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if f < 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32) int32)(m, f+1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j == 0 {
		e = d
		goto a
	}
	if f != 0 {
		goto o
	}
p:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(w)
	m.StepsLeft = a
	return j
f:
	if l1 == 0 {
		goto c
	}
	if c != 0 {
		goto h
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c+1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i == 0 {
		e = d
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(t)
	m.StepsLeft = a
	return i
s:
	if l0 != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	if l1 == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	l = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	n = 0
	if n < l {
		goto t
	}
	o = n
u:
	c = o
	goto e
t:
	o = l
	goto u
b:
	m.StepsLeft = a
	return 0
q:
	base.MemoryCopy(m, i, l1, c)
	goto r
o:
	base.MemoryCopy(m, j, l0, f)
	goto p
i:
	g = k
	goto j
k:
	base.MemoryCopy(m, h, l0, g)
	goto l
m:
	base.MemoryCopy(m, h+g, l1, c)
	goto n
}
func Fn5108(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, x, h, i, d, j, k, y, c, l, z, A, n, B, C int32
	var D, E, F, e, o, G, p, H, I, q, J, r, f, s, K, L int32
	var N, t, O, P, u, Q, R, v, S, T, U, V int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if v != 0 {
		goto i
	}
b:
	U = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < i {
		goto j
	}
	p = h
k:
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
j:
	d = 0
	j = i
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(y+d)))
	if c != 0 {
		goto m
	}
	e = j
n:
	o = k + 1
	if o < e {
		d = d + 4
		j = e
		k = o
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = G
	goto k
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 0 {
		goto o
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = F
	goto n
o:
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto r
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < J {
		goto s
	}
	u = q
t:
	Q = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	r = 0
	f = r
	s = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(K+f)))
	m.StepsLeft = b - 1
	Fn5114(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = s + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t < O {
		f = f + 4
		s = t
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = P
	goto t
i:
	S = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, c, g, p, q, h, r, i, j, s, k, t, u, l, v int32
	var w, f, x, n, y, d int32
	o = m.G0
	e = o - 16
	m.G0 = e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(c) < 194 {
		goto a
	}
	if uint32(c) <= 223 {
		goto c
	}
	if uint32(c) <= 239 {
		goto d
	}
	j = 4
	if uint32(l2) < uint32(j) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = s << 16
	if uint32(k|c<<24+191889408) < 4227858432 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (t|u<<8|k)&12632256 == 8421504 {
		d = j
		goto b
	}
a:
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if w&32 != 0 {
		d = l
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	f = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 5, 81, 2, f, f, f, f, 9034353, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = y | 32
	d = l
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	g = 2
	if uint32(l2) < uint32(g) {
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= p {
		goto a
	}
	d = g
	goto b
d:
	if uint32(l2) < 3 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	h = q << 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (h|r)&49344 != 32896 {
		goto a
	}
	i = (h | c<<16) & 991232
	if base.B2i32(i == 0)|base.B2i32(i == 860160) != 0 {
		goto a
	}
	d = 3
	goto b
e:
	m.StepsLeft = b
	return 0
}
func Fn5335(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, f, g, y, o, h, z, A, B, p, j, C, b, D, E, F int32
	var G, k, H, I, J, l, d, K, q, n, L, N, r, s, t, O int32
	var i, u, P, Q, v, R, S, T, w, e int32
	x = m.G0
	f = x - 16
	m.G0 = f
	g = -1
	if l0 == 0 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		e = g
		goto a
	}
	o = 4000
	if l1 <= o {
		goto h
	}
	h = l1
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		b = p
		goto c
	}
	m.StepsLeft = c - 1
	j = Fn5171(m, 6000)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if j != 0 {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	e = g
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return e
h:
	h = o
	goto i
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		e = u
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q != 0 {
		goto l
	}
	v = h
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	m.StepsLeft = c - 1
	R = Fn5291(m, l0, f+12, 0)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R != 0 {
		goto n
	}
	w = T
o:
	e = w
	goto a
j:
	u = 0
	goto e
c:
	m.StepsLeft = c - 1
	D = Fn5176(m, b, h)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D < 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	if b == k {
		l = k
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if H&3 != 0 {
		l = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = I + J
f:
	m.StepsLeft = c - 1
	d = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, G, l, h)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 < d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2890
	if 0 <= d {
		goto g
	}
	if d == -1 {
		goto q
	}
	q = 0 - d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
s:
	e = -1
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = B
	goto c
b:
	m.StepsLeft = c
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	e = g
	goto a
g:
	n = -1
	if b == 0 {
		i = n
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if L&7 != 0 {
		i = n
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(N-r) < uint32(d) {
		i = n
		goto d
	}
	s = d + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(O+s))) = uint8(t)
	i = t
d:
	if 0 <= i {
		u = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	goto s
q:
	q = 1500
	goto r
l:
	v = -1
	goto m
n:
	w = -1
	goto o
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bC, f, g, an, ao, c, ap, h, s, bD, t, bE, aq, ar, as int32
	var at, au, av, aw, E, F, ax, ay, az, aA, u, G, aB, aC, aD, aE int32
	var H, I, aF, aG, J, K, L, aH, aI, N, O, P, aJ, bF, bG, bH int32
	var i, aK, j, v, w, bI, x, bJ, aL, aM, aN, aO, aP, aQ, aR, Q int32
	var R, aS, aT, aU, aV, y, S, aW, aX, aY, aZ, T, U, a0, a1, V int32
	var W, X, a2, a3, Y, Z, aa, a4, bK, bL, bM, k, a5, l, z, n int32
	var bN, A, bO, a6, a7, a8, a9, ba, bb, bc, ab, ac, bd, be, bf, bg int32
	var bh, ad, bi, bj, ae, af, ag, bk, bP, bQ, bR, o, bl, p, B, q int32
	var bS, C, bT, bm, bn, bo, bp, bq, br, bs, ah, ai, bt, bu, bv, bw int32
	var bx, aj, by, bz, ak, al, am, bA, bU, bV, bW, r, bB, D, bX, bY int32
	var d int32
	_ = bX
	e = 0
	bC = m.G0
	f = bC - 16
	m.G0 = f
	if base.B2i32(l2 == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		d = e
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if ao == an {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if c == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ap == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if h == 0 {
		goto h
	}
	s = 0
	bD = m.G0
	t = bD - 16
	m.G0 = t
	if base.B2i32(h == s)|base.B2i32(g == s) != 0 {
		i = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bE == 0 {
		i = s
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = base.I32_rotl(aq, int32(15))
	as = aq ^ 15104
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if at != 0 {
		goto l
	}
	az = ar
	aA = as
m:
	u = aA * 9
	G = base.I32_rotl(az+u, int32(7)) * 5
	if c == 0 {
		J = G
		K = u
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aB == 0 {
		J = G
		K = u
		goto i
	}
	aC = aB
	aD = G
	aE = u
	H = c + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = (aE + aC&255) * 9
	aF = base.I32_rotl(I+aD, int32(7)) * 5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aG != 0 {
		aC = aG
		aD = aF
		aE = I
		H = H + 1
		goto n
	}
	J = aF
	K = I
i:
	L = 0
	aH = K * 9
	aI = 5
	N = base.I32_rotl(J+aH, int32(7)) * aI
	O = N ^ aH + base.I32_rotl(N, int32(14))
	P = O ^ N + base.I32_rotl(O, int32(26))
	aJ = P ^ O + base.I32_rotl(P, aI)
	m.StepsLeft = b - 1
	bF = Fn5155(m, h, g, c, L, aJ^P+base.I32_rotl(aJ, int32(24)), t+12)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bG == L {
		i = L
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	i = bH
c:
	m.G0 = t + 16
	if i != 0 {
		d = i
		goto a
	}
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aK == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if j == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = 0
	bI = m.G0
	x = bI - 16
	m.G0 = x
	if base.B2i32(j == w)|base.B2i32(v == w) != 0 {
		k = w
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bJ == 0 {
		k = w
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = base.I32_rotl(aL, int32(15))
	aN = aL ^ 15104
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO != 0 {
		goto o
	}
	aU = aM
	aV = aN
p:
	y = aV * 9
	S = base.I32_rotl(aU+y, int32(7)) * 5
	if c == 0 {
		V = S
		W = y
		goto j
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		V = S
		W = y
		goto j
	}
	aX = aW
	aY = S
	aZ = y
	T = c + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = (aZ + aX&255) * 9
	a0 = base.I32_rotl(U+aY, int32(7)) * 5
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a1 != 0 {
		aX = a1
		aY = a0
		aZ = U
		T = T + 1
		goto q
	}
	V = a0
	W = U
j:
	X = 0
	a2 = W * 9
	a3 = 5
	Y = base.I32_rotl(V+a2, int32(7)) * a3
	Z = Y ^ a2 + base.I32_rotl(Y, int32(14))
	aa = Z ^ Y + base.I32_rotl(Z, int32(26))
	a4 = aa ^ Z + base.I32_rotl(aa, a3)
	m.StepsLeft = b - 1
	bK = Fn5155(m, j, v, c, X, a4^aa+base.I32_rotl(a4, int32(24)), x+12)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bL == X {
		k = X
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	k = bM
d:
	m.G0 = x + 16
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = k
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a5 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	if l == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = 0
	bN = m.G0
	A = bN - 16
	m.G0 = A
	if base.B2i32(l == n)|base.B2i32(z == n) != 0 {
		o = n
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bO == 0 {
		o = n
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a7 = base.I32_rotl(a6, int32(15))
	a8 = a6 ^ 15104
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a9 != 0 {
		goto r
	}
	bf = a7
	bg = a8
s:
	bh = bg * 9
	ad = 0
	bi = bh * 9
	bj = 5
	ae = base.I32_rotl(base.I32_rotl(bf+bh, int32(7))*5+bi, int32(7)) * bj
	af = ae ^ bi + base.I32_rotl(ae, int32(14))
	ag = af ^ ae + base.I32_rotl(af, int32(26))
	bk = ag ^ af + base.I32_rotl(ag, bj)
	m.StepsLeft = b - 1
	bP = Fn5155(m, l, z, n, ad, bk^ag+base.I32_rotl(bk, int32(24)), A+12)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bQ == ad {
		o = ad
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	o = bR
e:
	m.G0 = A + 16
	if o != 0 {
		d = o
		goto a
	}
k:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bl == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	if p == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 0
	bS = m.G0
	C = bS - 16
	m.G0 = C
	if base.B2i32(p == q)|base.B2i32(B == q) != 0 {
		r = q
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bT == 0 {
		r = q
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bn = base.I32_rotl(bm, int32(15))
	bo = bm ^ 15104
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bp != 0 {
		goto t
	}
	bv = bn
	bw = bo
u:
	bx = bw * 9
	aj = 0
	by = bx * 9
	bz = 5
	ak = base.I32_rotl(base.I32_rotl(bv+bx, int32(7))*5+by, int32(7)) * bz
	al = ak ^ by + base.I32_rotl(ak, int32(14))
	am = al ^ ak + base.I32_rotl(al, int32(26))
	bA = am ^ al + base.I32_rotl(am, bz)
	m.StepsLeft = b - 1
	bU = Fn5155(m, p, B, q, aj, bA^am+base.I32_rotl(bA, int32(24)), C+12)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bV == aj {
		r = aj
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	r = bW
g:
	m.G0 = C + 16
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = r
	goto a
l:
	au = at
	av = ar
	aw = as
	E = g + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = (aw + au&255) * 9
	ax = base.I32_rotl(F+av, int32(7)) * 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ay != 0 {
		au = ay
		av = ax
		aw = F
		E = E + 1
		goto v
	}
	az = ax
	aA = F
	goto m
o:
	aP = aO
	aQ = aM
	aR = aN
	Q = v + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = (aR + aP&255) * 9
	aS = base.I32_rotl(R+aQ, int32(7)) * 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aT != 0 {
		aP = aT
		aQ = aS
		aR = R
		Q = Q + 1
		goto w
	}
	aU = aS
	aV = R
	goto p
r:
	ba = a9
	bb = a7
	bc = a8
	ab = z + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = (bc + ba&255) * 9
	bd = base.I32_rotl(ac+bb, int32(7)) * 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if be != 0 {
		ba = be
		bb = bd
		bc = ac
		ab = ab + 1
		goto x
	}
	bf = bd
	bg = ac
	goto s
f:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	D = 0
	m.StepsLeft = b - 1
	bX = Fn5378(m, l0, l2, 534, 2, bB, D, D, D, 9027798, f)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto y
	}
	d = D
	goto a
t:
	bq = bp
	br = bn
	bs = bo
	ah = B + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = (bs + bq&255) * 9
	bt = base.I32_rotl(ai+br, int32(7)) * 5
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bu != 0 {
		bq = bu
		br = bt
		bs = ai
		ah = ah + 1
		goto z
	}
	bv = bt
	bw = ai
	goto u
y:
	m.StepsLeft = b
	return 0
}
func Fn5511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, C, Q, i, j, k, l, R, D, e, d, c, n, w, E int32
	var o, S, p, x, y, F, T, G, f, H, I, z, U, J, V, W int32
	var X, q, K, L, N, r, s, t, O, g, A, B, P, u int32
	h = 0
	v = 1
	if l1 == h {
		u = v
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
	if l0 == C {
		u = v
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if Q == 18 {
		u = v
		goto b
	}
	i = l0
	j = h
	k = h
	l = h
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if R != 1 {
		g = j
		A = k
		B = l
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if D == 0 {
		g = j
		A = k
		B = l
		goto c
	}
	e = j
	d = k
	c = l
	n = D
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < d {
		goto i
	}
j:
	if d < c {
		goto k
	}
	if c <= 0 {
		goto l
	}
	if 536870911 < uint32(c) {
		goto m
	}
	I = 1
	z = int32(uint32(c+I)>>(uint(I)%32)) + c
n:
	U = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	J = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, z<<2+4)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if J != 0 {
		q = J
		K = z
		goto f
	}
m:
	W = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	u = -1
b:
	m.StepsLeft = a
	return u
o:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a
	return base.B2i32(g == 0)
c:
	P = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if P != 0 {
		i = P
		j = g
		k = A
		l = B
		goto g
	}
	goto o
p:
	g = r
	A = s
	B = t
	goto c
d:
	O = *(*int32)(unsafe.Add(b, uint32(n)))
	if O != 0 {
		e = r
		d = s
		c = t
		n = O
		goto h
	}
	goto p
i:
	w = e
	E = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)+12))
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	p = *(*int32)(unsafe.Add(b, uint32(S)+12))
	if o == p {
		r = e
		s = d
		t = c
		goto d
	}
	if o == p {
		goto r
	}
	if o == 0 {
		goto s
	}
	if p == 0 {
		goto t
	}
	x = o
	y = p
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if F != T {
		goto v
	}
	G = 1
	if F != 0 {
		x = x + G
		y = y + G
		goto u
	}
	f = 1
a:
	if f != 0 {
		r = e
		s = d
		t = c
		goto d
	}
	H = E - 1
	if H != 0 {
		w = w + 4
		E = H
		goto q
	}
	goto j
r:
	f = 1
	goto a
s:
	f = 0
	goto a
t:
	f = 0
	goto a
v:
	f = 0
	goto a
f:
	L = 2
	*(*int32)(unsafe.Add(b, uint32(q+d<<(uint(L)%32)))) = n
	N = d + 1
	*(*int32)(unsafe.Add(b, uint32(q+N<<(uint(L)%32)))) = 0
	r = q
	s = N
	t = K
	goto d
k:
	q = e
	K = c
	goto f
l:
	z = 10
	goto n
e:
	m.StepsLeft = a
	return 0
}
func Fn5570(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, f, k, v, l, n, w, x, y, c, o, z, p, A int32
	var q, g, B, h, i, C, D, E, F, r, G, H, s, I, t, J int32
	var K, u, L, N, O, P int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		goto h
	}
	if d <= 0 {
		goto b
	}
	q = 0
	g = 28
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = B + g
	i = *(*int32)(unsafe.Add(b, uint32(h-4)))
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(h-28)))
	if C == 11 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	if r != 0 {
		goto k
	}
l:
	s = q + 1
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	if s < I {
		q = s
		g = g + 40
		goto i
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if u != 0 {
		goto o
	}
d:
	O = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	if 0 < d {
		goto p
	}
	p = j
q:
	m.StepsLeft = a - 1
	Fn5549(m, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
p:
	e = d
	f = 24
	k = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = v + f
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		c = e
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l-24)))
	if w != 11 {
		c = e
		goto e
	}
	m.StepsLeft = a - 1
	Fn5571(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = y
e:
	o = k + 1
	if o < c {
		e = c
		f = f + 40
		k = o
		goto r
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	p = z
	goto q
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn5571(m, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	J = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
o:
	L = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5600(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, o, j, k, p, f, q, r, s, g, t, u, v, c, w int32
	var l, n, x, y, z, h, A, B, C int32
	var e int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	j = 9059171
e:
	m.StepsLeft = b - 1
	k = Fn5074(m, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u - 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = k
	m.StepsLeft = b
	return g
b:
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return 0
d:
	j = l1
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+132))
	r = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5532(m, q, 0, r, 12, f+136)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return 0
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	if l1 != 0 {
		goto k
	}
	l = 9059171
l:
	m.StepsLeft = b - 1
	n = Fn5074(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	if n != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
k:
	l = l1
	goto l
m:
	m.StepsLeft = b
	return c
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)+132))
	B = *(*int32)(unsafe.Add(a, uint32(h)+128))
	m.StepsLeft = b - 1
	Fn5532(m, A, 0, B, 12, h+136)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5682(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, h, o, i, p, q, r, s, t, u, e, f, v, j, A int32
	var c, d, g, w, x, B, C, k, y, z, D int32
	if l0 == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l == 0 {
		goto a
	}
	n = 1
	h = l0 + n
	o = l
	i = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = o & 255
	r = q - 9
	if 23 < uint32(r) {
		goto f
	}
	s = 1
	if s<<(uint(r)%32)&8388627 == 0 {
		e = s
		f = p
		goto b
	}
	t = base.B2i32(i == 0) & base.B2i32(q == 32)
	if t != 0 {
		goto g
	}
	u = i
h:
	e = t
	f = u
b:
	if e != 0 {
		goto i
	}
j:
	if base.B2i32(e == 0)|f != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	j = Fn5074(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	c = l0
	d = j
	g = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w {
	case 0:
		goto l
	default:
	case 9, 10, 13, 32:
		goto m
	}
	if g != 0 {
		goto n
	}
	k = d
	y = w
o:
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(y)
	z = 1
	c = c + z
	d = k + z
	g = 0
	goto c
f:
	e = 1
	f = p
	goto b
g:
	u = 1
	goto h
i:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if v&255 != 0 {
		h = h + 1
		o = v
		i = f
		goto e
	}
	goto j
k:
	m.StepsLeft = a
	return 0
l:
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(D)
	m.StepsLeft = a
	return j
m:
	if d != j {
		goto p
	}
	x = g
q:
	c = c + 1
	g = x
	goto c
p:
	x = 1
	goto q
n:
	B = 32
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = d + 1
	y = C
	goto o
}
func Fn5816(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, q, r, c, l, s, t, n, i, u, v, w, x, y, z int32
	var A, B, d, j, e, C, o, D, g, E, F, p, G, H, I, J int32
	var K, L, N, h int32
	_ = L
	f = 0
	if l0 == f {
		h = f
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if k == 0 {
		h = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q != 0 {
		j = k
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r == 0 {
		h = f
		goto b
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l)+212))
	if 1 < s {
		d = c
		goto c
	}
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if t != 0 {
		j = c
		goto d
	}
	n = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if u == 0 {
		n = i
		goto h
	}
	d = c
c:
	if d != 0 {
		j = d
		goto d
	}
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	e = Fn5314(m, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn5815(m, l0, e, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if p != 0 {
		goto k
	}
f:
	I = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	J = Fn5173(m, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5315(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = J
	goto b
l:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = B
	goto c
e:
	v = *(*int32)(unsafe.Add(b, uint32(l)+56))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if v < w {
		d = c
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 3 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn5803(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if A != 3 {
		goto g
	}
	goto l
a:
	m.StepsLeft = a
	return 0
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		goto m
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5532(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn6061(m, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto n
k:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6062(m, G, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, o, d, B, e, p, f, q, r, s, g, h, i, t, C, u int32
	var c, D, v, E, F, j, w, x, y, k, G, H, I, J, K, L int32
	var N, l, O, P, z, Q, R, n int32
	A = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if A != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if y != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	l = *(*int32)(unsafe.Add(b, uint32(N)+4))
	if l != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn5868(m, l0, 8731328, 8703895)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return n
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if o < 0 {
		n = 0
		goto c
	}
	d = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	e = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	p = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if 0 < p {
		goto j
	}
k:
	x = 0
	if x < d {
		d = d - 1
		goto i
	}
	n = x
	goto c
j:
	f = 4
	q = p
	r = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+64))
	g = *(*int32)(unsafe.Add(b, uint32(s+f-4)))
	if l1 == 0 {
		goto m
	}
	if l1 == g {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	if g == 0 {
		goto p
	}
	h = l1
	i = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if t != C {
		goto r
	}
	u = 1
	if t != 0 {
		h = h + u
		i = i + u
		goto q
	}
	c = 1
b:
	if c == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+64))
	v = D
t:
	E = *(*int32)(unsafe.Add(b, uint32(f+v)))
	m.StepsLeft = a
	return E
d:
	w = r + 2
	if w < j<<1 {
		f = f + 8
		q = j
		r = w
		goto l
	}
	goto k
s:
	F = *(*int32)(unsafe.Add(b, uint32(e)+68))
	j = F
	goto d
m:
	if g == 0 {
		v = s
		goto t
	}
	j = q
	goto d
n:
	c = 1
	goto b
o:
	c = 0
	goto b
p:
	c = 0
	goto b
r:
	c = 0
	goto b
f:
	m.StepsLeft = a - 1
	k = Fn5829(m, y, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	I = Fn5554(m, H, k, -1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = a
		return I
	}
a:
	m.StepsLeft = a
	return 0
u:
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	z = Fn5513(m, l, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(b, uint32(z)+8))
	n = R
	goto c
g:
	O = *(*int32)(unsafe.Add(b, uint32(l)+32))
	if O != 0 {
		goto v
	}
	goto h
w:
	m.StepsLeft = a
	return 0
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 76)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	base.MemoryFill(m, c+4, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if l4 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn5909(m, d+48, 10, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, A, B, C, 16, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, h, i, j, 16, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	s = Fn5909(m, r+20, 10, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto g
	}
c:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b - 1
	n = Fn5909(m, d+44, 5, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, v, w, x, 16, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, k, p, q, r, s, t, l, u, c, e, h, f, n, o int32
	var i, v, j, w, x int32
	g = 0
	d = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		c = g
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	if k != 26 {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l != 0 {
		d = l
		goto f
	}
	c = g
a:
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	if e == h {
		j = h
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 26 {
		goto i
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if o != 0 {
		e = o
		goto h
	}
	j = h
c:
	m.StepsLeft = a - 1
	w = Fn5877(m, l0, c, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	m.StepsLeft = a
	return w
k:
	c = 8806347
	goto a
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = u
	goto a
l:
	if k != 2000 {
		c = g
		goto a
	}
	goto d
g:
	switch k - 1 {
	case 0:
		goto k
	case 1, 2, 5, 6, 7, 8, 9, 10, 11, 12, 18, 19, 20:
		c = g
		goto a
	case 3, 4:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16, 21, 22, 23:
	case 17:
		goto d
	default:
		goto l
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = t
	goto a
m:
	s = *(*int32)(unsafe.Add(b, uint32(d)+112))
	c = s
	goto a
p:
	r = *(*int32)(unsafe.Add(b, uint32(d)+52))
	c = r
	goto a
o:
	q = *(*int32)(unsafe.Add(b, uint32(d)+56))
	c = q
	goto a
n:
	p = *(*int32)(unsafe.Add(b, uint32(d)+52))
	c = p
	goto a
b:
	v = *(*int32)(unsafe.Add(b, uint32(e+i)))
	j = v
	goto c
e:
	if f != 2000 {
		j = h
		goto c
	}
	i = 12
	goto b
q:
	i = 16
	goto b
r:
	i = 8
	goto b
i:
	if 24 < uint32(f) {
		goto e
	}
	n = int32(1) << (uint(f) % 32)
	if n&114738 != 0 {
		goto r
	}
	if n&29491200 != 0 {
		goto q
	}
	if f != 18 {
		goto e
	}
	i = 4
	goto b
j:
	m.StepsLeft = a
	return 0
}
func Fn6000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, p, J, w, x, K, L, y, z, N, A, e, O, P, B int32
	var f, g, Q, R, C, l, n, D, S, q, T, U, h, r, V, W int32
	var i, s, t, E, X, F, j, G, Y, H, I, Z, aa, ab, u, ac int32
	var v, ad, o, k int32
	c = l0
	d = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto j
	}
	p = 0
	if c == p {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	w = J
l:
	m.StepsLeft = a - 1
	x = Fn6031(m, w)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if d == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	y = L
n:
	m.StepsLeft = a - 1
	z = Fn6031(m, y)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	A = 0
	if x == A {
		f = A
		goto d
	}
	e = x
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)+88))
	if O == 46 {
		f = e
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(e)+49)))
	if P&64 != 0 {
		f = e
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if B != 0 {
		e = B
		goto o
	}
	f = 0
d:
	if z == 0 {
		l = p
		goto e
	}
	g = z
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(g)+88))
	if Q == 46 {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(g)+49)))
	if R&64 != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(b, uint32(g)+64))
	if C != 0 {
		g = C
		goto p
	}
	l = p
e:
	n = 0
	if f != l {
		k = n
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+88))
	if D != 1 {
		goto s
	}
t:
	q = 0
	if c == q {
		h = q
		goto f
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)))
	switch T - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto u
	default:
		h = q
	}
f:
	r = 0
	if d == r {
		i = r
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	switch V - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto v
	default:
		i = r
	}
g:
	if h == i {
		goto w
	}
	if h == 0 {
		goto x
	}
	if i == 0 {
		goto y
	}
	s = h
	t = i
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if E != X {
		goto A
	}
	F = 1
	if E != 0 {
		s = s + F
		t = t + F
		goto z
	}
	j = 1
b:
	if j == 0 {
		k = n
		goto a
	}
B:
	if c == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = ac
D:
	if d == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	o = ad
F:
	if v != 0 {
		goto G
	}
	k = base.B2i32(o == 0)
a:
	m.StepsLeft = a
	return k
j:
	m.StepsLeft = a
	return 0
k:
	w = 0
	goto l
c:
	m.StepsLeft = a
	return 0
m:
	y = 0
	goto n
q:
	l = g
	goto e
r:
	l = g
	goto e
h:
	G = 0
	if base.B2i32(c == G)|base.B2i32(d == G) != 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	H = 0
	I = 1
	Z = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	aa = Fn6050(m, Y, c, H, I, Z, d, H, I)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	u = aa
I:
	if u == 0 {
		goto B
	}
	if u != -2 {
		k = n
		goto a
	}
	m.StepsLeft = a
	return -1
s:
	if D != 46 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)))
	if S != 1 {
		goto h
	}
	goto t
u:
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = U
	goto f
v:
	W = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = W
	goto g
w:
	j = 1
	goto b
x:
	j = 0
	goto b
y:
	j = 0
	goto b
A:
	j = 0
	goto b
H:
	u = -2
	goto I
C:
	v = 0
	goto D
E:
	o = 0
	goto F
G:
	if o != 0 {
		c = v
		d = o
		goto i
	}
	k = n
	goto a
}
func Fn6075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, F, i, c, G, H, r, k, s, l, n, I, J, t, K, u int32
	var v, w, x, L, f, o, N, p, O, P, d, y, Q, R, e, z int32
	var S, A, T, U, V, W, B, X, Y, Z, C, aa, D, j, E, q int32
	var ab, g int32
	h = 0
	F = m.G0
	i = F - 16
	m.G0 = i
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn5293(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 115
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H | 1
	r = 0
	if l1 == r {
		f = r
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8918767
	if k != s {
		goto i
	}
j:
	w = 0
k:
	x = w
l:
	if x != 0 {
		f = l1
		goto d
	}
	m.StepsLeft = b - 1
	Fn5293(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == o {
		g = h
		goto b
	}
	if o != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	p = Fn5171(m, 6000)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(y) < uint32(Q) {
		goto o
	}
	D = h
	j = p
p:
	E = 0
	if base.B2i32(j == E)|base.B2i32(l0 == E) != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + ab
e:
	g = D
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	if k == 0 {
		goto q
	}
	l = k
	n = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[71]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))))
	u = J - K
	if u != 0 {
		w = u
		goto k
	}
	v = 1
	if t != 0 {
		l = l + v
		n = n + v
		goto r
	}
	goto j
q:
	x = -1
	goto l
m:
	m.StepsLeft = b - 1
	Fn5293(m, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = h
	goto b
n:
	m.StepsLeft = b - 1
	Fn5293(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 2
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = R - y
	z = 0
	if base.B2i32(d == z)|base.B2i32(e == z) != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S&3 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(A) < uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - e
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T + e
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U - e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V + e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if W&64 != 0 {
		goto s
	}
	B = 4000
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	m.StepsLeft = b - 1
	X = Fn5291(m, c, i+12, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto u
	}
	C = h
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C
	j = aa
	goto p
s:
	B = -1
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = Z
	goto v
	goto e
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, g, w, c, x, y, z, A, B, C, d, h, r, s, D, E int32
	var F, p, t, G, e, H, I, J, K, L, N, f, i, O, k, q int32
	var P, Q, R, l, S, u, n, T, o, U, j int32
	v = m.G0
	g = v - 32
	m.G0 = g
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	if w&16 == 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if s != 0 {
		goto k
	}
	p = 0
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p|base.B2i32(t != 1) != 0 {
		k = p
		q = t
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	if G&16 == 0 {
		goto m
	}
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch H - 97 {
	case 0:
		goto n
	default:
		f = e
	case 6:
		goto o
	case 11:
		goto p
	case 16:
		goto q
	}
a:
	i = f
c:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = i
	q = O
h:
	if base.B2i32(q != 1)|k == 0 {
		goto r
	}
	l = k
s:
	if l != 0 {
		goto t
	}
g:
	m.StepsLeft = a - 1
	Fn6111(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	j = 0
e:
	m.G0 = g + 32
	m.StepsLeft = a
	return j
i:
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch x - 97 {
	case 0:
		goto u
	default:
		d = c
	case 6:
		goto v
	case 11:
		goto w
	case 16:
		goto x
	}
b:
	h = d
f:
	if h != 0 {
		j = h
		goto e
	}
	goto j
x:
	m.StepsLeft = a - 1
	C = Fn5077(m, l1, 8434555)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		d = c
		goto b
	}
	d = 45599808
	goto b
u:
	m.StepsLeft = a - 1
	A = Fn5077(m, l1, 8557873)
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	B = Fn5077(m, l1, 8485571)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		d = c
		goto b
	}
	h = 45599728
	goto f
v:
	m.StepsLeft = a - 1
	z = Fn5077(m, l1, 8452363)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		d = c
		goto b
	}
	h = 45599568
	goto f
w:
	m.StepsLeft = a - 1
	y = Fn5077(m, l1, 8448115)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		d = c
		goto b
	}
	h = 45599488
	goto f
y:
	h = 45599648
	goto f
t:
	u = *(*int32)(unsafe.Add(b, uint32(l)+48))
	if u == 3 {
		goto z
	}
	if base.B2i32(l2 == 0)|base.B2i32(u != 2) != 0 {
		j = l
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = l1
	o = 0
	m.StepsLeft = a - 1
	Fn6063(m, l0, 1, 29, 3, l1, o, o, o, 9054443, g+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	j = o
	goto e
k:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	E = m.T0[s].(func(*base.Module, int32, int32) int32)(m, D, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		p = E
		goto l
	}
d:
	m.StepsLeft = a
	return 0
m:
	k = 0
	q = 1
	goto h
q:
	m.StepsLeft = a - 1
	N = Fn5077(m, l1, 8434555)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		f = e
		goto a
	}
	f = 45599808
	goto a
n:
	m.StepsLeft = a - 1
	K = Fn5077(m, l1, 8557873)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	L = Fn5077(m, l1, 8485571)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		f = e
		goto a
	}
	i = 45599728
	goto c
o:
	m.StepsLeft = a - 1
	J = Fn5077(m, l1, 8452363)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		f = e
		goto a
	}
	i = 45599568
	goto c
p:
	m.StepsLeft = a - 1
	I = Fn5077(m, l1, 8448115)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		f = e
		goto a
	}
	i = 45599488
	goto c
A:
	i = 45599648
	goto c
r:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if P != l0 {
		goto g
	}
	m.StepsLeft = a - 1
	Q = Fn5239(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	l = Q
	goto s
z:
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	n = 0
	m.StepsLeft = a - 1
	Fn6063(m, l0, 1, 28, 3, l1, n, n, n, 9027311, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	j = n
	goto e
}
func Fn6344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, r, s, i, t, j, u, v, k, w, x, c, f, l, y int32
	var z, g, A, h, B, C, D, E, n, F, o, G, H, p, d int32
	q = m.G0
	e = q - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(j)
	if l0 == j {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if x != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8690069)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 32, 120, n, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8690069)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 32, 786690, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8690069)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 32, 786690, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = -1
	goto b
c:
	d = p - l1
	goto b
h:
	o = 0
	m.StepsLeft = a - 1
	G = Fn6341(m, l0, 2, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = g
		goto b
	}
	p = c
	goto c
g:
	c = l1
	f = 1024
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn6336(m, l0, c, 1, e+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 0 < l {
		goto j
	}
	g = l
k:
	if g <= 0 {
		goto l
	}
	h = c + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B != 10 {
		goto m
	}
d:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(C)
	p = h
	goto c
j:
	g = z
	goto k
l:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(A)
	goto h
m:
	if 2 < f {
		c = h
		f = f - 1
		goto i
	}
	goto d
	goto d
}
func Fn6534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, e, j, A, k, l, f, n, B, o, p, q, r, s, t int32
	var u, g, h, v, w, x, y, z, d int32
	c = 0
	if c <= l3 {
		goto b
	}
	i = 2
	e = l2<<(uint(i)%32) - l3<<(uint(i)%32) + l1 - 4
	j = l3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A == 0 {
		goto e
	}
	m.StepsLeft = a
	return -1
b:
	if l3 <= 0 {
		goto c
	}
	l = 2
	f = l3<<(uint(l)%32) + l2<<(uint(l)%32) + l0 - 4
	n = l3 + 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	if B == 0 {
		goto g
	}
	m.StepsLeft = a
	return 1
e:
	k = j + 1
	if k != 0 {
		e = e - 4
		j = k
		goto d
	}
	goto b
c:
	if l2 == 0 {
		d = c
		goto a
	}
	p = (l2 - 1) << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0+p)))
	r = *(*int32)(unsafe.Add(b, uint32(l1+p)))
	if q != r {
		goto h
	}
	if l2 < 2 {
		d = c
		goto a
	}
	t = l2<<2 - 8
	u = l2 - 1
	g = l0 + t
	h = l1 + t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	if v == w {
		goto j
	}
	if uint32(w) < uint32(v) {
		goto k
	}
	z = -1
l:
	d = z
a:
	m.StepsLeft = a
	return d
g:
	o = n - 1
	if 2 <= o {
		f = f - 4
		n = o
		goto f
	}
	goto c
h:
	if uint32(r) < uint32(q) {
		goto m
	}
	s = -1
n:
	m.StepsLeft = a
	return s
m:
	s = 1
	goto n
j:
	x = 4
	y = u - 1
	if 0 < y {
		u = y
		g = g - x
		h = h - x
		goto i
	}
	d = c
	goto a
k:
	z = 1
	goto l
}
func Fn6541(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, x, b, y, e, k, z, f, l, q, r, g, n, s, A, h int32
	var t, B, i, o, u, v, w, C, j, c int32
	p = 0
	x = m.G0
	b = x - 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		c = p
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		c = p
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == l1 {
		goto b
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f ^ -1
	l = f & 1
	if e < 2 {
		c = l
		goto a
	}
	if e != 2 {
		goto d
	}
	v = l
	w = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	if C != 0 {
		goto f
	}
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j ^ -1
	c = j & v
a:
	m.StepsLeft = d
	return c
b:
	f = -1
	goto c
d:
	q = 1
	r = e - q
	g = k + 8
	n = 0
	s = l
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if A != 0 {
		goto i
	}
	h = -1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	t = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h ^ t
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 0 {
		goto k
	}
	i = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i ^ -1
	o = i & (s & h)
	u = n + 2
	if r&-2 != u {
		g = g + 8
		n = u
		s = o
		goto h
	}
	if r&q == 0 {
		c = o
		goto a
	}
	v = o
	w = n + 3
	goto e
i:
	h = 0
	goto j
k:
	i = 0
	goto l
f:
	j = 0
	goto g
}
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, p, i, q, r, s, j, t, u, v, k, l, f, w, g int32
	var c, n, x, d, y, z, A, o int32
	if l1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto b
	}
	if l2 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return q
d:
	m.StepsLeft = b
	return 0
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 5 {
		g = -1
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch j + 4 {
	case 0:
		goto g
	default:
		g = j
	case 5:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
f:
	if l2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	n = Fn6432(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	d = n
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(d == 0)|base.B2i32(y != 5) != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z | 64
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = base.B2i32(A != 0)
m:
	m.StepsLeft = b
	return o
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
g:
	l = 0
	m.StepsLeft = b - 1
	f = Fn11754(m, 8, 9059171, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		o = l
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto c
i:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = b
	return k
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.StepsLeft = b
	return 1
j:
	m.StepsLeft = b - 1
	t = Fn6571(m, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.StepsLeft = b
	return 1
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 549755813888
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	d = c
	goto l
}
func Fn6900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, r, s, t, u, v, w, g, i, x, j, y, k, z, e int32
	var h, A, l, B, C, D, E, F, n, G, o, H, I, c, p, J int32
	var d int32
	if l0 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8424(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+52))
	if r == 0 {
		goto e
	}
	switch l1 - 2 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = s
i:
	if i != 0 {
		d = 1
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, j, 8449042)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 134, k, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = j
d:
	p = 0
	if base.B2i32(l0 == p)|base.B2i32(p < c) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn8424(m, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	d = c
b:
	m.StepsLeft = a
	return d
j:
	o = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if o == 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	H = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto d
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8449042)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 150, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		c = -2
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if e == 0 {
		goto c
	}
	h = 1
	switch l1 - 2 {
	case 0:
		goto k
	default:
		d = h
		goto b
	case 2:
		goto l
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	i = g
	goto i
h:
	m.StepsLeft = a - 1
	v = Fn8278(m, f, 3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto f
g:
	m.StepsLeft = a - 1
	t = Fn8278(m, f, 132)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
	goto f
k:
	D = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if D != 0 {
		goto j
	}
	goto c
l:
	A = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if A == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if l == 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	B = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto d
}
func Fn7000(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var f, j, e, k, l, b, c, q, r, s, t, u, v, w, x, n int32
	var i, g, h, o, y, z, p int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		goto a
	}
	j = 82
	if uint32(j) <= uint32(l1) {
		goto b
	}
	e = l1
c:
	k = 3
	l = e & k
	if uint32(k) <= uint32(e-1) {
		goto d
	}
	i = f
e:
	g = l0 + i<<3
	h = i<<4 + 45639088
	o = l
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	z = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = z
	p = o - 1
	if p != 0 {
		g = g + 8
		h = h + 16
		o = p
		goto f
	}
a:
	m.StepsLeft = d
	return 82
b:
	e = j
	goto c
d:
	b = l0
	c = f
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = x
	n = c - -64
	if e<<4&-64 != n {
		b = b + 32
		c = n
		goto g
	}
	if l == 0 {
		goto a
	}
	i = e & -4
	goto e
}
func Fn7063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, f, Z, aa, ab, ac, d, ad, ae, af, ag, B, C, ah int32
	var ai, aj, D, E, ak, al, am, an, ao, ap, aq, F, ar, as, at, au int32
	var av, aw, ax, ay, G, az, aA, aB, aC, e, H, aD, I, k, aE, g int32
	var l, h, n, J, o, K, aF, aG, p, q, L, r, aH, aI, s, aJ int32
	var aK, N, O, aL, aM, P, aN, Q, aO, R, t, aP, i, u, j, v int32
	var S, w, T, aQ, aR, x, y, U, z, aS, aT, A, aU, aV, V, W int32
	_, _ = aa, ae
	m.StepsLeft = b - 1
	Fn6445(m, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn6447(m, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6447(m, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8500094)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 524291, P, P)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aa = Fn6322(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	d = Fn6921(m, c, ac, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn6323(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if C != 0 {
		goto l
	}
	D = B
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+128))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, E, E, c, l2)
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
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+132))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, c, l2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		e = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, F, F, f, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		e = d
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+128))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, c, l2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+128))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, G, G, f, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
k:
	e = 1
b:
	if l2 != 0 {
		goto n
	}
e:
	m.StepsLeft = b
	return e
l:
	m.StepsLeft = b - 1
	ah = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, c, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = aj
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if H != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = aD - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	g = *(*int32)(unsafe.Add(a, uint32(aE+I<<2)))
	if uint32(k) <= uint32(g) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = k - g
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l - h
	n = 1
	J = (l - n) & 15
	if h&n == 0 {
		p = h
		q = J
		goto g
	}
	o = 1
	K = h - o
	if l&15 != o {
		p = K
		q = J - o
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aG
	p = K
	q = 15
g:
	if k == g+n {
		goto f
	}
	L = p
	r = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto q
	}
	s = r - 1
r:
	if s != 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	N = 15
t:
	O = L - 2
	if O != 0 {
		L = O
		r = N
		goto p
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = g
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = H - 1
	goto e
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aI
	s = 15
	goto r
s:
	N = s - 1
	goto t
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if Q != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = aO - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = R
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = *(*int32)(unsafe.Add(a, uint32(aP+R<<2)))
	if uint32(t) <= uint32(i) {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = t - i
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = u - j
	v = 1
	S = (u - v) & 15
	if j&v == 0 {
		x = j
		y = S
		goto i
	}
	w = 1
	T = j - w
	if u&15 != w {
		x = T
		y = S - w
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aR
	x = T
	y = 15
i:
	if t == i+v {
		goto h
	}
	U = x
	z = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto w
	}
	A = z - 1
x:
	if A != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aV
	V = 15
z:
	W = U - 2
	if W != 0 {
		U = W
		z = V
		goto v
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = i
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = Q - 1
	goto d
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT
	A = 15
	goto x
y:
	V = A - 1
	goto z
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, e, t, c, u, v, w, f, x, y, g, z, d, h int32
	var i, A, j, k, l, n, B, C, D, E, F, G, H, o, p int32
	var I, J int64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if q&2 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u & -16
	if l2 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if i == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn6660(m, D, l2+g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = J
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8666782)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn11752(m, 32, 126, e, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8666782)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11752(m, 32, 786690, f, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	base.MemoryCopy(m, j, i, k)
	goto g
h:
	m.StepsLeft = b
	return -1
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	base.MemoryCopy(m, H+g, l1, l2)
	goto j
}
func Fn7135(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, b, g, n, h, o, e, p, i, d, q, r, s, f, j, t int32
	var u, v, w, x, k, y, z, A, B, C, D int32
	_, _ = q, y
	l = m.G0
	b = l - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[80]))) = 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn11742(m, 0, b+4152, b+4140, b+4144, b+4148, b+4136)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
d:
	m.G0 = b + 4160
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = 0
	base.MemoryFill(m, b+32, h, int32(4096))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(b)+uint32(_consts[81]))))
	if o&2 == h {
		goto e
	}
f:
	m.StepsLeft = a - 1
	e = Fn6316(m, b+4156, 4, 0)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	i = 8896024
h:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	d = b + 32
	m.StepsLeft = a - 1
	q = Fn6360(m, d, 4096, 8912526, b+16)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[82])))
	m.StepsLeft = a - 1
	f = Fn23713(m, d)
	c = m.M
	a = m.StepsLeft
	j = d + f
	m.StepsLeft = a - 1
	Fn11745(m, g, s, j, 4096-f)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23713(m, j)
	c = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(c, uint32(b))) = v
	w = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = x
	k = f + u
	m.StepsLeft = a - 1
	y = Fn6360(m, d+k, 4096-k, 9027027, b)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn23713(m, d)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, d, B, l1)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	goto d
e:
	*(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[85]))) = 9059171
	goto f
g:
	i = e
	goto h
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, g, u, l, n, e, v, f, w, d, x, o, p, h, q int32
	var i, y, z, A, B, C, D, E, j, F, r, G, H, s, I, J int32
	var t int32
	if l3 != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	g = 0
e:
	u = 46104160
	l = int32(*(*uint8)(unsafe.Add(b, _consts[86])))
	if l != 0 {
		goto f
	}
	n = 0
g:
	if l != 0 {
		goto h
	}
	e = 8912888
i:
	v = m.G0
	f = v - 1024
	m.G0 = f
	w = int32(*(*uint8)(unsafe.Add(b, _consts[86])))
	m.StepsLeft = a - 1
	d = Fn7137(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	o = -1
	if w != 0 {
		goto k
	}
	p = e
l:
	if e != 0 {
		goto m
	}
	h = p
n:
	q = 1023
	if q <= l1 {
		goto o
	}
	i = l1
p:
	m.StepsLeft = a - 1
	y = Fn7140(m, d, h, 0, l0, g, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		j = o
		goto b
	}
	if l2 != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	C = Fn7143(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, f, 1024)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = C
b:
	m.StepsLeft = a - 1
	Fn7139(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = j
s:
	m.G0 = f + 1024
	if r != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	J = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	t = J
u:
	m.StepsLeft = a
	return t
c:
	m.StepsLeft = a - 1
	k = Fn23713(m, l3)
	b = m.M
	a = m.StepsLeft
	if k < l1 {
		goto v
	}
	c = l1
w:
	if c == 0 {
		t = c
		goto u
	}
	base.MemoryCopy(m, l0, l3, c)
	m.StepsLeft = a
	return c
v:
	c = k
	goto w
d:
	g = 4
	goto e
f:
	n = u
	goto g
h:
	e = n
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	r = -1
	goto s
k:
	p = 46104160
	goto l
m:
	h = e
	goto n
o:
	i = q
	goto p
q:
	m.StepsLeft = a - 1
	A = Fn7142(m, d, h, 0, f, g, i, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		j = o
		goto b
	}
	goto r
t:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8625598)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 9, 109, s, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l1 != 0 {
		goto x
	}
y:
	m.StepsLeft = a
	return -1
x:
	base.MemoryFill(m, l0, int32(0), l1)
	goto y
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, d, s, i, t, u, v, w, j, e, x, f, y int32
	var z, k, A, l, B, C, n, D, E, o, F, G, h, H, I, p int32
	g = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	if l2 != 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a - 1
	e = Fn6673(m, j, c+8, l1, 45643364)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		h = g
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+28))
	*(*int32)(unsafe.Add(b, uint32(f)+28)) = l + 1
	if 0 < l {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8456256)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 786691, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn6652(m, e, 45643364)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	h = o
b:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6652(m, H, 45643364)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = h
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return p
d:
	m.StepsLeft = a - 1
	d = Fn11755(m, 24, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if d == 0 {
		p = g
		goto h
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn11758(m, t, 9059171, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
		v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
		w = v&254 | l2
		*(*uint8)(unsafe.Add(b, uint32(d)+20)) = uint8(w)
		j = c + 12
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6652(m, e, 45643364)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0))) = G
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = f
	goto b
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8954791)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 114, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, e, A, B, r, f, j, C, D, E, d, g, F, G, H int32
	var I, J, k, s, l, n, o, h, t, p, q, K, L, u, N, v int32
	var O, P, w, Q, R, S, T, U, V, x, W, y, X, i int32
	z = m.G0
	c = z - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn6600(m, 45645968)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, x, 8831692)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, y, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = x
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
h:
	if l2 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	r = B
j:
	if r <= 0 {
		i = e
		goto b
	}
	f = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	if base.B2i32(l2 == j)|base.B2i32(f < j) != 0 {
		d = j
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	if C <= f {
		d = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+f<<2)))
	d = E
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if F != 67 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if G != 65 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	I = Fn8500(m, d, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn6652(m, e, 45645968)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	goto b
i:
	r = -1
	goto j
l:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8831692)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 106, w, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+4))
	S = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8911766
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(b, uint32(c))) = 8911815
	m.StepsLeft = a - 1
	Fn11748(m, 4, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
e:
	u = f + 1
	if l2 == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = N
n:
	if u < v {
		f = u
		goto k
	}
	i = e
	goto b
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	if base.B2i32(k == 0)|base.B2i32(k != s) != 0 {
		p = k
		q = s
		goto g
	}
	l = g + 1
	n = 8600817
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if h == 0 {
		p = h
		q = o
		goto g
	}
	t = 1
	if h == o {
		l = l + t
		n = n + t
		goto o
	}
	p = h
	q = o
g:
	if p-q != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	K = Fn8501(m, d, e+4)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	goto e
m:
	v = -1
	goto n
}
func Fn7522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, t, u, v, w, x, k, y, z, l, A, n, d, f, h int32
	var B, C, D, g, E, i, F, G, H, I, J, K, L, o, p, q int32
	var N, r, j int32
	var s int64
	_, _, _, _ = w, y, G, K
	e = m.G0
	c = e + -64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	u = Fn6634(m, e+-8, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9059171
	m.StepsLeft = b - 1
	w = Fn6354(m, l2, 8896532, e+-48)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	n = A
h:
	if n <= 0 {
		j = 1
		goto b
	}
	d = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(h == f)|base.B2i32(d < f) != 0 {
		g = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B <= d {
		g = 0
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+d<<2)))
	g = D
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	i = Fn8497(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9059171
	m.StepsLeft = b - 1
	G = Fn6354(m, l2, 9016377, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, i, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	K = Fn6841(m, l2, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 1
	p = d + o
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N
l:
	if p < r {
		d = p
		goto i
	}
	j = o
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
m:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9059171
	k = base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 1
	m.StepsLeft = b - 1
	y = Fn6354(m, l2, 8977350, e+-32)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if 18446744069414584320 < uint64(s-2147483647) {
		goto m
	}
	goto e
g:
	n = -1
	goto h
j:
	j = 0
	goto b
k:
	r = -1
	goto l
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, n, g, o, h, p, q, r, i, s, t, u, v, w int32
	var j, x, y, k, z, A, B, l, C, D, E, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f&2 != 0 {
		goto g
	}
	if f&2097152 != 0 {
		goto c
	}
	d = 0
h:
	if l2 != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	g = Fn7674(m, n, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	if g <= 0 {
		goto f
	}
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 11
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, i, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = i
		goto b
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	j = Fn7674(m, w, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	if 0 <= j {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if y&2 != 0 {
		goto d
	}
	if l2 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 12
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, k, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	c = k
b:
	m.StepsLeft = b
	return c
c:
	c = 1
	goto b
g:
	d = e + 8
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l1
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 15
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, h, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	c = h
	goto b
o:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 16
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		c = l
		goto b
	}
	goto e
d:
	if l2 != 0 {
		goto e
	}
	goto c
m:
	if l2 != 0 {
		goto p
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, c, f, o, v, w, x, p, y, z, q, r, h, i, j int32
	var k, l, n, s, A, B, C, D, E, F, t, g, G, H, I, J int32
	var e int32
	d = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f <= d {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	v = Fn6345(m, l0, l2, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = x
	if f == 1 {
		goto d
	}
	p = 8913361
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = p
	m.StepsLeft = a - 1
	y = Fn6354(m, l0, 8511517, c+16)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		e = d
		goto b
	}
	q = 0
	if q < f {
		goto f
	}
	r = q
g:
	h = 1
	i = r - h
	j = f - 2
	k = o + h
	l = -1
	n = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto c
	}
	s = 18
	A = base.I32_div_u_s(n, s)
	if l+A*s == 0 {
		goto i
	}
j:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	if j != 0 {
		goto k
	}
	t = 9059171
l:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = t
	g = 1
	m.StepsLeft = a - 1
	G = Fn6354(m, l0, 8511517, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < G {
		i = i - g
		j = j - g
		k = k + g
		l = l - g
		n = n + g
		goto h
	}
	e = d
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	I = Fn6338(m, l0, 9059145, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		e = base.B2i32(I == 1)
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	p = 9059171
	goto e
f:
	r = f
	goto g
i:
	m.StepsLeft = a - 1
	B = Fn6338(m, l0, 9059145, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn6345(m, l0, l2, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		e = d
		goto b
	}
	goto j
k:
	t = 8913361
	goto l
}
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, c, q, r, s, g, t, u, j, v, k, w, x, y, l int32
	var z, A, B, C, D, d, E, n, F, G, H, o, I, J, K, L int32
	var N, O, e, f, P, i int32
	h = 0
	p = m.G0
	c = p - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q&512 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	g = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	x = Fn8461(m, g, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	l = l0
h:
	m.StepsLeft = a - 1
	z = Fn8456(m, l, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	i = 0
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	Fn8422(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = f
	goto d
c:
	m.StepsLeft = a - 1
	C = Fn8265(m, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = C
	m.StepsLeft = a - 1
	d = Fn8423(m, l4, l3, l5)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	F = Fn7597(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto j
	}
	if l0 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = H
l:
	m.StepsLeft = a - 1
	I = Fn8438(m, d, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	L = Fn7599(m, d, l1, c+8, c+16, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l2))) = O
	e = d
	f = 1
	goto b
e:
	m.StepsLeft = a - 1
	r = Fn8456(m, l0, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	e = 0
	f = h
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, j, 8412457)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 524294, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = j
	goto d
g:
	l = g
	goto h
i:
	n = 0
	e = n
	f = n
	goto b
j:
	e = d
	f = 0
	goto b
k:
	o = 0
	goto l
m:
	e = d
	f = 0
	goto b
n:
	e = d
	f = 0
	goto b
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, g, q, r, d, s, t, u, h, v, w, x, y, z int32
	var A, i, B, C, D, E, F, j, k, G, H, l, I, J, K, L int32
	var n, N, O, P, o, Q, R, e int32
	f = 0
	p = m.G0
	c = p - 112
	m.G0 = c
	g = c + 108
	if g != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	d = Fn8239(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	x = Fn6581(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn8240(m, d, x)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	k = *(*int32)(unsafe.Add(b, uint32(j)+160))
	if k != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(j)+36))
	if l != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8407403)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 144, o, o)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8243(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = f
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return e
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(g))) = r
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8407403)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = f
	goto c
g:
	i = c + 16
	B = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn6557(m, i, 80, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8407403)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn11752(m, 6, 118, 8512711, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	G = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	e = d
	goto c
i:
	m.StepsLeft = a - 1
	I = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8407403)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 145, n, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	e = d
	goto c
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, c, l, t, u, v, w, x, h, y, n, e, z, i, o int32
	var A, j, B, p, q, C, g, D, E, k, F, G, r, H, I, J int32
	var K, f int32
	d = 0
	s = m.G0
	c = s - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = d
	if l0 == d {
		f = d
		goto b
	}
	l = c + 60
	if l != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(b, uint32(c)+60))
	m.StepsLeft = a - 1
	w = Fn6580(m, c, 50, v, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7900(m, l0, c+68)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h <= 0 {
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if n == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = n
	m.StepsLeft = a - 1
	e = Fn7411(m, c+76, 8845410, 8565072, c, 135, l1, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	i = 0
	if e == i {
		j = i
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if o == 0 {
		j = i
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn6277(m, o)
	b = m.M
	a = m.StepsLeft
	j = A
c:
	if j == 0 {
		goto h
	}
	g = e
i:
	m.StepsLeft = a - 1
	D = Fn7384(m, g, c+72, c - -64)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		r = g
		goto j
	}
	k = g
d:
	m.StepsLeft = a - 1
	F = Fn7919(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = F
	r = k
j:
	H = *(*int32)(unsafe.Add(b, uint32(c)+68))
	m.StepsLeft = a - 1
	Fn11760(m, H, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7402(m, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+76))
	f = K
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return f
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(l))) = u
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	k = 0
	goto d
h:
	m.StepsLeft = a - 1
	Fn7402(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	q = Fn7411(m, c+76, 8845410, 8565072, p, 135, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == 0 {
		k = p
		goto d
	}
	g = q
	goto i
}
func Fn8257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, B, c, l, n, o, C, D, E, p, q, h, F, G, r, H int32
	var e, s, t, u, f, v, w, I, J, d, K, x, L, i, j, N int32
	var O, P, Q, R, S, y, T, U, z, V, W, X, Y, g, A, Z int32
	var aa int32
	_, _, _ = J, N, R
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(k)+92))
	if A == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Z = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return Z
d:
	m.StepsLeft = a
	return 0
e:
	B = m.G0
	c = B - 96
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if l == 0 {
		goto g
	}
	n = 0
	base.MemoryFill(m, c, n, int32(80))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == n {
		goto h
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = p
	q = *(*int32)(unsafe.Add(b, uint32(o)+92))
	if q == p {
		goto i
	}
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, c+92)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h <= 0 {
		d = h
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a - 1
	r = Fn6573(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = c + e
	t = r + e
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(u)
	f = e + 1
	if 79 != f {
		e = f
		goto j
	}
	v = c + f
	w = r + f
l:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(I)
	m.StepsLeft = a - 1
	J = Fn23713(m, w)
	b = m.M
	a = m.StepsLeft
	d = h
b:
	if 0 < d {
		goto m
	}
n:
	g = d
c:
	m.G0 = c + 96
	m.StepsLeft = a
	return g
g:
	g = 0
	goto c
h:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	D = Fn6892(m, l, C, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		d = D
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	d = -2
	goto b
k:
	v = s
	w = t
	goto l
m:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(b, uint32(K)+20))
	if x == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(x)+40))
	i = L
p:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = j
	m.StepsLeft = a - 1
	N = Fn6322(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn8464(m, i, c, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn6323(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn8852(m, i)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8442(m, P)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn8851(m, y, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		g = j
		goto c
	}
	m.StepsLeft = a - 1
	W = Fn8850(m, y, z, 3882, c+92)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = j
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+92))
	*(*int32)(unsafe.Add(b, uint32(l1))) = Y
	goto n
o:
	i = 0
	goto p
f:
	m.StepsLeft = a
	return -2
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, w, c, x, l, y, z, n, A, o, B, p, C, D, E, q int32
	var i, r, e, d, F, G, H, I, s, J, t, K, u, v, L, f int32
	var g, h, N, j int32
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	x = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	l = *(*int32)(unsafe.Add(b, uint32(x)+44))
	if l != 0 {
		goto d
	}
	if l0 == 114 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn8295(m, c+8, c+12, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if D == 0 {
		goto f
	}
	r = i
	e = i
	d = q
g:
	F = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	m.StepsLeft = a - 1
	G = Fn6508(m, F)
	b = m.M
	a = m.StepsLeft
	H = base.I32_div_s(G+7, int32(8))
	if uint32(H) < uint32(d+11) {
		goto h
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn7867(m, d, r, l3, l5, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = v
	f = u
	g = e
	h = d
b:
	m.StepsLeft = a - 1
	Fn11760(m, g, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = f
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
d:
	m.StepsLeft = a - 1
	y = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		j = base.B2i32(0 < y)
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	f = 0
	g = i
	h = q
	goto b
e:
	n = 36
	if l2 == n {
		r = l1
		e = 0
		d = n
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, o, 8593933)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 131, p, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = o
	goto c
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, s, 8593933)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 112, t, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = s
	g = e
	h = d
	goto b
i:
	f = 0
	g = e
	h = d
	goto b
}
func Fn8308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, n, s, i, o, t, u, v, w, x, y, j, z int32
	var p, e, A, B, C, D, E, F, G, H, I, k, J, K, g, L int32
	var f, h, l int32
	q = m.G0
	d = q - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	n = Fn7247(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch i - 1 {
	case 0:
		goto e
	default:
		k = i
	case 3:
		goto f
	}
b:
	m.StepsLeft = b - 1
	J = Fn7868(m, l4, l3, l1, n, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = J
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = g >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	h = f ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = h&g | L&f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	l = h&1 | g&f
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if I != 0 {
		k = i
		goto b
	}
	k = 8
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if o != 0 {
		p = o
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	u = Fn7247(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.StepsLeft = b - 1
	x = Fn6508(m, w)
	a = m.M
	b = m.StepsLeft
	y = base.I32_div_s(x+7, int32(8))
	m.StepsLeft = b - 1
	j = Fn11754(m, y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	if j != 0 {
		p = j
		goto d
	}
	l = -1
	goto c
d:
	m.StepsLeft = b - 1
	e = Fn7868(m, l4, l3, p, n, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e <= 0 {
		l = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn8660(m, l1, e, B, e, e, C, D, E, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
	goto g
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, N, k, l, n, e, O, o, p, q, f, r, P, Q, R, aB int32
	var S, T, U, V, W, s, X, Y, Z, aa, aC, ab, t, ac, aD, aE int32
	var u, ad, v, w, x, g, ae, y, z, A, h, B, af, ag, ah, aF int32
	var ai, aj, ak, al, am, C, an, ao, ap, aq, aG, ar, D, as, aH, c int32
	var aI, aJ, aK, at, aL, au, aM, d, E, aN, aO, aP, F, G, av, H int32
	var I, J, i, aw, K, L, ax, aQ, aR, aS, ay, aT, aU, aV, az int32
	var aA, aW, aX int64
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[88])))
	if base.B2i32(j == 0)|base.B2i32(j != N) != 0 {
		o = j
		p = N
		goto b
	}
	k = l1 + 1
	l = 8473426
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if e == 0 {
		o = e
		p = n
		goto b
	}
	O = 1
	if e == n {
		k = k + O
		l = l + O
		goto h
	}
	o = e
	p = n
b:
	if o-p == 0 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ad = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
	if base.B2i32(u == 0)|base.B2i32(u != ad) != 0 {
		y = u
		z = ad
		goto c
	}
	v = l1 + 1
	w = 8473373
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if g == 0 {
		y = g
		z = x
		goto c
	}
	ae = 1
	if g == x {
		v = v + ae
		w = w + ae
		goto j
	}
	y = g
	z = x
c:
	if y-z == 0 {
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	av = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	if base.B2i32(G == 0)|base.B2i32(G != av) != 0 {
		K = G
		L = av
		goto d
	}
	H = l1 + 1
	I = 8739592
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if i == 0 {
		K = i
		L = J
		goto d
	}
	aw = 1
	if i == J {
		H = H + aw
		I = I + aw
		goto l
	}
	K = i
	L = J
d:
	if K-L != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ax = Fn8034(m, l2)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ax == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	aU = Fn8436(m, l0, 116, 2, 4099, 0, ax)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	az = aU
o:
	m.StepsLeft = a
	return az
i:
	q = l2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = q + 1
	r = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	P = r & 255
	if base.B2i32(P == 32)|base.B2i32(4294967290 < uint32(r-14)) != 0 {
		q = f
		goto p
	}
	Q = 1
	switch P - 43 {
	case 0:
		R = Q
		goto e
	default:
	case 2:
		goto q
	}
	S = f - 1
	T = r
	U = Q
r:
	V = 0
	W = T - 48
	if uint32(W) <= 9 {
		goto s
	}
	t = V
t:
	if U != 0 {
		goto u
	}
	ac = t
v:
	m.StepsLeft = a - 1
	aD = Fn8332(m, l0, ac)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a
	return aD
e:
	aB = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	S = f
	T = aB
	U = R
	goto r
q:
	R = 0
	goto e
s:
	s = S + 1
	X = W
	Y = V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 10
	aa = Y*Z - X
	aC = int32(*(*int8)(unsafe.Add(b, uint32(s))))
	ab = aC - 48
	if uint32(ab) < uint32(Z) {
		s = s + 1
		X = ab
		Y = aa
		goto w
	}
	t = aa
	goto t
u:
	ac = 0 - t
	goto v
a:
	m.StepsLeft = a
	return 0
k:
	A = l2
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = A + 1
	B = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	af = B & 255
	if base.B2i32(af == 32)|base.B2i32(4294967290 < uint32(B-14)) != 0 {
		A = h
		goto x
	}
	ag = 1
	switch af - 43 {
	case 0:
		ah = ag
		goto f
	default:
	case 2:
		goto y
	}
	ai = h - 1
	aj = B
	ak = ag
z:
	al = 0
	am = aj - 48
	if uint32(am) <= 9 {
		goto A
	}
	D = al
B:
	if ak != 0 {
		goto C
	}
	as = D
D:
	aH = m.G0
	c = aH - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = as
	if l0 != 0 {
		goto E
	}
F:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624782)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 147, at, at)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = -2
g:
	m.G0 = c + 80
	m.StepsLeft = a
	return F
f:
	aF = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	ai = h
	aj = aF
	ak = ah
	goto z
y:
	ah = 0
	goto f
A:
	C = ai + 1
	an = am
	ao = al
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = 10
	aq = ao*ap - an
	aG = int32(*(*int8)(unsafe.Add(b, uint32(C))))
	ar = aG - 48
	if uint32(ar) < uint32(ap) {
		C = C + 1
		an = ar
		ao = aq
		goto G
	}
	D = aq
	goto B
C:
	as = 0 - D
	goto D
H:
	au = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if au != 0 {
		goto I
	}
J:
	d = c + 32
	*(*int64)(unsafe.Add(b, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(d))) = 8473285
	E = c + 8
	*(*int32)(unsafe.Add(b, uint32(E)+16)) = 0
	aA = 0
	*(*int64)(unsafe.Add(b, uint32(E)+8)) = aA
	*(*int64)(unsafe.Add(b, uint32(E))) = aA
	aN = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = aN
	aW = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+60)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+52)) = aX
	m.StepsLeft = a - 1
	aO = Fn8429(m, l0, d)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = aO
	goto g
E:
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aI&6 != 0 {
		goto H
	}
	goto F
I:
	aM = *(*int32)(unsafe.Add(b, uint32(au)))
	if aM != 116 {
		F = -1
		goto g
	}
	goto J
m:
	az = -2
	goto o
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8524814)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ay = 0
	m.StepsLeft = a - 1
	Fn11752(m, 10, 106, ay, ay)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, h, i, r, s, j, t, k, u, l, d, f, v, w int32
	var x, n, y, z, A, B, C, D, E, F, o, G, H, I, J, p int32
	var K, e int32
	g = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8713828)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 123, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	k = 32
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(b, uint32(u)))
	switch l - 1034 {
	case 0:
		d = k
		goto c
	case 1:
		goto g
	default:
	}
	if l == 1087 {
		d = k
		goto c
	}
	d = 57
c:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	f = Fn6608(m, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f < 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	m.StepsLeft = a - 1
	B = Fn6571(m, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	E = Fn7902(m, l0, B, -1, 0, D, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = 1
		goto b
	}
	o = 0
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11760(m, G, f, 9059171, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8713828)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 524301, p, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = o
	goto b
d:
	i = *(*int32)(unsafe.Add(b, uint32(h)+68))
	if i != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	d = 56
	goto c
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8713828)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 16, 524301, n, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, P, aj, d, n, ak, Q, o, C, p, al, R, q, D, r int32
	var am, E, s, F, t, an, S, T, e, f, k, U, ao, u, G, ap int32
	var V, W, X, Y, H, Z, I, h, i, v, aa, aq, ab, ac, ad, ae int32
	var ar, j, g, as, J, at, K, au, av, aw, af, ax, ag, ay, az, L int32
	var N, O, w, x, y, aA, aB, z, A, B, ah, aC, aD, aE, ai int32
	c = 0
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	if l0 != 0 {
		goto j
	}
	d = c
k:
	if l1 != 0 {
		goto l
	}
	j = c
m:
	m.StepsLeft = a - 1
	g = Fn11754(m, 12, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	K = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = K
	if K != 0 {
		ag = K
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8660972)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, af, af)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = g
	x = d
	y = j
d:
	aA = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn6261(m, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	z = w
	A = x
	B = y
e:
	ah = 0
	m.StepsLeft = a - 1
	Fn11758(m, z, 9059171, ah)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, A, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, B, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ai = ah
p:
	m.StepsLeft = a
	return ai
g:
	if l != 0 {
		z = c
		A = d
		B = c
		goto e
	}
	w = c
	x = d
	y = c
	goto d
h:
	if l == 0 {
		w = L
		x = N
		y = O
		goto d
	}
	z = L
	A = N
	B = O
	goto e
j:
	m.StepsLeft = a - 1
	P = Fn6307(m, l0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if P == 0 {
		L = c
		N = c
		O = c
		goto h
	}
	d = P
	goto k
a:
	m.StepsLeft = a
	return 0
l:
	n = 0
	if base.B2i32(l1&3 == n)|base.B2i32(l2 == n) == n {
		goto q
	}
	e = l1
	f = l2
	k = base.B2i32(l2 != n)
c:
	if k == 0 {
		goto i
	}
	U = 0
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(U == ao)|base.B2i32(uint32(f) < 4) == U {
		goto r
	}
	Z = e
	I = f
s:
	if I == 0 {
		goto i
	}
	h = Z
	i = I
b:
	v = h
	aa = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if 0 == aq {
		goto u
	}
	ab = 1
	ac = aa - ab
	if ac != 0 {
		v = v + ab
		aa = ac
		goto t
	}
i:
	ad = 0
v:
	if ad != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	ae = Fn6308(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if ae == 0 {
		goto g
	}
	j = ae
	goto m
q:
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ak == 0 {
		goto w
	}
	Q = 1
	o = l2 - Q
	C = 0
	p = l1 + Q
	if base.B2i32(p&3 == C)|base.B2i32(o == C) != 0 {
		e = p
		f = o
		k = base.B2i32(o != C)
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if al == 0 {
		h = p
		i = o
		goto b
	}
	R = 2
	q = l2 - R
	D = 0
	r = l1 + R
	if base.B2i32(r&3 == D)|base.B2i32(q == D) != 0 {
		e = r
		f = q
		k = base.B2i32(q != D)
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if am == 0 {
		h = r
		i = q
		goto b
	}
	E = 3
	s = l2 - E
	F = 0
	t = l1 + E
	if base.B2i32(t&E == F)|base.B2i32(s == F) != 0 {
		e = t
		f = s
		k = base.B2i32(s != F)
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if an == 0 {
		h = t
		i = s
		goto b
	}
	S = 4
	T = l2 - S
	e = l1 + S
	f = T
	k = base.B2i32(T != 0)
	goto c
w:
	h = l1
	i = l2
	goto b
r:
	u = e
	G = f
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(u)))
	V = ap ^ 0
	W = -2139062144
	if (16843008-V|V)&W != W {
		h = u
		i = G
		goto b
	}
	X = 4
	Y = u + X
	H = G - X
	if 3 < uint32(H) {
		u = Y
		G = H
		goto x
	}
	Z = Y
	I = H
	goto s
u:
	ad = v
	goto v
n:
	J = 0
	if l == J {
		w = J
		x = d
		y = j
		goto d
	}
	z = J
	A = d
	B = j
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	m.StepsLeft = a - 1
	ay = Fn6273(m, ag, g)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		ai = 1
		goto p
	}
	L = g
	N = d
	O = j
	goto h
o:
	at = *(*int32)(unsafe.Add(b, uint32(l3)))
	ag = at
	goto f
}
func Fn8632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, u int64
	var f, h, q, g, v, e, c, i, r, j, s, k, t, l, d, n int32
	if l2 == 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	p = o + base.I64_extend_i32_u(l2)<<3
	if uint64(p) < uint64(o) {
		goto d
	}
e:
	f = l0 + 80
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if h != 0 {
		goto f
	}
	e = l1
	c = l2
g:
	if uint32(c) < 128 {
		l = e
		d = c
		goto b
	}
	if e&7 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn8630(m, l0, e, int32(uint32(c)>>7))
	b = m.M
	a = m.StepsLeft
	t = c & 127
	l = e + c - t
	d = t
b:
	if d == 0 {
		goto a
	}
	if d == 0 {
		n = d
		goto c
	}
	base.MemoryCopy(m, f, l, d)
	n = d
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = n
a:
	m.StepsLeft = a
	return 1
d:
	u = *(*int64)(unsafe.Add(b, uint32(l0)+72))
	*(*int64)(unsafe.Add(b, uint32(l0)+72)) = u + 1
	goto e
f:
	q = h + f
	g = 128 - h
	if uint32(l2) < uint32(g) {
		goto i
	}
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = 0
	m.StepsLeft = a - 1
	Fn8630(m, l0, f, 1)
	b = m.M
	a = m.StepsLeft
	e = l1 + g
	c = l2 - g
	goto g
i:
	if l2 != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	n = v + l2
	goto c
l:
	base.MemoryCopy(m, q, l1, l2)
	goto m
j:
	base.MemoryCopy(m, q, l1, g)
	goto k
h:
	i = e
	r = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 128
	base.MemoryCopy(m, f, i, j)
	m.StepsLeft = a - 1
	Fn8630(m, l0, f, 1)
	b = m.M
	a = m.StepsLeft
	s = i + j
	k = r - j
	if 127 < uint32(k) {
		i = s
		r = k
		goto n
	}
	l = s
	d = k
	goto b
}
func Fn8711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, dU, bD, d, dV, bE, e, dW, dX, n, x, y, z, dY, bF int32
	var dZ, A, r, bG, bH, bI, B, bJ, bK, C, D, bL, bM, E, F, bN int32
	var G, H, bO, I, J, bP, bQ, bR, bS, bT, bU, bV, bW, d0, K, bX int32
	var bY, L, bZ, N, O, b0, P, Q, b1, R, S, b2, b3, T, p, o int32
	var U, V, W, d1, b4, d2, X, s, b5, b6, b7, Y, b8, b9, Z, aa int32
	var ca, cb, ab, ac, cc, ad, ae, cd, af, ag, ce, cf, cg, ch, ci, cj int32
	var ck, cl, d3, ah, cm, cn, ai, co, aj, ak, cp, al, am, cq, an, ao int32
	var cr, cs, ap, ct, d4, cu, f, aq, d5, d6, d7, ar, as, d8, d9, ea int32
	var i, at, au, av, eb, cv, ec, aw, t, cw, cx, cy, ax, cz, cA, ay int32
	var az, cB, cC, aA, aB, cD, aC, aD, cE, aE, aF, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, ed, aG, cN, cO, aH, cP, aI, aJ, cQ, aK, aL, cR, aM int32
	var aN, cS, cT, aO, cU, cV, ee, cW, ef, cX, g, aP, eg, eh, ei, aQ int32
	var aR, ej, ek, el, j, aS, aT, aU, em, cY, en, aV, u, cZ, c0, c1 int32
	var aW, c2, c3, aX, aY, c4, c5, aZ, a0, c6, a1, a2, c7, a3, a4, c8 int32
	var c9, da, db, dc, dd, de, df, eo, a5, dg, dh, a6, di, a7, a8, dj int32
	var a9, ba, dk, bb, bc, dl, dm, bd, dn, do, ep, dp, eq, dq, h, v int32
	var er, es, et, be, bf, eu, ev, ew, k, bg, bh, bi, ex, dr, ey, bj int32
	var w, ds, dt, du, bk, dv, dw, bl, bm, dx, dy, bn, bo, dz, bp, bq int32
	var dA, br, bs, dB, dC, dD, dE, dF, dG, dH, dI, ez, bt, dJ, dK, bu int32
	var dL, bv, bw, dM, bx, by, dN, bz, bA, dO, dP, bB, dQ, dR, dS, eA int32
	var dT, q, bC, eB, eC, eD int32
	l = 0
	m.StepsLeft = b - 1
	c = Fn6265(m, l)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bD = 0
	m.StepsLeft = b - 1
	d = Fn6265(m, bD)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = b - 1
	e = Fn6265(m, bE)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if base.B2i32(c == bD)|base.B2i32(d == bE)|base.B2i32(e == 0) != 0 {
		bC = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn8710(m, l0, c, d, e)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto o
	}
	p = l
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto q
	}
	ct = 0
r:
	if p < ct {
		q = l
		goto b
	}
	if d == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = d4
t:
	if 0 < cu {
		goto u
	}
v:
	if c == 0 {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = ef
x:
	if 0 < cX {
		goto y
	}
z:
	if e == 0 {
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = eq
B:
	if dq <= 0 {
		bC = 1
		goto c
	}
	h = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 0
	if base.B2i32(e == v)|base.B2i32(h < v) != 0 {
		be = v
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if er <= h {
		be = 0
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es+h<<2)))
	be = et
d:
	if be != 0 {
		goto D
	}
	dQ = 0
E:
	if p < dQ {
		q = v
		goto b
	}
	dR = 1
	dS = h + dR
	if e == 0 {
		goto F
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = eA
G:
	if dS < dT {
		h = dS
		goto C
	}
	q = dR
b:
	bC = q
c:
	m.StepsLeft = b - 1
	Fn6261(m, c)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6261(m, d)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6261(m, e)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD == 0 {
		m.StepsLeft = b
		return bC
	}
a:
	m.StepsLeft = b
	return 0
o:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = y - 1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dY&4 != 0 {
		goto H
	}
	if y == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(d0+z<<2)))
	bX = 0
	bY = 16
	L = int32(uint32(K) >> (uint(bY) % 32))
	if L != 0 {
		goto J
	}
	bZ = bX
K:
	if L != 0 {
		goto L
	}
	N = K
M:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto N
	}
	b0 = 0
O:
	if O != 0 {
		goto P
	}
	P = N
Q:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto R
	}
	b1 = 0
S:
	if Q != 0 {
		goto T
	}
	R = P
U:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto V
	}
	b2 = 0
W:
	if S != 0 {
		goto X
	}
	b3 = R
Y:
	T = z<<5 | base.B2i32(K != bX) | bZ | b0 | b1 | b2 + base.B2i32(1 < uint32(b3))
e:
	p = T
	goto p
H:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < bF {
		goto Z
	}
	bV = x
aa:
	if y != 0 {
		goto ab
	}
	bW = 0
ac:
	T = bW
	goto e
Z:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	A = dZ
	r = z
	bG = x
	bH = bF
	bI = x
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto ae
	}
	B = -1
af:
	bJ = 0
	bK = 16
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	D = int32(uint32(C) >> (uint(bK) % 32))
	if D != 0 {
		goto ag
	}
	bL = bJ
ah:
	bM = 0
	if D != 0 {
		goto ai
	}
	E = C
aj:
	F = int32(uint32(E) >> 8)
	if F != 0 {
		goto ak
	}
	bN = bM
al:
	if F != 0 {
		goto am
	}
	G = E
an:
	H = int32(uint32(G) >> 4)
	if H != 0 {
		goto ao
	}
	bO = 0
ap:
	if H != 0 {
		goto aq
	}
	I = G
ar:
	J = int32(uint32(I) >> 2)
	if J != 0 {
		goto as
	}
	bP = 0
at:
	if J != 0 {
		goto au
	}
	bQ = I
av:
	if r != 0 {
		goto aw
	}
	bR = bL | base.B2i32(C != bM) | bN | bO | bP + base.B2i32(1 < uint32(bQ))
ax:
	bS = (B^-1)&32 + bG + bR
	bT = 1
	bU = bH - bT
	if bU != 0 {
		A = A + 4
		r = r - bT
		bG = bS
		bH = bU
		bI = B
		goto ad
	}
	bV = bS
	goto aa
ae:
	B = bI
	goto af
ag:
	bL = bK
	goto ah
ai:
	E = D
	goto aj
ak:
	bN = 8
	goto al
am:
	G = F
	goto an
ao:
	bO = 4
	goto ap
aq:
	I = H
	goto ar
as:
	bP = 2
	goto at
au:
	bQ = J
	goto av
aw:
	bR = bJ
	goto ax
ab:
	bW = bV
	goto ac
I:
	T = 0
	goto e
J:
	bZ = bY
	goto K
L:
	N = L
	goto M
N:
	b0 = 8
	goto O
P:
	P = O
	goto Q
R:
	b1 = 4
	goto S
T:
	R = Q
	goto U
V:
	b2 = 2
	goto W
X:
	b3 = S
	goto Y
q:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	W = V - 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if d1&4 != 0 {
		goto ay
	}
	if V == 0 {
		goto az
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(d3+W<<2)))
	cm = 0
	cn = 16
	ai = int32(uint32(ah) >> (uint(cn) % 32))
	if ai != 0 {
		goto aA
	}
	co = cm
aB:
	if ai != 0 {
		goto aC
	}
	aj = ah
aD:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto aE
	}
	cp = 0
aF:
	if ak != 0 {
		goto aG
	}
	al = aj
aH:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto aI
	}
	cq = 0
aJ:
	if am != 0 {
		goto aK
	}
	an = al
aL:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto aM
	}
	cr = 0
aN:
	if ao != 0 {
		goto aO
	}
	cs = an
aP:
	ap = W<<5 | base.B2i32(ah != cm) | co | cp | cq | cr + base.B2i32(1 < uint32(cs))
f:
	ct = ap
	goto r
ay:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < b4 {
		goto aQ
	}
	ck = U
aR:
	if V != 0 {
		goto aS
	}
	cl = 0
aT:
	ap = cl
	goto f
aQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	X = d2
	s = W
	b5 = U
	b6 = b4
	b7 = U
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto aV
	}
	Y = -1
aW:
	b8 = 0
	b9 = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(b9) % 32))
	if aa != 0 {
		goto aX
	}
	ca = b8
aY:
	cb = 0
	if aa != 0 {
		goto aZ
	}
	ab = Z
a0:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto a1
	}
	cc = cb
a2:
	if ac != 0 {
		goto a3
	}
	ad = ab
a4:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto a5
	}
	cd = 0
a6:
	if ae != 0 {
		goto a7
	}
	af = ad
a8:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto a9
	}
	ce = 0
ba:
	if ag != 0 {
		goto bb
	}
	cf = af
bc:
	if s != 0 {
		goto bd
	}
	cg = ca | base.B2i32(Z != cb) | cc | cd | ce + base.B2i32(1 < uint32(cf))
be:
	ch = (Y^-1)&32 + b5 + cg
	ci = 1
	cj = b6 - ci
	if cj != 0 {
		X = X + 4
		s = s - ci
		b5 = ch
		b6 = cj
		b7 = Y
		goto aU
	}
	ck = ch
	goto aR
aV:
	Y = b7
	goto aW
aX:
	ca = b9
	goto aY
aZ:
	ab = aa
	goto a0
a1:
	cc = 8
	goto a2
a3:
	ad = ac
	goto a4
a5:
	cd = 4
	goto a6
a7:
	af = ae
	goto a8
a9:
	ce = 2
	goto ba
bb:
	cf = ag
	goto bc
bd:
	cg = b8
	goto be
aS:
	cl = ck
	goto aT
az:
	ap = 0
	goto f
aA:
	co = cn
	goto aB
aC:
	aj = ai
	goto aD
aE:
	cp = 8
	goto aF
aG:
	al = ak
	goto aH
aI:
	cq = 4
	goto aJ
aK:
	an = am
	goto aL
aM:
	cr = 2
	goto aN
aO:
	cs = ao
	goto aP
s:
	cu = -1
	goto t
u:
	f = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 0
	if base.B2i32(d == aq)|base.B2i32(f < aq) != 0 {
		ar = aq
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 <= f {
		ar = 0
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+f<<2)))
	ar = d7
g:
	if ar != 0 {
		goto bg
	}
	cU = 0
bh:
	if p < cU {
		q = l
		goto b
	}
	cV = f + 1
	if d == 0 {
		goto bi
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = ee
bj:
	if cV < cW {
		f = cV
		goto bf
	}
	goto v
bg:
	as = 0
	if base.B2i32(d == as)|base.B2i32(f < as) != 0 {
		i = as
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d8 <= f {
		i = 0
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+f<<2)))
	i = ea
h:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = au - 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if eb&4 != 0 {
		goto bk
	}
	if au == 0 {
		goto bl
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = *(*int32)(unsafe.Add(a, uint32(ed+av<<2)))
	cN = 0
	cO = 16
	aH = int32(uint32(aG) >> (uint(cO) % 32))
	if aH != 0 {
		goto bm
	}
	cP = cN
bn:
	if aH != 0 {
		goto bo
	}
	aI = aG
bp:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto bq
	}
	cQ = 0
br:
	if aJ != 0 {
		goto bs
	}
	aK = aI
bt:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto bu
	}
	cR = 0
bv:
	if aL != 0 {
		goto bw
	}
	aM = aK
bx:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto by
	}
	cS = 0
bz:
	if aN != 0 {
		goto bA
	}
	cT = aM
bB:
	aO = av<<5 | base.B2i32(aG != cN) | cP | cQ | cR | cS + base.B2i32(1 < uint32(cT))
i:
	cU = aO
	goto bh
bk:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < cv {
		goto bC
	}
	cL = at
bD:
	if au != 0 {
		goto bE
	}
	cM = 0
bF:
	aO = cM
	goto i
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = ec
	t = av
	cw = at
	cx = cv
	cy = at
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto bH
	}
	ax = -1
bI:
	cz = 0
	cA = 16
	ay = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = int32(uint32(ay) >> (uint(cA) % 32))
	if az != 0 {
		goto bJ
	}
	cB = cz
bK:
	cC = 0
	if az != 0 {
		goto bL
	}
	aA = ay
bM:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto bN
	}
	cD = cC
bO:
	if aB != 0 {
		goto bP
	}
	aC = aA
bQ:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto bR
	}
	cE = 0
bS:
	if aD != 0 {
		goto bT
	}
	aE = aC
bU:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto bV
	}
	cF = 0
bW:
	if aF != 0 {
		goto bX
	}
	cG = aE
bY:
	if t != 0 {
		goto bZ
	}
	cH = cB | base.B2i32(ay != cC) | cD | cE | cF + base.B2i32(1 < uint32(cG))
b0:
	cI = (ax^-1)&32 + cw + cH
	cJ = 1
	cK = cx - cJ
	if cK != 0 {
		aw = aw + 4
		t = t - cJ
		cw = cI
		cx = cK
		cy = ax
		goto bG
	}
	cL = cI
	goto bD
bH:
	ax = cy
	goto bI
bJ:
	cB = cA
	goto bK
bL:
	aA = az
	goto bM
bN:
	cD = 8
	goto bO
bP:
	aC = aB
	goto bQ
bR:
	cE = 4
	goto bS
bT:
	aE = aD
	goto bU
bV:
	cF = 2
	goto bW
bX:
	cG = aF
	goto bY
bZ:
	cH = cz
	goto b0
bE:
	cM = cL
	goto bF
bl:
	aO = 0
	goto i
bm:
	cP = cO
	goto bn
bo:
	aI = aH
	goto bp
bq:
	cQ = 8
	goto br
bs:
	aK = aJ
	goto bt
bu:
	cR = 4
	goto bv
bw:
	aM = aL
	goto bx
by:
	cS = 2
	goto bz
bA:
	cT = aN
	goto bB
bi:
	cW = -1
	goto bj
w:
	cX = -1
	goto x
y:
	g = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 0
	if base.B2i32(c == aP)|base.B2i32(g < aP) != 0 {
		aQ = aP
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if eg <= g {
		aQ = 0
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+g<<2)))
	aQ = ei
j:
	if aQ != 0 {
		goto b2
	}
	dn = 0
b3:
	if p < dn {
		q = l
		goto b
	}
	do = g + 1
	if c == 0 {
		goto b4
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = ep
b5:
	if do < dp {
		g = do
		goto b1
	}
	goto z
b2:
	aR = 0
	if base.B2i32(c == aR)|base.B2i32(g < aR) != 0 {
		j = aR
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if ej <= g {
		j = 0
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek+g<<2)))
	j = el
k:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = aT - 1
	em = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if em&4 != 0 {
		goto b6
	}
	if aT == 0 {
		goto b7
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(eo+aU<<2)))
	dg = 0
	dh = 16
	a6 = int32(uint32(a5) >> (uint(dh) % 32))
	if a6 != 0 {
		goto b8
	}
	di = dg
b9:
	if a6 != 0 {
		goto ca
	}
	a7 = a5
cb:
	a8 = int32(uint32(a7) >> 8)
	if a8 != 0 {
		goto cc
	}
	dj = 0
cd:
	if a8 != 0 {
		goto ce
	}
	a9 = a7
cf:
	ba = int32(uint32(a9) >> 4)
	if ba != 0 {
		goto cg
	}
	dk = 0
ch:
	if ba != 0 {
		goto ci
	}
	bb = a9
cj:
	bc = int32(uint32(bb) >> 2)
	if bc != 0 {
		goto ck
	}
	dl = 0
cl:
	if bc != 0 {
		goto cm
	}
	dm = bb
cn:
	bd = aU<<5 | base.B2i32(a5 != dg) | di | dj | dk | dl + base.B2i32(1 < uint32(dm))
l:
	dn = bd
	goto b3
b6:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < cY {
		goto co
	}
	de = aS
cp:
	if aT != 0 {
		goto cq
	}
	df = 0
cr:
	bd = df
	goto l
co:
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = en
	u = aU
	cZ = aS
	c0 = cY
	c1 = aS
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto ct
	}
	aW = -1
cu:
	c2 = 0
	c3 = 16
	aX = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = int32(uint32(aX) >> (uint(c3) % 32))
	if aY != 0 {
		goto cv
	}
	c4 = c2
cw:
	c5 = 0
	if aY != 0 {
		goto cx
	}
	aZ = aX
cy:
	a0 = int32(uint32(aZ) >> 8)
	if a0 != 0 {
		goto cz
	}
	c6 = c5
cA:
	if a0 != 0 {
		goto cB
	}
	a1 = aZ
cC:
	a2 = int32(uint32(a1) >> 4)
	if a2 != 0 {
		goto cD
	}
	c7 = 0
cE:
	if a2 != 0 {
		goto cF
	}
	a3 = a1
cG:
	a4 = int32(uint32(a3) >> 2)
	if a4 != 0 {
		goto cH
	}
	c8 = 0
cI:
	if a4 != 0 {
		goto cJ
	}
	c9 = a3
cK:
	if u != 0 {
		goto cL
	}
	da = c4 | base.B2i32(aX != c5) | c6 | c7 | c8 + base.B2i32(1 < uint32(c9))
cM:
	db = (aW^-1)&32 + cZ + da
	dc = 1
	dd = c0 - dc
	if dd != 0 {
		aV = aV + 4
		u = u - dc
		cZ = db
		c0 = dd
		c1 = aW
		goto cs
	}
	de = db
	goto cp
ct:
	aW = c1
	goto cu
cv:
	c4 = c3
	goto cw
cx:
	aZ = aY
	goto cy
cz:
	c6 = 8
	goto cA
cB:
	a1 = a0
	goto cC
cD:
	c7 = 4
	goto cE
cF:
	a3 = a2
	goto cG
cH:
	c8 = 2
	goto cI
cJ:
	c9 = a4
	goto cK
cL:
	da = c2
	goto cM
cq:
	df = de
	goto cr
b7:
	bd = 0
	goto l
b8:
	di = dh
	goto b9
ca:
	a7 = a6
	goto cb
cc:
	dj = 8
	goto cd
ce:
	a9 = a8
	goto cf
cg:
	dk = 4
	goto ch
ci:
	bb = ba
	goto cj
ck:
	dl = 2
	goto cl
cm:
	dm = bc
	goto cn
b4:
	dp = -1
	goto b5
A:
	dq = -1
	goto B
D:
	bf = 0
	if base.B2i32(e == bf)|base.B2i32(h < bf) != 0 {
		k = bf
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	if eu <= h {
		k = 0
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+h<<2)))
	k = ew
m:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = bh - 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if ex&4 != 0 {
		goto cN
	}
	if bh == 0 {
		goto cO
	}
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = *(*int32)(unsafe.Add(a, uint32(ez+bi<<2)))
	dJ = 0
	dK = 16
	bu = int32(uint32(bt) >> (uint(dK) % 32))
	if bu != 0 {
		goto cP
	}
	dL = dJ
cQ:
	if bu != 0 {
		goto cR
	}
	bv = bt
cS:
	bw = int32(uint32(bv) >> 8)
	if bw != 0 {
		goto cT
	}
	dM = 0
cU:
	if bw != 0 {
		goto cV
	}
	bx = bv
cW:
	by = int32(uint32(bx) >> 4)
	if by != 0 {
		goto cX
	}
	dN = 0
cY:
	if by != 0 {
		goto cZ
	}
	bz = bx
c0:
	bA = int32(uint32(bz) >> 2)
	if bA != 0 {
		goto c1
	}
	dO = 0
c2:
	if bA != 0 {
		goto c3
	}
	dP = bz
c4:
	bB = bi<<5 | base.B2i32(bt != dJ) | dL | dM | dN | dO + base.B2i32(1 < uint32(dP))
n:
	dQ = bB
	goto E
cN:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < dr {
		goto c5
	}
	dH = bg
c6:
	if bh != 0 {
		goto c7
	}
	dI = 0
c8:
	bB = dI
	goto n
c5:
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = ey
	w = bi
	ds = bg
	dt = dr
	du = bg
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto da
	}
	bk = -1
db:
	dv = 0
	dw = 16
	bl = *(*int32)(unsafe.Add(a, uint32(bj)))
	bm = int32(uint32(bl) >> (uint(dw) % 32))
	if bm != 0 {
		goto dc
	}
	dx = dv
dd:
	dy = 0
	if bm != 0 {
		goto de
	}
	bn = bl
df:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto dg
	}
	dz = dy
dh:
	if bo != 0 {
		goto di
	}
	bp = bn
dj:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto dk
	}
	dA = 0
dl:
	if bq != 0 {
		goto dm
	}
	br = bp
dn:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto do
	}
	dB = 0
dp:
	if bs != 0 {
		goto dq
	}
	dC = br
dr:
	if w != 0 {
		goto ds
	}
	dD = dx | base.B2i32(bl != dy) | dz | dA | dB + base.B2i32(1 < uint32(dC))
dt:
	dE = (bk^-1)&32 + ds + dD
	dF = 1
	dG = dt - dF
	if dG != 0 {
		bj = bj + 4
		w = w - dF
		ds = dE
		dt = dG
		du = bk
		goto c9
	}
	dH = dE
	goto c6
da:
	bk = du
	goto db
dc:
	dx = dw
	goto dd
de:
	bn = bm
	goto df
dg:
	dz = 8
	goto dh
di:
	bp = bo
	goto dj
dk:
	dA = 4
	goto dl
dm:
	br = bq
	goto dn
do:
	dB = 2
	goto dp
dq:
	dC = bs
	goto dr
ds:
	dD = dv
	goto dt
c7:
	dI = dH
	goto c8
cO:
	bB = 0
	goto n
cP:
	dL = dK
	goto cQ
cR:
	bv = bu
	goto cS
cT:
	dM = 8
	goto cU
cV:
	bx = bw
	goto cW
cX:
	dN = 4
	goto cY
cZ:
	bz = by
	goto c0
c1:
	dO = 2
	goto c2
c3:
	dP = bA
	goto c4
F:
	dT = -1
	goto G
}
func Fn8762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, c, l, n, o, y, z, A, f, p, B, g, C, D, E int32
	var q, F, r, G, H, I, J, K, d, s, t, L, e, N, u, O int32
	var h, i, j, P, Q, v, R, S, T, U, V, W, X, Y, w int32
	_ = X
	k = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	l = c + 28
	n = c + 8
	if l != 0 {
		goto d
	}
e:
	if n != 0 {
		goto f
	}
g:
	f = c + 16
	p = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if g == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if p == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E != 16 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 45675616 {
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn8156(m, 0, c+24, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
k:
	s = 104
	if d != 0 {
		goto l
	}
	t = s
m:
	h = 0
	i = t
	j = k
c:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8724285)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11752(m, 5, i, v, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6430(m, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7289(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = k
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = z
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
o:
	m.StepsLeft = b - 1
	Fn6430(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	X = Fn8245(m, l0, W, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 1
	goto n
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	e = Fn6611(m, c+28, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	u = Fn6640(m, e, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = u
	if u != 0 {
		goto o
	}
	h = d
	i = 109
	j = e
	goto c
i:
	t = 105
	goto m
j:
	m.StepsLeft = b - 1
	H = Fn8158(m, 0, c+24, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		d = H
		goto k
	}
a:
	m.StepsLeft = b
	return 0
p:
	h = d
	i = s
	j = 0
	goto c
}
func Fn8763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, d, q, r, s, h, t, i, u, v, w, x, y, f int32
	var z, A, j, B, C, g, D, k, E, F, G, H, l, I, J, K int32
	var L, N, O, P, Q, n, R, S, T, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	d = Fn6429(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	i = d + 8
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if u == 45675616 {
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn8157(m, e, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
e:
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f <= 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+68))
	m.StepsLeft = a - 1
	g = Fn6639(m, C, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn6612(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k <= 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	m.StepsLeft = a - 1
	L = Fn6571(m, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	P = Fn7427(m, l0, L, 16, d, O, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		o = 1
		goto h
	}
b:
	n = 0
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11758(m, R, 9059171, n)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6430(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = n
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723683)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 5, 524301, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	v = Fn8159(m, e, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto e
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723683)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 5, 524301, j, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8723683)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 5, 524301, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, e, t, Z, u, v, f, aa, ab, ac, w, g, x, ad, y, z int32
	var h, ae, af, ag, A, i, B, ah, C, D, c, ai, aj, ak, al, am int32
	var an, E, j, F, ao, G, H, d, I, ap, aq, ar, as, at, au, J int32
	var k, K, av, L, N, l, aw, ax, ay, O, n, P, az, Q, R, o int32
	var aA, aB, aC, S, T, p, U, aD, V, W, q, aE, aF, aG, aH, aI int32
	var X, aJ, Y, aK, r int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto c
	}
	e = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn23706(m, 8600539, t)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto n
	}
	u = e + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		e = u
		t = v
		goto m
	}
c:
	f = 0
o:
	if f != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto d
	}
	g = l1
	x = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn23706(m, 8650090, x)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto s
	}
	y = g + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		g = y
		x = z
		goto r
	}
d:
	h = 0
t:
	if h != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	i = l1
	B = A
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn23706(m, 8417163, B)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto x
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto w
	}
e:
	c = 0
y:
	if c == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	aj = Fn6746(m, c, l0, ai)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	am = Fn6740(m, c, l0, al)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto g
	}
	j = l1
	F = E
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ao = Fn23706(m, 8417109, F)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		goto A
	}
	G = j + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		j = G
		F = H
		goto z
	}
g:
	d = 0
B:
	if d == 0 {
		goto h
	}
	I = l0 + 32
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	aq = Fn6746(m, d, I, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	at = Fn6740(m, d, I, as)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J == 0 {
		goto i
	}
	k = l1
	K = J
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	av = Fn23706(m, 8605206, K)
	b = m.M
	a = m.StepsLeft
	if av == 0 {
		goto D
	}
	L = k + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		k = L
		K = N
		goto C
	}
i:
	l = 0
E:
	if l != 0 {
		goto F
	}
G:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	if O == 0 {
		goto j
	}
	n = l1
	P = O
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	az = Fn23706(m, 8600532, P)
	b = m.M
	a = m.StepsLeft
	if az == 0 {
		goto I
	}
	Q = n + 20
	R = *(*int32)(unsafe.Add(b, uint32(Q)))
	if R != 0 {
		n = Q
		P = R
		goto H
	}
j:
	o = 0
J:
	if o != 0 {
		goto K
	}
L:
	S = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T == 0 {
		goto k
	}
	p = l1
	U = T
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aD = Fn23706(m, 8795302, U)
	b = m.M
	a = m.StepsLeft
	if aD == 0 {
		goto N
	}
	V = p + 20
	W = *(*int32)(unsafe.Add(b, uint32(V)))
	if W != 0 {
		p = V
		U = W
		goto M
	}
k:
	q = 0
O:
	if q == 0 {
		r = S
		goto l
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	m.StepsLeft = a - 1
	aG = Fn6746(m, q, aE, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		r = S
		goto l
	}
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, X, 8491254)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 104, Y, Y)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = X
l:
	m.StepsLeft = a
	return r
n:
	f = e
	goto o
p:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	ab = Fn6725(m, f, aa)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = a
	return 0
s:
	h = g
	goto t
u:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	m.StepsLeft = a - 1
	af = Fn6725(m, h, ae&1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	goto v
x:
	c = i
	goto y
A:
	d = j
	goto B
D:
	l = k
	goto E
F:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	ax = Fn6725(m, l, aw)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto G
I:
	o = n
	goto J
K:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	aB = Fn6725(m, o, aA)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	goto L
N:
	q = p
	goto O
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, x, y, l, z, n, o, A, B, C, f, p int32
	var q, r, g, h, e, s, D, E, t, F, u, v, w, G, H, I int32
	if 1073741824 <= uint32(l3) {
		goto c
	}
	g = l1
	h = l2
	e = l3
d:
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 1
c:
	i = l0 + 32
	c = l1
	d = l2
	j = l3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if k != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if A&2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn8944(m, d, c, 1073741824, o, i, n)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	f = 1073741824
	p = c + f
	q = d + f
	r = j - f
	if j < f {
		c = p
		d = q
		j = r
		goto g
	}
	g = p
	h = q
	e = r
	goto d
h:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	l = 1
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, d, c, 1073741824, x, i, int32(uint32(y)>>(uint(l)%32))&l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn8943(m, d, c, 1073741824, o, i, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if s != 0 {
		goto j
	}
	u = l0 + 32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if G&2 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn8944(m, h, g, e, w, u, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
j:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	t = 1
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, h, g, e, D, l0+32, int32(uint32(E)>>(uint(t)%32))&t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
k:
	m.StepsLeft = a - 1
	Fn8943(m, h, g, e, w, u, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
}
func Fn9099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, n, c, y, z, A, o, d, B, C, p, e, q, f, D, g int32
	var E, r, F, G, s, H, I, t, J, K, u, v, L, w, N, O int32
	var k, l, P, Q, R, h, x, S, T, U, V, W, X, i int32
	if l2 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	if T&1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	W = Fn9101(m, l0, l2, l1, l3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = W
b:
	m.StepsLeft = a
	return i
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	n = j & 4
	if j&1 != 0 {
		goto f
	}
	if n == 0 {
		goto g
	}
h:
	p = 0
	e = p
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + 108 + e
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = l0 + 124 + e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f+r))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g+r))))
	s = 2
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f+s))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g+s))))
	t = 3
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f+t))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g+t))))
	u = q | (D ^ E) | (F ^ G) | (H ^ I) | (J ^ K)
	v = e + 4
	if 16 != v {
		e = v
		q = u
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	m.StepsLeft = a
	return base.B2i32(u&255 == 0) & int32(uint32(L)>>1)
f:
	if n != 0 {
		goto j
	}
	c = 0
	m.StepsLeft = a - 1
	y = Fn9100(m, l0, c, c, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		i = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	o = A
k:
	m.StepsLeft = a
	return int32(uint32(o)>>2) & 1
j:
	o = j
	goto k
a:
	m.StepsLeft = a
	return 0
g:
	d = 0
	m.StepsLeft = a - 1
	B = Fn9101(m, l0, d, d, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		i = d
		goto b
	}
	goto h
d:
	if l3 == 0 {
		goto l
	}
	w = 0
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = (O + l3 + 15) & -16
	m.StepsLeft = a - 1
	l = Fn11757(m, N, k, 9059171, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		i = w
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l
	if l3 != 0 {
		goto m
	}
n:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = R + l3
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
	if uint32(k) <= uint32(h) {
		goto o
	}
	x = k - h
	if x != 0 {
		goto p
	}
q:
	m.StepsLeft = a
	return 1
l:
	m.StepsLeft = a
	return 1
m:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	base.MemoryCopy(m, l+Q, l2, l3)
	goto n
o:
	m.StepsLeft = a
	return 1
p:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	base.MemoryFill(m, S+h, int32(0), x)
	goto q
e:
	m.StepsLeft = a - 1
	U = Fn9100(m, l0, l2, l1, l3)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return U
}
func Fn9769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, t, f, u, g, v, w, h, i, x, y, z, j, A int32
	var k, B, C, D, l, E, F, G, H, n, o, I, J, p, K, q int32
	var L, e int32
	var d int64
	r = m.G0
	c = r - 48
	m.G0 = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if s == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(c))) = 8630198
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	x = m.T0[i].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, j, 8440460)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 182, k, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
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
	Fn11751(m, 9059171, 0, 8630006)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 201, l, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = j
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, f, 8630006)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 199, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = f
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, w, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	if G != 0 {
		e = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, p, 8630006)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 199, q, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = p
	goto c
}
func Fn10049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, c, y, z, A, B, C, D, n, f, o, h, p, E, F int32
	var i, q, r, j, s, G, g, t, u, k, v, w, d, H int32
	var I, l int64
	e = 0
	x = m.G0
	c = x - 144
	m.G0 = c
	m.StepsLeft = a - 1
	y = Fn8448(m, l3, l4, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 1 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn8454(m, l3, l1, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 1 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn8459(m, l3, c, 136)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 1 {
		d = e
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(c)))
	base.MemoryFill(m, l0, int32(0), int32(1024))
	n = 256 - l5
	if 255 < uint32(n) {
		d = 1
		goto a
	}
	f = n
	o = 8
	l = I
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = o
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 136 {
		goto e
	}
	i = h
f:
	q = i + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i+c))))
	if uint32(f) < uint32(r) {
		h = q
		goto d
	}
	j = 2
	s = l0 + r<<(uint(j)%32)
	G = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(l0+f<<(uint(j)%32)))) = G
	g = 1
	t = base.I32_wrap_i64(l) << (uint(g) % 32) & j
	u = g - t
	k = u >> 31
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = k
	v = k ^ -1
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = v
	*(*int32)(unsafe.Add(b, uint32(s))) = v&u | k&(t^8380418)
	w = f + g
	if w != 256 {
		f = w
		o = q
		l = int64(uint64(l) >> 1)
		goto c
	}
	d = g
a:
	m.StepsLeft = a - 1
	Fn6420(m, c, 136)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		m.G0 = c + 144
		m.StepsLeft = a
		return d
	}
b:
	m.StepsLeft = a
	return 0
e:
	p = 0
	m.StepsLeft = a - 1
	E = Fn8459(m, l3, c, 136)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		d = p
		goto a
	}
	i = p
	goto f
}
func Fn10130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, e, i, j, k, l, n, o, p, f, q, r, s, t int32
	var g, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G int64
	h = m.G0
	b = h - 144
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	d = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	e = b + 80
	m.StepsLeft = c - 1
	i = Fn10125(m, b+16, e, 64, l4, l5)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	l = Fn10131(m, l0, l2, b+48, l3, l4, l5)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6420(m, b+80, 64)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	g = 1
d:
	m.StepsLeft = c - 1
	Fn6420(m, b+16, 64)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = b + 144
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c - 1
	Fn11750(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = c - 1
	Fn11751(m, 9059171, f, 8560107)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	m.StepsLeft = c - 1
	Fn11752(m, 15, 786691, 8583429, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = f
		goto d
	}
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn6420(m, e, 64)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10290(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, t, u, d, h, k, v, e, i, l, w, n, f, x, y int32
	var z, o, p, q, r, A, s, j, B, C, D, E, F, G, H, I int32
	var J int32
	var K, L, N, O int64
	g = 0
	m.StepsLeft = c - 1
	b = Fn11755(m, 36, 9059171, g)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	s = 0
e:
	m.StepsLeft = c
	return s
b:
	m.StepsLeft = c - 1
	Fn8129(m, j)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn8129(m, C)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn8442(m, E)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn11760(m, G, H, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn11758(m, b, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto h
	}
	n = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto j
	}
	o = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	r = Fn6310(m, p, q)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if r == 0 {
		j = e
		goto b
	}
c:
	s = b
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k + 1
	if base.B2i32(0 < k) == 0 {
		j = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = v
	goto g
h:
	l = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l + 1
	if base.B2i32(0 < l) == 0 {
		j = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = w
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if x == 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = z
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = y + 1
	goto m
}
func Fn10413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, w, i, d, x, y, j, z, A, h, B, C, D, k int32
	var l, e, n, o, p, f, q, r, s, E, F, G, t, H, I, J int32
	var K, L, N, O, P, Q, R, S, g int32
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l2 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = w
d:
	m.StepsLeft = a - 1
	d = Fn8464(m, v, l1, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn10388(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 < h {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8739682)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn11752(m, 57, 174, 8512413, c+16)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	Fn8442(m, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return g
c:
	i = l2
	goto d
a:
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
	j = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, j, 8739682)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn11752(m, 57, 122, 8775258, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = j
	goto b
h:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn8442(m, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = h
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = d
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	S = R | 4
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(S)
	g = 1
	goto b
f:
	m.StepsLeft = a - 1
	C = Fn10415(m, l0, 0, l1, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	k = l0 + 96
	l = 49
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = k + e
	o = l1 + e
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if p == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(p)
	f = e + 1
	if l != f {
		e = f
		goto i
	}
	q = k + f
	r = l1 + f
	s = l
k:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(E)
	m.StepsLeft = a - 1
	F = Fn23713(m, r)
	b = m.M
	a = m.StepsLeft
	if uint32(F+s) < 50 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, t, 8739682)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	m.StepsLeft = a - 1
	Fn11752(m, 57, 122, 8631203, c+32)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8442(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = t
	goto b
j:
	q = n
	r = o
	s = e
	goto k
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, d, x, y, z, A, B, C, D, p, E, F, G, e, q int32
	var H, I, i, J, K, L, N, O, P, f, Q, R, S, c, j, T int32
	var k, r, s, t, l, U, V, W, X, n, o, Y, u, v, Z, aa int32
	var ab, ac, g int32
	h = 0
	w = m.G0
	d = w - 32
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	y = x | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(y)
	m.StepsLeft = b - 1
	z = Fn10594(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		g = h
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn10599(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if D == 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	e = d + 4
	q = l0 + 63
	m.StepsLeft = b - 1
	H = Fn6706(m, e, q, 256)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	i = 0
	if G != 1143 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn9729(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn9724(m, e, -1, 10917059, 10)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn9730(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = base.B2i32(O != 0)
c:
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn6709(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto i
	}
e:
	m.StepsLeft = b - 1
	Fn6714(m, d+4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	m.StepsLeft = b - 1
	ab = Fn8448(m, Z, aa, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = base.B2i32(ab != 0)
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	p = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = p
	if p == 0 {
		g = h
		goto b
	}
	goto h
i:
	c = d + 4
	j = l0 + 320
	if j == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = T
j:
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == k {
		goto k
	}
	l = r
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if U&1 != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = l + X
f:
	o = n
n:
	m.StepsLeft = b - 1
	Fn6714(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = base.B2i32(u == 0)
	if v|v != 0 {
		goto d
	}
	base.MemoryCopy(m, q, o, u)
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		n = k
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		n = k
		goto f
	}
	l = t
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = l + V - W
	goto n
}
func Fn11486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, y, j, z, A, B, k, f, l, C, n, o, c, g, D, E int32
	var F, p, G, q, H, I, J, K, r, h, s, L, t, u, d, N int32
	var O, P, v, Q, w, x, R, S, T, U, e int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = y
h:
	if l1 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	A = Fn8897(m, l0+20, l1, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto e
	}
	f = l1
	l = k
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn23706(m, 8476924, l)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto l
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto k
	}
e:
	c = 0
m:
	if c == 0 {
		goto c
	}
	g = 0
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11760(m, D, E, 9059171, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	p = l0 + 4
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if G == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if I == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn6737(m, c, p, 0, l0+8)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		e = g
		goto b
	}
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto f
	}
	h = l1
	s = r
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn23706(m, 8448072, s)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto p
	}
	t = h + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		h = t
		s = u
		goto o
	}
f:
	d = 0
q:
	if d == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn11760(m, N, O, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 0
	v = l0 + 12
	Q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if Q == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if S == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	T = Fn6737(m, d, v, 0, l0+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = 1
		goto b
	}
d:
	e = 0
b:
	m.StepsLeft = a
	return e
g:
	j = 0
	goto h
i:
	m.StepsLeft = a
	return 1
j:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
l:
	c = f
	goto m
n:
	m.StepsLeft = a - 1
	q = Fn11754(m, 1, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = q
	if q != 0 {
		goto c
	}
	e = g
	goto b
p:
	d = h
	goto q
r:
	m.StepsLeft = a
	return 1
s:
	w = 1
	m.StepsLeft = a - 1
	x = Fn11754(m, w, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = x
	if x == 0 {
		goto d
	}
	e = w
	goto b
t:
	m.StepsLeft = a
	return 1
}
func Fn12051(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, O, w, P, d, x, k, e, g, Q, y, z, l, n, A, B int32
	var R, S, C, h, D, i, E, T, U, F, V, o, G, W, H, I int32
	var J, X, p, q, r, s, t, Y, j, f, u, Z, K, L, v, aa int32
	var ab, ac, N, ad, ae int32
	c = 0
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != 2 {
		goto f
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 8 {
		goto g
	}
	F = x
h:
	if F&255 == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	G = Fn708(m, d, o)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if G == 0 {
		goto j
	}
	H = G
k:
	j = 0
	f = H
b:
	m.StepsLeft = a - 1
	u = Fn11825(m, j, f, 1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	K = 2
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = K
	L = 0
	m.StepsLeft = a - 1
	v = Fn11835(m, l0 - -64, L, 9059171, L, K)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v != 0 {
		goto m
	}
n:
	if f != 0 {
		goto o
	}
e:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, t, q, p, r, s)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = 2
	m.StepsLeft = a - 1
	Fn690(m, w, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		p = 0
		q = c
		r = c
		s = c
		t = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
j:
	I = 0
	J = *(*int32)(unsafe.Add(b, _consts[91]))
	if J == I {
		goto p
	}
	X = *(*int32)(unsafe.Add(b, uint32(J)+4))
	p = X + 16
	q = o
	r = 0
	s = d
	t = 5
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, _consts[91]))
	if e == 0 {
		j = k
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if g == e {
		j = k
		f = c
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if Q&1 != 0 {
		goto q
	}
	C = g
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(C)+8))
	D = base.B2i32(h == e)
	if h == e {
		i = D
		goto d
	}
	if h != 0 {
		C = h
		goto r
	}
	i = D
d:
	E = i
s:
	if E != 0 {
		goto t
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	F = U
	goto h
q:
	y = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if y == 0 {
		goto u
	}
	z = y + 1
	l = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = z - 1
	A = 0
	B = base.B2i32(n != A)
	if n == A {
		i = B
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+288))
	S = *(*int32)(unsafe.Add(b, uint32(R+l)))
	if S != e {
		z = n
		l = l + 4
		goto v
	}
	i = B
	goto d
u:
	E = 0
	goto s
t:
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	j = T
	f = c
	goto b
i:
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	H = V
	goto k
p:
	p = I
	q = o
	r = 34
	s = d
	t = 9
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	ab = Fn8483(m, u, v)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto w
	}
	N = 2
x:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = N
	m.StepsLeft = a - 1
	Fn8243(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
w:
	N = 3
	goto x
o:
	m.StepsLeft = a - 1
	Fn7818(m, u)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, d, o, p, q, r, s, t, g, u, c, h, v, i, j int32
	var w, x, y, z, A, B, C, e, k, D, E, F, l, G, H, I int32
	f = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(f)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 15
	m.StepsLeft = b - 1
	p = Fn728(m, o, 8796321, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	m.StepsLeft = b - 1
	s = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if r != 0 {
		goto e
	}
	g = 7614
f:
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[92]))
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+52))
	i = v
h:
	m.StepsLeft = b - 1
	j = Fn11754(m, i<<2, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	if j != 0 {
		goto i
	}
j:
	m.G0 = c + 32
	goto d
e:
	g = 7613
	goto f
g:
	i = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3112
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	m.StepsLeft = b - 1
	Fn6253(m, x, 3110, 3111, c+20)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn23694(m, z, A, 4, 3113)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < C {
		goto k
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn11758(m, H, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	e = 0
	k = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D+e)))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, E, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l < G {
		e = e + 4
		k = l
		goto l
	}
	goto b
	goto b
}
func Fn12135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var b, e, z, k, s, t, u, l, i, n, o, A, c, d, v, w int32
	var p, q, x, y, f, g, h, r int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b
	if base.B2i32(l2 < b)|base.B2i32(uint32(l1) <= uint32(e)) == b {
		goto e
	}
	t = e
	u = 0
f:
	l = l3
	i = t
	n = u
	o = b
b:
	if uint32(l1) <= uint32(i) {
		r = b
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 9 < uint32((A-48)&255) {
		r = b
		goto c
	}
	c = i
	d = b
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((v-48)&255) {
		goto d
	}
	w = c + 1
	p = d*10 + v - 48
	if uint32(p) <= uint32(l) {
		c = w
		d = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l4
	f = w
	g = p
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = h
c:
	m.StepsLeft = j
	return r
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch z - 43 {
	case 0:
		goto h
	default:
		l = l3
		i = e
		n = b
		o = b
		goto b
	case 2:
	}
	s = 1
	t = e + s
	u = s
	goto f
h:
	k = 1
	l = l3 - l2
	i = e + k
	n = k
	o = k
	goto b
d:
	q = 1
	x = 0
	if base.B2i32(n == x)|base.B2i32(l2 < x) != 0 {
		f = c
		g = d
		h = q
		goto a
	}
	if d == 0 {
		goto i
	}
	if o != 0 {
		goto j
	}
	if l2 < d {
		goto k
	}
	f = c
	g = l2 - d + 1
	h = q
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 126
	y = 0
	f = c
	g = y
	h = y
	goto a
j:
	f = c
	g = l2 + d
	h = q
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 115
	f = c
	g = d
	h = 0
	goto a
}
func Fn12152(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, e, i, j, f, g, k, l, n, o, p, q, r, s, h int32
	var t, u, v, w int32
	a = l0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto c
	case 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto b
	case 10, 11, 12, 14:
		goto e
	case 21, 26:
		goto f
	case 36, 38, 40, 42, 44:
		goto g
	case 49:
		goto h
	case 51, 52:
		goto i
	default:
	}
	if 2 <= uint32(d-4) {
		goto b
	}
i:
	if l1 == 0 {
		goto b
	}
c:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[93]))))
	a = a + w
	goto a
j:
	m.StepsLeft = c
	return a
b:
	goto j
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[93]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = u + (a + v)
	goto a
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if q != 149 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	h = r + (a + s<<8)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t != 121 {
		goto b
	}
	a = h + 3
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	a = o + (a + p<<8) + 4
	goto a
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = l + (a + n<<8)
	goto a
e:
	if l1 == 0 {
		goto b
	}
	e = a
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	f = i + (e + j<<8)
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if g == 120 {
		e = f
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[93]))))
	a = f + k
	goto a
}
func Fn12175(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var O, i, s, P, t, d, b, Q, g, R, S, T, U, V, u, W int32
	var v, X, w, Y, x, Z, y, z, aa, ab, ac, ad, ae, af, A, j int32
	var e, c, ag, h, ah, ai, aj, ak, al, B, am, C, an, D, ao, E int32
	var ap, F, G, aq, ar, as, at, au, av, H, k, l, aw, I, ax, J int32
	var ay, p, q, az, aA, K, n, o, aB, L, aC, aD, aE, r, N int32
	O = m.G0
	i = O - 16
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		goto i
	}
	N = s
j:
	m.G0 = i + 16
	m.StepsLeft = f
	return N
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = i + 8
	if 0|b == t {
		goto k
	}
	if d == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if Q != 1346589253 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g&1 == 0 {
		goto n
	}
	switch int32(19) {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	case 18:
		goto G
	case 19:
		goto H
	case 20:
		goto I
	case 21:
		goto J
	case 22:
		goto K
	case 23:
		goto L
	case 24:
		goto M
	case 25:
		goto N
	case 26:
		goto O
	default:
		A = -34
	}
P:
	j = A
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = i + 12
	if 0|c == 0 {
		goto Q
	}
	if e == 0 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ag != 1346589253 {
		goto S
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if h&1 == 0 {
		goto T
	}
	switch int32(18) {
	case 0:
		goto U
	case 1:
		goto V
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
	case 8:
		goto ac
	case 9:
		goto ad
	case 10:
		goto ae
	case 11:
		goto af
	case 12:
		goto ag
	case 13:
		goto ah
	case 14:
		goto ai
	case 15:
		goto aj
	case 16:
		goto ak
	case 17:
		goto al
	case 18:
		goto am
	case 19:
		goto an
	case 20:
		goto ao
	case 21:
		goto ap
	case 22:
		goto aq
	case 23:
		goto ar
	case 24:
		goto as
	case 25:
		goto at
	case 26:
		goto au
	default:
		H = -34
	}
av:
	k = H
d:
	l = 0
	aw = base.B2i32(j < l)
	if base.B2i32(aw == l)&base.B2i32(l <= k) == l {
		goto aw
	}
	m.StepsLeft = f - 1
	J = Fn5038(m, P+1, 4)
	a = m.M
	f = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	p = l0
ax:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if p == 0 {
		r = J
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	K = q + 2
	m.StepsLeft = f - 1
	n = Fn23713(m, K)
	a = m.M
	f = m.StepsLeft
	m.StepsLeft = f - 1
	o = Fn5030(m, n&-8+24)
	a = m.M
	f = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	L = o + 16
	if n != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(J+az<<10+aA<<2))) = o
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(n+L))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD + aE
	p = p - 1
	goto ax
k:
	j = 4
	goto c
l:
	j = -51
	goto c
m:
	j = -31
	goto c
n:
	j = -32
	goto c
f:
	j = -55
	goto c
a:
	A = 0
	goto P
K:
	af = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	goto a
I:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 112
	goto a
F:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto a
G:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto a
E:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	goto a
D:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	goto a
C:
	z = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == -1 {
		goto f
	}
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>13) & 1
	goto a
z:
	if g&128 != 0 {
		goto aA
	}
	y = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>7) & 1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>10) & 1
	goto a
N:
	x = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == -1 {
		goto f
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>11) & 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>22) & 1
	goto a
M:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y<<3 + 88
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = (d + 20) & (g << 25 >> 31)
	goto a
t:
	if g&16 != 0 {
		goto aC
	}
	w = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto a
u:
	if g&16 != 0 {
		goto aE
	}
	v = int32(uint32(g)>>8) & 2
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto a
O:
	W = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	goto a
J:
	u = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != -1 {
		goto a
	}
	goto f
s:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto a
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	goto a
q:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	goto a
p:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	goto a
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto a
aE:
	v = 1
	goto aF
aC:
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	w = X
	goto aD
aA:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	y = Z
	goto aB
Q:
	k = 4
	goto d
R:
	k = -51
	goto d
S:
	k = -31
	goto d
T:
	k = -32
	goto d
g:
	k = -55
	goto d
b:
	H = 0
	goto av
aq:
	av = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto b
ao:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 112
	goto b
al:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	goto b
am:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto b
ak:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	goto b
aj:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	goto b
ai:
	G = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == -1 {
		goto g
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>13) & 1
	goto b
af:
	if h&128 != 0 {
		goto aG
	}
	F = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>7) & 1
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & 1
	goto b
at:
	E = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == -1 {
		goto g
	}
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>11) & 1
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>22) & 1
	goto b
as:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao<<3 + 88
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = (e + 20) & (h << 25 >> 31)
	goto b
Z:
	if h&16 != 0 {
		goto aI
	}
	D = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	goto b
aa:
	if h&16 != 0 {
		goto aK
	}
	C = int32(uint32(h)>>8) & 2
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto b
au:
	am = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	goto b
ap:
	B = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != -1 {
		goto b
	}
	goto g
Y:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	goto b
X:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto b
W:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	goto b
V:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	goto b
U:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	goto b
aK:
	C = 1
	goto aL
aI:
	an = *(*int32)(unsafe.Add(a, uint32(e)+88))
	D = an
	goto aJ
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+92))
	F = ap
	goto aH
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	N = r
	goto j
aw:
	if j < l {
		goto aM
	}
	I = k
aN:
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	m.StepsLeft = f - 1
	Fn23443(m, 0, 2, 8788278, i)
	a = m.M
	f = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	r = t
	goto h
aM:
	I = j
	goto aN
e:
	m.StepsLeft = f
	return 0
ay:
	base.MemoryCopy(m, L, K, n)
	goto az
}
func Fn12240(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, c, y, z, A, B, C, D, h, E, F int32
	var G, d, H int32
	var i, j, k, e, I, l, n, f, o, p, g, J, q, r int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if v != 0 {
		goto f
	}
g:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	if i < j {
		goto h
	}
	k = j
i:
	c = base.I32_wrap_i64(k)
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = z
	m.StepsLeft = b - 1
	A = Fn12241(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = base.I64_extend_i32_u(c - C)
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e + I
	l = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	n = l - e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = n
	if A == -1 {
		goto b
	}
	if e != l {
		goto l
	}
m:
	d = 0
c:
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = H
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b - 1
	t = Fn12239(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		d = -1
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	w = Fn12241(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		d = -1
		goto c
	}
	goto g
h:
	k = i
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryFill(m, y, int32(0), c)
	goto k
l:
	f = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = D
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	if f < o {
		goto o
	}
	p = o
p:
	h = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	m.StepsLeft = b - 1
	E = Fn12241(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = base.I64_extend_i32_u(h - G)
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + J
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	r = q - g
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = r
	if E == -1 {
		goto b
	}
	if g != q {
		f = r
		goto n
	}
	goto m
o:
	p = f
	goto p
}
func Fn12336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, h, i, v, f, g, w, x, y, j, d, e, z, k int32
	var A, B, C, D, E, F, G, l, H, n, I, J, K, L, N, o int32
	var p, q, r, O, P, Q, s, R int32
	_ = x
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	h = Fn12319(m, l1, u)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = c + 12
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	m.StepsLeft = b - 1
	x = Fn12334(m, l0, l1, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = l4 + v
	if uint32(j) < uint32(i) {
		goto c
	}
	d = j
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn12329(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = c + 12
	m.StepsLeft = b - 1
	Fn12312(m, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	J = Fn12328(m, l0, l, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12312(m, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	m.StepsLeft = b - 1
	Fn12312(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(l4) < uint32(p) {
		goto g
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	P = Fn12319(m, r, O)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h ^ 1
a:
	m.StepsLeft = b
	return 0
c:
	d = i
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z + 1
	m.StepsLeft = b - 1
	k = Fn12329(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12312(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	m.StepsLeft = b - 1
	C = Fn12328(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12312(m, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	m.StepsLeft = b - 1
	Fn12312(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12312(m, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto f
g:
	q = l4
	goto h
}
func Fn12404(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, c, o, J, p, K, q, L, r, s, t, u, N, v, O int32
	var d, w, P, Q, h, i, R, x, j, y, e, f, S, z, T, U int32
	var A, k, B, l, g, V, C, W, D, E, X, Y, Z, aa, F, ab int32
	var ac, G, ad, ae, af, H, ag, ah, ai int32
	_, _ = P, ag
	n = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	o = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != o {
		goto h
	}
	q = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 7 {
		goto i
	}
	r = 9
	s = q
	t = 6
	u = 1
j:
	m.StepsLeft = b - 1
	Fn691(m, r, u, 0, t, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	d = *(*int32)(unsafe.Add(a, uint32(O)+92))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto k
	}
	h = w
l:
	i = *(*int32)(unsafe.Add(a, uint32(v)+16))
	R = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(i+(R|h)<<2)))
	if x == -1 {
		goto d
	}
	j = x + i
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y == d {
		l = j
		goto e
	}
	e = j
	f = y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(S != h) != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != T {
		goto f
	}
	m.StepsLeft = b - 1
	U = Fn23700(m, f+16, d+16, z)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		l = e
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto d
	}
	k = A + i
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if B != d {
		e = k
		f = B
		goto m
	}
	l = k
e:
	g = l
n:
	if g == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if V != 6 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if W == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = D - 8
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if X != 0 {
		goto o
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	m.StepsLeft = b - 1
	ab = Fn12368(m, c+12, C, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto p
	}
g:
	m.StepsLeft = b - 1
	Fn12312(m, c+12)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	ae = *(*int32)(unsafe.Add(a, _consts[95]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	H = 0
	m.StepsLeft = b - 1
	ag = Fn545(m, H, H, 8460888, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
h:
	p = 1
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		r = o
		s = n
		t = n
		u = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	*(*int32)(unsafe.Add(a, uint32(D-12))) = G
	goto b
k:
	m.StepsLeft = b - 1
	P = Fn4536(m, d)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = Q
	goto l
d:
	g = 0
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, _consts[95]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	Fn3284(m, Z+16, 8663963)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= G {
		goto q
	}
	goto g
	goto g
}
func Fn12555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, z, e, j, A, B, k, l, s, C, t, u, v, n, o int32
	var D, p, w, h, x, q, E, y, F, f, r, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, c int32
	var i int64
	if l1 == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	g = 8911189
g:
	d = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = m.G0
	e = z - 32
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if j != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	B = Fn23705(m, d, base.I32_extend8_s(j))
	b = m.M
	a = m.StepsLeft
	h = B
d:
	m.G0 = e + 32
	x = h - d
	q = d + x
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	y = Fn5308(m, l0, x, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		c = y
		goto a
	}
	f = -1
	if y < 0 {
		c = f
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	switch r - 9 {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 3:
		goto b
	case 4:
		goto m
	default:
	}
	switch r - 34 {
	case 0:
		goto n
	case 1, 2, 3:
		goto b
	case 4:
		goto o
	default:
	}
	switch r - 60 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
b:
	d = q + 1
	goto h
e:
	m.StepsLeft = a
	return 0
f:
	g = 9018266
	goto g
r:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(e))) = i
	k = g + 1
	l = j
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = e + int32(uint32(l)>>3)&28
	C = *(*int32)(unsafe.Add(b, uint32(s)))
	t = 1
	*(*int32)(unsafe.Add(b, uint32(s))) = int32(int64(C) | int64(t<<(uint(l)%32)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if u != 0 {
		k = k + t
		l = u
		goto s
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		h = d
		goto d
	}
	n = d
	o = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(e+int32(uint32(o)>>3)&28)))
	if int32(uint32(D)>>(uint(o)%32))&1 != 0 {
		h = n
		goto d
	}
	p = n + 1
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if w != 0 {
		n = p
		o = w
		goto t
	}
	h = p
	goto d
i:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if A != 0 {
		goto r
	}
	goto j
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return c
o:
	m.StepsLeft = a - 1
	T = Fn5308(m, l0, 5, 8912056)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if 0 <= T {
		goto b
	}
	c = f
	goto a
m:
	m.StepsLeft = a - 1
	R = Fn5308(m, l0, 5, 8912170)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R < 0 {
		c = f
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	P = Fn5308(m, l0, 5, 8912176)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if 0 <= P {
		goto b
	}
	c = f
	goto a
k:
	m.StepsLeft = a - 1
	N = Fn5308(m, l0, 4, 8912152)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if 0 <= N {
		goto b
	}
	c = f
	goto a
n:
	m.StepsLeft = a - 1
	K = Fn5308(m, l0, 6, 8911959)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if 0 <= K {
		goto b
	}
	c = f
	goto a
q:
	m.StepsLeft = a - 1
	I = Fn5308(m, l0, 4, 8912004)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if 0 <= I {
		goto b
	}
	c = f
	goto a
p:
	m.StepsLeft = a - 1
	G = Fn5308(m, l0, 4, 8911999)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if 0 <= G {
		goto b
	}
	c = f
	goto a
}
func Fn12649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, p, q, d, r, s, t, u, v, w int32
	var x, y, e, z, A, B, f, C, D, c, E, F, G, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if h == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 4
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 62 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12640(m, r, l1, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x&16 == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if z&1 != 0 {
		goto h
	}
	f = e
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto j
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	m.StepsLeft = b
	return l1 + 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	goto d
b:
	m.StepsLeft = b
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8145
	g = l1
	goto b
e:
	if d != 45 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8143
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn12756(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = B
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F != 0 {
		g = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn12824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, q, j, r, G, d, s, t, u, H, I, f, J, K, L, v int32
	var w, k, N, O, P, x, Q, R, S, T, U, y, z, V, W, X int32
	var g, e, Y, Z, aa, c, ab, ac, A, n, ad, B, o, ae, C, l int32
	var p, h, af, D, ag, ah, E, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, i int32
	var ax int64
	F = m.G0
	q = 16
	j = F - q
	m.G0 = j
	r = j + 12
	G = m.G0
	d = G - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == s {
		f = s
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	I = *(*int32)(unsafe.Add(a, uint32(H+u<<2-4)))
	f = I
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if J != 1 {
		g = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != 2 {
		e = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = L - 178
	if base.B2i32(11 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&2371 == 0) != 0 {
		e = f
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn12763(m, l0, 181, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn12763(m, l0, 178, d+8)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto m
	}
	if k != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Q == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	g = S
a:
	if g != 0 {
		e = g
		goto e
	}
	c = 0
b:
	m.G0 = d + 16
	if c == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 3 {
		goto o
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ae == 2 {
		goto r
	}
	C = 0
s:
	l = C
t:
	if l != 0 {
		goto u
	}
h:
	p = 2
	m.StepsLeft = b - 1
	h = Fn12820(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if h == 0 {
		i = p
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = ax
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto v
	}
w:
	if A == 1 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn12613(m, c, h)
	a = m.M
	b = m.StepsLeft
y:
	i = 0
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return i
e:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y != 181 {
		c = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z != 2 {
		c = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+92))
	c = aa
	goto b
g:
	g = 0
	goto a
f:
	T = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if T != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = U - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(V) <= uint32(y) {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = *(*int32)(unsafe.Add(a, uint32(W+y<<2)))
	g = X
	goto a
m:
	if k != 0 {
		goto A
	}
B:
	P = *(*int32)(unsafe.Add(a, uint32(w)+92))
	c = P
	goto b
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(N) <= uint32(O) {
		goto f
	}
	goto B
z:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	g = k
	goto a
n:
	i = 1
	goto d
i:
	i = 2
	goto d
j:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+88))
	m.StepsLeft = b - 1
	Fn2621(m, l1, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	i = 0
	goto d
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 2 {
		goto j
	}
	goto p
u:
	E = l + 52
	ai = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ai == 0 {
		goto C
	}
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	as = Fn2623(m, E, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if as == 0 {
		goto i
	}
	goto j
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ad == 2 {
		goto D
	}
	B = 0
E:
	l = B
	goto t
D:
	B = n
	goto E
r:
	C = o
	goto s
c:
	m.StepsLeft = b
	return 0
v:
	ag = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ah
	goto w
x:
	m.StepsLeft = b - 1
	Fn12615(m, c, h)
	a = m.M
	b = m.StepsLeft
	goto y
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	am = Fn2618(m, E, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am == 0 {
		goto i
	}
	goto k
	goto k
}
func Fn12912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, f, s, t, u, v, g, w, x, k, l, h, y, n int32
	var z, i, A, B, j, o, C, D, p, c, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d int32
	_ = T
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12913(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if n == 10 {
		goto g
	}
	j = h
	o = n
h:
	if o != 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if C != 2 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = 2
	c = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != p {
		goto j
	}
k:
	if base.B2i32(uint32(p) <= uint32(c)) == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12903(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	K = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn12966(m, l0, 11270024, 8287, l, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 8285
	d = 1
c:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = Z
	d = 1
	goto c
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	d = 1
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	f = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if t != 28 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(g)+28))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+51)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	d = k
	goto c
m:
	m.StepsLeft = b - 1
	u = Fn12906(m, l0, f, 8479018)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	goto n
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 8326
	d = 1
	goto c
g:
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+56))
	j = i
	o = B
	goto h
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+c))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[96]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[96]))))
	if F == H {
		c = c + 1
		goto i
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	m.StepsLeft = b - 1
	T = Fn2412(m, Q, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, e, j, s, H, I, J, f, t, u, v, w int32
	var K, h, L, N, x, O, k, y, l, n, z, P, A, i, o, Q int32
	var p, d, R, S, q, g, B, T, C, r, U, V, W int32
	D = m.G0
	c = D - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	m.StepsLeft = b - 1
	F = Fn728(m, E, 8524192, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e - 16
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if t == 0 {
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	v = 2
	w = base.B2i32(u == v)
	if u != v {
		h = w
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K != 0 {
		h = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	h = 1
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	x = Fn5517(m, f, L, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn13496(m, x, l1, j)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	h = 0
	goto c
k:
	if h != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	y = 8959686
	if k == y {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != P {
		goto o
	}
	A = 1
	if z != 0 {
		l = l + A
		n = n + A
		goto n
	}
	i = 1
d:
	if i == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f == 0 {
		goto e
	}
	if o != 0 {
		goto p
	}
f:
	p = f + 48
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != 0 {
		p = d
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		p = d
		goto g
	}
	C = d
q:
	r = C
r:
	if r == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	m.StepsLeft = b - 1
	Fn13555(m, f, r, l1, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
l:
	i = 1
	goto d
m:
	i = 0
	goto d
o:
	i = 0
	goto d
e:
	r = 0
	goto r
s:
	q = f + 48
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B == 0 {
		q = g
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn5077(m, o, B)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		q = g
		goto h
	}
	C = g
	goto q
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		goto s
	}
	goto f
	goto f
}
func Fn13085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, d, A, n, B, q, c, C, D, E, F, g, r, G, H int32
	var s, I, t, J, K, o, u, L, h, i, v, e, j, k, w, N int32
	var O, P, l, Q, x, R, p, S, T, U, y, V, W, X int32
	_ = W
	z = m.G0
	f = z - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if A&8 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q - 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r)+24)))
	if H&255 == 2 {
		goto k
	}
	s = 46116336
l:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	t = I
m:
	m.StepsLeft = b - 1
	J = Fn13129(m, g, d, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	o = 0
	if c == o {
		h = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		h = o
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	h = L
c:
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto b
	}
	v = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if e != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = Q + 1
	if x == 0 {
		p = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = R
d:
	m.StepsLeft = b - 1
	S = Fn13118(m, p, i, g, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		goto r
	}
	y = i + 12
s:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	W = Fn13123(m, U, S, i, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	n = 0
	m.StepsLeft = b - 1
	Fn691(m, 10, d, n, n, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	g = l0 + 48
	goto i
j:
	G = *(*int32)(unsafe.Add(a, _consts[98]))
	t = G
	goto m
k:
	s = 46116384
	goto l
o:
	j = g
	k = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == k {
		goto e
	}
	w = 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+w))))
	if N == w {
		goto u
	}
v:
	j = j + 16
	k = k + 1
	goto t
w:
	if uint32(k) < uint32(d) {
		v = e
		goto n
	}
	goto p
e:
	goto w
u:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	P = Fn13489(m, O-16)
	a = m.M
	b = m.StepsLeft
	if P == e {
		goto e
	}
	goto v
q:
	p = 0
	goto d
r:
	y = e + 24
	goto s
}
func Fn13103(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, y, d, i, z, j, A, e, B, C, k, l, D, n, o, p int32
	var q, E, r, s, t, u, F, G, H, v, I, c, w, f, g, J int32
	var K, L, N, O, P, Q, x, R int32
	h = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	i = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != i {
		goto e
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn708(m, e, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		r = l
		goto b
	}
	n = e
	o = 9
	p = k
	q = 4
g:
	m.StepsLeft = a - 1
	Fn691(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = s - 16
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	I = m.G0
	c = I - 208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	w = c + 40
	f = c + 16
	m.StepsLeft = a - 1
	g = Fn13029(m, w, f, r, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn13031(m, c+40, c+16, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.G0 = c + 208
	goto c
e:
	j = 1
	m.StepsLeft = a - 1
	Fn690(m, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	r = C
	goto b
h:
	F = *(*int32)(unsafe.Add(b, uint32(s)+16))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = G
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = a - 1
	K = Fn12869(m, f, v, g, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn13030(m, K)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13031(m, w, f, g)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if Q != 0 {
		goto j
	}
	x = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
	goto d
j:
	x = 3
	goto k
}
func Fn13275(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, z, c, l, A, n, B, e, C, D, o, p, E, q, r, s int32
	var t, F, f, u, g, v, G, H, I, h, d, w, J, K, L, N int32
	var O, P, i, Q, R, S, x, T, U, V, y, W, X, j, Y, Z int32
	k = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != l {
		goto d
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn708(m, e, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto c
	}
	q = 9
	r = e
	s = o
	t = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = u - 16
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	if v == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(v)))
	d = f + 16
	w = 0
	m.StepsLeft = a - 1
	J = Fn24003(m, d, w, w)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if L == 13 {
		goto i
	}
	y = 0
	m.StepsLeft = a - 1
	W = Fn5462(m, h, y, d, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = W
j:
	if j == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn13496(m, j, l1, g)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
d:
	n = 1
	m.StepsLeft = a - 1
	Fn690(m, n, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		q = l
		r = k
		s = k
		t = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	f = D
	goto c
g:
	G = *(*int32)(unsafe.Add(b, uint32(u)+16))
	H = *(*int32)(unsafe.Add(b, uint32(G)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = H
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn12458(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(b, uint32(g)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N)+12))
	P = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	i = Fn4780(m, d, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn12425(m, O+8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	x = d
m:
	m.StepsLeft = a - 1
	T = Fn5464(m, h, R, x, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, i)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = T
	goto j
l:
	x = i
	goto m
k:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13306(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, p, q, r, s, t, d, f, u, v, w, g, h, i int32
	var j, k, x, y, z, A, l, B, C, D, E, F, n, G, H int32
	_ = z
	e = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	m.StepsLeft = c - 1
	q = Fn728(m, p, 8611917, b+16)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = d - 12
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		goto e
	}
f:
	k = 11277096
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if y&4 != 0 {
		goto h
	}
	l = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = *(*int32)(unsafe.Add(a, uint32(g)+60))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = c - 1
	n = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, g, x&1, C)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if H&4 != 0 {
		goto j
	}
k:
	if n == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn703(m, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	m.StepsLeft = c - 1
	Fn4521(m, 0, 8829032, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		k = j
		goto g
	}
	goto f
h:
	z = 46103508
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
	l = A
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[99])) = l
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn13604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, j, f, p, q, r, d, g, h, k, s, c, l, e, t int32
	var u, v, w, x, y, z, A, B, n, C int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 7 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn13599(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C & -33
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j&32 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j | 32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d = q
	g = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if h == 0 {
		goto c
	}
	if h == 10 {
		goto h
	}
	c = d
	l = h
i:
	if l == 7 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn13599(m, c, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = d + (p<<1&8 ^ 24)
	g = g - 1
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	c = k + 8
	l = s
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(t) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x - 1
d:
	m.StepsLeft = b - 1
	Fn13604(m, c, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	if z == 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn13902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, j, d, u, v, w, x, y, k, z, l, A, g, n int32
	var h, o, B, C, D, E, i, F, G, H, I, p, q, r, s, e int32
	var J, K, L int64
	t = m.G0
	c = t - 1536
	m.G0 = c
	if l3&16 != 0 {
		goto e
	}
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	k = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c+8, l0, d, d, u, v, d, d, 8890)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto b
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(l)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(A)
	J = *(*int64)(unsafe.Add(a, uint32(l0)+404))
	*(*int64)(unsafe.Add(a, uint32(c)+1372)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+412))
	*(*int64)(unsafe.Add(a, uint32(c)+1380)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	*(*int64)(unsafe.Add(a, uint32(c)+1504)) = base.I64_rotl(L, int64(32))
	if l2 == l {
		goto c
	}
	g = l1
	n = l2
	h = l4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + 1528
	m.StepsLeft = b - 1
	B = Fn13892(m, c+8, g, o, c+1527)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto g
	}
	q = 0
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	r = 1
	s = n - r
	if s != 0 {
		g = g + r
		n = s
		h = h + 4
		goto f
	}
c:
	e = 0
b:
	m.G0 = c + 1536
	m.StepsLeft = b
	return e
e:
	if l2 == 0 {
		goto c
	}
	f = 0
	j = l2 << 2
	if j == f {
		e = f
		goto b
	}
	base.MemoryFill(m, l4, int32(0), j)
	e = f
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	i = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if i != 0 {
		goto i
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	q = (p + p>>31 + 32768) & -65536 >> 16
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, F, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, i, c, o, p, d, q, e, f, z, j, A, r, B, s int32
	var C, k, t, u, l, n, v, D, w, x, y int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if h == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(i) < uint32(c) {
		goto c
	}
	if c == 0 {
		goto a
	}
	o = c & 3
	p = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if 4 <= uint32(c) {
		goto d
	}
	t = g
e:
	u = t << 2
	l = p + u
	n = l2 + u
	v = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	w = 4
	x = v - 1
	if x != 0 {
		l = l + w
		n = n + w
		v = x
		goto f
	}
a:
	if uint32(i) <= uint32(c) {
		goto g
	}
	y = (i - c) << 2
	if y != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 6
d:
	d = 0
	q = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = d + l2
	f = d + p
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	j = 4
	A = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = A
	r = 8
	B = *(*int32)(unsafe.Add(a, uint32(f+r)))
	*(*int32)(unsafe.Add(a, uint32(e+r))) = B
	s = 12
	C = *(*int32)(unsafe.Add(a, uint32(f+s)))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = C
	k = q + j
	if c&-4 != k {
		d = d + 16
		q = k
		goto j
	}
	if o == 0 {
		goto a
	}
	t = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 0
h:
	base.MemoryFill(m, l2+c<<2, int32(0), y)
	goto i
}
func Fn14002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, p, g, q, r, s, h, t, i, f, e, j, k, l, n int32
	var o, u, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if d != 255 {
		if d != 30 {
			f = c + 1
			e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			switch d - 28 {
			case 0:
				if base.B2i32(uint32(e) < uint32(f))|base.B2i32(uint32(c+3) <= uint32(e)) == 0 {
					m.StepsLeft = a
					return 0
				}
				j = int32(*(*uint16)(unsafe.Add(b, uint32(c)+1)))
				k = 8
				m.StepsLeft = a
				return base.I32_extend16_s(j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32)))
			case 1:
				if base.B2i32(uint32(e) < uint32(f))|base.B2i32(uint32(c+5) <= uint32(e)) == 0 {
					m.StepsLeft = a
					return 0
				}
				l = *(*int32)(unsafe.Add(b, uint32(c)+1))
				n = 16711935
				m.StepsLeft = a
				return base.I32_rotr(l&n, int32(8)) | base.I32_rotr(l, int32(24))&n
			default:
				if uint32(d) <= 246 {
					m.StepsLeft = a
					return d - 139
				}
				o = base.B2i32(uint32(e) < uint32(f)) | base.B2i32(uint32(c+2) <= uint32(e))
				if uint32(d) <= 250 {
					if o == 0 {
						m.StepsLeft = a
						return 0
					}
					u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
					m.StepsLeft = a
					return u | d<<8 - 63124
				}
				if o == 0 {
					m.StepsLeft = a
					return 0
				}
				v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
				m.StepsLeft = a
				return 64148 - (v | d<<8)
			}
		} else {
			p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			g = 0
			m.StepsLeft = a - 1
			q = Fn14004(m, c, p, g, g)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a
			return q >> 16
		}
	} else {
		r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
		s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
		h = 8
		t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
		i = 16
		m.StepsLeft = a
		return ((r|(s<<(uint(h)%32)|t<<(uint(i)%32)))<<(uint(h)%32) + 32768) >> (uint(i) % 32)
	}
}
func Fn14143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, T, g, q, r, h, v, E, F, s, w, i, d, e, G, U int32
	var V, t, W, x, X, H, I, f, c, J, y, K, Y, n, Z, z int32
	var o, L, A, j, aa, N, O, p, P, ab, Q, R, k, l, ac, u int32
	var S, B, C int32
	D = 0
	T = m.G0
	g = T - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	if uint32(l1) <= uint32(q) {
		B = q
		C = D
		goto d
	}
	r = q
	h = D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch E - 37 {
	case 0:
		goto i
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		k = v
		l = h
		goto b
	case 3:
		goto j
	case 23:
		goto k
	default:
	}
	switch E - 123 {
	case 0:
		goto l
	default:
		k = v
		l = h
	case 2:
		goto m
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = ac + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	if base.B2i32(k == 0)&base.B2i32(uint32(u) < uint32(l1)) != 0 {
		r = u
		h = l
		goto h
	}
	if l != 0 {
		goto n
	}
	S = k
o:
	B = u
	C = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = g + 16
	m.StepsLeft = b
	return C
e:
	k = 0
	l = R
	goto b
i:
	p = r + 1
	P = 37
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch P&255 - 10 {
	case 0, 3:
		goto q
	default:
	}
	if l1 != p {
		goto r
	}
	Q = l1
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	R = h
	goto e
k:
	K = g + 12
	Y = m.G0
	n = Y - 16
	m.G0 = n
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	z = Z + 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	if uint32(l1) <= uint32(z) {
		j = z
		goto c
	}
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn14141(m, n+12, l1)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l1) <= uint32(o) {
		j = o
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((L-48)&255) <= 9 {
		goto f
	}
	switch L - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto f
	default:
		j = o
	}
c:
	if uint32(j) < uint32(l1) {
		goto u
	}
v:
	N = j + 1
	O = 0
w:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	m.G0 = n + 16
	k = O
	l = h
	goto b
j:
	s = g + 12
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(w) < uint32(l1) {
		goto x
	}
	J = w
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	y = 3
g:
	k = y
	l = h
	goto b
m:
	F = h - 1
	if F != 0 {
		k = v
		l = F
		goto b
	}
	B = r + 1
	C = 0
	goto d
l:
	R = h + 1
	goto e
x:
	i = w
	d = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch G - 40 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	if G != 92 {
		f = d
		c = e
		goto a
	}
	if l1 == e {
		goto C
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch U - 40 {
	case 0, 1, 52, 58, 62, 70, 74, 76:
		goto D
	default:
	}
	if uint32(l1) <= uint32(e) {
		f = d
		c = e
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V&248 != 48 {
		f = d
		c = e
		goto a
	}
	t = i + 2
	if uint32(l1) <= uint32(t) {
		goto E
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W&248 != 48 {
		f = d
		c = t
		goto a
	}
	x = i + 3
	if uint32(l1) <= uint32(x) {
		goto F
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if X&248 == 48 {
		goto G
	}
	H = x
H:
	f = d
	c = H
a:
	if uint32(c) < uint32(l1) {
		i = c
		d = f
		goto z
	}
	J = c
	goto y
D:
	f = d
	c = i + 2
	goto a
B:
	I = d - 1
	if I != 0 {
		f = I
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	y = 0
	goto g
A:
	f = d + 1
	c = e
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	y = 3
	goto g
E:
	f = d
	c = t
	goto a
F:
	f = d
	c = x
	goto a
G:
	H = i + 4
	goto H
I:
	j = A
	goto c
f:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	if uint32(A) < uint32(l1) {
		goto t
	}
	goto I
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa != 62 {
		N = j
		O = 3
		goto w
	}
	goto v
q:
	Q = p - 1
	goto s
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	p = p + 1
	P = ab
	goto p
n:
	S = 3
	goto o
}
func Fn14158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, i, j, k, l, n, o, p, e, f, g, h, q, r, s int32
	var b, t int64
	c = l2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1 + 24
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if c != 0 {
		e = 69
		f = 68
		g = d
		h = 70
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
		e = 66
		f = 65
		g = p
		h = 67
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	t = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(g)
	return
}
func Fn14226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, v, c, l, f, g, h, n, w, d, e, i, x, o, p, q int32
	var y, r, j, z, A int32
	var B, s, C, t, D, u int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto c
	}
d:
	B = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	s = B * base.I64_extend_i32_s(l1)
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(s+s>>63+32768) >> 16))
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = k - 1
	if uint32(l) < uint32(c) {
		goto f
	}
	f = l
g:
	g = c
	h = c*20 + l0 + 56
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == g {
		d = f
		goto i
	}
	n = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w <= l1 {
		g = n
		h = h + 20
		goto h
	}
	d = n - 1
i:
	if d != 0 {
		goto j
	}
a:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q <= l1 {
		r = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	t = C * base.I64_extend_i32_s(l1-q)
	m.StepsLeft = b
	return y + base.I32_wrap_i64(int64(uint64(t+t>>63+32768)>>16))
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if v != 0 {
		goto e
	}
	goto d
f:
	f = c
	goto g
b:
	j = l0 + r*20
	z = *(*int32)(unsafe.Add(a, uint32(j)+40))
	D = int64(*(*int32)(unsafe.Add(a, uint32(j)+44)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+36))
	u = D * base.I64_extend_i32_s(l1-A)
	m.StepsLeft = b
	return z + base.I32_wrap_i64(int64(uint64(u+u>>63+32768)>>16))
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	r = e
	goto b
j:
	e = d
	i = d*20 + l0 + 36
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x <= l1 {
		goto k
	}
	o = e - 1
	if o != 0 {
		e = o
		i = i - 20
		goto l
	}
	goto a
	goto a
}
func Fn14890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ay, Q, az, R, i, e, aA, aB, j, aC, S, T, C, D, U int32
	var V, aD, aE, W, k, X, l, Y, Z, E, aa, aF, d, F, aG, G int32
	var n, aH, ab, ac, H, I, ad, ae, aI, aJ, af, o, ag, p, ah, aK int32
	var aL, J, aM, ai, aj, ak, q, r, s, t, u, aN, K, aO, al, c int32
	var f, am, aP, v, aQ, aR, w, x, aS, y, aT, aU, an, aV, ao, aW int32
	var g, ap, aq, aX, aY, aZ, a0, ar, as, at, z, L, N, O, P, a1 int32
	var au, a2, h, av, A, a3, aw, a4, ax, a5, a6 int32
	B = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != 2 {
		goto g
	}
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 8 {
		goto h
	}
	E = e
i:
	aa = 1
	if E == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = aa
	r = i
	s = 0
	t = aF + 16
	u = 3
a:
	m.StepsLeft = b - 1
	Fn691(m, u, q, t, s, r)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto k
	}
	m.StepsLeft = b
	return
b:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	al = 40
	c = *(*int32)(unsafe.Add(a, uint32(aO-al)))
	f = *(*int32)(unsafe.Add(a, uint32(K-al)))
	am = 0
	aP = m.G0
	v = aP - 1024
	m.G0 = v
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if aQ != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if aR != 0 {
		goto c
	}
	w = am
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 1024 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w+v))) = -1
	w = w + 4
	goto l
g:
	Q = 2
	m.StepsLeft = b - 1
	Fn690(m, Q, Q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		R = 0
		q = R
		r = R
		s = B
		t = B
		u = 1
		goto a
	}
k:
	m.StepsLeft = b
	return
d:
	F = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG == 8 {
		goto n
	}
	J = d
o:
	if J == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ai = 0
	aj = aM + 16
	ak = 3
q:
	q = 2
	r = F
	s = ai
	t = aj
	u = ak
	goto a
h:
	if e == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if j == e {
		d = e
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aC&1 != 0 {
		goto s
	}
	W = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(k == e)
	if k == e {
		l = X
		goto e
	}
	if k != 0 {
		W = k
		goto t
	}
	l = X
e:
	Y = l
u:
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	if Y != 0 {
		d = Z
		goto d
	}
	E = Z
	goto i
r:
	d = 0
	goto d
s:
	S = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if S == 0 {
		goto v
	}
	T = S + 1
	C = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = T - 1
	U = 0
	V = base.B2i32(D != U)
	if D == U {
		l = V
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+288))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+C)))
	if aE != e {
		T = D
		C = C + 4
		goto w
	}
	l = V
	goto e
v:
	Y = 0
	goto u
j:
	q = aa
	r = i
	s = 18
	t = B
	u = 9
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if d == 0 {
		K = G
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if n == d {
		K = G
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aH&1 != 0 {
		goto x
	}
	af = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.B2i32(o == d)
	if o == d {
		p = ag
		goto f
	}
	if o != 0 {
		af = o
		goto y
	}
	p = ag
f:
	ah = p
z:
	if ah != 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, _consts[101]))
	J = aL
	goto o
x:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if ab == 0 {
		goto B
	}
	ac = ab + 1
	H = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ac - 1
	ad = 0
	ae = base.B2i32(I != ad)
	if I == ad {
		p = ae
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+288))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+H)))
	if aJ != d {
		ac = I
		H = H + 4
		goto C
	}
	p = ae
	goto f
B:
	ah = 0
	goto z
A:
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	K = aK
	goto b
p:
	ai = 18
	aj = 0
	ak = 9
	goto q
D:
	m.StepsLeft = b
	return
c:
	m.G0 = v + 1024
	goto D
m:
	x = am
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < aS {
		goto F
	}
	at = 0
	z = at
	L = at
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N <= L {
		goto H
	}
	h = c + z
	av = 16
	A = f + z
	a3 = *(*int32)(unsafe.Add(a, uint32(A+av)))
	*(*int32)(unsafe.Add(a, uint32(h+av))) = a3
	aw = 2064
	a4 = *(*int32)(unsafe.Add(a, uint32(A+aw)))
	*(*int32)(unsafe.Add(a, uint32(h+aw))) = a4
	ax = 1040
	a5 = *(*int32)(unsafe.Add(a, uint32(A+ax)))
	*(*int32)(unsafe.Add(a, uint32(h+ax))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))) = a6
	z = z + 4
	L = L + 1
	goto G
F:
	y = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(y < aT) {
		x = x + 1
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 2
	aV = *(*int32)(unsafe.Add(a, uint32(aU+x<<(uint(an)%32))))
	ao = aV + y
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	g = aW << (uint(an) % 32)
	ap = v + g
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto J
	}
	as = aq
K:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(as)
	y = y + 1
	goto I
J:
	aX = *(*int32)(unsafe.Add(a, uint32(g+(c+16))))
	aY = *(*int32)(unsafe.Add(a, uint32(g+(c+1040))))
	aZ = *(*int32)(unsafe.Add(a, uint32(g+(c+2064))))
	a0 = *(*int32)(unsafe.Add(a, uint32(g+(c+6200))))
	m.StepsLeft = b - 1
	ar = Fn14479(m, f, aX, aY, aZ, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	as = ar
	goto K
H:
	O = N
	P = c + N<<2 + 3088
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(O < a1) {
		a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
		goto c
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	O = O + au
	P = P + 4
	goto L
}
func Fn14932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, c, v, I, w, J, x, e, d, K, k, f, L, y, z int32
	var l, n, A, B, N, O, C, g, D, h, E, P, o, i, Q, R int32
	var S, T, F, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, p, G int32
	var af, q, r, s, t, u, ag int32
	j = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	v = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != v {
		goto e
	}
	e = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[101]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto f
	}
	p = d
g:
	G = 1
	if p == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = G
	r = 3
	s = e
	t = af + 16
	u = 0
c:
	m.StepsLeft = b - 1
	Fn691(m, r, q, t, u, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	w = 1
	m.StepsLeft = b - 1
	Fn690(m, w, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		x = 0
		q = x
		r = v
		s = j
		t = j
		u = x
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		o = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == d {
		o = k
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 != 0 {
		goto j
	}
	C = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(g == d)
	if g == d {
		h = D
		goto b
	}
	if g != 0 {
		C = g
		goto k
	}
	h = D
b:
	E = h
l:
	if E == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	o = P
d:
	i = *(*int32)(unsafe.Add(a, uint32(o-40)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	F = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	m.StepsLeft = b - 1
	Fn4565(m, F)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn748(m, l1, 0, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn748(m, l1, 1, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn748(m, l1, 2, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn748(m, l1, 3, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
m:
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	p = ae
	goto g
j:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto n
	}
	z = y + 1
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	B = base.B2i32(n != A)
	if n == A {
		h = B
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+l)))
	if O != d {
		z = n
		l = l + 4
		goto o
	}
	h = B
	goto b
n:
	E = 0
	goto l
h:
	q = G
	r = 9
	s = e
	t = j
	u = 18
	goto c
}
func Fn15090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	b := m.M
	var n, c, F, G, aX, o, H, I, e, p, J, K, L, N, O, P int32
	var Q, f, R, S, q, r, T, U, V, s, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, t, d, ai, aY, u, aj, ak, g, v, al int32
	var am, an, ao, ap, aq, ar, h, as, at, w, x, au, av, aw, ax, ay int32
	var az, aA, aZ, aB, y, z, A, i, j, a0, B, aC, aD, k, C, aE int32
	var aF, aG, aH, aI, aJ, aK, l, aL, aM, D, E, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, a1 int32
	if l4 < l2 {
		if l2+(l4^-1) <= 0 {
			t = l0
			d = l1
			ai = 0
		} else {
			n = l0
			c = l1
			F = 0
			G = l2 - l4
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aX = *(*int32)(unsafe.Add(b, uint32(c)))
				o = aX * l5
				H = int32(uint32(o) >> 16)
				I = o & 65535
				e = c
				p = l3
				J = l4
				K = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					L = *(*int32)(unsafe.Add(b, uint32(e)))
					N = *(*int32)(unsafe.Add(b, uint32(p)))
					O = 65535
					P = N & O
					Q = P * I
					f = 16
					R = int32(uint32(N) >> (uint(f) % 32))
					S = R * I
					q = S + P*H + int32(uint32(Q)>>(uint(f)%32))
					r = L + Q&O + q<<(uint(f)%32)
					T = K + r
					*(*int32)(unsafe.Add(b, uint32(e))) = T
					U = H * R
					if uint32(q) < uint32(S) {
						V = U + 65536
					} else {
						V = U
					}
					s = int32(uint32(q)>>(uint(f)%32)) + V + base.B2i32(uint32(r) < uint32(L)) + base.B2i32(uint32(T) < uint32(r))
					W = 4
					X = J - 1
					if X != 0 {
						e = e + W
						p = p + W
						J = X
						K = s
						continue
					}
					break
					break
				}
				*(*int32)(unsafe.Add(b, uint32(n))) = o
				Y = c + l4<<2
				Z = *(*int32)(unsafe.Add(b, uint32(Y)))
				aa = F + s
				ab = Z + aa
				*(*int32)(unsafe.Add(b, uint32(Y))) = ab
				ac = base.B2i32(uint32(aa) < uint32(s)) + base.B2i32(uint32(ab) < uint32(Z))
				ad = 4
				ae = c + ad
				af = n + ad
				ag = 1
				ah = G - ag
				if uint32(ag) < uint32(ah) {
					n = af
					c = ae
					F = ac
					G = ah
					continue
				}
				break
				break
			}
			t = af
			d = ae
			ai = ac
		}
		aY = *(*int32)(unsafe.Add(b, uint32(d)))
		u = aY * l5
		aj = int32(uint32(u) >> 16)
		ak = u & 65535
		g = d
		v = l3
		al = l4
		am = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			an = *(*int32)(unsafe.Add(b, uint32(g)))
			ao = *(*int32)(unsafe.Add(b, uint32(v)))
			ap = 65535
			aq = ao & ap
			ar = aq * ak
			h = 16
			as = int32(uint32(ao) >> (uint(h) % 32))
			at = as * ak
			w = at + aq*aj + int32(uint32(ar)>>(uint(h)%32))
			x = an + ar&ap + w<<(uint(h)%32)
			au = am + x
			*(*int32)(unsafe.Add(b, uint32(g))) = au
			av = aj * as
			if uint32(w) < uint32(at) {
				aw = av + 65536
			} else {
				aw = av
			}
			ax = int32(uint32(w)>>(uint(h)%32)) + aw + base.B2i32(uint32(x) < uint32(an)) + base.B2i32(uint32(au) < uint32(x))
			ay = 4
			az = al - 1
			if az != 0 {
				g = g + ay
				v = v + ay
				al = az
				am = ax
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(t))) = u
		aA = d + l4<<2
		aZ = *(*int32)(unsafe.Add(b, uint32(aA)))
		*(*int32)(unsafe.Add(b, uint32(aA))) = aZ + (ai + ax)
		aB = 4
		y = t + aB
		z = d + aB
	} else {
		y = l0
		z = l1
	}
	if 2 <= l4 {
		A = y
		i = z
		j = l4
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			a0 = *(*int32)(unsafe.Add(b, uint32(i)))
			B = a0 * l5
			aC = int32(uint32(B) >> 16)
			aD = B & 65535
			k = i
			C = l3
			aE = j
			aF = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				aG = *(*int32)(unsafe.Add(b, uint32(k)))
				aH = *(*int32)(unsafe.Add(b, uint32(C)))
				aI = 65535
				aJ = aH & aI
				aK = aJ * aD
				l = 16
				aL = int32(uint32(aH) >> (uint(l) % 32))
				aM = aL * aD
				D = aM + aJ*aC + int32(uint32(aK)>>(uint(l)%32))
				E = aG + aK&aI + D<<(uint(l)%32)
				aN = aF + E
				*(*int32)(unsafe.Add(b, uint32(k))) = aN
				aO = aC * aL
				if uint32(D) < uint32(aM) {
					aP = aO + 65536
				} else {
					aP = aO
				}
				aQ = 4
				aR = aE - 1
				if aR != 0 {
					k = k + aQ
					C = C + aQ
					aE = aR
					aF = int32(uint32(D)>>(uint(l)%32)) + aP + base.B2i32(uint32(E) < uint32(aG)) + base.B2i32(uint32(aN) < uint32(E))
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(A))) = B
			aS = 4
			aT = i + aS
			aU = A + aS
			if 2 < uint32(j) {
				A = aU
				i = aT
				j = j - 1
				continue
			}
			break
			break
		}
		aV = aU
		aW = aT
	} else {
		aV = y
		aW = z
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(aW)))
	*(*int32)(unsafe.Add(b, uint32(aV))) = a1 * l5
	m.StepsLeft = a
	return
}
func Fn15116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var s, as, d, G, at, b, H, t, e, I, J, K, L, N, O, P int32
	var Q, u, R, S, v, T, U, w, V, W, X, Y, Z, aa, x, ab int32
	var ac, f, g, y, z, A, B, ad, C, ae, af, ag, h, i, j, k int32
	var l, ah, n, ai, aj, ak, al, o, am, an, p, q, r, D, ao, au int32
	var E, ap, av, aw, aq, ax, ay, ar, az, F int32
	s = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(c, uint32(l0)))
	at = *(*int32)(unsafe.Add(c, uint32(int32(uint32(G)>>3)&28)+uint32(_consts[108])))
	if int32(uint32(at)>>(uint(G)%32))&1 == s {
		F = s
		goto b
	}
	b = 0
	H = 3
	t = l1 - H
	if l1 < H {
		goto e
	}
	e = l0
	I = b
	J = b
	K = b
	L = b
	N = l1
	O = b
	P = b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(c, uint32(e+8)))
	u = Q + O
	R = P + base.B2i32(uint32(u) < uint32(Q))
	S = *(*int32)(unsafe.Add(c, uint32(e+4)))
	v = S + I
	T = J + base.B2i32(uint32(v) < uint32(S))
	U = *(*int32)(unsafe.Add(c, uint32(e)))
	w = U + K
	V = L + base.B2i32(uint32(w) < uint32(U))
	W = N - 3
	if 2 < uint32(W) {
		e = e + 12
		I = v
		J = T
		K = w
		L = V
		N = W
		O = u
		P = R
		goto f
	}
	X = 3
	Y = base.I32_div_u_s(t, X)
	Z = Y * X
	aa = 12
	x = l0 + Y*aa + aa
	ab = t - Z
	ac = l1 - Z - 6
	f = v
	g = T
	y = w
	z = V
	A = u
	B = R
g:
	if ab == 0 {
		h = f
		i = g
		j = y
		k = z
		goto c
	}
	ad = *(*int32)(unsafe.Add(c, uint32(x)))
	C = ad + y
	ae = z + base.B2i32(uint32(C) < uint32(ad))
	if ac == -2 {
		h = f
		i = g
		j = C
		k = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(c, uint32(x)+4))
	ag = af + f
	h = ag
	i = g + base.B2i32(uint32(ag) < uint32(af))
	j = C
	k = ae
c:
	l = 16
	ah = 16711680
	n = 8
	ai = 24
	aj = 16777215
	ak = 16776960
	al = A<<(uint(l)%32)&ah + int32(uint32(A)>>(uint(n)%32)) + int32(uint32(B)>>(uint(ai)%32)) + B&aj + int32(uint32(h)>>(uint(l)%32)) + int32(uint32(j)>>(uint(ai)%32)) + j&aj + h<<(uint(n)%32)&ak + int32(uint32(i)>>(uint(n)%32)) + i<<(uint(l)%32)&ah + int32(uint32(k)>>(uint(l)%32)) + k<<(uint(n)%32)&ak
	o = al&16777215 + int32(uint32(al)>>24)
	am = o * 16404389 & 33554431
	if uint32(am) < 23860930 {
		goto h
	}
	an = 2336
i:
	p = 25
	q = 1
	r = 0
	D = 33554431
	if base.B2i32(int32(uint32(an)>>(uint(int32(uint32(am*45)>>(uint(p)%32)))%32))&q == r)|base.B2i32(q<<(uint(int32(uint32(o*15790321&D*17)>>(uint(p)%32)))%32)&107287 == r)|(base.B2i32(q<<(uint(int32(uint32(o*15486661&D*13)>>(uint(p)%32)))%32)&2533 == r)|base.B2i32(q<<(uint(int32(uint32(o*14380471&D*7)>>(uint(p)%32)))%32)&105 == r)) != 0 {
		F = s
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 0
	ao = 2
	au = base.I32_div_s(l1+1, ao)
	E = au << (uint(ao) % 32)
	if uint32(E) <= 32512 {
		goto j
	}
	m.StepsLeft = a - 1
	av = Fn14981(m, d+12, E)
	c = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aq = av
k:
	m.StepsLeft = a - 1
	ax = Fn15105(m, aq, 0, l0, l1)
	c = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if ar != 0 {
		goto l
	}
d:
	F = base.B2i32(ax == 0)
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return F
e:
	x = l0
	ab = l1
	ac = t
	f = b
	g = b
	y = b
	z = b
	A = b
	B = b
	goto g
h:
	an = 440673409
	goto i
j:
	ap = d - (E+15)&-16
	m.G0 = ap
	aq = ap
	goto k
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn14982(m, ar)
	c = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15465(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, E, f, F, G, o, p, H, q, g, I, J, r, s, K int32
	var h, L, N, t, u, v, O, d, w, x, P, Q, i, j, R, y int32
	var z, k, l, n, A, B, C, D, S int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto g
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn708(m, f, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		y = f
		z = o
		goto c
	}
	q = p
i:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 6 {
		goto j
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn708(m, g, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		y = g
		z = r
		goto c
	}
	h = s
k:
	L = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if e == 2 {
		i = c
		j = c
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch N - 2 {
	case 0:
		goto l
	case 1:
		d = 1
		goto e
	default:
	}
	t = 3
	u = l0 + 80
	m.StepsLeft = a - 1
	v = Fn712(m, u, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v == 2 {
		k = u
		l = 2
		n = t
		goto b
	}
	d = base.B2i32(v != 0)
e:
	w = 4
	if e != w {
		i = d
		j = c
		goto d
	}
	x = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if P != 7 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(b, uint32(x)))
	i = d
	j = Q
d:
	m.StepsLeft = a - 1
	Fn15462(m, l1, q, h+16, L, i, 1, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn691(m, D, C, 0, B, A)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn690(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		A = c
		B = c
		C = c
		D = 1
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	A = k
	B = l
	C = n
	D = 9
	goto f
c:
	k = y
	l = 4
	n = z
	goto b
h:
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	q = G
	goto i
j:
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	h = J
	goto k
l:
	d = 0
	goto e
m:
	k = x
	l = 6
	n = w
	goto b
}
func Fn15734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, r, i, s, j, d, k, g, l, n, h, B int32
	var t, C, D, E, o, e, f, u, F, p, v, q, w, G int32
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z & 2147483647
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.I32_rem_s(i^67108864, s)
	d = -1
	k = s
	g = j
	l = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = r + g*12
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == h {
		goto e
	}
	if 0 <= h {
		e = d
		f = k
		goto b
	}
	if d < 0 {
		goto f
	}
	o = d
g:
	if h == -2147483647 {
		q = o
		goto c
	}
	e = o
	f = k
b:
	if l == 0 {
		goto h
	}
	p = l
i:
	v = base.I32_rem_s(g+p, f)
	if v != j {
		d = e
		k = f
		g = v
		l = p
		goto d
	}
	if 0 <= e {
		q = e
		goto c
	}
	if h != -2147483647 {
		goto j
	}
	q = j
c:
	w = r + q*12
k:
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	m.G0 = c + 32
	m.StepsLeft = b
	return int32(uint32(G^-1) >> 31)
a:
	m.StepsLeft = b
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		w = n
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = d
	f = E
	goto b
f:
	o = g
	goto g
h:
	u = 1
	F = base.I32_rem_s(i, f-u)
	p = F + u
	goto i
}
func Fn15778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, c, d, h, u, i, j, v, g, k, w, x, y, z int32
	var A, l, B, C, e, D, E, F, G, H, I, n, f, J, K, L int32
	var o, N, O, p, P int32
	var Q, R, q int64
	_, _ = G, K
	r = l5
	s = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = l0 + 24
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 33
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(h)
	i = l0 + 80
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 89
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(j)
	g = l0 + 136
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 145
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(k)
	if l1 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	if x == 2 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn15512(m, 46120864)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	if z == 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn15513(m, 46120864)
	a = m.M
	b = m.StepsLeft
a:
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	l = A
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l2 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	I = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn23701(m, l3, 47, I+1)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto i
	}
	f = l3
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	m.StepsLeft = b - 1
	J = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	if f != l3 {
		goto k
	}
	o = l0
l:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	if l4 != 0 {
		goto m
	}
	p = 9059171
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	P = Fn23713(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	q = R
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = q
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
c:
	l = l1
	goto f
d:
	*(*int32)(unsafe.Add(a, _consts[110])) = 9059171
	m.StepsLeft = b - 1
	Fn15514(m, 24, 9959)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	m.StepsLeft = b - 1
	B = Fn15561(m, g, 47, l6)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if l2 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
p:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	G = Fn15562(m, B, E, F, l6)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto h
	}
b:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto p
i:
	f = n + 1
	goto j
k:
	m.StepsLeft = b - 1
	K = Fn15562(m, d, l3, f-l3, l6)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	o = d
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if l4 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	O = Fn23713(m, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
r:
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	q = Q
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto r
}
func Fn15850(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, O, q, P, Q, R, S, T, U, V, W, r, s, t, u int32
	var X, f, v, g, w, x, y, Y, h, i, z, c, Z, aa, ab, ac int32
	var j, A, ad, B, ae, k, af, C, e, D, ag, ah, l, E, F, G int32
	var H, ai, n, I, o, J, K, L, aj, p, ak, al int32
	_ = U
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	if O != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
d:
	q = 46121048
	P = *(*int32)(unsafe.Add(a, _consts[113]))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[113]))
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if R == 0 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	if T != 0 {
		goto b
	}
	U = 46120644
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = q
	*(*int32)(unsafe.Add(a, _consts[116])) = V
	*(*int32)(unsafe.Add(a, _consts[113])) = q
b:
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	if W == 0 {
		goto c
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	s = 12
	t = d + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+28))
	f = u * s
	v = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = v + 1
	if X <= g {
		h = 0
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	x = 12
	y = f + x
	Y = *(*int32)(unsafe.Add(a, uint32(w+f+x)))
	if Y < 0 {
		f = y
		v = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	h = y + w
j:
	if h == 0 {
		goto c
	}
	i = h
	z = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if Z == 0 {
		goto l
	}
	l = z
m:
	E = *(*int32)(unsafe.Add(a, _consts[111]))
	F = 12
	G = d + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+28))
	n = H * F
	I = H
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = I + 1
	if ai <= o {
		p = 0
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(E)))
	K = 12
	L = n + K
	aj = *(*int32)(unsafe.Add(a, uint32(J+n+K)))
	if aj < 0 {
		n = L
		I = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	p = L + J
o:
	if p != 0 {
		i = p
		z = l
		goto k
	}
	if l != 0 {
		goto h
	}
c:
	ak = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	Fn15718(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	S = 1
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(S)
	goto g
l:
	aa = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	Fn15733(m, aa, i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15791(m, c+20)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 0
	if base.B2i32(j == A)|base.B2i32(j == c+60) == A {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn15495(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		l = 1
		goto m
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn15495(m, j)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn15495(m, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = af - 1
	goto u
v:
	e = C
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != 0 {
		e = D
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ag - 1
	goto w
}
func Fn16015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, u, d, j, k, l, n, e, o, f, v, p, w, x, g int32
	var q, h, r, s, y, t, z int32
	if l2 < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < l2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= c {
		goto c
	}
	g = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < g {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(q+l2<<2))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + 1
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	if base.B2i32(d <= j)|base.B2i32(c < d) == j {
		goto f
	}
	if 1073741824 <= i {
		goto g
	}
	k = 1
	l = i << (uint(k) % 32)
	n = c + k
	if n < l {
		goto h
	}
	e = n
i:
	if e < d {
		goto j
	}
	o = d
k:
	if 0 < d {
		goto l
	}
	f = e
m:
	if 536870912 <= f {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn15494(m, v, f<<2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto o
	}
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = x
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
h:
	e = l
	goto i
j:
	o = e
	goto k
l:
	f = o
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
e:
	h = g<<2 + q - 4
	r = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+s))) = y
	t = r - 1
	if uint32(l2) < uint32(t) {
		h = h - s
		r = t
		goto q
	}
	goto b
	goto b
}
func Fn16061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e := m.M
	var g, h, x, y, l, f, d, n, z, o, p, A, q, j, B, r int32
	var s, t, k, i, u, C, v, a, b, D, E, w int32
	g = int32(*(*int8)(unsafe.Add(e, uint32(l1))))
	h = g & 255
	if 0 <= g {
		goto c
	}
	f = 1
	d = 65533
	if l2 == f {
		a = f
		b = d
		goto a
	}
	if 4294967264 <= uint32(g) {
		goto d
	}
	if uint32(g) < 4294967234 {
		a = f
		b = d
		goto a
	}
	i = f
	u = h & 31
e:
	C = int32(*(*uint8)(unsafe.Add(e, uint32(l1+i))))
	v = (C ^ -128) & 255
	if 63 < uint32(v) {
		a = i
		b = d
		goto a
	}
	a = i + 1
	b = u<<6 | v
a:
	m.StepsLeft = c - 1
	D = Fn16092(m, l0, b)
	e = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto f
	}
	w = 0 - a
g:
	m.StepsLeft = c
	return w
c:
	m.StepsLeft = c - 1
	x = Fn16092(m, l0, h)
	e = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto h
	}
	l = -1
i:
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c
	return 0
h:
	l = 1
	goto i
d:
	if uint32(g) <= 4294967279 {
		goto j
	}
	if 4294967284 < uint32(g) {
		a = f
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+1)))
	A = int32(*(*int8)(unsafe.Add(e, uint32(int32(uint32(p)>>4))+uint32(_consts[118]))))
	q = h - 240
	if int32(uint32(A)>>(uint(q)%32))&1 == 0 {
		a = f
		b = d
		goto a
	}
	j = 2
	if l2 == j {
		a = j
		b = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+2)))
	r = B ^ -128
	if 63 < uint32(r&255) {
		a = j
		b = d
		goto a
	}
	s = p&63 | q<<6
	t = r
	k = 3
k:
	if k == l2 {
		goto l
	}
	i = k
	u = t&255 | s<<6
	goto e
j:
	n = h & 15
	z = int32(*(*uint8)(unsafe.Add(e, uint32(n)+uint32(_consts[117]))))
	o = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+1)))
	if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		a = f
		b = d
		goto a
	}
	s = n
	t = o & 63
	k = 2
	goto k
l:
	a = l2
	b = d
	goto a
f:
	w = a
	goto g
}
func Fn16094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, n, y, z, K, o, p, L, q, d, A, e, r, B, N int32
	var O, P, C, Q, c, D, i, s, E, t, R, S, T, U, u, V int32
	var v, f, W, F, G, j, H, w, X, k, l, I, g, x int32
	_ = X
	h = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < h {
		goto f
	}
	y = n >> 5
g:
	switch y - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if B == 0 {
		x = h
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn15761(m, B, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	m.StepsLeft = b
	return base.B2i32(0 <= N)
c:
	m.StepsLeft = b
	return x
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D == 0 {
		goto k
	}
	t = D
l:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, t, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	m.StepsLeft = b
	return T
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto m
	}
	C = P
n:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	c = Q
	goto e
i:
	z = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < z {
		goto o
	}
	p = o >> 5
p:
	if uint32(p) <= uint32(z) {
		e = 65535
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o&2 != 0 {
		goto q
	}
	q = L
r:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(q+0))))
	if d&63488 != 55296 {
		e = d
		goto a
	}
	if d&1024 == 0 {
		goto s
	}
	e = d
a:
	r = e
t:
	if 65535 < r {
		c = r
		goto e
	}
	goto j
f:
	y = J
	goto g
o:
	p = K
	goto p
q:
	q = l1 + 6
	goto r
s:
	if 1 == p {
		e = d
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q+2))))
	if A&64512 != 56320 {
		e = d
		goto a
	}
	r = d<<10 + A - 56613888
	goto t
d:
	m.StepsLeft = b
	return 0
m:
	C = l1 + 6
	goto n
u:
	if 1114111 < uint32(c) {
		x = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if c < V {
		g = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = v - 1
	if v < 2 {
		g = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+v<<2-8)))
	if W <= c {
		g = f
		goto b
	}
	F = int32(uint32(f) >> 1)
	if F == 0 {
		g = f
		goto b
	}
	G = 0
	j = F
	H = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(u+j<<2)))
	X = base.B2i32(c < w)
	if c < w {
		goto w
	}
	k = j
x:
	if c < w {
		goto y
	}
	l = H
z:
	I = int32(uint32(k+l) >> 1)
	if k != I {
		G = k
		j = I
		H = l
		goto v
	}
	g = l
b:
	x = g & 1
	goto c
k:
	i = l0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if s == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if E == 0 {
		i = s + 4
		goto A
	}
	t = E
	goto l
w:
	k = G
	goto x
y:
	l = j
	goto z
}
func Fn16525(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, u, d, j, k, l, n, f, o, g, v, p, w, x, e int32
	var q, h, r, s, t int32
	var y int64
	if l2 < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < l2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= c {
		goto c
	}
	e = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < e {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 1
	*(*int64)(unsafe.Add(a, uint32(q+l2<<3))) = l1
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	if base.B2i32(d <= j)|base.B2i32(c < d) == j {
		goto f
	}
	if 1073741824 <= i {
		goto g
	}
	k = 1
	l = i << (uint(k) % 32)
	n = c + k
	if n < l {
		goto h
	}
	f = n
i:
	if f < d {
		goto j
	}
	o = d
k:
	if 0 < d {
		goto l
	}
	g = f
m:
	if 268435456 <= g {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn15494(m, v, g<<3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto o
	}
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = x
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
h:
	f = l
	goto i
j:
	o = f
	goto k
l:
	g = o
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
e:
	h = e<<3 + q - 8
	r = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 8
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h+s))) = y
	t = r - 1
	if uint32(l2) < uint32(t) {
		h = h - s
		r = t
		goto q
	}
	goto b
	goto b
}
func Fn16561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, X, ah, a9, j, e, ba, bb, ai, Y, Z, aa, aj, ak, al, ab int32
	var am, ac, an, bc, bd, ao, c, be, bf, ad, v, w, k, ap, aq, bg int32
	var bh, x, bi, y, z, f, A, l, B, bj, ar, as, bk, g, at, au int32
	var n, C, D, o, av, E, bl, aw, ax, bm, ae, ay, az, bn, F, aA int32
	var aB, G, aC, aD, aE, H, aF, aG, aH, aI, aJ, p, bo, aK, bp, I int32
	var bq, br, bs, d, bt, bu, af, J, K, q, aL, aM, bv, bw, L, bx int32
	var N, O, h, P, r, Q, by, aN, aO, bz, i, aP, aQ, s, R, S int32
	var t, aR, T, bA, aS, aT, bB, ag, aU, aV, bC, U, aW, aX, V, aY int32
	var aZ, a0, W, a1, a2, a3, a4, a5, u int32
	var a6, a7 int64
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		goto b
	}
	X = 0
	if l1|base.B2i32(l2 == X) != 0 {
		goto i
	}
	ah = X
j:
	if ah == 0 {
		goto k
	}
	if l2 == 1 {
		goto l
	}
	j = l2
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ba == j {
		goto n
	}
o:
	an = l0 + 8
	if j != 1 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bc != -1 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if e == ao {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn16552(m, an)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16025(m, c, ao, l3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 0
	w = -1
	k = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if k == v {
		p = w
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap&12 != 0 {
		goto q
	}
	x = 3071
r:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bi != 0 {
		goto s
	}
	az = 1
t:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = c + 56 + F
	aB = k + bn<<1 + F
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if uint32(x) < uint32(G) {
		goto v
	}
	aC = 0
w:
	if 4095 < uint32(G) {
		goto x
	}
	aD = aC
y:
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(aD)
	aE = 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aE))))
	if uint32(x) < uint32(H) {
		goto z
	}
	aF = 0
A:
	if 4095 < uint32(H) {
		goto B
	}
	aG = aF
C:
	*(*uint16)(unsafe.Add(a, uint32(aA+aE))) = uint16(aG)
	aH = F + 4
	if aH != 768 {
		F = aH
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = 0
	if az&base.B2i32(aI&2 == aJ) == aJ {
		goto D
	}
E:
	p = aI | x<<16
c:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	m.StepsLeft = b
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	ah = base.B2i32(X <= l2)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = base.B2i32(a9 != 103)
	goto m
n:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ai = j << 2
	Y = 0
	if ai == Y {
		ac = Y
		goto f
	}
	Z = l1
	aa = bb
	aj = ai
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ak == al {
		goto H
	}
	ac = ak - al
f:
	if ac == 0 {
		goto b
	}
	goto o
H:
	ab = 1
	am = aj - ab
	if am != 0 {
		Z = Z + ab
		aa = aa + ab
		aj = am
		goto G
	}
	ac = Y
	goto f
e:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bo < 2 {
		goto I
	}
	m.StepsLeft = b - 1
	aK = Fn15493(m, 824)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aK == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	I = Fn16024(m, aK, e)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16006(m, e)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bs + 1
	d = I
J:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn16028(m, d, bt, l1, j, l3)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 0
	K = -1
	q = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if q == J {
		u = K
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aL&12 != 0 {
		goto K
	}
	L = 3071
L:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bx != 0 {
		goto M
	}
	aV = 1
N:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = d + 56 + U
	aX = q + bC<<1 + U
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if uint32(L) < uint32(V) {
		goto P
	}
	aY = 0
Q:
	if 4095 < uint32(V) {
		goto R
	}
	aZ = aY
S:
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(aZ)
	a0 = 2
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aX+a0))))
	if uint32(L) < uint32(W) {
		goto T
	}
	a1 = 0
U:
	if 4095 < uint32(W) {
		goto V
	}
	a2 = a1
W:
	*(*uint16)(unsafe.Add(a, uint32(aW+a0))) = uint16(a2)
	a3 = U + 4
	if a3 != 768 {
		U = a3
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = 0
	if aV&base.B2i32(a4&2 == a5) == a5 {
		goto X
	}
Y:
	u = a4 | L<<16
d:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	goto b
a:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
q:
	aq = int32(uint32(ap)>>4)&7 + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(bg) <= uint32(aq) {
		p = w
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k+aq<<1))))
	x = bh
	goto r
s:
	y = 4096
	z = 0
	f = v
	A = v
	l = v
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	B = Fn16021(m, ad, y)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(B)>>24)))))
	as = 0
	if base.B2i32(2 <= uint32(B))&base.B2i32(ar == as) == as {
		goto aa
	}
	m.StepsLeft = b - 1
	bk = Fn16029(m, c, B)
	a = m.M
	b = m.StepsLeft
	g = bk
ab:
	if y == 4100 {
		goto ac
	}
	if g == 0 {
		n = z
		C = f
		D = A
		o = l
		goto g
	}
	if uint32(g) < uint32(f) {
		p = w
		goto c
	}
	if f == A {
		goto ad
	}
	at = 0
ae:
	if base.B2i32(z == 0)|l != 0 {
		goto af
	}
	au = at
ag:
	n = z
	C = g
	D = A
	o = au
g:
	av = y + 1
	if av != 4104 {
		y = av
		z = n
		f = C
		A = D
		l = o
		goto Z
	}
	m.StepsLeft = b - 1
	E = Fn16021(m, ad, 25)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(E)>>24)))))
	ax = 0
	if base.B2i32(2 <= uint32(E))&base.B2i32(aw == ax) == ax {
		goto ah
	}
	m.StepsLeft = b - 1
	bm = Fn16029(m, c, E)
	a = m.M
	b = m.StepsLeft
	ae = bm
ai:
	if uint32(ae) < uint32(C) {
		p = w
		goto c
	}
	if o != 0 {
		goto aj
	}
	ay = ae
ak:
	az = base.B2i32(uint32(n) < uint32(ay)) & base.B2i32(uint32(D) < uint32(n))
	goto t
aa:
	g = B&16777215 | ar<<24
	goto ab
ac:
	n = g
	C = f
	D = f
	o = l
	goto g
ad:
	at = g
	goto ae
af:
	au = l
	goto ag
ah:
	ae = E&16777215 | aw<<24
	goto ai
aj:
	ay = o
	goto ak
v:
	aC = G & 4088
	goto w
x:
	aD = G & 64512
	goto y
z:
	aF = H & 4088
	goto A
B:
	aG = H & 64512
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(c+160))) = a6
	*(*int64)(unsafe.Add(a, uint32(c+152))) = a6
	goto E
I:
	d = e
	goto J
K:
	aM = int32(uint32(aL)>>4)&7 + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(bv) <= uint32(aM) {
		u = K
		goto d
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(q+aM<<1))))
	L = bw
	goto L
M:
	N = 4096
	O = 0
	h = J
	P = J
	r = J
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Q = Fn16021(m, af, N)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(Q)>>24)))))
	aO = 0
	if base.B2i32(2 <= uint32(Q))&base.B2i32(aN == aO) == aO {
		goto am
	}
	m.StepsLeft = b - 1
	bz = Fn16029(m, d, Q)
	a = m.M
	b = m.StepsLeft
	i = bz
an:
	if N == 4100 {
		goto ao
	}
	if i == 0 {
		s = O
		R = h
		S = P
		t = r
		goto h
	}
	if uint32(i) < uint32(h) {
		u = K
		goto d
	}
	if h == P {
		goto ap
	}
	aP = 0
aq:
	if base.B2i32(O == 0)|r != 0 {
		goto ar
	}
	aQ = aP
as:
	s = O
	R = i
	S = P
	t = aQ
h:
	aR = N + 1
	if aR != 4104 {
		N = aR
		O = s
		h = R
		P = S
		r = t
		goto al
	}
	m.StepsLeft = b - 1
	T = Fn16021(m, af, 25)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(T)>>24)))))
	aT = 0
	if base.B2i32(2 <= uint32(T))&base.B2i32(aS == aT) == aT {
		goto at
	}
	m.StepsLeft = b - 1
	bB = Fn16029(m, d, T)
	a = m.M
	b = m.StepsLeft
	ag = bB
au:
	if uint32(ag) < uint32(R) {
		u = K
		goto d
	}
	if t != 0 {
		goto av
	}
	aU = ag
aw:
	aV = base.B2i32(uint32(s) < uint32(aU)) & base.B2i32(uint32(S) < uint32(s))
	goto N
am:
	i = Q&16777215 | aN<<24
	goto an
ao:
	s = i
	R = h
	S = h
	t = r
	goto h
ap:
	aP = i
	goto aq
ar:
	aQ = r
	goto as
at:
	ag = T&16777215 | aS<<24
	goto au
av:
	aU = t
	goto aw
P:
	aY = V & 4088
	goto Q
R:
	aZ = V & 64512
	goto S
T:
	a1 = W & 4088
	goto U
V:
	a2 = W & 64512
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d+168))) = 0
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(d+160))) = a7
	*(*int64)(unsafe.Add(a, uint32(d+152))) = a7
	goto Y
}
func Fn16623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, x, c, y, i, z, j, A, e, B, C, k, l, D, n, o int32
	var p, q, E, f, r, F, G, H, I, J, K, g, s, L, t, N int32
	var u, O, P, Q, v, h, R, S, T, U, V, w int32
	_ = F
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn16610(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != i {
		goto d
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn708(m, e, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto c
	}
	n = 9
	o = e
	p = k
	q = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	w = -1
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return w
a:
	m.StepsLeft = a
	return 0
c:
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if 157 <= uint32(r) {
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = g - 16
	m.StepsLeft = a - 1
	Fn16610(m, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = g - 8
	N = *(*int32)(unsafe.Add(b, uint32(t)))
	if N != 0 {
		goto i
	}
	if r != 0 {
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
	v = P
k:
	h = g - 12
	m.StepsLeft = a - 1
	R = Fn16350(m, v, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = R
	T = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, _consts[119])) = T
	U = *(*int32)(unsafe.Add(b, uint32(h)))
	if U <= 0 {
		w = 0
		goto g
	}
	m.StepsLeft = a - 1
	Fn16618(m, s, 8530740)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	j = 1
	m.StepsLeft = a - 1
	Fn690(m, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = i
	o = d
	p = d
	q = 0
	goto f
e:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	f = C
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 156
	m.StepsLeft = a - 1
	F = Fn4496(m, c+12, 0, 8481902, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16616(m, 1, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4982(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	u = 0
	m.StepsLeft = a - 1
	Fn4521(m, u, 8754762, u)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
j:
	v = f + 16
	goto k
}
func Fn16710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, z, h, A, e, k, p, B, i, l, q, r, s, C, n, D int32
	var E, f, o, d, F, G, t, H, c, u, v, w, x, y, j int32
	g = 0
	z = m.G0
	h = z - 608
	m.G0 = h
	A = *(*int32)(unsafe.Add(b, uint32(l6)))
	if g < A {
		j = g
		goto c
	}
	e = 0
	if base.B2i32(base.B2i32(l3 == e)|(base.B2i32(l1 == e)&base.B2i32(l2 != e)|base.B2i32(l2 < e)) == e)&base.B2i32(-2 < l4) == e {
		goto g
	}
	if l4 == -1 {
		goto h
	}
	i = l4
i:
	l = 0
	q = 1
	r = l2 << (uint(q) % 32)
	if base.B2i32(l1 == l)|base.B2i32(base.B2i32(uint32(l3) < uint32(l1+r))&base.B2i32(uint32(l1) <= uint32(l3)) == l)&(base.B2i32(uint32(l1) < uint32(l3))|base.B2i32(uint32(l3+i<<(uint(q)%32)) <= uint32(l1))) == l {
		goto j
	}
	n = 0
	m.StepsLeft = a - 1
	D = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, n, n, l1, l2, l3, i, n, l6)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
d:
	u = 0
	if base.B2i32(l6 == u)|base.B2i32(c < u) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < v {
		goto e
	}
	if c < l2 {
		goto k
	}
	if l2 == c {
		goto l
	}
	x = 15
m:
	y = x
n:
	*(*int32)(unsafe.Add(b, uint32(l6))) = y
e:
	j = c
c:
	m.G0 = h + 608
	m.StepsLeft = a
	return j
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 1
	j = g
	goto c
h:
	k = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = k + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(l3+k))))
	if B != 0 {
		k = p
		goto o
	}
	i = (p - 2) >> 1
	goto i
f:
	o = 0
	m.StepsLeft = a - 1
	d = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, o, o, f, l2, l3, i, o, l6)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l1 == f {
		c = d
		goto d
	}
	if base.B2i32(l2 < d)|base.B2i32(d <= 0) != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < G {
		goto b
	}
	if d <= 0 {
		goto b
	}
	t = d << 1
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, f, t)
b:
	if f == h {
		c = d
		goto d
	}
	m.StepsLeft = a - 1
	Fn15495(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto d
j:
	if uint32(l2) < 301 {
		f = h
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn15493(m, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = 7
	j = g
	goto c
a:
	m.StepsLeft = a
	return 0
k:
	w = 0
	*(*uint16)(unsafe.Add(b, uint32(l1+c<<1))) = uint16(w)
	if v == -124 {
		y = w
		goto n
	}
	goto e
l:
	x = -124
	goto m
}
func Fn16884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, p, f, q, r, d, s, c, t, u, g, b, h, i, j int32
	var v, k, w, x, y, l, n, z int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&112|base.B2i32(p != 1) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if q != 0 {
		goto d
	}
	d = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s <= d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	n = 1024
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n | z
f:
	return
b:
	c = e & -128
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch u {
	case 0:
		goto h
	default:
	case 5, 7:
		goto a
	case 6:
		goto i
	}
c:
	l = c | 64
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = 2592
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = f - r + 1
	goto e
a:
	g = l0 + 9
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if 2 <= b {
		goto k
	}
	i = b
	j = g
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[120]))))
	k = 1
	w = v - k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x - y + k
	l = c
	goto j
h:
	if c&255 != 0 {
		goto a
	}
	goto c
i:
	if c&255 != 0 {
		goto c
	}
	goto a
k:
	h = b - 1
	if h != 0 {
		goto m
	}
n:
	i = 1
	j = l0 + b + 8
	goto l
m:
	base.MemoryFill(m, g, int32(9), h)
	goto n
}
func Fn16957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, t, u, v, w, x, y, j, c, f, z, k, A, d, h int32
	var i, B, e, l, n, g, C int32
	var o, p, q int64
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto g
	}
	j = 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		g = j
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if 0 <= f+z {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
e:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a
	return C & 1
a:
	m.StepsLeft = a
	return g
d:
	k = f + c - 1
	if k < 18 {
		g = j
		goto a
	}
	if k != 18 {
		g = 0
		goto a
	}
	if c <= 0 {
		goto e
	}
	o = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	d = 18 - f
	h = 72 - f<<2
	i = 43711696
	p = base.I64_extend_i32_u(c)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A&1 != 0 {
		goto i
	}
	if 15 < uint32(d) {
		e = 0
		goto b
	}
	e = base.I32_wrap_i64(int64(uint64(o)>>(uint(base.I64_extend_i32_u(h))%64))) & 15
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if e == l {
		goto j
	}
	g = base.B2i32(base.I32_extend8_s(e) < base.I32_extend8_s(l))
	goto a
i:
	if uint32(c) <= uint32(d) {
		e = 0
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d+base.I32_wrap_i64(o)))))
	e = B
	goto b
j:
	n = 1
	q = p - 1
	if q == 0 {
		goto e
	}
	d = d - n
	h = h - 4
	i = i + n
	p = q
	goto h
}
func Fn17050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, p, q, g, r, s, t, u, k, v, l, w, x, y int32
	var d, z, n, h, A, f, i, B, o, C int32
	e = l2
	j = l3
	if uint32(e) < 65536 {
		goto d
	}
	b = 2
e:
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g = q - b
	if g < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = r + b
	d = g
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n != 0 {
		goto f
	}
	h = l0 + 84
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto h
	}
	f = l0 + 4
i:
	if uint32(e) <= 65535 {
		goto j
	}
	i = 1
	B = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f+d<<(uint(i)%32)))) = uint16(B)
	o = d + i
	C = e&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f+o<<(uint(i)%32)))) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(j)
k:
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(j)
a:
	m.StepsLeft = c
	return b
d:
	b = 1
	goto e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != s {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 0 {
		goto m
	}
	k = 40
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = v + l1
	if !(k-l < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		d = l
		goto c
	}
l:
	m.StepsLeft = c - 1
	w = Fn17051(m, l0, l1, b, l4)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < y {
		goto a
	}
	d = w
	goto c
m:
	k = t
	goto n
o:
	m.StepsLeft = c
	return 0
f:
	h = z
	goto g
h:
	f = A
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f+d<<1))) = uint16(e)
	goto k
}
func Fn17112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var o, au, av, D, aw, E, w, F, f, x, G, H, I, p, ax, y int32
	var J, ay, K, az, b, L, q, N, O, aA, P, aB, c, Q, aC, R int32
	var aD, aE, aF, i, j, S, T, d, r, U, V, W, aG, X, aH, aI int32
	var z, Y, Z, aa, aJ, ab, aK, aL, s, g, aM, ac, aN, aO, aP, k int32
	var l, ad, ae, e, t, af, ag, ah, aQ, ai, aR, aS, A, aj, ak, al int32
	var aT, am, aU, aV, u, h, an, aW, aX, ao, ap, aq, ar, B, aY, as int32
	var C, at, v int32
	o = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = au - av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < o {
		goto l
	}
	w = E >> 5
m:
	if D < w {
		goto n
	}
	F = w
o:
	if F <= 0 {
		v = o
		goto g
	}
	f = o
	x = o
p:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	G = 65535
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = f + H
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if y < 0 {
		goto q
	}
	J = y >> 5
r:
	if uint32(I) < uint32(J) {
		goto s
	}
	b = G
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	N = q >> 5
	if q < 0 {
		goto u
	}
	O = N
v:
	if uint32(f) < uint32(O) {
		goto w
	}
	c = G
x:
	Q = 0
	if base.B2i32(l2 == Q)|base.B2i32(c == b) == Q {
		goto y
	}
	if c != b {
		v = f
		goto g
	}
	ao = q
	ap = L
	aq = N
	ar = H
z:
	B = f + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = aY - ar
	if ao < 0 {
		goto A
	}
	C = aq
B:
	if as < C {
		goto C
	}
	at = C
D:
	if B < at {
		f = B
		x = x + 2
		goto p
	}
	v = B
g:
	m.StepsLeft = n
	return v
l:
	w = aw
	goto m
n:
	F = D
	goto o
q:
	J = ax
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if y&2 != 0 {
		goto E
	}
	K = ay
F:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1+K))))
	b = az
	goto t
E:
	K = p + 6
	goto F
u:
	O = L
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q&2 != 0 {
		goto G
	}
	P = aA
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(P+x))))
	c = aB
	goto x
G:
	P = l1 + 6
	goto H
y:
	if uint32(b) <= 55295 {
		goto I
	}
	if uint32(b) <= 65535 {
		goto J
	}
	if 1114111 < uint32(b) {
		i = 3596
		goto c
	}
	if 919551 < uint32(b) {
		i = 13368
		goto c
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[121]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aE<<1)+uint32(_consts[122]))))
	i = b&31 + aF<<2
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[122]))))
	if j&8 == 0 {
		goto K
	}
	S = int32(uint32(j)>>3) & 8190
	T = int32(*(*int16)(unsafe.Add(a, uint32(S)+uint32(_consts[123]))))
	if 0 <= T {
		goto h
	}
	if b == 73 {
		g = 305
		goto a
	}
	if b != 304 {
		goto h
	}
	g = 105
a:
	if uint32(c) <= 55295 {
		goto L
	}
	if uint32(c) <= 65535 {
		goto M
	}
	if 1114111 < uint32(c) {
		k = 3596
		goto d
	}
	if 919551 < uint32(c) {
		k = 13368
		goto d
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[121]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aO<<1)+uint32(_consts[122]))))
	k = c&31 + aP<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[122]))))
	if l&8 == 0 {
		goto N
	}
	ad = int32(uint32(l)>>3) & 8190
	ae = int32(*(*int16)(unsafe.Add(a, uint32(ad)+uint32(_consts[123]))))
	if 0 <= ae {
		goto i
	}
	if c == 73 {
		h = 305
		goto b
	}
	if c != 304 {
		goto i
	}
	h = 105
b:
	if g != h {
		v = f
		goto g
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = an
	ap = aW
	aq = an >> 5
	ar = aX
	goto z
e:
	g = s
	goto a
I:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[122]))))
	i = b&31 + aC<<2
	goto c
J:
	if uint32(b) < 56320 {
		goto O
	}
	R = 0
P:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+R)+uint32(_consts[122]))))
	i = b&31 + aD<<2
	goto c
O:
	R = 640
	goto P
K:
	if j&2 == 0 {
		s = b
		goto e
	}
	g = b + base.I32_extend16_s(j)>>7
	goto a
h:
	d = T & 65535
	if d&512 != 0 {
		s = b
		goto e
	}
	r = S + 43646098
	if d&16 != 0 {
		goto Q
	}
	U = 0
R:
	if U == 0 {
		goto S
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[124]))))
	W = 0
	if d&256 == W {
		goto T
	}
	X = r + V<<2
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(X)+2)))
	z = aH<<16 | aI
U:
	if d&1024 != 0 {
		goto V
	}
	Y = z
W:
	g = b + Y
	goto a
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(Z)%32))^int64(int32(-1)))&d)+uint32(_consts[124]))))
	if d&256 == 0 {
		goto X
	}
	ab = r + aa<<2
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	s = aK<<16 | aL
	goto e
Y:
	if d&1 == 0 {
		s = b
		goto e
	}
	Z = 0
	goto j
Q:
	U = j & 2
	goto R
S:
	if d&2 == 0 {
		goto Y
	}
	Z = 1
	goto j
T:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(r+V<<1))))
	z = aG
	goto U
V:
	Y = W - z
	goto W
X:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r+aa<<1))))
	g = aJ
	goto a
f:
	h = u
	goto b
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[122]))))
	k = c&31 + aM<<2
	goto d
M:
	if uint32(c) < 56320 {
		goto Z
	}
	ac = 0
aa:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ac)+uint32(_consts[122]))))
	k = c&31 + aN<<2
	goto d
Z:
	ac = 640
	goto aa
N:
	if l&2 == 0 {
		u = c
		goto f
	}
	h = c + base.I32_extend16_s(l)>>7
	goto b
i:
	e = ae & 65535
	if e&512 != 0 {
		u = c
		goto f
	}
	t = ad + 43646098
	if e&16 != 0 {
		goto ab
	}
	af = 0
ac:
	if af == 0 {
		goto ad
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[124]))))
	ah = 0
	if e&256 == ah {
		goto ae
	}
	ai = t + ag<<2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	A = aR<<16 | aS
af:
	if e&1024 != 0 {
		goto ag
	}
	aj = A
ah:
	h = c + aj
	goto b
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ak)%32))^int64(int32(-1)))&e)+uint32(_consts[124]))))
	if e&256 == 0 {
		goto ai
	}
	am = t + al<<2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	u = aU<<16 | aV
	goto f
aj:
	if e&1 == 0 {
		u = c
		goto f
	}
	ak = 0
	goto k
ab:
	af = l & 2
	goto ac
ad:
	if e&2 == 0 {
		goto aj
	}
	ak = 1
	goto k
ae:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(t+ag<<1))))
	A = aQ
	goto af
ag:
	aj = ah - A
	goto ah
ai:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(t+al<<1))))
	h = aT
	goto b
A:
	C = ap
	goto B
C:
	at = as
	goto D
}
func Fn17124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, e, j, k, d, l, g, n, o, p, q, r, s, t int32
	var u, v, w, h, x, y, z, A, B, C, D, E, F, G int32
	_, _, _ = o, q, y
	f = 0
	i = m.G0
	c = i - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 12
	m.StepsLeft = b - 1
	e = Fn15856(m, f, 8507079, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= 0 {
		goto d
	}
e:
	if e != 0 {
		goto f
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	d = c + 24
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 33
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(g)
	m.StepsLeft = b - 1
	o = Fn15562(m, d, 8959723, -1, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn15562(m, d, l1+4, -1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	u = Fn15836(m, e, t, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < w {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = h
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(h)
	m.StepsLeft = b - 1
	y = Fn15562(m, d, 8959716, -1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn15565(m, d, u, A, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 43715348
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15841(m, e, D, c+8, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn15975(m, c+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn15818(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, Q, R, S, T, U, V, W, X, w, Y, x, n, y int32
	var z, Z, A, aa, ab, B, C, e, ac, ad, ae, af, ag, f, ah, D int32
	var g, E, o, ai, aj, j, ak, F, p, al, am, h, k, G, q, H int32
	var an, I, ao, ap, J, aq, ar, as, at, au, av, aw, l, r, ax, ay int32
	var az, aA, s, t, aB, K, u, L, N, aC, O, aD, aE, P, v int32
	var aF int64
	c = m.G0
	d = c + -64
	m.G0 = d
	i = c + -16
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32, int32))(m, i, l2, l4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+56))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W+X <= V {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Y <= w {
		C = w
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+0)))
	B = ab
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = B
	C = 1
f:
	if C == 0 {
		goto a
	}
	e = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32))(m, c+-40, l2, l4)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < af {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ag != 1 {
		goto j
	}
	f = c + -40
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ah <= 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = 0
	p = *(*int32)(unsafe.Add(a, uint32(ak+F)))
	if F <= p {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h = j
	k = am + p&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = k
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+0)))
	J = ap
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+-48, l4)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(au+av<<2))) = as
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = c + -56
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	if r == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ax = Fn23713(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ax
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	m.StepsLeft = b - 1
	Fn17280(m, aw, d, ay, l4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aA + 1
	s = c + -16
	t = 0
	if e < t {
		v = t
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aB <= e {
		v = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+e<<2)))
	P = aE
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = P
	v = 1
d:
	if v != 0 {
		e = e + 1
		goto i
	}
	goto a
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(x+0))))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if z <= n {
		goto t
	}
	A = n
u:
	B = A | 1610612736
	goto h
t:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	A = Z + (n - z)
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
l:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(D+0))))
	if !(o < E) {
		aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
		h = g
		k = aj + o - E
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = g
	k = ai + o
	goto c
m:
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = j
	k = al + p
	goto c
n:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	H = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if H <= q {
		goto v
	}
	I = q
w:
	J = I | 1610612736
	goto o
v:
	an = *(*int32)(unsafe.Add(a, uint32(h)+28))
	I = an + (q - H)
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto q
r:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(K+e<<1))))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if N <= u {
		goto x
	}
	O = u
y:
	P = O | 1610612736
	goto s
x:
	aC = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = aC + (u - N)
	goto y
}
func Fn17490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, w, an, ao, a5, ap, aq, I, l, ar, x, n, as, at, a6, J int32
	var K, a7, au, L, u, C, N, av, O, a8, aw, a9, P, Q, i, o int32
	var p, ax, ay, D, ba, E, az, bb, bc, bd, v, aA, aB, aC, aD, F int32
	var G, R, S, j, q, aE, aF, be, T, U, bf, aG, V, aH, y, z int32
	var r, aI, W, bg, aJ, bh, X, aK, c, e, f, k, aL, s, aM, aN int32
	var bi, Y, Z, bj, aO, aa, aP, A, B, t, aQ, ab, bk, aR, bl, ac int32
	var aS, d, g, h, aT, aU, aV, aW, ad, aX, aY, ae, af, ag, H, aZ int32
	var ah, ai, aj, bm, a0, ak, bn, bo, bp, a1, al, am, a2, a3 int32
	a4 = m.G0
	w = a4 + -64
	m.G0 = w
	an = *(*int32)(unsafe.Add(a, _consts[125]))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ao != 0 {
		goto w
	}
	E = l0
x:
	az = *(*int32)(unsafe.Add(a, _consts[126]))
	bb = *(*int32)(unsafe.Add(a, _consts[127]))
	bc = *(*int32)(unsafe.Add(a, _consts[128]))
	bd = *(*int32)(unsafe.Add(a, _consts[129]))
	v = int32(uint32(az) >> 1)
	aA = az
	aB = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bc+v<<1))))
	if ao == 0 {
		goto z
	}
	aW = bd + aC<<1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if base.B2i32(ad == 0)|base.B2i32(ad != aX) != 0 {
		ah = ad
		ai = aX
		goto f
	}
	aY = 1
	ae = E + aY
	af = aW + aY
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if H == 0 {
		ah = H
		ai = ag
		goto f
	}
	aZ = 1
	if H == ag {
		ae = ae + aZ
		af = af + aZ
		goto A
	}
	ah = H
	ai = ag
f:
	aj = ah - ai
B:
	if aj < 0 {
		al = v
		am = aB
		goto g
	}
	if aj != 0 {
		al = aA
		am = v
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, _consts[130]))
	a0 = bm + v<<1
	ak = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	if ak < 0 {
		goto C
	}
D:
	if l1 != 0 {
		goto E
	}
	a1 = ak
F:
	a3 = a1 & 4095
G:
	m.G0 = w - -64
	m.StepsLeft = b
	return a3
h:
	a3 = -1
	goto G
w:
	m.StepsLeft = b - 1
	a5 = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	if 60 <= uint32(a5) {
		goto H
	}
	ap = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aq == ap {
		D = w
		goto d
	}
	I = l0
	l = aq
	ar = ap
	x = w
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = I + 1
	if base.I32_extend8_s(l) < 0 {
		goto i
	}
	as = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l&255)+uint32(_consts[131]))))
	switch at {
	case 0:
		goto i
	case 1:
		goto J
	case 2:
		i = n
		o = l
		p = as
		goto c
	default:
	}
	i = n
	o = at
	p = 0
c:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(o)
	ax = x + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ay != 0 {
		I = i
		l = ay
		ar = p
		x = ax
		goto I
	}
	D = ax
d:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ba)
	E = w
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto h
e:
	i = u
	o = C
	p = Q
	goto c
K:
	Q = 1
	goto e
j:
	if L&255 == 0 {
		D = x
		goto d
	}
	u = I + 2
	C = L
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(C) < 0 {
		goto k
	}
	N = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(C&255)+uint32(_consts[131]))))
	switch av {
	case 0:
		goto k
	case 1:
		goto M
	case 2:
		goto K
	default:
		i = u
		o = av
		p = N
		goto c
	}
J:
	if ar&255 != 0 {
		i = n
		o = l
		p = as
		goto c
	}
	J = 0
	K = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if K < J {
		i = n
		o = l
		p = J
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[131]))))
	au = 1
	if uint32(au) < uint32((a7-au)&255) {
		i = n
		o = l
		p = J
		goto c
	}
	L = K
	goto j
i:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = a6
	goto j
N:
	D = x
	goto d
l:
	if P&255 != 0 {
		u = u + 1
		C = P
		goto L
	}
	goto N
k:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = a9
	goto l
M:
	O = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if O < 0 {
		Q = N
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[131]))))
	aw = 1
	if uint32((a8-aw)&255) <= uint32(aw) {
		P = O
		goto l
	}
	Q = N
	goto e
z:
	aD = 0
	F = E
	G = bb + aC<<1
	R = aD
	S = aD
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = F + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if q == 0 {
		goto P
	}
	if q < 0 {
		goto m
	}
	aE = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))))
	switch aF {
	case 0:
		goto m
	case 1:
		goto Q
	case 2:
		c = q
		e = j
		f = aE
		goto a
	default:
	}
	c = aF
	e = j
	f = 0
a:
	k = G + 1
	aL = 0
	s = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if s == aL {
		goto R
	}
	if s < 0 {
		goto n
	}
	aM = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[131]))))
	switch aN {
	case 0:
		goto n
	case 1:
		goto S
	case 2:
		d = s
		g = k
		h = aM
		goto b
	default:
	}
	d = aN
	g = k
	h = 0
b:
	if (d|c)&255 != 0 {
		goto T
	}
	aV = aL
U:
	aj = aV
	goto B
P:
	c = 0
	e = j
	f = R
	goto a
o:
	c = z
	e = r
	f = y
	goto a
V:
	c = z
	e = r
	f = 1
	goto a
p:
	aH = F + 2
	y = 0
	if V&255 == y {
		goto W
	}
	z = V
	r = aH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(z) < 0 {
		goto q
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z&255)+uint32(_consts[131]))))
	switch aI {
	case 0:
		goto q
	case 1:
		goto Y
	case 2:
		goto V
	default:
		c = aI
		e = r
		f = y
		goto a
	}
Q:
	if R&255 != 0 {
		c = q
		e = j
		f = aE
		goto a
	}
	T = 0
	U = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if U < T {
		c = q
		e = j
		f = T
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[131]))))
	aG = 1
	if uint32(aG) < uint32((bf-aG)&255) {
		c = q
		e = j
		f = T
		goto a
	}
	V = U
	goto p
m:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	V = be
	goto p
W:
	c = 0
	e = aH
	f = y
	goto a
Z:
	c = 0
	e = aK
	f = y
	goto a
r:
	aK = r + 1
	if X&255 != 0 {
		z = X
		r = aK
		goto X
	}
	goto Z
q:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	X = bh
	goto r
Y:
	W = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if W < 0 {
		goto o
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[131]))))
	aJ = 1
	if uint32(aJ) < uint32((bg-aJ)&255) {
		goto o
	}
	X = W
	goto r
R:
	d = 0
	g = k
	h = S
	goto b
s:
	d = B
	g = t
	h = A
	goto b
aa:
	d = B
	g = t
	h = 1
	goto b
t:
	aP = G + 2
	A = 0
	if aa&255 == A {
		goto ab
	}
	B = aa
	t = aP
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(B) < 0 {
		goto u
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[131]))))
	switch aQ {
	case 0:
		goto u
	case 1:
		goto ad
	case 2:
		goto aa
	default:
		d = aQ
		g = t
		h = A
		goto b
	}
S:
	if S&255 != 0 {
		d = s
		g = k
		h = aM
		goto b
	}
	Y = 0
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if Z < Y {
		d = s
		g = k
		h = Y
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[131]))))
	aO = 1
	if uint32(aO) < uint32((bj-aO)&255) {
		d = s
		g = k
		h = Y
		goto b
	}
	aa = Z
	goto t
n:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aa = bi
	goto t
ab:
	d = 0
	g = aP
	h = A
	goto b
ae:
	d = 0
	g = aS
	h = A
	goto b
v:
	aS = t + 1
	if ac&255 != 0 {
		B = ac
		t = aS
		goto ac
	}
	goto ae
u:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ac = bl
	goto v
ad:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if ab < 0 {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[131]))))
	aR = 1
	if uint32(aR) < uint32((bk-aR)&255) {
		goto s
	}
	ac = ab
	goto v
T:
	aT = 255
	aU = c&aT - d&aT
	if aU == 0 {
		F = e
		G = g
		R = f
		S = h
		goto O
	}
	aV = aU
	goto U
g:
	a2 = int32(uint32(al+am) >> 1)
	if v != a2 {
		v = a2
		aA = al
		aB = am
		goto y
	}
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -122
	goto D
E:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	bo = base.B2i32(bn == 0) | int32(uint32(ak&16384)>>14)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	a1 = bp
	goto F
}
func Fn17510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if 2 < l5 {
		goto b
	}
	if l5 != 0 {
		goto d
	}
	if l4 <= 8202 {
		goto e
	}
	switch l4 - 8203 {
	case 0, 1, 2, 3, 4, 31, 32, 33, 34, 35:
		goto a
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30:
		goto c
	default:
	}
	if l4 == 12644 {
		goto a
	}
c:
	c = l4 & -16
	if base.B2i32(c == 8288)|base.B2i32(c == 65024)|(base.B2i32(l4 == 65279)|base.B2i32(l4 == 65440))|(base.B2i32(l4&-4096 == 917504)|base.B2i32(uint32(l4-119155) < 8)|base.B2i32(uint32(l4-65520) < 9)) != 0 {
		goto a
	}
	if l4&-4 != 113824 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 0
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 0
	m.StepsLeft = a - 1
	Fn17509(m, l1, l6)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto h
	}
	goto b
e:
	if l4 <= 6067 {
		goto i
	}
	if uint32(l4-6155) < 5 {
		goto a
	}
	if 2 <= uint32(l4-6068) {
		goto c
	}
	goto a
i:
	if l4 <= 4446 {
		goto j
	}
	if 2 <= uint32(l4-4447) {
		goto c
	}
	goto a
j:
	if base.B2i32(l4 == 173)|base.B2i32(l4 == 847) != 0 {
		goto a
	}
	if l4 != 1564 {
		goto c
	}
	goto a
f:
	if l5 != 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d != 105 {
		goto b
	}
	goto g
h:
	m.StepsLeft = a
	return
}
func Fn17533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, c, b, i, q, j, r, s, t, u, v, d, f, w, x, y int32
	var z, h, A, B, C, g, D, E, k, l, n, o, F, G, H int32
	p = m.G0
	c = p - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if q == 0 {
		goto a
	}
	j = b + 66
	r = *(*int32)(unsafe.Add(a, uint32(i)+224))
	if r != 0 {
		goto e
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if 256 <= uint32(t) {
		goto a
	}
	d = j
	f = 1
b:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+200)))
	if x == 12 {
		goto f
	}
	n = f
	o = d
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = e
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+61)))
	d = u
	f = v
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if s == 0 {
		goto a
	}
	d = j
	f = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
f:
	switch f - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto i
	}
d:
	l = c + 12
	n = k - l
	o = l
	goto g
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(B) <= 1 {
		goto l
	}
	g = c + 12
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(E)
	k = g + 2
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 2 {
		goto n
	}
	h = c + 12
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(A)
	k = h + 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	z = 15
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(z)
	h = c + 13
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	C = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	g = c + 13
	goto m
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = e - 1
	Fn17499(m, G, o, n, l0+16, H, l0+24, l1, l2)
	a = m.M
	e = m.StepsLeft
	goto c
}
func Fn17632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	if uint32(l0-192) <= 127 {
		goto b
	}
	if uint32(l0-592) < 128 {
		goto c
	}
	if uint32(l0-880) < 128 {
		goto d
	}
	if uint32(l0-1328) < 128 {
		goto e
	}
	if uint32(l0-12352) < 128 {
		goto f
	}
	if uint32(l0-12448) < 128 {
		goto g
	}
	if uint32(l0-65376) < 128 {
		goto h
	}
	c = -1
	if uint32(l0) < 128 {
		b = c
		goto a
	}
	d = 0
	if base.B2i32(base.B2i32(uint32(l0-118784) < 12288)|base.B2i32(uint32(l0) < 13312) == d)&base.B2i32(l0&-16384 != 65536) == d {
		goto i
	}
	if base.B2i32(l0 == 65279)|base.B2i32(8175 < uint32(l0-57344)) != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 & 65408
	b = int32(uint32(l0-44032) >> 7)
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 192
	return 249
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 592
	return 250
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 880
	return 251
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1328
	return 252
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12352
	return 253
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12448
	return 254
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65376
	return 255
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 & 130944
	return int32(uint32(l0) >> 7)
}
func Fn17664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, h, r, s, t, i, u, f, v, c, w, x, y, z, d int32
	var j, k, l, A, B, n, C, o, D, E, F, G, p, H, I, J int32
	var K, g int32
	e = 0
	if l1 == e {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		g = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn17665(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return g
c:
	i = *(*int32)(unsafe.Add(a, _consts[132]))
	if i != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	c = Fn17665(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < x {
		g = e
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y != 0 {
		goto g
	}
	z = m.G0
	d = z - 16
	m.G0 = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	if k == j {
		goto h
	}
	p = k
i:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn15725(m, p, I+4, c, d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K + 1
	g = f
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	f = Fn15723(m, i, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	goto f
g:
	m.StepsLeft = b
	return c
h:
	l = d + 12
	m.StepsLeft = b - 1
	A = Fn17489(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	C = int32(*(*uint16)(unsafe.Add(a, _consts[133])))
	if A != 0 {
		goto l
	}
	o = n
m:
	m.StepsLeft = b - 1
	D = Fn15715(m, 9999, 10000, n, o&65535<<1, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = D
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[134])) = 11075
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	p = G
	goto i
l:
	o = C
	goto m
}
func Fn17796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, j, y, o, k, z, A, B, p, C, D, q, E, F int32
	var G, H, d, I, l, J, h, r, s, K, L, N, O, P, Q, R int32
	var S, T, U, V, t, W, X, u, Y, Z, aa, ab, e, ac, n, ad int32
	var i, v, w, ae, af, ag, ah, ai, f int32
	_, _, _, _ = L, O, af, ah
	g = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	j = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if y != j {
		k = j
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if o&64 != 0 {
		k = j
		goto c
	}
	k = int32(uint32(o&128) >> 7)
c:
	if k == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if Q&1 == 0 {
		f = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R == 0 {
		f = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	T = Fn17797(m, S, l2+72)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		f = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	m.StepsLeft = b - 1
	u = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == Z {
		f = u
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ab
	e = c + 12
	ac = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	n = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if n == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn15534(m, n)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if i <= 1023 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	w = v | -32
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i + 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	m.StepsLeft = b - 1
	af = Fn15615(m, l2+136, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	f = u
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if z&1 == 0 {
		f = g
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == 0 {
		f = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	q = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == F {
		f = q
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = H
	d = c + 12
	I = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	l = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	h = Fn15534(m, l)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if h <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	s = r | -32
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 1
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	m.StepsLeft = b - 1
	L = Fn15615(m, l2+72, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		f = q
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	goto l
j:
	s = r&31 | h<<5
	goto k
e:
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ad)
	goto h
f:
	w = v&31 | i<<5
	goto g
}
func Fn18022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, e, c, s, t, aa, j, u, v, ab, w, ac, x, b, k, f int32
	var ad, y, z, ae, A, g, B, C, l, D, E, F, G, n, H, I int32
	var af, o, p, J, K, L, ag, N, ah, O, d, h, ai, P, Q, aj int32
	var R, i, S, T, q, U, V, W, X, r, Y, ak int32
	Z = m.G0
	e = Z - 16
	m.G0 = e
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
		c = l0 + 8
		if l2 < 16 {
			b = l2
		} else {
			s = 15
			t = l2 - s
			aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
			if j < 0 {
				u = aa
			} else {
				u = j >> 5
			}
			if uint32(u) <= uint32(t) {
				b = s
			} else {
				v = 14
				ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if j&2 != 0 {
					w = l0 + v
				} else {
					w = ab
				}
				ac = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+w))))
				if ac&64512 == 56320 {
					x = v
				} else {
					x = 15
				}
				b = x
			}
		}
		k = l2 - b
		f = l1 + 8
		ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
		y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if y&2 != 0 {
			z = l0 + 14
		} else {
			z = ad
		}
		ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
		A = base.I32_extend16_s(y)
		if A < 0 {
			g = ae
		} else {
			g = A >> 5
		}
		if k < g {
			B = k
		} else {
			B = g
		}
		C = 0
		if C <= k {
			l = B
		} else {
			l = C
		}
		D = z + l<<1
		if f == D {
		} else {
			E = g - l
			if b < E {
				F = b
			} else {
				F = E
			}
			G = 0
			if G <= b {
				n = F
			} else {
				n = G
			}
			if n <= 0 {
			} else {
				H = n << 1
				if H == 0 {
				} else {
					base.MemoryCopy(m, f, D, H)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
		I = 0
		*(*uint16)(unsafe.Add(a, uint32(f+b<<1))) = uint16(I)
		af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
		if o < I {
			p = af
		} else {
			p = o >> 5
		}
		J = p - l2
		if J < 16 {
			d = J
		} else {
			K = l2 + 14
			if uint32(p) <= uint32(K) {
				d = 15
			} else {
				L = 14
				ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if o&2 != 0 {
					N = l0 + L
				} else {
					N = ag
				}
				ah = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1+N))))
				if ah&64512 == 55296 {
					O = L
				} else {
					O = 15
				}
				d = O
			}
		}
		h = l1 + 40
		ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
		P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if P&2 != 0 {
			Q = l0 + 14
		} else {
			Q = ai
		}
		aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
		R = base.I32_extend16_s(P)
		if R < 0 {
			i = aj
		} else {
			i = R >> 5
		}
		if l2 < i {
			S = l2
		} else {
			S = i
		}
		T = 0
		if T <= l2 {
			q = S
		} else {
			q = T
		}
		U = Q + q<<1
		if h == U {
		} else {
			V = i - q
			if d < V {
				W = d
			} else {
				W = V
			}
			X = 0
			if X <= d {
				r = W
			} else {
				r = X
			}
			if r <= 0 {
			} else {
				Y = r << 1
				if Y == 0 {
				} else {
					base.MemoryCopy(m, h, U, Y)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
		ak = 0
		*(*uint16)(unsafe.Add(a, uint32(h+d<<1))) = uint16(ak)
	} else {
	}
	m.G0 = e + 16
	return
}
func Fn18249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, c, l, y, z, A, B, C, D, E, F, n, G, f, H int32
	var I, J, K, L, N, o, O, P, Q, R, S, T, U, V, p, g int32
	var q, h, i, W, X, Y, d, Z, aa, ab, ac, r, s, ad, ae, e int32
	var af, j, ag, ah, ai, t, aj, u, v, w int32
	_, _ = D, T
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = 46124328
	y = *(*int32)(unsafe.Add(a, _consts[135]))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[135]))
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if A == 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	if C != 0 {
		goto b
	}
	D = 46120644
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = l
	*(*int32)(unsafe.Add(a, _consts[136])) = E
	*(*int32)(unsafe.Add(a, _consts[135])) = l
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn18200(m, n, 10034, c+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I <= 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N <= 0 {
		goto k
	}
	w = k
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
g:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(B)
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto c
k:
	o = 46124340
	O = *(*int32)(unsafe.Add(a, _consts[137]))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[137]))
	if P != 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if Q == 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, _consts[137]))
	if S != 0 {
		goto d
	}
	T = 46120644
	U = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = o
	*(*int32)(unsafe.Add(a, _consts[138])) = U
	*(*int32)(unsafe.Add(a, _consts[137])) = o
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 0 < p {
		goto o
	}
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	m.StepsLeft = b - 1
	e = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ag != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn15752(m, j, e, c+12)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	t = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj <= t {
		goto r
	}
	u = t
s:
	v = u
t:
	w = v
	goto l
m:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	R = 1
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(R)
	goto n
o:
	g = p + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = g - 2
	i = 0
	if h < i {
		d = i
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if W <= h {
		d = i
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	d = Y
f:
	if d != 0 {
		goto v
	}
w:
	r = 1
	s = g - r
	if uint32(r) < uint32(s) {
		g = s
		goto u
	}
	goto p
v:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		v = d
		goto t
	}
	goto w
q:
	m.StepsLeft = b - 1
	Fn15753(m, j, e, c+12)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
r:
	u = e
	goto s
}
func Fn18256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, v, w, x, y, o, g, p, z, A, B, C, D, E, F, G int32
	var h, q, H, I, J, K, c, d, i, j, L, N, O, r, P, Q int32
	var s, R, S, T, t, U, u, V, W, X, e int32
	var Y, k, l, f int64
	_, _ = D, N
	n = 0
	v = *(*int32)(unsafe.Add(b, uint32(l6)))
	if n < v {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn18113(m, l1, base.I64_extend_i32_s(l2))
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn18112(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn18115(m, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = base.I32_wrap_i64(Y)
	m.StepsLeft = a - 1
	k = Fn18112(m, l1)
	b = m.M
	a = m.StepsLeft
	g = base.I32_wrap_i64(k)
	if l3 <= g {
		c = g
		f = k
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(b, uint32(p)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+16))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, p, x)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		c = g
		f = k
		goto c
	}
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = Fn18109(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn18115(m, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn18112(m, l1)
	b = m.M
	a = m.StepsLeft
	h = base.I32_wrap_i64(l)
	if l3 <= h {
		c = h
		f = l
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(b, uint32(q)))
	I = *(*int32)(unsafe.Add(b, uint32(H)+16))
	m.StepsLeft = a - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, q, F)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	c = h
	f = l
c:
	d = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	i = c - o + 1
	j = d + i
	if 0 <= j {
		goto f
	}
d:
	m.StepsLeft = a - 1
	N = Fn16017(m, l4, j, l6)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	r = 0
	P = *(*int32)(unsafe.Add(b, uint32(l6)))
	if r < P {
		e = r
		goto b
	}
	m.StepsLeft = a - 1
	Fn16013(m, l4, d<<1+i)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	S = *(*int32)(unsafe.Add(b, uint32(s)))
	T = *(*int32)(unsafe.Add(b, uint32(S)+20))
	m.StepsLeft = a - 1
	t = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, s, l1, o, c, R+d<<2, i, l6)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	V = *(*int32)(unsafe.Add(b, uint32(l6)))
	if u < V {
		e = u
		goto b
	}
	m.StepsLeft = a - 1
	Fn16013(m, l4, t+d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18113(m, l1, base.I64_extend32_s(f))
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = t
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
f:
	L = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	if j <= L {
		goto g
	}
	goto d
	goto d
}
func Fn18403(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, l, c, q, f, g, n, r, s, t, u, h, v, e int32
	var o, w, i int32
	var p, x int64
	j = 0
	p = int64(uint64(l1) >> 32)
	k = base.I32_wrap_i64(p)
	d = base.I32_wrap_i64(l1)
	if base.B2i32(l1&281470698455295 == 0) == j {
		goto c
	}
	l = int32(uint32(d)>>8)&255 | int32(uint32(d)>>16) | k
	if l != 1 {
		i = l
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if 0 < c {
		goto e
	}
f:
	if -1 <= c {
		goto g
	}
h:
	m.StepsLeft = a - 1
	s = Fn16526(m, l0+40, c+1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	if s == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	h = u
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = h + 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	*(*int64)(unsafe.Add(b, uint32(v+h<<3))) = l1
	e = c
b:
	o = 0
	w = *(*int32)(unsafe.Add(b, uint32(l2)))
	if o < w {
		i = o
		goto a
	}
	if 524288 <= e {
		goto k
	}
	i = e<<13 | 454
a:
	m.StepsLeft = a
	return i
c:
	if l1&1099511627775 == 83887360 {
		goto l
	}
	if d&255|base.B2i32(p != 0) != 0 {
		goto d
	}
	m.StepsLeft = a
	return d | 194
l:
	m.StepsLeft = a
	return k | 193
e:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = q
	g = j
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int64)(unsafe.Add(b, uint32(f)))
	if x == l1 {
		goto n
	}
	n = g + 1
	if c != n {
		f = f + 8
		g = n
		goto m
	}
	goto f
n:
	e = g
	goto b
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c < r {
		h = c
		goto j
	}
	goto h
i:
	m.StepsLeft = a
	return 0
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 15
	m.StepsLeft = a
	return 0
}
func Fn18471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, e, z, f, A, B, C, n, D, E, i, g, o, F, c, j int32
	var p, G, h, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, k, X, q, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an int32
	var r, s, t, u, v, w, l, x int64
	var ao float64
	_, _, _, _, _ = K, T, af, ah, am
	y = m.G0
	e = y - 160
	m.G0 = e
	z = *(*int32)(unsafe.Add(b, uint32(l4)))
	if z <= 0 {
		goto f
	}
g:
	m.G0 = e + 160
	m.StepsLeft = a
	return l2
f:
	m.StepsLeft = a - 1
	f = Fn16919(m, e+96, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn16957(m, f, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16936(m, f, 0, 4, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn16957(m, f, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	d = Fn17929(m, l0+368, 1, l4)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < W {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 7
b:
	m.StepsLeft = a - 1
	am = Fn16917(m, f)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	r = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	i = D + E
	g = n + i - 1
	if 0 <= g {
		goto j
	}
	l = r
k:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if H&1 != 0 {
		goto l
	}
	x = l
m:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = *(*int32)(unsafe.Add(b, uint32(I)+60))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, x, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	o = 2
	s = *(*int64)(unsafe.Add(b, uint32(l1)+48))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	c = g - i
	j = g<<(uint(o)%32) - i<<(uint(o)%32)
	t = r
	u = base.I64_extend_i32_u(g) + 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F&1 != 0 {
		goto o
	}
	if 15 < uint32(c) {
		h = 0
		goto c
	}
	h = base.I32_wrap_i64(int64(uint64(s)>>(uint(base.I64_extend_i32_u(j))%64))) & 15
c:
	v = base.I64_extend8_s(base.I64_extend_i32_u(h)) + t*10
	w = u - 1
	if 0 < w {
		c = c - 1
		j = j - 4
		t = v
		u = w
		goto n
	}
	l = v
	goto k
o:
	p = 0
	if base.B2i32(c < p)|base.B2i32(n <= c) != 0 {
		h = p
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c+base.I32_wrap_i64(s)))))
	h = G
	goto c
l:
	x = 0 - l
	goto m
i:
	m.StepsLeft = a - 1
	ao = Fn16941(m, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = *(*int32)(unsafe.Add(b, uint32(R)+36))
	m.StepsLeft = a - 1
	T = m.T0[S].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, ao, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn16970(m, e)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn15493(m, 64)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	aa = Fn16919(m, q, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16991(m, k, aa)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+20))
	m.StepsLeft = a - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, k, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	ah = Fn16977(m, k)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	m.StepsLeft = a - 1
	m.T0[ak].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	Z = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < Z {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 7
	goto e
}
func Fn18585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, z, A, V, B, C, g, D, h, i, j, d, E, k, l int32
	var n, F, o, p, q, e, G, r, s, t, H, u, W, v, X, Y int32
	var I, Z, J, K, L, aa, ab, N, f, w, O, x, ac, y, ad, ae int32
	var P, af, Q, R, S, T, ag int32
	_, _ = X, ad
	m.StepsLeft = b - 1
	U = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn4552(m, l1, l2, U)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 10 {
		goto f
	}
	B = c
	C = z
g:
	if C&255 != 6 {
		goto h
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if base.B2i32(g == 0)|base.B2i32(g != D) != 0 {
		k = g
		l = D
		goto a
	}
	h = l2 + 1
	i = 8709348
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto a
	}
	E = 1
	if d == j {
		h = h + E
		i = i + E
		goto i
	}
	k = d
	l = j
a:
	if k-l == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	o = l2 + 1
	p = 8764211
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto c
	}
	G = 1
	if e == q {
		o = o + G
		p = p + G
		goto j
	}
	r = e
	s = q
c:
	if r-s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(W) {
		J = t
		K = u
		L = H
		goto l
	}
	v = u
m:
	m.StepsLeft = b - 1
	X = Fn5063(m, l0, v, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = I
	K = v
	L = Z
l:
	aa = 95
	*(*uint8)(unsafe.Add(a, uint32(J+L)+16)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = K
b:
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto n
	}
	y = f
o:
	m.StepsLeft = b - 1
	ad = Fn5063(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = y
	R = P
	S = af
p:
	if f != 0 {
		goto q
	}
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = Q
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = V
	goto g
h:
	m.StepsLeft = b
	return -1
k:
	v = 1
	goto m
d:
	m.StepsLeft = b
	return 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = O + f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(ac) {
		Q = x
		R = w
		S = O
		goto p
	}
	y = x
	goto o
q:
	T = 16
	base.MemoryCopy(m, R+S+T, N+T, f)
	goto r
}
func Fn18746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, d, s, t, u, e, v, w, l, n, x, y, z, o, p int32
	var i, g, A, j, B, C, k, D, E, c, F, G, H, q, I, J int32
	var K, h int32
	var L, N, O int64
	_, _ = B, J
	f = 0
	r = m.G0
	d = r + -64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < s {
		h = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto d
	}
	k = f
e:
	m.StepsLeft = b - 1
	D = Fn18938(m, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn15493(m, 32)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	if k != 0 {
		goto g
	}
	q = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(q)
	m.StepsLeft = b - 1
	Fn15725(m, l0, D, c, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = c
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return h
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	h = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b - 1
	J = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	goto b
d:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	m.StepsLeft = b - 1
	e = Fn18757(m, l2, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if l < 0 {
		goto j
	}
	n = l >> 5
k:
	if n <= 0 {
		j = f
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn15639(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if o < 0 {
		goto l
	}
	p = o >> 5
m:
	i = p<<1 + 2
	m.StepsLeft = b - 1
	g = Fn15493(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	if i == 0 {
		j = g
		goto c
	}
	base.MemoryCopy(m, g, x, i)
	j = g
c:
	m.StepsLeft = b - 1
	B = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		k = j
		goto e
	}
a:
	m.StepsLeft = b
	return 0
j:
	n = w
	goto k
l:
	p = z
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	q = 1
	goto h
}
func Fn18900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, i, e, y, z, A, B, f, j, C, g, D, E int32
	var F, h, G, H, I, k, l, J, K, L, N, d, O, P, n, Q int32
	var o, p, R, S, T, q, U, r, s, V, W int32
	var X, Y, t, Z int64
	var aa, u float64
	_, _, _ = y, R, V
	v = m.G0
	c = v - 336
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto b
	}
	x = m.G0
	i = 16
	e = x - i
	m.G0 = e
	m.StepsLeft = b - 1
	y = Fn23514(m, e)
	a = m.M
	b = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + i
	t = 1000
	Z = base.I64_div_s(Y, t)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if z != 6 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if B == 6 {
		goto d
	}
	f = 0
e:
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn15498(m, f, 11519348, 43766676, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	h = j
	u = base.F64_convert_i64_s(X*t + Z)
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, h, u, 0, c+332, c+328, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = c - -64
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	if k == l {
		goto h
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 128
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+328))
	N = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	d = Fn18896(m, l0, L+N, 0, c, l4)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < P {
		goto c
	}
	n = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if o < n {
		goto j
	}
	p = o >> 5
k:
	m.StepsLeft = b - 1
	R = Fn15645(m, l2, d, n, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if T != 17 {
		goto c
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if r < q {
		goto l
	}
	s = r >> 5
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = s
c:
	m.StepsLeft = b - 1
	V = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 336
	m.StepsLeft = b
	return l2
d:
	f = A
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	g = Fn15498(m, f, 11519348, 43778004, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+244))
	m.StepsLeft = b - 1
	aa = Fn19195(m, g, l4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	u = aa
	goto g
h:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	goto i
j:
	p = Q
	goto k
l:
	s = U
	goto m
}
func Fn19065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, C, D, k, E, l int32
	var n, e, o, F, p, G, f, q, r, s, t, g, h, u, H, c int64
	var i, v, w, x, y, z, A, B, d int64
	m.StepsLeft = a - 1
	Fn15511(m, 0)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[141])) = 10208
	*(*int32)(unsafe.Add(b, _consts[142])) = 12277
	m.StepsLeft = a - 1
	j = Fn19006(m, 46125536, l0, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D <= 0 {
		goto c
	}
d:
	l = 0
e:
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
c:
	if j != 0 {
		l = j
		goto e
	}
	n = base.I64_extend_i32_s(l0)
	e = n*235 - 234
	o = 19
	if 0 <= e {
		goto f
	}
	p = 1
	G = base.I64_div_s(e+p, o)
	f = G - p
g:
	q = f*13753 + 12084
	r = 25920
	s = base.I64_div_s(q, r)
	t = q - s*r
	g = s + f*29
	h = base.I64_rem_s(g, int64(7))
	if base.B2i32(6 < uint64(h))|base.B2i32(int64(1)<<(uint(h)%64)&84 == 0) == 0 {
		goto h
	}
	c = g
	i = h
i:
	if base.B2i32(i != 1)|base.B2i32(t < 16405) == 0 {
		goto j
	}
	if base.B2i32(i != 0)|base.B2i32(t < 23270) != 0 {
		d = c
		goto b
	}
	z = 12
	A = base.I64_rem_s(base.I64_extend_i32_s(l0-1)*z+17, int64(19))
	if A < 0 {
		goto k
	}
	B = z
l:
	d = c + base.I64_extend_i32_u(base.B2i32(B <= A))
b:
	if uint64(d+2147483648) <= 4294967295 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	goto d
f:
	F = base.I64_div_s(e, o)
	f = F
	goto g
h:
	u = g + 1
	H = base.I64_rem_s(u, int64(7))
	c = u
	i = H
	goto i
j:
	v = 12
	w = base.I64_rem_s(n*v+17, int64(19))
	if w < 0 {
		goto n
	}
	x = v
o:
	if w < x {
		goto p
	}
	y = c
q:
	d = y
	goto b
n:
	x = -7
	goto o
p:
	y = c + 2
	goto q
k:
	B = -7
	goto l
m:
	k = base.I32_wrap_i64(d)
	m.StepsLeft = a - 1
	Fn19007(m, 46125536, l0, k, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
}
func Fn19085(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, z, b, A, h, i, k, l, j, n, o, B, p, C, D, d int32
	var E, F, e, G, H, I, J, q, r, K, s, t, u, v, L, w int32
	var x, N, f int32
	var y int64
	g = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < A {
		f = g
		goto a
	}
	h = l0 + 128
	i = g
	k = 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < l {
		goto d
	}
	j = i
e:
	n = k - 1
	if n != 0 {
		h = h + 4
		i = j
		k = n
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if j <= o {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if D <= 0 {
		goto g
	}
	d = C
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F <= 0 {
		goto i
	}
	e = E
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+228))
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, b+8, l0, l1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J <= 0 {
		goto l
	}
m:
	f = 0
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
d:
	j = l
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o <= 0 {
		goto n
	}
	p = B
o:
	f = p
	goto a
n:
	p = 1
	goto o
g:
	d = 1
	goto h
i:
	e = 1
	goto j
k:
	m.StepsLeft = c
	return 0
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = N
	goto a
l:
	q = b + 24
	r = d + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if 1^base.B2i32(r < d) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = base.I64_extend_i32_s(int32(60)) * base.I64_extend_i32_s(K)
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(y)
	if uint64(y-2147483648) < 18446744069414584320 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = b + 28
	u = e + s
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if base.B2i32(s < 0)^base.B2i32(u < e) != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = -2636 - L
	x = v + w
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	if base.B2i32(w < 0)^base.B2i32(x < v) == 0 {
		goto p
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto m
}
func Fn19090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, i, s, t, u, v, w, x, j, k, h, y, e int32
	var z, A, B, C, D, E, F, G, H, I, f, J, K, L, l, N int32
	var n, d int32
	var O, o, p float64
	g = 0
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g < q {
		d = g
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	i = Fn19006(m, r, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < t {
		d = g
		goto b
	}
	if i != 0 {
		d = i
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn19092(m, l0, l1-1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn19092(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	k = 1
	m.StepsLeft = a - 1
	h = Fn19087(m, c, base.F64_convert_i32_s(u+k), k, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn19087(m, c, base.F64_convert_i32_s(h+25), 1, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn19087(m, c, base.F64_convert_i32_s(w+1), 0, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < C {
		d = j
		goto b
	}
	O = *(*float64)(unsafe.Add(b, _consts[143]))
	o = base.F64_div(base.F64_convert_i32_s(A-h), O)
	if base.F64_ge(o, float64(0)) != 0 {
		goto d
	}
	p = float64(-0.5)
e:
	if base.I32_trunc_sat_f64_s(base.F64_add(o, p)) != 12 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn19093(m, c, h, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	H = Fn19087(m, c, base.F64_convert_i32_s(e+25), 1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
c:
	J = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < J {
		d = j
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn19007(m, K, l1, f, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	N = *(*int32)(unsafe.Add(b, uint32(l2)))
	if N <= l {
		goto h
	}
	n = l
i:
	d = n
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	p = float64(0.5)
	goto e
f:
	m.StepsLeft = a - 1
	F = Fn19093(m, c, e, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		f = e
		goto c
	}
	goto g
h:
	n = f
	goto i
}
func Fn19414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, z, A, B, i, C, j, D, k, e, E, f, l, n, F int32
	var o, G, H, p, I, q, J, r, K, s, g, L, h, t, u, N int32
	var v, O, P, w, Q, x, R, S, T, c int32
	d = 0
	m.StepsLeft = b - 1
	y = Fn19434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+472))
	if A != B {
		c = d
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+344)))
	if i&1 != 0 {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+344)))
	if j&1 != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	k = base.I32_extend16_s(i)
	if k < 0 {
		goto d
	}
	e = k >> 5
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	f = base.I32_extend16_s(j)
	if f < 0 {
		goto f
	}
	l = f >> 5
g:
	if e != l {
		c = d
		goto a
	}
	n = l0 + 340
	F = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	if f&2 != 0 {
		goto h
	}
	o = F
i:
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if H&2 != 0 {
		goto j
	}
	p = G
k:
	m.StepsLeft = b - 1
	I = Fn23700(m, p, o, e<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(I == 0) == 0 {
		c = d
		goto a
	}
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+408)))
	if q&1 != 0 {
		goto m
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+408)))
	if r&1 != 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	s = base.I32_extend16_s(q)
	if s < 0 {
		goto n
	}
	g = s >> 5
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+412))
	h = base.I32_extend16_s(r)
	if h < 0 {
		goto p
	}
	t = h >> 5
q:
	if g != t {
		c = d
		goto a
	}
	u = l0 + 404
	N = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if h&2 != 0 {
		goto r
	}
	v = N
s:
	O = *(*int32)(unsafe.Add(a, uint32(u)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if P&2 != 0 {
		goto t
	}
	w = O
u:
	m.StepsLeft = b - 1
	Q = Fn23700(m, w, v, g<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(Q == 0) == 0 {
		c = d
		goto a
	}
v:
	x = 476
	R = *(*int32)(unsafe.Add(a, uint32(l1+x)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l0+x)+32))
	m.StepsLeft = b - 1
	T = Fn23706(m, R, S)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(T == 0)
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+344)))
	if C&1 != 0 {
		goto l
	}
	c = d
	goto a
d:
	e = D
	goto e
f:
	l = E
	goto g
h:
	o = l1 + 346
	goto i
j:
	p = l0 + 346
	goto k
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+408)))
	if J&1 != 0 {
		goto v
	}
	c = d
	goto a
n:
	g = K
	goto o
p:
	t = L
	goto q
r:
	v = l1 + 410
	goto s
t:
	w = l0 + 410
	goto u
}
func Fn19594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, n, o, p, q, h, r, s, t, u, i, v, w, d int32
	var j, x, e, k, y, z, f, A, B, C, D, E, F, G int32
	var H float64
	g = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 44
	if p == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	r = Fn729(m, o, h, 8618617, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 24 <= uint32(t) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	j = d - 16
	m.StepsLeft = b - 1
	Fn16610(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = d - 12
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, float64, int32, int32) int32)(m, e, H, z, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[119])) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u == 8 {
		goto h
	}
	i = 3
i:
	m.StepsLeft = b - 1
	Fn698(m, i, 8742680, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	i = 2
	goto i
f:
	k = 0
	m.StepsLeft = b - 1
	Fn4521(m, k, 8553925, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn16618(m, j, 8768209)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn19612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, p, q, r, s, t, h, i, u, v, w, e, j, x int32
	var d, k, y, z, A, B, C, D, l, f, E, F, G, H, I, J int32
	var K, n int32
	var L float64
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	h = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 23
	if s == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	u = Fn729(m, r, i, 9009829, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	j = e - 16
	m.StepsLeft = b - 1
	Fn16610(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if d == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if z == 1 {
		goto f
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	f = e - 12
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+104))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, float64, int32) int32)(m, d, L, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[119])) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < J {
		goto g
	}
	if G != 0 {
		goto h
	}
	n = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = l0 + h
	goto d
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4521(m, k, 8553925, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto b
j:
	l = 3
	goto k
g:
	m.StepsLeft = b - 1
	Fn16618(m, j, 8735258)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	n = 3
	goto i
}
func Fn19677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, c, r, s, t, u, h, v, w, x, d, i, y, e, j int32
	var z, k, l, A, B, C, D, E, F, f, n, G, H, I, J, K int32
	var o, p, L, N int32
	_, _ = E, L
	g = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	if t == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	v = Fn729(m, s, h, 8849953, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	i = d - 32
	m.StepsLeft = b - 1
	Fn16610(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if e == 0 {
		goto e
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	l = c + 12
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+88))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn15613(m, l, C+4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d - 28
	m.StepsLeft = b - 1
	n = Fn16677(m, l, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[119])) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if K&64 != 0 {
		goto g
	}
	o = 262
h:
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b - 1
	L = Fn15607(m, c+12)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8538491, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn16618(m, i, 8918585)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = k
	goto i
g:
	o = 6
	goto h
}
func Fn19823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, d, u, v, w, g, x, y, z, A, h, B, C, e int32
	var D, i, E, j, k, F, G, H, I, l, J, K, n, L, o, N int32
	var O, f, P, p, Q, q, r, R, S, T, U, V, W int32
	_, _, _, _, _, _ = z, F, H, R, T, V
	s = m.G0
	c = s - 80
	m.G0 = c
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d&1 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < 0 {
		goto d
	}
	g = d >> 5
e:
	if g == 0 {
		goto b
	}
	x = d & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(x)
b:
	y = 38
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(y)
	m.StepsLeft = b - 1
	z = Fn15588(m, l1, c+78, 0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+52))
	m.StepsLeft = b - 1
	e = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if j < i {
		goto f
	}
	k = j >> 5
g:
	m.StepsLeft = b - 1
	F = Fn15645(m, l1, e, i, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn15588(m, l1, 43799080, 0, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 43799080
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	n = m.T0[K].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = c + 12
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	f = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, n, o, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if q < p {
		goto h
	}
	r = q >> 5
i:
	m.StepsLeft = b - 1
	R = Fn15645(m, l1, f, p, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn15588(m, l1, 43799086, 0, 2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43799086
	m.StepsLeft = b - 1
	V = Fn15607(m, o)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return l1
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if u&1 != 0 {
		goto j
	}
k:
	goto b
j:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(v)
	goto k
d:
	g = w
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	k = E
	goto g
h:
	r = Q
	goto i
}
func Fn20034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, h, i, f, x, c, y, j, k, z, A int32
	var d, B, l, C, n, e, D, g, E, o, F, p, G, H, I, J int32
	var q int32
	var K int64
	_, _ = G, I
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	i = h + 16
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = m.G0
	c = x - 160
	m.G0 = c
	if f <= -2 {
		goto c
	}
	if f < 0 {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	K = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	k = c + 96
	m.StepsLeft = b - 1
	Fn15609(m, k, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11519572
	m.StepsLeft = b - 1
	d = Fn20013(m, t, v, k, c+24, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C <= l {
		goto f
	}
	p = l
g:
	m.StepsLeft = b - 1
	G = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn15607(m, c+96)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = p
h:
	m.G0 = c + 160
	m.StepsLeft = b
	return q
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	q = 0
	goto h
d:
	m.StepsLeft = b - 1
	y = Fn23713(m, i)
	a = m.M
	b = m.StepsLeft
	j = y
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if e&17 != 0 {
		g = n
		goto b
	}
	if e&2 != 0 {
		g = d + 6
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = D
b:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 0 {
		goto i
	}
	o = e >> 5
j:
	m.StepsLeft = b - 1
	Fn15584(m, l1, l2, c+20, g, o, -1, l3)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = F
	goto g
i:
	o = E
	goto j
}
func Fn20103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, i, p, q, r, s, t, g, u, j, v, h, w int32
	var x, y, z, k, e, f, A, l, B, C, D int32
	_, _, _, _ = p, r, w, C
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	d = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b - 1
	r = Fn4595(m, d, 8744665, 5, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-16))))
	if t == 0 {
		goto d
	}
	g = l0 - 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0-15))))
	if u == 0 {
		h = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	h = g
b:
	m.StepsLeft = b - 1
	w = Fn4595(m, d, 8421766, 4, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y-4)))
	k = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	e = Fn23713(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if e != 0 {
		goto e
	}
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	C = Fn4595(m, d, 8686675, 4, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	m.StepsLeft = b - 1
	p = Fn4595(m, d, 8744665, 5, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	h = c
	goto b
e:
	base.MemoryCopy(m, l, k, e)
	goto f
}
func Fn20156(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, z, h, i, j, A, e, B, C, k, l, D, n, f int32
	var E, o, p, F, G, q, r, s, t, u, v, w, H, I, g, J int32
	var K, L, N, x, O int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn16610(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, e, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	q = e
	r = k
	s = 4
g:
	t = 9
	u = s
	v = q
	w = r
h:
	m.StepsLeft = b - 1
	Fn691(m, t, w, 0, u, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	J = Fn16818(m, g, n+16, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[119])) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = I
	goto b
e:
	j = 1
	m.StepsLeft = b - 1
	Fn690(m, j, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = j
	u = 0
	v = d
	w = d
	goto h
c:
	if i == 1 {
		g = 0
		goto b
	}
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto k
	}
	p = 2
	m.StepsLeft = b - 1
	F = Fn715(m, f, c+12, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
	q = f
	r = p
	s = 0
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	n = C
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = o
	goto b
i:
	x = 0
	m.StepsLeft = b - 1
	Fn16612(m, x, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn20608(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, c, k, x, l, y, h, z, A, n, o, B, p, q, r int32
	var s, C, t, g, D, u, E, i, F, d, G, H, e, f, I, v int32
	var J int32
	j = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != k {
		goto d
	}
	h = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, h, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		t = o
		goto c
	}
	p = h
	q = 9
	r = n
	s = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, q, r, 0, s, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	g = t + 16
	m.StepsLeft = b - 1
	D = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn20546(m, g, D)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if i != 0 {
		goto h
	}
i:
	d = 0
j:
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 9003032, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		p = j
		q = k
		r = j
		s = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	t = A
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn698(m, 1, 8598993, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	e = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = f + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(J)
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F != 0 {
		d = i
		goto j
	}
	goto i
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if G != 0 {
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, v, d, e)
	goto o
}
func Fn20715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, n, g, o, p, q, r, h, s, t, i, u, d, v int32
	var j, w, x, y, z, A, B, C, D, E, F, e, G, H, k, I int32
	var J, K, L, N int32
	_, _, _ = p, y, K
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	f = l1 - 20
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	g = l2
f:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	p = Fn131(m, l1, o, f, 8456494, 9, 0, 2, g, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1-28))))
	if r != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
	if t != 0 {
		goto h
	}
i:
	d = l1 - 56
	if l2 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	j = Fn20708(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1-40)))
	if j == x {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn4602(m, j, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	g = c
	goto f
a:
	m.StepsLeft = a
	return
g:
	h = 0
	m.StepsLeft = a - 1
	Fn4521(m, h, 8753829, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = u + 1
	goto i
l:
	m.StepsLeft = a - 1
	A = Fn20709(m, c, d, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto m
	}
	m.StepsLeft = a - 1
	e = Fn20708(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1-40)))
	if e == H {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	K = Fn4604(m, e, J, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if v != 1 {
		goto l
	}
	goto k
m:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(b, uint32(C)+4))
	m.StepsLeft = a - 1
	Fn4522(m, D, l2, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn20710(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn4589(m, e, k, l3)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, f, J, K, L, g, N, O, P, h, Q, R int32
	var S, i, T, U, V, q, l, W, r, s, t, u, X, v, Y, Z int32
	var w, n, aa, d, e, x, ab, o, y, z, ac, A, ad, B, C, j int32
	var k, D, p, E int32
	var ae, af int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5030(m, (F-int32(uint32(G^-1)>>30)&1)<<4+136)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	if l1 != 0 {
		goto d
	}
e:
	l = c + 88
	m.StepsLeft = b - 1
	Fn4407(m, l, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == r {
		goto b
	}
	t = c + 120
	u = s << 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if X&2 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if v == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+v)))
	w = Z
f:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto g
	}
	j = n
	k = t
	D = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	p = 16
	E = D - p
	if E != 0 {
		j = j + p
		k = k + p
		D = E
		goto h
	}
b:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
d:
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	m.StepsLeft = b - 1
	f = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(K)
	L = 8316
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b - 1
	g = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(O)
	P = 8224
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	m.StepsLeft = b - 1
	h = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(R)
	S = 11644
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	m.StepsLeft = b - 1
	i = Fn5005(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(U)
	V = 11612
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	goto e
c:
	w = l0 + 32
	goto f
g:
	d = n
	e = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	ab = *(*int32)(unsafe.Add(a, uint32(d+x)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if z&65280 != 0 {
		goto j
	}
k:
	A = 12
	ad = *(*int32)(unsafe.Add(a, uint32(d+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = ad
	B = 16
	C = d + B
	if C != n+u {
		d = C
		e = e + B
		goto i
	}
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	goto k
}
func Fn20928(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, d, p, q, r, s, i, t, j, u, v, k, w, e, x int32
	var y, z, A, l, B, g, h, C, D, E, F, G, H, I, J, K int32
	var n, L, f, N, O int32
	_, _, _, _ = x, C, J, N
	o = m.G0
	c = o - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	q = Fn728(m, p, 8621711, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if s == 0 {
		goto d
	}
	j = d - 4120
	u = *(*int32)(unsafe.Add(b, uint32(j)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if v < u {
		goto e
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if A <= z {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(l)+16))
	g = c + 32
	h = 0
	m.StepsLeft = a - 1
	C = Fn131(m, l, B, d-4108, 8744665, 5, g, h, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn4737(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(b, uint32(n)+16))
	f = 0
	m.StepsLeft = a - 1
	N = Fn131(m, n, L, d-4112, 8421825, 4, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	i = 0
	m.StepsLeft = a - 1
	Fn4521(m, i, 8746109, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(k)+16))
	e = 0
	m.StepsLeft = a - 1
	x = Fn131(m, k, w, d-4116, 8738455, 6, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
f:
	H = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = H
	I = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	J = Fn545(m, I, 0, 8708095, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20931(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, h, t, k, u, c, v, w, g, i, l, n, e, f int32
	var x, o, y, d, z, A, p, B, C, q, D int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = j - 4152
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn20918(m, j-4168)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= uint32(i) {
		d = g
		goto b
	}
	n = i + 1
	e = l - n
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(y)
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4521(m, k, 8746109, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	p = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	if c == 0 {
		goto c
	}
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = w
	goto b
g:
	base.MemoryCopy(m, o, g+n+16, e)
	goto h
j:
	p = 6
	goto k
}
func Fn20935(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, c, n, x, y, z, i, A, o, B, d, C, j, e, p int32
	var q, f, r, k, D, E, s, F, t, G, g, h, H, I, u, J int32
	var K, v int32
	l = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	y = Fn728(m, x, 8464168, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	i = n - 4152
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn20918(m, n-4168)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = G
	h = t + 16
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn1611(m, h, g, H, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if K&64 != 0 {
		goto f
	}
	v = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = 0
	m.StepsLeft = b - 1
	Fn4521(m, o, 8746109, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = base.B2i32(e != 0) & base.B2i32(uint32(e) < uint32(p))
	if q != 0 {
		goto h
	}
	f = j + 16
i:
	if q != 0 {
		goto j
	}
	r = 0
k:
	k = p + r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		g = k
		h = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		g = k
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = k
	h = f
	goto b
h:
	f = j + e + 17
	goto i
j:
	r = e ^ -1
	goto k
f:
	v = 6
	goto g
}
func Fn21008(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, b, e, l, n, o, f, p, q, r, g, h, s, t, u int32
	var i, v, j, w, x, y int32
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	n = Fn728(m, l, 8824307, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto c
	}
	g = 44
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h != 0 {
		goto e
	}
	i = 34
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	j = Fn3153(m, v, 3)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == -500 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e-4056))) = j
	*(*uint8)(unsafe.Add(a, uint32(e-4059))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e-4060))) = uint8(g)
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 1 {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		g = r
		goto d
	}
	m.StepsLeft = c - 1
	Fn698(m, 1, 8541668, 0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 1 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		i = u
		goto f
	}
	m.StepsLeft = c - 1
	Fn698(m, 2, 8541668, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e-4052))) = uint8(y)
	goto h
}
func Fn21047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, j, C, k, D, l, n, E, o, p, q, r, F, G, f int32
	var H, I, J, g, s, t, K, u, v, L, d, N, O, w, P, Q int32
	var h, x, y, z, R, i, A, S, e, T int32
	var U int64
	_ = P
	B = m.G0
	c = B - 16
	m.G0 = c
	j = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != j {
		goto e
	}
	n = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	o = 1
	p = n
	q = 9
	r = 18
g:
	m.StepsLeft = b - 1
	Fn691(m, q, o, 0, r, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G + -64
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	I = Fn21041(m, c+8, f, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto h
	}
	g = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	u = Fn4626(m, f, K)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = u
j:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	d = L
k:
	m.StepsLeft = b - 1
	Fn21043(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	h = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x&65280 == 0 {
		e = h
		goto d
	}
	if x&255 == 10 {
		goto m
	}
	i = h
n:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
	e = i
d:
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	goto b
e:
	k = 1
	m.StepsLeft = b - 1
	Fn690(m, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	d = 0
	goto k
i:
	m.StepsLeft = b - 1
	t = Fn4554(m, f, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		v = t
		goto j
	}
	goto c
l:
	O = *(*int32)(unsafe.Add(a, _consts[147]))
	w = 0
	m.StepsLeft = b - 1
	P = Fn545(m, O, w, 8735732, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if R == 0 {
		e = z
		goto d
	}
	i = z
	goto n
}
func Fn21077(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, i, Z, aa, j, ab, ac, c, k, O, l, ad, x, n, ae, af int32
	var y, o, ag, ah, p, z, A, e, B, ai, P, q, C, aj, ak, r int32
	var D, al, am, s, Q, t, an, E, ao, d, ap, R, aq, ar, u, as int32
	var at, S, au, av, aw, T, ax, U, f, g, F, ay, V, v, G, az int32
	var aA, w, H, aB, aC, h, I, J, W, aD, aE, K, L, X, aF, aG int32
	var N int32
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Z != 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(b, uint32(j-40)))
	if ab == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(b, uint32(j-12)))
	c = j + -64
	k = j - 16
	O = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ad&4 != 0 {
		goto p
	}
	y = 8
	o = O
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == l {
		p = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag+y))))
	if ah != 0 {
		goto r
	}
	y = y + 24
	o = o + 1
	goto q
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
s:
	z = ac & 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(e) < uint32(A) {
		goto u
	}
	B = e
v:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = ai & 4
	if P != 0 {
		goto w
	}
	r = e
	D = e*24 + 8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == B {
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al+D))))
	if am != 0 {
		s = r
		goto g
	}
	r = r + 1
	D = D + 24
	goto x
a:
	*(*int32)(unsafe.Add(b, uint32(k))) = p
	goto s
p:
	x = 8
	n = O
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == l {
		p = l
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+x))))
	if af == 0 {
		x = x + 16
		n = n + 1
		goto y
	}
	p = n
	goto a
r:
	p = o
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = z | 2
	goto b
e:
	if t != 0 {
		goto A
	}
	E = 0
B:
	if E == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(b, _consts[45]))
	if ao != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(b, uint32(E)))
	ap = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ap + 1
	R = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(b, uint32(R)+244))
	ar = *(*int32)(unsafe.Add(b, uint32(aq)+4))
	u = 0
	m.StepsLeft = a - 1
	Fn3256(m, ar, d, R, i, u, u, u, u)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(b, uint32(d)))
	S = at - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = S
	if S == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if av&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4681(m, d)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
i:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if T == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn4698(m, i)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	U = base.B2i32(T == 3)
E:
	if U != z {
		goto F
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(g) < uint32(f) {
		goto G
	}
	F = g
H:
	ay = *(*int32)(unsafe.Add(b, uint32(c)+8))
	V = ay & 4
	if V != 0 {
		goto I
	}
	w = g
	H = g*24 + 8
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == F {
		goto f
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB+H))))
	if aC != 0 {
		h = w
		goto j
	}
	w = w + 1
	H = H + 24
	goto J
u:
	B = A
	goto v
d:
	t = 0
	goto e
g:
	if uint32(A) <= uint32(s) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if P != 0 {
		goto K
	}
	t = Q + s*24
	goto e
w:
	q = e
	C = e<<4 | 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == B {
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+C))))
	if ak != 0 {
		s = q
		goto g
	}
	q = q + 1
	C = C + 16
	goto L
K:
	t = Q + s<<4
	goto e
A:
	an = *(*int32)(unsafe.Add(b, uint32(t)))
	E = an
	goto B
h:
	goto z
C:
	m.StepsLeft = a - 1
	Fn4420(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	goto i
D:
	U = 0
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = z ^ 3
	goto b
k:
	goto t
G:
	F = f
	goto H
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if V != 0 {
		goto M
	}
	K = h
	L = h*24 + 32
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == f-1 {
		goto l
	}
	X = K + 1
	aF = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+L))))
	if aG == 0 {
		K = X
		L = L + 24
		goto N
	}
	N = X
m:
	*(*int32)(unsafe.Add(b, uint32(k))) = N
	goto k
I:
	v = g
	G = g<<4 | 8
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == F {
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az+G))))
	if aA != 0 {
		h = v
		goto j
	}
	v = v + 1
	G = G + 16
	goto O
l:
	N = f
	goto m
M:
	I = h
	J = h<<4 + 24
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == f-1 {
		goto l
	}
	W = I + 1
	aD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+J))))
	if aE == 0 {
		I = W
		J = J + 16
		goto P
	}
	N = W
	goto m
}
func Fn21125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, s, t, i, u, v, f, w, g int32
	var x, y, z, A, B, C, D, e, h, E, F, j, G, H, I, k int32
	var J, K, L int32
	_ = G
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-24)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(r) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	g = Fn4559(m, w+2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4622(m, g, f, 303)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	Fn20704(m, A, 8496397, 5, g, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	e = q
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	Fn20704(m, K, 8425477, 6, g, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	s = Fn4432(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = e + 8
	m.StepsLeft = b - 1
	G = Fn4604(m, F, h, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if I != 0 {
		goto h
	}
i:
	e = E
	h = h + 1
	goto e
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	goto i
}
func Fn21331(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, d, t, h, u, v, c, f, w, x, i, y, z, A, B int32
	var C, j, e, D, k, E, F, G, H, I, J, K, L, l, N, O int32
	var P, n, o, p, q, r, Q int32
	g = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(v-8)))
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	i = 1
	m.StepsLeft = b - 1
	y = Fn715(m, f, d+12, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		o = f
		p = 9
		q = i
		goto b
	}
g:
	A = int32(*(*uint16)(unsafe.Add(a, _consts[149])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if C != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if H == 0 {
		goto j
	}
	l = 2
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	O = Fn21319(m, c, N, l0 - -64, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto k
	}
	n = l
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	r = 0
	m.StepsLeft = b - 1
	Fn691(m, p, q, r, r, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
e:
	h = 2
	m.StepsLeft = b - 1
	Fn690(m, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		o = g
		p = 1
		q = g
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	goto g
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	e = *(*int32)(unsafe.Add(a, uint32(c)+92))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == j {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto i
m:
	m.StepsLeft = b - 1
	Fn4420(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8745845, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
k:
	n = 3
	goto l
}
func Fn21412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _ = f, k, z, B
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if e == 2 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if i == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	k = Fn21410(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b
	return F & G
f:
	m.StepsLeft = b - 1
	f = Fn21471(m, l0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if j == 0 {
		goto l
	}
	goto i
j:
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(o) <= uint32(d) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(p) <= uint32(d) {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(r) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto k
d:
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	if v != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto b
n:
	w = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 46129364
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = A - x
	B = 46129400
	C = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = C - 1
	goto o
}
func Fn21481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f int64
	var c, i, l, n, o, p, q, r, s, t, d, u, v, w, x, g int32
	var h, y, z, A, B, e, j, C, k, D, E, F, G, H int32
	_, _, _ = v, z, G
	f = base.I64_extend_i32_s(l2)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l3 - 1
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn21482(m, c, l1, f, l4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	if d != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&2 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if y == g {
		e = h
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn21484(m, c, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = B
c:
	if e&18 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&1024 != 0 {
		goto h
	}
	k = j
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if k <= E {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = Fn21418(m, F, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	s = Fn21418(m, c, l1, f, l3, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto b
k:
	m.StepsLeft = b - 1
	o = Fn21482(m, c, l1, f, l4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = q | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(r)
	d = o
	goto b
e:
	if i == 15 {
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return
f:
	if d == 18 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn21418(m, u, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(g)
	e = h
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	k = C + j
	goto i
}
func Fn21485(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, q, r, s, t, u, c, i, v, j, k, w, x int32
	var y, l, z, A, B, n, o, C, D, E, F, G int32
	var d, p int64
	_ = s
	e = 0
	f = l4 - 1
	if base.B2i32(f == e)|base.B2i32(f == 15) == e {
		goto d
	}
	d = l2
	h = l4
e:
	if 2147483648 <= uint64(d) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn21481(m, l0, l1, base.I32_wrap_i64(d), h, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&25090 != 2 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if v != 1 {
		goto a
	}
	if i&4096 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C <= o {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+o))) = uint8(E)
c:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	G = F | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(G)
a:
	m.StepsLeft = b
	return
d:
	if l4 == 4 {
		goto h
	}
	g = l4
i:
	d = l2 & -2
	h = g
	goto e
h:
	g = 2
	goto i
f:
	if uint32(l3-1) <= 4294967293 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	s = Fn21418(m, r, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 14116 {
		goto l
	}
	n = j
m:
	if n == 14117 {
		goto c
	}
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto n
	}
	p = 0
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint64(base.I64_extend_i32_s(l+1)) <= uint64(p) {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n = B
	goto m
n:
	w = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = base.I64_extend_i32_s(x)
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l))) = uint8(A)
	goto c
}
func Fn21489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, e, f, g, n, o, h, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_, _, _ = r, y, A
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	switch i {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn21418(m, q, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	if base.B2i32(l1 == 44642384)|base.B2i32(l2 != 2) == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == e {
		goto h
	}
	m.StepsLeft = b - 1
	Fn21481(m, l0, g, f, 16, 14118)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto b
g:
	d = 0
	m.StepsLeft = b - 1
	Fn21481(m, l0, 9059171, d, 16, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21373(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn21481(m, l0, g, f, 1, -1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn21373(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	if u != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
i:
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 46129364
	z = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = z - w
	A = 46129400
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = B - 1
	goto j
}
func Fn21592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, w, x, e, i, j, k, l, n, y, z, A, o, p int32
	var B, C, D, E, F, G, H, I, J, K, L, N, q, f, r, s int32
	var t, u, O, P, Q, v, R, S, T, g int32
	_ = I
	h = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	x = Fn23519(m, w)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if C&8 == 0 {
		g = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, _consts[156]))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, D, d+-4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	I = Fn23519(m, H)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	K = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	if r == 0 {
		goto e
	}
	t = r
f:
	if uint32(f) <= 76 {
		goto g
	}
	u = 0
h:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[44]))))
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	Q = Fn23601(m, O+44714472, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = Q
	if q != 0 {
		goto i
	}
	v = 9059171
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8674013
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 45866
	m.StepsLeft = b - 1
	Fn21352(m, 4106, 8523158, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	T = S & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(T)
	g = h
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return g
d:
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	if j == 0 {
		goto k
	}
	l = j
l:
	if uint32(e) <= 76 {
		goto m
	}
	n = 0
n:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[44]))))
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	A = Fn23601(m, y+44714472, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = A
	if i != 0 {
		goto o
	}
	o = 9059171
p:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8791603
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 45852
	p = 1034
	m.StepsLeft = b - 1
	Fn21352(m, p, 8523158, d+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = p
	goto b
k:
	k = 62910020
	*(*int32)(unsafe.Add(a, _consts[43])) = k
	l = k
	goto l
m:
	n = e
	goto n
o:
	o = i
	goto p
a:
	m.StepsLeft = b
	return 0
e:
	s = 62910020
	*(*int32)(unsafe.Add(a, _consts[43])) = s
	t = s
	goto f
g:
	u = f
	goto h
i:
	v = q
	goto j
}
func Fn21655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, i, p, j, q, f, c, r, s, t, k, e, u, v, g int32
	var w, x, y, l, z, n, h int32
	o = m.G0
	d = o - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+220))
	m.StepsLeft = b - 1
	j = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, d+12, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = j
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	if l1 == 1 {
		goto e
	}
	k = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(k)
	e = f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if 2 <= u {
		goto h
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	h = n
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	e = s
	goto g
e:
	k = 100
	goto f
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if v&32 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn21408(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 76627
	*(*int32)(unsafe.Add(a, uint32(d))) = 8571027
	l = 11
	m.StepsLeft = b - 1
	Fn21352(m, l, 8808890, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = l
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = x - 1
	goto j
}
func Fn21723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, j, c, k, u, v, g, w, l, n, e, o, x, y, h int32
	var z, i, p, A, q, r, B, s, C, D, E, F, f int32
	t = m.G0
	d = t - 16
	m.G0 = d
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) <= uint32(j) {
		goto b
	}
	g = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+112)) = l3
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l4)+68)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l4)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l0
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto d
	}
	q = j
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = r
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	if l2 != 0 {
		goto f
	}
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(F)
	f = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
b:
	if l1 != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+48))
		g = base.B2i32(v != 0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 78884
	*(*int32)(unsafe.Add(a, uint32(d))) = 8571027
	k = 11
	m.StepsLeft = b - 1
	Fn21352(m, k, 8808890, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = k
		goto a
	}
g:
	m.StepsLeft = b
	return 0
d:
	e = n
	o = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if g == x {
		goto i
	}
	i = o
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != 0 {
		e = p
		o = i
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = i | 1
	r = A
	goto e
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	h = 32
	z = y | h
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(h)
	i = h
	goto j
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(q)
	C = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if C != 0 {
		f = s
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn21724(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	f = D
	goto a
}
func Fn21803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, d, r, f, s, g, e, c, h, t, u, i, j, k, l, n int32
	var o, p, v int32
	q = m.G0
	d = q - 16
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if r == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4746794007244308480
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 20
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4626322717216342016
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = k + j<<3
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l-4))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l-8))) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto a
	}
	p = k + o<<3
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(p-4))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(p-8))) = 2
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	e = 0
	c = s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h < g {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if t != 2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+8+(h-g)<<2))) = e + 1
b:
	i = e + 1
	if f != i {
		e = i
		c = c + 12
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto e
	}
	goto d
g:
	m.StepsLeft = b
	return 19
}
func Fn21806(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _, _, _, _, _, _ = f, l, o, w, y, G, I
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn21409(m, e)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	if C != 0 {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	h = *(*int32)(unsafe.Add(a, _consts[151]))
	if h != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
h:
	i = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 46129364
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = n - j
	o = 46129400
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = p - 1
	goto i
d:
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	if s != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
j:
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 46129364
	x = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = x - u
	y = 46129400
	z = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = z - 1
	goto k
f:
	D = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 46129364
	H = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = H - E
	I = 46129400
	J = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = J - 1
	goto g
}
func Fn21892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, d, i, j, k, l, f, g, n, o, p, c, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _ = B, D
	if l2 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn22018(m, l0, l1, h, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = l * 48
	if f != 0 {
		goto f
	}
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	p = n | o&64
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(p)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(q) <= uint32(l2) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(r) <= uint32(l2) {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l2) < uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l2
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return l1
a:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn21758(m, j, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return l1
f:
	g = 8
	base.MemoryCopy(m, d+e*48+g, l2+g, f)
	goto g
b:
	x = *(*int32)(unsafe.Add(a, _consts[151]))
	if x != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return d
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if v == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return d
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l2
	m.StepsLeft = b
	return d
i:
	y = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 46129364
	C = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = C - z
	D = 46129400
	E = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = E - 1
	goto j
}
func Fn21902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, c, w, x, y, z int32
	var e int64
	_ = k
	h = m.G0
	f = h - 16
	m.G0 = f
	if l2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	k = Fn21969(m, l0, 14163, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn21535(m, d, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if n&1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if p == 167 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8987622, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21535(m, d, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto g
	}
	goto f
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if t < s {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn21377(m, d, 52)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	y = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(y)
	z = 146
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto a
h:
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8672703, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21535(m, d, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn21535(m, d, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, q, e, i, r, b, s, j, t, u, v, k, w, x, l, y int32
	var n, g, z, o, A, p, B, C, f int32
	var d int64
	h = l2
	q = m.G0
	e = q - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 177 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = y + h<<4 + 8
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(z) {
		goto e
	}
	if g != 0 {
		o = g
		goto c
	}
f:
	f = 0
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 0
	m.StepsLeft = c - 1
	B = Fn21947(m, A, o, p, p)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = B
	goto a
d:
	if i != 139 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn21377(m, r, 52)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(t)
	u = 178
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if k <= j {
		goto h
	}
	l = 131072
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	f = b
	goto a
g:
	o = l1
	goto c
b:
	m.StepsLeft = c
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	m.StepsLeft = c - 1
	Fn21414(m, l0, 8976897, e)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = x | 131072
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	f = g
	goto a
}
func Fn22055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, i, p, q, r, f, s, t, u, v, j, c, w, k, g int32
	var x, y, d, z, A, B, C, D, E, F, G, l, n, h int32
	_ = A
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if o&8 == e {
		h = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if p&4 != 0 {
		h = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<4)+12))
	f = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if f == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if s&128 != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if t == 1 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f)+34)))
	if u == 2 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 523
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v + 1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return h
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j != 0 {
		goto e
	}
	c = l0
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if w&2 == 0 {
		goto g
	}
h:
	k = c + 196
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x != l2 {
		k = g
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b
	return y
e:
	c = j
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	goto h
j:
	m.StepsLeft = b - 1
	d = Fn21377(m, i, 16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn21969(m, c, 14172, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+83)))
	if D != 0 {
		h = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	G = F | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = d
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	n = l + 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	h = n
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn22087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, d, g, k, q, r, e, h, l, s, t, f, i, n int32
	var u, v, w, j int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+28)))
	if p&128 != 0 {
		goto f
	}
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+l2))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[158]))))
	if g == k {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[159]))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[159]))))
	if q == r {
		goto b
	}
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e+l2))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[160]))))
	if h == l {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[159]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[159]))))
	if s == t {
		goto c
	}
	f = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f+l2))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[161]))))
	if i == n {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[159]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[159]))))
	if u == v {
		goto d
	}
	j = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
f:
	j = 0
	goto e
b:
	d = d + 1
	goto g
a:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	m.StepsLeft = a - 1
	Fn21414(m, l0, 8519529, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto m
	}
	j = 1
	goto e
h:
	if g == 0 {
		goto a
	}
	goto b
c:
	e = e + 1
	goto i
j:
	if h == 0 {
		goto a
	}
	goto c
d:
	f = f + 1
	goto k
l:
	if i == 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = a
	return 0
}
func Fn22195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, g, d, j, k, h, l, c, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, e int32
	_, _ = y, A
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	if l2 <= i {
		e = 0
		goto c
	}
	f = 7
	g = (l2 + f) & -8
	m.StepsLeft = b - 1
	d = Fn21377(m, l0, base.I64_extend_i32_u(g<<2))
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d == 0 {
		e = f
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	h = k << 2
	if h != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c == l1+60 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(n) <= uint32(c) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(o) <= uint32(c) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
a:
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	e = 0
c:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, d, l, h)
	goto g
d:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	if u != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn21357(m, l0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto a
i:
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 46129364
	z = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = z - w
	A = 46129400
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = B - 1
	goto j
}
func Fn22225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, v, w, x, d, i, j, k, c, y, z, e, A, l int32
	var f, B, C, n, o, D, E, F, g, p, G, H, I, q, J, r int32
	var K, L, N, s, O int32
	_ = L
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto d
	}
	d = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i != 0 {
		goto f
	}
	j = l0
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if k != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	D = Fn22224(m, l0, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = -1
	g = D
j:
	if g == 0 {
		goto b
	}
	p = g
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G != 0 {
		goto l
	}
	q = 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	L = Fn21925(m, d, 49, l3, l5, r, K, -4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if s <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*uint16)(unsafe.Add(a, uint32(O+s*20-18))) = uint16(base.B2i32(q == 0))
b:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	w = Fn21516(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto e
n:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	v = u | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(v)
	goto o
a:
	m.StepsLeft = b
	return
f:
	j = i
	goto g
h:
	c = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != l1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != l4 {
		goto c
	}
	if l0 == 0 {
		p = c
		goto k
	}
	e = l0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if A == l1 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if n != 0 {
		e = n
		goto q
	}
	g = c
	goto j
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o != 0 {
		c = o
		goto p
	}
	goto i
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l != 0 {
		goto t
	}
	f = l0
u:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	C = B | 2
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(C)
	goto s
t:
	f = l
	goto u
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+33)))
	q = I & 32
	goto m
}
func Fn22403(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, c, j, k, l, n, o, p, e, q, r, f, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, g, I int32
	_, _, _, _, _, _ = l, o, q, w, C, E
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[162]))
	if uint32(c) < uint32(j) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(k) <= uint32(c) {
		goto b
	}
	l = 46129728
	n = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	o = 46129368
	p = *(*int32)(unsafe.Add(a, _consts[165]))
	e = 1
	*(*int32)(unsafe.Add(a, _consts[165])) = p - e
	q = 46129732
	r = *(*int32)(unsafe.Add(a, _consts[166]))
	f = r + e
	*(*int32)(unsafe.Add(a, _consts[166])) = f
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[168])) = base.B2i32(f < s)
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I - 1
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	goto a
b:
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = 46129372
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = x - u
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	if y != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = 46129364
	D = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = D - A
	E = 46129400
	F = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = F - 1
	goto f
}
func Fn22635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, u, v, w, e, x, y, k, z, i, A, B, f, C int32
	var D, l, j, E, n, o, h, F, g, G, H, p, q, r, I, c int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l5 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	t = Fn23721(m, l0, 8552637)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn22655(m, l0, l1, l2, base.B2i32(t == 0), l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = 0
		goto a
	}
	if l5 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == 0 {
		goto c
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto e
b:
	m.StepsLeft = b
	return 0
c:
	e = -1
	m.StepsLeft = b - 1
	x = Fn1445(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn3211(m, l0, 8797458, 18, d+12, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if k == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto g
	}
	n = l1
	o = l0
h:
	m.StepsLeft = b - 1
	h = Fn22659(m, k, o, n, l2, l4, l5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if G&64 != 0 {
		c = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		c = h
		goto a
	}
	q = g
	r = h
i:
	m.StepsLeft = b - 1
	Fn4982(m, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = r
	goto a
f:
	i = 0
	if base.B2i32(l3&8 == i)|base.B2i32(l5 == i) == i {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		c = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		q = f
		r = e
		goto i
	}
	c = e
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = b - 1
	A = Fn4496(m, l5, 0, 9003682, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto k
g:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = E
	o = j + 16
	goto h
}
func Fn22661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, H, t, u, k, g, l, h, n, v, I, J, o, w, x int32
	var y, p, q, K, L, N, z, A, i, r, O, P, B, j, Q, s int32
	var C, f, d, R, D, E, F, S, T, U, V, e int32
	G = m.G0
	c = G - 16
	m.G0 = c
	if l5 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	H = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if H != l1 {
		e = 0
		goto a
	}
	t = 8961338
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 0 {
		goto g
	}
	y = t
h:
	p = y
	q = 0
c:
	m.StepsLeft = a - 1
	K = Fn23599(m, q)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	N = Fn23599(m, L)
	b = m.M
	a = m.StepsLeft
	z = K - N
	if z != 0 {
		goto i
	}
	A = 7
j:
	i = l0 + A
	if z != 0 {
		goto k
	}
	r = l1 - 7
l:
	m.StepsLeft = a - 1
	O = Fn22654(m, i, r, c+12, c+8, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if O != -1 {
		s = B
		goto d
	}
	if B == -1 {
		s = 0
		goto d
	}
	j = 0
	if l5 == j {
		e = j
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Q != 0 {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = i
	e = j
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
e:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 0
	goto f
g:
	k = l0 + 1
	g = t
	l = 6
	h = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = 0
	if base.B2i32(n == v)|base.B2i32(l == v) != 0 {
		p = g
		q = h
		goto c
	}
	if h != n {
		goto n
	}
o:
	o = 1
	w = g + o
	x = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x != 0 {
		k = k + o
		g = w
		l = l - o
		h = x
		goto m
	}
	y = w
	goto h
n:
	m.StepsLeft = a - 1
	I = Fn23599(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn23599(m, n)
	b = m.M
	a = m.StepsLeft
	if I != J {
		p = g
		q = h
		goto c
	}
	goto o
i:
	A = 0
	goto j
k:
	r = l1
	goto l
b:
	m.StepsLeft = a
	return 0
d:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = C - i + s
	m.StepsLeft = a - 1
	d = Fn5030(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	D = d + 16
	if f != 0 {
		goto p
	}
q:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(f+D))) = uint8(E)
	if l2 == E {
		e = d
		goto a
	}
	F = s + C
	S = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if S != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(b, _consts[170]))
	*(*int32)(unsafe.Add(b, uint32(l2))) = V
	e = d
	goto a
p:
	base.MemoryCopy(m, D, i, f)
	goto q
r:
	m.StepsLeft = a - 1
	T = Fn22660(m, F, r-f, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = T
	e = d
	goto a
}
func Fn22818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, e, i, x, y, d, l, z, n, o, A, B, j int32
	var C, D, E, F, k, f, p, G, g, h, H, q, r, s, I, J int32
	var K, L, N, O, P, Q, t int32
	_ = P
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = w
	i = v * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&4 != 0 {
		goto h
	}
i:
	if l1 == base.B2i32(l&16 == 0) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&16 != 0 {
		goto j
	}
	if o&512 != 0 {
		k = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+32))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	k = E + (F-32)&-16
d:
	f = k
k:
	if f == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p == 0 {
		goto a
	}
	if p == 10 {
		goto l
	}
	g = f
m:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if q&65280 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&15 != 8 {
		goto n
	}
	s = 0
o:
	if s == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4702(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K == 11 {
		goto q
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	P = Fn4588(m, O, y, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	t = 24
	e = e + t
	i = i - t
	goto g
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	goto r
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z != l0 {
		goto a
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(n)+36))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A + B<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 12 {
		k = j
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	f = D
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	g = G + 8
	goto m
n:
	s = r & 128
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto e
b:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	L = Fn3252(m, c, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn22923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, N, v, O, e, c, P, i, f, Q, w, x, j, k, y int32
	var z, R, S, A, g, B, h, C, T, l, U, D, E, V, W, F int32
	var X, Y, n, G, Z, o, p, q, r, s, aa, H, I, J, K, ab int32
	var ac, L, t int32
	d = 0
	u = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != u {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[171]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto h
	}
	n = c
i:
	G = 1
	if n == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = G
	q = e
	r = Z + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn691(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if I == 0 {
		t = H
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if J == 0 {
		t = H
		goto e
	}
	K = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l-8)))
	ac = *(*int32)(unsafe.Add(a, uint32(J+base.B2i32(ab != 1)<<(uint(K)%32))))
	if ac != 0 {
		goto l
	}
	L = K
m:
	t = L
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto d
g:
	v = 1
	m.StepsLeft = b - 1
	Fn690(m, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		o = u
		p = d
		q = d
		r = d
		s = 0
		goto b
	}
c:
	m.StepsLeft = b
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto n
	}
	A = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto a
	}
	if g != 0 {
		A = g
		goto o
	}
	h = B
a:
	C = h
p:
	if C == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	l = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	if E != 0 {
		goto r
	}
s:
	F = 0
	m.StepsLeft = b - 1
	Fn4521(m, F, 8459948, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = b
	return
q:
	Y = *(*int32)(unsafe.Add(a, _consts[171]))
	n = Y
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto t
	}
	x = w + 1
	j = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		h = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+j)))
	if S != c {
		x = k
		j = j + 4
		goto u
	}
	h = z
	goto a
t:
	C = 0
	goto p
r:
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	W = *(*int32)(unsafe.Add(a, _consts[172]))
	if V == W {
		goto d
	}
	goto s
j:
	o = 9
	p = G
	q = e
	r = d
	s = 18
	goto b
l:
	L = 3
	goto m
}
func Fn23108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, i, d, t, j, u, v, w, x, y, z, e, A, k, B, C int32
	var l, n, D, f, o, p, q, E, g, r, h, F, G, H, I, c int32
	s = m.G0
	i = 16
	d = s - i
	m.G0 = d
	if l5 != i {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if t&1 == 0 {
		goto d
	}
	j = 0
	m.StepsLeft = a - 1
	Fn4521(m, j, 8602812, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	v = *(*int32)(unsafe.Add(b, _consts[173]))
	if v == 2 {
		goto f
	}
	if l5 == 8 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	if x&1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn23052(m, 8439998)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn23054(m, 2, 8657604)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = -1
	goto a
e:
	z = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = l1 + 16
	m.StepsLeft = a - 1
	A = Fn23713(m, e)
	b = m.M
	a = m.StepsLeft
	if z != A {
		goto g
	}
	if base.B2i32(l5 != 32)&base.B2i32(l5 != 16) != 0 {
		goto c
	}
	l = 59
	m.StepsLeft = a - 1
	n = Fn23705(m, e, l)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if D == l {
		goto h
	}
	f = 0
i:
	if f != 0 {
		goto j
	}
	h = e
k:
	F = *(*int32)(unsafe.Add(b, _consts[176]))
	if F == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if G == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn1445(m, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		c = -1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	c = 0
	goto a
g:
	k = -1
	if l5 == 8 {
		c = k
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = B
	m.StepsLeft = a - 1
	Fn23443(m, 0, 2, 8498406, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = k
	goto a
h:
	f = n
	goto i
j:
	o = f + 1
	p = 59
	m.StepsLeft = a - 1
	q = Fn23705(m, o, p)
	b = m.M
	a = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if E == p {
		goto l
	}
	g = 0
m:
	if g != 0 {
		goto n
	}
	r = o
o:
	h = r
	goto k
l:
	g = q
	goto m
n:
	r = g + 1
	goto o
}
func Fn23133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, U, V, f, W, l, C, X, D, Y, E, Z, n, aa, d int32
	var ab, u, ac, v, w, x, F, ad, G, i, o, H, ae, I, af, J int32
	var ag, p, ah, ai, e, aj, y, ak, z, A, B, K, al, L, j, q int32
	var N, am, O, an, P, ao, r, ap, g, aq, s, Q, ar, R, as, S int32
	var at, t, au, k, T, av int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch U - 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
m:
	g = l1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if aq == 1 {
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(b, uint32(g)+24))
	g = au
	goto n
a:
	m.StepsLeft = a
	return 0
b:
	if l2 != 0 {
		goto q
	}
r:
	m.StepsLeft = a
	return k
k:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ai == 0 {
		goto m
	}
	e = l1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aj != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = ak + 16
	if y == z {
		goto t
	}
	if y == 0 {
		goto u
	}
	if z == 0 {
		goto v
	}
	A = y
	B = z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if K != al {
		goto x
	}
	L = 1
	if K != 0 {
		A = A + L
		B = B + L
		goto w
	}
	j = 1
c:
	if j == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if c == 0 {
		goto y
	}
	if q == 0 {
		goto z
	}
A:
	if h != 0 {
		goto B
	}
	O = 8
C:
	an = *(*int32)(unsafe.Add(b, uint32(q+O)))
	if c != 0 {
		goto D
	}
	P = 0
E:
	m.StepsLeft = a - 1
	ao = Fn5077(m, an, P)
	b = m.M
	a = m.StepsLeft
	if ao != 0 {
		r = 1
		goto e
	}
z:
	r = 0
e:
	if r != 0 {
		k = e
		goto b
	}
i:
	ap = *(*int32)(unsafe.Add(b, uint32(e)+24))
	e = ap
	goto s
l:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if V == 0 {
		goto F
	}
	d = l1
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ab != 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = ac + 16
	if u == v {
		goto H
	}
	if u == 0 {
		goto I
	}
	if v == 0 {
		goto J
	}
	w = u
	x = v
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if F != ad {
		goto L
	}
	G = 1
	if F != 0 {
		w = w + G
		x = x + G
		goto K
	}
	i = 1
d:
	if i == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if c == 0 {
		goto M
	}
	if o == 0 {
		goto N
	}
O:
	if h != 0 {
		goto P
	}
	I = 8
Q:
	af = *(*int32)(unsafe.Add(b, uint32(o+I)))
	if c != 0 {
		goto R
	}
	J = 0
S:
	m.StepsLeft = a - 1
	ag = Fn5077(m, af, J)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		p = 1
		goto f
	}
N:
	p = 0
f:
	if p != 0 {
		k = d
		goto b
	}
j:
	ah = *(*int32)(unsafe.Add(b, uint32(d)+24))
	d = ah
	goto G
F:
	f = l1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if W == 2 {
		goto U
	}
V:
	aa = *(*int32)(unsafe.Add(b, uint32(f)+24))
	f = aa
	goto T
U:
	l = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if c == 0 {
		goto W
	}
	if l == 0 {
		goto X
	}
Y:
	if h != 0 {
		goto Z
	}
	D = 8
aa:
	Y = *(*int32)(unsafe.Add(b, uint32(l+D)))
	if c != 0 {
		goto ab
	}
	E = 0
ac:
	m.StepsLeft = a - 1
	Z = Fn5077(m, Y, E)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		n = 1
		goto g
	}
X:
	n = 0
g:
	if n != 0 {
		k = f
		goto b
	}
	goto V
W:
	C = 1
	if l == 0 {
		n = C
		goto g
	}
	X = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if X != 0 {
		goto Y
	}
	n = C
	goto g
Z:
	D = 12
	goto aa
ab:
	E = c + 16
	goto ac
H:
	i = 1
	goto d
I:
	i = 0
	goto d
J:
	i = 0
	goto d
L:
	i = 0
	goto d
M:
	H = 1
	if o == 0 {
		p = H
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if ae != 0 {
		goto O
	}
	p = H
	goto f
P:
	I = 12
	goto Q
R:
	J = c + 16
	goto S
t:
	j = 1
	goto c
u:
	j = 0
	goto c
v:
	j = 0
	goto c
x:
	j = 0
	goto c
y:
	N = 1
	if q == 0 {
		r = N
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if am != 0 {
		goto A
	}
	r = N
	goto e
B:
	O = 12
	goto C
D:
	P = c + 16
	goto E
o:
	s = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if c == 0 {
		goto ad
	}
	if s == 0 {
		goto ae
	}
af:
	if h != 0 {
		goto ag
	}
	R = 8
ah:
	as = *(*int32)(unsafe.Add(b, uint32(s+R)))
	if c != 0 {
		goto ai
	}
	S = 0
aj:
	m.StepsLeft = a - 1
	at = Fn5077(m, as, S)
	b = m.M
	a = m.StepsLeft
	if at != 0 {
		t = 1
		goto h
	}
ae:
	t = 0
h:
	if t != 0 {
		k = g
		goto b
	}
	goto p
ad:
	Q = 1
	if s == 0 {
		t = Q
		goto h
	}
	ar = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if ar != 0 {
		goto af
	}
	t = Q
	goto h
ag:
	R = 12
	goto ah
ai:
	S = c + 16
	goto aj
q:
	T = 0
	m.StepsLeft = a - 1
	Fn23135(m, l0, k, l0+32, T, T, c, h)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		goto r
	}
	m.StepsLeft = a
	return 0
}
func Fn23232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, f, v, l, w, g, n, d, o, x, y, z, A, p, h int32
	var i, e, q, B, C, D, E, r, j, s, t, F, G, H, I, k int32
	u = m.G0
	b = u - 16
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	H = Fn5039(m, l1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = H
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	f = Fn23713(m, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5067(m, b, f)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto d
	}
e:
	g = f + l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	d = Fn23713(m, n)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn5067(m, b, d)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = z
	h = A
h:
	if d != 0 {
		goto i
	}
j:
	i = h + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	m.StepsLeft = c - 1
	e = Fn23713(m, l1)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	Fn5067(m, b, e)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = D
	j = E
m:
	if e != 0 {
		goto n
	}
o:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == s {
		k = s
		goto b
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(t+j+e))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	k = G
	goto b
a:
	m.StepsLeft = c
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, w+l, l2, f)
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d) < uint32(x-g) {
		p = o
		h = g
		goto h
	}
	goto g
i:
	base.MemoryCopy(m, p+h, n, d)
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) < uint32(B-i) {
		r = q
		j = i
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, r+j, l1, e)
	goto o
}
func Fn23343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, j, r, s, i, k, l, t, n, u, c, e, v, f, d int32
	var w, x, o, p, q, y int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto d
	}
	i = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == i {
		goto e
	}
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l != -1 {
		c = i
		e = l
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn4521(m, n, 8452802, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch v - 4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if e != 0 {
		goto i
	}
	q = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
	m.StepsLeft = b
	return 0
c:
	c = 0
	e = g
	goto a
d:
	m.StepsLeft = b - 1
	r = m.T0[j].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = r
		e = g
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	c = i
	e = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	m.StepsLeft = b
	return 0
g:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	m.StepsLeft = b
	return 0
h:
	if c == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	f = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5044(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(p)
	m.StepsLeft = b
	return p
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, o, c, f)
	goto n
i:
	q = 3
	goto j
}
func Fn23390(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, e, f, s, t, g, u int32
	var v, w, h, x, y, z, A, B, C, i int32
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 60
	if l == 8 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = c - 1
	o = Fn729(m, k, d, 9009307, b+16)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = 0
	m.StepsLeft = c - 1
	u = Fn24003(m, t, g, g)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m.StepsLeft = c - 1
	B = Fn23372(m, e, y, z, A)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
c:
	d = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	f = 0
	m.StepsLeft = c - 1
	Fn4521(m, f, 8459385, f)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8696059
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if v == 8 {
		goto i
	}
	h = 3
j:
	m.StepsLeft = c - 1
	Fn698(m, h, 8598905, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	h = 2
	goto j
g:
	i = 2
	goto h
}
func Fn23394(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, e, f, s, t, g, u int32
	var v, w, h, x, y, z, A, B, C, i int32
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 60
	if l == 8 {
		goto c
	}
	d = 0
d:
	m.StepsLeft = c - 1
	o = Fn729(m, k, d, 9009307, b+16)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = 0
	m.StepsLeft = c - 1
	u = Fn24003(m, t, g, g)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m.StepsLeft = c - 1
	B = Fn23369(m, e, y, z, A)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
c:
	d = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	f = 0
	m.StepsLeft = c - 1
	Fn4521(m, f, 8459385, f)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8695093
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if v == 8 {
		goto i
	}
	h = 3
j:
	m.StepsLeft = c - 1
	Fn698(m, h, 8598905, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	h = 2
	goto j
g:
	i = 2
	goto h
}
func Fn23542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, R, l, f, S, T, v, w, x, n, y, z, A, o, B int32
	var p, C, q, D, E, d, e, g, F, G, H, r, I, J, s, h int32
	var K, t, i, j, u, L, N, O, P, Q int32
	c = *(*int32)(unsafe.Add(a, _consts[178]))
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	if uint32(l1) < uint32(S+1) {
		goto e
	}
	if (c^l0)&3 != 0 {
		goto f
	}
	if c&3 == 0 {
		d = c
		e = l0
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if v == 0 {
		goto a
	}
	w = 1
	x = l0 + w
	n = c + w
	if n&3 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	if y == 0 {
		goto a
	}
	z = 2
	A = l0 + z
	o = c + z
	if o&3 == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	if B == 0 {
		goto a
	}
	p = 3
	C = l0 + p
	q = c + p
	if q&p == 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 4
	d = c + E
	e = l0 + E
b:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	F = -2139062144
	if (16843008-g|g)&F != F {
		t = d
		i = g
		j = e
		goto c
	}
	G = d
	H = g
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	I = 4
	J = r + I
	s = G + I
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	K = -2139062144
	if (16843008-h|h)&K == K {
		G = s
		H = h
		r = J
		goto j
	}
	t = s
	i = h
	j = J
c:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	if i&255 == 0 {
		goto a
	}
	u = t + 1
	L = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	if P != 0 {
		u = u + N
		L = O
		goto k
	}
a:
	Q = l0
l:
	m.StepsLeft = b
	return Q
d:
	k = 0
	m.StepsLeft = b - 1
	R = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	l = R + 1
	m.StepsLeft = b - 1
	f = Fn23725(m, l)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(f == k)|base.B2i32(l == k) == k {
		goto m
	}
n:
	if f != 0 {
		Q = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 48
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, f, c, l)
	goto n
e:
	*(*int32)(unsafe.Add(a, _consts[42])) = 68
	m.StepsLeft = b
	return 0
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = c
	i = T
	j = l0
	goto c
g:
	d = n
	e = x
	goto b
h:
	d = o
	e = A
	goto b
i:
	d = q
	e = C
	goto b
}
func Fn23662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, e, z, A, B, C, f, i, c, g, D, E int32
	var j, F, G, H, I, k, l, J, K, d, n, o, L, N, p, O int32
	var P, Q, R, q, r, S, T, s int32
	var U, t, V, u int64
	_, _, _, _ = G, P, U, V
	h = 0
	if l0 == h {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == N {
		goto b
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[179]))
	if v != 0 {
		goto f
	}
	e = h
g:
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	if z != 0 {
		goto h
	}
	f = e
i:
	i = *(*int32)(unsafe.Add(a, _consts[181]))
	if i != 0 {
		goto j
	}
	o = f
k:
	m.StepsLeft = b
	return o
f:
	w = *(*int32)(unsafe.Add(a, _consts[179]))
	m.StepsLeft = b - 1
	x = Fn23662(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = x
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	B = Fn23662(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B | e
	goto i
j:
	c = i
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == E {
		d = g
		goto c
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, j, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	d = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		c = n
		g = d
		goto l
	}
	o = d
	goto k
m:
	d = -1
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	U = m.T0[J].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(k-l), 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != r {
		goto p
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	m.StepsLeft = b
	return s
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, Q, j, n, c, R, d, o, ak, S, p, B, q, al, T, r int32
	var C, s, am, D, t, E, u, an, U, V, e, f, k, ao, v, F int32
	var ap, W, X, Y, Z, G, aa, H, g, h, w, ab, aq, ac, ad, x int32
	var I, i, ar, y, z, J, as, at, ae, A, af, au, ag, av, ah, K int32
	var L, N, ai, l, aj, aw, O int32
	if l1 <= 1 {
		goto h
	}
	j = l1 - 1
	n = l0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if c == R {
		ae = j
		A = n
		goto e
	}
	d = R - c
	o = 0
	if base.B2i32(c&3 == o)|base.B2i32(d == o) == o {
		goto j
	}
	e = c
	f = d
	k = base.B2i32(d != o)
b:
	if k == 0 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(10 == ao)|base.B2i32(uint32(f) < 4) == 0 {
		goto k
	}
	aa = e
	H = f
l:
	if H == 0 {
		goto f
	}
	g = aa
	h = H
a:
	w = g
	ab = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if 10 == aq {
		goto n
	}
	ac = 1
	ad = ab - ac
	if ad != 0 {
		w = w + ac
		ab = ad
		goto m
	}
f:
	x = 0
o:
	if x != 0 {
		goto p
	}
	I = d
q:
	if uint32(I) < uint32(j) {
		goto r
	}
	i = j
s:
	if i != 0 {
		goto t
	}
u:
	ar = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	y = ar + i
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = y
	z = i + n
	if x != 0 {
		l = z
		goto c
	}
	J = j - i
	if J == 0 {
		l = z
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if y == as {
		ae = J
		A = z
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = y + 1
	at = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	ah = J
	K = at
	L = z
v:
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(K)
	N = L + 1
	if K&255 == 10 {
		l = N
		goto c
	}
	ai = ah - 1
	if ai != 0 {
		j = ai
		n = N
		goto i
	}
	l = N
c:
	if l0 != 0 {
		aj = l
		goto g
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return O
g:
	aw = 0
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(aw)
	O = l0
	goto d
h:
	P = *(*int32)(unsafe.Add(b, uint32(l2)+60))
	Q = 1
	*(*int32)(unsafe.Add(b, uint32(l2)+60)) = P - Q | P
	if l1 == Q {
		aj = l0
		goto g
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	af = Fn23658(m, l2)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto w
	}
	if 0 <= af {
		ah = ae
		K = af
		L = A
		goto v
	}
	ag = 0
	if l0 == A {
		O = ag
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if av&16 == 0 {
		O = ag
		goto d
	}
	l = A
	goto c
j:
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ak == 10 {
		goto x
	}
	S = 1
	p = d - S
	B = 0
	q = c + S
	if base.B2i32(q&3 == B)|base.B2i32(p == B) != 0 {
		e = q
		f = p
		k = base.B2i32(p != B)
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if al == 10 {
		g = q
		h = p
		goto a
	}
	T = 2
	r = d - T
	C = 0
	s = c + T
	if base.B2i32(s&3 == C)|base.B2i32(r == C) != 0 {
		e = s
		f = r
		k = base.B2i32(r != C)
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if am == 10 {
		g = s
		h = r
		goto a
	}
	D = 3
	t = d - D
	E = 0
	u = c + D
	if base.B2i32(u&D == E)|base.B2i32(t == E) != 0 {
		e = u
		f = t
		k = base.B2i32(t != E)
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if an == 10 {
		g = u
		h = t
		goto a
	}
	U = 4
	V = d - U
	e = c + U
	f = V
	k = base.B2i32(V != 0)
	goto b
x:
	g = c
	h = d
	goto a
k:
	v = e
	F = f
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(v)))
	W = ap ^ 168430090
	X = -2139062144
	if (16843008-W|W)&X != X {
		g = v
		h = F
		goto a
	}
	Y = 4
	Z = v + Y
	G = F - Y
	if 3 < uint32(G) {
		v = Z
		F = G
		goto y
	}
	aa = Z
	H = G
	goto l
n:
	x = w
	goto o
p:
	I = x - c + 1
	goto q
r:
	i = I
	goto s
t:
	base.MemoryCopy(m, n, c, i)
	goto u
w:
	m.StepsLeft = a
	return 0
}
func Fn23838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, q, j, r, c, s, k, t, u, v, w, x, y int32
	var f, z, A, g, h, l, B, i, C, D int32
	var e int64
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	p = Fn728(m, o, 8464168, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	c = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	f = 0
b:
	if f == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = A - 16
	h = 0
	if g == h {
		i = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		i = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	i = B
d:
	if i != 0 {
		goto i
	}
e:
	m.StepsLeft = b - 1
	Fn6231(m, g, f, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if j != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	if u == 0 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[183]))
	if v == 0 {
		f = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = c
	goto b
l:
	m.StepsLeft = b - 1
	Fn5443(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
j:
	m.StepsLeft = b - 1
	k = Fn5074(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	if k == 0 {
		goto l
	}
	goto k
h:
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	Fn6235(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, y, f, b, d, z, p, A, j, g, q, B, C, r, s, t int32
	var u, e, k, v, D, l, w, h, E, F, n, x, o int32
	i = 0
	if l1 < i {
		goto e
	}
	f = l1
f:
	if f <= 0 {
		o = i
		goto a
	}
	b = i
	d = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if z == 45 {
		goto g
	}
	if b != 0 {
		goto h
	}
	e = d
i:
	k = d + 1
	if k-l0 < f {
		b = e
		d = k
		goto b
	}
	v = k - e
	if v < 0 {
		goto j
	}
	l = v
k:
	if uint32(l2) < uint32(l-l3) {
		goto l
	}
	w = l
	h = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(c, uint32(h))))
	if uint32((E&223-65)&255) < 26 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if uint32((F-48)&255) <= 9 {
		goto c
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	y = Fn23713(m, l0)
	c = m.M
	a = m.StepsLeft
	f = y
	goto f
a:
	m.StepsLeft = a
	return o
g:
	if b == 0 {
		goto n
	}
	p = d - b
	if p < 0 {
		goto o
	}
	j = p
p:
	if uint32(l2) < uint32(j-l3) {
		goto q
	}
	g = b
	q = j
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*int8)(unsafe.Add(c, uint32(g))))
	if base.B2i32(uint32((B&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	r = 1
	s = q - r
	if s != 0 {
		g = g + r
		q = s
		goto r
	}
	t = 0
	u = d + 1
	if u-l0 < f {
		b = t
		d = u
		goto b
	}
	o = t
	goto a
n:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	A = Fn23713(m, b)
	c = m.M
	a = m.StepsLeft
	j = A
	goto p
q:
	m.StepsLeft = a
	return 0
u:
	m.StepsLeft = a
	return 0
s:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if 9 < uint32((C-48)&255) {
		goto u
	}
	goto t
h:
	e = b
	goto i
j:
	m.StepsLeft = a - 1
	D = Fn23713(m, e)
	c = m.M
	a = m.StepsLeft
	l = D
	goto k
l:
	m.StepsLeft = a
	return 0
d:
	o = n
	goto a
c:
	n = 1
	x = w - n
	if x != 0 {
		w = x
		h = h + n
		goto m
	}
	goto d
	goto d
}
func Fn23929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, e, h, j, f, g, i, t, k, u int32
	var v, w, x, y, z, A, B, l, n, C, D int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	r = Fn20312(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	d = l0
	e = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = e - 1
	j = d + 4
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 160 <= uint32(f) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 1
	d = j
	e = h
	goto c
e:
	g = 0
	i = l4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 96 {
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if t != f {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = g - 96
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
	n = k
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	m.StepsLeft = b - 1
	Fn20559(m, f, l3, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	m.StepsLeft = b - 1
	A = Fn20312(m, l2, c+12, c+8, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = j
		e = h
		goto c
	}
	goto b
i:
	g = g + 1
	i = i + 2
	goto g
}
func Fn23931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, e, h, j, f, g, i, t, k, u int32
	var v, w, x, y, z, A, B, l, n, C, D int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	r = Fn20312(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	d = l0
	e = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = e - 1
	j = d + 4
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 128 <= uint32(f) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 1
	d = j
	e = h
	goto c
e:
	g = 0
	i = l4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 128 {
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if t != f {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = g | 128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
	n = k
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	m.StepsLeft = b - 1
	Fn20559(m, f, l3, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	m.StepsLeft = b - 1
	A = Fn20312(m, l2, c+12, c+8, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = j
		e = h
		goto c
	}
	goto b
i:
	g = g + 1
	i = i + 2
	goto g
}
