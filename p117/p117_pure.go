package p117

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p111"
	"math"
	"unsafe"
)

func Fn155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, e, i, g, j, k, h, c, x, d, f, l, y, n int32
	var o, z, p, q, A, r, s, B, t int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(i-g) {
		goto c
	}
	j = 32
	k = i - e
	if uint32(k) <= uint32(j) {
		goto d
	}
	h = k
e:
	m.StepsLeft = b - 1
	c = Fn5030(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	d = c + 16
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = d
	f = l1 + 44
	m.StepsLeft = b - 1
	l = Fn4552(m, f, 8455817, 9)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto g
	}
	n = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	o = Fn4552(m, f, 8466671, 12)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	p = 0
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	m.StepsLeft = b - 1
	q = Fn4552(m, f, 8452978, 9)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	m.StepsLeft = b - 1
	s = Fn4552(m, f, 8453127, 11)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto m
	}
	t = 0
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn4980(m, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = v
		goto a
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 16
	d = g
	goto a
d:
	h = j
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	p = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	r = A
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	t = B
	goto n
}
func Fn168(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, f, g, i, j, k, d, e, l, n, o, p, q int32
	var b int64
	h = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	m.StepsLeft = c - 1
	g = Fn5003(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = c - 1
	j = Fn5030(m, 1792)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if l&64 == d {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = b
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o << 2
	p = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if p&1 != 0 {
		goto e
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto d
e:
	m.StepsLeft = c - 1
	Fn89(m, 46098316, 44, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn214(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, i, f, e, u, j, k, v, w, x, l, n, o, g, y int32
	var h, z, A, c, p, B, q, r, C, s, D, E, F int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = t
	i = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = f + u + 3
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w != 1 {
		goto b
	}
	o = j
c:
	g = o << 4
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(y-h) < uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = h + g
	c = h
	p = k & -262145
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = B << 4
	if q != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s != 0 {
		d = s
		i = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn4982(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	m.StepsLeft = b
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(e)+60))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(f) {
		goto i
	}
	n = f
j:
	o = x + j - n
	goto c
i:
	n = l
	goto j
d:
	m.StepsLeft = b - 1
	z = Fn3276(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		p = k | 262144
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	r = 48
	base.MemoryCopy(m, c+r, d+r, q)
	goto g
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var at, b, c, au, V, W, v, w, X, x, Y, Z, d, aa, y, ab int32
	var z, o, ac, A, p, ad, B, q, ae, C, k, af, D, E, g, ag int32
	var F, av, ah, ai, e, aj, G, ak, H, r, al, I, s, am, J, t int32
	var an, K, l, ao, L, N, O, aw, u, P, ap, n, ax, Q, h, ay int32
	var R, i, az, S, j, aA, T, U, aq, ar, as int32
	_, _, _, _ = ax, ay, az, aA
	at = m.G0
	b = at - 16
	m.G0 = b
	m.StepsLeft = f - 1
	c = Fn306(m, 1)
	a = m.M
	f = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = V & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	v = V & 1048575
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = int32(uint32(W) >> 20)
	if w != 0 {
		goto f
	}
	x = v
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if Y != 0 {
		goto h
	}
	ai = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e&7 != 0 {
		goto i
	}
	ak = e & 65528
	if ak != 0 {
		goto j
	}
	H = 16
k:
	if ak != 0 {
		goto l
	}
	r = int32(uint32(e) >> 16)
m:
	al = r & 255
	if al != 0 {
		goto n
	}
	I = H | 8
o:
	if al != 0 {
		goto p
	}
	s = int32(uint32(r) >> 8)
q:
	am = s & 15
	if am != 0 {
		goto r
	}
	J = I | 4
s:
	if am != 0 {
		goto t
	}
	t = int32(uint32(s) >> 4)
u:
	an = t & 3
	if an != 0 {
		goto v
	}
	K = J | 2
w:
	if an != 0 {
		goto x
	}
	l = int32(uint32(t) >> 2)
y:
	if l&1 != 0 {
		L = l
		N = K
		goto a
	}
	if l == 0 {
		goto z
	}
	ao = 1
	L = int32(uint32(l) >> (uint(ao) % 32))
	N = K + ao
a:
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	O = N
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	u = O + 32
	P = 1
A:
	if w != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - 1074
	ap = 16
	n = *(*int32)(unsafe.Add(a, uint32(P<<2+c+ap)))
	ax = base.B2i32(uint32(n) < 65536)
	if uint32(n) < 65536 {
		goto C
	}
	Q = 0
D:
	if uint32(n) < 65536 {
		goto E
	}
	h = n
F:
	ay = base.B2i32(uint32(h) < 16777216)
	if uint32(h) < 16777216 {
		goto G
	}
	R = Q
H:
	if uint32(h) < 16777216 {
		goto I
	}
	i = h
J:
	az = base.B2i32(uint32(i) < 268435456)
	if uint32(i) < 268435456 {
		goto K
	}
	S = R
L:
	if uint32(i) < 268435456 {
		goto M
	}
	j = i
N:
	aA = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto O
	}
	T = S
P:
	if uint32(j) < 1073741824 {
		goto Q
	}
	U = j
R:
	if uint32(U) < 1073741824 {
		goto S
	}
	aq = T + 1
T:
	if U < 0 {
		goto U
	}
	ar = aq
V:
	as = P<<5 - ar
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	m.G0 = b + 16
	m.StepsLeft = f
	return c
e:
	m.StepsLeft = f
	return 0
f:
	X = v | 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	x = X
	goto g
h:
	Z = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d&7 != 0 {
		goto X
	}
	ab = d & 65528
	if ab != 0 {
		goto Y
	}
	z = 16
Z:
	if ab != 0 {
		goto aa
	}
	o = int32(uint32(d) >> 16)
ab:
	ac = o & 255
	if ac != 0 {
		goto ac
	}
	A = z | 8
ad:
	if ac != 0 {
		goto ae
	}
	p = int32(uint32(o) >> 8)
af:
	ad = p & 15
	if ad != 0 {
		goto ag
	}
	B = A | 4
ah:
	if ad != 0 {
		goto ai
	}
	q = int32(uint32(p) >> 4)
aj:
	ae = q & 3
	if ae != 0 {
		goto ak
	}
	C = B | 2
al:
	if ae != 0 {
		goto am
	}
	k = int32(uint32(q) >> 2)
an:
	if k&1 != 0 {
		D = k
		E = C
		goto c
	}
	if k == 0 {
		goto ao
	}
	af = 1
	D = int32(uint32(k) >> (uint(af) % 32))
	E = C + af
c:
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	g = E
d:
	ag = int32(uint32(x) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	if ag != 0 {
		goto ap
	}
	F = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto ar
	}
	ah = 0
as:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av | ah
	u = g
	P = F
	goto A
ao:
	g = 32
	goto d
X:
	if d&1 != 0 {
		goto at
	}
	aa = 2
	if d&aa != 0 {
		goto au
	}
	y = aa
av:
	D = int32(uint32(d) >> (uint(y) % 32))
	E = y
	goto c
at:
	g = 0
	goto d
au:
	y = 1
	goto av
Y:
	z = 0
	goto Z
aa:
	o = d
	goto ab
ac:
	A = z
	goto ad
ae:
	p = o
	goto af
ag:
	B = A
	goto ah
ai:
	q = p
	goto aj
ak:
	C = B
	goto al
am:
	k = q
	goto an
ap:
	F = 2
	goto aq
ar:
	ah = x << (uint(32-g) % 32)
	goto as
z:
	O = 32
	goto b
i:
	if e&1 != 0 {
		goto aw
	}
	aj = 2
	if e&aj != 0 {
		goto ax
	}
	G = aj
ay:
	L = int32(uint32(e) >> (uint(G) % 32))
	N = G
	goto a
aw:
	O = 0
	goto b
ax:
	G = 1
	goto ay
j:
	H = 0
	goto k
l:
	r = e
	goto m
n:
	I = H
	goto o
p:
	s = r
	goto q
r:
	J = I
	goto s
t:
	t = s
	goto u
v:
	K = J
	goto w
x:
	l = t
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + w - 1075
	as = 53 - u
	goto W
C:
	Q = ap
	goto D
E:
	h = n << 16
	goto F
G:
	R = Q | 8
	goto H
I:
	i = h << 8
	goto J
K:
	S = R | 4
	goto L
M:
	j = i << 4
	goto N
O:
	T = S | 2
	goto P
Q:
	U = j << 2
	goto R
S:
	aq = 32
	goto T
U:
	ar = T
	goto V
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, i, j, e, J, k, ae, l, n, o, K, L, N, p, O, q int32
	var f, P, r, af, s, t, u, Q, R, S, v, T, w, g, U, x int32
	var ag, y, z, A, V, W, X, B, Y, C, h, Z, D, ah, E, F int32
	var G, aa, ab, ac, H, ad, I, c int32
	d = l2 + 16
	i = l1
	j = l0 + 12
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto b
	}
	P = 1
	if f == l2 {
		c = P
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	af = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if r != af {
		goto b
	}
	s = 0
	if r == s {
		w = s
		goto c
	}
	t = f + 16
	u = d
	Q = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if R == S {
		goto m
	}
	w = R - S
c:
	if w == 0 {
		c = P
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	U = 1
	if g == l2 {
		c = U
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if x != ag {
		goto d
	}
	y = 0
	if x == y {
		C = y
		goto e
	}
	z = g + 16
	A = d
	V = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if W == X {
		goto o
	}
	C = W - X
e:
	if C == 0 {
		c = U
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == 0 {
		goto f
	}
	Z = 1
	if h == l2 {
		c = Z
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if D != ah {
		goto f
	}
	E = 0
	if D == E {
		I = E
		goto g
	}
	F = h + 16
	G = d
	aa = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ab == ac {
		goto q
	}
	I = ab - ac
g:
	if I == 0 {
		c = Z
		goto a
	}
f:
	c = 0
a:
	m.StepsLeft = a
	return c
k:
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if e == 0 {
		goto h
	}
	J = 1
	if l2 == e {
		c = J
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if k != ae {
		goto h
	}
	l = 0
	if k == l {
		q = l
		goto i
	}
	n = e + 16
	o = d
	K = k
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L == N {
		goto s
	}
	q = L - N
i:
	if q == 0 {
		c = J
		goto a
	}
h:
	i = i - 1
	j = j + 4
	goto j
s:
	p = 1
	O = K - p
	if O != 0 {
		n = n + p
		o = o + p
		K = O
		goto r
	}
	q = l
	goto i
m:
	v = 1
	T = Q - v
	if T != 0 {
		t = t + v
		u = u + v
		Q = T
		goto l
	}
	w = s
	goto c
o:
	B = 1
	Y = V - B
	if Y != 0 {
		z = z + B
		A = A + B
		V = Y
		goto n
	}
	C = y
	goto e
q:
	H = 1
	ad = aa - H
	if ad != 0 {
		F = F + H
		G = G + H
		aa = ad
		goto p
	}
	I = E
	goto g
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, f, d, n, g, o, p, q, h, c, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, i, Q, j, R, S, k, T, U, V int32
	var W, X, Y, Z, aa, ab, ac int64
	_ = C
	l = m.G0
	e = l - 160
	m.G0 = e
	m.StepsLeft = b - 1
	f = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if f != 0 {
		goto c
	}
d:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if p&64 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	c = e + 24
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	x = 46008176
	W = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = W
	X = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = X
	m.StepsLeft = b - 1
	Fn431(m, x, 4)
	a = m.M
	b = m.StepsLeft
	Y = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = Y
	y = 46008212
	Z = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Z
	m.StepsLeft = b - 1
	Fn431(m, y, 8)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	aa = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = ab
	m.StepsLeft = b - 1
	Fn550(m)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = B
	C = 46101068
	ac = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(ac, int64(32))
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	E = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = F
	G = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = H
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = I
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = J
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = K
	L = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = L
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = N
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = O
	m.StepsLeft = b - 1
	Fn668(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	m.StepsLeft = b - 1
	Fn655(m, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	if k != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn657(m, e+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, e+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.G0 = e + 160
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, g, l2, f)
	goto d
e:
	h = 6
	goto f
g:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	goto i
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, i, j, k, q, f, g, r, s, c, t, u, l, v int32
	var w, n, x, y, z, A, h, e int32
	var B int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	i = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto e
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q < k {
		e = k
		goto a
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 2 {
		goto f
	}
	if f == 3 {
		goto g
	}
	if f != 8 {
		e = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	l = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
i:
	e = base.B2i32(l == 0)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	e = 1
	goto a
f:
	g = 0
	if f != 1 {
		h = g
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn711(m, 8462391, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = g
		goto a
	}
	h = g
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4420(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, A, c, j, k, B, e, C, D, l, n, E, f, g, F, G int32
	var o, H, I, p, q, r, s, t, u, v, J, K, d, L, h, N int32
	var w, O, x, P, Q, y int32
	var R, S, z int64
	i = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn708(m, e, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	p = e
	q = l
	r = 4
h:
	s = 9
	t = r
	u = p
	v = q
i:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, t, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	O = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	x = Fn1128(m, f+16, O, base.I64_extend_i32_s(w), l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	Q = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if Q&64 != 0 {
		goto k
	}
	y = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y
	goto j
m:
	N = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = N
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	w = h
	goto c
e:
	K = m.G0
	d = K - 16
	m.G0 = d
	m.StepsLeft = a - 1
	L = Fn23514(m, d)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto n
	}
	S = *(*int64)(unsafe.Add(b, uint32(d)))
	z = S
o:
	m.G0 = d + 16
	h = base.I32_wrap_i64(z)
	goto d
f:
	k = 1
	m.StepsLeft = a - 1
	Fn690(m, k, 2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		s = k
		t = 0
		u = i
		v = i
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	if j == 1 {
		goto e
	}
	g = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch F - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto p
	}
	o = 2
	m.StepsLeft = a - 1
	H = Fn715(m, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	p = g
	q = o
	r = 1
	goto h
g:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	f = D
	goto b
p:
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	h = G
	goto d
n:
	m.StepsLeft = a - 1
	R = Fn23518(m, 0)
	b = m.M
	a = m.StepsLeft
	z = R
	goto o
k:
	y = 6
	goto l
}
func Fn1195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, d, j, k, l, f, n, o, p, g, c, q, r, s, t int32
	var u, h, v, w, x, y, z, A int32
	var B int64
	i = m.G0
	e = 16
	d = i - e
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	if k == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	n = Fn729(m, j, f, 8849953, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	f = l0 + e
	goto d
b:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn1154(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch t - 1 {
	case 0:
		goto g
	case 1:
	case 2:
		goto h
	default:
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + A*3600
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
h:
	B = *(*int64)(unsafe.Add(a, uint32(c)+176))
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	h = Fn971(m, B, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b - 1
	Fn1004(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1212(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, p, b, q, r, f, g, h, s, t, u, i, j, v, w, x int32
	var y, k, l, z, A, B, C, D, E, d, F, G, n, H, I, o int32
	_ = D
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 23
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(e)
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if r == 8 {
		goto c
	}
	h = e
d:
	m.StepsLeft = c - 1
	s = Fn729(m, q, h, 8796319, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	j = i - 8
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	l = k - 8
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = c - 1
	D = Fn737(m, l1, C)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	n = Fn1076(m, F, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-16))) = n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if I == 1 {
		goto g
	}
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d-12))) = o
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(o)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	h = l0 + f
	goto d
a:
	m.StepsLeft = c
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = c - 1
	Fn1154(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn1154(m, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = 0
	goto h
}
func Fn1412(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, f, o, d, p, g, q, e, r, s, t, u int32
	var v, w, x, y, z, h, A, B, C, D, E, F, i, G, H, I int32
	j = m.G0
	c = j - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if k == 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[35]))
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = x
	m.StepsLeft = a - 1
	Fn1415(m, 1, c - -64)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8590129
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1470(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(b, _consts[35]))
	if G == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	m.StepsLeft = a - 1
	Fn1413(m, 9031526, c+16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if l == 0 {
		goto h
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	o = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn865(m, f, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = d + 16
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(g+q) {
		goto k
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = t
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	m.StepsLeft = a - 1
	Fn1413(m, 9049356, c+48)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
k:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(s)
	e = e + 1
	goto j
g:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	m.StepsLeft = a - 1
	Fn1413(m, 9042597, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1498(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var x, V, y, W, z, o, X, A, Y, B, C, D, E, Z, i, F int32
	var p, f int32
	var aa, q, j, k, a, G, l, n, H, c, r, I, g, J, K, L float64
	var h, N, O, s, P, Q, R, S, t, b, ab, T, U, u float64
	var v, w int64
	x = 1
	V = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if V != x {
		goto h
	}
	o = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if X == 5 {
		goto i
	}
	A = 1
	m.StepsLeft = d - 1
	q = Fn718(m, o, A)
	e = m.M
	d = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if base.F64_eq(q, q) != 0 {
		j = q
		goto c
	}
	B = A
	C = o
	D = 9
	E = 20
j:
	m.StepsLeft = d - 1
	Fn691(m, D, B, 0, E, C)
	e = m.M
	d = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	m.StepsLeft = d
	return
c:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	k = base.F64_copysign(float64(0.5), j)
	a = base.F64_abs(j)
	v = base.I64_reinterpret_f64(a)
	if uint64(v) <= 4649454526309335039 {
		goto k
	}
	m.StepsLeft = d - 1
	ab = Fn23624(m, base.F64_add(a, float64(-1416.0996898839683)))
	e = m.M
	d = m.StepsLeft
	T = float64(2.247116418577895e+307)
	U = base.F64_mul(base.F64_add(k, k), base.F64_mul(base.F64_mul(ab, T), T))
l:
	u = U
d:
	*(*float64)(unsafe.Add(e, uint32(l1))) = u
	m.StepsLeft = d
	return
h:
	y = 1
	m.StepsLeft = d - 1
	Fn690(m, y, y)
	e = m.M
	d = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		z = 0
		B = z
		C = 0
		D = x
		E = z
		goto j
	}
b:
	m.StepsLeft = d
	return
i:
	aa = *(*float64)(unsafe.Add(e, uint32(o)))
	j = aa
	goto c
k:
	w = base.I64_reinterpret_f64(a)
	i = base.I32_wrap_i64(int64(uint64(w)>>32)) & 2147483647
	if 1078159482 <= uint32(i) {
		goto m
	}
	if uint32(i) < 1071001155 {
		goto n
	}
	if 1072734897 < uint32(i) {
		goto e
	}
	if 0 <= w {
		goto o
	}
	p = -1
	l = float64(-1.9082149292705877e-10)
	n = base.F64_add(a, float64(0.6931471803691238))
f:
	H = base.F64_sub(n, l)
	c = H
	f = p
	r = base.F64_sub(base.F64_sub(n, H), l)
p:
	I = base.F64_mul(c, float64(0.5))
	g = base.F64_mul(c, I)
	J = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	K = base.F64_sub(float64(3), base.F64_mul(J, I))
	L = base.F64_mul(g, base.F64_div(base.F64_sub(J, K), base.F64_sub(float64(6), base.F64_mul(c, K))))
	if f == 0 {
		goto q
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(L, r)), r), g)
	switch f + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	O = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto t
	}
	Q = float64(1)
	R = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto u
	}
	S = base.F64_add(base.F64_sub(c, base.F64_add(h, R)), Q)
v:
	t = base.F64_mul(S, O)
g:
	b = t
a:
	if uint64(v) <= 4607182418800017407 {
		goto w
	}
	u = base.F64_mul(k, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
	goto d
n:
	if uint32(i) < 1016070144 {
		t = a
		goto g
	}
	c = a
	f = 0
	r = float64(0)
	goto p
e:
	F = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	G = base.F64_convert_i32_s(F)
	p = F
	l = base.F64_mul(G, float64(1.9082149292705877e-10))
	n = base.F64_add(a, base.F64_mul(G, float64(-0.6931471803691238)))
	goto f
m:
	if base.F64_ne(a, a) != 0 {
		t = a
		goto g
	}
	if w < 0 {
		goto x
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
x:
	b = float64(-1)
	goto a
o:
	p = 1
	l = float64(1.9082149292705877e-10)
	n = base.F64_add(a, float64(-0.6931471803691238))
	goto f
q:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, L), g))
	goto a
s:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto y
	}
	N = base.F64_sub(c, h)
	b = base.F64_add(base.F64_add(N, N), float64(1))
	goto a
r:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, h), float64(0.5)), float64(-0.5))
	goto a
y:
	b = base.F64_mul(base.F64_sub(h, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
t:
	s = base.F64_add(base.F64_sub(c, h), float64(1))
	if f == 1024 {
		goto z
	}
	P = base.F64_mul(s, O)
A:
	b = base.F64_add(P, float64(-1))
	goto a
z:
	P = base.F64_mul(base.F64_add(s, s), float64(8.98846567431158e+307))
	goto A
u:
	S = base.F64_add(base.F64_sub(Q, R), base.F64_sub(c, h))
	goto v
w:
	if uint64(v) < 4490088828488384512 {
		U = j
		goto l
	}
	u = base.F64_mul(k, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
	goto d
}
func Fn1499(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, ar, G, as, H, r, at, I, au, J, K, L, N, av, n, O int32
	var s, f, j, P, Q int32
	var aw, t, R, b, S, o, p, T, d, u, U, g, V, W, X, i float64
	var Y, Z, v, aa, ab, ac, ad, w, e, ae, af, ax, ay, az, ag, ah float64
	var ai, aA, aB, k, x, aC, aD, aE, aF, aG, y, aj, z, ak, l, al float64
	var am, an, ao, ap, h, aH, aq, q float64
	var A, B, C, D, aI, E int64
	F = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != F {
		goto j
	}
	r = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 5 {
		goto k
	}
	I = 1
	m.StepsLeft = c - 1
	t = Fn718(m, r, I)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if base.F64_eq(t, t) != 0 {
		R = t
		goto e
	}
	J = I
	K = r
	L = 9
	N = 20
l:
	m.StepsLeft = c - 1
	Fn691(m, L, J, 0, N, K)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(R)
	A = base.I64_reinterpret_f64(b)
	if uint64(A) <= 4604418530035630079 {
		goto m
	}
	if uint64(A) <= 4649454526309335039 {
		goto n
	}
	m.StepsLeft = c - 1
	aH = Fn23624(m, base.F64_add(b, float64(-1416.0996898839683)))
	a = m.M
	c = m.StepsLeft
	aq = float64(2.247116418577895e+307)
	q = base.F64_mul(base.F64_mul(aH, aq), aq)
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = c
	return
j:
	G = 1
	m.StepsLeft = c - 1
	Fn690(m, G, G)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		H = 0
		J = H
		K = 0
		L = F
		N = H
		goto l
	}
d:
	m.StepsLeft = c
	return
k:
	aw = *(*float64)(unsafe.Add(a, uint32(r)))
	R = aw
	goto e
m:
	if uint64(A) < 4490088828488384512 {
		q = float64(1)
		goto c
	}
	B = base.I64_reinterpret_f64(b)
	n = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1078159482 <= uint32(n) {
		goto o
	}
	if uint32(n) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(n) {
		goto f
	}
	if 0 <= B {
		goto q
	}
	s = -1
	o = float64(-1.9082149292705877e-10)
	p = base.F64_add(b, float64(0.6931471803691238))
g:
	T = base.F64_sub(p, o)
	d = T
	f = s
	u = base.F64_sub(base.F64_sub(p, T), o)
r:
	U = base.F64_mul(d, float64(0.5))
	g = base.F64_mul(d, U)
	V = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	W = base.F64_sub(float64(3), base.F64_mul(V, U))
	X = base.F64_mul(g, base.F64_div(base.F64_sub(V, W), base.F64_sub(float64(6), base.F64_mul(d, W))))
	if f == 0 {
		goto s
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(X, u)), u), g)
	switch f + 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	Z = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto v
	}
	ab = float64(1)
	ac = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto w
	}
	ad = base.F64_add(base.F64_sub(d, base.F64_add(i, ac)), ab)
x:
	w = base.F64_mul(ad, Z)
h:
	e = w
a:
	ae = float64(1)
	af = base.F64_add(e, ae)
	q = base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(af, af)), ae)
	goto c
p:
	if uint32(n) < 1016070144 {
		w = b
		goto h
	}
	d = b
	f = 0
	u = float64(0)
	goto r
f:
	O = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	S = base.F64_convert_i32_s(O)
	s = O
	o = base.F64_mul(S, float64(1.9082149292705877e-10))
	p = base.F64_add(b, base.F64_mul(S, float64(-0.6931471803691238)))
	goto g
o:
	if base.F64_ne(b, b) != 0 {
		w = b
		goto h
	}
	if B < 0 {
		goto y
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto f
	}
	e = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
y:
	e = float64(-1)
	goto a
q:
	s = 1
	o = float64(1.9082149292705877e-10)
	p = base.F64_add(b, float64(-0.6931471803691238))
	goto g
s:
	e = base.F64_sub(d, base.F64_sub(base.F64_mul(d, X), g))
	goto a
u:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto z
	}
	Y = base.F64_sub(d, i)
	e = base.F64_add(base.F64_add(Y, Y), float64(1))
	goto a
t:
	e = base.F64_add(base.F64_mul(base.F64_sub(d, i), float64(0.5)), float64(-0.5))
	goto a
z:
	e = base.F64_mul(base.F64_sub(i, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
v:
	v = base.F64_add(base.F64_sub(d, i), float64(1))
	if f == 1024 {
		goto A
	}
	aa = base.F64_mul(v, Z)
B:
	e = base.F64_add(aa, float64(-1))
	goto a
A:
	aa = base.F64_mul(base.F64_add(v, v), float64(8.98846567431158e+307))
	goto B
w:
	ad = base.F64_add(base.F64_sub(ab, ac), base.F64_sub(d, i))
	goto x
n:
	C = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(C)>>52)) & 2047
	if uint32(j-969) < 63 {
		goto C
	}
	if uint32(j) < 969 {
		goto D
	}
	if uint32(j) < 1033 {
		P = 0
		goto i
	}
	if C == -4503599627370496 {
		goto E
	}
	if j == 2047 {
		goto F
	}
	if C < 0 {
		goto G
	}
	m.StepsLeft = c - 1
	ay = Fn23623(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ay
b:
	q = base.F64_mul(base.F64_add(h, base.F64_div(float64(1), h)), float64(0.5))
	goto c
i:
	az = *(*float64)(unsafe.Add(a, _consts[37]))
	ag = *(*float64)(unsafe.Add(a, _consts[38]))
	ah = base.F64_add(base.F64_mul(b, az), ag)
	ai = base.F64_sub(ah, ag)
	aA = *(*float64)(unsafe.Add(a, _consts[39]))
	aB = *(*float64)(unsafe.Add(a, _consts[40]))
	k = base.F64_add(base.F64_mul(ai, aA), base.F64_add(base.F64_mul(ai, aB), b))
	x = base.F64_mul(k, k)
	aC = *(*float64)(unsafe.Add(a, _consts[41]))
	aD = *(*float64)(unsafe.Add(a, _consts[42]))
	aE = *(*float64)(unsafe.Add(a, _consts[43]))
	aF = *(*float64)(unsafe.Add(a, _consts[44]))
	D = base.I64_reinterpret_f64(ah)
	Q = base.I32_wrap_i64(D) << 4 & 2032
	aG = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	y = base.F64_add(base.F64_mul(base.F64_mul(x, x), base.F64_add(base.F64_mul(k, aC), aD)), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(aG, k)))
	aI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	E = aI + D<<45
	if P == 0 {
		goto H
	}
	ap = base.F64_reinterpret_i64(E)
	h = base.F64_add(base.F64_mul(ap, y), ap)
	goto b
C:
	P = j
	goto i
D:
	h = float64(1)
	goto b
E:
	h = float64(0)
	goto b
F:
	h = base.F64_add(b, float64(1))
	goto b
G:
	m.StepsLeft = c - 1
	ax = Fn23622(m, 0)
	a = m.M
	c = m.StepsLeft
	h = ax
	goto b
H:
	if D&2147483648 == 0 {
		goto I
	}
	z = base.F64_reinterpret_i64(E + 4602678819172646912)
	ak = base.F64_mul(z, y)
	l = base.F64_add(ak, z)
	if base.F64_lt(l, float64(1)) != 0 {
		goto J
	}
	an = l
K:
	ao = base.F64_mul(an, float64(2.2250738585072014e-308))
L:
	h = ao
	goto b
I:
	aj = base.F64_reinterpret_i64(E - 4544132024016830464)
	ao = base.F64_mul(base.F64_add(base.F64_mul(aj, y), aj), float64(5.486124068793689e+303))
	goto L
J:
	al = float64(1)
	am = base.F64_add(l, al)
	an = base.F64_add(base.F64_add(am, base.F64_add(base.F64_add(ak, base.F64_sub(z, l)), base.F64_add(l, base.F64_sub(al, am)))), float64(-1))
	goto K
}
func Fn1532(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, w, h, x, e, y, z, i, A, B, f, C, j, k int32
	var D, E, l, n, o, p, q, r, F, G, d, H, s, I, J, t int32
	var K, u, L, N, O int32
	_, _ = I, L
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	A = Fn715(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = e
		n = i
		goto f
	}
g:
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	D = Fn715(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	l = f
	n = k
f:
	o = l
	p = n
	q = 9
j:
	r = 0
	m.StepsLeft = b - 1
	Fn691(m, q, p, r, r, o)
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
c:
	if d == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(d != -1)|base.B2i32(t != -2147483648) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = base.I32_div_s(t, d)
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
	goto c
d:
	h = 2
	m.StepsLeft = b - 1
	Fn690(m, h, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = g
		p = g
		q = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = j
	goto c
k:
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	s = 0
	m.StepsLeft = b - 1
	I = Fn545(m, H, s, 8561596, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	u = 0
	m.StepsLeft = b - 1
	L = Fn545(m, K, u, 8546582, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, i, C, n, D, E, F, s, G, t, H, I, j, f, g int32
	var e, J, d, o, p, q, r, u, v, K, k, w, L, l, x, N int32
	var O, P, y, z, Q, R, h, A, S int32
	B = m.G0
	c = B - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		j = l1
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if n&65280 != 0 {
		goto d
	}
	s = n
e:
	if s&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn721(m, c, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		j = c
		f = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = c
g:
	m.StepsLeft = b - 1
	Fn4698(m, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	e = Fn5030(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	d = e + 16
	if g != 0 {
		goto i
	}
j:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == o {
		goto k
	}
	q = d + p
	r = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = r + (q - 1)
	if uint32(u) < uint32(d) {
		goto m
	}
	v = r - 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K == 47 {
		r = v
		goto l
	}
	k = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = k + q
	if uint32(d) <= uint32(w) {
		goto o
	}
	O = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
	h = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	if j != c {
		goto h
	}
	A = j
	goto g
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = F
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = c
	f = G
	goto c
a:
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, d, f+16, g)
	goto j
k:
	h = 0
	goto b
m:
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(R)
	h = 1
	goto b
p:
	y = p + l
	z = 1
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+y+z))) = uint8(Q)
	h = y + z
	goto b
q:
	P = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	h = 1
	goto b
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L != 47 {
		k = k - 1
		goto n
	}
	l = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l + q
	if uint32(x) < uint32(d) {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != 47 {
		goto p
	}
	l = l - 1
	goto r
}
func Fn1659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, h, z, e, A, B, i, j, C, c, f, D, E, k, l int32
	var F, n, o, p, q, r, s, G, g, t, H, u, I, J, v, w int32
	var K, L, x int32
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto c
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = b - 1
	j = Fn708(m, e, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		n = e
		o = i
		goto e
	}
	c = j
f:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = b - 1
	l = Fn708(m, f, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	n = f
	o = k
e:
	p = 4
	q = n
	r = o
	s = 9
h:
	m.StepsLeft = b - 1
	Fn691(m, s, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u == 0 {
		goto j
	}
	v = 16
	m.StepsLeft = b - 1
	w = Fn1660(m, c+v, t, g+v, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto k
	}
	x = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
c:
	h = 2
	m.StepsLeft = b - 1
	Fn690(m, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		p = d
		q = d
		r = d
		s = 1
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	c = B
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = E
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
k:
	x = 6
	goto l
}
func Fn1678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, l, y, d, z, n, o, A, p, B, e, q, r, C, s int32
	var t, u, v, D, E, f, F, c, G, H, I, w, J, K, L, N int32
	var g, h, i, j, O int32
	k = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z != 6 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto c
	}
	B = *(*int32)(unsafe.Add(b, 12))
	s = B
	t = 0
f:
	u = l0 - -64
	m.StepsLeft = a - 1
	v = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E == 10 {
		goto g
	}
	c = u
h:
	m.StepsLeft = a - 1
	Fn4699(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	w = c
i:
	m.StepsLeft = a - 1
	J = Fn5040(m, t+16, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, 3, J, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	l = 2
	m.StepsLeft = a - 1
	Fn690(m, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 1
		h = 0
		i = k
		j = k
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	C = Fn23713(m, e+q)
	b = m.M
	a = m.StepsLeft
	if r == C {
		s = r
		t = e
		goto f
	}
	g = 9
	h = d
	i = 1
	j = q
	goto b
e:
	n = 1
	m.StepsLeft = a - 1
	o = Fn708(m, d, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	g = 9
	h = d
	i = n
	j = 16
	goto b
k:
	m.StepsLeft = a - 1
	H = Fn803(m, f, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto j
	}
	w = f + 8
	goto i
g:
	f = *(*int32)(unsafe.Add(b, uint32(u)))
	F = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if F != 0 {
		goto k
	}
	c = f + 8
	goto h
}
func Fn1692(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, j, f, w, x, k, l, y, n, o, p int32
	var q, z, g, d, e, A, r, B, C, D, s, E, F int32
	var G int64
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, f, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto b
	}
	n = k
	o = f
	p = 9
	q = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, p, n, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(B)
	if uint32(d) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9682808
	m.StepsLeft = b - 1
	C = Fn1719(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn1691(m, c, s+16, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		n = j
		o = 0
		p = h
		q = j
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x
	goto b
g:
	base.MemoryCopy(m, r, g+16, d)
	goto h
}
func Fn1709(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, i, t, j, k, l, u, v, d, w, n, o, x, y int32
	var e, f, g, h, z, A, p, B, C, D, E, q, F, G, H int32
	var I, J int64
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	k = l0 + 48
	l = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 7 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto g
	}
	o = 2
	m.StepsLeft = b - 1
	x = Fn715(m, d, c+12, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	e = o
	f = d
	g = l
	h = 0
c:
	m.StepsLeft = b - 1
	Fn691(m, g, e, 0, h, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(v-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	B = Fn1891(m, c, k, p, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 7 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	q = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b - 1
	G = Fn4602(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto d
e:
	i = 2
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = 0
		e = j
		f = 0
		g = 1
		h = j
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	e = 1
	f = k
	g = l
	h = 6
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = n
	goto d
}
func Fn1728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, c, d, w, x, i, j, y, e, z, A, k, B, C, f int32
	var D, l, n, E, F, G, g, o, H, I, J, p, q, r, s, t int32
	var u, K int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == h {
		goto e
	}
	i = 1
	if base.B2i32(d != i)&base.B2i32(uint32(d) < 3) == 0 {
		goto f
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	B = Fn715(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = e
		q = k
		goto c
	}
h:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	E = Fn715(m, f, c+8, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		p = f
		q = n
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = G
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g < o {
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn1725(m, o, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn1724(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn691(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	j = 2
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	s = i
	t = h
	goto d
c:
	r = p
	s = 9
	t = q
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	g = l
	goto j
k:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8972680, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1791(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, r, K, s, t, L, N, c, u, e, O, P, Q, R, S int32
	var v, w, x, y, z, A, T, d, U, V, f, W, i, j, B, X int32
	var Y, k, l, C, Z, aa, n, o, ab, ac, ad, ae, D, g, E, F int32
	var G, af, p, H, ag, h, ah, I int32
	var ai int64
	q = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != q {
		goto g
	}
	t = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 10 {
		goto h
	}
	c = t
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto j
	}
	w = u
k:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
l:
	m.StepsLeft = b - 1
	Fn691(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1792(m, c, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 != 0 {
		goto n
	}
	k = f
	l = f*24 - 16
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	C = k - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+l))))
	if aa == 0 {
		k = C
		l = l - 24
		goto o
	}
	n = C
d:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+27)))
	if ae == 0 {
		goto p
	}
e:
	D = 0
	m.StepsLeft = b - 1
	g = Fn1794(m, d, D)
	a = m.M
	b = m.StepsLeft
	if g == D {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&65280 == 0 {
		h = g
		goto f
	}
	if E&255 == 10 {
		goto r
	}
	p = g
s:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
	h = p
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ai
	I = ah
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	c = N + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	n = f
	goto d
n:
	i = f
	j = f<<4 - 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	B = i - 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+j))))
	if Y == 0 {
		i = B
		j = j - 16
		goto u
	}
	n = B
	goto d
q:
	I = 2
	goto t
r:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = F + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if af == 0 {
		h = G
		goto f
	}
	p = G
	goto s
}
func Fn1795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, r, N, s, t, O, P, c, u, e, Q, R, S, T, U int32
	var v, w, x, y, z, A, V, d, W, X, B, f, C, Y, i, j int32
	var D, Z, aa, k, l, E, ab, ac, n, o, ad, ae, af, ag, F, g int32
	var G, H, I, ah, p, J, ai, h, aj, K int32
	var ak int64
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != q {
		goto g
	}
	t = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 10 {
		goto h
	}
	c = t
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto j
	}
	w = u
k:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
l:
	m.StepsLeft = b - 1
	Fn691(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1792(m, c, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if X == 0 {
		goto m
	}
	B = d + 32
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(C) {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 1 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+27)))
	if ag == 0 {
		goto p
	}
c:
	F = 0
	m.StepsLeft = b - 1
	g = Fn1794(m, d, F)
	a = m.M
	b = m.StepsLeft
	if g == F {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G&65280 == 0 {
		h = g
		goto d
	}
	if G&255 == 10 {
		goto r
	}
	p = g
s:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	h = p
d:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ak
	K = aj
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	c = P + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Q) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y&4 != 0 {
		goto u
	}
	k = f
	l = f*24 - 16
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	E = k - 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+l))))
	if ac == 0 {
		k = E
		l = l - 24
		goto v
	}
	n = E
f:
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	goto o
e:
	n = C
	goto f
u:
	i = f
	j = f<<4 - 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto e
	}
	D = i - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+j))))
	if aa == 0 {
		i = D
		j = j - 16
		goto w
	}
	n = D
	goto f
q:
	K = 2
	goto t
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = H + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if ah == 0 {
		h = I
		goto d
	}
	p = I
	goto s
}
func Fn1796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, y, T, z, A, U, V, d, B, h, W, X, Y, Z, aa int32
	var C, D, E, F, G, H, ab, c, ac, ad, I, e, f, n, ae, J int32
	var j, o, af, ag, k, p, ah, ai, g, q, r, K, aj, ak, s, t int32
	var L, al, am, u, v, an, ao, ap, aq, i, N, O, P, ar, w, Q int32
	var as, l, at, R int32
	var au int64
	x = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != x {
		goto j
	}
	A = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 10 {
		goto k
	}
	d = A
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 7 {
		goto m
	}
	D = B
n:
	if D == 8 {
		goto a
	}
	E = 1
	F = d
	G = 9
	H = 6
o:
	m.StepsLeft = b - 1
	Fn691(m, G, E, 0, H, F)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn1792(m, d, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == 0 {
		goto p
	}
	I = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(f) < uint32(e) {
		goto q
	}
	n = f
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ae & 4
	if J != 0 {
		goto s
	}
	k = f
	p = f*24 + 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == n {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+p))))
	if ai != 0 {
		g = k
		goto d
	}
	k = k + 1
	p = p + 24
	goto t
j:
	y = 1
	m.StepsLeft = b - 1
	Fn690(m, y, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		z = 0
		E = z
		F = 0
		G = x
		H = z
		goto o
	}
b:
	m.StepsLeft = b
	return
k:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	d = V + 8
	goto l
m:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(W) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 7 {
		goto a
	}
	D = C
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ao == 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+27)))
	if aq == 0 {
		goto u
	}
f:
	m.StepsLeft = b - 1
	i = Fn1794(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N&65280 == 0 {
		l = i
		goto g
	}
	if N&255 == 10 {
		goto w
	}
	w = i
x:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	l = w
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	R = at
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
u:
	m.StepsLeft = b
	return
q:
	n = e
	goto r
c:
	goto e
d:
	if uint32(e) <= uint32(g) {
		goto c
	}
	if J != 0 {
		goto z
	}
	s = g
	t = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == e-1 {
		goto h
	}
	L = s + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+t))))
	if am == 0 {
		s = L
		t = t + 24
		goto A
	}
	u = L
i:
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	goto e
s:
	j = f
	o = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == n {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+o))))
	if ag != 0 {
		g = j
		goto d
	}
	j = j + 1
	o = o + 16
	goto B
h:
	u = e
	goto i
z:
	q = g
	r = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == e-1 {
		goto h
	}
	K = q + 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+r))))
	if ak == 0 {
		q = K
		r = r + 16
		goto C
	}
	u = K
	goto i
v:
	R = 2
	goto y
w:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = O + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if ar == 0 {
		l = P
		goto g
	}
	w = P
	goto x
}
func Fn1797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, r, I, s, t, J, K, c, u, e, L, N, O, P, Q int32
	var v, w, x, y, z, A, R, d, S, T, B, g, U, l, h, V int32
	var W, n, i, X, Y, j, o, Z, aa, ab, ac, f, C, D, E, ad int32
	var p, F, ae, k, af, G int32
	var ag int64
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != q {
		goto f
	}
	t = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 10 {
		goto g
	}
	c = t
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto i
	}
	w = u
j:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
k:
	m.StepsLeft = b - 1
	Fn691(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn1792(m, c, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == 0 {
		goto l
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 != 0 {
		goto m
	}
	n = 8
	i = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == g {
		j = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+n))))
	if Y != 0 {
		goto o
	}
	n = n + 24
	i = i + 1
	goto n
f:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto k
	}
c:
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	c = K + 8
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(L) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+27)))
	if ac == 0 {
		goto q
	}
d:
	m.StepsLeft = b - 1
	f = Fn1794(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&65280 == 0 {
		k = f
		goto e
	}
	if C&255 == 10 {
		goto s
	}
	p = f
t:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	k = p
e:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	G = af
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
q:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = j
	goto p
m:
	l = 8
	h = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == g {
		j = g
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+l))))
	if W == 0 {
		l = l + 16
		h = h + 1
		goto v
	}
	j = h
	goto b
o:
	j = i
	goto b
r:
	G = 2
	goto u
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = D + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ad == 0 {
		k = E
		goto e
	}
	p = E
	goto t
}
func Fn1947(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, i, q, j, e, f, g, r, c, k, s, l, t, u, d int32
	var n, v, o, w, x, y int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		goto d
	}
e:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(y)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4614(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4982(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	e = j
	f = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(r) <= uint32(f) {
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(g+e)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	l = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(u+e+4)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	o = v - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = e + 8
	f = f + 1
	goto h
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn23726(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
i:
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto e
j:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
l:
	m.StepsLeft = a - 1
	Fn23726(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
}
func Fn2006(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, j, g, A, o, B, C, c, p, d, D, k, l, h, E, q int32
	var F, G, e, r, H, I, s, J, t, u, v, w, f, i, K, x int32
	var L, N, n, O, P, Q, R int32
	var y int64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if z&2 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	B = Fn5038(m, 1, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
h:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p <= 0 {
		goto i
	}
	d = p
j:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	k = int32(uint32(D&2) >> 1)
	if k != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn5038(m, 1, 48)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
l:
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = I & 2
	if e == 0 {
		goto o
	}
	if s != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	L = Fn5038(m, d, 8)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = L
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return -1
g:
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = a - 1
	g = Fn23725(m, j)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g-4))))
	o = 0
	if base.B2i32(A&3 == o)|base.B2i32(j == o) != 0 {
		goto c
	}
	base.MemoryFill(m, g, int32(0), j)
c:
	c = g
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	d = 64
	goto j
k:
	l = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(48)))
	m.StepsLeft = a - 1
	h = Fn23725(m, l)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h-4))))
	q = 0
	if base.B2i32(E&3 == q)|base.B2i32(l == q) != 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), l)
d:
	e = h
	goto l
m:
	if d <= 0 {
		goto s
	}
	r = d
t:
	m.StepsLeft = a - 1
	Fn4555(m, e, r, 0, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(e)+44)) = uint8(k)
	goto n
s:
	r = 64
	goto t
o:
	if s != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
p:
	t = 8
	u = 0
	if d == u {
		f = u
		goto e
	}
	y = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(t)
	v = base.I32_wrap_i64(y)
	if uint32(d|t) < 65536 {
		f = v
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(y)>>32)) != 0 {
		goto v
	}
	w = v
w:
	f = w
e:
	m.StepsLeft = a - 1
	i = Fn23725(m, f)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i-4))))
	x = 0
	if base.B2i32(K&3 == x)|base.B2i32(f == x) != 0 {
		goto f
	}
	base.MemoryFill(m, i, int32(0), f)
f:
	n = i
	goto q
v:
	w = -1
	goto w
r:
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn2003(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if Q&2 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
y:
	goto b
x:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto y
}
func Fn2072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, o, c, S, T, p, B, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ao, f, ae, af, ap, aq, ar, as, at, au, av, aw, ax, ag int32
	var r, s, t, u, v, w, x, y, C, g, ah, z, h, D, d, E int32
	var A, F, e, G, i, H, j, I, k, J, K, L, N, O, ay, az int32
	var ai, l, aA, aB, P, aj, Q, ak, al, n, am, an int32
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = R + o
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(c) < uint32(R) {
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
		p = T
	} else {
		p = S
	}
	B = l0 + 44
	U = 56
	if uint32(o) < uint32(U) {
		q = U
	} else {
		q = 120
	}
	V = q - o
	if V != 0 {
		base.MemoryCopy(m, B+o, int32(9690176), V)
	} else {
	}
	W = B + q
	X = 5
	Y = 65280
	Z = 11
	aa = 16711680
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = int32(uint32(c)>>21)&255 | (int32(uint32(c)>>(uint(X)%32))&Y | (c<<(uint(Z)%32)&aa | c<<27))
	ab = p << 3
	ac = 24
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(uint32(p)>>(uint(X)%32))&Y | (p<<(uint(Z)%32)&aa | (ab|int32(uint32(c)>>29))<<(uint(ac)%32)) | int32(uint32(ab)>>(uint(ac)%32))
	ad = q + 8
	ao = m.G0
	f = ao - 256
	m.G0 = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = ae + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	if uint32(af) < uint32(ae) {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + 1
	} else {
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = B
	r = aq
	s = ar
	t = as
	u = at
	v = au
	w = av
	x = aw
	y = ax
	C = int32(uint32(ad) >> 2)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if C != 0 {
			g = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ah = ag + g
				if g == 64 {
					break
				}
				ak = *(*int32)(unsafe.Add(a, uint32(ah)))
				al = 16711935
				*(*int32)(unsafe.Add(a, uint32(g+f))) = base.I32_rotr(ak&al, int32(8)) | base.I32_rotr(ak, int32(24))&al
				g = g + 4
				continue
				break
			}
			z = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if z == 192 {
					break
				}
				l = z + f
				aA = *(*int32)(unsafe.Add(a, uint32(l)))
				aB = *(*int32)(unsafe.Add(a, uint32(l+36)))
				P = *(*int32)(unsafe.Add(a, uint32(l+56)))
				aj = 4
				Q = *(*int32)(unsafe.Add(a, uint32(l+aj)))
				*(*int32)(unsafe.Add(a, uint32(l - -64))) = aA + (aB + (base.I32_rotl(P, int32(15)) ^ base.I32_rotl(P, int32(13)) ^ int32(uint32(P)>>10))) + (base.I32_rotl(Q, int32(25)) ^ base.I32_rotl(Q, int32(14)) ^ int32(uint32(Q)>>3))
				z = z + aj
				continue
				break
			}
			D = 0
			E = u
			F = t
			G = y
			H = x
			I = w
			J = s
			L = r
			O = v
			h = D
			d = E
			A = F
			e = G
			i = H
			j = I
			k = J
			K = L
			N = O
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h != 256 {
					ay = *(*int32)(unsafe.Add(a, uint32(h+f)))
					az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
					ai = ay + (az + ((A^k)&d ^ k + K + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7)))))
					D = h + 4
					E = ai + N
					F = d
					G = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (i&j ^ e&(i^j)) + ai
					H = e
					I = i
					J = A
					L = k
					O = j
					h = D
					d = E
					A = F
					e = G
					i = H
					j = I
					k = J
					K = L
					N = O
					continue
				}
				break
				break
			}
			ag = ah
			r = r + K
			s = k + s
			t = A + t
			u = d + u
			v = v + N
			w = j + w
			x = i + x
			y = e + y
			C = C - 16
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = f + 256
	n = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if n != 32 {
			am = *(*int32)(unsafe.Add(a, uint32(l0+n)))
			an = 16711935
			*(*int32)(unsafe.Add(a, uint32(l1+n))) = base.I32_rotr(am&an, int32(8)) | base.I32_rotr(am, int32(24))&an
			n = n + 4
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var h, A, c, p, e, f, i, j, g, d, k, l, n, q, r, B int32
	var s, t, u, v, C, w, x, o, y, D, E, z int32
	h = 0
	A = m.G0
	c = A - 16
	p = l0
	e = h
	f = h
	i = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 18 {
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
			j = 0
			g = j
			d = p
			k = j
			l = j
			n = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 4 {
					q = 8
					r = l << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					s = r | B
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
					t = k << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
					u = int32(*(*int8)(unsafe.Add(a, uint32(d))))
					v = t | u
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
					C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					if C != 0 {
						w = d + 1
					} else {
						w = l0
					}
					if g != 0 {
						x = u & 128
					} else {
						x = 0
					}
					g = g + 1
					d = w
					k = v
					l = s
					n = x | n
					continue
				}
				break
				break
			}
			o = e << 2
			y = *(*int32)(unsafe.Add(a, uint32(c+8+l3&1<<2)))
			*(*int32)(unsafe.Add(a, uint32(l1+o))) = y
			D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
			*(*int32)(unsafe.Add(a, uint32(l2+o))) = y ^ D
			p = d
			e = e + 1
			f = k ^ l | f
			i = n
			continue
		}
		break
		break
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 65536
	*(*int32)(unsafe.Add(a, uint32(l2))) = E ^ (z-(f&65535|int32(uint32(f)>>16)))&(l3<<15&(i<<9))&z
	m.StepsLeft = b
	return
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var ai, aj, ak, s, al, t, cA, am, d, b, cB, f, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, an, ao, ap, v, w int32
	var aq, cR, ar, e, c, cS, g, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, as, x, at, y, c8, z, r, A, c9, u int32
	var da, au, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, av int64
	var B, C, D, E, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, do int64
	var dp, dq, dr, aH, i, aI, aJ, j, aK, aL, ds, dt, aM, aN, aO, aP int64
	var aQ, k, aR, aS, l, aT, aU, du, dv, aV, aW, aX, aY, aZ, a0, a1 int64
	var dw, dx, a2, a3, a4, a5, a6, a7, a8, a9, ba, F, G, H, bb, dy int64
	var dz, bc, bd, be, bf, bg, bh, bi, I, J, K, bj, dA, dB, bk, bl int64
	var bm, bn, bo, bp, L, N, O, bq, dC, dD, br, bs, bt, bu, bv, P int64
	var Q, R, bw, dE, dF, dG, dH, dI, dJ, dK, dL, bx, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, by, S, T, U, V, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, dZ, d0, d1, d2, bK, n, bL int64
	var bM, o, bN, bO, d3, d4, bP, bQ, bR, bS, bT, p, bU, bV, q, bW int64
	var bX, d5, d6, bY, bZ, b0, b1, b2, b3, b4, d7, d8, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, W, X, Y, ce, d9, ea, cf, cg, ch, ci, cj int64
	var ck, cl, Z, aa, ab, cm, eb, ec, cn, co, cp, cq, cr, cs, ac, ad int64
	var ae, ct, ed, ee, cu, cv, cw, cx, cy, af, ag, ah, cz, ef, eg, eh int64
	var ei, ej, ek, el, em int64
	ai = 0
	if l2 == ai {
		u = ai
	} else {
		aj = -1
		ak = 0
		if base.B2i32(l0 == ak)|base.B2i32(l1 == ak) != 0 {
			u = aj
		} else {
			da = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			if da != 0 {
				u = aj
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+224))
				if uint32(s+l2) < 129 {
					z = l1
					r = l2
					A = s
				} else {
					al = l0 + 96
					t = 128 - s
					if t != 0 {
						base.MemoryCopy(m, s+al, l1, t)
					} else {
					}
					au = *(*int64)(unsafe.Add(a, uint32(l0)+64))
					*(*int64)(unsafe.Add(a, uint32(l0)+64)) = au + 128
					db = *(*int64)(unsafe.Add(a, uint32(l0)+72))
					*(*int64)(unsafe.Add(a, uint32(l0)+72)) = db + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(au)))
					cA = m.G0
					am = 128
					d = cA - am
					base.MemoryCopy(m, d, al, am)
					dc = *(*int64)(unsafe.Add(a, uint32(l0)+88))
					dd = *(*int64)(unsafe.Add(a, uint32(l0)+80))
					de = *(*int64)(unsafe.Add(a, uint32(l0)+72))
					df = *(*int64)(unsafe.Add(a, uint32(l0)+64))
					dg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
					dh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
					di = *(*int64)(unsafe.Add(a, uint32(l0)+40))
					dj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					dk = *(*int64)(unsafe.Add(a, uint32(l0)+24))
					dl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
					dm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
					dn = *(*int64)(unsafe.Add(a, uint32(l0)))
					b = 0
					av = dn
					B = dg
					C = dh
					D = di
					E = dj
					aw = dc ^ 6620516959819538809
					ax = de ^ -7276294671716946913
					ay = df ^ 5840696475078001361
					az = dk
					aA = dl
					aB = dm
					aC = -6534734903238641935
					aD = dd ^ 2270897969802886507
					aE = 4354685564936845355
					aF = -4942790177534073029
					aG = 7640891576956012808
					for {
						h--
						if h < 0 {
							h = base.StepsOut(m, h)
						}
						cB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
						f = 3
						do = *(*int64)(unsafe.Add(a, uint32(d+cB<<(uint(f)%32))))
						cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
						dp = *(*int64)(unsafe.Add(a, uint32(d+cC<<(uint(f)%32))))
						cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
						dq = *(*int64)(unsafe.Add(a, uint32(d+cD<<(uint(f)%32))))
						cE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
						dr = *(*int64)(unsafe.Add(a, uint32(d+cE<<(uint(f)%32))))
						aH = dr + (B + az)
						i = 32
						aI = base.I64_rotl(aw^aH, i)
						aJ = aC + aI
						j = 40
						aK = base.I64_rotl(B^aJ, j)
						aL = dq + (aK + aH)
						cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
						ds = *(*int64)(unsafe.Add(a, uint32(d+cF<<(uint(f)%32))))
						cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
						dt = *(*int64)(unsafe.Add(a, uint32(d+cG<<(uint(f)%32))))
						aM = dt + (av + E)
						aN = base.I64_rotl(ay^aM, i)
						aO = aG + aN
						aP = base.I64_rotl(E^aO, j)
						aQ = ds + (aP + aM)
						k = 48
						aR = base.I64_rotl(aQ^aN, k)
						aS = aR + aO
						l = 1
						aT = base.I64_rotl(aS^aP, l)
						aU = dp + (aL + aT)
						cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
						du = *(*int64)(unsafe.Add(a, uint32(d+cH<<(uint(f)%32))))
						cI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
						dv = *(*int64)(unsafe.Add(a, uint32(d+cI<<(uint(f)%32))))
						aV = dv + (C + aA)
						aW = base.I64_rotl(aD^aV, i)
						aX = aE + aW
						aY = base.I64_rotl(C^aX, j)
						aZ = du + (aY + aV)
						a0 = base.I64_rotl(aZ^aW, k)
						a1 = base.I64_rotl(aU^a0, i)
						cJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
						dw = *(*int64)(unsafe.Add(a, uint32(d+cJ<<(uint(f)%32))))
						cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
						dx = *(*int64)(unsafe.Add(a, uint32(d+cK<<(uint(f)%32))))
						a2 = dx + (D + aB)
						a3 = base.I64_rotl(ax^a2, i)
						a4 = aF + a3
						a5 = base.I64_rotl(D^a4, j)
						a6 = dw + (a5 + a2)
						a7 = base.I64_rotl(a6^a3, k)
						a8 = a7 + a4
						a9 = a1 + a8
						ba = base.I64_rotl(a9^aT, j)
						F = do + (ba + aU)
						G = base.I64_rotl(F^a1, k)
						H = G + a9
						bb = base.I64_rotl(H^ba, l)
						cL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
						dy = *(*int64)(unsafe.Add(a, uint32(d+cL<<(uint(f)%32))))
						cM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
						dz = *(*int64)(unsafe.Add(a, uint32(d+cM<<(uint(f)%32))))
						bc = base.I64_rotl(aI^aL, k)
						bd = bc + aJ
						be = base.I64_rotl(bd^aK, l)
						bf = dz + (aZ + be)
						bg = base.I64_rotl(a7^bf, i)
						bh = aS + bg
						bi = base.I64_rotl(bh^be, j)
						I = dy + (bi + bf)
						J = base.I64_rotl(I^bg, k)
						K = J + bh
						bj = base.I64_rotl(K^bi, l)
						cN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
						dA = *(*int64)(unsafe.Add(a, uint32(d+cN<<(uint(f)%32))))
						cO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
						dB = *(*int64)(unsafe.Add(a, uint32(d+cO<<(uint(f)%32))))
						bk = aX + a0
						bl = base.I64_rotl(bk^aY, l)
						bm = dB + (a6 + bl)
						bn = base.I64_rotl(aR^bm, i)
						bo = bd + bn
						bp = base.I64_rotl(bo^bl, j)
						L = dA + (bp + bm)
						N = base.I64_rotl(L^bn, k)
						O = N + bo
						bq = base.I64_rotl(O^bp, l)
						cP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
						dC = *(*int64)(unsafe.Add(a, uint32(d+cP<<(uint(f)%32))))
						cQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
						dD = *(*int64)(unsafe.Add(a, uint32(d+cQ<<(uint(f)%32))))
						br = base.I64_rotl(a5^a8, l)
						bs = dD + (br + aQ)
						bt = base.I64_rotl(bc^bs, i)
						bu = bk + bt
						bv = base.I64_rotl(bu^br, j)
						P = dC + (bv + bs)
						Q = base.I64_rotl(P^bt, k)
						R = Q + bu
						bw = base.I64_rotl(R^bv, l)
						an = b - -64
						if an != 768 {
							b = an
							av = P
							B = bj
							C = bq
							D = bw
							E = bb
							aw = Q
							ax = J
							ay = N
							az = F
							aA = I
							aB = L
							aC = O
							aD = G
							aE = R
							aF = H
							aG = K
							continue
						}
						break
						break
					}
					dE = *(*int64)(unsafe.Add(a, uint32(l0)))
					*(*int64)(unsafe.Add(a, uint32(l0))) = P ^ dE ^ K
					dF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L ^ dF ^ H
					dG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I ^ dG ^ R
					dH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F ^ dH ^ O
					dI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb ^ dI ^ N
					dJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
					*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bw ^ dJ ^ J
					dK = *(*int64)(unsafe.Add(a, uint32(l0)+48))
					*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bq ^ dK ^ G
					dL = *(*int64)(unsafe.Add(a, uint32(l0)+56))
					*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bj ^ dL ^ Q
					ao = 0
					*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ao
					ap = l1 + t
					v = l2 - t
					if uint32(v) < 129 {
						z = ap
						r = v
						A = ao
					} else {
						w = ap
						aq = v
						for {
							h--
							if h < 0 {
								h = base.StepsOut(m, h)
							}
							bx = *(*int64)(unsafe.Add(a, uint32(l0)+64))
							*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bx + 128
							dM = *(*int64)(unsafe.Add(a, uint32(l0)+72))
							*(*int64)(unsafe.Add(a, uint32(l0)+72)) = dM + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(bx)))
							cR = m.G0
							ar = 128
							e = cR - ar
							base.MemoryCopy(m, e, w, ar)
							dN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
							dO = *(*int64)(unsafe.Add(a, uint32(l0)+80))
							dP = *(*int64)(unsafe.Add(a, uint32(l0)+72))
							dQ = *(*int64)(unsafe.Add(a, uint32(l0)+64))
							dR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
							dS = *(*int64)(unsafe.Add(a, uint32(l0)+48))
							dT = *(*int64)(unsafe.Add(a, uint32(l0)+40))
							dU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
							dV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
							dW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
							dX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
							dY = *(*int64)(unsafe.Add(a, uint32(l0)))
							c = 0
							by = dY
							S = dR
							T = dS
							U = dT
							V = dU
							bz = dN ^ 6620516959819538809
							bA = dP ^ -7276294671716946913
							bB = dQ ^ 5840696475078001361
							bC = dV
							bD = dW
							bE = dX
							bF = -6534734903238641935
							bG = dO ^ 2270897969802886507
							bH = 4354685564936845355
							bI = -4942790177534073029
							bJ = 7640891576956012808
							for {
								h--
								if h < 0 {
									h = base.StepsOut(m, h)
								}
								cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
								g = 3
								dZ = *(*int64)(unsafe.Add(a, uint32(e+cS<<(uint(g)%32))))
								cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
								d0 = *(*int64)(unsafe.Add(a, uint32(e+cT<<(uint(g)%32))))
								cU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
								d1 = *(*int64)(unsafe.Add(a, uint32(e+cU<<(uint(g)%32))))
								cV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
								d2 = *(*int64)(unsafe.Add(a, uint32(e+cV<<(uint(g)%32))))
								bK = d2 + (S + bC)
								n = 32
								bL = base.I64_rotl(bz^bK, n)
								bM = bF + bL
								o = 40
								bN = base.I64_rotl(S^bM, o)
								bO = d1 + (bN + bK)
								cW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
								d3 = *(*int64)(unsafe.Add(a, uint32(e+cW<<(uint(g)%32))))
								cX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
								d4 = *(*int64)(unsafe.Add(a, uint32(e+cX<<(uint(g)%32))))
								bP = d4 + (by + V)
								bQ = base.I64_rotl(bB^bP, n)
								bR = bJ + bQ
								bS = base.I64_rotl(V^bR, o)
								bT = d3 + (bS + bP)
								p = 48
								bU = base.I64_rotl(bT^bQ, p)
								bV = bU + bR
								q = 1
								bW = base.I64_rotl(bV^bS, q)
								bX = d0 + (bO + bW)
								cY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
								d5 = *(*int64)(unsafe.Add(a, uint32(e+cY<<(uint(g)%32))))
								cZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
								d6 = *(*int64)(unsafe.Add(a, uint32(e+cZ<<(uint(g)%32))))
								bY = d6 + (T + bD)
								bZ = base.I64_rotl(bG^bY, n)
								b0 = bH + bZ
								b1 = base.I64_rotl(T^b0, o)
								b2 = d5 + (b1 + bY)
								b3 = base.I64_rotl(b2^bZ, p)
								b4 = base.I64_rotl(bX^b3, n)
								c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
								d7 = *(*int64)(unsafe.Add(a, uint32(e+c0<<(uint(g)%32))))
								c1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
								d8 = *(*int64)(unsafe.Add(a, uint32(e+c1<<(uint(g)%32))))
								b5 = d8 + (U + bE)
								b6 = base.I64_rotl(bA^b5, n)
								b7 = bI + b6
								b8 = base.I64_rotl(U^b7, o)
								b9 = d7 + (b8 + b5)
								ca = base.I64_rotl(b9^b6, p)
								cb = ca + b7
								cc = b4 + cb
								cd = base.I64_rotl(cc^bW, o)
								W = dZ + (cd + bX)
								X = base.I64_rotl(W^b4, p)
								Y = X + cc
								ce = base.I64_rotl(Y^cd, q)
								c2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
								d9 = *(*int64)(unsafe.Add(a, uint32(e+c2<<(uint(g)%32))))
								c3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
								ea = *(*int64)(unsafe.Add(a, uint32(e+c3<<(uint(g)%32))))
								cf = base.I64_rotl(bL^bO, p)
								cg = cf + bM
								ch = base.I64_rotl(cg^bN, q)
								ci = ea + (b2 + ch)
								cj = base.I64_rotl(ca^ci, n)
								ck = bV + cj
								cl = base.I64_rotl(ck^ch, o)
								Z = d9 + (cl + ci)
								aa = base.I64_rotl(Z^cj, p)
								ab = aa + ck
								cm = base.I64_rotl(ab^cl, q)
								c4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
								eb = *(*int64)(unsafe.Add(a, uint32(e+c4<<(uint(g)%32))))
								c5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
								ec = *(*int64)(unsafe.Add(a, uint32(e+c5<<(uint(g)%32))))
								cn = b0 + b3
								co = base.I64_rotl(cn^b1, q)
								cp = ec + (b9 + co)
								cq = base.I64_rotl(bU^cp, n)
								cr = cg + cq
								cs = base.I64_rotl(cr^co, o)
								ac = eb + (cs + cp)
								ad = base.I64_rotl(ac^cq, p)
								ae = ad + cr
								ct = base.I64_rotl(ae^cs, q)
								c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
								ed = *(*int64)(unsafe.Add(a, uint32(e+c6<<(uint(g)%32))))
								c7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
								ee = *(*int64)(unsafe.Add(a, uint32(e+c7<<(uint(g)%32))))
								cu = base.I64_rotl(b8^cb, q)
								cv = ee + (cu + bT)
								cw = base.I64_rotl(cf^cv, n)
								cx = cn + cw
								cy = base.I64_rotl(cx^cu, o)
								af = ed + (cy + cv)
								ag = base.I64_rotl(af^cw, p)
								ah = ag + cx
								cz = base.I64_rotl(ah^cy, q)
								as = c - -64
								if as != 768 {
									c = as
									by = af
									S = cm
									T = ct
									U = cz
									V = ce
									bz = ag
									bA = aa
									bB = ad
									bC = W
									bD = Z
									bE = ac
									bF = ae
									bG = X
									bH = ah
									bI = Y
									bJ = ab
									continue
								}
								break
								break
							}
							ef = *(*int64)(unsafe.Add(a, uint32(l0)))
							*(*int64)(unsafe.Add(a, uint32(l0))) = af ^ ef ^ ab
							eg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
							*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac ^ eg ^ Y
							eh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
							*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z ^ eh ^ ah
							ei = *(*int64)(unsafe.Add(a, uint32(l0)+24))
							*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W ^ ei ^ ae
							ej = *(*int64)(unsafe.Add(a, uint32(l0)+32))
							*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ce ^ ej ^ ad
							ek = *(*int64)(unsafe.Add(a, uint32(l0)+40))
							*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cz ^ ek ^ aa
							el = *(*int64)(unsafe.Add(a, uint32(l0)+48))
							*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ct ^ el ^ X
							em = *(*int64)(unsafe.Add(a, uint32(l0)+56))
							*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cm ^ em ^ ag
							x = 128
							at = w + x
							y = aq - x
							if uint32(x) < uint32(y) {
								w = at
								aq = y
								continue
							}
							break
							break
						}
						c8 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
						z = at
						r = y
						A = c8
					}
				}
				if r != 0 {
					base.MemoryCopy(m, l0+A+96, z, r)
				} else {
				}
				c9 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
				*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c9 + r
				u = 0
			}
		}
	}
	m.StepsLeft = h
	return u
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Z, J, c, y, d, n, aa, K, o, z, p, ab, L, q, A int32
	var r, ac, B, s, C, t, ad, N, O, e, f, j, ae, u, D, af int32
	var P, Q, R, S, E, T, F, g, h, v, U, ag, V, W, w, k int32
	var ah, X, ai, i, l, aj, Y, ak, al, G, H, I int32
	m.StepsLeft = b - 1
	x = Fn2329(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if x == 0 {
		goto h
	}
	J = 1
	c = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if c == 0 {
		I = J
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		I = J
		goto d
	}
	d = y - c
	n = 0
	if base.B2i32(c&3 == n)|base.B2i32(d == n) == n {
		goto i
	}
	e = c
	f = d
	j = base.B2i32(d != n)
b:
	if j == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(58 == ae)|base.B2i32(uint32(f) < 4) == 0 {
		goto j
	}
	T = e
	F = f
k:
	if F == 0 {
		goto e
	}
	g = T
	h = F
a:
	v = g
	U = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 58 == ag {
		goto m
	}
	V = 1
	W = U - V
	if W != 0 {
		v = v + V
		U = W
		goto l
	}
e:
	w = 0
n:
	if w|base.B2i32(c == y) == 0 {
		goto o
	}
	if w == 0 {
		goto f
	}
	i = w - c
	if i <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn5030(m, i&2147483640+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	Y = l + 16
	if i != 0 {
		goto p
	}
q:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(ak)
	G = l
	H = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	I = H
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = I
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return -1
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 58 {
		goto r
	}
	K = 1
	o = d - K
	z = 0
	p = c + K
	if base.B2i32(p&3 == z)|base.B2i32(o == z) != 0 {
		e = p
		f = o
		j = base.B2i32(o != z)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 58 {
		g = p
		h = o
		goto a
	}
	L = 2
	q = d - L
	A = 0
	r = c + L
	if base.B2i32(r&3 == A)|base.B2i32(q == A) != 0 {
		e = r
		f = q
		j = base.B2i32(q != A)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ac == 58 {
		g = r
		h = q
		goto a
	}
	B = 3
	s = d - B
	C = 0
	t = c + B
	if base.B2i32(t&B == C)|base.B2i32(s == C) != 0 {
		e = t
		f = s
		j = base.B2i32(s != C)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ad == 58 {
		g = t
		h = s
		goto a
	}
	N = 4
	O = d - N
	e = c + N
	f = O
	j = base.B2i32(O != 0)
	goto b
r:
	g = c
	h = d
	goto a
j:
	u = e
	D = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	P = af ^ 976894522
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = u
		h = D
		goto a
	}
	R = 4
	S = u + R
	E = D - R
	if 3 < uint32(E) {
		u = S
		D = E
		goto s
	}
	T = S
	F = E
	goto k
m:
	w = v
	goto n
o:
	m.StepsLeft = b - 1
	k = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if d != 0 {
		goto t
	}
u:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(ai)
	G = k
	H = 262
	goto g
t:
	base.MemoryCopy(m, X, c, d)
	goto u
f:
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	G = al
	H = 6
	goto g
p:
	base.MemoryCopy(m, Y, c, i)
	goto q
}
func Fn2649(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l0-160) <= 2096991 {
		goto a
	}
	b = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&b)+uint32(_consts[69]))))
	c = base.B2i32(d != b)
b:
	return c
a:
	a = 2
	if base.B2i32(l0&2095104 == 55296)|base.B2i32(1114111 < uint32(l0))|(base.B2i32(uint32(l0-64976) < 32)|base.B2i32(uint32(l0-65534) < uint32(a)))|(base.B2i32(uint32(l0-131070) < uint32(a))|base.B2i32(uint32(l0-196606) < uint32(a))|(base.B2i32(uint32(l0-262142) < uint32(a))|base.B2i32(uint32(l0-327678) < uint32(a))))|(base.B2i32(uint32(l0-393214) < uint32(a))|base.B2i32(uint32(l0-458750) < uint32(a))|(base.B2i32(uint32(l0-524286) < uint32(a))|base.B2i32(uint32(l0-589822) < uint32(a)))|(base.B2i32(uint32(l0-655358) < uint32(a))|base.B2i32(uint32(l0-720894) < uint32(a))|(base.B2i32(uint32(l0-786430) < uint32(a))|base.B2i32(uint32(l0-851966) < uint32(a)))))|(base.B2i32(uint32(l0-917502) < uint32(a))|base.B2i32(uint32(l0-983038) < uint32(a))|(base.B2i32(uint32(l0-1048574) < uint32(a))|base.B2i32(uint32(l0-1114110) < uint32(a)))) != 0 {
		c = 0
		goto b
	}
	return 1
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, h, t, i, u, d, v, j, w, x, k, y, z, A int32
	var l, n, B, C, o, D, E, F, e, G, p, H, q, r, f, I int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 1 {
	case 0:
		goto f
	default:
	case 3:
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	y = Fn715(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		q = d
		r = 9
		f = k
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A
h:
	m.StepsLeft = b - 1
	B = m.T0[l2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn812(m, D, o, 8430649, 4, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if p&65280 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m, r, f, 0, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		q = g
		r = h
		f = g
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = l
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	Fn809(m, w, j, 8430649, 4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, h, r, s, t, u, v, i, d, w, j, e, x, y int32
	var z, k, A, B, C, g, l, n, D, o, E, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	if l2 != 4097 {
		f = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	r = Fn3179(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn3186(m, h, l1, 4096, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		f = -1
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	m.StepsLeft = a - 1
	d = Fn1611(m, l1, v, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if 4095 <= uint32(j) {
		goto d
	}
	e = j
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		goto f
	}
g:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	k = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[70]))) = uint8(B)
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = C
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 4097
	if g == 0 {
		f = l
		goto a
	}
	n = l1 - 1 + g
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	o = D - 9
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == 0) != 0 {
		f = l
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(E)
	g = g - 1
	goto h
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	e = 4095
	goto e
f:
	base.MemoryCopy(m, l1, d+16, e)
	goto g
}
func Fn2907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, l, y, d, n, z, f, A, o, B, g, p, C, q int32
	var D, E, e, r, F, s, t, G, u, i, H, I, J, K, v, h int32
	var L, w, j int32
	x = m.G0
	c = x - 32
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[72]))) = uint8(w)
	j = w
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto g
	}
	d = l0
	n = k
h:
	switch n - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		goto k
	}
	u = d
	i = s
l:
	switch i {
	case 0:
		v = 8615200
		goto e
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn686(m, i)
	a = m.M
	b = m.StepsLeft
	h = K
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4525(m, 8441190, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	j = -1
	goto d
a:
	r = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = e
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))) = uint8(F)
	j = 0
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto a
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	f = Fn345(m, z, c+28)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8831035, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p&64 != 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = f
		goto a
	}
	if p&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = f
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	d = l + 8
	n = y
	goto h
b:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	i = G
	goto l
e:
	h = v
	goto c
n:
	v = 8660671
	goto e
m:
	h = 8674610
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto c
}
func Fn2988(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, u, c, i, v, j, w, f, x, y, k, l, z, n, o, p int32
	var q, A, g, r, s, B, C, d, e, D, t, E int32
	h = 0
	u = m.G0
	c = u - 48
	m.G0 = c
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
		g = l
		goto c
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
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r != 4 {
		goto g
	}
	s = 1
h:
	m.StepsLeft = b - 1
	B = Fn23574(m, s, g+16, c, 40)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn23713(m, c)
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
	t = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(E)
	goto b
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
	g = y
	goto c
g:
	if r == 16 {
		s = 2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, t, c, d)
	goto k
}
func Fn3035(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, B, X, Y, Z, aa, ab, ac, ad, ae, e, k, af, ag, C, h int32
	var ah, ai, l, aj, ak, D, i, E, al, F, G, f, H, am, I, J int32
	var g, K, L, an, ao, ap, n, o, N, aq, O, ar, as, at, P, au int32
	var Q, av, j, p, q, r, aw, ax, ay, az, aA, aB, s, t, u, aC int32
	var R, v, w, x, S, T, U, y, V, z, aD, aE, aF, aG, W, aH int32
	var A, aI, b int32
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == d {
		goto g
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != Z {
		b = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != ab {
		b = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != ad {
		b = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == ae {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto i
	}
	h = e
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 0 {
		goto k
	}
	i = 0
l:
	E = 1
	if h != 0 {
		goto m
	}
	G = E
	f = ah
	H = e
n:
	if i != 0 {
		goto o
	}
	J = E
	g = ai
	K = e
p:
	if f == g {
		p = 1
		goto d
	}
	if J&((H|K)&G) == 0 {
		j = e
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L != an {
		j = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao != ap {
		j = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n != o {
		goto q
	}
r:
	if L == 2 {
		goto s
	}
	if h != 0 {
		goto t
	}
	P = f + 56
u:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if i != 0 {
		goto v
	}
	Q = g + 56
w:
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = base.B2i32(au == av)
c:
	p = j
d:
	if p != 0 {
		goto b
	}
	b = d
a:
	m.StepsLeft = c
	return b
b:
	W = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aH != W {
		b = W
		goto a
	}
	A = 0
	m.StepsLeft = c - 1
	Fn4521(m, A, 8748994, A)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto x
	}
	b = A
	goto a
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aw&4 == 0 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if ax&4 == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay != az {
		b = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aA != aB {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != aC {
		b = d
		goto a
	}
	R = 16
	v = 0
	if u == v {
		z = v
		goto f
	}
	w = s + R
	x = t + R
	S = u
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T == U {
		goto A
	}
	z = T - U
f:
	if z == 0 {
		goto b
	}
	b = d
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if X == 0 {
		goto y
	}
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = *(*int32)(unsafe.Add(a, _consts[73]))
	if af == ag {
		goto B
	}
	C = 0
C:
	h = C
	goto j
B:
	C = k
	goto C
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[73]))
	if aj == ak {
		goto D
	}
	D = 0
E:
	i = D
	goto l
D:
	D = l
	goto E
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	F = int32(uint32(al) >> 7)
	G = F
	f = h + 48
	H = F
	goto n
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+54)))
	I = int32(uint32(am) >> 7)
	J = I
	g = i + 48
	K = I
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if N != aq {
		j = e
		goto c
	}
	O = 16
	m.StepsLeft = c - 1
	ar = Fn23700(m, n+O, o+O, N)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		j = e
		goto c
	}
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)+68))
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	p = base.B2i32(as == at)
	goto d
t:
	P = h + 212
	goto u
v:
	Q = i + 212
	goto w
e:
	if q != r {
		b = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aD != aE {
		b = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF != aG {
		b = d
		goto a
	}
	goto b
A:
	y = 1
	V = S - y
	if V != 0 {
		w = w + y
		x = x + y
		S = V
		goto z
	}
	z = v
	goto f
x:
	m.StepsLeft = c
	return 0
}
func Fn3118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, k, w, l, x, y, e, z, A, B, C, n, o, p int32
	var q, f, r, D, E, s, F, G, H, I, t, u, J, K, g, h int32
	var i, j, L int32
	d = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto d
	}
	l = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto e
	}
f:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	if o != 0 {
		goto g
	}
	p = 9
h:
	if o != 0 {
		goto i
	}
	q = 14
j:
	g = p
	h = l
	i = n
	j = q
b:
	m.StepsLeft = b - 1
	Fn691(m, g, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		g = 1
		h = d
		i = d
		j = d
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto l
	}
	s = 2
	m.StepsLeft = b - 1
	F = Fn715(m, f, c+12, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = 9
		h = f
		i = s
		j = d
		goto b
	}
m:
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 2
	if k != t {
		goto n
	}
	u = 0
o:
	m.StepsLeft = b - 1
	Fn3117(m, r, I, t, u, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3104(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
e:
	y = *(*int32)(unsafe.Add(a, _consts[75]))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto c
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	p = n
	goto h
i:
	q = 0
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	goto m
n:
	u = l0 + 80
	goto o
}
func Fn3178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, g, d, j, k, l, n, o, e, p, q, f, r, h, s int32
	var t int32
	m.StepsLeft = b - 1
	c = Fn5042(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	m.StepsLeft = b - 1
	d = Fn3177(m, l0, g, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(l)
	if uint32(int32(uint32(l1)>>1)) <= uint32(d) {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn5035(m, c, 1, d, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = q & -513
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	f = Fn5030(m, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = d + 1
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return f
f:
	base.MemoryCopy(m, f+16, g, h)
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t - 1
	goto i
}
func Fn3318(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, p, k, g, e, q, f, l, r, c, d, s, t, u int32
	var v, w, x, y, z, n, A, o, B int32
	var C int64
	_ = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&1 != 0 {
		goto c
	}
	k = l0 + 24
	g = l0 + 28
d:
	e = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = base.B2i32(uint32(g) <= uint32(e))
	if uint32(g) <= uint32(e) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if l&128|base.B2i32(l&33554431 == 0) != 0 {
		e = e + 4
		goto e
	}
	r = m.G0
	c = r - 32
	m.G0 = c
	C = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	d = Fn4817(m, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	w = Fn4819(m, v, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	m.StepsLeft = b - 1
	Fn4523(m, 8829451, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
f:
	m.StepsLeft = b
	return q
c:
	i = h & -2
	j = i + 8
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	k = j
	g = j + p<<2
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4760(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = v
	c = t
b:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	if A != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn3344(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
e:
	e = d
	c = 0
	goto b
f:
	e = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if E == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, s, t, u, v, e, c, f, w, j, x, k, y int32
	var z, A, B, l, C, n, o, D, p, E, q, r, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4760(m, g, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = v
	c = t ^ 1
b:
	f = l0 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	if A != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn3344(m, l0, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
e:
	e = d
	c = 1
	goto b
f:
	e = d
	c = 0
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if E == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, k, c, l, s, f, n, t, u, d, v, w, x, y, e int32
	var z, g, A, B, h, o, C, D, i, E, p, F, q, G, H, I int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + r
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 10 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		d = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn3571(m, f, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = n
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + B
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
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
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[78])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto f
e:
	if l != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3321(m, k, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, t, u, d, i, j, v, w, e, x, k, y, l, z, A int32
	var g, B, c, n, o, C, D, E, F, G, p, H, I, h, J, q int32
	var K, r, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t == 12 {
		goto e
	}
	d = f
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if v == 0 {
		goto g
	}
	e = j
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 8 {
	case 0:
		l = d
		goto c
	default:
	case 2:
		goto i
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4697(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	d = u
	goto f
g:
	m.StepsLeft = b - 1
	Fn3321(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 46101488
		goto h
	}
b:
	m.StepsLeft = b
	return 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	g = Fn4720(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	c = g
	n = g
k:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+44))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, o, n, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 8 {
		goto a
	}
	l = k + 8
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	n = A
	goto k
}
func Fn3968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, q, c, r, s, f, t, i, u, j, v, w int32
	var x, y, g, z, A, d, B, C, k, D, E, h int32
	var F, G int64
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3340(m, l0+4, o, e+12, p+q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		h = l1 + 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8728327, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = E + 28
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if t == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = x
	goto b
}
func Fn3980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, i, k, v, l, w, x, y, z, c, n, A, f, B, o int32
	var p, q, g, d, r, C, s, D, E, F, G, H, t, I, J, j int32
	var K, L, h int32
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == B {
		goto a
	}
	if n&4 == 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4477(m, c, E, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = H
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
d:
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8827583, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = z
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	t = m.T0[l].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + J
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = L + 28
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto h
	}
	p = c
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	if f != g {
		goto l
	}
	s = 1
m:
	if s != 0 {
		goto a
	}
	goto f
h:
	p = o
	goto i
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = D
	goto j
k:
	d = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(q == d) != 0 {
		s = base.B2i32(d != r)
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = C
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = K
	goto b
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, d, e, w, j, n, x, f, h, k, y, z, g, A, B int32
	var C, o, p, D, E, F, q, G, H, I, J, i, r, s, t, l int32
	var K, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto d
	}
	d = l1
e:
	e = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch w - 6 {
	case 0:
		goto f
	default:
		c = e
	case 2:
		goto g
	}
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	Fn3314(m, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 46101488
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i < 0 {
		goto h
	}
	l = i
i:
	if uint32(s) <= uint32(l) {
		c = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+r)+16)))
	m.StepsLeft = b
	return base.B2i32(K == 48)
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, d, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = base.B2i32(I == 0)
	goto a
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 4 {
		goto j
	}
	p = d
k:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	i = D
	goto c
l:
	m.StepsLeft = b - 1
	E = Fn4711(m, f, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = E
	goto c
j:
	if j == 10 {
		goto m
	}
	f = d
	h = j
n:
	if 6 <= uint32(h) {
		goto o
	}
	o = h
p:
	if o != 4 {
		goto l
	}
	p = f
	goto k
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	f = n + 8
	h = x
	goto n
o:
	if h != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	m.StepsLeft = b - 1
	A = Fn4704(m, k+16, z, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 4 {
		c = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	o = C
	goto p
h:
	t = s + i
	if t < 0 {
		c = e
		goto a
	}
	l = t
	goto i
}
func Fn4043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, d, c, i, j, f, k, q, l, r, s, t, u, n, v int32
	var e, w, x, g, y, o, z, A int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = h + p
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = i - 1
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(k) <= uint32(j) {
		goto d
	}
	l = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+l*20)+11)))
	if s&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3310(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	e = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if o&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if q&64 == 0 {
		goto a
	}
	l = k
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	goto g
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, t, i, u, v, w, j, x, y, k, c, e, z, f int32
	var A, l, B, n, C, D, E, F, o, G, p, H, q, I, r, s int32
	var J, K int32
	d = 1
	g = 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(h)>>(uint(u)%32))&d == 0 {
		c = d
		e = g
		goto a
	}
	if h == 512 {
		goto e
	}
f:
	c = 0
	e = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[74]))
	if E != 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto h
	}
	if c == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if H != 1 {
		r = p
		goto d
	}
	s = p
j:
	m.StepsLeft = b - 1
	J = Fn3344(m, l0, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	m.StepsLeft = b
	return J
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	j = Fn4626(m, 46005736, w)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	k = y
l:
	if k == 0 {
		c = d
		e = g
		goto a
	}
	goto f
k:
	k = 0
	goto l
c:
	m.StepsLeft = b
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
d:
	m.StepsLeft = b
	return r
m:
	if c != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if I == 1 {
		s = q
		goto j
	}
	r = q
	goto d
h:
	if o == 34 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = e
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, d, s, t, c, u, i, j, k, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, G, H, I, q, J int32
	var K, L, g int32
	var N int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 7 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto f
	}
	o = d
	h = l
g:
	switch h {
	case 0:
		p = 8615200
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	D = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8595615, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+12)) = -1
	H = *(*int32)(unsafe.Add(a, _consts[74]))
	if H != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if J != 1 {
		g = q
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn3344(m, l0, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	k = Fn4584(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	w = Fn4580(m, k, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+12)) = w
		g = l1 + 28
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto g
d:
	f = p
	goto b
i:
	p = 8660671
	goto d
h:
	f = 8674610
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = I
	goto c
}
func Fn4106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, f, C, l, n, i, j, o, p, D, E int32
	var q, g, r, h, s, F, G, d, H, I, t, J, u, v, K, w int32
	var L, x, y, N, O int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto a
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3315(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
a:
	d = 0
d:
	H = *(*int32)(unsafe.Add(b, _consts[74]))
	if H != 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	if K != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = a - 1
	N = Fn3344(m, l0, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return N
h:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	e = F + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0+A)))
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if c == f {
		d = 1
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto m
	}
	q = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto b
	}
	if g != 0 {
		q = g
		goto n
	}
	h = r
b:
	s = h
o:
	d = s
	goto d
m:
	l = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if l == 0 {
		goto p
	}
	n = l + 1
	i = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		n = j
		i = i + 4
		goto q
	}
	h = p
	goto b
p:
	s = 0
	goto o
c:
	m.StepsLeft = a
	return 0
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return I
e:
	m.StepsLeft = a
	return x
r:
	if d == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	if L == 1 {
		y = w
		goto l
	}
	x = w
	goto e
j:
	if t == 34 {
		goto r
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(b, uint32(l0+J)+8)) = u
	m.StepsLeft = a
	return l1 + 28
t:
	u = 3
	goto u
k:
	m.StepsLeft = a
	return l1 + 56
s:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4156(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, g, u, d, e, v, f int32
	var w, x, h, i, y, z, A, j int32
	var B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if k&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4698(m, b+56)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4698(m, b+72)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if r&16 != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto f
	}
	h = f
g:
	if h&255 != 4 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i <= y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	l = Fn4152(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = c
		return l
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn4515(m, 8, 8728476, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	h = x
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	goto i
}
func Fn4165(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, o, p, q, r, d, e, s, g, t, u, f, v, h int32
	var w, i, x, y, z, j, A, B, C, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+72)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	if g&65280 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if z != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if j <= A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	n = Fn4152(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto h
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, h, i, j, u, v, e, k, w, d, f int32
	var x, g, y, z, l, n, A, B, C, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if p&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+56)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+72)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto d
	}
	e = i
	k = j
e:
	if k == 10 {
		goto f
	}
	d = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 != 0 {
		goto h
	}
	l = g
i:
	if l&255 != 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n <= A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	q = Fn4152(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return q
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn3321(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	e = 46101488
	k = v
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	d = w + 8
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	l = z
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + C
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	goto k
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, d, i, t, u, v, w, c, e, f, x, j, y, k int32
	var z, A, B, C, l, D, n, o, E, p, F, q, r, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != t {
		goto e
	}
	if uint32(h) < 4 {
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn4760(m, g, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = u
	e = w
b:
	f = l0 + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[74]))
	if B != 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if E != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	G = Fn3344(m, l0, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
e:
	c = 0
	e = d
	goto b
f:
	c = 1
	e = d
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if F == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = n
	m.StepsLeft = b
	return l1 + 28
m:
	n = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4420(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, w, x, y, z, A, B, k, C, l, D, d, e, E, F int32
	var G, H, n, I, J, o, p, K, L, f, N, g, q, O, h, P int32
	var Q, r, s, R, S, T, U, V, i, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, v int32
	_, _, _, _, _, _ = P, R, U, W, Y, ad
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&15 == 1 {
		goto b
	}
	if c&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c | 256
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 2727 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = k
f:
	if l != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(D+d<<2))) = l0 | 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&512 == 0 {
		goto g
	}
	n = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1024 <= uint32(n) {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn4982(m, l0-J)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	ad = 46102120
	ae = *(*int32)(unsafe.Add(a, _consts[81]))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(ac+d<<2))) = ae<<(uint(v)%32) | v
	*(*int32)(unsafe.Add(a, _consts[81])) = d
b:
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = C
	goto f
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if y == 0 {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 512
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = H
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o & 1023
	p = int32(uint32(o)>>10) & 1048575
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	if 524288 <= uint32(K) {
		goto k
	}
	U = 46100952
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	i = 2
	t = V + p<<(uint(i)%32)
	W = 46100960
	X = *(*int32)(unsafe.Add(a, _consts[84]))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = X<<(uint(i)%32) | u
	Y = 46100976
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = Z - u
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (t - aa) >> (uint(i) % 32)
l:
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	f = L + p<<2
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&-4 != l0 {
		goto m
	}
	h = f
n:
	P = 46100960
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	r = 2
	s = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q<<(uint(r)%32) | s
	R = 46100976
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = S - s
	T = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = (h - T) >> (uint(r) % 32)
	goto l
m:
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = g + 2097152
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	if l0 != O&-4 {
		g = q
		goto o
	}
	h = q
	goto n
}
func Fn4455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, A, B, Z, aa, n, o, ab, C, p, D, h, i, ac int32
	var E, ad, ae, F, q, G, r, s, af, ag, ah, f, d, H, I, t int32
	var u, J, ai, K, c, aj, v, L, j, N, O, w, ak, al, g, P int32
	var Q, am, an, x, R, S, k, T, U, l, V, y, W, ao, z, ap int32
	var aq int32
	_ = Z
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Y != 0 {
		goto l
	}
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4441(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
n:
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d&14 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	if H == 0 {
		goto o
	}
	c = H
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj == c {
		goto c
	}
	if d&8 != 0 {
		goto q
	}
r:
	if d&4 != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+32))
	x = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if c == 0 {
		goto t
	}
	R = 1
	if x == c {
		y = R
		goto f
	}
	S = x
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c != k {
		goto v
	}
	T = 0
w:
	if T != 0 {
		S = k
		goto u
	}
	if k != 0 {
		y = R
		goto f
	}
	U = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if l != 0 {
		goto y
	}
	V = 0
z:
	if V != 0 {
		U = l
		goto x
	}
	y = base.B2i32(l != 0)
f:
	W = y
A:
	if W != 0 {
		z = d
		goto d
	}
B:
	m.StepsLeft = b - 1
	Fn4444(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
l:
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto C
	}
	n = B
D:
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(ab|n)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == l1 {
		r = p
		goto h
	}
	h = p
	i = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != n) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != ad {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn23700(m, i+16, l1+16, E)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		r = h
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != l1 {
		h = q
		i = G
		goto E
	}
	r = q
h:
	s = r
F:
	if s != 0 {
		goto n
	}
	goto m
C:
	m.StepsLeft = b - 1
	Z = Fn4536(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = aa
	goto D
g:
	s = 0
	goto F
b:
	m.StepsLeft = b
	return
d:
	if z&16 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8792102, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
c:
	z = d
	goto d
o:
	I = 46101808
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	if t == 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto I
	}
J:
	I = t + 32
	goto G
K:
	c = K
	goto p
j:
	goto K
H:
	K = 0
	goto j
I:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J|base.B2i32(ai != 1) != 0 {
		K = J
		goto j
	}
	goto J
q:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		g = v
		goto e
	}
	L = l0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if c != j {
		goto M
	}
	N = 0
N:
	if N != 0 {
		L = j
		goto L
	}
	if j == 0 {
		g = v
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn4554(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ak&4 == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if al == c {
		g = w
		goto e
	}
k:
	g = 0
e:
	if g != 0 {
		goto O
	}
P:
	if d&1 != 0 {
		goto c
	}
	goto r
M:
	N = j
	goto N
O:
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = 16
	if base.B2i32(P&Q == 0)|d&Q != 0 {
		z = P
		goto d
	}
	goto P
s:
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am != l0 {
		goto a
	}
	goto B
t:
	W = 0
	goto A
v:
	T = k
	goto w
y:
	V = base.B2i32(x != l)
	goto z
}
func Fn4591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, g, c, f, p, h, q, r, s, t, u, v, w, e int32
	var i, x, j, k, y, z, A, l int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(g)>>5)+g) < uint32(o) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= 33554431 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215132
	*(*int32)(unsafe.Add(a, uint32(d))) = c << 1
	m.StepsLeft = b - 1
	Fn4977(m, l1, 8968527, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	l = -1
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b - 1
	Fn4570(m, l0)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto f
d:
	f = c << 6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn5030(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
c:
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - c<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	i = e + c<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = x * 24
	if j != 0 {
		goto i
	}
j:
	k = p<<2 + h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	r = Fn4980(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	t = Fn5042(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
i:
	base.MemoryCopy(m, i, h, j)
	goto j
k:
	m.StepsLeft = b - 1
	Fn23726(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, e, p, q, r, s, t, u, v, w, x, y, z, f int32
	var g, A, h, i, c, j, B, k, C, D, d int32
	var E int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e&12 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) < uint32(u) {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4591(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		d = -1
		goto b
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x&64 == 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A + g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = f * 24
	c = h + i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = h + (j|B)<<2
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	d = c
b:
	m.StepsLeft = b
	return d
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4537(m, l1+16, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto e
f:
	if e&8 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn4569(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = -1
		goto b
	}
	goto g
j:
	m.StepsLeft = b - 1
	p = Fn4568(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto c
	}
	d = -1
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z & -17
	goto i
}
func Fn4650(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, l, C, n, o, D, p, q, r, s, E, F, h, c, G int32
	var H, I, t, J, u, K, v, w, d, L, N, e, x, i, O, P int32
	var f, j, Q, y, z, g, R, S, T, U, V, A, W int32
	_, _ = F, T
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto g
	}
	o = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 8 {
		goto h
	}
	p = 18
	q = 9
	r = o
	s = 1
i:
	m.StepsLeft = b - 1
	Fn691(m, q, s, 0, p, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	F = 46102664
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	c = int32(uint32(h) >> 3)
	G = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if G&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	K = *(*int32)(unsafe.Add(a, _consts[90]))
	v = u + (K|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto b
	}
	d = w + u
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c == L {
		goto l
	}
m:
	v = d + 12
	goto k
g:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	T = Fn737(m, l1, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = V - 8
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	m.StepsLeft = b - 1
	Fn4646(m, h, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if e == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x & -4
	switch x & 3 {
	case 0:
		g = i
		goto e
	default:
		goto c
	case 2:
		goto o
	}
d:
	goto n
b:
	e = 0
	goto d
j:
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	t = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if J != 0 {
		e = t
		goto d
	}
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if N == 0 {
		e = d
		goto d
	}
	goto m
e:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 8
	m.StepsLeft = b
	return
o:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = P
	j = O * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Q != 0 {
		goto q
	}
f:
	z = 24
	f = f + z
	j = j - z
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&3 == 0 {
		g = y
		goto e
	}
	goto f
	goto f
}
func Fn4717(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, l, n, f, h, o, p, x, i, y, z, g, q, j int32
	var r, s, A, k, e, d, B, t, C, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if uint32(l0) <= 9 {
		goto a
	}
	l = c + 15
	if l0 < 0 {
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(z)
	g = l0
	q = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q - 1
	r = 10
	s = base.I32_div_u_s(g, r)
	A = g - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(A)
	if 9 < uint32(g) {
		g = s
		q = j
		goto c
	}
	k = j
d:
	e = l - k
	m.StepsLeft = a - 1
	d = Fn5030(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	t = d + 16
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 534
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(e+t))) = uint8(C)
	u = d
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	w = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[93])))
	u = w
	goto h
b:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(n)
	f = n - l0
	h = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 10
	p = base.I32_div_u_s(f, o)
	x = f - p*o | 48
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(x)
	i = h - 1
	if 9 < uint32(f) {
		f = p
		h = i
		goto i
	}
	y = 45
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(y)
	k = i
	goto d
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, t, k, e)
	goto g
}
func Fn4812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, z, A, e, V, W, B, X, Y, C, Z, aa, k, D, d int32
	var E, ab, ac, l, n, ad, F, o, G, g, h, ae, H, af, ag, I int32
	var p, J, q, K, ah, ai, L, aj, ak, r, al, am, an, c, s, N int32
	var ao, ap, t, u, aq, O, v, P, i, j, ar, Q, as, at, R, w int32
	var S, x, T, au, av, aw, ax, ay, az, y int32
	_, _, _, _ = ab, ao, aw, ay
	U = m.G0
	f = U - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	W = *(*int32)(unsafe.Add(a, _consts[95]))
	B = base.B2i32(V&4 == 0) | int32(uint32(W&32768)>>15)
	if B != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = b - 1
	C = Fn4587(m, A, z, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C == 0 {
		k = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aa
b:
	if k == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	r = Fn396(m, e, l2, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	if B != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn4610(m, s, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	y = 0
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return y
k:
	m.StepsLeft = b - 1
	X = Fn4607(m, A, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		k = X
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto p
	}
	l = E
q:
	n = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(ad|l)<<2)))
	if F == -1 {
		goto e
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == d {
		q = o
		goto f
	}
	g = o
	h = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ae != l) != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn23700(m, h+16, d+16, H)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		q = g
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == -1 {
		goto e
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != d {
		g = p
		h = J
		goto r
	}
	q = p
f:
	K = q
s:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn706(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	ab = Fn4536(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = ac
	goto q
e:
	K = 0
	goto s
m:
	m.StepsLeft = b - 1
	Fn406(m, e, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = e
	goto d
n:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn406(m, r, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = r
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto t
	}
	t = N
u:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	O = *(*int32)(unsafe.Add(a, uint32(u+(aq|t)<<2)))
	if O == -1 {
		goto h
	}
	v = O + u
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P == c {
		x = v
		goto i
	}
	i = v
	j = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ar != t) != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != as {
		goto j
	}
	m.StepsLeft = b - 1
	at = Fn23700(m, j+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		x = i
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == -1 {
		goto h
	}
	w = R + u
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S != c {
		i = w
		j = S
		goto v
	}
	x = w
i:
	T = x
w:
	au = *(*int32)(unsafe.Add(a, _consts[94]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aw = Fn4607(m, au, T, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	ao = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = ap
	goto u
h:
	T = 0
	goto w
}
func Fn4834(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, t, e, l, h, u, n, v, o, w, i, f int32
	var a, p, j, q, b, r, k, s float64
	g = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	switch l - 5 {
	case 0:
		goto e
	default:
		n = l
	case 2:
		f = g
		goto a
	}
f:
	if n != 6 {
		goto b
	}
	*(*int64)(unsafe.Add(d, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(d, uint32(l0)))
	m.StepsLeft = c - 1
	o = Fn4772(m, v, 0, e+8)
	d = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if o == 0 {
		f = g
		goto a
	}
	if o != 5 {
		goto b
	}
	b = *(*float64)(unsafe.Add(d, uint32(e)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		i = 0
		goto c
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(b)
c:
	if base.F64_ne(base.F64_convert_i32_s(i), b) != 0 {
		f = g
		goto a
	}
b:
	f = 1
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
e:
	a = *(*float64)(unsafe.Add(d, uint32(l0)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(a)&9223372036854775807) {
		h = 0
		goto d
	}
	if base.F64_lt(a, float64(-2.147483648e+09))|base.F64_gt(a, float64(2.147483647e+09)) != 0 {
		goto i
	}
	h = base.I32_trunc_sat_f64_s(a)
d:
	if base.F64_ne(base.F64_convert_i32_s(h), a) != 0 {
		f = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+8)))
	n = u
	goto f
i:
	p = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(a, base.F64_mul(base.F64_trunc(base.F64_mul(a, float64(2.3283064365386963e-10))), p)), a)
	if base.F64_lt(j, float64(0)) != 0 {
		goto j
	}
	q = j
k:
	h = base.I32_trunc_sat_f64_u(q)
	goto d
j:
	q = base.F64_add(base.F64_ceil(j), p)
	goto k
g:
	m.StepsLeft = c
	return 0
h:
	r = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), r)), b)
	if base.F64_lt(k, float64(0)) != 0 {
		goto l
	}
	s = k
m:
	i = base.I32_trunc_sat_f64_u(s)
	goto c
l:
	s = base.F64_add(base.F64_ceil(k), r)
	goto m
}
func Fn4871(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, p, C, q, r, d, s, t, e, h, D, f, E, i, F int32
	var j, k, l, u, v, w, n, x, o, y, z, A, G, H, I, J int32
	var K, L, B int32
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[96]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == g {
		goto d
	}
	r = p
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	s = 0
	if s < d {
		goto f
	}
	t = s
g:
	e = g
	h = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != t {
		goto i
	}
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(z) < uint32(y) {
		goto j
	}
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&64 == 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(L+d<<2))) = l0
	B = d
n:
	m.StepsLeft = b
	return B<<4 + 48
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	q = Fn4537(m, l0+16, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	r = q
	goto e
f:
	t = d
	goto g
a:
	B = e
	goto n
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+80))
	f = *(*int32)(unsafe.Add(a, uint32(D+h)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != r {
		goto b
	}
	if l0 == f {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != F {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = f + 16
	l = l0 + 16
	u = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto p
	}
	o = v - w
c:
	if o == 0 {
		goto a
	}
b:
	e = e + 1
	h = h + 4
	goto h
p:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto o
	}
	o = j
	goto c
j:
	A = z + 16
	*(*int32)(unsafe.Add(a, _consts[97])) = A
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	H = Fn5031(m, G, A<<2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = H
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
	goto m
}
func Fn4978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, o, p, i, j, F, G, q, r, s, t, g, k int32
	var H, h, I, J, K, L, u, l, N, v, w, O, P, Q, n, x int32
	var R, S, d, y, T, U, e, f, V, z, A, W, X, B int32
	_ = T
	C = m.G0
	c = C - 1024
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	if D == 0 {
		goto e
	}
f:
	m.G0 = c + 1024
	m.StepsLeft = b
	return
e:
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if E != 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if O == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, _consts[100]))
	n = P
	x = Q
i:
	if n != 0 {
		d = n
		y = x
		goto j
	}
h:
	R = *(*int32)(unsafe.Add(a, _consts[101]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+44))
	d = S
	y = 0
j:
	m.StepsLeft = b - 1
	T = Fn23685(m, c, 1024, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4980(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	z = f + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(A)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 == A {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = y
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	B = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = B
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(B)
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	if o != 0 {
		goto o
	}
	p = 46101808
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto r
	}
s:
	p = i + 32
	goto p
c:
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	if s == -1 {
		goto t
	}
	v = s
u:
	w = v
v:
	n = r
	x = w
	goto i
o:
	q = o
w:
	r = q
	goto c
x:
	G = *(*int32)(unsafe.Add(a, uint32(j)+104))
	q = G
	goto w
q:
	r = 0
	goto c
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F != 1 {
		goto x
	}
	goto s
t:
	t = 46101808
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k != 0 {
		goto A
	}
B:
	t = g + 32
	goto y
C:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	if J == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if K != 149 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if L != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	if u != 0 {
		l = u
		goto d
	}
a:
	l = h
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	v = N
	goto u
z:
	w = 0
	goto v
A:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 1 {
		goto C
	}
	goto B
D:
	I = *(*int32)(unsafe.Add(a, uint32(k)+68))
	l = I
	goto d
b:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, z, c, e)
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	goto n
}
func Fn4986(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, e, f, h, p, q, r, s, i, t, u, g, v, w int32
	var x, y, j, z, A, k int32
	var l, n int64
	_ = w
	o = m.G0
	d = o - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[108]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+148))
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if base.B2i32(uint32(f) <= uint32(e))&base.B2i32(uint32(l0) <= uint32(e-f)) == 0 {
		goto d
	}
e:
	l = *(*int64)(unsafe.Add(a, uint32(c)+240))
	if l == 0 {
		goto b
	}
	n = l - 1
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4988(m, c, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	g = Fn23725(m, l0)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	w = Fn4601(m, v, int32(uint32(g)>>3), d+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = y + l0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = g
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return k
c:
	k = 0
	goto g
f:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4989(m, c, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if base.B2i32(h&1 == 0)&base.B2i32(uint32(p-f) < uint32(l0)) != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	if q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4987(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	i = s
j:
	if i != 0 {
		goto c
	}
	goto e
i:
	i = h
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn5065(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, k, l, B, C, d, e, n, f, D, g, E, F, o, G int32
	var p, q, r, H, s, t, I, u, h, v, i, J, j, K, L, w int32
	var N, x, y, z, O, P int32
	_, _, _ = B, E, K
	A = m.G0
	c = A - 1088
	m.G0 = c
	k = 1
	if uint32(l2) <= uint32(k) {
		goto c
	}
	l = l2
d:
	m.StepsLeft = b - 1
	B = Fn327(m, l1, l, 46, 69, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = d
f:
	m.StepsLeft = b - 1
	E = Fn5063(m, l0, g, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = g
	q = o
	r = G
g:
	if d != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	if base.B2i32(l3 == 0)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807)) != 0 {
		goto b
	}
	s = 46
	m.StepsLeft = b - 1
	t = Fn23705(m, c, s)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I == s {
		goto j
	}
	u = 0
k:
	if u != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = v + 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(J) {
		x = h
		y = i
		z = v
		goto m
	}
	j = i
n:
	m.StepsLeft = b - 1
	K = Fn5063(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = w
	y = j
	z = N
m:
	O = 12334
	*(*uint16)(unsafe.Add(a, uint32(x+z)+16)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = y
b:
	m.G0 = c + 1088
	m.StepsLeft = b
	return
c:
	l = k
	goto d
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = n + d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(D) {
		p = f
		q = e
		r = n
		goto g
	}
	g = f
	goto f
h:
	base.MemoryCopy(m, q+r+16, c, d)
	goto i
j:
	u = t
	goto k
l:
	j = 2
	goto n
}
func Fn5094(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, q, l, g, h, i, r, j, s, n, A, k, B, t, u int32
	var e, o, v, C, D, w, x, y, z, E, p, F, G, H, f int32
	c = 0
	if l0 == c {
		f = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		f = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if q == 0 {
		goto c
	}
	l = c
	g = c
	h = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = g + base.B2i32(h == 37)
	r = 1
	j = l + r
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l+d+r))))
	if s != 0 {
		l = j
		g = i
		h = s
		goto d
	}
	if i == 0 {
		f = d
		goto a
	}
	n = 0
	if base.B2i32(i < n)|base.B2i32(uint32(i^2147483647) < uint32(j)) != 0 {
		f = n
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	k = m.T0[A].(func(*base.Module, int32) int32)(m, g+base.B2i32(h&255 == 37)+j+1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	p = n
f:
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	G = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	f = p
a:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u != 0 {
		goto g
	}
h:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(k+(g+base.B2i32(h&255 == 37))+j))) = uint8(E)
	p = k
	goto f
g:
	e = k
	o = t
	v = u
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(v)
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if C == 37 {
		goto j
	}
	w = e
k:
	x = 1
	y = o + x
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if z != 0 {
		e = w + x
		o = y
		v = z
		goto i
	}
	goto h
j:
	D = 37
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(D)
	w = e + 1
	goto k
}
func Fn5111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, c, r, k, s, t, g, l, u, f, d, n, h, o int32
	var p, v, w, x, y, z, A, B, q, C int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(j+l1<<2)))
	if e == i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r-1) < 2 {
		goto a
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == k {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t <= 0 {
		goto a
	}
	g = 12
	l = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = u + g
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if n < 0 {
		goto g
	}
	h = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if o == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z+d<<2)))
	m.StepsLeft = b - 1
	Fn5110(m, l0, e, o, A, h, -1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	q = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q < C {
		g = g + 20
		l = q
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto e
g:
	h = l3
	goto h
i:
	if l1 == d {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= p {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5111(m, l0, l1, d, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	m.StepsLeft = b - 1
	Fn5110(m, l0, e, 0, w, -1, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
}
func Fn5202(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, n, d, o, p, e, q, r, f, s, t, g, u, v, h int32
	var w, x, i, y, z, j, A, B, k, C, D int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto l
m:
	u = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto n
o:
	w = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto p
q:
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto r
s:
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto t
u:
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, e, f, r, g, h, s, i, j, t, u, v, w int32
	var x, k, y, z, l, A, B, n, C, D, E int32
	var d int64
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn5482(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn5380(m, v, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		goto p
	}
c:
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn5074(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	h = Fn5074(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	if h == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = b - 1
	j = Fn5381(m, 0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	if j == 0 {
		goto b
	}
	goto k
l:
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto m
n:
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5123(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, d, e, w, f, l, x, n, o, g, y, z, i, p, A int32
	var q, r, s, t, h, B, C, j, u, c int32
	_, _ = y, B
	k = 0
	v = m.G0
	d = v - 32
	m.G0 = d
	if l0 == k {
		c = k
		goto a
	}
	e = 1
	if l2 <= 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w <= 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+36))
	switch x {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
	case 4:
		goto e
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
e:
	i = l1
	p = l2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = A - 9
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto g
	}
	r = 0
h:
	if r == 0 {
		goto i
	}
	j = 1
	u = p - j
	if u != 0 {
		i = i + j
		p = u
		goto f
	}
	c = j
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	g = 0
	m.StepsLeft = b - 1
	y = Fn5378(m, l0, n, 528, 2, o, g, g, g, 9022720, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = g
	goto a
c:
	c = 0
	goto a
b:
	m.StepsLeft = b
	return 0
g:
	r = base.B2i32(uint32(q) <= 23)
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	h = 0
	m.StepsLeft = b - 1
	B = Fn5378(m, l0, s, 504, 2, t, h, h, h, 9038622, d+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = h
	goto a
}
func Fn5471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, D, u, e, f, k, E, g, l, F, G, H, v, n, w int32
	var x, o, I, J, p, y, d, q, K, L, h, r, N, O, P, z int32
	var s, A, B, i, Q, R, C, j int32
	c = 0
	if l0 == c {
		j = c
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if t == 18 {
		j = c
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if D == l1 {
		j = c
		goto b
	}
	if t != 1 {
		d = c
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if u == 0 {
		d = c
		goto d
	}
	e = c
	f = u
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if k == 0 {
		o = e
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if E == 18 {
		o = e
		goto e
	}
	g = k
	l = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if l1 != F {
		goto h
	}
	n = l
i:
	w = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if w != 0 {
		g = w
		l = n
		goto g
	}
	if n < 0 {
		goto j
	}
	x = e
k:
	o = x
e:
	m.StepsLeft = a - 1
	I = Fn5472(m, f, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto l
	}
	p = o
m:
	y = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if y != 0 {
		e = p
		f = y
		goto f
	}
	d = p
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 0 {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if K == 5 {
		i = d
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if L == 18 {
		i = d
		goto c
	}
	h = q
	r = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(h)+32))
	if l1 != N {
		goto o
	}
	s = r
p:
	A = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if A != 0 {
		h = A
		r = s
		goto n
	}
	if s < 0 {
		goto q
	}
	B = d
r:
	i = B
c:
	m.StepsLeft = a - 1
	Q = Fn5472(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto s
	}
	C = i
t:
	j = C
b:
	m.StepsLeft = a
	return j
h:
	m.StepsLeft = a - 1
	G = Fn5471(m, g, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		goto u
	}
	v = l
v:
	n = v
	goto i
a:
	m.StepsLeft = a
	return 0
u:
	v = -1
	goto v
j:
	x = -1
	goto k
l:
	p = -1
	goto m
o:
	m.StepsLeft = a - 1
	O = Fn5471(m, h, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto w
	}
	z = r
x:
	s = z
	goto p
w:
	z = -1
	goto x
q:
	B = -1
	goto r
s:
	C = -1
	goto t
}
func Fn5571(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, c, j, k, f, g, l, u, d, v, n, w, o, x, y int32
	var p, z, A, B, C, D, e, q, E, r, F, G, s, h, H, I int32
	var J, K int32
	i = 0
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch t - 1 {
	case 0, 8:
		goto h
	default:
	case 3:
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
d:
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		goto c
	}
	h = s
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		h = c
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < k {
		goto j
	}
	r = j
k:
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = c
	goto d
j:
	f = k
	g = i
	l = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(u+g)))
	if d == 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v != 18 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w == 18 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto o
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	e = D
b:
	q = l + 1
	if q < e {
		f = e
		g = g + 4
		l = q
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = E
	goto k
m:
	x = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
o:
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, i, c, s, j, k, l, n, f, t, u, g, v int32
	var w, o, h, e, x, y, z, A int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i < c {
		goto f
	}
	if c <= 0 {
		goto g
	}
	if 999999 < uint32(c) {
		goto c
	}
	j = 1000000
	k = 1
	l = int32(uint32(c+k) >> (uint(k) % 32))
	if uint32(j-l) < uint32(c) {
		goto h
	}
	n = l + c
i:
	f = n
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, f<<2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = g
	h = w
k:
	*(*int32)(unsafe.Add(a, uint32(o+h<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto l
	}
d:
	m.StepsLeft = b - 1
	Fn5571(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+132))
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	m.StepsLeft = b - 1
	Fn5532(m, p, 0, q, 12, d+136)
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
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = s
	h = i
	goto k
g:
	f = 10
	goto j
h:
	n = j
	goto i
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+132))
	y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	m.StepsLeft = b - 1
	Fn5532(m, x, 0, y, 12, e+136)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, f, p, q, g, r, s, e, h int32
	var d, i, j float64
	k = m.G0
	c = k - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 3 {
		e = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 3 {
		e = g
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8470249
	m.StepsLeft = b - 1
	Fn5569(m, l0, 12, 9031526, c+32)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8534099
	m.StepsLeft = b - 1
	Fn5569(m, l0, 23, 9031526, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
d:
	d = *(*float64)(unsafe.Add(a, uint32(e)+16))
	h = 0
	if base.B2i32(base.F64_ge(d, float64(-0.5)) == h)|base.B2i32(base.F64_lt(d, float64(0.5)) == h) == h {
		goto g
	}
	i = base.F64_floor(d)
	if base.F64_ge(base.F64_sub(d, i), float64(0.5)) != 0 {
		goto h
	}
	j = i
i:
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = j
	goto a
g:
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_copysign(float64(0), d)
	goto a
h:
	j = base.F64_add(i, float64(1))
	goto i
}
func Fn5652(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, r, E, F, e, G, H, I, J, K, L, l, N, O, f int32
	var s, t, P, c, n, Q, u, R, S, g, T, U, V, W, X, Y int32
	var o, Z, aa, h, v, w, ab, x, ac, ad, y, ae, d, p, af, z int32
	var ag, ah, i, ai, aj, ak, al, am, an, q, ao, ap, j, A, B, aq int32
	var C, ar, as, at int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch D - 10 {
	case 0:
		goto g
	case 1:
		goto d
	default:
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != -1 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != -1 {
		goto l
	}
m:
	if f == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+212))
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = at - 1
d:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == -1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = F + r*40
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G != 10 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != 6 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != 1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = L - 4
	if base.B2i32(9 < uint32(l))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(l)%32))&1 == 0) != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = O
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if 4999 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = s + 1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = P + t*40
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Q - 10 {
	case 0:
		goto n
	case 1:
		goto e
	default:
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != -1 {
		goto q
	}
r:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != -1 {
		goto s
	}
t:
	if h == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = ad - 1
e:
	goto k
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == -1 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != -1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	g = S + u*40
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != 10 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U != 6 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V != -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W != 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = Y - 4
	if base.B2i32(9 < uint32(o))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(o)%32))&1 == 0) != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if 4999 < v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = v + 1
	goto p
q:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn5652(m, l0, ab+w*40)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn5652(m, l0, ac+x*40)
	a = m.M
	b = m.StepsLeft
	goto t
l:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ae + y*40
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	switch af - 10 {
	case 0:
		goto u
	case 1:
		goto f
	default:
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto v
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B != -1 {
		goto x
	}
y:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != -1 {
		goto z
	}
A:
	if j == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+212))
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = as - 1
f:
	goto m
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == -1 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag != -1 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i = ah + z*40
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai != 10 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj != 6 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak != -1 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if al != 1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = an - 4
	if base.B2i32(9 < uint32(q))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(q)%32))&1 == 0) != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	goto c
v:
	A = *(*int32)(unsafe.Add(a, uint32(j)+212))
	if 4999 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = A + 1
	goto w
x:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn5652(m, l0, aq+B*40)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn5652(m, l0, ar+C*40)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn5657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, t, c, u, v, w, x, y, i, z, f, j, A int32
	var g, k, B, l, n, C, D, o, E, F, p, G, H, q, I, J int32
	var K, h int32
	d = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	if l1 == d {
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn6058(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5534(m, l1+136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5594(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn5655(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if w != 0 {
		f = d
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if x != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(c)+28))
	z = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	f = z
c:
	j = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if j != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if q != 0 {
		goto h
	}
d:
	J = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = f
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(e))) = 8534099
	m.StepsLeft = a - 1
	Fn5569(m, c, 23, 9031526, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = d
	goto c
f:
	A = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 0 < A {
		goto i
	}
	p = j
j:
	G = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
i:
	g = 0
	k = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+28))
	l = *(*int32)(unsafe.Add(b, uint32(B+g)))
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn5571(m, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
m:
	o = k + 1
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if o < E {
		g = g + 4
		k = o
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = F
	goto j
l:
	m.StepsLeft = a - 1
	Fn5574(m, n, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
h:
	m.StepsLeft = a - 1
	Fn5570(m, q)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5765(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, g, q, h, r, s, t, i, u, v, f, w, j int32
	var k, x, l, y, z, A, c, n, B, C, D, E, F int32
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	goto c
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(c+n<<2))) = l1
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u < v {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5561(m, d, 4, l0+76, 40)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	c = f
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 171798691840
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	if e != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto j
	}
	h = 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, g, h, s, 19, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i != 0 {
		c = i
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = q
	goto k
i:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto l
	}
	l = j
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, k, l, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = x
	goto m
}
func Fn5784(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, T, n, A, o, p, B, U, C, f, D, q, E, r, s, F int32
	var V, G, g, W, H, X, t, I, u, v, J, Y, K, h, Z, w int32
	var L, x, y, N, aa, O, i, c, ab, ac, P, ad, Q, z, j, ae int32
	var d, af, ag, R, ah, k, l, ai, aj, e int32
	S = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if T != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = 8802967
	if n == A {
		goto i
	}
	if n == 0 {
		goto j
	}
	o = n
	p = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != U {
		goto l
	}
	C = 1
	if B != 0 {
		o = o + C
		p = p + C
		goto k
	}
	f = 1
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f != 0 {
		goto m
	}
	H = D
n:
	if H == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if X != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	I = 8663963
	if t == I {
		goto o
	}
	if t == 0 {
		goto p
	}
	u = t
	v = I
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if J != Y {
		goto r
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto q
	}
	h = 1
f:
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	L = 8958035
	if w == L {
		goto s
	}
	if w == 0 {
		goto t
	}
	x = w
	y = L
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if N != aa {
		goto v
	}
	O = 1
	if N != 0 {
		x = x + O
		y = y + O
		goto u
	}
	i = 1
g:
	if i == 0 {
		goto a
	}
w:
	m.StepsLeft = a - 1
	c = Fn5518(m, l0, 8397689)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ac == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	P = Fn5216(m, c, 8895468)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if P != 0 {
		k = P
		l = c
		goto c
	}
	e = c
d:
	m.StepsLeft = a
	return e
c:
	ai = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = k
	goto d
a:
	Q = l0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 0
	j = *(*int32)(unsafe.Add(b, uint32(Q)+20))
	if j == z {
		e = z
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if ae != 1 {
		e = z
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn5518(m, j, 8397689)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if d == 0 {
		Q = j
		goto y
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ag == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	R = Fn5216(m, d, 8895468)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if R == 0 {
		e = d
		goto d
	}
	k = R
	l = d
	goto c
i:
	f = 1
	goto e
j:
	f = 0
	goto e
l:
	f = 0
	goto e
m:
	q = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = 8958035
	if q == E {
		goto A
	}
	if q == 0 {
		goto B
	}
	r = q
	s = E
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if F != V {
		goto D
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto C
	}
	g = 1
h:
	if g != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	H = W
	goto n
A:
	g = 1
	goto h
B:
	g = 0
	goto h
D:
	g = 0
	goto h
o:
	h = 1
	goto f
p:
	h = 0
	goto f
r:
	h = 0
	goto f
s:
	i = 1
	goto g
t:
	i = 0
	goto g
v:
	i = 0
	goto g
b:
	m.StepsLeft = a
	return 0
x:
	k = 0
	l = c
	goto c
z:
	k = 0
	l = d
	goto c
}
func Fn5914(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, i, u, v, j, w, x, y, z, A, e, d, f, B, C int32
	var D, k, E, F, G, l, n, H, I, J, g, c, o, K, L, N int32
	var O, P, Q, p, q, R, r, S, T, U, V, s int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h&256 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h | 256
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	j = Fn5915(m, u, i, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e != 0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = O
i:
	if r != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn6031(m, 45)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	s = U
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn5916(m, l1, l0, x, 8686675, y, z, 1, 8575075)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn5914(m, c, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p != 0 {
		s = p
		goto j
	}
	m.StepsLeft = b - 1
	q = Fn6031(m, 45)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	r = q
	goto i
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	C = Fn5077(m, f, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	F = Fn5167(m, E)
	a = m.M
	b = m.StepsLeft
	if F < 2 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if f != 0 {
		goto q
	}
	l = 8997934
r:
	m.StepsLeft = b - 1
	n = Fn5160(m, G, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		g = 0
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = Fn5160(m, I, e)
	a = m.M
	b = m.StepsLeft
	g = J
e:
	c = g
d:
	if c != 0 {
		goto k
	}
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5916(m, l1, l0, o, 8555818, K, L, 14, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto h
l:
	c = 0
	goto d
m:
	c = 0
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	k = Fn5160(m, D, e)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		g = k
		goto e
	}
	goto o
p:
	c = 0
	goto d
q:
	l = f
	goto r
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, am, an, K, p, q, L, ao, N, f, r, O, s, t, P, ap int32
	var Q, g, R, u, v, S, aq, T, h, w, U, x, y, V, ar, W int32
	var i, X, z, A, Y, as, Z, j, B, aa, C, D, ab, at, ac, k int32
	var ad, E, F, ae, au, af, l, d, ag, G, H, ah, av, ai, n, aj int32
	var I, J, ak, aw, al, o, e, ax, ay int32
	m.StepsLeft = a - 1
	c = Fn6014(m, l0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	if l4 == 0 {
		goto a
	}
	K = 8617066
	if l3 == K {
		goto n
	}
	if l3 == 0 {
		goto o
	}
	p = l3
	q = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if L != ao {
		goto q
	}
	N = 1
	if L != 0 {
		p = p + N
		q = q + N
		goto p
	}
	f = 1
c:
	if f != 0 {
		goto r
	}
	R = 8686675
	if l3 == R {
		goto s
	}
	if l3 == 0 {
		goto t
	}
	u = l3
	v = R
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if S != aq {
		goto v
	}
	T = 1
	if S != 0 {
		u = u + T
		v = v + T
		goto u
	}
	h = 1
d:
	if h != 0 {
		goto w
	}
	X = 8585024
	if l3 == X {
		goto x
	}
	if l3 == 0 {
		goto y
	}
	z = l3
	A = X
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if Y != as {
		goto A
	}
	Z = 1
	if Y != 0 {
		z = z + Z
		A = A + Z
		goto z
	}
	j = 1
e:
	if j != 0 {
		goto B
	}
	ad = 8585039
	if l3 == ad {
		goto C
	}
	if l3 == 0 {
		goto D
	}
	E = l3
	F = ad
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ae != au {
		goto F
	}
	af = 1
	if ae != 0 {
		E = E + af
		F = F + af
		goto E
	}
	l = 1
f:
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l != 0 {
		goto G
	}
	aj = 8959686
	if d == aj {
		goto H
	}
	if d == 0 {
		goto I
	}
	I = d
	J = aj
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if ak != aw {
		goto K
	}
	al = 1
	if ak != 0 {
		I = I + al
		J = J + al
		goto J
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
	e = 5
b:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = e
a:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l5
	ax = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = ax | 2
	ay = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if ay != 0 {
		goto L
	}
M:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn5868(m, l0, 8666092, 8985882)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto l
	}
	m.StepsLeft = a
	return -1
n:
	f = 1
	goto c
o:
	f = 0
	goto c
q:
	f = 0
	goto c
r:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	O = 8729154
	if r == O {
		goto N
	}
	if r == 0 {
		goto O
	}
	s = r
	t = O
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if P != ap {
		goto Q
	}
	Q = 1
	if P != 0 {
		s = s + Q
		t = t + Q
		goto P
	}
	g = 1
h:
	if g == 0 {
		goto a
	}
	e = 2
	goto b
N:
	g = 1
	goto h
O:
	g = 0
	goto h
Q:
	g = 0
	goto h
s:
	h = 1
	goto d
t:
	h = 0
	goto d
v:
	h = 0
	goto d
w:
	w = *(*int32)(unsafe.Add(b, uint32(c)+16))
	U = 8729154
	if w == U {
		goto R
	}
	if w == 0 {
		goto S
	}
	x = w
	y = U
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if V != ar {
		goto U
	}
	W = 1
	if V != 0 {
		x = x + W
		y = y + W
		goto T
	}
	i = 1
i:
	if i == 0 {
		goto a
	}
	e = 1
	goto b
R:
	i = 1
	goto i
S:
	i = 0
	goto i
U:
	i = 0
	goto i
x:
	j = 1
	goto e
y:
	j = 0
	goto e
A:
	j = 0
	goto e
B:
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = 8729154
	if B == aa {
		goto V
	}
	if B == 0 {
		goto W
	}
	C = B
	D = aa
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ab != at {
		goto Y
	}
	ac = 1
	if ab != 0 {
		C = C + ac
		D = D + ac
		goto X
	}
	k = 1
j:
	if k == 0 {
		goto a
	}
	e = 3
	goto b
V:
	k = 1
	goto j
W:
	k = 0
	goto j
Y:
	k = 0
	goto j
C:
	l = 1
	goto f
D:
	l = 0
	goto f
F:
	l = 0
	goto f
G:
	ag = 8729154
	if d == ag {
		goto Z
	}
	if d == 0 {
		goto aa
	}
	G = d
	H = ag
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ah != av {
		goto ac
	}
	ai = 1
	if ah != 0 {
		G = G + ai
		H = H + ai
		goto ab
	}
	n = 1
k:
	if n == 0 {
		goto a
	}
	e = 4
	goto b
Z:
	n = 1
	goto k
aa:
	n = 0
	goto k
ac:
	n = 0
	goto k
H:
	o = 1
	goto g
I:
	o = 0
	goto g
K:
	o = 0
	goto g
L:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 17
	goto M
}
func Fn6111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, j, k, l, g, n, o, d, p, q, r, s, h, t, f int32
	var i, u int32
	e = m.G0
	c = e + -64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	g = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 26, 3, l1, g, g, g, 9039918, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if q&-9 == 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	h = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 27, 2, l1, h, h, h, 9039918, e+-32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l != 0 {
		goto c
	}
	goto g
a:
	m.StepsLeft = b
	return
h:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	m.StepsLeft = b - 1
	Fn6063(m, l0, 4, 26, 2, l1, d, d, d, 9039918, e+-16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	i = 1
	m.StepsLeft = b - 1
	Fn6063(m, l0, i, 27, i, l1, f, f, f, 9039918, e+-48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if s&128 != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn6115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var L, al, h, N, O, i, x, l, t, u, am, an, ao, P, ap, y int32
	var aq, Q, ar, as, R, at, S, au, z, n, T, a, U, A, V, W int32
	var B, C, av, aw, o, X, Y, ax, ay, f, Z, az, p, aa, D, e int32
	var E, ab, ac, j, F, q, v, w, aA, aB, aC, ad, aD, G, aE, ae int32
	var aF, aG, af, aH, ag, aI, H, r, c, ah, ai, I, J, aJ, aK, s int32
	var aj, ak, aL, aM, g, K, k int32
	L = 0
	al = m.G0
	h = al - 16
	m.G0 = h
	N = (L - l2&1) & 58
	O = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if O < L {
		goto o
	}
	T = O & 255
	if N == T {
		k = l0
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 1
	a = T
p:
	U = 2
	A = int32(uint32(l2)>>(uint(U)%32)) & 1
	if l2&U != 0 {
		goto q
	}
	if A == 0 {
		goto r
	}
	switch a - 47 {
	case 0, 15:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto s
	default:
	}
	if a == 32 {
		goto h
	}
s:
	if a <= 255 {
		goto t
	}
	m.StepsLeft = d - 1
	az = Fn5095(m, a, 10699700)
	b = m.M
	d = m.StepsLeft
	if az|base.B2i32(a == 12295)|(base.B2i32(uint32(a-19968) < 20902)|base.B2i32(uint32(a-12321) < 9)) != 0 {
		p = 1
		goto i
	}
h:
	p = 0
i:
	aa = p
u:
	if aa == 0 {
		k = l0
		goto e
	}
v:
	D = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if uint32(l1) < uint32(D) {
		goto l
	}
	e = l0 + D
	E = l1 - D
w:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if 0 <= ab {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 4
	j = h + 12
	F = 0
	if base.B2i32(e == F)|base.B2i32(j == F) == F {
		goto y
	}
	if j == 0 {
		goto z
	}
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
z:
	H = -1
m:
	r = H
j:
	if r < 0 {
		k = e
		goto e
	}
	c = r
A:
	if A == 0 {
		goto B
	}
	switch c - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	default:
	}
	if c == 32 {
		goto f
	}
C:
	if c <= 255 {
		goto D
	}
	J = 1
	m.StepsLeft = d - 1
	aJ = Fn5095(m, c, 10699700)
	b = m.M
	d = m.StepsLeft
	if aJ|base.B2i32(c == 12295)|(base.B2i32(uint32(c-19968) < 20902)|base.B2i32(uint32(c-12321) < 9)) != 0 {
		g = J
		goto c
	}
	m.StepsLeft = d - 1
	aK = Fn5095(m, c, 10700184)
	b = m.M
	d = m.StepsLeft
	if aK != 0 {
		g = J
		goto c
	}
	s = J
E:
	aj = c - 45
	if int32(1)<<(uint(aj)%32)&8195 != 0 {
		goto F
	}
	ak = 0
G:
	if base.B2i32(c == 95)|ak != 0 {
		g = s
		goto c
	}
	if 256 <= c {
		goto H
	}
	if c == 183 {
		g = s
		goto c
	}
f:
	g = 0
c:
	if g == 0 {
		k = e
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if uint32(E) < uint32(K) {
		goto l
	}
	e = e + K
	E = E - K
	goto w
e:
	m.G0 = h + 16
	m.StepsLeft = d
	return k
o:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 4
	i = h + 12
	x = 0
	if base.B2i32(l0 == x)|base.B2i32(i == x) == x {
		goto I
	}
	if i == 0 {
		goto J
	}
b:
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
J:
	z = -1
n:
	n = z
k:
	if 0 <= n {
		a = n
		goto p
	}
	k = l0
	goto e
I:
	l = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	t = l & 255
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	if 0 <= l {
		goto K
	}
	if u < 2 {
		goto b
	}
	am = int32(*(*int8)(unsafe.Add(b, uint32(l0)+1)))
	if -65 < am {
		goto b
	}
	if uint32(l) <= 4294967263 {
		goto L
	}
	if u == 2 {
		goto b
	}
	ao = int32(*(*int8)(unsafe.Add(b, uint32(l0)+2)))
	if -65 < ao {
		goto b
	}
	if uint32(l) <= 4294967279 {
		goto M
	}
	if uint32(u) < 4 {
		goto b
	}
	ar = int32(*(*int8)(unsafe.Add(b, uint32(l0)+3)))
	if -65 < ar {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 4
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	R = t<<18&1835008 | as&63<<12
	if uint32(R-1114112) < 4293918720 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	S = 63
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	n = at&S | au&S<<6 | R
	goto k
K:
	if u <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	n = t
	goto k
L:
	if uint32(l) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 2
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	n = t<<6&1984 | an&63
	goto k
M:
	*(*int32)(unsafe.Add(b, uint32(i))) = 3
	P = t << 12 & 61440
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	y = P | ap&63<<6
	if uint32(y) < 2048 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	Q = y | aq&63
	if uint32(y) < 55296 {
		z = Q
		goto n
	}
	if uint32(P) < 57344 {
		goto b
	}
	z = Q
	goto n
q:
	if A == 0 {
		goto N
	}
	switch a - 47 {
	case 0, 15:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto O
	default:
	}
	if a == 32 {
		goto g
	}
O:
	if a <= 255 {
		goto P
	}
	C = 1
	m.StepsLeft = d - 1
	av = Fn5095(m, a, 10699700)
	b = m.M
	d = m.StepsLeft
	if av|base.B2i32(a == 12295)|(base.B2i32(uint32(a-19968) < 20902)|base.B2i32(uint32(a-12321) < 9)) != 0 {
		f = C
		goto d
	}
	m.StepsLeft = d - 1
	aw = Fn5095(m, a, 10700184)
	b = m.M
	d = m.StepsLeft
	if aw != 0 {
		f = C
		goto d
	}
	o = C
Q:
	X = a - 45
	if int32(1)<<(uint(X)%32)&8195 != 0 {
		goto R
	}
	Y = 0
S:
	if base.B2i32(a == 95)|Y != 0 {
		f = o
		goto d
	}
	if 256 <= a {
		goto T
	}
	if a == 183 {
		f = o
		goto d
	}
g:
	f = 0
d:
	if f != 0 {
		goto v
	}
	k = l0
	goto e
N:
	switch a - 47 {
	case 0, 15:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto U
	default:
	}
	if a == 32 {
		goto g
	}
U:
	V = 1
	W = 2
	if base.B2i32(uint32(a-48) < 11)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(a == 95)|base.B2i32(uint32(a-45) < uint32(W)))|(base.B2i32(a == 183)|base.B2i32(uint32(a-65536) < 917504)|(base.B2i32(uint32(a-65008) < 526)|base.B2i32(uint32(a-63744) < 1232)))|(base.B2i32(uint32(a-12289) < 43007)|base.B2i32(uint32(a-11264) < 1008)|(base.B2i32(uint32(a-8304) < 288)|base.B2i32(uint32(a-8255) < uint32(W)))|(base.B2i32(a&-2 == 8204)|base.B2i32(uint32(a-895) < 7297)|(base.B2i32(uint32(a-248) < 646)|base.B2i32(uint32(a-192) < 23)))) != 0 {
		f = V
		goto d
	}
	if 31 <= uint32(a-216) {
		goto g
	}
	f = V
	goto d
P:
	B = 1
	if base.B2i32(uint32(a-192) < 23)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(uint32(a-48) < 10)|base.B2i32(247 < a)) != 0 {
		f = B
		goto d
	}
	if 31 <= uint32(a-216) {
		o = B
		goto Q
	}
	f = B
	goto d
R:
	Y = base.B2i32(uint32(X) <= 13)
	goto S
T:
	m.StepsLeft = d - 1
	ax = Fn5095(m, a, 10700108)
	b = m.M
	d = m.StepsLeft
	if ax != 0 {
		f = o
		goto d
	}
	m.StepsLeft = d - 1
	ay = Fn5095(m, a, 10700248)
	b = m.M
	d = m.StepsLeft
	if ay != 0 {
		f = o
		goto d
	}
	goto g
r:
	switch a - 47 {
	case 0, 15:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto V
	default:
	}
	if a == 32 {
		goto h
	}
V:
	Z = 1
	if base.B2i32(a == 58)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(a == 95)|base.B2i32(uint32(a-65536) < 917504))|(base.B2i32(uint32(a-65008) < 526)|base.B2i32(uint32(a-63744) < 1232)|(base.B2i32(uint32(a-12289) < 43007)|base.B2i32(uint32(a-11264) < 1008)))|(base.B2i32(a&-2 == 8204)|base.B2i32(uint32(a-8304) < 288)|(base.B2i32(uint32(a-895) < 7297)|base.B2i32(uint32(a-880) < 14))|(base.B2i32(uint32(a-248) < 520)|base.B2i32(uint32(a-192) < 23))) != 0 {
		p = Z
		goto i
	}
	if 31 <= uint32(a-216) {
		goto h
	}
	p = Z
	goto i
t:
	if base.B2i32(uint32(a-192) < 23)|base.B2i32(uint32(a&-33-65) < 26)|(base.B2i32(uint32(a-216) < 31)|base.B2i32(247 < a)) != 0 {
		p = 1
		goto i
	}
	aa = base.B2i32(a == 95) | base.B2i32(a == 58)
	goto u
l:
	k = 0
	goto e
x:
	ac = ab & 255
	if N == ac {
		k = e
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 1
	c = ac
	goto A
y:
	q = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	v = q & 255
	w = *(*int32)(unsafe.Add(b, uint32(j)))
	if 0 <= q {
		goto W
	}
	if w < 2 {
		goto a
	}
	aA = int32(*(*int8)(unsafe.Add(b, uint32(e)+1)))
	if -65 < aA {
		goto a
	}
	if uint32(q) <= 4294967263 {
		goto X
	}
	if w == 2 {
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(b, uint32(e)+2)))
	if -65 < aC {
		goto a
	}
	if uint32(q) <= 4294967279 {
		goto Y
	}
	if uint32(w) < 4 {
		goto a
	}
	aF = int32(*(*int8)(unsafe.Add(b, uint32(e)+3)))
	if -65 < aF {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 4
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	af = v<<18&1835008 | aG&63<<12
	if uint32(af-1114112) < 4293918720 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(e)+3)))
	ag = 63
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	r = aH&ag | aI&ag<<6 | af
	goto j
W:
	if w <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	r = v
	goto j
X:
	if uint32(q) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 2
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	r = v<<6&1984 | aB&63
	goto j
Y:
	*(*int32)(unsafe.Add(b, uint32(j))) = 3
	ad = v << 12 & 61440
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	G = ad | aD&63<<6
	if uint32(G) < 2048 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	ae = G | aE&63
	if uint32(G) < 55296 {
		H = ae
		goto m
	}
	if uint32(ad) < 57344 {
		goto a
	}
	H = ae
	goto m
B:
	switch c - 47 {
	case 0, 15:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto Z
	default:
	}
	if c == 32 {
		goto f
	}
Z:
	ah = 1
	ai = 2
	if base.B2i32(uint32(c-48) < 11)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(c == 95)|base.B2i32(uint32(c-45) < uint32(ai)))|(base.B2i32(c == 183)|base.B2i32(uint32(c-65536) < 917504)|(base.B2i32(uint32(c-65008) < 526)|base.B2i32(uint32(c-63744) < 1232)))|(base.B2i32(uint32(c-12289) < 43007)|base.B2i32(uint32(c-11264) < 1008)|(base.B2i32(uint32(c-8304) < 288)|base.B2i32(uint32(c-8255) < uint32(ai)))|(base.B2i32(c&-2 == 8204)|base.B2i32(uint32(c-895) < 7297)|(base.B2i32(uint32(c-248) < 646)|base.B2i32(uint32(c-192) < 23)))) != 0 {
		g = ah
		goto c
	}
	if 31 <= uint32(c-216) {
		goto f
	}
	g = ah
	goto c
D:
	I = 1
	if base.B2i32(uint32(c-192) < 23)|base.B2i32(uint32(c&-33-65) < 26)|(base.B2i32(uint32(c-48) < 10)|base.B2i32(247 < c)) != 0 {
		g = I
		goto c
	}
	if 31 <= uint32(c-216) {
		s = I
		goto E
	}
	g = I
	goto c
F:
	ak = base.B2i32(uint32(aj) <= 13)
	goto G
H:
	m.StepsLeft = d - 1
	aL = Fn5095(m, c, 10700108)
	b = m.M
	d = m.StepsLeft
	if aL != 0 {
		g = s
		goto c
	}
	m.StepsLeft = d - 1
	aM = Fn5095(m, c, 10700248)
	b = m.M
	d = m.StepsLeft
	if aM != 0 {
		g = s
		goto c
	}
	goto f
	goto f
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, h, r, c, s, t, u, v, w, x, f, i, g, y int32
	var j, z, A, k, B, C, l, n, D, o, E, F, G, e, H, I int32
	var J, K int32
	m.StepsLeft = b - 1
	d = Fn6094(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = q & -4097
	m.StepsLeft = b - 1
	h = Fn5312(m, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn6084(m, h, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t | 64
	if l2 == 0 {
		e = c
		goto b
	}
	if l3 <= 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	v = Fn5334(m, u, l3, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(x)+16))
	i = 0
	if base.B2i32(f == i)|base.B2i32(c == i) != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + y
g:
	if 0 <= v {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	e = 0
b:
	if e != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn6092(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
h:
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn5313(m, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	H = Fn6103(m, d, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6080(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return d
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, k, d, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, h, i, y, z, j, A, B, C, D int32
	e = m.G0
	c = e + -64
	m.G0 = c
	f = e + -52
	base.MemoryFill(m, f, int32(0), int32(52))
	if l0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	m.StepsLeft = b - 1
	A = Fn5074(m, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
c:
	C = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	Fn85(m, C, e+-52)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	k = m.G0
	d = k - 16
	m.G0 = d
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(f == g) == g {
		goto e
	}
	j = -1
f:
	m.G0 = d + 16
	if j == 0 {
		goto c
	}
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto g
	}
	i = 0
h:
	m.StepsLeft = b - 1
	y = Fn5537(m, f, x, w, v, u, t, s, r, q, p, o, n, l, i, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
	goto f
g:
	i = 8524179
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn6220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, A, k, l, B, d, n, o, p, C, q, r, s, t int32
	var D, u, e, f, g, E, v, w, x, F, G, H, I, c, J, y int32
	var z int32
	_ = E
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto d
	}
	if i == 0 {
		e = h
		f = 1
		goto b
	}
	l = 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	d = (B - 1) & 255
	if uint32(d) < uint32(l) {
		goto e
	}
	n = 1
	o = l0 + 48
	m.StepsLeft = b - 1
	p = Fn712(m, o, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 2 {
		goto f
	}
	q = o
	r = 9
	s = n
	t = l
g:
	m.StepsLeft = b - 1
	Fn691(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	E = base.B2i32(g == 3039)
	if f != 0 {
		goto h
	}
	if e&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = 3039
	I = *(*int32)(unsafe.Add(a, _consts[113]))
	if I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3040
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
c:
	if g == 3039 {
		goto j
	}
	z = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
f:
	u = 0
	e = base.B2i32(p == u)
	f = u
	goto b
e:
	e = base.B2i32(d != 2)
	f = base.B2i32(d == 0)
	goto b
d:
	j = 1
	m.StepsLeft = b - 1
	Fn690(m, 0, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		q = k
		r = j
		s = k
		t = h
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	if g == 3039 {
		goto l
	}
	v = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
l:
	v = 3
	goto m
i:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = w
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn87(m, x)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	Fn4982(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	goto c
j:
	z = 3
	goto k
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, B, c, C, s, D, i, E, g, t, j, k, l, F, u, v int32
	var n, w, x, G, H, o, y, I, h, p, z, q, J, K, A, r int32
	var L, N, O, P, Q, R, S, T, e, U, V, W, X, d int32
	f = 0
	B = m.G0
	c = B - 160
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	C = Fn23721(m, l0, 8957451)
	b = m.M
	a = m.StepsLeft
	if C != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	i = Fn5211(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		h = l0
		p = f
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if g != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	G = Fn5208(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
	y = 1
i:
	m.StepsLeft = a - 1
	Fn5200(m, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		h = o
		p = y
		goto d
	}
	d = 0
b:
	m.G0 = c + 160
	m.StepsLeft = a
	return d
f:
	s = 0
	m.StepsLeft = a - 1
	Fn23443(m, s, 2, 8499015, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	z = 0
	m.StepsLeft = a - 1
	q = Fn3206(m, h, c+12, z)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if base.B2i32(l2 == z)|base.B2i32(q == 0) != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(q)))
	A = *(*int32)(unsafe.Add(b, uint32(K)+12))
	if A == 0 {
		goto c
	}
	r = 0
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	N = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, L, 2, c+16, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto c
	}
	if p == 0 {
		d = r
		goto b
	}
	P = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = r
	goto b
g:
	t = 8700308
	if base.B2i32(g == t)|0 != 0 {
		goto e
	}
	if g == 0 {
		goto j
	}
	j = g
	k = t
	l = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = F - u
	if v != 0 {
		w = v
		goto l
	}
	if l == 0 {
		goto e
	}
	n = 1
	if u != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto k
	}
e:
	w = 0
l:
	x = w
m:
	if x != 0 {
		o = l0
		y = f
		goto i
	}
	goto h
j:
	x = -1
	goto m
c:
	m.StepsLeft = a - 1
	R = Fn6208(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn3211(m, T, l1, 8, 0, R)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
o:
	if p == 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = e
	goto b
n:
	V = *(*int32)(unsafe.Add(b, uint32(e)+84))
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = V | 128
	goto o
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var H, d, c, aB, aC, i, j, bh, I, bi, bj, bk, bl, bm, J, aD int32
	var aE, aF, K, bn, aG, aH, bo, L, bp, N, O, aI, bq, br, bs, bt int32
	var bu, k, l, bv, P, bw, bx, by, bz, bA, Q, aJ, aK, aL, R, bB int32
	var aM, aN, bC, S, bD, T, U, aO, bE, bF, bG, bH, n, s, V, aP int32
	var aQ, bI, W, bJ, e, o, bK, X, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var Y, t, Z, u, bT, bU, bV, bW, v, aa, bX, bY, bZ, b0, b1, b2 int32
	var aR, b3, b4, f, p, b5, ab, b6, b7, b8, b9, ca, cb, cc, cd, ac int32
	var w, ad, x, ce, cf, cg, ch, y, ae, ci, cj, ck, cl, cm, cn, aS int32
	var co, cp, g, q, cq, af, cr, cs, ct, cu, cv, cw, cx, cy, ag, z int32
	var ah, A, cz, cA, cB, cC, B, ai, cD, cE, cF, cG, cH, cI, aT, cJ int32
	var cK, cL, h, r, cM, aj, cN, cO, cP, cQ, cR, cS, cT, cU, ak, C int32
	var al, D, cV, cW, cX, cY, E, am, cZ, c0, c1, c2, c3, c4 int32
	var c5, an, c6, em, c7, en, ao, c8, eo, c9, ep, da, db, dc, F, dd int64
	var eq, de, df, dg, er, dh, es, ap, di, et, dj, eu, dk, dl, aq, dm int64
	var ev, dn, ew, ar, do, ex, dp, ey, dq, aU, dr, G, ds, ez, dt, aV int64
	var du, eA, dv, eB, as, dw, eC, dx, eD, dy, dz, aW, dA, at, dB, eE int64
	var eF, dC, eG, eH, au, dD, eI, eJ, dE, eK, eL, dF, aX, aY, aZ, eM int64
	var eN, dG, a0, dH, eO, eP, dI, eQ, dJ, eR, dK, dL, a1, dM, av, dN int64
	var eS, eT, dO, eU, eV, aw, dP, eW, eX, dQ, eY, eZ, dR, a2, a3, a4 int64
	var e0, e1, dS, a5, dT, e2, e3, dU, e4, dV, e5, dW, dX, a6, dY, ax int64
	var dZ, e6, e7, d0, e8, e9, ay, d1, fa, fb, d2, fc, fd, d3, a7, a8 int64
	var a9, fe, ff, d4, ba, d5, fg, fh, d6, fi, d7, fj, d8, d9, bb, ea int64
	var az, eb, fk, fl, ec, fm, fn, aA, ed, fo, fp, ee, fq, fr, ef, bc int64
	var bd, be, fs, ft, eg, bf, eh, fu, fv, ei, fw, ej, fx, ek, el, bg int64
	if l4 <= l2 {
		goto h
	}
	H = l2
	d = l3
	c = l4
	aB = l1
i:
	if H <= 0 {
		goto j
	}
	bt = l0 + c<<2
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	dl = 0
	if c <= 0 {
		goto k
	}
	if 4 <= uint32(c) {
		goto l
	}
	aJ = l0
	aK = d
	aL = c
	dr = dl
m:
	G = base.I64_extend_i32_u(bu)
	R = 0
	ds = dr
	bB = aL
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(aK+R))))
	dt = ez*G + ds
	*(*uint32)(unsafe.Add(a, uint32(aJ+R))) = uint32(dt)
	aM = R + 4
	aV = int64(uint64(dt) >> 32)
	aN = bB - 1
	if aN != 0 {
		R = aM
		ds = aV
		bB = aN
		goto n
	}
	if uint32(aL) < 4 {
		aW = aV
		goto c
	}
	bC = 0
	S = bC
	bD = bC
	du = aV
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + (aJ + aM)
	U = S + (aK + aM)
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	dv = eA*G + du
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(dv)
	aO = 4
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(U+aO))))
	as = 32
	dw = eB*G + int64(uint64(dv)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(T+aO))) = uint32(dw)
	bE = 8
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(U+bE))))
	dx = eC*G + int64(uint64(dw)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(T+bE))) = uint32(dx)
	bF = 12
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(U+bF))))
	dy = eD*G + int64(uint64(dx)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(T+bF))) = uint32(dy)
	dz = int64(uint64(dy) >> (uint(as) % 64))
	bG = bD + aO
	if aN != bG {
		S = S + 16
		bD = bG
		du = dz
		goto o
	}
	aW = dz
c:
	bH = base.I32_wrap_i64(aW)
p:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bH
	if H == 1 {
		goto a
	}
	n = H
	s = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = s + bt
	aP = 4
	aQ = l0 + s
	bI = aQ + aP
	W = s + aB
	bJ = *(*int32)(unsafe.Add(a, uint32(W+aP)))
	dA = 0
	if c <= 0 {
		goto r
	}
	if 4 <= uint32(c) {
		goto s
	}
	t = bI
	Z = d
	u = c
	aY = dA
t:
	aZ = base.I64_extend_i32_u(bJ)
	if u&1 != 0 {
		goto u
	}
	bU = t
	bV = Z
	a0 = aY
	bW = u
v:
	if u == 1 {
		a1 = a0
		goto d
	}
	v = bU
	aa = bV
	bX = bW
	dH = a0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	dI = dH + eO + eP*aZ
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(dI)
	bY = 4
	bZ = v + bY
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	dJ = 32
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(aa+bY))))
	dK = eQ + int64(uint64(dI)>>(uint(dJ)%64)) + eR*aZ
	*(*uint32)(unsafe.Add(a, uint32(bZ))) = uint32(dK)
	dL = int64(uint64(dK) >> (uint(dJ) % 64))
	b0 = 8
	b1 = bX - 2
	if b1 != 0 {
		v = v + b0
		aa = aa + b0
		bX = b1
		dH = dL
		goto w
	}
	a1 = dL
d:
	b2 = base.I32_wrap_i64(a1)
x:
	*(*int32)(unsafe.Add(a, uint32(V+aP))) = b2
	if n == 2 {
		goto a
	}
	aR = 8
	b3 = aQ + aR
	b4 = *(*int32)(unsafe.Add(a, uint32(W+aR)))
	dM = 0
	if c <= 0 {
		goto y
	}
	if 4 <= uint32(c) {
		goto z
	}
	w = b3
	ad = d
	x = c
	a3 = dM
A:
	a4 = base.I64_extend_i32_u(b4)
	if x&1 != 0 {
		goto B
	}
	cf = w
	cg = ad
	a5 = a3
	ch = x
C:
	if x == 1 {
		a6 = a5
		goto e
	}
	y = cf
	ae = cg
	ci = ch
	dT = a5
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	dU = dT + e2 + e3*a4
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(dU)
	cj = 4
	ck = y + cj
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(ck))))
	dV = 32
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(ae+cj))))
	dW = e4 + int64(uint64(dU)>>(uint(dV)%64)) + e5*a4
	*(*uint32)(unsafe.Add(a, uint32(ck))) = uint32(dW)
	dX = int64(uint64(dW) >> (uint(dV) % 64))
	cl = 8
	cm = ci - 2
	if cm != 0 {
		y = y + cl
		ae = ae + cl
		ci = cm
		dT = dX
		goto D
	}
	a6 = dX
e:
	cn = base.I32_wrap_i64(a6)
E:
	*(*int32)(unsafe.Add(a, uint32(V+aR))) = cn
	if uint32(n) < 4 {
		goto a
	}
	aS = 12
	co = aQ + aS
	cp = *(*int32)(unsafe.Add(a, uint32(W+aS)))
	dY = 0
	if c <= 0 {
		goto F
	}
	if 4 <= uint32(c) {
		goto G
	}
	z = co
	ah = d
	A = c
	a8 = dY
H:
	a9 = base.I64_extend_i32_u(cp)
	if A&1 != 0 {
		goto I
	}
	cA = z
	cB = ah
	ba = a8
	cC = A
J:
	if A == 1 {
		bb = ba
		goto f
	}
	B = cA
	ai = cB
	cD = cC
	d5 = ba
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	d6 = d5 + fg + fh*a9
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(d6)
	cE = 4
	cF = B + cE
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	d7 = 32
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+cE))))
	d8 = fi + int64(uint64(d6)>>(uint(d7)%64)) + fj*a9
	*(*uint32)(unsafe.Add(a, uint32(cF))) = uint32(d8)
	d9 = int64(uint64(d8) >> (uint(d7) % 64))
	cG = 8
	cH = cD - 2
	if cH != 0 {
		B = B + cG
		ai = ai + cG
		cD = cH
		d5 = d9
		goto K
	}
	bb = d9
f:
	cI = base.I32_wrap_i64(bb)
L:
	*(*int32)(unsafe.Add(a, uint32(V+aS))) = cI
	if n == 4 {
		goto a
	}
	aT = 16
	cJ = s + aT
	cK = cJ + l0
	cL = *(*int32)(unsafe.Add(a, uint32(W+aT)))
	ea = 0
	if c <= 0 {
		goto M
	}
	if 4 <= uint32(c) {
		goto N
	}
	C = cK
	al = d
	D = c
	bd = ea
O:
	be = base.I64_extend_i32_u(cL)
	if D&1 != 0 {
		goto P
	}
	cW = C
	cX = al
	bf = bd
	cY = D
Q:
	if D == 1 {
		bg = bf
		goto g
	}
	E = cW
	am = cX
	cZ = cY
	eh = bf
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	ei = eh + fu + fv*be
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(ei)
	c0 = 4
	c1 = E + c0
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(c1))))
	ej = 32
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(am+c0))))
	ek = fw + int64(uint64(ei)>>(uint(ej)%64)) + fx*be
	*(*uint32)(unsafe.Add(a, uint32(c1))) = uint32(ek)
	el = int64(uint64(ek) >> (uint(ej) % 64))
	c2 = 8
	c3 = cZ - 2
	if c3 != 0 {
		E = E + c2
		am = am + c2
		cZ = c3
		eh = el
		goto R
	}
	bg = el
g:
	c4 = base.I32_wrap_i64(bg)
S:
	*(*int32)(unsafe.Add(a, uint32(V+aT))) = c4
	if 5 < uint32(n) {
		n = n - 4
		s = cJ
		goto q
	}
a:
	m.StepsLeft = b
	return
h:
	H = l4
	d = l1
	c = l2
	aB = l3
	goto i
j:
	aC = 0
	c5 = 0
	if c <= aC {
		goto b
	}
	if 4 <= uint32(c) {
		goto T
	}
	aD = l0
	aE = d
	aF = c
	dc = c5
U:
	F = base.I64_extend_i32_u(aC)
	K = 0
	dd = dc
	bn = aF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(aE+K))))
	de = eq*F + dd
	*(*uint32)(unsafe.Add(a, uint32(aD+K))) = uint32(de)
	aG = K + 4
	df = int64(uint64(de) >> 32)
	aH = bn - 1
	if aH != 0 {
		K = aG
		dd = df
		bn = aH
		goto V
	}
	if uint32(aF) < 4 {
		goto b
	}
	bo = 0
	L = bo
	bp = bo
	dg = df
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + (aD + aG)
	O = L + (aE + aG)
	er = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	dh = er*F + dg
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(dh)
	aI = 4
	es = int64(*(*uint32)(unsafe.Add(a, uint32(O+aI))))
	ap = 32
	di = es*F + int64(uint64(dh)>>(uint(ap)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+aI))) = uint32(di)
	bq = 8
	et = int64(*(*uint32)(unsafe.Add(a, uint32(O+bq))))
	dj = et*F + int64(uint64(di)>>(uint(ap)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+bq))) = uint32(dj)
	br = 12
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(O+br))))
	dk = eu*F + int64(uint64(dj)>>(uint(ap)%64))
	*(*uint32)(unsafe.Add(a, uint32(N+br))) = uint32(dk)
	bs = bp + aI
	if aH != bs {
		L = L + 16
		bp = bs
		dg = int64(uint64(dk) >> (uint(ap) % 64))
		goto W
	}
b:
	m.StepsLeft = b
	return
T:
	an = base.I64_extend_i32_u(aC)
	i = l0
	j = d
	bh = c
	c6 = c5
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	c7 = em*an + c6
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(c7)
	I = 4
	en = int64(*(*uint32)(unsafe.Add(a, uint32(j+I))))
	ao = 32
	c8 = en*an + int64(uint64(c7)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+I))) = uint32(c8)
	bi = 8
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(j+bi))))
	c9 = eo*an + int64(uint64(c8)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+bi))) = uint32(c9)
	bj = 12
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(j+bj))))
	da = ep*an + int64(uint64(c9)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+bj))) = uint32(da)
	db = int64(uint64(da) >> (uint(ao) % 64))
	bk = 16
	bl = i + bk
	bm = j + bk
	J = bh - I
	if uint32(I) <= uint32(J) {
		i = bl
		j = bm
		bh = J
		c6 = db
		goto X
	}
	if J == 0 {
		goto b
	}
	aD = bl
	aE = bm
	aF = J
	dc = db
	goto U
k:
	bH = 0
	goto p
l:
	aq = base.I64_extend_i32_u(bu)
	k = l0
	l = d
	bv = c
	dm = dl
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	dn = ev*aq + dm
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(dn)
	P = 4
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(l+P))))
	ar = 32
	do = ew*aq + int64(uint64(dn)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+P))) = uint32(do)
	bw = 8
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(l+bw))))
	dp = ex*aq + int64(uint64(do)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+bw))) = uint32(dp)
	bx = 12
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(l+bx))))
	dq = ey*aq + int64(uint64(dp)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(k+bx))) = uint32(dq)
	aU = int64(uint64(dq) >> (uint(ar) % 64))
	by = 16
	bz = k + by
	bA = l + by
	Q = bv - P
	if uint32(P) <= uint32(Q) {
		k = bz
		l = bA
		bv = Q
		dm = aU
		goto Y
	}
	if Q == 0 {
		aW = aU
		goto c
	}
	aJ = bz
	aK = bA
	aL = Q
	dr = aU
	goto m
r:
	b2 = 0
	goto x
s:
	at = base.I64_extend_i32_u(bJ)
	e = bI
	o = d
	bK = c
	dB = dA
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	dC = dB + eE + eF*at
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(dC)
	X = 4
	bL = e + X
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(o+X))))
	au = 32
	dD = eG + eH*at + int64(uint64(dC)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(dD)
	bM = 8
	bN = e + bM
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(bN))))
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(o+bM))))
	dE = eI + eJ*at + int64(uint64(dD)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(bN))) = uint32(dE)
	bO = 12
	bP = e + bO
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(bP))))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(o+bO))))
	dF = eK + eL*at + int64(uint64(dE)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(bP))) = uint32(dF)
	aX = int64(uint64(dF) >> (uint(au) % 64))
	bQ = 16
	bR = e + bQ
	bS = o + bQ
	Y = bK - X
	if uint32(X) <= uint32(Y) {
		e = bR
		o = bS
		bK = Y
		dB = aX
		goto Z
	}
	if Y == 0 {
		a1 = aX
		goto d
	}
	t = bR
	Z = bS
	u = Y
	aY = aX
	goto t
u:
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	dG = aY + eM + eN*aZ
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(dG)
	bT = 4
	bU = t + bT
	bV = Z + bT
	a0 = int64(uint64(dG) >> 32)
	bW = u - 1
	goto v
y:
	cn = 0
	goto E
z:
	av = base.I64_extend_i32_u(b4)
	f = b3
	p = d
	b5 = c
	dN = dM
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	dO = dN + eS + eT*av
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(dO)
	ab = 4
	b6 = f + ab
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(b6))))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(p+ab))))
	aw = 32
	dP = eU + eV*av + int64(uint64(dO)>>(uint(aw)%64))
	*(*uint32)(unsafe.Add(a, uint32(b6))) = uint32(dP)
	b7 = 8
	b8 = f + b7
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(p+b7))))
	dQ = eW + eX*av + int64(uint64(dP)>>(uint(aw)%64))
	*(*uint32)(unsafe.Add(a, uint32(b8))) = uint32(dQ)
	b9 = 12
	ca = f + b9
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(ca))))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(p+b9))))
	dR = eY + eZ*av + int64(uint64(dQ)>>(uint(aw)%64))
	*(*uint32)(unsafe.Add(a, uint32(ca))) = uint32(dR)
	a2 = int64(uint64(dR) >> (uint(aw) % 64))
	cb = 16
	cc = f + cb
	cd = p + cb
	ac = b5 - ab
	if uint32(ab) <= uint32(ac) {
		f = cc
		p = cd
		b5 = ac
		dN = a2
		goto aa
	}
	if ac == 0 {
		a6 = a2
		goto e
	}
	w = cc
	ad = cd
	x = ac
	a3 = a2
	goto A
B:
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	dS = a3 + e0 + e1*a4
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(dS)
	ce = 4
	cf = w + ce
	cg = ad + ce
	a5 = int64(uint64(dS) >> 32)
	ch = x - 1
	goto C
F:
	cI = 0
	goto L
G:
	ax = base.I64_extend_i32_u(cp)
	g = co
	q = d
	cq = c
	dZ = dY
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	d0 = dZ + e6 + e7*ax
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(d0)
	af = 4
	cr = g + af
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(q+af))))
	ay = 32
	d1 = e8 + e9*ax + int64(uint64(d0)>>(uint(ay)%64))
	*(*uint32)(unsafe.Add(a, uint32(cr))) = uint32(d1)
	cs = 8
	ct = g + cs
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(q+cs))))
	d2 = fa + fb*ax + int64(uint64(d1)>>(uint(ay)%64))
	*(*uint32)(unsafe.Add(a, uint32(ct))) = uint32(d2)
	cu = 12
	cv = g + cu
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(cv))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(q+cu))))
	d3 = fc + fd*ax + int64(uint64(d2)>>(uint(ay)%64))
	*(*uint32)(unsafe.Add(a, uint32(cv))) = uint32(d3)
	a7 = int64(uint64(d3) >> (uint(ay) % 64))
	cw = 16
	cx = g + cw
	cy = q + cw
	ag = cq - af
	if uint32(af) <= uint32(ag) {
		g = cx
		q = cy
		cq = ag
		dZ = a7
		goto ab
	}
	if ag == 0 {
		bb = a7
		goto f
	}
	z = cx
	ah = cy
	A = ag
	a8 = a7
	goto H
I:
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	d4 = a8 + fe + ff*a9
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(d4)
	cz = 4
	cA = z + cz
	cB = ah + cz
	ba = int64(uint64(d4) >> 32)
	cC = A - 1
	goto J
M:
	c4 = 0
	goto S
N:
	az = base.I64_extend_i32_u(cL)
	h = cK
	r = d
	cM = c
	eb = ea
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	ec = eb + fk + fl*az
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(ec)
	aj = 4
	cN = h + aj
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(r+aj))))
	aA = 32
	ed = fm + fn*az + int64(uint64(ec)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(cN))) = uint32(ed)
	cO = 8
	cP = h + cO
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(cP))))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(r+cO))))
	ee = fo + fp*az + int64(uint64(ed)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(cP))) = uint32(ee)
	cQ = 12
	cR = h + cQ
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(cR))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(r+cQ))))
	ef = fq + fr*az + int64(uint64(ee)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(cR))) = uint32(ef)
	bc = int64(uint64(ef) >> (uint(aA) % 64))
	cS = 16
	cT = h + cS
	cU = r + cS
	ak = cM - aj
	if uint32(aj) <= uint32(ak) {
		h = cT
		r = cU
		cM = ak
		eb = bc
		goto ac
	}
	if ak == 0 {
		bg = bc
		goto g
	}
	C = cT
	al = cU
	D = ak
	bd = bc
	goto O
P:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	eg = bd + fs + ft*be
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(eg)
	cV = 4
	cW = C + cV
	cX = al + cV
	bf = int64(uint64(eg) >> 32)
	cY = D - 1
	goto Q
}
func Fn6512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, e, p, f, q, r, g, s, h, t, u, v, w, c int32
	var d, i, j, x, k, y, z, A int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l < l1 {
		goto d
	}
e:
	m.StepsLeft = a
	return l0
d:
	if 16777216 <= l1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f&2 != 0 {
		goto g
	}
	h = l1 << 2
	if f&8 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	v = Fn11755(m, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
i:
	if c == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i <= 0 {
		goto c
	}
	j = i << 2
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, c, d, j)
c:
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = x << 2
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if y&8 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11760(m, d, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto e
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8620053)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 3, 114, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8620053)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 3, 105, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	t = Fn6437(m, h, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto i
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn6439(m, d, k, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, h, i, r, s, t, d, j, e, f, u, v, w, x, y int32
	var k, l, z, A, g, n, o, p, B, C, D, E, F int32
	_, _, _, _, _, _ = s, u, x, z, B, E
	q = m.G0
	c = q - 80
	m.G0 = c
	if 0 < l3 {
		goto c
	}
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return
c:
	h = 1
	i = l3 - h
	if l3 == h {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = r
	m.StepsLeft = a - 1
	s = Fn6354(m, l0, 8913132, c - -64)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
	if i != d {
		goto e
	}
	p = d
f:
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9059171
	m.StepsLeft = a - 1
	B = Fn6354(m, l0, 8511513, c+16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	m.StepsLeft = a - 1
	E = Fn6354(m, l0, 8814823, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	j = l3 - 2
	e = d
	f = l2 + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = w
	m.StepsLeft = a - 1
	x = Fn6354(m, l0, 8913132, c+32)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e + 1
	if 16 <= k {
		goto j
	}
	g = k
k:
	n = 1
	o = j - n
	if o != 0 {
		j = o
		e = g
		f = f + n
		goto g
	}
	p = g
	goto f
h:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 9059171
	m.StepsLeft = a - 1
	u = Fn6354(m, l0, 8511513, c+48)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	l = 0
	m.StepsLeft = a - 1
	z = Fn6354(m, l0, 9059145, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = l
	goto k
}
func Fn6644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, c, s, d, t, u, v, h, w, x, y, z, i, g int32
	var j, A, k, B, l, C, n, D, o, E, p, F, q, G, e int64
	_ = y
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	d = Fn6633(m, f, f, s, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		g = f
		goto c
	}
	if 9 <= uint32(d) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	y = Fn6633(m, c+8, l1, x, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	i = 1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == i {
		e = j
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	k = A | j<<8
	if d == 2 {
		e = k
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	l = B | k<<8
	if d == 3 {
		e = l
		goto a
	}
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	n = C | l<<8
	if d == 4 {
		e = n
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	o = D | n<<8
	if d == 5 {
		e = o
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	p = E | o<<8
	if d == 6 {
		e = p
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	q = F | p<<8
	if d == 7 {
		e = q
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = G | q<<8
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	g = i
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8437956)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11752(m, 13, 223, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = f
	goto c
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, f, p, q, r, s, t, c, g, e, h, u, i, j int32
	var v, w, k, x, y, z, l, A int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch q - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8436119)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 124, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8436119)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(c) < uint32(l2) {
		goto f
	}
	if l2 == c {
		goto b
	}
	e = l2 + d
	h = c - l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if u == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8546499)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 126, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	s = Fn6728(m, l1, l2, d, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
f:
	g = l2 - c
	if g != 0 {
		goto i
	}
j:
	if c != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return 1
i:
	base.MemoryFill(m, l1+c, int32(0), g)
	goto j
k:
	base.MemoryCopy(m, l1, d, c)
	goto l
b:
	if l2 != 0 {
		goto m
	}
n:
	m.StepsLeft = a
	return 1
h:
	i = 1
	j = h - i
	if j != 0 {
		e = e + i
		h = j
		goto g
	}
	goto b
m:
	base.MemoryCopy(m, l1, d, l2)
	goto n
}
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, r, s, h, t, c, i, u, j, v, k, d, e, w, l int32
	var n, x, y, o, z, A, f, B, C, p, D int32
	if l1|l3 != 0 {
		goto d
	}
	g = 0
e:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l4 != q {
		goto f
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = base.B2i32(c == 0)
	if l3 != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if u == 0 {
		goto b
	}
	if l1 == 0 {
		f = 1
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto i
	}
	k = 0
	d = c + (base.B2i32(l4 == 4) | i)
	m.StepsLeft = a - 1
	e = Fn11754(m, d, 9059171, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	l = d
	n = e
j:
	if uint32(l) < uint32(c) {
		goto k
	}
	if i == 0 {
		goto l
	}
m:
	f = 1
c:
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8620003)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, p, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	g = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8620003)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 129, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	goto h
i:
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	l = v
	n = j
	goto j
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8620003)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 116, o, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	base.MemoryCopy(m, n, A, c)
	goto m
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, F, b, h, i, g, e, G, o, d, p, q, H, r, I, J int32
	var K, L, s, N, t, O, u, P, v, Q, w, x, y, l, j, z int32
	var A, B, k, C, D, R, S, n int32
	var T, U, E, V, W int64
	_ = S
	f = 0
	F = m.G0
	b = F - 320
	m.G0 = b
	h = b + 144
	i = 100
	base.MemoryFill(m, h, f, i)
	g = b + 32
	base.MemoryFill(m, g, f, i)
	e = b + 256
	if base.B2i32(h == f)|i == f {
		goto b
	}
	o = i
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8428311
	d = b + 12
	p = 100
	q = 0
	if base.B2i32(g == q)|p == q {
		goto d
	}
	r = p
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8428294
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = I
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = J
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	m.StepsLeft = c - 1
	K = Fn8279(m, l0, l1, e)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	if K == 0 {
		n = f
		goto a
	}
	s = b + 276
	if s == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = base.B2i32(N != -1)
h:
	if t != 0 {
		goto i
	}
	u = b + 256
	if u == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = base.B2i32(P != -1)
k:
	if v == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+272))
	w = b + 144
	x = 1
	y = Q
m:
	if uint32(y) < 2 {
		goto n
	}
	l = w
o:
	j = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = l2 + j
	A = l + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	k = j + 1
	if 79 != k {
		j = k
		goto p
	}
	C = l2 + k
	D = l + k
r:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(R)
	m.StepsLeft = c - 1
	S = Fn23713(m, D)
	a = m.M
	c = m.StepsLeft
	n = x
a:
	m.G0 = b + 320
	m.StepsLeft = c
	return n
b:
	m.StepsLeft = c - 1
	G = Fn23713(m, h)
	a = m.M
	c = m.StepsLeft
	o = G
	goto c
d:
	m.StepsLeft = c - 1
	H = Fn23713(m, g)
	a = m.M
	c = m.StepsLeft
	r = H
	goto e
f:
	m.StepsLeft = c
	return 0
g:
	t = 0
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+292))
	w = g
	x = 2
	y = O
	goto m
j:
	v = 0
	goto k
l:
	n = -2
	goto a
n:
	l = 8871072
	goto o
q:
	C = z
	D = A
	goto r
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, s, k, t, l, f, u, v, w, n, x, c, g, d, e int32
	var y, z, A, h, B, C, D, E, o, F, G, H, p, i, I, j int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800305)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 150, k, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
g:
	if l1 == 0 {
		j = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l != 0 {
		c = l
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn8239(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f != 0 {
		c = f
		g = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8800305)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q&8 != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return j
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn8276(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn8281(m, d, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(d == h) == h {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8402198)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn8277(m, d, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
j:
	if p != 0 {
		goto k
	}
	i = 0
	if g == i {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a - 1
	Fn8243(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = i
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = e
	m.StepsLeft = a - 1
	Fn6884(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = e
	goto j
h:
	m.StepsLeft = a - 1
	B = Fn8235(m, c, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	goto i
k:
	m.StepsLeft = a
	return 1
}
func Fn6914(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, t, u, v, e, f, w, k, l, x, g, n, y, z int32
	var o, A, h, i, B, p, C, q, D, E, F, r, G, j int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < t {
		j = d
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn6515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8746782)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11752(m, 3, 524291, r, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
d:
	if l1 == 0 {
		goto c
	}
	if l1 != 1 {
		goto e
	}
	i = d
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = (i - B) >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = C + i<<2
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = D & p
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	j = 1
	goto b
e:
	e = d
	f = 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 31
	l = (e - w) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = x + f
	n = g - 4
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y & l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = (e - z + 1) >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o & A
	h = e + 2
	if l1&-2 != h {
		e = h
		f = f + 8
		goto g
	}
	if l1&1 == 0 {
		goto c
	}
	i = h
	goto f
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, c, q, r, i, s, f, t, u, v, w, x, j, k, g int32
	var l, n, y, z, A, B, h, C, D, E, F, e, G, H, o int32
	_ = G
	d = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if l2 == d {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn6326(m, 45641732)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn7214(m, l0, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn6341(m, f, 115, 0, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		e = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
c:
	e = 1
b:
	m.StepsLeft = b - 1
	G = Fn6327(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = e
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8800959)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11752(m, 59, 786690, i, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		o = d
		goto f
	}
a:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)+12))
		C = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = C
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = D
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(k) < uint32(l) {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k - l
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + B
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, j, y, n)
	goto h
}
func Fn7264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bE, bF, bG, c, bH, bI, d, bJ, ay, bK, bL, bM, az, bN, bO int32
	var bP, bQ, bR, s, aA, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1 int32
	var g, aB, aC, u, j, b2, k, aD, l, aE, aF, b3, aG, b4, aH, aI int32
	var n, v, b5, h, w, x, y, b6, aJ, b7, z, o, aK, aL, aM, A int32
	var aN, aO, B, C, aP, aQ, D, E, aR, F, G, aS, H, I, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, b8, J, a1, a2, K, a3, L, N, a4, O int32
	var P, a5, Q, R, a6, a7, S, b9, T, i, U, V, W, ca, a8, cb int32
	var X, p, a9, ba, bb, Y, bc, bd, Z, aa, be, bf, ab, ac, bg, ad int32
	var ae, bh, af, ag, bi, bj, bk, bl, bm, bn, bo, bp, cc, ah, bq, br int32
	var ai, bs, aj, ak, bt, al, am, bu, an, ao, bv, bw, ap, cd, e, bx int32
	var ce, by, aq, cf, q, ar, r, as, bz, at, bA, cg, ch, au, av, bB int32
	var aw, ci, cj, ax, ck, cl, bC, bD, cm int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bE != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9
	m.StepsLeft = b
	return 1
n:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	c = Fn6440(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bK <= 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	az = bM & 1
p:
	if az == 0 {
		goto q
	}
r:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if bP != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = 0
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bS != 1 {
		t = aA
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != 1 {
		t = aA
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = base.B2i32(bV == 0)
e:
	if t == 0 {
		goto s
	}
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW | 8
s:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bY = Fn6514(m, d, bX)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	b0 = Fn6491(m, d, 1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto t
	}
	aB = 0
u:
	if aB == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != 0 {
		goto w
	}
	j = 1
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != b2 {
		n = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD < k {
		n = j
		goto c
	}
	if aD <= k {
		goto y
	}
z:
	if u != 0 {
		goto A
	}
	aI = -1
B:
	n = aI
c:
	v = n
f:
	if 0 <= v {
		goto C
	}
D:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = x - 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if b6&4 != 0 {
		goto E
	}
	if x == 0 {
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b8+y<<2)))
	a1 = 0
	a2 = 16
	K = int32(uint32(J) >> (uint(a2) % 32))
	if K != 0 {
		goto G
	}
	a3 = a1
H:
	if K != 0 {
		goto I
	}
	L = J
J:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto K
	}
	a4 = 0
L:
	if N != 0 {
		goto M
	}
	O = L
N:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto O
	}
	a5 = 0
P:
	if P != 0 {
		goto Q
	}
	Q = O
R:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto S
	}
	a6 = 0
T:
	if R != 0 {
		goto U
	}
	a7 = Q
V:
	S = y<<5 | base.B2i32(J != a1) | a3 | a4 | a5 | a6 + base.B2i32(1 < uint32(a7))
g:
	if S <= 511 {
		goto W
	}
X:
	T = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = V - T
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ca&4 != 0 {
		goto Y
	}
	if V == 0 {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(cc+W<<2)))
	bq = 0
	br = 16
	ai = int32(uint32(ah) >> (uint(br) % 32))
	if ai != 0 {
		goto aa
	}
	bs = bq
ab:
	if ai != 0 {
		goto ac
	}
	aj = ah
ad:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto ae
	}
	bt = 0
af:
	if ak != 0 {
		goto ag
	}
	al = aj
ah:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto ai
	}
	bu = 0
aj:
	if am != 0 {
		goto ak
	}
	an = al
al:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto am
	}
	bv = 0
an:
	if ao != 0 {
		goto ao
	}
	bw = an
ap:
	ap = W<<5 | base.B2i32(ah != bq) | bs | bt | bu | bv + base.B2i32(1 < uint32(bw))
h:
	if ap < 10001 {
		e = T
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cd | 256
	e = T
b:
	if c != 0 {
		goto aq
	}
i:
	m.StepsLeft = b - 1
	Fn6444(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return e
l:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bF != 0 {
		goto n
	}
	goto m
a:
	m.StepsLeft = b
	return 0
o:
	az = 0
	goto p
q:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bN | 1
	goto r
t:
	aB = g
	goto u
v:
	if g != 0 {
		goto ar
	}
	aC = base.B2i32(d != 0)
as:
	v = aC
	goto f
ar:
	aC = -1
	goto as
w:
	j = -1
	goto x
y:
	l = k<<2 - 4
	aE = k + 1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = aE - 1
	if aF <= 0 {
		goto au
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(b3+l)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(b4+l)))
	if uint32(aH) < uint32(aG) {
		n = j
		goto c
	}
	if uint32(aH) <= uint32(aG) {
		l = l - 4
		aE = aF
		goto at
	}
	goto z
au:
	v = 0
	goto f
A:
	aI = 1
	goto B
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b5 | 8
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aJ {
		goto av
	}
	aZ = w
aw:
	if x != 0 {
		goto ax
	}
	a0 = 0
ay:
	S = a0
	goto g
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	z = b7
	o = y
	aK = w
	aL = aJ
	aM = w
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto aA
	}
	A = -1
aB:
	aN = 0
	aO = 16
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	C = int32(uint32(B) >> (uint(aO) % 32))
	if C != 0 {
		goto aC
	}
	aP = aN
aD:
	aQ = 0
	if C != 0 {
		goto aE
	}
	D = B
aF:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto aG
	}
	aR = aQ
aH:
	if E != 0 {
		goto aI
	}
	F = D
aJ:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto aK
	}
	aS = 0
aL:
	if G != 0 {
		goto aM
	}
	H = F
aN:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto aO
	}
	aT = 0
aP:
	if I != 0 {
		goto aQ
	}
	aU = H
aR:
	if o != 0 {
		goto aS
	}
	aV = aP | base.B2i32(B != aQ) | aR | aS | aT + base.B2i32(1 < uint32(aU))
aT:
	aW = (A^-1)&32 + aK + aV
	aX = 1
	aY = aL - aX
	if aY != 0 {
		z = z + 4
		o = o - aX
		aK = aW
		aL = aY
		aM = A
		goto az
	}
	aZ = aW
	goto aw
aA:
	A = aM
	goto aB
aC:
	aP = aO
	goto aD
aE:
	D = C
	goto aF
aG:
	aR = 8
	goto aH
aI:
	F = E
	goto aJ
aK:
	aS = 4
	goto aL
aM:
	H = G
	goto aN
aO:
	aT = 2
	goto aP
aQ:
	aU = I
	goto aR
aS:
	aV = aN
	goto aT
ax:
	a0 = aZ
	goto ay
F:
	S = 0
	goto g
G:
	a3 = a2
	goto H
I:
	L = K
	goto J
K:
	a4 = 8
	goto L
M:
	O = N
	goto N
O:
	a5 = 4
	goto P
Q:
	Q = P
	goto R
S:
	a6 = 2
	goto T
U:
	a7 = R
	goto V
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b9 | 128
	goto X
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < a8 {
		goto aU
	}
	bo = U
aV:
	if V != 0 {
		goto aW
	}
	bp = 0
aX:
	ap = bp
	goto h
aU:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	X = cb
	p = W
	a9 = U
	ba = a8
	bb = U
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto aZ
	}
	Y = -1
a0:
	bc = 0
	bd = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(bd) % 32))
	if aa != 0 {
		goto a1
	}
	be = bc
a2:
	bf = 0
	if aa != 0 {
		goto a3
	}
	ab = Z
a4:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto a5
	}
	bg = bf
a6:
	if ac != 0 {
		goto a7
	}
	ad = ab
a8:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto a9
	}
	bh = 0
ba:
	if ae != 0 {
		goto bb
	}
	af = ad
bc:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto bd
	}
	bi = 0
be:
	if ag != 0 {
		goto bf
	}
	bj = af
bg:
	if p != 0 {
		goto bh
	}
	bk = be | base.B2i32(Z != bf) | bg | bh | bi + base.B2i32(1 < uint32(bj))
bi:
	bl = (Y^-1)&32 + a9 + bk
	bm = 1
	bn = ba - bm
	if bn != 0 {
		X = X + 4
		p = p - bm
		a9 = bl
		ba = bn
		bb = Y
		goto aY
	}
	bo = bl
	goto aV
aZ:
	Y = bb
	goto a0
a1:
	be = bd
	goto a2
a3:
	ab = aa
	goto a4
a5:
	bg = 8
	goto a6
a7:
	ad = ac
	goto a8
a9:
	bh = 4
	goto ba
bb:
	af = ae
	goto bc
bd:
	bi = 2
	goto be
bf:
	bj = ag
	goto bg
bh:
	bk = bc
	goto bi
aW:
	bp = bo
	goto aX
Z:
	ap = 0
	goto h
aa:
	bs = br
	goto ab
ac:
	aj = ai
	goto ad
ae:
	bt = 8
	goto af
ag:
	al = ak
	goto ah
ai:
	bu = 4
	goto aj
ak:
	an = am
	goto al
am:
	bv = 2
	goto an
ao:
	bw = ao
	goto ap
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bx != 0 {
		goto bj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(cf+by<<2)))
	if uint32(aq) <= uint32(q) {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = aq - q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar - r
	as = 1
	bz = (ar - as) & 15
	if r&as == 0 {
		au = r
		av = bz
		goto k
	}
	at = 1
	bA = r - at
	if ar&15 != at {
		au = bA
		av = bz - at
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch
	au = bA
	av = 15
k:
	if aq == q+as {
		goto j
	}
	bB = au
	aw = av
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		goto bl
	}
	ax = aw - 1
bm:
	if ax != 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cl
	bC = 15
bo:
	bD = bB - 2
	if bD != 0 {
		bB = bD
		aw = bC
		goto bk
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	goto i
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bx - 1
	goto i
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cj
	ax = 15
	goto bm
bn:
	bC = ax - 1
	goto bo
}
func Fn7278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, t, b, u, v, d, w, g, x, k, y, l, h, z, n, A int32
	var o, i, p, B, C, q, D, r, e, s, j int32
	f = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = c - 1
	d = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d <= 0 {
		j = d
		goto a
	}
	if d != 1 {
		goto c
	}
	p = f
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	q = B & base.B2i32(C == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + D
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = d - r
	if e != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		j = e
		goto a
	}
	base.MemoryFill(m, l0+e, int32(0), s)
	j = e
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return j
b:
	m.StepsLeft = c
	return 0
c:
	g = f
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = l0 + g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 0
	h = x & base.B2i32(y == l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = h + z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	o = h & base.B2i32(A == l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + n
	i = g + 2
	if d&-2 != i {
		g = i
		goto h
	}
	if d&1 == 0 {
		goto e
	}
	p = i
	goto d
f:
	base.MemoryCopy(m, l0, l0+r, e)
	goto g
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, A, q, d, f, l, B, C, D, c, E, r, F, s, g, G int32
	var n, h, o, H, I, J, p, K, L, t, N, O, P, Q, R, S int32
	var T, U, e, V, u, v, w, k, i, x, W, y, z int32
	j = 0
	if l2 == j {
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	q = A
h:
	if 0 < q {
		goto i
	}
	z = j
j:
	m.StepsLeft = a
	return z
g:
	q = -1
	goto h
i:
	d = j
	f = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(f < l) != 0 {
		c = l
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	if B <= f {
		c = 0
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(b, uint32(C+f<<2)))
	c = D
e:
	if l1 == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+132)))
	if E&32 != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if g == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	n = G
o:
	if n <= 0 {
		goto a
	}
	h = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 0
	if base.B2i32(g == o)|base.B2i32(h < o) != 0 {
		p = o
		goto f
	}
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	if H <= h {
		p = 0
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+4))
	J = *(*int32)(unsafe.Add(b, uint32(I+h<<2)))
	p = J
f:
	m.StepsLeft = a - 1
	K = Fn8475(m, p, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		i = d
		goto c
	}
	t = h + 1
	if n != t {
		h = t
		goto p
	}
a:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		i = d
		goto c
	}
	m.StepsLeft = a - 1
	Q = Fn7672(m, l0, c, -1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto q
	}
	if d != 0 {
		goto r
	}
s:
	i = c
c:
	x = f + 1
	if l2 == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)))
	y = W
u:
	if x < y {
		d = i
		f = x
		goto k
	}
	z = i
	goto j
l:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if r == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(b, uint32(r)))
	s = F
w:
	if s == 1 {
		goto a
	}
	goto m
v:
	s = -1
	goto w
n:
	n = -1
	goto o
b:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a
	return c
r:
	S = *(*int32)(unsafe.Add(b, uint32(c)+36))
	T = *(*int32)(unsafe.Add(b, uint32(d)+36))
	U = m.G0
	e = U - 16
	m.G0 = e
	m.StepsLeft = a - 1
	V = Fn7105(m, e+12, e+8, T, S)
	b = m.M
	a = m.StepsLeft
	if V == 0 {
		goto x
	}
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 0 < v {
		k = u
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if 0 < w {
		k = u
		goto d
	}
	k = (v | w) >> 31
d:
	m.G0 = e + 16
	if k <= 0 {
		i = d
		goto c
	}
	goto s
x:
	k = -2
	goto d
t:
	y = -1
	goto u
}
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, c, e, J, K, y, f, k, L, N, O, d, g, l, z, n int32
	var o, p, h, A, q, r, P, Q, s, B, t, u, v, i, C, w int32
	var x, R, S, D, T, E, U, V, F, W, X, Y, Z, aa, ab, G int32
	var ac, H, ad, j int32
	I = m.G0
	c = I - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn6600(m, 45653824)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, G, 8831639)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, H, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = G
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(b, uint32(l2)))
	y = K
i:
	if y <= 0 {
		j = e
		goto b
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	if base.B2i32(l2 == k)|base.B2i32(f < k) != 0 {
		d = k
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	if L <= f {
		d = 0
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N+f<<2)))
	d = O
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(b, _consts[116])))
	if base.B2i32(l == 0)|base.B2i32(l != z) != 0 {
		q = l
		r = z
		goto e
	}
	n = g + 1
	o = 8392072
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if h == 0 {
		q = h
		r = p
		goto e
	}
	A = 1
	if h == p {
		n = n + A
		o = o + A
		goto k
	}
	q = h
	r = p
e:
	if q-r == 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[117])))
	if base.B2i32(s == 0)|base.B2i32(s != B) != 0 {
		w = s
		x = B
		goto f
	}
	t = g + 1
	u = 8600817
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if i == 0 {
		w = i
		x = v
		goto f
	}
	C = 1
	if i == v {
		t = t + C
		u = u + C
		goto m
	}
	w = i
	x = v
f:
	if w-x != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	R = Fn8501(m, d, e+4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
o:
	D = f + 1
	if l2 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	E = T
q:
	if D < E {
		f = D
		goto j
	}
	j = e
	goto b
h:
	y = -1
	goto i
c:
	m.StepsLeft = a - 1
	Fn6652(m, e, 45653824)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = 0
	goto b
n:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8831639)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 106, F, F)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Y
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8911766
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(b, uint32(c))) = 8911815
	m.StepsLeft = a - 1
	Fn11748(m, 4, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = a - 1
	P = Fn8500(m, d, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto o
	}
	goto c
p:
	E = -1
	goto q
}
func Fn7928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, d, j, t, u, c, v, w, x, k, y, l, z, n, o int32
	var g, A, B, C, D, p, E, q, h, F, G, H, i, I, r, J int32
	var K, e int32
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	m.StepsLeft = a - 1
	j = Fn7927(m, f, l0, l1, l2, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = u
	m.StepsLeft = a - 1
	c = Fn6673(m, 0, d+12, l2, 45636260)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = w
	if c == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	k = x
e:
	if k == 6 {
		goto f
	}
	if c == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	l = y
h:
	if l == 4 {
		goto i
	}
	if c == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	n = z
k:
	if n != 3 {
		goto l
	}
	o = 0
	m.StepsLeft = a - 1
	g = Fn7899(m, d+12, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, c, 3434)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	q = 0
	m.StepsLeft = a - 1
	h = Fn7919(m, g, q, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7901(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		e = o
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	if l0 != 0 {
		goto n
	}
o:
	e = h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6276(m, c, 3434)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	J = Fn7926(m, i, l0, l1, l2, r, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
	goto b
d:
	k = -1
	goto e
f:
	i = 116
	goto c
g:
	l = -1
	goto h
i:
	i = 408
	goto c
j:
	n = -1
	goto k
l:
	i = 6
	goto c
m:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8407449)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 167, p, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = o
	goto b
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	goto o
}
func Fn7985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, w, j, B, k, C, f, d, l, n, D, E, F, o, G int32
	var H, I, J, x, y, K, L, N, e, z, O, g, P, i, Q, R int32
	var S, T, U, V, W, p, q, A, r, s, X, Y, Z, t, aa, ab int32
	var ac, ad, u, v int32
	_ = ac
	h = 0
	c = l0 + 12
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	if w != 0 {
		k = w
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		k = j
		goto c
	}
	v = 0
d:
	m.StepsLeft = a
	return v
c:
	if k == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(b, uint32(k)))
	f = C
k:
	if 0 < f {
		goto l
	}
	y = h
m:
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	L = Fn6273(m, K, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		u = h
		goto e
	}
	e = y
n:
	m.StepsLeft = a - 1
	z = Fn6571(m, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6600(m, 45637336)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = z
	m.StepsLeft = a - 1
	i = Fn6600(m, 45636036)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	S = Fn6273(m, R, i)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6666(m, i, l2, l3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = g
o:
	if p == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = 0
	if base.B2i32(r == s)|base.B2i32(e < s) != 0 {
		t = s
		goto g
	}
	X = *(*int32)(unsafe.Add(b, uint32(r)))
	if X <= e {
		t = 0
		goto g
	}
	Y = *(*int32)(unsafe.Add(b, uint32(r)+4))
	Z = *(*int32)(unsafe.Add(b, uint32(Y+e<<2)))
	t = Z
g:
	m.StepsLeft = a - 1
	Fn6895(m, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	ac = Fn6279(m, ab, e, p)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 1
e:
	v = u
	goto d
a:
	m.StepsLeft = a
	return 0
j:
	f = -1
	goto k
l:
	d = h
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(d < n) != 0 {
		o = n
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	if D <= d {
		o = 0
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(l)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E+d<<2)))
	o = F
h:
	m.StepsLeft = a - 1
	G = Fn7485(m, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn6581(m, G)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == l1 {
		e = d
		goto n
	}
	x = d + 1
	if f != x {
		d = x
		goto q
	}
	y = f
	goto m
b:
	p = 0
	goto o
f:
	m.StepsLeft = a - 1
	Fn6652(m, g, 45637336)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6625(m, i)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
p:
	if f != e {
		u = h
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(q)))
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = A - 1
i:
	v = 0
	goto d
}
func Fn8101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, g, h, e, q, d, f, r, i, j, s, t, u, k, l int32
	var v, w, n, x int32
	var y, z, A, B, o, C, D int64
	p = m.G0
	b = p - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l3
	g = b + 32
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = 8713694
	h = b + 52
	if l4 != 0 {
		goto c
	}
	d = h
d:
	if l6 != 0 {
		goto e
	}
	i = d
f:
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = D
	m.StepsLeft = c - 1
	t = Fn7029(m, l0, l1, l2, b+32)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	l = base.B2i32(k < t)
	if l == k {
		goto g
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return l
c:
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8405940
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	d = b + 72
	goto d
e:
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8563669
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	i = d + 20
	goto f
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	Fn11750(m)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn11751(m, 9059171, 0, 8659562)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = c - 1
	Fn11752(m, 57, 164, n, n)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, j, k, C, D, E, g, l, n int32
	var o, p, e, h, F, G, H, I, J, K, q, f, L, N, O, P int32
	var Q, R, r, S, T, s, t, u, U, V, i, W, v, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	_ = Z
	m.StepsLeft = b - 1
	c = Fn7288(m, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn6673(m, 0, l1, l2, 45664216)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k|C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j|D == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7198(m, c+8, k, B, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	if c == g {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == l {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = g
	h = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	m.StepsLeft = b - 1
	G = Fn6528(m, n, F)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	m.StepsLeft = b - 1
	I = Fn6528(m, o, H)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	m.StepsLeft = b - 1
	K = Fn6528(m, p, J)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto c
	}
	f = h*28 + 45642720
e:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	O = Fn5190(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	m.StepsLeft = b - 1
	P = Fn6588(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Q + 1
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = R + 1
d:
	r = c + 8
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn7200(m, r, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = ak & -61441
		al = *(*int32)(unsafe.Add(a, uint32(c)+76))
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = al | 4096
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn7289(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn7289(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto j
l:
	f = e + 45642720
	goto e
q:
	f = 0
	goto e
c:
	q = e + 28
	if q != 392 {
		e = q
		h = h + 1
		goto k
	}
	goto q
m:
	m.StepsLeft = b - 1
	N = Fn5125(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 1 < u {
		goto r
	}
	if u != 1 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = V
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Z = Fn7206(m, r, X, Y, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	Fn6430(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn6511(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn11758(m, ah, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto p
r:
	i = -1
	goto f
s:
	i = 0
	goto f
}
func Fn8159(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, b, e, i, j, k, u, v, w, x, l, y, n, z, o int32
	var A, p, B, C, q, g, D, E, F, G, h, H, I, J, r, s int32
	var K, t int32
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	e = l0 + 8
	i = d + -20
	j = d + -16
	k = d + -12
	if i != 0 {
		goto c
	}
d:
	if j != 0 {
		goto e
	}
f:
	if k != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	l = d + -40
	if l != 0 {
		goto i
	}
j:
	n = d + -52
	if n != 0 {
		goto k
	}
l:
	o = d + -56
	if o != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == -1 {
		h = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = 0
	if base.B2i32(C == q)|base.B2i32(p <= q) != 0 {
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -48
	m.StepsLeft = c - 1
	g = Fn6265(m, 1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g == 0 {
		t = f
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	F = Fn6518(m, g, E)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		h = d + -32
		goto a
	}
	r = g
	s = 0
p:
	m.StepsLeft = c - 1
	Fn6511(m, r)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = s
o:
	m.G0 = b - -64
	m.StepsLeft = c
	return t
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	m.StepsLeft = c - 1
	H = Fn6595(m, d+-20, l1, 45664216)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = J
		s = H
		goto p
	}
b:
	m.StepsLeft = c
	return 0
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, f, k, l, n, c, o, p, q, r, s, e, d int32
	if l0 == 1 {
		goto f
	}
	switch l0 - 4 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
b:
	m.StepsLeft = b - 1
	f = Fn8170(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if f <= 0 {
		d = f
		goto a
	}
	if l0 != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l != 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(n-2) < 4294967293 {
		d = -2
		goto a
	}
d:
	m.StepsLeft = b - 1
	c = Fn8169(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c <= 0 {
		d = c
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto j
	default:
		d = c
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	m.StepsLeft = b
	return d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if h == -2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	goto b
m:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	goto b
c:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e
	d = e
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if s != 1 {
		d = c
		goto a
	}
	e = c
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r != 1 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = -2
	m.StepsLeft = b
	return c
j:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != 1 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(q) < 2 {
		d = c
		goto a
	}
	e = -1
	goto e
}
func Fn8247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, e, h, t, u, v, w, i, x, y, j, z, A, B, C int32
	var k, l, n, o, D, E, p, f, c, q, r, F, G, H, I, J int32
	var K, L, d int32
	g = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if l0 == g {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t != 0 {
		goto c
	}
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if u == 0 {
		d = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w == 1) == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y == 1) == 0 {
		d = 0
		goto a
	}
	if i != 0 {
		d = i
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	z = Fn8233(m, e+12, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		f = j
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C == 1) == 0 {
		f = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	o = k
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 1 {
		goto h
	}
	p = 0
i:
	f = p
d:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q - r
	if r < q {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn8238(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6289(m, 17, c, c+48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn11768(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn6276(m, J, 3454)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	d = f
	goto a
e:
	d = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	o = n
	goto g
h:
	p = o
	goto i
}
func Fn8331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, as, J, at, au, av, k, aw, K, L, ax, c, ay, N, O, az int32
	var aA, j, n, o, p, aB, P, aC, q, l, Q, R, S, r, T, U int32
	var s, t, V, W, u, v, X, w, x, Y, y, z, Z, aa, ab, ac int32
	var ad, ae, af, ag, aD, A, ah, ai, B, aj, C, D, ak, E, F, al int32
	var G, H, am, an, I, aE, aF, ao, ap, aG, g, d, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aq, aP, ar, e, f, h, aQ, aR, aS, aT, aU int32
	var aV, aW int64
	i = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	J = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if J != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	k = Fn6440(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if K == 0 {
		goto h
	}
	c = K
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	N = l0 + 8
	O = 0
	m.StepsLeft = b - 1
	az = Fn7276(m, ay, N, O, O)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = o - 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aB&4 != 0 {
		goto k
	}
	if o == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(aD+p<<2)))
	ah = 0
	ai = 16
	B = int32(uint32(A) >> (uint(ai) % 32))
	if B != 0 {
		goto m
	}
	aj = ah
n:
	if B != 0 {
		goto o
	}
	C = A
p:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto q
	}
	ak = 0
r:
	if D != 0 {
		goto s
	}
	E = C
t:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto u
	}
	al = 0
v:
	if F != 0 {
		goto w
	}
	G = E
x:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto y
	}
	am = 0
z:
	if H != 0 {
		goto A
	}
	an = G
B:
	I = p<<5 | base.B2i32(A != ah) | aj | ak | al | am + base.B2i32(1 < uint32(an))
d:
	m.StepsLeft = b - 1
	aE = Fn7268(m, k, N, I, 80, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ao == 0 {
		goto C
	}
	g = ao
D:
	m.StepsLeft = b - 1
	d = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		e = g
		f = c
		h = i
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI&-4 | (aJ&1 | 4) | 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aM = Fn6926(m, g, aK, d, aL, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aM == 0 {
		e = g
		f = c
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	aq = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aP + aq
	e = g
	f = c
	h = aq
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aQ != e {
		goto E
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aS != f {
		goto G
	}
f:
	m.StepsLeft = b - 1
	Fn6444(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
g:
	m.StepsLeft = b - 1
	at = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		m.StepsLeft = b
		return at
	}
a:
	m.StepsLeft = b
	return 0
c:
	ar = 0
	e = ar
	f = ar
	h = i
	goto b
h:
	m.StepsLeft = b - 1
	L = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	c = L
	goto i
j:
	e = 0
	f = c
	h = i
	goto b
e:
	e = 0
	f = c
	h = i
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < P {
		goto H
	}
	af = n
I:
	if o != 0 {
		goto J
	}
	ag = 0
K:
	I = ag
	goto d
H:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	q = aC
	l = p
	Q = n
	R = P
	S = n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto M
	}
	r = -1
N:
	T = 0
	U = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(U) % 32))
	if t != 0 {
		goto O
	}
	V = T
P:
	W = 0
	if t != 0 {
		goto Q
	}
	u = s
R:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto S
	}
	X = W
T:
	if v != 0 {
		goto U
	}
	w = u
V:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto W
	}
	Y = 0
X:
	if x != 0 {
		goto Y
	}
	y = w
Z:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto aa
	}
	Z = 0
ab:
	if z != 0 {
		goto ac
	}
	aa = y
ad:
	if l != 0 {
		goto ae
	}
	ab = V | base.B2i32(s != W) | X | Y | Z + base.B2i32(1 < uint32(aa))
af:
	ac = (r^-1)&32 + Q + ab
	ad = 1
	ae = R - ad
	if ae != 0 {
		q = q + 4
		l = l - ad
		Q = ac
		R = ae
		S = r
		goto L
	}
	af = ac
	goto I
M:
	r = S
	goto N
O:
	V = U
	goto P
Q:
	u = t
	goto R
S:
	X = 8
	goto T
U:
	w = v
	goto V
W:
	Y = 4
	goto X
Y:
	y = x
	goto Z
aa:
	Z = 2
	goto ab
ac:
	aa = z
	goto ad
ae:
	ab = T
	goto af
J:
	ag = af
	goto K
l:
	I = 0
	goto d
m:
	aj = ai
	goto n
o:
	C = B
	goto p
q:
	ak = 8
	goto r
s:
	E = D
	goto t
u:
	al = 4
	goto v
w:
	G = F
	goto x
y:
	am = 2
	goto z
A:
	an = H
	goto B
C:
	m.StepsLeft = b - 1
	ap = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ap == 0 {
		goto e
	}
	g = ap
	goto D
E:
	m.StepsLeft = b - 1
	Fn6511(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn6511(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8401(m *base.Module, l0 int32) int32 {
	return 114
}
func Fn8434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, c, r, s, t, i, u, v, w, x, y, z, j, A, B int32
	var C, D, E, d, f, k, l, F, n, h, G, H, I, J, o, K int32
	var e int32
	var p, L, N int64
	_, _ = w, B
	g = 0
	q = m.G0
	c = q - 160
	m.G0 = c
	base.MemoryFill(m, c+32, g, int32(80))
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8739636)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return e
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == 0 {
		goto f
	}
	d = c + 112
	f = c + 32
	k = 80
	l = 0
	if base.B2i32(f == l)|k == l {
		goto g
	}
	n = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8428640
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(h))) = p
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = G
	L = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = N
	m.StepsLeft = b - 1
	H = Fn8430(m, l0, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	o = Fn8035(m, J, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = 1
	goto b
c:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if r&49648 != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	w = Fn6322(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8801088)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6323(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn8435(m, l0, -1, 49648, 13, 0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
g:
	m.StepsLeft = b - 1
	F = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	n = F
	goto h
}
func Fn8444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, e, f, o, p, g, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, c, E, h, i, F, j, G int32
	_ = u
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k&1024 == 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto j
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if q == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r&2 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if y <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z&4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+44))
	m.StepsLeft = b - 1
	Fn11760(m, A, C, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	if l1 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h - i
	if i < h {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8595(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	m.StepsLeft = b - 1
	Fn6420(m, l0, 36)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8422(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p | 2
	goto e
	goto e
}
func Fn8513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, i, n, o, p, q, r, s, d, e, f, g, j, t, u int32
	var k, h, v, w, x, y, z int32
	_, _ = r, w
	l = m.G0
	c = l - 96
	m.G0 = c
	i = l1 - 4
	if i != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	m.StepsLeft = a - 1
	r = Fn6360(m, c+48, 40, 8787245, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	y = Fn6307(m, c+48)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = a
	return y
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	w = Fn6360(m, c+48, 40, 8896588, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	d = l0
	e = 8
	f = c + 48
	g = 40
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d+j))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = t | u<<8
	if uint32(j) < uint32(e) {
		goto g
	}
	k = 8814836
h:
	m.StepsLeft = a - 1
	h = Fn6360(m, f, g, k, c+32)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(e) < 2 {
		goto b
	}
	if 0 <= h {
		d = d + 2
		e = e - 1
		f = f + h
		g = g - h
		goto f
	}
	goto b
c:
	if i == 12 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
g:
	k = 8913138
	goto h
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, e, k, l, n, h, o, p, q, r, d, c, s, i, t int32
	var u, v, w, x, y, z, A, B, C, D, f int32
	g = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	m.StepsLeft = a - 1
	k = Fn11769(m, 46104336, 4006)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[121]))
	if n == 0 {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[122]))
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn6260(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
g:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11755(m, 24, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	i = Fn6307(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	if i == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn6273(m, d, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(e+12)))
	*(*int32)(unsafe.Add(b, _consts[122])) = w
	x = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a - 1
	Fn11762(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6261(m, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	o = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto g
e:
	m.StepsLeft = a - 1
	Fn6261(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = g
	goto b
d:
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11758(m, A, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
c:
	goto e
}
func Fn8740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, h, o, i, p, q, e, r, f, s, t, j, u, k int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, l, I, J int32
	var K, L, N, d int32
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(b, uint32(h)+92))
	if o&61440 != 4096 {
		e = 5
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	if i == 0 {
		e = -1
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn6662(m, i, 45674692, c+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	e = 16
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	f = Fn8724(m, r, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f <= 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	m.StepsLeft = a - 1
	A = Fn6571(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	E = Fn7902(m, l0, A, e, C, D, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8713859)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524301, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6430(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11760(m, L, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	d = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, j, 8713859)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524301, k, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6430(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = j
	goto b
f:
	d = 1
	goto b
}
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, e, a4, j, w, x, A, k, h, c, B, C, l, D, E, F int32
	var G, H, n, I, J, o, K, L, N, O, P, Q, R, S, f, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, a5, a6, am, p, an, ao, y, z, ap, q, i, d, aq, ar int32
	var r, as, at, au, av, aw, s, ax, ay, t, az, aA, aB, aC, aD, aE int32
	var aF, aG, g, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a7, a0, a8, u, a1, a2, v int32
	var a9, ba, bb, bc int64
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l7)))
	j = a4 & 7
	if l8 != 0 {
		if l2 == 0 {
			v = j
		} else {
			w = l0
			x = l1
			A = l2
			k = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if k == 0 {
					a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = a9
					h = 8
					c = e + h
					B = *(*int32)(unsafe.Add(a, uint32(c)))
					C = *(*int32)(unsafe.Add(a, uint32(c)+4))
					l = 4
					D = 252645135
					E = (B ^ int32(uint32(C)>>(uint(l)%32))) & D
					F = E<<(uint(l)%32) ^ C
					G = 65535
					H = B ^ E
					n = 16
					I = F&G ^ int32(uint32(H)>>(uint(n)%32))
					J = I ^ F
					o = 2
					K = I<<(uint(n)%32) ^ H
					L = 858993459
					N = (int32(uint32(J)>>(uint(o)%32)) ^ K) & L
					O = N ^ K
					P = N<<(uint(o)%32) ^ J
					Q = 16711935
					R = (int32(uint32(O)>>(uint(h)%32)) ^ P) & Q
					S = R ^ P
					f = 1
					T = R<<(uint(h)%32) ^ O
					U = 1431655765
					V = (int32(uint32(S)>>(uint(f)%32)) ^ T) & U
					*(*int32)(unsafe.Add(a, uint32(c))) = V ^ T
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = V<<(uint(f)%32) ^ S
					m.StepsLeft = b - 1
					Fn9289(m, c, l3, f)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9289(m, c, l4, 0)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9289(m, c, l5, f)
					a = m.M
					b = m.StepsLeft
					W = *(*int32)(unsafe.Add(a, uint32(c)))
					X = *(*int32)(unsafe.Add(a, uint32(c)+4))
					Y = (W ^ int32(uint32(X)>>(uint(f)%32))) & U
					Z = Y ^ W
					aa = Y<<(uint(f)%32) ^ X
					ab = (int32(uint32(Z)>>(uint(h)%32)) ^ aa) & Q
					ac = ab ^ aa
					ad = ab<<(uint(h)%32) ^ Z
					ae = (int32(uint32(ac)>>(uint(o)%32)) ^ ad) & L
					af = ae<<(uint(o)%32) ^ ac
					ag = ad ^ ae
					ah = af&G ^ int32(uint32(ag)>>(uint(n)%32))
					ai = ah ^ af
					aj = ah<<(uint(n)%32) ^ ag
					ak = (int32(uint32(ai)>>(uint(l)%32)) ^ aj) & D
					*(*int32)(unsafe.Add(a, uint32(c))) = ak ^ aj
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak<<(uint(l)%32) ^ ai
					ba = *(*int64)(unsafe.Add(a, uint32(e)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = ba
				} else {
				}
				al = l6 + k
				a5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				am = a5 ^ a6
				*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(am)
				*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
				p = 1
				an = (k + p) & 7
				ao = A - p
				if ao != 0 {
					w = w + p
					x = x + p
					A = ao
					k = an
					continue
				}
				break
				break
			}
			v = an
		}
	} else {
		if l2 == 0 {
			v = j
		} else {
			y = l0
			z = l1
			ap = l2
			q = j
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if q == 0 {
					bb = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
					i = 8
					d = e + i
					aq = *(*int32)(unsafe.Add(a, uint32(d)))
					ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
					r = 4
					as = 252645135
					at = (aq ^ int32(uint32(ar)>>(uint(r)%32))) & as
					au = at<<(uint(r)%32) ^ ar
					av = 65535
					aw = aq ^ at
					s = 16
					ax = au&av ^ int32(uint32(aw)>>(uint(s)%32))
					ay = ax ^ au
					t = 2
					az = ax<<(uint(s)%32) ^ aw
					aA = 858993459
					aB = (int32(uint32(ay)>>(uint(t)%32)) ^ az) & aA
					aC = aB ^ az
					aD = aB<<(uint(t)%32) ^ ay
					aE = 16711935
					aF = (int32(uint32(aC)>>(uint(i)%32)) ^ aD) & aE
					aG = aF ^ aD
					g = 1
					aH = aF<<(uint(i)%32) ^ aC
					aI = 1431655765
					aJ = (int32(uint32(aG)>>(uint(g)%32)) ^ aH) & aI
					*(*int32)(unsafe.Add(a, uint32(d))) = aJ ^ aH
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ<<(uint(g)%32) ^ aG
					m.StepsLeft = b - 1
					Fn9289(m, d, l3, g)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9289(m, d, l4, 0)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn9289(m, d, l5, g)
					a = m.M
					b = m.StepsLeft
					aK = *(*int32)(unsafe.Add(a, uint32(d)))
					aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
					aM = (aK ^ int32(uint32(aL)>>(uint(g)%32))) & aI
					aN = aM ^ aK
					aO = aM<<(uint(g)%32) ^ aL
					aP = (int32(uint32(aN)>>(uint(i)%32)) ^ aO) & aE
					aQ = aP ^ aO
					aR = aP<<(uint(i)%32) ^ aN
					aS = (int32(uint32(aQ)>>(uint(t)%32)) ^ aR) & aA
					aT = aS<<(uint(t)%32) ^ aQ
					aU = aR ^ aS
					aV = aT&av ^ int32(uint32(aU)>>(uint(s)%32))
					aW = aV ^ aT
					aX = aV<<(uint(s)%32) ^ aU
					aY = (int32(uint32(aW)>>(uint(r)%32)) ^ aX) & as
					*(*int32)(unsafe.Add(a, uint32(d))) = aY ^ aX
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY<<(uint(r)%32) ^ aW
					bc = *(*int64)(unsafe.Add(a, uint32(e)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = bc
				} else {
				}
				aZ = l6 + q
				a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
				a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a0)
				a8 = a0 ^ a7
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(a8)
				u = 1
				a1 = (q + u) & 7
				a2 = ap - u
				if a2 != 0 {
					y = y + u
					z = z + u
					ap = a2
					q = a1
					continue
				}
				break
				break
			}
			v = a1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = v
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn9581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, c, z, d, A, e, B, n, k, o, C, f, D, E, F int32
	var G, p, h, q, r, s, t, H, i, u, l, j, v, I, J, w int32
	var K, L, x, N, O, P, Q int32
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11755(m, 20, 9059171, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn9577(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if B == -1 {
		i = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 0
	if n == k {
		f = k
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		f = k
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = C
d:
	if f == 0 {
		i = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	F = Fn8570(m, D, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = g
		goto c
	}
	p = 0
	h = base.B2i32(f == p)
	if h == p {
		goto f
	}
g:
	if h == 0 {
		goto h
	}
i:
	if h == 0 {
		goto j
	}
k:
	if h == 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = H
	i = 1
c:
	if i == 0 {
		goto e
	}
	u = 8
	l = c + u
	j = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v != 0 {
		goto n
	}
	w = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	x = 1
p:
	if x == 0 {
		goto e
	}
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	q = 4
	base.MemoryCopy(m, d+q, e+q, f)
	goto g
h:
	r = 36
	base.MemoryCopy(m, d+r, e+r, f)
	goto i
j:
	s = 68
	base.MemoryCopy(m, d+s, e+s, f)
	goto k
l:
	t = 100
	base.MemoryCopy(m, d+t, e+t, f)
	goto m
e:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn9578(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8891(m, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	I = Fn8551(m, v)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		J = *(*int32)(unsafe.Add(a, uint32(j)+4))
		w = J
		goto o
	}
	x = 0
	goto p
}
func Fn9661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, E, F, G, H, I, J, k, K, l, d, n, L, o, p, e int32
	var q, N, O, r, P, Q, s, f, t, R, u, v, g, w, S, T int32
	var x, U, V, y, W, X, Y, z, A, h, B, Z, C, D, i, aa int32
	var ab, c int32
	j = 1
	if l1 == 0 {
		c = j
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		c = j
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn9653(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if H == 0 {
		goto h
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	d = l1
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn23706(m, 8410560, n)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto j
	}
	o = d + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		d = o
		n = p
		goto i
	}
c:
	e = 0
k:
	if e != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	f = l1
	t = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn23706(m, 8618517, t)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto o
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		f = u
		t = v
		goto n
	}
d:
	g = 0
p:
	if g != 0 {
		goto q
	}
r:
	y = 0
	W = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11760(m, W, X, 9059171, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = z
	if base.B2i32(l1 == z)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	h = l1
	B = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn23706(m, 8802967, B)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto t
	}
	C = h + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		h = C
		B = D
		goto s
	}
e:
	i = 0
u:
	if i != 0 {
		goto v
	}
f:
	c = 1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8490883)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 125, k, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	e = d
	goto k
l:
	q = 0
	N = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11758(m, N, 9059171, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = r
	m.StepsLeft = a - 1
	P = Fn6737(m, e, l0+36, r, l0+40)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = q
		goto b
	}
	goto m
o:
	g = f
	goto p
q:
	w = 0
	S = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn11758(m, S, 9059171, w)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = x
	m.StepsLeft = a - 1
	U = Fn6737(m, g, l0+44, x, l0+48)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = w
		goto b
	}
	goto r
t:
	i = h
	goto u
v:
	m.StepsLeft = a - 1
	aa = Fn6737(m, i, l0+52, 0, l0+56)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = y
		goto b
	}
	goto f
	goto f
}
func Fn9700(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x, y, g int32
	var f, e, h, z, A, i, B, C, j, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q int32
	var d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn11755(m, 44, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	p = Fn8901(m, n, o, b+16, b+20)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	t = Fn8901(m, r, s, b+24, b+28)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	x = Fn8901(m, v, w, b+36, b+40)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	g = 4
	f = b + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	j = 1
g:
	if j != 0 {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
		*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(D)
		m.StepsLeft = c
		return b
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn8894(m, b+4)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn11760(m, G, H, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn11760(m, J, K, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn11760(m, N, O, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	m.StepsLeft = c - 1
	Fn11758(m, b, 9059171, 0)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = c - 1
	z = Fn8451(m, h)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = A
		goto f
	}
	j = 0
	goto g
}
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, h, A int32
	var B, C, D, E, F, G, H, c, i, j, k, d, I, J, K, L int32
	var e, f, N, O, P, Q, R, S, T, U, g int32
	if l1 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	o = Fn6708(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	q = Fn9729(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	if l13 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn9725(m, l0, 3, l13, l14)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	goto b
h:
	m.StepsLeft = a - 1
	l = Fn6706(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l11 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	u = Fn9725(m, l0, 2, l11, l12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
i:
	if l15 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn9726(m, l0, 2, l15)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
j:
	if l9 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	y = Fn9725(m, l0, 1, l9, l10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
k:
	if l7 != 0 {
		goto l
	}
m:
	if l5 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	C = Fn9724(m, l0, -1, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = a
	return g
l:
	h = 0
	m.StepsLeft = a - 1
	A = Fn9725(m, l0, h, l7, l8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		g = h
		goto c
	}
	goto m
f:
	m.StepsLeft = a - 1
	E = Fn9729(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn9726(m, l0, -1, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if l16 == 0 {
		goto n
	}
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == c {
		goto o
	}
	d = i
p:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if I&1 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = d + L
g:
	f = e
r:
	*(*int32)(unsafe.Add(b, uint32(l16))) = f
	if f == 0 {
		goto b
	}
n:
	m.StepsLeft = a - 1
	N = Fn9724(m, l0, -1, l3, l4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn9730(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	R = Fn9730(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn6709(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = base.B2i32(T != 0)
	goto c
o:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		e = c
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if k == 0 {
		e = c
		goto g
	}
	d = k
	goto p
q:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = d + J - K
	goto r
}
func Fn9779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, u, v, j, w, x, r, y, z, A, l, h, n, e int32
	var o, s, p, B, C, D, E, F, G, q, H, I, J, K, i, L int32
	var N, t, k, O, P, d int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if base.B2i32(l3 == c)|base.B2i32(l4 == c) == c {
		goto d
	}
e:
	r = l0 + 20
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	z = Fn8668(m, f, r, y, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	l = l0 + 84
	n = l1
	o = l2
	p = l
	h = n
	e = o
	s = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	C = Fn8669(m, f, s, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(E) < uint32(e) {
		goto g
	}
	m.StepsLeft = a - 1
	J = Fn8670(m, f, l, 0, 64)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = c
		goto b
	}
	if e != 0 {
		goto h
	}
i:
	i = 0
	m.StepsLeft = a - 1
	L = Fn9778(m, l0, i, l3, l4, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	t = 1
	if l4 == 0 {
		d = t
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	O = Fn9778(m, l0, 1, l3, l4, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = t
		goto b
	}
c:
	d = 0
b:
	m.StepsLeft = a
	return d
d:
	g = 0
	m.StepsLeft = a - 1
	u = Fn9778(m, l0, g, l3, l4, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	w = Fn9778(m, l0, 1, l3, l4, j, j, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = c
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	F = Fn8670(m, f, h, 0, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	H = Fn8668(m, f, r, q, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		n = q + h
		o = e - q
		p = h
		h = n
		e = o
		s = p
		goto f
	}
	d = c
	goto b
h:
	base.MemoryCopy(m, h, l, e)
	goto i
}
func Fn10191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, b, j, n, v, w, o, p, q, e, r, s, x, h, y int32
	var z, A, f, g, i, B, t, C, D, E, k, F int32
	var d, G, H int64
	l = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if n == l4 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = l7
	p = (1 - n) * l6
	q = j
	e = w
	r = l3 + 20
d:
	s = 0
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	h = Fn8420(m, l0, x, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		k = s
		goto b
	}
	m.StepsLeft = c - 1
	z = Fn6908(m, h)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		k = s
		goto b
	}
	f = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l5 + p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	D = Fn6909(m, h, r, 5, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = base.B2i32(0 < D)
b:
	m.StepsLeft = c - 1
	Fn8422(m, h)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = b + 96
	m.StepsLeft = c
	return k
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = l6
	p = l4 * l7
	q = v
	e = l
	r = l3 + 16
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	g = b + 12
	i = 0
	if base.B2i32(e == i)|i == i {
		goto g
	}
	t = i
h:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8555779
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = H
	goto f
g:
	m.StepsLeft = c - 1
	B = Fn23713(m, e)
	a = m.M
	c = m.StepsLeft
	t = B
	goto h
}
func Fn10305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, e, k, l, s, t, u, v, n, o, w, x, y int32
	var p, z, d, A, B, q, C, j, D, E, F, r int32
	var f int64
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G0
	c = i + -64
	m.G0 = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if h == g {
		d = g
		goto b
	}
	e = i + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8656227
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if l != 0 {
		goto e
	}
	n = k
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if o == 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	w = m.T0[o].(func(*base.Module, int32) int32)(m, i+-48)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto g
	}
	p = 0
h:
	d = p
b:
	m.G0 = c - -64
	if l1 != 0 {
		goto i
	}
	r = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	m.StepsLeft = b
	return 1
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = z
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	t = m.T0[l].(func(*base.Module, int32, int32) int32)(m, s, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	p = y
	goto h
c:
	m.StepsLeft = b
	return 0
i:
	if d == -1 {
		goto l
	}
	if uint32(d) <= uint32(l3) {
		j = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659562)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 106, q, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	E = Fn7029(m, D, l1, j, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		goto c
	}
	r = j
	goto j
l:
	j = l3
	goto d
}
func Fn10307(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, e, n, o, p, c, q, g, r, s, t, u, h, v int32
	var w, x, y, z, A, B, f, i, C, D int32
	var E, j int64
	m.StepsLeft = b - 1
	d = Fn11755(m, 12, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn11754(m, 8, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	g = base.I32_wrap_i64(j)
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	h = m.T0[u].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h != 0 {
		f = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6769(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	if f != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C + 1
	m.StepsLeft = b
	return d
}
func Fn10336(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, e, f, r, g, d, s, t, u, h, i, j, v, k, l int32
	var w, n, x, o, y, z, A, B, C, D, E, F, G, H, I, J int32
	var p int64
	m.StepsLeft = b - 1
	c = Fn6310(m, l0, 352)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if d != 0 {
		goto g
	}
	h = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if i != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if n == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	m.StepsLeft = b - 1
	o = Fn6310(m, n, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = o
	if o != 0 {
		m.StepsLeft = b
		return c
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.StepsLeft = b - 1
	Fn8447(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn8442(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn11758(m, D, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11758(m, F, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7316(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = r
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	h = u
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = t + 1
	goto o
i:
	m.StepsLeft = b - 1
	j = Fn8460(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = j
	if j == 0 {
		goto b
	}
	goto j
k:
	m.StepsLeft = b - 1
	l = Fn6307(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return c
}
func Fn10410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, f, g, i, t, j, d, u, v, w, k, e, x, y, z int32
	var l, A, h, B, C, D, E, n, o, F, p, G, q, H, I int32
	var r int64
	m.StepsLeft = b - 1
	c = Fn11755(m, 168, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, c, l0, int32(164))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	j = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto g
	}
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if p == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	q = Fn6310(m, p, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = q
	if q != 0 {
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn10409(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = i + 1
	if base.B2i32(0 < i) == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		goto p
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = w
	goto h
p:
	v = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = v + 1
	goto q
i:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if x == 0 {
		goto r
	}
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = z
	goto j
r:
	y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = y + 1
	goto s
k:
	m.StepsLeft = b - 1
	h = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	D = Fn8461(m, h, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	o = Fn6307(m, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return c
}
func Fn10595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, A, c, B, o, h, p, C, q, r, f, i, D, E, F, G int32
	var H, I, J, K, s, j, t, L, u, v, k, N, O, P, Q, w int32
	var l, x, R, y, z, n, g, S, T, U, V, W, X, Y, d int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto a
	}
	if l1 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	h = l1
	p = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn23706(m, 8743171, p)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto h
	}
	q = h + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		h = q
		p = r
		goto g
	}
d:
	f = 0
i:
	if f != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	j = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn23706(m, 8655655, t)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto m
	}
	u = j + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		j = u
		t = v
		goto l
	}
e:
	k = 0
n:
	if k != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto f
	}
	l = l1
	x = w
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn23706(m, 8428640, x)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto r
	}
	y = l + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		l = y
		x = z
		goto q
	}
f:
	n = 0
s:
	if n == 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	m.StepsLeft = a - 1
	S = Fn6735(m, n, c+8, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = g
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	V = Fn10599(m, l0, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11758(m, X, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if V == 0 {
		d = g
		goto a
	}
c:
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
h:
	f = h
	goto i
j:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if D&1 == i {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if E != 0 {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn11758(m, H, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = J
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = K
	goto k
t:
	m.StepsLeft = a - 1
	F = Fn6737(m, f, c+12, 0, c+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		d = e
		goto a
	}
	goto u
b:
	m.StepsLeft = a
	return 0
m:
	k = j
	goto n
o:
	m.StepsLeft = a - 1
	N = Fn6722(m, k, c+12)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if P != Q {
		d = 0
		goto a
	}
	goto p
v:
	d = 0
	goto a
r:
	n = l
	goto s
}
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, c, z int32
	var A, g, B, f, C, D, E, h, F, d, G, H, e, I, i, J int32
	var K, j, L int32
	_, _, _ = n, r, v
	if l0 == -1 {
		goto e
	}
	m.StepsLeft = a - 1
	n = Fn6322(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8028(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn6323(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn7084(m, l0, l4, l6)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	f = Fn10814(m, c, 45659464, l2, l3, l5, l6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	d = Fn11755(m, 8, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	e = d
c:
	if e != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn8040(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
k:
	m.StepsLeft = a
	return i
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8411763)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 35, 786690, j, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn7089(m, l1, l4, -1, l6)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	r = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn7089(m, l1, l4, l0, l6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8411763)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 35, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8412709)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 35, 103, h, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	goto c
i:
	m.StepsLeft = a - 1
	Fn6430(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	goto c
j:
	i = e
	goto k
}
func Fn11120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, o, b, g, p, h, q, r, e, d, s, k, t, u, f, v int32
	var l, w, x, y, z, A, i int32
	var B, C, D, E, F, G, n, H, I int64
	j = 0
	o = m.G0
	b = o - 144
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn7031(m, l5, 8871105, l6)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		i = j
		goto b
	}
	m.StepsLeft = c - 1
	h = Fn7027(m, g)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6769(m, g)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		i = j
		goto b
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8448072
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8476924
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	k = 8951619
	m.StepsLeft = c - 1
	t = Fn23713(m, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8428640
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	f = 0
	if base.B2i32(l6 == f)|f == f {
		goto c
	}
	l = f
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505588
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	m.StepsLeft = c - 1
	y = Fn7029(m, h, l0, 20, e)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn7028(m, h)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = y
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	v = Fn23713(m, l6)
	a = m.M
	c = m.StepsLeft
	l = v
	goto d
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, s, i, k, t, f, u, l, n, v, g, o, w, x, j int32
	var p, q, h, y, r, z, A, B, C, D, E, F, c, G int32
	var H, I, J, K, L, N int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = m.G0
	f = t - 16
	m.G0 = f
	if k == d {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = u
d:
	n = i - 1454
	if uint32(n) <= 2 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		c = d
		goto a
	}
	o = i - 1454
	if 2 < uint32(o) {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l1 != w+22 {
		c = d
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[125])))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	p = 8
	J = *(*int64)(unsafe.Add(a, uint32(e+p)))
	K = *(*int64)(unsafe.Add(a, uint32(j+p)))
	q = 14
	L = *(*int64)(unsafe.Add(a, uint32(e+q)))
	N = *(*int64)(unsafe.Add(a, uint32(j+q)))
	if H^I|(J^K)|(L^N) != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn10114(m, l, l2+4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	r = 22
	m.StepsLeft = b - 1
	z = Fn10120(m, e+r, l1-r, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8811541)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn11752(m, 57, 141, 8863314, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10115(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = d
a:
	m.G0 = f + 16
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
c:
	l = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[124])))
	g = v
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	c = h
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + l1
	goto i
}
func Fn11232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, s, i, k, t, f, u, l, n, v, g, o, w, x, j int32
	var p, q, h, y, r, z, A, B, C, D, E, F, c, G int32
	var H, I, J, K, L, N int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = m.G0
	f = t - 16
	m.G0 = f
	if k == d {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = u
d:
	n = i - 1457
	if uint32(n) <= 2 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		c = d
		goto a
	}
	o = i - 1457
	if 2 < uint32(o) {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if l1 != w+22 {
		c = d
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[127])))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	p = 8
	J = *(*int64)(unsafe.Add(a, uint32(e+p)))
	K = *(*int64)(unsafe.Add(a, uint32(j+p)))
	q = 14
	L = *(*int64)(unsafe.Add(a, uint32(e+q)))
	N = *(*int64)(unsafe.Add(a, uint32(j+q)))
	if H^I|(J^K)|(L^N) != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn10055(m, l, l2+4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	r = 22
	m.StepsLeft = b - 1
	z = Fn10032(m, h, e+r, l1-r)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8811564)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	m.StepsLeft = b - 1
	Fn11752(m, 57, 141, 8863314, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10057(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = d
a:
	m.G0 = f + 16
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
c:
	l = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[126])))
	g = v
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	c = h
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + l1
	goto i
}
func Fn11447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, d, j, k, o, e, p, A, B, q, f, r, s, l int32
	var n, t, g, u, C, v, D, h, w, x, i int32
	var E, F, G, H int64
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = z & 7
	if l6 != 0 {
		if l2 == 0 {
			i = d
		} else {
			j = l0
			k = l1
			o = l2
			e = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if e == 0 {
					E = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
					m.StepsLeft = b - 1
					Fn9288(m, c+8, l3, 1)
					a = m.M
					b = m.StepsLeft
					F = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = F
				} else {
				}
				p = l4 + e
				A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				q = A ^ B
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(q)
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
				f = 1
				r = (e + f) & 7
				s = o - f
				if s != 0 {
					j = j + f
					k = k + f
					o = s
					e = r
					continue
				}
				break
				break
			}
			i = r
		}
	} else {
		if l2 == 0 {
			i = d
		} else {
			l = l0
			n = l1
			t = l2
			g = d
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 0 {
					G = *(*int64)(unsafe.Add(a, uint32(l4)))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
					m.StepsLeft = b - 1
					Fn9288(m, c+8, l3, 1)
					a = m.M
					b = m.StepsLeft
					H = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(l4))) = H
				} else {
				}
				u = l4 + g
				C = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
				D = v ^ C
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(D)
				h = 1
				w = (g + h) & 7
				x = t - h
				if x != 0 {
					l = l + h
					n = n + h
					t = x
					g = w
					continue
				}
				break
				break
			}
			i = w
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn11648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aK, b6, k, b7, b8, aL, b9, d, aM, w, aN, z, aO, A, ca int32
	var B, cb, aP, cc, cd, aQ, ce, cf, aR, cg, ch, R, S, T, aS, U int32
	var V, aT, aU, ci, cj, aV, W, aW, aX, aY, ck, cl, aZ, cm, X, a0 int32
	var i, C, D, E, a1, Y, a2, Z, a3, aa, ab, ac, a4, l, cn, x int32
	var ad, co, cp, a5, cq, cr, ae, cs, a6, ct, a7, a8, a9, F, ba, bb int32
	var bc, bd, G, q, be, bf, bg, bh, af, n, cu, ag, cv, cw, cx, cy int32
	var ah, ai, aj, ak, cz, bi, bj, bk, H, bl, bm, bn, bo, I, r, bp int32
	var bq, br, bs, al, f, cA, am, cB, cC, cD, cE, an, ao, ap, s, cF int32
	var cG, aq, cH, cI, cJ, bt, cK, bu, cL, bv, bw, cM, bx, h, e, by int32
	var bz, j, J, K, L, bA, ar, bB, as, bC, at, au, av, bD, o, cN int32
	var y, aw, cO, cP, bE, cQ, cR, ax, cS, bF, cT, bG, bH, bI, N, bJ int32
	var bK, bL, bM, O, t, bN, bO, bP, bQ, ay, p, cU, az, cV, cW, cX int32
	var cY, aA, aB, aC, aD, cZ, bR, bS, bT, P, bU, bV, bW, bX, Q, u int32
	var bY, bZ, b0, b1, aE, g, c0, aF, c1, c2, c3, c4, aG, aH, aI, v int32
	var c5, c6, aJ, c7, c8, c9, b2, da, b3, db, b4, b5 int32
	var dc, dd int64
	_ = cM
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		goto d
	}
	if l1 != 0 {
		goto k
	}
l:
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = c + 248
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
d:
	m.StepsLeft = b
	return 1
k:
	m.StepsLeft = b - 1
	aK = Fn8588(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	k = base.I32_div_s(aK, int32(2))
	if aK <= 0 {
		goto m
	}
	d = k << 3
	if l3 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	cM = Fn8940(m, l1, d, c)
	a = m.M
	b = m.StepsLeft
	bx = 4199
o:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = bx
	h = l1 + k
	e = c + 248
	by = 0
	if base.B2i32(h == by)|base.B2i32(e == by) != 0 {
		goto b
	}
	if base.B2i32(d == 128)|base.B2i32(d == 256)|base.B2i32(d == 192) == 0 {
		goto e
	}
	if d == 128 {
		goto p
	}
	if d == 192 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 14
f:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 16711935
	J = 8
	K = 24
	L = base.I32_rotr(bz&j, J) | base.I32_rotr(bz, K)&j
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = base.I32_rotr(bA&j, J) | base.I32_rotr(bA, K)&j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = base.I32_rotr(bB&j, J) | base.I32_rotr(bB, K)&j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = base.I32_rotr(bC&j, J) | base.I32_rotr(bC, K)&j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	if d == 128 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = 16711935
	bJ = 8
	bK = 24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_rotr(bI&N, bJ) | base.I32_rotr(bI, bK)&N
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = base.I32_rotr(bL&N, bJ) | base.I32_rotr(bL, bK)&N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bM
	if d == 192 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	P = 16711935
	bU = 8
	bV = 24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = base.I32_rotr(bT&P, bU) | base.I32_rotr(bT, bV)&P
	bW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bX = base.I32_rotr(bW&P, bU) | base.I32_rotr(bW, bV)&P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX
	if d != 256 {
		goto b
	}
	Q = -192
	u = bX
	bY = ar
	bZ = as
	b0 = L
	b1 = at
	aE = 10892320
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = Q + e
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 1020
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>22)&aF)+uint32(_consts[128]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>14)&aF)+uint32(_consts[129]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>6)&aF)+uint32(_consts[130]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(u&255<<2)+uint32(_consts[131]))))
	aG = c0 ^ (c1 ^ (c2<<24 ^ b0 ^ c3<<16 ^ c4<<8))
	*(*int32)(unsafe.Add(a, uint32(g+224))) = aG
	aH = bY ^ aG
	*(*int32)(unsafe.Add(a, uint32(g+228))) = aH
	aI = aH ^ bZ
	*(*int32)(unsafe.Add(a, uint32(g+232))) = aI
	v = aI ^ b1
	*(*int32)(unsafe.Add(a, uint32(g+236))) = v
	if Q == 0 {
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v&255<<2)+uint32(_consts[128]))))
	c6 = *(*int32)(unsafe.Add(a, uint32(g+208)))
	aJ = 1020
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>22)&aJ)+uint32(_consts[129]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>14)&aJ)+uint32(_consts[130]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>6)&aJ)+uint32(_consts[131]))))
	b2 = c5 ^ (c6 ^ c7<<24 ^ c8<<16 ^ c9<<8)
	*(*int32)(unsafe.Add(a, uint32(g+240))) = b2
	da = *(*int32)(unsafe.Add(a, uint32(g+212)))
	b3 = da ^ b2
	*(*int32)(unsafe.Add(a, uint32(g+244))) = b3
	db = *(*int32)(unsafe.Add(a, uint32(g+216)))
	b4 = db ^ b3
	*(*int32)(unsafe.Add(a, uint32(g+248))) = b4
	b5 = u ^ b4
	*(*int32)(unsafe.Add(a, uint32(g+252))) = b5
	Q = Q + 32
	u = b5
	bY = aH
	bZ = aI
	b0 = aG
	b1 = v
	aE = aE + 4
	goto t
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8402627)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 130, aL, aL)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	aM = l1 + k
	w = 0
	if k == w {
		goto u
	}
	aN = k & 3
	if 4 <= uint32(k) {
		goto v
	}
	T = w
	aS = w
w:
	U = l1 + T
	V = aM + T
	aT = aS
	aU = aN
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aV = ci ^ cj | aT
	W = 1
	aW = aU - W
	if aW != 0 {
		U = U + W
		V = V + W
		aT = aV
		aU = aW
		goto x
	}
	aX = aV
y:
	aY = aX & 255
z:
	if aY == 0 {
		goto A
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = X
	if base.B2i32(l1 == X)|base.B2i32(c == X) != 0 {
		goto c
	}
	if base.B2i32(d == 128)|base.B2i32(d == 256)|base.B2i32(d == 192) == 0 {
		goto g
	}
	if d == 128 {
		goto B
	}
	if d == 192 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 16711935
	C = 8
	D = 24
	E = base.I32_rotr(a0&i, C) | base.I32_rotr(a0, D)&i
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = base.I32_rotr(a1&i, C) | base.I32_rotr(a1, D)&i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = base.I32_rotr(a2&i, C) | base.I32_rotr(a2, D)&i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = base.I32_rotr(a3&i, C) | base.I32_rotr(a3, D)&i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if d == 128 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = 16711935
	ba = 8
	bb = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(a9&F, ba) | base.I32_rotr(a9, bb)&F
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = base.I32_rotr(bc&F, ba) | base.I32_rotr(bc, bb)&F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	if d == 192 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = 16711935
	bl = 8
	bm = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(bk&H, bl) | base.I32_rotr(bk, bm)&H
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bo = base.I32_rotr(bn&H, bl) | base.I32_rotr(bn, bm)&H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bo
	if d != 256 {
		goto c
	}
	I = -192
	r = bo
	bp = Y
	bq = Z
	br = E
	bs = aa
	al = 10892320
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = I + c
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1020
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>22)&am)+uint32(_consts[128]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>14)&am)+uint32(_consts[129]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&am)+uint32(_consts[130]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(r&255<<2)+uint32(_consts[131]))))
	an = cA ^ (cB ^ (cC<<24 ^ br ^ cD<<16 ^ cE<<8))
	*(*int32)(unsafe.Add(a, uint32(f+224))) = an
	ao = bp ^ an
	*(*int32)(unsafe.Add(a, uint32(f+228))) = ao
	ap = ao ^ bq
	*(*int32)(unsafe.Add(a, uint32(f+232))) = ap
	s = ap ^ bs
	*(*int32)(unsafe.Add(a, uint32(f+236))) = s
	if I == 0 {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(s&255<<2)+uint32(_consts[128]))))
	cG = *(*int32)(unsafe.Add(a, uint32(f+208)))
	aq = 1020
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>22)&aq)+uint32(_consts[129]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>14)&aq)+uint32(_consts[130]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&aq)+uint32(_consts[131]))))
	bt = cF ^ (cG ^ cH<<24 ^ cI<<16 ^ cJ<<8)
	*(*int32)(unsafe.Add(a, uint32(f+240))) = bt
	cK = *(*int32)(unsafe.Add(a, uint32(f+212)))
	bu = cK ^ bt
	*(*int32)(unsafe.Add(a, uint32(f+244))) = bu
	cL = *(*int32)(unsafe.Add(a, uint32(f+216)))
	bv = cL ^ bu
	*(*int32)(unsafe.Add(a, uint32(f+248))) = bv
	bw = r ^ bv
	*(*int32)(unsafe.Add(a, uint32(f+252))) = bw
	I = I + 32
	r = bw
	bp = ao
	bq = ap
	br = an
	bs = s
	al = al + 4
	goto F
u:
	aY = 0
	goto z
v:
	z = w
	aO = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l1 + z
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = aM + z
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aP = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A+aP))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(B+aP))))
	aQ = 2
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(A+aQ))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(B+aQ))))
	aR = 3
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(A+aR))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(B+aR))))
	R = aO | (ca ^ cb) | (cc ^ cd) | (ce ^ cf) | (cg ^ ch)
	S = z + 4
	if k&-4 != S {
		z = S
		aO = R
		goto G
	}
	if aN == 0 {
		aX = R
		goto y
	}
	T = S
	aS = R
	goto w
A:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8402627)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 192, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	bx = 4198
	goto o
c:
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto h
i:
	goto c
D:
	ab = 10892320
	ac = -160
	a4 = E
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + ac
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = *(*int32)(unsafe.Add(a, uint32(l+172)))
	ad = 1020
	co = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>14)&ad)+uint32(_consts[129]))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>6)&ad)+uint32(_consts[130]))))
	a5 = 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(x&255<<2)+uint32(_consts[131]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>22)&ad)+uint32(_consts[128]))))
	ae = cn ^ (co<<24 ^ a4 ^ cp<<(uint(a5)%32) ^ cq<<8 ^ cr)
	*(*int32)(unsafe.Add(a, uint32(l+176))) = ae
	cs = *(*int32)(unsafe.Add(a, uint32(l+164)))
	a6 = cs ^ ae
	*(*int32)(unsafe.Add(a, uint32(l+180))) = a6
	ct = *(*int32)(unsafe.Add(a, uint32(l+168)))
	a7 = ct ^ a6
	*(*int32)(unsafe.Add(a, uint32(l+184))) = a7
	*(*int32)(unsafe.Add(a, uint32(l+188))) = x ^ a7
	a8 = ac + a5
	if a8 != 0 {
		ab = ab + 4
		ac = a8
		a4 = ae
		goto H
	}
	goto i
E:
	G = -168
	q = bd
	be = Y
	bf = Z
	bg = E
	bh = aa
	af = 10892320
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = G + c
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1020
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>22)&ag)+uint32(_consts[128]))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>14)&ag)+uint32(_consts[129]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&ag)+uint32(_consts[130]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[131]))))
	ah = cu ^ (cv ^ (cw<<24 ^ bg ^ cx<<16 ^ cy<<8))
	*(*int32)(unsafe.Add(a, uint32(n+192))) = ah
	ai = be ^ ah
	*(*int32)(unsafe.Add(a, uint32(n+196))) = ai
	aj = ai ^ bf
	*(*int32)(unsafe.Add(a, uint32(n+200))) = aj
	ak = aj ^ bh
	*(*int32)(unsafe.Add(a, uint32(n+204))) = ak
	if G == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n+184)))
	bi = cz ^ ak
	*(*int32)(unsafe.Add(a, uint32(n+208))) = bi
	bj = q ^ bi
	*(*int32)(unsafe.Add(a, uint32(n+212))) = bj
	G = G + 24
	q = bj
	be = ai
	bf = aj
	bg = ah
	bh = ak
	af = af + 4
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = 4198
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c
	goto l
b:
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 10
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 12
	goto f
j:
	goto b
r:
	au = 10892320
	av = -160
	bD = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = e + av
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	y = *(*int32)(unsafe.Add(a, uint32(o+172)))
	aw = 1020
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>14)&aw)+uint32(_consts[129]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>6)&aw)+uint32(_consts[130]))))
	bE = 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(y&255<<2)+uint32(_consts[131]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>22)&aw)+uint32(_consts[128]))))
	ax = cN ^ (cO<<24 ^ bD ^ cP<<(uint(bE)%32) ^ cQ<<8 ^ cR)
	*(*int32)(unsafe.Add(a, uint32(o+176))) = ax
	cS = *(*int32)(unsafe.Add(a, uint32(o+164)))
	bF = cS ^ ax
	*(*int32)(unsafe.Add(a, uint32(o+180))) = bF
	cT = *(*int32)(unsafe.Add(a, uint32(o+168)))
	bG = cT ^ bF
	*(*int32)(unsafe.Add(a, uint32(o+184))) = bG
	*(*int32)(unsafe.Add(a, uint32(o+188))) = y ^ bG
	bH = av + bE
	if bH != 0 {
		au = au + 4
		av = bH
		bD = ax
		goto J
	}
	goto j
s:
	O = -168
	t = bM
	bN = ar
	bO = as
	bP = L
	bQ = at
	ay = 10892320
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = O + e
	cU = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = 1020
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>22)&az)+uint32(_consts[128]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>14)&az)+uint32(_consts[129]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&az)+uint32(_consts[130]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(t&255<<2)+uint32(_consts[131]))))
	aA = cU ^ (cV ^ (cW<<24 ^ bP ^ cX<<16 ^ cY<<8))
	*(*int32)(unsafe.Add(a, uint32(p+192))) = aA
	aB = bN ^ aA
	*(*int32)(unsafe.Add(a, uint32(p+196))) = aB
	aC = aB ^ bO
	*(*int32)(unsafe.Add(a, uint32(p+200))) = aC
	aD = aC ^ bQ
	*(*int32)(unsafe.Add(a, uint32(p+204))) = aD
	if O == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+184)))
	bR = cZ ^ aD
	*(*int32)(unsafe.Add(a, uint32(p+208))) = bR
	bS = t ^ bR
	*(*int32)(unsafe.Add(a, uint32(p+212))) = bS
	O = O + 24
	t = bS
	bN = aB
	bO = aC
	bP = aA
	bQ = aD
	ay = ay + 4
	goto K
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, aH, aI, aJ, S, aK, e, T, U, f, n, o, p int32
	var V, v, W, w, X, x, y, z, Y, g, aL, l, A, aM, aN, Z int32
	var aO, aP, B, aQ, aa, aR, ab, ac, ad, q, ae, af, ag, ah, r, i int32
	var ai, aj, ak, al, C, h, aS, D, aT, aU, aV, aW, E, F, G, H int32
	var aX, am, an, ao, s, ap, aq, ar, as, t, j, at, au, av, aw, I int32
	var d, aY, J, aZ, a0, a1, a2, K, L, N, k, a3, a4, O, a5, a6 int32
	var a7, ax, a8, ay, a9, az, aA, aB, ba, aC, bb, bc, bd, aD, aE, be int32
	var bf, bg, bh, aF, bi, bj, bk, bl, bm, aG, bn, u int32
	_, _ = ba, bl
	P = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 == 0 {
		u = P
		goto c
	}
	if l1 != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if bi != 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+716))
	if aG == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+656))
	base.MemoryCopy(m, bn, l2, aG)
d:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = 1
	u = P
c:
	m.StepsLeft = b
	return u
i:
	Q = 0
	m.StepsLeft = b - 1
	R = Fn8588(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if R <= 0 {
		goto k
	}
	e = R << 3
	T = 0
	if base.B2i32(l1 == T)|base.B2i32(c == T) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto e
	}
	if e == 128 {
		goto l
	}
	if e == 192 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = base.I32_rotr(X&f, n) | base.I32_rotr(X, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if e == 128 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ae = 8
	af = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ad&q, ae) | base.I32_rotr(ad, af)&q
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = base.I32_rotr(ag&q, ae) | base.I32_rotr(ag, af)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	if e == 192 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	ap = 8
	aq = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ao&s, ap) | base.I32_rotr(ao, aq)&s
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = base.I32_rotr(ar&s, ap) | base.I32_rotr(ar, aq)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if e != 256 {
		goto b
	}
	t = -192
	j = as
	at = v
	au = w
	av = p
	aw = x
	I = 10892320
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1020
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&J)+uint32(_consts[128]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&J)+uint32(_consts[129]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&J)+uint32(_consts[130]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[131]))))
	K = aY ^ (aZ ^ (a0<<24 ^ av ^ a1<<16 ^ a2<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = K
	L = at ^ K
	*(*int32)(unsafe.Add(a, uint32(d+228))) = L
	N = L ^ au
	*(*int32)(unsafe.Add(a, uint32(d+232))) = N
	k = N ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[128]))))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	O = 1020
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&O)+uint32(_consts[129]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&O)+uint32(_consts[130]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&O)+uint32(_consts[131]))))
	ax = a3 ^ (a4 ^ a5<<24 ^ a6<<16 ^ a7<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = ax
	a8 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	ay = a8 ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+244))) = ay
	a9 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	az = a9 ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+248))) = az
	aA = j ^ az
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aA
	t = t + 32
	j = aA
	at = L
	au = N
	av = K
	aw = k
	I = I + 4
	goto p
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8402745)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 130, S, S)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	aB = c + 248
	m.StepsLeft = b - 1
	ba = Fn8940(m, l1, e, aB)
	a = m.M
	b = m.StepsLeft
	aC = c + 504
	m.StepsLeft = b - 1
	bb = Fn9030(m, aC, c, aB)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		u = Q
		goto c
	}
	if l2 == 0 {
		goto q
	}
	aE = l2
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+716))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	bg = Fn9033(m, aC, aE, be, bf)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 1 {
		u = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = 1
g:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = aF
	m.StepsLeft = b
	return aF
b:
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto f
h:
	goto b
n:
	y = 10892320
	z = -160
	Y = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + z
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	A = 1020
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&A)+uint32(_consts[129]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&A)+uint32(_consts[130]))))
	Z = 16
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[131]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&A)+uint32(_consts[128]))))
	B = aL ^ (aM<<24 ^ Y ^ aN<<(uint(Z)%32) ^ aO<<8 ^ aP)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = B
	aQ = *(*int32)(unsafe.Add(a, uint32(g+164)))
	aa = aQ ^ B
	*(*int32)(unsafe.Add(a, uint32(g+180))) = aa
	aR = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ab = aR ^ aa
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ab
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ ab
	ac = z + Z
	if ac != 0 {
		y = y + 4
		z = ac
		Y = B
		goto s
	}
	goto h
o:
	r = -168
	i = ah
	ai = v
	aj = w
	ak = p
	al = x
	C = 10892320
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1020
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&D)+uint32(_consts[128]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&D)+uint32(_consts[129]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&D)+uint32(_consts[130]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[131]))))
	E = aS ^ (aT ^ (aU<<24 ^ ak ^ aV<<16 ^ aW<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = E
	F = ai ^ E
	*(*int32)(unsafe.Add(a, uint32(h+196))) = F
	G = F ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+200))) = G
	H = G ^ al
	*(*int32)(unsafe.Add(a, uint32(h+204))) = H
	if r == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+184)))
	am = aX ^ H
	*(*int32)(unsafe.Add(a, uint32(h+208))) = am
	an = i ^ am
	*(*int32)(unsafe.Add(a, uint32(h+212))) = an
	r = r + 24
	i = an
	ai = F
	aj = G
	ak = E
	al = H
	C = C + 4
	goto t
q:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+500))
	if bd == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if aD == 0 {
		goto g
	}
	aE = aD
	goto r
j:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+716))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	bl = Fn9033(m, c+504, l2, bj, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11726(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	_, _, _, _, _ = e, i, k, p, r
	m.StepsLeft = a - 1
	Fn8030(m, 45844560)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45641888)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6413(m, 8928353, 32769, 8928544)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45844692)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45672452)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn6413(m, 8950943, 32769, 8951619)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn6413(m, 8945537, 32769, 8951597)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45844824)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45844956)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn6413(m, 8739457, 32769, 8955898)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6413(m, 8955845, 32769, 8955898)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45672584)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45672716)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673112)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673244)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45672848)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45672980)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45845088)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45845220)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45845352)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45845484)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673376)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673508)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673640)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673772)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45673904)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8030(m, 45674036)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = 1
		*(*uint8)(unsafe.Add(b, _consts[132])) = uint8(J)
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn11932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, N, v, w, d, l, O, P, Q, n, x, o, R, y, S int32
	var T, U, z, A, B, V, C, D, h, p, W, X, Y, q, E, r int32
	var Z, F, aa, ab, ac, G, H, i, ad, I, ae, J, af, ag, K, ah int32
	var j, s, ai, aj, ak, f, t, al, u, am, an, L, ao, ap, k, g int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == e {
		g = e
		goto b
	}
	if c == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	v = N
j:
	w = -1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + 1
	if v <= d {
		g = e
		goto b
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(d < l) != 0 {
		n = l
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= d {
		n = 0
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P+d<<2)))
	n = Q
d:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = o - R
	if y != 0 {
		goto l
	}
	if o == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	U = Fn23700(m, S, T, o)
	a = m.M
	b = m.StepsLeft
	z = U
n:
	A = z
o:
	if A != 0 {
		w = d
		goto k
	}
	if d < 0 {
		goto p
	}
	B = d
q:
	if c == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	C = V
s:
	D = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = D + 1
	if h < C {
		goto u
	}
	m.StepsLeft = b - 1
	i = Fn7478(m, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i == 0 {
		g = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ae
w:
	if J != 1 {
		g = e
		goto b
	}
	if i == 0 {
		goto x
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if base.B2i32(s == j)|0 != 0 {
		f = j
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= j {
		f = 0
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	f = ak
e:
	if f == 0 {
		k = j
		goto c
	}
	if l2&-5 != 1 {
		goto y
	}
f:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8801212)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 122, L, L)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = 0
c:
	g = k
b:
	m.StepsLeft = b
	return g
i:
	v = -1
	goto j
l:
	z = y
	goto n
m:
	A = 0
	goto o
p:
	B = -1
	goto q
r:
	C = -1
	goto s
u:
	p = 0
	if base.B2i32(c == p)|base.B2i32(h < p) != 0 {
		q = p
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= h {
		q = 0
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	q = Y
g:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = r - Z
	if F != 0 {
		goto z
	}
	if r == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ac = Fn23700(m, aa, ab, r)
	a = m.M
	b = m.StepsLeft
	G = ac
B:
	H = G
C:
	if H != 0 {
		D = h
		goto t
	}
	g = e
	goto b
z:
	G = F
	goto B
A:
	H = 0
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	J = -1
	goto w
x:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8681407)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 786690, K, K)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = 0
	goto c
D:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = ap
	goto c
y:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	switch t - 1 {
	case 0, 4:
		u = t
		goto h
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al != 0 {
		u = t
		goto h
	}
	u = 0
h:
	if u == l2 {
		goto D
	}
	goto f
	goto f
}
func Fn11975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, k, x, y, l, z, A, n, B, C, D, o, g, p, E int32
	var h, q, F, e, i, j, G, H, I, f, J, r, s, K, L, N int32
	var O, P, Q, t, u, v, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn6581(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if k == 1059 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8507832)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11752(m, 46, 152, n, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	h = E
k:
	m.StepsLeft = b - 1
	q = Fn6263(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q == 0 {
		c = d
		goto b
	}
	if h <= 0 {
		c = 1
		goto b
	}
	e = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(e < j) != 0 {
		f = j
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G <= e {
		f = 0
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	f = I
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+68))
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = s + 1
	if 0 < s {
		goto m
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6276(m, P, 3557)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return t
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if o == 0 {
		c = d
		goto b
	}
	g = o + 4
	goto c
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = C + 16
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if l == 0 {
		c = d
		goto b
	}
	g = l + 4
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	h = -1
	goto k
n:
	c = u
	goto b
e:
	u = 1
	v = e + u
	if h != v {
		e = v
		goto l
	}
	goto n
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	N = Fn6273(m, K, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn12074(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, f, q, r, s, t, u, g, d, v, w int32
	var h, i, e, x, y, z, j, A, B, C int32
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8611903, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 3 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s < 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = 0
	m.StepsLeft = b - 1
	d = Fn11835(m, u, g, 9059171, g, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = 1
	i = 0
	m.StepsLeft = b - 1
	e = Fn11835(m, w, h, i, i, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	j = Fn11837(m, d, e, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8243(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8243(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn23443(m, f, 8192, 8404667, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	if r != 0 {
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn698(m, 3, 8958705, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	m.StepsLeft = b - 1
	Fn8243(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
}
func Fn12287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, f, n, o, e, p, q, d, r, s, i, j, t, u, g int32
	var h, v, w, k, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = l - -8192
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn5047(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q & -513
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 8192
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1 + g + 16
	m.StepsLeft = b
	return 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if v&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if k != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	d = Fn5042(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = s + 1
	if i != 0 {
		goto f
	}
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		g = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u - 1
	g = d
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	j = 16
	base.MemoryCopy(m, d+j, c+j, i)
	goto g
}
func Fn12711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, e, n, o, p, f, q, r, d, s int32
	var t, u, v, w int32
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
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if g != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12640(m, h, i, 16)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return l1 + 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12640(m, v, l1, 32)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8186
	m.StepsLeft = b
	return l1
g:
	base.MemoryFill(m, d, int32(0), int32(48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8181
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8186
	goto b
c:
	if c == 62 {
		goto j
	}
	if c == 47 {
		goto i
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if k&16 == 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if n&1 != 0 {
		goto m
	}
	f = e
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t == 0 {
		goto h
	}
	goto f
k:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn12756(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = p
	goto n
}
func Fn12977(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	g := m.M
	var n, h, o, a, p, q, r, s, d, i, j, k, t, b, u, v int32
	var w, x, l, y, z, A, e, f int32
	n = 1
	h = *(*int32)(unsafe.Add(g, uint32(l0)))
	o = h + n
	a = int32(*(*uint8)(unsafe.Add(g, uint32(h))))
	if uint32(a) <= 223 {
		goto d
	}
	if uint32(a) <= 239 {
		goto e
	}
	if 244 < uint32(a) {
		goto b
	}
	if a == 244 {
		goto f
	}
	r = 191
g:
	if a == 240 {
		goto h
	}
	s = 128
i:
	d = 3
	i = r
	j = s
	k = 7
c:
	t = k & a
	b = o
	u = d
	v = i
	w = j
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = 2097151
	if uint32(l1) <= uint32(b) {
		e = x
		f = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if base.B2i32(uint32(l) < uint32(w))|base.B2i32(uint32(v) < uint32(l)) != 0 {
		e = x
		f = b
		goto a
	}
	y = l&63 | t<<6
	z = 1
	A = u - z
	if A != 0 {
		t = y
		b = b + z
		u = A
		v = 191
		w = 128
		goto j
	}
	e = y
	f = h + d + 1
a:
	*(*int32)(unsafe.Add(g, uint32(l0))) = f
	m.StepsLeft = c
	return e
b:
	e = 2097151
	f = o
	goto a
d:
	if uint32(a) < 194 {
		goto b
	}
	d = n
	i = 191
	j = 128
	k = 31
	goto c
e:
	if a == 237 {
		goto k
	}
	p = 191
l:
	if a == 224 {
		goto m
	}
	q = 128
n:
	d = 2
	i = p
	j = q
	k = 15
	goto c
k:
	p = 159
	goto l
m:
	q = 160
	goto n
f:
	r = 143
	goto g
h:
	s = 144
	goto i
}
func Fn13062(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, s, e, f, t, u, v, w, x, y int32
	var z, A, d, B, g, C, D, E, F, G, h, H, i, I, J, K int32
	var j, L, k, N int32
	_ = y
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	o = Fn728(m, n, 8848767, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	y = Fn737(m, l1, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4555(m, d, g, g, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(e-12)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+25)))
	m.StepsLeft = b - 1
	Fn12481(m, d, D+16, base.B2i32(F<<8 == 256))
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = A - 16
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H == 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn12511(m, f, h, j, j, j, 11101600)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8639569, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	i = 0
	m.StepsLeft = b - 1
	Fn12511(m, f, h, i, i, i, 11101744)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4614(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5027(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13078(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, o, g, p, q, e, h, r, s, t, u, v, w, i, j int32
	var x, f, y, z, k, l, n, A, B, C, D, E int32
	d = m.G0
	c = d + -64
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -12
	if l1 != 0 {
		goto d
	}
	g = 8797204
e:
	m.StepsLeft = b - 1
	p = Fn728(m, o, g, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if l1 != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	f = Fn5517(m, u, x, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if k != 0 {
		goto l
	}
c:
	n = 11277096
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	m.StepsLeft = b - 1
	Fn12458(m, 8, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	g = 8797436
	goto e
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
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
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	j = i
	goto i
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto n
	}
	goto h
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	D = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	Fn13042(m, f, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z != 16 {
		goto o
	}
	goto k
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		n = l
		goto m
	}
	goto c
	goto c
}
func Fn13094(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, Y, B, Z, f, c, aa, o, g, ab, C, D, p, q, E, F int32
	var ac, ad, G, h, H, i, I, ae, r, j, d, af, ag, ah, k, ai int32
	var J, K, s, t, L, N, aj, ak, O, l, P, n, Q, al, u, R int32
	var am, an, v, S, T, U, ao, V, W, X, w, x, y, z, A, ap int32
	var aq int32
	e = 0
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y != 2 {
		goto h
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[134]))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aa == 8 {
		goto i
	}
	v = c
j:
	S = 1
	if v != 0 {
		goto k
	}
	T = S
	U = f
l:
	w = 18
	x = T
	y = U
	z = e
	A = 9
d:
	m.StepsLeft = a - 1
	Fn691(m, A, x, z, w, y)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn13092(m, l0, l1, ag, j)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	m.StepsLeft = a
	return
h:
	B = 2
	m.StepsLeft = a - 1
	Fn690(m, B, B)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		w = e
		x = e
		y = e
		z = e
		A = 1
		goto d
	}
e:
	m.StepsLeft = a
	return
f:
	w = 0
	x = V
	y = W
	z = X
	A = 3
	goto d
k:
	ao = *(*int32)(unsafe.Add(b, uint32(v)+4))
	V = S
	W = f
	X = ao + 16
	goto f
i:
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		r = o
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if g == c {
		r = o
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ab&1 != 0 {
		goto m
	}
	G = g
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(G)+8))
	H = base.B2i32(h == c)
	if h == c {
		i = H
		goto b
	}
	if h != 0 {
		G = h
		goto n
	}
	i = H
b:
	I = i
o:
	if I == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	r = ae
g:
	j = l0 - -64
	d = *(*int32)(unsafe.Add(b, _consts[135]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if af == 8 {
		goto q
	}
	u = d
r:
	R = 2
	if u == 0 {
		T = R
		U = j
		goto l
	}
	am = *(*int32)(unsafe.Add(b, uint32(u)+4))
	V = R
	W = j
	X = am + 16
	goto f
p:
	an = *(*int32)(unsafe.Add(b, _consts[134]))
	v = an
	goto j
m:
	C = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if C == 0 {
		goto s
	}
	D = C + 1
	p = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = D - 1
	E = 0
	F = base.B2i32(q != E)
	if q == E {
		i = F
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(g)+288))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+p)))
	if ad != c {
		D = q
		p = p + 4
		goto t
	}
	i = F
	goto b
s:
	I = 0
	goto o
q:
	ag = *(*int32)(unsafe.Add(b, uint32(r-8)))
	if d == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(j)))
	k = *(*int32)(unsafe.Add(b, uint32(ah)+16))
	if k == d {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if ai&1 != 0 {
		goto u
	}
	O = k
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(O)+8))
	P = base.B2i32(l == d)
	if l == d {
		n = P
		goto c
	}
	if l != 0 {
		O = l
		goto v
	}
	n = P
c:
	Q = n
w:
	if Q != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, _consts[135]))
	u = al
	goto r
u:
	J = *(*int32)(unsafe.Add(b, uint32(k)+272))
	if J == 0 {
		goto x
	}
	K = J + 1
	s = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = K - 1
	L = 0
	N = base.B2i32(t != L)
	if t == L {
		n = N
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(k)+288))
	ak = *(*int32)(unsafe.Add(b, uint32(aj+s)))
	if ak != d {
		K = t
		s = s + 4
		goto y
	}
	n = N
	goto c
x:
	Q = 0
	goto w
}
func Fn13211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, d, p, G, q, H, g, I, J, r, s, K, t, u, v int32
	var w, L, h, x, y, N, O, P, Q, e, R, z, f, S, A, i int32
	var B, C, T, j, k, l, n, D, U, E, c int32
	o = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != p {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn708(m, g, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto e
	}
	t = 9
	u = g
	v = r
	w = 4
i:
	m.StepsLeft = b - 1
	Fn691(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if y == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch R - 9 {
	case 0, 4:
		goto k
	default:
		B = e
	}
l:
	m.StepsLeft = b - 1
	C = Fn5513(m, B, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	k = h + 16
	if j == k {
		goto m
	}
	if j == 0 {
		goto n
	}
	if k == 0 {
		goto o
	}
	l = j
	n = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != U {
		goto q
	}
	E = 1
	if D != 0 {
		l = l + E
		n = n + E
		goto p
	}
	c = 1
c:
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn690(m, q, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		t = p
		u = o
		v = o
		w = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	h = J
	goto e
j:
	N = *(*int32)(unsafe.Add(a, uint32(x)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		goto f
	}
	f = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S == 1 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if A != 0 {
		f = A
		goto r
	}
f:
	i = 0
t:
	if i != 0 {
		B = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	i = f
	goto t
m:
	c = 1
	goto c
n:
	c = 0
	goto c
o:
	c = 0
	goto c
q:
	c = 0
	goto c
}
func Fn13287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, p, q, r, g, f, h, s, t, u, v, i, j, w int32
	var x, y, e, z, A, k, B, C, D, E, l, F, G, n, H int32
	o = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -5
	m.StepsLeft = b - 1
	q = Fn728(m, p, 8796320, d+-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = g - 16
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch z - 9 {
	case 0, 4:
		goto f
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if k == B {
		n = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	m.StepsLeft = b - 1
	l = Fn13528(m, D+8, e, k, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn12458(m, 11, 1)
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
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, d+-48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn12458(m, 9, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn13496(m, n, l1, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13446(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, j, k, B, C, D, l, E, d, n, o, F int32
	var p, G, e, q, r, s, f, t, g, H, u, v, h, w, I, i int32
	var J, K int32
	x = m.G0
	c = x - 32
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	z = Fn728(m, y, 8524199, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l == n)|(base.B2i32(8 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&408 == n)) != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	p = Fn5087(m, F, l, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(e == 0)|base.B2i32(e == d+44) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q == 0 {
		i = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if r == 0 {
		i = e
		goto d
	}
	s = -1
	if e == 0 {
		h = s
		goto e
	}
	f = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		h = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t != 0 {
		goto i
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if v != 0 {
		f = v
		goto h
	}
	h = 0
e:
	w = h
j:
	if w != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+40))
	i = I
d:
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8829032, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
i:
	g = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(g+20) {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(uint32(H) < uint32(e)) {
		w = 1
		goto j
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u != 0 {
		g = u
		goto k
	}
	goto f
	goto f
}
func Fn13626(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, t, e, i, f, u, g, v, w, j, d, x, k, l, y int32
	var n, o, z, p, q, A, r, B, s int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == h {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t != 0 {
		goto a
	}
	e = c << 1
	if e < 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	j = c
	d = h
d:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	k = d + j<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		goto e
	}
	n = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto g
	}
	p = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		goto i
	}
	r = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = r
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	s = B << 3
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = k + s
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = s + d
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	m.StepsLeft = b
	return 64
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	m.StepsLeft = b
	return 6
c:
	if 268435455 < uint32(e) {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = c << 4
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto m
	}
	if g == 0 {
		goto k
	}
	if f != 0 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = w
	d = g
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	m.StepsLeft = b
	return 10
m:
	m.StepsLeft = b
	return 0
n:
	base.MemoryFill(m, g, int32(0), f)
	goto o
e:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	n = l + y<<3
	goto f
g:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	p = o + z
	goto h
i:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	r = q + A<<1
	goto j
}
func Fn13630(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, x, y, c, g, z, A, B, h, i, j, C, d, D, E, k int32
	var F, l, G, n, o, p, q, r, e, s, t, u, H, I, J, v int32
	var w int32
	f = 0
	if l0 != 0 {
		x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
		if x != 0 {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			c = y
			g = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
				B = z + A
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
				h = g + 1
				i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
				if uint32(h) < uint32(i) {
					c = c + 2
					g = h
					continue
				}
				break
				break
			}
			j = i
		} else {
			j = f
		}
		C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+58)))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
		E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
		k = D + E
		*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(k)
		F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
		l = F + j
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(l)
		G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		n = C + G
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		p = k & 65535
		if o != 0 {
			q = o + p
		} else {
			q = d
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		e = p << 3
		if r != 0 {
			s = r + e
		} else {
			s = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = s
		t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if t != 0 {
			u = t + l&65535<<1
		} else {
			u = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
		H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
		if H != 0 {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = I + e
			J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			*(*int32)(unsafe.Add(a, uint32(l0)+80)) = J + e
		} else {
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		if v != 0 {
			w = v + n<<5
		} else {
			w = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn13670(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, d, e, q, j, f, g, r, s, t, k, l, u, v int32
	var n, w, o, x, p, y, z, A, B int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if h == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l0 != q {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
j:
	if f != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, d, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if t != l0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if l == k {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto o
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, d, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j != 0 {
		e = j
		goto g
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	goto l
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, d, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13812(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var bz, t, u, bA, bB, bC, aj, bD, U, f, bE, d, bF, V, g, ak int32
	var al, bG, j, bH, bI, am, an, v, bJ, ao, ap, W, X, aq, Y, w int32
	var ar, bK, bL, bM, bN, as, bO, bP, at, c, au, b, bQ, av, aw, bR int32
	var bS, bT, bU, bV, bW, bX, x, y, bY, bZ, ax, z, A, ay, az, aA int32
	var h, n, B, aB, b0, k, C, aC, b1, i, aD, o, b2, aE, aF, D int32
	var b3, aG, Z, aH, aI, aJ, l, p, aa, aK, aL, b4, aM, E, F, aN int32
	var G, H, q, aO, aP, aQ, aR, aS, aT, I, aU, aV, aW, ab, J, b5 int32
	var b6, aX, ac, aY, b7, b8, aZ, a0, a1, b9, r, K, ca, ad, a2, a3 int32
	var a4, s int32
	var L, a5, a6, a7, cb, a8, a9, cc, ae, cd, ba, N, O, P, ce, bb int64
	var cf, bc, cg, bd, af, be, bf, ag, ch, bg, bh, bi, ci, cj, bj, bk int64
	var bl, ck, ah, bm, bn, bo, bp, bq, br, ai, cl, bs, Q, R, S, cm int64
	var bt, cn, bu, co, bv, bw, T, bx, by, cp int64
	_, _, _, _, _ = bJ, bL, b2, b3, ca
	bz = m.G0
	t = bz - 16
	m.G0 = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bA&2 != 0 {
		goto l
	}
	at = 0
	c = u
m:
	au = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bQ&1 != 0 {
		goto n
	}
	F = b + 12
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(F))) = ah
	aN = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	aV = 20
	aW = aN
o:
	*(*int32)(unsafe.Add(a, uint32(aV+b))) = aW
	ab = 0
d:
	J = ab
e:
	if J != 0 {
		s = J
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if b6&1 == 0 {
		s = at
		goto a
	}
	m.StepsLeft = e - 1
	aX = Fn13813(m, l0)
	a = m.M
	e = m.StepsLeft
	if aX != 0 {
		s = aX
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+92)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+2)))
	if uint32(b8) < uint32(b7) {
		goto p
	}
	aZ = 16
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	if a0 != 0 {
		goto r
	}
	a1 = 72
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b9 == 4 {
		goto t
	}
	r = a1
u:
	K = 0
	bw = base.I64_extend_i32_s(r)
	ca = base.B2i32(r < K)
	if r < K {
		goto v
	}
	T = bw
w:
	if T == 0 {
		goto x
	}
	bx = base.I64_extend_i32_s(ac)
	if ac < 0 {
		goto y
	}
	by = bx
z:
	cp = base.I64_div_u_s(base.I64_extend_i32_s(int32(4608))*by+int64(uint64(T)>>1), T)
	ad = base.I32_wrap_i64(cp)
A:
	a2 = ac>>31 | 1
	if r < K {
		goto B
	}
	a3 = a2
C:
	if a3 < 0 {
		goto D
	}
	a4 = ad
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a4
f:
	s = 0
a:
	m.G0 = t + 16
	m.StepsLeft = e
	return s
l:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+580))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	m.StepsLeft = e - 1
	aj = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, u, l1, t+12)
	a = m.M
	e = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto g
	}
	if aj == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = -1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = aj
	c = bP
	goto m
g:
	m.StepsLeft = e
	return 0
F:
	U = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = U
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bE&1 != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+580))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+116))
	m.StepsLeft = e - 1
	as = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, f, U, l0+12)
	a = m.M
	e = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto g
	}
	if as == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = -1
	s = as
	goto a
G:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	V = bF + U<<4
	g = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ak = 32
	al = 6
	bG = int32(uint32(g+ak) >> (uint(al) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bG)
	j = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bH = int32(uint32(j+ak) >> (uint(al) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bI&1 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 281474976776192
	bK = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bK << 6
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
I:
	m.StepsLeft = e - 1
	bL = Fn13813(m, l0)
	a = m.M
	e = m.StepsLeft
	goto f
H:
	L = int64(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if L == 0 {
		goto J
	}
	v = 0
	a5 = int64(uint64(L) >> 1)
	a6 = base.I64_extend_i32_s(g)
	bJ = base.B2i32(g < v)
	if g < v {
		goto K
	}
	a7 = a6
L:
	cb = base.I64_div_u_s(a5|a7<<16, L)
	ao = base.I32_wrap_i64(cb)
	if g < v {
		goto M
	}
	ap = ao
N:
	a8 = base.I64_extend_i32_s(j)
	if j < 0 {
		goto O
	}
	a9 = a8
P:
	cc = base.I64_div_u_s(a5|a9<<16, L)
	W = ap
	X = base.I32_wrap_i64(cc)
	aq = int32(uint32(j) >> 31)
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	if aq != 0 {
		goto R
	}
	Y = X
S:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	ae = base.I64_extend_i32_s(Y)
	cd = int64(*(*int16)(unsafe.Add(a, uint32(f)+72)))
	ba = ae * cd
	N = 63
	O = 32768
	P = 16
	w = -64
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = base.I32_wrap_i64(int64(uint64(ba+ba>>(uint(N)%64)+O)>>(uint(P)%64))) & w
	ce = int64(*(*int16)(unsafe.Add(a, uint32(f)+70)))
	bb = ce * ae
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = (base.I32_wrap_i64(int64(uint64(bb+bb>>(uint(N)%64)+O)>>(uint(P)%64))) + 63) & w
	cf = int64(*(*int16)(unsafe.Add(a, uint32(f)+74)))
	bc = cf * ae
	ar = 32
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = (base.I32_wrap_i64(int64(uint64(bc+bc>>(uint(N)%64)+O)>>(uint(P)%64))) + ar) & w
	cg = int64(*(*int16)(unsafe.Add(a, uint32(f)+76)))
	bd = cg * base.I64_extend_i32_s(W)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = (base.I32_wrap_i64(int64(uint64(bd+bd>>(uint(N)%64)+O)>>(uint(P)%64))) + ar) & w
	goto I
J:
	am = 2147483647
	if g < 0 {
		goto T
	}
	an = am
U:
	W = an
	X = am
	aq = int32(uint32(j) >> 31)
	goto Q
T:
	an = -2147483647
	goto U
K:
	a7 = 0 - a6
	goto L
M:
	ap = v - ao
	goto N
O:
	a9 = 0 - a8
	goto P
R:
	Y = 0 - X
	goto S
h:
	aR = 23
	aS = (aP + 32) >> 6
	if 65535 < aS {
		ab = aR
		goto d
	}
	aT = (aQ + 32) >> 6
	if 65535 < aT {
		ab = aR
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aT)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aS)
	ai = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	cl = int64(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	bs = ai * cl
	Q = 63
	R = 32768
	S = 16
	I = -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(int64(uint64(bs+bs>>(uint(Q)%64)+R)>>(uint(S)%64))) & I
	cm = int64(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	bt = ai * cm
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_wrap_i64(int64(uint64(bt+bt>>(uint(Q)%64)+R)>>(uint(S)%64))) + 63) & I
	cn = int64(*(*int16)(unsafe.Add(a, uint32(c)+74)))
	bu = ai * cn
	aU = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (base.I32_wrap_i64(int64(uint64(bu+bu>>(uint(Q)%64)+R)>>(uint(S)%64))) + aU) & I
	co = int64(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	bv = co * base.I64_extend_i32_s(aO)
	aV = 36
	aW = (base.I32_wrap_i64(int64(uint64(bv+bv>>(uint(Q)%64)+R)>>(uint(S)%64))) + aU) & I
	goto o
b:
	bm = int64(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	bn = bm * base.I64_extend_i32_s(H)
	bo = 63
	bp = 32768
	bq = 16
	br = base.I64_extend_i32_s(q) * bm
	aO = q
	aP = base.I32_wrap_i64(int64(uint64(br+br>>(uint(bo)%64)+bp) >> (uint(bq) % 64)))
	aQ = base.I32_wrap_i64(int64(uint64(bn+bn>>(uint(bo)%64)+bp) >> (uint(bq) % 64)))
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = G
	q = G
	goto b
n:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch av {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	default:
		h = au
		n = au
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aB != 0 {
		goto aa
	}
	k = B
ab:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aC != 0 {
		goto ac
	}
	i = C
ad:
	if B != 0 {
		goto ae
	}
	aD = 1
af:
	if aD != 0 {
		goto ag
	}
ah:
	if h == 0 {
		goto ai
	}
	D = 0
	bg = base.I64_extend_i32_s(k)
	b3 = base.B2i32(k < D)
	if k < D {
		goto aj
	}
	bh = bg
ak:
	bi = base.I64_extend_i32_u(h)
	ci = base.I64_div_u_s(bh<<16+int64(uint64(bi)>>1), bi)
	aG = base.I32_wrap_i64(ci)
	if k < D {
		goto al
	}
	Z = aG
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	l = Z
	p = k
an:
	if C == 0 {
		goto ao
	}
	aL = i
ap:
	switch av {
	case 0:
		aO = l
		aP = p
		aQ = aL
		goto h
	default:
	case 3:
		goto aq
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = b4
	q = l
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	H = E
	q = E
	goto b
c:
	ay = 31
	az = A >> (uint(ay) % 32)
	aA = z >> (uint(ay) % 32)
	h = z ^ aA - aA
	n = az ^ A - az
	goto j
W:
	bY = int32(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	ax = bY - bZ
	z = ax
	A = ax
	goto c
Z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if x == 0 {
		E = y
		goto k
	}
	if y != 0 {
		H = y
		q = x
		goto b
	}
	G = x
	goto i
Y:
	bV = int32(*(*int16)(unsafe.Add(a, uint32(c)+76)))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(c)+70)))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(c)+72)))
	z = bV
	A = bW - bX
	goto c
X:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = bR - bS
	A = bT - bU
	goto c
V:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	h = aw
	n = aw
	goto j
aa:
	b0 = base.I32_div_s(B*aB+36, int32(72))
	k = b0
	goto ab
ac:
	b1 = base.I32_div_s(aC*C+36, int32(72))
	i = b1
	goto ad
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	cj = base.I64_div_u_s(ag*base.I64_extend_i32_u(h)+be, af)
	aI = base.I32_wrap_i64(cj)
	if i < o {
		goto as
	}
	aJ = aI
at:
	l = aH
	p = aJ
	goto an
ae:
	aD = C
	goto af
ag:
	if n == 0 {
		goto au
	}
	o = 0
	af = base.I64_extend_i32_u(n)
	be = int64(uint64(af) >> 1)
	bf = base.I64_extend_i32_s(i)
	b2 = base.B2i32(i < o)
	if i < o {
		goto av
	}
	ag = bf
aw:
	ch = base.I64_div_u_s(be+ag<<16, af)
	aE = base.I32_wrap_i64(ch)
	if i < o {
		goto ax
	}
	aF = aE
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	if B == 0 {
		goto ar
	}
	goto ah
au:
	J = 133
	goto e
av:
	ag = 0 - bf
	goto aw
ax:
	aF = o - aE
	goto ay
ai:
	J = 133
	goto e
aj:
	bh = 0 - bg
	goto ak
al:
	Z = D - aG
	goto am
as:
	aJ = 0 - aI
	goto at
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if h != 0 {
		goto az
	}
	aa = 2147483647
aA:
	if p < 0 {
		goto aB
	}
	aK = aa
aC:
	aL = aK
	goto ap
az:
	bj = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aD
	}
	bk = bj
aE:
	bl = base.I64_extend_i32_u(h)
	ck = base.I64_div_u_s(base.I64_extend_i32_u(n)*bk+int64(uint64(bl)>>1), bl)
	aa = base.I32_wrap_i64(ck)
	goto aA
aD:
	bk = 0 - bj
	goto aE
aB:
	aK = 0 - aa
	goto aC
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l < aM {
		G = l
		goto i
	}
	E = aM
	goto k
p:
	aZ = 12
	goto q
r:
	a1 = a0
	goto s
t:
	r = 72
	goto u
v:
	T = 0 - bw
	goto w
x:
	ad = 2147483647
	goto A
y:
	by = 0 - bx
	goto z
B:
	a3 = 0 - a2
	goto C
D:
	a4 = K - ad
	goto E
}
func Fn13915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, v, c, k, b, h, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, e, p, l, n, q, r, o, f, s int32
	var t, u, i int32
	var j int64
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if k == g {
		i = 6
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(k)+136))
		h = *(*int32)(unsafe.Add(a, uint32(k)+4))
		switch h - 1 {
		case 0:
			w = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(c))) = w
		case 1:
			x = *(*int32)(unsafe.Add(a, uint32(b)+4))
			y = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(c))) = x + y
			z = *(*int32)(unsafe.Add(a, uint32(b)+8))
			A = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = z + A
		case 2:
			B = *(*int32)(unsafe.Add(a, uint32(b)+4))
			C = *(*int32)(unsafe.Add(a, uint32(b)+12))
			D = *(*int32)(unsafe.Add(a, uint32(b)+20))
			E = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(c))) = B + (C + (D + E))
			F = *(*int32)(unsafe.Add(a, uint32(b)+8))
			G = *(*int32)(unsafe.Add(a, uint32(b)+12))
			H = *(*int32)(unsafe.Add(a, uint32(b)+24))
			I = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + (G + (H + I))
			J = *(*int32)(unsafe.Add(a, uint32(b)+16))
			K = *(*int32)(unsafe.Add(a, uint32(b)+20))
			L = *(*int32)(unsafe.Add(a, uint32(b)+24))
			N = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + (K + (L + N))
		default:
			O = *(*int32)(unsafe.Add(a, uint32(b)+4))
			P = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
			R = *(*int32)(unsafe.Add(a, uint32(b)+28))
			S = *(*int32)(unsafe.Add(a, uint32(b)+36))
			T = *(*int32)(unsafe.Add(a, uint32(b)+44))
			U = *(*int32)(unsafe.Add(a, uint32(b)+52))
			V = *(*int32)(unsafe.Add(a, uint32(b)+60))
			*(*int32)(unsafe.Add(a, uint32(c))) = O + (P + (Q + (R + (S + (T + (U + V))))))
			W = *(*int32)(unsafe.Add(a, uint32(b)+8))
			X = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
			Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
			aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
			ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
			ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
			ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = W + (X + (Y + (Z + (aa + (ab + (ac + ad))))))
			ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
			af = *(*int32)(unsafe.Add(a, uint32(b)+20))
			ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
			ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
			ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
			aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
			ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
			al = *(*int32)(unsafe.Add(a, uint32(b)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + (af + (ag + (ah + (ai + (aj + (ak + al))))))
			am = *(*int32)(unsafe.Add(a, uint32(b)+32))
			an = *(*int32)(unsafe.Add(a, uint32(b)+36))
			ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
			ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
			aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
			ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
			as = *(*int32)(unsafe.Add(a, uint32(b)+56))
			at = *(*int32)(unsafe.Add(a, uint32(b)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = am + (an + (ao + (ap + (aq + (ar + (as + at))))))
		}
		if uint32(l1) < uint32(h) {
			e = l1
		} else {
			e = h
		}
		if e == 0 {
		} else {
			p = e << 2
			if p == 0 {
			} else {
				base.MemoryCopy(m, l2, c, p)
			}
		}
		if uint32(l1) <= uint32(h) {
			i = g
		} else {
			l = (l1 - e) & 7
			if l != 0 {
				n = l2 + e<<2
				q = l
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					*(*int32)(unsafe.Add(a, uint32(n))) = 32768
					r = q - 1
					if r != 0 {
						n = n + 4
						q = r
						continue
					}
					break
					break
				}
				o = e + l
			} else {
				o = e
			}
			if 4294967288 < uint32(e-l1) {
				i = g
			} else {
				f = l2 + o<<2
				s = l1 - o
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					j = 140737488388096
					*(*int64)(unsafe.Add(a, uint32(f))) = j
					*(*int64)(unsafe.Add(a, uint32(f+24))) = j
					*(*int64)(unsafe.Add(a, uint32(f+16))) = j
					t = 8
					*(*int64)(unsafe.Add(a, uint32(f+t))) = j
					u = s - t
					if u != 0 {
						f = f + 32
						s = u
						continue
					}
					break
					break
				}
				i = g
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return i
}
func Fn13961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, aN, v, f, P, Q, aO, h, aP, aQ, R, S, j, aR, T int32
	var U, w, x, V, y, k, W, aS, aT, X, Y, z, Z, aa, A, ab int32
	var aU, aV, aW, ac, i, ad, ae, B, aX, aY, C, g, aZ, af, a0, a1 int32
	var a2, ag, a3, a4, D, ah, E, F, ai, l, a5, d, n, a6, G, H int32
	var aj, I, ak, al, J, o, a7, K, L, am, N, an, ao, a8, ap, aq int32
	var a9, ar, ba, bb, as, at int32
	var p, au, av, aw, bc, ax, ay, bd, O, be, az, q, r, s, bf, aA int64
	var bg, aB, bh, aC, aD, t, aE, aF, aG, aH, bi, aI, u, aJ, aK, aL int64
	var aM, bj int64
	_, _, _ = aR, a6, a7
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = aN + l1<<4
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	P = 32
	Q = 6
	aO = int32(uint32(f+P) >> (uint(Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aO)
	h = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aP = int32(uint32(h+P) >> (uint(Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aQ&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 281474976776192
	aS = int32(*(*int16)(unsafe.Add(a, uint32(v))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS << 6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+760))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+3076))
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	if z == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if Z == 0 {
		goto g
	}
	aa = z + 20
	A = aa
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m.StepsLeft = b - 1
	aW = Fn23706(m, aV, 8539426)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto i
	}
	ac = A + 4
	if uint32(ac) < uint32(aa+Z<<2) {
		A = ac
		goto h
	}
	i = 0
b:
	ad = 0
	if base.B2i32(i == ad)|base.B2i32(Y == ad) != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ae == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = m.T0[ae].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if B == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(aY)+760))
	g = *(*int32)(unsafe.Add(a, uint32(C)+1436))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32))(m, a0, a1, a2, ag, ag)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+2020))
	if D == 0 {
		goto a
	}
	ah = D << 2
	E = af + ah
	F = C + ah + 2020
	ai = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	d = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	if d != g {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = l
	aq = a8
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = 0
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32, int32))(m, a9, ap, aq, ar, ar)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	as = 4
	at = ai - 1
	if at != 0 {
		E = E - as
		F = F - as
		ai = at
		goto j
	}
a:
	m.StepsLeft = b
	return 0
d:
	p = int64(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if p == 0 {
		goto m
	}
	j = 0
	au = int64(uint64(p) >> 1)
	av = base.I64_extend_i32_s(f)
	aR = base.B2i32(f < j)
	if f < j {
		goto n
	}
	aw = av
o:
	bc = base.I64_div_u_s(au|aw<<16, p)
	T = base.I32_wrap_i64(bc)
	if f < j {
		goto p
	}
	U = T
q:
	ax = base.I64_extend_i32_s(h)
	if h < 0 {
		goto r
	}
	ay = ax
s:
	bd = base.I64_div_u_s(au|ay<<16, p)
	w = U
	x = base.I32_wrap_i64(bd)
	V = int32(uint32(h) >> 31)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if V != 0 {
		goto u
	}
	y = x
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	O = base.I64_extend_i32_s(y)
	be = int64(*(*int16)(unsafe.Add(a, uint32(e)+72)))
	az = O * be
	q = 63
	r = 32768
	s = 16
	k = -64
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(az+az>>(uint(q)%64)+r)>>(uint(s)%64))) & k
	bf = int64(*(*int16)(unsafe.Add(a, uint32(e)+70)))
	aA = bf * O
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (base.I32_wrap_i64(int64(uint64(aA+aA>>(uint(q)%64)+r)>>(uint(s)%64))) + 63) & k
	bg = int64(*(*int16)(unsafe.Add(a, uint32(e)+74)))
	aB = bg * O
	W = 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = (base.I32_wrap_i64(int64(uint64(aB+aB>>(uint(q)%64)+r)>>(uint(s)%64))) + W) & k
	bh = int64(*(*int16)(unsafe.Add(a, uint32(e)+76)))
	aC = bh * base.I64_extend_i32_s(w)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (base.I32_wrap_i64(int64(uint64(aC+aC>>(uint(q)%64)+r)>>(uint(s)%64))) + W) & k
	goto e
m:
	R = 2147483647
	if f < 0 {
		goto w
	}
	S = R
x:
	w = S
	x = R
	V = int32(uint32(h) >> 31)
	goto t
w:
	S = -2147483647
	goto x
n:
	aw = 0 - av
	goto o
p:
	U = j - T
	goto q
r:
	ay = 0 - ax
	goto s
u:
	y = 0 - x
	goto v
f:
	i = 0
	goto b
g:
	i = 0
	goto b
i:
	i = ab
	goto b
c:
	m.StepsLeft = b
	return 0
k:
	n = 0
	aD = base.I64_extend_i32_s(d)
	a6 = base.B2i32(d < n)
	if d < n {
		goto y
	}
	t = aD
z:
	if t == 0 {
		goto A
	}
	aE = base.I64_extend_i32_s(g)
	if g < 0 {
		goto B
	}
	aF = aE
C:
	aG = base.I64_extend_i32_s(l)
	if l < 0 {
		goto D
	}
	aH = aG
E:
	bi = base.I64_div_u_s(aF*aH+int64(uint64(t)>>1), t)
	G = base.I32_wrap_i64(bi)
F:
	H = 0
	aj = l>>31 | 1
	if g < H {
		goto G
	}
	I = aj
H:
	if d < n {
		goto I
	}
	ak = I
J:
	if ak < 0 {
		goto K
	}
	al = G
L:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 0
	aI = base.I64_extend_i32_s(d)
	a7 = base.B2i32(d < o)
	if d < o {
		goto M
	}
	u = aI
N:
	if u == 0 {
		goto O
	}
	aJ = base.I64_extend_i32_s(g)
	if g < 0 {
		goto P
	}
	aK = aJ
Q:
	aL = base.I64_extend_i32_s(J)
	if J < 0 {
		goto R
	}
	aM = aL
S:
	bj = base.I64_div_u_s(aK*aM+int64(uint64(u)>>1), u)
	K = base.I32_wrap_i64(bj)
T:
	L = 0
	am = J>>31 | 1
	if g < L {
		goto U
	}
	N = am
V:
	if d < o {
		goto W
	}
	an = N
X:
	if an < 0 {
		goto Y
	}
	ao = K
Z:
	ap = al
	aq = ao
	goto l
y:
	t = 0 - aD
	goto z
A:
	G = 2147483647
	goto F
B:
	aF = 0 - aE
	goto C
D:
	aH = 0 - aG
	goto E
G:
	I = H - aj
	goto H
I:
	ak = H - I
	goto J
K:
	al = n - G
	goto L
M:
	u = 0 - aI
	goto N
O:
	K = 2147483647
	goto T
P:
	aK = 0 - aJ
	goto Q
R:
	aM = 0 - aL
	goto S
U:
	N = L - am
	goto V
W:
	an = L - N
	goto X
Y:
	ao = o - K
	goto Z
}
func Fn14069(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var av, b, aw, ax, ay, f, Q, c, w, x, az, y, R, z, A, aA int32
	var B, S, C, D, aB, E, T, F, G, aC, H, U, I, J, aD, K int32
	var V, aE, L, W, aF, e, N, g, h, X, i, Y, j, Z, k, aa int32
	var O, l, n, o, p, q, ab, ac, ad, ae, af, P, aG, aH int32
	var ag, r, ah, ai, aI, aj, s, ak, al, aJ, am, t, an, ao, aK, ap int64
	var u, aq, ar, aL, as, v, at, au, aM, aN int64
	av = m.G0
	b = av - 32
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = d - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 6, b, 0)
	a = m.M
	d = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		m.StepsLeft = d
		return
	}
	if ax <= 5 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
		} else {
			Q = f >> 31
			c = f ^ Q - Q
			if c != 65536 {
				w = *(*int32)(unsafe.Add(a, uint32(b)))
				x = 0
				ag = base.I64_extend_i32_s(c)
				az = base.B2i32(c < x)
				if c < x {
					r = 0 - ag
				} else {
					r = ag
				}
				if r == 0 {
					y = 2147483647
				} else {
					ah = base.I64_extend_i32_s(w)
					if w < 0 {
						ai = 0 - ah
					} else {
						ai = ah
					}
					aI = base.I64_div_u_s(ai<<16+int64(uint64(r)>>1), r)
					y = base.I32_wrap_i64(aI)
				}
				if base.B2i32(w < 0)^az != 0 {
					R = x - y
				} else {
					R = y
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = R
				z = *(*int32)(unsafe.Add(a, uint32(b)+4))
				A = 0
				aj = base.I64_extend_i32_s(c)
				aA = base.B2i32(c < A)
				if c < A {
					s = 0 - aj
				} else {
					s = aj
				}
				if s == 0 {
					B = 2147483647
				} else {
					ak = base.I64_extend_i32_s(z)
					if z < 0 {
						al = 0 - ak
					} else {
						al = ak
					}
					aJ = base.I64_div_u_s(al<<16+int64(uint64(s)>>1), s)
					B = base.I32_wrap_i64(aJ)
				}
				if base.B2i32(z < 0)^aA != 0 {
					S = A - B
				} else {
					S = B
				}
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
				C = *(*int32)(unsafe.Add(a, uint32(b)+8))
				D = 0
				am = base.I64_extend_i32_s(c)
				aB = base.B2i32(c < D)
				if c < D {
					t = 0 - am
				} else {
					t = am
				}
				if t == 0 {
					E = 2147483647
				} else {
					an = base.I64_extend_i32_s(C)
					if C < 0 {
						ao = 0 - an
					} else {
						ao = an
					}
					aK = base.I64_div_u_s(ao<<16+int64(uint64(t)>>1), t)
					E = base.I32_wrap_i64(aK)
				}
				if base.B2i32(C < 0)^aB != 0 {
					T = D - E
				} else {
					T = E
				}
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
				F = *(*int32)(unsafe.Add(a, uint32(b)+16))
				G = 0
				ap = base.I64_extend_i32_s(c)
				aC = base.B2i32(c < G)
				if c < G {
					u = 0 - ap
				} else {
					u = ap
				}
				if u == 0 {
					H = 2147483647
				} else {
					aq = base.I64_extend_i32_s(F)
					if F < 0 {
						ar = 0 - aq
					} else {
						ar = aq
					}
					aL = base.I64_div_u_s(ar<<16+int64(uint64(u)>>1), u)
					H = base.I32_wrap_i64(aL)
				}
				if base.B2i32(F < 0)^aC != 0 {
					U = G - H
				} else {
					U = H
				}
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
				I = *(*int32)(unsafe.Add(a, uint32(b)+20))
				J = 0
				as = base.I64_extend_i32_s(c)
				aD = base.B2i32(c < J)
				if c < J {
					v = 0 - as
				} else {
					v = as
				}
				if v == 0 {
					K = 2147483647
				} else {
					at = base.I64_extend_i32_s(I)
					if I < 0 {
						au = 0 - at
					} else {
						au = at
					}
					aM = base.I64_div_u_s(au<<16+int64(uint64(v)>>1), v)
					K = base.I32_wrap_i64(aM)
				}
				if base.B2i32(I < 0)^aD != 0 {
					V = J - K
				} else {
					V = K
				}
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
				aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if aE < 0 {
					L = -65536
				} else {
					L = 65536
				}
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
				W = L
			} else {
				W = f
			}
			aF = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l0)+440)) = aF
			*(*int32)(unsafe.Add(a, uint32(l0)+452)) = W
			aN = *(*int64)(unsafe.Add(a, uint32(b)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+444)) = base.I64_rotl(aN, int64(32))
			e = l0 + 440
			N = 0
			if e == N {
				P = N
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(e)+8))
				h = 31
				X = g >> (uint(h) % 32)
				i = *(*int32)(unsafe.Add(a, uint32(e)+4))
				Y = i >> (uint(h) % 32)
				j = *(*int32)(unsafe.Add(a, uint32(e)))
				Z = j >> (uint(h) % 32)
				k = *(*int32)(unsafe.Add(a, uint32(e)+12))
				aa = k >> (uint(h) % 32)
				O = g ^ X - X | (i ^ Y - Y | (j ^ Z - Z)) | (k ^ aa - aa)
				if O <= 0 {
					P = N
				} else {
					if 32768 <= uint32(O) {
						l = 17 - base.I32_clz(O)
						n = k >> (uint(l) % 32)
						o = g >> (uint(l) % 32)
						p = i >> (uint(l) % 32)
						q = j >> (uint(l) % 32)
					} else {
						n = k
						o = g
						p = i
						q = j
					}
					ab = 0
					ac = o * p
					ad = n * q
					ae = ad - ac
					if ae < ab {
						af = ab - (ac + ad)
					} else {
						af = ae
					}
					P = base.B2i32(uint32(int32(uint32(o*o+n*n+p*p+q*q)>>5)) < uint32(af))
				}
			}
			if P == 0 {
				*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
			} else {
				aG = int32(*(*int16)(unsafe.Add(a, uint32(b)+18)))
				*(*int32)(unsafe.Add(a, uint32(l0)+456)) = aG
				aH = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
				*(*int32)(unsafe.Add(a, uint32(l0)+460)) = aH
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = d
	return
}
func Fn14165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, c, r, e, s, t, u, i, v, j, w, k, x, y, z int32
	var l, f, A, B, C, n, D, d, E, F, G, o, p, H, I, J int32
	var g int32
	h = 3
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q != h {
		goto c
	}
d:
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		g = h
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if r != 0 {
		goto e
	}
f:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = z + 1
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+58)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(C) < uint32(A+B+1) {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if E != 0 {
		goto j
	}
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	J = I + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(J)
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= uint32(s+t) {
		goto l
	}
m:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if j == 0 {
		l = 1
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	y = x - k
	*(*uint16)(unsafe.Add(a, uint32(w+j<<(uint(k)%32)-2))) = uint16(y)
	goto f
l:
	m.StepsLeft = b - 1
	i = Fn13628(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if i != 0 {
		g = i
		goto a
	}
	goto m
b:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	n = Fn13628(m, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if n != 0 {
		g = n
		goto a
	}
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	p = G + o<<3
	*(*int32)(unsafe.Add(a, uint32(p))) = (l1 + l1>>31 + 32768) & -65536 >> 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = (l2 + l2>>31 + 32768) & -65536 >> 16
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(F+o))) = uint8(H)
	goto k
}
func Fn14173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, d, w, k, x, y, g, l, z, c, h, n, i, o int32
	var p, q, A, r, B, C, D, E, s, F, t, e, u, v, G, H int32
	var I, J int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if b == f {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 2 <= uint32(d) {
		goto d
	}
	if d != 0 {
		g = f
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	c = y
	h = f
	n = 1
e:
	i = c & 65535
	if uint32(i) < 2 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = 3
	q = o + h<<(uint(p)%32)
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	r = o + i<<(uint(p)%32)
	B = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if A != B {
		e = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if C != D {
		e = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+i-s))))
	if F != s {
		e = c
		goto b
	}
	t = c - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(t)
	e = t
b:
	if n != 0 {
		goto a
	}
	u = e&65535 - 1
	if h == u {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint16)(unsafe.Add(a, uint32(I+d<<1-2))) = uint16(u)
a:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(J)
	return
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if g != l {
		c = l
		h = g
		n = f
		goto e
	}
	z = d - 1
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(z)
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w+d<<(uint(k)%32)-4))))
	g = x + k
	goto c
f:
	v = 1
	G = e - v
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(G)
	H = d - v
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
	goto a
}
func Fn14252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, B, c, d, l, n, e, o, i, j, p, q, C, f, r, s int32
	var g, t, u, D, E, v, F, h, w, G, H, I, x, J, y, z int32
	var A int32
	k = 0
	B = m.G0
	c = B - 128
	m.G0 = c
	if k < l2 {
		goto b
	}
c:
	m.G0 = c + 128
	m.StepsLeft = a
	return
b:
	d = l2
	l = k
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 16
	if uint32(n) <= uint32(d) {
		goto e
	}
	e = d
f:
	o = e << 1
	i = c
	j = l3
	p = o
	q = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	f = C + q
	*(*int32)(unsafe.Add(b, uint32(i))) = (f + f>>31 + 32768) & -65536 >> 16
	r = 4
	s = p - 1
	if s != 0 {
		i = i + r
		j = j + r
		p = s
		q = f
		goto g
	}
	g = c
	t = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = g + 4
	D = *(*int32)(unsafe.Add(b, uint32(u)))
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(u))) = D - E
	v = t + 2
	if uint32(v) < uint32(o) {
		g = g + 8
		t = v
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if F != 0 {
		goto a
	}
	h = c
	w = e + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	H = *(*int32)(unsafe.Add(b, uint32(h+4)))
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	x = Fn14261(m, l0+base.B2i32(l1 != 0)*36+16, G, H, I, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto j
	}
	if x != 0 {
		goto k
	}
	y = 1
	z = w - y
	if y < z {
		h = h + 8
		w = z
		goto i
	}
a:
	A = d - e
	if 0 < A {
		d = A
		l = f
		goto d
	}
	goto c
e:
	e = n
	goto f
j:
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = x
	goto a
}
func Fn14354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, c, n, L, o, N, p, O, P, g, q, r, s, t, Q int32
	var R, h, u, v, w, x, e, S, T, U, y, i, V, W, z, X int32
	var j, A, Y, k, B, C, D, E, Z, aa, l, F, G, H, I, ab int32
	var J, ac, d, ad, ae int32
	f = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	o = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1734439792, l1, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if o != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn13705(m, l1, 4)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if p != 0 {
		d = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(g+1) < uint32(P) {
		goto c
	}
	s = 0
	t = g
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t
	Q = s & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+612)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(h+1) < uint32(R) {
		goto e
	}
	w = 0
	x = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = x
	e = w & 65535
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	if 2 <= uint32(T) {
		goto g
	}
	y = 0
	m.StepsLeft = b - 1
	i = Fn13680(m, n, 4, y, e, y, c+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != 0 {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn13705(m, l1, e<<2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z != 0 {
		d = i
		goto b
	}
	if e != 0 {
		goto h
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(l0)+614)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = i
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = b - 1
	Fn13624(m, n, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.G0 = c + 16
		m.StepsLeft = b
		return ae
	}
a:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	r = 8
	s = q<<(uint(r)%32) | int32(uint32(q)>>(uint(r)%32))
	t = g + 2
	goto d
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	v = 8
	w = u<<(uint(v)%32) | int32(uint32(u)>>(uint(v)%32))
	x = h + 2
	goto f
g:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+614)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	d = f
	goto b
h:
	j = i
	A = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(k+1) < uint32(Y) {
		goto k
	}
	D = 0
	E = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = E
	Z = D & 65535
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(l+1) < uint32(aa) {
		goto m
	}
	H = 0
	I = l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = I
	ab = H & 65535
	*(*uint16)(unsafe.Add(a, uint32(j+2))) = uint16(ab)
	J = A - 1
	if J != 0 {
		j = j + 4
		A = J
		goto j
	}
	goto i
k:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	C = 8
	D = B<<(uint(C)%32) | int32(uint32(B)>>(uint(C)%32))
	E = k + 2
	goto l
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	G = 8
	H = F<<(uint(G)%32) | int32(uint32(F)>>(uint(G)%32))
	I = l + 2
	goto n
}
func Fn14469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32) int32 {
	a := m.M
	var B, b, e, f, g, h, i, j, c, C, d, D, k, E, F, l int32
	var G, H, n, I, J, o, p, q, r, s, t, u, v, w, x, y int32
	var z int32
	var A float32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	if B != 0 {
		b = 255
		e = 24
		f = 127
		g = 8
		h = 16
		o = int32(uint32(l2)>>(uint(h)%32)) & b
		p = l2 & b
		q = l1 & b
		r = int32(uint32(l1)>>(uint(g)%32)) & b
		s = int32(uint32(l2)>>(uint(e)%32)) & f
		t = int32(uint32(l1)>>(uint(e)%32)) & f
		u = int32(uint32(l2)>>(uint(g)%32)) & b
		v = int32(uint32(l1)>>(uint(h)%32)) & b
	} else {
		i = l0 + 6200
		j = 2
		c = l2 << (uint(j) % 32)
		C = *(*int32)(unsafe.Add(a, uint32(i+c)))
		d = l1 << (uint(j) % 32)
		D = *(*int32)(unsafe.Add(a, uint32(i+d)))
		k = l0 + 2064
		E = *(*int32)(unsafe.Add(a, uint32(k+c)))
		F = *(*int32)(unsafe.Add(a, uint32(d+k)))
		l = l0 + 1040
		G = *(*int32)(unsafe.Add(a, uint32(l+c)))
		H = *(*int32)(unsafe.Add(a, uint32(d+l)))
		n = l0 + 16
		I = *(*int32)(unsafe.Add(a, uint32(n+c)))
		J = *(*int32)(unsafe.Add(a, uint32(n+d)))
		o = I
		p = E
		q = F
		r = H
		s = C
		t = D
		u = G
		v = J
	}
	A = base.F32_div(l3, float32(100))
	w = r - u
	x = v - o
	y = q - p
	z = (t - s) << 1
	return base.B2i32(w*w+x*x+y*y+z*z <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(A, A), float32(260100))))
}
func Fn14664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, f, g, p, h, i, q, j, r, s, d, t, u, v, w int32
	var k, l, x, e, y, z, A, B, C, D, E, F, n int32
	var G int64
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if f&4 != 0 {
		goto d
	}
e:
	g = b + 9
	m.StepsLeft = c - 1
	Fn14620(m, l0, g, 7)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if q&32 != 0 {
		goto f
	}
	j = base.B2i32(h&2048 == 0)
g:
	if j == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	s = Fn2139(m, r, g, 7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
h:
	d = 0
	m.StepsLeft = c - 1
	t = Fn14627(m, l0, d, d)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto i
	}
	n = d
j:
	m.G0 = b + 16
	m.StepsLeft = c
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = f | 8
	goto e
b:
	m.StepsLeft = c
	return 0
f:
	j = base.B2i32(h&i != i)
	goto g
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(b)+2)) = w
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+9)))
	l = 8
	x = k<<(uint(l)%32) | int32(uint32(k)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(x)
	e = 0
	if base.B2i32(b == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if y&2 != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((z-13)&255) < 244 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((A-32)&255) < 225 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 23 < uint32(B) {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 59 < uint32(C) {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32(D) < 61 {
		goto k
	}
a:
	m.StepsLeft = c - 1
	Fn14574(m, l0, 8663446)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	n = 3
	goto j
k:
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+100)) = G
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F | 512
	goto c
}
func Fn14668(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_ = v
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn14676(m, b, 0)
	a = m.M
	c = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn14676(m, b, l1)
	a = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = c - 1
	Fn14691(m, b)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+764))
	m.StepsLeft = c - 1
	Fn14566(m, b, g)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+836))
	m.StepsLeft = c - 1
	Fn14566(m, b, i)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+820))
	m.StepsLeft = c - 1
	Fn14566(m, b, k)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+664))
	m.StepsLeft = c - 1
	Fn14566(m, b, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+668))
	m.StepsLeft = c - 1
	Fn14566(m, b, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+420))
	m.StepsLeft = c - 1
	Fn14566(m, b, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+580))
	m.StepsLeft = c - 1
	Fn14566(m, b, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	m.StepsLeft = c - 1
	v = Fn2146(m, b+232)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+620))
	m.StepsLeft = c - 1
	Fn14566(m, b, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+804))
	m.StepsLeft = c - 1
	Fn14566(m, b, z)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+728))
	m.StepsLeft = c - 1
	Fn14566(m, b, B)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+740))
	m.StepsLeft = c - 1
	Fn14566(m, b, D)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 0
	m.StepsLeft = c - 1
	Fn14565(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn14806(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, w, c, x, y, k, l, n, h, d, e, o, z, A, p, B int32
	var f, C, q, D, r, s, g, i, t, E, u, F, v, G int32
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	if w != 0 {
		c = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if x <= c {
				break
			}
			y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
			k = 2
			l = *(*int32)(unsafe.Add(a, uint32(y+c<<(uint(k)%32))))
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			h = 0
			d = l
			e = l + n<<(uint(k)%32) - 4
			o = n
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h < o>>1 {
					z = *(*int32)(unsafe.Add(a, uint32(d)))
					A = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(d))) = A
					*(*int32)(unsafe.Add(a, uint32(e))) = z
					p = 4
					B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					h = h + 1
					d = d + p
					e = e - p
					o = B
					continue
				}
				break
				break
			}
			c = c + 1
			continue
			break
		}
	} else {
		f = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if C <= f {
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			D = *(*int32)(unsafe.Add(a, uint32(l0)))
			r = *(*int32)(unsafe.Add(a, uint32(D+f<<2)))
			s = q
			g = 0
			i = q - 1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g < s>>1 {
					t = g + r
					E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
					u = i + r
					F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
					*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(F)
					*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(E)
					v = 1
					G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					s = G
					g = g + v
					i = i - v
					continue
				}
				break
				break
			}
			f = f + 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn14812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, B, b, C, o, D, E, F, f, p, h, G, H, I, i, J int32
	var q, K, c, j, L, r, N, O, P, Q, s, k, t, u, v, w int32
	var x, g, y, R, S, T, U, V, z, l, W, A, e int32
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = int32(uint32(C+7) >> 3)
	m.StepsLeft = d - 1
	D = Fn14562(m, b+12, o, l0)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != o {
		goto f
	}
	f = -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 11 < uint32(p) {
		e = f
		goto a
	}
	h = int32(1) << (uint(p) % 32)
	if h&514 == 0 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = H - I
	if i < 0 {
		e = f
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J <= i {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if q == 0 {
		e = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(q+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
c:
	e = 1
a:
	m.G0 = b + 16
	m.StepsLeft = d
	return e
b:
	m.StepsLeft = d
	return 0
f:
	m.StepsLeft = d - 1
	Fn14472(m, 9041013, 0)
	a = m.M
	d = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = -1
	goto a
h:
	c = b + 12
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	r = b + 8
	if 2 <= uint32(j-15) {
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	t = 31
	u = base.I32_div_u_s(int32(uint32(k)>>2)&t*255, t)
	if L != 0 {
		goto j
	}
	x = u << 16
k:
	g = 31
	y = 255
	R = base.I32_div_u_s(int32(uint32(s|k<<8)>>5)&g*y, g)
	S = base.I32_div_u_s(s&g*y, g)
	l = x + R<<8 + S
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto c
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(A)
	e = A
	goto a
g:
	if h&1028 != 0 {
		goto h
	}
	if h&2056 == 0 {
		e = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G * 65793
	goto c
e:
	l = z
	goto d
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	z = T | (U<<8 | V<<16)
	goto e
i:
	if j == 24 {
		goto l
	}
	if j != 32 {
		z = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	l = N | ((O^-1)&254<<23 | P<<16 | Q<<8)
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	v = 0
	if v <= base.I32_extend8_s(k) {
		goto m
	}
	w = v
n:
	x = u<<16 + w
	goto k
m:
	w = 2130706432
	goto n
}
func Fn14839(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, u, g, v, d, w, x, h, y, z, e, A, B, i int32
	var C, D, j, k, l, n, o, p, E, q, F, r, G, s, H, I int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	y = Fn715(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = a - 1
	C = Fn715(m, e, c+8, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = e
	k = i
f:
	l = j
	n = k
	o = 9
i:
	p = 0
	m.StepsLeft = a - 1
	Fn691(m, o, n, p, p, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(q-2147483647) <= 2147483649 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(r-2147483647) <= 2147483649 {
		goto k
	}
	m.StepsLeft = a - 1
	s = Fn14476(m, q, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn14825(m, l1, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	g = 2
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	goto c
j:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8959317, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn698(m, 2, 8959317, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn14844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, e, G, t, H, f, c, I, J, g, K, u, v, p, q int32
	var w, x, L, N, y, h, z, i, A, O, r, B, s, P, C, D int32
	var Q, R, S, j, k, l, n, o, T, U, E, V, W int32
	d = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto f
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	r = c
h:
	B = 1
	if r != 0 {
		goto i
	}
	j = B
	k = 18
	l = f
	n = d
	o = 9
a:
	m.StepsLeft = b - 1
	Fn691(m, o, j, n, k, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(V-40)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139]))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = U
	goto e
f:
	t = 2
	m.StepsLeft = b - 1
	Fn690(m, t, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		j = 0
		k = d
		l = d
		n = d
		o = 1
		goto a
	}
d:
	m.StepsLeft = b
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = B
	k = 0
	l = f
	n = S + 16
	o = 3
	goto a
b:
	s = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto l
	}
	D = 2
	m.StepsLeft = b - 1
	Q = Fn715(m, s, e+12, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto k
	}
	j = D
	k = 0
	l = s
	n = d
	o = 9
	goto a
g:
	if c == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g == c {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto m
	}
	y = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == c)
	if h == c {
		i = z
		goto c
	}
	if h != 0 {
		y = h
		goto n
	}
	i = z
c:
	A = i
o:
	if A != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[138]))
	r = O
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto p
	}
	v = u + 1
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = v - 1
	w = 0
	x = base.B2i32(q != w)
	if q == w {
		i = x
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+288))
	N = *(*int32)(unsafe.Add(a, uint32(L+p)))
	if N != c {
		v = q
		p = p + 4
		goto q
	}
	i = x
	goto c
p:
	A = 0
	goto o
l:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = C
	goto e
}
func Fn14849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, e, G, t, H, f, c, I, J, g, K, u, v, p, q int32
	var w, x, L, N, y, h, z, i, A, O, r, B, s, P, C, D int32
	var Q, R, S, j, k, l, n, o, T, U, E, V, W int32
	d = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto f
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	r = c
h:
	B = 1
	if r != 0 {
		goto i
	}
	j = B
	k = 18
	l = f
	n = d
	o = 9
a:
	m.StepsLeft = b - 1
	Fn691(m, o, j, n, k, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(V-40)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140]))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = U
	goto e
f:
	t = 2
	m.StepsLeft = b - 1
	Fn690(m, t, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		j = 0
		k = d
		l = d
		n = d
		o = 1
		goto a
	}
d:
	m.StepsLeft = b
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = B
	k = 0
	l = f
	n = S + 16
	o = 3
	goto a
b:
	s = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto l
	}
	D = 2
	m.StepsLeft = b - 1
	Q = Fn715(m, s, e+12, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto k
	}
	j = D
	k = 0
	l = s
	n = d
	o = 9
	goto a
g:
	if c == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g == c {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto m
	}
	y = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == c)
	if h == c {
		i = z
		goto c
	}
	if h != 0 {
		y = h
		goto n
	}
	i = z
c:
	A = i
o:
	if A != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[138]))
	r = O
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto p
	}
	v = u + 1
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = v - 1
	w = 0
	x = base.B2i32(q != w)
	if q == w {
		i = x
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+288))
	N = *(*int32)(unsafe.Add(a, uint32(L+p)))
	if N != c {
		v = q
		p = p + 4
		goto q
	}
	i = x
	goto c
p:
	A = 0
	goto o
l:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	E = C
	goto e
}
func Fn14858(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, u, g, v, d, w, x, h, y, z, e, A, B, i int32
	var C, D, j, k, l, n, o, p, E, q, F, r, G, s, H, I int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	y = Fn715(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = a - 1
	C = Fn715(m, e, c+8, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = e
	k = i
f:
	l = j
	n = k
	o = 9
i:
	p = 0
	m.StepsLeft = a - 1
	Fn691(m, o, n, p, p, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(q-2147483647) <= 2147483649 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(r-2147483647) <= 2147483649 {
		goto k
	}
	m.StepsLeft = a - 1
	s = Fn14475(m, q, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn14825(m, l1, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	g = 2
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	goto c
j:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8959317, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn698(m, 2, 8959317, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn15146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, d, e, k, u, Y, Z, f, aa, ab, ac, c, v, g, h, i int32
	var w, l, x, y, z, n, A, B, C, D, o, p, E, F, G, H int32
	var I, J, K, q, L, N, O, P, Q, R, j, S, T, U, V, ad int32
	var r, s, ae, W, t int32
	_ = aa
	X = m.G0
	d = X - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	e = l3 + l5
	k = e << 2
	if uint32(k) <= 32512 {
		goto e
	}
	m.StepsLeft = a - 1
	Y = Fn14981(m, d+12, k)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
f:
	m.StepsLeft = a - 1
	aa = Fn15015(m, f, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = base.B2i32(l1 < e)
	c = e - ac
	if c == 0 {
		goto b
	}
	v = 0
	if c != 1 {
		goto g
	}
	I = l0
	J = l0
	K = f
	q = v
h:
	L = *(*int32)(unsafe.Add(b, uint32(J)))
	N = *(*int32)(unsafe.Add(b, uint32(K)))
	O = L - N
	*(*int32)(unsafe.Add(b, uint32(I))) = O - q
	P = base.B2i32(uint32(L) < uint32(N)) | base.B2i32(uint32(O) < uint32(q))
i:
	if P == 0 {
		goto b
	}
	if l1 < e {
		goto j
	}
	Q = 0
k:
	if l1 < c {
		goto l
	}
	R = l1
m:
	j = l0 + c<<2
	S = e + Q + (R ^ -1)
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = S + 1
	if T == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = U - 1
	if U == 0 {
		j = j + 4
		S = T
		goto n
	}
b:
	V = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if V != 0 {
		goto o
	}
c:
	if l1 <= l3 {
		t = l1
		goto d
	}
	r = l1
	s = l1<<2 + l0 - 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(s)))
	if ae != 0 {
		t = r
		goto d
	}
	W = r - 1
	if l3 < W {
		r = W
		s = s - 4
		goto p
	}
	t = l3
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return t
e:
	u = d - (k+15)&-16
	m.G0 = u
	f = u
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	g = l0
	h = l0
	i = f
	w = c & -2
	l = v
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	y = *(*int32)(unsafe.Add(b, uint32(i)))
	z = x - y
	*(*int32)(unsafe.Add(b, uint32(g))) = z - l
	n = 4
	A = *(*int32)(unsafe.Add(b, uint32(h+n)))
	B = *(*int32)(unsafe.Add(b, uint32(i+n)))
	C = A - B
	D = base.B2i32(uint32(x) < uint32(y)) | base.B2i32(uint32(z) < uint32(l))
	*(*int32)(unsafe.Add(b, uint32(g+n))) = C - D
	o = base.B2i32(uint32(A) < uint32(B)) | base.B2i32(uint32(C) < uint32(D))
	p = 8
	E = g + p
	F = i + p
	G = h + p
	H = w - 2
	if H != 0 {
		g = E
		h = G
		i = F
		w = H
		l = o
		goto q
	}
	if c&1 == 0 {
		P = o
		goto i
	}
	I = E
	J = G
	K = F
	q = o
	goto h
j:
	Q = -1
	goto k
l:
	R = c
	goto m
o:
	m.StepsLeft = a - 1
	Fn14982(m, V)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, k, A, B, l, C, n, o, D, p, g, E, F, G, H int32
	var q, e, I, J, K, r, L, s, t, N, u, h, O, P, Q, R int32
	var v, f, S, w, T, U, x, V, W, i, X, Y, y, Z, aa, j int32
	var ab, ac, ad, ae, d int32
	_, _ = V, Z
	z = m.G0
	c = z - 32
	m.G0 = c
	k = 1
	m.StepsLeft = b - 1
	A = Fn15216(m, l2, c+28, k, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	J = Fn15216(m, l3, c+24, 2, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto i
	}
	if l0 == 9692 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l0 != 9693 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if X != 0 {
		j = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	y = 0
	m.StepsLeft = b - 1
	Z = Fn545(m, Y, y, 8561581, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
h:
	l = -1
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	if C != 0 {
		d = l
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if n == 10 {
		goto k
	}
	p = l2
	g = n
l:
	switch g {
	case 0:
		q = 8615200
		goto f
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	H = Fn686(m, g)
	a = m.M
	b = m.StepsLeft
	e = H
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn4523(m, 8594959, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = l
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	g = D
	goto l
f:
	e = q
	goto d
n:
	q = 8660671
	goto f
m:
	e = 8674610
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = G + 16
	goto d
i:
	r = -1
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	if L != 0 {
		d = r
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if s == 10 {
		goto p
	}
	u = l3
	h = s
q:
	switch h {
	case 0:
		v = 8615200
		goto g
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	R = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	f = R
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4523(m, 8594959, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = r
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	h = N
	goto q
g:
	f = v
	goto e
s:
	v = 8660671
	goto g
r:
	f = 8674610
	goto e
t:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = Q + 16
	goto e
c:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	m.T0[l0].(func(*base.Module, int32, int32, int32))(m, ac, ad, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = 0
	goto b
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T != 0 {
		j = w
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[47]))
	x = 0
	m.StepsLeft = b - 1
	V = Fn545(m, U, x, 8561596, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = -1
	goto b
}
func Fn15302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var k, s, a, l, t, b, e, f, g, n, c, h, i, o, j, p int32
	var q, r, u int32
	_ = t
	k = l0 + l2&-8
	s = *(*int32)(unsafe.Add(d, uint32(k)))
	a = l2 & 7
	l = a << 3
	t = base.B2i32(uint32(a) < 4)
	if uint32(a) < 4 {
		b = l1 << (uint(l) % 32)
	} else {
		b = 0
	}
	e = (int32(uint32(b)>>1)^b)&572662306*3 ^ b
	f = (int32(uint32(e)>>2)^e)&202116108*5 ^ e
	g = (int32(uint32(f)>>4)^f)&15728880*17 ^ f
	n = (int32(uint32(g)>>8)^g)&65280*257 ^ g
	if uint32(a) < 4 {
		c = 0
	} else {
		c = l1 << (uint(l-32) % 32)
	}
	h = (int32(uint32(c)>>1)^c)&572662306*3 ^ c
	i = (int32(uint32(h)>>2)^h)&202116108*5 ^ h
	o = 4
	j = (int32(uint32(i)>>(uint(o)%32))^i)&15728880*17 ^ i
	p = (int32(uint32(j)>>8)^j)&65280*257 ^ j
	q = 16
	*(*int32)(unsafe.Add(d, uint32(k))) = s ^ (n&65535 | p<<(uint(q)%32))
	r = l0 + (l2|o)&-4
	u = *(*int32)(unsafe.Add(d, uint32(r)))
	*(*int32)(unsafe.Add(d, uint32(r))) = u ^ (p&-65536 | int32(uint32(n)>>(uint(q)%32)))
	return
}
func Fn15438(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, n, o, x, y, z, e, f, i, A, p, B, C, D, E int32
	var q, r, F, s, t, G, H, I, c, j, J, K, k, L, N, O int32
	var P, g, h, l, Q, u, R, S, T, U, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	o = 2
	x = int32(uint32(n) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	z = y<<3&56 | n<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(z)
	e = d + 8
	f = l1 + 32
	i = o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto c
	}
	r = 118
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = int32(uint32(F)>>3) & 127
	if uint32(s) < uint32(r) {
		goto d
	}
	t = 246
e:
	m.StepsLeft = b - 1
	Fn15430(m, l1, 11517376, t-s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15430(m, l1, d+6, 10)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = 15
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I + c&j
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J + int32(uint32(c)>>27)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = 31
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = K + int32(uint32(c)>>4)&k
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L + int32(uint32(c)>>9)&j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N + int32(uint32(c)>>13)&k
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + int32(uint32(c)>>18)&j
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P + int32(uint32(c)>>22)&k
	g = l0
	h = l1
	l = 7
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	p = 1
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(E)
	q = 4
	e = e + q
	f = f + q
	i = i - p
	goto b
d:
	t = r
	goto e
a:
	m.StepsLeft = b
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	u = 1
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(U)
	v = 4
	g = g + v
	h = h + v
	l = l - u
	goto f
}
func Fn15648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, D, c, E, g, n, e, F, o, p, h, q, r, s, t int32
	var f, u, v, i, G, w, x, j, y, z, A, k, B, C, H, I int32
	var J int32
	_ = H
	if l2 <= l1 {
		goto c
	}
	l = l2 - l1
	m.StepsLeft = a - 1
	d = Fn15493(m, l<<1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if 0 <= l1 {
		goto d
	}
	e = 0
e:
	if l2 < 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = c >> 5
	if c < 0 {
		goto g
	}
	h = p
h:
	if l2 < h {
		goto i
	}
	q = h
j:
	r = p
	s = o
	t = q
k:
	if c < 0 {
		goto l
	}
	f = r
m:
	if e < f {
		goto n
	}
	u = f
o:
	v = 0
	if v <= e {
		goto p
	}
	i = v
q:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c&2 != 0 {
		goto r
	}
	w = G
s:
	x = i<<1 + w
	if x == d {
		goto b
	}
	j = t - e
	y = f - i
	if j < y {
		goto t
	}
	z = y
u:
	A = 0
	if A <= j {
		goto v
	}
	k = A
w:
	if k <= 0 {
		goto b
	}
	B = k << 1
	if B == 0 {
		goto b
	}
	base.MemoryCopy(m, d, x, B)
b:
	C = 0
	m.StepsLeft = a - 1
	H = Fn15604(m, l0, l3, C, d, C, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15495(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c < 0 {
		goto x
	}
	g = c >> 5
y:
	if l1 < g {
		goto z
	}
	n = g
A:
	e = n
	goto e
x:
	g = E
	goto y
z:
	n = l1
	goto A
f:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = c >> 5
	s = F
	t = 0
	goto k
g:
	h = o
	goto h
i:
	q = l2
	goto j
l:
	f = s
	goto m
n:
	u = e
	goto o
p:
	i = u
	goto q
r:
	w = l0 + 6
	goto s
t:
	z = j
	goto u
v:
	k = z
	goto w
}
func Fn15895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, d, ae, G, H, I, h, J, k, l, K, n, af, ag, L int32
	var o, N, p, q, O, ah, r, s, t, i, u, ai, aj, P, Q, v int32
	var w, x, y, R, z, S, ak, T, al, am, U, f, an, ao, ap, aq int32
	var j, A, ar, as, at, au, B, e, C, D, av, V, E, W, X, aw int32
	var Y, ax, ay, Z, F, aa, az, aA, aB, aC, aD, aE, aF, ab, ac, aG int32
	var c int32
	g = 0
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l6)))
	if g < ae {
		c = g
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O <= 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = O
	t = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(uint32(s+t) >> 1)
	u = *(*int32)(unsafe.Add(a, uint32(ah+i<<2)))
	if 0 <= u {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	P = aj + u&2147483647
l:
	m.StepsLeft = b - 1
	Q = Fn23706(m, l2, P)
	a = m.M
	b = m.StepsLeft
	if Q < 0 {
		goto m
	}
	if Q == 0 {
		x = i
		y = r
		goto d
	}
	v = s
	w = i + 1
n:
	if w < v {
		s = v
		t = w
		goto j
	}
	f = 0
c:
	if f == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+40))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32, int32))(m, d+16, l3, l6)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aq {
		c = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	if j == 0 {
		goto p
	}
	if j <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	A = Fn15493(m, j<<2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if A == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	Fn15495(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	if au <= 0 {
		c = 1
		goto a
	}
	B = A
	e = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = d + 16
	D = 0
	if e < D {
		F = D
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if av <= e {
		F = D
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V != 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+e<<2)))
	Z = ay
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = Z
	F = 1
f:
	if F != 0 {
		goto t
	}
g:
	ab = 1
	ac = e + ab
	aG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ac < aG {
		B = B + 4
		e = ac
		goto q
	}
	c = ab
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+x<<2)))
	U = am
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = U
	f = 1
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I <= 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	k = I
	l = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = k + l
	n = int32(*(*uint16)(unsafe.Add(a, uint32(H+K&-2))))
	if n < J {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = ag + n + (0 - J)
z:
	o = int32(uint32(K) >> 1)
	m.StepsLeft = b - 1
	N = Fn23706(m, l2, L)
	a = m.M
	b = m.StepsLeft
	if N < 0 {
		goto A
	}
	if N == 0 {
		x = o
		y = h
		goto d
	}
	p = k
	q = o + 1
B:
	if q < p {
		k = p
		l = q
		goto x
	}
	f = 0
	goto c
w:
	f = 0
	goto c
y:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = af + n
	goto z
A:
	p = o
	q = l
	goto B
i:
	f = 0
	goto c
k:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = ai + u
	goto l
m:
	v = i
	w = t
	goto n
u:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(R+x<<1))))
	S = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if S <= z {
		goto C
	}
	T = z
D:
	U = T | 1610612736
	goto v
C:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+28))
	T = ak + (z - S)
	goto D
o:
	c = 1
	goto a
b:
	m.StepsLeft = b
	return 0
p:
	c = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	c = g
	goto a
r:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(V+e<<1))))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if X <= E {
		goto E
	}
	Y = E
F:
	Z = Y | 1610612736
	goto s
E:
	aw = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Y = aw + (E - X)
	goto F
t:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l3, d+12, l6)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aD = Fn15950(m, l0+4, aB, l6)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aF {
		c = aa
		goto a
	}
	goto g
	goto g
}
func Fn15912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, G, H, r, I, J, c, K, L, N, O, s, i, j, t, P int32
	var u, k, v, w, Q, x, R, y, S, T, z, A, B, C, l, d int32
	var U, e, D, n, V, o, f, p, E, g, W, F, X, Y, h int32
	_, _ = K, X
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	m.StepsLeft = b - 1
	r = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r == 0 {
		h = q
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		h = q
		goto b
	}
	c = l0 + 4
	m.StepsLeft = b - 1
	K = Fn15613(m, c, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if s < 0 {
		goto d
	}
	i = s >> 5
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j <= i {
		goto f
	}
g:
	if l1 != 0 {
		goto h
	}
i:
	B = 0
	C = 2147483647
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	U = m.G0
	e = U - 16
	m.G0 = e
	if d != 0 {
		goto j
	}
	D = 1
k:
	n = 0
	if base.B2i32(D == n)|base.B2i32(d < n) == n {
		goto l
	}
m:
	m.G0 = e + 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = Y
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
d:
	i = O
	goto e
f:
	t = i + 1
	P = base.I32_div_s(j, int32(2))
	u = P + j
	if u < t {
		goto n
	}
	k = u
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	w = l0 + 68
	if v != w {
		goto p
	}
q:
	m.StepsLeft = b - 1
	x = Fn15493(m, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = x
	if x == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < S {
		h = y
		goto b
	}
	goto g
n:
	k = t
	goto o
p:
	m.StepsLeft = b - 1
	Fn15495(m, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if z < 0 {
		goto s
	}
	A = z >> 5
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto i
s:
	A = T
	goto t
j:
	D = l
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto u
	}
	f = o >> 5
v:
	if B < f {
		goto w
	}
	p = f
x:
	E = f - p
	if C < E {
		goto y
	}
	g = E
z:
	if g <= d {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	X = Fn15549(m, l, d, g, e+12)
	a = m.M
	b = m.StepsLeft
	goto m
u:
	f = V
	goto v
w:
	p = B
	goto x
y:
	g = C
	goto z
A:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto C
	}
	F = W
D:
	m.StepsLeft = b - 1
	Fn15521(m, p<<1+F, l, g)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	F = l0 + 10
	goto D
}
func Fn15959(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, T, c, U, V, F, d, W, G, X, k, e, Y, l, Z int32
	var f, n, g, o, H, I, p, q, r, h, J, s, t, K, u, L int32
	var v, w, x, N, O, y, z, A, i, P, B, C, Q, R, S, aa int32
	var j, ab int32
	D = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	T = m.G0
	c = T - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = D
	if E == D {
		goto f
	}
	F = E
g:
	d = c + 12
	W = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+8)) = uint8(W)
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 21
	G = 0
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = G
	X = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(G)
	k = c + 72
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = 11520428
	e = 0
	m.StepsLeft = a - 1
	Fn15984(m, F, k, e, e, e, e, c+68)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	l = 9059171
	Z = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if 0 < Z {
		j = l
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = 8808248
	g = 43439156
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(o == 0)|base.B2i32(o != H) != 0 {
		s = o
		t = H
		goto c
	}
	I = 1
	p = f + I
	q = n + I
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if h == 0 {
		s = h
		t = r
		goto c
	}
	J = 1
	if h == r {
		p = p + J
		q = q + J
		goto i
	}
	s = h
	t = r
c:
	if s-t == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	u = g + 4
	if K != 0 {
		n = K
		g = u
		goto h
	}
	L = *(*int32)(unsafe.Add(b, uint32(u)))
	if L == 0 {
		j = l
		goto a
	}
	v = L
	w = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(x == 0)|base.B2i32(x != N) != 0 {
		B = x
		C = N
		goto d
	}
	O = 1
	y = f + O
	z = v + O
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if i == 0 {
		B = i
		C = A
		goto d
	}
	P = 1
	if i == A {
		y = y + P
		z = z + P
		goto l
	}
	B = i
	C = A
d:
	if B-C == 0 {
		S = w
		goto e
	}
	Q = w + 4
	R = *(*int32)(unsafe.Add(b, uint32(Q)))
	if R != 0 {
		v = R
		w = Q
		goto k
	}
	j = l
a:
	m.StepsLeft = a - 1
	Fn15975(m, c+12)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.G0 = c + 80
	m.StepsLeft = a
	return j
f:
	m.StepsLeft = a - 1
	U = Fn15935(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		F = U
		goto g
	}
b:
	m.StepsLeft = a
	return 0
e:
	aa = *(*int32)(unsafe.Add(b, uint32((S-43439152)<<14>>16<<2)+uint32(_consts[141])))
	j = aa
	goto a
j:
	S = g - 4
	goto e
}
func Fn16051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, c, i, j, r, d, s, k, l, t, e, f, u, v int32
	var w, n, o, x, y, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if 1114112 <= uint32(l1) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g <= l1 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	o = Fn16052(m, l0, int32(uint32(l1)>>4))
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= o {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
b:
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 2
	*(*int32)(unsafe.Add(a, uint32(y+o<<(uint(p)%32)+l1&15<<(uint(p)%32)))) = l2
	goto b
f:
	h = 4
	c = g >> (uint(h) % 32)
	i = (l1 + 512) & 4193792
	j = int32(uint32(i) >> (uint(h) % 32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < j {
		goto j
	}
k:
	e = c
	f = c << 2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+e+52))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(v+f))) = w
	n = e + 1
	if n < j {
		e = n
		f = f + 4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	goto g
j:
	m.StepsLeft = b - 1
	d = Fn15493(m, 278528)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = c << 2
	if l != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn15495(m, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 69632
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		goto k
	}
a:
	m.StepsLeft = b
	return
m:
	base.MemoryCopy(m, d, k, l)
	goto n
}
func Fn16134(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, e, C, j, d, D, n, o, b, p, E, c, F, G, H, I int32
	var J, f, K, q, L, r, s, k, t, u, N, l, v, w, O, x int32
	var P, y, Q, g, z, A, B, h int32
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(C) {
		h = i
	} else {
		j = e - 2
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
		d = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
		if d&64512 != 56320 {
			b = d
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(j) <= uint32(D) {
				b = d
			} else {
				n = e - 4
				o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				if o&64512 != 55296 {
					b = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
					b = d + o<<10 - 56613888
				}
			}
		}
		if b&-1024 == 55296 {
			h = i
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
			if uint32(b) < uint32(E) {
				h = i
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(p)+32))
				F = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if uint32(b) <= 65535 {
					G = *(*int32)(unsafe.Add(a, uint32(c)))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(G+int32(uint32(b)>>5)&134217726))))
					g = H + b&63
				} else {
					if uint32(b) <= 1114111 {
						I = *(*int32)(unsafe.Add(a, uint32(c)+16))
						if I <= b {
							J = *(*int32)(unsafe.Add(a, uint32(c)+12))
							g = J - 2
						} else {
							f = *(*int32)(unsafe.Add(a, uint32(c)))
							K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
							if K != 0 {
								q = 128
							} else {
								q = 2040
							}
							L = int32(*(*uint16)(unsafe.Add(a, uint32(f+b>>14<<1+q))))
							r = int32(*(*int16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>8)&62+L<<1))))
							s = r & 65535
							k = int32(uint32(b) >> 4)
							t = k & 31
							if 0 <= r {
								u = 1
								N = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<(uint(u)%32)+s<<(uint(u)%32)))))
								y = N
							} else {
								l = 1
								v = 2
								w = f + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
								O = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
								x = k & 7 << (uint(l) % 32)
								P = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
								y = O<<(uint(x+v)%32)&196608 | P
							}
							g = y + b&15
						}
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
						g = Q - 1
					}
				}
				z = 1
				A = int32(*(*uint16)(unsafe.Add(a, uint32(F+g<<(uint(z)%32)))))
				if 64511 < uint32(A) {
					B = int32(uint32(A) >> (uint(z) % 32))
				} else {
					B = 0
				}
				h = B
			}
		}
	}
	return h & 255
}
func Fn16270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, o, F, g, G, p, q, H, r, s, I, t, u int32
	var J, K, L, v, w, N, O, P, x, d, Q, h, i, R, y, e int32
	var S, f, j, T, l, n, z, k, A, U int32
	var B int64
	C = m.G0
	c = C - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&17|base.B2i32(l1 == l2) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	Fn15590(m, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return l2
e:
	m.StepsLeft = b - 1
	Fn15590(m, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if p&1 != 0 {
		goto i
	}
	q = p & 30
j:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(q)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = B
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(r)
	s = c + 12
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < r {
		goto k
	}
	u = t >> 5
l:
	m.StepsLeft = b - 1
	J = Fn16133(m, s, u, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = (Q - x) >> 1
	if h < -1 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&16 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = i & 2
	if y != 0 {
		goto o
	}
	e = R
p:
	if h == -1 {
		goto q
	}
	if h < e {
		goto r
	}
	z = e
s:
	k = z
t:
	if k <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	A = i | -32
v:
	U = A & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(U)
c:
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o&2 != 0 {
		goto w
	}
	g = F
x:
	if g != 0 {
		goto h
	}
	goto g
w:
	g = l1 + 6
	goto x
i:
	q = 2
	goto j
k:
	u = I
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if v < 0 {
		goto y
	}
	w = v >> 5
z:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, g, g+w<<1, s, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
y:
	w = L
	goto z
o:
	e = 29
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != 0 {
		goto A
	}
	f = S
B:
	if e <= 0 {
		n = f
		goto d
	}
	j = f
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if T == 0 {
		n = j
		goto d
	}
	l = j + 2
	if uint32(l) < uint32(f+e<<1) {
		j = l
		goto C
	}
	n = l
d:
	k = (n - f) >> 1
	goto t
A:
	f = d + 6
	goto B
r:
	z = h
	goto s
u:
	A = i&31 | k<<5
	goto v
}
func Fn16392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, c, e int32
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int64
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 < -1) != d {
		p = *(*int64)(unsafe.Add(a, _consts[150]))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = p
		q = *(*int64)(unsafe.Add(a, _consts[151]))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
		r = *(*int64)(unsafe.Add(a, _consts[152]))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r
		s = *(*int64)(unsafe.Add(a, _consts[153]))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
		t = *(*int64)(unsafe.Add(a, _consts[154]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
		u = *(*int64)(unsafe.Add(a, _consts[155]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
		v = *(*int64)(unsafe.Add(a, _consts[156]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		w = *(*int64)(unsafe.Add(a, _consts[157]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		goto b
	}
	g = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h
	i = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	j = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	l = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	n = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 < 0 {
		goto c
	}
	c = l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if 2 <= c {
		goto e
	}
	e = c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	f = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	c = f
	goto d
e:
	e = -1
	goto f
}
func Fn16612(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, g, p, c, q, r, s, i, t, u, v, j, w, d, e, x int32
	var k, y, f, l, z, n, A, B, C, h, D int32
	o = m.G0
	g = o - 16
	m.G0 = g
	if l1 != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = a
	return
e:
	p = *(*int32)(unsafe.Add(b, _consts[32]))
	if p != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5030(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto h
	}
i:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(d+k))) = uint8(y)
	f = e
b:
	if l0 != 0 {
		h = l0
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[158]))
	if l != 0 {
		goto j
	}
d:
	n = 46127340
	A = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	if A != 1 {
		h = n
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	Fn546(m, B, f, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = n
c:
	m.StepsLeft = a - 1
	Fn16611(m, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = f
	goto f
g:
	m.StepsLeft = a - 1
	c = Fn3243(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	s = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn4550(m, c+16, r, 9017442, 4, l1, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		f = i
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		f = i
		goto b
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = i
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, k, l1, d)
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	m.StepsLeft = a - 1
	Fn23443(m, 0, l, 8524179, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, k, l, n, c, o, g, d, h, i, p, e int32
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		c = 3796
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[161]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+l<<1)+uint32(_consts[162]))))
	c = l0&31 + n<<2
a:
	o = int32(*(*int16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[162]))))
	g = o >> 13
	if g == -4 {
		goto f
	}
	e = l0 + g
b:
	m.StepsLeft = b
	return e
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[162]))))
	c = l0&31 + j<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto g
	}
	f = 0
h:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+f)+uint32(_consts[162]))))
	c = l0&31 + k<<2
	goto a
g:
	f = 640
	goto h
f:
	d = -156
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	i = h & 2097151
	if i == l0 {
		goto j
	}
	if i <= l0 {
		goto k
	}
c:
	e = l0
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>19)&8188)+uint32(_consts[164])))
	e = p & 2097151
	goto b
k:
	if d != 0 {
		d = d + 4
		goto i
	}
	goto c
	goto c
}
func Fn16777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, a int32
	if l1 < 178 {
		goto b
	}
	b = 1
	if uint32(l1) < 180 {
		a = b
		goto a
	}
	if uint32(l1) < 185 {
		goto b
	}
	if l1 == 185 {
		a = b
		goto a
	}
	if uint32(l1) < 8304 {
		goto b
	}
	if l1 == 8304 {
		a = b
		goto a
	}
	if uint32(l1) < 8308 {
		goto b
	}
	if uint32(l1) < 8319 {
		a = b
		goto a
	}
	if l1 == 8319 {
		goto b
	}
	if uint32(l1) < 8335 {
		a = b
		goto a
	}
	if uint32(l1) < 8706 {
		goto b
	}
	if l1 <= 120596 {
		goto c
	}
	if l1 <= 120686 {
		goto d
	}
	if l1 <= 120744 {
		goto e
	}
	if base.B2i32(l1 == 120745)|base.B2i32(l1 == 120771) != 0 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
c:
	if l1 <= 120512 {
		goto f
	}
	if base.B2i32(l1 == 120513)|base.B2i32(l1 == 120539) != 0 {
		a = b
		goto a
	}
	if l1 != 120571 {
		goto b
	}
	a = b
	goto a
f:
	c = l1 - 8706
	if base.B2i32(28 < uint32(c))|base.B2i32(int32(1)<<(uint(c)%32)&268435489 == 0) != 0 {
		goto b
	}
	a = b
	goto a
d:
	if base.B2i32(l1 == 120597)|base.B2i32(l1 == 120629) != 0 {
		a = b
		goto a
	}
	if l1 != 120655 {
		goto b
	}
	a = b
	goto a
e:
	if l1 == 120687 {
		a = b
		goto a
	}
	if l1 != 120713 {
		goto b
	}
	a = b
	goto a
}
func Fn16809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var am, C, D, an, ao, e, ap, E, aq, F, G, f, ar, H, I, d int32
	var J, as, at, au, K, l, L, N, O, n, P, g, av, o, aw, Q int32
	var p, q, R, h, r, s, S, T, t, u, U, V, W, i, v, X int32
	var ax, Y, w, x, Z, aa, y, ab, ac, ad, j, z, k, ae, A, af int32
	var B, ag, ay, az, aA, c, ah, aB, ai, aC, aj, ak, al int32
	if l4 == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(b, uint32(l4)))
	if am <= 0 {
		goto h
	}
	al = 0
i:
	m.StepsLeft = a
	return al
g:
	m.StepsLeft = a
	return 0
h:
	C = 0
	if l2|base.B2i32(l3 == C) != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
	if uint32(l0) <= 1114111 {
		goto m
	}
n:
	e = 0
	if base.B2i32(l4 == e)|0 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < ap {
		goto a
	}
	if e < l3 {
		goto o
	}
	if l3 == e {
		goto p
	}
	F = 15
q:
	G = F
r:
	*(*int32)(unsafe.Add(b, uint32(l4))) = G
a:
	m.StepsLeft = a
	return e
j:
	D = base.B2i32(l3 < C) | base.B2i32(3 < l1)
	goto k
l:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	m.StepsLeft = a
	return 0
s:
	f = *(*int32)(unsafe.Add(b, _consts[165]))
	ar = *(*int32)(unsafe.Add(b, uint32(f)+12))
	H = f + ar
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		goto t
	}
u:
	if l1 == 2 {
		goto v
	}
	m.StepsLeft = a - 1
	az = Fn16811(m, f, l0, l1, l2, l3&65535)
	b = m.M
	a = m.StepsLeft
	c = az
b:
	ah = 0
	if base.B2i32(l4 == ah)|base.B2i32(c < ah) != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < aB {
		goto c
	}
	if c < l3 {
		goto w
	}
	if l3 == c {
		goto x
	}
	aj = 15
y:
	ak = aj
z:
	*(*int32)(unsafe.Add(b, uint32(l4))) = ak
c:
	al = c
	goto i
m:
	m.StepsLeft = a - 1
	an = Fn16810(m, l4)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	if an != 0 {
		goto s
	}
	goto n
A:
	m.StepsLeft = a
	return 0
o:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+e))) = uint8(E)
	aq = *(*int32)(unsafe.Add(b, uint32(l4)))
	if aq == -124 {
		G = E
		goto r
	}
	goto a
p:
	F = -124
	goto q
B:
	m.StepsLeft = a - 1
	aA = Fn16813(m, d, l0, l1, l2, l3&65535)
	b = m.M
	a = m.StepsLeft
	c = aA
	goto b
t:
	d = H + 4
	J = I
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(as) <= uint32(l0) {
		goto D
	}
E:
	au = int32(*(*uint16)(unsafe.Add(b, uint32(d)+10)))
	K = J - 1
	if K != 0 {
		d = d + au
		J = K
		goto C
	}
	goto u
D:
	at = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(l0) <= uint32(at) {
		goto B
	}
	goto E
v:
	l = l3 & 65535
	m.StepsLeft = a - 1
	L = Fn16811(m, f, l0, 2, l2, l)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		c = L
		goto b
	}
	if l0 < 64976 {
		goto e
	}
	N = 30
	if uint32(l0) < 65008 {
		g = N
		goto d
	}
	if 1114111 < uint32(l0) {
		goto e
	}
	O = 65534
	if l0&O == O {
		g = N
		goto d
	}
e:
	m.StepsLeft = a - 1
	n = Fn16626(m, l0)
	b = m.M
	a = m.StepsLeft
	if n == 18 {
		goto F
	}
	if 32 < uint32(n) {
		o = 8567524
		goto G
	}
	g = n
d:
	av = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[166])))
	o = av
G:
	if l != 0 {
		goto H
	}
	p = l2
	q = 0
I:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if R != 0 {
		goto J
	}
	i = p
	v = q
	X = 3
K:
	if v&65535 != 0 {
		goto L
	}
	w = i
	x = 0
M:
	if l0 != 0 {
		goto N
	}
	j = 4
O:
	if x&65535 == 0 {
		goto f
	}
	z = l0
	k = j
	ae = x
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z & 15
	if uint32(A) < 10 {
		goto Q
	}
	af = A + 55
R:
	*(*uint8)(unsafe.Add(b, uint32(k+(w-1)))) = uint8(af)
	B = ae - 1
	ag = z >> 4
	if base.B2i32(ag == 0)&base.B2i32(k < 2) != 0 {
		goto S
	}
	if B&65535 != 0 {
		z = ag
		k = k - 1
		ae = B
		goto P
	}
S:
	if B&65535 == 0 {
		goto f
	}
	ay = 62
	*(*uint8)(unsafe.Add(b, uint32(w+j))) = uint8(ay)
f:
	c = (j + X) & 65535
	goto b
F:
	if l0&-1024 == 55296 {
		goto T
	}
	P = 32
U:
	g = P
	goto d
T:
	P = 31
	goto U
H:
	aw = 60
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(aw)
	Q = 1
	p = l2 + Q
	q = l - Q
	goto I
J:
	h = p
	r = q
	s = 1
	S = R
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r&65535 != 0 {
		goto W
	}
	t = h
	u = 0
X:
	U = 1
	V = s + U
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o+V&65535-U))))
	if W != 0 {
		h = t
		r = u
		s = V
		S = W
		goto V
	}
	i = t
	v = u
	X = s + 3
	goto K
W:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(S)
	T = 1
	t = h + T
	u = r - T
	goto X
L:
	ax = 45
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(ax)
	Y = 1
	w = i + Y
	x = v - Y
	goto M
N:
	Z = 0
	aa = l0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = Z + 1
	ab = aa >> 4
	if ab != 0 {
		Z = y
		aa = ab
		goto Y
	}
	ac = 4
	if uint32(y) <= uint32(ac) {
		goto Z
	}
	ad = y
aa:
	j = ad
	goto O
Z:
	ad = ac
	goto aa
Q:
	af = A | 48
	goto R
w:
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+c))) = uint8(ai)
	aC = *(*int32)(unsafe.Add(b, uint32(l4)))
	if aC == -124 {
		ak = ai
		goto z
	}
	goto c
x:
	aj = -124
	goto y
}
func Fn16894(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var f, b, k, z, A, l, e, g, n, o, c, p, q, r, s, t int32
	var u, h, i, v, w, x, y, j, B int32
	f = 0
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if b == f {
		goto a
	}
	k = base.I32_div_s(l1, int32(28))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	A = k + z
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(A)
	if 128 <= b {
		goto b
	}
	if b <= 0 {
		goto a
	}
	l = 28
	e = l1 - k*l
	g = l - e
	n = l0 + 4
	o = 0
	if b != 1 {
		goto c
	}
	v = o
	w = f
d:
	x = n + w<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(int64(y<<(uint(e)%32))+int64(v)) & 268435455
	j = int32(uint32(y) >> (uint(g) % 32))
e:
	if j == 0 {
		goto a
	}
	B = b + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(n+b<<2))) = j
a:
	m.StepsLeft = d
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l0 + 8
	p = o
	q = f
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = c - 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = 268435455
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(p)+int64(s<<(uint(e)%32))) & t
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(u<<(uint(e)%32))+int64(int32(uint32(s)>>(uint(g)%32)))) & t
	h = int32(uint32(u) >> (uint(g) % 32))
	i = q + 2
	if b&32766 != i {
		c = c + 8
		p = h
		q = i
		goto f
	}
	if b&1 == 0 {
		j = h
		goto e
	}
	v = h
	w = i
	goto d
}
func Fn16915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, j, k, l, n, h, o, i, f, q, c, p, d, r, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	j = 48
	k = l2 + j
	if base.B2i32(uint32((b-j)&65535) <= 9)&base.B2i32(uint32(b) < uint32(k)) != 0 {
		goto c
	}
	l = base.B2i32(uint32(l2) < 11)
	n = 0
	if base.B2i32(l|base.B2i32(uint32(b) < 97) == n)&base.B2i32(uint32(b) < uint32(l2+87))|base.B2i32(l|base.B2i32(uint32(b) < 65) == n)&base.B2i32(uint32(b) < uint32(l2+55)) != 0 {
		goto c
	}
	d = e + 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = base.B2i32(d == r)
b:
	return g
d:
	d = e + 2
	goto a
c:
	h = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == h {
		goto e
	}
	i = 0
	f = e + 4
	if f == o {
		g = i
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if q != l1 {
		g = i
		goto b
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32((c-48)&65535) <= 9)&base.B2i32(uint32(c) < uint32(k)) != 0 {
		d = f
		goto a
	}
	p = base.B2i32(uint32(l2) < 11)
	if base.B2i32(p|base.B2i32(uint32(c) < 97) == 0)&base.B2i32(uint32(c) < uint32(l2+87)) != 0 {
		d = f
		goto a
	}
	if p|base.B2i32(uint32(c) < 65)|base.B2i32(uint32(l2+55) <= uint32(c)) != 0 {
		g = i
		goto b
	}
	d = f
	goto a
e:
	return 1
}
func Fn17030(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, i, j, k, d, g, l, n, o, p, q, r, h, s, t int32
	var u, v, w, x, y int32
	var c int64
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto b
	}
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(d)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 1
	m.StepsLeft = b - 1
	Fn15590(m, l0+108)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, l0+172)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, l0+236)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, l0+300)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(q)
	m.StepsLeft = b - 1
	Fn15590(m, l0+372)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 2
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+448)) = uint16(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(l0)+436)) = uint16(h)
	m.StepsLeft = b - 1
	Fn15590(m, l0+456)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, l0+520)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, l0+584)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15590(m, l0+648)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+732)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = -1
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+712)) = 0
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn17317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, r, e, f, s, k, g, l, n, t, u, v, w, x, b int32
	var y, o, z, h, p, A, B, C, q, D, i int32
	_ = B
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == r {
		goto e
	}
f:
	m.StepsLeft = c - 1
	b = Fn15493(m, 112)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+q<<2))) = b
	i = b
c:
	m.StepsLeft = c
	return i
e:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		i = j
		goto c
	}
	m.StepsLeft = c - 1
	f = Fn15493(m, e<<2)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		i = j
		goto c
	}
	if d <= 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < k {
		goto j
	}
	g = k
k:
	if g < e {
		goto l
	}
	l = e
m:
	n = l << 2
	if n == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, t, n)
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto n
	}
o:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	e = 32
	goto i
a:
	m.StepsLeft = c
	return 0
j:
	g = d
	goto k
l:
	l = g
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	Fn15495(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto o
g:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(o)
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	h = b + 56
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 65
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(p)
	m.StepsLeft = c - 1
	B = Fn17306(m, b+4, l2, l3)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, d, y, z, A, B, j, C, D, e, E, F int32
	var h, G, k, l, H, i, n, f, I, J, K, o, g, L, N, p int32
	var O, P, q, Q, R, r, S, T int32
	var U, V, s, t int64
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 30 {
		goto c
	}
a:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(j)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	e = c + 8
	E = *(*int32)(unsafe.Add(a, _consts[167]))
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = *(*int32)(unsafe.Add(a, uint32(E+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn23713(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
f:
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	g = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		goto i
	}
	if g == 0 {
		goto j
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(r)
	m.StepsLeft = b - 1
	Fn15556(m, l0, g+228, l3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto k
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto f
g:
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	t = int64(uint64(s) >> 32)
	l = base.I32_wrap_i64(t)
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = H
	n = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if l == I {
		goto m
	}
n:
	o = n - 1
	if o != 0 {
		i = i + 4
		n = o
		goto l
	}
	goto h
m:
	if t == 0 {
		g = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	K = Fn23700(m, J, base.I32_wrap_i64(s), l)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		g = f
		goto d
	}
	goto n
i:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(p)
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = q
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(q)
	goto b
k:
	m.StepsLeft = b
	return
}
func Fn17847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, E, o, p, g, F, q, r, s, f, d, t int32
	var h, i, u, v, j, k, w, x, y, l, n, G, H, I, J, z int32
	var K, e, L, N int32
	_, _ = D, L
	A = m.G0
	c = A - 48
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	o = l1
d:
	p = c + 42
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	F = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[168]))))
	if F <= 0 {
		e = p
		goto a
	}
	q = 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))))
	if r <= q {
		goto e
	}
	s = r
f:
	f = o
	d = p
	t = g
	h = 0
	i = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(f == 0)&base.B2i32(uint32(s&255) <= uint32(i&255)) != 0 {
		e = d
		goto a
	}
	if h&255 != 3 {
		j = d
		k = h + 1
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+uint32(_consts[170]))))
	if u == 0 {
		j = d
		k = 4
		goto b
	}
	v = d - 2
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(u)
	j = v
	k = 1
b:
	w = c + 8
	x = 10
	y = base.I32_div_s(f, x)
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f - y*x
	l = j - 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[171]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	I = G + H
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = base.I32_extend8_s(i + 1)
	K = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[168]))))
	if z < K {
		f = J
		d = l
		t = n
		h = k
		i = z
		goto g
	}
	e = l
a:
	m.StepsLeft = b - 1
	L = Fn15588(m, l3, e, 0, 13-(e-(c+16))>>1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B)+uint32(_consts[172]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(C)
	m.StepsLeft = b - 1
	D = Fn15588(m, l3, c+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		o = 0 - l1
		goto d
	}
h:
	m.StepsLeft = b
	return
e:
	s = q
	goto f
}
func Fn17916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, c, E, F, h, G, H, d, I, l, J, n, K, L, N int32
	var O, P, f, s, Q, R, o, j, t, S, g, p, u, T, k, U int32
	var V, W, X, Y, Z, aa, ab, ac int32
	var v, i, w, x, y, z, A, B, C, q, r int64
	var ad float64
	_, _ = Z, ab
	D = m.G0
	e = D - 112
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn16970(m, e+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	F = m.G0
	h = F - 16
	m.G0 = h
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16973(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(l)
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(h))) = w
	m.StepsLeft = b - 1
	Fn16956(m, d, h, l4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	m.StepsLeft = b - 1
	O = Fn16957(m, d, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	ad = Fn16941(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ad
b:
	m.G0 = h + 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn16977(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		m.G0 = e + 112
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+44))
	o = Q + R
	j = s + o - 1
	if 0 <= j {
		goto g
	}
	q = x
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if U&1 != 0 {
		goto i
	}
	r = q
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if uint64(r+2147483648) <= 4294967295 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 5
	goto b
g:
	t = 2
	y = *(*int64)(unsafe.Add(a, uint32(f)+48))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	g = j - o
	p = j<<(uint(t)%32) - o<<(uint(t)%32)
	z = x
	A = base.I64_extend_i32_u(j) + 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S&1 != 0 {
		goto m
	}
	if 15 < uint32(g) {
		k = 0
		goto c
	}
	k = base.I32_wrap_i64(int64(uint64(y)>>(uint(base.I64_extend_i32_u(p))%64))) & 15
c:
	B = base.I64_extend8_s(base.I64_extend_i32_u(k)) + z*10
	C = A - 1
	if 0 < C {
		g = g - 1
		p = p - 4
		z = B
		A = C
		goto l
	}
	q = B
	goto h
m:
	u = 0
	if base.B2i32(g < u)|base.B2i32(s <= g) != 0 {
		k = u
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(y)))))
	k = T
	goto c
i:
	r = 0 - q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	goto b
}
func Fn17978(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, c, k, z, A, p, q, h, l, B, e, C, D int32
	var E, F, i, r, G, H, I, s, n, J, K, L, t, N, O, o int32
	var P, f, Q, R, S, T, j, u, U, V, W, v, X, Y, Z, aa int32
	var ab int32
	var g, ac, ad int64
	_, _ = N, aa
	w = m.G0
	d = w - 80
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x == 0 {
		goto e
	}
	c = d + 8
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(k)
	m.StepsLeft = b - 1
	Fn16954(m, c, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16936(m, c, -20, 4, l5)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p < q {
		goto f
	}
	h = q
g:
	if h < 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn18068(m, X, 0, l2, Y+l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	aa = Fn16917(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	m.G0 = d + 80
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn17966(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
f:
	h = p
	goto g
h:
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = h - B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if C == 1 {
		goto j
	}
	if 15 < uint32(e) {
		i = l
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+48))
	i = base.I32_wrap_i64(int64(uint64(ac)>>(uint(base.I64_extend_i32_u(e<<2))%64))) & 15
b:
	r = base.I32_extend8_s(i)
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn18068(m, G, base.I64_extend_i32_s(r), l2, H+l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = h + 1
	if s == 0 {
		goto d
	}
	n = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if J != 0 {
		goto m
	}
n:
	o = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = n - P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if Q == 1 {
		goto o
	}
	if 15 < uint32(f) {
		j = o
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)+48))
	j = base.I32_wrap_i64(int64(uint64(ad)>>(uint(base.I64_extend_i32_u(f<<2))%64))) & 15
c:
	u = base.I32_extend8_s(j)
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn18068(m, U, base.I64_extend_i32_s(u), l2, V+l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = n + 1
	if v != 0 {
		n = v
		goto l
	}
	goto d
j:
	if e < 0 {
		i = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D <= e {
		i = l
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+48))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+e))))
	r = base.I32_extend8_s(F)
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+78)) = uint16(L)
	t = 0
	m.StepsLeft = b - 1
	N = Fn15604(m, l2, l3+K, t, d+78, t, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
o:
	if f < 0 {
		j = o
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R <= f {
		j = o
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+f))))
	u = base.I32_extend8_s(T)
	goto p
}
func Fn18123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, h, d, p, q, i, r, g, s, j, e int32
	var f int64
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if l&1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn18120(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b - 1
	d = Fn18120(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q <= 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	h = 43748492
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 43748496
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 43748428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i&17 != 0 {
		g = 0
		goto c
	}
	if i&2 != 0 {
		g = l1 + 6
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = r
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	if j < 0 {
		goto h
	}
	e = j >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(e)
	goto g
h:
	e = s
	goto i
}
func Fn18299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, k, d, A, e, f, B, l, n, o, C, p, q, g, r, s int32
	var h, b, i, t, D, u, E, v, F, w, x, y, z int32
	j = 3
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(k+l1<<(uint(j)%32))))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if e < 0 {
		goto a
	}
	f = e >> 5
b:
	if uint32(f) <= uint32(d) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = e & 2
	if n != 0 {
		goto d
	}
	o = l
e:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	p = n
	q = l
	g = C
f:
	r = l3 + 1
	if r < g {
		goto g
	}
	s = r
h:
	if p != 0 {
		goto i
	}
	h = q
j:
	b = l3 + 2
	i = h + (l3+d)<<1 + 4
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g <= b-1 {
		z = s
		goto l
	}
	t = 65535
	if uint32(b+d) < uint32(f) {
		goto m
	}
	u = t
n:
	E = *(*int32)(unsafe.Add(a, uint32(l2<<(uint(j)%32)+k)))
	v = b + E
	if uint32(v) < uint32(f) {
		goto o
	}
	w = t
p:
	x = b + 1
	y = 65535
	if u&y == w&y {
		b = x
		i = i + 2
		goto k
	}
	z = x - 2
l:
	m.StepsLeft = c
	return z
a:
	f = A
	goto b
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = e & 2
	q = B
	g = 65535
	goto f
d:
	o = l0 + 14
	goto e
g:
	s = g
	goto h
i:
	h = l0 + 14
	goto j
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	u = D
	goto n
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(h+v<<1))))
	w = F
	goto p
}
func Fn18392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, H, I, c, b, J, g, K, t, L, N, O, P, Q, R, h int32
	var S, u, T, U, V, v, W, X, Y, w, Z, aa, i, ab, ac, f int32
	var ad, ae, af, ag, ah, ai, x, n, aj, ak, j, al, y, o, p, am int32
	var an, ao, e, z, A, ap, aq, B, ar, as, k, C, D, at, au, E int32
	var av, F, l, aw, G, ax, q, r int32
	s = 0
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < H {
		r = s
		goto d
	}
	if l1&256 != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	y = al + 60
	o = int32(uint32(l1) >> 13)
	p = 0
	if o < p {
		e = p
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if am <= o {
		e = p
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an+o<<2)))
	e = ao
e:
	if e == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if A != 1 {
		goto j
	}
k:
	m.StepsLeft = d - 1
	B = Fn18393(m, z, e, l2)
	a = m.M
	d = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = B
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as == 15 {
		goto l
	}
	F = B
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aw
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l)+240)))
	if G&17 != 0 {
		q = 0
		goto g
	}
	if G&2 != 0 {
		q = l + 242
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+252))
	q = ax
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = q
	r = F
d:
	m.StepsLeft = d
	return r
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = *(*int32)(unsafe.Add(a, uint32(I)+16))
	b = int32(uint32(l1) >> 13)
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		goto o
	}
	if 1114112 <= uint32(b) {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	if ad <= b {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	if b&2096128 == 55296 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(b)>>9)&8388604)))
	x = ai + int32(uint32(b)>>5)&63
s:
	n = 2
	aj = *(*int32)(unsafe.Add(a, uint32(f+x<<(uint(n)%32)+2176)))
	ak = *(*int32)(unsafe.Add(a, uint32(ah+aj<<(uint(n)%32)+b&31<<(uint(n)%32))))
	j = ak
a:
	m.StepsLeft = d
	return j
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 55295 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114112 <= uint32(b) {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if O <= b {
		goto w
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(b)>>10)&4194302)+uint32(_consts[173]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(b)>>4)&126+Q<<1))))
	h = b&31 + R<<2
b:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g+h<<1))))
	j = S
	goto a
t:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(b)>>4)&268435454))))
	h = b&31 + K<<2
	goto b
u:
	if uint32(b) < 56320 {
		goto x
	}
	t = 0
y:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g+t+int32(uint32(b)>>4)&268435454))))
	h = b&31 + L<<2
	goto b
x:
	t = 640
	goto y
v:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = N + 128
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = P
	goto b
o:
	if uint32(b) <= 55295 {
		goto z
	}
	if uint32(b) <= 65535 {
		goto A
	}
	if 1114111 < uint32(b) {
		i = 128
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if X <= b {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(w+int32(uint32(b)>>10)&4194302)+uint32(_consts[173]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(w+int32(uint32(b)>>4)&126+Z<<1))))
	i = b&31 + aa<<2
c:
	ab = *(*int32)(unsafe.Add(a, uint32(u+i<<2)))
	j = ab
	goto a
z:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+int32(uint32(b)>>4)&268435454))))
	i = b&31 + U<<2
	goto c
A:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) < 56320 {
		goto C
	}
	v = 0
D:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+v+int32(uint32(b)>>4)&268435454))))
	i = b&31 + W<<2
	goto c
C:
	v = 640
	goto D
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = Y
	goto c
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = ac
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+af<<2-16)))
	j = ag
	goto a
r:
	x = int32(uint32(b)>>5) + 320
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	m.StepsLeft = d
	return 0
j:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+300))
	if ap == aq {
		r = A
		goto d
	}
	goto k
f:
	m.StepsLeft = d
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k)+240)))
	if C&1 != 0 {
		goto E
	}
	D = C & 30
F:
	*(*uint16)(unsafe.Add(a, uint32(k)+240)) = uint16(D)
	at = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = d - 1
	E = Fn18393(m, au, e, l2)
	a = m.M
	d = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = E
	F = E
	goto m
E:
	D = 2
	goto F
}
func Fn18684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if e != o {
		b = c
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if p != q {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if r != s {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if t != u {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if v != w {
		b = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
	if x != y {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if z != A {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if B != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if D != E {
		b = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if F != G {
		b = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if H != I {
		b = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+86)))
	if J != K {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if L != N {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if O != P {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b = base.B2i32(Q == R)
a:
	return b
b:
	return 1
c:
	return 0
d:
	return 1
}
func Fn18887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, g, i, j, k, c, d, l int32
	var e int64
	_, _, _ = h, i, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43709416
	if l0 != l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43765916
	m.StepsLeft = b - 1
	j = Fn15940(m, l0+320)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1248)) = 0
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(c)
	d = 11519572
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+1028)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+1024)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+924)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+860)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+796)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+792)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+732)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+668)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+604)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+540)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+1236)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+1228)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+1220)) = e
	m.StepsLeft = b - 1
	Fn18888(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	f = 161
	m.StepsLeft = b - 1
	h = Fn23707(m, l0+f, l1+f)
	a = m.M
	b = m.StepsLeft
	g = 4
	m.StepsLeft = b - 1
	i = Fn23707(m, l0+g, l1+g)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b
	return
}
func Fn18895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, w, l, x, i, y, z, A, f, d, B, j int32
	var C, g, n, o, D, E, F, G, H, I, J, e, K, k, L, h int32
	var p, q, N, O, P, Q, R, S, T, U, r int32
	_, _, _, _ = F, H, P, R
	s = m.G0
	c = s - 96
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	m.StepsLeft = b - 1
	l = m.T0[w].(func(*base.Module, int32, float64, int32) int32)(m, l1, l4, c+92)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn18715(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn15590(m, l5)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn15590(m, l5)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if l != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	e = c + 28
	K = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	k = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if k == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn15534(m, k)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if h <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	q = p | -32
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 1
k:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+48))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, f, e, l2, l4, l5)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
l:
	if l6 == 0 {
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if uint32(U) < 32 {
		goto b
	}
	if l != 0 {
		goto m
	}
	r = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
	goto b
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if z <= 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	d = c + 28
	B = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	g = Fn15534(m, j)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	o = n | -32
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+48))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, f, d, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	goto l
o:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(C)
	goto r
p:
	o = n&31 | g<<5
	goto q
h:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(L)
	goto k
i:
	q = p&31 | h<<5
	goto j
m:
	r = 2
	goto n
}
func Fn18917(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, f, o, p, q, r, s, t, u, v, w, x, y int32
	var g, h, z, A, d, B, C, e, D, E, i int32
	var j int64
	_, _ = s, x
	c = *(*int32)(unsafe.Add(a, _consts[177]))
	if c != 0 {
		goto b
	}
c:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = f
	*(*int32)(unsafe.Add(a, _consts[177])) = f
	o = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if o != 0 {
		goto d
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, _consts[181])) = j
	*(*int64)(unsafe.Add(a, _consts[182])) = j
	h = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = h
	*(*int32)(unsafe.Add(a, _consts[184])) = h
	z = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	Fn15495(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = d
	*(*int32)(unsafe.Add(a, _consts[185])) = d
	*(*int32)(unsafe.Add(a, _consts[187])) = d
	B = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	Fn15495(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = e
	*(*int32)(unsafe.Add(a, _consts[188])) = e
	*(*int32)(unsafe.Add(a, _consts[190])) = e
	D = *(*int32)(unsafe.Add(a, _consts[191]))
	m.StepsLeft = b - 1
	Fn15495(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[192])) = i
	*(*int32)(unsafe.Add(a, _consts[191])) = i
	m.StepsLeft = b
	return 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	p = 46125184
	q = *(*int32)(unsafe.Add(a, _consts[180]))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 46125048
	v = *(*int32)(unsafe.Add(a, _consts[193]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = g
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(g)
	goto e
}
func Fn18943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, q, r, s, K, i, L, t, f, g, u, N, j, h, k int32
	var v, w, x, d, O, y, P, l, n, z, A, o, B, p, C, D int32
	var E, F, G, e, Q, R, S, T, U, V, H, I, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	_, _ = Q, ac
	J = m.G0
	c = J - 32
	m.G0 = c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&1 != 0 {
		goto d
	}
	r = q & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s < K {
		goto a
	}
	i = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < i {
		goto f
	}
	f = t >> 5
g:
	g = 11
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if u&1 != 0 {
		e = 255
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = base.I32_extend16_s(u)
	if j < 0 {
		goto h
	}
	h = j >> 5
i:
	if i < h {
		goto j
	}
	k = h
k:
	v = h - k
	if f < v {
		goto l
	}
	w = v
m:
	x = 0
	if x <= f {
		goto n
	}
	d = x
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 43766592
	P = base.B2i32(d < g)
	l = base.B2i32(g < d) - P
	if d < g {
		goto p
	}
	n = g
q:
	if n <= 0 {
		e = l
		goto b
	}
	if j&2 != 0 {
		goto r
	}
	z = O
s:
	A = k<<1 + z
	if A == y {
		e = l
		goto b
	}
	o = A
	B = n + 1
	p = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if C == D {
		goto u
	}
	e = int32(uint32(C-D)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43766592
	if base.I32_extend8_s(e) == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn18714(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if H&1 != 0 {
		goto x
	}
	I = H & 30
y:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(I)
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < W {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn18923(m, l0, c+28, c+24, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return l1
d:
	r = 2
	goto e
f:
	f = L
	goto g
h:
	h = N
	goto i
j:
	k = i
	goto k
l:
	w = f
	goto m
n:
	d = w
	goto o
p:
	n = d
	goto q
r:
	z = l0 + 6
	goto s
u:
	E = 2
	F = 1
	G = B - F
	if F < G {
		o = o + E
		B = G
		p = p + E
		goto t
	}
	e = l
	goto b
v:
	m.StepsLeft = b - 1
	Q = Fn15614(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = 0
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(S)
		goto a
	}
c:
	m.StepsLeft = b
	return 0
w:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(V)
	goto a
x:
	I = 2
	goto y
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ac = Fn18924(m, Y, Z, aa, int32(uint32(ab)>>31), l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn18994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, f, i, s, j, t, c, k int64
	var g, l, n, o, u, v, p, d, w, x, e, b, q, r, y int32
	h = base.I64_extend_i32_s(l1)
	f = h*33 - 64294557
	i = 12053
	if 0 <= f {
		s = base.I64_div_s(f, i)
		c = s
	} else {
		j = 1
		t = base.I64_div_s(f+j, i)
		c = t - j
	}
	if uint64(c-2147483647) <= 18446744069414584319 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		return
	}
	g = base.I32_wrap_i64(c) + 1
	l = g << 3
	n = l + 21
	o = 33
	if 0 <= n {
		u = base.I32_div_s(n, o)
		p = u
	} else {
		v = base.I32_div_s(l+22, o)
		p = v - 1
	}
	d = base.I32_wrap_i64(h-1948320+c*4294966931) - p
	if d <= 215 {
		w = base.I32_div_s(d, int32(31))
		e = w
	} else {
		x = base.I32_div_u_s(d-6, int32(30))
		e = x
	}
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(b)
	k = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = k
	*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(q)
	r = d + b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	y = int32(*(*int16)(unsafe.Add(a, uint32(e<<(uint(b)%32))+uint32(_consts[195]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r - y
	return
}
func Fn19064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, F, n, o, p, q, e, r, s, t, u, f, d, c, v, G int32
	var H, I, J, w, K, g, h, x, y, L, N, i int32
	var j, z, A, B, k, C, D, E int64
	l = 0
	F = *(*int32)(unsafe.Add(b, uint32(l3)))
	if l < F {
		i = l
		goto a
	}
	if l2 < 0 {
		goto d
	}
	if uint32(l2) < 13 {
		d = l1
		c = l2
		goto b
	}
	r = l1
	s = l2
	k = base.I64_extend_i32_s(l1)*12 + 17
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = base.I64_rem_s(k, int64(19))
	t = r + 1
	D = 12
	if C < 0 {
		goto f
	}
	E = D
g:
	if C < E {
		goto h
	}
	u = -13
i:
	f = u + s
	if 12 < uint32(f) {
		r = t
		s = f
		k = k + D
		goto e
	}
	d = t
	c = f
b:
	v = 1
	if uint32(c-v) <= uint32(v) {
		goto j
	}
	N = int32(*(*int8)(unsafe.Add(b, uint32(c*3)+uint32(_consts[196]))))
	i = N
a:
	m.StepsLeft = a
	return i
d:
	n = l1
	o = l2
	j = base.I64_extend_i32_s(l1)*12 + 5
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = base.I64_rem_s(j, int64(19))
	A = 12
	p = n - 1
	if z < 0 {
		goto l
	}
	B = A
m:
	if z < B {
		goto n
	}
	q = 13
o:
	e = q + o
	if e < 0 {
		n = p
		o = e
		j = j - A
		goto k
	}
	d = p
	c = e
	goto b
l:
	B = -7
	goto m
n:
	q = 12
	goto o
f:
	E = -7
	goto g
h:
	u = -12
	goto i
j:
	m.StepsLeft = a - 1
	G = Fn19065(m, d+1, l3)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	I = Fn19065(m, d, l3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	w = 0
	K = *(*int32)(unsafe.Add(b, uint32(l3)))
	if w < K {
		i = w
		goto a
	}
	g = G - I
	if 380 < g {
		goto p
	}
	h = g
q:
	if h == 355 {
		goto r
	}
	x = 1
s:
	if h != 353 {
		goto t
	}
	y = 0
u:
	L = int32(*(*int8)(unsafe.Add(b, uint32(c*3+y)+uint32(_consts[196]))))
	m.StepsLeft = a
	return L
c:
	m.StepsLeft = a
	return 0
p:
	h = g - 30
	goto q
r:
	x = 2
	goto s
t:
	y = x
	goto u
}
func Fn19118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.M
	var l, n, o, p, E, g int64
	var F, c, G, h, q, H, r, I, e, s, J, K, t, i, u, d int32
	var a, L, N, v, f, O, P, j, Q, w, R, S, T, x, k, y int32
	var z int32
	var A, B, C, D float64
	l = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	G = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < G {
		g = l
		goto a
	}
	if 12 <= uint32(l2) {
		goto c
	}
	t = l1
	i = l2
d:
	u = 1
	if i == 12 {
		goto e
	}
	d = i + u
f:
	a = t + 78
	if a&3 == 0 {
		goto g
	}
h:
	A = float64(30)
	v = 22
i:
	if 7 < d {
		goto j
	}
	B = math.Float64frombits(uint64(0x8000000000000000))
k:
	f = a - 1
	n = base.I64_extend_i32_s(f) * 365
	if 0 < a {
		goto l
	}
	j = 0 - a
	Q = base.I32_div_u_s(j, int32(400))
	w = -1
	R = base.I32_div_u_s(j, int32(100))
	o = base.I64_extend_i32_s(1721422-int32(uint32(j)>>2)) + base.I64_extend_i32_s(Q^w) + n
	p = base.I64_extend_i32_s(R ^ w)
m:
	if a&3 != 0 {
		k = 0
		goto b
	}
	S = base.I32_rem_s(a, int32(100))
	if S != 0 {
		k = 12
		goto b
	}
	T = base.I32_rem_s(a, int32(400))
	if T != 0 {
		goto n
	}
	x = 12
o:
	k = x
b:
	E = int64(*(*int16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[197]))))
	C = base.F64_add(base.F64_convert_i64_s(E+(base.I64_extend_i32_s(v)+o-p)-2440586+2440588), float64(-0.5))
	y = 7
	if y <= d {
		goto p
	}
	z = d
q:
	if d != 1 {
		goto r
	}
	D = C
s:
	g = base.I64_trunc_sat_f64_s(D)
a:
	m.G0 = c + 16
	return g
t:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	g = l
	goto a
c:
	h = 12
	q = c + 8
	if 0 <= l2 {
		goto u
	}
	r = 1
	I = base.I32_div_s(l2+r, h)
	e = I - r
v:
	if q != 0 {
		goto w
	}
x:
	s = l1 + e
	*(*int32)(unsafe.Add(b, uint32(c+12))) = s
	if base.B2i32(e < 0)^base.B2i32(s < l1) != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = K
	i = J
	goto d
u:
	H = base.I32_div_s(l2, h)
	e = H
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(q))) = l2 - h*e
	goto x
e:
	d = u
	goto f
g:
	L = base.I32_rem_s(a, int32(400))
	N = base.I32_rem_s(a, int32(100))
	if base.B2i32(L == 0)|N != 0 {
		A = float64(31)
		v = 21
		goto i
	}
	goto h
j:
	B = base.F64_convert_i32_u(d*30 - 210)
	goto k
l:
	O = base.I32_div_u_s(f, int32(400))
	P = base.I32_div_u_s(f, int32(100))
	o = base.I64_extend_i32_u(O) + (n + base.I64_extend_i32_u(int32(uint32(f)>>2)+1721423))
	p = base.I64_extend_i32_u(P)
	goto m
n:
	x = 0
	goto o
p:
	z = y
	goto q
r:
	D = base.F64_add(B, base.F64_add(base.F64_add(A, C), base.F64_convert_i32_s(z*31-62)))
	goto s
}
func Fn19221(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, f, A, B, g, C, D, E, F, G, H, I, J int32
	var e int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if i == d {
		goto d
	}
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if t == 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+96))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, c+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < D {
		e = d
		goto b
	}
	switch g - 1 {
	case 0:
		goto h
	case 1, 2:
		goto i
	default:
		e = d
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+124))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < n {
		f = d
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if o == 0 {
		goto j
	}
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(q)
l:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(r)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(s)
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if p != 0 {
		goto l
	}
	goto k
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+128))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < x {
		f = d
		goto c
	}
	y = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(y)
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+100))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, c+12)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < J {
		e = d
		goto b
	}
	e = base.B2i32(g == 2) ^ base.B2i32(E < H)
	goto b
h:
	e = 1
	goto b
}
func Fn19359(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, c, f, k, g, l, h, n, b, i, o, p, q, r, s int32
	var t, d int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if c < e {
		goto c
	}
	f = c >> 5
d:
	switch f - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return -1
b:
	return d
g:
	d = 3
	goto b
h:
	return 2
i:
	return 1
f:
	h = 6
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto j
	}
	b = n
k:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch i - 72 {
	case 0:
		goto l
	case 1, 2:
		goto a
	case 3:
		goto m
	default:
	}
	if i != 104 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if o == 98 {
		goto n
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if p != 66 {
		goto a
	}
	return 5
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto o
	}
	g = k
p:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch l - 72 {
	case 0:
		goto i
	default:
		goto a
	case 3:
		goto h
	case 32:
		d = e
		goto b
	case 35:
		goto g
	}
c:
	f = j
	goto d
o:
	g = l0 + 6
	goto p
l:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if s == 98 {
		goto q
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if t != 66 {
		goto a
	}
	return 9
m:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if q == 98 {
		d = h
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if r != 66 {
		goto a
	}
	return 7
j:
	b = l0 + h
	goto k
n:
	return 4
q:
	return 8
}
func Fn19364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, e, Y, Z, aa, ab, C, ac, D, f, E, r, ad, ae, l int32
	var af, F, s, ag, ah, g, n, G, t, H, ai, I, aj, ak, J, K int32
	var L, al, h, am, an, ao, N, O, u, v, w, P, o, Q, ap, i int32
	var d, x, aq, R, j, S, y, ar, as, p, at, z, au, av, k, q int32
	var T, A, U, aw, V, ax, ay, W, B int32
	X = m.G0
	c = X - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	e = c + 4
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, e, l2, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ab {
		goto d
	}
	C = 0
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac <= C {
		K = C
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = 0
	s = *(*int32)(unsafe.Add(a, uint32(af+F)))
	if F <= s {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = l
	n = ah + s&2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	J = ak
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J
	K = 1
h:
	if K == 0 {
		goto d
	}
	L = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < al {
		o = -1
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if am != 115 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if an != 101 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ao != 116 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if N == 0 {
		goto a
	}
	O = 0
	u = N
	v = h + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 9 < uint32((u-48)&255) {
		goto a
	}
	w = u + O*10 - 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P != 0 {
		O = w
		u = P
		v = v + 1
		goto n
	}
	if w != 0 {
		o = w
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	o = -1
e:
	Q = *(*int32)(unsafe.Add(a, _consts[198]))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ap < o {
		goto o
	}
p:
	i = c + 4
	d = L + 1
	x = 0
	if d < x {
		B = x
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aq <= d {
		B = x
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = *(*int32)(unsafe.Add(a, uint32(at+d<<2)))
	if 0 <= z {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = p
	q = av + z&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = q
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if T != 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+d<<2)))
	W = ay
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	B = 1
f:
	if B != 0 {
		L = d
		goto m
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(D+0))))
	if !(r < E) {
		ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		n = ae + r - E
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	n = ad + r
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = l
	n = ag + s
	goto b
k:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	H = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if H <= t {
		goto u
	}
	I = t
v:
	J = I | 1610612736
	goto l
u:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+28))
	I = ai + (t - H)
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	goto p
q:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R+d<<1))))
	if !(y < S) {
		as = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		q = as + y - S
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	q = ar + y
	goto c
r:
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = p
	q = au + z
	goto c
s:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(T+d<<1))))
	U = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if U <= A {
		goto w
	}
	V = A
x:
	W = V | 1610612736
	goto t
w:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	V = aw + (A - U)
	goto x
}
func Fn19752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, k, D, h, aa, E, l, c, i, n, o, ab, p, F, q, G int32
	var ac, r, j, H, I, s, J, K, L, d, ad, N, t, ae, f, af int32
	var u, v, O, P, w, Q, x, R, S, T, U, V, g, W, y, z int32
	var A, ag, ah, X, B, Y, C, ai, aj, e int32
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+24)))
	if k < 0 {
		goto e
	}
	D = k >> 5
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	l = base.I32_extend16_s(E)
	if l < 0 {
		goto g
	}
	c = l >> 5
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E&1 != 0 {
		goto i
	}
	n = l1 + 20
	o = h - i
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l&2 != 0 {
		goto j
	}
	p = ab
k:
	F = 0
	if F < c {
		goto l
	}
	q = F
m:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if G&1 != 0 {
		g = 255
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	r = base.I32_extend16_s(G)
	if r < 0 {
		goto n
	}
	j = r >> 5
o:
	if o < j {
		goto p
	}
	H = j
q:
	I = 0
	if I <= o {
		goto r
	}
	s = I
s:
	J = j - s
	if c < J {
		goto t
	}
	K = J
u:
	L = 0
	if L <= c {
		goto v
	}
	d = L
w:
	if p == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	N = c >> 31 & c << 1
	t = p + N
	if q < 0 {
		goto y
	}
	f = q
z:
	af = base.B2i32(d < f)
	u = base.B2i32(f < d) - af
	if d < f {
		goto A
	}
	v = f
B:
	if v <= 0 {
		g = u
		goto b
	}
	if r&2 != 0 {
		goto C
	}
	O = ad
D:
	P = s<<1 + O
	if P == t {
		g = u
		goto b
	}
	w = P
	Q = v + 1
	x = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if R == S {
		goto F
	}
	g = int32(uint32(R-S)>>15) | 1
b:
	W = base.I32_extend8_s(g)
G:
	y = W
H:
	z = D - h
	A = c - i
	if y|(base.B2i32(h != i)|base.B2i32(z != A)) != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ah < ag {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if base.B2i32(X == B)|base.B2i32(X&3 == 0) != 0 {
		e = 1
		goto a
	}
	Y = 0
	if B&1 == Y {
		e = Y
		goto a
	}
	m.StepsLeft = b
	return int32(uint32(B&2) >> 1)
e:
	D = Z
	goto f
g:
	c = aa
	goto h
i:
	y = (k ^ -1) & 1
	goto H
j:
	p = l0 + 26
	goto k
l:
	q = c
	goto m
n:
	j = ac
	goto o
p:
	H = o
	goto q
r:
	s = H
	goto s
t:
	K = c
	goto u
v:
	d = K
	goto w
x:
	W = base.I32_extend8_s(base.B2i32(d != 0))
	goto G
y:
	m.StepsLeft = b - 1
	ae = Fn15534(m, t+N)
	a = m.M
	b = m.StepsLeft
	f = ae
	goto z
A:
	v = d
	goto B
C:
	O = l1 + 26
	goto D
F:
	T = 2
	U = 1
	V = Q - U
	if U < V {
		w = w + T
		Q = V
		x = x + T
		goto E
	}
	g = u
	goto b
a:
	m.StepsLeft = b
	return e
c:
	C = 0
	if h < i {
		e = C
		goto a
	}
	if z <= A {
		goto I
	}
d:
	e = base.B2i32(y == 0)
	goto a
I:
	if z != A {
		e = C
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if aj < ai {
		e = C
		goto a
	}
	goto d
	goto d
}
func Fn20725(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, q, r, s, t, u, v, w, x, i, y, d, z, j int32
	var A, B, C, D, E, F, e, G, H, I, f, g, h, o, J, K int32
	var p, L, N, k int32
	_, _, _, _ = r, u, E, H
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l&16777216 != 0 {
		goto g
	}
	if l&33554432 != 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if x == 7 {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(y) < 1073741824 {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn4429(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(D) < 1073741824 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn4432(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d
c:
	g = f + 24
	h = *(*int32)(unsafe.Add(b, uint32(f)+24))
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(o) < 2 {
		k = g
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if J&64 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = o - 1
	K = *(*int32)(unsafe.Add(b, uint32(g)))
	p = K
l:
	m.StepsLeft = a - 1
	L = Fn4584(m, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = L
	k = g
d:
	m.StepsLeft = a
	return k
g:
	n = c + 56
	q = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if 1073741824 <= uint32(q) {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if t != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn4434(m, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return c + 80
m:
	m.StepsLeft = a - 1
	r = Fn4432(m, n)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
h:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	c = w - 56
	goto f
i:
	m.StepsLeft = a
	return c
b:
	G = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if G != 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn4434(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = e
	goto c
j:
	j = c + 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if A != 0 {
		k = j
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = B
	m.StepsLeft = a
	return j
k:
	p = h
	goto l
}
func Fn20904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, s, f, t, c, g, u, h, n, d, v, w, x, y, e int32
	var z, A, o, B, C, p, D, i, q, E, F, G, H, j, I, r int32
	var J, K, L int32
	k = 0
	l = 46102712
	s = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[200])) = s
	f = l0 - 88
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		goto a
	}
	c = k
	g = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0-84)))
	if u < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[200]))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = n + c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if v != 0 {
		goto d
	}
	i = h
	q = n
e:
	E = *(*int32)(unsafe.Add(a, uint32(q+c)))
	F = *(*int32)(unsafe.Add(a, _consts[201]))
	if F == i {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	I = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, _consts[200])) = I + 16
	c = c + 40
	g = g + 1
	goto c
a:
	r = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (J - r) >> 4
	m.StepsLeft = b - 1
	K = Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b
	return K
d:
	w = *(*int32)(unsafe.Add(a, _consts[201]))
	if w == h {
		goto h
	}
	e = h
i:
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(d+o)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	C = *(*int32)(unsafe.Add(a, _consts[200]))
	p = C + o
	*(*int32)(unsafe.Add(a, _consts[200])) = p
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	i = p
	q = D
	goto e
h:
	m.StepsLeft = b - 1
	Fn4694(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[200]))
		e = y
		goto i
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4694(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[200]))
	j = H
	goto g
}
func Fn20918(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, j, t, k, h, i, o, u, v, l, n, p, c, f int32
	var w, q, x, d, y, z, g int32
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 9704944 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	h = e + 12
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i == k {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if o == 0 {
		goto d
	}
	if h == 0 {
		n = o
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)+56))
	p = v
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = f + 16
	if c != 0 {
		goto g
	}
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(x)
	g = f
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		g = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	g = d
	goto a
c:
	p = n
	goto e
d:
	l = 0
	if h == l {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	n = l
	goto c
f:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, q, p, c)
	goto h
i:
	g = 0
	goto a
}
func Fn21086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, d, y, e, z, A, B, k, C, l, D, n, o int32
	var f, E, F, g, p, q, c, G, H, I, r, s, h, J, K, L int32
	var N, O, P, Q, R, S, T, i int32
	var j, U, t float64
	if l1 == 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 8 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if v&1 == 0 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	w = Fn4467(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b
	return w
h:
	d = l0 + -64
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (D|e)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	f = o + l
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if e == E {
		goto k
	}
l:
	n = f + 12
	goto j
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
m:
	if g == 0 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	p = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch G - 3 {
	case 0:
		goto a
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		p = c
		goto n
	default:
		goto d
	}
e:
	goto m
c:
	g = 0
	goto e
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(e) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = B + e<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 0 {
		g = k
		goto e
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if F == 0 {
		g = f
		goto e
	}
	goto l
a:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return i
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i = base.B2i32(T != 0)
	goto f
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4738(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 1 < uint32(s) {
		goto a
	}
	h = 0
	if s == h {
		i = h
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if J != 48 {
		goto a
	}
	i = h
	goto f
p:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto u
	}
	t = j
v:
	if base.F64_eq(t, float64(0)) != 0 {
		goto d
	}
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
u:
	m.StepsLeft = b - 1
	Fn4714(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	t = U
	goto v
}
func Fn21123(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, o, I, J, K, d, p, L, N, O, u, P, v, Q, w int32
	var x, j, R, S, e, f, q, T, U, V, y, W, z, X, A, B int32
	var k, Y, Z, g, h, r, aa, ab, ac, C, ad, D, ae, E, F, l int32
	var af, ag, i, ah, ai, aj, ak, al, am, G, an, s, ao, ap, aq, n int32
	var t, ar, as, at, au, av int32
	_ = al
	H = m.G0
	c = H - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	J = Fn728(m, I, 8637697, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L&4 != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + (Q|p)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto d
	}
	j = x + v
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p == R {
		goto m
	}
n:
	w = j + 12
	goto l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	G = 24
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o-12))) = an
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	n = ap
	t = aq
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn736(m, o, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
b:
	ak = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	al = Fn524(m, ak, 8801659, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T&4 != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = z + (X|q)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto e
	}
	k = B + z
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if q == Y {
		goto u
	}
v:
	A = k + 12
	goto t
f:
	goto r
d:
	e = 0
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(N) <= uint32(p) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = O + 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if P != 0 {
		e = u
		goto f
	}
	goto d
m:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S == 0 {
		e = j
		goto f
	}
	goto n
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aa&4 != 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = D + (ae|r)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto g
	}
	l = F + D
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == af {
		goto z
	}
A:
	E = l + 12
	goto y
h:
	goto w
e:
	g = 0
	goto h
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(U) <= uint32(q) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = V + 16
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if W != 0 {
		g = y
		goto h
	}
	goto e
u:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if Z == 0 {
		g = k
		goto h
	}
	goto v
B:
	if base.B2i32(e == 0)|base.B2i32(g == 0)|base.B2i32(i == 0) != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah != 4 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 7 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj == 7 {
		goto o
	}
	goto b
i:
	goto B
g:
	i = 0
	goto i
x:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ab) <= uint32(r) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = ac + 32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ad != 0 {
		i = C
		goto i
	}
	goto g
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ag == 0 {
		i = l
		goto i
	}
	goto A
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if ar != 0 {
		goto C
	}
j:
	n = n + (ao<<1&8 ^ G)
	t = t - 1
	goto p
C:
	as = *(*int32)(unsafe.Add(a, uint32(o-G)))
	m.StepsLeft = b - 1
	Fn21095(m, as, n)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn21146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, h, f, t, i, u, c, v, w, x, j, k, d, e, y int32
	var g, z, A, B, l, n, o, C, D, p, E, q, F int32
	var G int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = h - 12
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	m.StepsLeft = b
	return
b:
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
c:
	i = h - 16
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c = Fn4559(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 0
	d = k
	e = k
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= e {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	l = B + d
	G = *(*int64)(unsafe.Add(a, uint32(l)))
	n = d + (x + j<<4)
	o = 8
	C = *(*int32)(unsafe.Add(a, uint32(l+o)))
	*(*int32)(unsafe.Add(a, uint32(n+o))) = C
	*(*int64)(unsafe.Add(a, uint32(n))) = G
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	p = D + d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if E != 0 {
		goto f
	}
g:
	d = d + 16
	e = e + 1
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	g = e + j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + (A - z)
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	goto g
}
func Fn21265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, v, c, w, x, y, z, A, q, B, C, D, E, F, G, H int32
	var f, j, k, I, h, r, g, J, l, n, s, t, d, i, K, L int32
	var u, e, N, O, P, Q, R, S, o int32
	_, _, _ = F, O, Q
	p = 0
	v = m.G0
	c = v - 48
	m.G0 = c
	m.StepsLeft = a - 1
	w = Fn21267(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		o = p
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if y != 2 {
		goto f
	}
	q = 0
	m.StepsLeft = a - 1
	Fn21268(m, l0, c+24, q, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21268(m, l0, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	switch D - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	m.StepsLeft = a - 1
	Fn4716(m, c+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+24))
	j = int32(*(*int8)(unsafe.Add(b, uint32(f)+16)))
	if 57 < j {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if j <= 47 {
		goto i
	}
j:
	h = f + 16
	r = c + 44
	g = 0
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	l = base.B2i32(J == 45)
	n = int32(*(*int8)(unsafe.Add(b, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		e = g
		goto b
	}
	s = k - l
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= n) != 0 {
		e = g
		goto b
	}
	d = n - 48
	i = l + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = d
	if k == i {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto b
	}
	d = d*10 + u
	i = i + 1
	goto k
d:
	m.G0 = c + 48
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
f:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn21315(m, z, l0, 8957018, 8962743)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = p
	goto d
e:
	m.StepsLeft = a - 1
	Fn4698(m, c+24)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 1
	goto d
g:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	F = Fn4604(m, l3, E, c+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
c:
	m.StepsLeft = a - 1
	Q = Fn4588(m, l3, f, c+8)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
i:
	if j != 45 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto c
	}
	goto j
m:
	if e == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	O = Fn4604(m, l3, N, c+8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
b:
	goto m
l:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 45 {
		goto n
	}
	if d < 0 {
		e = g
		goto b
	}
o:
	e = 1
	goto b
n:
	if d-1 < 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = 0 - d
	goto o
}
func Fn21390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, f, g, j, d, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, h, A, B, C, D, e int32
	_, _, _, _ = o, r, y, C
	i = m.G0
	c = i - 192
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	f = 420
f:
	g = 20480
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, _consts[203]))
	m.StepsLeft = a - 1
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d < 0 {
		goto g
	}
	if 2 < uint32(d) {
		goto h
	}
	if base.B2i32(l1&g != g) == 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(b, _consts[204]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a - 1
	Fn21352(m, 28, 8788197, c+32)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[203]))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, 8614826, 67108864, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto b
	}
	e = -1
c:
	m.G0 = c + 192
	m.StepsLeft = a
	return e
e:
	f = l2
	goto f
h:
	if l2 != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[205]))
	m.StepsLeft = a - 1
	A = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = A | 1
	m.StepsLeft = a - 1
	C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 2, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = d
		goto c
	}
a:
	m.StepsLeft = a
	return 0
g:
	l = *(*int32)(unsafe.Add(b, _consts[206]))
	if l == 27 {
		goto b
	}
	e = d
	goto c
i:
	n = *(*int32)(unsafe.Add(b, _consts[207]))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	x = *(*int32)(unsafe.Add(b, _consts[208]))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, c+48)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21585(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, d, q, h, r, f, c, s, i, t, e int32
	var g, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _ = l, y, A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn21392(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn21586(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if o == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = d
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn21587(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[209])) = e
g:
	if e != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	if u != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, _consts[211]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn21588(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	if f == 0 {
		goto c
	}
	c = f
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = p
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = e
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g
	goto i
j:
	v = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 46129364
	z = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = z - w
	A = 46129400
	B = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = B - 1
	goto k
}
func Fn21588(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, q, r, h, e, i, j, k, l, s, t, u, n int32
	var v, f, w, x, y, z, A, B, C, D, E, F int32
	var d int64
	_, _ = A, C
	o = m.G0
	c = o - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= g {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	goto c
a:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, _consts[206]))
	i = *(*int32)(unsafe.Add(a, _consts[215]))
	if i == 0 {
		goto h
	}
	k = i
i:
	if uint32(e) <= 76 {
		goto j
	}
	l = 0
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[216]))))
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	m.StepsLeft = b - 1
	u = Fn23601(m, s+44714472, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	if h != 0 {
		goto l
	}
	n = 9059171
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8674013
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 44229
	m.StepsLeft = b - 1
	Fn21352(m, 4106, 8523158, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	j = 62910020
	*(*int32)(unsafe.Add(a, _consts[215])) = j
	k = j
	goto i
j:
	l = e
	goto k
l:
	n = h
	goto m
d:
	w = *(*int32)(unsafe.Add(a, _consts[210]))
	if w != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, _consts[211]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
n:
	x = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 46129364
	B = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = B - y
	C = 46129400
	D = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = D - 1
	goto o
}
func Fn21785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, i, o, p, f, g, c, q, r, j, s, t, u, v, w int32
	var x, y, z, A, B, C, k, h, l, D, E, F, G, e int32
	_, _, _ = x, z, E
	n = m.G0
	d = n - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[217]))
	if i != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	c = Fn21363(m, base.I64_extend_i32_s(g))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	j = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, 0, c, 4126, d+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, _consts[210]))
	if t != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, _consts[211]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = k
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	o = m.T0[i].(func(*base.Module, int32) int32)(m, 202)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		e = 3338
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == h {
		e = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+40))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, 18, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = G
	goto b
e:
	k = 7
	goto k
f:
	base.MemoryFill(m, c, int32(0), g)
	goto g
i:
	u = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 46129364
	y = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = y - v
	z = 46129400
	A = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = A - 1
	goto j
}
func Fn21884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, i, l, j, v, c, w, n, k, x, e, f, g, o, p int32
	var y, q, r, s, z, h, t, A, B int32
	if l1 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = l1 + u*48 - 40
	l = 1
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == l {
		goto d
	}
	if j != 0 {
		goto c
	}
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = h
	t = 2
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i)+13)))
	B = A | t
	*(*uint16)(unsafe.Add(a, uint32(i)+13)) = uint16(B)
b:
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn21377(m, v, base.I64_extend_i32_u(d)+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(n)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[218]))))
	if n <= x {
		h = c
		goto a
	}
	if k == 91 {
		goto j
	}
	e = k
k:
	f = 1
	g = c
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if e == o {
		goto m
	}
	q = f
	r = o
n:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(r)
	s = 1
	f = q + s
	g = g + s
	goto l
d:
	if j == 0 {
		t = l
		goto e
	}
	goto c
f:
	m.StepsLeft = b
	return
g:
	h = 0
	goto a
h:
	base.MemoryCopy(m, c, j, d)
	goto i
j:
	e = 93
	goto k
o:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	h = c
	goto a
m:
	p = f + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
	if y != e {
		goto o
	}
	q = p
	r = e
	goto n
}
func Fn21925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, g, l, n, o, p, d, h, e, j, q, r, s, t, k int32
	var f, u, v, w, x int32
	i = l1
	c = l6
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = p + g*20
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(h)
	e = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if q != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto f
	}
	k = e
g:
	f = s + k*20
	if c < 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn21519(m, l0, f, l5, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	n = Fn21529(m, l0, i, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = n
		goto d
	}
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
e:
	if c == -12 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21533(m, j, c, l5)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = t - 1
	goto g
j:
	if c == -3 {
		goto k
	}
	if l5 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l5
	if c != -12 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = x + 1
	goto a
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if u == 0 {
		goto j
	}
	goto i
k:
	w = 253
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l5
	m.StepsLeft = b
	return e
}
func Fn22067(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var z, r, A, d, s, h, t, B, i, b, u, e, f, j, k, C int32
	var g, v, D, w, l, n, o, p, q, E, F, x, y int32
	var G, H int64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if z == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if r <= 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			d = A + 4
			s = r + 1
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				h = *(*int32)(unsafe.Add(a, uint32(d)))
				if h != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(h)+4))
					B = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
					i = 1
					b = *(*int32)(unsafe.Add(a, uint32(t)))
					u = 0
					G = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
					H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					e = base.I32_wrap_i64(G | H&56)
					f = e & 7
					if f == i {
						j = 0
						l = j
						n = j
						o = i
						p = u
						q = j
					} else {
						k = 0
						C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
						if C != 0 {
							l = k
							n = k
							o = i
							p = u
							q = k
						} else {
							if e&8 != 0 {
								g = 3
							} else {
								g = 2
							}
							if e&16 != 0 {
								v = 12
							} else {
								v = g << 2
							}
							D = base.B2i32(2 < uint32(f))
							if 2 < uint32(f) {
								w = g
							} else {
								w = 0
							}
							l = g
							n = v | w
							o = 0
							p = D
							q = base.B2i32(f == 4)
						}
					}
					*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(n)
					*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(l)
					*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(q)
					*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
					*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(o)
					E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
					F = base.B2i32(e&32 == 0) | E&254
					*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(F)
				} else {
				}
				x = 1
				y = s - x
				if uint32(x) < uint32(y) {
					d = d + 16
					s = y
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = c
	return
}
func Fn22093(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, j, b, k, l, n, o, h, p, q, r, s, t, u, d, v int32
	var w, x, f int32
	var i, e int64
	_, _ = l, q
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(k)
	if l1 == g {
		f = g
		goto b
	}
	m.StepsLeft = c - 1
	l = Fn21515(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if o != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(h) {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn21358(m, s, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	d = Fn21377(m, u, 52)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(w)
	x = 122
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	f = d
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	f = l1
	goto b
d:
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(p)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14158
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.StepsLeft = c - 1
	q = Fn21515(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+242)) = uint8(h)
	goto e
f:
	f = 0
	goto b
}
func Fn22101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, t, g, u, v, w, h, x, c, y, z, e, f, i, d int32
	var j, k, l, n, o, A, B, C, p, q, D, E int32
	_ = B
	r = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if r != 0 {
		goto c
	}
	if l8 != 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if v&2 != 0 {
		c = l1
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	h = Fn21550(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h != 0 {
		e = h
		goto d
	}
	c = l2
a:
	m.StepsLeft = a - 1
	y = Fn21550(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
d:
	m.StepsLeft = a - 1
	f = Fn22028(m, l2)
	b = m.M
	a = m.StepsLeft
	i = 65
	m.StepsLeft = a - 1
	d = Fn22028(m, l1)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(f < i)|base.B2i32(d < i) == 0 {
		goto h
	}
	if d < 65 {
		goto i
	}
	n = d
j:
	o = n | 64
k:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	B = Fn21925(m, A, l3, l5, l6, l4, e, -2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+108))
	if q <= 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)+104))
	E = (o | l7) & 255
	*(*uint16)(unsafe.Add(b, uint32(D+q*20-18))) = uint16(E)
c:
	m.StepsLeft = a
	return
e:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+5)))
	if s&2 != 0 {
		c = l2
		goto a
	}
	if l1 != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	g = Fn21550(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if g == 0 {
		c = l1
		goto a
	}
	e = g
	goto d
l:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if t&2 != 0 {
		c = l1
		goto a
	}
	goto m
b:
	m.StepsLeft = a
	return
f:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+5)))
	if w&2 != 0 {
		c = l2
		goto a
	}
	goto g
h:
	j = 67
	if 66 < uint32(d) {
		goto n
	}
	k = 65
o:
	if 66 < uint32(f) {
		goto p
	}
	l = k
q:
	o = l
	goto k
n:
	k = j
	goto o
p:
	l = j
	goto q
i:
	n = f
	goto j
}
func Fn22112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, h, o, g, p, i, q, r, f, s, t, u, v, w int32
	var j, k, x, y, z, A, B, C, D, l, E, F, e int32
	n = m.G0
	c = n - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h == 176 {
		goto d
	}
	g = h
e:
	if g != 177 {
		goto f
	}
	i = d
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	f = r
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if s&16 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == f {
		goto i
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8789822, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = k
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	g = o
	goto e
f:
	if g != 139 {
		f = 1
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = p
	goto g
c:
	if f == 1 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if z&16 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8760976, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
l:
	e = 1
	goto a
i:
	e = 0
	goto a
b:
	m.StepsLeft = b
	return 0
j:
	e = 0
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8789822, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = l
	goto a
}
func Fn22154(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, g, e, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, h int32
	_, _ = p, w
	i = m.G0
	c = i - 32
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	d = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&k != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != 44 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn22154(m, l0, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		d = h
		goto d
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	if g != 54 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 168 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14133
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(o)
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn22186(m, l0, f, e, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 168 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14133
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(v)
	m.StepsLeft = b - 1
	w = Fn21515(m, c+4, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22186(m, l0, e, f, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	p = Fn21515(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if r == 0 {
		goto c
	}
	goto g
b:
	m.StepsLeft = b
	return
}
func Fn22304(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, n, p, q, j, r, s, e, t, k, f, u, v, w, x, y int32
	var z, o, g, A, l, h, B, d, i, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n != 168 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if v != w {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if x&3 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y != z {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+300))
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 == A {
		d = g
		i = o + 300
		goto b
	}
	l = g
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != l1 {
		l = h
		goto d
	}
	if b == 0 {
		goto a
	}
	d = h
	i = l + 12
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = d
a:
	m.StepsLeft = c
	return 0
c:
	if n != 78 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if p != q {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+116))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != s {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+300))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 == t {
		d = e
		i = j + 300
		goto b
	}
	k = e
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != l1 {
		k = f
		goto e
	}
	if b == 0 {
		goto a
	}
	d = f
	i = k + 12
	goto b
}
func Fn22320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, d, c, i, f, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _ = k, y, A
	g = m.G0
	e = g - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	m.StepsLeft = b - 1
	c = Fn21429(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn21483(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn21418(m, j, c, -1, f, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
c:
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	if u != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[211]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if s == 0 {
		goto c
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
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
g:
	v = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 46129364
	z = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = z - w
	A = 46129400
	B = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = B - 1
	goto h
}
func Fn22359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var x, e, g, c, d, y, z, A, l, n, o, i, j, p, q, r int32
	var s, k, f, t, B, C, u, v, D, w, h int32
	x = m.G0
	e = x - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	g = l0
	c = l1
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[219]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n == 48 {
		goto c
	}
	o = n - 49
	i = g
	j = o
	p = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((q-58)&255) < 246 {
		h = d
		goto a
	}
	r = 1
	s = p*10 + q - 48
	if j&255 != 0 {
		i = i + r
		j = j - r
		p = s
		goto d
	}
	k = g + o&255 + 1
	f = s
e:
	if base.B2i32(f < base.I32_extend8_s(y-48))|base.B2i32(A < f) != 0 {
		h = d
		goto a
	}
	if l == 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != C {
		h = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + v
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	w = 1
	g = k + w
	c = c + v
	d = d + w
	goto b
g:
	m.StepsLeft = b
	return h
a:
	goto g
c:
	k = g
	f = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t + 4
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	h = d + 1
	goto a
}
func Fn22385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, C, D, E, F, c, k, l, n, s, t, e, u, o, h int32
	var f, v, i, d, g, j, w, x, y, G, H int32
	var p, z, A, B int64
	q = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(b, uint32(r)+16)))
	if q <= C {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(r)+8))
	c = F
d:
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	D = Fn21498(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = D
		goto d
	}
	m.StepsLeft = a
	return
e:
	p = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if uint64(p) < 2 {
		goto b
	}
	k = 1
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	n = l + k
	s = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if s == 44 {
		x = k
		A = 1
		goto g
	}
	t = 0
	e = k
	u = t
	o = t
	h = s
	f = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 92 {
		goto i
	}
	i = e + 1
	d = u
	g = f
a:
	j = i + 1
	z = base.I64_extend_i32_u(j)
	if uint64(p) <= uint64(z) {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j+l))))
	if g|(d|base.B2i32(w != 44)) != 0 {
		e = j
		u = d
		o = d
		h = w
		f = g
		goto h
	}
	x = j
	A = z
g:
	B = p - A
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = B
	y = base.I32_wrap_i64(B) - 1
	if y != 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(l+G))) = uint8(H)
	goto f
b:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 1
	m.StepsLeft = a
	return
l:
	if o != 0 {
		i = e
		d = 1
		g = f
		goto a
	}
	v = h & 223
	i = e
	d = 0
	g = f + base.B2i32(v == 91) - base.B2i32(v == 93)
	goto a
i:
	if h != 34 {
		goto l
	}
	i = e
	d = (o ^ -1) & 1
	g = f
	goto a
j:
	base.MemoryCopy(m, n, x+n, y)
	goto k
}
func Fn22590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, f, q, r, d, e, s, g, t, u, v, w, x int32
	var h, y, z, i, A, B, j, C, D, k, E, F, G, H, I, l int32
	var J, K, L, N, O int32
	_, _, _, _ = t, y, H, K
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = f - r
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[221])))
	if v&128|base.B2i32(w != 1) == 0 {
		goto e
	}
	i = e + 208
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = base.B2i32(B != 0)
g:
	if j == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn22637(m, C+208)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+236)))
	F = E | 2
	*(*uint16)(unsafe.Add(a, uint32(k)+236)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	H = Fn22645(m, G, c+12)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[220]))
	g = 0
	m.StepsLeft = b - 1
	t = Fn545(m, s, g, 8459427, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, _consts[220]))
	h = 0
	m.StepsLeft = b - 1
	y = Fn545(m, x, h, 8398984, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	j = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	J = *(*int32)(unsafe.Add(a, _consts[222]))
	m.StepsLeft = b - 1
	K = Fn545(m, J, 0, 8524179, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4982(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22597(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, f, s, t, d, u, g, v, w, x, y int32
	var h, e, z, i, A, j, B, k, C, l, D, E int32
	_, _ = v, D
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	q = Fn728(m, p, 9009655, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(f-t)))
	if d == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if x == 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 4096 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&4096 != 0 {
		goto f
	}
	j = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[220]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn545(m, u, g, 8459821, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y&61440 != 0 {
		goto h
	}
	h = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
h:
	h = 3
	goto i
j:
	C = *(*int32)(unsafe.Add(a, _consts[220]))
	l = 0
	m.StepsLeft = b - 1
	D = Fn545(m, C, l, 8774630, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&8192 != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
e:
	if e == 8192 {
		goto k
	}
	if e != 9021976 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z&61440 != 0 {
		goto n
	}
	i = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
n:
	i = 3
	goto o
f:
	j = 3
	goto g
l:
	k = 3
	goto m
}
func Fn22782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, g, i, t, u, j, v, c, w, k, l, h, n, o int32
	var x, f, d, e, y, p, z, A, B int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if g == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w&12582912 == 4194304 {
		goto a
	}
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	n = h - 1
	o = n + k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x != 92 {
		h = n
		goto f
	}
	f = o
h:
	if f == 0 {
		goto a
	}
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(z)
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
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[74]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8459948, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[223]))
	if t == u {
		goto c
	}
	goto l
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto c
g:
	f = 0
	goto h
i:
	base.MemoryCopy(m, p, f+1, d)
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn22922(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, g, q, r, h, s, i, t, u, v, w int32
	var j, e, x, y, z, A, B, C, D, E, F, k, f, G, H, I int32
	var J, K, L, N int32
	_, _ = C, L
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8459948, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[223]))
	if q == r {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	u = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(w)+36))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto j
	}
	k = j
k:
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn22720(m, G, f, 0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+352))
	m.StepsLeft = b - 1
	L = Fn4588(m, I, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t != 0 {
		goto i
	}
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn22720(m, x, e, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+348))
	m.StepsLeft = b - 1
	C = Fn4588(m, z, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = F
	goto k
}
func Fn22976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, g, s, e, t, u, h, v, w, i, j, k int32
	var l, x, y, n, z, o, A, B, C, p, D, E, F int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-32)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto f
	}
	h = 1
	m.StepsLeft = b - 1
	v = Fn715(m, e, c+12, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	i = e
	j = 9
	k = h
g:
	l = 0
	m.StepsLeft = b - 1
	Fn691(m, j, k, l, l, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch y {
	case 0, 3:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+184))
	A = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[224]))
	if d != B {
		goto h
	}
i:
	p = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn509(m, l1, p, D, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
	F = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = A
	goto c
e:
	m.StepsLeft = b - 1
	Fn690(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		j = f
		k = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto b
d:
	n = 0
	m.StepsLeft = b - 1
	Fn4521(m, n, 8756304, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, _consts[32])) = C
	goto i
}
func Fn23220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, l, n, h, g, o, p, c, q, i, r, s, t, d, u int32
	var j, v, e int32
	_ = s
	k = m.G0
	f = k - 16
	m.G0 = f
	if l1 == 1 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn5044(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if l1 != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(v)
	e = d
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[225])))
	e = n
	goto a
c:
	e = 0
	goto a
e:
	m.StepsLeft = b - 1
	h = Fn4552(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn5044(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if l1 != 0 {
		goto i
	}
j:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	s = Fn4590(m, l2, c, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = c
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if o&64 != 0 {
		e = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	e = g
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	base.MemoryCopy(m, i, l0, l1)
	goto j
f:
	base.MemoryCopy(m, j, l0, l1)
	goto g
}
func Fn23260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, h, t, d, u, v, e, w, x, f int32
	var y, z, g, A, B, i, C, j, D, E, F, k, G, l, H, I int32
	n = m.G0
	c = n - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23254(m, l1, 0, p, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23254(m, l2, 0, r, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if t&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	base.MemoryCopy(m, d, v, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		f = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	f = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	g = 0
	m.StepsLeft = b - 1
	Fn3256(m, f, y, z, g, 3, c, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if B == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4982(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if F == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4982(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn23424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, n, o, p, d, q, r, s, h, t, i, u, e int32
	var v, j, w, x, f, y int32
	k = m.G0
	c = k - 4128
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4124
	m.StepsLeft = b - 1
	n = Fn728(m, l, 8560527, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	if g == 8 {
		goto d
	}
	d = 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	m.StepsLeft = b - 1
	h = Fn23425(m, s, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn23350(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	if g == 8 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[227]))
	m.StepsLeft = b - 1
	f = Fn1084(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
b:
	m.G0 = c + 4128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p - 8
	goto e
f:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	i = 0
	m.StepsLeft = b - 1
	Fn23443(m, i, 2, 8632799, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	m.StepsLeft = b - 1
	Fn23351(m, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23516(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, b, Z, p, q, r, aa, d, j, s, ab, g, ac, t, u int32
	var v, ad, ae, af, w, x int32
	var e, f, y, h, z, A, k, B, C, D, i, E, F, G, H, I int64
	var J, ag, K, L, N, ah, ai, l, O, n, P, Q, R, S, T, U int64
	var V, W, o int64
	X = 0
	e = 0
	Y = m.G0
	b = Y - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(X)
	Z = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 999999999 < uint32(p) {
		x = 28
		goto d
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		o = e
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = b + 20
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if f|int64(-9223372036854775807-1) == 0 {
		goto b
	}
	if uint64(f) < 2 {
		goto c
	}
	j = 16
	s = d + j
	ab = m.G0
	g = ab - j
	m.G0 = g
	ac = m.G0
	t = ac - j
	m.G0 = t
	y = 3087900671
	h = 3671234140
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(h) {
		goto f
	}
	k = h
g:
	B = -4 - k*-1266874889709551616
	C = 4000000000
	D = base.I64_div_u_s(B, C)
	i = D
	E = B - D*C
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(i) {
		goto i
	}
	H = i
j:
	I = H + k<<32
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	J = 9223372036
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	u = 16
	m.G0 = t + u
	*(*int64)(unsafe.Add(a, uint32(s))) = I
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = J
	m.G0 = g + u
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	K = *(*int64)(unsafe.Add(a, uint32(d)+24))
	L = 0
	if K == L {
		goto k
	}
	v = base.B2i32(uint64(K) < uint64(L))
l:
	if v != 0 {
		goto b
	}
c:
	N = 0
	m.StepsLeft = c - 1
	Fn23744(m, d, 1000000000, N, f, N)
	a = m.M
	c = m.StepsLeft
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	m.G0 = d + 48
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 0
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = l - O&1
	if ad|base.B2i32(n^O != l)|base.B2i32(n < l) != 0 {
		o = -1
		goto a
	}
	P = -1
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	R = Q + base.I64_extend_i32_u(p)
	S = 0
	T = base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q))) + n
	U = S - T&1
	if U < S {
		goto m
	}
	V = R
n:
	if U^T != 0 {
		goto o
	}
	W = V
p:
	o = W
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	m.StepsLeft = c - 1
	ae = Fn23531(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (ae|af)&65535 != 0 {
		goto q
	}
	w = 0
r:
	x = w
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto c
f:
	z = h - 1
	A = y + 4000000000
	if uint64(A) < 4294967296 {
		y = A
		h = z
		goto e
	}
	k = z
	goto g
i:
	F = i - 1
	G = E + 4000000000
	if uint64(G) < 4294967296 {
		i = F
		E = G
		goto h
	}
	H = F
	goto j
k:
	v = base.B2i32(uint64(ag) < uint64(f))
	goto l
m:
	V = P
	goto n
o:
	W = P
	goto p
q:
	w = 58
	goto r
}
func Fn23534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, g, h, i, j, q, r, k, s, d int32
	var e, l, n, o int64
	p = m.G0
	c = p - 32
	m.G0 = c
	f = int32(uint32(l2&503316480-33554432) >> 25)
	if uint32(f) <= 9 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[206])) = 28
	d = -1
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	h = Fn23526(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto e
	}
	i = -1
	j = 4095
	o = *(*int64)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	q = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = m.Wasi_snapshot_preview1.Path_open(m, l0, int32(uint32(l2^i)>>24)&1, l1, q, int32(uint32(l2)>>12)&j, n&o, o, l2&j, c+4)
	b = m.M
	a = m.StepsLeft
	k = r & 65535
	if k != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = s
	goto a
g:
	if l2&67108864 != 0 {
		goto h
	}
	e = -4211012
i:
	if l2&268435456 != 0 {
		goto j
	}
	l = e
k:
	n = l
	goto b
c:
	g = int32(1) << (uint(f) % 32)
	if g&642 != 0 {
		goto g
	}
	if g&9 != 0 {
		n = -4211012
		goto b
	}
	goto d
h:
	e = -4194626
	goto i
j:
	l = e | 4194625
	goto k
e:
	*(*int32)(unsafe.Add(b, _consts[206])) = h
	d = -1
	goto a
f:
	*(*int32)(unsafe.Add(b, _consts[206])) = k
	d = i
	goto a
}
func Fn23652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, h, k, l, n, x, f, o, y, p, z, d, i, q, A int32
	var r, e, s, B, t, u, g, C, v, D, j int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(h != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		x = m.G0
		f = x - 16
		m.G0 = f
		m.StepsLeft = c - 1
		o = Fn23527(m, n, b, 2, f+12)
		a = m.M
		c = m.StepsLeft
		if o != 0 {
			*(*int32)(unsafe.Add(a, _consts[206])) = o
			p = -1
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(f)+12))
			p = y
		}
		m.G0 = f + 16
		e = p
	} else {
		z = m.G0
		d = z - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		m.StepsLeft = c - 1
		i = Fn23527(m, n, d+8, 1, d+4)
		a = m.M
		c = m.StepsLeft
		if i != 0 {
			if i == 76 {
				q = 8
			} else {
				q = i
			}
			*(*int32)(unsafe.Add(a, _consts[206])) = q
			r = -1
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(d)+4))
			r = A
		}
		m.G0 = d + 16
		e = r
	}
	s = 0
	if e <= s {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = B | t
		j = s
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(e) <= uint32(u) {
			j = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + (e - u)
			C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if C != 0 {
				v = 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + v
				D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2-v))) = uint8(D)
			} else {
			}
			j = l2
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return j
}
func Fn23955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, v, n, o, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if 0 <= i {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(j*12+l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d == 2097151 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
	goto f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
h:
	m.StepsLeft = c
	return 1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
	goto j
}
func Fn23976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, e, p, f, j, q, r, k, s, t, u, v, w, l int32
	var g, x, h, n, y, z, i int32
	_ = y
	d = 0
	o = m.G0
	c = o - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+588)) = d
	m.StepsLeft = a - 1
	e = Fn2824(m, l0, l1, d, l3, d, c+588, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn3108(m, l0, l3, l2, 2, 1, 66, 8516254, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+588))
	if l == 0 {
		i = d
		goto b
	}
	g = l
c:
	m.StepsLeft = a - 1
	Fn2723(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	if e == h {
		i = h
		goto b
	}
	n = h
e:
	m.StepsLeft = a - 1
	y = Fn3171(m, e, 3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = n
b:
	m.G0 = c + 592
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+588))
	j = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = j
	m.StepsLeft = a - 1
	Fn3189(m, e, l6, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = c - -64
	m.StepsLeft = a - 1
	s = Fn2825(m, e, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(s-300) <= 4294967195 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn2723(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 1
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn3108(m, l0, l3, l2, 2, 1, 19, 8517284, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = f
	goto c
g:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = k
	m.StepsLeft = a - 1
	Fn3108(m, l0, l3, l2, 2, 1, l5, l4, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	goto c
}
